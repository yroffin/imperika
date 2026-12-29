package domain

import "slices"

const (
	// NeedPoint is a point of hunger or of fatigue, and MoralePoint one of morale, in what is counted at each tick:
	// whole numbers, so that nothing is lost in rounding.
	NeedPoint   = 12
	MoralePoint = TicksPerDay / 2
	// most is the points a need goes up to, where it waits.
	most = 100

	// HungerAsleep and HungerAwake are what a tick adds: 100 points in 10 hours awake, in 20 asleep.
	HungerAsleep = 1
	HungerAwake  = 2
	// FatigueAwake makes 100 points in 20 hours.
	FatigueAwake = 1
	// Hungry and Tired are the points from which they go and eat, or sleep.
	Hungry = 60
	Tired  = 80
	// MealLasts and SleepLasts are in ticks.
	MealLasts  = 30
	SleepLasts = 8 * TicksPerHour

	// InCompany and Alone are what a tick of a free stay does to morale: 2 points won per day, or 10 lost.
	InCompany = 1
	Alone     = -5
	// FirstMorale is the morale of a new world, in points.
	FirstMorale = 70
	// Low is the morale under which they look for company, until it is over Cheered.
	Low     = 40
	Cheered = 50
)

// Activity is what someone does.
type Activity string

// Activities.
const (
	Stays  Activity = "stays"
	Walks  Activity = "walks"
	Eats   Activity = "eats"
	Sleeps Activity = "sleeps"
	Works  Activity = "works"
	// Carries is for robots only.
	Carries Activity = "carries"
)

// Activities lists them all.
var Activities = []Activity{Stays, Walks, Eats, Sleeps, Works, Carries}

// Needs is what a human lacks, or not. A robot has none.
type Needs struct {
	// Hunger and Fatigue are counted in NeedPoint, Morale in MoralePoint.
	Hunger  int `json:"hunger"`
	Fatigue int `json:"fatigue"`
	Morale  int `json:"morale"`
	// Lonely is true from a morale under Low, until it is over Cheered.
	Lonely bool `json:"lonely"`
}

// Points gives the three needs from 0 to 100, as they are shown.
func (n Needs) Points() (hunger, fatigue, morale int) {
	return n.Hunger / NeedPoint, n.Fatigue / NeedPoint, n.Morale / MoralePoint
}

func (n Needs) hungry() bool { return n.Hunger >= Hungry*NeedPoint }
func (n Needs) tired() bool  { return n.Fatigue >= Tired*NeedPoint }

// GiveNeeds draws those of the humans, none of them due yet: for a world saved before they had any.
func GiveNeeds(w World) World {
	t := turn{World: w}
	t.giveNeeds()
	return t.World
}

func (t *turn) giveNeeds() {
	crew := make([]Person, len(t.Crew))
	for i, p := range t.Crew {
		if p.Who.Human() {
			p.Needs = Needs{Hunger: t.draw(Hungry * NeedPoint), Fatigue: t.draw(Tired * NeedPoint), Morale: FirstMorale * MoralePoint}
		}
		crew[i] = p
	}
	t.Crew = crew
}

// feel makes the needs of a human follow the time. One that becomes due ends a free stay, and nothing else. Nothing
// is lost at 100: a need waits.
func (t *turn) feel(p *Person) {
	n := &p.Needs
	hungry, tired := n.hungry(), n.tired()
	doing := p.Doing()
	if doing == Sleeps {
		n.Hunger += HungerAsleep
	} else {
		n.Hunger += HungerAwake
		n.Fatigue += FatigueAwake
	}
	n.Hunger, n.Fatigue = min(n.Hunger, most*NeedPoint), min(n.Fatigue, most*NeedPoint)
	if doing != Stays {
		return
	}
	if n.hungry() != hungry || n.tired() != tired {
		p.Left = 0
	}
	if t.humans(p.Room, p) > 0 {
		n.Morale = min(n.Morale+InCompany, most*MoralePoint)
	} else {
		n.Morale = max(n.Morale+Alone, 0)
	}
	switch {
	case !n.Lonely && n.Morale < Low*MoralePoint:
		n.Lonely = true
		t.record(Event{Kind: MoraleLow, Why: ByLoneliness, Who: p.Who})
	case n.Lonely && n.Morale > Cheered*MoralePoint:
		n.Lonely = false
		t.record(Event{Kind: MoraleBack, Why: ByCompany, Who: p.Who})
	}
}

// humans counts those who are in a room and neither walk nor work, but for one.
func (t *turn) humans(room Place, but *Person) (count int) {
	for i := range t.Crew {
		if p := &t.Crew[i]; p != but && p.Who.Human() && !p.Walking() && p.Task != Works && p.Room == room {
			count++
		}
	}
	return count
}

// finish ends a meal, a sleep, a work or a trip.
func (t *turn) finish(p *Person) {
	switch p.Task {
	case Eats:
		p.Needs.Hunger = 0
	case Sleeps:
		p.Needs.Fatigue = 0
	case Works:
		p.Site, p.Making = Cell{}, ""
	case Carries:
		p.Site, p.Trip = Cell{}, Trip{}
	default:
		return
	}
	p.Task, p.Since = "", t.Tick
}

// seeTo makes a human see to a need, the worst first. It is false when none is due, or when there is no way.
func (t *turn) seeTo(p *Person) bool {
	if p.Needs.tired() && t.goTo(p, Dormitory, ByFatigue, Sleeps) || p.Needs.hungry() && t.goTo(p, Greenhouse, ByHunger, Eats) {
		return true
	}
	if !p.Needs.Lonely {
		return false
	}
	here := t.Deck.Under(p.At)
	fullest, most := here, t.humans(here, p)
	for _, room := range Rooms {
		if count := t.humans(room, p); count > most {
			fullest, most = room, count
		}
	}
	if fullest == here {
		if t.differs(p.At) && !t.hasFree(here, true) || !slices.Contains(Rooms, here) {
			return false // nobody waits for company where they cannot stay
		}
		if !t.differs(p.At) && !t.before(p.At) {
			p.Left = t.stay()
			return true
		}
	}
	return t.goTo(p, fullest, ByMorale, "")
}

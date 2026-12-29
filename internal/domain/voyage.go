package domain

import "slices"

const (
	// Mooring is the ticks spent beside a planet.
	Mooring = 5 * TicksPerDay
	// Crossing is the ticks from a planet to another, at cruise.
	Crossing = 2 * TicksPerDay
	// Shortest is the ticks before a player may leave a planet: 30 real seconds.
	Shortest = TicksPerHour / 2
)

// Voyage goes from a planet to another. Once arrived, the ark stays beside that one until the next voyage.
type Voyage struct {
	From Planet `json:"from"`
	To   Planet `json:"to"`
	// Left and Arrives are ticks.
	Left    int64 `json:"left"`
	Arrives int64 `json:"arrives"`
}

// Moor puts a world without voyage beside a planet, at cruise, as if the ark had just come there from another one of its system.
func Moor(w World, at Site, from Planet) World {
	w.System, w.Speed = at.System, Cruise
	w.Voyage = Voyage{From: from, To: at.Planet, Left: w.Tick - Crossing, Arrives: w.Tick}
	return w
}

// UnderWay tells whether the ark is between two planets.
func (w World) UnderWay() bool { return w.Tick < w.Voyage.Arrives }

// Stop names the one the next course is for: the present one, or the one the ark goes to. It is the tick of the departure
// that leads to it: the one of the arrival may change on the way.
func (w World) Stop() int64 { return w.Voyage.Left }

// Departs is the tick the ark leaves this stop by itself.
func (w World) Departs() int64 { return w.Voyage.Arrives + Mooring }

// Parting is a departure asked for by a player, which waits for the capsules.
type Parting struct {
	Asked bool   `json:"asked"`
	By    string `json:"by"`
}

// Leaves is the tick the ark is to leave this stop, as things are: once the capsules are back when a player asked for it, or when a
// jump called off left some on their way.
func (w World) Leaves() int64 {
	back, _ := w.away()
	if w.Parting.Asked {
		return max(back, w.Tick)
	}
	return max(back, w.Departs())
}

// Open lists the planets of the system a player may choose: all but the one of this stop,
// and none when a jump holds the course.
func (w World) Open() []Planet {
	if w.Held() {
		return []Planet{}
	}
	return slices.DeleteFunc(w.Lore.Planets(w.System), func(p Planet) bool { return p == w.Voyage.To })
}

// Leaving tells whether a player may leave at once, or why not.
type Leaving string

// What may be said to who wants to leave.
const (
	Ready         Leaving = "ready"
	StillUnderWay Leaving = "under_way"
	NoCourse      Leaving = "no_course"
	TooSoon       Leaving = "too_soon"
	HeldByJump    Leaving = "jump"
	Recalling     Leaving = "recalling" // asked for: the capsules come back first
)

// Leavings lists them all.
var Leavings = []Leaving{Ready, StillUnderWay, NoCourse, TooSoon, HeldByJump, Recalling}

// Leaving gives the ticks to wait too, when it is too soon or when the capsules come back.
func (w World) Leaving() (Leaving, int64) {
	wait := w.Voyage.Arrives + Shortest - w.Tick
	switch {
	case w.Held():
		return HeldByJump, 0
	case w.UnderWay():
		return StillUnderWay, 0
	case w.Parting.Asked:
		return Recalling, w.Leaves() - w.Tick
	case w.Next == 0:
		return NoCourse, 0
	case wait > 0:
		return TooSoon, wait
	}
	return Ready, 0
}

// steer obeys a player. An order for another stop, or that is not possible, changes nothing.
func (t *turn) steer(order Order) {
	if order.Stop != t.Stop() || t.Held() {
		return
	}
	switch order.Kind {
	case ChooseCourse:
		if order.Planet != t.Next && slices.Contains(t.Open(), order.Planet) {
			t.Next, t.Parting = order.Planet, Parting{} // one leaves at once for a planet, and it is another one
			t.record(Event{Kind: CourseChosen, Why: ByPlayer, By: order.By, Planet: t.planetID(t.Next)})
		}
	case DropCourse:
		if t.Next != 0 {
			t.record(Event{Kind: CourseDropped, Why: ByPlayer, By: order.By, Planet: t.planetID(t.Next)})
			t.Next, t.Parting = 0, Parting{}
		}
	case LeaveNow:
		if can, _ := t.Leaving(); can != Ready || order.Planet != t.Next {
			return
		}
		if _, some := t.away(); !some {
			t.leave(ByPlayer, order.By)
			return
		}
		t.recall(true)
		t.Parting = Parting{Asked: true, By: order.By}
		t.record(Event{Kind: DepartureAsked, Why: ByPlayer, By: order.By, Planet: t.planetID(t.Next)})
	}
}

// leave goes to the planet chosen, or to one drawn by chance.
func (t *turn) leave(why Cause, by string) {
	from, to := t.Voyage.To, t.Next
	if to == 0 {
		open := t.Open()
		var lot float64
		lot, t.Random = Draw(t.Random)
		to = open[int(lot*float64(len(open)))]
	}
	t.Before, t.Next, t.Changes, t.Parting = t.Voyage, 0, nil, Parting{}
	t.Voyage = Voyage{From: from, To: to, Left: t.Tick, Arrives: t.Tick + t.Speed.Lasts()}
	t.dropSearches()
	t.record(Event{Kind: ArkLeft, Why: why, By: by, Planet: t.planetID(from)})
}

// sail arrives and leaves when it is time. A departure waits for a jump: called off, the ark leaves at once if it was due. No
// departure leaves a capsule behind.
func (t *turn) sail() {
	if t.Tick == t.Voyage.Arrives {
		t.record(Event{Kind: ArkArrived, Why: ByTime, Planet: t.planetID(t.Voyage.To)})
	}
	_, some := t.away()
	switch {
	case t.Held():
		t.leap()
	case some:
	case t.Parting.Asked:
		t.leave(ByPlayer, t.Parting.By)
	case t.Tick >= t.Departs():
		t.leave(ByTime, "")
	}
}

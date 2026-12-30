package domain

import (
	"fmt"
	"hash/fnv"
	"reflect"
	"testing"
)

// quiet is a first deck with only those given, who stay on their cell in a long free stay.
func quiet(crew ...Person) World {
	w := World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: FirstDeck(), Crew: crew}
	for i := range w.Crew {
		p := &w.Crew[i]
		p.At, p.Left = w.Deck.cells(p.Room)[i], 1_000_000
	}
	return w
}

func human(name string, room Place, hunger, fatigue, morale int) Person {
	return Person{Who: Who{Name: name}, Room: room, Needs: Needs{Hunger: hunger * NeedPoint, Fatigue: fatigue * NeedPoint, Morale: morale * MoralePoint}}
}

func chosen(told []Event) (rooms []Event) {
	for _, e := range told {
		if e.Kind == RoomChosen {
			rooms = append(rooms, e)
		}
	}
	return rooms
}

// until lives ticks until something is true of the first one aboard.
func until(t *testing.T, w World, ok func(Person) bool) (World, []Event) {
	t.Helper()
	var events []Event
	for range 3 * TicksPerDay {
		var told []Event
		w, told = Step(w, Input{})
		events = append(events, told...)
		if ok(w.Crew[0]) {
			return w, events
		}
	}
	t.Fatalf("it never happened: %+v", w.Crew[0])
	return w, nil
}

func does(a Activity) func(Person) bool { return func(p Person) bool { return p.Doing() == a } }

func TestOnlyHumansHaveNeeds(t *testing.T) {
	world, _ := newWorld(4)
	for range 5 * TicksPerDay {
		world, _ = Step(world, Input{})
		for _, p := range world.Crew {
			if !p.Who.Human() {
				if p.Needs != (Needs{}) || p.Task != "" {
					t.Fatalf("a robot with needs: %+v", p)
				}
				continue
			}
			if h, f, m := p.Needs.Points(); min(h, f, m) < 0 || max(h, f, m) > 100 {
				t.Fatalf("out of range: %+v", p)
			}
		}
	}
}

func TestTheHungryEat(t *testing.T) {
	world, _ := live(quiet(human("A", Engines, 0, 0, 70)), 359, alone)
	if h, f, _ := world.Crew[0].Needs.Points(); h != 59 || f != 29 || world.Crew[0].Doing() != Stays {
		t.Fatalf("after 6 hours less a minute: %+v", world.Crew[0])
	}
	world, told := Step(world, Input{})
	if rooms := chosen(told); len(rooms) != 1 || rooms[0].Why != ByHunger || rooms[0].Room != Greenhouse || !world.Crew[0].Walking() {
		t.Fatalf("at 60 they must go, in the middle of a stay: %+v", told)
	}
	world, _ = until(t, world, does(Eats))
	began := world.Tick
	if world.Deck.Under(world.Crew[0].At) != Greenhouse || world.Crew[0].Needs.Hunger == 0 {
		t.Errorf("a meal begins: %+v", world.Crew[0])
	}
	world, _ = until(t, world, func(p Person) bool { return p.Doing() != Eats })
	if world.Tick-began != 30 || world.Crew[0].Needs.Hunger != 0 {
		t.Errorf("a meal of %d minutes, then %+v", world.Tick-began, world.Crew[0].Needs)
	}
}

func TestTheTiredSleepBeforeTheyEat(t *testing.T) {
	world, told := Step(quiet(human("A", Engines, 60, 80, 70)), Input{})
	if len(told) != 0 {
		t.Fatalf("due before the stay began, they wait for its end here: %+v", told)
	}
	world.Crew[0].Left = 1
	world, told = Step(world, Input{})
	if rooms := chosen(told); len(rooms) != 1 || rooms[0].Why != ByFatigue || rooms[0].Room != Dormitory {
		t.Fatalf("fatigue comes first: %+v", told)
	}
	world, _ = until(t, world, does(Sleeps))
	world.Crew[0].Needs.Hunger = 60 * NeedPoint
	began := world.Tick
	world, told = until(t, world, func(p Person) bool { return p.Doing() != Sleeps })
	p := world.Crew[0]
	if h, _, _ := p.Needs.Points(); world.Tick-began != 480 || p.Needs.Fatigue != 0 || h != 100 { // 8 hours asleep: 40 points
		t.Errorf("a night of %d minutes, then %+v", world.Tick-began, p.Needs)
	}
	if rooms := chosen(told); len(rooms) != 1 || rooms[0].Why != ByHunger {
		t.Errorf("then they eat: %+v", told)
	}
}

func TestInTheRightRoomTheyStayOnTheirCell(t *testing.T) {
	for _, c := range []struct {
		who  Person
		does Activity
		why  Cause
	}{{human("A", Greenhouse, 60, 0, 70), Eats, ByHunger}, {human("A", Dormitory, 0, 80, 70), Sleeps, ByFatigue}} {
		world := quiet(c.who)
		world.Crew[0].Left = 1
		at := world.Crew[0].At
		world, told := Step(world, Input{})
		if p := world.Crew[0]; p.Doing() != c.does || p.At != at || p.Since != 1 || len(told) != 1 || told[0].Why != c.why || told[0].Room != p.Room {
			t.Errorf("%+v, %+v", p, told)
		}
	}
}

func TestANeedCutsOnlyAFreeStay(t *testing.T) {
	// Tired in the middle of a meal: they finish it first.
	world := quiet(human("A", Greenhouse, 60, 79, 70))
	world.Crew[0].Task, world.Crew[0].Left = Eats, 30
	world, told := live(world, 29, alone)
	if world.Crew[0].Doing() != Eats || !world.Crew[0].Needs.tired() || len(told) != 0 {
		t.Fatalf("a meal was cut: %+v", world.Crew[0])
	}
	if _, told = Step(world, Input{}); len(chosen(told)) != 1 || told[0].Why != ByFatigue {
		t.Errorf("then they sleep: %+v", told)
	}
	// Hungry on the way to somewhere else: they arrive, and leave at once.
	world = quiet(human("A", Dormitory, 59, 0, 70))
	world.Crew[0].Room = Engines
	world.Crew[0].Path = world.Deck.Path(world.Crew[0].At, world.Deck.cells(Engines)[0])
	world, told = until(t, world, does(Stays))
	if !world.Crew[0].Needs.hungry() || len(told) != 0 {
		t.Fatalf("a walk was cut: %+v", told)
	}
	if _, told = Step(world, Input{}); len(chosen(told)) != 1 || told[0].Why != ByHunger {
		t.Errorf("then they eat: %+v", told)
	}
}

func TestMoraleFollowsCompany(t *testing.T) {
	walking := human("B", Engines, 0, 0, 70)
	eating := human("B", Engines, 0, 0, 70)
	eating.Task = Eats
	for name, c := range map[string]struct {
		other Person
		want  int
	}{
		"a human who stays": {human("B", Engines, 0, 0, 70), InCompany},
		"one who eats":      {eating, InCompany},
		"another room":      {human("B", Infirmary, 0, 0, 70), Alone},
		"a robot":           {Person{Who: Who{Robot: 1}, Room: Engines}, Alone},
		"someone walking":   {walking, Alone},
	} {
		world := quiet(human("A", Engines, 0, 0, 70), c.other)
		if name == "someone walking" {
			world.Crew[1].Path = world.Deck.Path(world.Crew[1].At, world.Deck.cells(Engines)[500])
		}
		world, _ = Step(world, Input{})
		if got := world.Crew[0].Needs.Morale - 70*MoralePoint; got != c.want {
			t.Errorf("with %s: %d, not %d", name, got, c.want)
		}
	}
	if InCompany*TicksPerDay != 2*MoralePoint || Alone*TicksPerDay != -10*MoralePoint {
		t.Error("2 points per day in company, and 10 lost alone")
	}
	asleep := quiet(human("A", Dormitory, 0, 80, 70))
	asleep.Crew[0].Task = Sleeps
	if world, _ := live(asleep, 100, alone); world.Crew[0].Needs.Morale != 70*MoralePoint {
		t.Error("morale only moves in a free stay")
	}
}

func TestALowMoraleLooksForCompanyUntilItIsBack(t *testing.T) {
	world := quiet(human("A", Engines, 0, 0, 40), human("B", Infirmary, 0, 0, 70), human("C", Infirmary, 0, 0, 70), human("D", Dormitory, 0, 0, 70))
	world, told := Step(world, Input{})
	if len(told) != 1 || told[0].Kind != MoraleLow || told[0].Who.Name != "A" || told[0].Why != ByLoneliness {
		t.Fatalf("under 40: %+v", told)
	}
	world.Crew[0].Left = 1
	world, told = Step(world, Input{})
	if len(told) != 1 || told[0].Why != ByMorale || told[0].Room != Infirmary {
		t.Fatalf("they go where the most are: %+v", told)
	}
	// Still under 50, in the fullest room: they stay, and say nothing.
	world = quiet(human("A", Infirmary, 0, 0, 45), human("B", Infirmary, 0, 0, 70))
	world.Crew[0].Needs.Lonely, world.Crew[0].Left = true, 1
	world, told = Step(world, Input{})
	if len(told) != 0 || world.Crew[0].Doing() != Stays || world.Crew[0].Left < ShortestStay {
		t.Errorf("already there: %+v, %+v", world.Crew[0], told)
	}
	world.Crew[0].Needs.Morale = 50 * MoralePoint
	world, told = Step(world, Input{})
	if len(told) != 1 || told[0].Kind != MoraleBack || told[0].Why != ByCompany || world.Crew[0].Needs.Lonely {
		t.Errorf("over 50: %+v", told)
	}
}

func TestANeedWaitsAtAHundred(t *testing.T) {
	for _, vigil := range []Vigil{{Guards: true}, {Lifted: true}} {
		world := World{Lore: lore, System: HD110067, Deck: tiled("EE"), Target: tiled("EE"), Vigil: vigil, Crew: []Person{human("A", Engines, 0, 0, 1)}}
		world.Crew[0].Left = 1
		world, _ = live(world, 5*TicksPerDay, alone)
		if h, f, m := world.Crew[0].Needs.Points(); h != 100 || f != 100 || m != 0 || len(world.Crew) != 1 {
			t.Errorf("without a room to eat nor sleep: %d, %d, %d", h, f, m)
		}
	}
}

func TestNeedsAreGivenToAWorldThatHasNone(t *testing.T) {
	world, _ := newWorld(6)
	bare := world
	bare.Crew = nil
	for _, p := range world.Crew {
		p.Needs = Needs{}
		bare.Crew = append(bare.Crew, p)
	}
	given := GiveNeeds(bare)
	if !reflect.DeepEqual(given, GiveNeeds(bare)) || bare.Crew[0].Needs != (Needs{}) {
		t.Error("the same world must get the same needs, and stay as it was")
	}
	different := map[int]bool{}
	for i, p := range given.Crew {
		if p.Who.Human() {
			different[p.Needs.Hunger] = true
			if _, _, morale := p.Needs.Points(); morale != 70 || p.Needs.hungry() || p.Needs.tired() {
				t.Errorf("%+v", p)
			}
		}
		p.Needs = Needs{}
		if !reflect.DeepEqual(p, bare.Crew[i]) {
			t.Errorf("something else changed: %+v", p)
		}
	}
	if len(different) < 6 {
		t.Error("they would all eat together")
	}
}

// What a year does to the crew, as in the sandbox: nobody watches.
func TestAYearAboard(t *testing.T) {
	t.Parallel()
	world, _ := newWorld(1)
	meals, sleeps, morale, looks, someoneLow := 0, 0, 0, 0, false
	lives := fnv.New64a()
	const days, humans = 365, 12
	for tick := range days * TicksPerDay {
		var told []Event
		world, told = Step(world, Input{})
		for _, e := range told {
			switch e.Why {
			case ByHunger:
				meals++
			case ByFatigue:
				sleeps++
			}
		}
		if tick%TicksPerHour != 0 {
			continue
		}
		if tick%TicksPerDay == 0 {
			fmt.Fprint(lives, world.Random, world.LastSeq)
			for _, p := range world.Crew {
				fmt.Fprint(lives, p.At, p.Room, p.Task, p.Left, p.Since, p.Needs)
			}
		}
		low := 0
		for _, p := range world.Crew[:humans] {
			_, _, points := p.Needs.Points()
			morale += points
			looks++
			if points < Low {
				low++
			}
		}
		someoneLow = someoneLow || low > 0
		if low == humans {
			t.Fatal("all of them are low")
		}
	}
	perDay := func(n int) float64 { return float64(n) / days / humans }
	average := float64(morale) / float64(looks)
	t.Logf("per human and day: %.2f meals, %.2f sleeps; morale %.1f", perDay(meals), perDay(sleeps), average)
	if m := perDay(meals); m < 2.5 || m > 3.5 {
		t.Errorf("%.2f meals", m)
	}
	if s := perDay(sleeps); s < 0.9 || s > 1.1 {
		t.Errorf("%.2f sleeps", s)
	}
	if average < 60 || average > 90 || !someoneLow {
		t.Errorf("morale %.1f, someone low: %v", average, someoneLow)
	}
	// Taken before the deck could change: without works, nobody lives otherwise. A rule of the crew that changes gives
	// another digest.
	if digest := lives.Sum64(); digest != 0xb689ef28738f0e85 {
		t.Errorf("another life than before: %#x", digest)
	}
}

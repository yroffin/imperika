package domain

import (
	"reflect"
	"slices"
	"testing"
)

// sailing is a world without anyone aboard: only the ark moves, and a year goes by at once.
func sailing(seed uint64) World {
	return Moor(World{Lore: lore, Random: seed, Vigil: Vigil{Guards: true}, Deck: FirstDeck(), Target: FirstDeck()}, Site{HD110067, PlanetB}, PlanetC)
}

// sailingIn is the same in a system: the rules are those of both.
func sailingIn(system System, seed uint64) World {
	w := sailing(seed)
	w.System = system
	return w
}

func eachSystem(t *testing.T, test func(*testing.T, System)) {
	t.Helper()
	for _, system := range Systems {
		t.Run(systemID(system), func(t *testing.T) { test(t, system) })
	}
}

func voyages(told []Event) []Event {
	return slices.DeleteFunc(slices.Clone(told), func(e Event) bool { return e.Kind != ArkLeft && e.Kind != ArkArrived })
}

func TestTheArkStaysFiveDaysAndTravelsTwo(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		world, _ := newWorld(1)
		if world.UnderWay() || world.Voyage.To != PlanetB {
			t.Fatalf("a new world is beside planet b: %+v", world.Voyage)
		}
		world, told := live(sailingIn(system, 1), 14*TicksPerDay, alone)
		got := voyages(told)
		if len(got) != 4 {
			t.Fatalf("two voyages in two weeks: %+v", got)
		}
		for i, day := range []int64{5, 7, 12, 14} {
			kind := []EventKind{ArkLeft, ArkArrived}[i%2]
			if got[i].Tick != day*TicksPerDay || got[i].Kind != kind || got[i].Why != ByTime {
				t.Errorf("event %d: %+v", i, got[i])
			}
		}
		if got[0].Planet != "b" || got[1].Planet == "b" || got[2].Planet != got[1].Planet || got[3].Planet != planetID(system, world.Voyage.To) {
			t.Errorf("one leaves the planet one was beside: %+v", got)
		}
		if world.Before.To != world.Voyage.From || world.UnderWay() {
			t.Errorf("the two last voyages follow each other: %+v, %+v", world.Before, world.Voyage)
		}
	})
}

func TestAYearOfVoyages(t *testing.T) {
	t.Parallel()
	eachSystem(t, func(t *testing.T, system System) {
		for seed := range uint64(20) {
			world, told := live(sailingIn(system, seed), 365*TicksPerDay, alone)
			again, toldAgain := live(sailingIn(system, seed), 365*TicksPerDay, alone)
			if !reflect.DeepEqual(world, again) || !reflect.DeepEqual(told, toldAgain) {
				t.Fatal("the same seed must give the same voyages")
			}
			reached, arrivals := map[string]bool{}, 0
			last := ""
			for _, e := range voyages(told) {
				if e.Kind == ArkArrived {
					if e.Planet == last {
						t.Fatalf("seed %d: it went where it was", seed)
					}
					reached[e.Planet], last = true, e.Planet
					arrivals++
				}
			}
			if arrivals < 51 || arrivals > 53 || len(reached) != len(lore.Planets(system)) {
				t.Errorf("seed %d: %d arrivals, %d planets", seed, arrivals, len(reached))
			}
		}
	})
}

func TestEveryOtherPlanetIsAsLikely(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		counts := map[Planet]int{}
		for seed := range uint64(5000) {
			w := sailingIn(system, seed*7919)
			w.Tick = Mooring - 1
			w, _ = Step(w, Input{})
			counts[w.Voyage.To]++
		}
		for _, p := range lore.Planets(system) {
			if want := 5000 / (len(lore.Planets(system)) - 1); p == PlanetB && counts[p] != 0 || p != PlanetB && (counts[p] < want*85/100 || counts[p] > want*115/100) {
				t.Errorf("%d drawn %d times", p, counts[p])
			}
		}
	})
}

const (
	player = "p@example.com"
	// first names the first stop of a world: the departure that led to it.
	first = -Crossing
)

// ordered lives one tick with these orders, and gives the events of the ark.
func ordered(w World, orders ...Order) (World, []Event) {
	w, told := Step(w, Input{Orders: orders})
	return w, slices.DeleteFunc(told, func(e Event) bool { return e.Kind == DayBegan })
}

func TestAPlayerChoosesTheNextPlanet(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w, told := ordered(sailingIn(system, 1), Order{Kind: ChooseCourse, By: player, Planet: PlanetD, Stop: first})
		if want := []Event{{Seq: 1, Tick: 1, Kind: CourseChosen, Why: ByPlayer, By: player, Planet: "d", System: systemID(system)}}; w.Next != PlanetD || !reflect.DeepEqual(told, want) {
			t.Fatalf("%d, %+v", w.Next, told)
		}
		// Changed by another player: the last one wins, in a same tick too.
		w, told = ordered(w, Order{Kind: ChooseCourse, By: "other@example.com", Planet: 99, Stop: first}, Order{Kind: ChooseCourse, By: "other@example.com", Planet: PlanetC, Stop: first}, Order{Kind: ChooseCourse, By: "other@example.com", Planet: PlanetD, Stop: first}, Order{Kind: ChooseCourse, By: player, Planet: PlanetC, Stop: first})
		if w.Next != PlanetC || len(told) != 3 || told[0].By != "other@example.com" {
			t.Errorf("%d, %+v", w.Next, told)
		}
		lot := w.Random
		w, told = live(w, Mooring-3, alone)
		if w.Next != PlanetC || w.UnderWay() || len(voyages(told)) != 0 {
			t.Fatalf("a choice waits for the departure: %+v", w.Voyage)
		}
		w, told = ordered(w)
		if w.Voyage.To != PlanetC || w.Next != 0 || w.Random != lot || len(told) != 1 || told[0].Why != ByTime || told[0].By != "" {
			t.Errorf("due, it goes to the planet chosen, by no lot: %+v, %+v", w, told)
		}
	})
}

func TestAChoiceIsTakenBack(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w, _ := ordered(sailingIn(system, 1), Order{Kind: ChooseCourse, By: player, Planet: PlanetD, Stop: first})
		w, told := ordered(w, Order{Kind: DropCourse, By: player, Stop: first}, Order{Kind: DropCourse, By: player, Stop: first})
		if w.Next != 0 || len(told) != 1 || told[0].Kind != CourseDropped || told[0].Planet != "d" || told[0].By != player || told[0].Why != ByPlayer {
			t.Errorf("%d, %+v", w.Next, told)
		}
		free, _ := live(sailingIn(system, 1), Mooring, alone)
		if w, _ = live(w, Mooring-2, alone); w.Voyage != free.Voyage {
			t.Error("then chance draws as if nobody had chosen")
		}
	})
}

func TestDuringAVoyageTheChoiceIsForTheStopAfter(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w, _ := live(sailingIn(system, 1), Mooring+10, alone)
		under := w.Voyage
		w, _ = ordered(w, Order{Kind: ChooseCourse, By: player, Planet: under.From, Stop: w.Stop()})
		if w.Voyage != under || w.Next != under.From {
			t.Fatalf("%+v, %d", w.Voyage, w.Next)
		}
		if w, _ = live(w, int(under.Arrives-w.Tick)+Mooring, alone); w.Voyage.From != under.To || w.Voyage.To != under.From {
			t.Errorf("%+v", w.Voyage)
		}
	})
}

func TestWhatCannotBeChosenChangesNothing(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		chosen, _ := ordered(sailingIn(system, 1), Order{Kind: ChooseCourse, By: player, Planet: PlanetD, Stop: first})
		travels, _ := live(sailingIn(system, 1), Mooring+10, alone)
		for name, c := range map[string]struct {
			world World
			order Order
		}{
			"the same again":           {chosen, Order{Kind: ChooseCourse, By: player, Planet: PlanetD, Stop: first}},
			"where it is":              {chosen, Order{Kind: ChooseCourse, By: player, Planet: PlanetB, Stop: first}},
			"where it goes":            {travels, Order{Kind: ChooseCourse, By: player, Planet: travels.Voyage.To, Stop: travels.Stop()}},
			"no planet":                {chosen, Order{Kind: ChooseCourse, By: player, Planet: 0, Stop: first}},
			"an unknown planet":        {chosen, Order{Kind: ChooseCourse, By: player, Planet: 99, Stop: first}},
			"too late, already gone":   {travels, Order{Kind: ChooseCourse, By: player, Planet: PlanetB, Stop: first}},
			"taken back too late":      {travels, Order{Kind: DropCourse, By: player, Stop: first}},
			"leaving during a voyage":  {travels, Order{Kind: LeaveNow, By: player, Stop: travels.Stop()}},
			"leaving too soon":         {chosen, Order{Kind: LeaveNow, By: player, Planet: PlanetD, Stop: first}},
			"leaving without a choice": {sailingIn(system, 1), Order{Kind: LeaveNow, By: player, Stop: first}},
		} {
			want, _ := ordered(c.world)
			if got, told := ordered(c.world, c.order); !reflect.DeepEqual(got, want) || len(told) != 0 {
				t.Errorf("%s: %+v", name, told)
			}
		}
	})
}

func TestAPlayerLeavesAfterHalfAnHour(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w, _ := ordered(sailingIn(system, 1), Order{Kind: ChooseCourse, By: player, Planet: PlanetD, Stop: first})
		w, _ = live(w, Shortest-3, alone)
		if can, wait := w.Leaving(); Shortest != 30 || can != TooSoon || wait != 2 {
			t.Errorf("%s, %d", can, wait)
		}
		leave := Order{Kind: LeaveNow, By: player, Planet: PlanetD, Stop: first}
		if w, _ = ordered(w, leave); w.UnderWay() {
			t.Fatal("a minute too soon")
		}
		if other, told := ordered(w, Order{Kind: LeaveNow, By: player, Planet: PlanetC, Stop: first}); other.UnderWay() || len(told) != 0 {
			t.Error("the choice had changed: it must not leave for another planet")
		}
		w, told := ordered(w, leave, leave)
		want := []Event{{Seq: 2, Tick: Shortest, Kind: ArkLeft, Why: ByPlayer, By: player, Planet: "b", System: systemID(system)}}
		if w.Voyage != (Voyage{PlanetB, PlanetD, Shortest, Shortest + Crossing}) || w.Next != 0 || !reflect.DeepEqual(told, want) {
			t.Errorf("%+v, %+v", w.Voyage, told)
		}
		w, told = live(w, Crossing+Mooring, alone)
		if got := voyages(told); len(got) != 2 || got[0].Kind != ArkArrived || got[1].Tick != Shortest+Crossing+Mooring || got[1].Why != ByTime {
			t.Errorf("then all goes on as before: %+v", got)
		}
	})
}

func TestAPlayerLeavesWhateverTheVigil(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w := sailingIn(system, 1)
		w.Tick, w.Next = Shortest, PlanetC
		if w, _ = ordered(w, Order{Kind: LeaveNow, By: player, Planet: PlanetC, Stop: first}); !w.UnderWay() || !w.Vigil.Guards {
			t.Errorf("%+v, %+v", w.Voyage, w.Vigil)
		}
	})
}

func TestASystemHasItsPlanets(t *testing.T) {
	if got := lore.Planets(HD110067); !slices.Equal(got, Planets) || len(got) != 6 {
		t.Errorf("%v", got)
	}
	if got := sailingIn(HD136352, 1).Open(); !slices.Equal(got, []Planet{PlanetC, PlanetD}) {
		t.Errorf("the two others may be chosen: %v", got)
	}
	w := sailingIn(HD136352, 1)
	if after, told := ordered(w, Order{Kind: ChooseCourse, By: player, Planet: PlanetE, Stop: first}); after.Next != 0 || len(told) != 0 {
		t.Errorf("e is in the other system: %+v", told)
	}
	if world, _ := newWorld(1); world.System != HD110067 {
		t.Errorf("a new world is at %d", world.System)
	}
}

// Without players, the voyages of the first system are those there were before the second one.
func TestTheVoyagesAreThoseOfBefore(t *testing.T) {
	world, told := live(sailing(3), 365*TicksPerDay, alone)
	planets := ""
	for _, e := range voyages(told) {
		if e.Kind == ArkArrived {
			planets += e.Planet
		}
	}
	if want := "cfebdfbgdgefdcfecbcegfebfgcbfgefbgdcefcdbefgcegbebfe"; planets != want || world.Random != 2541360246100669511 {
		t.Errorf("%s, %d", planets, world.Random)
	}
}

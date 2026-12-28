package domain

import (
	"reflect"
	"slices"
	"testing"
)

// sailing is a world without anyone aboard: only the ark moves, and a year goes by at once.
func sailing(seed uint64) World {
	return Moor(World{Random: seed, Vigil: Vigil{Guards: true}, Deck: FirstDeck()})
}

func voyages(told []Event) []Event {
	return slices.DeleteFunc(slices.Clone(told), func(e Event) bool { return e.Kind != ArkLeft && e.Kind != ArkArrived })
}

func TestTheArkStaysFiveDaysAndTravelsTwo(t *testing.T) {
	world, _ := NewWorld(1)
	if world.UnderWay() || world.Voyage.To != PlanetB {
		t.Fatalf("a new world is beside planet b: %+v", world.Voyage)
	}
	world, told := live(sailing(1), 14*TicksPerDay, alone)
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
	if got[0].Planet != PlanetB || got[1].Planet == PlanetB || got[2].Planet != got[1].Planet || got[3].Planet != world.Voyage.To {
		t.Errorf("one leaves the planet one was beside: %+v", got)
	}
	if world.Before.To != world.Voyage.From || world.UnderWay() {
		t.Errorf("the two last voyages follow each other: %+v, %+v", world.Before, world.Voyage)
	}
}

func TestAYearOfVoyages(t *testing.T) {
	for seed := range uint64(20) {
		world, told := live(sailing(seed), 365*TicksPerDay, alone)
		again, toldAgain := live(sailing(seed), 365*TicksPerDay, alone)
		if !reflect.DeepEqual(world, again) || !reflect.DeepEqual(told, toldAgain) {
			t.Fatal("the same seed must give the same voyages")
		}
		reached, arrivals := map[Planet]bool{}, 0
		var last Planet
		for _, e := range voyages(told) {
			if e.Kind == ArkArrived {
				if e.Planet == last {
					t.Fatalf("seed %d: it went where it was", seed)
				}
				reached[e.Planet], last = true, e.Planet
				arrivals++
			}
		}
		if arrivals < 51 || arrivals > 53 || len(reached) != len(Planets) {
			t.Errorf("seed %d: %d arrivals, %d planets", seed, arrivals, len(reached))
		}
	}
}

func TestEveryOtherPlanetIsAsLikely(t *testing.T) {
	counts := map[Planet]int{}
	for seed := range uint64(5000) {
		w := sailing(seed * 7919)
		w.Tick = Mooring - 1
		w, _ = Step(w, Input{})
		counts[w.Voyage.To]++
	}
	for _, p := range Planets {
		if want := 1000; p == PlanetB && counts[p] != 0 || p != PlanetB && (counts[p] < want*85/100 || counts[p] > want*115/100) {
			t.Errorf("%s drawn %d times", p, counts[p])
		}
	}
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
	w, told := ordered(sailing(1), Order{ChooseCourse, player, PlanetE, first, ""})
	if want := []Event{{Seq: 1, Tick: 1, Kind: CourseChosen, Why: ByPlayer, By: player, Planet: PlanetE}}; w.Next != PlanetE || !reflect.DeepEqual(told, want) {
		t.Fatalf("%q, %+v", w.Next, told)
	}
	// Changed by another player: the last one wins, in a same tick too.
	w, told = ordered(w, Order{ChooseCourse, "other@example.com", PlanetC, first, ""}, Order{ChooseCourse, player, PlanetG, first, ""})
	if w.Next != PlanetG || len(told) != 2 || told[0].By != "other@example.com" {
		t.Errorf("%q, %+v", w.Next, told)
	}
	lot := w.Random
	w, told = live(w, Mooring-3, alone)
	if w.Next != PlanetG || w.UnderWay() || len(voyages(told)) != 0 {
		t.Fatalf("a choice waits for the departure: %+v", w.Voyage)
	}
	w, told = ordered(w)
	if w.Voyage.To != PlanetG || w.Next != "" || w.Random != lot || len(told) != 1 || told[0].Why != ByTime || told[0].By != "" {
		t.Errorf("due, it goes to the planet chosen, by no lot: %+v, %+v", w, told)
	}
}

func TestAChoiceIsTakenBack(t *testing.T) {
	w, _ := ordered(sailing(1), Order{ChooseCourse, player, PlanetE, first, ""})
	w, told := ordered(w, Order{DropCourse, player, "", first, ""}, Order{DropCourse, player, "", first, ""})
	if w.Next != "" || len(told) != 1 || told[0].Kind != CourseDropped || told[0].Planet != PlanetE || told[0].By != player || told[0].Why != ByPlayer {
		t.Errorf("%q, %+v", w.Next, told)
	}
	free, _ := live(sailing(1), Mooring, alone)
	if w, _ = live(w, Mooring-2, alone); w.Voyage != free.Voyage {
		t.Error("then chance draws as if nobody had chosen")
	}
}

func TestDuringAVoyageTheChoiceIsForTheStopAfter(t *testing.T) {
	w, _ := live(sailing(1), Mooring+10, alone)
	under := w.Voyage
	w, _ = ordered(w, Order{ChooseCourse, player, under.From, w.Stop(), ""})
	if w.Voyage != under || w.Next != under.From {
		t.Fatalf("%+v, %q", w.Voyage, w.Next)
	}
	if w, _ = live(w, int(under.Arrives-w.Tick)+Mooring, alone); w.Voyage.From != under.To || w.Voyage.To != under.From {
		t.Errorf("%+v", w.Voyage)
	}
}

func TestWhatCannotBeChosenChangesNothing(t *testing.T) {
	chosen, _ := ordered(sailing(1), Order{ChooseCourse, player, PlanetE, first, ""})
	travels, _ := live(sailing(1), Mooring+10, alone)
	for name, c := range map[string]struct {
		world World
		order Order
	}{
		"the same again":           {chosen, Order{ChooseCourse, player, PlanetE, first, ""}},
		"where it is":              {chosen, Order{ChooseCourse, player, PlanetB, first, ""}},
		"where it goes":            {travels, Order{ChooseCourse, player, travels.Voyage.To, travels.Stop(), ""}},
		"no planet":                {chosen, Order{ChooseCourse, player, "", first, ""}},
		"an unknown planet":        {chosen, Order{ChooseCourse, player, "z", first, ""}},
		"too late, already gone":   {travels, Order{ChooseCourse, player, PlanetB, first, ""}},
		"taken back too late":      {travels, Order{DropCourse, player, "", first, ""}},
		"leaving during a voyage":  {travels, Order{LeaveNow, player, "", travels.Stop(), ""}},
		"leaving too soon":         {chosen, Order{LeaveNow, player, PlanetE, first, ""}},
		"leaving without a choice": {sailing(1), Order{LeaveNow, player, "", first, ""}},
	} {
		want, _ := ordered(c.world)
		if got, told := ordered(c.world, c.order); !reflect.DeepEqual(got, want) || len(told) != 0 {
			t.Errorf("%s: %+v", name, told)
		}
	}
}

func TestAPlayerLeavesAfterHalfAnHour(t *testing.T) {
	w, _ := ordered(sailing(1), Order{ChooseCourse, player, PlanetE, first, ""})
	w, _ = live(w, Shortest-3, alone)
	if can, wait := w.Leaving(); Shortest != 30 || can != TooSoon || wait != 2 {
		t.Errorf("%s, %d", can, wait)
	}
	leave := Order{LeaveNow, player, PlanetE, first, ""}
	if w, _ = ordered(w, leave); w.UnderWay() {
		t.Fatal("a minute too soon")
	}
	if other, told := ordered(w, Order{LeaveNow, player, PlanetC, first, ""}); other.UnderWay() || len(told) != 0 {
		t.Error("the choice had changed: it must not leave for another planet")
	}
	w, told := ordered(w, leave, leave)
	want := []Event{{Seq: 2, Tick: Shortest, Kind: ArkLeft, Why: ByPlayer, By: player, Planet: PlanetB}}
	if w.Voyage != (Voyage{PlanetB, PlanetE, Shortest, Shortest + Crossing}) || w.Next != "" || !reflect.DeepEqual(told, want) {
		t.Errorf("%+v, %+v", w.Voyage, told)
	}
	w, told = live(w, Crossing+Mooring, alone)
	if got := voyages(told); len(got) != 2 || got[0].Kind != ArkArrived || got[1].Tick != Shortest+Crossing+Mooring || got[1].Why != ByTime {
		t.Errorf("then all goes on as before: %+v", got)
	}
}

func TestAPlayerLeavesWhateverTheVigil(t *testing.T) {
	w := sailing(1)
	w.Tick, w.Next = Shortest, PlanetC
	if w, _ = ordered(w, Order{LeaveNow, player, PlanetC, first, ""}); !w.UnderWay() || !w.Vigil.Guards {
		t.Errorf("%+v, %+v", w.Voyage, w.Vigil)
	}
}

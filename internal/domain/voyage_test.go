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

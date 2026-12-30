package domain

import (
	"reflect"
	"slices"
	"testing"
)

// waiting gives the one line of a kind, false without it. No kind is told twice.
func waiting(t *testing.T, w World, kind Undecided) (Decision, bool) {
	t.Helper()
	var found []Decision
	for _, d := range w.ToDecide() {
		if d.Kind == kind {
			found = append(found, d)
		}
	}
	if len(found) > 1 {
		t.Fatalf("%s is told %d times", kind, len(found))
	}
	return append(found, Decision{})[0], len(found) == 1
}

func waits(t *testing.T, w World, kind Undecided) bool {
	t.Helper()
	_, some := waiting(t, w, kind)
	return some
}

func TestTheNextCourseWaitsForAChoice(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		world := sailingIn(system, 1)
		if got := world.ToDecide(); !reflect.DeepEqual(got, []Decision{{Kind: NextCourse, Count: 1}}) {
			t.Fatalf("got %+v", got)
		}
		chosen, _ := ordered(world, choose(world, PlanetC))
		if waits(t, chosen, NextCourse) {
			t.Error("it is chosen")
		}
		if back, _ := ordered(chosen, Order{Kind: DropCourse, By: player, Stop: chosen.Stop()}); !waits(t, back, NextCourse) {
			t.Error("the choice is taken back")
		}
		jumps, _ := ordered(world, jump(world))
		if waits(t, jumps, NextCourse) {
			t.Error("a jump is asked for")
		}
		if off, _ := ordered(jumps, callOff(jumps)); !waits(t, off, NextCourse) {
			t.Error("the jump is called off")
		}
		if world.Tick = world.Departs() - 1; !waits(t, world, NextCourse) {
			t.Error("until the departure")
		}
		if world, _ = ordered(world); !world.UnderWay() || waits(t, world, NextCourse) {
			t.Error("the ark is on its way")
		}
	})
}

func TestAWorldToSearchWaitsForAChoice(t *testing.T) {
	other := Thing{Capsule, Cell{15, 6}, NoWay}
	world := besideForgotten(t, aCapsule, other)
	first := world.Capsules[0].At
	if got, _ := waiting(t, world, WorldToSearch); got != (Decision{Kind: WorldToSearch, Count: 1, At: first, Planet: PlanetD}) {
		t.Fatalf("got %+v", got)
	}
	away, _ := Step(world, Input{})
	if !away.Capsules[0].Away() || !waits(t, away, WorldToSearch) {
		t.Error("one that is away may search at its next trip")
	}
	asked, _ := Step(world, Input{Orders: []Order{searchOrder(other)}})
	if waits(t, asked, WorldToSearch) {
		t.Error("another one is asked to")
	}
	if done, _ := lived(t, asked, 1000, func(w World) bool { return w.Knows(plastic) }); waits(t, done, WorldToSearch) {
		t.Error("it is searched")
	}
	stopped, _ := Step(world, Input{Orders: []Order{capsuleOrder(StopCapsule, aCapsule), capsuleOrder(StopCapsule, other)}})
	if !waits(t, stopped, WorldToSearch) {
		t.Error("one that is stopped goes for a search")
	}
	elsewhere := besideForgotten(t, aCapsule)
	if elsewhere.Voyage.To = PlanetC; waits(t, elsewhere, WorldToSearch) {
		t.Error("nobody lived there")
	}
	if waits(t, besideForgotten(t), WorldToSearch) {
		t.Error("there is no capsule")
	}
	// The first one is to be taken away: the other could do it.
	target := sketched(t, FirstDeck(), puts(aReserve, other)...)
	leaving, _ := orderMarks(world, target, padOf(other))
	if got, _ := waiting(t, leaving, WorldToSearch); got.At != other.At {
		t.Errorf("got %+v", got)
	}
}

// A search that would never begin is not proposed.
func TestAWorldIsNotToSearchWhenItIsTooLate(t *testing.T) {
	world := besideForgotten(t, aCapsule)
	at := func(tick int64) World {
		world := world
		world.Tick = tick
		return world
	}
	last := world.Departs() - firstTrip - 1
	if !waits(t, at(last), WorldToSearch) || waits(t, at(last+1), WorldToSearch) {
		t.Error("it is proposed as long as a capsule would be back")
	}
	// The one that is away needs to come back first.
	away, _ := Step(at(last-1), Input{})
	if !away.Capsules[0].Away() || waits(t, away, WorldToSearch) {
		t.Errorf("got %+v", away.Capsules[0])
	}
	if jumps, _ := Step(world, Input{Orders: []Order{jump(world)}}); !jumps.Held() || waits(t, jumps, WorldToSearch) {
		t.Error("the ark is about to jump")
	}
	leaves, _ := Step(world, Input{Orders: []Order{choose(world, PlanetG)}})
	leaves.Tick = leaves.Voyage.Arrives + Shortest
	if leaves, _ = Step(leaves, Input{Orders: []Order{{Kind: LeaveNow, By: player, Planet: PlanetG, Stop: leaves.Stop()}}}); !leaves.Parting.Asked || waits(t, leaves, WorldToSearch) {
		t.Errorf("the ark is about to leave: %+v", leaves.Parting)
	}
}

func TestPrintersWithoutARecipeWaitForAChoice(t *testing.T) {
	other := Thing{Printer, Cell{8, 10}, Starboard}
	world := shop(t, 1, aReserve, aPrinter, other)
	first := world.Printers[0].At
	if got, _ := waiting(t, world, NoRecipeSet); got != (Decision{Kind: NoRecipeSet, Count: 2, At: first}) {
		t.Fatalf("got %+v", got)
	}
	last := world.Printers[1]
	thing, _ := world.Deck.thingOn(last.At)
	zone := FirstDeck().Under(thing.At)
	one, _ := Step(world, sets(SteelRecipe, first))
	if got, _ := waiting(t, one, NoRecipeSet); got != (Decision{Kind: NoRecipeSet, Count: 1, At: last.At, Zone: zone}) {
		t.Errorf("got %+v, in %s", got, zone)
	}
	if none, _ := Step(one, Input{Orders: []Order{studies(thing)}}); waits(t, none, NoRecipeSet) {
		t.Error("the other one studies")
	}
	// One that ends its last cube is still at work.
	world = shop(t, 1, aReserve, aPrinter)
	world.Stock = kept(map[Material]int{IronOre: 8, Coal: 8})
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 500, func(w World) bool { return w.Printers[0].Making != 0 })
	if world, _ = Step(world, sets(0, aPrinter.At)); waits(t, world, NoRecipeSet) {
		t.Error("it is at work")
	}
	lived(t, world, 100, func(w World) bool { return waits(t, w, NoRecipeSet) })
	// Nothing is asked for one to be taken away.
	world = shop(t, 1, aReserve, aPrinter)
	if world.Target = FirstDeck(); waits(t, world, NoRecipeSet) {
		t.Error("it goes")
	}
}

// A thing has no floor: its zone is the one of most of the cells beside it.
func TestTheZoneOfAThing(t *testing.T) {
	thing := Thing{Printer, Cell{8, 32}, Bow}
	for name, c := range map[string]struct {
		strokes []Gesture
		want    Place
	}{
		"inside a zone":       {nil, Engines},
		"with another beside": {[]Gesture{draws(Brig, Cell{12, 30}, Cell{14, 38})}, Engines},
		"mostly in another":   {[]Gesture{draws(Brig, Cell{7, 31}, Cell{14, 38})}, Brig},
		"on bare floor":       {[]Gesture{draws(Corridor, Cell{7, 31}, Cell{14, 38})}, Corridor},
	} {
		if got := sketched(t, FirstDeck(), append(c.strokes, puts(thing)...)...).zone(thing); got != c.want {
			t.Errorf("%s: got %s", name, got)
		}
	}
}

func TestPrintersThatStudyWaitForAGoal(t *testing.T) {
	other := Thing{Printer, Cell{8, 10}, Starboard}
	world := shop(t, 1, aReserve, aPrinter, other)
	if waits(t, world, NoGoalSet) {
		t.Error("nobody studies")
	}
	world, _ = Step(world, orders(studies(aPrinter), studies(other)))
	if got, _ := waiting(t, world, NoGoalSet); got != (Decision{Kind: NoGoalSet, Count: 2}) {
		t.Errorf("got %+v", got)
	}
	aimed, _ := Step(world, orders(goal(Tools)))
	if waits(t, aimed, NoGoalSet) {
		t.Error("there is a goal")
	}
	if again, _ := Step(aimed, orders(Order{Kind: DropGoal, By: player})); !waits(t, again, NoGoalSet) {
		t.Error("the goal is taken back")
	}
}

func TestAGoalWaitsForAPrinter(t *testing.T) {
	world := shop(t, 1, aReserve, aPrinter)
	if waits(t, world, NobodyStudies) {
		t.Error("there is no goal")
	}
	world, _ = Step(world, orders(goal(Hold)))
	if got, _ := waiting(t, world, NobodyStudies); got != (Decision{Kind: NobodyStudies, Count: 1, Technology: Hold}) {
		t.Errorf("the goal is told, not what is studied before it: %+v", got)
	}
	if set, _ := Step(world, orders(studies(aPrinter))); waits(t, set, NobodyStudies) {
		t.Error("a printer studies")
	} else if set.Target = FirstDeck(); !waits(t, set, NobodyStudies) {
		t.Error("the only one that studies is to be taken away")
	}
	// All that is left waits for a software: no printer could do anything.
	if stuck, _ := Step(world, orders(goal(FastPrinting))); stuck.Goal != FastPrinting || waits(t, stuck, NobodyStudies) {
		t.Errorf("got %+v", stuck.ToDecide())
	}
}

func TestTheChoicesAreInTheirOrder(t *testing.T) {
	idle, scholar := Thing{Printer, Cell{8, 10}, Starboard}, Thing{Printer, Cell{16, 10}, Starboard}
	world := besideForgotten(t, aCapsule)
	for _, thing := range []Thing{idle, scholar} {
		world.Deck = sketched(t, world.Deck, puts(thing)...)
	}
	world.Target = world.Deck
	kinds := func(w World) (kinds []Undecided) {
		for _, d := range w.ToDecide() {
			kinds = append(kinds, d.Kind)
		}
		return kinds
	}
	world, _ = Step(world, Input{})
	world, _ = Step(world, orders(studies(scholar)))
	if got := kinds(world); !slices.Equal(got, Undecideds[:4]) {
		t.Errorf("got %v", got)
	}
	world, _ = Step(world, orders(goal(Tools), sets(0, scholar.At).Orders[0]))
	if got := kinds(world); !slices.Equal(got, []Undecided{NextCourse, WorldToSearch, NoRecipeSet, NobodyStudies}) {
		t.Errorf("got %v", got)
	}
}

func BenchmarkToDecide(b *testing.B) {
	world, _ := NewWorld(lore, 1)
	for x := 4; x < 36; x += 8 {
		for z := 32; z < 44; z += 6 {
			world.Printers = append(world.Printers, PrinterAt{At: Cell{x, z}})
			world.Target.Things = append(world.Target.Things, Thing{Printer, Cell{x, z}, Bow})
		}
	}
	world.Deck.Things = world.Target.Things
	b.ReportAllocs()
	for b.Loop() {
		world.ToDecide()
	}
}

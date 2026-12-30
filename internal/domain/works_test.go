package domain

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

// orderWorks lives a tick with a target ordered.
func orderWorks(w World, target Deck) (World, []Event) {
	return Step(w, Input{Orders: []Order{{Kind: OrderWorks, By: player, Target: target}}})
}

func only(told []Event, kind EventKind) []Event {
	return slices.DeleteFunc(slices.Clone(told), func(e Event) bool { return e.Kind != kind })
}

// finished lives until the deck is its target, checking at each tick what no works may do. It gives the ticks it took.
func finished(t *testing.T, w World, most int) (World, []Event, int) {
	t.Helper()
	var events []Event
	for tick := range most {
		if w.Deck.same(w.Target) {
			return w, events, tick
		}
		next, told := Step(w, Input{})
		checkWorks(t, w, next)
		w, events = next, append(events, told...)
	}
	t.Fatalf("after %d ticks, %d cells are left: %+v", most, Cells(w.Deck.Differs(w.Target)), w.Deck.Differs(w.Target))
	return w, nil, 0
}

func checkWorks(t *testing.T, was, now World) {
	t.Helper()
	opened := false // or closed: a zone made changes no way
	changes := was.Deck.Differs(now.Deck)
	for _, s := range changes {
		for x := s.X; x < s.X+s.Long; x++ {
			c := Cell{x, s.Z}
			before := was.Deck.Under(c)
			opened = opened || before.Walkable() != s.As.Walkable()
			if before != Corridor && s.As != Corridor {
				t.Fatalf("tick %d: %s made over %s at %+v", now.Tick, s.As, before, c)
			}
			if slices.Contains(fixed, before) || slices.Contains(fixed, s.As) {
				t.Fatalf("tick %d: %s became %s at %+v", now.Tick, before, s.As, c)
			}
			for _, p := range was.Crew {
				if p.At == c {
					t.Fatalf("tick %d: the floor changed under %+v", now.Tick, p)
				}
			}
		}
	}
	if opened && len(now.Deck.cutOff()) > 0 {
		t.Fatalf("tick %d: the floor is in pieces: %+v", now.Tick, now.Deck.cutOff())
	}
	if len(changes) > 0 || !slices.Equal(was.Deck.Things, now.Deck.Things) {
		checkThings(t, now)
	}
	checkCubes(t, was, now)
	sites, stops := map[Cell]bool{}, map[Cell]bool{}
	for _, p := range now.Crew {
		if !now.Deck.Under(p.At).Walkable() || stops[p.stop()] && p.Task != Carries {
			t.Fatalf("tick %d: %+v is not alone on a floor", now.Tick, p)
		}
		stops[p.stop()] = stops[p.stop()] || p.Task != Carries // robots may wait for each other before a printer
		if slices.ContainsFunc(p.Path, func(c Cell) bool { return !now.Deck.Under(c).Walkable() }) {
			t.Fatalf("tick %d: the way of %+v goes through a wall", now.Tick, p)
		}
		if p.Doing() != Walks && p.Room != now.Deck.Under(p.At) {
			t.Fatalf("tick %d: %+v is on %s", now.Tick, p, now.Deck.Under(p.At))
		}
		if p.Task == Carries {
			if p.Who.Human() || p.Making != "" || p.Site != (Cell{}) && far(p.stop(), p.Site) != 1 || p.Site == (Cell{}) && p.Load == 0 {
				t.Fatalf("tick %d: %+v carries nothing from nowhere", now.Tick, p)
			}
			continue
		}
		if p.Load != 0 || p.Trip != (Trip{}) {
			t.Fatalf("tick %d: %+v has a cube, and does something else", now.Tick, p)
		}
		if p.Task != Works {
			if p.Making != "" || p.Site != (Cell{}) {
				t.Fatalf("tick %d: %+v has a site", now.Tick, p)
			}
			continue
		}
		if sites[p.Site] || far(p.stop(), p.Site) != 1 || p.Walking() != (p.Room == "") {
			t.Fatalf("tick %d: %+v is not beside a site of their own", now.Tick, p)
		}
		sites[p.Site] = true
	}
	for i, p := range now.Crew {
		if sites[p.stop()] && p.Task != Carries && was.Crew[i].stop() != p.stop() {
			t.Fatalf("tick %d: %+v is sent on the site of someone", now.Tick, p)
		}
	}
}

// checkThings holds what is always true of the things of a deck: each has some cells, and each cell is of one.
func checkThings(t *testing.T, now World) {
	t.Helper()
	cells := now.Deck.cells(Occupied)
	for i, one := range now.Deck.Things {
		if slices.ContainsFunc(now.Deck.Things[:i], func(other Thing) bool { return one.touches(other.At, other.to()) }) {
			t.Fatalf("tick %d: a thing over another: %+v", now.Tick, now.Deck.Things)
		}
		if !slices.ContainsFunc(cells, one.has) {
			t.Fatalf("tick %d: nothing is left of %+v", now.Tick, one)
		}
	}
	if slices.ContainsFunc(cells, func(c Cell) bool { _, there := now.Deck.thingOn(c); return !there }) {
		t.Fatalf("tick %d: a cell of no thing: %+v", now.Tick, now.Deck.Things)
	}
}

// lounge is the first deck with a common room in the infirmary.
func lounge() Deck { return paint(FirstDeck(), Common, Cell{50, 32}, Cell{59, 41}) }

func TestATargetIsReachedAndTold(t *testing.T) {
	world, _ := newWorld(1)
	world, told := orderWorks(world, lounge())
	if want := (Event{Seq: 2, Tick: 1, Kind: WorksOrdered, Why: ByPlayer, By: player, Target: lounge(), Cells: 100}); len(told) == 0 || !reflect.DeepEqual(told[0], want) {
		t.Fatalf("got %+v", told)
	}
	if !reflect.DeepEqual(world.Deck, FirstDeck()) {
		t.Error("an order changes the target, never the deck")
	}
	// The same again says nothing, and changes nothing.
	again, told := orderWorks(world, lounge())
	same, _ := Step(world, Input{})
	if len(only(told, WorksOrdered)) != 0 || !reflect.DeepEqual(again, same) {
		t.Errorf("the same target again: %+v", told)
	}
	world, told, ticks := finished(t, world, 1000)
	t.Logf("reached in %d ticks", ticks)
	done, taken := only(told, WorksDone), only(told, WorkTaken)
	if len(done) != 1 || done[0].Why != ByWorks || done[0].By != "" || done[0].Tick != world.Tick {
		t.Errorf("the end: %+v", done)
	}
	if len(taken) == 0 || len(taken) > 60 || taken[0].Why != ByWorks || taken[0].Who == (Who{}) {
		t.Errorf("who goes to work is told once, not for each cell: %d, %+v", len(taken), taken)
	}
	if !reflect.DeepEqual(world.Deck, lounge()) {
		t.Error("the deck is not the target")
	}
	world, told = live(world, 1000, alone)
	if len(only(told, WorkTaken))+len(only(told, WorksDone)) != 0 || slices.ContainsFunc(world.Crew, func(p Person) bool { return p.Task == Works }) {
		t.Errorf("there is nothing left to do")
	}
}

func TestTheLastTargetWins(t *testing.T) {
	world, _ := newWorld(2)
	brig := paint(FirstDeck(), Brig, Cell{45, 21}, Cell{54, 26})
	world, told := Step(world, Input{Orders: []Order{{Kind: OrderWorks, By: player, Target: lounge()}, {Kind: OrderWorks, By: "other@example.com", Target: brig}}})
	if both := only(told, WorksOrdered); len(both) != 2 || both[0].Cells != 100 || both[1].Cells != 160 || both[1].By != "other@example.com" {
		t.Fatalf("got %+v", both)
	}
	if world, _, _ = finished(t, world, 1000); !reflect.DeepEqual(world.Deck, brig) {
		t.Error("nothing of the first order may be left")
	}
	// Changed in the middle, for the deck of before: what was made is taken away.
	world, _ = orderWorks(world, FirstDeck())
	world, _ = live(world, 40, alone)
	left := Cells(world.Deck.Differs(world.Target))
	if left == 0 || left == 60 {
		t.Fatalf("not in the middle: %d cells left", left)
	}
	world, _ = orderWorks(world, brig)
	if world, _, _ = finished(t, world, 1000); !reflect.DeepEqual(world.Deck, brig) {
		t.Error("the way back is a target like another")
	}
}

// An order for the deck as it is stops the works, and who was on their way looks again.
func TestWorksNoLongerNeededStop(t *testing.T) {
	world, _ := newWorld(3)
	world, _ = orderWorks(world, lounge())
	busy := func(p Person) bool { return p.Task == Works }
	walks := func(p Person) bool { return busy(p) && p.Walking() }
	for !slices.ContainsFunc(world.Crew, walks) || !slices.ContainsFunc(world.Crew, func(p Person) bool { return busy(p) && !p.Walking() }) {
		world, _ = Step(world, Input{})
	}
	was := world
	world, told := orderWorks(world, world.Deck)
	if done := only(told, WorksDone); len(done) != 1 || done[0].Tick != world.Tick || slices.ContainsFunc(world.Crew, busy) {
		t.Errorf("the works go on: %+v", told)
	}
	for i, p := range world.Crew {
		if busy(was.Crew[i]) && (p.At != was.Crew[i].At || p.Since != world.Tick) {
			t.Errorf("from %+v to %+v", was.Crew[i], p)
		}
	}
	// Another zone wanted on the same cells: what is taken away still is, what is made stops.
	deck := FirstDeck().with(Cell{40, 24}, Common)
	worker := Person{Who: Who{Robot: 1}, At: Cell{41, 24}, Room: Corridor, Task: Works, Site: Cell{40, 24}, Making: Common, Left: 3}
	w := World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: deck, Crew: []Person{worker}}
	if next, _ := Step(w, Input{}); next.Crew[0].Left != 2 {
		t.Errorf("it goes on: %+v", next.Crew[0])
	}
	w.Target = FirstDeck().with(Cell{40, 24}, Brig)
	if next, told := Step(w, Input{}); next.Crew[0].Making != Brig || next.Crew[0].Left != MakeLasts || len(told) != 0 {
		t.Errorf("it starts again: %+v, %+v", next.Crew[0], told)
	}
	w.Deck, w.Crew[0].Making = deck, ""
	if next, _ := Step(w, Input{}); next.Crew[0].Making != "" || next.Crew[0].Left != 2 {
		t.Errorf("what is there goes, whatever comes: %+v", next.Crew[0])
	}
}

// One cell at a time: 2 ticks to take away, 4 to make, and never one over another.
func TestAZoneGoesThroughTheBareFloor(t *testing.T) {
	site := Cell{10, 10}
	w := quiet(Person{Who: Who{Robot: 1}, Room: Dormitory})
	w.Crew[0].At, w.Crew[0].Left = Cell{11, 10}, 1
	w.Target = w.Deck.with(site, Greenhouse)
	want := []Place{Dormitory, Dormitory, Corridor, Corridor, Corridor, Corridor, Greenhouse}
	for tick, place := range want {
		var told []Event
		w, told = Step(w, Input{})
		if got := w.Deck.Under(site); got != place {
			t.Fatalf("tick %d: %s, not %s", tick+1, got, place)
		}
		if tick < len(want)-1 && (w.Crew[0].Doing() != Works || w.Crew[0].Site != site || w.Crew[0].At != (Cell{11, 10})) {
			t.Fatalf("tick %d: %+v", tick+1, w.Crew[0])
		}
		if taken := len(only(told, WorkTaken)); taken != map[bool]int{true: 1}[tick == 0] {
			t.Errorf("tick %d: %+v", tick+1, told)
		}
	}
	if p := w.Crew[0]; p.Task != "" || !p.Walking() || p.Site != (Cell{}) {
		t.Errorf("then they go to a room: %+v", p)
	}
}

func TestTheWholeOfTwoRoomsIsExchanged(t *testing.T) {
	t.Parallel()
	target := FirstDeck()
	for _, c := range target.cells(Greenhouse) {
		target = target.with(c, Dormitory)
	}
	for _, c := range FirstDeck().cells(Dormitory) {
		target = target.with(c, Greenhouse)
	}
	for seed := range uint64(3) {
		world, _ := newWorld(seed)
		world, _ = live(world, 1500, alone) // some eat, some sleep
		world, _ = orderWorks(world, target)
		_, _, ticks := finished(t, world, 3000)
		t.Logf("in %d ticks", ticks)
	}
}

// lot draws whole numbers from 0, under n, apart from the chance of the world.
func lot(seed uint64) func(n int) int {
	return func(n int) int {
		value, next := Draw(seed)
		seed = next
		return int(value * float64(n))
	}
}

// anyTarget draws strokes on the target of a world until they give another one to live on.
func anyTarget(t *testing.T, w World, draw func(n int) int) Deck {
	t.Helper()
	for {
		target := w.Target
		for range draw(4) { // one of three has a place
			floor := target.cells(Zones[draw(len(Zones))])
			if len(floor) == 0 {
				continue
			}
			thing := Thing{Reserve, floor[draw(len(floor))], NoWay}
			if draw(2) == 0 {
				thing.Kind, thing.Way = Printer, Ways[1+draw(4)]
			}
			if target.has(thing.to()) {
				target, _ = target.place(thing)
			}
		}
		var strokes []Stroke
		for range 1 + draw(8) {
			s := anyStroke(draw)
			s.To = Cell{min(s.To.X, s.From.X+25), min(s.To.Z, s.From.Z+15)} // or most of them would be refused
			if s.As == Door {
				// On a wall, or none would ever fit.
				walls := w.Target.cells(Wall)
				if len(walls) == 0 {
					continue
				}
				s.From = walls[draw(len(walls))]
				s.To = s.From
			}
			strokes = append(strokes, s)
		}
		target, _, err := target.Draw(strokes)
		if err != nil {
			t.Fatal(err)
		}
		if _, refused := w.Refuses(target); !refused && !target.same(w.Target) {
			return target
		}
	}
}

// Targets drawn by chance, one in three changed on the way: all are reached, and nothing happens that must not.
func TestAnyTargetIsReached(t *testing.T) {
	t.Parallel()
	for seed := range uint64(2) {
		world, _ := newWorld(seed)
		draw, longest, reached, walls, doors, things := lot(seed+4), 0, 0, 0, 0, 0
		for tries := range 30 {
			target := anyTarget(t, world, draw)
			walls, doors, things = max(walls, target.Count(Wall)), max(doors, target.Count(Door)), max(things, len(target.Things))
			world, _ = orderWorks(world, target)
			if !world.Target.same(target) || world.Target.Count(Hull) != 456 || world.Target.Count(Void) != FirstDeck().Count(Void) {
				t.Fatal("an order was not taken as it was")
			}
			if tries%3 == 0 {
				for range 1 + draw(200) {
					next, _ := Step(world, Input{})
					checkWorks(t, world, next)
					world = next
				}
				continue
			}
			var ticks int
			world, _, ticks = finished(t, world, 5000)
			longest, reached = max(longest, ticks), reached+1
		}
		t.Logf("%d reached, the longest in %d ticks, with up to %d cells of wall, %d of door and %d things", reached, longest, walls, doors, things)
		if things < 3 {
			t.Error("hardly any thing was placed")
		}
		if _, refused := world.Deck.Refuses(36); refused {
			t.Error("the deck is not one to live on")
		}
	}
}

// A year with an order each day, and recipes chosen by chance: nobody is ever in a wall, nor cut off, needs are seen to, and
// only the recipes change the number of cubes, see checkCubes.
// It is four lives of 92 days side by side, since a single one cannot be shared between cores. The limits of time are measured in other
// packages, which `make check-go` runs before this one.
func TestAYearOfWorks(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint64{1, 2, 3, 4} {
		t.Run(fmt.Sprintf("seed %d", seed), func(t *testing.T) {
			t.Parallel()
			aSeasonOfWorks(t, seed)
		})
	}
}

func aSeasonOfWorks(t *testing.T, seed uint64) {
	const days = 92
	world, _ := newWorld(seed)
	world.Stock = kept(map[Material]int{IronOre: 1_000_000, Coal: 1_000_000})
	draw, did := lot(seed), make([]map[Activity]int, len(world.Crew))
	for i := range did {
		did[i] = map[Activity]int{}
	}
	for day := range days {
		world, _ = orderWorks(world, anyTarget(t, world, draw))
		for range TicksPerDay - 1 {
			in := Input{}
			if len(world.Printers) > 0 && draw(100) == 0 {
				in = sets([]RecipeKind{SteelRecipe, SteelRecipe, 0}[draw(3)], world.Printers[draw(len(world.Printers))].At)
			}
			next, _ := Step(world, in)
			checkWorks(t, world, next)
			world = next
			for i, p := range world.Crew {
				did[i][p.Doing()]++
			}
		}
		if !world.Deck.same(world.Target) {
			t.Fatalf("day %d: the target is not reached: %+v", day, world.Deck.Differs(world.Target))
		}
	}
	for i, p := range world.Crew {
		meals, sleeps := float64(did[i][Eats])/MealLasts/days, float64(did[i][Sleeps])/SleepLasts/days
		if did[i][Works] == 0 || p.Who.Human() && (meals < 2.5 || sleeps < 0.8) {
			t.Errorf("%+v: %.2f meals and %.2f sleeps a day, %d ticks at work", p.Who, meals, sleeps, did[i][Works])
		}
	}
	t.Logf("%d cubes of steel", world.Stock[Steel])
	if world.Stock[Steel] < 250 {
		t.Error("the printers did nothing")
	}
}

// A wall takes 15 ticks to go and 30 to come, a door too, and one never comes over the other.
func TestAWallBecomesADoor(t *testing.T) {
	site := Cell{39, 10}
	for _, c := range []struct{ was, is Place }{{Wall, Door}, {Door, Wall}, {Dormitory, Wall}, {Wall, Greenhouse}} {
		w := quiet(Person{Who: Who{Robot: 1}, Room: Dormitory})
		w.Deck = w.Deck.with(site, c.was).with(Cell{39, 12}, Door) // another way, or the wall would wait
		w.Target = w.Deck.with(site, c.is)
		w.Crew[0].At, w.Crew[0].Left = Cell{38, 10}, 1
		got := map[Place]int{}
		for w.Deck.Under(site) != c.is {
			next, _ := Step(w, Input{})
			checkWorks(t, w, next)
			got[w.Deck.Under(site)]++
			w = next
			if got[Corridor] > 100 {
				t.Fatalf("%s never comes: %+v", c.is, w.Crew[0])
			}
		}
		away, made := 15, 30
		if c.was == Dormitory {
			away = AwayLasts
		}
		if c.is == Greenhouse {
			made = MakeLasts
		}
		if got[c.was] != away+1 || got[Corridor] != made { // the first tick is the one of the choice
			t.Errorf("from %s to %s: %v", c.was, c.is, got)
		}
	}
}

// A wall waits for who passes, then those whose way went through it walk around it, from the same tick.
func TestAWallWaitsAndTurnsPeopleAway(t *testing.T) {
	site := Cell{40, 24}
	path := func(from, to int) (cells []Cell) {
		for x := from; x >= to; x-- {
			cells = append(cells, Cell{x, 24})
		}
		return cells
	}
	w := World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: FirstDeck().with(site, Wall), Crew: []Person{
		{Who: Who{Robot: 1}, At: Cell{40, 25}, Room: Corridor, Task: Works, Site: site, Making: Wall, Left: 1},
		{Who: Who{Robot: 2}, At: site, Room: Dormitory, Path: path(39, 20)},
		{Who: Who{Robot: 3}, At: Cell{47, 24}, Room: Dormitory, Path: path(46, 21)},
	}}
	w, _ = Step(w, Input{})
	if w.Deck.Under(site) != Corridor || w.Crew[0].Left != 1 || w.Crew[2].At != (Cell{43, 24}) {
		t.Fatalf("someone is on the cell: %+v", w.Crew)
	}
	w, _ = Step(w, Input{})
	if p := w.Crew[2]; w.Deck.Under(site) != Wall || slices.Contains(p.Path, site) || slices.Contains(p.Walked, site) || len(p.Walked) != CellsPerTick || p.stop() != (Cell{21, 24}) {
		t.Errorf("free: the wall is there, and they go around it to the same cell: %+v", p)
	}
	for w.Crew[2].Walking() {
		w, _ = Step(w, Input{})
	}
	if w.Crew[2].At != (Cell{21, 24}) {
		t.Errorf("got %+v", w.Crew[2])
	}
}

// Two gaps are left between the two halves of a room: only one is closed, and the second waits for the door to come.
func TestAWallNeverClosesTheLastWay(t *testing.T) {
	deck, _, _ := FirstDeck().Draw([]Stroke{{Wall, Cell{20, 29}, Cell{20, 45}}, {Corridor, Cell{20, 33}, Cell{20, 33}}, {Corridor, Cell{20, 40}, Cell{20, 40}}})
	target, _, _ := deck.Draw([]Stroke{{Wall, Cell{20, 29}, Cell{20, 45}}, {Door, Cell{20, 36}, Cell{20, 36}}})
	robot := func(number, x, z int) Person {
		return Person{Who: Who{Robot: number}, At: Cell{x, z}, Room: Engines, Left: 1}
	}
	w := World{Lore: lore, System: HD110067, Deck: deck, Target: target, Crew: []Person{robot(1, 19, 33), robot(2, 19, 40)}}
	w, _ = Step(w, Input{})
	if a, b := w.Crew[0], w.Crew[1]; a.Making != Wall || a.Site != (Cell{20, 33}) || b.Making == Wall || b.Task != Works {
		t.Fatalf("both close a gap: %+v, %+v", a, b)
	}
	w, _, _ = finished(t, w, 2000)
	if !w.Deck.same(target) {
		t.Error("it is not the target")
	}
}

// Who sleeps where a wall is to come goes to the end, and the wall waits.
func TestAWallWaitsForWhoSleeps(t *testing.T) {
	w := quiet(human("A", Dormitory, 0, 0, 70), Person{Who: Who{Robot: 1}, Room: Greenhouse})
	at := w.Crew[0].At
	w.Crew[0].Task, w.Crew[0].Left, w.Crew[1].Left = Sleeps, 300, 1
	w.Target = w.Deck.with(at, Wall)
	for range 299 {
		next, _ := Step(w, Input{})
		checkWorks(t, w, next)
		if w = next; w.Crew[0].At != at || w.Deck.Under(at) == Wall {
			t.Fatalf("got %+v", w.Crew[0])
		}
	}
	if w, _, _ = finished(t, w, 1000); w.Deck.Under(at) != Wall {
		t.Error("it comes once they are up")
	}
}

// Under the Vigil, on the way and during a jump, whether someone watches or not.
func TestWorksGoOnWhateverTheArkDoes(t *testing.T) {
	still, _ := newWorld(5)
	jumps, _ := ordered(still, jump(still))
	jumps, _ = live(jumps, 25, alone) // it begins 5 ticks later, and lasts 30
	sails, _ := live(still, Mooring, alone)
	lifted, _ := Step(still, Input{Watched: true, Orders: []Order{{Kind: LiftVigil, By: "a@example.com"}}})
	if !still.Vigil.Guards || lifted.Vigil.Guards || !sails.UnderWay() || !jumps.Held() {
		t.Fatal("wrong worlds")
	}
	for name, world := range map[string]World{"guarded": still, "alone": lifted, "on the way": sails, "during a jump": jumps} {
		world, _ = orderWorks(world, lounge())
		world, told, _ := finished(t, world, 1000)
		if !world.Deck.same(lounge()) || len(world.Crew) != 36 || len(only(told, JumpBegan))+len(only(told, JumpEnded)) != map[string]int{"during a jump": 2}[name] {
			t.Errorf("%s: not done, or not then", name)
		}
	}
}

func TestWhoIsOnACellToBeChangedLeavesIt(t *testing.T) {
	at := Cell{10, 10}
	stands := func(number int, at Cell) Person {
		return Person{Who: Who{Robot: number}, At: at, Room: Dormitory, Left: 1_000_000}
	}
	w := World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: FirstDeck().with(at, Common), Crew: []Person{stands(1, at), stands(2, Cell{12, 10})}}
	next, told := Step(w, Input{})
	if p := next.Crew[0]; len(told) != 1 || told[0].Kind != WorkTaken || !p.Walking() || p.Site != at || next.Crew[1].Left != 999_999 {
		t.Errorf("a free stay ends at once, and no other one: they step aside and change their own cell: %+v, %+v", told, p)
	}
	// With nowhere to work from, they go to another room, for the works.
	w.Crew = append(w.Crew, stands(3, Cell{11, 10}), stands(4, Cell{9, 10}), stands(5, Cell{10, 9}), stands(6, Cell{10, 11}))
	next, told = Step(w, Input{})
	if got := chosen(told); len(told) != 1 || len(got) != 1 || got[0].Why != ByWorks || got[0].Who.Robot != 1 || !next.Crew[0].Walking() {
		t.Errorf("got %+v", told)
	}

	// Who eats or sleeps goes to the end, then leaves the cell.
	for task, want := range map[Activity]int{Eats: MealLasts, Sleeps: SleepLasts} {
		room := map[Activity]Place{Eats: Greenhouse, Sleeps: Dormitory}[task]
		w := quiet(human("A", room, 0, 0, 70))
		w.Crew[0].Task, w.Crew[0].Left = task, want
		at := w.Crew[0].At
		w.Target = w.Deck.with(at, Common)
		ticks := 0
		for w.Crew[0].At == at {
			w, _ = Step(w, Input{})
			if ticks++; ticks > want+100 {
				t.Fatalf("%s: they never leave: %+v", task, w.Crew[0])
			}
		}
		if ticks <= want || ticks > want+2 {
			t.Errorf("%s: left after %d ticks, not %d", task, ticks, want)
		}
	}
}

// To stop somewhere, a cell that is not to be changed comes first.
func TestNobodyIsSentOnACellToBeChanged(t *testing.T) {
	w := quiet(human("A", Corridor, Hungry, 0, 70))
	w.Crew[0].At, w.Crew[0].Left = Cell{40, 24}, 1
	w.Target = w.Deck
	garden := w.Deck.cells(Greenhouse)
	for _, c := range garden[:len(garden)-2] {
		w.Target = w.Target.with(c, Common)
	}
	next, told := Step(w, Input{})
	if got := chosen(told); len(got) != 1 || got[0].Why != ByHunger || !slices.Contains(garden[len(garden)-2:], next.Crew[0].stop()) {
		t.Errorf("sent to %+v: %+v", next.Crew[0].stop(), told)
	}
	// There is no other: they go all the same, for a need does not wait for the works, but never on a site.
	site := garden[len(garden)-1]
	w.Target = w.Target.with(garden[len(garden)-2], Common).with(site, Common)
	for robot, c := range garden[:len(garden)-1] {
		if robot != 7 {
			w.Crew = append(w.Crew, Person{Who: Who{Robot: robot + 1}, At: c, Room: Greenhouse, Task: Sleeps, Left: 1000})
		}
	}
	w.Crew = append(w.Crew, Person{Who: Who{Robot: 2000}, At: Cell{site.X, site.Z + 1}, Room: Wall, Task: Works, Site: site, Left: 1000})
	next, _ = Step(w, Input{})
	if next.Crew[0].stop() != garden[7] {
		t.Errorf("sent to %+v, not to %+v", next.Crew[0].stop(), garden[7])
	}
	// Hungry in the right room, on a cell to be changed: they eat on another one.
	w = quiet(human("A", Greenhouse, Hungry, 0, 70))
	w.Target = w.Deck.with(w.Crew[0].At, Common)
	next, told = Step(w, Input{})
	if got := chosen(told); len(got) != 1 || got[0].Room != Greenhouse || !next.Crew[0].Walking() || next.differs(next.Crew[0].stop()) {
		t.Errorf("got %+v, %+v", next.Crew[0], told)
	}
}

func (w World) differs(c Cell) bool { return w.Target.Under(c) != w.Deck.Under(c) }

// The room they are in is the one under their feet: a dormitory made around who works is no place to leave.
func TestTheRoomIsReadFromTheFloor(t *testing.T) {
	w := quiet(human("A", Dormitory, 0, Tired, 70))
	at := w.Crew[0].At
	w.Crew[0].Room, w.Crew[0].Task, w.Crew[0].Left = Corridor, Works, 1
	w.Crew[0].Site, w.Crew[0].Making = Cell{at.X, at.Z + 1}, Common
	w.Deck = w.Deck.with(w.Crew[0].Site, Corridor)
	w.Target = w.Deck.with(w.Crew[0].Site, Common)
	w, _ = Step(w, Input{})
	if p := w.Crew[0]; p.Walking() || p.Task != Sleeps || p.Room != Dormitory || p.At != at {
		t.Errorf("tired, their work done, they sleep where they are: %+v", p)
	}
}

func TestAWorkWaitsForWhoIsOnTheCell(t *testing.T) {
	site := Cell{40, 24}
	w := World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: FirstDeck().with(site, Common), Crew: []Person{
		{Who: Who{Robot: 1}, At: Cell{41, 24}, Room: Corridor, Task: Works, Site: site, Making: Common, Left: 1},
		{Who: Who{Robot: 2}, At: site, Room: Dormitory, Path: []Cell{{39, 24}, {38, 24}, {37, 24}, {36, 24}, {35, 24}, {34, 24}}},
	}}
	w, _ = Step(w, Input{})
	if w.Deck.Under(site) != Corridor || w.Crew[0].Task != Works || w.Crew[0].Left != 1 {
		t.Errorf("the floor changed under who passes, or the work is lost: %+v", w.Crew[0])
	}
	w, told := Step(w, Input{})
	if w.Deck.Under(site) != Common || len(only(told, WorksDone)) != 1 {
		t.Errorf("it is free: the cell must change, %+v", told)
	}
}

// Needs, then company, then the works, then a room.
func TestWhatComesBeforeTheWorks(t *testing.T) {
	for name, c := range map[string]struct {
		who  Person
		want Cause
	}{
		"hungry": {human("A", Dormitory, Hungry, 0, 70), ByHunger},
		"tired":  {human("A", Greenhouse, 0, Tired, 70), ByFatigue},
		"lonely": {human("A", Dormitory, 0, 0, 30), ByMorale},
		"well":   {human("A", Dormitory, 0, 0, 70), ByWorks},
		"robot":  {Person{Who: Who{Robot: 1}, Room: Dormitory}, ByWorks},
	} {
		w := quiet(c.who, human("B", Engines, 0, 0, 70), human("C", Engines, 0, 0, 70))
		w.Target = lounge()
		w.Crew[0].Left = 1
		w.Crew[0].Needs.Lonely = name == "lonely"
		next, told := Step(w, Input{})
		kind := RoomChosen
		if c.want == ByWorks {
			kind = WorkTaken
		}
		if len(told) != 1 || told[0].Kind != kind || told[0].Why != c.want || (next.Crew[0].Task == Works) != (c.want == ByWorks) {
			t.Errorf("%s: %+v, %+v", name, told, next.Crew[0])
		}
	}
}

func TestTheNearestWorkComesFirst(t *testing.T) {
	near, further := Cell{30, 24}, Cell{60, 24}
	target := FirstDeck().with(near, Common).with(further, Common)
	robot := func(number, x int) Person {
		return Person{Who: Who{Robot: number}, At: Cell{x, 24}, Room: Corridor, Left: 1}
	}
	w := World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: target, Crew: []Person{robot(1, 40), robot(2, 41), robot(3, 42)}}
	w, told := Step(w, Input{})
	if a, b, c := w.Crew[0], w.Crew[1], w.Crew[2]; a.Site != near || a.stop() != (Cell{31, 24}) || b.Site != further || c.Task == Works {
		t.Errorf("one per cell, the nearest: %+v, %+v, %+v", a, b, c)
	}
	if len(only(told, WorkTaken)) != 2 {
		t.Errorf("got %+v", told)
	}
	// By the steps to walk, not as the crow flies: 2 cells away behind a wall, it is further than 12 in the same room.
	w = World{Lore: lore, System: HD110067, Deck: FirstDeck(), Target: FirstDeck().with(Cell{40, 5}, Common).with(Cell{26, 5}, Common), Crew: []Person{{Who: Who{Robot: 1}, At: Cell{38, 5}, Room: Dormitory, Left: 1}}}
	if w, _ = Step(w, Input{}); w.Crew[0].Site != (Cell{26, 5}) {
		t.Errorf("through a wall: %+v", w.Crew[0])
	}
}

// Who works neither gains nor loses morale, and is nobody's company.
func TestWhoWorksIsNoCompany(t *testing.T) {
	w := quiet(human("A", Dormitory, 0, 0, 50), human("B", Dormitory, 0, 0, 50))
	site := Cell{w.Crew[1].At.X, w.Crew[1].At.Z + 1}
	w.Target = w.Deck.with(site, Common)
	w.Crew[1].Task, w.Crew[1].Site, w.Crew[1].Left = Works, site, 1000
	next, _ := Step(w, Input{})
	if next.Crew[0].Needs.Morale != w.Crew[0].Needs.Morale+Alone || next.Crew[1].Needs.Morale != w.Crew[1].Needs.Morale {
		t.Errorf("got %+v and %+v", next.Crew[0].Needs, next.Crew[1].Needs)
	}
	if next.Crew[1].Needs.Hunger != HungerAwake || next.Crew[1].Needs.Fatigue != FatigueAwake {
		t.Errorf("working makes hungry and tired as the rest: %+v", next.Crew[1].Needs)
	}
}

// A low morale does not wait for company in the way, nor on a cell to be changed.
func TestTheLonelyDoNotStopTheWorks(t *testing.T) {
	low := human("A", Dormitory, 0, 0, 30)
	low.Needs.Lonely = true
	other := human("B", Dormitory, 0, 0, 70)
	w := quiet(low, other)
	w.Crew[1].Task, w.Crew[1].Left = "", 1_000_000
	w.Target = w.Deck.with(w.Crew[0].At, Common)
	next, told := Step(w, Input{})
	if got := chosen(told); len(got) != 1 || got[0].Why != ByMorale || got[0].Room != Dormitory || next.differs(next.Crew[0].stop()) {
		t.Errorf("another cell with their company: %+v, %+v", got, next.Crew[0])
	}
	// In the corridor, once their work is done, with nobody to be with.
	w = quiet(low)
	w.Crew[0].At, w.Crew[0].Room, w.Crew[0].Left = Cell{40, 24}, Corridor, 1
	if next, told := Step(w, Input{}); !next.Crew[0].Walking() || len(chosen(told)) != 1 || chosen(told)[0].Why != ByTime {
		t.Errorf("nobody waits in the corridor: %+v, %+v", next.Crew[0], told)
	}
}

func TestACommonZoneIsARoomAndABrigIsNot(t *testing.T) {
	// Both in the open, across the only way between the two sides of the ship.
	deck := paint(paint(FirstDeck(), Common, Cell{36, 20}, Cell{43, 23}), Brig, Cell{36, 24}, Cell{43, 27})
	if _, refused := deck.Refuses(36); refused || !FirstDeck().MayBecome(deck) {
		t.Fatal("a room needs no wall")
	}
	world, _ := newWorld(6)
	world.Deck, world.Target = deck, deck
	humans, machines, through := false, false, 0
	for range 5000 {
		var told []Event
		world, told = Step(world, Input{})
		for _, e := range chosen(told) {
			if e.Room == Brig {
				t.Fatalf("someone goes to the brig: %+v", e)
			}
			if e.Room == Common {
				humans, machines = humans || e.Who.Human(), machines || !e.Who.Human()
			}
		}
		for _, p := range world.Crew {
			for _, cell := range p.Walked {
				if deck.Under(cell) == Brig {
					through++
				}
			}
			if p.Walking() && world.Tick-p.Since > 60 {
				t.Fatalf("someone is blocked: %+v", p)
			}
		}
	}
	if !humans || !machines || through == 0 {
		t.Errorf("chosen by humans %v, by robots %v, %d steps through the brig", humans, machines, through)
	}
	// Not all of the rooms are needed to board: one without cells is never drawn.
	bare := paint(FirstDeck(), Corridor, Cell{40, 29}, Cell{77, 45})
	world = Board(World{Lore: lore, Random: 1, Deck: bare, Target: bare})
	world, told := live(world, 2000, alone)
	if bare.Count(Infirmary) != 0 || len(world.Crew) != 36 || slices.ContainsFunc(told, func(e Event) bool { return e.Room == Infirmary || e.Room == Common }) {
		t.Error("someone lives in a room that is not there")
	}
}

// A room full of people is not drawn: there is another one.
func TestAFullRoomIsNotChosen(t *testing.T) {
	deck, _ := ParseDeck("DGE")
	for seed := range uint64(20) {
		w := World{Lore: lore, Random: seed, Deck: deck, Target: deck, Crew: []Person{{Who: Who{Robot: 1}, Room: Dormitory, Left: 1},
			{Who: Who{Robot: 2}, At: Cell{1, 0}, Room: Greenhouse, Left: 1000}}}
		if _, told := Step(w, Input{}); len(told) != 1 || told[0].Room != Engines {
			t.Fatalf("got %+v", told)
		}
	}
}

func BenchmarkWorks(b *testing.B) {
	target := paint(paint(FirstDeck(), Greenhouse, Cell{2, 2}, Cell{38, 18}), Dormitory, Cell{40, 2}, Cell{77, 18})
	first, _ := newWorld(1)
	first, _ = live(first, 1500, alone)
	world, _ := orderWorks(first, target)
	for b.Loop() {
		if world.Deck.same(world.Target) {
			world, _ = orderWorks(first, target)
		}
		world, _ = Step(world, Input{})
	}
}

// Rooms cut into 12 by walls, each with its door.
func BenchmarkWalls(b *testing.B) {
	var strokes []Stroke
	for _, x := range []int{10, 20, 30, 48, 58, 68} {
		strokes = append(strokes, Stroke{Wall, Cell{x, 2}, Cell{x, 45}})
	}
	for _, x := range []int{10, 20, 30, 48, 58, 68} {
		strokes = append(strokes, Stroke{Door, Cell{x, 10}, Cell{x, 10}}, Stroke{Door, Cell{x, 36}, Cell{x, 36}}, Stroke{Door, Cell{x, 24}, Cell{x, 24}})
	}
	target, refusal, err := FirstDeck().Draw(strokes)
	if _, refused := target.Refuses(36); refused || err != nil || refusal.Why != "" {
		b.Fatal("not a target")
	}
	first, _ := newWorld(1)
	first, _ = live(first, 1500, alone)
	world, _ := orderWorks(first, target)
	turns := 0
	for b.Loop() {
		if world.Deck.same(world.Target) {
			world, _ = orderWorks(first, target)
			turns++
		}
		world, _ = Step(world, Input{})
	}
	b.ReportMetric(float64(b.N)/float64(turns+1), "ticks/works")
}

// What is inside a thing or a thick wall to be made goes first: with the cells around made, nobody could get to it.
func TestNothingIsLeftInside(t *testing.T) {
	t.Parallel()
	first := FirstDeck()
	walled := sketched(t, first, draws(Wall, Cell{31, 22}, Cell{32, 22}), draws(Wall, Cell{31, 23}, Cell{32, 23}))
	reserve := sketched(t, first, puts(Thing{Reserve, Cell{30, 21}, NoWay})...)
	block := first
	for z := 21; z <= 25; z++ {
		block = sketched(t, block, draws(Wall, Cell{29, z}, Cell{34, z}))
	}
	for name, c := range map[string]struct{ from, to Deck }{
		"a wall in a reserve": {walled, reserve}, "a reserve in a wall": {reserve, block},
	} {
		for seed := range uint64(30) {
			world, _ := newWorld(seed)
			world.Deck, world.Target = c.from, c.from
			for i := range world.Crew {
				world.Crew[i].At, world.Crew[i].Path = Cell{40 + i%10, 32 + i/10}, nil
				world.Crew[i].Room, world.Crew[i].Left = Infirmary, 1
			}
			world, _ = orderWorks(world, c.to)
			if !world.Target.same(c.to) {
				t.Fatalf("%s: refused", name)
			}
			finished(t, world, 3000)
		}
	}
}

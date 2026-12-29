package domain

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

// checkCubes holds what is always true of the cubes: only a recipe, a trial and a capsule that comes back change their number, nothing holds too many, and nobody sets
// out for what is not there.
func checkCubes(t *testing.T, was, now World) {
	t.Helper()
	total := func(w World, m Material) int {
		stock, printers, capsules, robots := w.Aboard(m)
		return stock + printers + capsules + robots
	}
	came := map[Material]int{} // and what ended recipes gave, but for what they took
	for _, c := range was.Capsules {
		if c.Away() && now.Tick >= c.Back() {
			came[c.Of] += c.Loaded(now.Tick)
		}
	}
	for _, p := range was.Printers {
		if p.busy() && now.Tick >= p.Ends {
			came[lore.Recipes[p.Making].Gives]++ // nothing, for a trial
			for _, m := range append(slices.Clone(lore.Recipes[p.Making].Takes), lore.Technologies[p.Trying].Takes...) {
				came[m]--
			}
		}
	}
	for m := range Material(len(now.Stock)) {
		if m > 0 && total(was, m)+came[m] != total(now, m) {
			t.Fatalf("tick %d: %s was lost, or came from nowhere: %v, %v", now.Tick, lore.Materials[m].ID, was.Stock, now.Stock)
		}
	}
	if slices.ContainsFunc(now.Stock, func(n int) bool { return n < 0 }) {
		t.Fatalf("tick %d: stock %v", now.Tick, now.Stock)
	}
	at := turn{World: now, studied: now.Studied()}
	for m := range Material(len(now.Stock)) {
		if at.left(m) < 0 {
			t.Fatalf("tick %d: too many robots for the %s", now.Tick, lore.Materials[m].ID)
		}
	}
	checkCapsules(t, now)
	for _, p := range now.Printers {
		if !now.Deck.whole(now.thingOf(p)) {
			t.Fatalf("tick %d: a printer in pieces holds %+v", now.Tick, p)
		}
		for side, pile := range p.Inputs {
			coming := at.claimed(Trip{Printer: p.At, Side: side, Supply: true})
			if pile.Cubes < 0 || pile.Cubes+coming > MostCubes || (pile.Cubes == 0) != (pile.Of == 0) || at.claimed(Trip{Printer: p.At, Side: side}) > pile.Cubes+1 {
				t.Fatalf("tick %d: %d cubes on their way to %+v", now.Tick, coming, pile)
			}
		}
		for _, front := range now.thingOf(p).fronts() {
			if !now.Deck.open(front) {
				t.Fatalf("tick %d: nobody can use %+v", now.Tick, p)
			}
		}
	}
}

// kept is a stock with these cubes, and none of the rest.
func kept(cubes map[Material]int) Stock {
	stock := make(Stock, len(lore.Materials))
	for m, n := range cubes {
		stock[m] = n
	}
	return stock
}

// shop is a world with a reserve and some printers, built at once.
func shop(t *testing.T, seed uint64, things ...Thing) World {
	t.Helper()
	world, _ := newWorld(seed)
	world.Deck = sketched(t, world.Deck, puts(things...)...)
	world.Target = world.Deck
	for i := range world.Crew { // nobody inside
		world.Crew[i].At, world.Crew[i].Path = Cell{5 + i%30, 32 + i/30*2}, nil
		world.Crew[i].Room = Engines
	}
	world, _ = Step(world, Input{})
	return world
}

func sets(kind RecipeKind, at ...Cell) Input {
	var in Input
	for _, c := range at {
		in.Orders = append(in.Orders, Order{Kind: SetRecipe, By: player, At: c, Recipe: kind})
	}
	return in
}

// lived goes on until something is true, checking each tick.
func lived(t *testing.T, w World, most int, until func(World) bool) (World, []Event) {
	t.Helper()
	var events []Event
	for range most {
		if until(w) {
			return w, events
		}
		next, told := Step(w, Input{})
		checkWorks(t, w, next)
		w, events = next, append(events, told...)
	}
	t.Fatalf("not after %d ticks: %+v, stock %v", most, w.Printers, w.Stock)
	return w, nil
}

func TestAPrinterMakesAllTheSteelThereIs(t *testing.T) {
	world := shop(t, 1, aReserve, aPrinter)
	if len(world.Printers) != 1 || world.Printers[0].Recipe != 0 || world.Crew[20].Task == Carries {
		t.Fatalf("a new printer has no recipe: %+v", world.Printers)
	}
	quiet, told := lived(t, world, 300, func(w World) bool { return w.Tick == world.Tick+200 })
	if len(only(told, CarryingTaken))+len(only(told, PrinterStopped)) != 0 || !quiet.Printers[0].empty() {
		t.Error("without a recipe, nothing is carried nor told")
	}
	world, told = Step(world, sets(SteelRecipe, aPrinter.At))
	if got := only(told, RecipeSet); len(got) != 1 || got[0].By != player || got[0].At != aPrinter.At || got[0].Recipe != "steel" {
		t.Errorf("got %+v", told)
	}
	start := world.Tick
	world, told = lived(t, world, 3000, func(w World) bool { return w.Stock[Steel] == 32 })
	t.Logf("32 cubes of steel in %d ticks", world.Tick-start)
	if !slices.Equal(world.Stock, kept(map[Material]int{Steel: 32})) || world.Tick-start < 32*30 || world.Tick-start > 32*30+200 {
		t.Errorf("after %d ticks: %v", world.Tick-start, world.Stock)
	}
	if began := only(told, PrinterBegan); len(began) != 1 || began[0].Recipe != "steel" {
		t.Errorf("told once, and not for each cube: %+v", began)
	}
	if len(only(told, PrinterStopped)) != 0 {
		t.Error("it stopped before its end")
	}
	_, told = lived(t, world, 1000, func(w World) bool { return w.Tick == world.Tick+900 })
	if stopped := only(told, PrinterStopped); len(stopped) != 1 || stopped[0].Why != ByLack || stopped[0].Material != "iron_ore" {
		t.Errorf("got %+v", stopped)
	}
	if does, lacked := world.Printing(world.Printers[0]); does != Lacks || lacked != IronOre {
		t.Errorf("%s, %d", does, lacked)
	}
}

// Without robots, nothing takes the steel away.
func TestAFullOutputTakesNothingMore(t *testing.T) {
	world := shop(t, 1, aReserve, aPrinter)
	robots := world.Crew[12:]
	world.Crew = world.Crew[:12:12]
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	fill := func(w World) World {
		w.Printers = slices.Clone(w.Printers)
		w.Printers[0].Inputs[0], w.Printers[0].Inputs[1] = Pile{IronOre, 4}, Pile{Coal, 4}
		return w
	}
	world = fill(world)
	world, _ = live(world, 125, alone)
	if world.Printers[0].made() != 4 || world.Printers[0].Inputs[0].Cubes != 0 {
		t.Fatalf("got %+v", world.Printers[0])
	}
	world = fill(world)
	full := world.Printers[0]
	world, told := live(world, TicksPerDay, alone)
	p := world.Printers[0]
	if p.Inputs != full.Inputs || p.Output != full.Output || p.Making != 0 {
		t.Errorf("after a day: %+v", p)
	}
	if stopped := only(told, PrinterStopped); len(stopped) != 1 || stopped[0].Why != ByFull || stopped[0].Tick-p.Still != StillFor {
		t.Errorf("got %+v", stopped)
	}
	if does, _ := world.Printing(p); does != Full {
		t.Errorf("it is %s", does)
	}
	world.Crew = append(world.Crew, robots...)
	_, told = lived(t, world, 400, func(w World) bool { return w.Printers[0].Making != 0 })
	if len(only(told, PrinterBegan)) != 1 {
		t.Error("it begins again by itself, and it is told")
	}
}

// What a cube takes may come after the turn of the printer: the time left counts from there, down to the tick when the cube is made.
func TestTheTimeLeftBeforeACube(t *testing.T) {
	world := shop(t, 1, aReserve, aPrinter)
	world.Crew = world.Crew[:12:12]
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world.Printers = slices.Clone(world.Printers)
	world.Printers[0].Inputs[0], world.Printers[0].Inputs[1] = Pile{IronOre, 2}, Pile{Coal, 2}
	for left := 31; left > 0; left-- {
		p := world.Printers[0]
		if does, _ := world.Printing(p); does != Prints || world.Left(p) != left || p.made() != 0 {
			t.Fatalf("%d ticks before: %s, %d left, %+v", left, does, world.Left(p), p)
		}
		world, _ = Step(world, Input{})
	}
	if p := world.Printers[0]; p.made() != 1 || world.Left(p) != 30 {
		t.Errorf("it is made, and the next one begins: %+v", p)
	}
}

// A wait of 59 ticks is not a stop, one of 60 is: neither it nor what follows is told.
func TestAShortWaitIsNotTold(t *testing.T) {
	for _, wait := range []int{StillFor - 1, StillFor} {
		world := shop(t, 1, aReserve, aPrinter)
		world.Crew = world.Crew[:12:12] // nobody carries
		world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
		fill := func(w World) World {
			w.Printers = slices.Clone(w.Printers)
			w.Printers[0].Inputs[0], w.Printers[0].Inputs[1] = Pile{IronOre, 1}, Pile{Coal, 1}
			return w
		}
		world, told := live(fill(world), 1, alone)
		for world.Printers[0].Making != 0 {
			var more []Event
			world, more = Step(world, Input{})
			told = append(told, more...)
		}
		if len(only(told, PrinterBegan)) != 1 {
			t.Fatalf("got %+v", told)
		}
		world, told = live(world, wait, alone)
		world, more := live(fill(world), 1, alone)
		told = append(told, more...)
		stops := map[bool]int{true: 1}[wait == StillFor]
		if world.Printers[0].Making == 0 || len(only(told, PrinterStopped)) != stops || len(only(told, PrinterBegan)) != stops {
			t.Errorf("after %d ticks: %+v", wait, told)
		}
	}
}

// Taking and putting last a tick each, from the cell beside, and there is one cube at a time.
func TestACubeIsTakenAndPutInATick(t *testing.T) {
	world := shop(t, 1, aReserve, aPrinter)
	robot := world.Crew[len(world.Crew)-1]
	robot.Left = 1
	world.Crew = []Person{robot}
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	taken, put := 0, 0
	for range 400 {
		next, _ := Step(world, Input{})
		checkWorks(t, world, next)
		was, p := world.Crew[0], next.Crew[0]
		if was.Load != p.Load {
			if was.Walking() || next.Tick-was.Since != 1 {
				t.Fatalf("tick %d: not a tick after it came: %+v", next.Tick, was)
			}
			if p.Load != 0 {
				taken++
			} else {
				put++
			}
		}
		world = next
	}
	if taken < 5 || taken-put < 0 || taken-put > 1 {
		t.Errorf("%d cubes taken, %d put", taken, put)
	}
}

// 24 robots and four places at each input: checkCubes holds the limit at each tick.
func TestNobodySetsOutForAFullInput(t *testing.T) {
	world := shop(t, 2, aReserve, aPrinter)
	world.Stock = kept(map[Material]int{IronOre: 100, Coal: 100})
	for i := range world.Crew {
		world.Crew[i].Left = 1
	}
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	most := 0
	for range 300 {
		next, _ := Step(world, Input{})
		checkWorks(t, world, next)
		world = next
		coming := 0
		for _, p := range world.Crew {
			if p.Trip.Supply {
				coming++
			}
		}
		most = max(most, coming)
	}
	if most != 8 {
		t.Errorf("%d robots at most for 8 places", most)
	}
}

// Another recipe, or none: the cube being made ends, and what is left goes back to the stock.
func TestARecipeTakenAway(t *testing.T) {
	world := shop(t, 3, aReserve, aPrinter)
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 500, func(w World) bool { return w.Printers[0].Making != 0 && w.Printers[0].Inputs[0].Cubes > 1 })
	world, told := Step(world, sets(0, aPrinter.At))
	if got := only(told, RecipeDropped); len(got) != 1 || got[0].Recipe != "steel" || world.Printers[0].Making == 0 {
		t.Fatalf("got %+v", told)
	}
	made, _ := lived(t, world, 500, func(w World) bool {
		return w.Printers[0].empty() && w.Stock[IronOre] == w.Stock[Coal] && w.Stock[IronOre]+w.Stock[Steel] == 32
	})
	if made.Stock[Steel] == 0 {
		t.Error("the one being made was lost")
	}
	// Given back at once, what is there stays.
	again, _ := Step(world, sets(SteelRecipe, aPrinter.At))
	if again.Printers[0].Recipe != SteelRecipe || again.Printers[0].Inputs != world.Printers[0].Inputs {
		t.Errorf("got %+v", again.Printers[0])
	}
}

func TestARecipeForNothing(t *testing.T) {
	world := shop(t, 3, aReserve, aPrinter)
	leaving, _ := orderWorks(world, sketched(t, FirstDeck(), puts(aReserve)...))
	for name, c := range map[string]struct {
		world World
		order Order
	}{
		"no printer there": {world, Order{Kind: SetRecipe, At: Cell{50, 21}, Recipe: SteelRecipe}},
		"a reserve":        {world, Order{Kind: SetRecipe, At: aReserve.At, Recipe: SteelRecipe}},
		"already none":     {world, Order{Kind: SetRecipe, At: aPrinter.At}},
		"unknown":          {world, Order{Kind: SetRecipe, At: aPrinter.At, Recipe: lore.Recipe("bread")}},
		"no software":      {world, Order{Kind: SetRecipe, At: aPrinter.At, Recipe: PlasticRecipe}},
		"to be taken away": {leaving, Order{Kind: SetRecipe, At: aPrinter.At, Recipe: SteelRecipe}},
	} {
		if next, told := Step(c.world, Input{Orders: []Order{c.order}}); len(only(told, RecipeSet)) != 0 || len(next.Printers) == 1 && next.Printers[0].Recipe != 0 {
			t.Errorf("%s: %+v", name, told)
		}
	}
}

// A printer that nobody can use from all its sides does not begin to serve.
func TestAPrinterWaitsForItsSides(t *testing.T) {
	world, _ := newWorld(1)
	plan := sketched(t, world.Deck, puts(aReserve, aPrinter)...)
	world.Target = plan
	world.Deck = sketched(t, plan, draws(Wall, Cell{34, 22}, Cell{34, 22}))
	world, _ = Step(world, Input{})
	if len(world.Printers) != 0 {
		t.Fatal("its output is behind a wall")
	}
	if world, _, _ = finished(t, world, 1000); len(world.Printers) != 1 {
		if world, _ = Step(world, Input{}); len(world.Printers) != 1 {
			t.Error("the wall is gone")
		}
	}
}

// A printer is emptied before it goes, the last reserve waits for it, and all its cubes are found again.
func TestAPrinterIsEmptiedBeforeItGoes(t *testing.T) {
	moved := Thing{Reserve, Cell{11, 21}, NoWay} // over the first: there is none for a while
	for name, target := range map[string]Deck{
		"nothing left":  FirstDeck(),
		"another place": sketched(t, FirstDeck(), puts(moved)...),
		"both moved":    sketched(t, FirstDeck(), puts(moved, Thing{Printer, Cell{31, 22}, Port})...),
	} {
		world := shop(t, 4, aReserve, aPrinter)
		world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
		world, _ = lived(t, world, 500, func(w World) bool { return w.Printers[0].Making != 0 && w.Printers[0].Inputs[1].Cubes > 1 })
		world, _ = orderWorks(world, target)
		if !world.Target.same(target) {
			t.Fatalf("%s: refused", name)
		}
		world, _ = lived(t, world, 5000, func(w World) bool {
			if printer := slices.ContainsFunc(w.Printers, func(p PrinterAt) bool { return p.At == aPrinter.At && !p.empty() }); printer && !w.Deck.whole(aReserve) {
				t.Fatalf("%s: the reserve went first", name)
			}
			return w.Deck.same(target) && !slices.ContainsFunc(w.Crew, func(p Person) bool { return p.Load != 0 })
		})
		if iron, coal, steel := world.Stock[IronOre], world.Stock[Coal], world.Stock[Steel]; iron != coal || iron+steel != 32 || steel == 0 {
			t.Errorf("%s: %v", name, world.Stock)
		}
	}
}

// Someone asleep before the output is let sleep, and the printer is emptied all the same.
func TestASleeperBeforeAPrinter(t *testing.T) {
	printer := Thing{Printer, Cell{20, 6}, Bow} // in the dormitory
	world := shop(t, 5, aReserve, printer)
	world, _ = Step(world, sets(SteelRecipe, printer.At))
	world, _ = lived(t, world, 500, func(w World) bool { return w.Printers[0].Making != 0 })
	bed := printer.fronts()[AtOutput]
	world.Crew = slices.Clone(world.Crew)
	sleeper := &world.Crew[0]
	sleeper.At, sleeper.Path, sleeper.Room, sleeper.Task, sleeper.Left, sleeper.Since = bed, nil, Dormitory, Sleeps, SleepLasts, world.Tick
	target := sketched(t, FirstDeck(), puts(aReserve)...)
	world, _ = orderWorks(world, target)
	world, _ = lived(t, world, SleepLasts-2, func(w World) bool {
		if p := w.Crew[0]; p.At != bed || p.Task != Sleeps {
			t.Fatalf("tick %d: woken up: %+v", w.Tick, p)
		}
		return w.Deck.same(target)
	})
	if world.Stock[Steel] == 0 {
		t.Error("the steel was not taken")
	}
}

// While the last reserve is replaced, robots wait with their cubes, one of them where the next one is to be made, and an order that could
// never be ended is refused.
func TestWithoutAReserveForAWhile(t *testing.T) {
	moved := Thing{Reserve, Cell{11, 21}, NoWay}
	world := shop(t, 4, aReserve, aPrinter)
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 500, func(w World) bool { return w.Printers[0].Making != 0 })
	replaced := sketched(t, FirstDeck(), puts(moved, aPrinter)...)
	world, _ = orderWorks(world, replaced)
	world, _ = lived(t, world, 2000, func(w World) bool { return !w.Deck.whole(aReserve) })
	// One was about to put a cube down.
	world.Crew, world.Stock = slices.Clone(world.Crew), slices.Clone(world.Stock)
	last := slices.IndexFunc(world.Crew, func(p Person) bool { return !p.Who.Human() && p.Task != Carries && p.Task != Works })
	var there []Cell
	for i := range ThingWide * ThingWide {
		there = append(there, Cell{moved.At.X + i%ThingWide, moved.At.Z + i/ThingWide})
	}
	at := slices.IndexFunc(there, func(c Cell) bool {
		return world.Deck.open(c) && !slices.ContainsFunc(world.Crew, func(p Person) bool { return p.At == c || p.stop() == c || p.Site == c })
	})
	if last < 0 || at < 0 {
		t.Fatal("no robot, or no place for it")
	}
	robot := &world.Crew[last]
	robot.At, robot.Path, robot.Room, robot.Task, robot.Load, robot.Left = there[at], nil, Corridor, Carries, Coal, 1
	world.Stock[Coal]--
	instead := sketched(t, FirstDeck(), puts(Thing{Reserve, Cell{30, 21}, NoWay})...) // on the printer, which is not empty
	for name, plan := range map[string]Deck{"on the printer": instead, "without a reserve": FirstDeck()} {
		if refusal, refused := world.Refuses(plan); !refused || refusal.Why != CubesWaiting || Cells(refusal.Strips) != 16 {
			t.Errorf("%s: %+v", name, refusal)
		}
		if next, _ := orderWorks(world, plan); !next.Target.same(replaced) {
			t.Errorf("%s: obeyed", name)
		}
	}
	bare := world
	bare.Printers = nil
	if refusal, _ := bare.Refuses(FirstDeck()); refusal.Why != CubesWaiting || len(refusal.Strips) != 0 {
		t.Errorf("a robot carries one: %+v", refusal)
	}
	world, _ = lived(t, world, 3000, func(w World) bool {
		if r := w.Crew[last]; !w.Deck.whole(moved) && (r.Load != Coal || r.Task != Carries) {
			t.Fatalf("it does not wait: %+v", r)
		}
		return w.Deck.same(replaced) && w.Crew[last].Load == 0
	})
	world, _ = orderWorks(world, instead)
	if !world.Target.same(instead) {
		t.Fatal("there is a reserve again")
	}
	lived(t, world, 5000, func(w World) bool { return w.Deck.same(instead) })
}

func TestNobodyStaysBeforeAPrinter(t *testing.T) {
	world := shop(t, 6, aReserve, aPrinter, Thing{Printer, Cell{20, 33}, Port})
	fronts := append(aPrinter.fronts(), Thing{Printer, Cell{20, 33}, Port}.fronts()...)
	world.Crew[3].At, world.Crew[3].Left, world.Crew[3].Room = Cell{20, 37}, 50, Engines // free, before an input
	for range TicksPerDay {
		next, _ := Step(world, Input{})
		for i, p := range next.Crew {
			if p.Task != Carries && p.Task != Works && slices.Contains(fronts, p.stop()) && next.Tick > world.Tick+1 && world.Crew[i].stop() != p.stop() {
				t.Fatalf("tick %d: %+v", next.Tick, p)
			}
		}
		if next.Tick == 3 && next.Crew[3].stop() == (Cell{20, 37}) {
			t.Error("who was there is still")
		}
		world = next
	}
	// So its cells do not count in a room.
	small := paint(paint(FirstDeck(), Corridor, Cell{2, 29}, Cell{38, 46}), Engines, Cell{10, 32}, Cell{15, 40})
	small = sketched(t, small, puts(aReserve, Thing{Printer, Cell{11, 34}, Starboard})...)
	if small.Count(Engines) != 38 || small.lost(Engines) != 5 {
		t.Fatalf("%d, %d", small.Count(Engines), small.lost(Engines))
	}
	if refusal, _ := small.Refuses(36); refusal.Why != TooSmall || refusal.Room != Engines || refusal.Least != 41 {
		t.Errorf("got %+v", refusal)
	}
}

// Printers to be taken away come first, then the nearest place.
func TestWhichCubeComesFirst(t *testing.T) {
	far := Thing{Printer, Cell{60, 21}, Bow}
	world := shop(t, 7, aReserve, aPrinter, far)
	world.Printers = slices.Clone(world.Printers)
	for i := range world.Printers {
		world.Printers[i].Output[0] = Steel
	}
	robot := world.Crew[len(world.Crew)-1]
	robot.At, robot.Left = Cell{38, 26}, 1
	world.Crew = []Person{robot}
	next, _ := Step(world, Input{})
	if next.Crew[0].Trip.Printer != aPrinter.At || next.Crew[0].Trip.Side != AtOutput {
		t.Errorf("the nearest: %+v", next.Crew[0])
	}
	world.Target = sketched(t, FirstDeck(), puts(aReserve, aPrinter)...)
	next, _ = Step(world, Input{})
	if next.Crew[0].Trip.Printer != far.At {
		t.Errorf("the one to be taken away: %+v", next.Crew[0])
	}
	// One cube, two robots: the second does something else.
	world.Target = world.Deck
	world.Printers[1].Output[0] = 0
	other := robot
	other.Who.Robot, other.At = 1, Cell{38, 25}
	world.Crew = []Person{robot, other}
	next, _ = Step(world, Input{})
	if next.Crew[0].Task != Carries || next.Crew[1].Task == Carries {
		t.Errorf("both: %+v", next.Crew)
	}
}

// Orders by chance, many of them on the way, with printers at work: all that is accepted is reached, and no cube is lost.
func TestAnyTargetIsReachedWithCubes(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint64{3, 82, 215} { // the last two once left a wall inside a thing
		anyTargetWithCubes(t, seed) // beside other simulations: the tests that measure a time are in packages run before this one
	}
}

func anyTargetWithCubes(t *testing.T, seed uint64) {
	world, _ := newWorld(seed)
	world.Stock = kept(map[Material]int{IronOre: 1000, Coal: 1000})
	draw, refused, waited, longest, gaps := lot(seed+40), 0, 0, 0, 0
	for tries := range 60 {
		// Always in the same places, so that they are in the way of each other.
		plan := world.Target
		if draw(8) == 0 {
			plan = FirstDeck()
		}
		if len(plan.Things) > 0 && draw(2) == 0 {
			gone := plan.Things[draw(len(plan.Things))]
			plan = plan.clear(gone.At, gone.to())
		}
		if draw(4) == 0 {
			for _, thing := range plan.Things {
				if thing.Kind == Reserve {
					plan = plan.clear(thing.At, thing.to())
				}
			}
			plan, _ = plan.place(Thing{Reserve, Cell{20 + draw(20), 21 + draw(4)}, NoWay})
		}
		for range 1 + draw(3) {
			kind, way := Reserve, NoWay
			if draw(3) > 0 {
				kind, way = Printer, Ways[1+draw(4)]
			}
			plan, _ = plan.place(Thing{kind, Cell{20 + draw(20), 21 + draw(4)}, way})
		}
		if draw(3) == 0 {
			x := 18 + draw(24)
			if walled, _, err := plan.Draw([]Stroke{{Wall, Cell{x, 20}, Cell{x, 20 + draw(8)}}}); err == nil {
				plan = walled
			}
		}
		refusal, no := world.Refuses(plan)
		if no {
			if refusal.Why == CubesWaiting {
				waited++
			}
			refused++
			next, _ := Step(world, Input{})
			checkWorks(t, world, next)
			world = next
			continue
		}
		world, _ = orderWorks(world, plan)
		ticks := draw(300)
		if draw(3) == 0 {
			ticks = 600
		}
		for tick := 0; tick < ticks || tries%4 == 0 && !world.Deck.same(world.Target); tick++ {
			in := Input{}
			for _, p := range world.Printers {
				if p.Recipe == 0 && draw(5) == 0 {
					in = sets(SteelRecipe, p.At)
				} else if draw(1500) == 0 {
					in = sets(0, p.At)
				}
			}
			next, _ := Step(world, in)
			checkWorks(t, world, next)
			world = next
			if all, _ := (&turn{World: world}).reserves(); len(all) == 0 && slices.ContainsFunc(world.Printers, func(p PrinterAt) bool { return !p.empty() }) {
				gaps++
			}
			if tick > 6000 {
				t.Fatalf("seed %d, try %d: not reached: %+v\nprinters %+v\ntarget %+v", seed, tries, world.Deck.Differs(world.Target), world.Printers, world.Target.Things)
			}
			longest = max(longest, tick)
		}
	}
	t.Logf("seed %d: %d refused, %d for the cubes, %d ticks with cubes and no reserve, the longest %d, stock %v", seed, refused, waited, gaps, longest, world.Stock)
}

func TestAWorldWithCubesIsSavedWhole(t *testing.T) {
	world := shop(t, 9, aReserve, aPrinter)
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 500, func(w World) bool {
		return w.Printers[0].Making != 0 && slices.ContainsFunc(w.Crew, func(p Person) bool { return p.Load != 0 })
	})
	raw, _ := json.Marshal(world)
	read := World{Lore: lore}
	if err := json.Unmarshal(raw, &read); err != nil || !reflect.DeepEqual(read, world) {
		t.Fatalf("it is another one: %v", err)
	}
	one, _ := live(world, 500, alone)
	other, _ := live(read, 500, alone)
	if !reflect.DeepEqual(one, other) {
		t.Error("it lives another way")
	}
	if after, _ := json.Marshal(world); string(after) != string(raw) {
		t.Error("the world given was written in")
	}
}

func BenchmarkPrinters(b *testing.B) {
	things := []Thing{{Reserve, Cell{38, 21}, NoWay}}
	for i := range 10 {
		things = append(things, Thing{Printer, Cell{[]int{8, 16, 24, 48, 56}[i%5], []int{10, 33}[i/5]}, Starboard})
	}
	world, _ := newWorld(1)
	plan, _, _, err := world.Deck.Sketch(nil, puts(things...))
	if _, refused := plan.Refuses(36); refused || err != nil {
		b.Fatal("not a target")
	}
	world, _ = orderWorks(world, plan)
	for !world.Deck.same(plan) {
		world, _ = Step(world, Input{})
	}
	world.Stock = kept(map[Material]int{IronOre: 1 << 30, Coal: 1 << 30})
	world, _ = Step(world, Input{})
	var at []Cell
	for _, p := range world.Printers {
		at = append(at, p.At)
	}
	world, _ = Step(world, sets(SteelRecipe, at...))
	world, _ = live(world, 1000, alone)
	from, start := world.Stock[Steel], world.Tick
	for b.Loop() {
		world, _ = Step(world, Input{})
	}
	b.ReportMetric(float64(world.Stock[Steel]-from)/float64(world.Tick-start)*TicksPerDay, "steel/day")
}

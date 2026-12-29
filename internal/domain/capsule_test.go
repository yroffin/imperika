package domain

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

var (
	aCapsule = Thing{Capsule, Cell{54, 34}, NoWay}
	aPad     = padOf(aCapsule)
)

func padOf(c Thing) Mark {
	from := Cell{c.At.X - PadAround, c.At.Z - PadAround}
	return Mark{Landing, from, Cell{from.X + LandingWide - 1, from.Z + LandingWide - 1}, NoWay}
}

func padsOf(d Deck) (marks []Mark) {
	for _, thing := range d.Things {
		if thing.Kind == Capsule {
			marks = append(marks, padOf(thing))
		}
	}
	return marks
}

// checkCapsules holds what is always true of them: none is left behind, and none is in pieces with something in it.
func checkCapsules(t *testing.T, now World) {
	t.Helper()
	at := turn{World: now}
	for _, c := range now.Capsules {
		if c.Away() && (now.UnderWay() || now.Between() || c.To != now.Voyage.To) {
			t.Fatalf("tick %d: left behind: %+v", now.Tick, c)
		}
		if c.Search.Asked && (now.UnderWay() || now.Between() || !now.Keeps(c) && !c.Searches()) {
			t.Fatalf("tick %d: it will never search: %+v", now.Tick, c)
		}
		if !now.Deck.whole(c.thing()) || c.Cubes < 0 || c.Cubes > c.Hold || c.Away() && (c.Cubes != 0 || now.Tick >= c.Back()) || !c.Away() && (c.Cubes == 0) != (c.Of == 0) {
			t.Fatalf("tick %d: %+v", now.Tick, c)
		}
		if at.claimed(Trip{Printer: c.At, Side: AtCapsule}) > c.Cubes+1 {
			t.Fatalf("tick %d: too many robots for %+v", now.Tick, c)
		}
	}
}

// port is a world with a reserve and some capsules on their pads, built at once.
func port(t *testing.T, seed uint64, things ...Thing) World {
	t.Helper()
	world := shop(t, seed, things...)
	world.Marks = padsOf(world.Deck)
	return world
}

func capsuleOrder(kind OrderKind, c Thing) Order { return Order{Kind: kind, By: player, At: c.At} }

func TestACapsuleNeedsItsPad(t *testing.T) {
	deck := FirstDeck()
	pad := paints(aPad)
	aside := Mark{Landing, Cell{aPad.From.X + 1, aPad.From.Z}, Cell{aPad.To.X + 1, aPad.To.Z}, NoWay}
	for name, c := range map[string]struct {
		gestures []Gesture
		why      Refused
	}{
		"on its pad":                {append(pad, puts(aCapsule, aReserve)...), ""},
		"the pad comes after":       {append(puts(aCapsule, aReserve), pad...), ""},
		"without a pad":             {puts(aCapsule, aReserve), NoPad},
		"beside the middle":         {append(paints(aside), puts(aReserve, aCapsule)...), NoPad},
		"rubbed out":                {append(append(pad, puts(aCapsule, aReserve)...), rubs(aPad.From, aPad.From)), NoPad},
		"rubbed out from under it":  {append(append(pad, puts(aCapsule, aReserve)...), rubs(aCapsule.At, aCapsule.At)), NoPad},
		"covered by a thing":        {append(append(pad, puts(aCapsule, aReserve)...), puts(Thing{Reserve, Cell{61, 40}, NoWay})...), NoPad},
		"covered by a wall":         {append(append(pad, puts(aCapsule, aReserve)...), draws(Wall, aPad.From, aPad.From)), NoPad},
		"a wall that goes nowhere":  {append(append(pad, puts(aCapsule, aReserve)...), draws(Wall, aCapsule.At, Cell{57, 34})), ""},
		"painted over":              {append(append(pad, puts(aCapsule, aReserve)...), paints(Mark{Line, aPad.From, Cell{aPad.To.X, aPad.From.Z}, NoWay})...), ""},
		"without a reserve":         {append(pad, puts(aCapsule)...), NoReserve},
		"a pad alone":               {pad, ""},
		"cleared, and the pad left": {append(append(pad, puts(aCapsule, aReserve)...), draws(Infirmary, aPad.From, aPad.To)), ""},
	} {
		plan, marks, refusal, err := deck.Sketch(nil, c.gestures)
		if err != nil || refusal.Why != "" {
			t.Fatalf("%s: %v, %+v", name, err, refusal)
		}
		if !deck.MayBecome(plan) || !plan.MayBear(marks) {
			t.Errorf("%s: not a target", name)
		}
		refusal, _ = plan.Refuses(36, marks...)
		if refusal.Why != c.why || c.why == NoPad && !slices.Equal(refusal.Strips, aCapsule.strips()) {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
	// Walled in on all sides, nobody could empty it, whatever the marks say.
	boxed := sketched(t, deck, append(puts(aReserve, Thing{Capsule, Cell{4, 21}, NoWay}), draws(Wall, Cell{3, 20}, Cell{8, 20}), draws(Wall, Cell{3, 25}, Cell{8, 25}), draws(Wall, Cell{8, 20}, Cell{8, 24}), draws(Wall, Cell{3, 20}, Cell{3, 25}))...)
	if refusal, _ := boxed.Refuses(36); refusal.Why != NoAccess || Cells(refusal.Strips) != 16 {
		t.Errorf("walled in: %+v", refusal)
	}
	// Another mark in its middle goes, as under any thing, and only a pad may lie under it.
	across := Mark{Line, Cell{50, 35}, Cell{60, 35}, NoWay}
	plan, marks, _, _ := deck.Sketch([]Mark{across, aPad}, puts(aCapsule))
	if !slices.Equal(marks, []Mark{aPad}) || plan.MayBear([]Mark{across}) {
		t.Errorf("got %+v", marks)
	}
	if _, _, refusal, _ := plan.Sketch(marks, paints(aside)); refusal.Why != NoFloor {
		t.Errorf("a pad beside the middle: %+v", refusal)
	}
	// The order is judged as the draft is.
	world, _ := newWorld(1)
	target := sketched(t, deck, puts(aCapsule, aReserve)...)
	if next, _ := orderMarks(world, target); len(next.Target.Things) != 0 {
		t.Error("taken without its pad")
	}
	if next, _ := orderMarks(world, target, aPad); len(next.Target.Things) != 2 {
		t.Error("refused with its pad")
	}
}

func TestACapsuleIsBuiltAndTakenAwayOnItsPad(t *testing.T) {
	world, _ := newWorld(7)
	target := sketched(t, world.Deck, puts(aReserve, aCapsule)...)
	world, _ = orderMarks(world, target, aPad)
	world, _, _ = finished(t, world, 2000)
	if !slices.Equal(world.Painted(), []Mark{aPad}) {
		t.Error("the pad does not show")
	}
	world, _ = Step(world, Input{})
	if len(world.Capsules) != 1 || world.Capsules[0].Stopped || !world.Capsules[0].Away() {
		t.Fatalf("a new one goes: %+v", world.Capsules)
	}
	// Taken away while it is gone: it turns back, is emptied, then goes. The pad stays, and shows all along.
	world, _ = live(world, 150, alone)
	left := world.Capsules[0].Left
	world, _ = orderMarks(world, sketched(t, FirstDeck(), puts(aReserve)...), aPad)
	if c := world.Capsules[0]; c.Turns != world.Tick || c.Back() != world.Tick+60 || c.Left != left {
		t.Errorf("it does not turn back: %+v", c)
	}
	before := world.Stock[CopperOre] // of copper ore, the last of the two at planet b
	world, told := lived(t, world, 2000, func(w World) bool {
		if !slices.Equal(w.Painted(), []Mark{aPad}) {
			t.Fatalf("tick %d: the pad went", w.Tick)
		}
		if len(w.Capsules) > 0 && !w.Capsules[0].empty() && Cells(w.Deck.Differs(w.Target)) != 16 {
			t.Fatalf("tick %d: the works began: %+v", w.Tick, w.Capsules)
		}
		return w.Deck.same(w.Target)
	})
	back := only(told, CapsuleBack)
	if len(back) != 1 || back[0].Why != ByRecall || back[0].Cubes == 0 || back[0].Cubes == 16 || world.Stock[CopperOre] != before+back[0].Cubes {
		t.Errorf("got %+v, stock %v", back, world.Stock)
	}
}

func TestNobodyStaysOnThePadOfACapsule(t *testing.T) {
	beds := Thing{Capsule, Cell{14, 8}, NoWay}
	world := port(t, 6, aReserve, beds, aCapsule)
	world.Crew[3].At, world.Crew[3].Left, world.Crew[3].Room = Cell{50, 32}, 50, Infirmary
	pads := func(c Cell) bool {
		return slices.ContainsFunc(world.Capsules, func(one CapsuleAt) bool { return one.lands(c) })
	}
	through := 0
	for range 2 * TicksPerDay {
		next, told := Step(world, Input{})
		for i, p := range next.Crew {
			if p.Task != Carries && p.Task != Works && pads(p.stop()) && world.Crew[i].stop() != p.stop() {
				t.Fatalf("tick %d: %+v", next.Tick, p)
			}
			for _, c := range p.Walked {
				if pads(c) {
					through++
				}
			}
		}
		if next.Tick == 2 {
			if left := slices.IndexFunc(told, func(e Event) bool { return e.Kind == RoomChosen && e.Why == ByGathering && e.Who == world.Crew[3].Who }); left < 0 {
				t.Errorf("who was there is still: %+v", told)
			}
		}
		world = next
	}
	if through == 0 {
		t.Error("nobody walks across")
	}
	// So its cells do not count in a room, once each when two pads share some.
	other := Thing{Capsule, Cell{22, 8}, NoWay}
	plan := sketched(t, FirstDeck(), puts(beds, other)...)
	if got := plan.lost(Dormitory); got != 20*12-32 {
		t.Errorf("%d cells lost", got)
	}
	small := paint(paint(FirstDeck(), Corridor, Cell{40, 2}, Cell{77, 18}), Greenhouse, Cell{50, 4}, Cell{65, 11})
	small = sketched(t, small, puts(aReserve, Thing{Capsule, Cell{55, 7}, NoWay})...)
	least := 36 + small.lost(Greenhouse)
	if refusal, refused := small.Refuses(36, padsOf(small)...); !refused || refusal.Why != TooSmall || refusal.Room != Greenhouse || refusal.Least != least || small.Count(Greenhouse) < 36 {
		t.Errorf("%d cells, %d lost: %+v", small.Count(Greenhouse), small.lost(Greenhouse), refusal)
	}
}

func TestWhatThePlanetsHold(t *testing.T) {
	for system, want := range map[System][][]Material{
		HD110067: {{IronOre, CopperOre}, {Coal, Ice}, {IronOre, Lithium}, {Coal, CopperOre}, {IronOre, Coal}, {Ice, Lithium}},
		HD136352: {{IronOre, CopperOre}, {Coal, Lithium}, {Coal, Ice}},
	} {
		for i, p := range lore.Planets(system) {
			if got := lore.Holds(Site{system, p}); !slices.Equal(got, want[i]) || len(got) != 2 {
				t.Errorf("%d %d: %v", system, p, got)
			}
		}
	}
	// Of the two, the one there is the least of in all, wherever it is.
	world := port(t, 1, aReserve, aCapsule)
	world.Voyage.To = PlanetG
	for _, c := range []struct {
		ice, lithium int
		load         Material
		want         Material
	}{{5, 5, 0, Ice}, {6, 5, 0, Lithium}, {5, 6, 0, Ice}, {5, 5, Ice, Lithium}, {4, 5, Ice, Ice}} {
		w := world
		w.Stock, w.Crew = kept(map[Material]int{Ice: c.ice, Lithium: c.lithium, Coal: 1}), slices.Clone(world.Crew)
		w.Crew[20].Load = c.load
		if got := w.gathers(); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

func TestATrip(t *testing.T) {
	world := port(t, 1, aReserve, aCapsule) // beside planet b, since tick 0
	start := world.Capsules[0]
	if start.Left != 1 || start.To != PlanetB || start.Of != CopperOre || start.Back() != 241 {
		t.Fatalf("got %+v", start)
	}
	states, most := map[Gathering]int{}, 0
	for world.Capsules[0].Away() {
		c := world.Capsules[0]
		states[world.Gathering(c)]++
		loaded := c.Loaded(world.Tick)
		if loaded < most || loaded > most+1 {
			t.Fatalf("tick %d: from %d cubes to %d", world.Tick, most, loaded)
		}
		most = loaded
		if stock, _, capsules, _ := world.Aboard(CopperOre); stock != 0 || capsules != 0 {
			t.Fatal("what it has is not aboard yet")
		}
		next, told := Step(world, Input{})
		checkWorks(t, world, next)
		if back := only(told, CapsuleBack); len(back) > 0 {
			want := Event{Seq: back[0].Seq, Tick: 241, Kind: CapsuleBack, Why: ByTime, At: aCapsule.At, Planet: "b", System: "hd110067", Material: "copper_ore", Cubes: 16}
			if !reflect.DeepEqual(back, []Event{want}) {
				t.Errorf("got %+v", back)
			}
		}
		world = next
	}
	if world.Tick != 241 || states[Goes] != 60 || states[Loads] != 120 || states[ComesBack] != 60 || most != 16 {
		t.Errorf("tick %d: %v, %d cubes", world.Tick, states, most)
	}
	// Emptied one by one from any side, then it goes again at once.
	sides := map[Cell]bool{}
	world, _ = lived(t, world, 400, func(w World) bool {
		for _, p := range w.Crew {
			if p.Trip.Side == AtCapsule && !p.Walking() {
				sides[p.At] = true
				if p.Towards() != Capsule || p.Who.Human() || !slices.Contains(aCapsule.sides(), p.At) {
					t.Fatalf("got %+v", p)
				}
			}
		}
		return w.Capsules[0].Away()
	})
	if len(sides) < 3 {
		t.Errorf("from %d cells", len(sides))
	}
	world, told := lived(t, world, 400, func(w World) bool { return w.Stock[CopperOre] == 16 })
	if len(only(told, CapsuleBack)) != 0 {
		t.Error("back before all was in the stock")
	}
	for _, e := range told {
		if e.Kind == CarryingTaken && e.Why != ByGathering {
			t.Errorf("got %+v", e)
		}
	}
	if _, _, capsules, _ := world.Aboard(CopperOre); capsules != 0 {
		t.Error("counted twice")
	}
}

// By itself, one never makes the ark wait: the last trip ends before the departure.
func TestNoTripWithoutTheTimeForIt(t *testing.T) {
	for wait, goes := range map[int64]bool{firstTrip + 1: true, firstTrip: false, 1: false} {
		world := port(t, 1, aReserve, aCapsule)
		world.Capsules[0] = CapsuleAt{At: aCapsule.At}
		world.Tick = world.Departs() - wait - 1
		world, _ = Step(world, Input{})
		if world.Capsules[0].Away() != goes {
			t.Errorf("%d ticks before: %+v, %s", wait, world.Capsules[0], world.Gathering(world.Capsules[0]))
		}
	}
	world := port(t, 1, aReserve, aCapsule)
	left, trips := false, 0
	for range 2 * (Mooring + Crossing) {
		due := world.Voyage.Arrives + Mooring
		next, told := Step(world, Input{})
		checkWorks(t, world, next)
		trips += len(only(told, CapsuleBack))
		if len(only(told, ArkLeft)) > 0 {
			left = true
			if next.Tick != due {
				t.Errorf("left at %d, due at %d", next.Tick, due)
			}
		}
		if next.UnderWay() && next.Capsules[0].Cubes == 0 && next.Gathering(next.Capsules[0]) != OnTheWay {
			t.Fatalf("on the way: %s", next.Gathering(next.Capsules[0]))
		}
		if next.Tick == next.Voyage.Arrives && !next.Capsules[0].Away() {
			t.Error("it goes as soon as the ark arrives")
		}
		world = next
	}
	if !left || trips < 40 {
		t.Errorf("%d trips", trips)
	}
}

// choose and leave give the orders for the present stop.
func choose(w World, p Planet) Order {
	return Order{Kind: ChooseCourse, By: player, Planet: p, Stop: w.Stop()}
}
func leaveNow(w World) Order {
	return Order{Kind: LeaveNow, By: player, Planet: w.Next, Stop: w.Stop()}
}

func TestLeavingNowWaitsForTheCapsules(t *testing.T) {
	for name, c := range map[string]struct{ away, wait, cubes int }{
		"on the way out":  {40, 40, 0},
		"while it loads":  {120, 60, 8},
		"nearly loaded":   {179, 60, 15},
		"on the way back": {200, 40, 16},
	} {
		world := port(t, 1, aReserve, aCapsule)
		world, _ = Step(world, Input{Orders: []Order{choose(world, PlanetF)}})
		for world.Tick < world.Capsules[0].Left+int64(c.away)-1 {
			world, _ = Step(world, Input{})
		}
		if got := world.Recall(); got > 60 || got < int64(c.wait)-1 {
			t.Errorf("%s: %d ticks to come back", name, got)
		}
		world, told := Step(world, Input{Orders: []Order{leaveNow(world)}})
		asked := world.Tick
		if got := only(told, DepartureAsked); len(got) != 1 || got[0].By != player || got[0].Planet != "f" || world.UnderWay() {
			t.Fatalf("%s: %+v", name, told)
		}
		if can, wait := world.Leaving(); can != Recalling || wait != int64(c.wait) || world.Leaves() != asked+int64(c.wait) {
			t.Errorf("%s: %s, %d", name, can, wait)
		}
		if again, told := Step(world, Input{Orders: []Order{leaveNow(world)}}); len(only(told, DepartureAsked)) != 0 || again.Capsules[0] != world.Capsules[0] {
			t.Errorf("%s: asked twice: %+v", name, told)
		}
		// Taken back, or for another planet, the ark stays, and the capsule goes again.
		for _, o := range []Order{{Kind: DropCourse, By: player, Stop: world.Stop()}, choose(world, PlanetC)} {
			stays, told := Step(world, Input{Orders: []Order{o}})
			stays, more := lived(t, stays, 400, func(w World) bool { return w.Tick > asked+int64(c.wait) && w.Capsules[0].Away() })
			if told = append(told, more...); len(only(told, ArkLeft)) != 0 || stays.UnderWay() || stays.Capsules[0].Left < asked {
				t.Errorf("%s: %s did not call it off", name, o.Kind)
			}
		}
		world, told = lived(t, world, 100, World.UnderWay)
		left, back := only(told, ArkLeft), only(told, CapsuleBack)
		if len(left) != 1 || left[0].Tick != asked+int64(c.wait) || left[0].Why != ByPlayer || left[0].By != player || world.Voyage.To != PlanetF || world.Parting.Asked {
			t.Errorf("%s: %+v", name, left)
		}
		if len(back) != 1 || back[0].Tick != left[0].Tick || back[0].Cubes != c.cubes || (back[0].Why == ByTime) != (c.away >= 180) {
			t.Errorf("%s: %+v", name, back)
		}
	}
	// With all of them there, the ark leaves at once, and nothing else is told.
	world := port(t, 1, aReserve, aCapsule)
	world, _ = Step(world, Input{Orders: []Order{choose(world, PlanetF), capsuleOrder(StopCapsule, aCapsule)}})
	world, _ = lived(t, world, 500, func(w World) bool { return !w.Capsules[0].Away() })
	world, told := Step(world, Input{Orders: []Order{leaveNow(world)}})
	if !world.UnderWay() || len(only(told, DepartureAsked)) != 0 {
		t.Errorf("got %+v", told)
	}
}

func TestAJumpWaitsForTheCapsules(t *testing.T) {
	for away, prepares := range map[int64]int64{20: 30, 45: 45, 100: 60, 215: 30} {
		world := port(t, 1, aReserve, aCapsule)
		for world.Tick < world.Capsules[0].Left+away-1 {
			world, _ = Step(world, Input{})
		}
		world, _ = ordered(world, jump(world))
		if got := world.Jump.Leaves - world.Tick; got != prepares || world.Jump.Arrives-world.Jump.Leaves != Leaping {
			t.Errorf("after %d ticks: %d to prepare", away, got)
		}
		world, told := lived(t, world, 200, func(w World) bool { return w.System == HD136352 })
		if len(only(told, CapsuleBack)) != 1 || len(world.Capsules) != 1 {
			t.Errorf("after %d ticks: %+v", away, world.Capsules)
		}
	}
	// Called off when the ark was due to leave: it still waits.
	world := port(t, 1, aReserve, aCapsule)
	world, _ = Step(world, Input{Orders: []Order{choose(world, PlanetF)}})
	world, _ = live(world, 100, alone)
	world, _ = Step(world, Input{Orders: []Order{leaveNow(world)}})
	world, _ = ordered(world, jump(world))
	if can, _ := world.Leaving(); can != HeldByJump || !world.Parting.Asked {
		t.Fatalf("the jump holds the departure: %s", can)
	}
	off, _ := ordered(world, callOff(world))
	back := off.Leaves()
	if off, _ = lived(t, off, 100, World.UnderWay); off.Tick != back || off.Voyage.To != PlanetF {
		t.Errorf("left at %d, back at %d", off.Tick, back)
	}
	gone, _ := lived(t, world, 200, World.Between)
	if gone.Parting.Asked || gone.Next != 0 {
		t.Error("once the jump begins, the departure is dropped")
	}
}

func TestAPlayerStopsACapsule(t *testing.T) {
	world := port(t, 1, aReserve, aCapsule)
	world, told := Step(world, Input{Orders: []Order{capsuleOrder(StopCapsule, aCapsule), capsuleOrder(StopCapsule, aCapsule)}})
	if got := only(told, CapsuleStopped); len(got) != 1 || got[0].By != player || got[0].At != aCapsule.At || got[0].Why != ByPlayer {
		t.Fatalf("got %+v", told)
	}
	world, told = lived(t, world, 1000, func(w World) bool { return w.Tick == world.Tick+900 })
	if back := only(told, CapsuleBack); len(back) != 1 || back[0].Cubes != 16 || world.Capsules[0] != (CapsuleAt{At: aCapsule.At, Stopped: true}) || world.Stock[CopperOre] != 16 {
		t.Errorf("it ends its trip, is emptied and stays: %+v, %+v", back, world.Capsules)
	}
	if world.Gathering(world.Capsules[0]) != Halted {
		t.Error("it does not tell why")
	}
	world, told = Step(world, Input{Orders: []Order{capsuleOrder(FreeCapsule, aCapsule)}})
	if len(only(told, CapsuleFreed)) != 1 || !world.Capsules[0].Away() {
		t.Errorf("got %+v", told)
	}
	leaving, _ := orderWorks(world, sketched(t, FirstDeck(), puts(aReserve)...))
	for name, c := range map[string]struct {
		world World
		order Order
	}{
		"nothing there": {world, Order{Kind: StopCapsule, At: Cell{1, 1}}}, "a reserve": {world, capsuleOrder(StopCapsule, aReserve)},
		"goes already": {world, capsuleOrder(FreeCapsule, aCapsule)}, "to be taken away": {leaving, capsuleOrder(StopCapsule, aCapsule)},
	} {
		if next, told := Step(c.world, Input{Orders: []Order{c.order}}); len(only(told, CapsuleStopped))+len(only(told, CapsuleFreed)) != 0 || next.Capsules[0].Stopped {
			t.Errorf("%s: %+v", name, told)
		}
	}
}

// Without a reserve that can be used, an order that leaves a capsule with nowhere to empty it would never end.
func TestACapsuleAwayNeedsAReserveToComeBackTo(t *testing.T) {
	world := port(t, 1, aReserve, aCapsule)
	world.Deck = world.Deck.with(aReserve.At, Corridor)
	refusal, _ := world.Refuses(FirstDeck())
	if refusal.Why != CubesWaiting || !slices.Equal(refusal.Strips, aCapsule.strips()) {
		t.Errorf("got %+v", refusal)
	}
	world.Capsules[0] = CapsuleAt{At: aCapsule.At}
	if refusal, refused := world.Refuses(FirstDeck()); refused {
		t.Errorf("empty: %+v", refusal)
	}
}

// Targets by chance, always in the same places, with capsules away and orders of all kinds: each is reached, and no cube is lost.
func TestAnyTargetIsReachedWithCapsules(t *testing.T) {
	t.Parallel()
	seeds, all := []uint64{1, 2, 3, 4}, 0
	for _, seed := range seeds {
		world, _ := newWorld(seed)
		world.Stock = kept(map[Material]int{IronOre: 1000, Coal: 1000})
		draw, refused, away, longest := lot(seed+90), 0, 0, 0
		for tries := range 60 {
			plan, marks := world.Target, slices.Clone(world.Marks)
			var gestures []Gesture
			for _, gone := range plan.Things {
				if draw(3) == 0 {
					gestures = append(gestures, draws(Corridor, gone.At, gone.At))
				}
			}
			for range 1 + draw(3) {
				at := Cell{20 + draw(24), 24}
				if draw(2) == 0 {
					at = Cell{4 + draw(30), 32 + draw(8)}
				}
				thing := Thing{Capsule, at, NoWay}
				switch draw(4) {
				case 0:
					thing = Thing{Reserve, Cell{20 + draw(20), 21 + draw(4)}, NoWay}
				case 1:
					thing = Thing{Printer, Cell{20 + draw(20), 21 + draw(4)}, Ways[1+draw(4)]}
				}
				gestures = append(gestures, puts(thing)...)
				if thing.Kind == Capsule {
					gestures = append(gestures, paints(padOf(thing))...)
					if draw(2) == 0 { // the wall of the room is in the way of the pad
						gestures = append(gestures, draws(Corridor, Cell{at.X - 4, 28}, Cell{at.X + 7, 28}))
					}
				}
			}
			if !slices.ContainsFunc(gestures, func(g Gesture) bool { return g.Thing != nil && g.Thing.Kind == Reserve }) {
				gestures = append(gestures, puts(Thing{Reserve, Cell{60 + draw(10), 21}, NoWay})...) // or most would be refused
			}
			for _, g := range gestures { // each by itself: many do not fit
				if next, painted, refusal, err := plan.Sketch(marks, []Gesture{g}); err == nil && refusal.Why == "" {
					plan, marks = next, painted
				}
			}
			if _, no := world.Refuses(plan, marks...); no {
				refused++
			} else {
				if world, _ = orderMarks(world, plan, marks...); !world.Target.same(plan) {
					t.Fatal("an order was not taken")
				}
			}
			ticks := draw(500)
			for tick := 0; tick < ticks || tries%3 == 0 && !world.Deck.same(world.Target); tick++ {
				in := chance(world, draw)
				next, _ := Step(world, in)
				checkWorks(t, world, next)
				world = next
				if back, some := world.away(); some && back > world.Tick {
					away++
				}
				if tick > 6000 {
					t.Fatalf("seed %d, try %d: not reached: %+v\ncapsules %+v\ntarget %+v", seed, tries, world.Deck.Differs(world.Target), world.Capsules, world.Target.Things)
				}
				longest = max(longest, tick)
			}
		}
		finished(t, world, 6000)
		t.Logf("seed %d: %d refused, %d ticks with some away, the longest %d, stock %v", seed, refused, away, longest, world.Stock)
		if all += away; away == 0 || refused > 40 {
			t.Error("hardly any capsule went")
		}
	}
	if all < 1500*len(seeds) { // of them all: one life may have few capsules for long
		t.Errorf("hardly any capsule went: %d ticks", all)
	}
}

// chance gives, now and then, an order of any kind but works.
func chance(w World, draw func(int) int) (in Input) {
	if draw(40) > 0 {
		return in
	}
	if n := len(w.Capsules); n > 0 && draw(3) == 0 {
		in.Orders = append(in.Orders, Order{Kind: []OrderKind{StopCapsule, FreeCapsule, FreeCapsule, SearchWorld, SearchWorld}[draw(5)], By: player, At: w.Capsules[draw(n)].At})
	}
	if n := len(w.Printers); n > 0 && draw(2) == 0 {
		order := Order{Kind: SetRecipe, By: player, At: w.Printers[draw(n)].At, Recipe: RecipeKind(draw(len(lore.Recipes)))}
		if draw(4) == 0 {
			order.Kind = SetStudy
		}
		in.Orders = append(in.Orders, order)
	}
	if draw(4) == 0 {
		in.Orders = append(in.Orders, Order{Kind: []OrderKind{ChooseGoal, ChooseGoal, ChooseGoal, DropGoal}[draw(4)], By: player, Technology: Technology(draw(len(lore.Technologies)))})
	}
	switch draw(16) {
	case 0, 1, 2:
		in.Orders = append(in.Orders, choose(w, w.Lore.Planets(w.System)[draw(len(w.Lore.Planets(w.System)))]))
	case 3, 4:
		in.Orders = append(in.Orders, leaveNow(w))
	case 5:
		in.Orders = append(in.Orders, Order{Kind: DropCourse, By: player, Stop: w.Stop()})
	case 6:
		in.Orders = append(in.Orders, jump(w))
	case 7, 8:
		in.Orders = append(in.Orders, callOff(w))
	case 9, 10:
		in.Orders = append(in.Orders, Order{Kind: SetSpeed, By: player, Speed: Speeds[draw(len(Speeds))]})
	}
	return in
}

// A year with orders drawn by chance: only recipes, trials and capsules that come back change the number of cubes, see checkCubes, and none
// is left behind, see checkCapsules.
func TestAYearOfCapsules(t *testing.T) {
	t.Parallel()
	world := port(t, 1, aReserve, aPrinter, Thing{Printer, Cell{16, 10}, Starboard}, aCapsule, Thing{Capsule, Cell{8, 34}, NoWay})
	draw, trips, short, told := lot(5), 0, 0, map[EventKind]int{}
	for range 365 * TicksPerDay {
		next, events := Step(world, chance(world, draw))
		checkCubes(t, world, next)
		world = next
		for _, e := range events {
			told[e.Kind]++
			if e.Kind == CapsuleBack {
				trips++
				if e.Why == ByRecall {
					short++
				}
			}
		}
	}
	t.Logf("%d trips, %d cut short, stock %v, %d departures asked, %d jumps, %d searches, known %v, trials %v", trips, short, world.Stock, told[DepartureAsked], told[JumpEnded], told[SearchAsked], world.Known, world.Trials)
	if trips < 100 || short < 10 || told[DepartureAsked] < 10 || told[JumpEnded] < 5 || world.Stock[Steel] < 100 || told[SoftwareFound] != 4 || told[SearchAsked] < 6 || len(world.Listed()) != 10 ||
		told[TechnologyStudied] < 4 || len(world.Known) != 5+told[TechnologyStudied] || told[GoalChosen] < 20 || told[GoalDropped] < 5 || told[StudySet] < 20 || told[StudyDropped] < 20 {
		t.Errorf("hardly anything happened: %v", told)
	}
}

func TestAWorldWithACapsuleAwayIsSavedWhole(t *testing.T) {
	world := port(t, 9, aReserve, aPrinter, aCapsule)
	world, _ = Step(world, Input{Orders: []Order{choose(world, PlanetC)}})
	world, _ = live(world, 100, alone)
	world, _ = Step(world, Input{Orders: []Order{leaveNow(world)}})
	raw, _ := json.Marshal(world)
	read := World{Lore: lore}
	if err := json.Unmarshal(raw, &read); err != nil || !reflect.DeepEqual(read, world) || !read.Capsules[0].Away() || !read.Parting.Asked {
		t.Fatalf("it is another one: %v", err)
	}
	one, _ := live(world, 1000, alone)
	other, _ := live(read, 1000, alone)
	if !reflect.DeepEqual(one, other) {
		t.Error("it lives another way")
	}
	if after, _ := json.Marshal(world); string(after) != string(raw) {
		t.Error("the world given was written in")
	}
}

// crowded is a world with 10 printers and 10 capsules, all at work, and enough of all in the stock.
func crowded(b *testing.B) World {
	b.Helper()
	things := []Thing{{Reserve, Cell{38, 21}, NoWay}}
	for i := range 10 {
		things = append(things, Thing{Printer, Cell{[]int{12, 20, 28, 44, 52}[i%5], []int{14, 30}[i/5]}, Bow})
	}
	for i := range 10 {
		things = append(things, Thing{Capsule, Cell{[]int{15, 23, 31, 44, 52}[i%5], []int{6, 38}[i/5]}, NoWay})
	}
	world, _ := newWorld(1)
	plan, _, refusal, err := world.Deck.Sketch(nil, puts(things...))
	if err != nil || refusal.Why != "" {
		b.Fatal(err, refusal)
	}
	if why, refused := plan.Refuses(36, padsOf(plan)...); refused {
		b.Fatal("not a target: ", why)
	}
	world, _ = orderMarks(world, plan, padsOf(plan)...)
	for !world.Deck.same(plan) {
		world, _ = Step(world, Input{})
	}
	// All the recipes are followed, by two printers each, and nothing lacks.
	world = informed(world)
	world.Stock = make(Stock, len(lore.Materials))
	for i := range world.Stock {
		world.Stock[i] = 1 << 30
	}
	world, _ = Step(world, Input{})
	var in Input
	for i, p := range world.Printers {
		in.Orders = append(in.Orders, sets(RecipeKind(1+i%5), p.At).Orders...)
	}
	world, _ = Step(world, in)
	return world
}

func benchmark(b *testing.B, world World) {
	world, _ = live(world, 1000, alone)
	trips, trials, start := 0, world.Made(world.Goal), world.Tick
	for b.Loop() {
		var told []Event
		world, told = Step(world, Input{})
		trips += len(only(told, CapsuleBack))
	}
	days := float64(world.Tick-start) / TicksPerDay
	b.ReportMetric(float64(trips)/days, "trips/day")
	b.ReportMetric(float64(world.Made(world.Goal)-trials)/days, "trials/day")
}

func BenchmarkCapsules(b *testing.B) { benchmark(b, crowded(b)) }

// The worst that the file allows: five printers study without end, and all the rest is known, so capsules bring 24 cubes and recipes are short.
func BenchmarkStudies(b *testing.B) {
	from := written()
	from.Technologies[PowerWorks-1].Study.Trials = 1 << 40
	endless, err := NewLore(from, "endless", writtenSystems())
	if err != nil {
		b.Fatal(err)
	}
	world := learned(crowded(b), Tools, Hold, FastPrinting, ElectricCapsules, QuickRecharge)
	world.Lore = endless
	in := Input{Orders: []Order{{Kind: ChooseGoal, By: player, Technology: PowerWorks}}}
	for _, p := range world.Printers[5:] {
		in.Orders = append(in.Orders, Order{Kind: SetStudy, By: player, At: p.At})
	}
	world, _ = Step(world, in)
	benchmark(b, world)
}

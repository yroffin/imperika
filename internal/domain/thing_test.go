package domain

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

var (
	aReserve = Thing{Reserve, Cell{10, 21}, NoWay}
	aPrinter = Thing{Printer, Cell{30, 21}, Bow}
)

func puts(things ...Thing) (gestures []Gesture) {
	for _, t := range things {
		gestures = append(gestures, Gesture{Thing: &t})
	}
	return gestures
}

// sketched gives a plan after some gestures, which must all fit.
func sketched(t *testing.T, d Deck, gestures ...Gesture) Deck {
	t.Helper()
	plan, _, refusal, err := d.Sketch(nil, gestures)
	if err != nil || refusal.Why != "" {
		t.Fatalf("%v, %+v", err, refusal)
	}
	return plan
}

func TestThePrinterHasItsSides(t *testing.T) {
	at := Cell{10, 20}
	for way, want := range map[Way][]Cell{
		Bow:       {{9, 20}, {9, 21}, {9, 22}, {9, 23}, {14, 21}},
		Starboard: {{13, 19}, {12, 19}, {11, 19}, {10, 19}, {12, 24}},
		Stern:     {{14, 23}, {14, 22}, {14, 21}, {14, 20}, {9, 22}},
		Port:      {{10, 24}, {11, 24}, {12, 24}, {13, 24}, {11, 19}},
	} {
		if got := (Thing{Printer, at, way}).fronts(); !slices.Equal(got, want) {
			t.Errorf("%s: %v", way, got)
		}
	}
	if sides := aReserve.sides(); len(sides) != 16 || slices.ContainsFunc(sides, func(c Cell) bool { return aReserve.has(c) || aReserve.touches(c, c) }) {
		t.Errorf("beside: %v", sides)
	}
}

func TestAThingIsPlacedOnTheFloor(t *testing.T) {
	deck := FirstDeck()
	plan := sketched(t, deck, puts(aPrinter, aReserve)...)
	if plan.Count(Occupied) != 32 || !slices.Equal(plan.Things, []Thing{aReserve, aPrinter}) || !deck.MayBecome(plan) {
		t.Fatalf("got %+v", plan.Things)
	}
	if len(deck.Things) != 0 || deck.Count(Occupied) != 0 {
		t.Error("the deck given was written in")
	}
	if Cells(deck.Differs(plan)) != 32 || plan.Under(Cell{10, 21}).Walkable() {
		t.Error("its cells are not closed")
	}
	other := sketched(t, deck, puts(aReserve, aPrinter)...)
	if !other.same(plan) {
		t.Error("the order they come in makes another plan")
	}
	for name, c := range map[string]struct {
		thing Thing
		want  []Strip
	}{
		"on a wall":        {Thing{Reserve, Cell{4, 25}, NoWay}, []Strip{{4, 28, 1, Wall}, {5, 28, 1, Wall}, {6, 28, 1, Wall}, {7, 28, 1, Wall}}},
		"on a door":        {Thing{Reserve, Cell{20, 25}, NoWay}, []Strip{{20, 28, 1, Door}, {21, 28, 1, Door}, {22, 28, 1, Door}, {23, 28, 1, Door}}},
		"on the hull":      {Thing{Reserve, Cell{75, 21}, NoWay}, []Strip{{78, 21, 1, Hull}, {78, 22, 1, Hull}, {78, 23, 1, Hull}, {78, 24, 1, Hull}}},
		"on another thing": {Thing{Printer, Cell{13, 24}, Port}, []Strip{{13, 24, 1, Occupied}}},
	} {
		got, _, refusal, err := plan.Sketch(nil, puts(c.thing))
		if err != nil || refusal.Why != NoRoom || !slices.Equal(refusal.Strips, c.want) || !got.same(plan) {
			t.Errorf("%s: %v, %+v", name, err, refusal)
		}
	}
	for name, wrong := range map[string]Thing{
		"beside the grid":       {Reserve, Cell{77, 21}, NoWay},
		"before it":             {Reserve, Cell{-1, 21}, NoWay},
		"a reserve with a way":  {Reserve, Cell{10, 21}, Bow},
		"a printer without one": {Printer, Cell{10, 21}, NoWay},
		"an unknown way":        {Printer, Cell{10, 21}, "up"},
		"an unknown kind":       {"flower", Cell{10, 21}, NoWay},
	} {
		if _, _, _, err := deck.Sketch(nil, puts(wrong)); !errors.Is(err, ErrDraft) {
			t.Errorf("%s: %v", name, err)
		}
	}
	both := Gesture{Thing: &aReserve, Rub: &Rub{}}
	if _, _, _, err := deck.Sketch(nil, []Gesture{both}); !errors.Is(err, ErrDraft) {
		t.Errorf("two gestures in one: %v", err)
	}
}

func TestNoMoreThingsThanThat(t *testing.T) {
	var many []Thing
	for i := range MostThings + 1 {
		many = append(many, Thing{Reserve, Cell{10 + 5*(i%5), []int{5, 10, 14, 21, 30, 35, 40}[i/5]}, NoWay})
	}
	plan, _, refusal, err := FirstDeck().Sketch(nil, puts(many...))
	if err != nil || refusal.Why != TooManyThings || len(plan.Things) != MostThings {
		t.Fatalf("%d placed, %v, %+v", len(plan.Things), err, refusal)
	}
	if !FirstDeck().MayBecome(plan) {
		t.Error("as many as there may be is refused")
	}
}

// What is drawn over a thing leaves it, but for what clears.
func TestStrokesGoAroundAThing(t *testing.T) {
	plan := sketched(t, FirstDeck(), puts(aReserve, aPrinter)...)
	from, to := Cell{8, 20}, Cell{15, 27}
	zone := sketched(t, plan, draws(Common, from, to))
	if zone.Count(Common) != 64-16 || !slices.Equal(zone.Things, plan.Things) || zone.Count(Occupied) != 32 {
		t.Errorf("a zone: %d cells", zone.Count(Common))
	}
	wall := sketched(t, plan, draws(Wall, Cell{8, 22}, Cell{15, 22}))
	if wall.Count(Wall)-plan.Count(Wall) != 4 || wall.Count(Occupied) != 32 {
		t.Error("a wall went through")
	}
	if _, _, refusal, _ := plan.Sketch(nil, []Gesture{draws(Door, Cell{11, 22}, Cell{11, 22})}); refusal.Why != NoDoor {
		t.Errorf("a door: %+v", refusal)
	}
	// One cell of it is enough, and all of it goes, also outside of the rectangle.
	cleared := sketched(t, zone, draws(Corridor, Cell{13, 24}, Cell{16, 26}))
	if !slices.Equal(cleared.Things, []Thing{aPrinter}) || cleared.Count(Occupied) != 16 || cleared.Under(Cell{10, 21}) != Corridor || cleared.Under(Cell{9, 21}) != Common {
		t.Errorf("cleared: %+v", cleared.Things)
	}
	if !FirstDeck().MayBecome(cleared) {
		t.Error("cleared, it may not be a target")
	}
	// It takes the marks it covers, whole. Rubbing them out leaves it.
	under, aside := Mark{Line, Cell{8, 22}, Cell{20, 22}, NoWay}, Mark{Line, Cell{8, 26}, Cell{20, 26}, NoWay}
	got, marks, _, _ := FirstDeck().Sketch([]Mark{under, aside}, append(puts(aReserve), rubs(Cell{10, 21}, Cell{10, 21})))
	if !slices.Equal(marks, []Mark{aside}) || len(got.Things) != 1 {
		t.Errorf("marks: %+v", marks)
	}
	if _, _, refusal, _ := got.Sketch(nil, paints(under)); refusal.Why != NoFloor {
		t.Errorf("a mark over a thing: %+v", refusal)
	}
}

func TestAPlanThatLiesAboutItsThings(t *testing.T) {
	deck := FirstDeck()
	for name, spoil := range map[string]func(*Deck){
		"cells of nothing":    func(d *Deck) { d.Things = nil },
		"a thing on nothing":  func(d *Deck) { d.Things = append(d.Things, Thing{Reserve, Cell{50, 21}, NoWay}) },
		"a hole in one":       func(d *Deck) { *d = d.with(Cell{11, 22}, Corridor) },
		"moved by a cell":     func(d *Deck) { d.Things[0].At.X++ },
		"twice the same":      func(d *Deck) { d.Things = append(d.Things, d.Things[0]) },
		"one in place of two": func(d *Deck) { d.Things = []Thing{aReserve, aReserve} },
		"without a way":       func(d *Deck) { d.Things[1].Way = NoWay },
		"beside the grid":     func(d *Deck) { d.Things[0].At.X = 78 },
	} {
		plan := sketched(t, deck, puts(aReserve, aPrinter)...)
		spoil(&plan)
		if deck.MayBecome(plan) {
			t.Error(name)
		}
	}
}

func TestAThingMustBeOfUse(t *testing.T) {
	deck := FirstDeck()
	enclosed := draws(Wall, Cell{29, 20}, Cell{29, 27})
	for name, c := range map[string]struct {
		gestures []Gesture
		why      Refused
		strips   []Strip
	}{
		"a reserve alone":          {puts(aReserve), "", nil},
		"both":                     {puts(aReserve, aPrinter), "", nil},
		"a printer alone":          {puts(aPrinter), NoReserve, aPrinter.strips()},
		"its inputs behind a wall": {append(puts(aReserve, aPrinter), draws(Wall, Cell{29, 22}, Cell{29, 22})), NoAccess, []Strip{{29, 22, 1, Wall}}},
		"its output too":           {append(puts(aReserve, aPrinter), draws(Wall, Cell{34, 22}, Cell{34, 22})), NoAccess, []Strip{{34, 22, 1, Wall}}},
		"a wall where nobody goes": {append(puts(aReserve, aPrinter), draws(Wall, Cell{34, 23}, Cell{34, 24})), "", nil},
		"another thing before it":  {puts(aPrinter, Thing{Reserve, Cell{34, 22}, NoWay}), NoAccess, []Strip{{34, 22, 1, Occupied}}},
		"a cut comes first":        {append(puts(aPrinter), enclosed), CutOff, nil},
	} {
		refusal, refused := sketched(t, deck, c.gestures...).Refuses(36)
		if refusal.Why != c.why || refused != (c.why != "") || c.strips != nil && !slices.Equal(refusal.Strips, c.strips) {
			t.Errorf("%s: %+v", name, refusal)
		}
	}
	// A door is a floor to stand on.
	through := sketched(t, deck, append([]Gesture{draws(Wall, Cell{18, 20}, Cell{18, 27}), draws(Door, Cell{18, 25}, Cell{18, 25})}, puts(Thing{Reserve, Cell{4, 21}, NoWay}, Thing{Printer, Cell{14, 24}, Bow})...)...)
	if refusal, refused := through.Refuses(36); refused || through.Under(Cell{18, 25}) != Door {
		t.Errorf("through a door: %+v", refusal)
	}
	// A reserve needs one cell of floor, and one is enough.
	boxed := sketched(t, deck, append(puts(Thing{Reserve, Cell{4, 21}, NoWay}), draws(Wall, Cell{3, 20}, Cell{8, 20}), draws(Wall, Cell{3, 25}, Cell{8, 25}), draws(Wall, Cell{8, 20}, Cell{8, 24}), draws(Wall, Cell{3, 20}, Cell{3, 25}))...)
	if refusal, _ := boxed.Refuses(36); refusal.Why != NoAccess || Cells(refusal.Strips) != 16 {
		t.Errorf("walled in: %+v", refusal)
	}
	if refusal, refused := boxed.with(Cell{8, 23}, Corridor).Refuses(36); refused {
		t.Errorf("one cell: %+v", refusal)
	}
	// The cells it takes are no longer those of the room.
	small := paint(paint(deck, Corridor, Cell{2, 29}, Cell{38, 46}), Engines, Cell{10, 32}, Cell{15, 38})
	if _, refused := small.Refuses(36); refused {
		t.Fatal("42 cells are enough")
	}
	if refusal, _ := sketched(t, small, puts(Thing{Reserve, Cell{10, 32}, NoWay})...).Refuses(36); refusal.Why != TooSmall || refusal.Room != Engines {
		t.Errorf("under a thing: %+v", refusal)
	}
}

// Those aboard make a thing as they make a wall, and take it away as well.
func TestAThingIsBuiltAndTakenAway(t *testing.T) {
	world, _ := newWorld(7)
	target := sketched(t, world.Deck, puts(aReserve, aPrinter)...)
	world, told := orderWorks(world, target)
	if got := only(told, WorksOrdered); len(got) != 1 || got[0].Cells != 32 || !slices.Equal(got[0].Target.Things, target.Things) {
		t.Fatalf("got %+v", got)
	}
	partly := false
	for range 30 {
		world, _ = Step(world, Input{})
	}
	for !world.Deck.same(target) {
		next, _ := Step(world, Input{})
		checkWorks(t, world, next)
		world = next
		partly = partly || len(world.Deck.Things) > 0 && world.Deck.Count(Occupied)%16 != 0
		if world.Tick > 2000 {
			t.Fatal("not reached")
		}
	}
	if !partly {
		t.Error("a thing is there from its first cell")
	}
	t.Logf("a reserve and a printer in %d ticks", world.Tick)
	world, _ = orderWorks(world, FirstDeck())
	world, events, ticks := finished(t, world, 2000)
	if len(world.Deck.Things) != 0 || world.Deck.Things == nil || len(only(events, WorksDone)) != 1 {
		t.Errorf("after %d ticks: %+v", ticks, world.Deck.Things)
	}
}

// Moved by a cell or turned, it is another one: the first goes, whole, before the second comes.
func TestAThingInThePlaceOfAnother(t *testing.T) {
	for name, next := range map[string]Thing{
		"moved":          {Printer, Cell{31, 21}, Bow},
		"turned":         {Printer, Cell{30, 21}, Starboard},
		"another":        {Reserve, Cell{30, 21}, NoWay},
		"across, aslant": {Printer, Cell{28, 23}, Port},
	} {
		world, _ := newWorld(3)
		world, _ = orderWorks(world, sketched(t, world.Deck, puts(aReserve, aPrinter)...))
		world, _, _ = finished(t, world, 2000)
		target := sketched(t, FirstDeck(), puts(aReserve, next)...)
		if Cells(world.Deck.Differs(target)) < 16 {
			t.Errorf("%s: only %d cells differ", name, Cells(world.Deck.Differs(target)))
		}
		world, _ = orderWorks(world, target)
		for !world.Deck.same(target) {
			after, _ := Step(world, Input{})
			checkWorks(t, world, after)
			world = after
			if slices.Contains(world.Deck.Things, aPrinter) && slices.Contains(world.Deck.Things, next) {
				t.Fatalf("%s: both at once", name)
			}
			if world.Tick > 4000 {
				t.Fatalf("%s: not reached", name)
			}
		}
	}
}

// Dropped halfway, it goes; wanted again halfway, it is ended.
func TestAThingLeftHalfway(t *testing.T) {
	world, _ := newWorld(5)
	target := sketched(t, world.Deck, puts(aReserve)...)
	halfway := func(after Deck) {
		t.Helper()
		world, _ = orderWorks(world, after)
		for made := 0; made < 4 || made > 12; made = world.Deck.Count(Occupied) {
			next, _ := Step(world, Input{})
			checkWorks(t, world, next)
			world = next
			if world.Tick > 5000 {
				t.Fatal("never halfway")
			}
		}
	}
	halfway(target)
	halfway(FirstDeck())
	world, _ = orderWorks(world, target)
	if world, _, _ = finished(t, world, 2000); !slices.Equal(world.Deck.Things, []Thing{aReserve}) {
		t.Errorf("got %+v", world.Deck.Things)
	}
}

func TestTheFirstStock(t *testing.T) {
	world, _ := newWorld(1)
	if want := kept(map[Material]int{IronOre: 32, Coal: 32}); !slices.Equal(world.Stock, want) || len(want) != 1+10 {
		t.Errorf("got %v", world.Stock)
	}
	next, _ := orderWorks(world, sketched(t, world.Deck, puts(aReserve)...))
	if !reflect.DeepEqual(next.Stock, world.Stock) {
		t.Error("nothing uses it yet")
	}
}

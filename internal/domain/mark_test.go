package domain

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// The corridor of the first deck goes from (2, 20) to (77, 27), between two walls.
var (
	anArrow   = Mark{Arrow, Cell{30, 21}, Cell{33, 22}, Bow}
	aLine     = Mark{Line, Cell{20, 24}, Cell{50, 24}, NoWay}
	aWalkway  = Mark{Walkway, Cell{40, 20}, Cell{45, 27}, NoWay}
	aLanding  = Mark{Landing, Cell{10, 30}, Cell{21, 41}, NoWay}
	fourMarks = []Mark{anArrow, aLine, aWalkway, aLanding}
)

func paints(marks ...Mark) (gestures []Gesture) {
	for _, m := range marks {
		gestures = append(gestures, Gesture{Mark: &m})
	}
	return gestures
}

func draws(as Place, from, to Cell) Gesture { return Gesture{Stroke: &Stroke{as, from, to}} }
func rubs(from, to Cell) Gesture            { return Gesture{Rub: &Rub{from, to}} }

// orderMarks lives a tick with marks ordered, and maybe another target.
func orderMarks(w World, target Deck, marks ...Mark) (World, []Event) {
	return Step(w, Input{Orders: []Order{{Kind: OrderWorks, By: player, Target: target, Marks: marks}}})
}

func TestAMarkHasTheSizeOfItsKind(t *testing.T) {
	to := func(wide, deep int) Cell { return Cell{2 + wide - 1, 20 + deep - 1} }
	at := Cell{2, 20}
	for name, c := range map[string]struct {
		mark Mark
		want bool
	}{
		"an arrow to the bow":        {Mark{Arrow, at, to(4, 2), Bow}, true},
		"to the stern":               {Mark{Arrow, at, to(4, 2), Stern}, true},
		"to port":                    {Mark{Arrow, at, to(2, 4), Port}, true},
		"to starboard":               {Mark{Arrow, at, to(2, 4), Starboard}, true},
		"across its way":             {Mark{Arrow, at, to(2, 4), Bow}, false},
		"without a way":              {Mark{Arrow, at, to(4, 2), NoWay}, false},
		"with an unknown way":        {Mark{Arrow, at, to(4, 2), "up"}, false},
		"an arrow too long":          {Mark{Arrow, at, to(5, 2), Bow}, false},
		"a line along x":             {Mark{Line, at, to(2, 1), NoWay}, true},
		"along z":                    {Mark{Line, at, to(1, 8), NoWay}, true},
		"a line of one cell":         {Mark{Line, at, to(1, 1), NoWay}, false},
		"a line too wide":            {Mark{Line, at, to(8, 2), NoWay}, false},
		"a line with a way":          {Mark{Line, at, to(2, 1), Bow}, false},
		"the smallest walkway":       {Mark{Walkway, at, to(2, 2), NoWay}, true},
		"over the whole corridor":    {Mark{Walkway, at, to(76, 8), NoWay}, true},
		"a walkway of one cell wide": {Mark{Walkway, at, to(8, 1), NoWay}, false},
		"a landing pad":              {aLanding, true},
		"a landing pad too small":    {Mark{Landing, Cell{10, 30}, Cell{20, 41}, NoWay}, false},
		"an unknown kind":            {Mark{"flower", at, to(2, 2), NoWay}, false},
		"from the wrong corner":      {Mark{Line, to(2, 1), at, NoWay}, false},
		"on a door":                  {Mark{Line, Cell{20, 17}, Cell{20, 22}, NoWay}, true},
		"on a wall":                  {Mark{Line, Cell{19, 17}, Cell{19, 22}, NoWay}, false},
		"on the hull":                {Mark{Line, Cell{1, 24}, Cell{5, 24}, NoWay}, false},
		"outside":                    {Mark{Line, Cell{-1, 24}, Cell{5, 24}, NoWay}, false},
		"far outside":                {Mark{Line, Cell{76, 24}, Cell{90, 24}, NoWay}, false},
	} {
		if got := FirstDeck().MayBear([]Mark{c.mark}); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	if long := (Mark{Line, Cell{0, 0}, Cell{LongestMark, 0}, NoWay}); long.shaped() {
		t.Error("a line of 81 cells")
	}
	if deck := FirstDeck(); !deck.MayBear(slices.Repeat([]Mark{aLine}, MostMarks)) || deck.MayBear(slices.Repeat([]Mark{aLine}, MostMarks+1)) {
		t.Error("500 at most")
	}
}

func TestTheGesturesOfADraftApplyInOrder(t *testing.T) {
	everywhere, door := [2]Cell{{0, 0}, {79, 47}}, Cell{18, 23}
	wall := draws(Wall, Cell{31, 20}, Cell{31, 25})
	for name, c := range map[string]struct {
		gestures []Gesture
		want     []Mark
	}{
		"painted, the last one on top":   {paints(fourMarks...), fourMarks},
		"the same one twice":             {paints(aLine, aLine), []Mark{aLine, aLine}},
		"a zone keeps them":              {append(paints(fourMarks...), draws(Common, everywhere[0], everywhere[1])), fourMarks},
		"clear keeps them":               {append(paints(fourMarks...), draws(Corridor, everywhere[0], everywhere[1])), fourMarks},
		"a wall takes those it covers":   {append(paints(fourMarks...), wall), []Mark{aWalkway, aLanding}},
		"for good":                       {append(paints(fourMarks...), wall, draws(Corridor, wall.Stroke.From, wall.Stroke.To)), []Mark{aWalkway, aLanding}},
		"rubbed out, whole":              {append(paints(fourMarks...), rubs(Cell{33, 22}, Cell{35, 23})), []Mark{aLine, aWalkway, aLanding}},
		"from any corner, all touched":   {append(paints(fourMarks...), rubs(Cell{45, 24}, Cell{40, 20})), []Mark{anArrow, aLanding}},
		"rubbed out where there is none": {append(paints(fourMarks...), rubs(Cell{70, 20}, Cell{70, 20})), fourMarks},
		"painted once the wall is gone":  {append([]Gesture{draws(Corridor, Cell{5, 19}, Cell{5, 19})}, paints(Mark{Line, Cell{5, 18}, Cell{5, 20}, NoWay})...), []Mark{{Line, Cell{5, 18}, Cell{5, 20}, NoWay}}},
		"a door put in an opening keeps them": {append([]Gesture{draws(Wall, Cell{10, 23}, Cell{17, 23}), draws(Wall, Cell{22, 23}, Cell{30, 23})},
			append(paints(Mark{Line, Cell{19, 22}, Cell{19, 25}, NoWay}), draws(Door, door, door))...), []Mark{{Line, Cell{19, 22}, Cell{19, 25}, NoWay}}},
	} {
		plan, marks, refusal, err := FirstDeck().Sketch(nil, c.gestures)
		if err != nil || refusal.Why != "" || !slices.Equal(marks, c.want) {
			t.Errorf("%s: got %+v, %+v, %v", name, marks, refusal, err)
		}
		if !plan.MayBear(marks) {
			t.Errorf("%s: it could not be ordered", name)
		}
	}
	// Rubbing out changes no cell, and the list given stays as it was.
	given := slices.Clone(fourMarks)
	if plan, marks, _, _ := FirstDeck().Sketch(given, []Gesture{rubs(everywhere[0], everywhere[1])}); !plan.same(FirstDeck()) || len(marks) != 0 || !slices.Equal(given, fourMarks) {
		t.Errorf("rubbed out everywhere: %+v, %+v", marks, given)
	}
}

func TestAMarkThatDoesNotFitStopsTheDraft(t *testing.T) {
	onAWall := Mark{Line, Cell{19, 18}, Cell{19, 20}, NoWay}
	_, marks, refusal, err := FirstDeck().Sketch(nil, append(paints(aLine, onAWall), rubs(aLine.From, aLine.To)))
	want := Refusal{Why: NoFloor, Strips: []Strip{{19, 19, 1, Wall}}}
	if err != nil || !reflect.DeepEqual(refusal, want) || !slices.Equal(marks, []Mark{aLine}) {
		t.Errorf("got %+v, %+v, %v", marks, refusal, err)
	}
	full := slices.Repeat([]Mark{aLine}, MostMarks)
	if _, marks, refusal, _ := FirstDeck().Sketch(full, paints(anArrow)); refusal.Why != TooManyMarks || len(marks) != MostMarks {
		t.Errorf("got %d marks, %+v", len(marks), refusal)
	}
	if _, _, refusal, _ := FirstDeck().Sketch(full, append([]Gesture{rubs(aLine.From, aLine.From)}, paints(anArrow)...)); refusal.Why != "" {
		t.Errorf("there is room again: %+v", refusal)
	}
}

func TestAGestureThatNoPageSends(t *testing.T) {
	outside := Mark{Line, Cell{70, 24}, Cell{80, 24}, NoWay}
	both := draws(Common, Cell{30, 24}, Cell{30, 24})
	both.Mark = &aLine
	for name, gestures := range map[string][]Gesture{
		"nothing":           {{}},
		"two at once":       {both},
		"a wrong size":      paints(Mark{Landing, Cell{10, 30}, Cell{11, 31}, NoWay}),
		"a mark outside":    paints(outside),
		"rubbed outside":    {rubs(Cell{0, 0}, Cell{0, 48})},
		"a wrong stroke":    {draws(Hull, Cell{30, 24}, Cell{30, 24})},
		"wrong, at the end": append(paints(Mark{Line, Cell{19, 18}, Cell{19, 20}, NoWay}), Gesture{}),
		"one too many":      slices.Repeat(paints(aLine), LongestDraft+1),
	} {
		if plan, _, _, err := FirstDeck().Sketch(nil, gestures); !errors.Is(err, ErrDraft) || plan.Rows != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestMarksAloneAreAnOrderAndNoWorks(t *testing.T) {
	w, _ := NewWorld(1)
	now, told := orderMarks(w, w.Target, aLine, anArrow)
	orders := only(told, WorksOrdered)
	if len(orders) != 1 || len(only(told, WorksDone)) != 0 || !slices.Equal(now.Marks, []Mark{aLine, anArrow}) || !slices.Equal(now.Painted(), now.Marks) {
		t.Fatalf("got %+v, %+v", now.Marks, orders)
	}
	if e := orders[0]; e.By != player || e.Why != ByPlayer || e.Cells != 0 || e.Added != 2 || e.Rubbed != 0 || !slices.Equal(e.Marks, now.Marks) || !e.Target.same(w.Target) {
		t.Errorf("got %+v", e)
	}
	if _, told := orderMarks(now, now.Target, aLine, anArrow); len(only(told, WorksOrdered)) != 0 {
		t.Error("it changes nothing, and leaves no event")
	}
	next, told := orderMarks(now, now.Target, anArrow, aLanding)
	if e := only(told, WorksOrdered)[0]; e.Added != 1 || e.Rubbed != 1 || !slices.Equal(next.Marks, []Mark{anArrow, aLanding}) {
		t.Errorf("the last order wins, as a whole: %+v", e)
	}
	bare, told := orderMarks(next, next.Target)
	if e := only(told, WorksOrdered)[0]; e.Rubbed != 2 || len(bare.Marks) != 0 {
		t.Errorf("all rubbed out: %+v", e)
	}
	if wrong, told := orderMarks(w, w.Target, Mark{Line, Cell{19, 18}, Cell{19, 20}, NoWay}); len(wrong.Marks) != 0 || len(only(told, WorksOrdered)) != 0 {
		t.Error("a mark on a wall was taken")
	}
}

func TestAMarkWaitsForItsFloor(t *testing.T) {
	w, _ := NewWorld(1)
	over := Mark{Line, Cell{5, 17}, Cell{5, 21}, NoWay}
	target, marks, _, err := w.Target.Sketch(nil, append([]Gesture{draws(Corridor, Cell{5, 19}, Cell{5, 19})}, paints(anArrow, over)...))
	if err != nil {
		t.Fatal(err)
	}
	w, _ = orderMarks(w, target, marks...)
	if !slices.Equal(w.Marks, marks) || !slices.Equal(w.Painted(), []Mark{anArrow}) {
		t.Fatalf("got %+v", w.Painted())
	}
	w, _, _ = finished(t, w, TicksPerDay)
	if !slices.Equal(w.Painted(), marks) {
		t.Errorf("once the wall is gone: %+v", w.Painted())
	}
}

// The same world with and without marks: nobody aboard lives otherwise, works or not.
func TestNobodyAboardKnowsTheMarks(t *testing.T) {
	bare, _ := NewWorld(7)
	target := bare.Target
	target, _, _ = target.Draw([]Stroke{{Common, Cell{10, 22}, Cell{25, 25}}})
	painted, _ := orderMarks(bare, target, fourMarks...)
	bare, _ = orderMarks(bare, target)
	if len(painted.Marks) != 4 || len(bare.Marks) != 0 {
		t.Fatal("the marks are not there")
	}
	for range TicksPerDay {
		bare, _ = Step(bare, Input{})
		painted, _ = Step(painted, Input{})
		if !reflect.DeepEqual(bare.Crew, painted.Crew) || bare.Random != painted.Random || !bare.Deck.same(painted.Deck) {
			t.Fatalf("tick %d: another life", bare.Tick)
		}
	}
}

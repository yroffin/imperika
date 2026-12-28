package domain

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// paint puts a place on a rectangle of a plan, but on what no works change.
func paint(d Deck, as Place, from, to Cell) Deck {
	for z := from.Z; z <= to.Z; z++ {
		for x := from.X; x <= to.X; x++ {
			if under := d.Under(Cell{x, z}); under != as && !slices.Contains(fixed, under) {
				d = d.with(Cell{x, z}, as)
			}
		}
	}
	return d
}

func TestWhatDiffersIsInStrips(t *testing.T) {
	plan, _ := ParseDeck("..DD", "GGGG", "I...")
	other, _ := ParseDeck(".DDG", "CCPP", "I..D")
	want := []Strip{{1, 0, 1, Dormitory}, {3, 0, 1, Greenhouse}, {0, 1, 2, Common}, {2, 1, 2, Brig}, {3, 2, 1, Dormitory}}
	if got := plan.Differs(other); !reflect.DeepEqual(got, want) || Cells(got) != 7 {
		t.Errorf("got %+v", got)
	}
	if got := plan.Differs(plan); got == nil || len(got) != 0 {
		t.Errorf("the same plan: %+v", got)
	}
}

func TestATargetKeepsWhatIsFixed(t *testing.T) {
	deck := FirstDeck()
	if zones := paint(deck, Common, Cell{0, 0}, Cell{79, 47}); !deck.MayBecome(zones) || zones.count(Common) != 2978 {
		t.Errorf("zones may go anywhere on the floor: %d", zones.count(Common))
	}
	shifted := Deck{Width: 80, Depth: 48, Rows: slices.Clone(deck.Rows)}
	shifted.Rows[20], shifted.Rows[21] = strings.Repeat(".", 81), strings.Repeat(".", 79)
	unknown := Deck{Width: 80, Depth: 48, Rows: slices.Clone(deck.Rows)}
	unknown.Rows[20] = strings.Replace(deck.Rows[20], ".", "?", 1)
	for name, target := range map[string]Deck{
		"nothing":                 {},
		"another size":            {Width: 80, Depth: 47, Rows: deck.Rows[:47]},
		"a size it has not":       {Width: 48, Depth: 80, Rows: deck.Rows},
		"rows of other lengths":   shifted,
		"an unknown sign":         unknown,
		"less hull":               deck.with(Cell{1, 20}, Corridor),
		"more hull":               deck.with(Cell{2, 20}, Hull),
		"floor outside":           deck.with(Cell{0, 0}, Corridor),
		"void inside":             deck.with(Cell{40, 24}, Void),
		"a wall for a hull":       deck.with(Cell{0, 20}, Wall),
		"a wall more":             deck.with(Cell{40, 24}, Wall),
		"a wall taken away":       deck.with(Cell{39, 10}, Corridor),
		"a door more":             deck.with(Cell{39, 10}, Door),
		"a door taken away":       deck.with(Cell{20, 19}, Corridor),
		"a wall instead of doors": deck.with(Cell{20, 19}, Wall),
	} {
		if deck.MayBecome(target) {
			t.Errorf("%s: accepted", name)
		}
		if w, told := ordered(sailing(1), Order{Kind: OrderWorks, By: player, Target: target}); !reflect.DeepEqual(w.Target, deck) || len(told) != 0 {
			t.Errorf("%s: it changed something, %+v", name, told)
		}
	}
}

func TestWhatIsRefused(t *testing.T) {
	plan := func(rows ...string) Deck {
		deck, err := ParseDeck(rows...)
		if err != nil {
			t.Fatal(err)
		}
		return deck
	}
	for name, c := range map[string]struct {
		deck Deck
		want Refusal
	}{
		"zones without a wall":       {plan("DGE", ".CP"), Refusal{}},
		"a wall that closes nothing": {plan("DGE", "##.", "PC."), Refusal{}},
		"no infirmary":               {plan("DGE"), Refusal{}},
		"by the corner only":         {plan("DG#", "E#.", "..#"), Refusal{Why: CutOff, Strips: []Strip{{2, 1, 1, Corridor}}}},
		"closed on all sides":        {plan("DGE..", "#####", "CC+P."), Refusal{Why: CutOff, Strips: []Strip{{0, 2, 2, Common}, {2, 2, 1, Door}, {3, 2, 1, Brig}, {4, 2, 1, Corridor}}}},
		"two pieces of one size":     {plan("DGE", "###", "CPP"), Refusal{Why: CutOff, Strips: []Strip{{0, 2, 1, Common}, {1, 2, 2, Brig}}}},
		"cut before too small":       {plan("D#."), Refusal{Why: CutOff, Strips: []Strip{{2, 0, 1, Corridor}}}},
		"no dormitory":               {plan("GE."), Refusal{Why: TooSmall, Room: Dormitory, Least: 1, Strips: []Strip{}}},
		"no greenhouse nor engines":  {plan("DD."), Refusal{Why: TooSmall, Room: Greenhouse, Least: 1, Strips: []Strip{}}},
		"no engines":                 {plan("DG."), Refusal{Why: TooSmall, Room: Engines, Least: 1, Strips: []Strip{}}},
	} {
		got, refused := c.deck.Refuses(1)
		if !reflect.DeepEqual(got, c.want) || refused != (c.want.Why != "") {
			t.Errorf("%s: %+v, %v", name, got, refused)
		}
	}
	if _, refused := FirstDeck().Refuses(36); refused {
		t.Error("the first deck is refused")
	}
}

// One cell for each of the 36 aboard, in each of the rooms they need.
func TestEachHasTheirCell(t *testing.T) {
	for _, room := range needed {
		small, kept := FirstDeck(), 0
		for _, cell := range small.cells(room) {
			if kept < 36 {
				kept++
			} else {
				small = small.with(cell, Corridor)
			}
		}
		if _, refused := small.Refuses(36); refused {
			t.Errorf("36 cells of %s are enough", room)
		}
		less := small.with(small.cells(room)[35], Corridor)
		refusal, _ := less.Refuses(36)
		if refusal.Why != TooSmall || refusal.Room != room || refusal.Least != 36 || Cells(refusal.Strips) != 35 {
			t.Errorf("35 cells of %s: %+v", room, refusal)
		}
		// Refused, it changes nothing, and says nothing.
		before := sailing(1)
		before.Crew = make([]Person, 36)
		for i, cell := range before.Deck.cells(Corridor)[:36] {
			before.Crew[i] = Person{Who: Who{Robot: i + 1}, At: cell, Room: Corridor, Left: 100}
		}
		alone, _ := Step(before, Input{})
		if after, told := Step(before, Input{Orders: []Order{{Kind: OrderWorks, By: player, Target: less}}}); !reflect.DeepEqual(after, alone) || len(told) != 0 {
			t.Errorf("35 cells of %s, ordered: %+v", room, told)
		}
		if after, told := Step(before, Input{Orders: []Order{{Kind: OrderWorks, By: player, Target: small}}}); !reflect.DeepEqual(after.Target, small) || told[0].Kind != WorksOrdered {
			t.Errorf("36 cells of %s, ordered: %+v", room, told)
		}
	}
}

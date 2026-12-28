package domain

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// drawn gives a small plan after some strokes.
func drawn(t *testing.T, strokes ...Stroke) []string {
	t.Helper()
	plan, err := ParseDeck("HHHHHH", "HD#..H", "HD+G.H", "H.....", " HHHHH")
	if err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(plan.Rows)
	got, err := plan.Draw(strokes)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plan.Rows, before) || got.Width != 6 || got.Depth != 5 || !plan.MayBecome(got) {
		t.Errorf("strokes %+v: the plan %v became %v", strokes, plan, got)
	}
	return got.Rows
}

func TestAStrokePaintsTheFloorAndNothingElse(t *testing.T) {
	everything := func(as Place) Stroke { return Stroke{as, Cell{0, 0}, Cell{5, 4}} }
	for name, c := range map[string]struct {
		strokes []Stroke
		want    []string
	}{
		"nothing":               {nil, []string{"HHHHHH", "HD#..H", "HD+G.H", "H.....", " HHHHH"}},
		"one cell":              {[]Stroke{{Brig, Cell{3, 1}, Cell{3, 1}}}, []string{"HHHHHH", "HD#P.H", "HD+G.H", "H.....", " HHHHH"}},
		"dormitory":             {[]Stroke{everything(Dormitory)}, []string{"HHHHHH", "HD#DDH", "HD+DDH", "HDDDDD", " HHHHH"}},
		"greenhouse":            {[]Stroke{everything(Greenhouse)}, []string{"HHHHHH", "HG#GGH", "HG+GGH", "HGGGGG", " HHHHH"}},
		"infirmary":             {[]Stroke{everything(Infirmary)}, []string{"HHHHHH", "HI#IIH", "HI+IIH", "HIIIII", " HHHHH"}},
		"engines":               {[]Stroke{everything(Engines)}, []string{"HHHHHH", "HE#EEH", "HE+EEH", "HEEEEE", " HHHHH"}},
		"common":                {[]Stroke{everything(Common)}, []string{"HHHHHH", "HC#CCH", "HC+CCH", "HCCCCC", " HHHHH"}},
		"brig":                  {[]Stroke{everything(Brig)}, []string{"HHHHHH", "HP#PPH", "HP+PPH", "HPPPPP", " HHHHH"}},
		"cleared":               {[]Stroke{everything(Corridor)}, []string{"HHHHHH", "H.#..H", "H.+..H", "H.....", " HHHHH"}},
		"the last one wins":     {[]Stroke{{Common, Cell{1, 3}, Cell{4, 3}}, {Brig, Cell{3, 1}, Cell{4, 3}}}, []string{"HHHHHH", "HD#PPH", "HD+PPH", "HCCPP.", " HHHHH"}},
		"in the other order":    {[]Stroke{{Brig, Cell{3, 1}, Cell{4, 3}}, {Common, Cell{1, 3}, Cell{4, 3}}}, []string{"HHHHHH", "HD#PPH", "HD+PPH", "HCCCC.", " HHHHH"}},
		"painted, then cleared": {[]Stroke{{Brig, Cell{1, 3}, Cell{5, 3}}, {Corridor, Cell{2, 3}, Cell{3, 3}}}, []string{"HHHHHH", "HD#..H", "HD+G.H", "HP..PP", " HHHHH"}},
	} {
		if got := drawn(t, c.strokes...); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestAStrokeMayStartFromAnyCorner(t *testing.T) {
	want := drawn(t, Stroke{Common, Cell{1, 1}, Cell{4, 3}})
	for _, s := range []Stroke{{Common, Cell{4, 3}, Cell{1, 1}}, {Common, Cell{1, 3}, Cell{4, 1}}, {Common, Cell{4, 1}, Cell{1, 3}}} {
		if got := drawn(t, s); !slices.Equal(got, want) {
			t.Errorf("%+v: got %q", s, got)
		}
	}
}

func TestADraftThatNoPageSends(t *testing.T) {
	deck, at := FirstDeck(), Cell{40, 24}
	stroke := Stroke{Common, at, at}
	for name, strokes := range map[string][]Stroke{
		"one too many":       slices.Repeat([]Stroke{stroke}, LongestDraft+1),
		"nothing to paint":   {{From: at, To: at}},
		"an unknown place":   {{"garden", at, at}},
		"a wall":             {{Wall, at, at}},
		"a door":             {{Door, at, at}},
		"hull":               {{Hull, at, at}},
		"void":               {{Void, at, at}},
		"before the grid":    {{Common, Cell{-1, 24}, at}},
		"above the grid":     {{Common, at, Cell{40, -1}}},
		"after the grid":     {{Common, at, Cell{80, 24}}},
		"below the grid":     {{Common, Cell{40, 48}, at}},
		"wrong, after a few": {stroke, stroke, {Common, at, Cell{40, 48}}},
	} {
		if got, err := deck.Draw(strokes); !errors.Is(err, ErrDraft) || got.Rows != nil {
			t.Errorf("%s: %v, %v", name, got.Rows, err)
		}
	}
	if _, err := deck.Draw(slices.Repeat([]Stroke{stroke}, LongestDraft)); err != nil {
		t.Errorf("a hundred strokes: %v", err)
	}
	if _, err := deck.Draw([]Stroke{{Common, Cell{0, 0}, Cell{79, 47}}}); err != nil {
		t.Errorf("from corner to corner: %v", err)
	}
}

// Whatever is drawn, it may be a target, and hull and void are those of the deck.
func TestNoStrokeChangesTheHull(t *testing.T) {
	deck, chance := FirstDeck(), uint64(7)
	draw := func(n int) int {
		value, next := Draw(chance)
		chance = next
		return int(value * float64(n))
	}
	for range 200 {
		var strokes []Stroke
		for range 1 + draw(12) {
			strokes = append(strokes, Stroke{Zones[draw(len(Zones))], Cell{draw(80), draw(48)}, Cell{draw(80), draw(48)}})
		}
		plan, err := deck.Draw(strokes)
		if err != nil || !deck.MayBecome(plan) {
			t.Fatalf("%+v: %v", strokes, err)
		}
		if cut, refused := plan.Refuses(0); refused {
			t.Fatalf("zones never cut the floor: %+v", cut)
		}
	}
}

// Drawn on the target during the works, a second order adds to the first.
func TestADraftDuringTheWorksAddsToTheTarget(t *testing.T) {
	first, _ := FirstDeck().Draw([]Stroke{{Common, Cell{50, 32}, Cell{59, 41}}})
	w, _ := NewWorld(1)
	w, _ = orderWorks(w, first)
	for w.Deck.Count(Common) < 20 {
		w, _ = Step(w, Input{})
	}
	second, _ := w.Target.Draw([]Stroke{{Brig, Cell{30, 22}, Cell{33, 25}}})
	w, _ = orderWorks(w, second)
	w, _, _ = finished(t, w, 1000)
	if w.Deck.Count(Common) != 100 || w.Deck.Count(Brig) != 16 || !reflect.DeepEqual(w.Deck, second) {
		t.Errorf("%d cells of the first, %d of the second", w.Deck.Count(Common), w.Deck.Count(Brig))
	}
}

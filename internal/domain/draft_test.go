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
	got, refusal, err := plan.Draw(strokes)
	if err != nil || refusal.Why != "" {
		t.Fatal(refusal, err)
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
		"cleared":               {[]Stroke{everything(Corridor)}, []string{"HHHHHH", "H....H", "H....H", "H.....", " HHHHH"}},
		"a wall along x":        {[]Stroke{{Wall, Cell{0, 3}, Cell{5, 3}}}, []string{"HHHHHH", "HD#..H", "HD+G.H", "H#####", " HHHHH"}},
		"a wall along z":        {[]Stroke{{Wall, Cell{3, 4}, Cell{3, 0}}}, []string{"HHHHHH", "HD##.H", "HD+#.H", "H..#..", " HHHHH"}},
		"a wall of one cell":    {[]Stroke{{Wall, Cell{4, 2}, Cell{4, 2}}}, []string{"HHHHHH", "HD#..H", "HD+G#H", "H.....", " HHHHH"}},
		"a wall over a door":    {[]Stroke{{Wall, Cell{1, 2}, Cell{3, 2}}}, []string{"HHHHHH", "HD#..H", "H###.H", "H.....", " HHHHH"}},
		"a wall on a wall":      {[]Stroke{{Wall, Cell{2, 1}, Cell{2, 1}}}, []string{"HHHHHH", "HD#..H", "HD+G.H", "H.....", " HHHHH"}},
		"a wall, then a zone":   {[]Stroke{{Wall, Cell{1, 3}, Cell{5, 3}}, {Common, Cell{1, 1}, Cell{5, 3}}}, []string{"HHHHHH", "HC#CCH", "HC+CCH", "H#####", " HHHHH"}},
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
		"a wall aslant":      {{Wall, at, Cell{41, 25}}},
		"a door of 2 cells":  {{Door, at, Cell{41, 24}}},
		"wrong after a door": {{Door, at, at}, {Common, at, Cell{40, 48}}},
		"hull":               {{Hull, at, at}},
		"void":               {{Void, at, at}},
		"before the grid":    {{Common, Cell{-1, 24}, at}},
		"above the grid":     {{Common, at, Cell{40, -1}}},
		"after the grid":     {{Common, at, Cell{80, 24}}},
		"below the grid":     {{Common, Cell{40, 48}, at}},
		"wrong, after a few": {stroke, stroke, {Common, at, Cell{40, 48}}},
	} {
		if got, _, err := deck.Draw(strokes); !errors.Is(err, ErrDraft) || got.Rows != nil {
			t.Errorf("%s: %v, %v", name, got.Rows, err)
		}
	}
	if _, _, err := deck.Draw(slices.Repeat([]Stroke{stroke}, LongestDraft)); err != nil {
		t.Errorf("a hundred strokes: %v", err)
	}
	if _, _, err := deck.Draw([]Stroke{{Common, Cell{0, 0}, Cell{79, 47}}}); err != nil {
		t.Errorf("from corner to corner: %v", err)
	}
}

// anyStroke draws one by chance: a zone, a wall or a door.
func anyStroke(draw func(n int) int) Stroke {
	from, to := Cell{draw(80), draw(48)}, Cell{draw(80), draw(48)}
	switch as := append(slices.Clone(Zones), Wall, Wall, Wall, Door, Door)[draw(len(Zones)+5)]; as {
	case Door:
		return Stroke{as, from, from}
	case Wall:
		if to.Z = from.Z; draw(2) == 0 {
			to = Cell{from.X, draw(48)}
		}
		return Stroke{as, from, to}
	default:
		return Stroke{as, from, to}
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
			strokes = append(strokes, anyStroke(draw))
		}
		plan, _, err := deck.Draw(strokes)
		if err != nil || !deck.MayBecome(plan) || plan.Count(Hull) != 456 || plan.Count(Void) != deck.Count(Void) {
			t.Fatalf("%+v: %v", strokes, err)
		}
	}
}

// Drawn on the target during the works, a second order adds to the first.
func TestADraftDuringTheWorksAddsToTheTarget(t *testing.T) {
	first, _, _ := FirstDeck().Draw([]Stroke{{Common, Cell{50, 32}, Cell{59, 41}}})
	w, _ := NewWorld(1)
	w, _ = orderWorks(w, first)
	for w.Deck.Count(Common) < 20 {
		w, _ = Step(w, Input{})
	}
	second, _, _ := w.Target.Draw([]Stroke{{Brig, Cell{30, 22}, Cell{33, 25}}})
	w, _ = orderWorks(w, second)
	w, _, _ = finished(t, w, 1000)
	if w.Deck.Count(Common) != 100 || w.Deck.Count(Brig) != 16 || !reflect.DeepEqual(w.Deck, second) {
		t.Errorf("%d cells of the first, %d of the second", w.Deck.Count(Common), w.Deck.Count(Brig))
	}
}

func TestADoorFitsInTheWall(t *testing.T) {
	click := func(x, z int) Cell { return Cell{x, z} }
	for name, c := range map[string]struct {
		plan []string
		at   Cell
		want []string
	}{
		"around the cell":        {[]string{"HHHHHHHHHH", "H........H", "H########H", "H........H", "HHHHHHHHHH"}, click(4, 2), []string{"H#++++###H"}},
		"moved from a corner":    {[]string{"HHHHHHHHHH", "H........H", "H########H", "H........H", "HHHHHHHHHH"}, click(1, 2), []string{"H++++####H"}},
		"and from the other":     {[]string{"HHHHHHHHHH", "H........H", "H########H", "H........H", "HHHHHHHHHH"}, click(8, 2), []string{"H####++++H"}},
		"beside a wall across":   {[]string{"HHHHHHHHHH", "H..#.....H", "H########H", "H........H", "HHHHHHHHHH"}, click(4, 2), []string{"H###++++#H"}},
		"beside a door":          {[]string{"HHHHHHHHHHHH", "H..........H", "H++++######H", "H..........H", "HHHHHHHHHHHH"}, click(5, 2), []string{"H++++++++##H"}},
		"over the whole of it":   {[]string{"HHHHHHHH", "H......H", "H######H", "H######H", "H......H", "HHHHHHHH"}, click(3, 3), []string{"H++++##H", "H++++##H"}},
		"where it is as thick":   {[]string{"HHHHHHHHH", "H.......H", "H#######H", "H##.....H", "H.......H", "HHHHHHHHH"}, click(3, 2), []string{"H##++++#H", "H##.....H"}},
		"in a zone":              {[]string{"HHHHHHHH", "HDDDDDDH", "H######H", "HPPPPPPH", "HHHHHHHH"}, click(4, 2), []string{"H#++++#H"}},
		"a block, along x first": {[]string{"HHHHHHHH", "H......H", "H.####.H", "H.####.H", "H.####.H", "H.####.H", "H......H", "HHHHHHHH"}, click(3, 3), []string{"H.++++.H", "H.++++.H", "H.++++.H", "H.++++.H"}},
		"where it is thinner":    {[]string{"HHHHHHH", "H.....H", "H.###.H", "H.###.H", "H.###.H", "H.###.H", "H.###.H", "H.....H", "HHHHHHH"}, click(3, 4), []string{"H.+++.H", "H.+++.H", "H.+++.H", "H.+++.H", "H.###.H"}},
	} {
		plan, _ := ParseDeck(c.plan...)
		got, refusal, err := plan.Draw([]Stroke{{Door, c.at, c.at}})
		if err != nil || refusal.Why != "" || !slices.Equal(got.Rows[2:2+len(c.want)], c.want) {
			t.Errorf("%s: %q, %+v, %v", name, got.Rows, refusal, err)
		}
	}
	// Along the ship as well as across it.
	got, _, _ := FirstDeck().Draw([]Stroke{{Door, Cell{39, 10}, Cell{39, 10}}})
	if !reflect.DeepEqual(FirstDeck().Differs(got), []Strip{{39, 8, 1, Door}, {39, 9, 1, Door}, {39, 10, 1, Door}, {39, 11, 1, Door}}) {
		t.Errorf("got %+v", FirstDeck().Differs(got))
	}
}

// One leaves a gap in a wall, then puts a door there: it takes all of it, and what it lacks from the wall.
func TestADoorFitsInAnOpening(t *testing.T) {
	click := func(x, z int) Cell { return Cell{x, z} }
	for name, c := range map[string]struct {
		plan []string
		at   []Cell
		want []string
	}{
		"as wide as a door":          {[]string{"HHHHHHHHHH", "H........H", "H##....##H", "H........H", "HHHHHHHHHH"}, []Cell{click(3, 2), click(4, 2), click(5, 2), click(6, 2)}, []string{"H##++++##H"}},
		"narrower":                   {[]string{"HHHHHHHHHH", "H........H", "H###..###H", "H........H", "HHHHHHHHHH"}, []Cell{click(4, 2), click(5, 2)}, []string{"H##++++##H"}},
		"of a cell":                  {[]string{"HHHHHHHHHH", "H........H", "H####.###H", "H........H", "HHHHHHHHHH"}, []Cell{click(5, 2)}, []string{"H##++++##H"}},
		"beside a corner":            {[]string{"HHHHHHHHHH", "H........H", "H#...####H", "H#.......H", "HHHHHHHHHH"}, []Cell{click(2, 2), click(4, 2)}, []string{"H#++++###H"}},
		"against the hull":           {[]string{"HHHHHHHHHH", "H........H", "H####....H", "H........H", "HHHHHHHHHH"}, []Cell{click(5, 2), click(8, 2)}, []string{"H####++++H"}},
		"beside a door":              {[]string{"HHHHHHHHHHHH", "H..........H", "H++++....##H", "H..........H", "HHHHHHHHHHHH"}, []Cell{click(6, 2)}, []string{"H++++++++##H"}},
		"in a zone":                  {[]string{"HHHHHHHHHH", "HGGGGGGGGH", "H##GGGG##H", "HPPPPPPPPH", "HHHHHHHHHH"}, []Cell{click(4, 2)}, []string{"H##++++##H"}},
		"over the whole thickness":   {[]string{"HHHHHHHHHH", "H........H", "H##....##H", "H##....##H", "H........H", "HHHHHHHHHH"}, []Cell{click(4, 2), click(4, 3)}, []string{"H##++++##H", "H##++++##H"}},
		"across a narrow corridor":   {[]string{"HHHHHHHH", "HH....HH", "H#....#H", "H#....#H", "H#....#H", "H#....#H", "HHHHHHHH"}, []Cell{click(3, 3)}, []string{"H#....#H", "H#++++#H", "H#....#H", "H#....#H"}},
		"between two walls that end": {[]string{"HHHHHHHH", "H......H", "H#....#H", "H#....#H", "H#....#H", "H#....#H", "H#....#H", "H......H", "HHHHHHHH"}, []Cell{click(3, 2)}, []string{"H#++++#H", "H#....#H"}},
	} {
		plan, _ := ParseDeck(c.plan...)
		for _, at := range c.at {
			got, refusal, err := plan.Draw([]Stroke{{Door, at, at}})
			if err != nil || refusal.Why != "" || !slices.Equal(got.Rows[2:2+len(c.want)], c.want) {
				t.Errorf("%s, %v: %q, %+v, %v", name, at, got.Rows, refusal, err)
			}
		}
	}
	// A corner of the greenhouse walled off, with a gap: across the ship too, once the gap is in the other wall.
	box := []Stroke{{Wall, Cell{67, 2}, Cell{67, 12}}, {Wall, Cell{67, 12}, Cell{77, 12}}}
	for _, c := range []struct{ from, to, at Cell }{{Cell{71, 12}, Cell{74, 12}, Cell{72, 12}}, {Cell{67, 5}, Cell{67, 8}, Cell{67, 8}}} {
		solid, _, _ := FirstDeck().Draw(append(slices.Clone(box), Stroke{Wall, c.from, c.to}))
		got, refusal, _ := FirstDeck().Draw(append(slices.Clone(box), Stroke{Corridor, c.from, c.to}, Stroke{Door, c.at, c.at}))
		if refusal.Why != "" || Cells(solid.Differs(got)) != DoorWide || got.Under(c.from) != Door || got.Under(c.to) != Door {
			t.Errorf("%v: %+v, %+v", c.at, refusal, solid.Differs(got))
		}
	}
}

// A door that does not fit is told with its cell, and what comes after it is not drawn.
func TestADoorThatDoesNotFit(t *testing.T) {
	for name, c := range map[string]struct {
		plan []string
		at   Cell
		on   Place
	}{
		"on the floor":           {[]string{"HHHHHHHH", "H......H", "H######H", "H......H", "HHHHHHHH"}, Cell{3, 1}, Corridor},
		"in too wide a gap":      {[]string{"HHHHHHHHH", "H.......H", "H#.....#H", "H.......H", "HHHHHHHHH"}, Cell{3, 2}, Corridor},
		"in a gap beside a side": {[]string{"HHHHHHHH", "H.#..#.H", "H##..##H", "H......H", "HHHHHHHH"}, Cell{3, 2}, Corridor},
		"in a gap to nowhere":    {[]string{"HHHHHHHH", "H......H", "H#....#H", "HHHHHHHH"}, Cell{3, 2}, Corridor},
		"between the hull":       {[]string{"HHHHHH", "H....H", "H....H", "H....H", "HHHHHH"}, Cell{2, 2}, Corridor},
		"on a door":              {[]string{"HHHHHHHH", "H......H", "H#++++#H", "H......H", "HHHHHHHH"}, Cell{3, 2}, Door},
		"on the hull":            {[]string{"HHHHHHHH", "H......H", "H######H", "H......H", "HHHHHHHH"}, Cell{3, 0}, Hull},
		"on the void":            {[]string{"  HHHHHH", "HHH....H", "H######H", "H......H", "HHHHHHHH"}, Cell{0, 0}, Void},
		"in a wall too short":    {[]string{"HHHHH", "H...H", "H###H", "H...H", "HHHHH"}, Cell{2, 2}, Wall},
		"against the hull":       {[]string{"HHHHHHHH", "H######H", "H......H", "HHHHHHHH"}, Cell{3, 1}, Wall},
		"against a door":         {[]string{"HHHHHHHH", "H......H", "H++++++H", "H######H", "H......H", "HHHHHHHH"}, Cell{3, 3}, Wall},
		"of two thicknesses":     {[]string{"HHHHHHHH", "H......H", "H######H", "H###...H", "H......H", "HHHHHHHH"}, Cell{3, 2}, Wall},
		"at the foot of another": {[]string{"HHHHHHHH", "H..#...H", "H######H", "H......H", "HHHHHHHH"}, Cell{3, 2}, Wall},
	} {
		plan, _ := ParseDeck(c.plan...)
		first, after := Stroke{Common, Cell{4, 1}, Cell{4, 1}}, Stroke{Brig, Cell{0, 0}, Cell{4, 4}}
		if plan.Depth == 4 {
			after.To.Z = 3
		}
		want, _, _ := plan.Draw([]Stroke{first})
		if name == "on the floor" {
			c.at = Cell{2, 1}
		}
		got, refusal, err := plan.Draw([]Stroke{first, {Door, c.at, c.at}, after})
		if err != nil || !reflect.DeepEqual(refusal, Refusal{Why: NoDoor, Strips: []Strip{{c.at.X, c.at.Z, 1, c.on}}}) || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, %+v, %v", name, got.Rows, refusal, err)
		}
	}
}

// One walls off a part of a room, gives it a door, and paints it as a brig.
func TestABrigInOneDraft(t *testing.T) {
	box := []Stroke{{Wall, Cell{20, 34}, Cell{31, 34}}, {Wall, Cell{31, 34}, Cell{31, 45}}, {Wall, Cell{20, 34}, Cell{20, 45}}, {Brig, Cell{21, 35}, Cell{30, 45}}}
	door := append(slices.Clone(box), Stroke{Door, Cell{25, 34}, Cell{25, 34}})
	gap := append(slices.Clone(box), Stroke{Corridor, Cell{25, 34}, Cell{25, 34}})
	for name, c := range map[string]struct {
		strokes []Stroke
		why     Refused
		lit     int
	}{"without its door": {box, CutOff, 110}, "with its door": {door, "", 0}, "with a gap": {gap, "", 0}, "without any wall": {box[3:], "", 0}} {
		w, _ := NewWorld(1)
		target, refusal, err := w.Target.Draw(c.strokes)
		if err != nil || refusal.Why != "" || target.Count(Brig) != 110 {
			t.Fatalf("%s: %d cells, %+v, %v", name, target.Count(Brig), refusal, err)
		}
		if refusal, _ = w.Refuses(target); refusal.Why != c.why || Cells(refusal.Strips) != c.lit || c.lit > 0 && refusal.Strips[0].As != Brig {
			t.Errorf("%s: %+v", name, refusal)
		}
		next, told := orderWorks(w, target)
		if ordered := len(only(told, WorksOrdered)) == 1; ordered != (c.why == "") {
			t.Errorf("%s: %+v", name, told)
		} else if ordered {
			_, _, ticks := finished(t, next, 2000)
			t.Logf("%s: in %d ticks", name, ticks)
		}
	}
}

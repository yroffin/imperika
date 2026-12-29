package domain

import (
	"fmt"
	"slices"
)

// Paint is a kind of sign on a floor. No rule of the life aboard reads one, but a capsule needs its landing pad: see Deck.Refuses.
type Paint string

// Kinds of paint.
const (
	Arrow   Paint = "arrow"   // ArrowLong along its way, ArrowWide across
	Line    Paint = "line"    // straight, one cell wide
	Walkway Paint = "walkway" // a rectangle
	Landing Paint = "landing" // a square, LandingWide each way
)

// Paints lists them all.
var Paints = []Paint{Arrow, Line, Walkway, Landing}

// Way is where an arrow points to.
type Way string

// Ways: the bow is at the end of the larger x, starboard at the one of the larger z.
const (
	NoWay     Way = "" // for all but an arrow
	Bow       Way = "bow"
	Starboard Way = "starboard"
	Stern     Way = "stern"
	Port      Way = "port"
)

// Ways lists them all, those of an arrow by quarters of a turn.
var Ways = []Way{NoWay, Bow, Starboard, Stern, Port}

// Sizes of the marks, in cells.
const (
	ArrowLong    = 4
	ArrowWide    = 2
	LandingWide  = 12
	ShortestMark = 2 // of a line, and of each side of a walkway
	LongestMark  = 80
	// MostMarks is how many the deck may hold.
	MostMarks = 500
)

// Mark is a sign painted on the floor, over all the cells of a rectangle.
type Mark struct {
	Kind Paint `json:"kind"`
	// From is the corner with the smallest x and z, To the one with the largest, both included.
	From Cell `json:"from"`
	To   Cell `json:"to"`
	Way  Way  `json:"way"`
}

// shaped tells whether a mark has the size of its kind, and a way only when it is an arrow.
func (m Mark) shaped() bool {
	wide, deep := m.To.X-m.From.X+1, m.To.Z-m.From.Z+1
	if m.Kind != Arrow && m.Way != NoWay {
		return false
	}
	fits := func(side int) bool { return side >= ShortestMark && side <= LongestMark }
	switch m.Kind {
	case Arrow:
		switch m.Way {
		case Bow, Stern:
			return wide == ArrowLong && deep == ArrowWide
		case Starboard, Port:
			return wide == ArrowWide && deep == ArrowLong
		}
	case Line:
		return deep == 1 && fits(wide) || wide == 1 && fits(deep)
	case Walkway:
		return fits(wide) && fits(deep)
	case Landing:
		return wide == LandingWide && deep == LandingWide
	}
	return false
}

// touches tells whether a mark has a cell of a rectangle.
func (m Mark) touches(from, to Cell) bool {
	return m.From.X <= to.X && m.To.X >= from.X && m.From.Z <= to.Z && m.To.Z >= from.Z
}

// carries tells whether a mark is the pad of a capsule: the only mark that may lie under a thing.
func (m Mark) carries(t Thing) bool {
	return m.Kind == Landing && t.Kind == Capsule && t.At == Cell{m.From.X + PadAround, m.From.Z + PadAround}
}

// corners puts the smallest x and z first.
func corners(one, other Cell) (from, to Cell) {
	return Cell{min(one.X, other.X), min(one.Z, other.Z)}, Cell{max(one.X, other.X), max(one.Z, other.Z)}
}

// closed gives the cells of a rectangle where nobody can walk.
func (d Deck) closed(from, to Cell) []Strip {
	var strips []Strip
	for z := from.Z; z <= to.Z; z++ {
		for x := from.X; x <= to.X; x++ {
			if !d.open(Cell{x, z}) {
				strips = append(strips, Strip{x, z, 1, d.Under(Cell{x, z})})
			}
		}
	}
	return strips
}

// under gives the cells of a rectangle where a mark cannot be: nobody can walk there, but for the capsule of a pad.
func (d Deck) under(m Mark, from, to Cell) []Strip {
	strips := d.closed(from, to)
	if m.Kind != Landing || len(strips) == 0 {
		return strips
	}
	return slices.DeleteFunc(strips, func(s Strip) bool {
		t, stands := d.thingOn(Cell{s.X, s.Z})
		return stands && m.carries(t)
	})
}

// MayBear tells whether a list of marks can be painted on this plan: no more than MostMarks, each with the shape of its kind, on cells one can walk on, or under its capsule.
func (d Deck) MayBear(marks []Mark) bool {
	if len(marks) > MostMarks {
		return false
	}
	for _, m := range marks {
		if !m.shaped() || !d.has(m.From) || !d.has(m.To) || len(d.under(m, m.From, m.To)) > 0 {
			return false
		}
	}
	return true
}

// Rub is the rectangle where marks are rubbed out, from a corner to another.
type Rub struct {
	From Cell `json:"from"`
	To   Cell `json:"to"`
}

// Gesture is one step of a draft. It holds one of the four, and nothing else.
type Gesture struct {
	// Stroke changes the plan.
	Stroke *Stroke `json:"stroke"`
	// Mark is painted over the others.
	Mark *Mark `json:"mark"`
	// Rub takes away each mark it touches, whole.
	Rub *Rub `json:"rub"`
	// Thing is placed on the floor, over the zones and the marks. A capsule leaves its pad.
	Thing *Thing `json:"thing"`
}

// may tells whether a page may send a gesture for this plan.
func (d Deck) may(g Gesture) bool {
	held := 0
	for _, holds := range [4]bool{g.Stroke != nil, g.Mark != nil, g.Rub != nil, g.Thing != nil} {
		if holds {
			held++
		}
	}
	switch {
	case held != 1:
		return false
	case g.Stroke != nil:
		return d.has(g.Stroke.From) && d.has(g.Stroke.To) && g.Stroke.shaped()
	case g.Mark != nil:
		return d.has(g.Mark.From) && d.has(g.Mark.To) && g.Mark.shaped()
	case g.Rub != nil:
		return d.has(g.Rub.From) && d.has(g.Rub.To)
	}
	return d.has(g.Thing.At) && d.has(g.Thing.to()) && g.Thing.shaped()
}

// Sketch gives the plan and its marks after some gestures, in order. A mark that lies on a cell where nobody can walk, or that is
// one too many, is a refusal, like a door that does not fit: it stops there. So is a thing. A wall and a thing take away the marks they cover, but for the pad of a capsule.
func (d Deck) Sketch(marks []Mark, gestures []Gesture) (Deck, []Mark, Refusal, error) {
	if len(gestures) > LongestDraft {
		return Deck{}, nil, Refusal{}, fmt.Errorf("%w: %d strokes", ErrDraft, len(gestures))
	}
	for i, g := range gestures {
		if !d.may(g) {
			return Deck{}, nil, Refusal{}, fmt.Errorf("%w: stroke %d", ErrDraft, i+1)
		}
	}
	plan, marks := d, slices.Clone(marks)
	for _, g := range gestures {
		switch {
		case g.Rub != nil:
			from, to := corners(g.Rub.From, g.Rub.To)
			marks = slices.DeleteFunc(marks, func(m Mark) bool { return m.touches(from, to) })
		case g.Mark != nil:
			if closed := plan.under(*g.Mark, g.Mark.From, g.Mark.To); len(closed) > 0 {
				return plan, marks, Refusal{Why: NoFloor, Strips: closed}, nil
			}
			if len(marks) >= MostMarks {
				return plan, marks, Refusal{Why: TooManyMarks}, nil
			}
			marks = append(marks, *g.Mark)
		case g.Thing != nil:
			placed, refusal := plan.place(*g.Thing)
			if refusal.Why != "" {
				return plan, marks, refusal, nil
			}
			plan = placed
			marks = slices.DeleteFunc(marks, func(m Mark) bool { return m.touches(g.Thing.At, g.Thing.to()) && !m.carries(*g.Thing) })
		default:
			drawn, refusal, err := plan.Draw([]Stroke{*g.Stroke})
			if err != nil || refusal.Why != "" {
				return plan, marks, refusal, err
			}
			plan = drawn
			if g.Stroke.As == Wall {
				from, to := corners(g.Stroke.From, g.Stroke.To)
				marks = slices.DeleteFunc(marks, func(m Mark) bool { return m.touches(from, to) && plan.shuts(m, from, to) })
			}
		}
	}
	return plan, marks, Refusal{}, nil
}

// shuts tells whether nobody can walk any more on a cell of a mark, among those of a rectangle.
func (d Deck) shuts(m Mark, from, to Cell) bool {
	return len(d.under(m, Cell{max(m.From.X, from.X), max(m.From.Z, from.Z)}, Cell{min(m.To.X, to.X), min(m.To.Z, to.Z)})) > 0
}

// Painted gives the marks that show on the deck: those whose cells can all be walked on already. The others wait for the
// works. Their cells are floor in the target, so only those still closed on the deck are looked at.
func (w World) Painted() []Mark {
	if len(w.Marks) == 0 || w.Deck.same(w.Target) {
		return w.Marks
	}
	var waiting []Cell
	for z, row := range w.Deck.Rows {
		for x := range len(row) {
			if !floor[row[x]] && floor[w.Target.Rows[z][x]] {
				waiting = append(waiting, Cell{x, z})
			}
		}
	}
	if len(waiting) == 0 {
		return w.Marks
	}
	return slices.DeleteFunc(slices.Clone(w.Marks), func(m Mark) bool {
		return slices.ContainsFunc(waiting, func(c Cell) bool {
			if !m.touches(c, c) {
				return false
			}
			t, stands := w.Deck.thingOn(c)
			return !stands || !m.carries(t) // a capsule taken away stands on its pad until the end
		})
	})
}

// newMarks counts the marks of a list that another one lacks.
func newMarks(list, other []Mark) (count int) {
	had := make(map[Mark]int, len(other))
	for _, m := range other {
		had[m]++
	}
	for _, m := range list {
		if had[m]--; had[m] < 0 {
			count++
		}
	}
	return count
}

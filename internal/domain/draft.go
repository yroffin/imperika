package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Stroke is a gesture on a plan: it puts a place on the cells from one to another, both included, whichever comes first.
// Strokes only draw a target: neither the world, nor its orders, nor its journal know them.
type Stroke struct {
	// As is one of Zones, on a rectangle, Wall, on a straight line, or Door, on a single cell.
	As   Place `json:"as"`
	From Cell  `json:"from"`
	To   Cell  `json:"to"`
}

const (
	// LongestDraft is the most strokes in a draft.
	LongestDraft = 100
	// DoorWide is the cells a door takes along a wall, over its whole thickness.
	DoorWide = 4
)

// Zones lists what a stroke may paint. Corridor is the bare floor: it clears the others, walls and doors too.
var Zones = []Place{Dormitory, Greenhouse, Infirmary, Engines, Common, Brig, Corridor}

// ErrDraft refuses strokes that no page should send. A plan where nobody could live is not one: see Refuses.
var ErrDraft = errors.New("not a draft for this deck")

// Draw gives the plan after some strokes, in order. A zone only paints the floor. A wall replaces all but hull, void and
// things. The corridor clears things too, each one whole. A door that does not fit is a refusal: it stops there, and the plan has only the strokes before.
func (d Deck) Draw(strokes []Stroke) (Deck, Refusal, error) {
	if len(strokes) > LongestDraft {
		return Deck{}, Refusal{}, fmt.Errorf("%w: %d strokes", ErrDraft, len(strokes))
	}
	for i, s := range strokes {
		if !d.has(s.From) || !d.has(s.To) || !s.shaped() {
			return Deck{}, Refusal{}, fmt.Errorf("%w: stroke %d", ErrDraft, i+1)
		}
	}
	plan := make(sketch, len(d.Rows))
	for z, row := range d.Rows {
		plan[z] = []byte(row)
	}
	var refusal Refusal
	for _, s := range strokes {
		from, to := s.From, s.To
		if s.As == Corridor && len(d.Things) > 0 {
			d = d.clear(corners(from, to))
			for z, row := range d.Rows {
				plan[z] = []byte(row)
			}
		}
		if s.As == Door {
			var fits bool
			if from, to, fits = plan.door(s.From); !fits {
				refusal = Refusal{Why: NoDoor, Strips: []Strip{{s.From.X, s.From.Z, 1, Places[strings.IndexByte(Signs, plan.at(s.From))]}}}
				break
			}
		}
		plan.put(s.As, from, to)
	}
	drawn := Deck{Width: d.Width, Depth: d.Depth, Rows: make([]string, len(plan)), Things: d.Things}
	for z, row := range plan {
		drawn.Rows[z] = string(row)
	}
	return drawn, refusal, nil
}

// shaped tells whether a stroke has the shape of what it draws.
func (s Stroke) shaped() bool {
	switch s.As {
	case Wall:
		return s.From.X == s.To.X || s.From.Z == s.To.Z
	case Door:
		return s.From == s.To
	}
	return slices.Contains(Zones, s.As)
}

// has tells whether a cell is on the plan, void or not.
func (d Deck) has(c Cell) bool { return c.X >= 0 && c.Z >= 0 && c.X < d.Width && c.Z < d.Depth }

// sketch is a plan being drawn: unlike a Deck, it is written in place.
type sketch [][]byte

func (s sketch) at(c Cell) byte {
	if c.Z < 0 || c.Z >= len(s) || c.X < 0 || c.X >= len(s[c.Z]) {
		return Void.sign()
	}
	return s[c.Z][c.X]
}

// put writes a place on what it may replace, from a corner to another.
func (s sketch) put(as Place, from, to Cell) {
	paints := slices.Contains(Zones, as) && as != Corridor
	var over [256]bool
	for i, place := range Places {
		over[Signs[i]] = slices.Contains(Zones, place) || !paints && place != Occupied && !slices.Contains(fixed, place)
	}
	sign := as.sign()
	for z := min(from.Z, to.Z); z <= max(from.Z, to.Z); z++ {
		for x := min(from.X, to.X); x <= max(from.X, to.X); x++ {
			if over[s[z][x]] {
				s[z][x] = sign
			}
		}
	}
}

// door gives the cells that a door at this one takes, from a corner to another: DoorWide of them side by side, this one
// included, over the whole thickness of a wall, the same for all, with floor on both sides, which another door is not. In
// an opening of the wall, it takes all of it, and what it lacks from the wall. Among the places that fit, it is the one
// with its middle the nearest to the cell, or to the middle of the opening. A wall that can be crossed both ways is crossed
// where it is thinner. It is false when a door fits nowhere.
func (s sketch) door(c Cell) (from, to Cell, fits bool) {
	thinnest := 0
	for _, turned := range [2]bool{false, true} {
		w := wallLine{sketch: s, at: c, turned: turned}
		if w.open(0, 0) && !w.opening() {
			continue
		}
		nearest := -1
		for start := w.right - DoorWide + 1; start <= w.left; start++ {
			end := start + DoorWide - 1
			off := start + end - w.left - w.right
			off = max(off, -off)
			first, last, ok := w.thick(start)
			for along := start + 1; along <= end && ok; along++ {
				nextFirst, nextLast, nextOk := w.thick(along)
				ok = nextOk && nextFirst == first && nextLast == last
			}
			if !ok || nearest >= 0 && off >= nearest || nearest < 0 && fits && last-first >= thinnest {
				continue
			}
			from, to, fits, thinnest, nearest = w.cell(start, first), w.cell(end, last), true, last-first, off
		}
	}
	return from, to, fits
}

// wallLine is a wall seen from one of its cells, or from an opening in it: along the ship, or across it when turned.
type wallLine struct {
	sketch
	at     Cell
	turned bool
	// left and right are the ends, along the wall, of what a door must take: the opening, or the cell alone.
	left, right int
	// gap tells an opening. It goes from first to last across the wall.
	gap         bool
	first, last int
}

// cell is the one at some steps along the wall, and across it.
func (w *wallLine) cell(along, across int) Cell {
	if w.turned {
		return Cell{w.at.X + across, w.at.Z + along}
	}
	return Cell{w.at.X + along, w.at.Z + across}
}

func (w *wallLine) wall(along, across int) bool {
	return w.sketch.at(w.cell(along, across)) == Wall.sign()
}

// open tells whether there is floor: a door is not.
func (w *wallLine) open(along, across int) bool {
	sign := w.sketch.at(w.cell(along, across))
	return slices.ContainsFunc(Zones, func(zone Place) bool { return zone.sign() == sign })
}

// opening looks for the ends of the one around the cell. It is false when it is wider than a door, or not in a wall. It is
// as thick as the wall when it is the same at both ends, or one cell thick.
func (w *wallLine) opening() bool {
	left, right := 0, 0
	for right < DoorWide && w.open(right+1, 0) {
		right++
	}
	for left > -DoorWide && w.open(left-1, 0) {
		left--
	}
	if right-left >= DoorWide || !w.wall(left-1, 0) && !w.wall(right+1, 0) {
		return false
	}
	first, last, ok := w.thick(left - 1)
	if otherFirst, otherLast, otherOk := w.thick(right + 1); ok && otherOk && first == otherFirst && last == otherLast && last-first < DoorWide {
		w.first, w.last = first, last
	}
	w.left, w.right, w.gap = left, right, true
	return true
}

// thick gives the first and the last cell across the wall, at some steps along it: false when there is no floor on both
// sides. An opening is taken as if it were closed.
func (w *wallLine) thick(along int) (first, last int, ok bool) {
	inside := w.gap && along >= w.left && along <= w.right
	if inside {
		first, last = w.first, w.last
		for across := first; across <= last; across++ {
			if !w.open(along, across) && !w.wall(along, across) {
				return 0, 0, false
			}
		}
	} else if !w.wall(along, 0) {
		return 0, 0, false
	}
	for !inside && w.wall(along, first-1) {
		first--
	}
	for !inside && w.wall(along, last+1) {
		last++
	}
	return first, last, w.open(along, first-1) && w.open(along, last+1)
}

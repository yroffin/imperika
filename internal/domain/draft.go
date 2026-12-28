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
	// DoorWide is the cells of wall a door takes, over the whole thickness of the wall.
	DoorWide = 4
)

// Zones lists what a stroke may paint. Corridor is the bare floor: it clears the others, walls and doors too.
var Zones = []Place{Dormitory, Greenhouse, Infirmary, Engines, Common, Brig, Corridor}

// ErrDraft refuses strokes that no page should send. A plan where nobody could live is not one: see Refuses.
var ErrDraft = errors.New("not a draft for this deck")

// Draw gives the plan after some strokes, in order. A zone only paints the floor. The corridor and a wall replace all but
// hull and void. A door that does not fit is a refusal: it stops there, and the plan has only the strokes before.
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
		if s.As == Door {
			var fits bool
			if from, to, fits = plan.door(s.From); !fits {
				refusal = Refusal{Why: NoDoor, Strips: []Strip{{s.From.X, s.From.Z, 1, Places[strings.IndexByte(Signs, plan.at(s.From))]}}}
				break
			}
		}
		plan.put(s.As, from, to)
	}
	drawn := Deck{Width: d.Width, Depth: d.Depth, Rows: make([]string, len(plan))}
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
		over[Signs[i]] = slices.Contains(Zones, place) || !paints && !slices.Contains(fixed, place)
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

// door gives the cells of wall that a door at this one takes, from a corner to another: DoorWide of them side by side, this
// one included, over the whole thickness of the wall, the same for all, with floor on both sides, which another door is
// not. Among the places that fit, it is the one with its middle the nearest. A wall that can be crossed both ways is
// crossed where it is thinner. It is false when a door fits nowhere.
func (s sketch) door(c Cell) (from, to Cell, fits bool) {
	thinnest := 0
	for _, turned := range [2]bool{false, true} {
		// A cell from this one, by its steps along the wall and across it.
		cell := func(along, across int) Cell {
			if turned {
				return Cell{c.X + across, c.Z + along}
			}
			return Cell{c.X + along, c.Z + across}
		}
		wall := func(along, across int) bool { return s.at(cell(along, across)) == Wall.sign() }
		side := func(along, across int) bool {
			return slices.ContainsFunc(Zones, func(zone Place) bool { return zone.sign() == s.at(cell(along, across)) })
		}
		// The first and the last cell of the wall, across it.
		thick := func(along int) (first, last int, ok bool) {
			if !wall(along, 0) {
				return 0, 0, false
			}
			for wall(along, first-1) {
				first--
			}
			for wall(along, last+1) {
				last++
			}
			return first, last, side(along, first-1) && side(along, last+1)
		}
		for _, start := range [DoorWide]int{-2, -1, -3, 0} { // from the nearest middle
			first, last, ok := thick(start)
			for along := start + 1; along < start+DoorWide && ok; along++ {
				nextFirst, nextLast, nextOk := thick(along)
				ok = nextOk && nextFirst == first && nextLast == last
			}
			if !ok {
				continue
			}
			if !fits || last-first < thinnest {
				from, to, fits, thinnest = cell(start, first), cell(start+DoorWide-1, last), true, last-first
			}
			break
		}
	}
	return from, to, fits
}

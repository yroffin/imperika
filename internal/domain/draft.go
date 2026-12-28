package domain

import (
	"errors"
	"fmt"
	"slices"
)

// Stroke is a gesture on a plan: it puts a place on the cells from one to another, both included, whichever comes first.
// Strokes only draw a target: neither the world, nor its orders, nor its journal know them.
type Stroke struct {
	As   Place `json:"as"`
	From Cell  `json:"from"`
	To   Cell  `json:"to"`
}

// LongestDraft is the most strokes in a draft.
const LongestDraft = 100

// Zones lists what a stroke may paint. Corridor is the bare floor: it clears the others.
var Zones = []Place{Dormitory, Greenhouse, Infirmary, Engines, Common, Brig, Corridor}

// ErrDraft refuses strokes that no page should send. A plan where nobody could live is not one: see Refuses.
var ErrDraft = errors.New("not a draft for this deck")

// Draw gives the plan after some strokes, in order. A zone paints the floor of a rectangle, and leaves what is fixed.
func (d Deck) Draw(strokes []Stroke) (Deck, error) {
	if len(strokes) > LongestDraft {
		return Deck{}, fmt.Errorf("%w: %d strokes", ErrDraft, len(strokes))
	}
	rows := make([][]byte, len(d.Rows))
	for z, row := range d.Rows {
		rows[z] = []byte(row)
	}
	var kept [256]bool
	for _, place := range fixed {
		kept[place.sign()] = true
	}
	for i, s := range strokes {
		if !slices.Contains(Zones, s.As) || !d.has(s.From) || !d.has(s.To) {
			return Deck{}, fmt.Errorf("%w: stroke %d", ErrDraft, i+1)
		}
		sign := s.As.sign()
		for z := min(s.From.Z, s.To.Z); z <= max(s.From.Z, s.To.Z); z++ {
			for x := min(s.From.X, s.To.X); x <= max(s.From.X, s.To.X); x++ {
				if !kept[rows[z][x]] {
					rows[z][x] = sign
				}
			}
		}
	}
	drawn := Deck{Width: d.Width, Depth: d.Depth, Rows: make([]string, len(rows))}
	for z, row := range rows {
		drawn.Rows[z] = string(row)
	}
	return drawn, nil
}

// has tells whether a cell is on the plan, void or not.
func (d Deck) has(c Cell) bool { return c.X >= 0 && c.Z >= 0 && c.X < d.Width && c.Z < d.Depth }

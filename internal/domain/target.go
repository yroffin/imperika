package domain

import "slices"

// Strip is cells side by side in a row, from X on, all of the same place.
type Strip struct {
	X    int   `json:"x"`
	Z    int   `json:"z"`
	Long int   `json:"long"`
	As   Place `json:"as"`
}

// Differs gives what makes another plan of the same size out of this one: As is what the cells become. It is never
// nil.
func (d Deck) Differs(other Deck) []Strip {
	if d.same(other) {
		return []Strip{}
	}
	return other.strips(func(c Cell) bool { return other.Rows[c.Z][c.X] != d.Rows[c.Z][c.X] })
}

// Cells counts those of the strips.
func Cells(strips []Strip) (count int) {
	for _, s := range strips {
		count += s.Long
	}
	return count
}

func (d Deck) same(other Deck) bool { return slices.Equal(d.Rows, other.Rows) }

// strips joins the cells wanted that follow each other in a row, and are the same place.
func (d Deck) strips(wanted func(Cell) bool) []Strip {
	strips := []Strip{}
	for z, row := range d.Rows {
		for x := range len(row) {
			if !wanted(Cell{x, z}) {
				continue
			}
			if last := len(strips) - 1; last >= 0 && strips[last].Z == z && strips[last].X+strips[last].Long == x && row[x-1] == row[x] {
				strips[last].Long++
			} else {
				strips = append(strips, Strip{x, z, 1, d.Under(Cell{x, z})})
			}
		}
	}
	return strips
}

// with gives the plan with another place on a cell.
func (d Deck) with(c Cell, p Place) Deck {
	d.Rows = slices.Clone(d.Rows)
	row := []byte(d.Rows[c.Z])
	row[c.X] = p.sign()
	d.Rows[c.Z] = string(row)
	return d
}

// fixed lists what no works change: a target has them on the same cells as the deck.
var fixed = []Place{Void, Hull, Wall, Door}

// MayBecome tells whether a plan can be a target for this deck: of the same size, drawn with the signs known, and with
// the same cells for what is fixed. It does not tell whether one can live there: see Refuses.
func (d Deck) MayBecome(target Deck) bool {
	read, err := ParseDeck(target.Rows...)
	if err != nil || read.Width != d.Width || read.Depth != d.Depth || target.Width != d.Width || target.Depth != d.Depth {
		return false
	}
	for _, s := range d.Differs(target) {
		for x := s.X; x < s.X+s.Long; x++ {
			if slices.Contains(fixed, s.As) || slices.Contains(fixed, d.Under(Cell{x, s.Z})) {
				return false
			}
		}
	}
	return true
}

// Refused tells why one could not live on a deck.
type Refused string

// Reasons to refuse.
const (
	CutOff   Refused = "cut_off"   // the floor is in several pieces
	TooSmall Refused = "too_small" // a room that everyone needs has not a cell for each
)

// Reasons lists them all.
var Reasons = []Refused{CutOff, TooSmall}

// Refusal is a reason, and where.
type Refusal struct {
	Why Refused
	// Room is the one too small, which should have Least cells. For TooSmall only.
	Room  Place
	Least int
	// Strips are the pieces that cannot be reached from the largest one, or what the room has.
	Strips []Strip
}

// needed lists the rooms in which everyone aboard must be able to stand at once.
var needed = []Place{Dormitory, Greenhouse, Engines}

// Refuses judges a plan by itself, whatever it comes from, for this many people. It gives the first reason only, and
// false when there is none.
func (d Deck) Refuses(people int) (Refusal, bool) {
	if cut := d.cutOff(); len(cut) > 0 {
		return Refusal{Why: CutOff, Strips: cut}, true
	}
	for _, room := range needed {
		if d.Count(room) < people {
			return Refusal{Why: TooSmall, Room: room, Least: people,
				Strips: d.strips(func(c Cell) bool { return d.Under(c) == room })}, true
		}
	}
	return Refusal{}, false
}

// Refuses judges a plan for those aboard now: the same way for a draft and for an order.
func (w World) Refuses(plan Deck) (Refusal, bool) { return plan.Refuses(len(w.Crew)) }

// cutOff gives the floor that cannot be reached from its largest piece. Between two of the same size, the first by rows
// is the one kept.
func (d Deck) cutOff() []Strip {
	piece := make([]int, d.Width*d.Depth) // the number of the piece of each cell, 0 for what is not floor
	sizes := []int{0}
	for start := range piece {
		if piece[start] != 0 || !d.Under(Cell{start % d.Width, start / d.Width}).Walkable() {
			continue
		}
		number := len(sizes)
		piece[start] = number
		todo := []int{start}
		for i := 0; i < len(todo); i++ {
			at := Cell{todo[i] % d.Width, todo[i] / d.Width}
			for _, next := range [4]Cell{{at.X + 1, at.Z}, {at.X - 1, at.Z}, {at.X, at.Z + 1}, {at.X, at.Z - 1}} {
				if d.Under(next).Walkable() && piece[next.Z*d.Width+next.X] == 0 {
					piece[next.Z*d.Width+next.X] = number
					todo = append(todo, next.Z*d.Width+next.X)
				}
			}
		}
		sizes = append(sizes, len(todo))
	}
	largest := slices.Index(sizes, slices.Max(sizes))
	return d.strips(func(c Cell) bool { n := piece[c.Z*d.Width+c.X]; return n != 0 && n != largest })
}

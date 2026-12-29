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
	return other.strips(func(c Cell) bool { return d.differs(other, c) })
}

// differs tells whether a cell is another one in another plan of the same size: also when it is of another thing.
func (d Deck) differs(other Deck, c Cell) bool {
	sign := d.Rows[c.Z][c.X]
	if sign != other.Rows[c.Z][c.X] {
		return true
	}
	if sign != occupied {
		return false
	}
	one, _ := d.thingOn(c)
	another, _ := other.thingOn(c)
	return one != another
}

var occupied = Occupied.sign()

// Cells counts those of the strips.
func Cells(strips []Strip) (count int) {
	for _, s := range strips {
		count += s.Long
	}
	return count
}

func (d Deck) same(other Deck) bool {
	return slices.Equal(d.Rows, other.Rows) && slices.Equal(d.Things, other.Things)
}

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
var fixed = []Place{Void, Hull}

// MayBecome tells whether a plan can be a target for this deck: of the same size, drawn with the signs known, with
// the same cells for what is fixed, and with its things whole. It does not tell whether one can live there: see Refuses.
func (d Deck) MayBecome(target Deck) bool {
	read, err := ParseDeck(target.Rows...)
	if err != nil || read.Width != d.Width || read.Depth != d.Depth || target.Width != d.Width || target.Depth != d.Depth || !target.fitted() {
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
	NoDoor   Refused = "no_door"   // a door drawn does not fit there: only for a draft, as the two below
	// NoFloor is a mark painted where nobody can walk, TooManyMarks one past MostMarks.
	NoFloor      Refused = "no_floor"
	TooManyMarks Refused = "too_many_marks"
	// NoRoom is a thing placed on something else than floor, TooManyThings one past MostThings: only for a draft too.
	NoRoom        Refused = "no_room"
	TooManyThings Refused = "too_many_things"
	NoAccess      Refused = "no_access"     // a thing that nobody could use
	NoReserve     Refused = "no_reserve"    // a printer or a capsule, and no way into the stock
	NoPad         Refused = "no_pad"        // a capsule that is not in the middle of a landing pad
	CubesWaiting  Refused = "cubes_waiting" // no reserve can be used now, and cubes need one
)

// Reasons lists them all.
var Reasons = []Refused{CutOff, TooSmall, NoDoor, NoFloor, TooManyMarks, NoRoom, TooManyThings, NoAccess, NoReserve, NoPad, CubesWaiting}

// Refusal is a reason, and where.
type Refusal struct {
	Why Refused
	// Room is the one too small, which should have Least cells. For TooSmall only.
	Room  Place
	Least int
	// Strips are the pieces that cannot be reached from the largest one, what the room has, the cell of the door,
	// those where nobody can walk under a mark, or before a thing, those in the way of a thing, or the things at fault.
	Strips []Strip
}

// needed lists the rooms in which everyone aboard must be able to stand at once.
var needed = []Place{Dormitory, Greenhouse, Engines}

// Refuses judges a plan by itself with its marks, whatever it comes from, for this many people. It gives the first reason only, and
// false when there is none.
func (d Deck) Refuses(people int, marks ...Mark) (Refusal, bool) {
	if cut := d.cutOff(); len(cut) > 0 {
		return Refusal{Why: CutOff, Strips: cut}, true
	}
	for _, room := range needed {
		if least := people + d.lost(room); d.Count(room) < least {
			return Refusal{Why: TooSmall, Room: room, Least: least,
				Strips: d.strips(func(c Cell) bool { return d.Under(c) == room })}, true
		}
	}
	if refusal, refused := d.unusable(); refused {
		return refusal, true
	}
	if strips := d.withoutPad(marks); len(strips) > 0 {
		return Refusal{Why: NoPad, Strips: strips}, true
	}
	return Refusal{}, false
}

// Refuses judges a plan for those aboard now: the same way for a draft and for an order. Besides, they must be able to
// begin it, and to end it, see waiting: when all its floor is inside walls of today that stay, nobody can ever go there.
func (w World) Refuses(plan Deck, marks ...Mark) (Refusal, bool) {
	if refusal, refused := plan.Refuses(len(w.Crew), marks...); refused {
		return refusal, true
	}
	if !w.Deck.leadsTo(plan) {
		return Refusal{Why: CutOff, Strips: plan.strips(func(c Cell) bool { return plan.Under(c).Walkable() })}, true
	}
	return w.waiting(plan)
}

// lost counts the cells of a room before the printers and on the pads of the capsules: nobody stays there.
func (d Deck) lost(room Place) (count int) {
	counted := make([]bool, d.Width*d.Depth)
	note := func(c Cell) {
		if d.has(c) && d.Rows[c.Z][c.X] == room.sign() && !counted[c.Z*d.Width+c.X] {
			counted[c.Z*d.Width+c.X] = true
			count++
		}
	}
	for _, t := range d.Things {
		switch t.Kind {
		case Printer:
			for _, c := range t.fronts() {
				note(c)
			}
		case Capsule:
			for z := t.At.Z - PadAround; z <= t.to().Z+PadAround; z++ {
				for x := t.At.X - PadAround; x <= t.to().X+PadAround; x++ {
					note(Cell{x, z})
				}
			}
		}
	}
	return count
}

// leadsTo tells whether some floor of another plan is floor here too, or beside it. Its floor being in one piece, one can
// then make all of it, cell by cell.
func (d Deck) leadsTo(plan Deck) bool {
	for z, row := range plan.Rows {
		for x := range len(row) {
			if !floor[row[x]] {
				continue
			}
			for _, c := range [5]Cell{{x, z}, {x + 1, z}, {x - 1, z}, {x, z + 1}, {x, z - 1}} {
				if d.open(c) {
					return true
				}
			}
		}
	}
	return false
}

// cutOff gives the floor that cannot be reached from its largest piece. Between two of the same size, the first by rows
// is the one kept.
func (d Deck) cutOff() []Strip {
	piece := make([]int, d.Width*d.Depth) // the number of the piece of each cell, 0 for what is not floor
	sizes := []int{0}
	for start := range piece {
		if piece[start] != 0 || !d.open(Cell{start % d.Width, start / d.Width}) {
			continue
		}
		number := len(sizes)
		piece[start] = number
		todo := []int{start}
		for i := 0; i < len(todo); i++ {
			at := Cell{todo[i] % d.Width, todo[i] / d.Width}
			for _, next := range [4]Cell{{at.X + 1, at.Z}, {at.X - 1, at.Z}, {at.X, at.Z + 1}, {at.X, at.Z - 1}} {
				if d.open(next) && piece[next.Z*d.Width+next.X] == 0 {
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

// open tells whether a cell is floor, faster than its place.
func (d Deck) open(c Cell) bool {
	return c.X >= 0 && c.Z >= 0 && c.X < d.Width && c.Z < d.Depth && floor[d.Rows[c.Z][c.X]]
}

// joined tells whether the floor beside a cell stays in one piece around it, once it is closed as those given already
// are. When it is not, a longer way may still join it: see cuts.
func (d Deck) joined(c Cell, closed []Cell) bool {
	var around [8]bool // the cells around, in turn: those beside have an even number
	for i, step := range [8]Cell{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}} {
		cell := Cell{c.X + step.X, c.Z + step.Z}
		around[i] = d.open(cell) && !slices.Contains(closed, cell)
	}
	pieces := 0
	for i := 0; i < 8; i += 2 {
		if around[i] && !(around[i+1] && around[(i+2)%8]) {
			pieces++
		}
	}
	return pieces <= 1
}

// cuts tells, by its number row by row, which cell of floor would leave it in several pieces once closed, while those
// given already are. It goes everywhere once, and notes how far back each cell leads without the one it came from
// (Tarjan). The hull is all around: beside a cell of floor, there is always one.
func (d Deck) cuts(closed []Cell) []bool {
	const shut, unseen = -1, 0
	size, wide := d.Width*d.Depth, int32(d.Width)
	seen, back, from := make([]int32, size), make([]int32, size), make([]int32, size)
	side, cut := make([]uint8, size), make([]bool, size)
	for z, row := range d.Rows {
		for x := range len(row) {
			if !floor[row[x]] {
				seen[z*d.Width+x] = shut
			}
		}
	}
	for _, c := range closed {
		seen[c.Z*d.Width+c.X] = shut
	}
	count := int32(0)
	reach := func(cell, last int32) {
		count++
		seen[cell], back[cell], from[cell] = count, count, last
	}
	for start := range seen {
		if seen[start] != unseen {
			continue
		}
		ways := 0 // from the first cell, which leads to nothing before it
		at := int32(start)
		for reach(at, -1); at >= 0; {
			if side[at] < 4 {
				next := at + [4]int32{1, -1, wide, -wide}[side[at]]
				side[at]++
				switch {
				case seen[next] == unseen:
					reach(next, at)
					at = next
				case seen[next] != shut:
					back[at] = min(back[at], seen[next])
				}
				continue
			}
			last := from[at]
			switch {
			case last < 0:
			case from[last] < 0:
				ways++
			case back[at] >= seen[last]:
				cut[last] = true
			}
			if last >= 0 {
				back[last] = min(back[last], back[at])
			}
			at = last
		}
		cut[start] = ways > 1
	}
	return cut
}

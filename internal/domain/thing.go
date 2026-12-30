package domain

import (
	"cmp"
	"slices"
)

// ThingKind is what a thing is.
type ThingKind string

// Kinds of things.
const (
	// Reserve is a way into the stock of the ark: all of them open on the same one.
	Reserve ThingKind = "reserve"
	// Printer takes cubes on one side, and gives others on the opposite one.
	Printer ThingKind = "printer"
	// Capsule is the cradle of one that gathers, in the middle of a landing pad. It stays there while the capsule is away.
	Capsule ThingKind = "capsule"
)

// ThingKinds lists them all.
var ThingKinds = []ThingKind{Reserve, Printer, Capsule}

const (
	// ThingWide is the cells a thing takes each way.
	ThingWide = 4
	// MostThings is how many the deck may hold.
	MostThings = 32
)

// Thing stands on the deck, on a square of cells marked Occupied. It is known by its place: moved or turned, it is another one.
type Thing struct {
	Kind ThingKind `json:"kind"`
	// At is the corner with the smallest x and z.
	At Cell `json:"at"`
	// Way is where a printer gives what it makes: its inputs are on the opposite side. NoWay for the others.
	Way Way `json:"way"`
}

// to is the corner with the largest x and z.
func (t Thing) to() Cell { return Cell{t.At.X + ThingWide - 1, t.At.Z + ThingWide - 1} }

// shaped tells whether a thing has a kind, and a way only when it is a printer.
func (t Thing) shaped() bool {
	switch t.Kind {
	case Reserve, Capsule:
		return t.Way == NoWay
	case Printer:
		return t.Way != NoWay && slices.Contains(Ways, t.Way)
	}
	return false
}

// touches tells whether a thing has a cell of a rectangle.
func (t Thing) touches(from, to Cell) bool {
	last := t.to()
	return t.At.X <= to.X && last.X >= from.X && t.At.Z <= to.Z && last.Z >= from.Z
}

func (t Thing) has(c Cell) bool { return t.touches(c, c) }

// turned gives the cell of a printer, or beside it, that would be at this one from its corner if it gave to the bow.
func (t Thing) turned(c Cell) Cell {
	for range slices.Index(Ways, t.Way) - slices.Index(Ways, Bow) {
		c = Cell{ThingWide - 1 - c.Z, c.X}
	}
	return Cell{t.At.X + c.X, t.At.Z + c.Z}
}

// fronts gives the cells from where a printer is used: those before its four inputs, then the one before its output.
func (t Thing) fronts() []Cell {
	cells := make([]Cell, 0, ThingWide+1)
	for input := range ThingWide {
		cells = append(cells, t.turned(Cell{-1, input}))
	}
	return append(cells, t.turned(Cell{ThingWide, 1}))
}

// sides gives the cells beside a thing, corners left out.
func (t Thing) sides() []Cell {
	cells := make([]Cell, 0, 4*ThingWide)
	for i := range ThingWide {
		cells = append(cells, Cell{t.At.X + i, t.At.Z - 1}, Cell{t.At.X + i, t.At.Z + ThingWide}, Cell{t.At.X - 1, t.At.Z + i}, Cell{t.At.X + ThingWide, t.At.Z + i})
	}
	return cells
}

// zone gives the one that a thing is in: it has no floor of its own, so it is the one of most of the cells beside it, the first one met when
// they are equal.
func (d Deck) zone(t Thing) (in Place) {
	counts, most := map[Place]int{}, 0
	for _, c := range t.sides() {
		if as := d.Under(c); slices.Contains(Zones, as) {
			if counts[as]++; counts[as] > most {
				in, most = as, counts[as]
			}
		}
	}
	return in
}

// strips are the cells of a thing, row by row.
func (t Thing) strips() []Strip {
	strips := make([]Strip, ThingWide)
	for i := range strips {
		strips[i] = Strip{t.At.X, t.At.Z + i, ThingWide, Occupied}
	}
	return strips
}

// inOrder gives the things in the only order there is for them, by rows: two plans with the same ones are the same. It is never nil.
func inOrder(things []Thing) []Thing {
	sorted := append(make([]Thing, 0, len(things)), things...)
	slices.SortFunc(sorted, func(a, b Thing) int {
		return cmp.Or(cmp.Compare(a.At.Z, b.At.Z), cmp.Compare(a.At.X, b.At.X))
	})
	return sorted
}

// thingOn gives the thing that has a cell, or is to have it once it is whole.
func (d Deck) thingOn(c Cell) (Thing, bool) {
	for _, t := range d.Things {
		if t.has(c) {
			return t, true
		}
	}
	return Thing{}, false
}

// fitted tells whether the cells marked Occupied are those of the things of a plan, all whole and none over another.
func (d Deck) fitted() bool {
	if len(d.Things) > MostThings || d.Count(Occupied) != len(d.Things)*ThingWide*ThingWide {
		return false
	}
	for i, t := range d.Things {
		if !t.shaped() || !d.has(t.At) || !d.has(t.to()) || slices.ContainsFunc(d.Things[:i], func(other Thing) bool { return t.touches(other.At, other.to()) }) {
			return false
		}
		for z := t.At.Z; z <= t.to().Z; z++ {
			for x := t.At.X; x <= t.to().X; x++ {
				if d.Under(Cell{x, z}) != Occupied {
					return false
				}
			}
		}
	}
	return true
}

// place puts a thing on a plan, on bare floor or on zones. Otherwise it is a refusal, and the plan stays as it was.
func (d Deck) place(t Thing) (Deck, Refusal) {
	var full []Strip
	for z := t.At.Z; z <= t.to().Z; z++ {
		for x := t.At.X; x <= t.to().X; x++ {
			if as := d.Under(Cell{x, z}); !slices.Contains(Zones, as) {
				full = append(full, Strip{x, z, 1, as})
			}
		}
	}
	if len(full) > 0 {
		return d, Refusal{Why: NoRoom, Strips: full}
	}
	if len(d.Things) >= MostThings {
		return d, Refusal{Why: TooManyThings}
	}
	d.Things = inOrder(append(slices.Clone(d.Things), t))
	return d.fill(t, Occupied), Refusal{}
}

// clear takes away each thing that has a cell of a rectangle, whole: its floor is bare again.
func (d Deck) clear(from, to Cell) Deck {
	all := d.Things
	d.Things = make([]Thing, 0, len(all))
	for _, t := range all {
		if t.touches(from, to) {
			d = d.fill(t, Corridor)
		} else {
			d.Things = append(d.Things, t)
		}
	}
	return d
}

// fill puts a place on all the cells of a thing.
func (d Deck) fill(t Thing, as Place) Deck {
	d.Rows = slices.Clone(d.Rows)
	for z := t.At.Z; z <= t.to().Z; z++ {
		row := []byte(d.Rows[z])
		for x := t.At.X; x <= t.to().X; x++ {
			row[x] = as.sign()
		}
		d.Rows[z] = string(row)
	}
	return d
}

// unusable gives the reason why the things of a plan could not be used, false when there is none.
func (d Deck) unusable() (Refusal, bool) {
	var closed, users []Strip // users need a reserve
	reserves := false
	for _, t := range d.Things {
		reserves = reserves || t.Kind == Reserve
		if t.Kind != Reserve {
			users = append(users, t.strips()...)
		}
		if t.Kind != Printer {
			if !slices.ContainsFunc(t.sides(), d.open) {
				closed = append(closed, t.strips()...)
			}
			continue
		}
		for _, c := range t.fronts() {
			if !d.open(c) {
				closed = append(closed, Strip{c.X, c.Z, 1, d.Under(c)})
			}
		}
	}
	switch {
	case len(closed) > 0:
		return Refusal{Why: NoAccess, Strips: closed}, true
	case len(users) > 0 && !reserves:
		return Refusal{Why: NoReserve, Strips: users}, true
	}
	return Refusal{}, false
}

// noted lists a thing again after a cell of it of a thing was made or taken away: on the deck, a thing is there from its first cell to its last.
func (d Deck) noted(t Thing) Deck {
	left := false
	for z := t.At.Z; z <= t.to().Z && !left; z++ {
		for x := t.At.X; x <= t.to().X; x++ {
			left = left || d.Under(Cell{x, z}) == Occupied
		}
	}
	if there := slices.Contains(d.Things, t); left != there {
		if left {
			d.Things = inOrder(append(slices.Clone(d.Things), t))
		} else {
			d.Things = slices.DeleteFunc(slices.Clone(d.Things), func(other Thing) bool { return other == t })
		}
	}
	return d
}

// cleared tells whether the thing wanted on a cell may be made there: another one that stands in its way goes first, whole.
func (t *turn) cleared(c Cell) bool {
	wanted, _ := t.Target.thingOn(c)
	return !slices.ContainsFunc(t.Deck.Things, func(other Thing) bool { return other != wanted && other.touches(wanted.At, wanted.to()) })
}

package domain

import "slices"

// The works bring the deck to its target, cell by cell (ADR 0029). Nothing lists them: who is free looks for a cell that
// differs, changes it, and looks again.

const (
	// AwayLasts and MakeLasts are the ticks to take a zone away from a cell, down to the bare floor, which is corridor,
	// and to make one there.
	AwayLasts = 2
	MakeLasts = 4
	// WallAwayLasts and WallMakeLasts are the same for a wall and for a door.
	WallAwayLasts = 15
	WallMakeLasts = 30
)

// order gives the deck another target, the one of a player. The deck itself does not change yet.
func (t *turn) order(o Order) {
	if !t.Deck.MayBecome(o.Target) || t.Target.same(o.Target) {
		return
	}
	if _, refused := t.Refuses(o.Target); refused {
		return
	}
	cells := Cells(t.Target.Differs(o.Target))
	t.Target = o.Target
	t.record(Event{Kind: WorksOrdered, Why: ByPlayer, By: o.By, Target: o.Target, Cells: cells})
	t.end()
}

// end tells the end of the works, once the deck is its target.
func (t *turn) end() {
	if t.Deck.same(t.Target) {
		t.tell(WorksDone, ByWorks, "")
	}
}

// differs tells whether a cell of the deck is to be changed.
func (t *turn) differs(c Cell) bool { return t.Target.Rows[c.Z][c.X] != t.Deck.Rows[c.Z][c.X] }

// next is what to make on a cell that differs, empty when what is there must be taken away first: nothing is ever made
// over something else.
func (t *turn) next(c Cell) Place {
	if t.Deck.Under(c) == Corridor {
		return t.Target.Under(c)
	}
	return ""
}

// lasts gives the ticks of the work of someone, once beside their site.
func (t *turn) lasts(p *Person) int {
	away := p.Making == ""
	what := p.Making
	if away {
		what = t.Deck.Under(p.Site)
	}
	switch heavy := what == Wall || what == Door; {
	case heavy && away:
		return WallAwayLasts
	case heavy:
		return WallMakeLasts
	case away:
		return AwayLasts
	}
	return MakeLasts
}

// useful tells whether the work of someone still is: the target may have changed since they took it.
func (t *turn) useful(p *Person) bool { return t.differs(p.Site) && t.next(p.Site) == p.Making }

// change ends the work of someone. The floor never changes under anybody: it is false while there is someone. Those whose
// way goes through a new wall get another one: the floor is still in one piece.
func (t *turn) change(p *Person) bool {
	if t.taken(nil, p.Site) {
		return false
	}
	as := p.Making
	if as == "" {
		as = Corridor
	}
	t.Deck = t.Deck.with(p.Site, as)
	if as == Wall {
		for i := range t.Crew {
			if other := &t.Crew[i]; slices.Contains(other.Path, p.Site) {
				other.Path = t.Deck.Path(other.At, other.stop())
			}
		}
	}
	t.end()
	return true
}

// takeWork sends someone to the nearest work that can be done: nobody else stands on the cell, will stop there or works on
// it, and there is a cell beside it where they can stand. A wall must also leave the floor in one piece, those that others
// are making being there already. It is false when there is none.
func (t *turn) takeWork(p *Person) bool {
	if t.Deck.same(t.Target) {
		return false
	}
	// A search on the floor, from where they are: the first cell beside a work is the nearest. The same world always gives
	// the same one.
	wide := t.Deck.Width
	number := func(c Cell) int { return c.Z*wide + c.X }
	busy, seen := make([]bool, wide*t.Deck.Depth), make([]bool, wide*t.Deck.Depth)
	var walls []Cell
	var cuts []bool // only looked for when a wall may close a way
	for i := range t.Crew {
		if other := &t.Crew[i]; other != p {
			busy[number(other.stop())] = true
			if other.Task == Works {
				busy[number(other.Site)] = true
				if other.Making == Wall {
					walls = append(walls, other.Site)
				}
			}
		}
	}
	todo := append(make([]Cell, 0, 256), p.At)
	seen[number(p.At)] = true
	for i := 0; i < len(todo); i++ {
		at := todo[i]
		// The hull has two cells: beside a cell of floor, there is always one.
		beside := [4]Cell{{at.X + 1, at.Z}, {at.X - 1, at.Z}, {at.X, at.Z + 1}, {at.X, at.Z - 1}}
		for _, cell := range beside {
			if busy[number(at)] || busy[number(cell)] || !t.differs(cell) {
				continue
			}
			if t.next(cell) == Wall && !t.Deck.joined(cell, walls) {
				if cuts == nil {
					cuts = t.Deck.cuts(walls)
				}
				if cuts[number(cell)] {
					continue
				}
			}
			t.start(p, at, cell)
			return true
		}
		for _, cell := range beside {
			if !seen[number(cell)] && t.Deck.Under(cell).Walkable() {
				seen[number(cell)] = true
				todo = append(todo, cell)
			}
		}
	}
	return false
}

// start sends someone to a cell, to work on the one beside it.
func (t *turn) start(p *Person, at, site Cell) {
	p.Task, p.Site, p.Making, p.Since = Works, site, t.next(site), t.Tick
	if at == p.At {
		t.settle(p)
		return
	}
	p.Room, p.Path, p.Left = "", t.Deck.Path(p.At, at), 0
}

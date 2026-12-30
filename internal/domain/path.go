package domain

import (
	"math/bits"
	"slices"
	"sync"
)

// ground is the floor of a deck made ready for searches: several in a tick share it. A closed edge of one cell surrounds the
// grid, so a neighbour always exists.
type ground struct {
	// next has a number for each cell, row by row: closed, or unknown for floor. A search writes its way there, then puts back
	// what it changed.
	row  int
	next []int32
	// The floor again, a bit for each cell, words for each row, and what nearest spreads on it.
	words                             int
	bits, before, front, after, asked []uint64
	// Kept from a search to the next one.
	hoped, longer []reached
	changed       []int32
	// rows is the floor it was made from, once its tick is over.
	rows []string
	// What a tick writes again and again: it would be a lot to give back to the memory.
	cells          []Cell
	stops, leaving []place
}

// grounds keeps the last ones: the deck is most often the same at the next tick, and making it ready takes as long as a few searches.
// It is only there to be faster, no life depends on it.
var grounds sync.Pool

// reached is a cell to look at, by its number, the one it is reached from, and its place on the grid, as finding it again would be slow.
type reached struct{ cell, from, x, z int32 }

// The number of a cell is neither: the first ones are the edge.
const closed, unknown = 0, -1

func (g *ground) number(c Cell) int32 { return int32((c.Z+1)*g.row + c.X + 1) }

func (g *ground) cell(number int32) Cell {
	return Cell{X: int(number)%g.row - 1, Z: int(number)/g.row - 1}
}

// bit gives the word of a cell, and its bit in it.
func (g *ground) bit(c Cell) (int, uint64) {
	return (c.Z+1)*g.words + (c.X+1)/64, 1 << ((c.X + 1) % 64)
}

func (d Deck) ground() *ground {
	row, rows := d.Width+2, d.Depth+2
	g := &ground{row: row, next: make([]int32, row*rows), words: (row + 63) / 64,
		hoped: make([]reached, 0, 256), longer: make([]reached, 0, 256), changed: make([]int32, 0, 512)}
	size := g.words * rows
	all := make([]uint64, 5*size)
	g.bits, g.before, g.front, g.after, g.asked = all[:size], all[size:2*size], all[2*size:3*size], all[3*size:4*size], all[4*size:]
	for z, signs := range d.Rows {
		line, bits := g.next[(z+1)*row:][:row], g.bits[(z+1)*g.words:][:g.words]
		if z > 0 && signs == d.Rows[z-1] { // most are
			copy(line, g.next[z*row:])
			copy(bits, g.bits[z*g.words:])
			continue
		}
		for x := range len(signs) {
			if floor[signs[x]] {
				line[x+1] = unknown
				bits[(x+1)/64] |= 1 << ((x + 1) % 64)
			}
		}
	}
	return g
}

// set opens or closes a cell.
func (g *ground) set(c Cell, open bool) {
	at, bit := g.bit(c)
	if open {
		g.next[g.number(c)], g.bits[at] = unknown, g.bits[at]|bit
	} else {
		g.next[g.number(c)], g.bits[at] = closed, g.bits[at]&^bit
	}
}

// Path gives the cells of a shortest way, the first one after from, to included. It never goes diagonally, nor
// through what cannot be walked on, nor on the cells taken, but for its two ends. It is nil when there is no way, or
// nothing to walk.
func (d Deck) Path(from, to Cell, taken ...Cell) []Cell {
	if !d.open(from) || !d.open(to) {
		return nil
	}
	return d.ground().path(from, to, taken)
}

// path is Path, between two cells of the grid.
func (g *ground) path(from, to Cell, taken []Cell) []Cell {
	start, end := g.number(from), g.number(to)
	if from == to || g.next[start] == closed || g.next[end] == closed {
		return nil
	}
	// The search spreads from the end, so that each cell knows the next one of the way.
	row, next, changed := int32(g.row), g.next, g.changed[:0]
	for _, cell := range taken {
		if at := g.number(cell); next[at] == unknown {
			next[at] = closed
			changed = append(changed, at)
		}
	}
	next[start], next[end] = unknown, unknown
	if len(taken) > 0 && g.shut(start, end) {
		for _, at := range changed {
			next[at] = unknown
		}
		g.changed = changed
		return nil
	}
	// A step towards the start makes the whole way no longer than hoped, a step away makes it 2 longer: what is hoped
	// for is looked at first, then what is 2 longer, and so on (A*).
	hoped, longer := append(g.hoped[:0], reached{end, end, end % row, end / row}), g.longer[:0]
	startX, startZ := start%row, start/row
	for next[start] == unknown && len(hoped)+len(longer) > 0 {
		if len(hoped) == 0 {
			hoped, longer = longer, hoped
		}
		last := hoped[len(hoped)-1]
		hoped = hoped[:len(hoped)-1]
		if next[last.cell] != unknown {
			continue
		}
		next[last.cell] = last.from
		changed = append(changed, last.cell)
		x, z := last.x, last.z
		if cell := last.cell + 1; next[cell] == unknown {
			if x < startX {
				hoped = append(hoped, reached{cell, last.cell, x + 1, z})
			} else {
				longer = append(longer, reached{cell, last.cell, x + 1, z})
			}
		}
		if cell := last.cell - 1; next[cell] == unknown {
			if x > startX {
				hoped = append(hoped, reached{cell, last.cell, x - 1, z})
			} else {
				longer = append(longer, reached{cell, last.cell, x - 1, z})
			}
		}
		if cell := last.cell + row; next[cell] == unknown {
			if z < startZ {
				hoped = append(hoped, reached{cell, last.cell, x, z + 1})
			} else {
				longer = append(longer, reached{cell, last.cell, x, z + 1})
			}
		}
		if cell := last.cell - row; next[cell] == unknown {
			if z > startZ {
				hoped = append(hoped, reached{cell, last.cell, x, z - 1})
			} else {
				longer = append(longer, reached{cell, last.cell, x, z - 1})
			}
		}
	}
	var path []Cell
	if next[start] != unknown {
		length := 0
		for at := start; at != end; at = next[at] {
			length++
		}
		path = make([]Cell, 0, length)
		for at := start; at != end; {
			at = next[at]
			path = append(path, g.cell(at))
		}
	}
	for _, at := range changed {
		next[at] = unknown
	}
	g.hoped, g.longer, g.changed = hoped, longer, changed
	return path
}

// shut tells whether a cell is in a small pocket without the other one, in a crowd most often: the search would go through the
// whole deck before giving up.
func (g *ground) shut(from, other int32) bool {
	var pocket [12]int32
	pocket[0] = from
	size := 1
	for i := 0; i < size; i++ {
		for _, step := range [4]int32{1, -1, int32(g.row), -int32(g.row)} {
			cell := pocket[i] + step
			if g.next[cell] == closed {
				continue
			}
			if cell == other {
				return false
			}
			if slices.Contains(pocket[:size], cell) {
				continue
			}
			if size == len(pocket) {
				return false
			}
			pocket[size] = cell
			size++
		}
	}
	return true
}

// nearest gives the number of the first of some cells by the steps to walk, -1 when there is no way to any. Of those as near,
// it is the first given.
func (g *ground) nearest(from Cell, cells []Cell) int {
	clear(g.asked)
	for _, c := range cells {
		at, bit := g.bit(c)
		g.asked[at] |= bit
	}
	if !g.spread(from, func(low, high int) bool {
		var found uint64
		for i := low; i < high; i++ {
			found |= g.front[i] & g.asked[i]
		}
		return found != 0
	}) {
		return -1
	}
	return slices.IndexFunc(cells, func(c Cell) bool {
		at, bit := g.bit(c)
		return g.front[at]&bit != 0
	})
}

// nearestFit gives the first cell that fits by the steps to walk. Of those as near, it is the first one row by row.
func (g *ground) nearestFit(from Cell, fits func(Cell) bool) (fit Cell, some bool) {
	some = g.spread(from, func(low, high int) bool {
		for i := low; i < high; i++ {
			for left := g.front[i]; left != 0; left &= left - 1 {
				fit = Cell{i%g.words*64 + bits.TrailingZeros64(left) - 1, i/g.words - 1}
				if fits(fit) {
					return true
				}
			}
		}
		return false
	})
	return fit, some
}

// spread reaches the cells a step further each time, all those at the same distance at once, by whole words: it is several times faster
// than one by one. They are in front, between two words, until enough says to stop. It is false when none is left.
func (g *ground) spread(from Cell, enough func(low, high int) bool) bool {
	clear(g.before)
	clear(g.front)
	clear(g.after)
	at, bit := g.bit(from)
	g.front[at] = bit
	low, high := from.Z+1, from.Z+1 // the rows reached
	for !enough(low*g.words, (high+1)*g.words) {
		low, high = max(low-1, 1), min(high+1, len(g.bits)/g.words-2)
		if !g.further(low*g.words, (high+1)*g.words) {
			return false
		}
		g.before, g.front, g.after = g.front, g.after, g.before
	}
	return true
}

// further makes a step, from front to after. It is false when nothing more is reached.
func (g *ground) further(low, high int) bool {
	var some uint64
	// The edge around the grid is closed: what goes past the end of a row is never floor. On a grid, a step leads one further or one
	// back, never as far: only the last ones reached before are left out.
	if g.words == 2 { // as our decks: without a look at each bound, it is twice as fast
		size := high - low
		front, above, below := g.front[low:][:size], g.front[low-2:][:size], g.front[low+2:][:size]
		floor, before, after := g.bits[low:][:size], g.before[low:][:size], g.after[low:][:size]
		for i := 0; i+1 < len(front) && i+1 < len(above) && i+1 < len(below) && i+1 < len(floor) && i+1 < len(before) && i+1 < len(after); i += 2 {
			a, b := front[i], front[i+1]
			nextA := (a<<1 | a>>1 | b<<63 | above[i] | below[i]) & floor[i] &^ before[i]
			nextB := (b<<1 | b>>1 | a>>63 | above[i+1] | below[i+1]) & floor[i+1] &^ before[i+1]
			after[i], after[i+1] = nextA, nextB
			some |= nextA | nextB
		}
		return some != 0
	}
	for i := low; i < high; i++ {
		here := g.front[i]
		next := (here<<1 | here>>1 | g.front[i-1]>>63 | g.front[i+1]<<63 | g.front[i-g.words] | g.front[i+g.words]) & g.bits[i] &^ g.before[i]
		g.after[i] = next
		some |= next
	}
	return some != 0
}

// paths is the ground of the deck as it is now, made when first asked for.
func (t *turn) paths() *ground {
	if t.ground == nil {
		if kept, ok := grounds.Get().(*ground); ok && slices.Equal(kept.rows, t.Deck.Rows) {
			t.ground = kept
		} else {
			t.ground = t.Deck.ground()
		}
	}
	return t.ground
}

// done keeps the ground for the next tick.
func (t *turn) done() {
	if t.ground != nil {
		t.ground.rows = t.Deck.Rows
		grounds.Put(t.ground)
		t.ground = nil
	}
}

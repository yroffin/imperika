package domain

// Path gives the cells of a shortest way, the first one after from, to included. It never goes diagonally, nor
// through what cannot be walked on, nor on the cells taken, but for its two ends. It is nil when there is no way, or
// nothing to walk.
func (d Deck) Path(from, to Cell, taken ...Cell) []Cell {
	if from == to || !d.Under(from).Walkable() || !d.Under(to).Walkable() {
		return nil
	}
	// The search spreads from the end, so that each cell knows the next one of the way. A closed edge of one cell
	// surrounds the grid: a neighbour always exists.
	const closed, unknown = -1, 0
	row := d.Width*CellsPerTile + 2
	next := make([]int32, row*(d.Depth*CellsPerTile+2))
	for i := range next {
		next[i] = closed
	}
	number := func(c Cell) int32 { return int32((c.Z+1)*row + c.X + 1) }
	for i, tile := range d.Tiles {
		if tile.Walkable() {
			corner := int(number(Cell{X: i % d.Width * CellsPerTile, Z: i / d.Width * CellsPerTile}))
			for line := range CellsPerTile {
				clear(next[corner+line*row:][:CellsPerTile])
			}
		}
	}
	for _, cell := range taken {
		next[number(cell)] = closed
	}
	start, end := number(from), number(to)
	next[start], next[end] = unknown, unknown
	// A step towards the start makes the whole way no longer than hoped, a step away makes it 2 longer: what is hoped
	// for is looked at first, then what is 2 longer, and so on (A*).
	type reached struct{ cell, from int32 }
	hoped, longer := append(make([]reached, 0, 256), reached{end, end}), make([]reached, 0, 256)
	startX, startZ := int(start)%row, int(start)/row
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
		x, z := int(last.cell)%row, int(last.cell)/row
		for side, step := range [4]int32{1, -1, int32(row), -int32(row)} {
			cell := last.cell + step
			if next[cell] != unknown {
				continue
			}
			if closer := [4]bool{x < startX, x > startX, z < startZ, z > startZ}; closer[side] {
				hoped = append(hoped, reached{cell, last.cell})
			} else {
				longer = append(longer, reached{cell, last.cell})
			}
		}
	}
	if next[start] == unknown {
		return nil
	}
	length := 0
	for at := start; at != end; at = next[at] {
		length++
	}
	path := make([]Cell, 0, length)
	for at := start; at != end; {
		at = next[at]
		path = append(path, Cell{X: int(at)%row - 1, Z: int(at)/row - 1})
	}
	return path
}

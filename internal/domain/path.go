package domain

// Path gives the cells of a shortest way, the first one after from, to included. It never goes diagonally, nor
// through what cannot be walked on. It is nil when there is no way, or nothing to walk.
func (d Deck) Path(from, to Cell) []Cell {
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
	start, end := number(from), number(to)
	next[end] = end
	todo := append(make([]int32, 0, len(next)), end)
	for i := 0; i < len(todo) && next[start] == unknown; i++ {
		at := todo[i]
		for _, step := range [4]int32{1, -1, int32(row), -int32(row)} {
			if cell := at + step; next[cell] == unknown {
				next[cell] = at
				todo = append(todo, cell)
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

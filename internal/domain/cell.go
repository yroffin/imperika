package domain

// CellsPerTile is how many small cubes stand along a side of a big one: 16 on its floor (ADR 0011).
const CellsPerTile = 4

// Cell is the place of a small cube, half a metre wide: where people, robots and things stand.
type Cell struct {
	X int `json:"x"`
	Z int `json:"z"`
}

// Tile gives the place of the big cube that holds the cell.
func (c Cell) Tile() (x, z int) { return floorDiv(c.X, CellsPerTile), floorDiv(c.Z, CellsPerTile) }

// Under gives the tile that holds a cell.
func (d Deck) Under(c Cell) Tile { return d.TileAt(c.Tile()) }

// floorDiv rounds down, also under zero: -1 is outside, not in the first tile.
func floorDiv(a, b int) int {
	if a < 0 {
		return (a+1)/b - 1
	}
	return a / b
}

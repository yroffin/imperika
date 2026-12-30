package domain

// CellsPerTile is how many cells a tile is wide: 2 metres, a measure and nothing more (ADR 0016).
const CellsPerTile = 4

// Cell is the place of a small cube, half a metre wide: what the ship is built of, and where people, robots and
// things stand (ADR 0016).
type Cell struct {
	X int `json:"x"`
	Z int `json:"z"`
}

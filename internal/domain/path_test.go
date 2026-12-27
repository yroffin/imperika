package domain

import "testing"

// distances measures every way to a cell slowly, by repeating until nothing gets shorter.
func distances(d Deck, to Cell) map[Cell]int {
	far := map[Cell]int{to: 0}
	for changed := true; changed; {
		changed = false
		for z := range d.Depth {
			for x := range d.Width {
				cell := Cell{x, z}
				if !d.Under(cell).Walkable() {
					continue
				}
				for _, a := range around {
					near, known := far[Cell{x + a[0], z + a[1]}]
					if now, seen := far[cell]; known && (!seen || near+1 < now) {
						far[cell], changed = near+1, true
					}
				}
			}
		}
	}
	return far
}

func TestAPathIsTheShortest(t *testing.T) {
	// The same maze with passages of a tile, then of a single cell.
	plan := []string{"D..#G", "##.#.", "D....", ".###.", "....E"}
	thin, err := ParseDeck(plan...)
	if err != nil {
		t.Fatal(err)
	}
	for _, deck := range []Deck{tiled(plan...), thin, FirstDeck()} {
		engines := deck.cells(Engines)
		to := engines[len(engines)/2]
		for from, far := range distances(deck, to) {
			path := deck.Path(from, to)
			if len(path) != far {
				t.Fatalf("from %+v: %d cells, the shortest has %d", from, len(path), far)
			}
			at := from
			for _, cell := range path {
				if dx, dz := cell.X-at.X, cell.Z-at.Z; dx*dx+dz*dz != 1 || !deck.Under(cell).Walkable() {
					t.Fatalf("a step from %+v to %+v", at, cell)
				}
				at = cell
			}
			if at != to {
				t.Fatalf("it ends at %+v", at)
			}
		}
	}
}

func TestNoPath(t *testing.T) {
	deck, _ := ParseDeck("D#G") // a wall of one cell is enough
	for _, to := range []Cell{{2, 0}, {1, 0}, {-1, 0}, {0, 0}} {
		if path := deck.Path(Cell{0, 0}, to); path != nil {
			t.Errorf("to %+v: %v", to, path)
		}
	}
}

func BenchmarkPath(b *testing.B) {
	deck := FirstDeck()
	for b.Loop() {
		deck.Path(Cell{12, 4}, Cell{67, 40})
	}
}

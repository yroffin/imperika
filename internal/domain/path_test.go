package domain

import (
	"slices"
	"testing"
)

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

// The nearest is the one with the shortest path, the first given of two as near.
func TestTheNearestHasTheShortestPath(t *testing.T) {
	draw, d := lot(5), FirstDeck()
	floor := d.cells(Corridor)
	for _, room := range Rooms {
		floor = append(floor, d.cells(room)...)
	}
	shared := d.ground()
	for try := range 500 {
		from, want, least := floor[draw(len(floor))], -1, 0
		cells := []Cell{{39, 10}} // in a wall
		for range draw(6) {
			cells = append(cells, floor[draw(len(floor))])
		}
		for i, c := range cells {
			steps := len(d.Path(from, c))
			if (steps > 0 || c == from) && (want < 0 || steps < least) {
				want, least = i, steps
			}
		}
		if got := shared.nearest(from, cells); got != want {
			t.Fatalf("try %d: from %+v, %d and not %d of %+v", try, from, got, want, cells)
		}
	}
}

// What a tick keeps of the floor is as new after each search, and after each cell changed.
func TestTheGroundStaysAsNew(t *testing.T) {
	draw, d := lot(6), FirstDeck()
	floor := d.cells(Corridor)
	for _, room := range Rooms {
		floor = append(floor, d.cells(room)...)
	}
	some := func() Cell { return floor[draw(len(floor))] }
	kept, found := d.ground(), 0
	for try := range 1000 {
		as := []Place{Wall, Corridor, Occupied}[draw(3)]
		changed := some()
		d = d.with(changed, as)
		kept.set(changed, as.Walkable())
		from, to, taken := some(), some(), []Cell{some(), some(), some()}
		way := kept.path(from, to, taken)
		if want := d.Path(from, to, taken...); !slices.Equal(way, want) {
			t.Fatalf("try %d: from %+v to %+v: %v and not %v", try, from, to, way, want)
		}
		if len(way) > 0 {
			found++
		}
		kept.nearest(from, taken)
		if fresh := d.ground(); !slices.Equal(kept.next, fresh.next) || !slices.Equal(kept.bits, fresh.bits) {
			t.Fatalf("try %d: it is another floor", try)
		}
	}
	if found < 500 {
		t.Errorf("only %d ways", found)
	}
}

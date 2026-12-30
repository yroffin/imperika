package domain

import (
	"strings"
	"testing"
)

// tiled draws a plan where each sign is a whole tile, 4 by 4 cells.
func tiled(rows ...string) Deck {
	var cells []string
	for _, row := range rows {
		wide := ""
		for _, sign := range row {
			wide += strings.Repeat(string(sign), CellsPerTile)
		}
		for range CellsPerTile {
			cells = append(cells, wide)
		}
	}
	deck, err := ParseDeck(cells...)
	if err != nil {
		panic(err)
	}
	return deck
}

func TestParseDeck(t *testing.T) {
	deck, err := ParseDeck("###", "#D+")
	if err != nil || deck.Width != 3 || deck.Depth != 2 || deck.Under(Cell{1, 1}) != Dormitory || deck.Under(Cell{2, 1}) != Door {
		t.Fatalf("got %+v, %v", deck, err)
	}
	for _, outside := range []Cell{{-1, 0}, {0, -1}, {3, 0}, {0, 2}} {
		if deck.Under(outside) != Void {
			t.Errorf("%+v is outside the plan: there must be only void", outside)
		}
	}
	for want, rows := range map[string][]string{"empty": nil, "row 1": {"..", "."}, "at 1,0": {".?"}} {
		if _, err := ParseDeck(rows...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", rows, err, want)
		}
	}
}

func TestEachPlaceHasItsSign(t *testing.T) {
	deck, err := ParseDeck(Signs)
	if err != nil || len(Signs) != len(Places) {
		t.Fatalf("%d signs for %d places, %v", len(Signs), len(Places), err)
	}
	for x, place := range Places {
		if deck.Under(Cell{x, 0}) != place || deck.Count(place) != 1 || deck.cells(place)[0] != (Cell{x, 0}) {
			t.Errorf("%s is not found by its sign", place)
		}
	}
}

var around = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func TestTheFirstDeckIsClosedAndConnected(t *testing.T) {
	deck := FirstDeck()
	if deck.Width != 80 || deck.Depth != 48 {
		t.Errorf("%d by %d cells", deck.Width, deck.Depth)
	}
	walkable, start := 0, Cell{}
	for z := range deck.Depth {
		for x := range deck.Width {
			if !deck.Under(Cell{x, z}).Walkable() {
				continue
			}
			walkable++
			start = Cell{x, z}
			// The hull has two cells everywhere, seen along each axis.
			for _, d := range around {
				for far := 1; far <= 2; far++ {
					if deck.Under(Cell{x + far*d[0], z + far*d[1]}) == Void {
						t.Errorf("%d,%d is %d from the void", x, z, far)
					}
				}
			}
		}
	}
	seen, todo := map[Cell]bool{start: true}, []Cell{start}
	for len(todo) > 0 {
		at := todo[0]
		todo = todo[1:]
		for _, d := range around {
			next := Cell{at.X + d[0], at.Z + d[1]}
			if !seen[next] && deck.Under(next).Walkable() {
				seen[next] = true
				todo = append(todo, next)
			}
		}
	}
	if len(seen) != walkable {
		t.Errorf("%d cells reached out of %d", len(seen), walkable)
	}
}

func TestTheHullIsNotAWallLikeTheOthers(t *testing.T) {
	deck := FirstDeck()
	if hull, walls := deck.Count(Hull), deck.Count(Wall); hull != 456 || walls != 170 {
		t.Errorf("%d cells of hull, %d of wall", hull, walls)
	}
	for z := range deck.Depth {
		for x := range deck.Width {
			near := false
			for i := -2; i <= 2; i++ {
				for j := -2; j <= 2; j++ {
					near = near || deck.Under(Cell{x + i, z + j}) == Void
				}
			}
			if at := deck.Under(Cell{x, z}); at == Hull && !near || at == Wall && near {
				t.Errorf("%d,%d is %s, near the void: %v", x, z, at, near)
			}
		}
	}
	// Nobody walks on it, nor through it.
	open, _ := ParseDeck(".HC", ".HP", "...")
	if path := open.Path(Cell{0, 0}, Cell{2, 0}); Hull.Walkable() || len(path) != 6 || open.Path(Cell{0, 0}, Cell{1, 0}) != nil {
		t.Errorf("the way is %v", path)
	}
}

func TestTheFirstDeckHasThinWallsAndWideDoors(t *testing.T) {
	deck := FirstDeck()
	if left, wall, right := deck.Under(Cell{38, 10}), deck.Under(Cell{39, 10}), deck.Under(Cell{40, 10}); left != Dormitory || wall != Wall || right != Greenhouse {
		t.Errorf("between two rooms: %s, %s, %s", left, wall, right)
	}
	if doors := deck.Count(Door); doors != 4*4 {
		t.Errorf("%d cells of door, want 4 doors of 4", doors)
	}
	for _, door := range deck.cells(Door) {
		sides := map[Place]bool{deck.Under(Cell{door.X, door.Z - 1}): true, deck.Under(Cell{door.X, door.Z + 1}): true}
		if len(sides) != 2 || !sides[Corridor] || sides[Wall] {
			t.Errorf("the door at %+v is between %v", door, sides)
		}
	}
}

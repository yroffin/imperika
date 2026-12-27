package domain

import (
	"strings"
	"testing"
)

func TestParseDeck(t *testing.T) {
	deck, err := ParseDeck("###", "#D+")
	if err != nil || deck.Width != 3 || deck.Depth != 2 || deck.TileAt(1, 1) != Dormitory || deck.TileAt(2, 1) != Door {
		t.Fatalf("got %+v, %v", deck, err)
	}
	if deck.TileAt(-1, 0) != Void || deck.TileAt(3, 0) != Void || deck.TileAt(0, 2) != Void {
		t.Error("outside the plan, there must be only void")
	}
	for want, rows := range map[string][]string{"empty": nil, "row 1": {"..", "."}, "at 1,0": {".?"}} {
		if _, err := ParseDeck(rows...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %q", rows, err, want)
		}
	}
}

var around = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func TestTheFirstDeckIsClosedAndConnected(t *testing.T) {
	deck := FirstDeck()
	walkable, start := 0, [2]int{}
	for z := range deck.Depth {
		for x := range deck.Width {
			if !deck.TileAt(x, z).Walkable() {
				continue
			}
			walkable++
			start = [2]int{x, z}
			for _, d := range around {
				if deck.TileAt(x+d[0], z+d[1]) == Void {
					t.Errorf("%d,%d touches the void", x, z)
				}
			}
		}
	}
	seen, todo := map[[2]int]bool{start: true}, [][2]int{start}
	for len(todo) > 0 {
		at := todo[0]
		todo = todo[1:]
		for _, d := range around {
			next := [2]int{at[0] + d[0], at[1] + d[1]}
			if !seen[next] && deck.TileAt(next[0], next[1]).Walkable() {
				seen[next] = true
				todo = append(todo, next)
			}
		}
	}
	if len(seen) != walkable {
		t.Errorf("%d tiles reached out of %d", len(seen), walkable)
	}
}

func TestATileHoldsSixteenCells(t *testing.T) {
	deck, _ := ParseDeck("#D", "##")
	found := 0
	for z := -4; z < 12; z++ {
		for x := -4; x < 12; x++ {
			if deck.Under(Cell{x, z}) == Dormitory {
				found++
			}
		}
	}
	if found != 16 {
		t.Errorf("%d cells in one tile, want 16", found)
	}
	if deck.Under(Cell{-1, 0}) != Void {
		t.Error("the cell before the first is outside")
	}
}

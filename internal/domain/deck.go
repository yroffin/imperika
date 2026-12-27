// Package domain holds the world and its rules. It knows neither the clock, nor the network, nor the screen (ADR 0002).
package domain

import (
	"errors"
	"fmt"
	"strings"
)

// Tile is a big cube of the deck, two metres wide: what the ship is built of (ADR 0011).
type Tile string

// Tiles.
const (
	Void       Tile = "void"
	Wall       Tile = "wall"
	Door       Tile = "door"
	Corridor   Tile = "corridor"
	Dormitory  Tile = "dormitory"
	Greenhouse Tile = "greenhouse"
	Infirmary  Tile = "infirmary"
	Engines    Tile = "engines"
)

// Tiles lists them all.
var Tiles = []Tile{Void, Wall, Door, Corridor, Dormitory, Greenhouse, Infirmary, Engines}

// Walkable tells whether someone can stand there.
func (t Tile) Walkable() bool { return t != Void && t != Wall }

// Deck is a grid of tiles: x goes along the ship, z across it. It is never changed in place.
type Deck struct {
	Width int    `json:"width"`
	Depth int    `json:"depth"`
	Tiles []Tile `json:"tiles"`
}

// TileAt gives a tile. Outside the plan, there is only void.
func (d Deck) TileAt(x, z int) Tile {
	if x < 0 || z < 0 || x >= d.Width || z >= d.Depth {
		return Void
	}
	return d.Tiles[z*d.Width+x]
}

// ParseDeck reads a plan drawn with one character per tile. A wrong plan is refused, never repaired.
func ParseDeck(rows ...string) (Deck, error) {
	if len(rows) == 0 || rows[0] == "" {
		return Deck{}, errors.New("deck: empty plan")
	}
	const signs = " #+.DGIE" // in the order of Tiles
	deck := Deck{Width: len(rows[0]), Depth: len(rows)}
	for z, row := range rows {
		if len(row) != deck.Width {
			return Deck{}, fmt.Errorf("deck: row %d has %d tiles, not %d", z, len(row), deck.Width)
		}
		for x := range len(row) {
			tile := strings.IndexByte(signs, row[x])
			if tile < 0 {
				return Deck{}, fmt.Errorf("deck: unknown tile %q at %d,%d", row[x], x, z)
			}
			deck.Tiles = append(deck.Tiles, Tiles[tile])
		}
	}
	return deck, nil
}

// FirstDeck is the deck a new world starts with.
func FirstDeck() Deck {
	deck, err := ParseDeck(
		"  ################  ",
		" ##DDDDDD#GGGGGGG## ",
		"##DDDDDDD#GGGGGGGG##",
		"#DDDDDDDD#GGGGGGGGG#",
		"#####+########+#####",
		"#..................#",
		"#..................#",
		"#####+########+#####",
		"#EEEEEEEE#IIIIIIIII#",
		"##EEEEEEE#IIIIIIII##",
		" ##EEEEEE#IIIIIII## ",
		"  ################  ",
	)
	if err != nil {
		panic(err) // the plan above is tested
	}
	return deck
}

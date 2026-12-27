// Package domain holds the world and its rules. It knows neither the clock, nor the network, nor the screen (ADR 0002).
package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Place is what a cell is made of, or the room it belongs to (ADR 0016).
type Place string

// Places.
const (
	Void       Place = "void"
	Wall       Place = "wall"
	Door       Place = "door"
	Corridor   Place = "corridor"
	Dormitory  Place = "dormitory"
	Greenhouse Place = "greenhouse"
	Infirmary  Place = "infirmary"
	Engines    Place = "engines"
)

// Places lists them all.
var Places = []Place{Void, Wall, Door, Corridor, Dormitory, Greenhouse, Infirmary, Engines}

// Signs writes each place in a plan, in the order of Places.
const Signs = " #+.DGIE"

// Walkable tells whether someone can stand there.
func (p Place) Walkable() bool { return p != Void && p != Wall }

// sign writes the place in a plan.
func (p Place) sign() byte { return Signs[slices.Index(Places, p)] }

// Deck is a grid of cells: x goes along the ship, z across it. It is never changed in place.
type Deck struct {
	// Width and Depth are in cells.
	Width int `json:"width"`
	Depth int `json:"depth"`
	// Rows has one of Signs per cell.
	Rows []string `json:"rows"`
}

// Under gives what is under a cell. Outside the plan, there is only void.
func (d Deck) Under(c Cell) Place {
	if c.X < 0 || c.Z < 0 || c.X >= d.Width || c.Z >= d.Depth {
		return Void
	}
	return Places[strings.IndexByte(Signs, d.Rows[c.Z][c.X])]
}

// count tells how many cells a place has.
func (d Deck) count(p Place) int {
	sign, count := string(p.sign()), 0
	for _, row := range d.Rows {
		count += strings.Count(row, sign)
	}
	return count
}

// cells lists those of a place, row by row.
func (d Deck) cells(p Place) []Cell {
	sign, cells := p.sign(), make([]Cell, 0, d.count(p))
	for z, row := range d.Rows {
		for x := range len(row) {
			if row[x] == sign {
				cells = append(cells, Cell{x, z})
			}
		}
	}
	return cells
}

// ParseDeck reads a plan drawn with one sign per cell. A wrong plan is refused, never repaired.
func ParseDeck(rows ...string) (Deck, error) {
	if len(rows) == 0 || rows[0] == "" {
		return Deck{}, errors.New("deck: empty plan")
	}
	deck := Deck{Width: len(rows[0]), Depth: len(rows), Rows: rows}
	for z, row := range rows {
		if len(row) != deck.Width {
			return Deck{}, fmt.Errorf("deck: row %d has %d cells, not %d", z, len(row), deck.Width)
		}
		for x := range len(row) {
			if strings.IndexByte(Signs, row[x]) < 0 {
				return Deck{}, fmt.Errorf("deck: unknown sign %q at %d,%d", row[x], x, z)
			}
		}
	}
	return deck, nil
}

// FirstDeck is the deck a new world starts with: a hull of two cells, walls of one, doors four wide.
func FirstDeck() Deck {
	deck, err := ParseDeck(
		"          ############################################################          ",
		"         ##############################################################         ",
		"        ###DDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGG###        ",
		"       ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###       ",
		"      ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###      ",
		"     ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###     ",
		"    ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###    ",
		"   ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###   ",
		"  ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###  ",
		" ###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG### ",
		"###DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG###",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"##DDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG##",
		"####################++++################################++++####################",
		"##............................................................................##",
		"##............................................................................##",
		"##............................................................................##",
		"##............................................................................##",
		"##............................................................................##",
		"##............................................................................##",
		"##............................................................................##",
		"##............................................................................##",
		"####################++++################################++++####################",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"##EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII##",
		"###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII###",
		" ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII### ",
		"  ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII###  ",
		"   ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII###   ",
		"    ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII###    ",
		"     ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIII###     ",
		"      ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIII###      ",
		"       ###EEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIII###       ",
		"        ###EEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIII###        ",
		"         ##############################################################         ",
		"          ############################################################          ",
	)
	if err != nil {
		panic(err) // the plan above is tested
	}
	return deck
}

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
	// Hull is the shell around the deck: a wall that nobody may ever change.
	Hull Place = "hull"
	// Common is a room to be together, and Brig a zone where nobody goes by choice.
	Common Place = "common"
	Brig   Place = "brig"
	// Occupied is under a thing: see Deck.Things.
	Occupied Place = "thing"
)

// Places lists them all.
var Places = []Place{Void, Wall, Door, Corridor, Dormitory, Greenhouse, Infirmary, Engines, Hull, Common, Brig, Occupied}

// Signs writes each place in a plan, in the order of Places.
const Signs = " #+.DGIEHCPT"

// Walkable tells whether someone can stand there.
func (p Place) Walkable() bool { return p != Void && p != Wall && p != Hull && p != Occupied }

// floor tells which signs are walkable, for what looks at the whole deck.
var floor = func() (signs [256]bool) {
	for i, place := range Places {
		signs[Signs[i]] = place.Walkable()
	}
	return signs
}()

// sign writes the place in a plan.
func (p Place) sign() byte { return Signs[slices.Index(Places, p)] }

// Deck is a grid of cells: x goes along the ship, z across it. It is never changed in place.
type Deck struct {
	// Width and Depth are in cells.
	Width int `json:"width"`
	Depth int `json:"depth"`
	// Rows has one of Signs per cell.
	Rows []string `json:"rows"`
	// Things are those that stand on it, by rows: whole in a plan, from their first cell to their last on the deck. Not nil, or
	// the pages would have no list.
	Things []Thing `json:"things"`
}

// Under gives what is under a cell. Outside the plan, there is only void.
func (d Deck) Under(c Cell) Place {
	if c.X < 0 || c.Z < 0 || c.X >= d.Width || c.Z >= d.Depth {
		return Void
	}
	return Places[strings.IndexByte(Signs, d.Rows[c.Z][c.X])]
}

// Count tells how many cells a place has.
func (d Deck) Count(p Place) int {
	sign, count := string(p.sign()), 0
	for _, row := range d.Rows {
		count += strings.Count(row, sign)
	}
	return count
}

// cells lists those of a place, row by row.
func (d Deck) cells(p Place) []Cell {
	sign, cells := p.sign(), make([]Cell, 0, d.Count(p))
	for z, row := range d.Rows {
		for x := strings.IndexByte(row, sign); x >= 0 && x < len(row); x++ {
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
	deck := Deck{Width: len(rows[0]), Depth: len(rows), Rows: rows, Things: []Thing{}}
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

// FirstDeck is the deck a new world starts with: a hull of two cells, walls of one, doors four wide. The hull is what is
// within two cells of the void, corners included.
func FirstDeck() Deck {
	deck, err := ParseDeck(
		"          HHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHH          ",
		"         HHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHH         ",
		"        HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH        ",
		"       HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH       ",
		"      HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH      ",
		"     HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH     ",
		"    HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH    ",
		"   HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH   ",
		"  HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH  ",
		" HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH ",
		"HHHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HHDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD#GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGHH",
		"HH##################++++################################++++##################HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH............................................................................HH",
		"HH##################++++################################++++##################HH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHH",
		"HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH",
		" HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH ",
		"  HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH  ",
		"   HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH   ",
		"    HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH    ",
		"     HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH     ",
		"      HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH      ",
		"       HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH       ",
		"        HHHEEEEEEEEEEEEEEEEEEEEEEEEEEEE#IIIIIIIIIIIIIIIIIIIIIIIIIIIIIHHH        ",
		"         HHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHH         ",
		"          HHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHHH          ",
	)
	if err != nil {
		panic(err) // the plan above is tested
	}
	return deck
}

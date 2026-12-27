package domain

import "slices"

// Who lives aboard (ADR 0007): humans with a name, robots with a number.
const robots = 24

var names = []string{"Anouk", "Basile", "Céleste", "Dario", "Élia", "Fantin", "Gala", "Hiro", "Inès", "Joris", "Kenza", "Lubin"}

const (
	// CellsPerTick is how far one walks in a tick: a tile.
	CellsPerTick = CellsPerTile
	// ShortestStay and LongestStay bound the ticks spent in a room before choosing another one.
	ShortestStay = 30
	LongestStay  = 120
	// Patience is the ticks spent without a step before going through who is in the way: nobody stays blocked.
	Patience = 5
)

// Rooms lists the tiles one chooses to go to.
var Rooms = []Tile{Dormitory, Greenhouse, Infirmary, Engines}

// Who tells someone from the others: a name for a human, a number from 1 for a robot.
type Who struct {
	Name  string `json:"name"`
	Robot int    `json:"robot"`
}

// Person is a human or a robot aboard.
type Person struct {
	Who Who  `json:"who"`
	At  Cell `json:"at"`
	// Room is where they stay, or where they walk to.
	Room Tile `json:"room"`
	// Path is the cells left to walk, nil once there. Copies of the world share it: never write in it.
	Path []Cell `json:"path"`
	// Walked is where they were after each step of the last tick, twice the same cell for a wait. It stops when they
	// arrive, and is nil for who was not walking. Never write in it either.
	Walked []Cell `json:"walked"`
	// Blocked is the number of steps spent waiting since the last one made.
	Blocked int `json:"blocked"`
	// Left is the number of ticks left to stay, once there.
	Left int `json:"left"`
	// Since is the tick when they started to walk, or to stay.
	Since int64 `json:"since"`
}

// Walking tells whether they are on their way.
func (p Person) Walking() bool { return len(p.Path) > 0 }

// stop is the cell where they stand, or will.
func (p Person) stop() Cell {
	if p.Walking() {
		return p.Path[len(p.Path)-1]
	}
	return p.At
}

// Board gives its people to a world that has none: a new one, or one saved before anyone lived aboard. Each is in
// a room, in the middle of a stay, so that they do not all leave together.
func Board(w World) World {
	if len(w.Crew) > 0 {
		return w
	}
	t := turn{World: w}
	for _, name := range names {
		t.board(Who{Name: name})
	}
	for number := range robots {
		t.board(Who{Robot: number + 1})
	}
	return t.World
}

func (t *turn) board(who Who) {
	room := Rooms[t.draw(len(Rooms))]
	at, ok := t.freeCell(room)
	if !ok {
		panic("domain: no place for everyone aboard") // the first deck is tested
	}
	t.Crew = append(t.Crew, Person{Who: who, At: at, Room: room, Left: 1 + t.draw(t.stay()), Since: t.Tick})
}

// live makes everyone aboard walk, stay, or choose another room.
func (t *turn) live() {
	t.Crew = slices.Clone(t.Crew)
	var walkers []*Person
	for i := range t.Crew {
		p := &t.Crew[i]
		p.Walked = nil
		if p.Walking() {
			p.Walked = make([]Cell, 0, CellsPerTick)
			walkers = append(walkers, p)
			continue
		}
		p.Left--
		if p.Left <= 0 {
			t.choose(p)
		}
	}
	// One step each in turn, and not a whole tick each, or they would meet between two cells.
	for range CellsPerTick {
		for _, p := range walkers {
			if p.Walking() {
				t.step(p)
			}
		}
	}
}

// step goes to the next cell of the path. A cell holds one person: when it is taken, they look for a way around, and
// wait when there is none. Two people on the same cell, after one lost patience, may go through others until they part.
func (t *turn) step(p *Person) {
	if t.taken(p, p.Path[0]) && p.Blocked < Patience*CellsPerTick && !t.taken(p, p.At) {
		around := t.Deck.Path(p.At, p.Path[len(p.Path)-1], t.others(p)...)
		if around == nil || t.taken(p, around[0]) {
			p.Blocked++
			p.Walked = append(p.Walked, p.At)
			return
		}
		p.Path = around
	}
	p.At, p.Path, p.Blocked = p.Path[0], p.Path[1:], 0
	p.Walked = append(p.Walked, p.At)
	if !p.Walking() {
		p.Path, p.Left, p.Since = nil, t.stay(), t.Tick
	}
}

// taken tells whether someone else is on a cell.
func (t *turn) taken(p *Person, cell Cell) bool {
	for i := range t.Crew {
		if other := &t.Crew[i]; other != p && other.At == cell {
			return true
		}
	}
	return false
}

func (t *turn) others(p *Person) []Cell {
	cells := make([]Cell, 0, len(t.Crew))
	for i := range t.Crew {
		if other := &t.Crew[i]; other != p {
			cells = append(cells, other.At)
		}
	}
	return cells
}

// choose sends someone to another room. When there is none to go to, they stay a while more.
func (t *turn) choose(p *Person) {
	var others []Tile
	for _, room := range Rooms {
		if room != p.Room && slices.Contains(t.Deck.Tiles, room) {
			others = append(others, room)
		}
	}
	if len(others) > 0 {
		room := others[t.draw(len(others))]
		if to, ok := t.freeCell(room); ok {
			if path := t.Deck.Path(p.At, to); path != nil {
				p.Room, p.Path, p.Left, p.Since = room, path, 0, t.Tick
				t.record(Event{Kind: RoomChosen, Why: ByTime, Who: p.Who, Room: room})
				return
			}
		}
	}
	p.Left = t.stay()
}

// freeCell draws a cell of a room where nobody stands nor will.
func (t *turn) freeCell(room Tile) (Cell, bool) {
	var tiles []int
	for i, tile := range t.Deck.Tiles {
		if tile == room {
			tiles = append(tiles, i)
		}
	}
	const perTile = CellsPerTile * CellsPerTile
	count := len(tiles) * perTile
	if count == 0 {
		return Cell{}, false
	}
	first := t.draw(count)
	for i := range count {
		n := (first + i) % count
		tile, inside := tiles[n/perTile], n%perTile
		cell := Cell{
			X: tile%t.Deck.Width*CellsPerTile + inside%CellsPerTile,
			Z: tile/t.Deck.Width*CellsPerTile + inside/CellsPerTile,
		}
		if !slices.ContainsFunc(t.Crew, func(p Person) bool { return p.stop() == cell }) {
			return cell, true
		}
	}
	return Cell{}, false
}

func (t *turn) stay() int { return ShortestStay + t.draw(LongestStay-ShortestStay+1) }

// draw gives a whole number from 0, under n.
func (t *turn) draw(n int) int {
	value, next := Draw(t.Random)
	t.Random = next
	return int(value * float64(n))
}

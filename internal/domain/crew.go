package domain

import (
	"slices"
	"strings"
)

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

// Rooms lists the places one chooses to go to.
var Rooms = []Place{Dormitory, Greenhouse, Infirmary, Engines, Common}

// Who tells someone from the others: a name for a human, a number from 1 for a robot.
type Who struct {
	Name  string `json:"name"`
	Robot int    `json:"robot"`
}

// Human tells whether they are one: only humans have needs.
func (w Who) Human() bool { return w.Name != "" }

// Person is a human or a robot aboard.
type Person struct {
	Who Who  `json:"who"`
	At  Cell `json:"at"`
	// Room is where they stay, or where they walk to. It is empty on the way to a work.
	Room Place `json:"room"`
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
	// Task is Eats, Sleeps, Works or Carries for who does it, or walks to where they will. It is empty for a free stay.
	Task Activity `json:"task"`
	// Site is the cell they work on, or are on their way to, and Making what they make there, empty when they take away
	// what is there, only for Works. For Carries, Site is the cell of a thing where they take or put a cube, and Cell{} for who waits.
	Site   Cell  `json:"site"`
	Making Place `json:"making"`
	// Load is the cube carried, empty for none, and Trip where it goes.
	Load  Material `json:"load"`
	Trip  Trip     `json:"trip"`
	Needs Needs    `json:"needs"`
}

// Walking tells whether they are on their way.
func (p Person) Walking() bool { return len(p.Path) > 0 }

// Doing is what they do now.
func (p Person) Doing() Activity {
	switch {
	case p.Walking():
		return Walks
	case p.Task != "":
		return p.Task
	}
	return Stays
}

// Towards is the kind of thing where a robot takes or puts a cube, or goes to do it. It is empty for the others, and for who waits
// for a reserve.
func (p Person) Towards() ThingKind {
	switch {
	case p.Task != Carries || p.Site == Cell{}:
		return ""
	case p.Trip.Of == "" || p.Trip.Supply && p.Load == "":
		return Reserve
	case p.Trip.Side == AtCapsule:
		return Capsule
	}
	return Printer
}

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
	rooms := slices.DeleteFunc(slices.Clone(Rooms), func(room Place) bool { return t.Deck.Count(room) == 0 })
	for _, name := range names {
		t.board(Who{Name: name}, rooms)
	}
	for number := range robots {
		t.board(Who{Robot: number + 1}, rooms)
	}
	t.giveNeeds()
	return t.World
}

func (t *turn) board(who Who, rooms []Place) {
	room := rooms[t.draw(len(rooms))]
	at, ok := t.freeCell(room)
	if !ok {
		panic("domain: no place for everyone aboard") // the first deck is tested
	}
	t.Crew = append(t.Crew, Person{Who: who, At: at, Room: room, Left: 1 + t.draw(t.stay()), Since: t.Tick})
}

// live makes everyone aboard walk, stay, work, or choose what to do next.
func (t *turn) live() {
	t.Crew = slices.Clone(t.Crew)
	var walkers []*Person
	for i := range t.Crew {
		p := &t.Crew[i]
		p.Walked = nil
		if p.Who.Human() {
			t.feel(p)
		}
		if p.Task == Works && !t.useful(p) {
			p.Path, p.Blocked = nil, 0
			t.release(p, ByTime)
			continue
		}
		if p.Task == Carries && !t.carry(p) {
			continue
		}
		if p.Walking() {
			p.Walked = make([]Cell, 0, CellsPerTick)
			walkers = append(walkers, p)
			continue
		}
		p.Left--
		switch {
		case p.Task == "" && t.differs(p.At):
			t.release(p, ByWorks)
		case p.Task == "" && t.before(p.At):
			t.release(p, ByPrinting)
		case p.Task == "" && t.onPad(p.At):
			t.release(p, ByGathering)
		case p.Left > 0:
		case p.Task == Works && !t.change(p):
			p.Left = 1 // someone is on the cell
		default:
			t.release(p, ByTime)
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

// release ends what someone does, and finds them what to do next: their needs first, then the company they lack, then a
// cube to carry, then the works, then another room, for the cause given.
func (t *turn) release(p *Person, why Cause) {
	did := p.Task
	t.finish(p)
	switch {
	case t.seeTo(p):
	case t.findTrip(p):
		if did != Carries {
			carries := Event{Kind: CarryingTaken, Why: ByPrinting, Who: p.Who}
			if p.Trip.Side == AtCapsule {
				carries.Why = ByGathering
			}
			t.record(carries)
		}
	case t.takeWork(p):
		if did != Works {
			t.record(Event{Kind: WorkTaken, Why: ByWorks, Who: p.Who})
		}
	default:
		t.choose(p, why)
	}
}

// step goes to the next cell of the path. A cell holds one person: when it is taken, they look for a way around, and
// wait when there is none. Two people on the same cell, after one lost patience, may go through others until they part.
func (t *turn) step(p *Person) {
	if t.taken(p, p.Path[0]) && p.Blocked < Patience*CellsPerTick && !t.taken(p, p.At) {
		around := t.paths().path(p.At, p.Path[len(p.Path)-1], t.others(p))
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
		p.Path, p.Since = nil, t.Tick
		t.settle(p)
	}
}

// settle starts what they came to do. A need that came on the way does not wait for the end of a free stay.
func (t *turn) settle(p *Person) {
	p.Room = t.Deck.Under(p.At)
	switch {
	case p.Task == Works:
		p.Left = t.lasts(p)
	case p.Task == Carries:
		p.Left = 1
	case p.Task == Eats:
		p.Left = MealLasts
	case p.Task == Sleeps:
		p.Left = SleepLasts
	case p.Needs.tired() || p.Needs.hungry():
		p.Left = 0
	default:
		p.Left = t.stay()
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

// others gives the cells where the others are, until the next search.
func (t *turn) others(p *Person) []Cell {
	g := t.paths()
	g.cells = g.cells[:0]
	for i := range t.Crew {
		if other := &t.Crew[i]; other != p {
			g.cells = append(g.cells, other.At)
		}
	}
	return g.cells
}

// choose sends someone to another room. When there is none to go to, they stay a while more.
func (t *turn) choose(p *Person, why Cause) {
	var others []Place
	for _, room := range Rooms {
		if room != t.Deck.Under(p.At) && t.hasFree(room, false) {
			others = append(others, room)
		}
	}
	if len(others) == 0 || !t.goTo(p, others[t.draw(len(others))], why, "") {
		p.Room, p.Left = t.Deck.Under(p.At), t.stay()
	}
}

// goTo sends someone to a room, for a task or a free stay. In that room already, they start on their cell, unless it is
// before a printer or on a pad, or to be changed and another one is not. It is false when there is no way.
func (t *turn) goTo(p *Person, room Place, why Cause, task Activity) bool {
	if room == t.Deck.Under(p.At) && !t.kept(p.At) && !(t.differs(p.At) && t.hasFree(room, true)) {
		p.Task, p.Since = task, t.Tick
		t.settle(p)
	} else {
		to, ok := t.freeCell(room)
		if !ok {
			return false
		}
		path := t.paths().path(p.At, to, nil)
		if path == nil {
			return false
		}
		p.Room, p.Path, p.Left, p.Since, p.Task = room, path, 0, t.Tick, task
	}
	t.record(Event{Kind: RoomChosen, Why: why, Who: p.Who, Room: room})
	return true
}

// freeCell draws a cell of a room where nobody stands nor will, nor works, never before a printer nor on a pad. One that is to be changed is only taken when
// there is no other.
func (t *turn) freeCell(room Place) (Cell, bool) {
	cells := t.Deck.cells(room)
	if len(cells) == 0 {
		return Cell{}, false
	}
	first := t.draw(len(cells))
	for _, lasting := range []bool{true, false} {
		for i := range cells {
			if cell := cells[(first+i)%len(cells)]; t.free(cell, lasting) {
				return cell, true
			}
		}
	}
	return Cell{}, false
}

// hasFree tells whether a room has such a cell. A lasting one is not to be changed.
func (t *turn) hasFree(room Place, lasting bool) bool {
	sign := room.sign()
	for z, row := range t.Deck.Rows {
		for x := strings.IndexByte(row, sign); x >= 0 && x < len(row); x++ {
			if row[x] == sign && t.free(Cell{x, z}, lasting) {
				return true
			}
		}
	}
	return false
}

func (t *turn) free(cell Cell, lasting bool) bool {
	if t.kept(cell) || lasting && t.differs(cell) {
		return false
	}
	for i := range t.Crew {
		if p := &t.Crew[i]; p.stop() == cell || p.Task == Works && p.Site == cell {
			return false
		}
	}
	return true
}

func (t *turn) stay() int { return ShortestStay + t.draw(LongestStay-ShortestStay+1) }

// draw gives a whole number from 0, under n.
func (t *turn) draw(n int) int {
	value, next := Draw(t.Random)
	t.Random = next
	return int(value * float64(n))
}

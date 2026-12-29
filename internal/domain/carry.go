package domain

import "slices"

// Robots carry the cubes, one at a time. Nothing lists what is to be carried: who is free finds it from what the things hold,
// and a cube they set out for counts as gone.

// Trip is a cube to carry between a reserve and a printer, or from a capsule. It is empty for who only brings a cube back to a reserve.
type Trip struct {
	// Printer is its corner, and Side the number of the input, or AtOutput. For AtCapsule, it is the corner of a capsule.
	Printer Cell `json:"printer"`
	Side    int  `json:"side"`
	// Of is what is carried, and Supply whether it goes to the printer.
	Of     Material `json:"of"`
	Supply bool     `json:"supply"`
}

// place is a cell where one stands to use a thing, by the cell of the thing beside it.
type place struct {
	cell, site Cell
	trip       Trip
}

// serves tells whether a reserve can be used: whole, with floor beside. Someone who takes it away, but for one, closes it.
func (w World) serves(r Thing, but *Person) bool {
	if r.Kind != Reserve || !w.Deck.whole(r) || !slices.ContainsFunc(r.sides(), w.Deck.open) {
		return false
	}
	for i := range w.Crew {
		if p := &w.Crew[i]; p != but && p.Task == Works && p.Making == "" && r.has(p.Site) {
			return false
		}
	}
	return true
}

// waiting tells why a plan cannot be ordered now: without a reserve that can be used, nobody could empty the printers and
// the capsules it takes away, nor put down what is carried if it has no reserve either. The works would never end.
func (w World) waiting(plan Deck) (Refusal, bool) {
	if slices.ContainsFunc(w.Deck.Things, func(t Thing) bool {
		return t.Kind == Reserve && w.Deck.whole(t) && slices.ContainsFunc(t.sides(), w.Deck.open) // who takes it away would stop
	}) {
		return Refusal{}, false
	}
	var full []Strip
	for _, p := range w.Printers {
		if thing := w.thingOf(p); !p.empty() && !slices.Contains(plan.Things, thing) {
			full = append(full, thing.strips()...)
		}
	}
	for _, c := range w.Capsules {
		if !c.empty() && !slices.Contains(plan.Things, c.thing()) {
			full = append(full, c.thing().strips()...)
		}
	}
	held := slices.ContainsFunc(w.Crew, func(p Person) bool { return p.Load != "" })
	if len(full) > 0 || held && !plan.hasReserve() {
		return Refusal{Why: CubesWaiting, Strips: full}, true
	}
	return Refusal{}, false
}

func (d Deck) hasReserve() bool {
	return slices.ContainsFunc(d.Things, func(t Thing) bool { return t.Kind == Reserve })
}

// mayGo tells whether a thing may be taken away by someone. A printer and a capsule are emptied first. The last reserve stays until those to
// be taken away are, and until nobody carries a cube when there will be none.
func (t *turn) mayGo(thing Thing, by *Person) bool {
	switch thing.Kind {
	case Printer:
		return !slices.ContainsFunc(t.Printers, func(p PrinterAt) bool { return p.At == thing.At && !p.empty() })
	case Capsule:
		return !slices.ContainsFunc(t.Capsules, func(c CapsuleAt) bool { return c.At == thing.At && !c.empty() })
	}
	if !t.Deck.whole(thing) || slices.ContainsFunc(t.Deck.Things, func(other Thing) bool { return other != thing && t.serves(other, by) }) {
		return true
	}
	if slices.ContainsFunc(t.Printers, func(p PrinterAt) bool { return !p.empty() && !t.Stays(p) }) ||
		slices.ContainsFunc(t.Capsules, func(c CapsuleAt) bool { return !c.empty() && !t.Keeps(c) }) {
		return false
	}
	return t.Target.hasReserve() || !slices.ContainsFunc(t.Crew, func(p Person) bool { return p.Load != "" })
}

// mayClose tells whether a cell of floor may be closed, while others are: neither before a printer, nor the last one beside a
// reserve or a capsule, nor the last one from where to take away what is next to it: inside a thing, an old wall would stay for ever.
func (t *turn) mayClose(c Cell, closed []Cell) bool {
	if t.before(c) {
		return false
	}
	around := func(c Cell) [4]Cell { return [4]Cell{{c.X + 1, c.Z}, {c.X - 1, c.Z}, {c.X, c.Z + 1}, {c.X, c.Z - 1}} }
	for _, next := range around(c) {
		if !t.differs(next) || t.Deck.open(next) {
			continue
		}
		if beside := around(next); !slices.ContainsFunc(beside[:], func(other Cell) bool {
			return other != c && t.Deck.open(other) && !slices.Contains(closed, other)
		}) {
			return false
		}
	}
	return !slices.ContainsFunc(t.Deck.Things, func(r Thing) bool {
		if r.Kind == Printer || !t.Deck.whole(r) {
			return false
		}
		sides := r.sides()
		return slices.Contains(sides, c) && !slices.ContainsFunc(sides, func(other Cell) bool {
			return other != c && t.Deck.open(other) && !slices.Contains(closed, other)
		})
	})
}

func (t *turn) printer(at Cell) *PrinterAt {
	for i := range t.Printers {
		if t.Printers[i].At == at {
			return &t.Printers[i]
		}
	}
	return nil
}

// claimed counts the robots on a trip like this one, for all its materials: on their way to an input, or to take a cube that they do not have yet.
func (t *turn) claimed(trip Trip) (count int) {
	for i := range t.Crew {
		p := &t.Crew[i]
		if p.Task == Carries && p.Trip.Of != "" && p.Trip.Printer == trip.Printer && p.Trip.Side == trip.Side && p.Trip.Supply == trip.Supply && (trip.Supply || p.Load == "") {
			count++
		}
	}
	return count
}

// left counts the cubes of the stock that nobody has set out for.
func (t *turn) left(m Material) int {
	count := t.Stock[slices.Index(Materials, m)]
	for i := range t.Crew {
		if p := &t.Crew[i]; p.Task == Carries && p.Trip.Supply && p.Load == "" && p.Trip.Of == m {
			count--
		}
	}
	return count
}

// takes tells whether an input of a printer that stays may have a material, whatever the room left: its recipe wants it there,
// and nothing else is in the way.
func (p *PrinterAt) takes(input int, m Material) bool {
	return recipe(p.Recipe).wants(input) == m && (p.Inputs[input].Cubes == 0 || p.Inputs[input].Of == m)
}

// findTrip gives a free robot a cube to carry. Printers and capsules to be taken away are emptied first, then the nearest comes first. It is
// false when there is none.
func (t *turn) findTrip(p *Person) bool {
	if p.Who.Human() || len(t.Printers)+len(t.Capsules) == 0 {
		return false
	}
	g, supplies := t.paths(), false
	leaving, taking := g.leaving[:0], g.stops[:0]
	defer func() { g.leaving, g.stops = leaving[:0], taking[:0] }()
	for i := range t.Printers {
		printer := &t.Printers[i]
		thing := t.thingOf(*printer)
		stays := slices.Contains(t.Target.Things, thing)
		for side := range ThingWide + 1 {
			trip := Trip{Printer: printer.At, Side: side}
			there := printer.made()
			if side < AtOutput {
				pile := printer.Inputs[side]
				there, trip.Of = pile.Cubes, pile.Of
				wanted := recipe(printer.Recipe).wants(side)
				supplies = supplies || stays && wanted != "" && t.wanting(printer, side) && t.left(wanted) > 0
				if there > 0 && stays && printer.takes(side, pile.Of) {
					continue
				}
			}
			if there == 0 {
				continue
			}
			if there -= t.claimed(trip); there <= 0 {
				continue
			}
			if side == AtOutput {
				trip.Of = printer.Output[0]
			}
			stop := place{thing.fronts()[side], t.behind(thing, side), trip}
			if stays {
				taking = append(taking, stop)
			} else {
				leaving = append(leaving, stop)
			}
		}
	}
	for i := range t.Capsules {
		c := &t.Capsules[i]
		trip := Trip{Printer: c.At, Side: AtCapsule, Of: c.Of}
		if c.Cubes == 0 || c.Cubes <= t.claimed(trip) {
			continue
		}
		into := &leaving
		if t.Keeps(*c) {
			into = &taking
		}
		*into = t.beside(*into, p, trip, c.thing())
	}
	if len(leaving) == 0 && len(taking) == 0 && !supplies {
		return false
	}
	all, lasting := t.reserves()
	if len(leaving) > 0 && len(all) > 0 {
		if stop, ok := t.nearest(p.At, leaving); ok {
			return t.goCarry(p, stop)
		}
	}
	if len(lasting) == 0 {
		return false // it would never be free to go
	}
	if supplies {
		taking = t.beside(taking, p, Trip{}, lasting...)
	}
	stop, ok := t.nearest(p.At, taking)
	if !ok {
		return false
	}
	if stop.trip.Of == "" { // beside a reserve: for the nearest input from there
		input, found := t.nearest(stop.cell, t.lacking())
		if !found {
			return false
		}
		stop.trip = input.trip
	}
	return t.goCarry(p, stop)
}

// wanting tells whether an input of a printer that stays has room for one more cube than those on their way.
func (t *turn) wanting(p *PrinterAt, input int) bool {
	return p.takes(input, recipe(p.Recipe).wants(input)) && p.Inputs[input].Cubes+t.claimed(Trip{Printer: p.At, Side: input, Supply: true}) < MostCubes
}

// lacking gives the inputs that lack a cube which is in the stock.
func (t *turn) lacking() (stops []place) {
	for i := range t.Printers {
		p := &t.Printers[i]
		if p.Recipe == "" || !t.Stays(*p) {
			continue
		}
		thing := t.thingOf(*p)
		for input := range ThingWide {
			if m := recipe(p.Recipe).wants(input); m != "" && t.wanting(p, input) && t.left(m) > 0 {
				stops = append(stops, place{thing.fronts()[input], t.behind(thing, input), Trip{Printer: p.At, Side: input, Of: m, Supply: true}})
			}
		}
	}
	return stops
}

// behind gives the cell of a printer where an input, or its output, is.
func (t *turn) behind(thing Thing, side int) Cell {
	if side == AtOutput {
		return thing.turned(Cell{ThingWide - 1, 1})
	}
	return thing.turned(Cell{0, side})
}

// reserves gives those that can be used, and among them those that the target keeps.
func (t *turn) reserves() (all, lasting []Thing) {
	for _, r := range t.Deck.Things {
		if t.serves(r, nil) {
			all = append(all, r)
			if slices.Contains(t.Target.Things, r) {
				lasting = append(lasting, r)
			}
		}
	}
	return all, lasting
}

// served tells whether there is a reserve that can be used.
func (t *turn) served() bool {
	return slices.ContainsFunc(t.Deck.Things, func(r Thing) bool { return t.serves(r, nil) })
}

// beside adds the cells from where someone may use some reserves, or a capsule, for a trip: where nobody else stops nor works. One to
// be changed is only given when there is no other.
func (t *turn) beside(stops []place, p *Person, trip Trip, things ...Thing) []place {
	before, others := len(stops), []place(nil)
	for _, r := range things {
		var used uint64
		for i := range t.Crew {
			if other := &t.Crew[i]; other != p {
				used |= r.around(other.stop())
				if other.Task == Works {
					used |= r.around(other.Site)
				}
			}
		}
		for z := r.At.Z; z <= r.to().Z; z++ {
			for x := r.At.X; x <= r.to().X; x++ {
				for _, c := range [4]Cell{{x + 1, z}, {x - 1, z}, {x, z + 1}, {x, z - 1}} {
					if r.has(c) || !t.Deck.open(c) || used&r.around(c) != 0 {
						continue
					}
					if stop := (place{c, Cell{x, z}, trip}); t.differs(c) || t.before(c) {
						others = append(others, stop)
					} else {
						stops = append(stops, stop)
					}
				}
			}
		}
	}
	if len(stops) > before {
		return stops
	}
	return append(stops, others...)
}

// around gives a bit to each cell of a thing and to each one beside, corners included. The others have none.
func (t Thing) around(c Cell) uint64 {
	const wide = ThingWide + 2
	x, z := c.X-t.At.X+1, c.Z-t.At.Z+1
	if x < 0 || z < 0 || x >= wide || z >= wide {
		return 0
	}
	return 1 << (z*wide + x)
}

// nearest gives the first of some places by the steps to walk. At the same one, the first given.
func (t *turn) nearest(from Cell, places []place) (place, bool) {
	if len(places) == 0 {
		return place{}, false
	}
	g := t.paths()
	g.cells = g.cells[:0]
	for _, p := range places {
		g.cells = append(g.cells, p.cell)
	}
	i := g.nearest(from, g.cells)
	if i < 0 {
		return place{}, false
	}
	return places[i], true
}

// goCarry sends a robot to a place, to take or to put there.
func (t *turn) goCarry(p *Person, to place) bool {
	p.Task, p.Trip = Carries, to.trip
	t.head(p, to.cell, to.site)
	return true
}

func (t *turn) head(p *Person, to, site Cell) {
	p.Site, p.Since, p.Blocked = site, t.Tick, 0
	if to == p.At {
		p.Path = nil
		t.settle(p)
		return
	}
	p.Room, p.Path, p.Left = "", t.paths().path(p.At, to, nil), 0
}

// carry lives a tick of a robot that carries, or goes to. It is true when it goes on walking.
func (t *turn) carry(p *Person) bool {
	if !t.onTrip(p) {
		if p.Load == "" {
			p.Path, p.Blocked = nil, 0
			t.release(p, ByTime)
		} else {
			t.bringBack(p)
		}
		return p.Walking()
	}
	if p.Walking() {
		return true
	}
	if p.Left--; p.Left > 0 {
		return false
	}
	t.handOver(p)
	return p.Walking()
}

// onTrip tells whether what a robot is about still makes sense. What it has not taken yet, it leaves; what it has, it brings back.
func (t *turn) onTrip(p *Person) bool {
	printer := t.printer(p.Trip.Printer)
	served := func() bool {
		reserve, _ := t.Deck.thingOn(p.Site)
		return t.serves(reserve, nil)
	}
	switch {
	case p.Trip.Of == "": // on the way to a reserve, or waiting for one
		return p.Site != (Cell{}) && served()
	case p.Trip.Side == AtCapsule:
		c := t.capsule(p.Trip.Printer)
		return c != nil && c.Cubes > 0 && t.served()
	case printer == nil:
		return false
	case p.Trip.Supply:
		return t.Stays(*printer) && printer.takes(p.Trip.Side, p.Trip.Of) && (p.Load != "" || served())
	}
	if !t.served() {
		return false
	}
	if p.Trip.Side == AtOutput {
		return printer.made() > 0
	}
	pile := printer.Inputs[p.Trip.Side]
	return pile.Cubes > 0 && pile.Of == p.Trip.Of && !(t.Stays(*printer) && printer.takes(p.Trip.Side, pile.Of))
}

// handOver takes a cube, or puts it down, from the cell beside.
func (t *turn) handOver(p *Person) {
	printer := t.printer(p.Trip.Printer)
	side := p.Trip.Side
	switch {
	case p.Trip.Of == "": // into the stock
		t.count(p.Load, 1)
		p.Load = ""
		t.release(p, ByTime)
	case side == AtCapsule:
		t.Capsules = slices.Clone(t.Capsules)
		c := t.capsule(p.Trip.Printer)
		p.Load = c.Of
		if c.Cubes--; c.Cubes == 0 {
			c.Of = ""
		}
		t.bringBack(p)
	case p.Trip.Supply && p.Load == "":
		t.count(p.Trip.Of, -1)
		p.Load = p.Trip.Of
		thing := t.thingOf(*printer)
		t.head(p, thing.fronts()[side], t.behind(thing, side))
	case p.Trip.Supply:
		printer.Inputs[side] = Pile{p.Load, printer.Inputs[side].Cubes + 1}
		p.Load = ""
		t.release(p, ByTime)
	case side == AtOutput:
		p.Load = printer.Output[0]
		copy(printer.Output[:], printer.Output[1:])
		printer.Output[MostCubes-1] = ""
		t.bringBack(p)
	default:
		p.Load = p.Trip.Of
		if printer.Inputs[side].Cubes--; printer.Inputs[side].Cubes == 0 {
			printer.Inputs[side] = Pile{}
		}
		t.bringBack(p)
	}
}

// count changes the stock.
func (t *turn) count(m Material, by int) {
	t.Stock = slices.Clone(t.Stock)
	t.Stock[slices.Index(Materials, m)] += by
}

// bringBack sends a robot with a cube to the nearest reserve, one that stays if it can. Without any, it waits, out of the way of
// the works and of the printers: standing where the next reserve must be made, or on the only cell from where to end it, it would
// wait for itself.
func (t *turn) bringBack(p *Person) {
	waited := p.Trip.Of == "" && p.Site == (Cell{})
	p.Trip = Trip{}
	all, lasting := t.reserves()
	g := t.paths()
	for _, some := range [][]Thing{lasting, all} {
		g.stops = t.beside(g.stops[:0], p, Trip{}, some...)
		if stop, ok := t.nearest(p.At, g.stops); ok {
			t.head(p, stop.cell, stop.site)
			return
		}
	}
	if waited && p.Walking() {
		return
	}
	if !waited {
		p.Site, p.Path, p.Blocked, p.Since, p.Room = Cell{}, nil, 0, t.Tick, t.Deck.Under(p.At)
	}
	if t.hinders(p.At) {
		var free []Cell
		for z := range t.Deck.Depth {
			for x := range t.Deck.Width {
				if c := (Cell{x, z}); c != p.At && t.Deck.open(c) && !t.hinders(c) && t.free(c, true) {
					free = append(free, c)
				}
			}
		}
		if i := t.paths().nearest(p.At, free); i >= 0 {
			t.head(p, free[i], Cell{})
		}
	}
}

// hinders tells whether someone who waits on a cell would be in the way: of who works on it or from it, or uses a printer or a pad.
func (t *turn) hinders(c Cell) bool {
	return t.kept(c) || t.differs(c) || t.differs(Cell{c.X + 1, c.Z}) || t.differs(Cell{c.X - 1, c.Z}) || t.differs(Cell{c.X, c.Z + 1}) || t.differs(Cell{c.X, c.Z - 1})
}

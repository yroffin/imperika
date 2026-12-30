package domain

import "slices"

// Capsules fetch cubes from the planet beside the ark, by themselves (ADR 0034). Nobody is in them, and none is ever left behind.

const (
	// LongestWay is the most ticks to go to the planet, or to come back, whatever is known: see CapsuleWayMinutes.
	LongestWay = TicksPerHour
	// Loading is the ticks to load all its cubes, one after the other.
	Loading = 2 * TicksPerHour
	// AtCapsule is the side of a trip that empties a capsule, after those of a printer.
	AtCapsule = AtOutput + 1
	// PadAround is the cells of a landing pad on each side of its capsule.
	PadAround = (LandingWide - ThingWide) / 2
)

// Search is a forgotten world to search, asked for by a player (ADR 0035).
type Search struct {
	Asked bool   `json:"asked"`
	By    string `json:"by"`
}

// CapsuleAt is what a capsule holds and does. It is known by the corner of its cradle, and is there from when it can first be used to
// when the first cell of its cradle is taken away.
type CapsuleAt struct {
	At Cell `json:"at"`
	// Stopped is true when a player wants it to stay.
	Stopped bool `json:"stopped"`
	// Search is the one that its next trip is for, or the one under way until it is back or cut short.
	Search Search `json:"search"`
	// Of is what it brings, or has on its cradle, and Cubes how many it has there: none while it is away, see Loaded. Away for nothing, it
	// searches.
	Of    Material `json:"of"`
	Cubes int      `json:"cubes"`
	// To is the planet of the trip under way, 0 on its cradle.
	To Planet `json:"to"`
	// Left and Turns are the ticks when it left, and when it turns back.
	Left  int64 `json:"left"`
	Turns int64 `json:"turns"`
	// Way is the ticks to go of the trip under way, and Hold how many cubes it brings, or brought if it still has some. They stay those it
	// left with, whatever is learned meanwhile.
	Way  int64 `json:"way"`
	Hold int   `json:"hold"`
}

// Away tells whether it is not on its cradle.
func (c CapsuleAt) Away() bool { return c.To != 0 }

// Back is the tick when it is on its cradle again: the way back is as long as the one it made.
func (c CapsuleAt) Back() int64 { return c.Turns + min(c.Way, c.Turns-c.Left) }

// Searches tells whether the trip under way is a search, cut short or not.
func (c CapsuleAt) Searches() bool { return c.Away() && c.Of == 0 }

// whole tells whether the trip under way was not cut short: all the time there is spent, or to be.
func (c CapsuleAt) whole() bool { return c.Turns >= c.Left+c.Way+Loading }

// Loaded counts the cubes it has at a tick, away or not.
func (c CapsuleAt) Loaded(tick int64) int {
	if !c.Away() || c.Searches() {
		return c.Cubes
	}
	spent := min(tick, c.Turns) - c.Left - c.Way
	return int(min(max(spent, 0), Loading)) * c.Hold / Loading
}

func (c CapsuleAt) empty() bool { return !c.Away() && c.Cubes == 0 }

func (c CapsuleAt) thing() Thing { return Thing{Kind: Capsule, At: c.At} }

// recalled is the same capsule turned back at a tick, if it is still on its way out or loading.
func (c CapsuleAt) recalled(tick int64) CapsuleAt {
	if c.Away() {
		c.Turns = min(c.Turns, tick)
	}
	return c
}

// lands tells whether a cell is on the pad of a capsule.
func (c CapsuleAt) lands(at Cell) bool {
	return at.X >= c.At.X-PadAround && at.Z >= c.At.Z-PadAround && at.X < c.At.X+ThingWide+PadAround && at.Z < c.At.Z+ThingWide+PadAround
}

// Keeps tells whether the target still has a capsule. Otherwise it goes no more.
func (w *World) Keeps(c CapsuleAt) bool { return slices.Contains(w.Target.Things, c.thing()) }

// away gives the tick when the last capsule is back, false when all are there.
func (w World) away() (back int64, some bool) {
	for _, c := range w.Capsules {
		if c.Away() {
			back, some = max(back, c.Back()), true
		}
	}
	return back, some
}

// Recall gives the ticks that the capsules away would need to be all back, if they were called now. It is 0 when none is away.
func (w World) Recall() (ticks int64) {
	for _, c := range w.Capsules {
		if c.Away() {
			ticks = max(ticks, c.recalled(w.Tick).Back()-w.Tick)
		}
	}
	return ticks
}

// back tells whether a capsule that leaves at a tick is there again before the ark leaves this stop.
func (w *World) back(leaves int64) bool {
	return !w.Parting.Asked && leaves+int64(2*w.Number(CapsuleWayMinutes)+Loading) < w.Departs()
}

// Gathering is what a capsule does, or why it stays.
type Gathering string

// What a capsule may do.
const (
	Goes      Gathering = "goes"
	Loads     Gathering = "loads"
	Explores  Gathering = "searches"
	ComesBack Gathering = "comes_back"
	Unloads   Gathering = "unloads"
	GoesSoon  Gathering = "ready"
	// The reasons to stay, the first one that holds.
	Dismantled Gathering = "leaving" // the target has it no more
	Halted     Gathering = "stopped"
	WaitsJump  Gathering = "jump"
	OnTheWay   Gathering = "under_way"
	TooLate    Gathering = "too_late" // it would not be back before the ark leaves
)

// Gatherings lists them all.
var Gatherings = []Gathering{Goes, Loads, Explores, ComesBack, Unloads, GoesSoon, Dismantled, Halted, WaitsJump, OnTheWay, TooLate}

// Gathering tells what a capsule does, or why it stays.
func (w World) Gathering(c CapsuleAt) Gathering {
	switch {
	case c.Away() && w.Tick >= c.Turns:
		return ComesBack
	case c.Away() && w.Tick < c.Left+c.Way:
		return Goes
	case c.Searches():
		return Explores
	case c.Away():
		return Loads
	case c.Cubes > 0:
		return Unloads
	case !w.Keeps(c):
		return Dismantled
	case c.Stopped && !c.Search.Asked: // for a search, it goes once more
		return Halted
	case w.Held():
		return WaitsJump
	case w.UnderWay():
		return OnTheWay
	case !w.back(w.Tick):
		return TooLate
	}
	return GoesSoon
}

// gathers gives the material to bring from the planet beside the ark: of two, the one there is the least of aboard.
func (w World) gathers() Material {
	total := func(m Material) int {
		stock, printers, capsules, robots := w.Aboard(m)
		return stock + printers + capsules + robots
	}
	holds := w.Lore.Holds(w.Beside())
	best := holds[0]
	for _, m := range holds[1:] {
		if total(m) < total(best) {
			best = m
		}
	}
	return best
}

// recall turns back those away, all of them or only those that the target no longer has. A search cut short is over, and so is one that
// can no longer begin.
func (t *turn) recall(all bool) {
	for i, c := range t.Capsules {
		back, leaves := c.recalled(t.Tick), !t.Keeps(c)
		if cut := c.Searches() && back.Turns != c.Turns; cut || leaves && !(c.Searches() && c.whole()) {
			back.Search = Search{}
		}
		if back != c && (all || leaves) {
			t.Capsules = slices.Clone(t.Capsules)
			t.Capsules[i] = back
		}
	}
}

// land puts back on their cradles those whose trip ends. It comes before the ark may leave.
func (t *turn) land() {
	for i, c := range t.Capsules {
		if !c.Away() || t.Tick < c.Back() {
			continue
		}
		cubes := c.Loaded(t.Tick)
		switch {
		case c.Searches() && c.whole():
			t.learn(c)
			c.Search = Search{}
		case c.whole():
			t.record(Event{Kind: CapsuleBack, Why: ByTime, At: c.At, Planet: t.planetID(c.To), Material: t.Lore.Materials[c.Of].ID, Cubes: cubes})
		default:
			t.record(Event{Kind: CapsuleBack, Why: ByRecall, At: c.At, Planet: t.planetID(c.To), Material: t.Lore.Materials[c.Of].ID, Cubes: cubes})
		}
		if cubes > 0 && !slices.Contains(t.Had, c.Of) {
			t.Had = append(slices.Clone(t.Had), c.Of)
		}
		t.Capsules = slices.Clone(t.Capsules)
		c.To, c.Cubes, c.Left, c.Turns, c.Way = 0, cubes, 0, 0, 0
		if cubes == 0 {
			c.Of, c.Hold = 0, 0
		}
		t.Capsules[i] = c
	}
}

// launch adds the capsules that can be used from now on, then sends those that may go. It comes after the ark left or arrived.
func (t *turn) launch() {
	for _, thing := range t.Deck.Things {
		if thing.Kind != Capsule || slices.ContainsFunc(t.Capsules, func(c CapsuleAt) bool { return c.At == thing.At }) {
			continue
		}
		if t.Deck.whole(thing) && slices.Contains(t.Target.Things, thing) {
			t.Capsules = append(slices.Clone(t.Capsules), CapsuleAt{At: thing.At})
		}
	}
	var of Material // the same for all those of a tick: nothing comes aboard meanwhile
	for i, c := range t.Capsules {
		if t.Gathering(c) != GoesSoon {
			continue
		}
		if of == 0 {
			of = t.gathers()
		}
		if c.Of = of; c.Search.Asked {
			c.Of = 0
		}
		t.Capsules = slices.Clone(t.Capsules)
		c.Way, c.Hold = int64(t.Number(CapsuleWayMinutes)), t.Number(CapsuleCubes)
		c.To, c.Left, c.Turns = t.Voyage.To, t.Tick, t.Tick+c.Way+Loading
		t.Capsules[i] = c
	}
}

func (t *turn) capsule(at Cell) *CapsuleAt {
	for i := range t.Capsules {
		if t.Capsules[i].At == at {
			return &t.Capsules[i]
		}
	}
	return nil
}

// setCapsule stops a capsule, or lets it go again. It always ends its trip.
func (t *turn) setCapsule(o Order) {
	c, stops := t.capsule(o.At), o.Kind == StopCapsule
	if c == nil || c.Stopped == stops || !t.Keeps(*c) {
		return
	}
	t.Capsules = slices.Clone(t.Capsules)
	t.capsule(o.At).Stopped = stops
	kind := CapsuleFreed
	if stops {
		kind = CapsuleStopped
	}
	t.record(Event{Kind: kind, Why: ByPlayer, By: o.By, At: o.At})
}

// kept tells whether nobody stays on a cell: before a printer, or on the pad of a capsule. People still walk across.
func (t *turn) kept(c Cell) bool { return t.before(c) || t.onPad(c) }

func (t *turn) onPad(at Cell) bool {
	for i := range t.Capsules {
		if t.Capsules[i].lands(at) {
			return true
		}
	}
	return false
}

// withoutPad gives the cells of the capsules of a plan that are not in the middle of a landing pad.
func (d Deck) withoutPad(marks []Mark) (strips []Strip) {
	for _, thing := range d.Things {
		if thing.Kind == Capsule && !slices.ContainsFunc(marks, func(m Mark) bool { return m.carries(thing) }) {
			strips = append(strips, thing.strips()...)
		}
	}
	return strips
}

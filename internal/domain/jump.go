package domain

import "slices"

const (
	// Preparing is the least ticks between the order and the jump: one may still call it off. Capsules away may need more.
	Preparing = TicksPerHour / 2
	// Leaping is the ticks the jump lasts. Nothing stops it.
	Leaping = TicksPerHour / 2
	// Recovering is the ticks the engines need after a jump before another one.
	Recovering = 12 * TicksPerHour
)

// Jump goes from a system to another (ADR 0028). It is empty when none is asked.
type Jump struct {
	To System `json:"to"`
	// Leaves and Arrives are ticks.
	Leaves  int64 `json:"leaves"`
	Arrives int64 `json:"arrives"`
}

// Jumping tells whether a player may ask for a jump, or why not.
type Jumping string

// What may be said to who wants to jump.
const (
	JumpReady       Jumping = "ready"
	JumpUnderWay    Jumping = "under_way"
	JumpEnginesRest Jumping = "engines_rest"
	JumpPreparing   Jumping = "preparing"
	JumpGoing       Jumping = "jumping"
)

// Jumpings lists them all.
var Jumpings = []Jumping{JumpReady, JumpUnderWay, JumpEnginesRest, JumpPreparing, JumpGoing}

// Held tells whether a jump is asked or under way: then the course, the speed and the departure wait.
func (w World) Held() bool { return w.Jump.To != "" }

// Between tells whether the ark is between two systems, and so in none.
func (w World) Between() bool { return w.Held() && w.Tick >= w.Jump.Leaves }

// Jumping gives the ticks to wait too, or those left of the preparation or of the jump. Of two reasons, the one that ends last.
func (w World) Jumping() (Jumping, int64) {
	arrives, rests := w.Voyage.Arrives-w.Tick, w.Ready-w.Tick
	switch {
	case w.Between():
		return JumpGoing, w.Jump.Arrives - w.Tick
	case w.Held():
		return JumpPreparing, w.Jump.Leaves - w.Tick
	case arrives > 0 && arrives >= rests:
		return JumpUnderWay, arrives
	case rests > 0:
		return JumpEnginesRest, rests
	}
	return JumpReady, 0
}

// Reach lists the systems one may jump to.
func (w World) Reach() []System {
	if w.Held() {
		return []System{}
	}
	return slices.DeleteFunc(slices.Clone(Systems), func(s System) bool { return s == w.System })
}

// prepareJump obeys a player. One that is not possible changes nothing.
func (t *turn) prepareJump(order Order) {
	if can, _ := t.Jumping(); can != JumpReady || order.Stop != t.Stop() || !slices.Contains(t.Reach(), order.System) {
		return
	}
	t.recall(true)
	back, _ := t.away()
	leaves := max(t.Tick+Preparing, back)
	t.Jump = Jump{To: order.System, Leaves: leaves, Arrives: leaves + Leaping}
	t.record(Event{Kind: JumpPrepared, Why: ByPlayer, By: order.By, System: order.System})
}

// callOffJump obeys a player, until the jump begins.
func (t *turn) callOffJump(order Order) {
	if can, _ := t.Jumping(); can != JumpPreparing || order.Stop != t.Stop() {
		return
	}
	t.record(Event{Kind: JumpCalledOff, Why: ByPlayer, By: order.By, System: t.Jump.To})
	t.Jump = Jump{}
}

// leap begins and ends the jump when it is time.
func (t *turn) leap() {
	switch t.Tick {
	case t.Jump.Leaves:
		t.Next, t.Parting = "", Parting{} // a planet of the system left
		t.dropSearches()
		t.record(Event{Kind: JumpBegan, Why: ByTime, Planet: t.Voyage.To})
	case t.Jump.Arrives:
		planets := t.Jump.To.Planets()
		// As if the ark had come from the planet before the farthest: nothing is left of the other system.
		came := Voyage{From: planets[len(planets)-2], To: planets[len(planets)-1], Left: t.Jump.Leaves, Arrives: t.Tick}
		t.System, t.Before, t.Voyage, t.Changes = t.Jump.To, came, came, nil
		t.Jump, t.Ready = Jump{}, t.Tick+Recovering
		t.record(Event{Kind: JumpEnded, Why: ByTime, Planet: came.To})
	}
}

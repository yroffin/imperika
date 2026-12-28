package domain

import "slices"

// Speed is how fast the ark goes. Time aboard has none (ADR 0004).
type Speed string

// Speeds of the ark.
const (
	Slow   Speed = "slow"
	Cruise Speed = "cruise"
	Fast   Speed = "fast"
	Ultra  Speed = "ultra"
)

// Speeds lists them all, from the slowest.
var Speeds = []Speed{Slow, Cruise, Fast, Ultra}

// Lasts gives the ticks of a whole voyage at this speed.
func (s Speed) Lasts() int64 {
	switch s {
	case Slow:
		return 2 * Crossing
	case Fast:
		return Crossing / 2
	case Ultra:
		return Crossing / 8
	}
	return Crossing
}

const (
	// Turning is the ticks of a voyage before its speed may change: the bow turns, and settles.
	Turning = TicksPerHour
	// Resting is the ticks the engines need between two changes on the way.
	Resting = TicksPerHour
	// Nearing is the least ticks left, before and after a change.
	Nearing = 2 * TicksPerHour
)

// Change is a change of speed on the way.
type Change struct {
	At int64 `json:"at"`
	// Speed and Arrives are those of before.
	Speed   Speed `json:"speed"`
	Arrives int64 `json:"arrives"`
}

// Throttle tells whether a speed may be chosen, or why not.
type Throttle string

// What may be said to who wants another speed.
const (
	Free         Throttle = "free"
	SameSpeed    Throttle = "same"
	BowTurns     Throttle = "bow_turns"
	EnginesRest  Throttle = "engines_rest"
	NearsArrival Throttle = "nears_arrival"
	JumpHolds    Throttle = "jump"
)

// Throttles lists them all.
var Throttles = []Throttle{Free, SameSpeed, BowTurns, EnginesRest, NearsArrival, JumpHolds}

// after gives the ticks left once the speed changed, for those left now.
func (w World) after(left int64, s Speed) int64 {
	now := w.Speed.Lasts()
	return (left*s.Lasts() + now/2) / now
}

// Throttle gives the ticks to wait too. A wait that would end too close to the arrival goes on until it.
func (w World) Throttle(s Speed) (Throttle, int64) {
	switch {
	case s == w.Speed:
		return SameSpeed, 0
	case w.Held():
		return JumpHolds, 0
	case !w.UnderWay():
		return Free, 0
	}
	why, until := BowTurns, w.Voyage.Left+Turning
	if n := len(w.Changes); n > 0 {
		why, until = EnginesRest, w.Changes[n-1].At+Resting // always after the bow has turned
	}
	left := w.Voyage.Arrives - max(w.Tick, until)
	switch {
	case left < Nearing || w.after(left, s) < Nearing:
		return NearsArrival, w.Voyage.Arrives - w.Tick
	case until > w.Tick:
		return why, until - w.Tick
	}
	return Free, 0
}

// setSpeed obeys a player. On the way, only what is left of the voyage changes.
func (t *turn) setSpeed(order Order) {
	if !slices.Contains(Speeds, order.Speed) {
		return
	}
	if can, _ := t.Throttle(order.Speed); can != Free {
		return
	}
	if t.UnderWay() {
		t.Changes = append(slices.Clip(t.Changes), Change{At: t.Tick, Speed: t.Speed, Arrives: t.Voyage.Arrives})
		t.Voyage.Arrives = t.Tick + t.after(t.Voyage.Arrives-t.Tick, order.Speed)
	}
	t.Speed = order.Speed
	t.record(Event{Kind: SpeedSet, Why: ByPlayer, By: order.By, Speed: t.Speed})
}

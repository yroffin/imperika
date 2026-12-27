package domain

// The Vigil (ADR 0010) watches over the ark when no player does. It comes slowly, so that leaving is no way out
// of a danger, and goes slowly, to let one look around.
const (
	// VigilComing is the number of ticks alone before the ark is under its guard.
	VigilComing = 300
	// VigilGoing is the number of ticks its guard still holds once a player is back.
	VigilGoing = 60
)

// Vigil is the state of the guard.
type Vigil struct {
	// Guards is true while nothing can harm the ship nor its crew. Every rule that harms asks it first.
	Guards bool `json:"guards"`
	// Elapsed counts the ticks towards the opposite state, 0 when none is due.
	Elapsed int `json:"elapsed"`
	// Lifted is true when an admin sent it away: it does not come back by itself.
	Lifted bool `json:"lifted"`
}

// next is the Vigil one tick later, with or without a player watching.
func (v Vigil) next(watched bool) Vigil {
	if v.Lifted || v.Guards != watched {
		v.Elapsed = 0
		return v
	}
	v.Elapsed++
	if v.Elapsed >= v.toChange() {
		return Vigil{Guards: !v.Guards}
	}
	return v
}

// Left gives the ticks before the Vigil comes or goes. ok is false when it stays as it is.
func (v Vigil) Left() (ticks int, ok bool) {
	if v.Elapsed == 0 {
		return 0, false
	}
	return v.toChange() - v.Elapsed, true
}

func (v Vigil) toChange() int {
	if v.Guards {
		return VigilGoing
	}
	return VigilComing
}

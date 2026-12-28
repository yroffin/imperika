package domain

// System is a star and its planets, by the name of the star (ADR 0027).
type System string

// The systems the ark may be in.
const (
	HD110067 System = "hd110067"
	HD136352 System = "hd136352"
)

// Systems lists them all. The first one is where a new world starts.
var Systems = []System{HD110067, HD136352}

// Planets lists those of a system, from the closest to the star to the farthest. Never write in it.
func (s System) Planets() []Planet {
	if s == HD136352 {
		return Planets[:3]
	}
	return Planets
}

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

// Holds lists what can be gathered on a planet, one or two materials. They are invented, and never run out. Never write in it.
func (s System) Holds(p Planet) []Material {
	switch {
	case s == HD136352 && p == PlanetB, s == HD110067 && (p == PlanetB || p == PlanetD):
		return gathered[:1]
	case s == HD136352 && p == PlanetC, s == HD110067 && (p == PlanetC || p == PlanetE):
		return gathered[1:]
	}
	return gathered
}

// gathered is what there may be on a planet, the first one coming first when the ark has as much of both.
var gathered = []Material{IronOre, Coal}

// Planets lists those of a system, from the closest to the star to the farthest. Never write in it.
func (s System) Planets() []Planet {
	if s == HD136352 {
		return Planets[:3]
	}
	return Planets
}

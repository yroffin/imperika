package domain

import "slices"

// Planet is one of those of the system the ark is in (ADR 0023), by its letter.
type Planet string

// Planets, from the closest to the star to the farthest.
const (
	PlanetB Planet = "b"
	PlanetC Planet = "c"
	PlanetD Planet = "d"
	PlanetE Planet = "e"
	PlanetF Planet = "f"
	PlanetG Planet = "g"
)

// Planets lists them all.
var Planets = []Planet{PlanetB, PlanetC, PlanetD, PlanetE, PlanetF, PlanetG}

const (
	// Mooring is the ticks spent beside a planet.
	Mooring = 5 * TicksPerDay
	// Crossing is the ticks from a planet to another.
	Crossing = 2 * TicksPerDay
)

// Voyage goes from a planet to another. Once arrived, the ark stays beside that one until the next voyage.
type Voyage struct {
	From Planet `json:"from"`
	To   Planet `json:"to"`
	// Left and Arrives are ticks.
	Left    int64 `json:"left"`
	Arrives int64 `json:"arrives"`
}

// Moor puts a world without voyage beside its first planet, as if the ark had just come there from the next one.
func Moor(w World) World {
	w.Voyage = Voyage{From: PlanetC, To: PlanetB, Left: w.Tick - Crossing, Arrives: w.Tick}
	return w
}

// UnderWay tells whether the ark is between two planets.
func (w World) UnderWay() bool { return w.Tick < w.Voyage.Arrives }

// sail arrives and leaves when it is time. The ark chooses its way alone.
func (t *turn) sail() {
	switch t.Tick {
	case t.Voyage.Arrives:
		t.record(Event{Kind: ArkArrived, Why: ByTime, Planet: t.Voyage.To})
	case t.Voyage.Arrives + Mooring:
		from := t.Voyage.To
		others := slices.DeleteFunc(slices.Clone(Planets), func(p Planet) bool { return p == from })
		var lot float64
		lot, t.Random = Draw(t.Random)
		t.Before = t.Voyage
		t.Voyage = Voyage{From: from, To: others[int(lot*float64(len(others)))], Left: t.Tick, Arrives: t.Tick + Crossing}
		t.record(Event{Kind: ArkLeft, Why: ByTime, Planet: from})
	}
}

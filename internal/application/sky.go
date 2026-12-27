package application

import (
	"math"

	"github.com/yroffin/imperika/internal/domain"
)

// Where the star, the planets and the ark are (ADR 0023). All is computed from the tick, only to be shown: nothing here
// goes back in the world.
//
// The axes do not turn: x goes from the star to the Sun, y up from the plane of the orbits, which is the one of the
// deck. Lengths are in kilometres, angles in radians, from x towards z.

const (
	astronomicalUnit = 149_597_870.7
	earthRadius      = 6_378.1
	starRadius       = 0.788 * 695_700
	// dayOne is the date of tick 0, in days, counted like the passages below.
	dayOne = 40.0

	// moored is how far the ark stays from the centre of a planet, in radii of that one.
	moored = 12
	// clearance is how close the ark comes to the centre of the star, in radii: a little more than the 3 promised.
	clearance = 3.2
	// bent is how long the way around the star is, on each side, in radii. All the planets are farther than that.
	bent = 15
	// turning is the ticks the bow takes to turn, at the departure.
	turning = 30
)

// beside is where a planet is from the ark beside it, for a bow along x: behind and below, at the lower left of the
// view of the opening. Chosen by eye.
var beside = func() Direction {
	const under, around = 40 * math.Pi / 180, -163 * math.Pi / 180
	return Direction{math.Cos(under) * math.Cos(around), -math.Sin(under), math.Cos(under) * math.Sin(around)}
}()

// orbit is a planet as it really is: Luque et al. 2023, from the NASA Exoplanet Archive (see CREDITS.md).
type orbit struct {
	period float64 // in days
	far    float64 // from the star, in astronomical units
	radius float64 // in radii of the Earth
	// passage is when it is right between its star and the Sun: BJD - 2 459 600.
	passage float64
}

var orbits = map[domain.Planet]orbit{
	domain.PlanetB: {9.113678, 0.0793, 2.200, 40.15797},
	domain.PlanetC: {13.673694, 0.1039, 2.388, 57.45704},
	domain.PlanetD: {20.519617, 0.1362, 2.852, 108.20282},
	domain.PlanetE: {30.793091, 0.1785, 1.940, 46.0919},
	domain.PlanetF: {41.05854, 0.2163, 2.601, 41.5763},
	domain.PlanetG: {54.76992, 0.2621, 2.607, 56.0921},
}

func describe() []KnownPlanet {
	known := make([]KnownPlanet, len(domain.Planets))
	for i, p := range domain.Planets {
		known[i] = KnownPlanet{Planet: p, Rank: i + 1, Size: orbits[p].radius}
	}
	return known
}

// Direction has a length of 1, on axes that do not turn: y is up.
type Direction struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// SeenSky is what is around the ark, but for the far stars.
type SeenSky struct {
	// Bow is the angle of the bow around y, in radians, from x towards z.
	Bow float64 `json:"bow"`
	// Bound is the angle it turns to, the same as Bow once there.
	Bound   float64      `json:"bound"`
	Star    SeenBody     `json:"star"`
	Planets []SeenPlanet `json:"planets"`
}

// SeenBody is something round in the sky.
type SeenBody struct {
	At Direction `json:"at"`
	// Radius is an angle, in radians.
	Radius float64 `json:"radius"`
	// Far is its distance in astronomical units, to know what is in front.
	Far float64 `json:"far"`
}

// SeenPlanet is one of the planets, always in the same order.
type SeenPlanet struct {
	Planet domain.Planet `json:"planet"`
	Body   SeenBody      `json:"body"`
	// Light is where its star is from it.
	Light Direction `json:"light"`
}

// place is a point from the star, or a way.
type place struct{ x, y, z float64 }

func (a place) plus(b place, times float64) place {
	return place{a.x + b.x*times, a.y + b.y*times, a.z + b.z*times}
}
func (a place) length() float64 { return math.Sqrt(a.x*a.x + a.y*a.y + a.z*a.z) }

func (a place) direction() Direction {
	long := a.length()
	return Direction{short(a.x / long), short(a.y / long), short(a.z / long)}
}

// short leaves out the digits nobody could see: a millionth of a radian is far under a pixel.
func short(value float64) float64 { return math.Round(value*1e6) / 1e6 }

func planetAt(p domain.Planet, tick float64) place {
	o := orbits[p]
	angle := 2 * math.Pi * (dayOne + tick/domain.TicksPerDay - o.passage) / o.period
	return place{o.far * astronomicalUnit * math.Cos(angle), 0, -o.far * astronomicalUnit * math.Sin(angle)}
}

// heading is where the bow points once turned: along the way as it is at the arrival, when both planets have moved.
func heading(v domain.Voyage) float64 {
	way := planetAt(v.To, float64(v.Arrives)).plus(planetAt(v.From, float64(v.Arrives)), -1)
	return math.Atan2(way.z, way.x)
}

// mooring is where the ark stays beside a planet, with this bow.
func mooring(p domain.Planet, bow, tick float64) place {
	sin, cos := math.Sincos(bow)
	side := place{beside.X*cos - beside.Z*sin, beside.Y, beside.X*sin + beside.Z*cos}
	return planetAt(p, tick).plus(side, -moored*orbits[p].radius*earthRadius)
}

// gently goes from 0 to 1, without a jolt at either end.
func gently(done float64) float64 {
	done = min(1, max(0, done))
	return done * done * done * (done*(6*done-15) + 10)
}

// bowAt gives the bow at the tick of the world, and where it turns to.
func bowAt(w domain.World) (now, bound float64) {
	bound = heading(w.Voyage)
	if since := w.Tick - w.Voyage.Left; w.UnderWay() && since < turning {
		from := heading(w.Before)
		now = from + math.Remainder(bound-from, 2*math.Pi)*gently(float64(since)/turning) // the short way
		return now, bound
	}
	return bound, bound
}

// line tells where the ark would be at a tick if nothing were in the way: on the straight line between the two planets,
// which moves with them. So it leaves one and joins the other gently, although they never stop.
func line(w domain.World) func(tick float64) place {
	v, before, bound := w.Voyage, heading(w.Before), heading(w.Voyage)
	return func(tick float64) place {
		from, to := mooring(v.From, before, tick), mooring(v.To, bound, tick)
		return from.plus(to.plus(from, -1), gently((tick-float64(v.Left))/float64(v.Arrives-v.Left)))
	}
}

// arkAt gives where the ark is at the tick of the world. Only the star can be in the way: the ark is always higher
// above the planets than 3 of their radii.
func arkAt(w domain.World) place {
	tick := float64(w.Tick)
	if !w.UnderWay() {
		return mooring(w.Voyage.To, heading(w.Voyage), tick)
	}
	on := line(w)
	at := on(tick)
	// Where the line comes closest to the star: roughly, then between the two neighbours.
	const step = 30
	left, arrives := float64(w.Voyage.Left), float64(w.Voyage.Arrives)
	best, nearest := left, math.Inf(1)
	for t := left; t <= arrives; t += step {
		if far := on(t).length(); far < nearest {
			best, nearest = t, far
		}
	}
	if nearest > bent*starRadius {
		return at
	}
	low, high := best-step, best+step
	for high-low > 0.01 {
		third := (high - low) / 3
		if on(low+third).length() < on(high-third).length() {
			high -= third
		} else {
			low += third
		}
	}
	best = (low + high) / 2
	closest := on(best)
	missing := clearance*starRadius - closest.length()
	apart := at.plus(closest, -1).length() / (bent * starRadius)
	if missing <= 0 || apart >= 1 {
		return at
	}
	// Aside, away from the star. Not from its centre: the line may go right through it.
	way := on(best+1).plus(on(best-1), -1)
	aside := place{-way.z, 0, way.x}
	if aside.x*closest.x+aside.z*closest.z < 0 {
		aside = place{way.z, 0, -way.x}
	}
	share := 1 - apart*apart
	return at.plus(aside, missing*share*share*share/aside.length())
}

func seeSky(w domain.World) SeenSky {
	ark := arkAt(w)
	body := func(at place, radius float64) SeenBody {
		way := at.plus(ark, -1)
		far := way.length()
		return SeenBody{At: way.direction(), Radius: short(math.Asin(radius / far)), Far: short(far / astronomicalUnit)}
	}
	now, bound := bowAt(w)
	sky := SeenSky{Bow: short(now), Bound: short(bound), Star: body(place{}, starRadius), Planets: make([]SeenPlanet, len(domain.Planets))}
	for i, p := range domain.Planets {
		at := planetAt(p, float64(w.Tick))
		sky.Planets[i] = SeenPlanet{Planet: p, Body: body(at, orbits[p].radius*earthRadius), Light: place{}.plus(at, -1).direction()}
	}
	return sky
}

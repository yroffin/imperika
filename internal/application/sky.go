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
	sunRadius        = 695_700.0
	// dayOne is the date of tick 0, in days, counted like the passages below.
	dayOne = 40.0

	// moored is how far the ark stays from the centre of a planet, in radii of that one.
	moored = 12
	// clearance is how close the ark comes to the centre of the star, in radii: a little more than the 3 promised.
	clearance = 3.2
	// closest is how close it may ever be, whatever the way: see spared.
	closest = 3.02
	// bent is how long the way around the star is, on each side, in radii. All the planets are farther than that.
	bent = 15
	// turning is the ticks the bow takes to turn, at the departure and after a change of speed.
	turning = 30
)

// beside is where a planet is from the ark beside it, for a bow along x: behind and below, at the lower left of the
// view of the opening. Chosen by eye.
var beside = func() Direction {
	const under, around = 40 * math.Pi / 180, -163 * math.Pi / 180
	return Direction{math.Cos(under) * math.Cos(around), -math.Sin(under), math.Cos(under) * math.Sin(around)}
}()

// orbit is a planet as it really is.
type orbit struct {
	period float64 // in days
	far    float64 // from the star, in astronomical units
	radius float64 // in radii of the Earth
	// passage is when it is right between its star and the Sun: BJD - 2 459 600.
	passage float64
}

// system is a star and its planets, as they really are.
type system struct {
	name domain.System
	star float64 // the radius of the star, in kilometres
	// parsecs is its distance to the Sun.
	parsecs float64
	orbits  map[domain.Planet]orbit
}

// The orbits are those of Luque et al. 2023 for the first one and of Ehrenreich et al. 2023 for the second, from the NASA
// Exoplanet Archive (see CREDITS.md).
var systems = map[domain.System]*system{
	domain.HD110067: {domain.HD110067, 0.788 * sunRadius, 32.1585, map[domain.Planet]orbit{
		domain.PlanetB: {9.113678, 0.0793, 2.200, 40.15797},
		domain.PlanetC: {13.673694, 0.1039, 2.388, 57.45704},
		domain.PlanetD: {20.519617, 0.1362, 2.852, 108.20282},
		domain.PlanetE: {30.793091, 0.1785, 1.940, 46.0919},
		domain.PlanetF: {41.05854, 0.2163, 2.601, 41.5763},
		domain.PlanetG: {54.76992, 0.2621, 2.607, 56.0921},
	}},
	domain.HD136352: {domain.HD136352, 1.054 * sunRadius, 14.682, map[domain.Planet]orbit{
		domain.PlanetB: {11.577794, 0.0963, 1.643, -655.62936},
		domain.PlanetC: {27.592076, 0.1717, 2.857, -645.59058},
		domain.PlanetD: {107.1363, 0.4243, 2.507, -268.81239},
	}},
}

const (
	lightYears = 3.261564 // in a parsec
	// sunMagnitude is the one of the Sun at 10 parsecs. The faintest a naked eye sees is the one of assets/sky.
	sunMagnitude = 4.85
	faintest     = 6.5
)

// sun gives the magnitude of the Sun from there.
func (s *system) sun() float64 { return sunMagnitude + 5*math.Log10(s.parsecs/10) }

func describe(lore *domain.Lore) []KnownSystem {
	known := make([]KnownSystem, len(domain.Systems))
	for i, name := range domain.Systems {
		s := systems[name]
		known[i] = KnownSystem{System: name, LightYears: math.Round(s.parsecs*lightYears*10) / 10, SunSeen: s.sun() < faintest,
			Planets: make([]KnownPlanet, len(name.Planets()))}
		for j, p := range name.Planets() {
			site := domain.Site{System: name, Planet: p}
			known[i].Planets[j] = KnownPlanet{Planet: p, Rank: j + 1, Size: s.orbits[p].radius, Forgotten: lore.Left(site) > 0}
			for _, m := range lore.Holds(site) {
				known[i].Planets[j].Holds = append(known[i].Planets[j].Holds, lore.Materials[m].ID)
			}
		}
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
	System domain.System `json:"system"`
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

func (s *system) planetAt(p domain.Planet, tick float64) place {
	o := s.orbits[p]
	angle := 2 * math.Pi * (dayOne + tick/domain.TicksPerDay - o.passage) / o.period
	return place{o.far * astronomicalUnit * math.Cos(angle), 0, -o.far * astronomicalUnit * math.Sin(angle)}
}

// heading is where the bow points once turned: along the way as it is at the arrival, when both planets have moved.
func (s *system) heading(from, to domain.Planet, arrives int64) float64 {
	way := s.planetAt(to, float64(arrives)).plus(s.planetAt(from, float64(arrives)), -1)
	return math.Atan2(way.z, way.x)
}

// mooring is where the ark stays beside a planet, with this bow.
func (s *system) mooring(p domain.Planet, bow, tick float64) place {
	return s.planetAt(p, tick).plus(s.moor(p, bow), 1)
}

// moor is the same, from the planet: it does not move.
func (s *system) moor(p domain.Planet, bow float64) place {
	sin, cos := math.Sincos(bow)
	side := place{beside.X*cos - beside.Z*sin, beside.Y, beside.X*sin + beside.Z*cos}
	return place{}.plus(side, -moored*s.orbits[p].radius*earthRadius)
}

// gently goes from 0 to 1, without a jolt at either end.
func gently(done float64) float64 {
	done = min(1, max(0, done))
	return done * done * done * (done*(6*done-15) + 10)
}

// bowAt gives the bow at the tick of the world, and where it turns to: after a departure, and after a change of speed.
func bowAt(w domain.World) (now, bound float64) {
	s := systems[w.System]
	bound = s.heading(w.Voyage.From, w.Voyage.To, w.Voyage.Arrives)
	from, turns := s.heading(w.Before.From, w.Before.To, w.Before.Arrives), w.Voyage.Left
	if n := len(w.Changes); n > 0 {
		from, turns = s.heading(w.Voyage.From, w.Voyage.To, w.Changes[n-1].Arrives), w.Changes[n-1].At
	}
	if since := w.Tick - turns; w.UnderWay() && since < turning {
		return from + math.Remainder(bound-from, 2*math.Pi)*gently(float64(since)/turning), bound // the short way
	}
	return bound, bound
}

// way is the one of a voyage at one speed, all along: as if it had always been this one.
type way struct {
	system   *system
	from, to domain.Planet
	// leaves and joins are where the ark is beside each, from the planet.
	leaves, joins place
	left, arrives float64
	// Around the star: how far aside, the most at the closest. A length of 0 when nothing is in the way.
	closest, aside place
	shift          float64
}

// line tells where the ark would be at a tick if nothing were in the way: on the straight line between the two planets,
// which moves with them. So it leaves one and joins the other gently, although they never stop.
func (y way) line(tick float64) place {
	from, to := y.system.planetAt(y.from, tick).plus(y.leaves, 1), y.system.planetAt(y.to, tick).plus(y.joins, 1)
	return from.plus(to.plus(from, -1), gently((tick-y.left)/(y.arrives-y.left)))
}

func (y way) at(tick float64) place {
	at := y.line(tick)
	if y.shift == 0 {
		return at
	}
	apart := at.plus(y.closest, -1).length() / (bent * y.system.star)
	if apart >= 1 {
		return at
	}
	share := 1 - apart*apart
	return at.plus(y.aside, y.shift*share*share*share)
}

// chart keeps the ways of a voyage, one more for each change of speed: they cost the most, and none ever changes. It is
// only a memory: without it, the places are the same.
type chart struct {
	system         domain.System
	voyage, before domain.Voyage
	ways           []way
}

// follow gives the ways of the voyage, the present one last.
func (c *chart) follow(w domain.World) []way {
	voyage := w.Voyage
	voyage.Arrives = 0 // it changes on the way
	if c.system != w.System || c.voyage != voyage || c.before != w.Before {
		*c = chart{system: w.System, voyage: voyage, before: w.Before}
	}
	for i := range len(w.Changes) + 1 {
		arrives, speed := w.Voyage.Arrives, w.Speed
		if i < len(w.Changes) {
			arrives, speed = w.Changes[i].Arrives, w.Changes[i].Speed
		}
		if i < len(c.ways) && c.ways[i].arrives == float64(arrives) && c.ways[i].left == float64(arrives-speed.Lasts()) {
			continue
		}
		var last place
		var tick float64
		if i > 0 {
			tick = float64(w.Changes[i-1].At)
			last = c.ways[i-1].at(tick)
		}
		c.ways = append(c.ways[:i], newWay(w, arrives, speed, last, tick))
	}
	return c.ways[:len(w.Changes)+1]
}

// newWay looks for the way of a voyage at this speed. After a change, was is where the ark is at that tick. Only the star
// can be in the way: the ark is always higher above the planets than 3 of their radii.
func newWay(w domain.World, arrives int64, speed domain.Speed, was place, tick float64) way {
	s, from, to := systems[w.System], w.Voyage.From, w.Voyage.To
	y := way{system: s, from: from, to: to, leaves: s.moor(from, s.heading(w.Before.From, w.Before.To, w.Before.Arrives)),
		joins: s.moor(to, s.heading(from, to, arrives)), left: float64(arrives - speed.Lasts()), arrives: float64(arrives)}
	// Where the line comes closest to the star: roughly, then between the two neighbours.
	const steps = 96
	step := (y.arrives - y.left) / steps
	best, nearest := y.left, math.Inf(1)
	for i := range steps + 1 {
		t := y.left + float64(i)*step
		if far := y.line(t).length(); far < nearest {
			best, nearest = t, far
		}
	}
	if nearest > bent*s.star {
		return y
	}
	low, high := best-step, best+step
	for high-low > 0.01 {
		third := (high - low) / 3
		if y.line(low+third).length() < y.line(high-third).length() {
			high -= third
		} else {
			low += third
		}
	}
	best = (low + high) / 2
	y.closest = y.line(best)
	// Aside, away from the star. Not from its centre: the line may go right through it.
	along := y.line(best+1).plus(y.line(best-1), -1)
	aside := place{-along.z, 0, along.x}
	if aside.x*y.closest.x+aside.z*y.closest.z < 0 {
		aside = place{along.z, 0, -along.x}
	}
	shift := clearance*s.star - y.closest.length()
	// Near the star, the ark stays on the side it is on: going to the other one would lead through it.
	if was != (place{}) && y.line(tick).length() < 2*bent*s.star && was.x*aside.x+was.z*aside.z < 0 {
		aside, shift = place{-aside.x, 0, -aside.z}, clearance*s.star+y.closest.length()
	}
	if shift > 0 {
		y.aside, y.shift = aside, shift/aside.length()
	}
	return y
}

// arkAt gives where the ark is at the tick of the world.
func (c *chart) arkAt(w domain.World) place {
	s, tick := systems[w.System], float64(w.Tick)
	if !w.UnderWay() {
		return s.mooring(w.Voyage.To, s.heading(w.Voyage.From, w.Voyage.To, w.Voyage.Arrives), tick)
	}
	n, ways := len(w.Changes), c.follow(w)
	at := ways[n].at(tick)
	if n == 0 || w.Tick-w.Changes[n-1].At >= turning {
		return s.spared(at)
	}
	// After a change of speed, from the way before to the new one: at the change, as much of both is made.
	was := ways[n-1].at(tick)
	return s.spared(was.plus(at.plus(was, -1), gently(float64(w.Tick-w.Changes[n-1].At)/turning)))
}

// spared keeps the ark from coming too close to the star, by pushing it away without a jolt. Between two ways around it, one
// fast and one slow, it would cut the corner. Farther than a few radii, nothing changes.
func (s *system) spared(at place) place {
	const sharp = 32
	far := at.length() / s.star
	if far > 2*closest {
		return at
	}
	return place{}.plus(at, math.Pow(math.Pow(far, sharp)+math.Pow(closest, sharp), 1.0/sharp)/far)
}

// see gives nothing during a jump: the ark is in no system, and a page cannot show what it does not have.
func (c *chart) see(w domain.World) *SeenSky {
	if w.Between() {
		return nil
	}
	s, ark := systems[w.System], c.arkAt(w)
	body := func(at place, radius float64) SeenBody {
		way := at.plus(ark, -1)
		far := way.length()
		return SeenBody{At: way.direction(), Radius: short(math.Asin(radius / far)), Far: short(far / astronomicalUnit)}
	}
	now, bound := bowAt(w)
	sky := SeenSky{System: w.System, Bow: short(now), Bound: short(bound), Star: body(place{}, s.star), Planets: make([]SeenPlanet, len(s.orbits))}
	for i, p := range w.System.Planets() {
		at := s.planetAt(p, float64(w.Tick))
		sky.Planets[i] = SeenPlanet{Planet: p, Body: body(at, s.orbits[p].radius*earthRadius), Light: place{}.plus(at, -1).direction()}
	}
	return &sky
}

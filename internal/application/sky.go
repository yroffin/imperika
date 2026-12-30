package application

import (
	"math"

	"github.com/yroffin/imperika/internal/domain"
)

// Where the star, the planets and the ark are (ADR 0023, ADR 0039, ADR 0040). All is computed from the tick, only to be shown: nothing here
// goes back in the world.
//
// The axes do not turn: x goes from the star to the Sun, y up from the plane of the orbits, which is the one of the
// deck. Lengths are in kilometres, angles in radians, from x towards z.

const (
	astronomicalUnit = 149_597_870.7
	earthRadius      = 6_378.1
	sunRadius        = 695_700.0
	// julian is the date from which the days are counted here, as those of the file are: BJD. dayOne is the one of tick 0.
	julian = 2_459_600
	dayOne = 40.0

	// moored is how far the ark stays from the centre of a planet, in radii of that one.
	moored = 12
	// circles is the ticks the ark takes to go around a planet, the same for all, and settles those its pace takes to grow from
	// nothing once there. They are a choice of the game, not a fact of a planet (ADR 0039).
	circles = domain.TicksPerDay / 3
	settles = domain.TicksPerHour
	// clearance is how close the ark comes to the centre of the star, in radii: a little more than the 3 promised.
	clearance = 3.2
	// closest is how close it may ever be, whatever the way: see spared.
	closest = 3.02
	// bent is how long the way around the star is, on each side, in radii. All the planets are farther than that.
	bent = 15
	// aloft is the angle of the ark over the plane of the planets, seen from the one it comes to or leaves: high enough to pass over
	// it. In orbit, it goes down to that plane, which has the centre of the planet in it.
	aloft = 25 * math.Pi / 180
	// climbs is the ticks it takes to go up again as it leaves: soon enough, whatever its speed, to be there before it passes over the planet.
	climbs = 20
	// turning is the ticks the bow takes to turn, at the departure and after a change of speed. The way around the planet left
	// dies out meanwhile.
	turning = 30
)

// Direction has a length of 1, on axes that do not turn: y is up.
type Direction struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// SeenSky is what is around the ark, but for the far stars.
type SeenSky struct {
	System string `json:"system"`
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
	Planet string   `json:"planet"`
	Body   SeenBody `json:"body"`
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

// moor is where the ark is from the centre of a planet beside it, with this bow: that one is right on the left, so an ark whose bow
// turns goes along the tangent. Settled is how much the ark is in its orbit, from 0 to 1.
func (s *system) moor(p domain.Planet, bow, settled float64) place {
	sin, cos := math.Sincos(bow)
	high, level := math.Sincos(aloft * (1 - settled))
	return place{}.plus(place{-level * sin, high, level * cos}, moored*s.orbits[p].radius*earthRadius)
}

// gently goes from 0 to 1, without a jolt at either end.
func gently(done float64) float64 {
	done = min(1, max(0, done))
	return done * done * done * (done*(6*done-15) + 10)
}

// summed adds up gently over these ticks, when it goes from 0 to 1 in long: what is made at a pace that grows so.
func summed(ticks, long float64) float64 {
	done := min(1, max(0, ticks/long))
	return long*done*done*done*done*(done*(done-3)+2.5) + max(0, ticks-long)
}

// circling gives the bow of the ark around the planet where a voyage led it, which it leaves at left. It turns as the planets do
// around their star, from z towards x, and rests where it is turning ticks after it left.
func (s *system) circling(came domain.Voyage, left, tick float64) float64 {
	const pace = 2 * math.Pi / circles
	stayed := left - float64(came.Arrives)
	since := min(tick-left, turning)
	if since <= 0 {
		return s.heading(came.From, came.To, came.Arrives) - pace*summed(stayed+since, settles)
	}
	return s.heading(came.From, came.To, came.Arrives) - pace*(summed(stayed, settles)+gently(stayed/settles)*(since-summed(since, turning)))
}

// settled is how much the ark is in its orbit around that planet, from 0 to 1: it goes down to it while its pace grows, and up
// again once it left, from wherever it is.
func settled(came domain.Voyage, left, tick float64) float64 {
	return gently((tick-float64(came.Arrives))/settles) * (1 - gently((tick-left)/climbs))
}

// around is the bow while the ark stays beside the planet.
func (s *system) around(w domain.World) float64 {
	return s.circling(w.Voyage, float64(w.Tick), float64(w.Tick))
}

// bowAt gives the bow at the tick of the world, and where it turns to: after a departure, and after a change of speed. Beside a
// planet, it follows the way around it.
func (s *system) bowAt(w domain.World) (now, bound float64) {
	if !w.UnderWay() {
		now = s.around(w)
		return now, now
	}
	v := w.Voyage
	bound = s.heading(v.From, v.To, v.Arrives)
	// The short way is chosen once, from where the bow would rest.
	turn := func(from, rests float64, since int64) float64 {
		return from + math.Remainder(bound-rests, 2*math.Pi)*gently(float64(since)/turning)
	}
	if n := len(w.Changes); n > 0 {
		if since := w.Tick - w.Changes[n-1].At; since < turning {
			was := s.heading(v.From, v.To, w.Changes[n-1].Arrives)
			return turn(was, was, since), bound
		}
	} else if since := w.Tick - v.Left; since < turning {
		left := float64(v.Left)
		return turn(s.circling(w.Before, left, float64(w.Tick)), s.circling(w.Before, left, left+turning), since), bound
	}
	return bound, bound
}

// way is the one of a voyage at one speed, all along: as if it had always been this one.
type way struct {
	system   *system
	from, to domain.Planet
	// leaves and joins are where the ark is beside each, from the planet: once its way around the first has died out, and before the
	// one around the other begins.
	leaves, joins place
	// before is the voyage that led to the first, and parts the tick the ark left it, whatever the speed.
	before domain.Voyage
	parts  float64
	// left and arrives are those of the voyage at this speed.
	left, arrives float64
	// Around the star: how far aside, the most at the closest. A length of 0 when nothing is in the way.
	closest, aside place
	shift          float64
}

// leaving is where the ark would be if it had only stopped going around the planet it leaves, from that planet.
func (y way) leaving(tick float64) place {
	if tick >= y.parts+turning {
		return y.leaves
	}
	tick = max(tick, y.parts)
	return y.system.moor(y.from, y.system.circling(y.before, y.parts, tick), settled(y.before, y.parts, tick))
}

// line tells where the ark would be at a tick if nothing were in the way: on the straight line between the two planets,
// which moves with them. So it leaves one and joins the other gently, although they never stop.
func (y way) line(tick float64) place {
	from, to := y.system.planetAt(y.from, tick).plus(y.leaving(tick), 1), y.system.planetAt(y.to, tick).plus(y.joins, 1)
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
	atlas          *Atlas
	system         domain.System
	voyage, before domain.Voyage
	ways           []way
}

// follow gives the ways of the voyage, the present one last.
func (c *chart) follow(w domain.World) []way {
	voyage := w.Voyage
	voyage.Arrives = 0 // it changes on the way
	if c.system != w.System || c.voyage != voyage || c.before != w.Before {
		*c = chart{atlas: c.atlas, system: w.System, voyage: voyage, before: w.Before}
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
		c.ways = append(c.ways[:i], c.atlas.systems[w.System].newWay(w, arrives, speed, last, tick))
	}
	return c.ways[:len(w.Changes)+1]
}

// newWay looks for the way of a voyage at this speed. After a change, was is where the ark is at that tick. Only the star
// can be in the way: the ark is always higher above the planets than 3 of their radii.
func (s *system) newWay(w domain.World, arrives int64, speed domain.Speed, was place, tick float64) way {
	from, to, parts := w.Voyage.From, w.Voyage.To, float64(w.Voyage.Left)
	y := way{system: s, from: from, to: to, before: w.Before, parts: parts, leaves: s.moor(from, s.circling(w.Before, parts, parts+turning), 0),
		joins: s.moor(to, s.heading(from, to, arrives), 0), left: float64(arrives - speed.Lasts()), arrives: float64(arrives)}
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
	s, tick := c.atlas.systems[w.System], float64(w.Tick)
	if !w.UnderWay() {
		return s.planetAt(w.Voyage.To, tick).plus(s.moor(w.Voyage.To, s.around(w), settled(w.Voyage, tick, tick)), 1)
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
	s, ark := c.atlas.systems[w.System], c.arkAt(w)
	body := func(at place, radius float64) SeenBody {
		way := at.plus(ark, -1)
		far := way.length()
		return SeenBody{At: way.direction(), Radius: short(math.Asin(radius / far)), Far: short(far / astronomicalUnit)}
	}
	now, bound := s.bowAt(w)
	kind := w.Lore.Systems[w.System]
	sky := SeenSky{System: kind.ID, Bow: short(now), Bound: short(bound), Star: body(place{}, s.star), Planets: make([]SeenPlanet, len(s.orbits)-1)}
	for i := range sky.Planets {
		p := domain.Planet(i + 1)
		at := s.planetAt(p, float64(w.Tick))
		sky.Planets[i] = SeenPlanet{Planet: kind.Planets[p].ID, Body: body(at, s.orbits[p].radius*earthRadius), Light: place{}.plus(at, -1).direction()}
	}
	return &sky
}

package application

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
)

const degree = math.Pi / 180

func dot(a, b Direction) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func apart(a, b place) float64 { return a.plus(b, -1).length() }

// planet gives one of the planets seen.
func planet(sky SeenSky, p domain.Planet) SeenPlanet {
	for _, seen := range sky.Planets {
		if seen.Planet == p {
			return seen
		}
	}
	panic(p)
}

// between is a world on its way, that came to its first planet from another one.
func between(before, from, to domain.Planet, left int64) domain.World {
	return domain.World{Tick: left,
		Before: domain.Voyage{From: before, To: from, Left: left - domain.Mooring - domain.Crossing, Arrives: left - domain.Mooring},
		Voyage: domain.Voyage{From: from, To: to, Left: left, Arrives: left + domain.Crossing}}
}

// everyVoyage gives many voyages, spread over years: each pair of planets, at many dates.
func everyVoyage(each func(domain.World)) {
	for i, from := range domain.Planets {
		for j, to := range domain.Planets {
			if i == j {
				continue
			}
			for n := range int64(10) {
				each(between(domain.Planets[(i+1+int(n)%5)%6], from, to, 7200+n*13_577+int64(i*6+j)*911))
			}
		}
	}
}

func TestThePlanetsAreWhereTheyReallyAre(t *testing.T) {
	// Each passes between its star and the Sun at the dates of the archive, and again after each turn.
	for p, o := range orbits {
		for _, turns := range []float64{0, 1, 40} {
			at := planetAt(p, (o.passage+turns*o.period-dayOne)*domain.TicksPerDay)
			if math.Abs(at.x/(o.far*astronomicalUnit)-1) > 1e-9 || at.y != 0 || math.Abs(at.z) > 1 {
				t.Errorf("%s after %v turns: %+v", p, turns, at)
			}
		}
	}
	// Planet b passes on day 1, at 03:47.
	if minutes := (orbits[domain.PlanetB].passage - dayOne) * domain.TicksPerDay; math.Round(minutes) != 227 {
		t.Errorf("planet b passes at tick %v", minutes)
	}
	// Kepler: the same star holds them all, so the cube of the distance follows the square of the period.
	for p, o := range orbits {
		if ratio := math.Pow(o.far, 3) / math.Pow(o.period, 2) / (math.Pow(0.0793, 3) / math.Pow(9.113678, 2)); math.Abs(ratio-1) > 0.02 {
			t.Errorf("%s does not fit: %v", p, ratio)
		}
	}
}

func TestBesideAPlanet(t *testing.T) {
	everyVoyage(func(w domain.World) {
		w.Tick = w.Voyage.Arrives + 1234
		sky := seeSky(w)
		seen := planet(sky, w.Voyage.To).Body
		if wide := 2 * seen.Radius / degree; wide < 9 || wide > 10 {
			t.Fatalf("a disc of %v degrees", wide)
		}
		if far := apart(arkAt(w), planetAt(w.Voyage.To, float64(w.Tick))) / earthRadius / orbits[w.Voyage.To].radius; math.Abs(far-12) > 1e-6 {
			t.Fatalf("%v radii away", far)
		}
		// Always on the same side of the ship, under the horizon: 40 degrees below, behind on the left of the bow.
		if under := math.Asin(-seen.At.Y) / degree; math.Abs(under-40) > 0.01 {
			t.Fatalf("%v degrees under the horizon", under)
		}
		side := math.Remainder(math.Atan2(seen.At.Z, seen.At.X)-sky.Bow, 2*math.Pi) / degree
		if math.Abs(side+163) > 0.01 || sky.Bow != sky.Bound {
			t.Fatalf("at %v degrees from the bow", side)
		}
	})
}

func TestAVoyageIsGentleAndClearOfEverything(t *testing.T) {
	bends, count := 0, 0
	everyVoyage(func(w domain.World) {
		count++
		v := w.Voyage
		closest := math.Inf(1)
		var from, to, was place
		for tick := v.Left; tick <= v.Arrives; tick += 4 {
			if tick > v.Left+40 && tick < v.Arrives-48 {
				tick += 12
			}
			w.Tick = tick
			at := arkAt(w)
			closest = min(closest, at.length()/starRadius)
			for p, o := range orbits {
				if far := apart(at, planetAt(p, float64(tick))) / earthRadius / o.radius; far < 3 {
					t.Fatalf("%+v: %v radii from %s", v, far, p)
				}
			}
			// Seen from the planet it leaves, then from the one it reaches, it hardly moves at first and at last.
			fromNow, toNow := at.plus(planetAt(v.From, float64(tick)), -1), at.plus(planetAt(v.To, float64(tick)), -1)
			if tick > v.Left && tick <= v.Left+40 && apart(fromNow, from) > earthRadius {
				t.Fatalf("it leaves %+v with a jolt at %d", v, tick-v.Left)
			}
			if tick > v.Arrives-40 && apart(toNow, to) > earthRadius {
				t.Fatalf("it arrives %+v with a jolt", v)
			}
			// Nothing jumps: a little more than the fastest of the longest way, in 16 minutes.
			if tick > v.Left && apart(at, was) > 0.007*astronomicalUnit {
				t.Fatalf("%+v: a jump at %d", v, tick-v.Left)
			}
			from, to, was = fromNow, toNow, at
		}
		if closest < 3 {
			t.Fatalf("%+v: %v radii from the star", v, closest)
		}
		if closest < clearance+0.05 {
			bends++
		}
		// Beside the two planets, it is where it stays.
		w.Tick = v.Arrives - 1
		before := arkAt(w)
		w.Tick = v.Arrives
		if apart(before, arkAt(w)) > 10_000 {
			t.Fatalf("%+v: a jump at the arrival", v)
		}
	})
	if bends == 0 || bends > count/8 {
		t.Errorf("%d voyages out of %d go around the star", bends, count)
	}
}

func TestWithNothingInTheWayTheLineIsStraight(t *testing.T) {
	straight := 0
	everyVoyage(func(w domain.World) {
		for _, since := range []int64{300, 1440, 2500} {
			w.Tick = w.Voyage.Left + since
			tick := float64(w.Tick)
			from, to := mooring(w.Voyage.From, heading(w.Before), tick), mooring(w.Voyage.To, heading(w.Voyage), tick)
			at := arkAt(w)
			if apart(from, at)+apart(at, to)-apart(from, to) < 1 { // a kilometre
				straight++
			}
		}
	})
	if straight < 300*3*85/100 {
		t.Errorf("%d straight out of %d", straight, 300*3)
	}
}

func TestTheBowTurnsTowardsThePlanetToReach(t *testing.T) {
	everyVoyage(func(w domain.World) {
		first, bound := bowAt(w)
		if first != heading(w.Before) || bound != heading(w.Voyage) {
			t.Fatal("it starts from the bow of the voyage before")
		}
		turned := 0.0
		for range 30 {
			was, _ := bowAt(w)
			w.Tick++
			now, _ := bowAt(w)
			turned += math.Abs(math.Remainder(now-was, 2*math.Pi)) // a whole turn is nothing
		}
		if now, _ := bowAt(w); now != bound || turned > math.Pi+1e-9 {
			t.Fatalf("after 30 minutes: %v, not %v, turned by %v", now, bound, turned)
		}
		// The planet comes ahead on the way. Seen from far enough, it is right before the bow.
		w.Tick = w.Voyage.Arrives - 700
		sky := seeSky(w)
		ahead := Direction{X: math.Cos(sky.Bow), Z: math.Sin(sky.Bow)}
		if off := math.Acos(dot(planet(sky, w.Voyage.To).Body.At, ahead)) / degree; off > 30 {
			t.Fatalf("%+v: %v degrees from the bow", w.Voyage, off)
		}
	})
}

func TestAPlanetGrowsAndShrinksAndItsLitSideFacesTheStar(t *testing.T) {
	w := between(domain.PlanetC, domain.PlanetB, domain.PlanetE, 7200)
	left, reached := math.Inf(1), 0.0
	for tick := w.Voyage.Left; tick <= w.Voyage.Arrives; tick += 60 {
		w.Tick = tick
		sky := seeSky(w)
		if now := planet(sky, domain.PlanetB).Body.Radius; tick < w.Voyage.Left+1000 && now > left {
			t.Errorf("tick %d: the planet left grows", tick)
		} else {
			left = now
		}
		if now := planet(sky, domain.PlanetE).Body.Radius; now < reached*0.98 && now > 0.01 && tick < w.Voyage.Arrives-600 {
			t.Errorf("tick %d: the planet to reach shrinks", tick)
		} else {
			reached = now
		}
		for _, p := range sky.Planets {
			at := planetAt(p.Planet, float64(tick))
			if math.Abs(dot(p.Light, at.direction())+1) > 1e-5 {
				t.Errorf("%s is lit from elsewhere", p.Planet)
			}
		}
		if len(sky.Planets) != 6 || sky.Star.Radius <= 0 || math.Abs(dot(sky.Star.At, sky.Star.At)-1) > 1e-5 {
			t.Errorf("tick %d: %+v", tick, sky.Star)
		}
	}
}

func TestThePagesKnowWhereTheArkIs(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if v := welcome.Seen.Voyage; v.Planet != domain.PlanetB || v.Left != nil || len(welcome.Sky.Planets) != 6 {
		t.Errorf("welcome: %+v", v)
	}
	l.world.Tick = domain.Mooring - 1
	l.Advance(after(1))
	got := <-news
	if v := got.Seen.Voyage; v.Left == nil || *v.Left != domain.Crossing || v.Planet == domain.PlanetB || len(got.Sky.Planets) != 6 {
		t.Errorf("news: %+v", v)
	}
	told := false
	for _, e := range got.Events {
		if (e.Planet != nil) != (e.Kind == domain.ArkLeft) {
			t.Errorf("%+v", e)
		}
		told = told || e.Planet != nil && *e.Planet == domain.PlanetB
	}
	if !told {
		t.Error("leaving tells which planet")
	}
}

func TestThePagesKnowTheCourse(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if p := welcome.Planets; len(p) != 6 || p[0] != (KnownPlanet{domain.PlanetB, 1, 2.2}) || p[5].Rank != 6 {
		t.Errorf("%+v", p)
	}
	if c := welcome.Seen.Course; c.Next != nil || c.Leaving != domain.NoCourse || c.Departs != domain.Mooring || slices.Contains(c.Open, domain.PlanetB) {
		t.Errorf("%+v", c)
	}
	if err := l.Decide(domain.Order{Kind: domain.LiftVigil}); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("a player does not lift the Vigil: %v", err)
	}
	if err := l.Intervene(domain.Order{Kind: domain.LeaveNow}); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("an admin sets the course from the game: %v", err)
	}
	if err := l.Decide(domain.Order{Kind: domain.ChooseCourse, Planet: domain.PlanetD}); err != nil {
		t.Fatal(err)
	}
	l.Advance(after(1))
	if c := (<-news).Seen.Course; c.Next == nil || *c.Next != domain.PlanetD || c.Leaving != domain.TooSoon || c.Wait != domain.Shortest-1 {
		t.Errorf("%+v", c)
	}
	l.world.Tick = domain.Shortest - 1
	l.Advance(after(2))
	if c := (<-news).Seen.Course; c.Leaving != domain.Ready || c.Wait != 0 {
		t.Errorf("%+v", c)
	}
	copied := l.Copy()
	if copied.Next != domain.PlanetD {
		t.Error("the sandbox keeps the choice")
	}
	l.world.Tick = domain.Mooring - 1
	l.Advance(after(3))
	if c := (<-news).Seen.Course; c.Next != nil || c.Leaving != domain.StillUnderWay || c.Departs != domain.Crossing+domain.Mooring || slices.Contains(c.Open, domain.PlanetD) {
		t.Errorf("%+v", c)
	}
}

func BenchmarkSky(b *testing.B) {
	w := between(domain.PlanetC, domain.PlanetB, domain.PlanetE, 7200)
	w.Tick += 1000
	for b.Loop() {
		seeSky(w)
	}
}

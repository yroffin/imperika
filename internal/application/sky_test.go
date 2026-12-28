package application

import (
	"errors"
	"math"
	"math/rand/v2"
	"reflect"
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

// Without a memory, for a world seen once.
func arkAt(w domain.World) place    { return new(chart).arkAt(w) }
func seeSky(w domain.World) SeenSky { return new(chart).see(w) }
func firstWay(w domain.World) way   { return new(chart).follow(w)[0] }
func bowOf(v domain.Voyage) float64 { return heading(v.From, v.To, v.Arrives) }

// between is a world on its way, that came to its first planet from another one.
func between(before, from, to domain.Planet, left int64) domain.World {
	return domain.World{Tick: left, Speed: domain.Cruise,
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
			from, to := mooring(w.Voyage.From, bowOf(w.Before), tick), mooring(w.Voyage.To, bowOf(w.Voyage), tick)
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
		if first != bowOf(w.Before) || bound != bowOf(w.Voyage) {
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

// restless is a voyage with changes of speed drawn by chance, as many as there may be. It calls each at every tick.
func restless(w domain.World, chance *rand.Rand, often float64, each func(domain.World)) domain.World {
	w.Speed = domain.Speeds[chance.IntN(len(domain.Speeds))]
	w.Voyage.Arrives = w.Voyage.Left + w.Speed.Lasts()
	for w.UnderWay() {
		in := domain.Input{}
		if chance.Float64() < often {
			in.Orders = []domain.Order{{Kind: domain.SetSpeed, Speed: domain.Speeds[chance.IntN(len(domain.Speeds))]}}
		}
		next, _ := domain.Step(w, in)
		if each(next); !next.UnderWay() {
			return w
		}
		w = next
	}
	return w
}

func TestNothingJumpsWhenTheSpeedChanges(t *testing.T) {
	chance := rand.New(rand.NewPCG(1, 2))
	voyages, changes, near, turned := 0, 0, 0, 0
	everyVoyage(func(w domain.World) {
		// Those that pass near the star are the ones to fear: all of them, and some of the others.
		if voyages++; firstWay(w).closest == (place{}) && voyages%12 != 0 {
			return
		}
		near++
		var known chart
		was, bow := known.arkAt(w), bowOf(w.Before)
		skipped, jumped := 0, false
		restless(w, chance, 0.05, func(w domain.World) {
			n := len(w.Changes)
			after := n > 0 && w.Tick <= w.Changes[n-1].At+turning+1
			if since := w.Tick - w.Voyage.Left; !after && since > turning+1 && w.Voyage.Arrives-w.Tick > 40 && was.length() > 40*starRadius {
				// Nothing special there: one tick in 8 is enough, and none is missed before a change.
				if skipped++; skipped%8 != 0 {
					jumped = true
					return
				}
			}
			at, tick := known.arkAt(w), float64(w.Tick)
			if jumped { // the step is the one of the last tick
				before := w
				before.Tick--
				if n > 0 && w.Tick == w.Changes[n-1].At {
					last := w.Changes[n-1]
					before.Voyage.Arrives, before.Speed, before.Changes = last.Arrives, last.Speed, w.Changes[:n-1]
				}
				was, jumped = known.arkAt(before), false
				bow, _ = bowAt(before)
			}
			// The longest step of a voyage at cruise is 95 000 km: 8 times as much when ultra.
			if step := apart(at, was); step > 8*97_500 {
				t.Fatalf("%+v %+v: %.0f km at tick %d", w.Voyage, w.Changes, step, w.Tick)
			}
			if far := at.length() / starRadius; far < 3 {
				t.Fatalf("%+v %+v: %v radii from the star", w.Voyage, w.Changes, far)
			}
			for p, o := range orbits {
				if far := apart(at, planetAt(p, tick)) / earthRadius / o.radius; far < 3 {
					t.Fatalf("%+v: %v radii from %s", w.Voyage, far, p)
				}
			}
			now, bound := bowAt(w)
			if turn := math.Abs(math.Remainder(now-bow, 2*math.Pi)); turn > 12*degree { // 180 degrees in 30 ticks, faster in the middle
				t.Fatalf("%+v %+v: the bow turns by %v degrees at once", w.Voyage, w.Changes, turn/degree)
			}
			if n > 0 && w.Tick == w.Changes[n-1].At {
				changes++
				if now != bound {
					turned++
				}
			} else if n > 0 && w.Tick == w.Changes[n-1].At+turning && now != bound {
				t.Fatal("the bow must be there after 30 minutes")
			}
			was, bow = at, now
		})
	})
	if near < 30 || changes < 200 || turned < changes*9/10 {
		t.Errorf("%d voyages, %d changes, %d turns: too few to know", near, changes, turned)
	}
}

// The worst moment: right beside the star, from any speed to any other.
func TestAChangeOfSpeedBesideTheStarIsSafe(t *testing.T) {
	chance := rand.New(rand.NewPCG(9, 9))
	changes := 0
	for range 6000 {
		i, j, k := chance.IntN(6), 1+chance.IntN(5), 1+chance.IntN(5)
		w := between(domain.Planets[(i+k)%6], domain.Planets[i], domain.Planets[(i+j)%6], int64(7200+chance.IntN(500_000)))
		w.Speed = domain.Speeds[chance.IntN(len(domain.Speeds))]
		w.Voyage.Arrives = w.Voyage.Left + w.Speed.Lasts()
		first := firstWay(w)
		if first.closest == (place{}) {
			continue
		}
		passes, near := w.Voyage.Left, math.Inf(1)
		for tick := w.Voyage.Left; tick < w.Voyage.Arrives; tick += 2 {
			if far := first.at(float64(tick)).length(); far < near {
				passes, near = tick, far
			}
		}
		for _, speed := range domain.Speeds {
			w.Tick = passes + 10 - int64(chance.IntN(60))
			changed, _ := domain.Step(w, domain.Input{Orders: []domain.Order{{Kind: domain.SetSpeed, Speed: speed}}})
			if len(changed.Changes) == 0 {
				continue
			}
			changes++
			var known chart
			for was := known.arkAt(w); changed.Tick < w.Tick+60 && changed.UnderWay(); changed.Tick++ {
				at := known.arkAt(changed)
				if at.length() < 3*starRadius || apart(at, was) > 8*97_500 {
					t.Fatalf("%s to %s, %+v: %v radii from the star, %.0f km at once", w.Speed, speed, changed.Voyage, at.length()/starRadius, apart(at, was))
				}
				was = at
			}
		}
	}
	if changes < 300 {
		t.Errorf("%d changes: too few to know", changes)
	}
}

// What the server remembers changes nothing to what it shows, also when it starts again in the middle.
func TestTheSkyIsTheSameWithoutMemory(t *testing.T) {
	chance := rand.New(rand.NewPCG(5, 6))
	var known chart
	seen, most := 0, 0
	everyVoyage(func(w domain.World) {
		if firstWay(w).closest == (place{}) {
			return
		}
		restless(w, chance, 0.05, func(w domain.World) {
			got := known.arkAt(w)
			if most = max(most, len(w.Changes)); w.Tick%50 != 0 {
				return
			}
			if seen++; got != arkAt(w) {
				t.Fatalf("%+v, %+v at %d", w.Voyage, w.Changes, w.Tick)
			}
		})
	})
	if seen < 300 || most < 10 {
		t.Errorf("%d moments, %d changes: too few to know", seen, most)
	}
}

func TestThePagesKnowTheSpeeds(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if want := []KnownSpeed{{domain.Slow, 4 * domain.TicksPerDay}, {domain.Cruise, 2 * domain.TicksPerDay}, {domain.Fast, domain.TicksPerDay}, {domain.Ultra, domain.TicksPerDay / 4}}; !reflect.DeepEqual(welcome.Speeds, want) {
		t.Errorf("%+v", welcome.Speeds)
	}
	if err := l.Decide(domain.Order{Kind: domain.SetSpeed, Speed: domain.Fast, By: "p@example.com"}); err != nil {
		t.Fatal(err)
	}
	l.Advance(after(1))
	got := <-news
	want := []SeenSpeed{{domain.Slow, domain.Free, 0}, {domain.Cruise, domain.Free, 0}, {domain.Fast, domain.SameSpeed, 0}, {domain.Ultra, domain.Free, 0}}
	if c := got.Seen.Course; c.Speed != domain.Fast || !reflect.DeepEqual(c.Speeds, want) {
		t.Errorf("%+v", c)
	}
	if e := got.Events[len(got.Events)-1]; !slices.ContainsFunc(got.Events, func(e Told) bool { return e.Kind == domain.SpeedSet && *e.Speed == domain.Fast }) {
		t.Errorf("%+v", e)
	}
	l.world.Tick = domain.Mooring - 1
	l.Advance(after(2))
	if c := (<-news).Seen.Course; c.Speeds[0] != (SeenSpeed{domain.Slow, domain.BowTurns, domain.Turning}) {
		t.Errorf("%+v", c.Speeds)
	}
}

func BenchmarkSkyAfterEveryChange(b *testing.B) {
	// The costliest: near the star, right after a change, with as many as there may be.
	chance := rand.New(rand.NewPCG(3, 4))
	var worst domain.World
	most := 0
	everyVoyage(func(w domain.World) {
		if firstWay(w).closest == (place{}) {
			return
		}
		var known chart
		restless(w, chance, 1, func(w domain.World) {
			if n := len(w.Changes); n > 0 && w.Tick == w.Changes[n-1].At+1 && known.arkAt(w).length() < 2*bent*starRadius && n > most {
				worst, most = w, n
			}
		})
	})
	b.ReportMetric(float64(most), "changes")
	// The tick of a change: all the ways are known but the last.
	var known chart
	known.see(worst)
	for b.Loop() {
		known.ways = known.ways[:most]
		known.see(worst)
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
	if err := l.Decide(domain.Order{Kind: domain.ChooseCourse, Planet: domain.PlanetD, Stop: -domain.Crossing}); err != nil {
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

package application

import (
	"errors"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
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
func arkAt(w domain.World) place                    { return new(chart).arkAt(w) }
func seeSky(w domain.World) SeenSky                 { return *new(chart).see(w) }
func firstWay(w domain.World) way                   { return new(chart).follow(w)[0] }
func bowOf(w domain.World, v domain.Voyage) float64 { return of(w).heading(v.From, v.To, v.Arrives) }

func of(w domain.World) *system { return systems[w.System] }

func eachSystem(t *testing.T, test func(*testing.T, domain.System)) {
	t.Helper()
	for _, name := range domain.Systems {
		t.Run(string(name), func(t *testing.T) { t.Parallel(); test(t, name) })
	}
}

// longestStep is how far the ark goes in a tick at most, in kilometres: when ultra, 8 times as fast as at cruise, and near the
// star after a change of speed. The planets of the second system are farther from each other.
func longestStep(name domain.System) float64 {
	if name == domain.HD136352 {
		return 8 * 100_000
	}
	return 8 * 97_500
}

// between is a world on its way, that came to its first planet from another one.
func between(name domain.System, before, from, to domain.Planet, left int64) domain.World {
	return domain.World{Lore: sample.Lore, System: name, Tick: left, Speed: domain.Cruise,
		Before: domain.Voyage{From: before, To: from, Left: left - domain.Mooring - domain.Crossing, Arrives: left - domain.Mooring},
		Voyage: domain.Voyage{From: from, To: to, Left: left, Arrives: left + domain.Crossing}}
}

// everyVoyage gives 300 voyages of a system, spread over years: each pair of planets, at many dates.
func everyVoyage(name domain.System, each func(domain.World)) {
	planets := name.Planets()
	count := len(planets)
	for i, from := range planets {
		for j, to := range planets {
			if i == j {
				continue
			}
			for n := range int64(300 / (count * (count - 1))) {
				each(between(name, planets[(i+1+int(n)%(count-1))%count], from, to, 7200+n*13_577+int64(i*count+j)*911))
			}
		}
	}
}

func TestThePlanetsAreWhereTheyReallyAre(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		// Each passes between its star and the Sun at the dates of the archive, and again after each turn.
		for p, o := range systems[name].orbits {
			for _, turns := range []float64{0, 1, 40} {
				at := systems[name].planetAt(p, (o.passage+turns*o.period-dayOne)*domain.TicksPerDay)
				if math.Abs(at.x/(o.far*astronomicalUnit)-1) > 1e-9 || at.y != 0 || math.Abs(at.z) > 1 {
					t.Errorf("%s after %v turns: %+v", p, turns, at)
				}
			}
		}
		// Planet b of the first system passes on day 1, at 03:47.
		if minutes := (systems[domain.HD110067].orbits[domain.PlanetB].passage - dayOne) * domain.TicksPerDay; math.Round(minutes) != 227 {
			t.Errorf("planet b passes at tick %v", minutes)
		}
		first := systems[name].orbits[domain.PlanetB]
		// Kepler: the same star holds them all, so the cube of the distance follows the square of the period.
		for p, o := range systems[name].orbits {
			if ratio := math.Pow(o.far, 3) / math.Pow(o.period, 2) / (math.Pow(first.far, 3) / math.Pow(first.period, 2)); math.Abs(ratio-1) > 0.02 {
				t.Errorf("%s does not fit: %v", p, ratio)
			}
		}
	})
}

func TestBesideAPlanet(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		everyVoyage(name, func(w domain.World) {
			w.Tick = w.Voyage.Arrives + 1234
			sky := seeSky(w)
			seen := planet(sky, w.Voyage.To).Body
			if wide := 2 * seen.Radius / degree; wide < 9 || wide > 10 {
				t.Fatalf("a disc of %v degrees", wide)
			}
			if far := apart(arkAt(w), systems[name].planetAt(w.Voyage.To, float64(w.Tick))) / earthRadius / of(w).orbits[w.Voyage.To].radius; math.Abs(far-12) > 1e-6 {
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
	})
}

func TestAVoyageIsGentleAndClearOfEverything(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		bends, count := 0, 0
		everyVoyage(name, func(w domain.World) {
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
				closest = min(closest, at.length()/of(w).star)
				for p, o := range systems[name].orbits {
					if far := apart(at, systems[name].planetAt(p, float64(tick))) / earthRadius / o.radius; far < 3 {
						t.Fatalf("%+v: %v radii from %s", v, far, p)
					}
				}
				// Seen from the planet it leaves, then from the one it reaches, it hardly moves at first and at last.
				fromNow, toNow := at.plus(systems[name].planetAt(v.From, float64(tick)), -1), at.plus(systems[name].planetAt(v.To, float64(tick)), -1)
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
	})
}

func TestWithNothingInTheWayTheLineIsStraight(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		straight := 0
		everyVoyage(name, func(w domain.World) {
			for _, since := range []int64{300, 1440, 2500} {
				w.Tick = w.Voyage.Left + since
				tick := float64(w.Tick)
				from, to := systems[name].mooring(w.Voyage.From, bowOf(w, w.Before), tick), systems[name].mooring(w.Voyage.To, bowOf(w, w.Voyage), tick)
				at := arkAt(w)
				if apart(from, at)+apart(at, to)-apart(from, to) < 1 { // a kilometre
					straight++
				}
			}
		})
		if straight < 300*3*85/100 {
			t.Errorf("%d straight out of %d", straight, 300*3)
		}
	})
}

func TestTheBowTurnsTowardsThePlanetToReach(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		everyVoyage(name, func(w domain.World) {
			first, bound := bowAt(w)
			if first != bowOf(w, w.Before) || bound != bowOf(w, w.Voyage) {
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
	})
}

func TestAPlanetGrowsAndShrinksAndItsLitSideFacesTheStar(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		to, day := domain.PlanetE, int64(5)
		if name == domain.HD136352 {
			to, day = domain.PlanetD, 25 // the ark does not pass by planet b when it leaves
		}
		w := between(name, domain.PlanetC, domain.PlanetB, to, day*domain.TicksPerDay)
		left, reached := math.Inf(1), 0.0
		for tick := w.Voyage.Left; tick <= w.Voyage.Arrives; tick += 60 {
			w.Tick = tick
			sky := seeSky(w)
			if now := planet(sky, domain.PlanetB).Body.Radius; tick < w.Voyage.Left+1000 && now > left {
				t.Errorf("tick %d: the planet left grows", tick)
			} else {
				left = now
			}
			if now := planet(sky, to).Body.Radius; now < reached*0.98 && now > 0.01 && tick < w.Voyage.Arrives-600 {
				t.Errorf("tick %d: the planet to reach shrinks", tick)
			} else {
				reached = now
			}
			for _, p := range sky.Planets {
				at := systems[name].planetAt(p.Planet, float64(tick))
				if math.Abs(dot(p.Light, at.direction())+1) > 1e-5 {
					t.Errorf("%s is lit from elsewhere", p.Planet)
				}
			}
			if sky.System != name || len(sky.Planets) != len(name.Planets()) || sky.Star.Radius <= 0 || math.Abs(dot(sky.Star.At, sky.Star.At)-1) > 1e-5 {
				t.Errorf("tick %d: %+v", tick, sky.Star)
			}
		}
	})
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
	eachSystem(t, func(t *testing.T, name domain.System) {
		chance := rand.New(rand.NewPCG(1, 2))
		voyages, changes, near, turned := 0, 0, 0, 0
		everyVoyage(name, func(w domain.World) {
			// Those that pass near the star are the ones to fear: all of them, and some of the others.
			if voyages++; firstWay(w).closest == (place{}) && voyages%12 != 0 {
				return
			}
			near++
			var known chart
			was, bow := known.arkAt(w), bowOf(w, w.Before)
			skipped, jumped := 0, false
			restless(w, chance, 0.05, func(w domain.World) {
				n := len(w.Changes)
				after := n > 0 && w.Tick <= w.Changes[n-1].At+turning+1
				if since := w.Tick - w.Voyage.Left; !after && since > turning+1 && w.Voyage.Arrives-w.Tick > 40 && was.length() > 40*of(w).star {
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
				if step := apart(at, was); step > longestStep(name) {
					t.Fatalf("%+v %+v: %.0f km at tick %d", w.Voyage, w.Changes, step, w.Tick)
				}
				if far := at.length() / of(w).star; far < 3 {
					t.Fatalf("%+v %+v: %v radii from the star", w.Voyage, w.Changes, far)
				}
				for p, o := range systems[name].orbits {
					if far := apart(at, systems[name].planetAt(p, tick)) / earthRadius / o.radius; far < 3 {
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
	})
}

// The worst moment: right beside the star, from any speed to any other.
func TestAChangeOfSpeedBesideTheStarIsSafe(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		chance := rand.New(rand.NewPCG(9, 9))
		changes := 0
		planets := name.Planets()
		count := len(planets)
		for range 6000 {
			i, j, k := chance.IntN(count), 1+chance.IntN(count-1), 1+chance.IntN(count-1)
			w := between(name, planets[(i+k)%count], planets[i], planets[(i+j)%count], int64(7200+chance.IntN(500_000)))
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
					if at.length() < 3*of(w).star || apart(at, was) > longestStep(name) {
						t.Fatalf("%s to %s, %+v: %v radii from the star, %.0f km at once", w.Speed, speed, changed.Voyage, at.length()/of(w).star, apart(at, was))
					}
					was = at
				}
			}
		}
		if changes < 300 {
			t.Errorf("%d changes: too few to know", changes)
		}
	})
}

// What the server remembers changes nothing to what it shows, also when it starts again in the middle.
func TestTheSkyIsTheSameWithoutMemory(t *testing.T) {
	eachSystem(t, func(t *testing.T, name domain.System) {
		chance := rand.New(rand.NewPCG(5, 6))
		var known chart
		seen, most := 0, 0
		everyVoyage(name, func(w domain.World) {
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
	})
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
	const name = domain.HD110067
	// The costliest: near the star, right after a change, with as many as there may be.
	chance := rand.New(rand.NewPCG(3, 4))
	var worst domain.World
	most := 0
	everyVoyage(name, func(w domain.World) {
		if firstWay(w).closest == (place{}) {
			return
		}
		var known chart
		restless(w, chance, 1, func(w domain.World) {
			if n := len(w.Changes); n > 0 && w.Tick == w.Changes[n-1].At+1 && known.arkAt(w).length() < 2*bent*of(w).star && n > most {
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
	if p := welcome.Systems[0].Planets; len(p) != 6 || !reflect.DeepEqual(p[0], KnownPlanet{domain.PlanetB, 1, 2.2, []string{"iron_ore", "copper_ore"}, false}) || len(p[5].Holds) != 2 || p[5].Rank != 6 {
		t.Errorf("%+v", p)
	}
	if c := welcome.Seen.Course; c.Next != nil || c.Leaving != domain.NoCourse || *c.Departs != domain.Mooring || slices.Contains(c.Open, domain.PlanetB) {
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
	if c := (<-news).Seen.Course; c.Next != nil || c.Leaving != domain.StillUnderWay || *c.Departs != domain.Crossing+domain.Mooring || slices.Contains(c.Open, domain.PlanetD) {
		t.Errorf("%+v", c)
	}
}

func BenchmarkSky(b *testing.B) {
	w := between(domain.HD110067, domain.PlanetC, domain.PlanetB, domain.PlanetE, 7200)
	w.Tick += 1000
	for b.Loop() {
		seeSky(w)
	}
}

func TestThePagesKnowTheSystems(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, _, stop := l.Follow()
	defer stop()
	want := []KnownSystem{
		{domain.HD110067, 104.9, false, welcome.Systems[0].Planets},
		{domain.HD136352, 47.9, true, []KnownPlanet{{domain.PlanetB, 1, 1.643, []string{"iron_ore", "copper_ore"}, false}, {domain.PlanetC, 2, 2.857, []string{"coal", "lithium"}, true},
			{domain.PlanetD, 3, 2.507, []string{"coal", "ice"}, true}}},
	}
	if !reflect.DeepEqual(welcome.Systems, want) || *welcome.Seen.System != domain.HD110067 || welcome.Sky.System != domain.HD110067 {
		t.Errorf("%+v", welcome.Systems)
	}
	if first, second := systems[domain.HD110067].sun(), systems[domain.HD136352].sun(); math.Abs(first-7.4) > 0.05 || math.Abs(second-5.7) > 0.05 {
		t.Errorf("the Sun has magnitudes %v and %v", first, second)
	}
	w := domain.World{Lore: sample.Lore, Tick: 7300, System: domain.HD136352, Voyage: domain.Voyage{From: domain.PlanetC, To: domain.PlanetB, Arrives: 1}}
	if seen := see(w); *seen.System != domain.HD136352 || len(seen.Course.Open) != 2 {
		t.Errorf("%+v", seen)
	}
	told := tell(sample.Lore, []domain.Event{{Kind: domain.ArkLeft, Planet: domain.PlanetB, System: domain.HD136352}, {Kind: domain.DayBegan}})
	if *told[0].System != domain.HD136352 || told[1].System != nil {
		t.Errorf("%+v", told)
	}
	// The memory of the ways is the one of a system.
	var known chart
	for _, name := range domain.Systems {
		w := between(name, domain.PlanetC, domain.PlanetB, domain.PlanetD, 7200)
		w.Tick += 700
		if known.arkAt(w) != arkAt(w) {
			t.Errorf("%s: the ways of the other system", name)
		}
	}
}

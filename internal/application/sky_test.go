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

// angle is the one between two directions, in degrees: precise for the smallest ones, as an arc cosine is not.
func angle(a, b Direction) float64 {
	return 2 * math.Asin(min(1, math.Sqrt((a.X-b.X)*(a.X-b.X)+(a.Y-b.Y)*(a.Y-b.Y)+(a.Z-b.Z)*(a.Z-b.Z))/2)) / degree
}

func apart(a, b place) float64 { return a.plus(b, -1).length() }

// planet gives one of the planets seen.
func planet(sky SeenSky, p domain.Planet) SeenPlanet { return sky.Planets[p-1] }

// Without a memory, for a world seen once.
func arkAt(w domain.World) place    { return fresh(w).arkAt(w) }
func seeSky(w domain.World) SeenSky { return *fresh(w).see(w) }
func firstWay(w domain.World) way   { return fresh(w).follow(w)[0] }
func restsOf(w domain.World) float64 {
	return of(w).circling(w.Before, float64(w.Voyage.Left), float64(w.Voyage.Left+turning))
}
func bowOf(w domain.World, v domain.Voyage) float64 { return of(w).heading(v.From, v.To, v.Arrives) }

func atlasOf(lore *domain.Lore) *Atlas {
	if lore == gameLore {
		return gameAtlas
	}
	return atlas
}

func fresh(w domain.World) *chart         { return &chart{atlas: atlasOf(w.Lore)} }
func of(w domain.World) *system           { return atlasOf(w.Lore).systems[w.System] }
func bowAt(w domain.World) (_, _ float64) { return of(w).bowAt(w) }

// flank is where the left side of the ark points, level with its deck.
func flank(sky SeenSky) Direction { return Direction{X: math.Sin(sky.Bow), Z: -math.Cos(sky.Bow)} }

// there is a system of a file.
type there struct {
	*system
	lore *domain.Lore
	rank domain.System
}

func (s there) planets() []domain.Planet { return s.lore.Planets(s.rank) }

// eachSystem goes through those of the file of the game: one that is added there is tried as the others.
func eachSystem(t *testing.T, test func(*testing.T, there)) { t.Helper(); each(t, gameLore, test) }

// eachSample goes through those of the tests, for what is only true of them.
func eachSample(t *testing.T, test func(*testing.T, there)) { t.Helper(); each(t, sample.Lore, test) }

func each(t *testing.T, lore *domain.Lore, test func(*testing.T, there)) {
	t.Helper()
	for i, s := range atlasOf(lore).systems[1:] {
		rank := domain.System(i + 1)
		t.Run(lore.Systems[rank].ID, func(t *testing.T) { t.Parallel(); test(t, there{s, lore, rank}) })
	}
}

// longestStep is how far the ark goes in a tick at most, in kilometres: when ultra, 8 times as fast as at cruise, and near the
// star after a change of speed. The planets of the second system are farther from each other.
func longestStep(s there) float64 {
	if s.star < sunRadius {
		return 8 * 97_500 * s.wider()
	}
	return 8 * 100_000 * max(s.wider(), s.star/(1.054*sunRadius))
}

// tried is true for the systems that the tests know: only there may they tell how many voyages pass near the star.
func (s there) tried() bool { return sample.Lore.System(s.lore.Systems[s.rank].ID) > 0 }

// wider is how much longer the longest voyage of a system is than those of the two first ones, never under 1: it lasts as long, so the ark
// goes that much faster.
func (s there) wider() float64 {
	last := len(s.orbits) - 1
	return max(1, (s.orbits[last].far+s.orbits[last-1].far)/0.596)
}

// between is a world on its way, that came to its first planet from another one.
func between(s there, before, from, to domain.Planet, left int64) domain.World {
	return domain.World{Lore: s.lore, System: s.rank, Tick: left, Speed: domain.Cruise,
		Before: domain.Voyage{From: before, To: from, Left: left - domain.Mooring - domain.Crossing, Arrives: left - domain.Mooring},
		Voyage: domain.Voyage{From: from, To: to, Left: left, Arrives: left + domain.Crossing}}
}

// stays are ticks beside the planet that is left: as soon as possible, before the ark has its pace around it, at any moment of a turn, and until it
// leaves by itself.
var stays = []int64{30, 45, 61, 400, 2000, domain.Mooring}

// after is the same voyage, with another stay before it.
func (s there) after(w domain.World, stay int64) domain.World {
	w.Before.Arrives = w.Voyage.Left - stay
	w.Before.Left = w.Before.Arrives - domain.Crossing
	return w
}

// everyVoyage gives 300 voyages of a system, spread over years: each pair of planets, at many dates, after each of the stays.
func everyVoyage(s there, each func(domain.World)) {
	planets := s.planets()
	count := len(planets)
	for i, from := range planets {
		for j, to := range planets {
			if i == j {
				continue
			}
			for n := range int64(300 / (count * (count - 1))) {
				w := between(s, planets[(i+1+int(n)%(count-1))%count], from, to, 7200+n*13_577+int64(i*count+j)*911)
				each(s.after(w, stays[int(n)%len(stays)]))
			}
		}
	}
}

func TestThePlanetsAreWhereTheyReallyAre(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		// Each passes between its star and the Sun at the dates of the archive, and again after each turn.
		for i, o := range s.orbits[1:] {
			p := domain.Planet(i + 1)
			for _, turns := range []float64{0, 1, 40} {
				at := s.planetAt(p, (o.passage+turns*o.period-dayOne)*domain.TicksPerDay)
				if math.Abs(at.x/(o.far*astronomicalUnit)-1) > 1e-9 || at.y != 0 || math.Abs(at.z) > 1 {
					t.Errorf("%d after %v turns: %+v", p, turns, at)
				}
			}
		}
		first := s.orbits[1]
		// Kepler: the same star holds them all, so the cube of the distance follows the square of the period.
		for i, o := range s.orbits[1:] {
			p := domain.Planet(i + 1)
			if ratio := math.Pow(o.far, 3) / math.Pow(o.period, 2) / (math.Pow(first.far, 3) / math.Pow(first.period, 2)); math.Abs(ratio-1) > 0.02 {
				t.Errorf("%d does not fit: %v", p, ratio)
			}
		}
	})
}

func TestBesideAPlanet(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		everyVoyage(s, func(w domain.World) {
			w.Tick = w.Voyage.Arrives + 1234
			sky := seeSky(w)
			seen := planet(sky, w.Voyage.To).Body
			if wide := 2 * seen.Radius / degree; wide < 9 || wide > 10 {
				t.Fatalf("a disc of %v degrees", wide)
			}
			if far := apart(arkAt(w), s.planetAt(w.Voyage.To, float64(w.Tick))) / earthRadius / of(w).orbits[w.Voyage.To].radius; math.Abs(far-12) > 1e-6 {
				t.Fatalf("%v radii away", far)
			}
			// Right on the left of the ark, level with its deck: it goes around its centre.
			if off := angle(seen.At, flank(sky)); off > 0.001 || sky.Bow != sky.Bound {
				t.Fatalf("%v degrees from the left side: %+v", off, sky)
			}
			if at := arkAt(w); math.Abs(at.y) > 1 { // a kilometre
				t.Fatalf("%v km over the plane of the planets", at.y)
			}
		})
	})
}

func TestAVoyageIsGentleAndClearOfEverything(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		bends, count := 0, 0
		everyVoyage(s, func(w domain.World) {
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
				for i, o := range s.orbits[1:] {
					p := domain.Planet(i + 1)
					if far := apart(at, s.planetAt(p, float64(tick))) / earthRadius / o.radius; far < 3 {
						t.Fatalf("%+v: %v radii from %d", v, far, p)
					}
				}
				// Seen from the planet it leaves, then from the one it reaches, it hardly moves at first and at last.
				fromNow, toNow := at.plus(s.planetAt(v.From, float64(tick)), -1), at.plus(s.planetAt(v.To, float64(tick)), -1)
				// It goes around the first and up from its plane meanwhile, by half its radius in a tick at most.
				if tick > v.Left && tick <= v.Left+40 && apart(fromNow, from) > earthRadius*(s.wider()+4*0.5*s.orbits[v.From].radius) {
					t.Fatalf("it leaves %+v with a jolt at %d", v, tick-v.Left)
				}
				if tick > v.Arrives-40 && apart(toNow, to) > earthRadius*s.wider() {
					t.Fatalf("it arrives %+v with a jolt", v)
				}
				// Nothing jumps: a little more than the fastest of the longest way, in 16 minutes.
				if tick > v.Left && apart(at, was) > 0.007*astronomicalUnit*s.wider() {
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
		if s.tried() && (bends == 0 || bends > count/8) {
			t.Errorf("%d voyages out of %d go around the star", bends, count)
		}
	})
}

func TestWithNothingInTheWayTheLineIsStraight(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		straight, count := 0, 0
		everyVoyage(s, func(w domain.World) {
			count += 3
			for _, since := range []int64{300, 1440, 2500} {
				w.Tick = w.Voyage.Left + since
				tick := float64(w.Tick)
				from := s.planetAt(w.Voyage.From, tick).plus(s.moor(w.Voyage.From, restsOf(w), 0), 1)
				to := s.planetAt(w.Voyage.To, tick).plus(s.moor(w.Voyage.To, bowOf(w, w.Voyage), 0), 1)
				at := arkAt(w)
				if apart(from, at)+apart(at, to)-apart(from, to) < 1 { // a kilometre
					straight++
				}
			}
		})
		if s.tried() && straight < count*85/100 {
			t.Errorf("%d straight out of %d", straight, count)
		}
	})
}

func TestTheBowTurnsTowardsThePlanetToReach(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		everyVoyage(s, func(w domain.World) {
			first, bound := bowAt(w)
			still := w
			still.Voyage = w.Before // had it not left
			if beside, _ := bowAt(still); first != beside || bound != bowOf(w, w.Voyage) {
				t.Fatal("it starts from the bow it has around the planet")
			}
			// It goes on around the planet by a few degrees, less and less, and turns the short way from there.
			rests := first - restsOf(w)
			if rests < 0 || rests > 11.25*degree+1e-9 {
				t.Fatalf("it goes on by %v degrees", rests/degree)
			}
			turned := 0.0
			for range 30 {
				was, _ := bowAt(w)
				w.Tick++
				now, _ := bowAt(w)
				turned += math.Abs(math.Remainder(now-was, 2*math.Pi)) // a whole turn is nothing
			}
			if now, _ := bowAt(w); now != bound || turned > math.Abs(math.Remainder(bound-restsOf(w), 2*math.Pi))+rests+1e-9 {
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
	eachSample(t, func(t *testing.T, s there) {
		to, day := planetE, int64(5)
		if s.rank == second {
			to, day = planetD, 25 // the ark does not pass by planet b when it leaves
		}
		away, over := 0, 0
		for _, stay := range append(stays, 700, 1000, 1300, 1600) {
			w := s.after(between(s, planetC, planetB, to, day*domain.TicksPerDay), stay)
			// The planet left only shrinks, but for when the ark passes over it: the one to reach is on the other side. Then it grows
			// first, once, and never comes closer than 5 of its radii.
			first := firstWay(w)
			leaves, ahead := first.leaves, s.planetAt(to, float64(w.Voyage.Left)).plus(s.planetAt(planetB, float64(w.Voyage.Left)), -1)
			otherSide := leaves.x*ahead.x+leaves.z*ahead.z < 0
			if otherSide {
				over++
			} else {
				away++
			}
			left, reached, shrinks, grew := 0.0, 0.0, !otherSide, false
			for tick := w.Voyage.Left; tick <= w.Voyage.Arrives; tick += 60 {
				w.Tick = tick
				sky := seeSky(w)
				now := planet(sky, planetB).Body.Radius
				if now > math.Asin(1.0/5) {
					t.Errorf("stay %d, tick %d: too close to the planet left: %v", stay, tick, now)
				}
				if tick > w.Voyage.Left && tick < w.Voyage.Left+1000 {
					if now > left && shrinks {
						t.Errorf("stay %d, tick %d: the planet left grows", stay, tick)
					}
					grew, shrinks = grew || now > left, shrinks || now < left
				}
				left = now
				if now := planet(sky, to).Body.Radius; now < reached*0.98 && now > 0.01 && tick < w.Voyage.Arrives-600 {
					t.Errorf("tick %d: the planet to reach shrinks", tick)
				} else {
					reached = now
				}
				for i, p := range sky.Planets {
					at := s.planetAt(domain.Planet(i+1), float64(tick))
					if math.Abs(dot(p.Light, at.direction())+1) > 1e-5 {
						t.Errorf("%s is lit from elsewhere", p.Planet)
					}
				}
				if sky.System != s.lore.Systems[s.rank].ID || len(sky.Planets) != len(s.planets()) || sky.Star.Radius <= 0 || math.Abs(dot(sky.Star.At, sky.Star.At)-1) > 1e-5 {
					t.Errorf("tick %d: %+v", tick, sky.Star)
				}
			}
			if !shrinks || otherSide != grew {
				t.Errorf("stay %d: on the other side %v, grew %v", stay, otherSide, grew)
			}
		}
		if away == 0 || over == 0 {
			t.Errorf("%d away, %d over: both are to be seen", away, over)
		}
	})
}

func TestThePagesKnowWhereTheArkIs(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if v := welcome.Seen.Voyage; v.Planet != "b" || v.Left != nil || len(welcome.Sky.Planets) != 6 {
		t.Errorf("welcome: %+v", v)
	}
	l.world.Tick = domain.Mooring - 1
	l.Advance(after(1))
	got := <-news
	if v := got.Seen.Voyage; v.Left == nil || *v.Left != domain.Crossing || v.Planet == "b" || len(got.Sky.Planets) != 6 {
		t.Errorf("news: %+v", v)
	}
	told := false
	for _, e := range got.Events {
		if (e.Planet != nil) != (e.Kind == domain.ArkLeft) {
			t.Errorf("%+v", e)
		}
		told = told || e.Planet != nil && *e.Planet == "HD 110067 b"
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
	eachSystem(t, func(t *testing.T, s there) {
		chance := rand.New(rand.NewPCG(1, 2))
		voyages, changes, near, turned := 0, 0, 0, 0
		everyVoyage(s, func(w domain.World) {
			// Those that pass near the star are the ones to fear: all of them, and some of the others.
			if voyages++; firstWay(w).closest == (place{}) && voyages%12 != 0 {
				return
			}
			near++
			known := chart{atlas: atlasOf(s.lore)}
			was := known.arkAt(w)
			bow, _ := bowAt(w)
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
				if step := apart(at, was); step > longestStep(s) {
					t.Fatalf("%+v %+v: %.0f km at tick %d", w.Voyage, w.Changes, step, w.Tick)
				}
				if far := at.length() / of(w).star; far < 3 {
					t.Fatalf("%+v %+v: %v radii from the star", w.Voyage, w.Changes, far)
				}
				for i, o := range s.orbits[1:] {
					p := domain.Planet(i + 1)
					if far := apart(at, s.planetAt(p, tick)) / earthRadius / o.radius; far < 3 {
						t.Fatalf("%+v: %v radii from %d", w.Voyage, far, p)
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
		if s.tried() && (near < 30 || changes < 200) || turned < changes*9/10 {
			t.Errorf("%d voyages, %d changes, %d turns: too few to know", near, changes, turned)
		}
	})
}

// The worst moment: right beside the star, from any speed to any other.
func TestAChangeOfSpeedBesideTheStarIsSafe(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		chance := rand.New(rand.NewPCG(9, 9))
		changes := 0
		planets := s.planets()
		count := len(planets)
		for range 6000 {
			i, j, k := chance.IntN(count), 1+chance.IntN(count-1), 1+chance.IntN(count-1)
			w := between(s, planets[(i+k)%count], planets[i], planets[(i+j)%count], int64(7200+chance.IntN(500_000)))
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
				known := chart{atlas: atlasOf(s.lore)}
				for was := known.arkAt(w); changed.Tick < w.Tick+60 && changed.UnderWay(); changed.Tick++ {
					at := known.arkAt(changed)
					if at.length() < 3*of(w).star || apart(at, was) > longestStep(s) {
						t.Fatalf("%s to %s, %+v: %v radii from the star, %.0f km at once", w.Speed, speed, changed.Voyage, at.length()/of(w).star, apart(at, was))
					}
					was = at
				}
			}
		}
		if s.tried() && changes < 300 {
			t.Errorf("%d changes: too few to know", changes)
		}
	})
}

// What the server remembers changes nothing to what it shows, also when it starts again in the middle.
func TestTheSkyIsTheSameWithoutMemory(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		chance := rand.New(rand.NewPCG(5, 6))
		known := chart{atlas: atlasOf(s.lore)}
		seen, most := 0, 0
		everyVoyage(s, func(w domain.World) {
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
		if s.tried() && (seen < 300 || most < 10) {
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
	s := there{atlas.systems[first], sample.Lore, first}
	// The costliest: near the star, right after a change, with as many as there may be.
	chance := rand.New(rand.NewPCG(3, 4))
	var worst domain.World
	most := 0
	everyVoyage(s, func(w domain.World) {
		if firstWay(w).closest == (place{}) {
			return
		}
		known := chart{atlas: atlasOf(s.lore)}
		restless(w, chance, 1, func(w domain.World) {
			if n := len(w.Changes); n > 0 && w.Tick == w.Changes[n-1].At+1 && known.arkAt(w).length() < 2*bent*of(w).star && n > most {
				worst, most = w, n
			}
		})
	})
	b.ReportMetric(float64(most), "changes")
	// The tick of a change: all the ways are known but the last.
	known := chart{atlas: atlasOf(s.lore)}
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
	if p := welcome.Systems[0].Planets; len(p) != 6 || !reflect.DeepEqual(p[0], KnownPlanet{"b", "HD 110067 b", 1, 2.2, []string{"iron_ore", "copper_ore"}, false, Clouds{"#d98e5f", "#7d3f33", 9, 0.5, 1.3}}) || len(p[5].Holds) != 2 || p[5].Rank != 6 {
		t.Errorf("%+v", p)
	}
	if c := welcome.Seen.Course; c.Next != nil || c.Leaving != domain.NoCourse || *c.Departs != domain.Mooring || slices.Contains(c.Open, "b") {
		t.Errorf("%+v", c)
	}
	if err := l.Decide(domain.Order{Kind: domain.LiftVigil}); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("a player does not lift the Vigil: %v", err)
	}
	if err := l.Intervene(domain.Order{Kind: domain.LeaveNow}); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("an admin sets the course from the game: %v", err)
	}
	if err := l.Decide(domain.Order{Kind: domain.ChooseCourse, Planet: planetD, Stop: -domain.Crossing}); err != nil {
		t.Fatal(err)
	}
	l.Advance(after(1))
	if c := (<-news).Seen.Course; c.Next == nil || *c.Next != "d" || c.Leaving != domain.TooSoon || c.Wait != domain.Shortest-1 {
		t.Errorf("%+v", c)
	}
	l.world.Tick = domain.Shortest - 1
	l.Advance(after(2))
	if c := (<-news).Seen.Course; c.Leaving != domain.Ready || c.Wait != 0 {
		t.Errorf("%+v", c)
	}
	copied := l.Copy()
	if copied.Next != planetD {
		t.Error("the sandbox keeps the choice")
	}
	l.world.Tick = domain.Mooring - 1
	l.Advance(after(3))
	if c := (<-news).Seen.Course; c.Next != nil || c.Leaving != domain.StillUnderWay || *c.Departs != domain.Crossing+domain.Mooring || slices.Contains(c.Open, "d") {
		t.Errorf("%+v", c)
	}
}

func BenchmarkSky(b *testing.B) {
	w := between(there{atlas.systems[first], sample.Lore, first}, planetC, planetB, planetE, 7200)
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
		{"hd110067", "HD 110067", "#ffdcb0", 104.9, false, welcome.Systems[0].Planets},
		{"hd136352", "HD 136352", "#fff0d2", 47.9, true, []KnownPlanet{
			{"b", "HD 136352 b", 1, 1.643, []string{"iron_ore", "copper_ore"}, false, Clouds{"#b3473c", "#f0a765", 6, 1.8, 3.3}},
			{"c", "HD 136352 c", 2, 2.857, []string{"coal", "lithium"}, true, Clouds{"#d9dcae", "#6f8f3e", 17, 0.6, 6.1}},
			{"d", "HD 136352 d", 3, 2.507, []string{"coal", "ice"}, true, Clouds{"#2f4fa0", "#c58ad8", 3, 1.1, 8.2}}}},
	}
	if !reflect.DeepEqual(welcome.Systems, want) || *welcome.Seen.System != "hd110067" || welcome.Sky.System != "hd110067" {
		t.Errorf("%+v", welcome.Systems)
	}
	w := domain.World{Lore: sample.Lore, Tick: 7300, System: second, Voyage: domain.Voyage{From: planetC, To: planetB, Arrives: 1}}
	if seen := see(w); *seen.System != "hd136352" || !slices.Equal(seen.Course.Open, []string{"c", "d"}) || !slices.Equal(seen.Jump.Open, []string{"hd110067"}) {
		t.Errorf("%+v", seen)
	}
	// Planet b of the first system passes between its star and the Sun on day 1, at 03:47.
	if minutes := (atlas.systems[first].orbits[planetB].passage - dayOne) * domain.TicksPerDay; math.Round(minutes) != 227 {
		t.Errorf("planet b passes at tick %v", minutes)
	}
	// The memory of the ways is the one of a system.
	known := chart{atlas: atlas}
	for _, rank := range []domain.System{first, second} {
		w := between(there{atlas.systems[rank], sample.Lore, rank}, planetC, planetB, planetD, 7200)
		w.Tick += 700
		if known.arkAt(w) != arkAt(w) {
			t.Errorf("%d: the ways of the other system", rank)
		}
	}
}

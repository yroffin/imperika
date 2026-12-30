package application

import (
	"math"
	"reflect"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
)

// seenAt is the world of a voyage at a tick around it: beside the planet it leaves, on the way, or beside the one it reaches.
func seenAt(w domain.World, tick int64) domain.World {
	if tick < w.Voyage.Left {
		w.Voyage, w.Changes = w.Before, nil
	}
	w.Tick = tick
	return w
}

// from gives where the ark is from a planet, whatever that one does meanwhile.
func (c *chart) from(p domain.Planet, w domain.World, tick int64) place {
	return c.arkAt(seenAt(w, tick)).plus(c.atlas.systems[w.System].planetAt(p, float64(tick)), -1)
}

// around is an angle of the plane of the planets, in degrees, from -180 to 180.
func around(angle float64) float64 { return math.Remainder(angle, 2*math.Pi) / degree }

func angleOf(at place) float64 { return math.Atan2(at.z, at.x) }

func TestTheArkGoesAroundItsPlanetAlongTheTangent(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		everyVoyage(s, func(w domain.World) {
			p, came, known := w.Voyage.To, w.Voyage.Arrives, fresh(w)
			turned, pace := 0.0, 0.0
			for since := int64(0); since <= settles+circles; since++ {
				at, next := known.from(p, w, came+since), known.from(p, w, came+since+1)
				step := around(angleOf(next) - angleOf(at))
				// From nothing, more and more for an hour, then a quarter of a degree at each tick. Down from x to -z, as the planets.
				if -step < pace-1e-6 || -step > 0.25+1e-6 || since == 0 && -step > 0.001 || since >= settles && -step < 0.25-1e-6 {
					t.Fatalf("%d ticks after it came: %v degrees in a tick, %v before", since, step, pace)
				}
				pace = -step
				if turned += pace; since == settles+circles-1 && math.Abs(turned-360-7.5) > 0.001 {
					t.Fatalf("%v degrees after its first hour and a turn", turned)
				}
				if since == 0 {
					continue
				}
				// The way it really makes, from the tick before to the next one.
				before := known.from(p, w, came+since-1)
				bow, bound := bowAt(seenAt(w, came+since))
				if off := around(angleOf(next.plus(before, -1)) - bow); since > 1 && math.Abs(off) > 0.1 || bow != bound {
					t.Fatalf("%d ticks after it came: the bow is %v degrees from its way", since, off)
				}
			}
		})
		// The planets turn that way too.
		if one, next := s.planetAt(1, 0), s.planetAt(1, 1); around(angleOf(next)-angleOf(one)) >= 0 {
			t.Error("the planets go the other way")
		}
	})
}

// All the voyages, after all the stays, at all the speeds, tick by tick where the ark leaves and where it comes.
func TestTheArkLeavesAndJoinsItsOrbitWithoutAJolt(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		voyages := 0
		everyVoyage(s, func(w domain.World) {
			for _, stay := range stays {
				for _, speed := range domain.Speeds {
					voyages++
					w := s.after(w, stay)
					w.Speed, w.Voyage.Arrives = speed, w.Voyage.Left+speed.Lasts()
					known, v := fresh(w), w.Voyage
					wrong := func(what string, tick int64, value float64) {
						t.Helper()
						t.Fatalf("%+v after %d, %s, %d after it left, %d before it comes: %s: %v", v, stay, speed, tick-v.Left, v.Arrives-tick, what, value)
					}
					// near looks at the ticks around a moment, seen from a planet, and gives how much its pace changes at that moment.
					near := func(p domain.Planet, moment, before, after int64) {
						radius := s.orbits[p].radius * earthRadius
						one, two := known.from(p, w, moment-before-2), known.from(p, w, moment-before-1)
						bow, _ := bowAt(seenAt(w, moment-before-1))
						for tick := moment - before; tick <= moment+after; tick++ {
							at := known.from(p, w, tick)
							// At the moment itself, by almost nothing. Around it, as any voyage does: the most when ultra.
							jolt := apart(at.plus(two, -1), two.plus(one, -1)) / radius
							if jolt > 0.3 || (tick == moment || tick == moment+1) && jolt > 0.02 {
								wrong("a jolt, in radii", tick, jolt)
							}
							now, _ := bowAt(seenAt(w, tick))
							if turn := math.Abs(around(now - bow)); turn > 11.4 {
								wrong("the bow jumps, in degrees", tick, turn)
							}
							one, two, bow = two, at, now
						}
					}
					near(v.From, v.Left, min(stay-2, 40), turning+10) // the turn of the bow
					near(v.To, v.Arrives, 40, settles+10)             // until the ark has its pace around the planet
					// It may pass over the planet it leaves, but not close to any.
					for tick := v.Left; tick < v.Arrives; tick += max(2, speed.Lasts()/400) {
						at := known.arkAt(seenAt(w, tick))
						for i, o := range s.orbits[1:] {
							q, least := domain.Planet(i+1), 3.0
							if q == v.From {
								least = 5
							}
							if far := apart(at, s.planetAt(q, float64(tick))) / earthRadius / o.radius; far < least {
								wrong("too close to a planet, in radii", tick, far)
							}
						}
					}
				}
			}
		})
		if voyages < 7000 {
			t.Errorf("%d voyages: too few", voyages)
		}
	})
}

// A jump asked for, or a departure that waits for the capsules, changes nothing to the way around the planet.
func TestNothingAskedForStopsTheOrbit(t *testing.T) {
	eachSystem(t, func(t *testing.T, s there) {
		everyVoyage(s, func(w domain.World) {
			for _, since := range []int64{0, 20, 59, 1000, 9000} { // also longer than a stay: a jump called off late
				w.Tick = w.Voyage.Arrives + since
				waits, prepares := w, w
				waits.Next, waits.Parting = w.Voyage.From, domain.Parting{Asked: true}
				prepares.Jump = domain.Jump{To: 1, Leaves: w.Tick + 30, Arrives: w.Tick + 60}
				if sky := seeSky(w); !reflect.DeepEqual(sky, seeSky(waits)) || !reflect.DeepEqual(sky, seeSky(prepares)) {
					t.Fatalf("%d after it came", since)
				}
			}
		})
	})
}

// A new world, and one after a jump, begin as after a voyage. A server that starts again shows the same sky.
func TestANewWorldGoesAroundItsPlanetToo(t *testing.T) {
	store := &memory{}
	l := wake(t, store, start)
	bows := func(from int, ticks int64) (first, last float64) {
		t.Helper()
		welcome, _, stop := l.Follow()
		stop()
		pass(l, from, int(ticks), false)
		later, _, stop := l.Follow()
		stop()
		return welcome.Sky.Bow, later.Sky.Bow
	}
	turn := func(first, last, want float64) {
		t.Helper()
		if got := around(first - last); math.Abs(got-want) > 0.001 {
			t.Errorf("turned by %v degrees, not %v", got, want)
		}
	}
	first, last := bows(0, 100)
	turn(first, last, 17.5) // the first hour is worth half of one
	if err := l.Save(ctx); err != nil {
		t.Fatal(err)
	}
	here, _, stop := l.Follow()
	stop()
	again, _, stop := wake(t, store, after(100)).Follow()
	stop()
	if !reflect.DeepEqual(here.Sky, again.Sky) {
		t.Errorf("%+v, then %+v", here.Sky, again.Sky)
	}
	if err := l.Decide(domain.Order{Kind: domain.PrepareJump, System: second, Stop: l.world.Stop()}); err != nil {
		t.Fatal(err)
	}
	pass(l, 100, 61, false)
	if l.world.System != second || l.world.Tick != l.world.Voyage.Arrives {
		t.Fatalf("%d, %+v", l.world.Tick, l.world.Voyage)
	}
	first, last = bows(161, 100)
	turn(first, last, 17.5)
}

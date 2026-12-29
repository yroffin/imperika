package domain

import (
	"reflect"
	"slices"
	"testing"
)

func other(s System) System {
	if s == HD110067 {
		return HD136352
	}
	return HD110067
}

// jump is the order that is right for this world, and callOff the other one.
func jump(w World) Order {
	return Order{Kind: PrepareJump, By: player, System: other(w.System), Stop: w.Stop()}
}
func callOff(w World) Order {
	return Order{Kind: CallOffJump, By: "other@example.com", Stop: w.Stop()}
}

func farthest(s System) Planet { return lore.Planets(s)[len(lore.Planets(s))-1] }

func TestAJumpFromOneSystemToTheOther(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w, _ := ordered(sailingIn(system, 1), set(Fast), Order{Kind: ChooseCourse, By: player, Planet: PlanetC, Stop: first})
		w, told := ordered(w, jump(w))
		asked, to := w.Tick, other(system)
		if want := []Event{{Seq: 3, Tick: asked, Kind: JumpPrepared, Why: ByPlayer, By: player, System: systemID(to)}}; !reflect.DeepEqual(told, want) || w.Jump != (Jump{to, asked + 30, asked + 60}) {
			t.Fatalf("the first one is possible at once: %+v, %+v", w.Jump, told)
		}
		for w.Tick < asked+60 {
			w, told = ordered(w)
			going := w.Tick >= asked+30 && w.Tick < asked+60
			if w.Between() != going || w.Held() != (w.Tick < asked+60) || w.UnderWay() {
				t.Fatalf("at %d: %+v", w.Tick-asked, w.Jump)
			}
			var want []Event
			switch w.Tick - asked {
			case 30:
				want = []Event{{Seq: 4, Tick: w.Tick, Kind: JumpBegan, Why: ByTime, Planet: "b", System: systemID(system)}}
			case 60:
				want = []Event{{Seq: 5, Tick: w.Tick, Kind: JumpEnded, Why: ByTime, Planet: planetID(to, farthest(to)), System: systemID(to)}}
			}
			if len(told) != len(want) || len(want) > 0 && !reflect.DeepEqual(told, want) {
				t.Fatalf("at %d: %+v", w.Tick-asked, told)
			}
		}
		if w.System != to || w.Voyage.To != farthest(to) || w.Speed != Fast || w.Next != 0 || w.Stop() != asked+30 || len(w.Changes) != 0 {
			t.Errorf("%+v", w)
		}
		if !slices.Contains(lore.Planets(to), w.Voyage.From) || w.Before != w.Voyage {
			t.Errorf("nothing is left of the other system: %+v, %+v", w.Before, w.Voyage)
		}
		// It stays 5 days, then goes on as anywhere.
		w, told = live(w, Mooring, alone)
		if got := voyages(told); len(got) != 1 || got[0].Tick != asked+60+Mooring || got[0].System != systemID(to) || w.Voyage.Arrives-w.Tick != Fast.Lasts() || !slices.Contains(lore.Planets(to), w.Voyage.To) {
			t.Errorf("%+v, %+v", got, w.Voyage)
		}
	})
}

func TestBackAndForthWithTheEnginesAtRest(t *testing.T) {
	w, _ := ordered(sailing(1), jump(sailing(1)))
	w, _ = live(w, 60, alone)
	if can, wait := w.Jumping(); can != JumpEnginesRest || wait != 12*TicksPerHour {
		t.Fatalf("%s, %d", can, wait)
	}
	w, _ = live(w, 12*TicksPerHour-2, alone)
	if soon, told := ordered(w, jump(w)); soon.Held() || len(told) != 0 {
		t.Fatal("a minute too soon")
	}
	w, _ = ordered(w)
	if w, _ = ordered(w, jump(w)); !w.Held() {
		t.Fatal("12 hours after the arrival, the engines are ready")
	}
	if w, _ = live(w, 60, alone); w.System != HD110067 || w.Voyage.To != PlanetG {
		t.Errorf("back: %d, %+v", w.System, w.Voyage)
	}
}

func TestAJumpIsCalledOffUntilItBegins(t *testing.T) {
	asked, _ := ordered(sailing(1), Order{Kind: ChooseCourse, By: player, Planet: PlanetE, Stop: first}, jump(sailing(1)))
	last, _ := live(asked, Preparing-2, alone)
	w, told := ordered(last, callOff(last), callOff(last))
	if want := []Event{{Seq: 3, Tick: asked.Tick + 29, Kind: JumpCalledOff, Why: ByPlayer, By: "other@example.com", System: "hd136352"}}; w.Held() || w.Next != PlanetE || !reflect.DeepEqual(told, want) {
		t.Errorf("by anyone, and the planet chosen is found again: %+v, %+v", w.Jump, told)
	}
	if w, _ = ordered(w, jump(w)); !w.Held() {
		t.Error("calling off does not tire the engines")
	}
	begun, _ := ordered(last)
	late, told := ordered(begun, callOff(begun))
	if !late.Between() || len(told) != 1 || told[0].Kind != JumpBegan {
		t.Errorf("at the tick it begins, it is too late: %+v", told)
	}
	if late, _ = ordered(late, callOff(late)); !late.Between() {
		t.Error("nothing stops a jump")
	}
	if both, told := ordered(sailing(1), jump(sailing(1)), callOff(sailing(1))); both.Held() || len(told) != 2 {
		t.Errorf("in a same tick: %+v", told)
	}
}

func TestWhenAJumpIsNotPossible(t *testing.T) {
	travels, _ := live(sailing(1), Mooring+10, alone)
	tired := travels
	tired.Ready = travels.Voyage.Arrives + 5
	rests := sailing(1)
	rests.Ready = 100
	for name, c := range map[string]struct {
		world World
		want  Jumping
		wait  int64
	}{
		"beside a planet":                {sailing(1), JumpReady, 0},
		"on the way":                     {travels, JumpUnderWay, travels.Voyage.Arrives - travels.Tick},
		"the engines rest":               {rests, JumpEnginesRest, 100},
		"on the way, engines ready last": {tired, JumpEnginesRest, travels.Voyage.Arrives - travels.Tick + 5},
	} {
		if can, wait := c.world.Jumping(); can != c.want || wait != c.wait {
			t.Errorf("%s: %s, %d", name, can, wait)
		}
		if c.want == JumpReady {
			continue
		}
		want, _ := ordered(c.world)
		if got, told := ordered(c.world, jump(c.world)); !reflect.DeepEqual(got, want) || len(told) != 0 {
			t.Errorf("%s: %+v", name, told)
		}
	}
	w := sailing(1)
	want, _ := ordered(w)
	for name, order := range map[string]Order{
		"the same system":   {Kind: PrepareJump, By: player, System: w.System, Stop: first},
		"an unknown system": {Kind: PrepareJump, By: player, System: 99, Stop: first},
		"no system":         {Kind: PrepareJump, By: player, Stop: first},
		"another stop":      {Kind: PrepareJump, By: player, System: HD136352, Stop: 5},
		"nothing asked":     {Kind: CallOffJump, By: player, Stop: first},
	} {
		if got, told := ordered(w, order); !reflect.DeepEqual(got, want) || len(told) != 0 {
			t.Errorf("%s: %+v", name, told)
		}
	}
}

func TestAJumpHoldsTheCourseAndTheSpeed(t *testing.T) {
	w := sailing(1)
	w.Tick, w.Next = 100, PlanetE // late enough to leave at once
	w, _ = ordered(w, jump(w))
	for range Preparing + Leaping - 1 {
		if can, _ := w.Leaving(); can != HeldByJump || len(w.Open()) != 0 || len(w.Reach()) != 0 {
			t.Fatalf("%s, %v, %v", can, w.Open(), w.Reach())
		}
		if can, _ := w.Throttle(Ultra); can != JumpHolds {
			t.Fatal(can)
		}
		want, _ := ordered(w)
		got, _ := ordered(w, set(Ultra), jump(w), Order{Kind: ChooseCourse, By: player, Planet: PlanetC, Stop: first},
			Order{Kind: DropCourse, By: player, Stop: first}, Order{Kind: LeaveNow, By: player, Planet: PlanetE, Stop: first})
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("at %d: %+v", w.Tick, got)
		}
		w = want
	}
}

func TestADepartureDueWaitsForAJump(t *testing.T) {
	w, _ := live(sailing(1), Mooring-10, alone)
	w, _ = ordered(w, jump(w))
	held, told := live(w, 20, alone)
	if held.UnderWay() || len(voyages(told)) != 0 {
		t.Fatalf("%+v", told)
	}
	left, told := ordered(held, callOff(held))
	if !left.UnderWay() || left.Voyage.Left != left.Tick || len(told) != 2 || told[1].Kind != ArkLeft || told[1].Why != ByTime || told[1].By != "" {
		t.Errorf("called off, it leaves at once: %+v", told)
	}
	if gone, told := live(held, 100, alone); gone.System != HD136352 || gone.UnderWay() || len(voyages(told)) != 0 {
		t.Errorf("otherwise that departure is dropped: %+v", told)
	}
	// Asked for at the very tick of an arrival, it hides nothing of it.
	w, _ = live(sailing(1), Mooring+Crossing-1, alone)
	if w, told = ordered(w, jump(w)); !w.Held() || len(told) != 2 || told[1].Kind != ArkArrived {
		t.Errorf("%+v", told)
	}
}

func TestLifeAboardDoesNotKnowOfAJump(t *testing.T) {
	calm, _ := newWorld(3)
	calm, _ = live(calm, 50, alone)
	watched := func(tick int64) Input { return Input{Watched: tick%90 < 40} }
	leaps, _ := ordered(calm, jump(calm))
	calm, _ = ordered(calm)
	for range 200 {
		calm, _ = Step(calm, watched(calm.Tick))
		leaps, _ = Step(leaps, watched(leaps.Tick))
		if !reflect.DeepEqual(calm.Crew, leaps.Crew) || calm.Vigil != leaps.Vigil || calm.Random != leaps.Random {
			t.Fatalf("at %d", calm.Tick)
		}
	}
	if leaps.System == calm.System {
		t.Error("it must have jumped")
	}
}

func TestTheArkNeverJumpsAlone(t *testing.T) {
	for _, system := range Systems {
		w, told := live(sailingIn(system, 5), 365*TicksPerDay, alone)
		if w.System != system || slices.ContainsFunc(told, func(e Event) bool { return e.Kind == JumpPrepared || e.Kind == JumpBegan }) {
			t.Errorf("%d: it jumped", system)
		}
	}
}

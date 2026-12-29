package domain

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func set(s Speed) Order { return Order{Kind: SetSpeed, By: player, Speed: s} }

// onTheWay is a world that left at Mooring, some ticks after.
func onTheWay(system System, since int, s Speed) World {
	w, _ := ordered(sailingIn(system, 1), set(s))
	w, _ = live(w, Mooring+since-1, alone)
	return w
}

func TestAVoyageLastsAsLongAsItsSpeedSays(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		for s, hours := range map[Speed]int64{Slow: 96, Cruise: 48, Fast: 24, Ultra: 6} {
			w := onTheWay(system, 0, s)
			if w.Speed != s || w.Voyage.Arrives-w.Tick != hours*TicksPerHour {
				t.Errorf("%s: %+v", s, w.Voyage)
			}
			w, told := live(w, int(hours)*TicksPerHour+Mooring, alone)
			if got := voyages(told); len(got) != 2 || got[1].Tick-got[0].Tick != Mooring || w.Voyage.Arrives-w.Tick != hours*TicksPerHour {
				t.Errorf("%s: stays are the same, and the speed is kept: %+v", s, got)
			}
		}
	})
}

func TestTheSpeedIsSetBesideAPlanetWithoutLimit(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w, _ := newWorld(1)
		if w.Speed != Cruise {
			t.Fatalf("a new world is at cruise: %q", w.Speed)
		}
		w, told := ordered(sailingIn(system, 1), set(Fast), set(Fast), set(Slow), set("warp"), set(""))
		want := []Event{{Seq: 1, Tick: 1, Kind: SpeedSet, Why: ByPlayer, By: player, Speed: Fast}, {Seq: 2, Tick: 1, Kind: SpeedSet, Why: ByPlayer, By: player, Speed: Slow}}
		if w.Speed != Slow || !reflect.DeepEqual(told, want) || len(w.Changes) != 0 {
			t.Errorf("%q, %+v", w.Speed, told)
		}
	})
}

func TestOnTheWayOnlyWhatIsLeftChanges(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		for s, left := range map[Speed]int64{Ultra: 3 * TicksPerHour, Fast: 12 * TicksPerHour, Slow: 2 * TicksPerDay} {
			w := onTheWay(system, TicksPerDay-1, Cruise)
			before := w.Voyage
			w, _ = ordered(w, set(s))
			if w.Voyage.Arrives-w.Tick != left || w.Voyage.Left != before.Left || w.Speed != s {
				t.Errorf("halfway, %s: %d left", s, w.Voyage.Arrives-w.Tick)
			}
			if !reflect.DeepEqual(w.Changes, []Change{{At: w.Tick, Speed: Cruise, Arrives: before.Arrives}}) {
				t.Errorf("%+v", w.Changes)
			}
			w, told := live(w, int(left), alone)
			if got := voyages(told); w.UnderWay() || len(got) != 1 || got[0].Kind != ArkArrived {
				t.Errorf("%s: it must arrive then: %+v", s, got)
			}
			if w, _ = live(w, Mooring, alone); w.Voyage.Arrives-w.Tick != s.Lasts() || len(w.Changes) != 0 {
				t.Errorf("the next voyage is whole, at %s: %+v", s, w)
			}
		}
		w := onTheWay(system, 100, Fast) // 1339 ticks are left at the next one, an odd number
		if w, _ = ordered(w, set(Slow)); w.Voyage.Arrives-w.Tick != 1339*4 {
			t.Errorf("%d", w.Voyage.Arrives-w.Tick)
		}
		if w, _ = live(w, Resting, alone); w.after(w.Voyage.Arrives-w.Tick, Fast) != 1324 {
			t.Error("a whole number of ticks")
		}
	})
}

func TestWhenTheSpeedCannotChange(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		changed, _ := ordered(onTheWay(system, 99, Slow), set(Cruise)) // at 100: 5660 left become 2830
		for name, c := range map[string]struct {
			world World
			speed Speed
			want  Throttle
			wait  int64
		}{
			"beside a planet":               {sailingIn(system, 1), Fast, Free, 0},
			"the present one":               {sailingIn(system, 1), Cruise, SameSpeed, 0},
			"at the departure":              {onTheWay(system, 0, Cruise), Fast, BowTurns, 60},
			"a minute too soon":             {onTheWay(system, 59, Cruise), Fast, BowTurns, 1},
			"an hour after":                 {onTheWay(system, 60, Cruise), Fast, Free, 0},
			"just changed":                  {changed, Slow, EnginesRest, 60},
			"4 hours left, twice as fast":   {onTheWay(system, 2880-240, Cruise), Fast, Free, 0},
			"a little less":                 {onTheWay(system, 2880-238, Cruise), Fast, NearsArrival, 238},
			"8 hours left, 4 times as fast": {onTheWay(system, 5760-480, Slow), Fast, Free, 0},
			"less than 8":                   {onTheWay(system, 5760-476, Slow), Fast, NearsArrival, 476},
			"but slower would do":           {onTheWay(system, 5760-476, Slow), Cruise, Free, 0},
			"32 hours left, 16 times":       {onTheWay(system, 5760-1920, Slow), Ultra, Free, 0},
			"less than 32":                  {onTheWay(system, 5760-1910, Slow), Ultra, NearsArrival, 1910},
			"2 hours left":                  {onTheWay(system, 1440-120, Fast), Slow, Free, 0},
			"less than 2":                   {onTheWay(system, 1440-119, Fast), Slow, NearsArrival, 119},
		} {
			got, wait := c.world.Throttle(c.speed)
			if got != c.want || wait != c.wait {
				t.Errorf("%s: %s, %d", name, got, wait)
			}
			if got == Free {
				continue
			}
			// A tick before the end of the wait, the order changes nothing.
			w, _ := live(c.world, max(0, int(c.wait)-2), alone)
			want, _ := ordered(w)
			if after, told := ordered(w, set(c.speed)); c.wait > 1 && (!reflect.DeepEqual(after, want) || slices.ContainsFunc(told, func(e Event) bool { return e.Kind == SpeedSet })) {
				t.Errorf("%s: %+v", name, told)
			}
		}
		// The engines would be ready with too little left: only the arrival gives the speed back.
		late, _ := ordered(onTheWay(system, 2880-261, Cruise), set(Slow)) // 260 left become 520
		if why, wait := late.Throttle(Fast); why != NearsArrival || wait != 520 {
			t.Errorf("%s, %d", why, wait)
		}
		if why, wait := late.Throttle(Cruise); why != EnginesRest || wait != 60 {
			t.Errorf("%s, %d", why, wait)
		}
	})
}

func TestAChoiceOfCourseStillCountsAfterAChangeOfSpeed(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		w := onTheWay(system, 100, Cruise)
		choice := Order{Kind: ChooseCourse, By: player, Planet: w.Voyage.From, Stop: w.Stop()}
		if w, _ = ordered(w, set(Fast), choice); w.Next != choice.Planet || w.Speed != Fast {
			t.Errorf("%q, %q", w.Next, w.Speed)
		}
	})
}

func TestAWorldWithChangesIsNeverWrittenIn(t *testing.T) {
	eachSystem(t, func(t *testing.T, system System) {
		first, _ := ordered(onTheWay(system, 100, Cruise), set(Slow))
		first, _ = live(first, Resting, alone)
		before, _ := json.Marshal(first)
		a, _ := ordered(first, set(Fast))
		b, _ := ordered(first, set(Cruise))
		if after, _ := json.Marshal(first); string(after) != string(before) || len(a.Changes) != 2 || len(b.Changes) != 2 || a.Voyage == b.Voyage {
			t.Errorf("%+v, %+v", a.Changes, b.Changes)
		}
		read := World{Lore: lore}
		if raw, _ := json.Marshal(a); json.Unmarshal(raw, &read) != nil || !reflect.DeepEqual(read, a) {
			t.Error("it must survive a save")
		}
	})
}

package domain

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

// story is a script of visits and orders, long enough for everything that exists to happen.
func story(tick int64) Input {
	in := Input{Watched: tick%2000 < 700}
	switch tick % 5000 {
	case 1500:
		in.Orders = []Order{{Kind: LiftVigil, By: "a@example.com"}}
	case 1900:
		in.Orders = []Order{{Kind: RestoreVigil, By: "a@example.com"}, {Kind: RestoreVigil, By: "a@example.com"}}
	}
	// Beside planet b, then on the way: the choices are for the stop after.
	const by, soon = "p@example.com", 1500
	switch tick {
	case 20: // too soon to leave
		in.Orders = append(in.Orders, Order{Kind: ChooseCourse, By: by, Planet: PlanetF, Stop: -Crossing}, Order{Kind: LeaveNow, By: by, Planet: PlanetF, Stop: -Crossing}, Order{Kind: DropCourse, By: by, Stop: -Crossing})
	case 100:
		in.Orders = append(in.Orders, Order{Kind: ChooseCourse, By: by, Planet: PlanetE, Stop: -Crossing}, Order{Kind: ChooseCourse, By: by, Planet: PlanetE, Stop: -Crossing}, Order{Kind: ChooseCourse, By: by, Planet: PlanetB, Stop: -Crossing})
	case 200:
		in.Orders = append(in.Orders, Order{Kind: DropCourse, By: by, Stop: -Crossing}, Order{Kind: DropCourse, By: by, Stop: -Crossing})
	case 300:
		in.Orders = append(in.Orders, Order{Kind: ChooseCourse, By: by, Planet: PlanetF, Stop: -Crossing})
	case soon:
		in.Orders = append(in.Orders, Order{Kind: LeaveNow, By: by, Planet: PlanetF, Stop: -Crossing}, Order{Kind: ChooseCourse, By: by, Planet: PlanetC, Stop: -Crossing})
	case 2000:
		in.Orders = append(in.Orders, Order{Kind: ChooseCourse, By: by, Planet: PlanetG, Stop: soon})
	case 400:
		in.Orders = append(in.Orders, Order{Kind: SetSpeed, By: by, Speed: Slow}, Order{Kind: SetSpeed, By: by, Speed: Slow})
	case 10_000, 14_140: // beside planet f, from which the ark is due to leave at 14 160
		in.Orders = append(in.Orders, Order{Kind: PrepareJump, By: by, System: HD136352, Stop: soon})
	case 10_010, 14_165:
		in.Orders = append(in.Orders, Order{Kind: CallOffJump, By: by, Stop: soon})
	case 19_930: // beside planet g
		in.Orders = append(in.Orders, Order{Kind: PrepareJump, By: by, System: HD136352, Stop: 14_165})
	case 3000: // beside planet f: a common room, twice, then another order before its end, and later all of it back
		lounge := paint(FirstDeck(), Common, Cell{50, 32}, Cell{59, 41})
		in.Orders = append(in.Orders, Order{Kind: OrderWorks, By: by, Target: lounge}, Order{Kind: OrderWorks, By: by, Target: lounge})
	case 3040:
		in.Orders = append(in.Orders, Order{Kind: OrderWorks, By: "q@example.com", Target: paint(FirstDeck(), Brig, Cell{45, 21}, Cell{54, 26})})
	case 16_000:
		in.Orders = append(in.Orders, Order{Kind: OrderWorks, By: by, Target: FirstDeck()})
	case 17_000: // a reserve, a printer given all it needs until there is nothing left, and a capsule on its pad
		workshop, _ := FirstDeck().place(aReserve)
		workshop, _ = workshop.place(aPrinter)
		workshop, _ = workshop.place(aCapsule)
		in.Orders = append(in.Orders, Order{Kind: OrderWorks, By: by, Target: workshop, Marks: []Mark{aPad}})
	case 18_000:
		in.Orders = append(in.Orders, capsuleOrder(StopCapsule, aCapsule))
	case 19_991: // the ark just came to a forgotten world by the jump: it goes although it is stopped
		in.Orders = append(in.Orders, capsuleOrder(SearchWorld, aCapsule), capsuleOrder(SearchWorld, aCapsule))
	case 20_000:
		in.Orders = append(in.Orders, capsuleOrder(FreeCapsule, aCapsule))
	case 20_250: // it is back with the software, and away again: the ark waits for it
		in.Orders = append(in.Orders, Order{Kind: ChooseCourse, By: by, Planet: PlanetB, Stop: 19_960}, Order{Kind: LeaveNow, By: by, Planet: PlanetB, Stop: 19_960})
	case 17_500:
		in.Orders = append(in.Orders, Order{Kind: SetRecipe, By: by, At: aPrinter.At, Recipe: SteelRecipe})
	case 18_005: // there is still enough coal to study
		in.Orders = append(in.Orders, Order{Kind: SetRecipe, By: "q@example.com", At: aPrinter.At})
	case 17_900: // the last goal wins, and it is only studied once a printer does
		in.Orders = append(in.Orders, Order{Kind: ChooseGoal, By: by, Technology: PowerWorks}, Order{Kind: DropGoal, By: "q@example.com"}, Order{Kind: ChooseGoal, By: by, Technology: Hold})
	case 18_010:
		in.Orders = append(in.Orders, Order{Kind: SetStudy, By: by, At: aPrinter.At})
	case 20_260:
		in.Orders = append(in.Orders, Order{Kind: SetRecipe, By: by, At: aPrinter.At})
	case 1700, 1800, 2100, 6000, 9000: // on the way, some too soon
		in.Orders = append(in.Orders, Order{Kind: SetSpeed, By: by, Speed: Speeds[tick/100%3]})
	}
	return in
}

func live(w World, ticks int, input func(int64) Input) (World, []Event) {
	var events []Event
	for range ticks {
		var told []Event
		w, told = Step(w, input(w.Tick+1))
		events = append(events, told...)
	}
	return w, events
}

// restarted is the story, with a stop of the server on the way: it starts again with other files.
func restarted(w World, ticks int, input func(int64) Input) (World, []Event) {
	w, events := live(w, 18_000, input)
	w.Lore = otherLore
	w, told := Reopen(w)
	events = append(events, told...)
	w, told = live(w, ticks-18_000, input)
	return w, append(events, told...)
}

func TestTheSameSeedAndInputsGiveTheSameWorld(t *testing.T) {
	first, born := newWorld(42)
	// Morale moves over days: one is about to lose it, another to have it back.
	first.Crew[0].Needs.Morale = Low * MoralePoint
	first.Crew[1].Needs.Morale, first.Crew[1].Needs.Lonely = Cheered*MoralePoint, true
	again := first
	again.Crew = slices.Clone(first.Crew)
	a, eventsA := restarted(first, 20_300, story)
	b, eventsB := restarted(again, 20_300, story)
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(eventsA, eventsB) {
		t.Fatal("two lives of the same world differ")
	}
	happened := map[EventKind]bool{born[0].Kind: true}
	for i, e := range eventsA {
		if e.Seq != int64(i)+2 {
			t.Fatalf("event %d has number %d", i, e.Seq)
		}
		happened[e.Kind] = true
	}
	for _, kind := range EventKinds {
		if !happened[kind] {
			t.Errorf("%s never happened: complete the story", kind)
		}
	}
}

// What the journal says is enough to live the world again (ADR 0012), with the files that it names.
func TestTheJournalReplaysTheWorld(t *testing.T) {
	first, _ := newWorld(7)
	want, journal := restarted(first, 20_300, story)

	inputs, watched := map[int64]Input{}, false
	stop := int64(-Crossing)
	var next Planet
	for _, e := range journal {
		in := inputs[e.Tick]
		switch e.Kind {
		case CourseChosen:
			next = lore.Planet(lore.System(e.System), e.Planet)
			in.Orders = append(in.Orders, Order{Kind: ChooseCourse, By: e.By, Planet: next, Stop: stop})
		case CourseDropped:
			in.Orders = append(in.Orders, Order{Kind: DropCourse, By: e.By, Stop: stop})
		case RecipeSet:
			in.Orders = append(in.Orders, Order{Kind: SetRecipe, By: e.By, At: e.At, Recipe: lore.Recipe(e.Recipe)})
		case StudySet:
			in.Orders = append(in.Orders, Order{Kind: SetStudy, By: e.By, At: e.At})
		case GoalChosen:
			in.Orders = append(in.Orders, Order{Kind: ChooseGoal, By: e.By, Technology: lore.Technology(e.Technology)})
		case GoalDropped:
			in.Orders = append(in.Orders, Order{Kind: DropGoal, By: e.By})
		case RecipeDropped, StudyDropped:
			in.Orders = append(in.Orders, Order{Kind: SetRecipe, By: e.By, At: e.At})
		case SpeedSet:
			in.Orders = append(in.Orders, Order{Kind: SetSpeed, By: e.By, Speed: e.Speed})
		case ArkLeft:
			if e.Why == ByPlayer {
				in.Orders = append(in.Orders, Order{Kind: LeaveNow, By: e.By, Planet: next, Stop: stop})
			}
			stop = e.Tick
		case DepartureAsked:
			in.Orders = append(in.Orders, Order{Kind: LeaveNow, By: e.By, Planet: next, Stop: stop})
		case CapsuleStopped:
			in.Orders = append(in.Orders, Order{Kind: StopCapsule, By: e.By, At: e.At})
		case CapsuleFreed:
			in.Orders = append(in.Orders, Order{Kind: FreeCapsule, By: e.By, At: e.At})
		case SearchAsked:
			in.Orders = append(in.Orders, Order{Kind: SearchWorld, By: e.By, At: e.At})
		case JumpPrepared:
			in.Orders = append(in.Orders, Order{Kind: PrepareJump, By: e.By, System: lore.System(e.System), Stop: stop})
		case JumpCalledOff:
			in.Orders = append(in.Orders, Order{Kind: CallOffJump, By: e.By, Stop: stop})
		case JumpBegan:
			stop = e.Tick
		case WorksOrdered:
			in.Orders = append(in.Orders, Order{Kind: OrderWorks, By: e.By, Target: e.Target, Marks: e.Marks})
		case VigilLifted:
			in.Orders = append(in.Orders, Order{Kind: LiftVigil, By: e.By})
		case VigilRestored:
			in.Orders = append(in.Orders, Order{Kind: RestoreVigil, By: e.By})
		}
		inputs[e.Tick] = in
	}
	arrivals := map[int64]bool{}
	for _, e := range journal {
		if e.Kind == PlayerArrived || e.Kind == PlayerLeft {
			arrivals[e.Tick] = e.Kind == PlayerArrived
		}
	}
	got, again := restarted(first, 20_300, func(tick int64) Input {
		if now, changed := arrivals[tick]; changed {
			watched = now
		}
		in := inputs[tick]
		in.Watched = watched
		return in
	})
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(again, journal) {
		t.Error("the world replayed from its journal differs")
	}
}

func TestStepLeavesTheWorldGivenAsItWas(t *testing.T) {
	world, _ := newWorld(1)
	world, _ = live(world, 1000, story)
	before, _ := json.Marshal(world)
	live(world, 5000, story)
	if after, _ := json.Marshal(world); string(after) != string(before) {
		t.Error("an earlier world was changed: the sandbox would change the real one")
	}
}

func TestAWorldSurvivesJSON(t *testing.T) {
	world, _ := newWorld(1<<64 - 1)
	raw, _ := json.Marshal(world)
	read := World{Lore: lore}
	if err := json.Unmarshal(raw, &read); err != nil || !reflect.DeepEqual(read, world) {
		t.Errorf("got %+v, %v", read, err)
	}
}

func TestAnAdminLiftsAndRestoresTheVigil(t *testing.T) {
	world, _ := newWorld(1)
	world, told := Step(world, Input{Orders: []Order{{Kind: LiftVigil, By: "a@example.com"}}})
	told = slices.DeleteFunc(told, func(e Event) bool { return e.Kind == RoomChosen })
	if world.Vigil.Guards || len(told) != 1 || told[0].By != "a@example.com" || told[0].Why != ByOrder {
		t.Errorf("lifted: %+v, %+v", world.Vigil, told)
	}
	world, _ = live(world, 1000, func(int64) Input { return Input{} })
	world, _ = Step(world, Input{Orders: []Order{{Kind: RestoreVigil, By: "a@example.com"}}})
	if !world.Vigil.Guards {
		t.Error("restored with nobody watching, it must guard at once")
	}
}

func TestShipTime(t *testing.T) {
	for tick, want := range map[int64]ShipTime{0: {1, 0, 0}, 61: {1, 1, 1}, 1439: {1, 23, 59}, 1440: {2, 0, 0}} {
		if got := TimeAt(tick); got != want {
			t.Errorf("tick %d: got %+v, want %+v", tick, got, want)
		}
	}
}

func TestDrawIsSpreadEvenly(t *testing.T) {
	var tenths [10]int
	state := uint64(5)
	for range 10_000 {
		var value float64
		value, state = Draw(state)
		if value < 0 || value >= 1 {
			t.Fatalf("%v is out of range", value)
		}
		tenths[int(value*10)]++
	}
	for i, count := range tenths {
		if count < 850 || count > 1150 {
			t.Errorf("tenth %d drawn %d times", i, count)
		}
	}
}

func BenchmarkStep(b *testing.B) {
	world, _ := newWorld(1)
	for b.Loop() {
		world, _ = Step(world, Input{})
	}
}

package domain

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

// factory is five printers and a reserve.
var factory = []Thing{aReserve, {Printer, Cell{8, 10}, Starboard}, {Printer, Cell{16, 10}, Starboard}, {Printer, Cell{24, 10}, Starboard}, {Printer, Cell{48, 10}, Starboard}, {Printer, Cell{56, 10}, Starboard}}

// informed is a world with all the software.
func informed(w World) World {
	w.Software = slices.Clone(RecipeKinds)
	return w
}

func searchOrder(c Thing) Order { return Order{Kind: SearchWorld, By: player, At: c.At} }

// besideForgotten is a port beside planet d of the first system since tick 0, with capsules that are all on their cradle, empty.
func besideForgotten(t *testing.T, capsules ...Thing) World {
	t.Helper()
	world := port(t, 1, append([]Thing{aReserve}, capsules...)...)
	world.Voyage.To = PlanetD
	world.Capsules = nil
	for _, c := range capsules {
		world.Capsules = append(world.Capsules, CapsuleAt{At: c.At})
	}
	return world
}

func TestTheRecipes(t *testing.T) {
	for i, want := range []Recipe{
		{"steel", []Material{"iron_ore", "coal"}, "steel", 30}, {"plastic", []Material{"coal", "ice"}, "plastic", 30}, {"motor", []Material{"steel", "copper_ore"}, "motor", 45},
		{"battery", []Material{"lithium", "copper_ore"}, "battery", 45}, {"drill", []Material{"plastic", "battery", "motor"}, "drill", 60},
	} {
		if !reflect.DeepEqual(Recipes[i], want) || RecipeKinds[i] != want.Kind {
			t.Errorf("got %+v", Recipes[i])
		}
	}
	if want := []Material{"iron_ore", "coal", "steel", "copper_ore", "ice", "lithium", "plastic", "battery", "motor", "drill"}; !slices.Equal(Materials, want) || len(Recipes) != 5 {
		t.Errorf("got %v", Materials)
	}
}

// From raw materials alone, what a printer makes goes through the stock to the next one, up to a drill.
func TestADrillFromRawMaterials(t *testing.T) {
	world := informed(shop(t, 1, factory...))
	world.Stock = kept(map[Material]int{IronOre: 32, Coal: 32, Ice: 32, CopperOre: 32, Lithium: 32})
	if len(world.Printers) != 5 {
		t.Fatalf("%d printers", len(world.Printers))
	}
	var in Input
	for i, p := range world.Printers {
		in.Orders = append(in.Orders, sets(RecipeKinds[i], p.At).Orders...)
	}
	world, _ = Step(world, in)
	start := world.Tick
	world, _ = lived(t, world, 3000, func(w World) bool { return w.Stock[9] == 4 }) // each tick is checked, see checkCubes
	t.Logf("4 drills in %d ticks, stock %v", world.Tick-start, world.Stock)
}

func TestARecipeNeedsItsSoftware(t *testing.T) {
	world := shop(t, 1, aReserve, aPrinter)
	if !slices.Equal(world.Software, []RecipeKind{SteelRecipe}) {
		t.Fatalf("got %v", world.Software)
	}
	for _, kind := range RecipeKinds {
		if next, told := Step(world, sets(kind, aPrinter.At)); (len(only(told, RecipeSet)) == 1) != (kind == SteelRecipe) || (next.Printers[0].Recipe == kind) != (kind == SteelRecipe) {
			t.Errorf("%s: %+v", kind, told)
		}
		if next, _ := Step(informed(world), sets(kind, aPrinter.At)); next.Printers[0].Recipe != kind {
			t.Errorf("%s: not with its software", kind)
		}
	}
}

func TestTheForgottenWorlds(t *testing.T) {
	want := map[System]map[Planet]RecipeKind{HD110067: {PlanetD: PlasticRecipe, PlanetG: MotorRecipe}, HD136352: {PlanetC: BatteryRecipe, PlanetD: DrillRecipe}}
	for _, system := range Systems {
		for _, p := range system.Planets() {
			software := want[system][p]
			if system.Forgotten(p) != (software != "") {
				t.Errorf("%s %s", system, p)
			}
			// Searched from the first ask to the software, by a capsule that comes back after a trip as long as any.
			world := besideForgotten(t, aCapsule)
			world.System, world.Voyage.To = system, p
			world, told := Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
			if (len(only(told, SearchAsked)) == 1) != (software != "") {
				t.Errorf("%s %s: %+v", system, p, told)
			}
			if software == "" {
				if world.Searching(world.Capsules[0]) != NothingToSearch || world.Capsules[0].Searches() {
					t.Errorf("%s %s: %+v", system, p, world.Capsules)
				}
				continue
			}
			left := world.Tick
			world, told = lived(t, world, 300, func(w World) bool { return w.Knows(software) })
			found := only(told, SoftwareFound)
			if len(found) != 1 || !reflect.DeepEqual(found[0], Event{Seq: found[0].Seq, Tick: left + TripLasts, Kind: SoftwareFound, Why: ByPlayer, By: player, At: aCapsule.At, Planet: p, System: system, Software: software}) {
				t.Errorf("%s %s: %+v", system, p, found)
			}
			if searched, others := world.Searched(); !reflect.DeepEqual(searched, []ForgottenWorld{{system, p, software}}) || others != 3 {
				t.Errorf("%s %s: %+v, %d", system, p, searched, others)
			}
			if world.Searching(world.Capsules[0]) != SearchDone {
				t.Errorf("%s %s: it may be searched again", system, p)
			}
		}
	}
}

func TestASearch(t *testing.T) {
	world := besideForgotten(t, aCapsule)
	world, told := Step(world, Input{Orders: []Order{searchOrder(aCapsule), searchOrder(aCapsule)}})
	if asked := only(told, SearchAsked); len(asked) != 1 || asked[0].By != player || asked[0].Why != ByPlayer || asked[0].Planet != PlanetD || asked[0].At != aCapsule.At {
		t.Fatalf("got %+v", told)
	}
	start, states, stock := world.Capsules[0].Left, map[Gathering]int{}, slices.Clone(world.Stock)
	for world.Capsules[0].Searches() {
		c := world.Capsules[0]
		states[world.Gathering(c)]++
		if c.Loaded(world.Tick) != 0 || world.Searching(c) != SearchGoes || world.Knows(PlasticRecipe) {
			t.Fatalf("tick %d: %+v", world.Tick, c)
		}
		next, _ := Step(world, Input{})
		checkWorks(t, world, next)
		world = next
	}
	if world.Tick-start != TripLasts || !reflect.DeepEqual(states, map[Gathering]int{Goes: 60, Explores: 120, ComesBack: 60}) || !slices.Equal(world.Stock, stock) {
		t.Errorf("%d ticks, %v, %v", world.Tick-start, states, world.Stock)
	}
	// Then it gathers as before.
	if c := world.Capsules[0]; !world.Knows(PlasticRecipe) || c.Search.Asked || c.Of != Lithium || !c.Away() {
		t.Errorf("got %+v", c)
	}
}

// The ark never searches alone, however long it stays.
func TestNobodySearchesAlone(t *testing.T) {
	world := besideForgotten(t, aCapsule)
	world, told := live(world, Mooring, alone)
	if len(world.Software) != 1 || len(only(told, SearchAsked)) != 0 || len(only(told, CapsuleBack)) < 10 {
		t.Errorf("got %v", world.Software)
	}
}

func TestASearchWaitsForTheNextTrip(t *testing.T) {
	// Asked while it gathers, it comes back with its cubes, is emptied, then searches.
	world := besideForgotten(t, aCapsule)
	world, _ = live(world, 100, alone)
	world, _ = Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
	if c := world.Capsules[0]; c.Searches() || !c.Search.Asked || world.Gathering(c) != Loads {
		t.Fatalf("got %+v", c)
	}
	world, told := lived(t, world, 1000, func(w World) bool { return w.Knows(PlasticRecipe) })
	if back := only(told, CapsuleBack); len(back) != 1 || back[0].Cubes != CapsuleCubes {
		t.Errorf("got %+v", back)
	}
	// Stopped, it goes for this trip, then stays again.
	world = besideForgotten(t, aCapsule)
	world.Capsules[0].Stopped = true
	world, _ = Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
	if !world.Capsules[0].Searches() || !world.Capsules[0].Stopped {
		t.Fatalf("got %+v", world.Capsules[0])
	}
	world, _ = lived(t, world, 1000, func(w World) bool { return w.Knows(PlasticRecipe) })
	world, _ = live(world, 500, alone)
	if c := world.Capsules[0]; c != (CapsuleAt{At: aCapsule.At, Stopped: true}) || world.Gathering(c) != Halted {
		t.Errorf("got %+v", c)
	}
}

func TestASearchCutShort(t *testing.T) {
	for away, finds := range map[int64]bool{30: false, 120: false, 179: false, 180: true, 200: true} {
		world := besideForgotten(t, aCapsule)
		world, _ = Step(world, Input{Orders: []Order{choose(world, PlanetF), searchOrder(aCapsule)}})
		world, _ = live(world, int(away)-1, alone)
		world, _ = Step(world, Input{Orders: []Order{leaveNow(world)}})
		if can := world.Searching(world.Capsules[0]); (can == SearchReady) == finds {
			t.Errorf("after %d ticks: %s", away, can)
		}
		stays := world
		world, told := lived(t, world, 100, World.UnderWay)
		if world.Knows(PlasticRecipe) != finds || len(only(told, SoftwareFound)) != map[bool]int{true: 1}[finds] {
			t.Errorf("after %d ticks: %v", away, world.Software)
		}
		if back := only(told, CapsuleBack); !finds && (len(back) != 1 || back[0].Why != ByRecall || back[0].Cubes != 0 || back[0].Material != "") || finds && len(back) != 0 {
			t.Errorf("after %d ticks: %+v", away, back)
		}
		if finds {
			continue
		}
		// The departure is called off, and the same one is asked again while it comes back: it goes again.
		stays, _ = Step(stays, Input{Orders: []Order{{Kind: DropCourse, By: player, Stop: stays.Stop()}, searchOrder(aCapsule)}})
		if stays, _ = lived(t, stays, 400, func(w World) bool { return w.Knows(PlasticRecipe) }); stays.UnderWay() {
			t.Errorf("after %d ticks: it left", away)
		}
	}
}

func TestOneCapsuleSearchesAtATime(t *testing.T) {
	other := Thing{Capsule, Cell{15, 6}, NoWay}
	world := besideForgotten(t, aCapsule, other)
	world, told := Step(world, Input{Orders: []Order{searchOrder(aCapsule), searchOrder(other)}})
	if len(only(told, SearchAsked)) != 1 || world.Searching(world.Capsules[1]) != SearchByOther || world.Capsules[1].Searches() || !world.Capsules[1].Away() {
		t.Errorf("got %+v, %s, %+v", world.Capsules, world.Searching(world.Capsules[1]), only(told, SearchAsked))
	}
	// The one that searches is to be taken away: it is cut short, and the other may go.
	target := sketched(t, FirstDeck(), puts(aReserve, other)...)
	world, _ = live(world, 50, alone)
	world, _ = orderMarks(world, target, padOf(other))
	if c := world.Capsules[0]; c.Search.Asked || world.Searching(c) != SearchLeaves || world.Searching(world.Capsules[1]) != SearchReady {
		t.Fatalf("got %+v", world.Capsules)
	}
	if _, told := Step(world, Input{Orders: []Order{searchOrder(aCapsule)}}); len(only(told, SearchAsked)) != 0 {
		t.Error("one to be taken away takes a search")
	}
	world, _ = Step(world, Input{Orders: []Order{searchOrder(other)}})
	lived(t, world, 1000, func(w World) bool { return w.Knows(PlasticRecipe) })
	// Taken away on its way back with the software, it still brings it.
	world = besideForgotten(t, aCapsule, other)
	world, _ = Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
	world, _ = live(world, 190, alone)
	world, _ = orderMarks(world, target, padOf(other))
	lived(t, world, 60, func(w World) bool { return w.Knows(PlasticRecipe) })
	// Asked for and not begun, a search goes with its capsule.
	world = besideForgotten(t, aCapsule, other)
	world, _ = Step(world, Input{})
	world, _ = Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
	if world, _ = orderMarks(world, target, padOf(other)); world.Capsules[0].Search.Asked {
		t.Errorf("got %+v", world.Capsules[0])
	}
}

// The ark leaves by itself, at once or by a jump: a search that did not begin is dropped.
func TestASearchNotBegunIsDropped(t *testing.T) {
	late := func() World {
		world := besideForgotten(t, aCapsule)
		world.Tick = world.Departs() - TripLasts
		world, told := Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
		if c := world.Capsules[0]; len(only(told, SearchAsked)) != 1 || world.Gathering(c) != TooLate || world.Searching(c) != SearchGoes {
			t.Fatalf("it waits: %+v", c)
		}
		return world
	}
	for name, order := range map[string]func(World) []Order{
		"by itself": func(World) []Order { return nil },
		"at once": func(w World) []Order {
			return []Order{choose(w, PlanetG), {Kind: LeaveNow, By: player, Planet: PlanetG, Stop: w.Stop()}}
		},
		"by a jump": func(w World) []Order { return []Order{jump(w)} },
	} {
		world := late()
		world, _ = Step(world, Input{Orders: order(world)})
		world, _ = lived(t, world, 300, func(w World) bool { return w.UnderWay() || w.Between() })
		if world.Capsules[0].Search.Asked || world.Searching(world.Capsules[0]) != NothingToSearch {
			t.Errorf("%s: %+v", name, world.Capsules[0])
		}
		if _, told := Step(world, Input{Orders: []Order{searchOrder(aCapsule)}}); len(only(told, SearchAsked)) != 0 {
			t.Errorf("%s: asked on the way", name)
		}
	}
}

func TestWhatIsListed(t *testing.T) {
	world, _ := NewWorld(1) // beside planet b, which holds copper ore too
	list := func(w World, want ...Material) {
		t.Helper()
		if got := w.Listed(); !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
	list(world, IronOre, Coal, CopperOre, Steel)
	world.Voyage.To = PlanetC
	list(world, IronOre, Coal, Ice, Steel)
	gone := world
	gone.Voyage.Arrives = gone.Tick + 10
	list(gone, IronOre, Coal, Steel) // nothing can be gathered on the way
	gone.Software = []RecipeKind{SteelRecipe, DrillRecipe, PlasticRecipe}
	list(gone, IronOre, Coal, Steel, Plastic, Drill)
	list(informed(gone), IronOre, Coal, Steel, Plastic, Battery, Motor, Drill)
	// Once aboard, it stays, even when there is none left.
	world = port(t, 1, aReserve, aCapsule)
	world, _ = lived(t, world, 400, func(w World) bool { return len(w.Had) == 3 })
	world.Capsules, world.Stock = nil, FirstStock()
	world.Voyage.To = PlanetC
	list(world, IronOre, Coal, CopperOre, Ice, Steel)
}

func TestASearchIsSavedWhole(t *testing.T) {
	world := besideForgotten(t, aCapsule)
	world, _ = Step(world, Input{Orders: []Order{searchOrder(aCapsule)}})
	world, _ = live(world, 100, alone)
	raw, _ := json.Marshal(world)
	var read World
	if err := json.Unmarshal(raw, &read); err != nil || !reflect.DeepEqual(read, world) || !read.Capsules[0].Searches() {
		t.Fatalf("it is another one: %v", err)
	}
	one, _ := live(world, 1000, alone)
	other, _ := live(read, 1000, alone)
	if !reflect.DeepEqual(one, other) || !one.Knows(PlasticRecipe) {
		t.Error("it lives another way")
	}
	if after, _ := json.Marshal(world); string(after) != string(raw) {
		t.Error("the world given was written in")
	}
}

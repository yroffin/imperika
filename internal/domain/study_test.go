package domain

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func goal(of Technology) Order   { return Order{Kind: ChooseGoal, By: player, Technology: of} }
func studies(at Thing) Order     { return Order{Kind: SetStudy, By: player, At: at.At} }
func orders(some ...Order) Input { return Input{Orders: some} }
func idOf(t Technology) string   { return lore.Technologies[t].ID }
func knows(t Technology) func(World) bool {
	return func(w World) bool { return w.Knows(t) }
}

// school is a shop with some printers that study, and a lot of all.
func school(t *testing.T, of Technology, printers ...Thing) World {
	t.Helper()
	world := shop(t, 1, append([]Thing{aReserve}, printers...)...)
	world.Stock = make(Stock, len(lore.Materials))
	for m := range world.Stock[1:] {
		world.Stock[m+1] = 1000
	}
	in := orders(goal(of))
	for _, p := range printers {
		in.Orders = append(in.Orders, studies(p))
	}
	world, _ = Step(world, in)
	return world
}

func TestWhatTheFirstFileHas(t *testing.T) {
	if len(lore.Materials) != 1+10 || len(lore.Recipes) != 1+5 || len(lore.Technologies) != 1+11 {
		t.Fatalf("%d materials, %d recipes, %d technologies", len(lore.Materials)-1, len(lore.Recipes)-1, len(lore.Technologies)-1)
	}
	if r := lore.Recipes[DrillRecipe]; !slices.Equal(r.Takes, []Material{Plastic, Battery, Motor}) || r.Gives != Drill || r.Minutes != 60 || r.From != software(DrillRecipe) {
		t.Errorf("got %+v", r)
	}
	for of, want := range map[Technology]struct {
		needs   []Technology
		takes   []Material
		trials  int
		changes [numbers]int
	}{
		Tools:            {[]Technology{software(SteelRecipe)}, []Material{Steel, Coal}, 16, [numbers]int{20, 10}},
		Hold:             {[]Technology{Tools}, []Material{Steel, CopperOre}, 16, [numbers]int{CapsuleCubes: 24}},
		FastPrinting:     {[]Technology{plastic, software(MotorRecipe)}, []Material{Plastic, Motor}, 24, [numbers]int{RecipeSpeedPercent: 150}},
		ElectricCapsules: {[]Technology{Hold, software(BatteryRecipe)}, []Material{Battery, Steel}, 24, [numbers]int{CapsuleWayMinutes: 30}},
		QuickRecharge:    {[]Technology{software(BatteryRecipe), software(MotorRecipe)}, []Material{Battery, Motor}, 24, [numbers]int{JumpRestHours: 6}},
		PowerWorks:       {[]Technology{Tools, software(DrillRecipe)}, []Material{Drill, Steel}, 16, [numbers]int{10, 5}},
	} {
		got := lore.Technologies[of]
		if got.From != FromStudy || !slices.Equal(got.Needs, want.needs) || !slices.Equal(got.Takes, want.takes) || got.Trials != want.trials || got.Changes != want.changes {
			t.Errorf("got %+v", got)
		}
	}
	// None is left of one of its needs, and what is below holds the needs of the needs.
	for i, kind := range lore.Technologies[1:] {
		for _, need := range kind.Needs {
			if lore.Technologies[need].Column >= kind.Column {
				t.Errorf("%s is not after %s", kind.ID, idOf(need))
			}
			for _, below := range lore.Technologies[need].Way {
				if !slices.Contains(kind.Way, below) {
					t.Errorf("%s does not have %s below it", kind.ID, idOf(below))
				}
			}
		}
		if !slices.Contains(kind.Way, Technology(i+1)) || !slices.IsSorted(kind.Way) {
			t.Errorf("%s: %v", kind.ID, kind.Way)
		}
	}
	mustBe(t, "the last column", lore.Technologies[ElectricCapsules].Column, 3)
}

// Each mistake is told, with where it is.
func TestAFileWithAMistake(t *testing.T) {
	type path = []any
	for name, c := range map[string]struct {
		change func(*Written)
		what   string
		where  path
	}{
		"a material without id":        {func(f *Written) { f.Materials[2].ID = "" }, "the id is missing", path{"materials", 2}},
		"a material twice":             {func(f *Written) { f.Materials[2].ID = "coal" }, `"coal" is there twice`, path{"materials", 2, "id"}},
		"a material without name":      {func(f *Written) { f.Materials[2].Name = "" }, "has no name", path{"materials", 2}},
		"a colour by its name":         {func(f *Written) { f.Materials[2].Color = "red" }, "not a colour", path{"materials", 2, "color"}},
		"a colour too short":           {func(f *Written) { f.Materials[2].Color = "#abc" }, "not a colour", path{"materials", 2, "color"}},
		"a colour of other letters":    {func(f *Written) { f.Materials[2].Color = "#abcdeg" }, "not a colour", path{"materials", 2, "color"}},
		"fewer than none at the start": {func(f *Written) { f.Materials[2].Start = -1 }, "under 0", path{"materials", 2, "start"}},
		"what a planet holds is gone":  {func(f *Written) { f.Materials[4].ID = "snow" }, `"c" holds "ice", which is not a material`, path{"systems", 0, "planets", 1, "holds", 1}},
		"what a planet holds is made":  {func(f *Written) { f.Materials[4].Raw = false }, `"c" holds "ice", which is not raw`, path{"systems", 0, "planets", 1, "holds", 1}},
		"a recipe twice":               {func(f *Written) { f.Recipes[1].ID = "steel" }, "is there twice", path{"recipes", 1, "id"}},
		"a recipe from nothing":        {func(f *Written) { f.Recipes[1].Takes = nil }, "from 1 to 4", path{"recipes", 1, "takes"}},
		"a recipe from five":           {func(f *Written) { f.Recipes[1].Takes = slices.Repeat([]string{"coal"}, 5) }, "from 1 to 4", path{"recipes", 1, "takes"}},
		"a recipe from what is not":    {func(f *Written) { f.Recipes[1].Takes[1] = "water" }, `no material "water"`, path{"recipes", 1, "takes", 1}},
		"a recipe for what is not":     {func(f *Written) { f.Recipes[1].Gives = "" }, `no material ""`, path{"recipes", 1, "gives"}},
		"a recipe at once":             {func(f *Written) { f.Recipes[1].Minutes = 0 }, "under 1", path{"recipes", 1, "minutes"}},
		"a recipe that nothing gives":  {func(f *Written) { f.Technologies[1].Recipe = "" }, `no technology gives the recipe "plastic"`, path{"recipes", 1}},
		"a recipe given by two":        {func(f *Written) { f.Technologies[5].Recipe = "steel" }, `"steel" is given twice`, path{"technologies", 5, "recipe"}},
		"a recipe that is not":         {func(f *Written) { f.Technologies[5].Recipe = "bread" }, `no recipe "bread"`, path{"technologies", 5, "recipe"}},
		"a technology twice":           {func(f *Written) { f.Technologies[5].ID = "steel" }, "is there twice", path{"technologies", 5, "id"}},
		"from elsewhere":               {func(f *Written) { f.Technologies[5].From = "bought" }, `from is "bought"`, path{"technologies", 5, "from"}},
		"found nowhere":                {func(f *Written) { f.Technologies[1].World = nil }, "has its world", path{"technologies", 1, "world"}},
		"studied on a world":           {func(f *Written) { f.Technologies[5].World = &WrittenSite{"hd110067", "b"} }, "has its world", path{"technologies", 5, "world"}},
		"studied without trials":       {func(f *Written) { f.Technologies[5].Study = nil }, "tells its trials", path{"technologies", 5, "study"}},
		"found and studied":            {func(f *Written) { f.Technologies[1].Study = f.Technologies[5].Study }, "tells its trials", path{"technologies", 1, "study"}},
		"words of nobody":              {func(f *Written) { f.Technologies[5].Words = "Bonjour" }, "words", path{"technologies", 5, "words"}},
		"a system that is not":         {func(f *Written) { f.Technologies[1].World.System = "sol" }, `no planet "d" in "sol"`, path{"technologies", 1, "world"}},
		"a planet of the other system": {func(f *Written) { f.Technologies[4].World.Planet = "g" }, `no planet "g" in "hd136352"`, path{"technologies", 4, "world"}},
		"a world with two software":    {func(f *Written) { *f.Technologies[3].World = *f.Technologies[1].World }, "already has a software", path{"technologies", 3, "world"}},
		"a trial of nothing":           {func(f *Written) { f.Technologies[5].Study.Takes = nil }, "from 1 to 4", path{"technologies", 5, "study", "takes"}},
		"a trial of what is not":       {func(f *Written) { f.Technologies[5].Study.Takes[1] = "water" }, `no material "water"`, path{"technologies", 5, "study", "takes", 1}},
		"no trial":                     {func(f *Written) { f.Technologies[5].Study.Trials = 0 }, "under 1", path{"technologies", 5, "study", "trials"}},
		"a number under 1":             {func(f *Written) { f.Technologies[6].Changes["capsule_cubes"] = 0 }, "cannot be 0", path{"technologies", 6, "changes", "capsule_cubes"}},
		"a way too long":               {func(f *Written) { f.Technologies[8].Changes["capsule_way_minutes"] = 61 }, "cannot be 61", path{"technologies", 8, "changes", "capsule_way_minutes"}},
		"a link to nothing":            {func(f *Written) { f.Graph[2].To = "wheel" }, `no technology "wheel"`, path{"graph", 2, "to"}},
		"a link from nothing":          {func(f *Written) { f.Graph[1].Needs[1] = "wheel" }, `no technology "wheel"`, path{"graph", 1, "needs", 1}},
		"needs told twice":             {func(f *Written) { f.Graph[2].To = "drill" }, "twice", path{"graph", 2, "to"}},
		"a need twice":                 {func(f *Written) { f.Graph[1].Needs[1] = "plastic" }, "twice", path{"graph", 1, "needs", 1}},
		"a loop of one":                {func(f *Written) { f.Graph[3].Needs = []string{"hold"} }, "a loop: hold builds on hold", path{"graph", 3}},
		"a loop of three": {func(f *Written) { f.Graph[2].Needs = append(f.Graph[2].Needs, "electric_capsules") },
			"a loop: tools builds on electric_capsules builds on hold builds on tools", path{"graph", 2}},
		"a study before what it takes": {func(f *Written) { f.Technologies[5].Study.Takes[1] = "battery" }, `"battery" cannot be gathered nor made`, path{"technologies", 5, "study", "takes", 1}},
		"a study of what it gives itself": {func(f *Written) {
			f.Technologies[1].Recipe, f.Technologies[7].Recipe = "", "plastic" // fast printing takes plastic
		}, `"plastic" cannot be gathered nor made once all that "fast_printing"`, path{"technologies", 7, "study", "takes", 0}},
		// A drill needs a motor, whose software is no longer below it.
		"a study of what its needs cannot make": {func(f *Written) { f.Graph[1].Needs = []string{"plastic", "battery"} }, `"drill" cannot be gathered nor made`, path{"technologies", 10, "study", "takes", 0}},
	} {
		from := written()
		c.change(&from)
		_, err := NewLore(from, "", writtenSystems())
		var mistake Mistake
		if !errors.As(err, &mistake) || !strings.Contains(mistake.What, c.what) || !reflect.DeepEqual(mistake.Where, c.where) {
			t.Errorf("%s: %v, at %v", name, err, mistake.Where)
		}
	}
	// What the ark knows from the start may be taken without a link.
	from := written()
	from.Graph = slices.DeleteFunc(from.Graph, func(link struct {
		To    string
		Needs []string
	}) bool {
		return link.To == "tools"
	})
	if _, err := NewLore(from, "", writtenSystems()); err != nil {
		t.Error(err)
	}
}

// Several technologies change the same number: the last of the file wins, whatever came first.
func TestTheNumbersOfWhatIsKnown(t *testing.T) {
	world, _ := newWorld(1)
	for i, want := range []struct {
		known  []Technology
		number Number
		is     int
	}{
		{nil, WallMakeMinutes, 30}, {nil, WallAwayMinutes, 15}, {nil, CapsuleCubes, 16}, {nil, CapsuleWayMinutes, 60}, {nil, RecipeSpeedPercent, 100}, {nil, JumpRestHours, 12},
		{[]Technology{Tools}, WallMakeMinutes, 20}, {[]Technology{Tools}, WallAwayMinutes, 10}, {[]Technology{PowerWorks, Tools}, WallMakeMinutes, 10}, {[]Technology{Tools, PowerWorks}, WallAwayMinutes, 5},
		{[]Technology{Hold}, CapsuleCubes, 24}, {[]Technology{ElectricCapsules}, CapsuleWayMinutes, 30}, {[]Technology{FastPrinting}, RecipeSpeedPercent, 150}, {[]Technology{QuickRecharge}, JumpRestHours, 6},
	} {
		w := learned(world, want.known...)
		if got := w.Number(want.number); got != want.is {
			t.Errorf("%d: got %d, want %d", i, got, want.is)
		}
	}
	// A time goes up to the next minute.
	fast := learned(world, FastPrinting)
	for r, minutes := range map[RecipeKind]int{SteelRecipe: 20, MotorRecipe: 30, DrillRecipe: 40} {
		mustBe(t, lore.Recipes[r].ID, fast.Lasts(r), minutes)
	}
	from := written()
	from.Technologies[FastPrinting-1].Changes["recipe_speed_percent"] = 70
	fast.Lore, _ = NewLore(from, "", writtenSystems())
	mustBe(t, "30 min at 70 %", fast.Lasts(SteelRecipe), 43)
}

func TestTheNumbersBeforeAndAfter(t *testing.T) {
	world, _ := newWorld(1)
	all := learned(informed(world), Tools, Hold, FastPrinting, ElectricCapsules, QuickRecharge, PowerWorks)
	for i, c := range []struct {
		world         World
		of            Technology
		number        Number
		without, with int
	}{
		{world, Tools, WallMakeMinutes, 30, 20}, {world, PowerWorks, WallMakeMinutes, 30, 10}, {learned(world, Tools), PowerWorks, WallMakeMinutes, 20, 10},
		{learned(world, Tools), Tools, WallMakeMinutes, 30, 20}, {all, Tools, WallMakeMinutes, 30, 20}, {all, PowerWorks, WallMakeMinutes, 20, 10}, {all, Hold, CapsuleCubes, 16, 24},
	} {
		if without, with := c.world.Effect(c.of, c.number); without != c.without || with != c.with {
			t.Errorf("%d: from %d to %d", i, without, with)
		}
	}
	if len(all.Known) != 11 || len(world.Known) != 1 {
		t.Error("the world was changed")
	}
}

// Each number is followed by the rule that reads it.
func TestWhatATechnologyChanges(t *testing.T) {
	// A wall comes in 20 ticks and goes in 10, then in 10 and 5.
	for _, c := range []struct {
		known      []Technology
		make, away int
	}{{[]Technology{Tools}, 20, 10}, {[]Technology{Tools, PowerWorks}, 10, 5}} {
		for was, is := range map[Place]Place{Wall: Door, Door: Wall} {
			site := Cell{39, 10}
			w := learned(quiet(Person{Who: Who{Robot: 1}, Room: Dormitory}), c.known...)
			w.Deck = w.Deck.with(site, was).with(Cell{39, 12}, Door)
			w.Target = w.Deck.with(site, is)
			w.Crew[0].At, w.Crew[0].Left = Cell{38, 10}, 1
			got := map[Place]int{}
			for w.Deck.Under(site) != is && w.Tick < 200 {
				w, _ = Step(w, Input{})
				got[w.Deck.Under(site)]++
			}
			if got[was] != c.away || got[Corridor] != c.make {
				t.Errorf("from %s to %s: %v", was, is, got)
			}
		}
	}
	// A capsule brings 24 cubes, loaded in the same 2 hours, and goes in half the time.
	for _, c := range []struct {
		known     []Technology
		way, hold int
	}{{[]Technology{Hold}, 60, 24}, {[]Technology{ElectricCapsules}, 30, 16}, {[]Technology{Hold, ElectricCapsules}, 30, 24}} {
		world := port(t, 1, aReserve, aCapsule)
		world.Capsules[0] = CapsuleAt{At: aCapsule.At}
		world, _ = Step(learned(world, c.known...), Input{})
		left := world.Tick
		world, told := lived(t, world, 300, func(w World) bool { return !w.Capsules[0].Away() })
		back := only(told, CapsuleBack)
		if len(back) != 1 || back[0].Cubes != c.hold || back[0].Tick != left+int64(2*c.way+Loading) {
			t.Errorf("left at %d: %+v", left, back)
		}
		// Called back, it is there in the time that it took to go, and at most in the one of its way.
		away := CapsuleAt{To: PlanetB, Of: Coal, Turns: int64(c.way + Loading), Way: int64(c.way), Hold: c.hold}
		mustBe(t, "called back at once", away.recalled(10).Back(), 20)
		mustBe(t, "called back later", away.recalled(int64(c.way+60)).Back(), int64(2*c.way+60))
		mustBe(t, "with half of its cubes", away.recalled(int64(c.way+60)).Loaded(1000), c.hold/2)
		// It may leave as long as it is back before the ark goes.
		trip := int64(2*c.way + Loading)
		for wait, goes := range map[int64]bool{trip + 1: true, trip: false} {
			world.Capsules = []CapsuleAt{{At: aCapsule.At}}
			world.Tick = world.Departs() - wait - 1
			if next, _ := Step(world, Input{}); next.Capsules[0].Away() != goes {
				t.Errorf("%d ticks before: %+v", wait, next.Capsules[0])
			}
		}
	}
	// The engines rest for 6 hours.
	world := learned(sailing(1), QuickRecharge)
	world, _ = ordered(world, jump(world))
	for world.Held() {
		world, _ = Step(world, Input{})
	}
	mustBe(t, "the rest", world.Ready-world.Tick, 6*TicksPerHour)
	// A cube of steel takes 20 ticks.
	world = school(t, 0, aPrinter)
	world, _ = Step(learned(world, FastPrinting), sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 200, func(w World) bool { return w.Printers[0].Making != 0 })
	mustBe(t, "the cube", world.Printers[0].Ends-world.Tick, 20)
}

// What is under way when a technology becomes known ends as it began, and the next one is quicker.
func TestWhatIsUnderWayEndsAsItBegan(t *testing.T) {
	world := port(t, 1, aReserve, aCapsule, aPrinter)
	world.Stock = kept(map[Material]int{IronOre: 100, Coal: 100})
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 200, func(w World) bool { return w.Printers[0].Making != 0 && w.Capsules[0].Away() })
	ends, back := world.Printers[0].Ends, world.Capsules[0].Back()
	world = learned(world, Tools, Hold, FastPrinting, ElectricCapsules, QuickRecharge)
	mustBe(t, "the cube", world.Printers[0].Ends, ends)
	mustBe(t, "the trip", world.Capsules[0].Back(), back)
	world, told := lived(t, world, 400, func(w World) bool { return w.Tick == back })
	if got := only(told, CapsuleBack); len(got) != 1 || got[0].Cubes != 16 {
		t.Errorf("got %+v", got)
	}
	mustBe(t, "it has what it brought", world.Capsules[0].Hold, 16)
	world, _ = lived(t, world, 400, func(w World) bool { return w.Capsules[0].Away() })
	if c := world.Capsules[0]; c.Hold != 24 || c.Way != 30 || c.Back()-c.Left != 180 {
		t.Errorf("got %+v", c)
	}
	// A search keeps its way too, and a rest of the engines its end.
	world = besideForgotten(t, aCapsule)
	world, _ = Step(world, orders(searchOrder(aCapsule)))
	left := world.Tick
	world = learned(world, ElectricCapsules, QuickRecharge)
	world.Ready = 5000
	world, _ = lived(t, world, 400, knows(plastic))
	if world.Tick != left+firstTrip || world.Ready != 5000 {
		t.Errorf("back at %d, ready at %d", world.Tick, world.Ready)
	}
}

// From a goal far in the graph to its end: what is below comes first, in the order of the file.
func TestTheArkWorksTowardsAGoal(t *testing.T) {
	world := school(t, ElectricCapsules, aPrinter)
	if world.Goal != ElectricCapsules || world.Studied() != Tools || !world.Misses() {
		t.Fatalf("got %d, studies %d", world.Goal, world.Studied())
	}
	start := world.Tick
	world, told := lived(t, world, 2000, knows(Hold))
	var studied []string
	for _, e := range only(told, TechnologyStudied) {
		studied = append(studied, e.Technology)
		if e.Why != ByStudy || e.By != "" {
			t.Errorf("got %+v", e)
		}
	}
	if !slices.Equal(studied, []string{"tools", "hold"}) || world.Tick-start < 32*TrialLasts || world.Tick-start > 32*TrialLasts+200 {
		t.Errorf("in %d ticks: %v", world.Tick-start, studied)
	}
	if began := only(told, PrinterBegan); len(began) != 2 || began[0].Technology != "tools" || began[1].Technology != "hold" || began[0].Recipe != "" {
		t.Errorf("told once for each: %+v", began)
	}
	if world.Stock[Steel]+world.Printers[0].Inputs[0].Cubes > 1000-32 || world.Trials != nil && len(world.Trials) != 0 {
		t.Errorf("stock %v, trials %v", world.Stock, world.Trials)
	}
	// The rest needs the software for batteries: it waits, says it once, and goes on by itself.
	if does, _ := world.Printing(world.Printers[0]); does != NoSoftware || world.Goal != ElectricCapsules || world.Studied() != 0 {
		t.Fatalf("it is %s", does)
	}
	waited, told := lived(t, world, 2000, func(w World) bool { return w.Tick == world.Tick+1500 })
	if stopped := only(told, PrinterStopped); len(stopped) != 1 || stopped[0].Why != BySoftware || stopped[0].Technology != "electric_capsules" || stopped[0].At != aPrinter.At {
		t.Errorf("got %+v", stopped)
	}
	if waited.Printers[0].Inputs != ([ThingWide]Pile{}) || waited.Stock[CopperOre] != 1000-16 {
		t.Errorf("what is no longer wanted goes back: %+v, %v", waited.Printers[0], waited.Stock)
	}
	found := turn{World: waited, studied: waited.Studied()}
	found.know(software(BatteryRecipe))
	world, told = lived(t, found.World, 2000, knows(ElectricCapsules))
	if len(only(told, PrinterBegan)) != 1 || world.Goal != 0 {
		t.Errorf("got %+v, goal %d", told, world.Goal)
	}
	if does, _ := world.Printing(world.Printers[0]); does != NoGoal {
		t.Errorf("it is %s", does)
	}
	quiet, told := lived(t, world, 2000, func(w World) bool { return w.Tick == world.Tick+500 })
	if len(only(told, PrinterStopped)) != 0 || quiet.Printers[0].Stopped {
		t.Error("without a goal, there is nothing to tell")
	}
}

func TestAGoalForNothing(t *testing.T) {
	world, _ := newWorld(1)
	world = learned(world, Tools)
	for name, order := range map[string]Order{
		"a found one": goal(plastic), "a known one": goal(Tools), "the first one": goal(software(SteelRecipe)), "none": goal(0), "unknown": goal(lore.Technology("wheel")),
		"too far": goal(99), "no goal to drop": {Kind: DropGoal, By: player},
	} {
		if next, told := Step(world, orders(order)); next.Goal != 0 || len(only(told, GoalChosen))+len(only(told, GoalDropped)) != 0 {
			t.Errorf("%s: goal %d, %+v", name, next.Goal, told)
		}
	}
	// The last one wins, the same again is not told, and it stays when the players leave.
	next, told := Step(world, Input{Watched: true, Orders: []Order{goal(Hold), goal(Hold), {Kind: ChooseGoal, By: "q@example.com", Technology: PowerWorks}}})
	if chosen := only(told, GoalChosen); len(chosen) != 2 || chosen[0].Technology != "hold" || chosen[0].By != player || chosen[1].Technology != "power_works" || chosen[1].By != "q@example.com" || chosen[1].Why != ByPlayer {
		t.Errorf("got %+v", chosen)
	}
	next, _ = live(next, TicksPerDay, alone)
	mustBe(t, "the goal", next.Goal, PowerWorks)
	next, told = Step(next, orders(Order{Kind: DropGoal, By: player}))
	if dropped := only(told, GoalDropped); next.Goal != 0 || len(dropped) != 1 || dropped[0].Technology != "power_works" || dropped[0].By != player {
		t.Errorf("got %+v", dropped)
	}
	// The ark never chooses one alone, whatever its printers may do.
	idle := school(t, 0, aPrinter)
	idle, told = live(idle, TicksPerDay, alone)
	if idle.Goal != 0 || len(idle.Known) != 1 || len(only(told, PrinterBegan)) != 0 {
		t.Errorf("got %+v", idle.Known)
	}
}

// One found without what is below it can be used for nothing, and nobody waits for it: the rest is studied meanwhile.
func TestAStudyWaitsForAllThatIsBelow(t *testing.T) {
	world, _ := newWorld(1)
	world = learned(world, Tools, software(DrillRecipe), plastic, software(BatteryRecipe)) // but not the one for motors
	mustBe(t, "a drill without motors", world.Standing(PowerWorks), NotYet)
	mustBe(t, "the hold", world.Standing(Hold), WithinReach)
	world.Goal = PowerWorks
	mustBe(t, "nothing to study", world.Studied(), 0)
	world = learned(world, software(MotorRecipe))
	mustBe(t, "with motors", world.Standing(PowerWorks), IsStudied)
	mustBe(t, "a found one", world.Standing(plastic), IsKnown)
	mustBe(t, "the last one", world.Standing(ElectricCapsules), NotYet)
}

// Several printers study the same thing, no trial begins beyond the number needed, and each takes its cubes for good.
func TestSeveralPrintersStudyAtOnce(t *testing.T) {
	printers := []Thing{{Printer, Cell{8, 10}, Starboard}, {Printer, Cell{16, 10}, Starboard}, {Printer, Cell{24, 10}, Starboard}, {Printer, Cell{48, 10}, Starboard}, {Printer, Cell{56, 10}, Starboard}}
	world := school(t, Tools, printers...)
	start, last := world.Tick, 0
	total := func(w World) int {
		stock, inside, capsules, robots := w.Aboard(Steel)
		return stock + inside + capsules + robots
	}
	world, _ = lived(t, world, 2000, func(w World) bool {
		if w.Knows(Tools) {
			return true
		}
		if made := w.Made(Tools) + w.trying(Tools); made > 16 {
			t.Fatalf("tick %d: %d trials", w.Tick, made)
		}
		if does, _ := w.Printing(w.Printers[0]); does == LastTrials {
			last++
		}
		if total(w) != 1000-w.Made(Tools) {
			t.Fatalf("tick %d: %d cubes left after %d trials", w.Tick, total(w), w.Made(Tools))
		}
		return false
	})
	t.Logf("16 trials by 5 printers in %d ticks, one of them waited %d for the last ones", world.Tick-start, last)
	if world.Tick-start > 4*TrialLasts+150 || total(world) != 1000-16 || last == 0 {
		t.Errorf("in %d ticks, %d cubes left", world.Tick-start, total(world))
	}
}

// Trials are kept with another goal and without any, count for what they were begun for, and what is no longer wanted goes back.
func TestTheTrialsAreKept(t *testing.T) {
	world := learned(school(t, 0, aPrinter), plastic, software(MotorRecipe))
	world, _ = Step(world, orders(goal(Tools)))
	world, _ = lived(t, world, 1000, func(w World) bool { return w.Made(Tools) == 3 && w.Printers[0].Trying == Tools })
	ends := world.Printers[0].Ends
	world, _ = Step(world, orders(goal(FastPrinting)))
	if p := world.Printers[0]; p.Trying != Tools || p.Ends != ends || world.Studied() != FastPrinting {
		t.Errorf("the one under way ends: %+v", p)
	}
	world, told := lived(t, world, 1000, func(w World) bool { return w.Made(FastPrinting) == 2 })
	if world.Made(Tools) != 4 || len(only(told, PrinterBegan)) != 1 {
		t.Errorf("got %+v", world.Trials)
	}
	if stock, printers, _, robots := world.Aboard(Coal); stock+printers+robots != 1000-4 || printers != 0 {
		t.Errorf("%d in the stock, %d in the printer", stock, printers)
	}
	world, _ = Step(world, orders(Order{Kind: DropGoal, By: player}))
	world, _ = lived(t, world, 500, func(w World) bool { return w.Printers[0].empty() })
	kept := world.Made(FastPrinting)
	world, _ = live(world, 500, alone)
	if world.Made(Tools) != 4 || world.Made(FastPrinting) != kept || kept != 3 {
		t.Errorf("got %+v", world.Trials)
	}
	world, _ = Step(world, orders(goal(Tools)))
	start := world.Tick
	world, _ = lived(t, world, 1000, knows(Tools))
	if took := world.Tick - start; took < 12*TrialLasts || took > 12*TrialLasts+100 {
		t.Errorf("12 trials in %d ticks", took)
	}
}

func TestAPrinterStudiesInsteadOfARecipe(t *testing.T) {
	world := school(t, 0, aPrinter)
	if p := world.Printers[0]; !p.Studies || p.Recipe != 0 {
		t.Fatalf("got %+v", p)
	}
	// It is set and taken away as a recipe, once told each time.
	for _, c := range []struct {
		order   Order
		kind    EventKind
		recipe  RecipeKind
		studies bool
	}{
		{studies(aPrinter), "", 0, true},
		{Order{Kind: SetRecipe, By: player, At: aPrinter.At}, StudyDropped, 0, false},
		{Order{Kind: SetRecipe, By: player, At: aPrinter.At}, "", 0, false},
		{studies(aPrinter), StudySet, 0, true},
		{Order{Kind: SetRecipe, By: player, At: aPrinter.At, Recipe: PlasticRecipe}, "", 0, true}, // not known
		{Order{Kind: SetRecipe, By: player, At: aPrinter.At, Recipe: SteelRecipe}, RecipeSet, SteelRecipe, false},
		{studies(aPrinter), StudySet, 0, true},
		{studies(aReserve), "", 0, true},
	} {
		var told []Event
		world, told = Step(world, orders(c.order))
		told = slices.DeleteFunc(told, func(e Event) bool { return !e.Kind.AboutThing() })
		if p := world.Printers[0]; p.Recipe != c.recipe || p.Studies != c.studies || len(told) != map[bool]int{true: 1}[c.kind != ""] || len(told) == 1 && (told[0].Kind != c.kind || told[0].By != player || told[0].At != aPrinter.At) {
			t.Errorf("%+v: %+v, %+v", c.order, p, told)
		}
	}
	leaving, _ := orderWorks(world, sketched(t, FirstDeck(), puts(aReserve)...))
	leaving.Printers[0].Studies = false
	if next, _ := Step(leaving, orders(studies(aPrinter))); len(next.Printers) == 1 && next.Printers[0].Studies {
		t.Error("one to be taken away takes a study")
	}
	// What it had made does not stop it, and a trial gives no cube.
	world = school(t, 0, aPrinter)
	world.Crew = world.Crew[:12:12] // nobody carries
	world.Printers = slices.Clone(world.Printers)
	p := &world.Printers[0]
	p.Output = [MostCubes]Material{Steel, Steel, Steel, Steel}
	p.Inputs[0], p.Inputs[1] = Pile{Steel, 1}, Pile{Coal, 1}
	world, _ = Step(world, orders(goal(Tools)))
	if p := world.Printers[0]; p.Trying != Tools || world.Left(p) != TrialLasts {
		t.Fatalf("got %+v", p)
	}
	world, _ = lived(t, world, 100, func(w World) bool { return w.Made(Tools) == 1 })
	if p := world.Printers[0]; p.made() != 4 || p.busy() {
		t.Errorf("got %+v", p)
	}
	if does, lacked := world.Printing(world.Printers[0]); does != Lacks || lacked != Steel || world.Left(world.Printers[0]) != 1+TrialLasts {
		t.Errorf("%s, %d", does, lacked)
	}
	_, told := lived(t, world, 200, func(w World) bool { return w.Tick == world.Tick+100 })
	if stopped := only(told, PrinterStopped); len(stopped) != 1 || stopped[0].Why != ByLack || stopped[0].Material != "steel" || stopped[0].Technology != "tools" {
		t.Errorf("got %+v", stopped)
	}
	// Taken away during a trial, the printer ends it first.
	world = school(t, Tools, aPrinter)
	world, _ = lived(t, world, 300, func(w World) bool { return w.Printers[0].Trying != 0 })
	world, _ = orderWorks(world, sketched(t, FirstDeck(), puts(aReserve)...))
	world, _ = lived(t, world, 2000, func(w World) bool { return w.Deck.same(w.Target) })
	mustBe(t, "the trial counts", world.Made(Tools), 1)
}

// The study goes on under the Vigil, on the way and during a jump, as the rest of the life aboard.
func TestAStudyGoesOnWhateverTheArkDoes(t *testing.T) {
	for name, change := range map[string]func(*World){
		"the Vigil": func(w *World) { w.Vigil = Vigil{Guards: true} },
		"lifted":    func(w *World) { w.Vigil = Vigil{Lifted: true} },
		"on the way": func(w *World) {
			w.Voyage = Voyage{From: PlanetB, To: PlanetC, Left: w.Tick, Arrives: w.Tick + Crossing}
		},
		"during a jump": func(w *World) { w.Jump = Jump{To: HD136352, Leaves: w.Tick, Arrives: w.Tick + 10_000} },
	} {
		world := school(t, Tools, aPrinter)
		change(&world)
		start := world.Tick
		world, _ = lived(t, world, 1000, knows(Tools))
		if world.Tick-start > 16*TrialLasts+150 {
			t.Errorf("%s: in %d ticks", name, world.Tick-start)
		}
	}
}

// Another file at the start: the trials made may be enough at once, what is known stays, and the journal tells it.
func TestAWorldIsReopenedWithAnotherFile(t *testing.T) {
	world := school(t, Hold, aPrinter)
	world, _ = lived(t, world, 1000, func(w World) bool { return w.Made(Tools) == 13 })
	same, told := Reopen(world)
	if len(told) != 0 || !reflect.DeepEqual(same, world) {
		t.Errorf("the same file changes nothing: %+v", told)
	}
	world.Lore = otherLore // 12 trials are enough
	world, told = Reopen(world)
	if len(told) != 2 || told[0].Kind != TechnologiesChanged || told[0].Why != ByFile || told[0].File != "others" || told[1].Seq != world.LastSeq || world.File != "others" {
		t.Fatalf("got %+v", told)
	}
	if _, again := Reopen(world); len(again) != 0 {
		t.Errorf("told twice: %+v", again)
	}
	off := world
	off.Goal, off.Printers = 0, nil // nor any trial under way
	if off, _ = live(off, 100, alone); off.Knows(Tools) {
		t.Error("it is only known when it is studied")
	}
	next, told := Step(world, Input{})
	if got := only(told, TechnologyStudied); len(got) != 1 || !next.Knows(Tools) || next.Studied() != Hold || len(next.Trials) != 0 {
		t.Errorf("got %+v, trials %+v", got, next.Trials)
	}
	lived(t, next, 1000, knows(Hold)) // the trial under way is for one already known

	// A file where what was to study is known from the start, with a recipe that is no longer.
	from := written()
	from.Technologies[Tools-1].From, from.Technologies[Tools-1].Study = FromStart, nil
	from.Technologies[0].From, from.Technologies[0].Study = FromStudy, &struct {
		Takes  []string
		Trials int
	}{[]string{"coal"}, 5}
	changed, err := NewLore(from, "changed", writtenSystems())
	if err != nil {
		t.Fatal(err)
	}
	world = school(t, Tools, aPrinter)
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world.Known, world.Lore = nil, changed
	world, _ = Reopen(world)
	if !slices.Equal(world.Known, []Technology{Tools}) || world.Goal != 0 || world.Printers[0].Recipe != 0 {
		t.Errorf("known %v, goal %d, %+v", world.Known, world.Goal, world.Printers[0])
	}
	// A cube being made is ended by the recipe of the new file.
	from = written()
	from.Recipes[0].Gives = "plastic"
	changed, err = NewLore(from, "changed", writtenSystems())
	if err == nil {
		t.Fatal("the tools could no longer be studied")
	}
	from.Technologies[Tools-1].Study.Takes[0], from.Technologies[Hold-1].Study.Takes[0], from.Technologies[PowerWorks-1].Study.Takes[1] = "coal", "coal", "coal"
	from.Technologies[ElectricCapsules-1].Study.Takes[1], from.Recipes[2].Takes[0] = "coal", "coal"
	if changed, err = NewLore(from, "changed", writtenSystems()); err != nil {
		t.Fatal(err)
	}
	world = school(t, 0, aPrinter)
	world, _ = Step(world, sets(SteelRecipe, aPrinter.At))
	world, _ = lived(t, world, 200, func(w World) bool { return w.Printers[0].Making != 0 })
	world.Lore = changed
	world, _ = Reopen(world)
	world, _ = live(world, 30, alone)
	if stock, printers, _, robots := world.Aboard(Plastic); stock+printers+robots != 1001 {
		t.Errorf("got %+v", world.Printers[0])
	}
}

func TestAWorldThatStudiesIsSavedWhole(t *testing.T) {
	world := school(t, ElectricCapsules, aPrinter)
	world, _ = lived(t, world, 1000, func(w World) bool { return w.Made(Tools) == 2 && w.Printers[0].Trying != 0 })
	raw, _ := json.Marshal(world)
	read := World{Lore: lore}
	if err := json.Unmarshal(raw, &read); err != nil || !reflect.DeepEqual(read, world) {
		t.Fatalf("it is another one: %v", err)
	}
	one, _ := live(world, 1000, alone)
	other, _ := live(read, 1000, alone)
	if !reflect.DeepEqual(one, other) || !one.Knows(Tools) {
		t.Error("it lives another way")
	}
	if after, _ := json.Marshal(world); string(after) != string(raw) {
		t.Error("the world given was written in")
	}
}

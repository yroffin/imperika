package domain

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Each mistake in the systems is told, with where it is.
func TestSystemsWithAMistake(t *testing.T) {
	type path = []any
	planet := func(more ...any) path { return append(path{"systems", 1, "planets", 2}, more...) }
	for name, c := range map[string]struct {
		change func(*WrittenSystems)
		what   string
		where  path
	}{
		"no system":                  {func(f *WrittenSystems) { f.Systems = nil }, "there is no system", path{"systems"}},
		"a system without id":        {func(f *WrittenSystems) { f.Systems[1].ID = "" }, "the id is missing", path{"systems", 1}},
		"a system twice":             {func(f *WrittenSystems) { f.Systems[1].ID = "hd110067" }, `"hd110067" is there twice`, path{"systems", 1, "id"}},
		"a system in capitals":       {func(f *WrittenSystems) { f.Systems[1].ID = "HD136352" }, "something else than a to z", path{"systems", 1, "id"}},
		"a system out of its folder": {func(f *WrittenSystems) { f.Systems[1].ID = "../hd" }, "something else than a to z", path{"systems", 1, "id"}},
		"a single planet":            {func(f *WrittenSystems) { f.Systems[1].Planets = f.Systems[1].Planets[:1] }, "has 1 planets: from 2 to 8", path{"systems", 1, "planets"}},
		"no planet":                  {func(f *WrittenSystems) { f.Systems[1].Planets = nil }, "has 0 planets", path{"systems", 1, "planets"}},
		"nine planets":               {func(f *WrittenSystems) { f.Systems[1].Planets = slices.Repeat(f.Systems[1].Planets, 3) }, "has 9 planets", path{"systems", 1, "planets"}},
		"a planet without id":        {func(f *WrittenSystems) { f.Systems[1].Planets[2].ID = "" }, "the id is missing", planet()},
		"a planet twice":             {func(f *WrittenSystems) { f.Systems[1].Planets[2].ID = "b" }, `"b" is there twice`, planet("id")},
		"a planet with an accent":    {func(f *WrittenSystems) { f.Systems[1].Planets[2].ID = "é" }, "something else than a to z", planet("id")},
		"nothing held":               {func(f *WrittenSystems) { f.Systems[1].Planets[2].Holds = nil }, "holds 0 materials", planet("holds")},
		"three materials held":       {func(f *WrittenSystems) { f.Systems[1].Planets[2].Holds = []string{"ice", "coal", "lithium"} }, "holds 3 materials", planet("holds")},
		"the same material twice":    {func(f *WrittenSystems) { f.Systems[1].Planets[2].Holds = []string{"ice", "ice"} }, `holds "ice" twice`, planet("holds", 1)},
		"a material that is not":     {func(f *WrittenSystems) { f.Systems[1].Planets[2].Holds = []string{"ice", "gold"} }, `holds "gold", which is not a material`, planet("holds", 1)},
		"no name of a material":      {func(f *WrittenSystems) { f.Systems[1].Planets[2].Holds = []string{""} }, `holds "", which is not a material`, planet("holds", 0)},
		"a material that is made":    {func(f *WrittenSystems) { f.Systems[1].Planets[2].Holds = []string{"steel"} }, `holds "steel", which is not raw`, planet("holds", 0)},
	} {
		from := writtenSystems()
		c.change(&from)
		_, err := NewLore(written(), "", from)
		var mistake Mistake
		if !errors.As(err, &mistake) || !strings.Contains(mistake.What, c.what) || !reflect.DeepEqual(mistake.Where, c.where) || !mistake.InSystems {
			t.Errorf("%s: %v, at %v", name, err, mistake.Where)
		}
	}
	// A software is in the other file: on a world that went away, it is that one which is wrong.
	from := writtenSystems()
	from.Systems[1].Planets[2].ID = "z"
	_, err := NewLore(written(), "", from)
	var mistake Mistake
	if !errors.As(err, &mistake) || mistake.InSystems || !strings.Contains(mistake.What, `no planet "d" in "hd136352"`) || mistake.Where[0] != "technologies" {
		t.Errorf("a software on a world that is not there: %v, at %v", err, mistake.Where)
	}
}

// widened is the lore of the tests with one planet more in the first system, and a third system: only the file changes.
func widened(t *testing.T) *Lore {
	t.Helper()
	from := writtenSystems()
	from.File = "wider"
	from.Systems[0].Planets = append(from.Systems[0].Planets, WrittenPlanet{ID: "far_one", Holds: []string{"ice"}})
	from.Systems = append(from.Systems, WrittenSystem{ID: "third", Planets: []WrittenPlanet{{ID: "b", Holds: []string{"coal"}}, {ID: "c", Holds: []string{"lithium", "coal"}}}})
	wide, err := NewLore(written(), "tests", from)
	if err != nil {
		t.Fatal(err)
	}
	return wide
}

func TestANewPlanetAndANewSystemAreOnlyInTheFile(t *testing.T) {
	world := port(t, 1, aReserve, aCapsule)
	world.Lore = widened(t)
	world, told := Reopen(world)
	if len(told) != 1 || told[0].Kind != SystemsChanged || told[0].Why != ByFile || told[0].File != "wider" {
		t.Fatalf("got %+v", told)
	}
	far, third := world.Lore.Planet(HD110067, "far_one"), world.Lore.System("third")
	if far != 7 || third != 3 || !slices.Contains(world.Open(), far) || !slices.Equal(world.Reach(), []System{HD136352, third}) {
		t.Fatalf("planet %d, system %d, open %v, reach %v", far, third, world.Open(), world.Reach())
	}
	// It goes to the new planet, and a capsule gathers what the file says is there.
	world, _ = Step(world, Input{Orders: []Order{choose(world, far)}})
	world, told = lived(t, world, 20_000, func(w World) bool { return w.Voyage.To == far && !w.UnderWay() })
	if got := only(told, ArkArrived); got[len(got)-1].Planet != "far_one" {
		t.Errorf("got %+v", got)
	}
	world, told = lived(t, world, 1000, func(w World) bool { return w.Capsules[0].Away() && w.Capsules[0].To == far })
	world, told = lived(t, world, 1000, func(w World) bool { return !w.Capsules[0].Away() })
	if got := only(told, CapsuleBack); len(got) == 0 || got[len(got)-1].Planet != "far_one" || got[len(got)-1].Material != "ice" {
		t.Errorf("got %+v", got)
	}
	// Then it jumps to the new system, and lives there.
	world, _ = Step(world, Input{Orders: []Order{{Kind: PrepareJump, By: player, System: third, Stop: world.Stop()}}})
	world, told = lived(t, world, 1000, func(w World) bool { return w.System == third && !w.Held() })
	if got := only(told, JumpPrepared); world.Voyage.To != 2 || len(got) != 0 {
		t.Errorf("beside %d, %+v", world.Voyage.To, got)
	}
	world, told = live(world, 21*TicksPerDay, alone)
	if got := only(told, ArkArrived); len(got) < 2 || got[0].System != "third" || got[0].Planet != "b" || got[1].Planet != "c" {
		t.Errorf("got %+v", got)
	}
}

// What a planet holds may change while a capsule is away: it brings what it left for, and the next one follows the file.
func TestACapsuleAwayBringsWhatItLeftFor(t *testing.T) {
	world := port(t, 1, aReserve, aCapsule)
	world, _ = lived(t, world, 1000, func(w World) bool { return w.Capsules[0].Away() })
	left := world.Lore.Materials[world.Capsules[0].Of].ID
	from := writtenSystems()
	from.File, from.Systems[0].Planets[0].Holds = "changed", []string{"lithium"}
	changed, err := NewLore(written(), "tests", from)
	if err != nil {
		t.Fatal(err)
	}
	world.Lore = changed
	ship := world.Voyage
	if world, _ = Reopen(world); world.Voyage != ship {
		t.Errorf("the voyage keeps its ticks: %+v", world.Voyage)
	}
	_, told := live(world, 1000, alone)
	back := only(told, CapsuleBack)
	if len(back) < 2 || left == "lithium" || back[0].Material != left || back[1].Material != "lithium" {
		t.Errorf("left for %s: %+v", left, back)
	}
}

func TestTheJournalTellsThatTheSystemsChanged(t *testing.T) {
	world, _ := newWorld(1)
	if world.SystemsFile != "test systems" {
		t.Errorf("got %q", world.SystemsFile)
	}
	old := world
	old.SystemsFile = "" // saved before the systems had a file
	old, told := Reopen(old)
	if len(told) != 0 || !reflect.DeepEqual(old, world) {
		t.Errorf("nothing changed: %+v", told)
	}
	world.Lore = otherLore
	world, told = Reopen(world)
	if len(told) != 2 || told[1].Kind != SystemsChanged || told[1].Why != ByFile || told[1].File != "other systems" || world.SystemsFile != "other systems" {
		t.Errorf("got %+v", told)
	}
	if _, again := Reopen(world); len(again) != 0 {
		t.Errorf("told twice: %+v", again)
	}
}

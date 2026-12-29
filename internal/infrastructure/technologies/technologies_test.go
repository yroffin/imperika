package technologies_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/imperika/config"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/systems"
	"github.com/yroffin/imperika/internal/infrastructure/technologies"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

// The file of the game may change at will, as long as it has no mistake.
func TestTheFileOfTheGameIsRight(t *testing.T) {
	lore, err := technologies.Read(config.Technologies, places(t, config.Systems))
	if err != nil {
		t.Fatal(err)
	}
	if len(lore.File) != 12 || lore.Technology("steel") < 1 {
		t.Errorf("got %q, %+v", lore.File, lore.Technologies)
	}
}

// places gives what the rules read of a file of the systems.
func places(t *testing.T, source []byte) domain.WrittenSystems {
	t.Helper()
	file, err := systems.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	return file.Rules
}

// change gives the file of the tests with a part replaced, and the line of what replaces it.
func change(t *testing.T, was, now string) (file string, line int) {
	t.Helper()
	before, rest, found := strings.Cut(string(sample.File), was)
	if !found {
		t.Fatalf("the file has no %q", was)
	}
	return before + now + rest, 1 + strings.Count(before, "\n")
}

// Every mistake stops the start with its line. What each one is about is tested in the domain.
func TestAMistakeIsToldWithItsLine(t *testing.T) {
	for name, c := range map[string]struct {
		was, now string
		// after is how many lines below the part replaced the mistake is.
		after int
		says  string
	}{
		"another version":             {"version: 1\n", "version: 2\n", 0, "it is of version 2, and this server reads version 1"},
		"an unknown field":            {"    role: Les coques", "    rôle: Les coques", 0, "field rôle not found"},
		"an unknown part":             {"graph:\n", "links:\n", 0, "field links not found"},
		"a text for a number":         {"    minutes: 45", "    minutes: longtemps", 0, "cannot unmarshal"},
		"not a colour":                {`"#bccad8"`, "gris", 0, "not a colour"},
		"an id twice":                 {"id: ice,  ", "id: coal, ", 0, `"coal" is there twice`},
		"an id that is not":           {"takes: [coal, ice]", "takes: [coal, snow]", 0, `"snow"`},
		"a loop":                      {"{ to: tools,             needs: [steel] }", "{ to: tools, needs: [power_works] }", 0, "a loop"},
		"a recipe from nothing":       {"takes: [iron_ore, coal]", "takes: []", 0, "from 1 to 4"},
		"a time under 1":              {"    minutes: 60", "    minutes: 0", 0, "under 1"},
		"a number that nothing reads": {"{ capsule_cubes: 24 }", "{ capsule_wheels: 24 }", 0, "nothing in the game reads capsule_wheels"},
		"a way too long":              {"{ capsule_way_minutes: 30 }", "{ capsule_way_minutes: 61 }", 0, "61"},
		"a recipe that nothing gives": {"    recipe: motor\n", "", -21 - 26, "motor"},
		"a world that is not":         {"{ system: hd136352, planet: c }", "{ system: hd136352, planet: z }", 0, `"z"`},
		"a study that comes too soon": {"takes: [steel, coal], trials", "takes: [steel, battery], trials", 0, `"battery"`},
	} {
		file, line := change(t, c.was, c.now)
		if name == "a recipe that nothing gives" {
			line = 1 + strings.Count(file[:strings.Index(file, "  - id: motor\n    name: Moteur électrique\n    description: Des bobines")], "\n")
		}
		_, err := technologies.Read([]byte(file), places(t, sample.Systems))
		if err == nil || !strings.Contains(err.Error(), c.says) || !strings.Contains(err.Error(), fmt.Sprintf("line %d: ", line)) {
			t.Errorf("%s: %v, not at line %d", name, err, line)
		}
		if err != nil && (strings.Contains(err.Error(), "domain.") || strings.Contains(err.Error(), "yaml:")) {
			t.Errorf("%s: the words of the code in %q", name, err)
		}
	}
	for name, file := range map[string]string{"empty": "", "only a comment": "# rien\n", "not YAML": "materials: [", "a list": "- 1\n", "no version": strings.Replace(string(sample.File), "version: 1\n", "", 1)} {
		if _, err := technologies.Read([]byte(file), places(t, sample.Systems)); err == nil {
			t.Errorf("%s: it is read", name)
		}
	}
}

// Two files that differ by a comment are two files: the journal tells it.
func TestAFileHasItsDigest(t *testing.T) {
	other := sample.Read(append(slices.Clone(sample.File), "# un mot de plus\n"...))
	if same := sample.Read(sample.File); same.File != sample.Lore.File || other.File == same.File || len(other.File) != 12 {
		t.Errorf("got %q and %q", sample.Lore.File, other.File)
	}
}

// A material, a recipe and a technology more are only a change of the file: no code knows of them.
func TestTheFileIsEnoughToAddATechnology(t *testing.T) {
	file := string(sample.File)
	for _, c := range [][2]string{
		{"recipes:\n", "  - { id: glass, name: Verre, color: \"#a0d0c0\" }\nrecipes:\n"},
		{"technologies:\n", "  - id: glass\n    name: Verre\n    description: Du sable, et beaucoup de chaleur.\n    role: Les hublots.\n    takes: [ice, coal]\n    gives: glass\n    minutes: 20\ntechnologies:\n"},
		{"graph:\n", "  - id: glazing\n    name: Verrerie\n    description: Voir dehors.\n    from: study\n    study: { takes: [coal, ice], trials: 3 }\n    recipe: glass\n    changes: { wall_make_minutes: 7 }\ngraph:\n  - { to: glazing, needs: [steel] }\n"},
	} {
		if strings.Count(file, "\n"+c[0]) != 1 {
			t.Fatalf("the file has another shape: %q", c[0])
		}
		file = strings.Replace(file, "\n"+c[0], "\n"+c[1], 1)
	}
	lore := sample.Read([]byte(file))
	glazing, glass, recipe := lore.Technology("glazing"), lore.Material("glass"), lore.Recipe("glass")
	world, _ := domain.NewWorld(lore, 1)
	reserve := domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 14, Z: 21}}
	printer := domain.Thing{Kind: domain.Printer, At: domain.Cell{X: 30, Z: 21}, Way: domain.Bow}
	deck, _, _, err := world.Deck.Sketch(nil, []domain.Gesture{{Thing: &reserve}, {Thing: &printer}})
	if err != nil {
		t.Fatal(err)
	}
	world.Deck, world.Target, world.Stock = deck, deck, slices.Clone(world.Stock)
	world.Stock[lore.Material("ice")] = 10
	live := func(until func() bool, orders ...domain.Order) {
		t.Helper()
		for end := world.Tick + 2000; !until(); orders = nil {
			if world.Tick == end {
				t.Fatalf("it never happens: %+v, %+v", world.Printers, world.Trials)
			}
			world, _ = domain.Step(world, domain.Input{Orders: orders})
		}
	}
	if slices.Contains(world.Named(), glass) {
		t.Error("nobody may know of it yet")
	}
	live(func() bool { return len(world.Printers) == 1 })
	live(func() bool { return world.Knows(glazing) }, domain.Order{Kind: domain.ChooseGoal, Technology: glazing}, domain.Order{Kind: domain.SetStudy, At: printer.At})
	if world.Number(domain.WallMakeMinutes) != 7 || !slices.Contains(world.Named(), glass) || !world.Follows(recipe) {
		t.Errorf("a wall takes %d min, and the recipe: %v", world.Number(domain.WallMakeMinutes), world.Follows(recipe))
	}
	live(func() bool { return world.Stock[glass] == 2 }, domain.Order{Kind: domain.SetRecipe, At: printer.At, Recipe: recipe})
}

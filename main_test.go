package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yroffin/imperika/config"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

func write(t *testing.T, content []byte) (file string) {
	t.Helper()
	file = filepath.Join(t.TempDir(), "other.yaml")
	if err := os.WriteFile(file, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// The binary has its files, others may be named, and a mistake is told with the file and the line.
func TestTheFilesReadAtTheStart(t *testing.T) {
	inside, atlas, err := learn("", "")
	if err != nil || atlas == nil {
		t.Fatal(err)
	}
	if len(inside.File) != 12 || len(inside.SystemsFile) != 12 || inside.File == inside.SystemsFile {
		t.Errorf("their digests: %q and %q", inside.File, inside.SystemsFile)
	}
	comment := []byte("# another file\n")
	other := write(t, append(bytes.Clone(config.Technologies), comment...))
	if lore, _, err := learn(other, ""); err != nil || lore.File == inside.File || lore.SystemsFile != inside.SystemsFile || len(lore.Technologies) != len(inside.Technologies) {
		t.Errorf("got %+v, %v", lore, err)
	}
	other = write(t, append(bytes.Clone(config.Systems), comment...))
	if lore, _, err := learn("", other); err != nil || lore.File != inside.File || lore.SystemsFile == inside.SystemsFile || len(lore.Systems) != len(inside.Systems) {
		t.Errorf("got %+v, %v", lore, err)
	}
	wrong := write(t, []byte("version: 1\nmaterials: []\nrecipe: []\n"))
	if _, _, err := learn(wrong, ""); err == nil || !strings.Contains(err.Error(), wrong+": line 3") {
		t.Errorf("got %v", err)
	}
	if _, _, err := learn("", wrong); err == nil || !strings.Contains(err.Error(), wrong+": line 2") {
		t.Errorf("got %v", err)
	}
	if _, _, err := learn(other+".not", ""); err == nil || !strings.Contains(err.Error(), "TECHNOLOGIES_FILE") {
		t.Errorf("got %v", err)
	}
	if _, _, err := learn("", other+".not"); err == nil || !strings.Contains(err.Error(), "SYSTEMS_FILE") {
		t.Errorf("got %v", err)
	}
}

// Every mistake in the systems stops the start, with the file and the line.
func TestAMistakeInTheSystemsStopsTheStart(t *testing.T) {
	technologies := write(t, sample.File)
	const second = "  - id: hd136352\n"
	lines := func(text string) int { return strings.Count(text, "\n") }
	for name, c := range map[string]struct {
		was, now string
		says     string
		// after is how many lines below the part replaced the mistake is.
		after int
	}{
		"an unknown field":                {"        period: 9.113678", "        durée: 9", "field durée not found", 0},
		"a text for a number":             {"period: 9.113678", "period: neuf", "cannot unmarshal", 0},
		"another version":                 {"version: 1\n", "version: 2\n", "it is of version 2, and this server reads version 1", 0},
		"a star of no colour":             {`"#ffdcb0"`, "orange", `"orange" is not a colour`, 0},
		"clouds of no colour":             {`"#d98e5f"`, `"#d98e5"`, `"#d98e5" is not a colour`, 0},
		"bands of no colour":              {`"#7d3f33"`, `"7d3f33a"`, "is not a colour", 0},
		"a system twice":                  {second, "  - id: hd110067\n", `"hd110067" is there twice`, 0},
		"a planet twice":                  {"      - id: c\n", "      - id: b\n", `"b" is there twice`, 0},
		"an id in capitals":               {second, "  - id: HD136352\n", "something else than a to z", 0},
		"an id with a dash":               {second, "  - id: hd-136352\n", "something else than a to z", 0},
		"a name forgotten":                {"        name: HD 110067 c\n", "", `"c" has no name`, -1},
		"a system without a name":         {"    name: HD 136352\n", "", `"hd136352" has no name`, -1},
		"no place in the sky":             {"    sky: { ascension: 230.440125, declination: -48.3188166667, turned: 320, hip: 75181, sun: true }\n", "", "no place in the sky", -4},
		"from the farthest":               {"distance: 0.1039", "distance: 0.0700", "not farther from its star", 0},
		"a star without radius":           {"radius: 0.788", "radius: 0", "the radius of the star is not above 0", 0},
		"a star nowhere":                  {"parsecs: 32.1585", "parsecs: -1", "the distance to the Sun is not above 0", 0},
		"a star infinitely far":           {"parsecs: 32.1585", "parsecs: .inf", "the distance to the Sun is not above 0", 0},
		"a planet of no size":             {"radius: 2.388", "radius: 0", `the radius of "c" is not above 0`, 0},
		"a planet of no number":           {"radius: 2.388", "radius: .nan", `the radius of "c" is not above 0`, 0},
		"a planet in its star":            {"distance: 0.0793", "distance: 0", `the distance of "b" is not above 0`, 0},
		"a planet that does not turn":     {"period: 13.673694", "period: -13", `the period of "c" is not above 0`, 0},
		"a passage that never was":        {"passage: 2459657.45704", "passage: 0", `the passage of "c" is not above 0`, 0},
		"a year too short":                {"period: 9.113678", "period: 8.99", `the period of "b" is under 9 days`, 0},
		"too close to its star":           {"radius: 0.788", "radius: 1.2", `"b" is closer to its star than 15 of its radii`, 6},
		"where Kepler would not have it":  {"distance: 0.1362", "distance: 0.1375", `the distance and the period of "d" do not fit`, 0},
		"nothing held":                    {"holds: [coal, ice]", "holds: []", `"c" holds 0 materials`, 0},
		"held by none":                    {"        holds: [coal, ice]\n        clouds: { color: \"#e3c98f\"", "        clouds: { color: \"#e3c98f\"", `"c" holds 0 materials`, -6},
		"three materials held":            {"holds: [coal, ice]", "holds: [coal, ice, lithium]", `"c" holds 3 materials`, 0},
		"the same one twice":              {"holds: [coal, ice]", "holds: [coal, coal]", `"c" holds "coal" twice`, 0},
		"a material that nobody knows of": {"holds: [coal, ice]", "holds: [coal, gold]", `holds "gold", which is not a material`, 0},
		"a material that is made":         {"holds: [coal, ice]", "holds: [coal, steel]", `holds "steel", which is not raw`, 0},
	} {
		before, rest, found := strings.Cut(string(sample.Systems), c.was)
		if !found {
			t.Fatalf("%s: the file has no %q", name, c.was)
		}
		file := write(t, []byte(before+c.now+rest))
		_, _, err := learn(technologies, file)
		if at := fmt.Sprintf("%s: line %d: ", file, 1+lines(before)+c.after); err == nil || !strings.HasPrefix(err.Error(), at) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v\nnot %s", name, err, at)
		}
		if told := strings.TrimPrefix(fmt.Sprint(err), file); strings.Contains(told, "domain.") || strings.Contains(told, "application.") || strings.Contains(told, "yaml:") {
			t.Errorf("%s: the words of the code in %q", name, err)
		}
	}

	systems := string(sample.Systems)
	first := strings.Index(systems, "systems:\n")
	seventh := strings.Index(systems, "\n"+second) + 1
	block := systems[strings.Index(systems, "      - id: g\n") : seventh-1]
	three := block
	for i, id := range []string{"h", "i", "j"} { // farther and farther, as Kepler has it
		far := fmt.Sprintf("distance: %.4f", 0.2621*float64(4*(i+1)))
		period := fmt.Sprintf("period: %.4f", 54.76992*[]float64{8, 22.627417, 41.569219}[i])
		three += strings.NewReplacer("id: g", "id: "+id, "period: 54.76992", period, "distance: 0.2621", far).Replace(block)
	}
	for name, c := range map[string]struct {
		file, says string
	}{
		"no system":    {systems[:first] + "systems: []\n", "there is no system"},
		"no list":      {systems[:first], "there is no system"},
		"one planet":   {systems[:strings.Index(systems, "      - id: c\n")], "has 1 planets: from 2 to 8"},
		"no planet":    {systems[:strings.Index(systems, "    planets:\n")], "has 0 planets: from 2 to 8"},
		"nine planets": {strings.Replace(systems, block, three, 1), "has 9 planets: from 2 to 8"},
		"no version":   {strings.Replace(systems, "version: 1\n", "", 1), "the version is missing: this server reads version 1"},
		"empty":        {"", "the file is empty"},
	} {
		file := write(t, []byte(c.file))
		if _, _, err := learn(technologies, file); err == nil || !strings.HasPrefix(err.Error(), file+": ") || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}

	// A software on a world that is not there is a mistake of the technologies, which name it.
	gone := write(t, bytes.Replace(sample.Systems, []byte("      - id: g\n"), []byte("      - id: h\n"), 1))
	if _, _, err := learn(technologies, gone); err == nil || !strings.HasPrefix(err.Error(), technologies+": line ") || !strings.Contains(err.Error(), `no planet "g" in "hd110067"`) {
		t.Errorf("got %v", err)
	}
}

// The systems of the game may change at will: they only have to be right. What the players started with has its own test, on the sample.
func TestTheFilesOfTheGameAreRight(t *testing.T) {
	lore, _, err := learn("", "")
	if err != nil {
		t.Fatal(err)
	}
	if world, _ := domain.NewWorld(lore, 1); world.System != 1 || world.Voyage.To != 1 || world.UnderWay() {
		t.Errorf("a new world begins beside the first planet of the first system: %+v", world.Voyage)
	}
}

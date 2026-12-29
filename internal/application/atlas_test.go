package application

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/imperika/config"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/files"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

// The systems of the files of the tests, and their planets.
const (
	first  domain.System = 1
	second domain.System = 2

	planetB domain.Planet = 1
	planetC domain.Planet = 2
	planetD domain.Planet = 3
	planetE domain.Planet = 4
	planetF domain.Planet = 5
	planetG domain.Planet = 6
)

// atlas is the one of sample.Lore. The game may go on without it: gameAtlas and gameLore are what its files say today.
var (
	atlas     = readAtlas(sample.Systems)
	gameAtlas = readAtlas(config.Systems)
	gameLore  = sample.ReadBoth(config.Technologies, config.Systems)
)

func readAtlas(source []byte) *Atlas {
	var written WrittenSystems
	if _, err := files.Read(source, 1, &written); err != nil {
		panic(err)
	}
	a, err := NewAtlas(written)
	if err != nil {
		panic(err)
	}
	return a
}

// The file tells whether the Sun is seen from there: as bright as it is at 10 parsecs, and no fainter than what a naked eye sees.
func TestTheSunIsSeenFromWhereTheFileSaysSo(t *testing.T) {
	magnitude := func(s *system) float64 { return 4.85 + 5*math.Log10(s.parsecs/10) }
	for i, s := range gameAtlas.systems[1:] {
		if s.sunSeen != (magnitude(s) < 6.5) {
			t.Errorf("%s: the Sun has the magnitude %.1f there, and the file says %v", gameLore.Systems[i+1].ID, magnitude(s), s.sunSeen)
		}
	}
	if a, b := magnitude(atlas.systems[first]), magnitude(atlas.systems[second]); math.Abs(a-7.4) > 0.05 || math.Abs(b-5.7) > 0.05 {
		t.Errorf("the Sun has magnitudes %v and %v", a, b)
	}
}

// The names are those of the file, and the ids once it no longer has them.
func TestTheJournalNamesTheSystems(t *testing.T) {
	told := tell(sample.Lore, atlas, []domain.Event{
		{Kind: domain.ArkLeft, Planet: "b", System: "hd136352"}, {Kind: domain.ArkLeft, Planet: "z", System: "hd136352"}, {Kind: domain.ArkLeft, Planet: "b", System: "sol"},
		{Kind: domain.JumpPrepared, System: "hd110067"}, {Kind: domain.JumpPrepared, System: "sol"}, {Kind: domain.DayBegan}, {Kind: domain.SystemsChanged, File: "0123456789ab"},
	})
	for i, want := range []struct{ system, planet string }{{"HD 136352", "HD 136352 b"}, {"HD 136352", "HD 136352 z"}, {"sol", "sol b"}, {"HD 110067", ""}, {"sol", ""}, {}, {}} {
		if got := told[i]; (got.System == nil) != (want.system == "") || got.System != nil && *got.System != want.system ||
			(got.Planet == nil) != (want.planet == "") || got.Planet != nil && *got.Planet != want.planet || (got.File != nil) != (i == 6) {
			t.Errorf("line %d: %+v", i, got)
		}
	}
	if *told[6].File != "0123456789ab" {
		t.Errorf("%+v", told[6])
	}
}

// more is the file of the tests with a planet more in the first system, and a third system.
const farther = `      - id: h
        name: Lointaine
        period: 88
        distance: 0.3596
        radius: 1.5
        passage: 2459700.5
        holds: [ice]
        clouds: { color: "#101112", band: "#202122", bands: 2, waves: 0.1, start: 4 }
`

const third = `  - id: tertia
    name: Tertia
    star: { radius: 1, parsecs: 20, color: "#ffeedd" }
    sky: { ascension: 10, declination: 20, turned: 30, hip: null, sun: true }
    planets:
      - { id: b, name: Tertia b, period: 20, distance: 0.1442, radius: 2, passage: 2459650, holds: [lithium], clouds: { color: "#111111", band: "#222222", bands: 3, waves: 1, start: 0 } }
      - { id: far_one, name: Tertia au loin, period: 160, distance: 0.5768, radius: 11, passage: 2459660, holds: [coal, ice], clouds: { color: "#333333", band: "#444444", bands: 5, waves: 0, start: 2 } }
`

func more(t *testing.T) []byte {
	t.Helper()
	before, after, found := strings.Cut(string(sample.Systems), "\n  - id: hd136352\n")
	if !found {
		t.Fatal("the file has another shape")
	}
	return []byte(before + farther + "\n  - id: hd136352\n" + strings.TrimRight(after, "\n") + "\n" + third)
}

// A planet and a system more are only a change of the file: the pages get them, the ark goes there, and its capsules gather there.
func TestTheFileIsEnoughToAddASystem(t *testing.T) {
	source := more(t)
	lore, wide := sample.ReadBoth(sample.File, source), readAtlas(source)
	far, tertia := lore.Planet(first, "h"), lore.System("tertia")
	kept := &memory{}
	l, err := Wake(t.Context(), kept, lore, wide, 1, start)
	if err != nil {
		t.Fatal(err)
	}
	welcome, news, stop := l.Follow()
	defer func() { stop() }()
	if s := welcome.Systems; len(s) != 3 || len(s[0].Planets) != 7 ||
		!reflect.DeepEqual(s[0].Planets[6], KnownPlanet{"h", "Lointaine", 7, 1.5, []string{"ice"}, false, Clouds{"#101112", "#202122", 2, 0.1, 4}}) ||
		s[2].System != "tertia" || s[2].Name != "Tertia" || s[2].Color != "#ffeedd" || !s[2].SunSeen || s[2].LightYears != 65.2 || s[2].Planets[1].Name != "Tertia au loin" {
		t.Fatalf("%+v", s)
	}
	if open := welcome.Seen.Course.Open; !slices.Contains(open, "h") || !slices.Equal(welcome.Seen.Jump.Open, []string{"hd136352", "tertia"}) || len(welcome.Sky.Planets) != 7 || welcome.Sky.Planets[6].Planet != "h" {
		t.Fatalf("%v, %+v, %+v", open, welcome.Seen.Jump, welcome.Sky)
	}

	// Beside the new planet, then in the new system: the sky is as anywhere.
	second := 0
	pass := func(ticks int64, orders ...domain.Order) (last News) {
		t.Helper()
		for _, order := range orders {
			order.By, order.Stop = "p@example.com", l.Copy().Stop()
			if err := l.Decide(order); err != nil {
				t.Fatal(err)
			}
		}
		for range ticks {
			second++
			l.Advance(after(second))
			last = <-news
		}
		return last
	}
	pass(domain.Shortest, domain.Order{Kind: domain.ChooseCourse, Planet: far})
	got := pass(1, domain.Order{Kind: domain.LeaveNow, Planet: far})
	if *got.Seen.System != "hd110067" || got.Seen.Voyage.Planet != "h" || got.Seen.Voyage.Left == nil {
		t.Fatalf("%+v", got.Seen.Voyage)
	}
	got = pass(domain.Crossing)
	if disc := 2 * got.Sky.Planets[6].Body.Radius / degree; got.Seen.Voyage.Left != nil || disc < 9 || disc > 10 {
		t.Errorf("beside it: %+v, a disc of %v degrees", got.Seen.Voyage, disc)
	}
	pass(1, domain.Order{Kind: domain.PrepareJump, System: tertia})
	got = pass(60)
	if *got.Seen.System != "tertia" || got.Seen.Voyage.Planet != "far_one" || got.Sky.System != "tertia" || len(got.Sky.Planets) != 2 || got.Sky.Planets[1].Planet != "far_one" {
		t.Fatalf("%+v, %+v", got.Seen.Voyage, got.Sky)
	}
	if disc := 2 * got.Sky.Planets[1].Body.Radius / degree; disc < 9 || disc > 10 {
		t.Errorf("a disc of %v degrees", disc)
	}
}

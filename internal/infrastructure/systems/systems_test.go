package systems_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yroffin/imperika/internal/infrastructure/systems"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

// The mistakes are tried in main_test.go, with the two files, as at the start.
func TestAFileOfSystemsIsRead(t *testing.T) {
	file, err := systems.Read(sample.Systems)
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Digest) != 12 || file.Rules.File != file.Digest || len(file.Rules.Systems) != 2 || len(file.Rules.Systems[0].Planets) != 6 || file.Atlas == nil {
		t.Errorf("got %+v", file.Rules)
	}
	if other, err := systems.Read(append(sample.Systems[:len(sample.Systems):len(sample.Systems)], "# un mot de plus\n"...)); err != nil || other.Digest == file.Digest {
		t.Errorf("another content has another digest: %v", err)
	}
}

func TestThePagesHaveASkyForEachSystem(t *testing.T) {
	built := func(names ...string) fstest.MapFS {
		pages := fstest.MapFS{}
		for _, name := range names {
			pages[name] = &fstest.MapFile{}
		}
		return pages
	}
	for name, c := range map[string]struct {
		pages fstest.MapFS
		lacks string
	}{
		"no page, as in make dev": {built(".gitkeep"), ""},
		"both":                    {built("index.html", "assets/skies/hd110067-BS64mnz-.bin", "assets/skies/hd136352-CzKIDh6M.bin"), ""},
		"one":                     {built("index.html", "assets/skies/hd110067-BS64mnz-.bin"), "hd136352"},
		"one with a longer id":    {built("index.html", "assets/skies/hd110067-BS64mnz-.bin", "assets/skies/hd136352_b-CzKIDh6M.bin"), "hd136352"},
		"none":                    {built("index.html"), "hd110067"},
	} {
		err := systems.HaveSkies(c.pages, sample.Lore)
		if (err == nil) != (c.lacks == "") || err != nil && (!strings.Contains(err.Error(), `"`+c.lacks+`"`) || !strings.Contains(err.Error(), "node assets/sky/make.mjs")) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

package application

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

func place0(id string) int { return *position(sample.Lore.Technology(id)) }

// knowing gives a new world that knows some technologies more.
func knowing(ids ...string) domain.World {
	w, _ := domain.NewWorld(sample.Lore, 1)
	for _, id := range ids {
		w.Known = append(w.Known, sample.Lore.Technology(id))
	}
	return w
}

func texts(some []*string) []string {
	out := make([]string, len(some))
	for i, s := range some {
		if out[i] = "?"; s != nil {
			out[i] = *s
		}
	}
	return out
}

// Each technology is told ready to show: its place in the graph, what it changes, and nothing of what is still to be found.
func TestWhatThePagesKnowOfTheTechnologies(t *testing.T) {
	lore := seeLore(knowing())
	if len(lore.Technologies) != 11 || lore.ToFind != 4 || len(lore.Materials) != 6 {
		t.Fatalf("got %+v", lore)
	}
	for i, kind := range lore.Technologies {
		if found := sample.Lore.Technologies[i+1].From == domain.FromFound; (kind.About == nil) != found || kind.Needs == nil {
			t.Errorf("%d: %+v", i, kind)
		}
		for _, need := range kind.Needs {
			if lore.Technologies[need].Column >= kind.Column {
				t.Errorf("%d is not after %d", i, need)
			}
		}
	}
	steel := lore.Technologies[place0("steel")]
	want := KnownRecipe{ID: "steel", Name: "Acier", Description: "Le minerai de fer fondu avec du charbon.", Role: "La base de tout ce qui est solide à bord.", Takes: lore.Recipes[0].Takes, Gives: lore.Recipes[0].Gives, Lasts: 30}
	if steel.Column != 0 || !reflect.DeepEqual(*steel.About.Recipe, want) || !slices.Equal(texts(want.Takes), []string{"iron_ore", "coal"}) || *want.Gives != "steel" || steel.About.Takes == nil || steel.About.Trials != 0 {
		t.Errorf("got %+v", steel.About)
	}
	// What a trial takes that may not be known of is null.
	fast := lore.Technologies[place0("fast_printing")]
	if got := texts(fast.About.Takes); !slices.Equal(got, []string{"?", "?"}) || fast.About.Trials != 24 || !slices.Equal(fast.Needs, []int{place0("plastic"), place0("motor")}) || fast.About.Recipe != nil {
		t.Errorf("got %v, %+v", got, fast)
	}
	if got := texts(lore.Technologies[place0("electric_capsules")].About.Takes); !slices.Equal(got, []string{"?", "steel"}) {
		t.Errorf("got %v", got)
	}
	// The numbers go from what they would be without it to what they are with it.
	if got := lore.Technologies[place0("tools")].About.Changes; !slices.Equal(got, []KnownChange{{"wall_make_minutes", 30, 20}, {"wall_away_minutes", 15, 10}}) {
		t.Errorf("got %+v", got)
	}
	lore = seeLore(knowing("plastic", "battery", "motor", "drill", "tools", "fast_printing"))
	if got := lore.Technologies[place0("power_works")].About.Changes; !slices.Equal(got, []KnownChange{{"wall_make_minutes", 20, 10}, {"wall_away_minutes", 10, 5}}) {
		t.Errorf("got %+v", got)
	}
	if got := texts(lore.Technologies[place0("fast_printing")].About.Takes); !slices.Equal(got, []string{"plastic", "motor"}) || len(lore.Materials) != 10 || lore.ToFind != 0 {
		t.Errorf("got %v, %+v", got, lore.Materials)
	}
	var lasts []int
	for _, r := range lore.Recipes {
		lasts = append(lasts, r.Lasts)
	}
	if !slices.Equal(lasts, []int{20, 20, 30, 30, 40}) {
		t.Errorf("the recipes last %v", lasts)
	}
}

// From the goal to what it changes: joining the news to the welcome gives the study as it is, and what is learned is only told then.
func TestThePagesFollowAStudy(t *testing.T) {
	l, printer, last := workshop(t)
	l.world.Stock = slices.Clone(l.world.Stock)
	for m := range l.world.Stock[1:] {
		l.world.Stock[m+1] = 100
	}
	welcome, news, stop := l.Follow()
	defer stop()
	lore, study := welcome.Lore, welcome.Study
	if study.Goal != nil || study.Studied != nil || study.Misses || study.Printers != 0 || len(study.Progress) != len(lore.Technologies) {
		t.Fatalf("at first, nothing: %+v", study)
	}
	tools, hold := place0("tools"), place0("hold")
	if want := []int{tools, hold, place0("fast_printing"), place0("electric_capsules"), place0("quick_recharge"), place0("power_works")}; !slices.Equal(study.Open, want) {
		t.Errorf("any one to study may be chosen: %v", study.Open)
	}
	if study.Progress[tools].Standing != domain.WithinReach || study.Progress[hold].Standing != domain.NotYet || study.Progress[place0("steel")].Standing != domain.IsKnown || study.Progress[place0("plastic")].Standing != domain.NotYet {
		t.Errorf("got %+v", study.Progress)
	}
	decide := func(o domain.Order) {
		t.Helper()
		if o.By = "p@example.com"; l.Decide(o) != nil {
			t.Fatal("it is for the players")
		}
	}
	second, learns, told, trials, quiet := last, 0, []domain.EventKind{}, map[int]bool{}, 0
	live := func(until func() bool) SeenPrinter {
		t.Helper()
		for began := second; !until(); {
			if second++; second > began+3000 {
				t.Fatalf("it takes too long: %+v", study)
			}
			l.Advance(after(second))
			got, world := <-news, l.Copy()
			if got.Lore != nil {
				lore = *got.Lore
				learns++
			}
			if got.Study != nil {
				study = *got.Study
			} else {
				quiet++
			}
			if !reflect.DeepEqual(study, seeStudy(world)) || !reflect.DeepEqual(lore, seeLore(world)) {
				t.Fatalf("second %d: the page has %+v", second, study)
			}
			if p := study.Progress[tools]; p.Standing != domain.IsKnown && p.Made+p.Left != 16 {
				t.Fatalf("second %d: %+v", second, p)
			}
			trials[study.Progress[tools].Made] = true
		}
		return seePrinters(l.Copy())[0]
	}
	decide(domain.Order{Kind: domain.ChooseGoal, Technology: sample.Lore.Technology("hold")})
	live(func() bool { return study.Goal != nil })
	if slices.Contains(study.Open, hold) || !slices.Contains(study.Open, tools) {
		t.Errorf("the goal is chosen: %v", study.Open)
	}
	if *study.Goal != hold || *study.Studied != tools || study.Misses || study.Printers != 0 || study.Progress[tools].Standing != domain.IsStudied || study.Progress[hold].Standing != domain.NotYet {
		t.Errorf("without a printer: %+v", study)
	}
	decide(domain.Order{Kind: domain.SetStudy, At: printer.At})
	p := live(func() bool { return study.Printers == 1 })
	if !p.Studies || p.Recipe != nil || *p.Technology != tools || *p.Inputs[0].Of != "steel" || *p.Inputs[1].Of != "coal" {
		t.Errorf("got %+v", p)
	}
	// Given a recipe during a trial, that one ends first: the page tells a trial from a cube.
	if p = live(func() bool {
		p := seePrinters(l.Copy())[0]
		return p.State == domain.Prints && *p.Left < 30
	}); !p.Trial || p.Technology == nil {
		t.Errorf("got %+v", p)
	}
	decide(domain.Order{Kind: domain.SetRecipe, At: printer.At, Recipe: steelRecipe})
	if p = live(func() bool { return study.Printers == 0 }); p.Studies || !p.Trial || *p.Technology != tools || *p.Recipe != "steel" {
		t.Errorf("got %+v", p)
	}
	decide(domain.Order{Kind: domain.SetStudy, At: printer.At})
	live(func() bool { return learns == 1 })
	if study.Progress[tools] != (SeenProgress{domain.IsKnown, 0, 0}) || *study.Studied != hold || len(trials) != 16 {
		t.Errorf("got %+v, after %v", study, trials)
	}
	p = live(func() bool { return learns == 2 })
	if study.Goal != nil || study.Studied != nil || study.Progress[hold].Standing != domain.IsKnown || quiet < 700 {
		t.Errorf("got %+v, %d quiet", study, quiet)
	}
	if p.State != domain.NoGoal || p.Technology != nil {
		t.Errorf("without a goal: %+v", p)
	}
	events, _ := l.Journal(ctx, 1<<62, 1000, false)
	for _, e := range slices.Backward(events) {
		if e.Technology != nil {
			told = append(told, e.Kind)
			if (e.By != "") != (e.Why == domain.ByPlayer) || *e.Technology != "Outillage" && *e.Technology != "Grande soute" {
				t.Errorf("got %+v", e)
			}
		}
	}
	if !slices.Contains(told, domain.GoalChosen) || !slices.Contains(told, domain.TechnologyStudied) || !slices.Contains(told, domain.PrinterBegan) {
		t.Errorf("got %v", told)
	}
	// Nothing tells a page whose goal it is.
	if raw, _ := json.Marshal(welcome); strings.Contains(string(raw), "example.com") {
		t.Error("an address is sent")
	}
}

// A software to be found on the way to the goal is told, and which one it is stays hidden.
func TestThePagesKnowThatASoftwareIsMissing(t *testing.T) {
	w := knowing()
	w.Goal = sample.Lore.Technology("fast_printing")
	study := seeStudy(w)
	if !study.Misses || study.Studied != nil || *study.Goal != place0("fast_printing") {
		t.Errorf("got %+v", study)
	}
	w.Goal = sample.Lore.Technology("electric_capsules")
	if study = seeStudy(w); !study.Misses || *study.Studied != place0("tools") {
		t.Errorf("what may be studied before is: %+v", study)
	}
}

// The admins read the names of the file, or the id of what it no longer has.
func TestWhatIsToldOfAStudy(t *testing.T) {
	at := domain.Cell{X: 40, Z: 21}
	told := tell(sample.Lore, atlas, []domain.Event{
		{Kind: domain.GoalChosen, Why: domain.ByPlayer, By: "p@example.com", Technology: "hold"},
		{Kind: domain.TechnologyStudied, Why: domain.ByStudy, Technology: "gone_since"},
		{Kind: domain.PrinterStopped, Why: domain.BySoftware, At: at, Technology: "power_works"},
		{Kind: domain.TechnologiesChanged, Why: domain.ByFile, File: "0123456789ab"},
	})
	for i, want := range []string{"Grande soute", "gone_since", "Chantier motorisé"} {
		if e := told[i]; e.Technology == nil || *e.Technology != want || e.File != nil || e.Recipe != nil || (e.At != nil) != (i == 2) {
			t.Errorf("got %+v", e)
		}
	}
	if e := told[3]; e.Technology != nil || e.File == nil || *e.File != "0123456789ab" {
		t.Errorf("got %+v", e)
	}
}

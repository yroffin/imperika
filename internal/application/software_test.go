package application

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
)

// A search, from the first planet to the message: what the pages open get at each second is what a new one would.
func TestThePagesFollowASearch(t *testing.T) {
	l, second := harbour(t)
	order := func(kind domain.OrderKind, planet domain.Planet) domain.Order {
		return domain.Order{Kind: kind, By: "p@example.com", At: cradle, Planet: planet, Stop: l.Copy().Stop()}
	}
	decide := func(o domain.Order) {
		t.Helper()
		if err := l.Decide(o); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Intervene(order(domain.SearchWorld, "")); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("it is not for the admins: %v", err)
	}
	welcome, news, stop := l.Follow()
	defer stop()
	for _, s := range welcome.Systems {
		for _, p := range s.Planets {
			if p.Forgotten != s.System.Forgotten(p.Planet) {
				t.Errorf("%s %s", s.System, p.Planet)
			}
		}
	}
	software, stock := welcome.Software, welcome.Stock
	if len(software.Recipes) != 1 || software.Recipes[0].Kind != domain.SteelRecipe || software.ToFind != 4 || software.Searched == nil || len(software.Searched) != 0 {
		t.Fatalf("got %+v", software)
	}
	if c := welcome.Capsules[0]; c.Search != domain.NothingToSearch || c.Searching {
		t.Errorf("beside planet b: %+v", c)
	}
	// Nothing that is not found is ever sent: neither its name, nor what only it makes.
	hidden := func(sent any) {
		t.Helper()
		raw, _ := json.Marshal(sent)
		for _, name := range []string{"plastic", "motor", "battery", "drill"} {
			if strings.Contains(string(raw), name) {
				t.Fatalf("second %d: the page knows of the %s", second, name)
			}
		}
	}
	hidden(welcome)
	decide(order(domain.ChooseCourse, domain.PlanetD))
	states, asked, told := map[domain.Gathering]int{}, false, 0
	for told == 0 {
		if second++; second > 20_000 {
			t.Fatal("nothing is found")
		}
		if can := l.seen().Course.Leaving; can == domain.Ready && l.Copy().Next != "" {
			decide(order(domain.LeaveNow, domain.PlanetD))
		}
		c := seeCapsules(l.Copy())[0]
		if c.Search == domain.SearchReady && !asked {
			decide(order(domain.SearchWorld, ""))
			asked = true
		}
		l.Advance(after(second))
		got, world := <-news, l.Copy()
		if got.Stock != nil {
			stock = *got.Stock
		}
		if got.Software != nil {
			software = *got.Software
			told++
		} else {
			hidden(got)
		}
		if !reflect.DeepEqual(software, seeSoftware(world)) || !slices.Equal(stock, seeStock(world)) {
			t.Fatalf("second %d: the page has %+v, %+v", second, software, stock)
		}
		if c = seeCapsules(world)[0]; c.Searching {
			states[c.State]++
			if c.Material != nil || c.Cubes != 0 || c.Left == nil || *c.Planet != domain.PlanetD || c.Search != domain.SearchGoes {
				t.Fatalf("second %d: %+v", second, c)
			}
		}
	}
	if states[domain.Goes] != 60 || states[domain.Explores] != 120 || states[domain.ComesBack] != 60 {
		t.Errorf("got %v", states)
	}
	if want := []domain.ForgottenWorld{{System: domain.HD110067, Planet: domain.PlanetD, Recipe: domain.PlasticRecipe}}; !reflect.DeepEqual(software.Searched, want) || software.ToFind != 3 || len(software.Recipes) != 2 {
		t.Errorf("got %+v", software)
	}
	if !slices.ContainsFunc(stock, func(s SeenStock) bool { return s.Material == domain.Plastic && s.Total == 0 }) {
		t.Errorf("what can be made is listed: %+v", stock)
	}
	events, _ := l.Journal(ctx, 1<<62, 1000, false)
	for _, kind := range []domain.EventKind{domain.SearchAsked, domain.SoftwareFound} {
		i := slices.IndexFunc(events, func(e Told) bool { return e.Kind == kind })
		if i < 0 {
			t.Fatalf("%s is not told", kind)
		}
		if e := events[i]; e.By != "p@example.com" || *e.At != cradle || *e.Planet != domain.PlanetD || *e.System != domain.HD110067 || (e.Software != nil) != (kind == domain.SoftwareFound) || e.Software != nil && *e.Software != domain.PlasticRecipe {
			t.Errorf("got %+v", e)
		}
	}
}

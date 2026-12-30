package application

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
)

// Joining the news to the welcome gives what waits for a choice as it is, for two players alike, and nothing comes when nothing changes.
func TestThePagesFollowWhatIsToDecide(t *testing.T) {
	l, printer, last := workshop(t)
	welcome, news, stop := l.Follow()
	defer stop()
	other, others, leave := l.Follow()
	defer leave()
	corridor := domain.Corridor
	want := []SeenDecision{{Kind: domain.NextCourse, Count: 1}, {Kind: domain.NoRecipeSet, Count: 1, At: &printer.At, Zone: &corridor}}
	if !reflect.DeepEqual(welcome.Decisions, want) || !reflect.DeepEqual(other.Decisions, want) {
		raw, _ := json.Marshal(welcome.Decisions)
		t.Fatalf("got %s", raw)
	}
	hold := place0("hold")
	one, two := "p@example.com", "q@example.com"
	// By either player, a choice takes its line away for both.
	orders := map[int]domain.Order{
		10: {Kind: domain.ChooseCourse, By: one, Planet: 2, Stop: l.Copy().Stop()},
		20: {Kind: domain.SetStudy, By: two, At: printer.At},
		30: {Kind: domain.ChooseGoal, By: one, Technology: domain.Technology(hold + 1)},
		40: {Kind: domain.SetRecipe, By: two, At: printer.At},
	}
	after40 := []SeenDecision{want[1], {Kind: domain.NobodyStudies, Count: 1, Technology: &hold}}
	wants := map[int][]SeenDecision{10: want[1:], 20: {{Kind: domain.NoGoalSet, Count: 1}}, 30: {}, 40: after40}
	seen := welcome.Decisions
	for second := 1; second <= 60; second++ {
		if order, asked := orders[second]; asked {
			if err := l.Decide(order); err != nil {
				t.Fatal(err)
			}
		}
		l.Advance(after(last + second))
		got, same := <-news, <-others
		if !reflect.DeepEqual(got.Decisions, same.Decisions) {
			t.Fatalf("second %d: the players do not have the same", second)
		}
		change, expected := wants[second]
		if (got.Decisions != nil) != expected {
			t.Fatalf("second %d: got %+v", second, got.Decisions)
		}
		if expected {
			if seen = *got.Decisions; seen == nil || !slices.EqualFunc(seen, change, func(a, b SeenDecision) bool { return reflect.DeepEqual(a, b) }) {
				raw, _ := json.Marshal(seen)
				t.Fatalf("second %d: got %s", second, raw)
			}
		}
		if !reflect.DeepEqual(seen, seeDecisions(l.Copy())) {
			t.Fatalf("second %d: the page has %+v", second, seen)
		}
	}
}

// The search tells the planet by its id, and which capsule may do it.
func TestThePagesKnowTheWorldToSearch(t *testing.T) {
	l, _ := harbour(t)
	world := l.Copy()
	world.Voyage.To = 3
	planet := "d"
	got := seeDecisions(world)
	if want := (SeenDecision{Kind: domain.WorldToSearch, Count: 1, At: &cradle, Planet: &planet}); len(got) != 2 || !reflect.DeepEqual(got[1], want) {
		raw, _ := json.Marshal(got)
		t.Errorf("got %s", raw)
	}
}

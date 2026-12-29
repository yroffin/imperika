package application

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

var cradle = domain.Cell{X: 31, Z: 6}

// harbour is a world with a reserve and a capsule made by those aboard, and the last second lived.
func harbour(t *testing.T) (l *LivingWorld, last int) {
	t.Helper()
	l = wake(t, &memory{}, start)
	capsule := domain.Gesture{Thing: &domain.Thing{Kind: domain.Capsule, At: cradle}}
	pad := domain.Gesture{Mark: &domain.Mark{Kind: domain.Landing, From: domain.Cell{X: 27, Z: 2}, To: domain.Cell{X: 38, Z: 13}}}
	reserve := domain.Gesture{Thing: &domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 30, Z: 21}}}
	draft, err := l.Draft([]domain.Gesture{capsule, reserve})
	if err != nil || draft.Refusal == nil || draft.Refusal.Why != domain.NoPad || domain.Cells(draft.Refusal.Strips) != 16 {
		t.Fatalf("without its pad: %+v, %v", draft.Refusal, err)
	}
	if draft, err = l.Draft([]domain.Gesture{pad, capsule, reserve}); err != nil || draft.Refusal != nil {
		t.Fatalf("got %+v, %v", draft.Refusal, err)
	}
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: draft.Target, Marks: draft.Marks}); err != nil {
		t.Fatal(err)
	}
	for last = 1; len(l.Copy().Capsules) == 0; last++ {
		if last > 1000 {
			t.Fatal("the capsule is not made")
		}
		l.Advance(after(last))
	}
	return l, last - 1
}

// Joining the news to the welcome gives the capsules and the stock as they are, from the first trip to the works that take the cradle away.
func TestThePagesFollowTheCapsules(t *testing.T) {
	l, last := harbour(t)
	welcome, news, stop := l.Follow()
	defer stop()
	seen, stock := welcome.Capsules, welcome.Stock
	if len(seen) != 1 || seen[0].State != domain.Goes || *seen[0].Flight != 0 || *seen[0].Left != 240 || *seen[0].Planet != domain.PlanetB || *seen[0].Material != "copper_ore" || seen[0].Hold != 16 {
		t.Fatalf("a new one goes at once: %+v", seen)
	}
	stopped := domain.Order{Kind: domain.StopCapsule, By: "p@example.com", At: cradle}
	orders := map[int]domain.Order{
		300: stopped,
		700: {Kind: domain.FreeCapsule, By: "p@example.com", At: cradle},
		// While it is away: it turns back, is emptied, then the works begin.
		750: {Kind: domain.OrderWorks, By: "p@example.com", Target: domain.FirstDeck()},
	}
	states, back, quiet, longest := map[domain.Gathering]int{}, 0, 0, 0
	for second := 1; len(seen) > 0; second++ {
		if second > 2000 {
			t.Fatalf("it is still there: %+v", seen)
		}
		if order, asked := orders[second]; asked {
			if err := l.Decide(order); err != nil {
				t.Fatal(err)
			}
		}
		l.Advance(after(last + second))
		got, world := <-news, l.Copy()
		if got.Capsules == nil || got.Dismantled == nil {
			t.Fatal("the pages expect lists")
		}
		if len(got.Capsules) == 0 {
			quiet++
		} else {
			raw, _ := json.Marshal(got.Capsules)
			longest = max(longest, len(raw))
		}
		seen = slices.DeleteFunc(slices.Clone(seen), func(c SeenCapsule) bool {
			return slices.Contains(got.Dismantled, c.At) || slices.ContainsFunc(got.Capsules, func(other SeenCapsule) bool { return other.At == c.At })
		})
		if seen = append(seen, got.Capsules...); !reflect.DeepEqual(seen, seeCapsules(world)) {
			t.Fatalf("second %d: the page has %+v", second, seen)
		}
		if got.Stock != nil {
			stock = *got.Stock
		}
		if !slices.Equal(stock, seeStock(world)) {
			t.Fatalf("second %d: the page has %+v", second, stock)
		}
		if len(seen) == 0 {
			break
		}
		c := seen[0]
		states[c.State]++
		away := c.State == domain.Goes || c.State == domain.Loads || c.State == domain.ComesBack
		if (c.Left != nil) != away || (c.Flight != nil) != away || (c.Planet != nil) != away || c.Held != (second >= 750) || (c.Material != nil) != (away || c.Cubes > 0) {
			t.Fatalf("second %d: %+v", second, c)
		}
		if away && (*c.Flight > *c.Left || *c.Flight < 0 || *l.seen().Course.Departs < *c.Left) {
			t.Fatalf("second %d: %+v", second, c)
		}
		// Only the cubes of those that are back are aboard.
		held := 0
		for _, s := range stock {
			held += s.Capsules
			if s.Total != s.Stock+s.Printers+s.Capsules+s.Robots {
				t.Fatalf("second %d: %+v", second, s)
			}
		}
		if away && held != 0 || !away && held != c.Cubes {
			t.Fatalf("second %d: %d cubes, %+v", second, held, c)
		}
		if held == c.Hold {
			back++
		}
	}
	for _, state := range []domain.Gathering{domain.Goes, domain.Loads, domain.ComesBack, domain.Unloads, domain.Halted} {
		if states[state] == 0 {
			t.Errorf("never seen: %s, in %v", state, states)
		}
	}
	if back == 0 || quiet < 50 || longest > 250 {
		t.Errorf("%d back, %d quiet, %d bytes", back, quiet, longest)
	}
}

func (l *LivingWorld) seen() Seen { return see(l.Copy()) }

func TestAPlayerStopsACapsule(t *testing.T) {
	l, last := harbour(t)
	stops, frees := domain.Order{Kind: domain.StopCapsule, By: "p@example.com", At: cradle}, domain.Order{Kind: domain.FreeCapsule, By: "p@example.com", At: cradle}
	if err := l.Intervene(stops); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("it is not for the admins: %v", err)
	}
	for i, order := range []domain.Order{stops, stops, frees} {
		if err := l.Decide(order); err != nil {
			t.Fatal(err)
		}
		if l.Advance(after(last + 1 + i)); l.Copy().Capsules[0].Stopped != (i < 2) {
			t.Errorf("%d: %+v", i, l.Copy().Capsules)
		}
	}
	// Nobody watches any more: a stop of the server is lived again, and it goes on.
	for more, now := true, after(last+2000); more; {
		_, more = l.Advance(now)
	}
	events, _ := l.Journal(ctx, 1<<62, 1000, false)
	var told []domain.EventKind
	for _, e := range slices.Backward(events) {
		if e.At == nil {
			continue
		}
		told = append(told, e.Kind)
		if *e.At != cradle || (e.By == "p@example.com") != (e.Why == domain.ByPlayer) {
			t.Errorf("got %+v", e)
		}
	}
	if want := []domain.EventKind{domain.CapsuleStopped, domain.CapsuleFreed, domain.CapsuleBack, domain.CapsuleBack}; len(told) < 4 || !slices.Equal(told[:4], want) {
		t.Errorf("got %v", told)
	}
	if l.Copy().Stock[sample.Lore.Material("copper_ore")] < 32 {
		t.Errorf("got %v", l.Copy().Stock)
	}
}

// Leaving at once calls the capsules back, and the ark waits for them.
func TestThePagesKnowThatTheArkWaits(t *testing.T) {
	l, last := harbour(t)
	if c := l.seen().Course; c.Recall != 0 {
		t.Errorf("just gone: %+v", c)
	}
	second := last
	advance := func(ticks int) SeenCourse {
		for range ticks {
			second++
			l.Advance(after(second))
		}
		return l.seen().Course
	}
	if c := advance(20); c.Recall != 20 {
		t.Errorf("on its way out for 20 s: %+v", c)
	}
	if c := advance(100); c.Recall != 60 {
		t.Errorf("there: %+v", c)
	}
	for l.seen().Course.Leaving == domain.NoCourse || l.seen().Course.Leaving == domain.TooSoon || l.seen().Course.Recall != 60 {
		if l.Copy().Next == "" {
			if err := l.Decide(domain.Order{Kind: domain.ChooseCourse, Planet: domain.PlanetD, Stop: l.Copy().Stop(), By: "p@example.com"}); err != nil {
				t.Fatal(err)
			}
		}
		if advance(1); second > 5000 {
			t.Fatalf("got %+v", l.seen().Course)
		}
	}
	if err := l.Decide(domain.Order{Kind: domain.LeaveNow, Planet: domain.PlanetD, Stop: l.Copy().Stop(), By: "p@example.com"}); err != nil {
		t.Fatal(err)
	}
	c := advance(1)
	if c.Leaving != domain.Recalling || c.Wait == 0 || c.Wait != c.Recall || *c.Departs != c.Wait || *c.Next != domain.PlanetD {
		t.Errorf("it waits: %+v", c)
	}
	if c = advance(c.Wait - 1); c.Leaving != domain.Recalling || c.Wait != 1 {
		t.Errorf("one more: %+v", c)
	}
	if c = advance(1); c.Leaving != domain.StillUnderWay || c.Recall != 0 {
		t.Errorf("gone: %+v", c)
	}
}

func TestWhatIsToldOfTheCapsules(t *testing.T) {
	told := tell(sample.Lore, []domain.Event{
		{Kind: domain.CapsuleBack, At: cradle, Planet: domain.PlanetC, System: domain.HD110067, Material: "coal", Cubes: 16},
		{Kind: domain.CapsuleBack, At: cradle, Planet: domain.PlanetC, System: domain.HD110067},
		{Kind: domain.CapsuleStopped, At: cradle},
		{Kind: domain.CapsuleFreed, At: cradle},
		{Kind: domain.DepartureAsked, Planet: domain.PlanetC, System: domain.HD110067},
	})
	for i, e := range told {
		if (e.At != nil) != (i < 4) || e.At != nil && *e.At != cradle || (e.Cubes != nil) != (i < 2) || (e.Material != nil) != (i == 0) || (e.Planet != nil) != (i < 2 || i == 4) || (e.System != nil) != (e.Planet != nil) || e.Recipe != nil {
			t.Errorf("%d: %+v", i, e)
		}
	}
	if *told[0].Cubes != 16 || *told[1].Cubes != 0 || *told[0].Material != "Charbon" {
		t.Errorf("got %+v", told)
	}
}

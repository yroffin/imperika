package application

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/yroffin/imperika/internal/domain"
)

// memory is a Store without disk.
type memory struct {
	saved  *domain.Saved
	events []domain.Event
	fail   error
}

func (m *memory) Load(context.Context) (domain.Saved, bool, error) {
	if m.saved == nil {
		return domain.Saved{}, false, m.fail
	}
	return *m.saved, true, m.fail
}

func (m *memory) Save(_ context.Context, saved domain.Saved, events []domain.Event) error {
	if m.fail != nil {
		return m.fail
	}
	m.saved, m.events = &saved, append(m.events, events...)
	return nil
}

func (m *memory) Events(_ context.Context, before int64, limit int, choices bool) ([]domain.Event, error) {
	var out []domain.Event
	for i := len(m.events) - 1; i >= 0 && len(out) < limit; i-- {
		if m.events[i].Seq < before && (choices || m.events[i].Kind != domain.RoomChosen) {
			out = append(out, m.events[i])
		}
	}
	return out, nil
}

var (
	ctx   = context.Background()
	start = time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
)

func after(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }

func wake(t *testing.T, store domain.Store, now time.Time) *LivingWorld {
	t.Helper()
	l, err := Wake(ctx, store, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// pass lets seconds go by, one call each, with or without a player.
func pass(l *LivingWorld, from, seconds int, present bool) {
	for i := 1; i <= seconds; i++ {
		if present {
			l.Present(after(from + i))
		}
		l.Advance(after(from + i))
	}
}

func catchUp(t *testing.T, l *LivingWorld, now time.Time) (lived int) {
	t.Helper()
	for more := true; more; {
		var n int
		n, more = l.Advance(now)
		lived += n
		if err := l.Save(ctx); err != nil {
			t.Fatal(err)
		}
	}
	return lived
}

func TestTheWorldLivesAloneOneTickPerSecond(t *testing.T) {
	l := wake(t, &memory{}, start)
	for ms := 300; ms <= 30_000; ms += 300 { // calls that do not fall on the second
		l.Advance(start.Add(time.Duration(ms) * time.Millisecond))
	}
	if tick := l.Copy().Tick; tick != 30 {
		t.Errorf("lived %d ticks in 30 s", tick)
	}
	if lived, _ := l.Advance(start); lived != 0 {
		t.Error("a clock set back must stop the world, not break it")
	}
}

func TestAStopIsLivedAgain(t *testing.T) {
	store := &memory{}
	stopped := wake(t, store, start)
	pass(stopped, 0, 50, false)
	if err := stopped.Save(ctx); err != nil {
		t.Fatal(err)
	}
	back := wake(t, store, after(20_000))
	catchUp(t, back, after(20_000))
	never := wake(t, &memory{}, start)
	pass(never, 0, 20_000, false)
	if !reflect.DeepEqual(back.Copy(), never.Copy()) {
		t.Error("the world differs from one that never stopped")
	}
	for i, e := range store.events {
		if e.Seq != int64(i)+1 {
			t.Fatalf("event %d saved with number %d", i, e.Seq)
		}
	}
}

func TestAStopIsLivedAgainForAWeekAtMost(t *testing.T) {
	l := wake(t, &memory{}, start)
	month := start.Add(30 * 24 * time.Hour)
	if lived := catchUp(t, l, month); lived != int(LongestCatchUp/TickLasts) {
		t.Errorf("lived %d ticks", lived)
	}
	if lived, _ := l.Advance(month.Add(TickLasts)); lived != 1 {
		t.Errorf("then %d ticks for a second: the rest must not be owed", lived)
	}
}

func TestOnlyPlayersSendTheVigilAway(t *testing.T) {
	l := wake(t, &memory{}, start)
	_, _, stop := l.Follow() // an admin
	defer stop()
	pass(l, 0, 1000, false)
	if !l.Copy().Vigil.Guards {
		t.Fatal("following the world is not being present")
	}
	pass(l, 1000, 100, true)
	if l.Copy().Vigil.Guards {
		t.Error("a player is there: it must go")
	}
	pass(l, 1100, int(PresenceLasts/time.Second)+domain.VigilComing, false)
	if !l.Copy().Vigil.Guards {
		t.Error("the page is silent for long: it must come back")
	}
}

func TestNobodyWatchesAFrozenServer(t *testing.T) {
	l := wake(t, &memory{}, start)
	l.Present(after(3600))
	l.Advance(after(3600))
	if world := l.Copy(); world.Watched || !world.Vigil.Guards {
		t.Error("an hour lived at once cannot have been watched")
	}
}

func TestNewsReachThePages(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	if welcome.Seen.Tick != 0 || welcome.Deck.Width == 0 {
		t.Errorf("welcome: %+v", welcome.Seen)
	}
	l.Present(after(1))
	l.Advance(after(1))
	got := <-news
	if got.Seen.Tick != 1 || len(got.Events) == 0 || got.Events[0].Kind != domain.PlayerArrived || *got.Seen.Vigil.Left != domain.VigilGoing-1 {
		t.Errorf("news: %+v", got)
	}
	stop()
	stop() // twice is harmless
	if _, open := <-news; open {
		t.Error("stopped, the news must end")
	}
}

func TestAPageThatDoesNotFollowIsCut(t *testing.T) {
	l := wake(t, &memory{}, start)
	_, news, stop := l.Follow()
	defer stop()
	pass(l, 0, unread+5, false)
	count := 0
	for range news { // ends only if closed
		count++
	}
	if count != unread || l.Copy().Tick != unread+5 {
		t.Errorf("%d news, tick %d", count, l.Copy().Tick)
	}
}

func TestOrders(t *testing.T) {
	l := wake(t, &memory{}, start)
	if err := l.Intervene(domain.Order{Kind: "destroy_everything"}); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("got %v", err)
	}
	if err := l.Intervene(domain.Order{Kind: domain.LiftVigil, By: "a@example.com"}); err != nil {
		t.Fatal(err)
	}
	pass(l, 0, 3, false)
	events, _ := l.Journal(ctx, 1<<62, 10, false)
	if len(events) != 2 || events[0].Kind != domain.VigilLifted || events[0].Time.Minute != 1 {
		t.Errorf("an order is obeyed once, at the next tick: %+v", events)
	}
}

func TestTheJournalIsWholeAroundASave(t *testing.T) {
	store := &memory{}
	l := wake(t, store, start)
	day := domain.TicksPerDay
	pass(l, 0, 3*day, false)
	if err := l.Save(ctx); err != nil {
		t.Fatal(err)
	}
	pass(l, 3*day, 3*day, false)
	store.fail = errors.New("disk full")
	if l.Save(ctx) == nil {
		t.Fatal("the failure must be told")
	}
	everything := func() []Told {
		events, err := l.Journal(ctx, 1<<62, 1<<30, true)
		if err != nil {
			t.Fatal(err)
		}
		return events
	}
	all := everything()
	for i, e := range all {
		if e.Seq != int64(len(all)-i) {
			t.Fatalf("line %d has number %d of %d", i, e.Seq, len(all))
		}
		if (e.Kind == domain.RoomChosen) != (e.Choice != nil) {
			t.Fatalf("a choice tells who and where: %+v", e)
		}
	}
	days := func(before int64, limit int) (out []int64) {
		events, err := l.Journal(ctx, before, limit, false)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range events {
			if e.Kind == domain.RoomChosen {
				t.Fatal("choices were left out")
			}
			if e.Kind == domain.DayBegan || e.Kind == domain.WorldBorn {
				out = append(out, e.Time.Day)
			}
		}
		return out
	}
	if got := days(1<<62, 5); !reflect.DeepEqual(got, []int64{7, 6, 5, 4}) {
		t.Errorf("last events: %v", got)
	}
	third := all[slices.IndexFunc(all, func(e Told) bool { return e.Kind == domain.DayBegan && e.Time.Day == 3 })].Seq
	if got := days(third, 5); !reflect.DeepEqual(got, []int64{2, 1}) {
		t.Errorf("before: %v", got)
	}
	store.fail = nil
	if err := l.Save(ctx); err != nil || len(store.events) != len(all) {
		t.Errorf("after a failure, the next save keeps everything: %d events, %v", len(store.events), err)
	}
}

func TestAWorldThatCannotBeReadStopsTheStart(t *testing.T) {
	if _, err := Wake(ctx, &memory{fail: errors.New("damaged")}, 1, start); err == nil {
		t.Error("a new world would replace the one of the players")
	}
}

func TestTheSandboxLeavesTheWorldAlone(t *testing.T) {
	l := wake(t, &memory{}, start)
	sandbox := &Sandbox{World: l, Now: func() time.Time { return start }}
	before := l.Copy()
	forecast, err := sandbox.Forecast(ctx, 100)
	if err != nil || forecast.Seen.Time.Day != 101 || forecast.Counts[0].Kind != domain.RoomChosen || !slices.Contains(forecast.Counts, Count{domain.DayBegan, 100}) {
		t.Errorf("got %+v, %v", forecast, err)
	}
	if !reflect.DeepEqual(l.Copy(), before) {
		t.Error("the real world changed")
	}
	for _, days := range []int{0, LongestForecast + 1} {
		if _, err := sandbox.Forecast(ctx, days); !errors.Is(err, ErrDays) {
			t.Errorf("%d days: %v", days, err)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := sandbox.Forecast(cancelled, 1); err == nil {
		t.Error("a page that left must not keep the server busy")
	}
	sandbox.busy.Lock()
	if _, err := sandbox.Forecast(ctx, 1); !errors.Is(err, ErrBusy) {
		t.Errorf("got %v", err)
	}
}

func TestThePagesKnowTheNeedsOfHumans(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, _, stop := l.Follow()
	stop()
	for _, p := range welcome.Crew {
		if (p.Needs != nil) != (p.Who.Name != "") || p.Needs != nil && p.Needs.Morale != 70 || p.Doing != domain.Stays {
			t.Errorf("%+v, %+v", p, p.Needs)
		}
	}
	// Whose points changed is in the news, and nobody else.
	before := l.Copy()
	after := before
	after.Crew = slices.Clone(before.Crew)
	after.Crew[2].Needs.Hunger = before.Crew[2].Needs.Hunger/domain.NeedPoint*domain.NeedPoint + domain.NeedPoint
	if got := changed(before, after, 1); len(got) != 1 || got[0].Who != before.Crew[2].Who || got[0].Doing != domain.Stays {
		t.Errorf("got %+v", got)
	}
	who := domain.Who{Name: "Anouk"}
	if got := tell([]domain.Event{{Kind: domain.MoraleLow, Who: who}, {Kind: domain.DayBegan}}); *got[0].Who != who || got[0].Choice != nil || got[1].Who != nil {
		t.Errorf("a morale tells whose: %+v", got)
	}
}

// Joining the news to the welcome gives everyone as they are.
func TestTheCrewFollowsTheNews(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	known, few := map[domain.Who]SeenPerson{}, 0
	for _, p := range welcome.Crew {
		known[p.Who] = p
	}
	if len(known) != 36 {
		t.Fatalf("%d people in the welcome", len(known))
	}
	for second := 1; second <= 500; second++ {
		l.Advance(after(second))
		got := <-news
		if len(got.Crew) < 36 {
			few++
		}
		for _, p := range got.Crew {
			if walked, moved := len(p.Walked), known[p.Who].At != p.At; moved && walked == 0 || walked > 0 && p.Walked[walked-1] != p.At {
				t.Fatalf("tick %d: from %+v, walked %+v to %+v", second, known[p.Who].At, p.Walked, p.At)
			}
			at := known[p.Who].At
			for _, cell := range p.Walked {
				if dx, dz := cell.X-at.X, cell.Z-at.Z; dx*dx+dz*dz > 1 {
					t.Fatalf("tick %d: a step from %+v to %+v", second, at, cell)
				}
				at = cell
			}
			p.Walked = []domain.Cell{}
			known[p.Who] = p
		}
		for _, p := range seeCrew(l.Copy()) {
			if !reflect.DeepEqual(known[p.Who], p) {
				t.Fatalf("tick %d: the page has %+v, the world %+v", second, known[p.Who], p)
			}
		}
	}
	if few != 500 {
		t.Errorf("the news hold only those who changed, %d times out of 500", few)
	}
	l.Advance(after(560))
	for _, p := range (<-news).Crew {
		if p.Walked == nil || len(p.Walked) != 0 {
			t.Errorf("sixty ticks at once: the way is not told, got %+v", p.Walked)
		}
	}
}

func TestTheSandboxLivesAHundredDaysInLessThanFiveSeconds(t *testing.T) {
	sandbox := &Sandbox{World: wake(t, &memory{}, start), Now: time.Now}
	forecast, err := sandbox.Forecast(ctx, 100)
	if err != nil || forecast.Ms >= 5000 {
		t.Errorf("%d ms, %v", forecast.Ms, err)
	}
}

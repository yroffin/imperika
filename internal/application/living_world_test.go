package application

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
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
		if m.events[i].Seq < before && (choices || !m.events[i].Kind.Choice()) {
			out = append(out, m.events[i])
		}
	}
	return out, nil
}

// What the file of the tests names.
var (
	coal        = sample.Lore.Material("coal")
	steel       = sample.Lore.Material("steel")
	steelRecipe = sample.Lore.Recipe("steel")
)

var (
	ctx   = context.Background()
	start = time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
)

func after(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }

func wake(t *testing.T, store domain.Store, now time.Time) *LivingWorld {
	t.Helper()
	l, err := Wake(ctx, store, sample.Lore, atlas, 1, now)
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
	if _, err := Wake(ctx, &memory{fail: errors.New("damaged")}, sample.Lore, atlas, 1, start); err == nil {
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
	// Nor is a cube put down by who stays where they are.
	after.Crew[2], after.Crew[20].Load = before.Crew[2], coal
	if got := changed(before, after, 1); len(got) != 1 || got[0].Load == nil || *got[0].Load != "coal" {
		t.Errorf("got %+v", got)
	}
	who := domain.Who{Name: "Anouk"}
	if got := tell(sample.Lore, atlas, []domain.Event{{Kind: domain.MoraleLow, Who: who}, {Kind: domain.DayBegan}}); *got[0].Who != who || got[0].Choice != nil || got[1].Who != nil {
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

// painted is a deck with a zone of 10 by 5 cells more, in the corridor.
func painted(deck domain.Deck, sign string) domain.Deck {
	rows := slices.Clone(deck.Rows)
	for z := 21; z < 26; z++ {
		rows[z] = rows[z][:30] + strings.Repeat(sign, 10) + rows[z][40:]
	}
	return domain.Deck{Width: deck.Width, Depth: deck.Depth, Rows: rows, Things: deck.Things}
}

// Joining the news to the welcome gives the deck, its target and who works, as they are.
func TestThePagesFollowTheWorks(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if !reflect.DeepEqual(welcome.Deck, domain.FirstDeck()) || !reflect.DeepEqual(welcome.Target, welcome.Deck) || welcome.Seen.Works != nil {
		t.Fatalf("no works: %+v", welcome.Seen.Works)
	}
	deck := make([][]byte, welcome.Deck.Depth)
	for z, row := range welcome.Deck.Rows {
		deck[z] = []byte(row)
	}
	target := painted(welcome.Deck, "C")
	quiet, working, ended := 0, 0, false
	for second := 1; second <= 200; second++ {
		if second == 3 {
			if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: target}); err != nil {
				t.Fatal(err)
			}
		}
		l.Advance(after(second))
		got, world := <-news, l.Copy()
		if (got.Target != nil) != (second == 3) || got.Target != nil && !reflect.DeepEqual(*got.Target, target) {
			t.Fatalf("tick %d: the target is only told when it changes: %+v", second, got.Target)
		}
		if got.Built == nil {
			t.Fatal("the pages expect a list")
		}
		if len(got.Built) == 0 {
			quiet++
		}
		for _, s := range got.Built {
			for x := s.X; x < s.X+s.Long; x++ {
				deck[s.Z][x] = domain.Signs[slices.Index(domain.Places, s.As)]
			}
		}
		for z, row := range world.Deck.Rows {
			if string(deck[z]) != row {
				t.Fatalf("tick %d: the page has another row %d", second, z)
			}
		}
		left, hands := domain.Cells(world.Deck.Differs(world.Target)), 0
		for _, p := range got.Crew {
			if atWork := p.Site != nil; p.Doing == domain.Works && !atWork || p.Room == nil && !(atWork && p.Doing == domain.Walks) {
				t.Fatalf("tick %d: %+v", second, p)
			}
			if p.Doing == domain.Works {
				working++
			}
		}
		for _, p := range world.Crew {
			if p.Task == domain.Works {
				hands++
			}
		}
		if works := got.Seen.Works; (works == nil) != (left == 0) || works != nil && *works != (SeenWorks{left, hands}) {
			t.Fatalf("tick %d: %+v, for %d cells and %d people", second, works, left, hands)
		}
		ended = ended || slices.ContainsFunc(got.Events, func(e Told) bool { return e.Kind == domain.WorksDone })
	}
	if !ended || quiet < 100 || working < 50 {
		t.Errorf("ended: %v, %d news without works, %d times someone at it", ended, quiet, working)
	}
	// In the journal, the order tells how much, never the plan.
	events, _ := l.Journal(ctx, 1<<62, 1000, true)
	kinds := map[domain.EventKind]int{}
	for _, e := range events {
		kinds[e.Kind]++
		if (e.Cells != nil) != (e.Kind == domain.WorksOrdered) || e.Cells != nil && *e.Cells != 50 || e.Kind == domain.WorkTaken && e.Who == nil {
			t.Errorf("got %+v", e)
		}
	}
	if kinds[domain.WorksOrdered] != 1 || kinds[domain.WorksDone] != 1 || kinds[domain.WorkTaken] == 0 {
		t.Errorf("got %v", kinds)
	}
	few, _ := l.Journal(ctx, 1<<62, 1000, false)
	if slices.ContainsFunc(few, func(e Told) bool { return e.Kind.Choice() }) || len(few) == 0 {
		t.Errorf("without the choices, who goes to work is left out: %+v", few)
	}
}

// The things of the deck are told as they come and go, and only then.
func TestThePagesFollowTheThings(t *testing.T) {
	l := wake(t, &memory{}, start)
	welcome, news, stop := l.Follow()
	defer stop()
	if welcome.Deck.Things == nil || len(welcome.Deck.Things) != 0 {
		t.Fatalf("the pages expect an empty list: %+v", welcome.Deck.Things)
	}
	reserve := domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 30, Z: 21}}
	printer := domain.Thing{Kind: domain.Printer, At: domain.Cell{X: 40, Z: 21}, Way: domain.Bow}
	alone, err := l.Draft([]domain.Gesture{{Thing: &printer}})
	if err != nil || alone.Refusal == nil || alone.Refusal.Why != domain.NoReserve || len(alone.Target.Things) != 1 || domain.Cells(alone.Refusal.Strips) != 16 {
		t.Fatalf("a printer alone: %+v, %v", alone.Refusal, err)
	}
	draft, err := l.Draft([]domain.Gesture{{Thing: &printer}, {Thing: &reserve}})
	if err != nil || draft.Refusal != nil || domain.Cells(draft.Changes) != 32 || draft.Unchanged {
		t.Fatalf("got %+v, %v", draft.Refusal, err)
	}
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: draft.Target}); err != nil {
		t.Fatal(err)
	}
	shown, told := welcome.Deck.Things, 0
	for second := 1; second <= 1000; second++ {
		l.Advance(after(second))
		got, world := <-news, l.Copy()
		if got.Things != nil {
			shown, told = *got.Things, told+1
		}
		if !slices.Equal(shown, world.Deck.Things) {
			t.Fatalf("tick %d: the page has %+v", second, shown)
		}
		if got.Seen.Works == nil {
			break
		}
	}
	if told != 2 || !slices.Equal(shown, []domain.Thing{reserve, printer}) {
		t.Errorf("told %d times: %+v", told, shown)
	}
}

// The marks of an order show at once, but those where a wall of today is still to be taken away.
func TestThePagesFollowTheMarks(t *testing.T) {
	l := wake(t, &memory{}, start)
	first, _, leave := l.Follow()
	leave()
	if first.Marks == nil || first.Painted == nil || len(first.Marks)+len(first.Painted) != 0 {
		t.Fatalf("the pages expect empty lists: %+v, %+v", first.Marks, first.Painted)
	}
	_, news, stop := l.Follow()
	defer stop()
	arrow := domain.Mark{Kind: domain.Arrow, From: domain.Cell{X: 30, Z: 22}, To: domain.Cell{X: 33, Z: 23}, Way: domain.Stern}
	line := domain.Mark{Kind: domain.Line, From: domain.Cell{X: 5, Z: 17}, To: domain.Cell{X: 5, Z: 21}} // over the wall of the dormitory
	hole := domain.Stroke{As: domain.Corridor, From: domain.Cell{X: 5, Z: 19}, To: domain.Cell{X: 5, Z: 19}}
	draft, err := l.Draft([]domain.Gesture{{Mark: &arrow}, {Stroke: &hole}, {Mark: &line}})
	if err != nil || draft.Refusal != nil || draft.Unchanged || !reflect.DeepEqual(draft.Marks, []domain.Mark{arrow, line}) {
		t.Fatalf("got %+v, %v", draft, err)
	}
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: draft.Target, Marks: draft.Marks}); err != nil {
		t.Fatal(err)
	}
	painted := []domain.Mark(nil)
	for second := 1; second <= 200; second++ {
		l.Advance(after(second))
		got, world := <-news, l.Copy()
		if (got.Marks != nil) != (second == 1) || got.Marks != nil && !reflect.DeepEqual(*got.Marks, draft.Marks) {
			t.Fatalf("tick %d: the marks ordered are only told when they change: %+v", second, got.Marks)
		}
		if got.Painted != nil {
			if slices.Equal(*got.Painted, painted) {
				t.Fatalf("tick %d: nothing new shows", second)
			}
			painted = *got.Painted
		}
		want := []domain.Mark{arrow}
		if world.Deck.Under(hole.From).Walkable() {
			want = append(want, line)
		}
		if !slices.Equal(painted, want) {
			t.Fatalf("tick %d: %+v shows", second, painted)
		}
	}
	if len(painted) != 2 {
		t.Error("the wall is still there")
	}
	if same, _ := l.Draft(nil); !same.Unchanged || len(same.Marks) != 2 {
		t.Errorf("a draft starts from the marks ordered: %+v", same.Marks)
	}
	if only, _ := l.Draft([]domain.Gesture{{Rub: &domain.Rub{From: arrow.From, To: arrow.From}}}); only.Unchanged || len(only.Changes) != 0 || len(only.Marks) != 1 {
		t.Errorf("rubbing out is a change: %+v", only.Marks)
	}
	events, _ := l.Journal(ctx, 1<<62, 1000, true)
	at := slices.IndexFunc(events, func(e Told) bool { return e.Kind == domain.WorksOrdered })
	if e := events[at]; *e.Cells != 1 || *e.Added != 2 || *e.Rubbed != 0 {
		t.Errorf("got %+v", e)
	}
}

func TestMarksThatNoPageSendsAreRefused(t *testing.T) {
	l := wake(t, &memory{}, start)
	onAWall := domain.Mark{Kind: domain.Line, From: domain.Cell{X: 5, Z: 19}, To: domain.Cell{X: 9, Z: 19}}
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: domain.FirstDeck(), Marks: []domain.Mark{onAWall}}); !errors.Is(err, ErrTarget) {
		t.Errorf("got %v", err)
	}
}

func TestATargetThatFitsNoDeckIsRefused(t *testing.T) {
	l := wake(t, &memory{}, start)
	deck := domain.FirstDeck()
	hole := painted(deck, "C")
	hole.Rows[30] = strings.ReplaceAll(hole.Rows[30], "H", "E")
	for name, target := range map[string]domain.Deck{"none": {}, "a hole in the hull": hole, "another sign": painted(deck, "Z")} {
		if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: target}); !errors.Is(err, ErrTarget) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := l.Intervene(domain.Order{Kind: domain.OrderWorks, By: "a@example.com", Target: painted(deck, "C")}); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("it is not for the admins: %v", err)
	}
	l.Advance(after(1))
	if world := l.Copy(); !reflect.DeepEqual(world.Target, deck) {
		t.Error("an order refused was taken")
	}
}

// Stopped in the middle of the works, the server lives what it missed: they are done when it is back.
func TestAStopDuringTheWorksIsLivedAgain(t *testing.T) {
	order := domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: painted(domain.FirstDeck(), "P")}
	store := &memory{}
	stopped, never := wake(t, store, start), wake(t, &memory{}, start)
	for _, l := range []*LivingWorld{stopped, never} {
		if err := l.Decide(order); err != nil {
			t.Fatal(err)
		}
		pass(l, 0, 40, false)
	}
	if err := stopped.Save(ctx); err != nil {
		t.Fatal(err)
	}
	if works := see(stopped.Copy()).Works; works == nil || works.Left == 50 {
		t.Fatalf("it is not the middle: %+v", works)
	}
	back := wake(t, store, after(5000))
	_, news, stop := back.Follow()
	defer stop()
	catchUp(t, back, after(5000))
	pass(never, 40, 4960, false)
	if !reflect.DeepEqual(back.Copy(), never.Copy()) || !reflect.DeepEqual(back.Copy().Deck, order.Target) {
		t.Error("the works are not those of a world that never stopped")
	}
	// The news of a long stop hold all that changed.
	if got := <-news; domain.Cells(got.Built) == 0 || got.Target != nil {
		t.Errorf("got %+v", got.Built)
	}
}

// common is a zone of 10 by 5 cells in the corridor.
var common = domain.Stroke{As: domain.Common, From: domain.Cell{X: 30, Z: 21}, To: domain.Cell{X: 39, Z: 25}}

func area(d Draft, place domain.Place) float64 {
	return d.Areas[slices.IndexFunc(d.Areas, func(a Area) bool { return a.Place == place })].SquareMetres
}

// What a draft shows is what the deck becomes, once ordered. Trying it changes nothing, not even what chance will give.
func TestADraftShowsWhatAnOrderWouldDo(t *testing.T) {
	l, alone := wake(t, &memory{}, start), wake(t, &memory{}, start)
	pass(l, 0, 5, false)
	pass(alone, 0, 5, false)
	empty, err := l.Draft(nil)
	if err != nil || !reflect.DeepEqual(empty.Target, domain.FirstDeck()) || empty.Changes == nil || len(empty.Changes) != 0 || empty.Refusal != nil {
		t.Errorf("an empty draft: %+v, %v", empty.Changes, err)
	}
	if len(empty.Areas) != len(domain.Zones) || area(empty, domain.Common) != 0 || area(empty, domain.Corridor) != 608./4 {
		t.Errorf("areas: %+v", empty.Areas)
	}
	draft, err := l.Draft(gestures([]domain.Stroke{common}))
	if err != nil || !reflect.DeepEqual(draft.Target, painted(domain.FirstDeck(), "C")) || domain.Cells(draft.Changes) != 50 || draft.Refusal != nil {
		t.Errorf("a common zone: %+v, %v", draft.Changes, err)
	}
	if area(draft, domain.Common) != 12.5 || area(draft, domain.Corridor) != 558./4 {
		t.Errorf("areas: %+v", draft.Areas)
	}
	if !reflect.DeepEqual(l.Copy(), alone.Copy()) {
		t.Error("a draft changed the world")
	}
	pass(l, 5, 100, false)
	pass(alone, 5, 100, false)
	if !reflect.DeepEqual(l.Copy(), alone.Copy()) || l.Copy().Vigil != alone.Copy().Vigil {
		t.Error("a draft changed what comes after")
	}
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: draft.Target}); err != nil {
		t.Fatal(err)
	}
	pass(l, 105, 300, false)
	if !reflect.DeepEqual(l.Copy().Deck, draft.Target) {
		t.Error("the deck is not the one shown")
	}
	// The next draft is on what was ordered.
	if next, _ := l.Draft(nil); !reflect.DeepEqual(next.Target, draft.Target) || len(next.Changes) != 0 {
		t.Errorf("the draft after: %+v", next.Changes)
	}
}

func TestADraftTellsWhyItIsRefused(t *testing.T) {
	l := wake(t, &memory{}, start)
	// All of the dormitory, but its first 3 rows and a half: 24 cells of its lowest rows.
	draft, err := l.Draft(gestures([]domain.Stroke{{As: domain.Brig, From: domain.Cell{X: 0, Z: 0}, To: domain.Cell{X: 38, Z: 17}}, {As: domain.Brig, From: domain.Cell{X: 26, Z: 18}, To: domain.Cell{X: 38, Z: 18}}}))
	if err != nil || draft.Refusal == nil {
		t.Fatalf("got %+v, %v", draft.Refusal, err)
	}
	dormitory := domain.Dormitory
	want := SeenRefusal{Why: domain.TooSmall, Room: &dormitory, Least: 9, Strips: []domain.Strip{{X: 2, Z: 18, Long: 24, As: domain.Dormitory}}}
	if !reflect.DeepEqual(*draft.Refusal, want) || area(draft, domain.Dormitory) != 6 {
		t.Errorf("got %+v, with %v", draft.Refusal, area(draft, domain.Dormitory))
	}
	if draft.Target.Count(domain.Dormitory) != 24 {
		t.Error("the target is given all the same")
	}
	// Sent all the same, it changes neither the world nor the journal.
	alone := wake(t, &memory{}, start)
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: draft.Target}); err != nil {
		t.Fatal(err)
	}
	pass(l, 0, 3, false)
	pass(alone, 0, 3, false)
	told, _ := l.Journal(ctx, 1<<62, 1000, true)
	same, _ := alone.Journal(ctx, 1<<62, 1000, true)
	if !reflect.DeepEqual(l.Copy(), alone.Copy()) || !reflect.DeepEqual(told, same) {
		t.Error("a refused target changed something")
	}
	// A stroke that makes it too small, mended by the next.
	if draft, _ := l.Draft(gestures([]domain.Stroke{{As: domain.Brig, From: domain.Cell{X: 0, Z: 0}, To: domain.Cell{X: 38, Z: 18}}, {As: domain.Dormitory, From: domain.Cell{X: 50, Z: 30}, To: domain.Cell{X: 58, Z: 33}}})); draft.Refusal != nil {
		t.Errorf("36 cells elsewhere are enough: %+v", draft.Refusal)
	}
	// A room closed on all sides, then its door, which must fit.
	box := []domain.Stroke{{As: domain.Wall, From: domain.Cell{X: 20, Z: 34}, To: domain.Cell{X: 31, Z: 34}}, {As: domain.Wall, From: domain.Cell{X: 31, Z: 34}, To: domain.Cell{X: 31, Z: 45}}, {As: domain.Wall, From: domain.Cell{X: 20, Z: 34}, To: domain.Cell{X: 20, Z: 45}}}
	if draft, _ := l.Draft(gestures(box)); draft.Refusal == nil || draft.Refusal.Why != domain.CutOff || draft.Refusal.Room != nil || domain.Cells(draft.Refusal.Strips) != 110 {
		t.Errorf("no way in: %+v", draft.Refusal)
	}
	door := func(x int) domain.Stroke {
		return domain.Stroke{As: domain.Door, From: domain.Cell{X: x, Z: 34}, To: domain.Cell{X: x, Z: 34}}
	}
	if draft, _ := l.Draft(gestures(append(slices.Clone(box), door(25)))); draft.Refusal != nil || draft.Target.Count(domain.Door) != 20 {
		t.Errorf("with a door: %+v", draft.Refusal)
	}
	if draft, _ := l.Draft(gestures(append(slices.Clone(box), door(33)))); !reflect.DeepEqual(draft.Refusal, &SeenRefusal{Why: domain.NoDoor, Strips: []domain.Strip{{X: 33, Z: 34, Long: 1, As: domain.Engines}}}) || draft.Target.Count(domain.Wall) != 170+34 {
		t.Errorf("no wall there: it comes before the rest: %+v", draft.Refusal)
	}
	if _, err := l.Draft(gestures([]domain.Stroke{{As: domain.Hull}})); !errors.Is(err, domain.ErrDraft) {
		t.Errorf("hull: %v", err)
	}
}

func TestALongDraftIsQuick(t *testing.T) {
	l := wake(t, &memory{}, start)
	var strokes []domain.Stroke
	for i := range domain.LongestDraft {
		strokes = append(strokes, domain.Stroke{As: domain.Zones[i%len(domain.Zones)], From: domain.Cell{}, To: domain.Cell{X: 79, Z: 47}})
	}
	quickest := time.Hour // the machine may be busy with something else
	for range 20 {
		began := time.Now()
		if _, err := l.Draft(gestures(strokes)); err != nil {
			t.Fatal(err)
		}
		quickest = min(quickest, time.Since(began))
	}
	t.Logf("a hundred strokes over the whole deck: %v", quickest)
	if quickest > 5*time.Millisecond {
		t.Errorf("it took %v", quickest)
	}
}

func TestTheSandboxLivesAHundredDaysInLessThanFiveSeconds(t *testing.T) {
	sandbox := &Sandbox{World: wake(t, &memory{}, start), Now: time.Now}
	forecast, err := sandbox.Forecast(ctx, 100)
	if err != nil || forecast.Ms >= 5000 {
		t.Errorf("%d ms, %v", forecast.Ms, err)
	}
}

// gestures puts strokes in a draft.
func gestures(strokes []domain.Stroke) []domain.Gesture {
	out := make([]domain.Gesture, len(strokes))
	for i := range strokes {
		out[i].Stroke = &strokes[i]
	}
	return out
}

// workshop is a world with a reserve and a printer made by those aboard, and the last second lived.
func workshop(t *testing.T) (l *LivingWorld, printer domain.Thing, last int) {
	t.Helper()
	l = wake(t, &memory{}, start)
	reserve := domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 30, Z: 21}}
	printer = domain.Thing{Kind: domain.Printer, At: domain.Cell{X: 40, Z: 21}, Way: domain.Bow}
	draft, err := l.Draft([]domain.Gesture{{Thing: &printer}, {Thing: &reserve}})
	if err != nil || draft.Refusal != nil {
		t.Fatalf("got %+v, %v", draft.Refusal, err)
	}
	if err := l.Decide(domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: draft.Target}); err != nil {
		t.Fatal(err)
	}
	for last = 1; len(l.Copy().Printers) == 0; last++ {
		if last > 1000 {
			t.Fatal("the printer is not made")
		}
		l.Advance(after(last))
	}
	return l, printer, last - 1
}

// Joining the news to the welcome gives the printers, the stock and what robots carry as they are, from the recipe to the last cube.
func TestThePagesFollowTheCubes(t *testing.T) {
	l, printer, last := workshop(t)
	welcome, news, stop := l.Follow()
	defer stop()
	if !reflect.DeepEqual(welcome.Stock, []SeenStock{{"iron_ore", 32, 0, 0, 0, 32}, {"coal", 32, 0, 0, 0, 32}, {"copper_ore", 0, 0, 0, 0, 0}, {"steel", 0, 0, 0, 0, 0}}) {
		t.Fatalf("one there is none of is told too: %+v", welcome.Stock)
	}
	if want := []SeenPrinter{{At: printer.At, Inputs: make([]SeenPile, 4), Output: []string{}, State: domain.NoRecipe}}; !reflect.DeepEqual(welcome.Printers, want) {
		t.Fatalf("a new printer: %+v", welcome.Printers)
	}
	printers, stock, people := welcome.Printers, welcome.Stock, map[domain.Who]SeenPerson{}
	for _, p := range welcome.Crew {
		people[p.Who] = p
	}
	orders := map[int]domain.Order{ // in seconds after the printer is there
		20:  {Kind: domain.SetRecipe, By: "p@example.com", At: printer.At, Recipe: steelRecipe},
		300: {Kind: domain.OrderWorks, By: "p@example.com", Target: domain.FirstDeck()},
	}
	quiet, carried, hidden, left, states := 0, 0, 0, 0, map[domain.Printing]int{}
	for second := 1; len(printers) > 0; second++ {
		if second > 2000 {
			t.Fatalf("it is still there: %+v", printers)
		}
		if order, asked := orders[second]; asked {
			if err := l.Decide(order); err != nil {
				t.Fatal(err)
			}
		}
		l.Advance(after(last + second))
		got, world := <-news, l.Copy()
		if got.Printers == nil || got.Gone == nil {
			t.Fatal("the pages expect lists")
		}
		if len(got.Printers) == 0 && got.Stock == nil {
			quiet++
		}
		printers = slices.DeleteFunc(slices.Clone(printers), func(p SeenPrinter) bool {
			return slices.Contains(got.Gone, p.At) || slices.ContainsFunc(got.Printers, func(other SeenPrinter) bool { return other.At == p.At })
		})
		if printers = append(printers, got.Printers...); !reflect.DeepEqual(printers, seePrinters(world)) {
			t.Fatalf("second %d: the page has %+v", second, printers)
		}
		if got.Stock != nil {
			if slices.Equal(*got.Stock, stock) {
				t.Fatalf("second %d: told, and the same", second)
			}
			stock = *got.Stock
		}
		if !slices.Equal(stock, seeStock(world)) {
			t.Fatalf("second %d: the page has %+v", second, stock)
		}
		// The columns add up, also while a cube is made or carried: a cube of steel is one of each that is gone.
		for i, s := range stock {
			if s.Total != s.Stock+s.Printers+s.Capsules+s.Robots || i < 2 && s.Total+stock[3].Total != 32 {
				t.Fatalf("second %d: %+v", second, stock)
			}
		}
		for _, p := range got.Crew {
			people[p.Who] = p
		}
		for _, p := range seeCrew(world) {
			mine := people[p.Who]
			if mine.Walked, p.Walked = nil, nil; !reflect.DeepEqual(mine, p) {
				t.Fatalf("second %d: the page has %+v, not %+v", second, mine, p)
			}
		}
		robots := map[string]int{}
		for _, p := range people {
			if (p.Thing != nil) != (p.Site != nil && p.Doing != domain.Works && !works(world, p.Who)) || p.Thing != nil && p.Doing != domain.Walks && p.Doing != domain.Carries {
				t.Fatalf("second %d: %+v", second, p)
			}
			if p.Load == nil {
				continue
			}
			robots[*p.Load]++
			carried++
			if to := *p.Thing; to == domain.Reserve && *p.Load != "steel" && second < 300 || to == domain.Printer && *p.Load == "steel" {
				t.Fatalf("second %d: %s goes to a %s", second, *p.Load, to)
			}
		}
		for _, s := range stock {
			if robots[s.Material] != s.Robots {
				t.Fatalf("second %d: the page sees %v on robots, not %+v", second, robots, s)
			}
		}
		if len(printers) == 0 {
			break
		}
		p := printers[0]
		states[p.State]++
		if p.Held != (second >= 300) || (p.Left != nil) != (p.State == domain.Prints) || (p.Lacks != nil) != (p.State == domain.Lacks) {
			t.Fatalf("second %d: %+v", second, p)
		}
		if p.Left == nil {
			left = 0
			continue
		}
		if now := *p.Left; now < 1 || now != left-1 && !(left <= 1 && (now == 30 || now == 31)) {
			t.Fatalf("second %d: from %d s left to %d", second, left, now)
		}
		left = *p.Left
		if piles := p.Inputs[0].Cubes + p.Inputs[1].Cubes; left < 30 && stock[0].Printers+stock[1].Printers == piles+2 {
			hidden++ // the one being made
		}
	}
	if quiet < 19 || carried < 20 || hidden < 100 || states[domain.Lacks] == 0 || states[domain.Leaves] == 0 || states[domain.Prints] < 200 {
		t.Errorf("%d quiet, %d carried, %d being made, %v", quiet, carried, hidden, states)
	}
}

// works tells whether someone is at a work, or on their way: its cell may be the one of a thing too.
func works(w domain.World, who domain.Who) bool {
	return slices.ContainsFunc(w.Crew, func(p domain.Person) bool { return p.Who == who && p.Task == domain.Works })
}

// A recipe is chosen for all, stays when nobody watches any more, and the last order wins.
func TestAPlayerChoosesARecipe(t *testing.T) {
	l, printer, last := workshop(t)
	set := func(recipe domain.RecipeKind) domain.Order {
		return domain.Order{Kind: domain.SetRecipe, By: "p@example.com", At: printer.At, Recipe: recipe}
	}
	recipe := func() domain.RecipeKind { return l.Copy().Printers[0].Recipe }
	if err := l.Intervene(set(steelRecipe)); !errors.Is(err, ErrUnknownOrder) {
		t.Errorf("it is not for the admins: %v", err)
	}
	for _, order := range []domain.Order{set(steelRecipe), set(0)} {
		if err := l.Decide(order); err != nil {
			t.Fatal(err)
		}
	}
	if pass(l, last, 1, true); recipe() != 0 {
		t.Error("the last order wins")
	}
	if err := l.Decide(set(steelRecipe)); err != nil {
		t.Fatal(err)
	}
	pass(l, last+1, 1, true)
	pass(l, last+2, 200, false)
	if l.Copy().Watched || recipe() != steelRecipe || l.Copy().Stock[steel] == 0 {
		t.Errorf("nobody watches, and it goes on: %+v", l.Copy().Printers[0])
	}
	events, _ := l.Journal(ctx, 1<<62, 1000, false)
	var told []domain.EventKind
	for _, e := range slices.Backward(events) {
		if e.Recipe == nil {
			continue
		}
		told = append(told, e.Kind)
		if *e.At != printer.At || (e.By == "p@example.com") != (e.Why == domain.ByPlayer) {
			t.Errorf("got %+v", e)
		}
	}
	if !slices.Equal(told, []domain.EventKind{domain.RecipeSet, domain.RecipeDropped, domain.RecipeSet, domain.PrinterBegan}) {
		t.Errorf("got %v", told)
	}
}

// The journal says which recipe, what a printer lacks, and who goes to carry.
func TestWhatIsToldOfThePrinters(t *testing.T) {
	who := domain.Who{Robot: 7}
	at := domain.Cell{X: 40, Z: 21}
	told := tell(sample.Lore, atlas, []domain.Event{
		{Kind: domain.RecipeSet, At: at, Recipe: "steel"},
		{Kind: domain.PrinterStopped, Why: domain.ByLack, At: at, Recipe: "steel", Material: "coal"},
		{Kind: domain.PrinterStopped, Why: domain.ByFull, At: at, Recipe: "steel"},
		{Kind: domain.CarryingTaken, Who: who},
	})
	for i, e := range told[:3] {
		if e.Recipe == nil || *e.Recipe != "Acier" || e.At == nil || *e.At != at || (e.Material != nil) != (i == 1) || e.Who != nil {
			t.Errorf("%d: %+v", i, e)
		}
	}
	if *told[1].Material != "Charbon" || told[3].Recipe != nil || told[3].At != nil || told[3].Who == nil || *told[3].Who != who {
		t.Errorf("got %+v", told)
	}
}

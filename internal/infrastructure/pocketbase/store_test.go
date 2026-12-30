package pocketbase

import (
	"context"
	_ "embed"
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
	_ "github.com/yroffin/imperika/migrations"
)

// Ranks in the file of the tests.
const (
	first  domain.System = 1
	second domain.System = 2

	planetB domain.Planet = 1
	planetD domain.Planet = 3
	planetG domain.Planet = 6
)

var ctx = context.Background()

func newApp(t *testing.T) core.App {
	t.Helper()
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	return app
}

func newStore(t *testing.T) Store {
	t.Helper()
	return Store{App: newApp(t), Lore: sample.Lore}
}

// older reads a world as it was saved, before anything is made of what it lacks.
func older(t *testing.T, state string) domain.World {
	t.Helper()
	world := domain.World{Lore: sample.Lore}
	must(t, decode([]byte(state), sample.Lore, &world))
	return world
}

func technologies(ids ...string) (some []domain.Technology) {
	for _, id := range ids {
		some = append(some, sample.Lore.Technology(id))
	}
	return some
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheWorldAndItsJournalAreFoundAgain(t *testing.T) {
	store := newStore(t)
	if _, found, err := store.Load(ctx); found || err != nil {
		t.Fatalf("an empty database has no world: %v, %v", found, err)
	}
	world, born := domain.NewWorld(sample.Lore, math.MaxUint64) // the largest seed: no digit may be lost
	at := time.Date(2026, 12, 27, 1, 2, 3, 456789, time.UTC)
	must(t, store.Save(ctx, domain.Saved{World: world, At: at}, born))
	for range 100 { // until someone has chosen, and walks
		var some []domain.Event
		world, some = domain.Step(world, domain.Input{})
		born = append(born, some...)
	}
	must(t, store.Save(ctx, domain.Saved{World: world, At: at}, born[1:]))
	next, told := domain.Step(world, domain.Input{Watched: true, Orders: []domain.Order{{Kind: domain.LiftVigil, By: "a@example.com"}}})
	must(t, store.Save(ctx, domain.Saved{World: next, At: at.Add(time.Second)}, told))

	saved, found, err := store.Load(ctx)
	must(t, err)
	if !found || !reflect.DeepEqual(saved.World, next) || !saved.At.Equal(at.Add(time.Second)) {
		t.Errorf("got %+v, %v", saved, found)
	}
	events, err := store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(born, told)) {
		t.Errorf("got %+v", events)
	}
	if events, err = store.Events(ctx, 3, 1, true); err != nil || len(events) != 1 || events[0].Seq != 2 {
		t.Errorf("before 3, one at most: %+v, %v", events, err)
	}
}

func TestASaveIsAllOrNothing(t *testing.T) {
	store := newStore(t)
	world, born := domain.NewWorld(sample.Lore, 1)
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, born))
	next, _ := domain.Step(world, domain.Input{})
	if err := store.Save(ctx, domain.Saved{World: next, At: time.Now()}, born); err == nil {
		t.Fatal("the same event twice must be refused")
	}
	if saved, _, _ := store.Load(ctx); saved.World.Tick != 0 {
		t.Error("the world went on without its journal")
	}
}

func TestAWorldOfAnotherFormatIsRefused(t *testing.T) {
	store := newStore(t)
	world, born := domain.NewWorld(sample.Lore, 1)
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, born))
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 99)
	must(t, store.App.Save(record))
	if _, _, err := store.Load(ctx); err == nil {
		t.Error("it would be replaced by a new world")
	}
}

func latestFirst(parts ...[]domain.Event) []domain.Event {
	all := slices.Concat(parts...)
	slices.Reverse(all)
	return all
}

//go:embed testdata/world-format-1.json
var worldFormat1 string

func TestAWorldWithoutPeopleGetsThem(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	at := time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC)
	record.Set("format", 1)
	record.Set("reached", at.Format(time.RFC3339Nano))
	record.Set("state", worldFormat1)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	if !found || len(saved.World.Crew) != 36 || !saved.At.Equal(at) {
		t.Fatalf("found %v, %d people, at %v", found, len(saved.World.Crew), saved.At)
	}
	if again, _, _ := store.Load(ctx); !reflect.DeepEqual(again, saved) {
		t.Error("read twice, it must get the same people")
	}
	old := older(t, worldFormat1)
	kept := saved.World
	kept.Crew, kept.Random = nil, old.Random // the lots drawn for the crew
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	old = domain.Moor(old, domain.Site{System: first, Planet: planetB}, 2)
	if !reflect.DeepEqual(kept, old) {
		t.Errorf("something was lost: %+v", kept)
	}
	next, told := domain.Step(saved.World, domain.Input{})
	must(t, store.Save(ctx, domain.Saved{World: next, At: at}, told))
	if again, _, err := store.Load(ctx); err != nil || !reflect.DeepEqual(again.World, next) {
		t.Errorf("saved again, it differs: %v", err)
	}
}

//go:embed testdata/world-format-2.json
var worldFormat2 string

func TestAWorldInTilesKeepsItsPeople(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 2)
	record.Set("reached", time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat2)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	want := older(t, worldFormat2)
	want.Deck, want.Target = domain.FirstDeck(), domain.FirstDeck()
	want.Stock = sample.Lore.FirstStock()
	want = domain.Equip(want)
	if !found || !reflect.DeepEqual(saved.World, domain.Moor(domain.GiveNeeds(want), domain.Site{System: first, Planet: planetB}, 2)) {
		t.Errorf("only the deck, the needs and the voyage must change: %+v", saved.World)
	}
	walking := 0
	for _, p := range saved.World.Crew {
		if p.Walking() {
			walking++
		} else if saved.World.Deck.Under(p.At) != p.Room {
			t.Errorf("%+v is no longer in their room", p)
		}
		for _, cell := range append([]domain.Cell{p.At}, p.Path...) {
			if !saved.World.Deck.Under(cell).Walkable() {
				t.Errorf("%+v is in a wall at %+v", p.Who, cell)
			}
		}
	}
	if walking == 0 {
		t.Error("the saved world must have people on their way")
	}
}

//go:embed testdata/world-format-3.json
var worldFormat3 string

func TestAWorldWithoutNeedsGetsThem(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 3)
	record.Set("reached", time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat3)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	if again, _, _ := store.Load(ctx); !found || !reflect.DeepEqual(again, saved) {
		t.Error("read twice, it must get the same needs")
	}
	for i := range saved.World.Crew {
		p := &saved.World.Crew[i]
		if _, _, morale := p.Needs.Points(); p.Who.Human() && morale != 70 || !p.Who.Human() && morale != 0 {
			t.Errorf("%+v", p)
		}
		p.Needs = domain.Needs{}
	}
	old := older(t, worldFormat3)
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	saved.World.Random = old.Random // the lots drawn for the needs
	if !reflect.DeepEqual(saved.World, domain.Moor(old, domain.Site{System: first, Planet: planetB}, 2)) {
		t.Error("something was lost")
	}
}

//go:embed testdata/world-format-4.json
var worldFormat4 string

func TestAWorldThatDoesNotTravelStarts(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 4)
	record.Set("reached", time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat4)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	world := saved.World
	if !found || world.UnderWay() || world.Voyage.To != planetB || world.Voyage.Arrives != world.Tick {
		t.Errorf("it must be beside planet b, just arrived: %+v", world.Voyage)
	}
	old := older(t, worldFormat4)
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	kept := world
	kept.Voyage, kept.Speed, kept.System = domain.Voyage{}, "", 0
	if !reflect.DeepEqual(kept, old) {
		t.Error("something was lost")
	}

	// It leaves 5 days later, and the planet is found again in the journal.
	for range 5 * domain.TicksPerDay {
		var told []domain.Event
		world, told = domain.Step(world, domain.Input{})
		if world.UnderWay() != (world.Tick == old.Tick+5*domain.TicksPerDay) {
			t.Fatalf("under way at tick %d, from %d", world.Tick, old.Tick)
		}
		if !world.UnderWay() {
			continue
		}
		must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told))
		events, err := store.Events(ctx, math.MaxInt64, 100, true)
		must(t, err)
		if !reflect.DeepEqual(events, latestFirst(told)) || !slices.ContainsFunc(events, func(e domain.Event) bool { return e.Planet == "b" }) {
			t.Errorf("got %+v", events)
		}
	}
	if again, _, err := store.Load(ctx); err != nil || !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %v", err)
	}
}

//go:embed testdata/world-format-5.json
var worldFormat5 string

func TestAWorldWithoutCourseHasNoChoice(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 5)
	record.Set("reached", time.Date(2026, 12, 28, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat5)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat5)
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	old.Speed, old.System = domain.Cruise, first
	if !found || saved.World.Next != 0 || !saved.World.UnderWay() || !reflect.DeepEqual(saved.World, old) {
		t.Errorf("it goes on with its voyage, with no choice made: %d, %+v", saved.World.Next, saved.World.Voyage)
	}

	// A choice is found again after a stop, and so is its event.
	chosen, told := domain.Step(saved.World, domain.Input{Orders: []domain.Order{
		{Kind: domain.ChooseCourse, By: "p@example.com", Planet: planetD, Stop: saved.World.Stop()}}})
	must(t, store.Save(ctx, domain.Saved{World: chosen, At: saved.At}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if again.World.Next != planetD || !reflect.DeepEqual(again.World, chosen) {
		t.Errorf("saved again, it differs: %d", again.World.Next)
	}
	events, err := store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) || !slices.ContainsFunc(events, func(e domain.Event) bool { return e.Kind == domain.CourseChosen && e.By == "p@example.com" }) {
		t.Errorf("got %+v", events)
	}
}

//go:embed testdata/world-format-6.json
var worldFormat6 string

func TestAWorldWithoutSpeedIsAtCruise(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 6)
	record.Set("reached", time.Date(2026, 12, 28, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat6)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat6)
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	due := old.Voyage.Arrives
	old.Speed, old.System = domain.Cruise, first
	if !found || !reflect.DeepEqual(saved.World, old) || old.Next != planetD {
		t.Errorf("nothing else may change: %q, %+v", saved.World.Speed, saved.World.Voyage)
	}
	world := saved.World
	for world.UnderWay() {
		world, _ = domain.Step(world, domain.Input{})
	}
	if world.Tick != due {
		t.Errorf("arrived at %d, due at %d", world.Tick, due)
	}

	// A change on the way is found again after a stop, and so is its event.
	fast, told := domain.Step(saved.World, domain.Input{Orders: []domain.Order{{Kind: domain.SetSpeed, By: "p@example.com", Speed: domain.Fast}}})
	must(t, store.Save(ctx, domain.Saved{World: fast, At: saved.At}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if len(fast.Changes) != 1 || !reflect.DeepEqual(again.World, fast) {
		t.Errorf("saved again, it differs: %+v", again.World.Changes)
	}
	events, err := store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) || !slices.ContainsFunc(events, func(e domain.Event) bool { return e.Kind == domain.SpeedSet && e.Speed == domain.Fast }) {
		t.Errorf("got %+v", events)
	}
}

//go:embed testdata/world-format-7.json
var worldFormat7 string

func TestAWorldOfBeforeTheSystemsIsInTheFirst(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 7)
	record.Set("reached", time.Date(2026, 12, 28, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat7)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat7)
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	old.System = first
	if !found || !reflect.DeepEqual(saved.World, old) {
		t.Errorf("nothing else may change: %d, %+v", saved.World.System, saved.World.Voyage)
	}
	world, told := saved.World, []domain.Event(nil)
	for world.UnderWay() {
		world, told = domain.Step(world, domain.Input{})
	}
	if world.Tick != old.Voyage.Arrives || world.Next != planetG || world.Speed != domain.Slow {
		t.Errorf("its voyage goes on: %d, %d, %q", world.Tick, world.Next, world.Speed)
	}

	// It may jump at once, and a jump is found again after a stop, with its events.
	leaps, asked := domain.Step(world, domain.Input{Orders: []domain.Order{{Kind: domain.PrepareJump, By: "p@example.com", System: second, Stop: world.Stop()}}})
	must(t, store.Save(ctx, domain.Saved{World: leaps, At: saved.At}, asked))
	again, _, err := store.Load(ctx)
	must(t, err)
	if !leaps.Held() || !reflect.DeepEqual(again.World, leaps) {
		t.Errorf("saved again, it differs: %+v", again.World.Jump)
	}
	if events, err := store.Events(ctx, math.MaxInt64, 100, true); err != nil || !reflect.DeepEqual(events, latestFirst(asked)) {
		t.Errorf("got %+v, %v", events, err)
	}
	_, err = store.App.DB().NewQuery("DELETE FROM journal").Execute()
	must(t, err)

	// Both systems have a planet b: the journal tells which. A line without a system is older than the second one.
	other := domain.Event{Seq: told[len(told)-1].Seq + 1, Kind: domain.ArkLeft, Why: domain.ByTime, Planet: "b", System: "hd136352"}
	told = append(told, other)
	must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told))
	events, err := store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) {
		t.Errorf("got %+v", events)
	}
	_, err = store.App.DB().NewQuery("UPDATE journal SET system = ''").Execute()
	must(t, err)
	events, err = store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	for _, e := range events {
		if want := map[bool]string{true: "hd110067"}[e.Planet != ""]; e.System != want {
			t.Errorf("%+v", e)
		}
	}
}

//go:embed testdata/world-format-8.json
var worldFormat8 string

func TestAWorldWithoutTargetHasItsDeckForOne(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 8)
	record.Set("reached", time.Date(2026, 12, 28, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat8)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat8)
	was := old.Deck
	old.Deck, old.Target, old.Stock = domain.FirstDeck(), domain.FirstDeck(), sample.Lore.FirstStock()
	old = domain.Equip(old)
	if !found || !reflect.DeepEqual(saved.World, old) {
		t.Errorf("nothing else may change: %+v", saved.World.Crew)
	}
	for z, row := range was.Rows {
		if strings.ReplaceAll(old.Deck.Rows[z], "H", "#") != row {
			t.Errorf("row %d is another one", z)
		}
	}
	does := map[domain.Activity]int{}
	for _, p := range saved.World.Crew {
		does[p.Doing()]++
		if cell := append([]domain.Cell{p.At}, p.Path...)[len(p.Path)]; old.Deck.Under(cell) != p.Room {
			t.Errorf("%+v is not in their room, nor on their way to it", p)
		}
	}
	if does[domain.Walks]*does[domain.Stays]*does[domain.Eats]*does[domain.Sleeps] == 0 {
		t.Errorf("the saved world must have people doing everything: %v", does)
	}
	due := saved.World.Voyage.Arrives
	world, told := saved.World, []domain.Event(nil)
	for world.UnderWay() {
		world, _ = domain.Step(world, domain.Input{})
	}
	if world.Tick != due {
		t.Errorf("arrived at %d, due at %d", world.Tick, due)
	}

	// Stopped in the middle of works, they are found again, with who is at it, and so are their events.
	target := domain.Deck{Width: 80, Depth: 48, Rows: slices.Clone(world.Deck.Rows), Things: world.Deck.Things}
	target.Rows[24] = strings.Replace(target.Rows[24], "..........", ".CCCCPPPP.", 1)
	world, told = domain.Step(world, domain.Input{Orders: []domain.Order{{Kind: domain.OrderWorks, By: "p@example.com", Target: target}}})
	for range 40 {
		var some []domain.Event
		world, some = domain.Step(world, domain.Input{})
		told = append(told, some...)
		if slices.ContainsFunc(world.Crew, func(p domain.Person) bool { return p.Making == domain.Brig }) {
			break
		}
	}
	must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if !slices.ContainsFunc(world.Crew, func(p domain.Person) bool { return p.Task == domain.Works }) || !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %+v", again.World.Crew)
	}
	events, err := store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) || told[0].Cells != 8 || !reflect.DeepEqual(events[len(events)-1].Target, target) {
		t.Errorf("got %+v", events)
	}
	// An older world has no marks. Once painted, they are found again, and so is their event.
	if saved.World.Marks != nil {
		t.Errorf("marks: %+v", saved.World.Marks)
	}
	marks := []domain.Mark{{Kind: domain.Arrow, From: domain.Cell{X: 30, Z: 21}, To: domain.Cell{X: 33, Z: 22}, Way: domain.Bow}, {Kind: domain.Line, From: domain.Cell{X: 30, Z: 21}, To: domain.Cell{X: 40, Z: 21}}}
	painted, more := domain.Step(world, domain.Input{Orders: []domain.Order{{Kind: domain.OrderWorks, By: "p@example.com", Target: target, Marks: marks}}})
	must(t, store.Save(ctx, domain.Saved{World: painted, At: saved.At}, more))
	again, _, err = store.Load(ctx)
	must(t, err)
	if !reflect.DeepEqual(again.World, painted) || len(again.World.Marks) != 2 {
		t.Errorf("the marks: %+v", again.World.Marks)
	}
	told = append(told, more...)
	events, err = store.Events(ctx, math.MaxInt64, 100, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) || more[0].Added != 2 || !reflect.DeepEqual(more[0].Marks, marks) {
		t.Errorf("with marks, got %+v", more)
	}
	if rest, err := store.Events(ctx, math.MaxInt64, 100, false); err != nil || slices.ContainsFunc(rest, func(e domain.Event) bool { return e.Kind.Choice() }) || len(rest) == 0 || len(rest) >= len(events) {
		t.Errorf("without the choices: %+v, %v", rest, err)
	}
}

//go:embed testdata/world-format-10.json
var worldFormat10 string

// In the middle of works, with marks: nothing is lost, there is no thing, and the cubes that the ark had kept are there.
func TestAWorldWithoutThingsHasAStock(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 10)
	record.Set("reached", time.Date(2026, 12, 29, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat10)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat10)
	if len(old.Marks) != 2 || reflect.DeepEqual(old.Deck, old.Target) || old.Deck.Things != nil || old.Stock != nil {
		t.Fatal("the saved world must have marks, works under way, and nothing of what came after")
	}
	old.Stock, old.Deck.Things, old.Target.Things = sample.Lore.FirstStock(), []domain.Thing{}, []domain.Thing{}
	old = domain.Equip(old)
	if !found || !reflect.DeepEqual(saved.World, old) {
		t.Errorf("nothing else may change: %+v", saved.World.Target)
	}

	// Stopped while a thing is being made, it is found again, and so is the order.
	reserve := domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 50, Z: 21}}
	target, marks, _, err := saved.World.Target.Sketch(saved.World.Marks, []domain.Gesture{{Thing: &reserve}})
	must(t, err)
	world, told := domain.Step(saved.World, domain.Input{Orders: []domain.Order{{Kind: domain.OrderWorks, By: "p@example.com", Target: target, Marks: marks}}})
	for len(world.Deck.Things) == 0 && world.Tick < saved.World.Tick+1000 {
		world, _ = domain.Step(world, domain.Input{})
	}
	must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if len(world.Deck.Things) != 1 || !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %+v", again.World.Deck.Things)
	}
	events, err := store.Events(ctx, math.MaxInt64, 100, false)
	must(t, err)
	if last := events[len(events)-1]; last.Kind != domain.WorksOrdered || !slices.Equal(last.Target.Things, target.Things) || last.Cells != 16 {
		t.Errorf("got %+v", last)
	}
}

// Stopped while a printer works, all is found again: the cubes, who carries them, and what the journal says of it.
func TestAWorldWithAPrinterIsFoundAgain(t *testing.T) {
	store := newStore(t)
	world, _ := domain.NewWorld(sample.Lore, 3)
	at := domain.Cell{X: 30, Z: 21}
	workshop, _, _, err := world.Deck.Sketch(nil, []domain.Gesture{{Thing: &domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 14, Z: 21}}},
		{Thing: &domain.Thing{Kind: domain.Printer, At: at, Way: domain.Bow}}})
	must(t, err)
	world.Deck, world.Target = workshop, workshop
	world, _ = domain.Step(world, domain.Input{})
	world, told := domain.Step(world, domain.Input{Orders: []domain.Order{{Kind: domain.SetRecipe, By: "p@example.com", At: at, Recipe: sample.Lore.Recipe("steel")}}})
	carried := func(p domain.Person) bool { return p.Load != 0 }
	for world.Tick < 5000 && (len(world.Printers) == 0 || world.Printers[0].Making == 0 || !slices.ContainsFunc(world.Crew, carried)) {
		var more []domain.Event
		world, more = domain.Step(world, domain.Input{})
		told = append(told, more...)
	}
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if !slices.ContainsFunc(world.Crew, carried) || !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %+v", again.World.Printers)
	}
	stopped := domain.Event{Seq: told[len(told)-1].Seq + 1, Tick: world.Tick, Kind: domain.PrinterStopped, Why: domain.ByLack, At: at, Recipe: "steel", Material: "coal"}
	must(t, store.Save(ctx, again, []domain.Event{stopped}))
	events, err := store.Events(ctx, math.MaxInt64, 1000, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(append(told, stopped))) || !slices.ContainsFunc(told, func(e domain.Event) bool { return e.Kind == domain.PrinterBegan }) {
		t.Errorf("got %+v", events)
	}
}

//go:embed testdata/world-format-11.json
var worldFormat11 string

// With a printer at work, a robot that carries and a landing pad: nothing is lost, and there is no capsule until one is ordered. Stopped while
// that one is away, it is found again, with what the journal says of it.
func TestAWorldWithoutCapsulesHasNone(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 11)
	record.Set("reached", time.Date(2026, 12, 29, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat11)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat11)
	if len(old.Printers) != 1 || !slices.ContainsFunc(old.Marks, func(m domain.Mark) bool { return m.Kind == domain.Landing }) || !slices.ContainsFunc(old.Crew, func(p domain.Person) bool { return p.Load != 0 }) {
		t.Fatal("the saved world must have a printer, a landing pad, and a cube on a robot")
	}
	old = domain.Equip(old)
	if !found || !reflect.DeepEqual(saved.World, old) || saved.World.Capsules != nil || saved.World.Parting.Asked {
		t.Errorf("nothing may change: %+v", saved.World.Capsules)
	}

	world, told := saved.World, []domain.Event(nil)
	live := func(until int64, orders ...domain.Order) {
		for world.Tick < until {
			var more []domain.Event
			world, more = domain.Step(world, domain.Input{Orders: orders})
			told, orders = append(told, more...), nil
		}
	}
	live(world.Tick + 1000)
	if world.Capsules != nil {
		t.Error("a landing pad is only a mark")
	}
	pad := domain.Mark{Kind: domain.Landing, From: domain.Cell{X: 27, Z: 2}, To: domain.Cell{X: 38, Z: 13}}
	at := domain.Cell{X: 31, Z: 6}
	target, marks, _, err := world.Target.Sketch(nil, []domain.Gesture{{Mark: &pad}, {Thing: &domain.Thing{Kind: domain.Capsule, At: at}}})
	must(t, err)
	if refusal, refused := world.Refuses(target, marks...); refused {
		t.Fatalf("not a target: %+v", refusal)
	}
	live(world.Tick+500, domain.Order{Kind: domain.OrderWorks, By: "p@example.com", Target: target, Marks: marks})
	live(world.Tick+1, domain.Order{Kind: domain.StopCapsule, By: "p@example.com", At: at})
	live(world.Tick+1, domain.Order{Kind: domain.FreeCapsule, By: "p@example.com", At: at})
	for end := world.Tick + 1000; world.Tick < end && !slices.ContainsFunc(told, func(e domain.Event) bool { return e.Kind == domain.CapsuleBack }); {
		live(world.Tick + 1)
	}
	for end := world.Tick + 1000; world.Tick < end && !world.Capsules[0].Away(); {
		live(world.Tick + 1)
	}
	must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if !world.Capsules[0].Away() || !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %+v", again.World.Capsules)
	}
	events, err := store.Events(ctx, math.MaxInt64, 10_000, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) {
		t.Error("the journal differs")
	}
	kinds := map[domain.EventKind]domain.Event{}
	for _, e := range events {
		kinds[e.Kind] = e
	}
	if e := kinds[domain.CapsuleBack]; e.At != at || e.Cubes != 16 || e.Planet == "" || e.Material == "" || kinds[domain.CapsuleStopped].At != at || kinds[domain.CapsuleFreed].By != "p@example.com" {
		t.Errorf("got %+v", kinds)
	}
}

//go:embed testdata/world-format-12.json
var worldFormat12 string

// With a printer at work and a capsule away: what they do goes on, the stock keeps its numbers, and only the software for steel is there.
// Stopped during a search, it is found again, with what the journal says of it.
func TestAWorldWithoutSoftwareHasTheOneForSteel(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 12)
	record.Set("reached", time.Date(2026, 12, 29, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat12)
	must(t, store.App.Save(record))

	saved, found, err := store.Load(ctx)
	must(t, err)
	old := older(t, worldFormat12)
	if old.Printers[0].Making != sample.Lore.Recipe("steel") || !slices.ContainsFunc(old.Capsules, domain.CapsuleAt.Away) || !slices.ContainsFunc(old.Crew, func(p domain.Person) bool { return p.Load != 0 }) || old.Known != nil {
		t.Fatal("the saved world must have a printer at work, a capsule away, a cube on a robot, and no software")
	}
	want := old
	want.Known, want.Had, want.File, want.SystemsFile = technologies("steel"), []domain.Material{sample.Lore.Material("iron_ore"), sample.Lore.Material("coal")}, sample.Lore.File, sample.Lore.SystemsFile
	want.Capsules = slices.Clone(old.Capsules)
	for i := range want.Capsules {
		if c := &want.Capsules[i]; c.Away() {
			c.Way, c.Hold = 60, 16
		} else if c.Cubes > 0 {
			c.Hold = 16
		}
	}
	if !found || !reflect.DeepEqual(saved.World, want) {
		t.Errorf("nothing else may change: %+v", saved.World.Stock)
	}

	world, told := saved.World, []domain.Event(nil)
	live := func(until func() bool, orders ...domain.Order) {
		for end := world.Tick + 10_000; !until(); {
			if world.Tick == end {
				t.Fatalf("it never happens: %+v", world.Capsules)
			}
			var more []domain.Event
			world, more = domain.Step(world, domain.Input{Orders: orders})
			told, orders = append(told, more...), nil
		}
	}
	steel, plastic := sample.Lore.Material("steel"), sample.Lore.Technology("plastic")
	away := slices.IndexFunc(old.Capsules, domain.CapsuleAt.Away)
	due := world.Capsules[away].Back()
	live(func() bool { return world.Tick == due })
	if back := told[slices.IndexFunc(told, func(e domain.Event) bool { return e.Kind == domain.CapsuleBack })]; sample.Lore.Material(back.Material) != old.Capsules[away].Of || back.Cubes != 16 {
		t.Errorf("its trip goes on: %+v", back)
	}
	live(func() bool { return world.Stock[steel] > old.Stock[steel]+2 })

	order := func(kind domain.OrderKind) domain.Order {
		return domain.Order{Kind: kind, By: "p@example.com", Stop: world.Stop(), Planet: planetD, At: world.Capsules[0].At}
	}
	live(func() bool { return world.UnderWay() }, order(domain.ChooseCourse))
	live(func() bool { return !world.UnderWay() && world.Capsules[0].Cubes == 0 })
	live(func() bool { return world.Capsules[0].Searches() }, order(domain.SearchWorld))
	must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %+v", again.World.Capsules)
	}
	kept := len(told)
	live(func() bool { return world.Knows(plastic) })
	must(t, store.Save(ctx, domain.Saved{World: world, At: saved.At}, told[kept:]))
	again, _, err = store.Load(ctx)
	must(t, err)
	if !reflect.DeepEqual(again.World, world) {
		t.Errorf("with its software, it differs: %+v", again.World.Known)
	}
	events, err := store.Events(ctx, math.MaxInt64, 10_000, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) {
		t.Error("the journal differs")
	}
	last := events[slices.IndexFunc(events, func(e domain.Event) bool { return e.Kind == domain.SoftwareFound })]
	if last.Software != "plastic" || last.By != "p@example.com" || last.Planet != "d" || last.At != old.Capsules[0].At {
		t.Errorf("got %+v", last)
	}
}

//go:embed testdata/world-format-13.json
var worldFormat13 string

// put saves a world as an older server did.
func put(t *testing.T, store Store, format int, state string) {
	t.Helper()
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", format)
	record.Set("reached", time.Date(2026, 12, 29, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", state)
	must(t, store.App.Save(record))
}

// With two software, a stock by ranks, a printer at work, a robot that carries and a capsule on its way back: all goes on, and there is no
// goal until one is chosen.
func TestAWorldWithSoftwareKnowsTheirTechnologies(t *testing.T) {
	store := newStore(t)
	put(t, store, 13, worldFormat13)
	saved, found, err := store.Load(ctx)
	must(t, err)
	want := older(t, worldFormat13)
	if want.Known != nil || len(want.Capsules) != 1 || !want.Capsules[0].Away() || want.Printers[0].Making == 0 || !slices.ContainsFunc(want.Crew, func(p domain.Person) bool { return p.Load != 0 }) {
		t.Fatal("the saved world must have a printer at work, a capsule away and a cube on a robot")
	}
	want.Known = technologies("steel", "plastic")
	want.Capsules = slices.Clone(want.Capsules)
	want.Capsules[0].Way, want.Capsules[0].Hold = 60, 16
	if !found || !reflect.DeepEqual(saved.World, want) || saved.World.Goal != 0 || saved.World.Trials != nil {
		t.Errorf("nothing else may change: %+v", saved.World.Known)
	}
	for id, cubes := range map[string]int{"iron_ore": 282, "coal": 8, "steel": 32, "copper_ore": 176, "ice": 336, "lithium": 320, "plastic": 0, "drill": 0} {
		if got := saved.World.Stock[sample.Lore.Material(id)]; got != cubes {
			t.Errorf("%d cubes of %s, not %d", got, id, cubes)
		}
	}
	world, _ := domain.Reopen(saved.World)
	back := world.Capsules[0].Back()
	for world.Tick < back {
		var told []domain.Event
		world, told = domain.Step(world, domain.Input{})
		if i := slices.IndexFunc(told, func(e domain.Event) bool { return e.Kind == domain.CapsuleBack }); (i >= 0) != (world.Tick == back) || i >= 0 && (told[i].Cubes != 16 || told[i].Material != "coal") {
			t.Errorf("at %d: %+v", world.Tick, told)
		}
	}
}

// learning is a world that studies, stopped during a trial, with what happened until then: a technology known, and trials of the next.
func learning(t *testing.T) (domain.World, []domain.Event) {
	t.Helper()
	world, told := domain.NewWorld(sample.Lore, 3)
	at := domain.Cell{X: 30, Z: 21}
	workshop, _, _, err := world.Deck.Sketch(nil, []domain.Gesture{{Thing: &domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 14, Z: 21}}},
		{Thing: &domain.Thing{Kind: domain.Printer, At: at, Way: domain.Bow}}})
	must(t, err)
	world.Deck, world.Target, world.Stock = workshop, workshop, slices.Clone(world.Stock)
	for i := range world.Stock[1:] {
		world.Stock[i+1] = 100
	}
	hold := sample.Lore.Technology("hold")
	live := func(orders ...domain.Order) {
		var more []domain.Event
		world, more = domain.Step(world, domain.Input{Orders: orders})
		told = append(told, more...)
	}
	live()
	live(domain.Order{Kind: domain.ChooseGoal, By: "p@example.com", Technology: hold}, domain.Order{Kind: domain.SetStudy, By: "p@example.com", At: at})
	for world.Tick < 5000 && (world.Made(hold) < 3 || world.Printers[0].Trying == 0) {
		live()
	}
	if world.Made(hold) != 3 || world.Printers[0].Trying != hold || world.Goal != hold {
		t.Fatalf("it does not study: %+v, %+v", world.Trials, world.Printers)
	}
	return world, told
}

// Stopped during a study, the goal, the trials and the one under way are found again, and so is what the journal says of them.
func TestAWorldThatStudiesIsFoundAgain(t *testing.T) {
	store := newStore(t)
	world, told := learning(t)
	last := told[len(told)-1].Seq
	told = append(told,
		domain.Event{Seq: last + 1, Tick: world.Tick, Kind: domain.TechnologiesChanged, Why: domain.ByFile, File: "0123456789ab"},
		domain.Event{Seq: last + 2, Tick: world.Tick, Kind: domain.PrinterStopped, Why: domain.BySoftware, At: domain.Cell{X: 30, Z: 21}, Technology: "power_works"})
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, told))
	again, _, err := store.Load(ctx)
	must(t, err)
	if !reflect.DeepEqual(again.World, world) {
		t.Errorf("saved again, it differs: %+v", again.World.Trials)
	}
	events, err := store.Events(ctx, math.MaxInt64, 10_000, true)
	must(t, err)
	if !reflect.DeepEqual(events, latestFirst(told)) {
		t.Error("the journal differs")
	}
	for _, kind := range []domain.EventKind{domain.GoalChosen, domain.StudySet, domain.TechnologyStudied} {
		if !slices.ContainsFunc(events, func(e domain.Event) bool { return e.Kind == kind }) {
			t.Errorf("%s is not told", kind)
		}
	}
}

// changedFile gives the file of the tests, changed.
func changedFile(t *testing.T, changes ...string) *domain.Lore {
	t.Helper()
	file := string(sample.File)
	for i := 0; i < len(changes); i += 2 {
		if !strings.Contains(file, changes[i]) {
			t.Fatalf("the file has no %q", changes[i])
		}
		file = strings.ReplaceAll(file, changes[i], changes[i+1])
	}
	return sample.Read([]byte(file))
}

// The world holds ids: the same file in another order gives the same stock, the same cubes and the same study.
func TestTheOrderOfTheFileMayChange(t *testing.T) {
	store := newStore(t)
	world, _ := learning(t)
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, nil))
	file := string(sample.File)
	line := "  - { id: iron_ore,   name: Minerai de fer,      color: \"#a63a2c\", raw: true, start: 32 }\n"
	last := "  - { id: drill,      name: Perceuse sans fil,   color: \"#d94f70\" }\n"
	if !strings.Contains(file, line) || !strings.Contains(file, last) {
		t.Fatal("the file has other lines")
	}
	store.Lore = sample.Read([]byte(strings.Replace(strings.Replace(file, line, "", 1), last, last+line, 1)))
	again, _, err := store.Load(ctx)
	must(t, err)
	if iron := store.Lore.Material("iron_ore"); iron == sample.Lore.Material("iron_ore") || again.World.Stock[iron] != 100 {
		t.Errorf("%d cubes of iron ore", again.World.Stock[iron])
	}
	for m, kind := range sample.Lore.Materials {
		if again.World.Stock[store.Lore.Material(kind.ID)] != world.Stock[m] {
			t.Errorf("%s has changed", kind.ID)
		}
	}
	name := func(w domain.World) (ids []string) {
		for _, p := range w.Crew {
			ids = append(ids, w.Lore.Materials[p.Load].ID)
		}
		for _, of := range append(slices.Clone(w.Known), w.Goal, w.Printers[0].Trying) {
			ids = append(ids, w.Lore.Technologies[of].ID)
		}
		return ids
	}
	if !slices.Equal(name(again.World), name(world)) {
		t.Errorf("got %v, not %v", name(again.World), name(world))
	}
}

// Whatever the world still has must be in the file, or the start says what is missing, and where.
func TestAFileWithoutWhatTheWorldHasIsRefused(t *testing.T) {
	store := newStore(t)
	world, _ := learning(t)
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, nil))
	for name, c := range map[string]struct {
		file *domain.Lore
		says []string
	}{
		"a material in the stock": {changedFile(t, "id: drill,  ", "id: borer,  ", "gives: drill", "gives: borer", "takes: [drill, steel]", "takes: [borer, steel]"), []string{`no material "drill"`, "at /stock"}},
		"a goal":                  {changedFile(t, "- id: hold", "- id: bay", "to: hold", "to: bay", "needs: [hold, battery]", "needs: [bay, battery]"), []string{`no technology "hold"`, "at /goal"}},
	} {
		store.Lore = c.file
		_, _, err := store.Load(ctx)
		if err == nil {
			t.Errorf("%s: it is read", name)
			continue
		}
		for _, part := range c.says {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
	// What the journal says of it stays, by its id.
	store.Lore = sample.Lore
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, []domain.Event{{Seq: 1_000_000, Kind: domain.TechnologyStudied, Why: domain.ByStudy, Technology: "gone_since"}}))
	if events, err := store.Events(ctx, math.MaxInt64, 1, true); err != nil || events[0].Technology != "gone_since" {
		t.Errorf("got %+v, %v", events, err)
	}
}

// sailing is a world that uses its systems in every way: another planet beside, before, to reach and chosen, a jump, and a capsule away.
func sailing(t *testing.T) domain.World {
	t.Helper()
	world, _ := learning(t)
	world.System = second
	world.Voyage = domain.Voyage{From: planetD, To: planetB, Left: world.Tick, Arrives: world.Tick + domain.Crossing}
	world.Before = domain.Voyage{From: planetB, To: planetD}
	world.Next = planetD
	world.Jump = domain.Jump{To: first, Leaves: world.Tick + 10, Arrives: world.Tick + 20}
	world.Capsules = []domain.CapsuleAt{{At: domain.Cell{X: 1, Z: 2}}, {At: domain.Cell{X: 3, Z: 4}, To: planetB, Of: sample.Lore.Material("iron_ore"), Way: 60, Hold: 16, Turns: world.Tick + 1}}
	return world
}

// changedSystems gives the systems of the tests, changed, with the technologies of the tests: their worlds must still be there.
func changedSystems(t *testing.T, change func(file string) string) *domain.Lore {
	t.Helper()
	source := change(string(sample.Systems))
	if source == string(sample.Systems) {
		t.Fatal("nothing changed")
	}
	return sample.ReadBoth(sample.File, []byte(source))
}

// The ids of the systems and of the planets are saved, not their ranks: a system and a planet may come before them.
func TestTheOrderOfTheSystemsMayChange(t *testing.T) {
	store := newStore(t)
	world := sailing(t)
	must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, nil))
	state, err := only(store.App, "world")
	must(t, err)
	for _, part := range []string{`"system":"hd136352"`, `"next":"d"`, `"systemsFile":"`} {
		if !strings.Contains(state.GetString("state"), part) {
			t.Errorf("no %s in the world saved", part)
		}
	}
	store.Lore = changedSystems(t, func(file string) string {
		head, all, _ := strings.Cut(file, "systems:\n")
		one, two, _ := strings.Cut(all, "  - id: hd136352\n")
		two = strings.Replace(two, "    planets:\n", "    planets:\n      - { id: a, holds: [coal] }\n", 1)
		return head + "systems:\n  - id: hd136352\n" + two + "\n" + one
	})
	again, _, err := store.Load(ctx)
	must(t, err)
	got := again.World
	if got.System != 1 || got.Jump.To != 2 || got.Voyage.From != 4 || got.Voyage.To != 2 || got.Before.From != 2 || got.Before.To != 4 || got.Next != 4 || got.Capsules[0].To != 0 || got.Capsules[1].To != 2 {
		t.Errorf("system %d, jump %+v, voyage %+v after %+v, then %d, capsules %+v", got.System, got.Jump, got.Voyage, got.Before, got.Next, got.Capsules)
	}
	if got.Voyage.Left != world.Voyage.Left || got.Voyage.Arrives != world.Voyage.Arrives || !reflect.DeepEqual(got.Capsules[1].Of, store.Lore.Material("iron_ore")) {
		t.Errorf("the voyage and the trip keep their ticks and what they are for: %+v, %+v", got.Voyage, got.Capsules[1])
	}
}

// A file without a system or a planet that the world still uses is refused, whatever it uses it for.
func TestSystemsWithoutWhatTheWorldUsesAreRefused(t *testing.T) {
	store := newStore(t)
	home := sailing(t)
	home.System, home.Jump = first, domain.Jump{} // where no software is on b, c, e and f
	home.Voyage.From, home.Voyage.To, home.Before.From, home.Before.To, home.Next = planetB, planetB, planetB, planetB, 0
	home.Capsules = slices.Clone(home.Capsules)
	home.Capsules[1].To = planetB
	const planetE = domain.Planet(4)
	without := func(id string) *domain.Lore {
		return changedSystems(t, func(file string) string {
			return strings.Replace(file, "      - id: "+id+"\n", "      - id: gone\n", 1)
		})
	}
	jumps := home
	jumps.Jump = domain.Jump{To: second, Leaves: home.Tick + 1, Arrives: home.Tick + 2}
	// The software of the second system is in the technologies: they go with it.
	technologies := string(sample.File)
	for _, planet := range []string{"c", "d"} {
		technologies = strings.Replace(technologies, "{ system: hd136352, planet: "+planet+" }", "{ system: hd110067, planet: "+map[string]string{"c": "b", "d": "c"}[planet]+" }", 1)
	}
	renamed := sample.ReadBoth([]byte(technologies), []byte(strings.Replace(string(sample.Systems), "id: hd136352", "id: other", 1)))
	there := jumps
	there.System, there.Jump = second, domain.Jump{}
	for name, c := range map[string]struct {
		change func(*domain.World)
		lore   *domain.Lore
		says   []string
	}{
		"beside, or on the way to": {func(w *domain.World) { w.Voyage.To = planetE }, without("e"), []string{`no planet "e"`, "at /voyage/to"}},
		"where it comes from":      {func(w *domain.World) { w.Voyage.From = planetE }, without("e"), []string{`no planet "e"`, "at /voyage/from"}},
		"the voyage before":        {func(w *domain.World) { w.Before.From = planetE }, without("e"), []string{`no planet "e"`, "at /before/from"}},
		"where that one went":      {func(w *domain.World) { w.Before.To = planetE }, without("e"), []string{`no planet "e"`, "at /before/to"}},
		"the course chosen":        {func(w *domain.World) { w.Next = planetE }, without("e"), []string{`no planet "e"`, "at /next"}},
		"the trip of a capsule":    {func(w *domain.World) { w.Capsules[1].To = planetE }, without("e"), []string{`no planet "e"`, "at /capsules/1/to"}},
		"the system of a jump":     {func(w *domain.World) { *w = jumps }, renamed, []string{`no system "hd136352"`, "at /jump/to"}},
		"the system the ark is in": {func(w *domain.World) { *w = there }, renamed, []string{`no system "hd136352"`, "at /system"}},
	} {
		world := home
		world.Capsules = slices.Clone(home.Capsules)
		c.change(&world)
		store.Lore = sample.Lore
		must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, nil))
		if _, _, err := store.Load(ctx); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		store.Lore = c.lore
		_, _, err := store.Load(ctx)
		for _, part := range append(c.says, "the file of the systems") {
			if err == nil || !strings.Contains(err.Error(), part) {
				t.Errorf("%s: %v, without %q", name, err, part)
			}
		}
	}
	// A planet that nothing uses may go, and the journal keeps its id.
	store.Lore = sample.Lore
	must(t, store.Save(ctx, domain.Saved{World: home, At: time.Now()}, []domain.Event{{Seq: 1_000_000, Kind: domain.ArkLeft, Why: domain.ByTime, Planet: "e", System: "hd110067"}, {Seq: 1_000_001, Kind: domain.SystemsChanged, Why: domain.ByFile, File: "0123456789ab"}}))
	store.Lore = without("e")
	if _, _, err := store.Load(ctx); err != nil {
		t.Error(err)
	}
	if events, err := store.Events(ctx, math.MaxInt64, 2, true); err != nil || events[1].Planet != "e" || events[0].Kind != domain.SystemsChanged || events[0].File != "0123456789ab" {
		t.Errorf("got %+v, %v", events, err)
	}
}

// A world saved before the systems does not tell where it is: it was in the first one there ever was, whatever comes first in the file.
func TestAnOldWorldIsWhereItWas(t *testing.T) {
	store := newStore(t)
	record, err := only(store.App, "world")
	must(t, err)
	record.Set("format", 1)
	record.Set("reached", time.Date(2026, 12, 28, 1, 2, 3, 0, time.UTC).Format(time.RFC3339Nano))
	record.Set("state", worldFormat1)
	must(t, store.App.Save(record))
	store.Lore = changedSystems(t, func(file string) string {
		return strings.Replace(file, "systems:\n", "systems:\n  - { id: newer, planets: [{ id: x, holds: [coal] }, { id: y, holds: [coal] }] }\n", 1)
	})
	saved, _, err := store.Load(ctx)
	must(t, err)
	if w := saved.World; w.System != 2 || w.Voyage.To != planetB || w.Voyage.From != 2 || w.Lore.Systems[w.System].ID != "hd110067" {
		t.Errorf("system %d, %+v", w.System, w.Voyage)
	}
}

// The floor of the old plan, in tiles, is still floor in the same room, but for the doors: nobody can wake up in a wall.
func TestTheOldFloorIsStillFloor(t *testing.T) {
	var old struct {
		Deck struct {
			Width int            `json:"width"`
			Tiles []domain.Place `json:"tiles"`
		} `json:"deck"`
	}
	must(t, json.Unmarshal([]byte(worldFormat2), &old))
	if len(old.Deck.Tiles) != 240 {
		t.Fatalf("%d tiles", len(old.Deck.Tiles))
	}
	deck := domain.FirstDeck()
	for i, was := range old.Deck.Tiles {
		for inside := range 16 {
			cell := domain.Cell{X: i%old.Deck.Width*4 + inside%4, Z: i/old.Deck.Width*4 + inside/4}
			if now := deck.Under(cell); was.Walkable() && (!now.Walkable() || was != domain.Door && now != was) {
				t.Errorf("%+v was %s, and is %s", cell, was, now)
			}
		}
	}
}

// The choices have their own share: however many, the rest stays (ADR 0014).
func TestTheOldestEventsGo(t *testing.T) {
	store := newStore(t)
	fill := func(kind domain.EventKind, first, last int) {
		_, err := store.App.DB().NewQuery("WITH RECURSIVE n(seq) AS (SELECT {:first} UNION ALL SELECT seq + 1 FROM n WHERE seq < {:last}) " +
			"INSERT INTO journal (seq, tick, kind, why) SELECT seq, seq, {:kind}, 'time' FROM n").
			Bind(dbx.Params{"first": first, "last": last, "kind": string(kind)}).Execute()
		must(t, err)
	}
	count := func(where string) (n int) {
		must(t, store.App.DB().NewQuery("SELECT COUNT(*) FROM journal WHERE "+where).Row(&n))
		return n
	}
	world, _ := domain.NewWorld(sample.Lore, 1)
	save := func(seq int, kind domain.EventKind) {
		must(t, store.Save(ctx, domain.Saved{World: world, At: time.Now()}, []domain.Event{{Seq: int64(seq), Kind: kind, Why: domain.ByTime}}))
	}
	fill(domain.DayBegan, 1, 10)
	fill(domain.RoomChosen, 11, longestJournal+15)
	save(longestJournal+16, domain.RoomChosen)
	if days, rooms, oldest := count(notChoices), count(choices), count("seq = 17"); days != 10 || rooms != longestJournal || oldest != 1 {
		t.Errorf("%d days, %d choices", days, rooms)
	}
	if events, err := store.Events(ctx, math.MaxInt64, 200, false); err != nil || len(events) != 10 || events[0].Seq != 10 {
		t.Errorf("without the choices: %d events, %v", len(events), err)
	}
	fill(domain.DayBegan, longestJournal+17, 2*longestJournal+10)
	save(2*longestJournal+11, domain.DayBegan)
	if days, rooms := count(notChoices), count(choices); days != longestJournal || rooms != longestJournal {
		t.Errorf("%d days, %d choices", days, rooms)
	}
	for part, index := range map[string]string{choices: "idx_journal_choices", notChoices: "idx_journal_others"} {
		var plan struct {
			Detail string `db:"detail"`
		}
		must(t, store.App.DB().NewQuery("EXPLAIN QUERY PLAN SELECT * FROM journal WHERE "+part+" AND seq < 9 ORDER BY seq DESC").One(&plan))
		if !strings.Contains(plan.Detail, index) {
			t.Errorf("%s is not used: %s", index, plan.Detail)
		}
	}
	// Who goes to work is in the share of the choices.
	for _, kind := range domain.EventKinds {
		if inside := strings.Contains(choices, "'"+string(kind)+"'"); inside != kind.Choice() {
			t.Errorf("%s: %v among the choices here, %v for the world", kind, inside, kind.Choice())
		}
	}
	save(2*longestJournal+12, domain.WorkTaken)
	if works, rooms := count("kind = 'work_taken'"), count(choices); works != 1 || rooms != longestJournal {
		t.Errorf("%d works, %d choices", works, rooms)
	}
}

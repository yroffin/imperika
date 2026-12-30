package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/systems"
	"github.com/yroffin/imperika/internal/infrastructure/technologies/sample"
)

var atlas = func() *application.Atlas {
	file, err := systems.Read(sample.Systems)
	if err != nil {
		panic(err)
	}
	return file.Atlas
}()

type emptyStore struct{}

func (emptyStore) Load(context.Context) (domain.Saved, bool, error) {
	return domain.Saved{}, false, nil
}
func (emptyStore) Save(context.Context, domain.Saved, []domain.Event) error         { return nil }
func (emptyStore) Events(context.Context, int64, int, bool) ([]domain.Event, error) { return nil, nil }

var start = time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)

type site struct {
	*httptest.Server
	t     *testing.T
	world *application.LivingWorld
	stop  context.CancelFunc
}

// newSite serves the routes, signed in by the header X-Me: nothing, "player" or "admin".
func newSite(t *testing.T) site {
	t.Helper()
	world, err := application.Wake(context.Background(), emptyStore{}, sample.Lore, atlas, 1, start)
	if err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return start.Add(time.Second) }
	handler := API{World: world, Sandbox: &application.Sandbox{World: world, Now: now}, Now: now}.Handler()
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if who := r.Header.Get("X-Me"); who != "" {
			r = r.WithContext(WithMe(r.Context(), application.Me{Email: who + "@example.com", Admin: who == "admin"}))
		}
		handler.ServeHTTP(w, r)
	}))
	// As PocketBase, with deadlines a stream must outlive, only shorter.
	server.Config.ReadTimeout, server.Config.WriteTimeout = time.Second, time.Second
	ctx, cancel := context.WithCancel(context.Background())
	server.Config.BaseContext = func(net.Listener) context.Context { return ctx }
	server.Start()
	t.Cleanup(server.Close)
	t.Cleanup(cancel)
	return site{server, t, world, cancel}
}

func (s site) call(who, method, path, body string) *http.Response {
	s.t.Helper()
	r, err := http.NewRequest(method, s.URL+Prefix+path, strings.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	r.Header.Set("X-Me", who)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { res.Body.Close() })
	return res
}

// plan is the first deck with a zone of 10 cells more, in the corridor.
func plan(sign string) domain.Deck {
	deck := domain.FirstDeck()
	deck.Rows[24] = deck.Rows[24][:30] + strings.Repeat(sign, 10) + deck.Rows[24][40:]
	return deck
}

// works is the body of an order to build a plan.
func works(target domain.Deck) string {
	body, _ := json.Marshal(DecisionRequest{Kind: domain.OrderWorks, Target: &target})
	return string(body)
}

// strokes is the body of a draft, each stroke as long to write as it may be.
func strokes(count int) string {
	corner := domain.Cell{X: 79, Z: 47}
	body, _ := json.Marshal(DraftRequest{Strokes: slices.Repeat([]domain.Gesture{{Stroke: &domain.Stroke{As: domain.Greenhouse, From: corner, To: corner}}}, count)})
	return string(body)
}

func TestWhoMayCallWhat(t *testing.T) {
	s := newSite(t)
	for _, c := range []struct {
		method, path, body string
		player             int
		admin              int
	}{
		{"GET", "/me", "", 200, 200},
		{"POST", "/presence", "", 204, 204},
		{"POST", "/orders", `{"kind":"choose_course","planet":"e","stop":0}`, 202, 202},
		{"POST", "/orders", `{"kind":"drop_course","planet":null,"stop":0}`, 202, 202},
		{"POST", "/orders", `{"kind":"leave_now","planet":"e","stop":0}`, 202, 202},
		{"POST", "/orders", `{"kind":"set_speed","planet":null,"stop":0,"speed":"fast"}`, 202, 202},
		{"POST", "/admin/orders", `{"kind":"set_speed"}`, 403, 400},
		{"POST", "/orders", `{"kind":"lift_vigil","planet":null,"stop":0}`, 400, 400},
		{"POST", "/orders", `{"kind":"restore_vigil"}`, 400, 400},
		{"POST", "/orders", `{"kind":"choose_course","planet":"e","stop":0,"by":"someone@else"}`, 400, 400},
		{"POST", "/admin/orders", `{"kind":"leave_now"}`, 403, 400},
		{"POST", "/orders", works(plan("C")), 202, 202},
		{"POST", "/orders", works(plan("Z")), 400, 400},
		{"POST", "/orders", works(plan("#")), 202, 202},
		{"POST", "/orders", works(plan("H")), 400, 400},
		{"POST", "/orders", `{"kind":"order_works","target":null}`, 400, 400},
		{"POST", "/orders", `{"kind":"order_works","target":{"width":80,"depth":48,"rows":[]}}`, 400, 400},
		{"POST", "/orders", works(plan("C")) + strings.Repeat(" ", maxOrder), 202, 202}, // what follows is not read
		{"POST", "/orders", strings.Repeat(" ", maxOrder) + works(plan("C")), 400, 400},
		{"POST", "/admin/orders", works(plan("C")), 403, 400},
		{"POST", "/orders", `{"kind":"set_recipe","at":{"x":40,"z":21},"recipe":"steel"}`, 202, 202},
		{"POST", "/orders", `{"kind":"set_recipe","at":{"x":40,"z":21},"recipe":null}`, 202, 202},
		{"POST", "/orders", `{"kind":"set_recipe","at":{"x":0.5,"z":21},"recipe":"steel"}`, 400, 400},
		{"POST", "/admin/orders", `{"kind":"set_recipe"}`, 403, 400},
		{"POST", "/orders", `{"kind":"stop_capsule","at":{"x":31,"z":6}}`, 202, 202},
		{"POST", "/orders", `{"kind":"free_capsule","at":{"x":31,"z":6}}`, 202, 202},
		{"POST", "/orders", `{"kind":"stop_capsule","at":{"x":0.5,"z":6}}`, 400, 400},
		{"POST", "/admin/orders", `{"kind":"stop_capsule"}`, 403, 400},
		{"POST", "/orders", `{"kind":"search_world","at":{"x":31,"z":6}}`, 202, 202},
		{"POST", "/admin/orders", `{"kind":"search_world"}`, 403, 400},
		{"POST", "/draft", `{"strokes":[]}`, 200, 200},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"common","from":{"x":30,"z":24},"to":{"x":39,"z":24}}}]}`, 200, 200},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"wall","from":{"x":30,"z":24},"to":{"x":39,"z":24}}}]}`, 200, 200},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"wall","from":{"x":30,"z":24},"to":{"x":39,"z":25}}}]}`, 400, 400},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"door","from":{"x":30,"z":24},"to":{"x":30,"z":24}}}]}`, 200, 200},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"hull","from":{"x":30,"z":24},"to":{"x":39,"z":24}}}]}`, 400, 400},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"common","from":{"x":30,"z":24},"to":{"x":80,"z":24}}}]}`, 400, 400},
		{"POST", "/draft", `{"strokes":[{"stroke":{"as":"common","from":{"x":0.5,"z":24},"to":{"x":39,"z":24}}}]}`, 400, 400},
		{"POST", "/draft", `{"strokes":[{"mark":{"kind":"arrow","from":{"x":30,"z":24},"to":{"x":33,"z":25},"way":"bow"}},{"rub":{"from":{"x":30,"z":24},"to":{"x":30,"z":24}}}]}`, 200, 200},
		{"POST", "/draft", `{"strokes":[{"mark":{"kind":"arrow","from":{"x":30,"z":24},"to":{"x":33,"z":25},"way":""}}]}`, 400, 400},
		{"POST", "/draft", `{"strokes":[{}]}`, 400, 400},
		{"POST", "/draft", strokes(domain.LongestDraft), 200, 200},
		{"POST", "/draft", strokes(domain.LongestDraft + 1), 400, 400},
		{"POST", "/draft", strings.Repeat(" ", maxOrder) + `{"strokes":[]}`, 400, 400},
		{"POST", "/admin/orders", strings.Repeat(" ", maxBody) + `{"kind":"lift_vigil"}`, 403, 400},
		{"GET", "/admin/live", "", 403, 200},
		{"GET", "/admin/journal", "", 403, 200},
		{"GET", "/admin/journal?before=9&choices=1", "", 403, 200},
		{"GET", "/admin/journal?before=x", "", 403, 400},
		{"POST", "/admin/orders", `{"kind":"lift_vigil"}`, 403, 202},
		{"POST", "/admin/orders", `{"kind":"nope"}`, 403, 400},
		{"POST", "/admin/orders", `{"kind":"lift_vigil","by":"someone@else"}`, 403, 400},
		{"POST", "/admin/forecast", `{"days":2}`, 403, 200},
		{"POST", "/admin/forecast", `{"days":0}`, 403, 400},
	} {
		for who, want := range map[string]int{"": 401, "player": c.player, "admin": c.admin} {
			if got := s.call(who, c.method, c.path, c.body).StatusCode; got != want {
				t.Errorf("%q %s %s %s: got %d, want %d", who, c.method, c.path, c.body, got, want)
			}
		}
	}
}

// message reads the next server-sent event.
func message(t *testing.T, r *bufio.Reader, into any) string {
	t.Helper()
	name, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	data, _ := r.ReadString('\n')
	_, _ = r.ReadString('\n')
	if err := json.Unmarshal([]byte(strings.TrimPrefix(data, "data: ")), into); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(strings.TrimPrefix(name, "event: "))
}

func TestTheStreamWelcomesThenTellsTheNews(t *testing.T) {
	s := newSite(t)
	res := s.call("player", "GET", "/live", "")
	adminRes := s.call("admin", "GET", "/admin/live", "")
	player, admin := bufio.NewReader(res.Body), bufio.NewReader(adminRes.Body)
	var welcome application.Welcome
	if name := message(t, player, &welcome); name != "welcome" || welcome.Deck.Width != 80 {
		t.Errorf("%s: %+v", name, welcome.Seen)
	}
	var adminWelcome application.Welcome
	message(t, admin, &adminWelcome)
	if len(welcome.Crew) != 36 || len(adminWelcome.Crew) != 36 {
		t.Errorf("everyone sees the crew: player %d, admin %d", len(welcome.Crew), len(adminWelcome.Crew))
	}

	s.call("player", "POST", "/presence", "")
	s.world.Advance(start.Add(time.Second))
	var news, all application.News
	if name := message(t, player, &news); name != "news" || news.Seen.Tick != 1 || !news.Seen.Watched {
		t.Errorf("%s: %+v", name, news)
	}
	message(t, admin, &all)
	time.Sleep(1500 * time.Millisecond)
	s.world.Advance(start.Add(2 * time.Second))
	var later application.News
	if message(t, player, &later); later.Seen.Tick != 2 {
		t.Errorf("after the deadlines of the server: %+v", later)
	}
	if news.Events == nil || len(news.Events) != 0 || len(all.Events) == 0 || len(news.Crew) != len(all.Crew) {
		t.Errorf("events are for admins: player %v, admin %v", news.Events, all.Events)
	}

	s.stop()
	if rest, err := io.ReadAll(player); err != nil || len(rest) != 0 {
		t.Errorf("the stream must end with the server: %q, %v", rest, err)
	}
}

func TestAnOrderIsSignedByTheSession(t *testing.T) {
	s := newSite(t)
	s.call("admin", "POST", "/admin/orders", `{"kind":"lift_vigil"}`)
	s.world.Advance(start.Add(time.Second))
	var events []application.Told
	if err := json.NewDecoder(s.call("admin", "GET", "/admin/journal", "").Body).Decode(&events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].By != "admin@example.com" {
		t.Errorf("got %+v", events)
	}
}

func TestPlayersSeeTheCourseButNeverWhoSetIt(t *testing.T) {
	s := newSite(t)
	stream := bufio.NewReader(s.call("player", "GET", "/live", "").Body)
	var welcome application.Welcome
	message(t, stream, &welcome)
	if len(welcome.Systems) != 2 || *welcome.Seen.System != "hd110067" || welcome.Seen.Course.Next != nil || len(welcome.Seen.Course.Open) != 5 {
		t.Errorf("welcome: %+v, %+v", welcome.Systems, welcome.Seen.Course)
	}
	s.call("admin", "POST", "/orders", `{"kind":"choose_course","planet":"e","stop":-2880}`)
	s.world.Advance(start.Add(time.Second))
	var news json.RawMessage
	message(t, stream, &news)
	var read application.News
	if err := json.Unmarshal(news, &read); err != nil || read.Seen.Course.Next == nil || *read.Seen.Course.Next != "e" {
		t.Errorf("all see the choice: %+v, %v", read.Seen.Course, err)
	}
	if strings.Contains(string(news), "@") {
		t.Errorf("an address reached a player: %s", news)
	}
	var events []application.Told
	if err := json.NewDecoder(s.call("admin", "GET", "/admin/journal", "").Body).Decode(&events); err != nil {
		t.Fatal(err)
	}
	if e := events[0]; e.Kind != domain.CourseChosen || e.Why != domain.ByPlayer || e.By != "admin@example.com" || *e.Planet != "HD 110067 e" {
		t.Errorf("an admin who plays is a player: %+v", e)
	}
}

func TestAPlayerOrdersWorks(t *testing.T) {
	s := newSite(t)
	stream := bufio.NewReader(s.call("player", "GET", "/live", "").Body)
	var welcome application.Welcome
	message(t, stream, &welcome)
	if welcome.Target.Width != 80 || len(welcome.Target.Rows) != 48 {
		t.Errorf("welcome: %+v", welcome.Target)
	}
	body := works(plan("C"))
	if len(body) <= maxBody || s.call("player", "POST", "/orders", body).StatusCode != 202 {
		t.Errorf("a plan of %d bytes is not taken", len(body))
	}
	s.world.Advance(start.Add(time.Second))
	var news json.RawMessage
	message(t, stream, &news)
	var read application.News
	if err := json.Unmarshal(news, &read); err != nil || read.Target == nil || read.Target.Rows[24] != plan("C").Rows[24] || read.Seen.Works == nil || read.Seen.Works.Left != 10 || strings.Contains(string(news), "@") {
		t.Errorf("all see it, and not who asked: %s, %v", news, err)
	}
	var events []json.RawMessage
	if err := json.NewDecoder(s.call("admin", "GET", "/admin/journal", "").Body).Decode(&events); err != nil {
		t.Fatal(err)
	}
	if e := string(events[0]); !strings.Contains(e, `"cells":10`) || !strings.Contains(e, "player@example.com") || strings.Contains(e, "rows") {
		t.Errorf("the journal of the admins: %s", e)
	}
}

// The largest order there may be: a whole plan, and as many marks and things as it may hold, each as long to write as it may be.
func TestTheLargestOrderGoesThrough(t *testing.T) {
	s := newSite(t)
	var things []domain.Gesture
	for i := range domain.MostThings {
		x, z := []int{10, 15, 20, 25, 30, 45, 50, 55}[i%8], []int{8, 13, 32, 37}[i/8]
		things = append(things, domain.Gesture{Thing: &domain.Thing{Kind: domain.Printer, At: domain.Cell{X: x, Z: z}, Way: domain.Starboard}})
	}
	things[0].Thing.Kind, things[0].Thing.Way = domain.Reserve, domain.NoWay
	target, _, _, err := domain.FirstDeck().Sketch(nil, things)
	if err != nil || len(target.Things) != domain.MostThings {
		t.Fatalf("%d things, %v", len(target.Things), err)
	}
	mark := domain.Mark{Kind: domain.Arrow, From: domain.Cell{X: 76, Z: 24}, To: domain.Cell{X: 77, Z: 27}, Way: domain.Starboard}
	order := func(marks int) (string, int) {
		body, _ := json.Marshal(DecisionRequest{Kind: domain.OrderWorks, Target: &target, Marks: slices.Repeat([]domain.Mark{mark}, marks)})
		return string(body), s.call("player", "POST", "/orders", string(body)).StatusCode
	}
	if _, got := order(domain.MostMarks + 1); got != 400 {
		t.Errorf("one mark too many: %d", got)
	}
	if body, got := order(domain.MostMarks); got != 202 {
		t.Errorf("%d bytes: %d", len(body), got)
	}
	if s.world.Advance(start.Add(time.Second)); len(s.world.Copy().Marks) != domain.MostMarks || len(s.world.Copy().Target.Things) != domain.MostThings {
		t.Errorf("%d marks, %d things", len(s.world.Copy().Marks), len(s.world.Copy().Target.Things))
	}
}

// The page sends the target of the draft back with the order, as it received it.
func TestTheTargetOfADraftIsWhatOneOrders(t *testing.T) {
	s := newSite(t)
	res := s.call("player", "POST", "/draft", `{"strokes":[{"stroke":{"as":"common","from":{"x":39,"z":24},"to":{"x":30,"z":24}}}]}`)
	var draft struct {
		Target  json.RawMessage `json:"target"`
		Changes json.RawMessage `json:"changes"`
		Areas   []struct {
			Place        string  `json:"place"`
			SquareMetres float64 `json:"squareMetres"`
		} `json:"areas"`
		Refusal json.RawMessage `json:"refusal"`
	}
	if err := json.NewDecoder(res.Body).Decode(&draft); err != nil {
		t.Fatal(err)
	}
	if string(draft.Changes) != `[{"x":30,"z":24,"long":10,"as":"common"}]` || string(draft.Refusal) != "null" || len(draft.Areas) != 7 || draft.Areas[4].Place != "common" || draft.Areas[4].SquareMetres != 2.5 {
		t.Errorf("got %+v", draft)
	}
	if s.world.Advance(start.Add(time.Second)); s.world.Copy().Watched || s.world.Copy().Target.Count(domain.Common) != 0 {
		t.Error("a draft is neither a presence nor an order")
	}
	if got := s.call("player", "POST", "/orders", `{"kind":"order_works","target":`+string(draft.Target)+`}`).StatusCode; got != 202 {
		t.Errorf("the order: %d", got)
	}
	if s.world.Advance(start.Add(2 * time.Second)); !slices.Equal(s.world.Copy().Target.Rows, plan("C").Rows) {
		t.Error("the target is not the one drawn")
	}
}

func TestAPlayerChoosesARecipe(t *testing.T) {
	s := newSite(t)
	target, _, _, err := domain.FirstDeck().Sketch(nil, []domain.Gesture{
		{Thing: &domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 30, Z: 21}}},
		{Thing: &domain.Thing{Kind: domain.Printer, At: domain.Cell{X: 40, Z: 21}, Way: domain.Bow}},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.call("player", "POST", "/orders", works(target))
	s.world.Advance(start.Add(1000 * time.Second))
	stream := bufio.NewReader(s.call("player", "GET", "/live", "").Body)
	var welcome application.Welcome
	message(t, stream, &welcome)
	if len(welcome.Printers) != 1 || welcome.Printers[0].Recipe != nil || len(welcome.Stock) != 4 || len(welcome.Lore.Recipes) != 1 {
		t.Fatalf("welcome: %+v, %+v, %+v", welcome.Printers, welcome.Stock, welcome.Lore.Recipes)
	}
	for i, c := range []struct {
		recipe string
		kind   domain.EventKind
	}{{`"steel"`, domain.RecipeSet}, {"null", domain.RecipeDropped}} {
		s.call("player", "POST", "/orders", `{"kind":"set_recipe","at":{"x":40,"z":21},"recipe":`+c.recipe+`}`)
		s.world.Advance(start.Add(time.Duration(1001+i) * time.Second))
		var news json.RawMessage
		message(t, stream, &news)
		if !strings.Contains(string(news), `"printers":[{"at":{"x":40,"z":21},"recipe":`+c.recipe+`,"held":false`) || strings.Contains(string(news), "@") {
			t.Errorf("all see it, and not who asked: %s", news)
		}
		var events []application.Told
		if err := json.NewDecoder(s.call("admin", "GET", "/admin/journal", "").Body).Decode(&events); err != nil {
			t.Fatal(err)
		}
		if e := events[0]; e.Kind != c.kind || e.By != "player@example.com" || *e.At != (domain.Cell{X: 40, Z: 21}) || *e.Recipe != "Acier" {
			t.Errorf("got %+v", e)
		}
	}
}

func TestAPlayerChoosesAGoal(t *testing.T) {
	s := newSite(t)
	at := domain.Cell{X: 40, Z: 21}
	target, _, _, err := domain.FirstDeck().Sketch(nil, []domain.Gesture{
		{Thing: &domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 30, Z: 21}}},
		{Thing: &domain.Thing{Kind: domain.Printer, At: at, Way: domain.Bow}},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.call("player", "POST", "/orders", works(target))
	s.world.Advance(start.Add(1000 * time.Second))
	stream := bufio.NewReader(s.call("player", "GET", "/live", "").Body)
	var welcome application.Welcome
	message(t, stream, &welcome)
	if welcome.Study.Goal != nil || len(welcome.Lore.Technologies) != 11 {
		t.Fatalf("welcome: %+v", welcome.Study)
	}
	place := func(id string) int {
		return slices.IndexFunc(welcome.Lore.Technologies, func(k application.KnownTechnology) bool { return k.About != nil && k.About.ID == id })
	}
	for i, c := range []struct {
		order string
		kind  domain.EventKind
		goal  string
	}{
		{`{"kind":"choose_goal","technology":"hold"}`, domain.GoalChosen, "hold"},
		{`{"kind":"set_study","at":{"x":40,"z":21}}`, domain.StudySet, "hold"},
		{`{"kind":"choose_goal","technology":"no_such"}`, domain.StudySet, "hold"}, // nothing happens
		{`{"kind":"drop_goal"}`, domain.GoalDropped, ""},
	} {
		if got := s.call("player", "POST", "/orders", c.order).StatusCode; got != 202 {
			t.Errorf("%s: %d", c.order, got)
		}
		s.world.Advance(start.Add(time.Duration(1001+i) * time.Second))
		var news json.RawMessage
		message(t, stream, &news)
		var read application.News
		if err := json.Unmarshal(news, &read); err != nil || strings.Contains(string(news), "@") {
			t.Errorf("all see it, and not who asked: %s", news)
		}
		if read.Study != nil {
			welcome.Study = *read.Study
		}
		if goal := welcome.Study.Goal; (goal == nil) != (c.goal == "") || goal != nil && *goal != place(c.goal) {
			t.Errorf("%s: %+v", c.order, welcome.Study)
		}
		if studies := welcome.Study.Printers; studies != map[bool]int{true: 1}[i > 0] {
			t.Errorf("%s: %d printers study", c.order, studies)
		}
		var events []application.Told
		if err := json.NewDecoder(s.call("admin", "GET", "/admin/journal", "").Body).Decode(&events); err != nil {
			t.Fatal(err)
		}
		if e := events[0]; e.Kind != c.kind || e.By != "player@example.com" {
			t.Errorf("%s: %+v", c.order, e)
		}
	}
	for _, kind := range []string{"choose_goal", "drop_goal", "set_study"} {
		if res := s.call("admin", "POST", "/admin/orders", `{"kind":"`+kind+`"}`); res.StatusCode != 400 {
			t.Errorf("the route of the admins does not take %s: %d", kind, res.StatusCode)
		}
	}
}

func TestAPlayerStopsACapsule(t *testing.T) {
	s := newSite(t)
	at := domain.Cell{X: 31, Z: 6}
	target, marks, _, err := domain.FirstDeck().Sketch(nil, []domain.Gesture{
		{Mark: &domain.Mark{Kind: domain.Landing, From: domain.Cell{X: 27, Z: 2}, To: domain.Cell{X: 38, Z: 13}}},
		{Thing: &domain.Thing{Kind: domain.Reserve, At: domain.Cell{X: 30, Z: 21}}},
		{Thing: &domain.Thing{Kind: domain.Capsule, At: at}},
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(DecisionRequest{Kind: domain.OrderWorks, Target: &target, Marks: marks})
	s.call("player", "POST", "/orders", string(body))
	s.world.Advance(start.Add(1000 * time.Second))
	stream := bufio.NewReader(s.call("player", "GET", "/live", "").Body)
	var welcome application.Welcome
	message(t, stream, &welcome)
	if len(welcome.Capsules) != 1 || welcome.Capsules[0].At != at || welcome.Capsules[0].Stopped {
		t.Fatalf("a new one goes: %+v", welcome.Capsules)
	}
	for i, c := range []struct {
		order string
		kind  domain.EventKind
	}{{"stop_capsule", domain.CapsuleStopped}, {"free_capsule", domain.CapsuleFreed}} {
		s.call("player", "POST", "/orders", `{"kind":"`+c.order+`","at":{"x":31,"z":6}}`)
		s.world.Advance(start.Add(time.Duration(1001+i) * time.Second))
		var news json.RawMessage
		message(t, stream, &news)
		var read application.News
		if err := json.Unmarshal(news, &read); err != nil || len(read.Capsules) != 1 || read.Capsules[0].Stopped != (i == 0) || strings.Contains(string(news), "@") {
			t.Errorf("all see it, and not who asked: %s", news)
		}
		var events []application.Told
		if err := json.NewDecoder(s.call("admin", "GET", "/admin/journal", "").Body).Decode(&events); err != nil {
			t.Fatal(err)
		}
		if e := events[0]; e.Kind != c.kind || e.By != "player@example.com" || *e.At != at {
			t.Errorf("got %+v", e)
		}
	}
}

func TestAPlayerPreparesAJump(t *testing.T) {
	s := newSite(t)
	stream := bufio.NewReader(s.call("player", "GET", "/live", "").Body)
	var welcome application.Welcome
	message(t, stream, &welcome)
	s.call("player", "POST", "/orders", `{"kind":"prepare_jump","system":"hd136352","stop":-2880}`)
	s.world.Advance(start.Add(time.Second))
	var news json.RawMessage
	message(t, stream, &news)
	var read application.News
	if err := json.Unmarshal(news, &read); err != nil || read.Seen.Jump.To == nil || *read.Seen.Jump.To != "hd136352" || strings.Contains(string(news), "@") {
		t.Errorf("all see it, and not who asked: %s, %v", news, err)
	}
	if res := s.call("admin", "POST", "/admin/orders", `{"kind":"prepare_jump"}`); res.StatusCode != 400 {
		t.Errorf("the route of the admins does not take it: %d", res.StatusCode)
	}
}

package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/domain"
)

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
	world, err := application.Wake(context.Background(), emptyStore{}, 1, start)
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

func TestWhoMayCallWhat(t *testing.T) {
	s := newSite(t)
	for _, c := range []struct {
		method, path, body string
		player             int
		admin              int
	}{
		{"GET", "/me", "", 200, 200},
		{"POST", "/presence", "", 204, 204},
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
	if name := message(t, player, &welcome); name != "welcome" || welcome.Deck.Width != 20 {
		t.Errorf("%s: %+v", name, welcome.Seen)
	}
	var adminWelcome application.Welcome
	message(t, admin, &adminWelcome)
	if welcome.Crew == nil || len(welcome.Crew) != 0 || len(adminWelcome.Crew) != 36 {
		t.Errorf("the crew is for admins: player %d, admin %d", len(welcome.Crew), len(adminWelcome.Crew))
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
	if news.Events == nil || len(news.Events) != 0 || len(all.Events) == 0 || news.Crew == nil || len(news.Crew) != 0 {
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

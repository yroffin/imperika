package pocketbase

import (
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/infrastructure/httpapi"
	"github.com/yroffin/imperika/internal/infrastructure/settings"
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

// The real routes behind the real sessions, beside the pages: no route may clash with another.
func TestWhoEnters(t *testing.T) {
	s := settings.Settings{PlayerEmails: []string{"p@example.com"}, AdminEmails: []string{"a@example.com"}}
	for _, c := range []struct {
		name, email, path string
		status            int
		content           string
	}{
		{"nobody", "", httpapi.Prefix + "/me", http.StatusUnauthorized, `"message"`},
		{"a player", "p@example.com", httpapi.Prefix + "/me", http.StatusOK, `"admin":false`},
		{"an admin", "a@example.com", httpapi.Prefix + "/me", http.StatusOK, `"admin":true`},
		{"someone removed from the settings", "x@example.com", httpapi.Prefix + "/me", http.StatusForbidden, `"message"`},
		{"a player in the admin", "p@example.com", httpapi.Prefix + "/admin/journal", http.StatusForbidden, `"message"`},
		{"an admin in the journal", "a@example.com", httpapi.Prefix + "/admin/journal", http.StatusOK, `"world_born"`},
		{"the page", "", "/admin", http.StatusOK, "the page"},
		{"an unknown route", "", "/api/nothing", http.StatusNotFound, `"message"`},
	} {
		headers := map[string]string{}
		(&tests.ApiScenario{
			Name: c.name, Method: http.MethodGet, URL: c.path, Headers: headers,
			ExpectedStatus: c.status, ExpectedContent: []string{c.content},
			TestAppFactory: func(tb testing.TB) *tests.TestApp {
				app, err := tests.NewTestApp(tb.TempDir())
				if err != nil {
					tb.Fatal(err)
				}
				if c.email != "" {
					headers["Authorization"] = token(tb, app, c.email)
				}
				return app
			},
			BeforeTestFunc: func(tb testing.TB, app *tests.TestApp, e *core.ServeEvent) {
				world, err := application.Wake(tb.Context(), Store{App: app, Lore: sample.Lore}, sample.Lore, atlas, 1, time.Now())
				if err != nil {
					tb.Fatal(err)
				}
				Host(e, httpapi.API{World: world, Now: time.Now}.Handler(), s)
				HostPages(e, fstest.MapFS{"index.html": {Data: []byte("the page")}})
			},
		}).Test(t)
	}
}

func token(tb testing.TB, app core.App, email string) string {
	tb.Helper()
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	if err != nil {
		tb.Fatal(err)
	}
	user := core.NewRecord(users)
	user.SetEmail(email)
	user.SetRandomPassword()
	if err := app.Save(user); err != nil {
		tb.Fatal(err)
	}
	signed, err := user.NewAuthToken()
	if err != nil {
		tb.Fatal(err)
	}
	return signed
}

func TestTheDemoAccountKeepsItsPassword(t *testing.T) {
	app := newApp(t)
	must(t, ConfigureAuth(app, settings.Settings{Demo: true}, Issuer{}))
	first, err := DemoAccount(app)
	must(t, err)
	again, err := DemoAccount(app)
	must(t, err)
	account, err := app.FindAuthRecordByEmail(UsersCollection, settings.DemoEmail)
	must(t, err)
	if first == "" || again != first || !account.ValidatePassword(first) {
		t.Errorf("got %q then %q", first, again)
	}
}

package pocketbase

import (
	"io/fs"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/infrastructure/httpapi"
	"github.com/yroffin/imperika/internal/infrastructure/settings"
)

// Host serves our routes behind PocketBase's sessions.
func Host(se *core.ServeEvent, routes http.Handler, s settings.Settings) {
	g := se.Router.Group(httpapi.Prefix)
	// The pages say they are there every few seconds: only the failures are worth a log.
	g.Bind(apis.RequireAuth(UsersCollection), apis.SkipSuccessActivityLog())
	serve := func(e *core.RequestEvent) error {
		// Checked on each request: removing someone from the settings cuts them off at the next restart, even with a
		// valid token.
		email := e.Auth.Email()
		if !s.Allows(email) {
			return e.ForbiddenError("This account is not allowed.", nil)
		}
		me := application.Me{Email: email, Admin: s.IsAdmin(email)}
		routes.ServeHTTP(e.Response, e.Request.WithContext(httpapi.WithMe(e.Request.Context(), me)))
		return nil
	}
	// Method by method: a route for any of them would clash with the one of the pages.
	g.GET("/{path...}", serve)
	g.POST("/{path...}", serve)
}

// HostPages serves the web app on every path no other route takes.
func HostPages(se *core.ServeEvent, dist fs.FS) {
	files := apis.Static(dist, true)
	se.Router.GET("/{path...}", func(e *core.RequestEvent) error {
		path := e.Request.PathValue("path")
		// An unknown API path is an error, not a page of the app.
		if strings.HasPrefix(path, "api/") {
			return e.NotFoundError("", nil)
		}
		h := e.Response.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		// Files under assets/ carry a hash in their name. The page must be checked each time, or browsers would keep
		// an old version.
		if strings.HasPrefix(path, "assets/") {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		return files(e)
	})
}

// Package httpapi exposes the use cases to the pages. A handler reads the request, calls one use case and shapes the
// answer: no rule lives here (ADR 0002). It only uses the standard library: PocketBase is one possible host.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/domain"
)

// Prefix starts the path of every route.
const Prefix = "/api/imperika"

const (
	maxBody = 4 << 10
	// maxOrder is for the orders of the players, one of them holds a whole plan with all its marks, and for the drafts.
	maxOrder     = 64 << 10
	pageOfEvents = 200
	// writeWithin cuts a page that takes nothing any more.
	writeWithin = 20 * time.Second
)

// API holds the use cases behind the routes.
type API struct {
	World   *application.LivingWorld
	Sandbox *application.Sandbox
	Now     func() time.Time
}

type meKey struct{}

// WithMe notes who sends the request. The host of the routes calls it once the session is checked.
func WithMe(ctx context.Context, me application.Me) context.Context {
	return context.WithValue(ctx, meKey{}, me)
}

// Handler gives every route, under Prefix.
func (a API) Handler() http.Handler {
	mux := http.NewServeMux()
	upTo := func(size int64, pattern string, h func(http.ResponseWriter, *http.Request, application.Me)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			me, ok := r.Context().Value(meKey{}).(application.Me)
			if !ok {
				fail(w, http.StatusUnauthorized, "sign in first")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, size)
			h(w, r, me)
		})
	}
	player := func(pattern string, h func(http.ResponseWriter, *http.Request, application.Me)) {
		upTo(maxBody, pattern, h)
	}
	admin := func(pattern string, h func(http.ResponseWriter, *http.Request, application.Me)) {
		player(pattern, func(w http.ResponseWriter, r *http.Request, me application.Me) {
			if !me.Admin {
				fail(w, http.StatusForbidden, "for admins only")
				return
			}
			h(w, r, me)
		})
	}
	player("GET "+Prefix+"/me", func(w http.ResponseWriter, _ *http.Request, me application.Me) { answer(w, me) })
	player("GET "+Prefix+"/live", a.live)
	player("POST "+Prefix+"/presence", a.presence)
	upTo(maxOrder, "POST "+Prefix+"/orders", a.decide)
	upTo(maxOrder, "POST "+Prefix+"/draft", a.draft)
	admin("GET "+Prefix+"/admin/live", a.adminLive)
	admin("GET "+Prefix+"/admin/journal", a.journal)
	admin("POST "+Prefix+"/admin/orders", a.intervene)
	admin("POST "+Prefix+"/admin/forecast", a.forecast)
	return mux
}

func (a API) presence(w http.ResponseWriter, _ *http.Request, _ application.Me) {
	a.World.Present(a.Now())
	w.WriteHeader(http.StatusNoContent)
}

func (a API) live(w http.ResponseWriter, r *http.Request, _ application.Me) { a.stream(w, r, false) }
func (a API) adminLive(w http.ResponseWriter, r *http.Request, _ application.Me) {
	a.stream(w, r, true)
}

// stream sends the welcome, then the news, as server-sent events. The events are for the admins.
func (a API) stream(w http.ResponseWriter, r *http.Request, withEvents bool) {
	welcome, news, stop := a.World.Follow()
	defer stop()
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no") // proxies must not wait for more
	control := http.NewResponseController(w)
	_ = control.SetReadDeadline(time.Time{}) // the page has nothing more to say
	send := func(name string, message any) error {
		data, err := json.Marshal(message)
		if err != nil {
			return err
		}
		// The deadline of the whole answer would end the stream after some minutes: one per message instead.
		if err := control.SetWriteDeadline(time.Now().Add(writeWithin)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data); err != nil {
			return err
		}
		return control.Flush()
	}
	if send("welcome", welcome) != nil {
		return
	}
	for {
		select {
		case <-r.Context().Done(): // the page left, or the server stops
			return
		case n, open := <-news:
			if !open {
				return
			}
			if !withEvents {
				n.Events = []application.Told{}
			}
			if send("news", n) != nil {
				return
			}
		}
	}
}

func (a API) journal(w http.ResponseWriter, r *http.Request, _ application.Me) {
	before := int64(math.MaxInt64)
	if raw := r.URL.Query().Get("before"); raw != "" {
		var err error
		if before, err = strconv.ParseInt(raw, 10, 64); err != nil {
			fail(w, http.StatusBadRequest, "before is not a number")
			return
		}
	}
	events, err := a.World.Journal(r.Context(), before, pageOfEvents, r.URL.Query().Get("choices") == "1")
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error()) // only admins read it
		return
	}
	answer(w, events)
}

// OrderRequest is the body of an intervention.
type OrderRequest struct {
	Kind domain.OrderKind `json:"kind"`
}

func (a API) intervene(w http.ResponseWriter, r *http.Request, me application.Me) {
	var body OrderRequest
	if read(w, r, &body) {
		accept(w, a.World.Intervene(domain.Order{Kind: body.Kind, By: me.Email}))
	}
}

// DecisionRequest is the body of a decision of a player.
type DecisionRequest struct {
	Kind domain.OrderKind `json:"kind"`
	// Planet is the id of the one to go to, in the system the ark is in, null to take the choice back.
	Planet *string `json:"planet"`
	// Stop is the one of SeenCourse. Not used for a speed, the works, a recipe, a capsule nor a goal.
	Stop int64 `json:"stop"`
	// Speed is null for all but a speed.
	Speed *domain.Speed `json:"speed"`
	// System is the id of the one to jump to, null for all but a jump to prepare.
	System *string `json:"system"`
	// Target is the plan wanted, whole. It is null for all but the works.
	Target *domain.Deck `json:"target"`
	// Marks are all those wanted on it. Not used for the rest.
	Marks []domain.Mark `json:"marks"`
	// At is the corner of the printer or of the capsule, null for the rest. Recipe is the id of the one wanted, null for none and for the rest.
	At     *domain.Cell `json:"at"`
	Recipe *string      `json:"recipe"`
	// Technology is the id of the one to work towards, null for all but a goal chosen.
	Technology *string `json:"technology"`
}

func (a API) decide(w http.ResponseWriter, r *http.Request, me application.Me) {
	var body DecisionRequest
	if !read(w, r, &body) {
		return
	}
	order := domain.Order{Kind: body.Kind, By: me.Email, Stop: body.Stop}
	if body.Planet != nil {
		now := a.World.Copy()
		order.Planet = now.Lore.Planet(now.System, *body.Planet)
	}
	if body.Speed != nil {
		order.Speed = *body.Speed
	}
	if body.System != nil {
		order.System = a.World.Lore().System(*body.System)
	}
	if body.Target != nil {
		order.Target, order.Marks = *body.Target, body.Marks
	}
	if body.At != nil {
		order.At = *body.At
	}
	if body.Recipe != nil {
		order.Recipe = a.World.Lore().Recipe(*body.Recipe)
	}
	if body.Technology != nil {
		order.Technology = a.World.Lore().Technology(*body.Technology)
	}
	accept(w, a.World.Decide(order))
}

// DraftRequest is the body of a draft: what to change of the target there is.
type DraftRequest struct {
	Strokes []domain.Gesture `json:"strokes"`
}

func (a API) draft(w http.ResponseWriter, r *http.Request, _ application.Me) {
	var body DraftRequest
	if !read(w, r, &body) {
		return
	}
	draft, err := a.World.Draft(body.Strokes)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	answer(w, draft)
}

func accept(w http.ResponseWriter, err error) {
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusAccepted) // obeyed at the next tick, seen in the news
}

// ForecastRequest is the body of a forecast.
type ForecastRequest struct {
	Days int `json:"days"`
}

func (a API) forecast(w http.ResponseWriter, r *http.Request, _ application.Me) {
	var body ForecastRequest
	if !read(w, r, &body) {
		return
	}
	forecast, err := a.Sandbox.Forecast(r.Context(), body.Days)
	switch {
	case errors.Is(err, application.ErrDays):
		fail(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, application.ErrBusy):
		fail(w, http.StatusConflict, err.Error())
	case err != nil:
		fail(w, http.StatusInternalServerError, err.Error())
	default:
		answer(w, forecast)
	}
}

func read(w http.ResponseWriter, r *http.Request, into any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		fail(w, http.StatusBadRequest, "the body is not the one expected")
		return false
	}
	return true
}

func answer(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(body) // the page left: nobody to tell
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}

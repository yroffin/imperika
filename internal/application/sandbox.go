package application

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/yroffin/imperika/internal/domain"
)

// LongestForecast is the most days lived in the sandbox.
const LongestForecast = 365

var (
	// ErrBusy refuses a forecast while another one runs.
	ErrBusy = errors.New("a forecast is already running")
	// ErrDays refuses a number of days out of range.
	ErrDays = errors.New("days out of range")
)

// Sandbox lives copies of the world as fast as it can, to see where the rules lead (ADR 0012).
type Sandbox struct {
	World *LivingWorld
	Now   func() time.Time
	busy  sync.Mutex
}

// Forecast lives a copy for some days, with nobody watching.
func (s *Sandbox) Forecast(ctx context.Context, days int) (Forecast, error) {
	if days < 1 || days > LongestForecast {
		return Forecast{}, ErrDays
	}
	if !s.busy.TryLock() {
		return Forecast{}, ErrBusy
	}
	defer s.busy.Unlock()
	start, world := s.Now(), s.World.Copy()
	happened := map[domain.EventKind]int{}
	for tick := range days * domain.TicksPerDay {
		if tick%domain.TicksPerHour == 0 && ctx.Err() != nil {
			return Forecast{}, ctx.Err()
		}
		var events []domain.Event
		world, events = domain.Step(world, domain.Input{})
		for _, e := range events {
			happened[e.Kind]++
		}
	}
	forecast := Forecast{Days: days, Ms: int(s.Now().Sub(start).Milliseconds()), Seen: see(world), Counts: []Count{}}
	for kind, events := range happened {
		forecast.Counts = append(forecast.Counts, Count{Kind: kind, Events: events})
	}
	slices.SortFunc(forecast.Counts, func(a, b Count) int {
		if a.Events != b.Events {
			return b.Events - a.Events
		}
		return slices.Index(domain.EventKinds, a.Kind) - slices.Index(domain.EventKinds, b.Kind)
	})
	return forecast, nil
}

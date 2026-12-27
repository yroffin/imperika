// Package heart gives the world its pace, and saves it.
package heart

import (
	"context"
	"time"

	"github.com/yroffin/imperika/internal/application"
)

const (
	// beat is twice per tick, so that a late timer never makes the pages wait a whole tick.
	beat = application.TickLasts / 2
	// saveEvery is the most a crash can lose. It is then lived again.
	saveEvery = 10 * time.Second
)

// CatchUp lives what was missed while the server was stopped, saving on the way. It tells how many ticks.
func CatchUp(ctx context.Context, world *application.LivingWorld, now func() time.Time) (lived int, err error) {
	for more := true; more; {
		var n int
		n, more = world.Advance(now())
		lived += n
		if err := world.Save(ctx); err != nil {
			return lived, err
		}
	}
	return lived, ctx.Err()
}

// Start makes the world live until stop is called, which saves it a last time. A save that fails is told, and tried
// again at the next one.
func Start(world *application.LivingWorld, now func() time.Time, failed func(error)) (stop func(context.Context) error) {
	quit, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(beat)
		defer ticker.Stop()
		saved := now()
		for {
			select {
			case <-quit:
				return
			case <-ticker.C:
				world.Advance(now())
				if now().Sub(saved) >= saveEvery {
					saved = now()
					if err := world.Save(context.Background()); err != nil {
						failed(err)
					}
				}
			}
		}
	}()
	return func(ctx context.Context) error {
		close(quit)
		<-done
		return world.Save(ctx)
	}
}

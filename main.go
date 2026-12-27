// Command imperika is the composition root: it wakes the world, gives it a heart, and starts PocketBase around it
// (ADR 0001, ADR 0002).
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/infrastructure/heart"
	"github.com/yroffin/imperika/internal/infrastructure/httpapi"
	"github.com/yroffin/imperika/internal/infrastructure/lock"
	host "github.com/yroffin/imperika/internal/infrastructure/pocketbase"
	"github.com/yroffin/imperika/internal/infrastructure/settings"
	_ "github.com/yroffin/imperika/migrations"
	"github.com/yroffin/imperika/web"
)

const (
	discoveryTimeout = 15 * time.Second
	stopTimeout      = 3 * time.Second
)

func main() {
	app := pocketbase.New()
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		s, err := settings.Load(os.Getenv)
		if err != nil {
			return err
		}
		if err := signIn(se.App, s); err != nil {
			return fmt.Errorf("configure sign-in: %w", err)
		}
		world, err := wake(se.App)
		if err != nil {
			return err
		}
		routes := httpapi.API{World: world, Sandbox: &application.Sandbox{World: world, Now: time.Now}, Now: time.Now}
		host.Host(se, routes.Handler(), s)
		dist, err := web.Dist()
		if err != nil {
			return err
		}
		host.HostPages(se, dist)
		return se.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func signIn(app core.App, s settings.Settings) error {
	host.GuardSignIn(app, s)
	if s.Demo {
		if err := host.ConfigureAuth(app, s, host.Issuer{}); err != nil {
			return err
		}
		password, err := host.DemoAccount(app)
		if err != nil {
			return err
		}
		fmt.Printf("Demo: %s, password: %s\n", settings.DemoEmail, password)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), discoveryTimeout)
	defer cancel()
	issuer, err := host.DiscoverIssuer(ctx, http.DefaultClient, s.OIDCIssuer)
	if err != nil {
		return err
	}
	return host.ConfigureAuth(app, s, issuer)
}

// wake takes the world back, lives what it missed, and makes it live until PocketBase stops.
func wake(app core.App) (*application.LivingWorld, error) {
	held, err := lock.Take(app.DataDir())
	if err != nil {
		return nil, err
	}
	world, err := application.Wake(context.Background(), host.Store{App: app}, rand.Uint64(), time.Now())
	if err != nil {
		return nil, err
	}
	lived, err := heart.CatchUp(context.Background(), world, time.Now)
	if err != nil {
		return nil, err
	}
	app.Logger().Info("the world is awake", "tick", world.Copy().Tick, "lived while stopped", lived)
	stop := heart.Start(world, time.Now, func(err error) { app.Logger().Error("the world is not saved", "error", err) })
	app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		// Before PocketBase closes its database.
		ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
		defer cancel()
		if err := stop(ctx); err != nil {
			app.Logger().Error("the world is not saved", "error", err)
		}
		held.Close()
		return e.Next()
	})
	return world, nil
}

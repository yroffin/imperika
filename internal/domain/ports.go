package domain

import (
	"context"
	"time"
)

// Saved is a world as it was kept.
type Saved struct {
	World World
	// At is the real time the world had reached.
	At time.Time
}

// Store keeps the world and its journal between two starts of the server.
type Store interface {
	// Load gives the last world saved; found is false when there is none yet. A world that cannot be read is
	// an error, never a new world.
	Load(ctx context.Context) (saved Saved, found bool, err error)
	// Save keeps the world and the events told since the last save, all or nothing: the journal always
	// matches the world.
	Save(ctx context.Context, saved Saved, events []Event) error
	// Events gives the latest events numbered under before, the last one first. Without choices, those of a room
	// or of a work are left out, see EventKind.Choice.
	Events(ctx context.Context, before int64, limit int, choices bool) ([]Event, error)
}

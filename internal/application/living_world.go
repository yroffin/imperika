// Package application holds the use cases: the world that lives, who watches it, and what is asked of it.
package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/yroffin/imperika/internal/domain"
)

const (
	// TickLasts is the real duration of a tick (ADR 0004).
	TickLasts = time.Second
	// PresenceLasts is how long a player counts as watching after their page said so.
	PresenceLasts = 30 * time.Second
	// LongestCatchUp is the longest stop of the server that is lived again.
	LongestCatchUp = 7 * 24 * time.Hour
	// catchUpStep is the most ticks lived in one call, so that a long stop is saved on the way.
	catchUpStep = 3600
	// late is the delay, in ticks, that means the server was stopped: nobody could be watching.
	late = 10
	// unread is how many news a page may be behind before it is cut. It then comes back by itself.
	unread = 32
)

var (
	// ErrUnknownOrder refuses an order that does not exist, or that is not theirs to give.
	ErrUnknownOrder = errors.New("unknown order")
	// ErrTarget refuses a target that could not be one for this deck, or marks that could not be on it, whatever is ordered before it.
	ErrTarget = errors.New("not a plan for this deck")
)

// LivingWorld is the one world of the server. It goes on whether someone watches or not.
type LivingWorld struct {
	store  domain.Store
	atlas  *Atlas
	saving sync.Mutex // one save at a time, taken before mu

	mu       sync.Mutex
	world    domain.World
	chart    chart
	at       time.Time // real time the world has reached
	lastSeen time.Time // last sign of a player
	orders   []domain.Order
	unsaved  []domain.Event
	pages    map[chan News]struct{}
}

// Wake takes the world back where it was saved, or starts a new one with this seed. The store reads it with the same lore, and
// the atlas is the one of the same file.
func Wake(ctx context.Context, store domain.Store, lore *domain.Lore, atlas *Atlas, seed uint64, now time.Time) (*LivingWorld, error) {
	l := &LivingWorld{store: store, atlas: atlas, chart: chart{atlas: atlas}, at: now, pages: map[chan News]struct{}{}}
	saved, found, err := store.Load(ctx)
	switch {
	case err != nil:
		return nil, fmt.Errorf("load the world: %w", err)
	case found:
		l.at = saved.At
		l.world, l.unsaved = domain.Reopen(saved.World)
	default:
		l.world, l.unsaved = domain.NewWorld(lore, seed)
	}
	return l, nil
}

// Advance lives the ticks due at this real time, those missed while the server was stopped included. more is true
// when some are left: save, then call it again.
func (l *LivingWorld) Advance(now time.Time) (lived int, more bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if behind := now.Sub(l.at); behind > LongestCatchUp {
		l.at = now.Add(-LongestCatchUp)
	}
	due := int(now.Sub(l.at) / TickLasts)
	if due <= 0 {
		return 0, false // also when the clock of the machine was set back
	}
	lived = min(due, catchUpStep)
	in := domain.Input{Watched: due <= late && now.Sub(l.lastSeen) < PresenceLasts, Orders: l.orders}
	before := l.world
	var events []domain.Event
	for range lived {
		var told []domain.Event
		l.world, told = domain.Step(l.world, in)
		events = append(events, told...)
		in.Orders = nil
	}
	l.orders = nil
	l.at = l.at.Add(time.Duration(lived) * TickLasts)
	l.unsaved = append(l.unsaved, events...)
	built, things, target := rebuilt(before, l.world)
	marks, painted := repainted(before, l.world)
	printers, gone := printed(before, l.world)
	capsules, dismantled := gathered(before, l.world)
	var decisions *[]SeenDecision
	if len(l.pages) > 0 { // only for those who follow
		decisions = undecided(before, l.world)
	}
	l.publish(News{Seen: see(l.world), Sky: l.chart.see(l.world), Events: tell(l.world.Lore, l.atlas, events), Crew: changed(before, l.world, lived), Printers: printers, Gone: gone, Capsules: capsules, Dismantled: dismantled, Stock: restocked(before, l.world), Lore: learned(before, l.world), Study: studied(before, l.world), Decisions: decisions,
		Built: built, Things: things, Target: target, Marks: marks, Painted: painted})
	return lived, due > lived
}

// publish never waits for a page: one that does not follow is cut.
func (l *LivingWorld) publish(news News) {
	for page := range l.pages {
		select {
		case page <- news:
		default:
			delete(l.pages, page)
			close(page)
		}
	}
}

// Follow gives the world as it is, then its news. Following is not being present: see Present. The channel closes
// when the page is too late. Call stop when done.
func (l *LivingWorld) Follow() (welcome Welcome, news <-chan News, stop func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	page := make(chan News, unread)
	l.pages[page] = struct{}{}
	return Welcome{Seen: see(l.world), Deck: l.world.Deck, Target: l.world.Target, Marks: listed(l.world.Marks), Painted: listed(l.world.Painted()), Systems: l.atlas.describe(l.world.Lore), Speeds: paces(), Sky: l.chart.see(l.world), Crew: seeCrew(l.world),
		Printers: seePrinters(l.world), Capsules: seeCapsules(l.world), Stock: seeStock(l.world), Lore: seeLore(l.world), Study: seeStudy(l.world), Decisions: seeDecisions(l.world)}, page, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if _, open := l.pages[page]; open {
			delete(l.pages, page)
			close(page)
		}
	}
}

// Present notes that a player is watching now.
func (l *LivingWorld) Present(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lastSeen = now
}

// Intervene takes an order of an admin, obeyed at the next tick.
func (l *LivingWorld) Intervene(order domain.Order) error { return l.ask(order, domain.AdminOrders) }

// Decide takes an order of a player, obeyed at the next tick.
func (l *LivingWorld) Decide(order domain.Order) error { return l.ask(order, domain.PlayerOrders) }

func (l *LivingWorld) ask(order domain.Order, theirs []domain.OrderKind) error {
	if !slices.Contains(theirs, order.Kind) {
		return fmt.Errorf("%w: %q", ErrUnknownOrder, order.Kind)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if order.Kind == domain.OrderWorks && (!l.world.Deck.MayBecome(order.Target) || !order.Target.MayBear(order.Marks)) {
		return ErrTarget
	}
	l.orders = append(l.orders, order)
	return nil
}

// Save keeps the world and what happened since the last save.
func (l *LivingWorld) Save(ctx context.Context) error {
	l.saving.Lock()
	defer l.saving.Unlock()
	l.mu.Lock()
	saved, events := domain.Saved{World: l.world, At: l.at}, slices.Clone(l.unsaved)
	l.mu.Unlock()
	if err := l.store.Save(ctx, saved, events); err != nil {
		return fmt.Errorf("save the world: %w", err) // the events wait for the next save
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.unsaved = slices.Clone(l.unsaved[len(events):])
	return nil
}

// Journal gives the latest events numbered under before, the last one first, saved or not yet. Without choices,
// those of a room or of a work are left out: they would hide the rest (ADR 0014).
func (l *LivingWorld) Journal(ctx context.Context, before int64, limit int, choices bool) ([]Told, error) {
	l.saving.Lock() // no event may move to the store between the two readings
	defer l.saving.Unlock()
	l.mu.Lock()
	unsaved, lore := slices.Clone(l.unsaved), l.world.Lore
	l.mu.Unlock()
	var events []domain.Event
	for _, e := range slices.Backward(unsaved) {
		if e.Seq < before && len(events) < limit && (choices || !e.Kind.Choice()) {
			events = append(events, e)
		}
	}
	if len(events) == limit {
		return tell(lore, l.atlas, events), nil
	}
	if len(events) > 0 {
		before = events[len(events)-1].Seq
	}
	kept, err := l.store.Events(ctx, before, limit-len(events), choices)
	if err != nil {
		return nil, fmt.Errorf("read the journal: %w", err)
	}
	return tell(lore, l.atlas, append(events, kept...)), nil
}

// Lore gives all that the ark can make and learn: it never changes while the server runs.
func (l *LivingWorld) Lore() *domain.Lore { return l.Copy().Lore }

// Copy gives the world as it is now, to try things on it: nothing done to the copy reaches the real one.
func (l *LivingWorld) Copy() domain.World {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.world
}

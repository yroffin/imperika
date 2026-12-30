// Package pocketbase keeps the world and the accounts in PocketBase, and hosts our routes.
package pocketbase

import (
	"context"
	"fmt"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/imperika/internal/domain"
)

const (
	// format is the shape of the world saved. Raise it when domain.World changes in a way JSON does not absorb, and
	// convert the older ones in Load, with a test.
	//   1: nobody aboard
	//   2: a crew
	//   3: a deck in cells, and no more in tiles
	//   4: humans with needs
	//   5: an ark that travels
	//   6: a planet chosen for the next departure; without the field, none is
	//   7: a speed
	//   8: a system; without the fields of a jump, none is asked and the engines are ready
	//   9: a hull apart from the walls, a target, and who works
	//   10: marks on the floor; without the field, there is none
	//   11: things on the deck, and a stock; without the fields of the printers and of the cubes, there is none
	//   12: capsules; without the fields of the capsules and of a departure that waits for them, there is none
	//   13: more materials, software, and capsules that search
	//   14: technologies in place of the software, a goal and trials, a stock by the ids of the materials, and trips that keep their numbers
	format = 14
	// longestJournal is the number of events kept, the oldest go first. The choices, of a room, of a work or of a cube, have as many
	// for themselves, or they would push the rest out in three days (ADR 0014).
	longestJournal = 100_000
	// The two parts of the journal, written as in the indexes of the migration, or SQLite would not use them.
	choices    = "kind IN ('room_chosen', 'work_taken', 'carrying_taken')"
	notChoices = "kind NOT IN ('room_chosen', 'work_taken', 'carrying_taken')"
)

// Store implements domain.Store. The world saved is a copy: changing it in the admin UI while the server runs does
// nothing, the living one is in memory (ADR 0001).
type Store struct {
	App core.App
	// Lore is what the world saved is read with: it holds the ids of the file, not the ranks.
	Lore *domain.Lore
}

// Load implements domain.Store.
func (s Store) Load(context.Context) (domain.Saved, bool, error) {
	records, err := s.App.FindRecordsByFilter("world", "id != ''", "", 2, 0)
	if err != nil || len(records) == 0 {
		return domain.Saved{}, false, err
	}
	if len(records) > 1 {
		return domain.Saved{}, false, fmt.Errorf("there are %d worlds: keep one", len(records))
	}
	record := records[0]
	found := record.GetInt("format")
	if found < 1 || found > format {
		return domain.Saved{}, false, fmt.Errorf("the world has format %d, this server reads up to %d", found, format)
	}
	saved := domain.Saved{World: domain.World{Lore: s.Lore}}
	state := []byte(record.GetString("state"))
	if err := decode(state, s.Lore, &saved.World); err != nil {
		return saved, false, fmt.Errorf("read the world: %w", err)
	}
	if found < 9 {
		// Every world had the same plan, which nobody could change. Its floor is still floor: people keep their cells.
		saved.World.Deck = domain.FirstDeck()
		saved.World.Target = saved.World.Deck
	}
	switch {
	case found < 2:
		saved.World = domain.Board(saved.World)
	case found < 4:
		saved.World = domain.GiveNeeds(saved.World)
	}
	if found < 5 {
		first := domain.Site{System: s.Lore.System(oldSystem)}
		from := s.Lore.Planet(first.System, "c")
		if first.Planet = s.Lore.Planet(first.System, "b"); first.Planet < 1 || from < 1 {
			return saved, false, missing(ofSystems, "planet", "b or c", "/voyage")
		}
		saved.World = domain.Moor(saved.World, first, from)
	}
	if found < 7 {
		saved.World.Speed = domain.Cruise // the only one there was
	}
	if found < 8 {
		saved.World.System = s.Lore.System(oldSystem)
	}
	if found < 11 {
		saved.World.Deck.Things, saved.World.Target.Things = []domain.Thing{}, []domain.Thing{} // nobody could place any
		saved.World.Stock = s.Lore.FirstStock()
	}
	if found < 14 {
		for i := range saved.World.Capsules {
			if c := &saved.World.Capsules[i]; c.Away() {
				c.Way, c.Hold = 60, 16 // the only ones there were
			} else if c.Cubes > 0 {
				c.Hold = 16
			}
		}
	}
	switch {
	case found < 13:
		saved.World = domain.Equip(saved.World)
	case found < 14:
		// A software had the id of its technology.
		var old struct {
			Software []domain.Technology `json:"software"`
		}
		if err := decode(state, s.Lore, &old); err != nil {
			return saved, false, fmt.Errorf("read the software: %w", err)
		}
		saved.World.Known = old.Software
	}
	// Kept as text: a date field of PocketBase is cut to the millisecond.
	saved.At, err = time.Parse(time.RFC3339Nano, record.GetString("reached"))
	return saved, err == nil, err
}

// Save implements domain.Store.
func (s Store) Save(_ context.Context, saved domain.Saved, events []domain.Event) error {
	state, err := encode(saved.World)
	if err != nil {
		return err
	}
	return s.App.RunInTransaction(func(tx core.App) error {
		record, err := only(tx, "world")
		if err != nil {
			return err
		}
		record.Set("format", format)
		record.Set("reached", saved.At.UTC().Format(time.RFC3339Nano))
		record.Set("state", string(state))
		if err := tx.Save(record); err != nil {
			return err
		}
		if len(events) == 0 {
			return nil
		}
		journal, err := tx.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		for _, e := range events {
			line := core.NewRecord(journal)
			line.Set("seq", e.Seq)
			line.Set("tick", e.Tick)
			line.Set("kind", string(e.Kind))
			line.Set("why", string(e.Why))
			line.Set("author", e.By)
			line.Set("name", e.Who.Name)
			line.Set("robot", e.Who.Robot)
			line.Set("room", string(e.Room))
			line.Set("planet", e.Planet)
			line.Set("system", e.System)
			line.Set("speed", string(e.Speed))
			line.Set("cells", e.Cells)
			line.Set("recipe", e.Recipe)
			line.Set("material", e.Material)
			line.Set("cubes", e.Cubes)
			line.Set("software", e.Software)
			line.Set("technology", e.Technology)
			line.Set("file", e.File)
			if e.Kind.AboutThing() {
				line.Set("at", e.At)
			}
			if e.Kind == domain.WorksOrdered {
				line.Set("target", e.Target)
				line.Set("marks", e.Marks)
				line.Set("added", e.Added)
				line.Set("rubbed", e.Rubbed)
			}
			if err := tx.Save(line); err != nil {
				return fmt.Errorf("event %d: %w", e.Seq, err)
			}
		}
		for _, part := range []string{choices, notChoices} {
			_, err := tx.DB().NewQuery("DELETE FROM journal WHERE " + part + " AND seq <= " +
				"(SELECT seq FROM journal WHERE " + part + " ORDER BY seq DESC LIMIT 1 OFFSET {:kept})").
				Bind(dbx.Params{"kept": longestJournal}).Execute()
			if err != nil {
				return fmt.Errorf("shorten the journal: %w", err)
			}
		}
		return nil
	})
}

// only gives the one record of a collection, new when there is none yet.
func only(app core.App, name string) (*core.Record, error) {
	records, err := app.FindRecordsByFilter(name, "id != ''", "", 1, 0)
	if err != nil {
		return nil, err
	}
	if len(records) == 1 {
		return records[0], nil
	}
	collection, err := app.FindCollectionByNameOrId(name)
	if err != nil {
		return nil, err
	}
	return core.NewRecord(collection), nil
}

// Events implements domain.Store.
func (s Store) Events(_ context.Context, before int64, limit int, withChoices bool) ([]domain.Event, error) {
	query := s.App.RecordQuery("journal").AndWhere(dbx.NewExp("seq < {:before}", dbx.Params{"before": before}))
	if !withChoices {
		query.AndWhere(dbx.NewExp(notChoices))
	}
	var records []*core.Record
	if err := query.OrderBy("seq DESC").Limit(int64(limit)).All(&records); err != nil {
		return nil, err
	}
	events := make([]domain.Event, len(records))
	for i, r := range records {
		events[i] = domain.Event{Seq: int64(r.GetInt("seq")), Tick: int64(r.GetInt("tick")), Kind: domain.EventKind(r.GetString("kind")),
			Why: domain.Cause(r.GetString("why")), By: r.GetString("author"),
			Who: domain.Who{Name: r.GetString("name"), Robot: r.GetInt("robot")}, Room: domain.Place(r.GetString("room")),
			Planet: r.GetString("planet"), System: r.GetString("system"), Speed: domain.Speed(r.GetString("speed")), Cells: r.GetInt("cells"),
			Recipe: r.GetString("recipe"), Material: r.GetString("material"), Cubes: r.GetInt("cubes"),
			Software: r.GetString("software"), Technology: r.GetString("technology"), File: r.GetString("file")}
		if events[i].Planet != "" && events[i].System == "" {
			events[i].System = oldSystem
		}
		if events[i].Kind.AboutThing() {
			if err := r.UnmarshalJSONField("at", &events[i].At); err != nil {
				return nil, fmt.Errorf("event %d: %w", events[i].Seq, err)
			}
		}
		if events[i].Kind == domain.WorksOrdered {
			if err := r.UnmarshalJSONField("target", &events[i].Target); err != nil {
				return nil, fmt.Errorf("event %d: %w", events[i].Seq, err)
			}
			events[i].Added, events[i].Rubbed = r.GetInt("added"), r.GetInt("rubbed")
			if raw := r.GetString("marks"); raw != "" && raw != "null" && raw != "[]" { // there may be none, or the line is older than the marks
				if err := r.UnmarshalJSONField("marks", &events[i].Marks); err != nil {
					return nil, fmt.Errorf("event %d: %w", events[i].Seq, err)
				}
			}
		}
	}
	return events, nil
}

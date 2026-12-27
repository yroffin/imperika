// Package migrations holds the schema of the collections. A released migration is never edited: a schema change is a
// new file.
package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// Every rule stays nil: the collections are read in the admin UI and by our own code only, never through PocketBase's
// public record API (ADR 0001).
func init() {
	m.Register(func(app core.App) error {
		world := core.NewBaseCollection("world")
		world.Fields.Add(
			&core.NumberField{Name: "format", OnlyInt: true, Required: true},
			&core.TextField{Name: "reached", Required: true},
			&core.JSONField{Name: "state", MaxSize: 20 << 20, Required: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		if err := app.Save(world); err != nil {
			return err
		}
		journal := core.NewBaseCollection("journal")
		journal.Fields.Add(
			&core.NumberField{Name: "seq", OnlyInt: true, Required: true},
			&core.NumberField{Name: "tick", OnlyInt: true}, // 0 is a value: never Required
			&core.TextField{Name: "kind", Required: true},
			&core.TextField{Name: "why", Required: true},
			&core.TextField{Name: "author"},
		)
		journal.AddIndex("idx_journal_seq", true, "seq", "")
		return app.Save(journal)
	}, func(app core.App) error {
		for _, name := range []string{"journal", "world"} {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			if err := app.Delete(collection); err != nil {
				return err
			}
		}
		return nil
	})
}

package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells who chose which room. Each of its two parts has an index, to be read and shortened alone (ADR 0014).
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(
			&core.TextField{Name: "name"},
			&core.NumberField{Name: "robot", OnlyInt: true},
			&core.TextField{Name: "room"},
		)
		journal.AddIndex("idx_journal_choices", false, "seq", "kind = 'room_chosen'")
		journal.AddIndex("idx_journal_others", false, "seq", "kind != 'room_chosen'")
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.RemoveIndex("idx_journal_choices")
		journal.RemoveIndex("idx_journal_others")
		for _, name := range []string{"name", "robot", "room"} {
			journal.Fields.RemoveByName(name)
		}
		return app.Save(journal)
	})
}

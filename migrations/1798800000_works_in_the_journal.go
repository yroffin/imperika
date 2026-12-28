package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells what is to be made of the deck, whole, so that the world can be lived again from it (ADR 0029). Who goes
// to work is as frequent as the choices of a room: they share a part of the journal (ADR 0014).
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(
			&core.JSONField{Name: "target", MaxSize: 64 << 10},
			&core.NumberField{Name: "cells", OnlyInt: true},
		)
		journal.RemoveIndex("idx_journal_choices")
		journal.RemoveIndex("idx_journal_others")
		journal.AddIndex("idx_journal_choices", false, "seq", "kind IN ('room_chosen', 'work_taken')")
		journal.AddIndex("idx_journal_others", false, "seq", "kind NOT IN ('room_chosen', 'work_taken')")
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.RemoveByName("target")
		journal.Fields.RemoveByName("cells")
		journal.RemoveIndex("idx_journal_choices")
		journal.RemoveIndex("idx_journal_others")
		journal.AddIndex("idx_journal_choices", false, "seq", "kind = 'room_chosen'")
		journal.AddIndex("idx_journal_others", false, "seq", "kind != 'room_chosen'")
		return app.Save(journal)
	})
}

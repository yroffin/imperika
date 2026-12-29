package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells of the printers: which one, by its corner, its recipe and what it lacks. Who goes to carry is as frequent
// as who goes to work: they share a part of the journal (ADR 0014, ADR 0032).
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(
			&core.JSONField{Name: "at", MaxSize: 64},
			&core.TextField{Name: "recipe"},
			&core.TextField{Name: "material"},
		)
		journal.RemoveIndex("idx_journal_choices")
		journal.RemoveIndex("idx_journal_others")
		journal.AddIndex("idx_journal_choices", false, "seq", "kind IN ('room_chosen', 'work_taken', 'carrying_taken')")
		journal.AddIndex("idx_journal_others", false, "seq", "kind NOT IN ('room_chosen', 'work_taken', 'carrying_taken')")
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		for _, name := range []string{"at", "recipe", "material"} {
			journal.Fields.RemoveByName(name)
		}
		journal.RemoveIndex("idx_journal_choices")
		journal.RemoveIndex("idx_journal_others")
		journal.AddIndex("idx_journal_choices", false, "seq", "kind IN ('room_chosen', 'work_taken')")
		journal.AddIndex("idx_journal_others", false, "seq", "kind NOT IN ('room_chosen', 'work_taken')")
		return app.Save(journal)
	})
}

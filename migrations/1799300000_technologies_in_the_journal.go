package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells which technology was studied, chosen for a goal or tried by a printer, and which file the server started with (ADR 0036).
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(&core.TextField{Name: "technology"}, &core.TextField{Name: "file"})
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.RemoveByName("technology")
		journal.Fields.RemoveByName("file")
		return app.Save(journal)
	})
}

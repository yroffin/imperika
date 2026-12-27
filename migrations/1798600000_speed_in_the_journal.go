package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells which speed was chosen for the ark (ADR 0026).
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(&core.TextField{Name: "speed"})
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.RemoveByName("speed")
		return app.Save(journal)
	})
}

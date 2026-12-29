package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells how many cubes a capsule brought (ADR 0034). Its corner, its planet and the material have their fields already.
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(&core.NumberField{Name: "cubes", OnlyInt: true})
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.RemoveByName("cubes")
		return app.Save(journal)
	})
}

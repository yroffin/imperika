package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The journal tells what is painted on the floors too, whole, as for the plan (ADR 0029).
func init() {
	m.Register(func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		journal.Fields.Add(
			&core.JSONField{Name: "marks", MaxSize: 128 << 10},
			&core.NumberField{Name: "added", OnlyInt: true},
			&core.NumberField{Name: "rubbed", OnlyInt: true},
		)
		return app.Save(journal)
	}, func(app core.App) error {
		journal, err := app.FindCollectionByNameOrId("journal")
		if err != nil {
			return err
		}
		for _, name := range []string{"marks", "added", "rubbed"} {
			journal.Fields.RemoveByName(name)
		}
		return app.Save(journal)
	})
}

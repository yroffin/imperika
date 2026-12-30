package application

import (
	"reflect"

	"github.com/yroffin/imperika/internal/domain"
)

// SeenDecision is what waits for a choice of the players, the same for all (ADR 0041).
type SeenDecision struct {
	Kind domain.Undecided `json:"kind"`
	// Count is how many things wait for it.
	Count int `json:"count"`
	// At is the corner of the capsule that may search, or of the first printer without a recipe, null for the others.
	At *domain.Cell `json:"at"`
	// Zone is where the printer without a recipe is, null when there are several.
	Zone *domain.Place `json:"zone"`
	// Planet is the one to search, and Technology the goal that nobody works for, by its place. Both are null for the others.
	Planet     *string `json:"planet"`
	Technology *int    `json:"technology"`
}

func seeDecisions(w domain.World) []SeenDecision {
	waits := w.ToDecide()
	out := make([]SeenDecision, len(waits)) // never nil: the pages expect a list
	for i, d := range waits {
		out[i] = SeenDecision{Kind: d.Kind, Count: d.Count, Technology: position(d.Technology)}
		if d.Kind == domain.WorldToSearch || d.Kind == domain.NoRecipeSet {
			out[i].At = &d.At
		}
		if d.Zone != "" {
			out[i].Zone = &d.Zone
		}
		if d.Planet != 0 {
			out[i].Planet = &w.Lore.Systems[w.System].Planets[d.Planet].ID
		}
	}
	return out
}

// undecided gives what waits for a choice, only if it changed since some ticks before.
func undecided(before, after domain.World) *[]SeenDecision {
	waits := seeDecisions(after)
	if reflect.DeepEqual(seeDecisions(before), waits) {
		return nil
	}
	return &waits
}

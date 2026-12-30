package domain

import "slices"

// What waits for a choice of the players (ADR 0041). It is found again from the world, never saved, and no rule waits for it: the ark goes
// on without them.

// Undecided is a kind of choice that waits.
type Undecided string

// Kinds of choices, in the order they are told.
const (
	// NextCourse is the planet to go to after this one: without a choice, it is drawn by chance.
	NextCourse Undecided = "course"
	// WorldToSearch is the software of the forgotten world beside the ark, that nobody has asked for.
	WorldToSearch Undecided = "search"
	// NoRecipeSet is for printers that do nothing.
	NoRecipeSet Undecided = "recipe"
	// NoGoalSet is for printers that study, without a goal.
	NoGoalSet Undecided = "goal"
	// NobodyStudies is a goal that no printer works for, though something could be studied now.
	NobodyStudies Undecided = "study"
)

// Undecideds lists them all.
var Undecideds = []Undecided{NextCourse, WorldToSearch, NoRecipeSet, NoGoalSet, NobodyStudies}

// Decision is what waits for a choice, with what it is about: the rest is empty.
type Decision struct {
	Kind Undecided
	// Count is how many things wait for it.
	Count int
	// At is the corner of the first of them, for a search and for a recipe.
	At Cell
	// Zone is where the printer without a recipe is, when there is only one.
	Zone Place
	// Planet is the one to search, in the system of the ark.
	Planet Planet
	// Technology is the goal that nobody works for.
	Technology Technology
}

// ToDecide lists what waits for a choice, one line for each kind.
func (w World) ToDecide() (waits []Decision) {
	if !w.UnderWay() && !w.Held() && w.Next == 0 {
		waits = append(waits, Decision{Kind: NextCourse, Count: 1})
	}
	if i := slices.IndexFunc(w.Capsules, w.maySearch); i >= 0 {
		waits = append(waits, Decision{Kind: WorldToSearch, Count: 1, At: w.Capsules[i].At, Planet: w.Voyage.To})
	}
	recipe, goal := Decision{Kind: NoRecipeSet}, Decision{Kind: NoGoalSet}
	for _, p := range w.Printers {
		switch does, _ := w.Printing(p); does {
		case NoRecipe:
			if recipe.Count++; recipe.Count == 1 {
				recipe.At = p.At
			}
		case NoGoal:
			goal.Count++
		}
	}
	if recipe.Count == 1 {
		if thing, there := w.Deck.thingOn(recipe.At); there {
			recipe.Zone = w.Deck.zone(thing)
		}
	}
	for _, some := range []Decision{recipe, goal} {
		if some.Count > 0 {
			waits = append(waits, some)
		}
	}
	if w.Studied() != 0 && w.Studying() == 0 {
		waits = append(waits, Decision{Kind: NobodyStudies, Count: 1, Technology: w.Goal})
	}
	return waits
}

// maySearch tells whether a search asked for now of a capsule would be made: the ark is there long enough once it can go.
func (w *World) maySearch(c CapsuleAt) bool {
	leaves := w.Tick
	if c.Away() {
		leaves = c.Back()
	}
	return !w.Held() && w.Searching(c) == SearchReady && w.back(leaves)
}

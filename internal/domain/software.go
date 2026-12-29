package domain

import "slices"

// A recipe needs its software (ADR 0035). The ark has one from the start, and the others are on worlds where people once lived: a player
// has a capsule search them.

// FirstSoftware is what the ark never forgot.
func FirstSoftware() []RecipeKind { return []RecipeKind{SteelRecipe} }

// Equip gives the first software to a world that has none, and counts in its stock the materials it did not know.
func Equip(w World) World {
	w.Software, w.Had = FirstSoftware(), []Material{IronOre, Coal} // the ark always had some
	w.Stock = append(slices.Clone(w.Stock), make([]int, len(Materials)-len(w.Stock))...)
	return w
}

// Knows tells whether the ark has the software of a recipe.
func (w World) Knows(kind RecipeKind) bool { return slices.Contains(w.Software, kind) }

// Known lists the recipes that a printer may follow, in the order of Recipes.
func (w World) Known() []Recipe {
	return slices.DeleteFunc(slices.Clone(Recipes), func(r Recipe) bool { return !w.Knows(r.Kind) })
}

// ForgottenWorld is a planet where people once lived.
type ForgottenWorld struct {
	System System     `json:"system"`
	Planet Planet     `json:"planet"`
	Recipe RecipeKind `json:"recipe"`
}

// Searched lists the forgotten worlds whose software the ark has, and counts the others.
func (w World) Searched() (searched []ForgottenWorld, left int) {
	for _, s := range sites {
		switch {
		case s.software == "":
		case w.Knows(s.software):
			searched = append(searched, ForgottenWorld{s.system, s.planet, s.software})
		default:
			left++
		}
	}
	return searched, left
}

// Listed gives the materials that count for the ark: it has had some, can make it, or can gather it from where it is. The raw ones come first.
func (w World) Listed() []Material {
	var raw, made []Material
	beside := !w.UnderWay() && !w.Between()
	for i, m := range Materials {
		from := slices.IndexFunc(Recipes, func(r Recipe) bool { return r.Gives == m })
		switch {
		case from >= 0:
			if w.Knows(Recipes[from].Kind) || w.Stock[i] > 0 {
				made = append(made, m)
			}
		case slices.Contains(w.Had, m) || w.Stock[i] > 0 || beside && slices.Contains(w.System.Holds(w.Voyage.To), m):
			raw = append(raw, m)
		}
	}
	return append(raw, made...)
}

// Searching tells whether a player may have a capsule search the world beside the ark, or why not.
type Searching string

// What may be said to who wants a world searched, the first one that holds.
const (
	SearchReady     Searching = "ready"
	NothingToSearch Searching = "none" // no forgotten world beside the ark
	SearchDone      Searching = "searched"
	SearchLeaves    Searching = "leaving" // the target has the capsule no more
	SearchGoes      Searching = "asked"   // this one is to do it, or is at it
	SearchByOther   Searching = "other"
)

// Searchings lists them all.
var Searchings = []Searching{SearchReady, NothingToSearch, SearchDone, SearchLeaves, SearchGoes, SearchByOther}

// Searching tells it for one capsule. It may have to wait before it goes, as for cubes: see Gathering.
func (w World) Searching(c CapsuleAt) Searching {
	software := w.System.site(w.Voyage.To).software
	switch {
	case software == "" || w.UnderWay() || w.Between():
		return NothingToSearch
	case w.Knows(software):
		return SearchDone
	case !w.Keeps(c):
		return SearchLeaves
	case c.Search.Asked:
		return SearchGoes
	case slices.ContainsFunc(w.Capsules, func(other CapsuleAt) bool { return other.Search.Asked }):
		return SearchByOther
	}
	return SearchReady
}

// search has a capsule search the world beside the ark at its next trip.
func (t *turn) search(o Order) {
	c := t.capsule(o.At)
	if c == nil || t.Searching(*c) != SearchReady {
		return
	}
	t.Capsules = slices.Clone(t.Capsules)
	t.capsule(o.At).Search = Search{Asked: true, By: o.By}
	t.record(Event{Kind: SearchAsked, Why: ByPlayer, By: o.By, At: o.At, Planet: t.Voyage.To})
}

// learn takes the software that a capsule brings back.
func (t *turn) learn(c CapsuleAt) {
	software := t.System.site(c.To).software
	t.Software = append(slices.Clone(t.Software), software)
	t.record(Event{Kind: SoftwareFound, Why: ByPlayer, By: c.Search.By, At: c.At, Planet: c.To, Software: software})
}

// dropSearches forgets those that did not begin before the ark leaves.
func (t *turn) dropSearches() {
	for i, c := range t.Capsules {
		if c.Search.Asked {
			t.Capsules = slices.Clone(t.Capsules)
			t.Capsules[i].Search = Search{}
		}
	}
}

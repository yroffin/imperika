package application

import (
	"reflect"
	"slices"

	"github.com/yroffin/imperika/internal/domain"
)

// What the pages receive of all that the ark can make and learn (ADR 0036). The names and the colours are those of the file.

// KnownLore is what the players may know of it. It only changes when something is learned.
type KnownLore struct {
	// Materials are those that they may know of.
	Materials []KnownMaterial `json:"materials"`
	// Recipes are those that a printer may follow.
	Recipes []KnownRecipe `json:"recipes"`
	// Technologies are all of them, in the order of the file: the others name one by its place here, from 0.
	Technologies []KnownTechnology `json:"technologies"`
	// ToFind counts the software that is not aboard, and Searched lists the forgotten worlds whose software is.
	ToFind   int             `json:"toFind"`
	Searched []SearchedWorld `json:"searched"`
}

// KnownMaterial is what never changes of a material.
type KnownMaterial struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// KnownRecipe is what a printer makes: from a cube at each input, in their order.
type KnownRecipe struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Role        string `json:"role"`
	// Takes and Gives are materials, null for those that the players may not know of.
	Takes []*string `json:"takes"`
	Gives *string   `json:"gives"`
	// Lasts is in ticks, with what the ark knows.
	Lasts int `json:"lasts"`
}

// KnownTechnology is one of the graph.
type KnownTechnology struct {
	// Column is its place in it from the left, from 0: after all its needs, which are those that it builds on.
	Column int   `json:"column"`
	Needs  []int `json:"needs"`
	// About is null for one still to be found: nothing else is told of it.
	About *AboutTechnology `json:"about"`
}

// AboutTechnology is what there is to read about one.
type AboutTechnology struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Recipe is the one that it gives, null for none.
	Recipe *KnownRecipe `json:"recipe"`
	// Changes are the numbers that it changes.
	Changes []KnownChange `json:"changes"`
	// Takes is what a trial takes, null for a material that the players may not know of, and Trials how many are needed: none for one that
	// is not studied.
	Takes  []*string `json:"takes"`
	Trials int       `json:"trials"`
}

// KnownChange is a number before and after a technology.
type KnownChange struct {
	Number domain.NumberName `json:"number"`
	Before int               `json:"before"`
	After  int               `json:"after"`
}

// SearchedWorld is a forgotten world whose software is aboard.
type SearchedWorld struct {
	System string `json:"system"`
	Planet string `json:"planet"`
	// Technology is the one that it gave, by its place, and Words what was left there with it.
	Technology int    `json:"technology"`
	Words      string `json:"words"`
}

// SeenStudy is what the ark studies.
type SeenStudy struct {
	// Goal is the technology that the players want, and Studied the one that trials are for, by their places. Both are null for none.
	Goal    *int `json:"goal"`
	Studied *int `json:"studied"`
	// Open lists those that may be chosen for the goal, by their places.
	Open []int `json:"open"`
	// Misses is true when a software still to be found is on the way to the goal, and Printers counts those that study.
	Misses   bool `json:"misses"`
	Printers int  `json:"printers"`
	// Progress has a line for each of the technologies, in their order.
	Progress []SeenProgress `json:"progress"`
}

// SeenProgress is where the ark is with a technology.
type SeenProgress struct {
	Standing domain.Standing `json:"standing"`
	// Made is how many trials were made, and Left how many are still to be: both are 0 for one that is known.
	Made int `json:"made"`
	Left int `json:"left"`
}

// position gives the one of a technology in the lists that the pages have, null for none.
func position(t domain.Technology) *int {
	if t == 0 {
		return nil
	}
	i := int(t) - 1
	return &i
}

// ids names materials for the pages, null for those that are not in a list.
func ids(lore *domain.Lore, named []domain.Material, some ...domain.Material) []*string {
	out := make([]*string, len(some)) // never nil: the pages expect a list
	for i, m := range some {
		if slices.Contains(named, m) {
			out[i] = &lore.Materials[m].ID
		}
	}
	return out
}

func seeRecipe(w domain.World, named []domain.Material, r domain.RecipeKind) KnownRecipe {
	recipe := w.Lore.Recipes[r]
	return KnownRecipe{ID: recipe.ID, Name: recipe.Name, Description: recipe.Description, Role: recipe.Role,
		Takes: ids(w.Lore, named, recipe.Takes...), Gives: ids(w.Lore, named, recipe.Gives)[0], Lasts: w.Lasts(r)}
}

func seeLore(w domain.World) KnownLore {
	named := w.Named()
	searched, left := w.Searched()
	seen := KnownLore{Materials: make([]KnownMaterial, len(named)), Recipes: []KnownRecipe{}, Technologies: make([]KnownTechnology, len(w.Lore.Technologies)-1),
		ToFind: left, Searched: make([]SearchedWorld, len(searched))}
	for i, m := range named {
		kind := w.Lore.Materials[m]
		seen.Materials[i] = KnownMaterial{ID: kind.ID, Name: kind.Name, Color: kind.Color}
	}
	for i := range w.Lore.Recipes {
		if r := domain.RecipeKind(i); w.Follows(r) {
			seen.Recipes = append(seen.Recipes, seeRecipe(w, named, r))
		}
	}
	for i := range seen.Technologies {
		t := domain.Technology(i + 1)
		kind := w.Lore.Technologies[t]
		seen.Technologies[i] = KnownTechnology{Column: kind.Column, Needs: make([]int, len(kind.Needs))}
		for j, need := range kind.Needs {
			seen.Technologies[i].Needs[j] = int(need) - 1
		}
		if kind.From == domain.FromFound && !w.Knows(t) {
			continue
		}
		about := AboutTechnology{ID: kind.ID, Name: kind.Name, Description: kind.Description, Changes: []KnownChange{}, Takes: ids(w.Lore, named, kind.Takes...), Trials: kind.Trials}
		if kind.Recipe > 0 {
			recipe := seeRecipe(w, named, kind.Recipe)
			about.Recipe = &recipe
		}
		for n, number := range domain.ChangedNumbers {
			if kind.Changes[n] > 0 {
				before, after := w.Effect(t, domain.Number(n))
				about.Changes = append(about.Changes, KnownChange{Number: number.Name, Before: before, After: after})
			}
		}
		seen.Technologies[i].About = &about
	}
	for i, world := range searched {
		system := &w.Lore.Systems[world.System]
		seen.Searched[i] = SearchedWorld{System: system.ID, Planet: system.Planets[world.Planet].ID, Technology: int(world.Left) - 1, Words: w.Lore.Technologies[world.Left].Words}
	}
	return seen
}

// learned gives what may be known, only if something was learned since some ticks before.
func learned(before, after domain.World) *KnownLore {
	if slices.Equal(before.Known, after.Known) {
		return nil
	}
	lore := seeLore(after)
	return &lore
}

func seeStudy(w domain.World) SeenStudy {
	seen := SeenStudy{Goal: position(w.Goal), Studied: position(w.Studied()), Misses: w.Misses(), Open: []int{}, Progress: make([]SeenProgress, len(w.Lore.Technologies)-1)}
	for _, p := range w.Printers {
		if p.Studies && w.Stays(p) {
			seen.Printers++
		}
	}
	for i := range seen.Progress {
		t := domain.Technology(i + 1)
		seen.Progress[i] = SeenProgress{Standing: w.Standing(t), Made: w.Made(t)}
		if !w.Knows(t) {
			seen.Progress[i].Left = max(0, w.Lore.Technologies[t].Trials-seen.Progress[i].Made)
		}
		if w.Aims(t) {
			seen.Open = append(seen.Open, i)
		}
	}
	return seen
}

// studied gives the study, only if it changed since some ticks before.
func studied(before, after domain.World) *SeenStudy {
	study := seeStudy(after)
	if reflect.DeepEqual(seeStudy(before), study) {
		return nil
	}
	return &study
}

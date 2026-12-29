package domain

import "slices"

// Some technologies are found, by their software (ADR 0035). It is on worlds where people once lived: a player has a capsule search them.

// ForgottenWorld is a planet where people once lived, and the technology whose software was left there.
type ForgottenWorld struct {
	Site
	Left Technology
}

// Searched lists the forgotten worlds whose software the ark has, and counts the others.
func (w World) Searched() (searched []ForgottenWorld, left int) {
	for i, s := range w.Lore.Systems {
		for j, p := range s.Planets {
			switch {
			case p.Left == 0:
			case w.Knows(p.Left):
				searched = append(searched, ForgottenWorld{Site{System(i), Planet(j)}, p.Left})
			default:
				left++
			}
		}
	}
	return searched, left
}

// Listed gives the materials that count for the ark: it has had some, can make it, or can gather it from where it is. The raw ones come first.
func (w World) Listed() []Material {
	var raw, made []Material
	beside := !w.UnderWay() && !w.Between()
	for i, kind := range w.Lore.Materials {
		switch m := Material(i); {
		case m == 0:
		case kind.Raw:
			if slices.Contains(w.Had, m) || w.Stock[m] > 0 || beside && slices.Contains(w.Lore.Holds(w.Beside()), m) {
				raw = append(raw, m)
			}
		case w.Stock[m] > 0 || w.makes(m):
			made = append(made, m)
		}
	}
	return append(raw, made...)
}

// makes tells whether a printer may give a material.
func (w World) makes(m Material) bool {
	return slices.ContainsFunc(w.Lore.Recipes, func(r Recipe) bool { return r.Gives == m && w.Knows(r.From) })
}

// Named lists the materials that players may know of: gathered, taken or given by a recipe that a printer may follow, or already aboard.
func (w World) Named() (named []Material) {
	for i, kind := range w.Lore.Materials[1:] {
		m := Material(i + 1)
		stock, printers, capsules, robots := w.Aboard(m)
		if kind.Raw || stock+printers+capsules+robots > 0 || slices.ContainsFunc(w.Lore.Recipes, func(r Recipe) bool {
			return w.Knows(r.From) && (r.Gives == m || slices.Contains(r.Takes, m))
		}) {
			named = append(named, m)
		}
	}
	return named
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
	left := w.Lore.Left(w.Beside())
	switch {
	case left == 0 || w.UnderWay() || w.Between():
		return NothingToSearch
	case w.Knows(left):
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
	t.record(Event{Kind: SearchAsked, Why: ByPlayer, By: o.By, At: o.At, Planet: t.planetID(t.Voyage.To)})
}

// learn takes the software that a capsule brings back.
func (t *turn) learn(c CapsuleAt) {
	left := t.Lore.Left(Site{t.System, c.To})
	if left == 0 || t.Knows(left) {
		return // one of the files has changed since it left
	}
	t.know(left)
	t.record(Event{Kind: SoftwareFound, Why: ByPlayer, By: c.Search.By, At: c.At, Planet: t.planetID(c.To), Software: t.Lore.Technologies[left].ID})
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

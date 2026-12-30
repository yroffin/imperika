package domain

import (
	"fmt"
	"slices"
	"strings"
)

// The systems are written in a file, given when the server starts (ADR 0038). The rules only know a system by its rank there, and a planet
// by its rank from its star: the first is 1, and 0 is none.

// System is the rank of a star and its planets.
type System int

// Planet is the rank of one of those of a system: two systems have the same ones.
type Planet int

// Site is a planet of a system.
type Site struct {
	System System
	Planet Planet
}

// The planets a system may have.
const (
	FewestPlanets = 2
	MostPlanets   = 8
)

// mostHeld is the materials a planet may hold.
const mostHeld = 2

// WrittenSystems is what the rules read of the file of the systems, as it is written there. File tells the file from another one.
type WrittenSystems struct {
	File    string
	Systems []WrittenSystem
}

// WrittenSystem is one of them, with its planets from the closest to the star to the farthest.
type WrittenSystem struct {
	ID      string
	Planets []WrittenPlanet
}

// WrittenPlanet is a planet, with the ids of what can be gathered there.
type WrittenPlanet struct {
	ID    string
	Holds []string
}

// SystemKind is what the rules know of a system. The first line of its planets is the one of none.
type SystemKind struct {
	ID      string
	Planets []PlanetKind
}

// PlanetKind is what the rules know of a planet.
type PlanetKind struct {
	ID string
	// Holds is what can be gathered there, which never runs out, and Left the technology whose software was left there, 0 for none.
	Holds []Material
	Left  Technology
}

// System finds one by its id, as Material.
func (l *Lore) System(id string) System { return ranked(l.systems, id) }

// Planet finds one of a system by its id, as Material.
func (l *Lore) Planet(s System, id string) Planet {
	if id == "" {
		return 0
	}
	if s > 0 && int(s) < len(l.Systems) {
		if p := slices.IndexFunc(l.Systems[s].Planets, func(p PlanetKind) bool { return p.ID == id }); p > 0 {
			return Planet(p)
		}
	}
	return -1
}

// Planets lists those of a system, from the closest to the star to the farthest.
func (l *Lore) Planets(s System) []Planet {
	planets := make([]Planet, len(l.Systems[s].Planets)-1)
	for i := range planets {
		planets[i] = Planet(i + 1)
	}
	return planets
}

// site gives what is known of a planet.
func (l *Lore) site(s Site) *PlanetKind { return &l.Systems[s.System].Planets[s.Planet] }

// Holds lists what can be gathered on a planet, the first one coming first when the ark has as much of both. Never write in it.
func (l *Lore) Holds(s Site) []Material { return l.site(s).Holds }

// Left gives the technology whose software was left on a planet, 0 for none.
func (l *Lore) Left(s Site) Technology { return l.site(s).Left }

// Beside is the planet beside the ark, or the one it goes to or comes from.
func (w World) Beside() Site { return Site{w.System, w.Voyage.To} }

// planetID gives the id of a planet of the system the ark is in, for the journal.
func (w *World) planetID(p Planet) string { return w.Lore.Systems[w.System].Planets[p].ID }

func isID(written string) bool {
	return strings.Trim(written, "abcdefghijklmnopqrstuvwxyz0123456789_") == ""
}

// readSystems gives their ranks to the systems and to their planets. What they hold is read once the materials are: see readHolds.
func (l *Lore) readSystems(from WrittenSystems) error {
	wrong := func(what string, where ...any) error { return Mistake{Where: where, What: what, InSystems: true} }
	none := PlanetKind{}
	l.SystemsFile, l.Systems = from.File, []SystemKind{{Planets: []PlanetKind{none}}}
	if len(from.Systems) == 0 {
		return wrong("there is no system", "systems")
	}
	for i, s := range from.Systems {
		switch count := len(s.Planets); {
		case s.ID == "":
			return wrong("the id is missing", "systems", i)
		case !isID(s.ID):
			return wrong(fmt.Sprintf("the id %q has something else than a to z, 0 to 9 and _", s.ID), "systems", i, "id")
		case l.System(s.ID) > 0:
			return wrong(fmt.Sprintf("the id %q is there twice", s.ID), "systems", i, "id")
		case count < FewestPlanets || count > MostPlanets:
			return wrong(fmt.Sprintf("%q has %d planets: from %d to %d", s.ID, count, FewestPlanets, MostPlanets), "systems", i, "planets")
		}
		kind := SystemKind{ID: s.ID, Planets: []PlanetKind{none}}
		for j, p := range s.Planets {
			switch {
			case p.ID == "":
				return wrong("the id is missing", "systems", i, "planets", j)
			case !isID(p.ID):
				return wrong(fmt.Sprintf("the id %q has something else than a to z, 0 to 9 and _", p.ID), "systems", i, "planets", j, "id")
			case slices.ContainsFunc(kind.Planets, func(other PlanetKind) bool { return other.ID == p.ID }):
				return wrong(fmt.Sprintf("the id %q is there twice", p.ID), "systems", i, "planets", j, "id")
			case len(p.Holds) < 1 || len(p.Holds) > mostHeld:
				return wrong(fmt.Sprintf("%q holds %d materials: 1 or %d", p.ID, len(p.Holds), mostHeld), "systems", i, "planets", j, "holds")
			}
			kind.Planets = append(kind.Planets, PlanetKind{ID: p.ID})
		}
		l.Systems = append(l.Systems, kind)
		l.systems[s.ID] = System(i + 1)
	}
	return nil
}

// readHolds finds the materials that the planets hold, which must be raw.
func (l *Lore) readHolds(from WrittenSystems) error {
	for i, s := range from.Systems {
		for j, p := range s.Planets {
			site := l.site(Site{System(i + 1), Planet(j + 1)})
			for k, id := range p.Holds {
				m, what := l.Material(id), ""
				switch {
				case m < 1:
					what = fmt.Sprintf("%q holds %q, which is not a material of the technologies", p.ID, id)
				case !l.Materials[m].Raw:
					what = fmt.Sprintf("%q holds %q, which is not raw in the technologies", p.ID, id)
				case slices.Contains(site.Holds, m):
					what = fmt.Sprintf("%q holds %q twice", p.ID, id)
				}
				if what != "" {
					return Mistake{Where: []any{"systems", i, "planets", j, "holds", k}, What: what, InSystems: true}
				}
				site.Holds = append(site.Holds, m)
			}
		}
	}
	return nil
}

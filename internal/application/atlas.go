package application

import (
	"fmt"
	"math"

	"github.com/yroffin/imperika/internal/domain"
)

// The systems as they are in the sky and as they look (ADR 0038): the rules know nothing of it. What the rules read is domain.WrittenSystems.

// WrittenSystems is what the file of the systems has, as it is written there: its names are those of the file, in lower case.
type WrittenSystems struct {
	Version int
	Systems []WrittenSystem
}

// WrittenSystem is a star and its planets, from the closest to the farthest.
type WrittenSystem struct {
	ID, Name, Source string
	Star             struct {
		Radius, Parsecs float64
		Color           string
	}
	// Sky is where it is in the sky of the Earth. Only the script of the far stars reads it, but for Sun.
	Sky *struct {
		Ascension, Declination, Turned float64
		Hip                            *int
		Sun                            bool
	}
	Planets []WrittenPlanet
}

// WrittenPlanet is one of them.
type WrittenPlanet struct {
	ID, Name                          string
	Period, Distance, Radius, Passage float64
	Holds                             []string
	Clouds                            struct {
		Color, Band  string
		Bands        int
		Waves, Start float64
	}
}

// Rules is what the rules read of it. File tells the file from another one.
func (from WrittenSystems) Rules(file string) domain.WrittenSystems {
	rules := domain.WrittenSystems{File: file, Systems: make([]domain.WrittenSystem, len(from.Systems))}
	for i, s := range from.Systems {
		rules.Systems[i] = domain.WrittenSystem{ID: s.ID, Planets: make([]domain.WrittenPlanet, len(s.Planets))}
		for j, p := range s.Planets {
			rules.Systems[i].Planets[j] = domain.WrittenPlanet{ID: p.ID, Holds: p.Holds}
		}
	}
	return rules
}

// Atlas is all the systems, by their ranks. The first line is the one of none, as in domain.Lore. It never changes while the server runs.
type Atlas struct{ systems []*system }

// system is a star and its planets.
type system struct {
	name, color string
	star        float64 // the radius of the star, in kilometres
	// parsecs is its distance to the Sun, and sunSeen tells whether a naked eye sees the Sun from there.
	parsecs float64
	sunSeen bool
	// orbits are its planets, by their ranks: the first line is the one of none.
	orbits []orbit
}

// orbit is a planet as it really is, but for its name and its clouds.
type orbit struct {
	name   string
	period float64 // in days
	far    float64 // from the star, in astronomical units
	radius float64 // in radii of the Earth
	// passage is when it is right between its star and the Sun, in days from julian.
	passage float64
	clouds  Clouds
}

const (
	// shortest is the days that the period of a planet lasts at least: closer to its star, it would go too fast for the ark to follow.
	shortest = 9
	// fits is how far the distance of a planet may be from the one that its period gives, as a share of its cube.
	fits = 0.02
)

// NewAtlas checks what is written. The first mistake stops it. What the rules read is checked by domain.NewLore.
func NewAtlas(from WrittenSystems) (*Atlas, error) {
	a := &Atlas{systems: []*system{nil}}
	for i, w := range from.Systems {
		wrong := func(what string, where ...any) error {
			return domain.Mistake{Where: append([]any{"systems", i}, where...), What: what, InSystems: true}
		}
		s := &system{name: w.Name, color: w.Star.Color, star: w.Star.Radius * sunRadius, parsecs: w.Star.Parsecs, orbits: []orbit{{}}}
		switch {
		case w.Name == "":
			return nil, wrong(fmt.Sprintf("%q has no name", w.ID))
		case !above(w.Star.Radius):
			return nil, wrong("the radius of the star is not above 0", "star", "radius")
		case !above(w.Star.Parsecs):
			return nil, wrong("the distance to the Sun is not above 0", "star", "parsecs")
		case !domain.IsColour(w.Star.Color):
			return nil, wrong(fmt.Sprintf("%q is not a colour like #0a1b2c", w.Star.Color), "star", "color")
		case w.Sky == nil:
			return nil, wrong(fmt.Sprintf("%q has no place in the sky", w.ID))
		}
		s.sunSeen = w.Sky.Sun
		for j, p := range w.Planets {
			if where, what := s.misfit(p); what != "" {
				return nil, wrong(what, append([]any{"planets", j}, where...)...)
			}
			s.orbits = append(s.orbits, orbit{name: p.Name, period: p.Period, far: p.Distance, radius: p.Radius, passage: dated(p.Passage), clouds: Clouds(p.Clouds)})
		}
		a.systems = append(a.systems, s)
	}
	return a, nil
}

// dated counts a date of the file from julian. Such a large number has no room for more than a millionth of a day: what the difference has
// after it would be noise.
func dated(passage float64) float64 { return math.Round((passage-julian)*1e6) / 1e6 }

// above is false for what is not a number, too.
func above(value float64) bool { return value > 0 && !math.IsInf(value, 1) }

// misfit tells what is wrong in the next planet of a system, and nothing when all is right.
func (s *system) misfit(p WrittenPlanet) (where []any, what string) {
	if p.Name == "" {
		return nil, fmt.Sprintf("%q has no name", p.ID)
	}
	for _, length := range []struct {
		field string
		value float64
	}{{"period", p.Period}, {"distance", p.Distance}, {"radius", p.Radius}, {"passage", p.Passage}} {
		if !above(length.value) {
			return []any{length.field}, fmt.Sprintf("the %s of %q is not above 0", length.field, p.ID)
		}
	}
	for _, color := range []struct{ field, value string }{{"color", p.Clouds.Color}, {"band", p.Clouds.Band}} {
		if !domain.IsColour(color.value) {
			return []any{"clouds", color.field}, fmt.Sprintf("%q is not a colour like #0a1b2c", color.value)
		}
	}
	first := orbit{period: p.Period, far: p.Distance}
	if len(s.orbits) > 1 {
		first = s.orbits[1]
	}
	// Kepler: the same star holds them all, so the cube of the distance follows the square of the period.
	ratio := math.Pow(p.Distance/first.far, 3) / math.Pow(p.Period/first.period, 2)
	switch {
	case p.Distance <= s.orbits[len(s.orbits)-1].far:
		return []any{"distance"}, fmt.Sprintf("%q is not farther from its star than the planet before it", p.ID)
	case p.Period < shortest:
		return []any{"period"}, fmt.Sprintf("the period of %q is under %d days", p.ID, shortest)
	case p.Distance*astronomicalUnit < bent*s.star:
		return []any{"distance"}, fmt.Sprintf("%q is closer to its star than %d of its radii", p.ID, bent)
	case !(math.Abs(ratio-1) <= fits):
		return []any{"distance"}, fmt.Sprintf("the distance and the period of %q do not fit those of the first planet: %.1f %% apart", p.ID, 100*math.Abs(ratio-1))
	case math.IsNaN(p.Clouds.Waves + p.Clouds.Start), math.IsInf(p.Clouds.Waves, 0), math.IsInf(p.Clouds.Start, 0):
		return []any{"clouds"}, fmt.Sprintf("the clouds of %q have something else than numbers", p.ID)
	}
	return nil, ""
}

// Clouds is how a planet looks: its colour, the one of its bands, how many they are, how much they wave, and where the pattern begins.
type Clouds struct {
	Color string  `json:"color"`
	Band  string  `json:"band"`
	Bands int     `json:"bands"`
	Waves float64 `json:"waves"`
	Start float64 `json:"start"`
}

// KnownSystem is what never changes of a system.
type KnownSystem struct {
	// System is its id, and Name the one to show.
	System string `json:"system"`
	Name   string `json:"name"`
	// Color is the one of its star.
	Color string `json:"color"`
	// LightYears is its distance to the Sun.
	LightYears float64 `json:"lightYears"`
	// SunSeen tells whether a naked eye sees the Sun from there.
	SunSeen bool `json:"sunSeen"`
	// Planets goes from the closest to the star to the farthest.
	Planets []KnownPlanet `json:"planets"`
}

// KnownPlanet is what never changes of a planet.
type KnownPlanet struct {
	// Planet is its id, which another system may have too, and Name the one to show.
	Planet string `json:"planet"`
	Name   string `json:"name"`
	// Rank counts from the star: 1 is the closest.
	Rank int `json:"rank"`
	// Size is its width compared to the one of the Earth.
	Size float64 `json:"size"`
	// Holds is what the capsules can gather there.
	Holds []string `json:"holds"`
	// Forgotten is true where people once lived. What they left is not told before it is found, see KnownLore.
	Forgotten bool   `json:"forgotten"`
	Clouds    Clouds `json:"clouds"`
}

const lightYears = 3.261564 // in a parsec

func (a *Atlas) describe(lore *domain.Lore) []KnownSystem {
	known := make([]KnownSystem, len(a.systems)-1)
	for i := range known {
		rank := domain.System(i + 1)
		s, planets := a.systems[rank], lore.Planets(rank)
		known[i] = KnownSystem{System: lore.Systems[rank].ID, Name: s.name, Color: s.color, LightYears: math.Round(s.parsecs*lightYears*10) / 10,
			SunSeen: s.sunSeen, Planets: make([]KnownPlanet, len(planets))}
		for j, p := range planets {
			o, kind := s.orbits[p], lore.Systems[rank].Planets[p]
			known[i].Planets[j] = KnownPlanet{Planet: kind.ID, Name: o.name, Rank: j + 1, Size: o.radius, Forgotten: kind.Left > 0, Clouds: o.clouds}
			for _, m := range kind.Holds {
				known[i].Planets[j].Holds = append(known[i].Planets[j].Holds, lore.Materials[m].ID)
			}
		}
	}
	return known
}

// names gives those of a system and of one of its planets, to show an event: their ids when the file no longer has them. The one of a
// planet that went away tells its system too: another one may have the same id.
func (a *Atlas) names(lore *domain.Lore, systemID, planetID string) (system, planet string) {
	system, planet = systemID, systemID+" "+planetID
	if s := lore.System(systemID); s > 0 {
		system, planet = a.systems[s].name, a.systems[s].name+" "+planetID
		if p := lore.Planet(s, planetID); p > 0 {
			planet = a.systems[s].orbits[p].name
		}
	}
	return system, planet
}

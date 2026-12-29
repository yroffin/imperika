package domain

// System is a star and its planets, by the name of the star (ADR 0027).
type System string

// The systems the ark may be in.
const (
	HD110067 System = "hd110067"
	HD136352 System = "hd136352"
)

// Systems lists them all. The first one is where a new world starts.
var Systems = []System{HD110067, HD136352}

// Site is a planet of a system.
type Site struct {
	System System `json:"system"`
	Planet Planet `json:"planet"`
}

// sites has all the planets, with what can be gathered there, by the ids of the file of the technologies, which also tells what people left
// on some. What they hold is invented, and never runs out.
var sites = []struct {
	Site
	holds []string
}{
	{Site{HD110067, PlanetB}, []string{"iron_ore", "copper_ore"}},
	{Site{HD110067, PlanetC}, []string{"coal", "ice"}},
	{Site{HD110067, PlanetD}, []string{"iron_ore", "lithium"}},
	{Site{HD110067, PlanetE}, []string{"coal", "copper_ore"}},
	{Site{HD110067, PlanetF}, []string{"iron_ore", "coal"}},
	{Site{HD110067, PlanetG}, []string{"ice", "lithium"}},
	{Site{HD136352, PlanetB}, []string{"iron_ore", "copper_ore"}},
	{Site{HD136352, PlanetC}, []string{"coal", "lithium"}},
	{Site{HD136352, PlanetD}, []string{"coal", "ice"}},
}

// rank gives its place in sites, -1 when there is no such planet.
func (s Site) rank() int {
	for i := range sites {
		if sites[i].Site == s {
			return i
		}
	}
	return -1
}

// Beside is the planet beside the ark, or the one it goes to or comes from.
func (w World) Beside() Site { return Site{w.System, w.Voyage.To} }

// Planets lists those of a system, from the closest to the star to the farthest. Never write in it.
func (s System) Planets() []Planet {
	if s == HD136352 {
		return Planets[:3]
	}
	return Planets
}

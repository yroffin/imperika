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

// site is what there is on a planet: what can be gathered, and the software left there, empty when nobody ever lived there.
type site struct {
	system   System
	planet   Planet
	holds    []Material
	software RecipeKind
}

// sites has all the planets. What they hold is invented, in the order of Materials, and never runs out. Those with a software are the
// forgotten worlds.
var sites = []site{
	{HD110067, PlanetB, []Material{IronOre, CopperOre}, ""},
	{HD110067, PlanetC, []Material{Coal, Ice}, ""},
	{HD110067, PlanetD, []Material{IronOre, Lithium}, PlasticRecipe},
	{HD110067, PlanetE, []Material{Coal, CopperOre}, ""},
	{HD110067, PlanetF, []Material{IronOre, Coal}, ""},
	{HD110067, PlanetG, []Material{Ice, Lithium}, MotorRecipe},
	{HD136352, PlanetB, []Material{IronOre, CopperOre}, ""},
	{HD136352, PlanetC, []Material{Coal, Lithium}, BatteryRecipe},
	{HD136352, PlanetD, []Material{Coal, Ice}, DrillRecipe},
}

func (s System) site(p Planet) site {
	for _, one := range sites {
		if one.system == s && one.planet == p {
			return one
		}
	}
	return site{}
}

// Holds lists what can be gathered on a planet, the first one coming first when the ark has as much of both. Never write in it.
func (s System) Holds(p Planet) []Material { return s.site(p).holds }

// Forgotten tells whether people once lived on a planet: their machines still have a software.
func (s System) Forgotten(p Planet) bool { return s.site(p).software != "" }

// Planets lists those of a system, from the closest to the star to the farthest. Never write in it.
func (s System) Planets() []Planet {
	if s == HD136352 {
		return Planets[:3]
	}
	return Planets
}

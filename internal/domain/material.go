package domain

// Material is what a cube is made of. A cube is 50 cm wide, a cell.
type Material string

// Materials.
const (
	IronOre Material = "iron_ore"
	Coal    Material = "coal"
	Steel   Material = "steel"
)

// Materials lists them all. The stock counts them in this order.
var Materials = []Material{IronOre, Coal, Steel}

// FirstStock is what the ark had kept since it left.
func FirstStock() []int { return []int{32, 32, 0} }

// RecipeKind names what a printer makes, empty for nothing.
type RecipeKind string

// SteelRecipe makes steel.
const SteelRecipe RecipeKind = "steel"

// Recipe is what a printer takes, gives, and how long it lasts.
type Recipe struct {
	Kind RecipeKind `json:"kind"`
	// Takes has a cube for each input, in their order: four at most.
	Takes []Material `json:"takes"`
	Gives Material   `json:"gives"`
	// Lasts is in ticks.
	Lasts int `json:"lasts"`
}

// RecipeKinds lists their names, in the order of Recipes.
var RecipeKinds = []RecipeKind{SteelRecipe}

// Recipes lists them all.
var Recipes = []Recipe{{SteelRecipe, []Material{IronOre, Coal}, Steel, 30}}

// recipe finds one by its name, nil when there is none.
func recipe(kind RecipeKind) *Recipe {
	for i := range Recipes {
		if Recipes[i].Kind == kind {
			return &Recipes[i]
		}
	}
	return nil
}

// wants tells which material an input takes, empty for none.
func (r *Recipe) wants(input int) Material {
	if r == nil || input >= len(r.Takes) {
		return ""
	}
	return r.Takes[input]
}

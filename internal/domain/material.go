package domain

// Material is what a cube is made of, by its rank. A cube is 50 cm wide, a cell.
type Material int

// MaterialKind is what there is to know of a material.
type MaterialKind struct {
	ID, Name string
	// Color is the one of its cubes, as "#a63a2c".
	Color string
	// Raw is true for one that is gathered and never made, and Start is how many a new world has.
	Raw   bool
	Start int
}

// Stock is how many cubes are kept, by the rank of their material.
type Stock []int

// RecipeKind is the rank of a recipe.
type RecipeKind int

// Recipe is what a printer takes, gives, and how long it lasts.
type Recipe struct {
	ID, Name, Description, Role string
	// Takes has a cube for each input, in their order: four at most.
	Takes []Material
	Gives Material
	// Minutes is how long it lasts, before what the ark learned: see World.Lasts.
	Minutes int
	// From is the technology that gives it.
	From Technology
}

// at gives the material of an input, 0 for none.
func at(takes []Material, input int) Material {
	if input >= len(takes) {
		return 0
	}
	return takes[input]
}

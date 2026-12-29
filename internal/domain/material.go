package domain

// Material is what a cube is made of. A cube is 50 cm wide, a cell.
type Material string

// Materials.
const (
	IronOre   Material = "iron_ore"
	Coal      Material = "coal"
	Steel     Material = "steel"
	CopperOre Material = "copper_ore"
	Ice       Material = "ice"
	Lithium   Material = "lithium"
	Plastic   Material = "plastic"
	Battery   Material = "battery"
	Motor     Material = "motor"
	Drill     Material = "drill"
)

// Materials lists them all. The stock counts them in this order: a new one goes at the end, see Equip.
var Materials = []Material{IronOre, Coal, Steel, CopperOre, Ice, Lithium, Plastic, Battery, Motor, Drill}

// FirstStock is what the ark had kept since it left.
func FirstStock() []int {
	stock := make([]int, len(Materials))
	stock[0], stock[1] = 32, 32
	return stock
}

// RecipeKind names a recipe, and its software, by what it gives. It is empty for none.
type RecipeKind string

// Recipes, by their names.
const (
	SteelRecipe   RecipeKind = "steel"
	PlasticRecipe RecipeKind = "plastic"
	MotorRecipe   RecipeKind = "motor"
	BatteryRecipe RecipeKind = "battery"
	DrillRecipe   RecipeKind = "drill"
)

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
var RecipeKinds = []RecipeKind{SteelRecipe, PlasticRecipe, MotorRecipe, BatteryRecipe, DrillRecipe}

// Recipes lists them all. A printer only follows one whose software is aboard, see World.Software.
var Recipes = []Recipe{
	{SteelRecipe, []Material{IronOre, Coal}, Steel, 30},
	{PlasticRecipe, []Material{Coal, Ice}, Plastic, 30},
	{MotorRecipe, []Material{Steel, CopperOre}, Motor, 45},
	{BatteryRecipe, []Material{Lithium, CopperOre}, Battery, 45},
	{DrillRecipe, []Material{Plastic, Battery, Motor}, Drill, 60},
}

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

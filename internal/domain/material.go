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

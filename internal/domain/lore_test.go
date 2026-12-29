package domain

import (
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

// written gives the file of the tests, to be changed at will. It is a copy of the first one: the game may go on without the tests.
func written() (from Written) {
	source, err := os.ReadFile("../infrastructure/technologies/sample/technologies.yaml")
	if err == nil {
		err = yaml.Unmarshal(source, &from)
	}
	if err != nil {
		panic(err)
	}
	return from
}

func readLore() *Lore {
	lore, err := NewLore(written(), "tests")
	if err != nil {
		panic(err)
	}
	return lore
}

// otherLore is the one of the same file, but for the trials of the tools: 12 are enough.
var otherLore = func() *Lore {
	from := written()
	from.Technologies[Tools-1].Study.Trials = 12
	lore, err := NewLore(from, "others")
	if err != nil {
		panic(err)
	}
	return lore
}()

// What the file of the tests has.
var (
	lore = readLore()

	IronOre   = lore.Material("iron_ore")
	Coal      = lore.Material("coal")
	Steel     = lore.Material("steel")
	CopperOre = lore.Material("copper_ore")
	Ice       = lore.Material("ice")
	Lithium   = lore.Material("lithium")
	Plastic   = lore.Material("plastic")
	Battery   = lore.Material("battery")
	Motor     = lore.Material("motor")
	Drill     = lore.Material("drill")

	SteelRecipe   = lore.Recipe("steel")
	PlasticRecipe = lore.Recipe("plastic")
	MotorRecipe   = lore.Recipe("motor")
	BatteryRecipe = lore.Recipe("battery")
	DrillRecipe   = lore.Recipe("drill")

	Tools            = lore.Technology("tools")
	Hold             = lore.Technology("hold")
	FastPrinting     = lore.Technology("fast_printing")
	ElectricCapsules = lore.Technology("electric_capsules")
	QuickRecharge    = lore.Technology("quick_recharge")
	PowerWorks       = lore.Technology("power_works")
)

// firstTrip is the ticks of a whole trip, as long as nothing made it shorter, and firstHold the cubes that it brings.
const firstTrip, firstHold = 60 + 120 + 60, 16

// software gives the technology of a recipe.
func software(r RecipeKind) Technology { return lore.Recipes[r].From }

// learned is a world that knows some technologies more.
func learned(w World, more ...Technology) World {
	w.Known = slices.Concat(w.Known, more)
	return w
}

func newWorld(seed uint64) (World, []Event) { return NewWorld(lore, seed) }

func mustBe[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

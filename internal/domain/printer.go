package domain

import "slices"

const (
	// MostCubes is how many cubes a printer keeps at each input, and at its output.
	MostCubes = 4
	// AtOutput is the number of the output, after those of the inputs.
	AtOutput = ThingWide
	// StillFor is the ticks without making anything after which it is told.
	StillFor = 60
)

// Pile is some cubes of one material.
type Pile struct {
	Of    Material `json:"of"`
	Cubes int      `json:"cubes"`
}

// PrinterAt is what a printer holds and does. It is known by its corner, and is there from when it can first be used to
// when its first cell is taken away.
type PrinterAt struct {
	At     Cell            `json:"at"`
	Recipe RecipeKind      `json:"recipe"`
	Inputs [ThingWide]Pile `json:"inputs"`
	// Output has the cubes made, the first one to go first, empty after the last.
	Output [MostCubes]Material `json:"output"`
	// Making is the recipe of the cube being made, empty for none, and Ends the tick when it is done.
	Making RecipeKind `json:"making"`
	Ends   int64      `json:"ends"`
	// Still is the tick since when it makes nothing, or since its recipe was chosen.
	Still int64 `json:"still"`
	// Began and Stopped are what was last told of it: neither, right after a recipe is chosen.
	Began   bool `json:"began"`
	Stopped bool `json:"stopped"`
}

// Printing is why a printer makes something, or not.
type Printing string

// Reasons.
const (
	Prints   Printing = "works"
	NoRecipe Printing = "none"
	Leaves   Printing = "leaving" // the target has it no more: it gets empty
	Full     Printing = "full"
	Lacks    Printing = "lacks"
)

// Printings lists them all.
var Printings = []Printing{Prints, NoRecipe, Leaves, Full, Lacks}

// made counts the cubes at the output.
func (p PrinterAt) made() int {
	if i := slices.Index(p.Output[:], ""); i >= 0 {
		return i
	}
	return MostCubes
}

// Input gives the cubes at an input. When there is none, it tells what the recipe wants there.
func (p PrinterAt) Input(input int) Pile {
	if pile := p.Inputs[input]; pile.Cubes > 0 {
		return pile
	}
	return Pile{Of: recipe(p.Recipe).wants(input)}
}

// empty tells whether nothing is left in it.
func (p PrinterAt) empty() bool {
	return p.Making == "" && p.made() == 0 && !slices.ContainsFunc(p.Inputs[:], func(pile Pile) bool { return pile.Cubes > 0 })
}

// holds counts the cubes of a material in it: one being made is still what it is made from.
func (p PrinterAt) holds(m Material) (count int) {
	for _, pile := range p.Inputs {
		if pile.Of == m {
			count += pile.Cubes
		}
	}
	for _, of := range p.Output {
		if of == m {
			count++
		}
	}
	if making := recipe(p.Making); making != nil {
		for _, of := range making.Takes {
			if of == m {
				count++
			}
		}
	}
	return count
}

// lacks gives the first material that a recipe needs and that is not there.
func (p PrinterAt) lacks() Material {
	for input, m := range recipe(p.Recipe).Takes {
		if pile := p.Inputs[input]; pile.Of != m || pile.Cubes == 0 {
			return m
		}
	}
	return ""
}

// Aboard counts the cubes of a material in the stock, in the printers, in the capsules that are back and on the robots.
func (w World) Aboard(m Material) (stock, printers, capsules, robots int) {
	if i := slices.Index(Materials, m); i < len(w.Stock) {
		stock = w.Stock[i]
	}
	for _, p := range w.Printers {
		printers += p.holds(m)
	}
	for _, c := range w.Capsules {
		if c.Of == m {
			capsules += c.Cubes // none while it is away
		}
	}
	for _, p := range w.Crew {
		if p.Load == m {
			robots++
		}
	}
	return stock, printers, capsules, robots
}

// Stays tells whether the target still has a printer. Otherwise it no longer takes a recipe.
func (w World) Stays(p PrinterAt) bool {
	return slices.Contains(w.Target.Things, w.thingOf(p))
}

func (w World) thingOf(p PrinterAt) Thing {
	t, _ := w.Deck.thingOn(p.At)
	return t
}

// Printing tells what a printer does, or why it does nothing, with the material that it lacks.
func (w World) Printing(p PrinterAt) (Printing, Material) {
	switch {
	case p.Making != "":
		return Prints, ""
	case !w.Stays(p):
		return Leaves, ""
	case p.Recipe == "":
		return NoRecipe, ""
	case p.made() == MostCubes:
		return Full, ""
	}
	if m := p.lacks(); m != "" {
		return Lacks, m
	}
	return Prints, ""
}

// Left gives the ticks before a printer at work has made a cube. It may only begin at the next one, when what it waited for came after its turn.
func (w World) Left(p PrinterAt) int {
	if p.Making == "" {
		return 1 + recipe(p.Recipe).Lasts
	}
	return int(p.Ends - w.Tick)
}

// whole tells whether all the cells of a thing are there.
func (d Deck) whole(t Thing) bool {
	for z := t.At.Z; z <= t.to().Z; z++ {
		for x := t.At.X; x <= t.to().X; x++ {
			if d.Rows[z][x] != occupied {
				return false
			}
		}
	}
	return true
}

// print makes the printers live a tick. One cube ends, then the next begins if it can.
func (t *turn) print() {
	t.open()
	if len(t.Printers) == 0 {
		return
	}
	t.Printers = slices.Clone(t.Printers)
	for i := range t.Printers {
		p := &t.Printers[i]
		if p.Making != "" && t.Tick >= p.Ends {
			p.Output[p.made()] = recipe(p.Making).Gives
			p.Making, p.Still = "", t.Tick
		}
		if p.Making != "" {
			continue
		}
		switch does, lacked := t.Printing(*p); does {
		case Prints:
			made := recipe(p.Recipe)
			for input := range made.Takes {
				p.Inputs[input].Cubes--
				if p.Inputs[input].Cubes == 0 {
					p.Inputs[input] = Pile{}
				}
			}
			p.Making, p.Ends = made.Kind, t.Tick+int64(made.Lasts)
			if !p.Began {
				p.Began, p.Stopped = true, false
				t.record(Event{Kind: PrinterBegan, Why: ByTime, At: p.At, Recipe: p.Recipe})
			}
		case Full, Lacks:
			if p.Stopped || t.Tick-p.Still < StillFor {
				continue
			}
			p.Began, p.Stopped = false, true
			why := ByLack
			if does == Full {
				why = ByFull
			}
			t.record(Event{Kind: PrinterStopped, Why: why, At: p.At, Recipe: p.Recipe, Material: lacked})
		default:
			p.Still = t.Tick
		}
	}
}

// open adds the printers that can be used from now on: whole, with floor before all their sides, and wanted.
func (t *turn) open() {
	if len(t.Deck.Things) > 0 {
		t.fronts = make([]Cell, 0, (ThingWide+1)*len(t.Deck.Things))
	}
	for _, thing := range t.Deck.Things {
		if thing.Kind != Printer {
			continue
		}
		fronts := thing.fronts()
		if !slices.ContainsFunc(t.Printers, func(p PrinterAt) bool { return p.At == thing.At }) {
			if !t.Deck.whole(thing) || !slices.Contains(t.Target.Things, thing) || slices.ContainsFunc(fronts, func(c Cell) bool { return !t.Deck.open(c) }) {
				continue
			}
			t.Printers = append(slices.Clone(t.Printers), PrinterAt{At: thing.At, Still: t.Tick})
		}
		t.fronts = append(t.fronts, fronts...)
	}
}

// before tells whether a cell is before a printer: nobody stays there.
func (t *turn) before(c Cell) bool { return slices.Contains(t.fronts, c) }

// setRecipe gives a printer another recipe whose software is aboard, or none. The cube being made is ended.
func (t *turn) setRecipe(o Order) {
	i := slices.IndexFunc(t.Printers, func(p PrinterAt) bool { return p.At == o.At })
	if i < 0 || t.Printers[i].Recipe == o.Recipe || o.Recipe != "" && !t.Knows(o.Recipe) || !t.Stays(t.Printers[i]) {
		return
	}
	t.Printers = slices.Clone(t.Printers)
	p := &t.Printers[i]
	told := Event{Kind: RecipeSet, Why: ByPlayer, By: o.By, At: p.At, Recipe: o.Recipe}
	if o.Recipe == "" {
		told.Kind, told.Recipe = RecipeDropped, p.Recipe
	}
	p.Recipe, p.Still, p.Began, p.Stopped = o.Recipe, t.Tick, false, false
	t.record(told)
}

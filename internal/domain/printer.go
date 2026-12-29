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
	At Cell `json:"at"`
	// Recipe is the one it follows, 0 for none. When Studies is true, it has none: it makes the trials of what the ark studies.
	Recipe  RecipeKind      `json:"recipe"`
	Studies bool            `json:"studies"`
	Inputs  [ThingWide]Pile `json:"inputs"`
	// Output has the cubes made, the first one to go first, 0 after the last.
	Output [MostCubes]Material `json:"output"`
	// Making is the recipe of the cube being made, or Trying the technology of the trial under way, 0 for none, and Ends the tick when it
	// is done.
	Making RecipeKind `json:"making"`
	Trying Technology `json:"trying"`
	Ends   int64      `json:"ends"`
	// Still is the tick since when it makes nothing, or since its recipe or what it studies was chosen.
	Still int64 `json:"still"`
	// Began and Stopped are what was last told of it: neither, right after a recipe or what to study is chosen.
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
	// The reasons of one that studies.
	NoGoal     Printing = "no_goal"
	NoSoftware Printing = "no_software" // all that is left waits for one, still to be found
	LastTrials Printing = "last_trials" // no more is needed than those under way in other printers
)

// Printings lists them all.
var Printings = []Printing{Prints, NoRecipe, Leaves, Full, Lacks, NoGoal, NoSoftware, LastTrials}

// made counts the cubes at the output.
func (p PrinterAt) made() int {
	if i := slices.Index(p.Output[:], 0); i >= 0 {
		return i
	}
	return MostCubes
}

// busy tells whether it makes a cube or a trial.
func (p PrinterAt) busy() bool { return p.Making != 0 || p.Trying != 0 }

// Wanted gives what a printer takes, a cube for each input: for its recipe, or for a trial.
func (w World) Wanted(p PrinterAt) []Material { return w.Lore.wanted(&p, w.studying(p)) }

func (w World) studying(p PrinterAt) Technology {
	if p.Studies {
		return w.Studied()
	}
	return 0
}

func (l *Lore) wanted(p *PrinterAt, studied Technology) []Material {
	if p.Studies {
		return l.Technologies[studied].Takes
	}
	return l.Recipes[p.Recipe].Takes
}

// wants gives what an input of a printer takes, 0 for nothing.
func (t *turn) wants(p *PrinterAt, input int) Material { return at(t.Lore.wanted(p, t.studied), input) }

// Input gives the cubes at an input. When there is none, it tells what is wanted there.
func (w World) Input(p PrinterAt, input int) Pile {
	if pile := p.Inputs[input]; pile.Cubes > 0 {
		return pile
	}
	return Pile{Of: at(w.Wanted(p), input)}
}

// empty tells whether nothing is left in it.
func (p PrinterAt) empty() bool {
	return !p.busy() && p.made() == 0 && !slices.ContainsFunc(p.Inputs[:], func(pile Pile) bool { return pile.Cubes > 0 })
}

// inside counts the cubes of a material in a printer: one being made is still what it is made from, and a trial has its cubes until it ends.
func (l *Lore) inside(p *PrinterAt, m Material) (count int) {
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
	for _, takes := range [2][]Material{l.Recipes[p.Making].Takes, l.Technologies[p.Trying].Takes} {
		for _, of := range takes {
			if of == m {
				count++
			}
		}
	}
	return count
}

// lacks gives the first material that a printer wants and that is not there.
func (p *PrinterAt) lacks(wanted []Material) Material {
	for input, m := range wanted {
		if pile := &p.Inputs[input]; pile.Of != m || pile.Cubes == 0 {
			return m
		}
	}
	return 0
}

// Aboard counts the cubes of a material in the stock, in the printers, in the capsules that are back and on the robots.
func (w World) Aboard(m Material) (stock, printers, capsules, robots int) {
	for i := range w.Printers {
		printers += w.Lore.inside(&w.Printers[i], m)
	}
	for _, c := range w.Capsules {
		if c.Of == m {
			capsules += c.Cubes // none while it is away
		}
	}
	for i := range w.Crew {
		if w.Crew[i].Load == m {
			robots++
		}
	}
	return w.Stock[m], printers, capsules, robots
}

// Stays tells whether the target still has a printer. Otherwise it no longer takes a recipe.
func (w *World) Stays(p PrinterAt) bool {
	return slices.Contains(w.Target.Things, w.thingOf(p))
}

func (w *World) thingOf(p PrinterAt) Thing {
	t, _ := w.Deck.thingOn(p.At)
	return t
}

// Printing tells what a printer does, or why it does nothing, with the material that it lacks.
func (w World) Printing(p PrinterAt) (Printing, Material) { return w.printing(&p, w.studying(p)) }

func (w *World) printing(p *PrinterAt, studied Technology) (Printing, Material) {
	switch {
	case p.busy():
		return Prints, 0
	case !w.Stays(*p):
		return Leaves, 0
	case p.Studies && w.Goal == 0:
		return NoGoal, 0
	case p.Studies && studied == 0:
		return NoSoftware, 0
	case p.Studies && w.Made(studied)+w.trying(studied) >= w.Lore.Technologies[studied].Trials:
		return LastTrials, 0
	case p.Studies: // its output may still have what it made before
	case p.Recipe == 0:
		return NoRecipe, 0
	case p.made() == MostCubes:
		return Full, 0
	}
	if m := p.lacks(w.Lore.wanted(p, studied)); m != 0 {
		return Lacks, m
	}
	return Prints, 0
}

// Left gives the ticks before a printer at work has made a cube or a trial. It may only begin at the next one, when what it waited for came
// after its turn.
func (w World) Left(p PrinterAt) int {
	switch {
	case p.busy():
		return int(p.Ends - w.Tick)
	case p.Studies:
		return 1 + TrialLasts
	}
	return 1 + w.Lasts(p.Recipe)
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

// print makes the printers live a tick. What ends does so in all of them, then what comes next begins where it can.
func (t *turn) print() {
	t.open()
	for t.enough(t.studied) { // the file may ask for fewer trials than before
	}
	if len(t.Printers) == 0 {
		return
	}
	t.Printers = slices.Clone(t.Printers)
	for i := range t.Printers {
		p := &t.Printers[i]
		if !p.busy() || t.Tick < p.Ends {
			continue
		}
		made, tried := p.Making, p.Trying
		if made != 0 {
			p.Output[p.made()] = t.Lore.Recipes[made].Gives
		}
		p.Making, p.Trying, p.Still = 0, 0, t.Tick
		if tried != 0 {
			t.tried(tried)
		}
	}
	for i := range t.Printers {
		p := &t.Printers[i]
		if p.busy() {
			continue
		}
		does, lacked := t.printing(p, t.studied)
		told := Event{Why: ByTime, At: p.At, Recipe: t.Lore.Recipes[p.Recipe].ID, Material: t.Lore.Materials[lacked].ID}
		if p.Studies {
			told.Technology = t.Lore.Technologies[t.studied].ID
		}
		switch does {
		case Prints:
			t.begin(p)
			if !p.Began {
				p.Began, p.Stopped = true, false
				told.Kind = PrinterBegan
				t.record(told)
			}
		case Full, Lacks, NoSoftware:
			if p.Stopped || t.Tick-p.Still < StillFor {
				continue
			}
			p.Began, p.Stopped = false, true
			told.Kind, told.Why = PrinterStopped, ByLack
			switch does {
			case Full:
				told.Why = ByFull
			case NoSoftware:
				told.Why, told.Technology = BySoftware, t.Lore.Technologies[t.Goal].ID
			}
			t.record(told)
		default:
			p.Still = t.Tick
		}
	}
}

// begin takes a cube at each input wanted, for another cube or for a trial.
func (t *turn) begin(p *PrinterAt) {
	for input := range t.Lore.wanted(p, t.studied) {
		p.Inputs[input].Cubes--
		if p.Inputs[input].Cubes == 0 {
			p.Inputs[input] = Pile{}
		}
	}
	if p.Studies {
		p.Trying, p.Ends = t.studied, t.Tick+TrialLasts
	} else {
		p.Making, p.Ends = p.Recipe, t.Tick+int64(t.Lasts(p.Recipe))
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

// setRecipe gives a printer another recipe that the ark knows, or none, also in place of the study. What is being made is ended.
func (t *turn) setRecipe(o Order) {
	i := slices.IndexFunc(t.Printers, func(p PrinterAt) bool { return p.At == o.At })
	if i < 0 || !t.Printers[i].Studies && t.Printers[i].Recipe == o.Recipe || o.Recipe != 0 && !t.Follows(o.Recipe) || !t.Stays(t.Printers[i]) {
		return
	}
	t.Printers = slices.Clone(t.Printers)
	p := &t.Printers[i]
	told := Event{Kind: RecipeSet, Why: ByPlayer, By: o.By, At: p.At, Recipe: t.Lore.Recipes[o.Recipe].ID}
	switch {
	case o.Recipe != 0:
	case p.Studies:
		told.Kind = StudyDropped
	default:
		told.Kind, told.Recipe = RecipeDropped, t.Lore.Recipes[p.Recipe].ID
	}
	p.Recipe, p.Studies, p.Still, p.Began, p.Stopped = o.Recipe, false, t.Tick, false, false
	t.record(told)
}

// setStudy has a printer make the trials of what the ark studies, now and later.
func (t *turn) setStudy(o Order) {
	i := slices.IndexFunc(t.Printers, func(p PrinterAt) bool { return p.At == o.At })
	if i < 0 || t.Printers[i].Studies || !t.Stays(t.Printers[i]) {
		return
	}
	t.Printers = slices.Clone(t.Printers)
	p := &t.Printers[i]
	p.Recipe, p.Studies, p.Still, p.Began, p.Stopped = 0, true, t.Tick, false, false
	t.record(Event{Kind: StudySet, Why: ByPlayer, By: o.By, At: p.At})
}

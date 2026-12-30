package domain

import (
	"fmt"
	"slices"
	"strings"
)

// All that the ark can make and learn is written in a file, given when the server starts (ADR 0036). The rules only know it by ranks: the
// first of a kind is 1, in the order of the file, and 0 is none.

// Written is what the file says, as it is written there: ids, minutes, and names in French. The names of its fields are those of the file.
type Written struct {
	Version   int
	Materials []struct {
		ID, Name, Color string
		Raw             bool
		Start           int
	}
	Recipes []struct {
		ID, Name, Description, Role string
		Takes                       []string
		Gives                       string
		Minutes                     int
	}
	Technologies []struct {
		ID, Name, Description string
		From                  Origin
		World                 *WrittenSite
		Words, Recipe         string
		Study                 *struct {
			Takes  []string
			Trials int
		}
		Changes map[string]int
	}
	Graph []struct {
		To    string
		Needs []string
	}
}

// WrittenSite is a planet as the file names it.
type WrittenSite struct{ System, Planet string }

// Mistake is what is wrong in a file, and where: the names and the places in lists, from 0, that lead to it.
type Mistake struct {
	Where []any
	What  string
	// InSystems is true when it is in the file of the systems, and not in the one of the technologies.
	InSystems bool
}

func (m Mistake) Error() string { return m.What }

func wrong(what string, where ...any) error { return Mistake{Where: where, What: what} }

// Origin is how the ark comes to know a technology.
type Origin string

// Origins.
const (
	FromStart Origin = "start"
	FromFound Origin = "found" // the software of a forgotten world (ADR 0035)
	FromStudy Origin = "study"
)

// Origins lists them all.
var Origins = []Origin{FromStart, FromFound, FromStudy}

// Technology is the rank of one.
type Technology int

// TechnologyKind is what there is to know of one.
type TechnologyKind struct {
	ID, Name, Description string
	From                  Origin
	// Site is the forgotten world of one found, and Words what was left there with it.
	Site  Site
	Words string
	// Recipe is the one that it gives, 0 for none.
	Recipe RecipeKind
	// Takes is what a trial takes, and Trials how many are needed, for one studied.
	Takes  []Material
	Trials int
	// Changes gives what some numbers become, 0 for those that it leaves.
	Changes [numbers]int
	// Needs are those that it builds on, and Way all those below it and itself, in the order of the file.
	Needs, Way []Technology
	// Column is its place from the foot of the graph, from 0: after all its needs.
	Column int
}

// Number is one that the rules read and that a technology may change.
type Number int

// The numbers. A new one has its rule, its line in ChangedNumbers, and its words in web/src/i18n.ts.
const (
	WallMakeMinutes Number = iota
	WallAwayMinutes
	CapsuleCubes
	CapsuleWayMinutes
	RecipeSpeedPercent
	JumpRestHours
	numbers
)

// ChangedNumber is the name of a number in the file, what it is without any technology, and the most it may be, 0 without limit.
type ChangedNumber struct {
	Name        NumberName
	Usual, Most int
}

// NumberName is how the file and the pages call a number.
type NumberName string

// ChangedNumbers has them all.
var ChangedNumbers = [numbers]ChangedNumber{
	{"wall_make_minutes", 30, 0},
	{"wall_away_minutes", 15, 0},
	{"capsule_cubes", 16, 0},
	{"capsule_way_minutes", LongestWay, LongestWay},
	{"recipe_speed_percent", 100, 0},
	{"jump_rest_hours", 12, 0},
}

// Lore is all that the ark can make and learn, and where it can go. It never changes while the server runs. The first line of each list is the
// one of none.
type Lore struct {
	// File tells the file of the technologies from another one, and SystemsFile the one of the systems.
	File         string
	SystemsFile  string
	Materials    []MaterialKind
	Recipes      []Recipe
	Technologies []TechnologyKind
	Systems      []SystemKind

	materials    map[string]Material
	recipes      map[string]RecipeKind
	technologies map[string]Technology
	systems      map[string]System
	// changing has the technologies that change each number, the last one first.
	changing [numbers][]Technology
}

// Material finds one by its id: 0 without id, and -1 for one that is not in the file.
func (l *Lore) Material(id string) Material { return ranked(l.materials, id) }

// Recipe finds one by its id, as Material.
func (l *Lore) Recipe(id string) RecipeKind { return ranked(l.recipes, id) }

// Technology finds one by its id, as Material.
func (l *Lore) Technology(id string) Technology { return ranked(l.technologies, id) }

func ranked[Rank ~int](ranks map[string]Rank, id string) Rank {
	if rank, known := ranks[id]; known {
		return rank
	}
	if id == "" {
		return 0
	}
	return -1
}

// FirstStock is what the ark had kept since it left.
func (l *Lore) FirstStock() Stock {
	stock := make(Stock, len(l.Materials))
	for m, kind := range l.Materials {
		stock[m] = kind.Start
	}
	return stock
}

// NewLore reads what is written in the file of the technologies, told from another one by file, and in the one of the systems. The first
// mistake stops it.
func NewLore(from Written, file string, systems WrittenSystems) (*Lore, error) {
	l := &Lore{File: file, Materials: make([]MaterialKind, 1), Recipes: make([]Recipe, 1), Technologies: make([]TechnologyKind, 1),
		materials: map[string]Material{}, recipes: map[string]RecipeKind{}, technologies: map[string]Technology{}, systems: map[string]System{}}
	if err := l.readSystems(systems); err != nil {
		return nil, err
	}
	readHolds := func(Written) error { return l.readHolds(systems) }
	for _, read := range []func(Written) error{l.readMaterials, readHolds, l.readRecipes, l.readTechnologies, l.readGraph, l.checkStudies} {
		if err := read(from); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// name gives a rank to an id, the next one.
func name[Rank ~int](ranks map[string]Rank, id, called string, where ...any) error {
	switch _, twice := ranks[id]; {
	case id == "":
		return wrong("the id is missing", where...)
	case twice:
		return wrong(fmt.Sprintf("the id %q is there twice", id), append(where, "id")...)
	case called == "":
		return wrong(fmt.Sprintf("%q has no name", id), where...)
	}
	ranks[id] = Rank(len(ranks) + 1)
	return nil
}

func (l *Lore) readMaterials(from Written) error {
	for i, m := range from.Materials {
		if err := name(l.materials, m.ID, m.Name, "materials", i); err != nil {
			return err
		}
		if !IsColour(m.Color) {
			return wrong(fmt.Sprintf("%q is not a colour: write it as \"#a63a2c\"", m.Color), "materials", i, "color")
		}
		if m.Start < 0 {
			return wrong("start is under 0", "materials", i, "start")
		}
		l.Materials = append(l.Materials, MaterialKind{m.ID, m.Name, strings.ToLower(m.Color), m.Raw, m.Start})
	}
	return nil
}

// IsColour tells whether it is written as #0a1b2c, the only way that the files know.
func IsColour(written string) bool {
	return len(written) == 7 && written[0] == '#' && strings.Trim(written[1:], "0123456789abcdefABCDEF") == ""
}

// taken reads what a recipe or a trial takes: a cube at each input of a printer.
func (l *Lore) taken(ids []string, where ...any) (takes []Material, err error) {
	if len(ids) < 1 || len(ids) > ThingWide {
		return nil, wrong(fmt.Sprintf("it takes %d materials: from 1 to %d", len(ids), ThingWide), where...)
	}
	for i, id := range ids {
		m := l.Material(id)
		if m < 1 {
			return nil, wrong(fmt.Sprintf("there is no material %q", id), append(where, i)...)
		}
		takes = append(takes, m)
	}
	return takes, nil
}

func (l *Lore) readRecipes(from Written) (err error) {
	for i, r := range from.Recipes {
		if err := name(l.recipes, r.ID, r.Name, "recipes", i); err != nil {
			return err
		}
		read := Recipe{ID: r.ID, Name: r.Name, Description: r.Description, Role: r.Role, Gives: l.Material(r.Gives), Minutes: r.Minutes}
		if read.Takes, err = l.taken(r.Takes, "recipes", i, "takes"); err != nil {
			return err
		}
		if read.Gives < 1 {
			return wrong(fmt.Sprintf("there is no material %q", r.Gives), "recipes", i, "gives")
		}
		if r.Minutes < 1 {
			return wrong("minutes is under 1", "recipes", i, "minutes")
		}
		l.Recipes = append(l.Recipes, read)
	}
	return nil
}

func (l *Lore) readTechnologies(from Written) (err error) {
	for i, t := range from.Technologies {
		if err := name(l.technologies, t.ID, t.Name, "technologies", i); err != nil {
			return err
		}
		here := Technology(i + 1)
		read := TechnologyKind{ID: t.ID, Name: t.Name, Description: t.Description, From: t.From, Words: t.Words, Recipe: l.Recipe(t.Recipe)}
		switch {
		case !slices.Contains(Origins, t.From):
			return wrong(fmt.Sprintf("from is %q: start, found or study", t.From), "technologies", i, "from")
		case (t.World != nil) != (t.From == FromFound):
			return wrong("one found has its world, and no other has one", "technologies", i, "world")
		case (t.Study != nil) != (t.From == FromStudy):
			return wrong("one to study tells its trials, and no other does", "technologies", i, "study")
		case t.Words != "" && t.From != FromFound:
			return wrong("only one found has words", "technologies", i, "words")
		case read.Recipe < 0:
			return wrong(fmt.Sprintf("there is no recipe %q", t.Recipe), "technologies", i, "recipe")
		case read.Recipe > 0 && l.Recipes[read.Recipe].From > 0:
			return wrong(fmt.Sprintf("the recipe %q is given twice", t.Recipe), "technologies", i, "recipe")
		}
		if t.World != nil {
			system := l.System(t.World.System)
			read.Site = Site{system, l.Planet(system, t.World.Planet)}
			if read.Site.System < 1 || read.Site.Planet < 1 {
				return wrong(fmt.Sprintf("there is no planet %q in %q", t.World.Planet, t.World.System), "technologies", i, "world")
			}
			site := l.site(read.Site)
			if site.Left > 0 {
				return wrong("this world already has a software", "technologies", i, "world")
			}
			site.Left = here
		}
		if t.Study != nil {
			if read.Takes, err = l.taken(t.Study.Takes, "technologies", i, "study", "takes"); err != nil {
				return err
			}
			if read.Trials = t.Study.Trials; read.Trials < 1 {
				return wrong("trials is under 1", "technologies", i, "study", "trials")
			}
		}
		for n, number := range ChangedNumbers {
			to, changes := t.Changes[string(number.Name)]
			if !changes {
				continue
			}
			if to < 1 || number.Most > 0 && to > number.Most {
				return wrong(fmt.Sprintf("%s cannot be %d", number.Name, to), "technologies", i, "changes", string(number.Name))
			}
			read.Changes[n] = to
			l.changing[n] = slices.Insert(l.changing[n], 0, here)
		}
		if read.Recipe > 0 {
			l.Recipes[read.Recipe].From = here
		}
		l.Technologies = append(l.Technologies, read)
	}
	for i, r := range l.Recipes[1:] {
		if r.From == 0 {
			return wrong(fmt.Sprintf("no technology gives the recipe %q", r.ID), "recipes", i)
		}
	}
	return nil
}

func (l *Lore) readGraph(from Written) error {
	line := make([]int, len(l.Technologies))
	for i, link := range from.Graph {
		to := l.Technology(link.To)
		if to < 1 {
			return wrong(fmt.Sprintf("there is no technology %q", link.To), "graph", i, "to")
		}
		if line[to] > 0 {
			return wrong(fmt.Sprintf("the needs of %q are there twice", link.To), "graph", i, "to")
		}
		line[to] = i + 1
		for j, id := range link.Needs {
			need := l.Technology(id)
			if need < 1 {
				return wrong(fmt.Sprintf("there is no technology %q", id), "graph", i, "needs", j)
			}
			if slices.Contains(l.Technologies[to].Needs, need) {
				return wrong(fmt.Sprintf("%q is there twice", id), "graph", i, "needs", j)
			}
			l.Technologies[to].Needs = append(l.Technologies[to].Needs, need)
		}
	}
	// Those whose needs are all placed come next, until none is left. What is left then goes round.
	placed := make([]bool, len(l.Technologies))
	for left := len(l.Technologies) - 1; left > 0; {
		before := left
		for t := range l.Technologies {
			here := &l.Technologies[t]
			if t == 0 || placed[t] || slices.ContainsFunc(here.Needs, func(need Technology) bool { return !placed[need] }) {
				continue
			}
			here.Way = []Technology{Technology(t)}
			for _, need := range here.Needs {
				here.Way = append(here.Way, l.Technologies[need].Way...)
				here.Column = max(here.Column, l.Technologies[need].Column+1)
			}
			slices.Sort(here.Way)
			here.Way = slices.Compact(here.Way)
			placed[t] = true
			left--
		}
		if left == before {
			loop := l.loop(placed)
			return wrong("a loop: "+strings.Join(loop, " builds on "), "graph", line[l.Technology(loop[0])]-1)
		}
	}
	return nil
}

// loop gives the technologies of a loop, the first one again at the end: from one that is not placed, a need that is not placed either
// always leads to another.
func (l *Lore) loop(placed []bool) (ids []string) {
	at := Technology(slices.Index(placed[1:], false) + 1)
	for {
		id := l.Technologies[at].ID
		if first := slices.Index(ids, id); first >= 0 {
			return append(ids[first:], id)
		}
		ids = append(ids, id)
		needs := l.Technologies[at].Needs
		at = needs[slices.IndexFunc(needs, func(need Technology) bool { return !placed[need] })]
	}
}

// checkStudies looks for what no trial could ever take: a cube that is neither gathered nor made once all below is known.
func (l *Lore) checkStudies(Written) error {
	for t, kind := range l.Technologies {
		there := make([]bool, len(l.Materials))
		for _, s := range l.Systems {
			for _, p := range s.Planets {
				for _, m := range p.Holds {
					there[m] = true
				}
			}
		}
		for more := true; more; {
			more = false
			for _, r := range l.Recipes[1:] {
				known := l.Technologies[r.From].From == FromStart || int(r.From) != t && slices.Contains(kind.Way, r.From)
				if known && !there[r.Gives] && !slices.ContainsFunc(r.Takes, func(m Material) bool { return !there[m] }) {
					there[r.Gives], more = true, true
				}
			}
		}
		for i, m := range kind.Takes {
			if !there[m] {
				return wrong(fmt.Sprintf("%q cannot be gathered nor made once all that %q builds on is known", l.Materials[m].ID, kind.ID), "technologies", t-1, "study", "takes", i)
			}
		}
	}
	return nil
}

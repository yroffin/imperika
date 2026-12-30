package domain

import "slices"

// The ark learns what it can with the cubes that its printers make (ADR 0036). Players only choose where to: what is studied on the way
// is found again at each tick from what is known.

// TrialLasts is the ticks of a trial, whatever is known.
const TrialLasts = TicksPerHour / 2

// Trial is how many trials were made for a technology that is not known yet.
type Trial struct {
	Of   Technology `json:"of"`
	Made int        `json:"made"`
}

// Knows tells whether the ark has a technology. As others that a tick calls often, it takes no copy of the world.
func (w *World) Knows(t Technology) bool { return slices.Contains(w.Known, t) }

// Follows tells whether a printer may follow a recipe: the ark knows what gives it.
func (w World) Follows(r RecipeKind) bool {
	return r > 0 && int(r) < len(w.Lore.Recipes) && w.Knows(w.Lore.Recipes[r].From)
}

// Number gives one of those that technologies change, as it is now: the last known one in the order of the file wins.
func (w *World) Number(n Number) int {
	for _, t := range w.Lore.changing[n] {
		if w.Knows(t) {
			return w.Lore.Technologies[t].Changes[n]
		}
	}
	return ChangedNumbers[n].Usual
}

// Effect gives a number without and with a technology. For one that is not known, without is now, and with needs all that is below it.
// For one that is known, what builds on it counts in neither.
func (w World) Effect(t Technology, n Number) (without, with int) {
	then := w
	if !w.Knows(t) {
		then.Known = slices.Concat(w.Known, w.Lore.Technologies[t].Way)
		return w.Number(n), then.Number(n)
	}
	then.Known = slices.DeleteFunc(slices.Clone(w.Known), func(other Technology) bool { return other != t && slices.Contains(w.Lore.Technologies[other].Way, t) })
	with = then.Number(n)
	then.Known = slices.DeleteFunc(then.Known, func(other Technology) bool { return other == t })
	return then.Number(n), with
}

// Lasts gives the ticks to follow a recipe from now on.
func (w World) Lasts(r RecipeKind) int {
	speed := w.Number(RecipeSpeedPercent)
	return (w.Lore.Recipes[r].Minutes*100 + speed - 1) / speed
}

// Made counts the trials made for a technology. One that is known has none any more.
func (w *World) Made(t Technology) int {
	for _, trial := range w.Trials {
		if trial.Of == t {
			return trial.Made
		}
	}
	return 0
}

// within tells whether a technology may be studied now, or already was: all that is below it is known.
func (w *World) within(t Technology) bool {
	return !slices.ContainsFunc(w.Lore.Technologies[t].Way, func(below Technology) bool { return below != t && !w.Knows(below) })
}

// Studied gives the technology that trials are for: on the way to the goal, the first of the file that may be. It is 0 without a goal, and
// when all that is left waits for a software.
func (w World) Studied() Technology {
	for _, t := range w.Lore.Technologies[w.Goal].Way {
		if w.Lore.Technologies[t].From == FromStudy && !w.Knows(t) && w.within(t) {
			return t
		}
	}
	return 0
}

// Misses tells whether a software still to be found is on the way to the goal.
func (w World) Misses() bool {
	return slices.ContainsFunc(w.Lore.Technologies[w.Goal].Way, func(t Technology) bool {
		return w.Lore.Technologies[t].From == FromFound && !w.Knows(t)
	})
}

// Standing is where the ark is with a technology.
type Standing string

// Standings.
const (
	IsKnown     Standing = "known"
	IsStudied   Standing = "studied"
	WithinReach Standing = "reach" // to study, and it may be now
	NotYet      Standing = "later"
)

// Standings lists them all.
var Standings = []Standing{IsKnown, IsStudied, WithinReach, NotYet}

// Standing tells it for one technology.
func (w World) Standing(t Technology) Standing {
	switch {
	case w.Knows(t):
		return IsKnown
	case w.Studied() == t:
		return IsStudied
	case w.Lore.Technologies[t].From == FromStudy && w.within(t):
		return WithinReach
	}
	return NotYet
}

// trying counts the trials under way for a technology.
func (w *World) trying(t Technology) (count int) {
	for i := range w.Printers {
		if w.Printers[i].Trying == t {
			count++
		}
	}
	return count
}

// Studying counts the printers that study, but for those that the works are to take away.
func (w *World) Studying() (count int) {
	for _, p := range w.Printers {
		if p.Studies && w.Stays(p) {
			count++
		}
	}
	return count
}

// Aims tells whether a technology may be chosen for the goal: any one to study, not known yet, even far in the graph.
func (w *World) Aims(t Technology) bool {
	return t > 0 && int(t) < len(w.Lore.Technologies) && t != w.Goal && w.Lore.Technologies[t].From == FromStudy && !w.Knows(t)
}

// aim obeys a player who chooses a goal, or takes it back.
func (t *turn) aim(o Order) {
	goal, told := o.Technology, Event{Kind: GoalChosen, Why: ByPlayer, By: o.By}
	if o.Kind == DropGoal {
		if goal, told.Kind = 0, GoalDropped; t.Goal == 0 {
			return
		}
		told.Technology = t.Lore.Technologies[t.Goal].ID
	} else {
		if !t.Aims(goal) {
			return
		}
		told.Technology = t.Lore.Technologies[goal].ID
	}
	t.Goal = goal
	t.record(told)
	t.restudy()
}

// restudy looks again for what to study, once the goal or what is known has changed. The printers that study then start afresh.
func (t *turn) restudy() {
	was := t.studied
	if t.studied = t.Studied(); t.studied == was {
		return
	}
	t.Printers = slices.Clone(t.Printers)
	for i := range t.Printers {
		if p := &t.Printers[i]; p.Studies {
			p.Still, p.Began, p.Stopped = t.Tick, false, false
		}
	}
}

// know adds a technology to those of the ark, for good.
func (t *turn) know(of Technology) {
	t.Known = append(slices.Clone(t.Known), of)
	t.Trials = slices.DeleteFunc(slices.Clone(t.Trials), func(trial Trial) bool { return trial.Of == of })
	if t.Goal == of {
		t.Goal = 0
	}
	t.restudy()
}

// tried counts a trial that ends, for the technology it was begun for.
func (t *turn) tried(of Technology) {
	if t.Knows(of) || t.Lore.Technologies[of].From != FromStudy {
		return // the file has changed since it began
	}
	t.Trials = slices.Clone(t.Trials)
	i := slices.IndexFunc(t.Trials, func(trial Trial) bool { return trial.Of == of })
	if i < 0 {
		i, t.Trials = len(t.Trials), append(t.Trials, Trial{Of: of})
	}
	t.Trials[i].Made++
	t.enough(of)
}

// enough makes a technology known once it has all its trials.
func (t *turn) enough(of Technology) bool {
	if of == 0 || t.Made(of) < t.Lore.Technologies[of].Trials {
		return false
	}
	t.know(of)
	t.record(Event{Kind: TechnologyStudied, Why: ByStudy, Technology: t.Lore.Technologies[of].ID})
	return true
}

// Equip gives what the ark never forgot to a world that knows nothing.
func Equip(w World) World {
	for m, kind := range w.Lore.Materials {
		if kind.Raw && kind.Start > 0 {
			w.Had = append(slices.Clone(w.Had), Material(m))
		}
	}
	w.File, w.SystemsFile = w.Lore.File, w.Lore.SystemsFile
	return withStart(w)
}

// withStart adds the technologies known from the start that a world does not know.
func withStart(w World) World {
	for t, kind := range w.Lore.Technologies {
		if kind.From == FromStart && !w.Knows(Technology(t)) {
			w.Known = append(slices.Clone(w.Known), Technology(t))
		}
	}
	return w
}

// Reopen has a saved world live by the files that the server started with, and tells which are not those of before.
func Reopen(w World) (World, []Event) {
	t := turn{World: w}
	if t.File != t.Lore.File {
		t.relearn()
	}
	if t.SystemsFile != t.Lore.SystemsFile {
		if t.SystemsFile != "" { // as below
			t.record(Event{Kind: SystemsChanged, Why: ByFile, File: t.Lore.SystemsFile})
		}
		t.SystemsFile = t.Lore.SystemsFile
	}
	return t.World, t.events
}

// relearn has a world live by another file of the technologies.
func (t *turn) relearn() {
	t.World = withStart(t.World)
	if t.File != "" { // it is empty for a world saved before there was a file
		t.record(Event{Kind: TechnologiesChanged, Why: ByFile, File: t.Lore.File})
	}
	t.File = t.Lore.File
	t.Trials = slices.DeleteFunc(slices.Clone(t.Trials), func(trial Trial) bool { return t.Knows(trial.Of) })
	if t.Knows(t.Goal) || t.Lore.Technologies[t.Goal].From != FromStudy {
		t.Goal = 0
	}
	t.Printers = slices.Clone(t.Printers)
	for i := range t.Printers {
		if p := &t.Printers[i]; p.Recipe > 0 && !t.Follows(p.Recipe) {
			p.Recipe, p.Still, p.Began, p.Stopped = 0, t.Tick, false, false // what gives it is no longer known
		}
	}
}

package application

import (
	"reflect"
	"slices"

	"github.com/yroffin/imperika/internal/domain"
)

// What the pages receive. web/src/api/contract.ts is generated from these types (make contract).

// Seen is the world as a page may know it, ready to show: the pages compute no rule.
type Seen struct {
	Tick  int64           `json:"tick"`
	Time  domain.ShipTime `json:"time"`
	Vigil SeenVigil       `json:"vigil"`
	// Watched is true while a player looks.
	Watched bool `json:"watched"`
	// System is the one the ark is in, and Voyage where it is there. Both are null during a jump: it is in none.
	System *domain.System `json:"system"`
	Voyage *SeenVoyage    `json:"voyage"`
	Course SeenCourse     `json:"course"`
	Jump   SeenJump       `json:"jump"`
	// Works is null when the deck is its target.
	Works *SeenWorks `json:"works"`
}

// SeenWorks is how far the works are.
type SeenWorks struct {
	// Left is the number of cells still to change, and Hands how many people are at it, or on their way.
	Left  int `json:"left"`
	Hands int `json:"hands"`
}

// SeenCourse is where the ark goes next, and what a player may do about it. It never tells who chose.
type SeenCourse struct {
	// Stop goes back with an order: the one it is for.
	Stop int64 `json:"stop"`
	// Next is the planet chosen, null when none is.
	Next *domain.Planet `json:"next"`
	// Open lists the planets that may be chosen.
	Open []domain.Planet `json:"open"`
	// Held is true from the order of a jump to its arrival: nothing below may change.
	Held bool `json:"held"`
	// Departs is the number of ticks before the ark leaves this stop, null when a jump holds it.
	Departs *int `json:"departs"`
	// Recall is the ticks that the capsules away need to be all back: leaving, or a jump, waits as long. It is 0 when none is away.
	Recall int `json:"recall"`
	// Leaving tells whether it may leave at once, and Wait the ticks to wait when it is too soon, or while the capsules come back.
	Leaving domain.Leaving `json:"leaving"`
	Wait    int            `json:"wait"`
	// Speed is the present one, and Speeds what may be done about each.
	Speed  domain.Speed `json:"speed"`
	Speeds []SeenSpeed  `json:"speeds"`
}

// SeenJump tells whether a player may ask for a jump, or why not, or where the one asked for is. It never tells who asked.
type SeenJump struct {
	Can domain.Jumping `json:"can"`
	// Wait is the ticks to wait, or those left of the preparation or of the jump.
	Wait int `json:"wait"`
	// To is the system of the jump asked for, null when none is.
	To *domain.System `json:"to"`
	// Open lists the systems one may jump to.
	Open []domain.System `json:"open"`
}

// SeenSpeed tells whether a speed may be chosen, or why not, with the ticks to wait.
type SeenSpeed struct {
	Speed    domain.Speed    `json:"speed"`
	Throttle domain.Throttle `json:"throttle"`
	Wait     int             `json:"wait"`
}

// KnownSpeed is what never changes of a speed.
type KnownSpeed struct {
	Speed domain.Speed `json:"speed"`
	// Lasts is the ticks of a whole voyage.
	Lasts int `json:"lasts"`
}

// KnownSystem is what never changes of a system.
type KnownSystem struct {
	System domain.System `json:"system"`
	// LightYears is its distance to the Sun.
	LightYears float64 `json:"lightYears"`
	// SunSeen tells whether a naked eye sees the Sun from there.
	SunSeen bool `json:"sunSeen"`
	// Planets goes from the closest to the star to the farthest.
	Planets []KnownPlanet `json:"planets"`
}

// KnownPlanet is what never changes of a planet.
type KnownPlanet struct {
	Planet domain.Planet `json:"planet"`
	// Rank counts from the star: 1 is the closest.
	Rank int `json:"rank"`
	// Size is its width compared to the one of the Earth.
	Size float64 `json:"size"`
	// Holds is what the capsules can gather there.
	Holds []string `json:"holds"`
	// Forgotten is true where people once lived. What they left is not told before it is found, see KnownLore.
	Forgotten bool `json:"forgotten"`
}

// SeenVoyage tells where the ark is.
type SeenVoyage struct {
	// Planet is the one it goes to, or the one it is beside.
	Planet domain.Planet `json:"planet"`
	// Left is the number of ticks before it arrives, null beside a planet.
	Left *int `json:"left"`
}

// SeenVigil is the Vigil, with what a page needs to tell it.
type SeenVigil struct {
	Guards bool `json:"guards"`
	Lifted bool `json:"lifted"`
	// Left is the number of ticks before it comes or goes, null when it stays as it is.
	Left *int `json:"left"`
	// Strength goes from 1 to 0 as it leaves.
	Strength float64 `json:"strength"`
}

// Welcome is the first message of the live stream.
type Welcome struct {
	Seen Seen `json:"seen"`
	// Deck is as it is, and Target what those aboard are to make of it.
	Deck   domain.Deck `json:"deck"`
	Target domain.Deck `json:"target"`
	// Marks are those ordered with the target, the last one on top, and Painted those that show on the deck.
	Marks   []domain.Mark `json:"marks"`
	Painted []domain.Mark `json:"painted"`
	// Systems are all of them, not only the one the ark is in.
	Systems []KnownSystem `json:"systems"`
	// Speeds goes from the slowest to the fastest.
	Speeds []KnownSpeed `json:"speeds"`
	// Sky is null during a jump.
	Sky *SeenSky `json:"sky"`
	// Crew is everyone aboard.
	Crew []SeenPerson `json:"crew"`
	// Printers are those that can be used.
	Printers []SeenPrinter `json:"printers"`
	// Capsules are those that can be used, away or not.
	Capsules []SeenCapsule `json:"capsules"`
	// Stock has the materials that count for the ark, the raw ones first, those there are none of now too.
	Stock []SeenStock `json:"stock"`
	// Lore is what the players may know of all that the ark can make and learn, and Study what it studies.
	Lore  KnownLore `json:"lore"`
	Study SeenStudy `json:"study"`
}

// News is sent after each tick.
type News struct {
	Seen Seen `json:"seen"`
	// Sky is null during a jump.
	Sky *SeenSky `json:"sky"`
	// Events is what happened, for the admins only: always empty for a player.
	Events []Told `json:"events"`
	// Crew is those who changed.
	Crew []SeenPerson `json:"crew"`
	// Printers are those that came or changed, and Gone the corners of those that are no more.
	Printers []SeenPrinter `json:"printers"`
	Gone     []domain.Cell `json:"gone"`
	// Capsules are those that came or changed, and Dismantled the corners of those that are no more.
	Capsules   []SeenCapsule `json:"capsules"`
	Dismantled []domain.Cell `json:"dismantled"`
	// Stock is null but when it changed.
	Stock *[]SeenStock `json:"stock"`
	// Lore is null but when something was learned, and Study but when it changed.
	Lore  *KnownLore `json:"lore"`
	Study *SeenStudy `json:"study"`
	// Built is what changed of the deck since the last news, most often nothing.
	Built []domain.Strip `json:"built"`
	// Things are all those on the deck, null but when one came or went.
	Things *[]domain.Thing `json:"things"`
	// Target is null but when it changed.
	Target *domain.Deck `json:"target"`
	// Marks and Painted are null but when they changed.
	Marks   *[]domain.Mark `json:"marks"`
	Painted *[]domain.Mark `json:"painted"`
}

// SeenPerson is someone aboard, as the pages see them.
type SeenPerson struct {
	Who   domain.Who      `json:"who"`
	Doing domain.Activity `json:"doing"`
	// Room is where they stay, or where they walk to. It is null on the way to a work or to a thing.
	Room *domain.Place `json:"room"`
	// Site is the cell they work on, or the one of a thing where they take or put a cube, or are on their way to. It is null for the others.
	Site *domain.Cell `json:"site"`
	// Thing is the kind of that thing, null but for who carries.
	Thing *domain.ThingKind `json:"thing"`
	// Load is the cube they have, null for none.
	Load *string `json:"load"`
	// Place is what they stand on.
	Place domain.Place    `json:"place"`
	Since domain.ShipTime `json:"since"`
	At    domain.Cell     `json:"at"`
	// Walked is where they were after each step of the last tick, twice the same cell for a wait, so that a page
	// shows the way without looking for it. Empty for who was not walking, in the welcome, and when several ticks were lived at once.
	Walked []domain.Cell `json:"walked"`
	// Needs is null for a robot.
	Needs *SeenNeeds `json:"needs"`
}

// SeenNeeds is what a human lacks, in whole points from 0 to 100.
type SeenNeeds struct {
	Hunger  int `json:"hunger"`
	Fatigue int `json:"fatigue"`
	Morale  int `json:"morale"`
}

func seeNeeds(p domain.Person) SeenNeeds {
	hunger, fatigue, morale := p.Needs.Points()
	return SeenNeeds{Hunger: hunger, Fatigue: fatigue, Morale: morale}
}

func seePerson(w domain.World, p domain.Person) SeenPerson {
	seen := SeenPerson{Who: p.Who, Doing: p.Doing(), Place: w.Deck.Under(p.At), Since: domain.TimeAt(p.Since),
		At: p.At, Walked: []domain.Cell{}}
	if p.Room != "" {
		seen.Room = &p.Room
	}
	if thing := p.Towards(); thing != "" {
		seen.Thing = &thing
	}
	if p.Task == domain.Works || seen.Thing != nil {
		seen.Site = &p.Site
	}
	if p.Load != 0 {
		seen.Load = &w.Lore.Materials[p.Load].ID
	}
	if p.Who.Human() {
		needs := seeNeeds(p)
		seen.Needs = &needs
	}
	return seen
}

func seeCrew(w domain.World) []SeenPerson {
	out := make([]SeenPerson, len(w.Crew))
	for i, p := range w.Crew {
		out[i] = seePerson(w, p)
	}
	return out
}

// changed gives those who are not as they were some ticks before. The order of the crew never changes.
func changed(before, after domain.World, ticks int) []SeenPerson {
	out := []SeenPerson{} // never nil: the pages expect a list
	for i, p := range after.Crew {
		was := before.Crew[i]
		if was.At == p.At && was.Since == p.Since && was.Load == p.Load && len(p.Walked) == 0 && seeNeeds(was) == seeNeeds(p) {
			continue
		}
		seen := seePerson(after, p)
		if ticks == 1 && len(p.Walked) > 0 {
			seen.Walked = p.Walked
		}
		out = append(out, seen)
	}
	return out
}

// SeenPrinter is a printer that can be used, as the pages see it.
type SeenPrinter struct {
	// At is its corner: there is only one there.
	At domain.Cell `json:"at"`
	// Recipe is the one chosen, null for none, and Held is true when it may no longer change: the works are to take the printer away.
	Recipe *string `json:"recipe"`
	Held   bool    `json:"held"`
	// Studies is true for one that is to make trials instead, and Trial while it makes one: what is under way ends as it began. Technology is
	// the one that they are for, by its place, null when there is none.
	Studies    bool `json:"studies"`
	Trial      bool `json:"trial"`
	Technology *int `json:"technology"`
	// Inputs are in order, and Output has the cubes made, the first one to go first.
	Inputs []SeenPile `json:"inputs"`
	Output []string   `json:"output"`
	// State is what it does, or why it does nothing, and Lacks the material it waits for, null for the rest.
	State domain.Printing `json:"state"`
	Lacks *string         `json:"lacks"`
	// Left is the ticks before the next cube, or the trial, is made, null when it makes none.
	Left *int `json:"left"`
}

// SeenPile is the cubes at an input.
type SeenPile struct {
	// Of is their material. Without any, it is the one wanted there, null for none.
	Of    *string `json:"of"`
	Cubes int     `json:"cubes"`
}

// SeenStock is where the cubes of a material are. The one that a printer is making is still what it is made from.
type SeenStock struct {
	Material string `json:"material"`
	Stock    int    `json:"stock"`
	Printers int    `json:"printers"`
	// Capsules counts those of the capsules that are back.
	Capsules int `json:"capsules"`
	Robots   int `json:"robots"`
	Total    int `json:"total"`
}

func seePrinter(w domain.World, p domain.PrinterAt) SeenPrinter {
	seen := SeenPrinter{At: p.At, Held: !w.Stays(p), Inputs: make([]SeenPile, len(p.Inputs)), Output: []string{}, Studies: p.Studies, Technology: position(p.Trying)}
	if p.Recipe != 0 {
		seen.Recipe = &w.Lore.Recipes[p.Recipe].ID
	}
	if p.Studies && p.Trying == 0 {
		seen.Technology = position(w.Studied())
	}
	for i := range p.Inputs {
		pile := w.Input(p, i)
		seen.Inputs[i].Cubes = pile.Cubes
		if pile.Of != 0 {
			seen.Inputs[i].Of = &w.Lore.Materials[pile.Of].ID
		}
	}
	for _, m := range p.Output {
		if m != 0 {
			seen.Output = append(seen.Output, w.Lore.Materials[m].ID)
		}
	}
	state, lacks := w.Printing(p)
	seen.State = state
	seen.Trial = p.Trying != 0 || p.Studies && p.Making == 0 && state == domain.Prints // or about to begin one
	if lacks != 0 {
		seen.Lacks = &w.Lore.Materials[lacks].ID
	}
	if state == domain.Prints {
		left := w.Left(p)
		seen.Left = &left
	}
	return seen
}

func seePrinters(w domain.World) []SeenPrinter {
	out := make([]SeenPrinter, len(w.Printers)) // never nil: the pages expect a list
	for i, p := range w.Printers {
		out[i] = seePrinter(w, p)
	}
	return out
}

// printed gives the printers that are not as they were some ticks before, and the corners of those that are gone.
func printed(before, after domain.World) (changed []SeenPrinter, gone []domain.Cell) {
	return differ(seePrinters(before), seePrinters(after), func(p SeenPrinter) domain.Cell { return p.At })
}

// gathered does the same for the capsules.
func gathered(before, after domain.World) (changed []SeenCapsule, gone []domain.Cell) {
	return differ(seeCapsules(before), seeCapsules(after), func(c SeenCapsule) domain.Cell { return c.At })
}

// differ compares what is known by its corner.
func differ[T any](before, after []T, at func(T) domain.Cell) (changed []T, gone []domain.Cell) {
	find := func(all []T, corner domain.Cell) int {
		return slices.IndexFunc(all, func(one T) bool { return at(one) == corner })
	}
	changed, gone = []T{}, []domain.Cell{} // never nil: the pages expect lists
	for _, one := range after {
		if i := find(before, at(one)); i < 0 || !reflect.DeepEqual(before[i], one) {
			changed = append(changed, one)
		}
	}
	for _, one := range before {
		if find(after, at(one)) < 0 {
			gone = append(gone, at(one))
		}
	}
	return changed, gone
}

// SeenCapsule is a capsule that can be used, as the pages see it.
type SeenCapsule struct {
	// At is the corner of its cradle.
	At domain.Cell `json:"at"`
	// State is what it does, or why it stays. Stopped is true when a player wants it to stay, and Held when neither may change: the works
	// are to take it away.
	State   domain.Gathering `json:"state"`
	Stopped bool             `json:"stopped"`
	Held    bool             `json:"held"`
	// Search tells whether a player may have it search the world beside the ark, or why not, and Searching whether the trip under way is a
	// search.
	Search    domain.Searching `json:"search"`
	Searching bool             `json:"searching"`
	// Planet is where it goes or comes back from, Left the ticks before it is back, and Flight those that part it from its cradle, on its
	// way out or back. All are null when it is there.
	Planet *domain.Planet `json:"planet"`
	Left   *int           `json:"left"`
	Flight *int           `json:"flight"`
	// Material is what it brings, null for nothing, and Cubes how many it has, of the Hold that it may bring.
	Material *string `json:"material"`
	Cubes    int     `json:"cubes"`
	Hold     int     `json:"hold"`
}

func seeCapsules(w domain.World) []SeenCapsule {
	out := make([]SeenCapsule, len(w.Capsules)) // never nil: the pages expect a list
	for i, c := range w.Capsules {
		out[i] = SeenCapsule{At: c.At, State: w.Gathering(c), Stopped: c.Stopped, Held: !w.Keeps(c), Search: w.Searching(c), Searching: c.Searches(), Cubes: c.Loaded(w.Tick), Hold: c.Hold}
		if c.Hold == 0 {
			out[i].Hold = w.Number(domain.CapsuleCubes) // the one of its next trip
		}
		if c.Of != 0 {
			out[i].Material = &w.Lore.Materials[c.Of].ID
		}
		if c.Away() {
			left := int(c.Back() - w.Tick)
			flight := min(int(w.Tick-c.Left), left)
			out[i].Planet, out[i].Left, out[i].Flight = &c.To, &left, &flight
		}
	}
	return out
}

func seeStock(w domain.World) []SeenStock {
	listed := w.Listed()
	out := make([]SeenStock, len(listed))
	for i, m := range listed {
		stock, printers, capsules, robots := w.Aboard(m)
		out[i] = SeenStock{Material: w.Lore.Materials[m].ID, Stock: stock, Printers: printers, Capsules: capsules, Robots: robots, Total: stock + printers + capsules + robots}
	}
	return out
}

// restocked gives the stock, only if it changed since some ticks before.
func restocked(before, after domain.World) *[]SeenStock {
	stock := seeStock(after)
	if slices.Equal(seeStock(before), stock) {
		return nil
	}
	return &stock
}

// rebuilt gives what changed of the deck since some ticks before, its things if they did, and so the target.
func rebuilt(before, after domain.World) (built []domain.Strip, things *[]domain.Thing, target *domain.Deck) {
	if !slices.Equal(before.Deck.Things, after.Deck.Things) {
		things = &after.Deck.Things
	}
	if len(before.Target.Differs(after.Target)) > 0 {
		target = &after.Target
	}
	return before.Deck.Differs(after.Deck), things, target
}

// repainted gives the marks ordered and those that show, each only if they changed since some ticks before.
func repainted(before, after domain.World) (marks, painted *[]domain.Mark) {
	if !slices.Equal(before.Marks, after.Marks) {
		all := listed(after.Marks)
		marks = &all
	}
	if len(before.Marks) == 0 && len(after.Marks) == 0 {
		return nil, nil
	}
	if shows := after.Painted(); !slices.Equal(before.Painted(), shows) {
		shows = listed(shows)
		painted = &shows
	}
	return marks, painted
}

// listed gives marks that are never nil: the pages expect a list.
func listed(marks []domain.Mark) []domain.Mark {
	if marks == nil {
		return []domain.Mark{}
	}
	return marks
}

// seeWorks gives nothing when the deck is its target.
func seeWorks(w domain.World) *SeenWorks {
	left := domain.Cells(w.Deck.Differs(w.Target))
	if left == 0 {
		return nil
	}
	works := &SeenWorks{Left: left}
	for _, p := range w.Crew {
		if p.Task == domain.Works {
			works.Hands++
		}
	}
	return works
}

// Told is an event of the journal, with the clock of that moment. What the file of the technologies names is told by its name, or by its id
// when it is no longer there.
type Told struct {
	Seq  int64            `json:"seq"`
	Time domain.ShipTime  `json:"time"`
	Kind domain.EventKind `json:"kind"`
	Why  domain.Cause     `json:"why"`
	By   string           `json:"by"`
	// Choice is null for what is not one.
	Choice *Choice `json:"choice"`
	// Who is whose morale changed, or who goes to work or to carry. Null for the rest.
	Who *domain.Who `json:"who"`
	// Planet is the one left, reached, chosen or no longer chosen, to leave for, to search, or where a capsule was. Null for the rest.
	Planet *domain.Planet `json:"planet"`
	// System is the one of the planet, or the one to reach for a jump prepared or called off. Null for the rest.
	System *domain.System `json:"system"`
	// Speed is the one chosen, null for the rest.
	Speed *domain.Speed `json:"speed"`
	// Cells is how many the works ordered change, null for the rest.
	Cells *int `json:"cells"`
	// Added and Rubbed are how many marks came and went with them, null for the rest.
	Added  *int `json:"added"`
	Rubbed *int `json:"rubbed"`
	// At is the corner of a printer or of a capsule, Recipe the one that a printer follows, chosen or taken away, and Material what it lacks,
	// or what a capsule brought, null for nothing. Cubes is how many of them. Null for the rest.
	At       *domain.Cell `json:"at"`
	Recipe   *string      `json:"recipe"`
	Material *string      `json:"material"`
	Cubes    *int         `json:"cubes"`
	// Software is the one found, and Technology the one studied, chosen or no longer chosen, or that a printer tries. When it stopped for want
	// of a software, it is the goal. Null for the rest.
	Software   *string `json:"software"`
	Technology *string `json:"technology"`
	// File tells the new file of the technologies, null for the rest.
	File *string `json:"file"`
}

// Choice is the room someone goes to.
type Choice struct {
	Who  domain.Who   `json:"who"`
	Room domain.Place `json:"room"`
}

// named gives a name for an id, null without id.
func named[Rank ~int](id string, find func(string) Rank, name func(Rank) string) *string {
	switch rank := find(id); {
	case rank == 0:
		return nil
	case rank > 0:
		id = name(rank)
	}
	return &id
}

func tell(lore *domain.Lore, events []domain.Event) []Told {
	recipe := func(id string) *string {
		return named(id, lore.Recipe, func(r domain.RecipeKind) string { return lore.Recipes[r].Name })
	}
	material := func(id string) *string {
		return named(id, lore.Material, func(m domain.Material) string { return lore.Materials[m].Name })
	}
	technology := func(id string) *string {
		return named(id, lore.Technology, func(t domain.Technology) string { return lore.Technologies[t].Name })
	}
	out := make([]Told, len(events)) // never nil: the pages expect a list
	for i, e := range events {
		out[i] = Told{Seq: e.Seq, Time: domain.TimeAt(e.Tick), Kind: e.Kind, Why: e.Why, By: e.By,
			Recipe: recipe(e.Recipe), Material: material(e.Material), Software: technology(e.Software), Technology: technology(e.Technology)}
		switch e.Kind {
		case domain.RoomChosen:
			out[i].Choice = &Choice{Who: e.Who, Room: e.Room}
		case domain.MoraleLow, domain.MoraleBack, domain.WorkTaken, domain.CarryingTaken:
			out[i].Who = &e.Who
		case domain.ArkLeft, domain.ArkArrived, domain.CourseChosen, domain.CourseDropped, domain.DepartureAsked, domain.JumpBegan, domain.JumpEnded:
			out[i].Planet, out[i].System = &e.Planet, &e.System
		case domain.JumpPrepared, domain.JumpCalledOff:
			out[i].System = &e.System
		case domain.SpeedSet:
			out[i].Speed = &e.Speed
		case domain.RecipeSet, domain.RecipeDropped, domain.PrinterBegan, domain.PrinterStopped, domain.StudySet, domain.StudyDropped, domain.CapsuleStopped, domain.CapsuleFreed:
			out[i].At = &e.At
		case domain.SearchAsked, domain.SoftwareFound:
			out[i].At, out[i].Planet, out[i].System = &e.At, &e.Planet, &e.System
		case domain.CapsuleBack:
			out[i].At, out[i].Planet, out[i].System, out[i].Cubes = &e.At, &e.Planet, &e.System, &e.Cubes
		case domain.TechnologiesChanged:
			out[i].File = &e.File
		case domain.WorksOrdered:
			out[i].Cells, out[i].Added, out[i].Rubbed = &e.Cells, &e.Added, &e.Rubbed
		}
	}
	return out
}

// Me is who is signed in.
type Me struct {
	Email string `json:"email"`
	Admin bool   `json:"admin"`
}

// Forecast is what a copy of the world became.
type Forecast struct {
	Days int  `json:"days"`
	Ms   int  `json:"ms"`
	Seen Seen `json:"seen"`
	// Counts tells how many events of each kind happened.
	Counts []Count `json:"counts"`
}

// Count is the number of events of a kind.
type Count struct {
	Kind   domain.EventKind `json:"kind"`
	Events int              `json:"events"`
}

func paces() []KnownSpeed {
	known := make([]KnownSpeed, len(domain.Speeds))
	for i, s := range domain.Speeds {
		known[i] = KnownSpeed{Speed: s, Lasts: int(s.Lasts())}
	}
	return known
}

func seeCourse(w domain.World) SeenCourse {
	leaving, wait := w.Leaving()
	seen := SeenCourse{Stop: w.Stop(), Open: w.Open(), Held: w.Held(), Leaving: leaving, Wait: int(wait),
		Recall: int(w.Recall()), Speed: w.Speed, Speeds: make([]SeenSpeed, len(domain.Speeds))}
	for i, s := range domain.Speeds {
		throttle, wait := w.Throttle(s)
		seen.Speeds[i] = SeenSpeed{Speed: s, Throttle: throttle, Wait: int(wait)}
	}
	if !w.Held() {
		departs := int(w.Leaves() - w.Tick)
		seen.Departs = &departs
	}
	if next := w.Next; next != "" {
		seen.Next = &next
	}
	return seen
}

func seeJump(w domain.World) SeenJump {
	can, wait := w.Jumping()
	seen := SeenJump{Can: can, Wait: int(wait), Open: w.Reach()}
	if to := w.Jump.To; to != "" {
		seen.To = &to
	}
	return seen
}

func see(w domain.World) Seen {
	seen := Seen{Tick: w.Tick, Time: domain.TimeAt(w.Tick), Watched: w.Watched,
		Vigil: SeenVigil{Guards: w.Vigil.Guards, Lifted: w.Vigil.Lifted}, Course: seeCourse(w), Jump: seeJump(w), Works: seeWorks(w)}
	if !w.Between() {
		seen.System, seen.Voyage = &w.System, &SeenVoyage{Planet: w.Voyage.To}
	}
	if w.UnderWay() {
		arrives := int(w.Voyage.Arrives - w.Tick)
		seen.Voyage.Left = &arrives
	}
	left, due := w.Vigil.Left()
	if due {
		seen.Vigil.Left = &left
	}
	if w.Vigil.Guards {
		seen.Vigil.Strength = 1
		if due {
			seen.Vigil.Strength = float64(left) / domain.VigilGoing
		}
	}
	return seen
}

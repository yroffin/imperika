package domain

import "slices"

// EventKind names what happened.
type EventKind string

// Kinds of events. A new rule adds its own here, and its sentence in web/src/i18n.ts.
const (
	WorldBorn      EventKind = "world_born"
	DayBegan       EventKind = "day_began"
	PlayerArrived  EventKind = "player_arrived"
	PlayerLeft     EventKind = "player_left"
	VigilWent      EventKind = "vigil_went"
	VigilCame      EventKind = "vigil_came"
	VigilLifted    EventKind = "vigil_lifted"
	VigilRestored  EventKind = "vigil_restored"
	RoomChosen     EventKind = "room_chosen"
	MoraleLow      EventKind = "morale_low"
	MoraleBack     EventKind = "morale_back"
	ArkLeft        EventKind = "ark_left"
	ArkArrived     EventKind = "ark_arrived"
	CourseChosen   EventKind = "course_chosen"
	CourseDropped  EventKind = "course_dropped"
	SpeedSet       EventKind = "speed_set"
	JumpPrepared   EventKind = "jump_prepared"
	JumpCalledOff  EventKind = "jump_called_off"
	JumpBegan      EventKind = "jump_began"
	JumpEnded      EventKind = "jump_ended"
	WorksOrdered   EventKind = "works_ordered"
	WorksDone      EventKind = "works_done"
	WorkTaken      EventKind = "work_taken"
	RecipeSet      EventKind = "recipe_set"
	RecipeDropped  EventKind = "recipe_dropped"
	PrinterBegan   EventKind = "printer_began"
	PrinterStopped EventKind = "printer_stopped"
	CarryingTaken  EventKind = "carrying_taken"
	DepartureAsked EventKind = "departure_asked" // it waits for the capsules: ArkLeft comes later
	CapsuleStopped EventKind = "capsule_stopped"
	CapsuleFreed   EventKind = "capsule_freed"
	CapsuleBack    EventKind = "capsule_back"
	SearchAsked    EventKind = "search_asked"
	SoftwareFound  EventKind = "software_found"
	StudySet       EventKind = "study_set"
	StudyDropped   EventKind = "study_dropped"
	GoalChosen     EventKind = "goal_chosen"
	GoalDropped    EventKind = "goal_dropped"
	// TechnologyStudied is for one known by its trials, and the two others for a server that starts with another file.
	TechnologyStudied   EventKind = "technology_studied"
	TechnologiesChanged EventKind = "technologies_changed"
	SystemsChanged      EventKind = "systems_changed"
)

// EventKinds lists them all.
var EventKinds = []EventKind{WorldBorn, DayBegan, PlayerArrived, PlayerLeft, VigilWent, VigilCame, VigilLifted, VigilRestored, RoomChosen, MoraleLow, MoraleBack, ArkLeft, ArkArrived, CourseChosen, CourseDropped, SpeedSet, JumpPrepared, JumpCalledOff, JumpBegan, JumpEnded, WorksOrdered, WorksDone, WorkTaken, RecipeSet, RecipeDropped, PrinterBegan, PrinterStopped, CarryingTaken, DepartureAsked, CapsuleStopped, CapsuleFreed, CapsuleBack, SearchAsked, SoftwareFound, StudySet, StudyDropped, GoalChosen, GoalDropped, TechnologyStudied, TechnologiesChanged, SystemsChanged}

// Choice tells whether it is someone who chose what to do: so frequent that it has its own share of the journal (ADR 0014).
func (k EventKind) Choice() bool { return k == RoomChosen || k == WorkTaken || k == CarryingTaken }

// AboutThing tells whether it has a place, see Event.At.
func (k EventKind) AboutThing() bool {
	return slices.Contains([]EventKind{RecipeSet, RecipeDropped, PrinterBegan, PrinterStopped, CapsuleStopped, CapsuleFreed, CapsuleBack, SearchAsked, SoftwareFound, StudySet, StudyDropped}, k)
}

// Cause tells why something happened: what makes a behaviour understandable afterwards (ADR 0012).
type Cause string

// Causes.
const (
	ByTime       Cause = "time"     // it was due
	ByPresence   Cause = "presence" // a player watches
	ByAbsence    Cause = "absence"  // no player watches
	ByOrder      Cause = "order"    // an admin intervened: see Event.By
	ByPlayer     Cause = "player"   // a player decided: see Event.By
	ByHunger     Cause = "hunger"
	ByFatigue    Cause = "fatigue"
	ByMorale     Cause = "morale" // a low morale looks for company
	ByLoneliness Cause = "loneliness"
	ByCompany    Cause = "company"
	ByWorks      Cause = "works"     // the deck is not its target
	ByPrinting   Cause = "printing"  // cubes are to be carried, or a printer needs the place
	ByLack       Cause = "lack"      // see Event.Material
	ByFull       Cause = "full"      // the output of a printer
	ByGathering  Cause = "gathering" // a capsule is to be emptied, or needs the place
	ByRecall     Cause = "recall"    // a capsule was called back before the end
	ByStudy      Cause = "study"     // the trials were enough
	BySoftware   Cause = "software"  // one is still to be found before the study goes on
	ByFile       Cause = "file"      // the one of the technologies, or of the systems, has changed
)

// Causes lists them all.
var Causes = []Cause{ByTime, ByPresence, ByAbsence, ByOrder, ByPlayer, ByHunger, ByFatigue, ByMorale, ByLoneliness, ByCompany, ByWorks, ByPrinting, ByLack, ByFull, ByGathering, ByRecall, ByStudy, BySoftware, ByFile}

// Event is one line of the journal. It is never changed. What the files name is told by its id: a rank may change.
type Event struct {
	// Seq numbers the events of the world, from 1, without gap.
	Seq  int64     `json:"seq"`
	Tick int64     `json:"tick"`
	Kind EventKind `json:"kind"`
	Why  Cause     `json:"why"`
	// By is the admin who intervened or the player who decided, empty when the world did it alone.
	By string `json:"by"`
	// Who chose, goes to work or to carry, or whose morale it is. Which room: for RoomChosen only.
	Who  Who   `json:"who"`
	Room Place `json:"room"`
	// Planet is the one left, reached, chosen or no longer chosen, to leave for, to search, or where a capsule was.
	Planet string `json:"planet"`
	// System is the one of the planet, or the one to reach for a jump prepared or called off. Empty for the rest.
	System string `json:"system"`
	// Speed is the one chosen, for SpeedSet only.
	Speed Speed `json:"speed"`
	// Target is the plan ordered, whole, and Cells how many differ from the one before. For WorksOrdered only.
	Target Deck `json:"target"`
	Cells  int  `json:"cells"`
	// Marks are those ordered with the plan, whole, and Added and Rubbed how many came and went. For WorksOrdered only.
	Marks  []Mark `json:"marks"`
	Added  int    `json:"added"`
	Rubbed int    `json:"rubbed"`
	// At is the corner of a printer or of a capsule, and Recipe the one chosen, dropped or that it follows. For the events about one.
	At     Cell   `json:"at"`
	Recipe string `json:"recipe"`
	// Material is what a printer lacks, for ByLack, or what a capsule brought, with how many cubes, for CapsuleBack.
	Material string `json:"material"`
	Cubes    int    `json:"cubes"`
	// Software is the technology of the one found, for SoftwareFound only.
	Software string `json:"software"`
	// Technology is the one studied, chosen for a goal or dropped, or what a printer that studies tries. When it stopped for want of a
	// software, it is the goal.
	Technology string `json:"technology"`
	// File is the new one, for TechnologiesChanged and SystemsChanged only: see Lore.
	File string `json:"file"`
}

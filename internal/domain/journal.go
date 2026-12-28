package domain

// EventKind names what happened.
type EventKind string

// Kinds of events. A new rule adds its own here, and its sentence in web/src/i18n.ts.
const (
	WorldBorn     EventKind = "world_born"
	DayBegan      EventKind = "day_began"
	PlayerArrived EventKind = "player_arrived"
	PlayerLeft    EventKind = "player_left"
	VigilWent     EventKind = "vigil_went"
	VigilCame     EventKind = "vigil_came"
	VigilLifted   EventKind = "vigil_lifted"
	VigilRestored EventKind = "vigil_restored"
	RoomChosen    EventKind = "room_chosen"
	MoraleLow     EventKind = "morale_low"
	MoraleBack    EventKind = "morale_back"
	ArkLeft       EventKind = "ark_left"
	ArkArrived    EventKind = "ark_arrived"
	CourseChosen  EventKind = "course_chosen"
	CourseDropped EventKind = "course_dropped"
	SpeedSet      EventKind = "speed_set"
	JumpPrepared  EventKind = "jump_prepared"
	JumpCalledOff EventKind = "jump_called_off"
	JumpBegan     EventKind = "jump_began"
	JumpEnded     EventKind = "jump_ended"
)

// EventKinds lists them all.
var EventKinds = []EventKind{WorldBorn, DayBegan, PlayerArrived, PlayerLeft, VigilWent, VigilCame, VigilLifted, VigilRestored, RoomChosen, MoraleLow, MoraleBack, ArkLeft, ArkArrived, CourseChosen, CourseDropped, SpeedSet, JumpPrepared, JumpCalledOff, JumpBegan, JumpEnded}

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
)

// Causes lists them all.
var Causes = []Cause{ByTime, ByPresence, ByAbsence, ByOrder, ByPlayer, ByHunger, ByFatigue, ByMorale, ByLoneliness, ByCompany}

// Event is one line of the journal. It is never changed.
type Event struct {
	// Seq numbers the events of the world, from 1, without gap.
	Seq  int64     `json:"seq"`
	Tick int64     `json:"tick"`
	Kind EventKind `json:"kind"`
	Why  Cause     `json:"why"`
	// By is the admin who intervened or the player who decided, empty when the world did it alone.
	By string `json:"by"`
	// Who chose, or whose morale it is. Which room: for RoomChosen only.
	Who  Who   `json:"who"`
	Room Place `json:"room"`
	// Planet is the one left, reached, chosen or no longer chosen.
	Planet Planet `json:"planet"`
	// System is the one of the planet, or the one to reach for a jump prepared or called off. Empty for the rest.
	System System `json:"system"`
	// Speed is the one chosen, for SpeedSet only.
	Speed Speed `json:"speed"`
}

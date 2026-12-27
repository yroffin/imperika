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
)

// EventKinds lists them all.
var EventKinds = []EventKind{WorldBorn, DayBegan, PlayerArrived, PlayerLeft, VigilWent, VigilCame, VigilLifted, VigilRestored, RoomChosen}

// Cause tells why something happened: what makes a behaviour understandable afterwards (ADR 0012).
type Cause string

// Causes.
const (
	ByTime     Cause = "time"     // it was due
	ByPresence Cause = "presence" // a player watches
	ByAbsence  Cause = "absence"  // no player watches
	ByOrder    Cause = "order"    // someone asked for it: see Event.By
)

// Causes lists them all.
var Causes = []Cause{ByTime, ByPresence, ByAbsence, ByOrder}

// Event is one line of the journal. It is never changed.
type Event struct {
	// Seq numbers the events of the world, from 1, without gap.
	Seq  int64     `json:"seq"`
	Tick int64     `json:"tick"`
	Kind EventKind `json:"kind"`
	Why  Cause     `json:"why"`
	// By is the admin who intervened, empty when the world did it alone.
	By string `json:"by"`
	// Who chose, and which room: for RoomChosen only.
	Who  Who   `json:"who"`
	Room Place `json:"room"`
}

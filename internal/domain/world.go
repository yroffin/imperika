package domain

import "fmt"

// World is everything the rules know. It is plain data: it can be compared, saved, copied and replayed.
type World struct {
	Tick int64 `json:"tick"`
	// Random is the state of the chance, see Draw.
	Random uint64 `json:"random"`
	// LastSeq is the number of the last event.
	LastSeq int64 `json:"lastSeq"`
	// Watched is true while a player looks at the world. An admin never counts.
	Watched bool  `json:"watched"`
	Vigil   Vigil `json:"vigil"`
	// Deck is the one people walk on, and Target what those aboard are to make of it: the same, but during the works.
	Deck   Deck `json:"deck"`
	Target Deck `json:"target"`
	// Marks are painted on the floor of the target, the last one on top. Those that show are Painted. Never write in it, see Step.
	Marks []Mark `json:"marks"`
	// Lore is all that the ark can make and learn, and where it can go, given by the server. File and SystemsFile tell the files that this
	// world last lived by.
	Lore        *Lore  `json:"-"`
	File        string `json:"file"`
	SystemsFile string `json:"systemsFile"`
	// Stock is the cubes kept: whatever goes in a reserve can be taken from another. Never write in it.
	Stock Stock `json:"stock"`
	// Known is the technologies of the ark, in the order they came. None is ever lost. Never write in it.
	Known []Technology `json:"known"`
	// Goal is the technology that players want studied, 0 for none, and Trials those begun, on the way to it or not. Never write in it.
	Goal   Technology `json:"goal"`
	Trials []Trial    `json:"trials"`
	// Had is the raw materials there were aboard once, even if none is left. Never write in it.
	Had []Material `json:"had"`
	// Printers are those that can be used, with what they hold. Never write in it.
	Printers []PrinterAt `json:"printers"`
	// Capsules are those that can be used, on their cradle or away. Never write in it.
	Capsules []CapsuleAt `json:"capsules"`
	// Crew is everyone aboard, always in the same order.
	Crew []Person `json:"crew"`
	// System is the one the ark is in: the planets below are its own.
	System System `json:"system"`
	// Voyage is the one under way, or the last one while the ark is beside a planet. Before is the one before it: it
	// tells on which side of its planet the ark was when it left.
	Voyage Voyage `json:"voyage"`
	Before Voyage `json:"before"`
	// Next is the planet chosen by a player for the next departure, 0 when none is.
	Next Planet `json:"next"`
	// Parting is the departure asked for, which waits for the capsules.
	Parting Parting `json:"parting"`
	// Speed is the one of the ark, on the way and for the next voyages.
	Speed Speed `json:"speed"`
	// Changes are those of the speed during Voyage, in order. Never write in it, see Step.
	Changes []Change `json:"changes"`
	// Jump is the one asked for or under way, empty when none is.
	Jump Jump `json:"jump"`
	// Ready is the tick from which the engines may jump again.
	Ready int64 `json:"ready"`
}

// Order is an intervention of an admin, or a decision of a player (ADR 0025). It goes through the rules and leaves an
// event.
type Order struct {
	Kind OrderKind
	By   string
	// Planet is the one to go to, for ChooseCourse and LeaveNow.
	Planet Planet
	// Stop is the one a player decides for, see World.Stop. Not for SetSpeed.
	Stop int64
	// Speed is the one wanted, for SetSpeed.
	Speed Speed
	// System is the one to reach, for PrepareJump.
	System System
	// Target is the plan wanted and Marks what is painted on it, both whole, for OrderWorks.
	Target Deck
	Marks  []Mark
	// At is the corner of the printer, and Recipe the one wanted, 0 for none, for SetRecipe. For SetStudy, there is only the printer. For
	// StopCapsule, FreeCapsule and SearchWorld, At is the one of the capsule.
	At     Cell
	Recipe RecipeKind
	// Technology is the one to work towards, for ChooseGoal.
	Technology Technology
}

// OrderKind names what is asked.
type OrderKind string

// Kinds of orders.
const (
	PrepareJump  OrderKind = "prepare_jump"
	CallOffJump  OrderKind = "call_off_jump"
	LiftVigil    OrderKind = "lift_vigil"
	RestoreVigil OrderKind = "restore_vigil"
	ChooseCourse OrderKind = "choose_course"
	DropCourse   OrderKind = "drop_course"
	LeaveNow     OrderKind = "leave_now"
	SetSpeed     OrderKind = "set_speed"
	OrderWorks   OrderKind = "order_works"
	SetRecipe    OrderKind = "set_recipe"
	StopCapsule  OrderKind = "stop_capsule"
	FreeCapsule  OrderKind = "free_capsule"
	SearchWorld  OrderKind = "search_world"
	SetStudy     OrderKind = "set_study"
	ChooseGoal   OrderKind = "choose_goal"
	DropGoal     OrderKind = "drop_goal"
)

// Who may ask for what: nobody asks for the orders of the others.
var (
	AdminOrders  = []OrderKind{LiftVigil, RestoreVigil}
	PlayerOrders = []OrderKind{ChooseCourse, DropCourse, LeaveNow, SetSpeed, PrepareJump, CallOffJump, OrderWorks, SetRecipe, StopCapsule, FreeCapsule, SearchWorld, SetStudy, ChooseGoal, DropGoal}
)

// Input is all that comes from outside during a tick.
type Input struct {
	Watched bool
	Orders  []Order
}

// NewWorld starts a world, beside the first planet of the first system, as if it came from the next one. The Vigil guards it: the first look finds it safe.
func NewWorld(lore *Lore, seed uint64) (World, []Event) {
	deck := FirstDeck()
	first := Site{System: 1, Planet: 1} // only for a new world: a saved one knows where it is
	t := turn{World: Moor(Board(Equip(World{Lore: lore, Random: seed, Vigil: Vigil{Guards: true}, Deck: deck, Target: deck, Stock: lore.FirstStock()})), first, 2)}
	t.tell(WorldBorn, ByTime, "")
	return t.World, t.events
}

// Step lives one tick, a minute aboard. The same world and the same input always give the same result. The world
// given is left as it was: never write in its slices.
func Step(w World, in Input) (World, []Event) {
	t := turn{World: w, studied: w.Studied()}
	t.Tick++
	if t.Tick%TicksPerDay == 0 {
		t.tell(DayBegan, ByTime, "")
	}
	for _, order := range in.Orders {
		t.obey(order)
	}
	t.watch(in.Watched)
	t.land()
	t.sail()
	t.launch()
	t.print()
	t.live()
	t.done()
	return t.World, t.events
}

// turn is a tick being lived.
type turn struct {
	World
	events []Event
	// studied is what the trials are for: see World.Studied and restudy.
	studied Technology
	// fronts are the cells before the printers: nobody stays there, and nothing closes them.
	fronts []Cell
	// ground is the floor of the deck as it is now, see paths: what changes the deck changes it too.
	ground *ground
}

func (t *turn) tell(kind EventKind, why Cause, by string) {
	t.record(Event{Kind: kind, Why: why, By: by})
}

// record numbers and dates an event. A planet is one of the system the ark is in.
func (t *turn) record(e Event) {
	t.LastSeq++
	e.Seq, e.Tick = t.LastSeq, t.Tick
	if e.Planet != "" {
		e.System = t.Lore.Systems[t.System].ID
	}
	t.events = append(t.events, e)
}

// obey applies an order. One that changes nothing leaves no event.
func (t *turn) obey(order Order) {
	switch order.Kind {
	case LiftVigil:
		if !t.Vigil.Lifted {
			t.Vigil = Vigil{Lifted: true}
			t.tell(VigilLifted, ByOrder, order.By)
		}
	case RestoreVigil:
		if t.Vigil.Lifted {
			// At once when nobody watches: the admin is not a player who runs away.
			t.Vigil = Vigil{Guards: !t.Watched}
			t.tell(VigilRestored, ByOrder, order.By)
		}
	case ChooseCourse, DropCourse, LeaveNow:
		t.steer(order)
	case SetSpeed:
		t.setSpeed(order)
	case PrepareJump:
		t.prepareJump(order)
	case CallOffJump:
		t.callOffJump(order)
	case OrderWorks:
		t.order(order)
	case SetRecipe:
		t.setRecipe(order)
	case SetStudy:
		t.setStudy(order)
	case ChooseGoal, DropGoal:
		t.aim(order)
	case StopCapsule, FreeCapsule:
		t.setCapsule(order)
	case SearchWorld:
		t.search(order)
	default:
		panic(fmt.Sprintf("domain: unknown order %q", order.Kind)) // refused before, see AdminOrders and PlayerOrders
	}
}

func (t *turn) watch(watched bool) {
	if watched != t.Watched {
		t.Watched = watched
		if watched {
			t.tell(PlayerArrived, ByPresence, "")
		} else {
			t.tell(PlayerLeft, ByAbsence, "")
		}
	}
	guarded := t.Vigil.Guards
	t.Vigil = t.Vigil.next(watched)
	switch {
	case guarded && !t.Vigil.Guards:
		t.tell(VigilWent, ByPresence, "")
	case !guarded && t.Vigil.Guards:
		t.tell(VigilCame, ByAbsence, "")
	}
}

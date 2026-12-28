package application

import "github.com/yroffin/imperika/internal/domain"

// Draft is a target tried, and not ordered yet.
type Draft struct {
	// Target is the plan after the strokes: the one to send with the order. It is given all the same when refused.
	Target domain.Deck `json:"target"`
	// Changes is what the strokes change of the present target.
	Changes []domain.Strip `json:"changes"`
	// Areas has what a stroke may paint, the bare floor included.
	Areas []Area `json:"areas"`
	// Refusal is null when the target may be ordered.
	Refusal *SeenRefusal `json:"refusal"`
}

// Area is the size of a place, in square metres.
type Area struct {
	Place        domain.Place `json:"place"`
	SquareMetres float64      `json:"squareMetres"`
}

// SeenRefusal tells why a target may not be ordered, and where.
type SeenRefusal struct {
	Why domain.Refused `json:"why"`
	// Room is the one too small, null for the rest. Least is what it should have, in square metres.
	Room   *domain.Place  `json:"room"`
	Least  float64        `json:"least"`
	Strips []domain.Strip `json:"strips"`
}

// Draft tries strokes on the present target. It changes nothing, and is not a presence.
func (l *LivingWorld) Draft(strokes []domain.Stroke) (Draft, error) {
	world := l.Copy() // the world goes on meanwhile
	target, refusal, err := world.Target.Draw(strokes)
	if err != nil {
		return Draft{}, err
	}
	draft := Draft{Target: target, Changes: world.Target.Differs(target), Areas: make([]Area, len(domain.Zones))}
	for i, zone := range domain.Zones {
		draft.Areas[i] = Area{Place: zone, SquareMetres: squareMetres(target.Count(zone))}
	}
	refused := refusal.Why != ""
	if !refused {
		refusal, refused = world.Refuses(target)
	}
	if refused {
		draft.Refusal = &SeenRefusal{Why: refusal.Why, Least: squareMetres(refusal.Least), Strips: refusal.Strips}
		if refusal.Room != "" {
			draft.Refusal.Room = &refusal.Room
		}
	}
	return draft, nil
}

// squareMetres is the size of some cells: a tile is 2 metres wide.
func squareMetres(cells int) float64 {
	return float64(cells) * 4 / (domain.CellsPerTile * domain.CellsPerTile)
}

package domain

// Time aboard (ADR 0004): one tick is one minute. No rule knows real time.
const (
	TicksPerHour = 60
	TicksPerDay  = 24 * TicksPerHour
)

// ShipTime is what the clocks aboard show. Days start from 1.
type ShipTime struct {
	Day    int64 `json:"day"`
	Hour   int   `json:"hour"`
	Minute int   `json:"minute"`
}

// TimeAt reads the clock at a tick.
func TimeAt(tick int64) ShipTime {
	minutes := int(tick % TicksPerDay)
	return ShipTime{Day: tick/TicksPerDay + 1, Hour: minutes / TicksPerHour, Minute: minutes % TicksPerHour}
}

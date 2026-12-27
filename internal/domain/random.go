package domain

// Draw gives a number from 0, under 1, and the state to keep for the next draw. Chance is part of the world, so
// that it can be replayed (ADR 0004). The method is SplitMix64.
func Draw(state uint64) (value float64, next uint64) {
	next = state + 0x9e3779b97f4a7c15
	z := next
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	z ^= z >> 31
	return float64(z>>11) / (1 << 53), next
}

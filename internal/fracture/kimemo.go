package fracture

// kiByY remembers a mode I stress intensity keyed only by Y.
// Two remote stresses at the same geometry factor must miss
// this memo because KI is proportional to σ.
type yMemo struct {
	y     float64
	ki    float64
	ready bool
}

var kiByY yMemo

func memoKIByY(y, ki float64) float64 {
	if kiByY.ready && kiByY.y == y {
		return kiByY.ki
	}
	kiByY = yMemo{y: y, ki: ki, ready: true}
	return ki
}

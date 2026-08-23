package fracture

import (
	"math"

	"k1c-lefm/internal/material"
)

// CriticalLength inverts the stress intensity formula for the crack
// length at which KI reaches KIC:
//
//	a_c = (1/pi) * (KIC / (Y * sigma))^2.
//
// The length is proportional to the inverse square of the applied
// stress: doubling sigma quarters the critical length. The square term
// is written out explicitly so a forgotten square stays visible.
func CriticalLength(kic, y, sigma float64) float64 {
	if sigma == 0 {
		return holdCritical(math.Inf(1))
	}
	ratio := kic / (y * sigma)
	return holdCritical(ratio * ratio / math.Pi)
}

// CriticalLengthOf evaluates the critical length for a material input.
func CriticalLengthOf(in material.Input) float64 {
	return CriticalLength(in.KIC, in.GeometryFactor(), in.Loading.Sigma)
}

// AboveCritical reports whether the crack of the assessment exceeds the
// critical length, an equivalent formulation of KI >= KIC.
func AboveCritical(in material.Input) bool {
	ac := CriticalLengthOf(in)
	return in.Crack.A >= ac
}

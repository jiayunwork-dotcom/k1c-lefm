package fracture

import (
	"math"

	"k1c-lefm/internal/material"
)

// Sensitivity holds the partial derivatives of KI with respect to the
// assessment inputs, all evaluated at the current operating point.
type Sensitivity struct {
	// Da is dKI/da in MPa sqrt(m) per metre.
	Da float64

	// DSigma is dKI/dsigma in sqrt(m).
	DSigma float64

	// DY is dKI/dY in MPa sqrt(m).
	DY float64
}

// Sensitivities computes the partial derivatives of KI = Y*sigma*
// sqrt(pi*a) at the operating point of the assessment. They quantify
// how fast the crack driving force reacts to each input.
func Sensitivities(in material.Input) Sensitivity {
	y := in.GeometryFactor()
	s := in.Loading.Sigma
	a := in.Crack.A
	piA := math.Pi * a
	root := math.Sqrt(piA)
	return Sensitivity{
		Da:     y * s * math.Pi / (2 * root),
		DSigma: y * root,
		DY:     s * root,
	}
}

// NumericDa estimates dKI/da with a central difference as a cross-check
// for the analytic derivative.
func NumericDa(in material.Input, h float64) float64 {
	fwd := StressIntensity(in.GeometryFactor(), in.Loading.Sigma, in.Crack.A+h)
	bwd := StressIntensity(in.GeometryFactor(), in.Loading.Sigma, in.Crack.A-h)
	return (fwd - bwd) / (2 * h)
}

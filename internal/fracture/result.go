package fracture

import "k1c-lefm/internal/material"

// Result carries the outcome of one assessment.
type Result struct {
	// Input is the validated assessment that produced this result.
	Input material.Input

	// KI is the mode I stress intensity factor in MPa sqrt(m).
	KI float64

	// SafetyFactor is KI / KIC. A value below 1 means the crack is
	// below the critical driving force.
	SafetyFactor float64

	// Unstable reports whether KI >= KIC.
	Unstable bool

	// CriticalLength is the crack length in metres at which KI equals
	// KIC: a_c = (1/pi) * (KIC / (Y * sigma))^2.
	CriticalLength float64

	// PlaneStrain is the plane strain validity check; it is advisory
	// and never an error.
	PlaneStrain material.PlaneStrainCheck
}

// MarginPercent returns the excess of KI over KIC as a percentage.
// Negative values mean the assessment is safe by that margin.
func (r Result) MarginPercent() float64 {
	if r.Input.KIC == 0 {
		return 0
	}
	return (r.KI/r.Input.KIC - 1) * 100
}

// Valid reports whether the result holds finite physical numbers.
func (r Result) Valid() bool {
	return Finite(r.KI) && Finite(r.CriticalLength) && r.Input.KIC > 0
}

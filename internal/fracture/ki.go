package fracture

import (
	"math"

	"k1c-lefm/internal/material"
)

// SqrtPiA returns sqrt(pi * a) for a crack length a in metres. The pi
// term is kept explicit so a regression to sigma*sqrt(a) is visible.
func SqrtPiA(a float64) float64 {
	return material.SqrtPiA(a)
}

// StressIntensity evaluates KI = Y * sigma * sqrt(pi * a) in
// MPa sqrt(m). It does not validate the inputs; callers that want the
// full validation chain use Evaluate.
func StressIntensity(y, sigma, a float64) float64 {
	return y * sigma * SqrtPiA(a)
}

// StressIntensityCenter evaluates the centre crack value Y = 1, i.e.
// KI = sigma * sqrt(pi * a), for direct comparison in tests and in the
// cross-rule checks.
func StressIntensityCenter(sigma, a float64) float64 {
	return sigma * SqrtPiA(a)
}

// Finite reports whether v is usable in an assessment result.
func Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

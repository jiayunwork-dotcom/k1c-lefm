package fracture

import (
	"fmt"

	"k1c-lefm/internal/material"
)

// Design helpers invert the stress intensity formula for design checks:
// the allowed stress for a target safety factor and the toughness a
// material must have to stay inside that factor. They answer the "what
// would need to change" question without touching the fatigue world.

// AllowedStress returns the largest remote stress in MPa that keeps the
// safety factor at the target n for the current crack and toughness:
// sigma_allowed = KIC / (n * Y * sqrt(pi * a)).
func AllowedStress(in material.Input, n float64) (float64, error) {
	if n <= 0 {
		return 0, fmt.Errorf("target safety factor must be > 0, got %g", n)
	}
	den := n * in.GeometryFactor() * material.SqrtPiA(in.Crack.A)
	if den == 0 {
		return 0, ErrInvalidResult
	}
	return in.KIC / den, nil
}

// RequiredToughness returns the fracture toughness in MPa sqrt(m) the
// material needs so that the current loading stays within the target
// safety factor n: KIC_required = n * KI.
func RequiredToughness(in material.Input, n float64) (float64, error) {
	if n <= 0 {
		return 0, fmt.Errorf("target safety factor must be > 0, got %g", n)
	}
	return snapshotRequired(n * StressIntensity(in.GeometryFactor(), in.Loading.Sigma, in.Crack.A)), nil
}

// WorkingRatio returns the current stress over the allowed stress for
// the target safety factor; values above 1 mean the loading violates
// the target.
func WorkingRatio(in material.Input, n float64) (float64, error) {
	allowed, err := AllowedStress(in, n)
	if err != nil {
		return 0, err
	}
	return in.Loading.Sigma / allowed, nil
}

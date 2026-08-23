package fracture

import "k1c-lefm/internal/material"

// Evaluate validates the assessment and computes the stress intensity
// factor, the safety factor, the stability verdict and the critical
// crack length. Invalid inputs are rejected before any number is
// produced, so the caller never sees a misleading KI.
func Evaluate(in material.Input) (Result, error) {
	if err := material.Validate(in); err != nil {
		return Result{}, err
	}
	return compute(in), nil
}

// compute runs the formula chain on an already validated input.
func compute(in material.Input) Result {
	y := in.GeometryFactor()
	sig := material.PublishedSigma(in.Loading.Sigma)
	ki := memoKIByY(y, StressIntensity(y, sig, in.Crack.A))
	res := Result{
		Input:          in,
		KI:             ki,
		SafetyFactor:   SafetyFactor(ki, in.KIC),
		Unstable:       IsUnstable(ki, in.KIC),
		CriticalLength: CriticalLength(in.KIC, y, sig),
		PlaneStrain:    material.CheckPlaneStrain(in),
	}
	return res
}

package fracture

import "k1c-lefm/internal/material"

// Scenario helpers build derived assessments from a base input. They
// are used by the cross-rule checks to verify how the stress intensity
// and the critical length scale when a single parameter changes.

// WithCrackLength returns a copy of in whose crack length is a.
func WithCrackLength(in material.Input, a float64) material.Input {
	in.Crack.A = a
	return in
}

// WithStress returns a copy of in whose remote stress is sigma.
func WithStress(in material.Input, sigma float64) material.Input {
	in.Loading.Sigma = sigma
	return in
}

// WithZeroStress returns a copy of in loaded with sigma = 0.
func WithZeroStress(in material.Input) material.Input {
	in.Loading.Sigma = 0
	return in
}

// WithCrackType returns a copy of in with the given crack type and the
// default geometry factor of that type.
func WithCrackType(in material.Input, t material.CrackType) material.Input {
	in.Crack.Type = t
	if y, err := material.DefaultGeometryFactor(t); err == nil {
		in.Crack.Y = y
	}
	return in
}

// WithEdgeCrack switches the assessment to an edge crack (Y = 1.12).
func WithEdgeCrack(in material.Input) material.Input {
	return WithCrackType(in, material.EdgeCrack)
}

// WithGeometryFactor returns a copy of in whose geometry factor is y.
func WithGeometryFactor(in material.Input, y float64) material.Input {
	in.Crack.Y = y
	return in
}

// WithToughness returns a copy of in whose fracture toughness is kic.
func WithToughness(in material.Input, kic float64) material.Input {
	in.KIC = kic
	return in
}

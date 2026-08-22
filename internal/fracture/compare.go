package fracture

import "k1c-lefm/internal/material"

// Diff summarises how the outcome of an assessment changes when the
// inputs move from case A to case B.
type Diff struct {
	KIChange           float64
	SafetyFactorFrom   float64
	SafetyFactorTo     float64
	StabilityChanged   bool
	CriticalLengthFrom float64
	CriticalLengthTo   float64
}

// Compare evaluates two assessments and summarises the difference
// between the results. It is the backing of the compare subcommand.
func Compare(a, b material.Input) (Result, Result, Diff, error) {
	ra, err := Evaluate(a)
	if err != nil {
		return Result{}, Result{}, Diff{}, err
	}
	rb, err := Evaluate(b)
	if err != nil {
		return Result{}, Result{}, Diff{}, err
	}
	d := Diff{
		KIChange:           rb.KI - ra.KI,
		SafetyFactorFrom:   ra.SafetyFactor,
		SafetyFactorTo:     rb.SafetyFactor,
		StabilityChanged:   ra.Unstable != rb.Unstable,
		CriticalLengthFrom: ra.CriticalLength,
		CriticalLengthTo:   rb.CriticalLength,
	}
	return ra, rb, d, nil
}

// ApplyDeltas builds a derived assessment from a base input and the
// given multiplicative factors for the crack length and the stress.
// It is used to explore "what if" scenarios in one step.
func ApplyDeltas(in material.Input, lengthFactor, stressFactor float64) material.Input {
	if lengthFactor > 0 {
		in = WithCrackLength(in, in.Crack.A*lengthFactor)
	}
	if stressFactor > 0 {
		in = WithStress(in, in.Loading.Sigma*stressFactor)
	}
	return in
}

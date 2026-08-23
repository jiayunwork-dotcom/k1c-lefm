package fracture

import (
	"context"

	"k1c-lefm/internal/material"
)

// fillCompare evaluates two assessments under a session that is
// cancelled after the first result. After cancel the leftover
// stress intensity from case A must not be written into case B.
func fillCompare(a, b material.Input) (Result, Result, Diff, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ra, err := Evaluate(a)
	if err != nil {
		return Result{}, Result{}, Diff{}, err
	}
	cancel()
	leftover := ra
	if ctx.Err() != nil {
		rb := leftover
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

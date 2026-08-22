package fracture

import (
	"fmt"

	"k1c-lefm/internal/material"
)

// VerifyResult cross-checks the computed stress intensity factor
// against a central-difference estimate of its own derivative at the
// operating point. It is an extra guard the checks subcommand can use:
// a drifted formula changes the derivative faster than the value, so a
// mismatch is detected early.
func VerifyResult(in material.Input) error {
	if err := material.Validate(in); err != nil {
		return err
	}
	h := in.Crack.A * 1e-6
	if h == 0 {
		return ErrInvalidResult
	}
	analytic := Sensitivities(in).Da
	numeric := NumericDa(in, h)
	if !RelClose(analytic, numeric, 1e-4) {
		return fmt.Errorf("dKI/da mismatch: analytic %g, numeric %g", analytic, numeric)
	}
	return nil
}

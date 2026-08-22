package fracture

import (
	"fmt"

	"k1c-lefm/internal/material"
)

// Warnings collects the advisory notes of an assessment. They never
// block the calculation, but they make borderline situations visible:
// a plate too thin for plane strain, a crack approaching the plate
// edge, or a safety factor close to the instability threshold.
func Warnings(in material.Input, res Result) []string {
	var w []string

	if res.PlaneStrain.Given && !res.PlaneStrain.Compliant {
		w = append(w, res.PlaneStrain.Note)
	}

	if in.HasWidth() && in.Crack.A > 0.9*in.HalfWidth() {
		w = append(w, fmt.Sprintf(
			"crack length %g m is within 10%% of the half plate width %g m",
			in.Crack.A, in.HalfWidth()))
	}

	if ratio := res.SafetyFactor; ratio > 0.8 {
		w = append(w, fmt.Sprintf(
			"safety factor %.3f is above 0.8 and close to the instability threshold",
			ratio))
	}

	return w
}

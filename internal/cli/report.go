package cli

import (
	"fmt"
	"strings"

	"k1c-lefm/internal/fracture"
	"k1c-lefm/internal/material"
)

// RenderKI formats the full report of one assessment.
func RenderKI(res fracture.Result) string {
	in := res.Input
	var b strings.Builder

	b.WriteString("k1c-lefm mode I fracture assessment\n")
	if in.Name != "" {
		fmt.Fprintf(&b, "  case      : %s\n", in.Name)
	}
	fmt.Fprintf(&b, "  crack     : %s (Y = %s)\n", in.Crack.Type.Describe(), formatY(in.GeometryFactor()))
	fmt.Fprintf(&b, "  a         : %s m\n", formatLength(in.Crack.A))
	if in.HasWidth() {
		fmt.Fprintf(&b, "  width 2b  : %s m (b = %s m)\n", formatLength(in.Crack.Width), formatLength(in.HalfWidth()))
	} else {
		b.WriteString("  width 2b  : unbounded\n")
	}
	fmt.Fprintf(&b, "  sigma     : %s MPa\n", formatNum(in.Loading.Sigma))
	fmt.Fprintf(&b, "  KIC       : %s MPa sqrt(m)\n", formatNum(in.KIC))
	if in.PlaneStrainGiven() {
		fmt.Fprintf(&b, "  plane str.: %s\n", res.PlaneStrain.Note)
	} else {
		b.WriteString("  plane str.: not requested\n")
	}

	b.WriteString("  result\n")
	fmt.Fprintf(&b, "    KI           = %s MPa sqrt(m)\n", formatNum(res.KI))
	fmt.Fprintf(&b, "    KI / KIC     = %s\n", formatNum(res.SafetyFactor))
	fmt.Fprintf(&b, "    stability    = %s (KI %s KIC)\n",
		fracture.StabilityState(res.Unstable), comparison(res.Unstable))
	fmt.Fprintf(&b, "    a_c          = %s m\n", formatLength(res.CriticalLength))
	if res.Unstable {
		fmt.Fprintf(&b, "    margin       = +%s %% over KIC\n", formatNum(res.MarginPercent()))
	} else {
		fmt.Fprintf(&b, "    margin       = %s %% below KIC\n", formatNum(-res.MarginPercent()))
	}
	return b.String()
}

// RenderChecks formats the header and the cross-rule report.
func RenderChecks(in material.Input, rep fracture.CheckReport) string {
	var b strings.Builder
	if in.Name != "" {
		fmt.Fprintf(&b, "k1c-lefm cross-rule checks for %q\n", in.Name)
	} else {
		b.WriteString("k1c-lefm cross-rule checks\n")
	}
	fmt.Fprintf(&b, "  base: %s crack, a = %s m, sigma = %s MPa, KIC = %s MPa sqrt(m), Y = %s\n",
		in.Crack.Type, formatLength(in.Crack.A), formatNum(in.Loading.Sigma),
		formatNum(in.KIC), formatY(in.GeometryFactor()))
	b.WriteString(fracture.RenderCheckReport(rep))
	return b.String()
}

func comparison(unstable bool) string {
	if unstable {
		return ">="
	}
	return "<"
}

func formatY(y float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", y), "0"), ".")
}

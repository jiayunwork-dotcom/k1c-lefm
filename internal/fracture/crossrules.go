package fracture

import (
	"fmt"
	"strings"

	"k1c-lefm/internal/material"
)

// CheckTolerance is the relative tolerance used by the cross-rule self
// checks and by ApproxEqual.
const CheckTolerance = 1e-9

// CheckItem is one assertion produced by the cross-rule checks.
type CheckItem struct {
	Name   string
	Detail string
	OK     bool
	Got    string
	Want   string
}

// CheckReport collects the assertions of a cross-rule run.
type CheckReport struct {
	Items  []CheckItem
	Passed int
	Total  int
}

// AllPass reports whether every assertion passed.
func (r CheckReport) AllPass() bool {
	return r.Passed == r.Total && r.Total > 0
}

// Add appends an item and updates the counters.
func (r *CheckReport) Add(item CheckItem) {
	r.Items = append(r.Items, item)
	r.Total++
	if item.OK {
		r.Passed++
	}
}

// RunCrossChecks evaluates the scaling laws of the mode I assessment
// against a validated base input:
//
//   - a x 4 doubles KI and leaves a_c unchanged;
//   - sigma x 2 doubles KI and quarters a_c;
//   - moving Y from 1 to 1.12 scales KI by 1.12;
//   - sigma = 0 gives KI = 0 and a stable verdict;
//   - at the critical length KI reaches KIC and the crack is unstable.
//
// Every assertion compares expected against computed numbers, so the
// checks fail loudly when a formula drifts.
func RunCrossChecks(in material.Input) (CheckReport, error) {
	var rep CheckReport
	if err := material.Validate(in); err != nil {
		return rep, err
	}
	startCrossSession()
	defer endCrossSession()
	base := sessionCompute(in)

	rep.Add(crackQuadrupleCheck(in, base))
	rep.Add(criticalInvariantCheck(in, base))
	rep.Add(stressDoubleCheck(in, base))
	rep.Add(geometryFactorCheck(in, base))
	rep.Add(zeroStressCheck(in))
	rep.Add(criticalLengthThresholdCheck(in))
	return rep, nil
}

func crackQuadrupleCheck(in material.Input, base Result) CheckItem {
	quad := sessionCompute(WithCrackLength(in, in.Crack.A*4))
	got := quad.KI
	want := 2 * base.KI
	return CheckItem{
		Name:   "crack length x4 doubles KI",
		Detail: "KI(4a) must equal 2*KI(a)",
		OK:     ApproxEqual(got, want),
		Got:    fmt.Sprintf("KI(4a) = %g", got),
		Want:   fmt.Sprintf("2*KI(a) = %g", want),
	}
}

func criticalInvariantCheck(in material.Input, base Result) CheckItem {
	quad := sessionCompute(WithCrackLength(in, in.Crack.A*4))
	got := quad.CriticalLength
	want := base.CriticalLength
	return CheckItem{
		Name:   "critical length does not move with crack length",
		Detail: "a_c depends on sigma and KIC only",
		OK:     ApproxEqual(got, want),
		Got:    fmt.Sprintf("a_c(4a) = %g m", got),
		Want:   fmt.Sprintf("a_c(a) = %g m", want),
	}
}

func stressDoubleCheck(in material.Input, base Result) CheckItem {
	dbl := sessionCompute(WithStress(in, in.Loading.Sigma*2))
	kiOK := ApproxEqual(dbl.KI, 2*base.KI)
	acOK := ApproxEqual(dbl.CriticalLength, base.CriticalLength/4)
	return CheckItem{
		Name:   "stress x2 doubles KI and quarters a_c",
		Detail: "KI ~ sigma and a_c ~ 1/sigma^2",
		OK:     kiOK && acOK,
		Got: fmt.Sprintf("KI(2sigma) = %g, a_c(2sigma) = %g m",
			dbl.KI, dbl.CriticalLength),
		Want: fmt.Sprintf("2*KI(sigma) = %g, a_c(sigma)/4 = %g m",
			2*base.KI, base.CriticalLength/4),
	}
}

func geometryFactorCheck(in material.Input, base Result) CheckItem {
	if base.Input.GeometryFactor() == material.CenterCrackDefaultY() {
		edge := sessionCompute(WithCrackType(in, material.EdgeCrack))
		got := edge.KI
		want := 1.12 * base.KI
		return CheckItem{
			Name:   "edge crack Y=1.12 scales KI",
			Detail: "changing Y from 1 to 1.12 scales KI by 1.12",
			OK:     ApproxEqual(got, want),
			Got:    fmt.Sprintf("KI(Y=1.12) = %g", got),
			Want:   fmt.Sprintf("1.12*KI(Y=1) = %g", want),
		}
	}
	scaled := sessionCompute(WithGeometryFactor(in, base.Input.GeometryFactor()*1.12))
	got := scaled.KI
	want := 1.12 * base.KI
	return CheckItem{
		Name:   "geometry factor scales KI linearly",
		Detail: "KI is proportional to Y",
		OK:     ApproxEqual(got, want),
		Got:    fmt.Sprintf("KI(Y*1.12) = %g", got),
		Want:   fmt.Sprintf("1.12*KI(Y) = %g", want),
	}
}

func zeroStressCheck(in material.Input) CheckItem {
	ki := StressIntensity(in.GeometryFactor(), 0, in.Crack.A)
	return CheckItem{
		Name:   "sigma=0 gives KI=0 and no instability",
		Detail: "KI = Y*0*sqrt(pi*a) = 0, IsUnstable(0, KIC) is false",
		OK:     ki == 0 && !IsUnstable(ki, in.KIC),
		Got:    fmt.Sprintf("KI = %g, unstable = %v", ki, IsUnstable(ki, in.KIC)),
		Want:   "KI = 0, unstable = false",
	}
}

func criticalLengthThresholdCheck(in material.Input) CheckItem {
	ac := CriticalLengthOf(in)
	atCritical := sessionCompute(WithCrackLength(in, ac))
	kiAtCritical := atCritical.KI
	ok := ApproxEqual(kiAtCritical, in.KIC) && atCritical.Unstable
	return CheckItem{
		Name:   "at a = a_c, KI reaches KIC and the crack is unstable",
		Detail: "KI(a_c) = KIC and IsUnstable(KIC, KIC) is true",
		OK:     ok,
		Got:    fmt.Sprintf("KI(a_c) = %g, unstable = %v", kiAtCritical, atCritical.Unstable),
		Want:   fmt.Sprintf("KIC = %g, unstable = true", in.KIC),
	}
}

// RenderCheckReport formats the cross-rule report for the CLI.
func RenderCheckReport(rep CheckReport) string {
	var b strings.Builder
	for _, item := range rep.Items {
		mark := "PASS"
		if !item.OK {
			mark = "FAIL"
		}
		fmt.Fprintf(&b, "  [%s] %s\n", mark, item.Name)
		fmt.Fprintf(&b, "        %s\n", item.Detail)
		fmt.Fprintf(&b, "        got  %s\n", item.Got)
		fmt.Fprintf(&b, "        want %s\n", item.Want)
	}
	fmt.Fprintf(&b, "  result: %d/%d checks passed\n", rep.Passed, rep.Total)
	return b.String()
}

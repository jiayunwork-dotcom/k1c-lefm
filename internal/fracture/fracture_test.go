package fracture

import (
	"errors"
	"math"
	"testing"

	"k1c-lefm/internal/material"
)

func centerInput() material.Input {
	return material.Input{
		Crack:   material.Crack{Type: material.CenterCrack, A: 0.01, Width: 0.2, Y: 1.0},
		Loading: material.Loading{Sigma: 200},
		KIC:     50,
	}
}

// TestCenterCrackMatchesSigmaSqrtPiA pins the centre crack to the bare
// formula: with Y = 1 the stress intensity factor must equal
// sigma*sqrt(pi*a), not sigma*sqrt(a) or sigma*a.
func TestCenterCrackMatchesSigmaSqrtPiA(t *testing.T) {
	in := centerInput()
	res, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	want := 200 * math.Sqrt(math.Pi*0.01)
	if math.Abs(res.KI-want) > 1e-9 {
		t.Errorf("KI = %g, want sigma*sqrt(pi*a) = %g", res.KI, want)
	}
}

// TestQuadrupleCrackLengthDoublesKI checks the pinned scaling a x 4
// implies KI x 2 while the critical length stays put.
func TestQuadrupleCrackLengthDoublesKI(t *testing.T) {
	in := centerInput()
	base, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate base: %v", err)
	}
	quad, err := Evaluate(WithCrackLength(in, in.Crack.A*4))
	if err != nil {
		t.Fatalf("Evaluate 4a: %v", err)
	}
	if math.Abs(quad.KI-2*base.KI) > 1e-9 {
		t.Errorf("KI(4a) = %g, want 2*KI(a) = %g", quad.KI, 2*base.KI)
	}
	if math.Abs(quad.CriticalLength-base.CriticalLength) > 1e-12 {
		t.Errorf("a_c(4a) = %g, want a_c(a) = %g", quad.CriticalLength, base.CriticalLength)
	}
}

// TestDoubleStressDoublesKI checks that doubling the remote stress
// doubles KI and quarters the critical length.
func TestDoubleStressDoublesKI(t *testing.T) {
	in := centerInput()
	base, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate base: %v", err)
	}
	dbl, err := Evaluate(WithStress(in, in.Loading.Sigma*2))
	if err != nil {
		t.Fatalf("Evaluate 2sigma: %v", err)
	}
	if math.Abs(dbl.KI-2*base.KI) > 1e-9 {
		t.Errorf("KI(2sigma) = %g, want 2*KI(sigma) = %g", dbl.KI, 2*base.KI)
	}
	if math.Abs(dbl.CriticalLength-base.CriticalLength/4) > 1e-12 {
		t.Errorf("a_c(2sigma) = %g, want a_c(sigma)/4 = %g", dbl.CriticalLength, base.CriticalLength/4)
	}
}

// TestGeometryFactorScaling checks that switching the crack from center
// (Y = 1) to edge (Y = 1.12) scales KI by the ratio of the geometry
// factors.
func TestGeometryFactorScaling(t *testing.T) {
	center := centerInput()
	base, err := Evaluate(center)
	if err != nil {
		t.Fatalf("Evaluate center: %v", err)
	}
	edge, err := Evaluate(WithCrackType(center, material.EdgeCrack))
	if err != nil {
		t.Fatalf("Evaluate edge: %v", err)
	}
	if math.Abs(edge.KI-1.12*base.KI) > 1e-9 {
		t.Errorf("KI(edge) = %g, want 1.12*KI(center) = %g", edge.KI, 1.12*base.KI)
	}
}

// TestZeroStressYieldsZeroKI checks the zero-stress limit: KI = 0 and
// no instability is reported.
func TestZeroStressYieldsZeroKI(t *testing.T) {
	in := centerInput()
	ki := StressIntensity(in.GeometryFactor(), 0, in.Crack.A)
	if ki != 0 {
		t.Errorf("KI at zero stress = %g, want 0", ki)
	}
	if IsUnstable(ki, in.KIC) {
		t.Error("IsUnstable(0, KIC) = true, want false")
	}
}

// TestCriticalLengthFormula pins the closed form
// a_c = (1/pi) * (KIC / (Y*sigma))^2.
func TestCriticalLengthFormula(t *testing.T) {
	got := CriticalLength(50, 1.0, 200)
	want := (1 / math.Pi) * (50.0 / 200.0) * (50.0 / 200.0)
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("a_c = %g, want (1/pi)(KIC/(Y sigma))^2 = %g", got, want)
	}
}

// TestCriticalLengthInverseSquare checks that the critical length is
// proportional to the inverse square of the stress: doubling sigma
// quarters a_c and halving sigma quadruples it. This is the surface
// that breaks when the square term of the formula is lost.
func TestCriticalLengthInverseSquare(t *testing.T) {
	in := centerInput()
	base := CriticalLengthOf(in)
	dbl := CriticalLengthOf(WithStress(in, in.Loading.Sigma*2))
	want := base / 4
	if math.Abs(dbl-want) > 1e-12 {
		t.Errorf("a_c(2sigma) = %g, want a_c(sigma)/4 = %g", dbl, want)
	}
	half := CriticalLengthOf(WithStress(in, in.Loading.Sigma/2))
	if math.Abs(half-4*base) > 1e-12 {
		t.Errorf("a_c(sigma/2) = %g, want 4*a_c(sigma) = %g", half, 4*base)
	}
}

// TestStabilityThreshold checks the KI >= KIC instability verdict: at
// the critical length the factor reaches exactly 1, slightly below it
// the crack is stable and beyond it unstable.
func TestStabilityThreshold(t *testing.T) {
	in := centerInput()
	ac := CriticalLengthOf(in)

	at := WithCrackLength(in, ac)
	res, err := Evaluate(at)
	if err != nil {
		t.Fatalf("Evaluate at a_c: %v", err)
	}
	if !res.Unstable {
		t.Error("crack at a_c reported stable, want unstable")
	}
	if math.Abs(res.KI-in.KIC) > 1e-9 {
		t.Errorf("KI(a_c) = %g, want KIC = %g", res.KI, in.KIC)
	}

	below := WithCrackLength(in, ac*0.9)
	res2, err := Evaluate(below)
	if err != nil {
		t.Fatalf("Evaluate below a_c: %v", err)
	}
	if res2.Unstable {
		t.Error("crack at 0.9*a_c reported unstable, want stable")
	}

	above := WithCrackLength(in, ac*1.1)
	res3, err := Evaluate(above)
	if err != nil {
		t.Fatalf("Evaluate above a_c: %v", err)
	}
	if !res3.Unstable {
		t.Error("crack at 1.1*a_c reported stable, want unstable")
	}
}

// TestSafetyFactorRatio checks the safety factor KI/KIC and that the
// base example stays below 1.
func TestSafetyFactorRatio(t *testing.T) {
	in := centerInput()
	res, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	want := res.KI / in.KIC
	if math.Abs(res.SafetyFactor-want) > 1e-12 {
		t.Errorf("safety factor = %g, want KI/KIC = %g", res.SafetyFactor, want)
	}
	if res.SafetyFactor >= 1 {
		t.Errorf("safety factor = %g, want < 1 for the base example", res.SafetyFactor)
	}
}

// TestEvaluateRejectsInvalidInput checks that the solver refuses
// non-positive stress and negative crack lengths instead of returning a
// meaningless number.
func TestEvaluateRejectsInvalidInput(t *testing.T) {
	in := centerInput()
	in.Loading.Sigma = 0
	if _, err := Evaluate(in); err == nil {
		t.Error("Evaluate accepted sigma = 0, want error")
	}
	in = centerInput()
	in.Crack.A = -1
	if _, err := Evaluate(in); err == nil {
		t.Error("Evaluate accepted a = -1, want error")
	}
}

// TestCrossChecksAllPass runs the full cross-rule self check on the
// base example and requires every assertion to pass.
func TestCrossChecksAllPass(t *testing.T) {
	in := centerInput()
	rep, err := RunCrossChecks(in)
	if err != nil {
		t.Fatalf("RunCrossChecks: %v", err)
	}
	if !rep.AllPass() {
		t.Errorf("cross checks not all pass: %d/%d", rep.Passed, rep.Total)
	}
	for _, item := range rep.Items {
		if !item.OK {
			t.Errorf("check %q failed: got %s, want %s", item.Name, item.Got, item.Want)
		}
	}
}

// TestCriticalLengthZeroStressUndefined checks that the critical length
// is unbounded at zero stress.
func TestCriticalLengthZeroStressUndefined(t *testing.T) {
	ac := CriticalLength(50, 1.0, 0)
	if !math.IsInf(ac, 1) {
		t.Errorf("a_c at zero stress = %g, want +Inf", ac)
	}
}

// TestRunCrossChecksRejectsBadBase checks that the cross-rule runner
// refuses an invalid base input.
func TestRunCrossChecksRejectsBadBase(t *testing.T) {
	in := centerInput()
	in.Loading.Sigma = -1
	if _, err := RunCrossChecks(in); err == nil {
		t.Error("RunCrossChecks accepted sigma = -1, want error")
	}
}

// TestErrorSentinel checks that solver errors are comparable through
// errors.Is.
func TestErrorSentinel(t *testing.T) {
	if !errors.Is(ErrInvalidResult, ErrInvalidResult) {
		t.Error("ErrInvalidResult not self-identical")
	}
}

// TestScanLengths checks the crack length scan: the first sample must
// match the assessment KI and samples beyond a_c must be flagged
// unstable.
func TestScanLengths(t *testing.T) {
	in := centerInput()
	base, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	points, err := ScanLengths(in, in.Crack.A, 2*base.CriticalLength, 9)
	if err != nil {
		t.Fatalf("ScanLengths: %v", err)
	}
	if len(points) != 9 {
		t.Fatalf("scan produced %d points, want 9", len(points))
	}
	if math.Abs(points[0].KI-base.KI) > 1e-9 {
		t.Errorf("first sample KI = %g, want assessment KI = %g", points[0].KI, base.KI)
	}
	sawUnstable := false
	for i, p := range points {
		want := p.Length >= base.CriticalLength
		if p.Unstable != want {
			t.Errorf("sample %d at a=%g: unstable = %v, want %v", i, p.Length, p.Unstable, want)
		}
		if p.Unstable {
			sawUnstable = true
		}
	}
	if !sawUnstable {
		t.Error("scan found no unstable sample, want at least one beyond a_c")
	}
}

// TestScanLengthsRejectsBadArguments checks the scan argument rules.
func TestScanLengthsRejectsBadArguments(t *testing.T) {
	in := centerInput()
	if _, err := ScanLengths(in, 0.01, 0.1, 1); err == nil {
		t.Error("ScanLengths accepted steps = 1, want error")
	}
	if _, err := ScanLengths(in, 0.1, 0.01, 5); err == nil {
		t.Error("ScanLengths accepted stop < start, want error")
	}
	if _, err := ScanLengths(in, -1, 0.1, 5); err == nil {
		t.Error("ScanLengths accepted negative start, want error")
	}
}

// TestStableRange checks that the largest safe crack length for a given
// margin is margin^2 * a_c.
func TestStableRange(t *testing.T) {
	in := centerInput()
	ac := CriticalLengthOf(in)
	full, err := StableRange(in, 1.0)
	if err != nil {
		t.Fatalf("StableRange(1.0): %v", err)
	}
	if math.Abs(full-ac) > 1e-12 {
		t.Errorf("StableRange(1.0) = %g, want a_c = %g", full, ac)
	}
	eight, err := StableRange(in, 0.8)
	if err != nil {
		t.Fatalf("StableRange(0.8): %v", err)
	}
	if math.Abs(eight-0.64*ac) > 1e-12 {
		t.Errorf("StableRange(0.8) = %g, want 0.64*a_c = %g", eight, 0.64*ac)
	}
	if _, err := StableRange(in, 0); err == nil {
		t.Error("StableRange(0): no error, want error")
	}
	if _, err := StableRange(in, 1.5); err == nil {
		t.Error("StableRange(1.5): no error, want error")
	}
}

// TestSensitivities checks the analytic partial derivatives of KI
// against a central-difference estimate.
func TestSensitivities(t *testing.T) {
	in := centerInput()
	s := Sensitivities(in)
	if s.Da <= 0 || s.DSigma <= 0 || s.DY <= 0 {
		t.Errorf("sensitivities not positive: %+v", s)
	}
	h := 1e-7
	num := NumericDa(in, h)
	rel := math.Abs(s.Da-num) / math.Max(math.Abs(num), 1e-300)
	if rel > 1e-6 {
		t.Errorf("dKI/da = %g, numeric = %g (rel %g)", s.Da, num, rel)
	}
}

// TestWarnings checks that borderline assessments produce advisory
// warnings while a nominal one stays quiet.
func TestWarnings(t *testing.T) {
	in := centerInput()
	in.PlaneStrain = material.PlaneStrain{Thickness: 0.012, SigmaYS: 400}
	res, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	w := Warnings(in, res)
	if len(w) == 0 {
		t.Error("Warnings: no warnings for a thin plate, want at least one")
	}

	quiet := centerInput()
	res2, err := Evaluate(quiet)
	if err != nil {
		t.Fatalf("Evaluate quiet: %v", err)
	}
	w2 := Warnings(quiet, res2)
	for _, item := range w2 {
		t.Errorf("Warnings on nominal case produced %q, want none", item)
	}
}

// TestCompareResults checks that the comparison reports the KI change
// and the stability switch when the stress is doubled past the
// threshold.
func TestCompareResults(t *testing.T) {
	base := centerInput()
	over := WithStress(base, 1000)
	ra, rb, d, err := Compare(base, over)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if d.KIChange <= 0 {
		t.Errorf("KI change = %g, want positive", d.KIChange)
	}
	if !rb.Unstable {
		t.Error("overloaded case reported stable, want unstable")
	}
	if !d.StabilityChanged {
		t.Error("stability change = false, want true")
	}
	if math.Abs(d.SafetyFactorTo-ra.SafetyFactor*5) > 1e-9 {
		t.Errorf("safety factor after 5x stress = %g, want 5x base = %g",
			d.SafetyFactorTo, ra.SafetyFactor*5)
	}
}

// TestClassifyMargin checks the margin level bands.
func TestClassifyMargin(t *testing.T) {
	base := centerInput()
	res, err := Evaluate(base)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if lvl := ClassifyMargin(res); lvl != MarginSafe {
		t.Errorf("base margin = %v, want MarginSafe", lvl)
	}

	near := WithStress(base, 260)
	resNear, err := Evaluate(near)
	if err != nil {
		t.Fatalf("Evaluate near: %v", err)
	}
	if lvl := ClassifyMargin(resNear); lvl != MarginNear {
		t.Errorf("near margin = %v, want MarginNear", lvl)
	}

	over := WithStress(base, 300)
	resOver, err := Evaluate(over)
	if err != nil {
		t.Fatalf("Evaluate over: %v", err)
	}
	if lvl := ClassifyMargin(resOver); lvl != MarginUnstable {
		t.Errorf("over margin = %v, want MarginUnstable", lvl)
	}
}

// TestAllowedStress checks the design inversion: at target safety
// factor 1 the allowed stress is KIC/(Y*sqrt(pi*a)).
func TestAllowedStress(t *testing.T) {
	in := centerInput()
	allowed, err := AllowedStress(in, 1.0)
	if err != nil {
		t.Fatalf("AllowedStress(1.0): %v", err)
	}
	want := in.KIC / (in.GeometryFactor() * math.Sqrt(math.Pi*in.Crack.A))
	if math.Abs(allowed-want) > 1e-9 {
		t.Errorf("allowed stress = %g, want KIC/(Y sqrt(pi a)) = %g", allowed, want)
	}
	half, err := AllowedStress(in, 2.0)
	if err != nil {
		t.Fatalf("AllowedStress(2.0): %v", err)
	}
	if math.Abs(half-want/2) > 1e-9 {
		t.Errorf("allowed stress at n=2 = %g, want %g", half, want/2)
	}
	if _, err := AllowedStress(in, 0); err == nil {
		t.Error("AllowedStress(0): no error, want error")
	}
}

// TestRequiredToughness checks the required toughness is n times the
// current KI.
func TestRequiredToughness(t *testing.T) {
	in := centerInput()
	res, err := Evaluate(in)
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	req, err := RequiredToughness(in, 1.5)
	if err != nil {
		t.Fatalf("RequiredToughness(1.5): %v", err)
	}
	if math.Abs(req-1.5*res.KI) > 1e-9 {
		t.Errorf("required KIC = %g, want 1.5*KI = %g", req, 1.5*res.KI)
	}
}

// TestVerifyResult checks the numeric cross-check of the KI derivative
// passes on a valid input and rejects an invalid one.
func TestVerifyResult(t *testing.T) {
	in := centerInput()
	if err := VerifyResult(in); err != nil {
		t.Errorf("VerifyResult: %v", err)
	}
	bad := centerInput()
	bad.Crack.Y = -1
	if err := VerifyResult(bad); err == nil {
		t.Error("VerifyResult accepted negative Y, want error")
	}
}

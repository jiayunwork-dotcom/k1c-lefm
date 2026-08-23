package material

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func validInput() Input {
	return Input{
		Crack:   Crack{Type: CenterCrack, A: 0.01, Width: 0.2, Y: 1.0},
		Loading: Loading{Sigma: 200},
		KIC:     50,
	}
}

// TestParseCenterCrackInput checks that a full assessment JSON decodes
// into the expected model and that the geometry factor defaults to 1.0
// for a center crack.
func TestParseCenterCrackInput(t *testing.T) {
	data := []byte(`{
		"name": "center crack",
		"crack": {"type": "center", "a": 0.01, "width": 0.2},
		"loading": {"sigma": 200.0},
		"kic": 50.0,
		"plane_strain": {"thickness": 0.012, "sigma_ys": 400.0}
	}`)
	in, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if in.Name != "center crack" {
		t.Errorf("name = %q, want %q", in.Name, "center crack")
	}
	if in.Crack.Type != CenterCrack {
		t.Errorf("type = %q, want %q", in.Crack.Type, CenterCrack)
	}
	if in.Crack.A != 0.01 {
		t.Errorf("a = %g, want 0.01", in.Crack.A)
	}
	if in.Crack.Width != 0.2 {
		t.Errorf("width = %g, want 0.2", in.Crack.Width)
	}
	if in.Loading.Sigma != 200 {
		t.Errorf("sigma = %g, want 200", in.Loading.Sigma)
	}
	if in.KIC != 50 {
		t.Errorf("kic = %g, want 50", in.KIC)
	}
	if in.PlaneStrain.Thickness != 0.012 {
		t.Errorf("thickness = %g, want 0.012", in.PlaneStrain.Thickness)
	}
	if y := in.GeometryFactor(); y != 1.0 {
		t.Errorf("default geometry factor = %g, want 1.0", y)
	}
}

// TestRejectUnknownField verifies that unknown keys anywhere in the
// document fail loudly instead of being ignored.
func TestRejectUnknownField(t *testing.T) {
	cases := []string{
		`{"crack":{"type":"center","a":0.01},"loading":{"sigma":10},"kic":30,"extra":1}`,
		`{"crack":{"type":"center","a":0.01,"surf":1},"loading":{"sigma":10},"kic":30}`,
		`{"crack":{"type":"center","a":0.01},"loading":{"sigma":10,"mode":"I"},"kic":30}`,
		`{"crack":{"type":"center","a":0.01},"loading":{"sigma":10},"kic":30,"plane_strain":{"t":1}}`,
	}
	for i, data := range cases {
		_, err := Parse([]byte(data))
		if err == nil {
			t.Errorf("case %d: Parse accepted unknown field, want error", i)
		} else if !strings.Contains(err.Error(), "unknown field") {
			t.Errorf("case %d: err = %v, want mention of unknown field", i, err)
		}
	}
}

// TestRejectMissingRequiredFields checks that every required key must
// be present and maps to its specific sentinel error.
func TestRejectMissingRequiredFields(t *testing.T) {
	cases := []struct {
		name string
		data string
		want error
	}{
		{"no crack", `{"loading":{"sigma":10},"kic":30}`, ErrMissingCrack},
		{"no loading", `{"crack":{"type":"center","a":0.01},"kic":30}`, ErrMissingLoading},
		{"no kic", `{"crack":{"type":"center","a":0.01},"loading":{"sigma":10}}`, ErrMissingKIC},
		{"no type", `{"crack":{"a":0.01},"loading":{"sigma":10},"kic":30}`, ErrMissingCrackType},
		{"no a", `{"crack":{"type":"center"},"loading":{"sigma":10},"kic":30}`, ErrMissingCrackLength},
		{"no sigma", `{"crack":{"type":"center","a":0.01},"loading":{},"kic":30}`, ErrMissingStress},
	}
	for _, c := range cases {
		_, err := Parse([]byte(c.data))
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
}

// TestParseEmptyOrNonJSON checks that an empty file and a non-JSON file
// are rejected.
func TestParseEmptyOrNonJSON(t *testing.T) {
	if _, err := Parse(nil); !errors.Is(err, ErrNoData) {
		t.Errorf("Parse(nil): err = %v, want ErrNoData", err)
	}
	if _, err := Parse([]byte("   ")); !errors.Is(err, ErrNoData) {
		t.Errorf("Parse(blank): err = %v, want ErrNoData", err)
	}
	if _, err := Parse([]byte("not json")); err == nil {
		t.Error("Parse(non-json): no error, want error")
	}
}

// TestValidateZeroCrackLength checks that a crack length of zero is
// rejected before any stress intensity is produced.
func TestValidateZeroCrackLength(t *testing.T) {
	in := validInput()
	in.Crack.A = 0
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate accepted a = 0, want error")
	}
	var fe *FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("Validate: err = %v, want FieldError", err)
	}
	if fe.Field != "crack.a" {
		t.Errorf("field = %q, want %q", fe.Field, "crack.a")
	}
}

// TestValidateNegativeStress checks that a negative remote stress is
// rejected.
func TestValidateNegativeStress(t *testing.T) {
	in := validInput()
	in.Loading.Sigma = -5
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate accepted sigma = -5, want error")
	}
	var fe *FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("Validate: err = %v, want FieldError", err)
	}
	if fe.Field != "loading.sigma" {
		t.Errorf("field = %q, want %q", fe.Field, "loading.sigma")
	}
}

// TestValidateZeroGeometryFactor checks that a geometry factor of zero
// is rejected even though an omitted y field falls back to the type
// default.
func TestValidateZeroGeometryFactor(t *testing.T) {
	in := validInput()
	in.Crack.Y = 0
	err := Validate(in)
	if err == nil {
		t.Fatal("Validate accepted Y = 0, want error")
	}
	var fe *FieldError
	if !errors.As(err, &fe) {
		t.Fatalf("Validate: err = %v, want FieldError", err)
	}
	if fe.Field != "crack.y" {
		t.Errorf("field = %q, want %q", fe.Field, "crack.y")
	}
}

// TestValidateZeroToughness checks that a non-positive fracture
// toughness is rejected.
func TestValidateZeroToughness(t *testing.T) {
	in := validInput()
	in.KIC = 0
	if err := Validate(in); err == nil {
		t.Error("Validate accepted KIC = 0, want error")
	}
}

// TestValidateWidthBound checks that a crack length reaching the half
// plate width is rejected.
func TestValidateWidthBound(t *testing.T) {
	in := validInput()
	in.Crack.Width = 0.1 // half width b = 0.05 > a = 0.01, still fine
	if err := Validate(in); err != nil {
		t.Fatalf("Validate with b > a: %v", err)
	}
	in.Crack.Width = 0.02 // b = 0.01 == a, must be rejected
	if err := Validate(in); err == nil {
		t.Error("Validate accepted a >= b, want error")
	}
	in.Crack.Width = 0.01 // b = 0.005 < a
	if err := Validate(in); err == nil {
		t.Error("Validate accepted a > b, want error")
	}
}

// TestGeometryFactorDefaults checks the pinned Y values and the
// rejection of an unknown type.
func TestGeometryFactorDefaults(t *testing.T) {
	if y, err := DefaultGeometryFactor(CenterCrack); err != nil || y != 1.0 {
		t.Errorf("center default Y = %g, err = %v; want 1.0, nil", y, err)
	}
	if y, err := DefaultGeometryFactor(EdgeCrack); err != nil || y != 1.12 {
		t.Errorf("edge default Y = %g, err = %v; want 1.12, nil", y, err)
	}
	if _, err := DefaultGeometryFactor(CrackType("surface")); !errors.Is(err, ErrUnknownCrackType) {
		t.Errorf("unknown type err = %v, want ErrUnknownCrackType", err)
	}
}

// TestParseEdgeCrackExplicitY checks that an explicit y field wins over
// the type default.
func TestParseEdgeCrackExplicitY(t *testing.T) {
	data := []byte(`{"crack":{"type":"edge","a":0.01},"loading":{"sigma":10},"kic":30}`)
	in, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if y := in.GeometryFactor(); y != 1.12 {
		t.Errorf("edge default geometry factor = %g, want 1.12", y)
	}
	data = []byte(`{"crack":{"type":"edge","a":0.01,"y":1.05},"loading":{"sigma":10},"kic":30}`)
	in, err = Parse(data)
	if err != nil {
		t.Fatalf("Parse with explicit y: %v", err)
	}
	if y := in.GeometryFactor(); y != 1.05 {
		t.Errorf("explicit geometry factor = %g, want 1.05", y)
	}
}

// TestPlaneStrainThinWarning checks the ASTM plane strain criterion:
// the minimum thickness is 2.5*(KIC/sigma_ys)^2 and a thin plate is
// flagged without being rejected.
func TestPlaneStrainThinWarning(t *testing.T) {
	in := validInput()
	in.PlaneStrain = PlaneStrain{Thickness: 0.012, SigmaYS: 400}
	chk := CheckPlaneStrain(in)
	want := 2.5 * (50.0 / 400.0) * (50.0 / 400.0)
	if chk.MinThickness != want {
		t.Errorf("min thickness = %g, want %g", chk.MinThickness, want)
	}
	if chk.Compliant {
		t.Errorf("Compliant = true for thickness 0.012 m, want false (min %g)", want)
	}
	if !strings.Contains(chk.Note, "too thin") {
		t.Errorf("note = %q, want mention of too thin", chk.Note)
	}
}

// TestPlaneStrainCompliant checks the criterion on a thick plate.
func TestPlaneStrainCompliant(t *testing.T) {
	in := validInput()
	in.PlaneStrain = PlaneStrain{Thickness: 0.05, SigmaYS: 400}
	chk := CheckPlaneStrain(in)
	if !chk.Compliant {
		t.Errorf("Compliant = false for thickness 0.05 m, want true (min %g)", chk.MinThickness)
	}
}

// TestPlaneStrainPartialData checks that a single datum is not enough
// to judge the criterion and produces an explanatory note.
func TestPlaneStrainPartialData(t *testing.T) {
	in := validInput()
	in.PlaneStrain = PlaneStrain{Thickness: 0.012}
	chk := CheckPlaneStrain(in)
	if chk.Compliant {
		t.Error("Compliant = true with only thickness, want false")
	}
	if !strings.Contains(chk.Note, "sigma_ys") {
		t.Errorf("note = %q, want mention of sigma_ys", chk.Note)
	}
}

// TestExampleCenterCrack checks that the canonical example reproduces
// the values of example/center-crack.json.
func TestExampleCenterCrack(t *testing.T) {
	in := ExampleCenterCrack()
	if in.Crack.Type != CenterCrack {
		t.Errorf("type = %q, want %q", in.Crack.Type, CenterCrack)
	}
	if in.Crack.A != 0.01 {
		t.Errorf("a = %g, want 0.01", in.Crack.A)
	}
	if in.Loading.Sigma != 200 {
		t.Errorf("sigma = %g, want 200", in.Loading.Sigma)
	}
	if in.KIC != 50 {
		t.Errorf("kic = %g, want 50", in.KIC)
	}
	if y := in.GeometryFactor(); y != 1.0 {
		t.Errorf("geometry factor = %g, want 1.0", y)
	}
}

// TestFieldDocs checks the input field reference: every required field
// is present and documented.
func TestFieldDocs(t *testing.T) {
	docs := FieldDocs()
	required := map[string]bool{}
	for _, d := range docs {
		if d.Required {
			required[d.Name] = true
		}
	}
	for _, name := range []string{"crack.type", "crack.a", "loading.sigma", "kic"} {
		if !required[name] {
			t.Errorf("field %s not marked required in FieldDocs", name)
		}
	}
	if !strings.Contains(FieldDocsText(), "loading.sigma") {
		t.Error("FieldDocsText missing loading.sigma")
	}
}

// TestRequiredField checks the lookup helper for the documented fields.
func TestRequiredField(t *testing.T) {
	if !RequiredField("crack.a") {
		t.Error("RequiredField(crack.a) = false, want true")
	}
	if RequiredField("crack.y") {
		t.Error("RequiredField(crack.y) = true, want false")
	}
	if RequiredField("nope") {
		t.Error("RequiredField(unknown) = true, want false")
	}
}

// TestPlateWidthGeometry checks the width helpers on a bounded plate.
func TestPlateWidthGeometry(t *testing.T) {
	in := validInput()
	if got := MinWidthFor(0.01); got != 0.02 {
		t.Errorf("MinWidthFor(0.01) = %g, want 0.02", got)
	}
	if got := CrackHalfWidthRatio(in); math.Abs(got-0.1) > 1e-12 {
		t.Errorf("a/b ratio = %g, want 0.1", got)
	}
	if got := GrowthRoom(in); math.Abs(got-0.09) > 1e-12 {
		t.Errorf("growth room = %g, want 0.09", got)
	}
	if !WidthWellBelowHalf(in, 0.9) {
		t.Error("WidthWellBelowHalf(0.9) = false, want true")
	}
	in.Crack.Width = 0.02
	if WidthWellBelowHalf(in, 0.9) {
		t.Error("WidthWellBelowHalf(0.9) = true for a == b, want false")
	}
	if got := BoundaryMarkup(in); math.Abs(got) > 1e-12 {
		t.Errorf("boundary markup at a == b = %g, want 0", got)
	}
}

// TestUnitConversions checks the SI to internal unit conversions.
func TestUnitConversions(t *testing.T) {
	if got := MPaFromPa(2e6); got != 2 {
		t.Errorf("MPaFromPa(2e6) = %g, want 2", got)
	}
	if got := PaFromMPa(2); got != 2e6 {
		t.Errorf("PaFromMPa(2) = %g, want 2e6", got)
	}
	if got := KICFromPaSqrtM(50e6); got != 50 {
		t.Errorf("KICFromPaSqrtM(50e6) = %g, want 50", got)
	}
	if got := MPaFromKPa(5000); got != 5 {
		t.Errorf("MPaFromKPa(5000) = %g, want 5", got)
	}
	if got := KICFromKPaSqrtM(50000); got != 50 {
		t.Errorf("KICFromKPaSqrtM(50000) = %g, want 50", got)
	}
}

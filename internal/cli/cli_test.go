package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

// TestRunKIPrintsReport checks that the ki subcommand prints the
// assessment numbers and that the reported KI matches
// sigma*sqrt(pi*a) for the center crack fixture.
func TestRunKIPrintsReport(t *testing.T) {
	fixture := writeFixture(t, `{
		"crack": {"type": "center", "a": 0.01, "width": 0.2},
		"loading": {"sigma": 200.0},
		"kic": 50.0
	}`)
	var out bytes.Buffer
	if err := RunKI(&out, []string{fixture}); err != nil {
		t.Fatalf("RunKI: %v", err)
	}
	text := out.String()
	for _, want := range []string{"KI", "KI / KIC", "stability", "a_c", "SAFE"} {
		if !strings.Contains(text, want) {
			t.Errorf("report missing %q; got:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "35.449") {
		t.Errorf("report KI not matching sigma*sqrt(pi*a); got:\n%s", text)
	}
}

// TestRunKIRejectsInvalidInput checks that invalid assessments surface
// as errors from the CLI runner.
func TestRunKIRejectsInvalidInput(t *testing.T) {
	cases := []string{
		`{"crack":{"type":"center","a":0.0},"loading":{"sigma":200},"kic":50}`,
		`{"crack":{"type":"center","a":0.01},"loading":{"sigma":0},"kic":50}`,
		`{"crack":{"type":"center","a":0.01},"loading":{"sigma":200},"kic":0}`,
		`{"crack":{"type":"center","a":0.01,"y":-1},"loading":{"sigma":200},"kic":50}`,
	}
	for i, data := range cases {
		fixture := writeFixture(t, data)
		var out bytes.Buffer
		if err := RunKI(&out, []string{fixture}); err == nil {
			t.Errorf("case %d: RunKI accepted invalid input, want error", i)
		}
	}
}

// TestRunKIMissingFile checks that a missing file path is reported as
// an error rather than silently producing zeroes.
func TestRunKIMissingFile(t *testing.T) {
	var out bytes.Buffer
	missing := filepath.Join(t.TempDir(), "nope.json")
	if err := RunKI(&out, []string{missing}); err == nil {
		t.Error("RunKI with missing file: no error, want error")
	}
}

// TestRunKIMissingArgs checks the argument arity of the ki subcommand.
func TestRunKIMissingArgs(t *testing.T) {
	var out bytes.Buffer
	if err := RunKI(&out, nil); err == nil {
		t.Error("RunKI without args: no error, want usage error")
	}
	if err := RunKI(&out, []string{"a", "b"}); err == nil {
		t.Error("RunKI with two args: no error, want usage error")
	}
}

// TestRunChecksPasses runs the cross-rule self checks and requires all
// assertions to pass.
func TestRunChecksPasses(t *testing.T) {
	fixture := writeFixture(t, `{
		"crack": {"type": "center", "a": 0.01, "width": 0.2},
		"loading": {"sigma": 200.0},
		"kic": 50.0
	}`)
	var out bytes.Buffer
	if err := RunChecks(&out, []string{fixture}); err != nil {
		t.Errorf("RunChecks: %v; output:\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "6/6") {
		t.Errorf("checks report should show 6/6 passed; got:\n%s", out.String())
	}
}

// TestRunPinned checks the one-line pinned output used for scripting.
func TestRunPinned(t *testing.T) {
	fixture := writeFixture(t, `{
		"crack": {"type": "center", "a": 0.01},
		"loading": {"sigma": 200.0},
		"kic": 50.0
	}`)
	var out bytes.Buffer
	if err := RunPinned(&out, []string{fixture}); err != nil {
		t.Fatalf("RunPinned: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "KI=35.449077") {
		t.Errorf("pinned output mismatch:\n%s", text)
	}
	if !strings.Contains(text, "stable=true") {
		t.Errorf("pinned output should be stable:\n%s", text)
	}
}

// TestExitCodeFor checks the mapping from runner errors to process exit
// codes.
func TestExitCodeFor(t *testing.T) {
	if code := ExitCodeFor(nil); code != ExitOK {
		t.Errorf("ExitCodeFor(nil) = %d, want %d", code, ExitOK)
	}
	if code := ExitCodeFor(InvalidArgs("x")); code != ExitUsage {
		t.Errorf("ExitCodeFor(usage) = %d, want %d", code, ExitUsage)
	}
	if code := ExitCodeFor(errors.New("boom")); code != ExitError {
		t.Errorf("ExitCodeFor(err) = %d, want %d", code, ExitError)
	}
}

// TestRunScan checks the scan subcommand output: the table must contain
// the assessment header, the sample rows and the state markers.
func TestRunScan(t *testing.T) {
	fixture := writeFixture(t, `{
		"crack": {"type": "center", "a": 0.01},
		"loading": {"sigma": 200.0},
		"kic": 50.0
	}`)
	var out bytes.Buffer
	if err := RunScan(&out, []string{fixture}); err != nil {
		t.Fatalf("RunScan: %v", err)
	}
	text := out.String()
	for _, want := range []string{"scan", "a (m)", "SAFE", "UNSTABLE", "9 samples"} {
		if !strings.Contains(text, want) {
			t.Errorf("scan report missing %q; got:\n%s", want, text)
		}
	}
}

// TestRunScanRejectsBadInput checks that the scan subcommand refuses an
// invalid assessment.
func TestRunScanRejectsBadInput(t *testing.T) {
	fixture := writeFixture(t, `{"crack":{"type":"center","a":0.01},"loading":{"sigma":-3},"kic":50}`)
	var out bytes.Buffer
	if err := RunScan(&out, []string{fixture}); err == nil {
		t.Error("RunScan accepted negative stress, want error")
	}
}

// TestRunHelp checks that the help subcommand prints the field
// reference and the canonical example.
func TestRunHelp(t *testing.T) {
	var out bytes.Buffer
	if err := RunHelp(&out); err != nil {
		t.Fatalf("RunHelp: %v", err)
	}
	text := out.String()
	for _, want := range []string{"loading.sigma", "center-crack.json", "crack.type"} {
		if !strings.Contains(text, want) {
			t.Errorf("help output missing %q", want)
		}
	}
}

// TestRunCompare checks the compare subcommand: two fixtures with the
// same crack but different stresses must show a stability change.
func TestRunCompare(t *testing.T) {
	a := writeFixture(t, `{
		"name": "case A",
		"crack": {"type": "center", "a": 0.01},
		"loading": {"sigma": 200.0},
		"kic": 50.0
	}`)
	b := writeFixture(t, `{
		"name": "case B",
		"crack": {"type": "center", "a": 0.01},
		"loading": {"sigma": 400.0},
		"kic": 50.0
	}`)
	var out bytes.Buffer
	if err := RunCompare(&out, []string{a, b}); err != nil {
		t.Fatalf("RunCompare: %v", err)
	}
	text := out.String()
	for _, want := range []string{"case A", "case B", "stability", "SAFE -> UNSTABLE"} {
		if !strings.Contains(text, want) {
			t.Errorf("compare output missing %q; got:\n%s", want, text)
		}
	}
}

// TestRunCompareArity checks that the compare subcommand demands two
// files.
func TestRunCompareArity(t *testing.T) {
	var out bytes.Buffer
	if err := RunCompare(&out, []string{"one.json"}); err == nil {
		t.Error("RunCompare with one file: no error, want usage error")
	}
}

// TestRunDesign checks the design subcommand output and its handling of
// a malformed target safety factor.
func TestRunDesign(t *testing.T) {
	fixture := writeFixture(t, `{
		"crack": {"type": "center", "a": 0.01},
		"loading": {"sigma": 200.0},
		"kic": 50.0
	}`)
	var out bytes.Buffer
	if err := RunDesign(&out, []string{fixture, "2"}); err != nil {
		t.Fatalf("RunDesign: %v", err)
	}
	text := out.String()
	for _, want := range []string{"allowed stress", "required KIC", "141.047"} {
		if !strings.Contains(text, want) {
			t.Errorf("design output missing %q; got:\n%s", want, text)
		}
	}
	if err := RunDesign(&out, []string{fixture, "abc"}); err == nil {
		t.Error("RunDesign with non-numeric target: no error, want usage error")
	}
	if err := RunDesign(&out, []string{fixture}); err == nil {
		t.Error("RunDesign with one arg: no error, want usage error")
	}
}

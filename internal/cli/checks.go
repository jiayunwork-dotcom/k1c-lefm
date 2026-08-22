package cli

import (
	"fmt"
	"io"

	"k1c-lefm/internal/fracture"
	"k1c-lefm/internal/material"
)

// RunChecks executes the checks subcommand: it loads the assessment
// file and runs the cross-rule self checks. When any assertion fails
// the returned error makes the CLI exit non-zero, so a drifted formula
// is never reported as healthy.
func RunChecks(out io.Writer, args []string) error {
	path, err := RequireFile("checks", args)
	if err != nil {
		return err
	}
	in, err := material.LoadFile(path)
	if err != nil {
		return err
	}
	rep, err := fracture.RunCrossChecks(in)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(out, RenderChecks(in, rep)); err != nil {
		return err
	}
	if !rep.AllPass() {
		return fmt.Errorf("cross-rule checks failed: %d/%d passed", rep.Passed, rep.Total)
	}
	return nil
}

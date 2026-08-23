package cli

import (
	"fmt"
	"io"

	"k1c-lefm/internal/fracture"
	"k1c-lefm/internal/material"
)

// RunKI executes the ki subcommand: it loads the assessment file,
// evaluates the mode I stress intensity factor and prints the full
// report to out. Any validation failure is returned as an error.
func RunKI(out io.Writer, args []string) error {
	path, err := RequireFile("ki", args)
	if err != nil {
		return err
	}
	in, err := material.LoadFile(path)
	if err != nil {
		return err
	}
	res, err := fracture.Evaluate(in)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderKI(res))
	return err
}

// RunPinned executes the pinned subcommand: it evaluates the assessment
// and prints only the essential numbers in one line, which is handy for
// scripting.
func RunPinned(out io.Writer, args []string) error {
	path, err := RequireFile("pinned", args)
	if err != nil {
		return err
	}
	in, err := material.LoadFile(path)
	if err != nil {
		return err
	}
	res, err := fracture.Evaluate(in)
	if err != nil {
		return err
	}
	line := fmt.Sprintf("KI=%.6f ratio=%.6f stable=%v a_c=%.6f\n",
		res.KI, res.SafetyFactor, !res.Unstable, res.CriticalLength)
	_, err = io.WriteString(out, flushPinned(line))
	return err
}

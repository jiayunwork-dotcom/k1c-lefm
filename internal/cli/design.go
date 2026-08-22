package cli

import (
	"fmt"
	"io"

	"k1c-lefm/internal/fracture"
	"k1c-lefm/internal/material"
)

// RunDesign executes the design subcommand: it loads an assessment and
// a target safety factor, then prints the allowed stress and the
// required toughness for that target.
func RunDesign(out io.Writer, args []string) error {
	if len(args) != 2 {
		return InvalidArgs("design needs <input.json> <target-safety-factor>")
	}
	in, err := material.LoadFile(args[0])
	if err != nil {
		return err
	}
	var n float64
	if _, err := fmt.Sscanf(args[1], "%g", &n); err != nil {
		return InvalidArgs("target safety factor must be a number")
	}
	if err := material.Validate(in); err != nil {
		return err
	}
	allowed, err := fracture.AllowedStress(in, n)
	if err != nil {
		return err
	}
	required, err := fracture.RequiredToughness(in, n)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderDesign(in, n, allowed, required))
	return err
}

// RenderDesign formats the design check report.
func RenderDesign(in material.Input, n, allowed, required float64) string {
	var b stringsBuilder
	writeLine(&b, "k1c-lefm design check for %q", nameOf(in))
	writeLine(&b, "  target safety factor : %s", formatNum(n))
	writeLine(&b, "  allowed stress       : %s MPa", formatNum(allowed))
	writeLine(&b, "  required KIC         : %s MPa sqrt(m)", formatNum(required))
	writeLine(&b, "  current sigma        : %s MPa", formatNum(in.Loading.Sigma))
	return b.String()
}

package cli

import (
	"io"

	"k1c-lefm/internal/fracture"
	"k1c-lefm/internal/material"
)

// RunCompare executes the compare subcommand: it evaluates two
// assessment files and prints how KI, the safety factor, the stability
// verdict and the critical length change between them.
func RunCompare(out io.Writer, args []string) error {
	if len(args) != 2 {
		return InvalidArgs("compare needs exactly two assessment JSON files")
	}
	a, err := material.LoadFile(args[0])
	if err != nil {
		return err
	}
	b, err := material.LoadFile(args[1])
	if err != nil {
		return err
	}
	ra, rb, d, err := fracture.Compare(a, b)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderCompare(ra, rb, d))
	return err
}

// RenderCompare formats the side by side comparison of two results.
func RenderCompare(ra, rb fracture.Result, d fracture.Diff) string {
	var b stringsBuilder
	writeLine(&b, "k1c-lefm comparison")
	writeLine(&b, "  case A    : %s", nameOf(ra.Input))
	writeLine(&b, "  case B    : %s", nameOf(rb.Input))
	writeLine(&b, "  KI        : %s -> %s MPa sqrt(m) (delta %s)",
		formatNum(ra.KI), formatNum(rb.KI), formatNum(d.KIChange))
	writeLine(&b, "  KI / KIC  : %s -> %s",
		formatNum(d.SafetyFactorFrom), formatNum(d.SafetyFactorTo))
	writeLine(&b, "  stability : %s -> %s",
		fracture.StabilityState(ra.Unstable), fracture.StabilityState(rb.Unstable))
	writeLine(&b, "  a_c       : %s m -> %s m",
		formatLength(d.CriticalLengthFrom), formatLength(d.CriticalLengthTo))
	if d.StabilityChanged {
		writeLine(&b, "  note      : the stability verdict changes between the two cases")
	}
	return b.String()
}

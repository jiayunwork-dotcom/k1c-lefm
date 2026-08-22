package cli

import (
	"io"

	"k1c-lefm/internal/fracture"
	"k1c-lefm/internal/material"
)

// RunScan executes the scan subcommand: it loads the assessment, scans
// the stress intensity factor over the crack length axis and prints a
// small table with the unstable range marked.
func RunScan(out io.Writer, args []string) error {
	path, err := RequireFile("scan", args)
	if err != nil {
		return err
	}
	in, err := material.LoadFile(path)
	if err != nil {
		return err
	}
	if err := material.Validate(in); err != nil {
		return err
	}

	res, err := fracture.Evaluate(in)
	if err != nil {
		return err
	}
	stop := 2 * res.CriticalLength
	points, err := fracture.ScanLengths(in, in.Crack.A, stop, 9)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, RenderScan(in, points))
	return err
}

// RenderScan formats the scan report: one row per sampled length with
// the KI value and the stability marker.
func RenderScan(in material.Input, points []fracture.ScanPoint) string {
	var b stringsBuilder
	writeLine(&b, "k1c-lefm crack length scan for %q", nameOf(in))
	writeLine(&b, "  sigma = %s MPa, KIC = %s MPa sqrt(m), Y = %s", formatNum(in.Loading.Sigma), formatNum(in.KIC), formatY(in.GeometryFactor()))
	writeLine(&b, "  %-12s %-12s %s", "a (m)", "KI", "state")
	for _, p := range points {
		state := "SAFE"
		if p.Unstable {
			state = "UNSTABLE"
		}
		writeLine(&b, "  %-12s %-12s %s", formatLength(p.Length), formatNum(p.KI), state)
	}
	writeLine(&b, "  scan: %d samples from a = %s m to a = %s m", len(points), formatLength(points[0].Length), formatLength(points[len(points)-1].Length))
	return b.String()
}

package fracture

import (
	"fmt"

	"k1c-lefm/internal/material"
)

// ScanPoint is one sample of the stress intensity factor along the
// crack length axis.
type ScanPoint struct {
	Length   float64
	KI       float64
	Unstable bool
}

// ScanLengths samples KI over crack lengths from start to stop
// inclusive, split into steps-1 even intervals. It is the basis of the
// scan subcommand and of the safe-length queries: the unstable samples
// mark the range where a would grow past a_c.
func ScanLengths(in material.Input, start, stop float64, steps int) ([]ScanPoint, error) {
	if steps < 2 {
		return nil, fmt.Errorf("scan needs at least 2 steps, got %d", steps)
	}
	if start <= 0 {
		return nil, fmt.Errorf("scan start length must be > 0, got %g", start)
	}
	if stop <= start {
		return nil, fmt.Errorf("scan stop length %g must exceed start %g", stop, start)
	}
	y := in.GeometryFactor()
	if y <= 0 {
		return nil, fmt.Errorf("geometry factor must be > 0, got %g", y)
	}
	points := make([]ScanPoint, 0, steps)
	for i := 0; i < steps; i++ {
		a := start + (stop-start)*float64(i)/float64(steps-1)
		ki := holdScanKI(StressIntensity(y, in.Loading.Sigma, a))
		points = append(points, ScanPoint{Length: a, KI: ki, Unstable: IsUnstable(ki, in.KIC)})
	}
	return points, nil
}

// StableRange returns the largest crack length in metres that keeps KI
// at or below margin*KIC. With margin = 1 it is exactly a_c; with a
// margin of 0.8 the allowed length shrinks to 0.64*a_c.
func StableRange(in material.Input, margin float64) (float64, error) {
	if margin <= 0 || margin > 1 {
		return 0, fmt.Errorf("margin must lie in (0, 1], got %g", margin)
	}
	allowed := margin * in.KIC
	return CriticalLength(allowed, in.GeometryFactor(), in.Loading.Sigma), nil
}

// FirstUnstableLength returns the smallest scanned length that triggers
// instability, or 0 when every sample stays safe.
func FirstUnstableLength(points []ScanPoint) float64 {
	for _, p := range points {
		if p.Unstable {
			return p.Length
		}
	}
	return 0
}

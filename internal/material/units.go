package material

import (
	"math"
	"strconv"
)

// Physical units used across the tool. The stress sigma and the yield
// strength are expressed in megapascals, all lengths in metres, and the
// fracture toughness KIC together with the stress intensity factor KI
// in MPa sqrt(m). Keeping sigma and KIC in the same unit family makes
// the stability comparison KI >= KIC meaningful.
const (
	SigmaUnit  = "MPa"
	LengthUnit = "m"
	KICUnit    = "MPa sqrt(m)"
)

// SqrtPiA returns sqrt(pi * a) for a crack length a in metres. It is
// the square-root term of the mode I stress intensity formula
// KI = Y * sigma * sqrt(pi * a).
func SqrtPiA(a float64) float64 {
	return math.Sqrt(math.Pi * a)
}

// Round returns v rounded to the given number of decimal places. It is
// used when building comparable fixtures and reports.
func Round(v float64, places int) float64 {
	p := math.Pow10(places)
	return math.Round(v*p) / p
}

// trimFloat formats v in decimal notation without trailing zeros. It is
// used to embed measured values into error messages.
func trimFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

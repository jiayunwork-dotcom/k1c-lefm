package fracture

import "math"

// RelativeDifference returns the symmetric relative difference between
// a and b. Two equal values give zero; a value of infinity marks that
// one side is zero while the other is not.
func RelativeDifference(a, b float64) float64 {
	if a == b {
		return 0
	}
	den := math.Max(math.Abs(a), math.Abs(b))
	if den == 0 {
		return math.Inf(1)
	}
	return math.Abs(a-b) / den
}

// RelClose reports whether a and b agree within the given relative
// tolerance.
func RelClose(a, b, tol float64) bool {
	return RelativeDifference(a, b) <= tol
}

// ApproxEqual reports whether two values are close enough to be used in
// an assertion, using the cross-rule tolerance.
func ApproxEqual(a, b float64) bool {
	return RelClose(a, b, CheckTolerance)
}

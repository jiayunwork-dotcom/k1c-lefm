package material

// Geometry helpers for the plate width constraint. The validation rule
// requires a < b, where b = width / 2 is the half plate width; these
// helpers quantify the headroom so borderline plates are visible.

// MinWidthFor returns the smallest plate width 2b that keeps a crack
// of length a strictly below the half width b.
func MinWidthFor(a float64) float64 {
	return 2 * a
}

// CrackHalfWidthRatio returns a/b, the crack length over the half plate
// width. Zero means no width was supplied; values approaching 1 mean
// the plate edge dominates the crack behaviour.
func CrackHalfWidthRatio(in Input) float64 {
	if !in.HasWidth() {
		return 0
	}
	return in.Crack.A / in.HalfWidth()
}

// GrowthRoom returns b - a, the room in metres left before the crack
// reaches the half width. Negative values mean the width bound is
// violated.
func GrowthRoom(in Input) float64 {
	return in.HalfWidth() - in.Crack.A
}

// WidthWellBelowHalf reports whether the crack stays below headroom
// times the half width b. With no width supplied the plate is treated
// as unbounded and the check passes.
func WidthWellBelowHalf(in Input, headroom float64) bool {
	if !in.HasWidth() {
		return true
	}
	return in.Crack.A < headroom*in.HalfWidth()
}

// BoundaryMarkup returns the relative excess of a over the half width b
// as a percentage. Positive values mark a violation.
func BoundaryMarkup(in Input) float64 {
	if !in.HasWidth() {
		return 0
	}
	return (in.Crack.A/in.HalfWidth() - 1) * 100
}

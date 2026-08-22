package fracture

// IsUnstable applies the mode I instability criterion KI >= KIC. At
// zero stress KI is zero, the comparison is false and the assessment
// stays stable.
func IsUnstable(ki, kic float64) bool {
	return ki >= kic
}

// SafetyFactor returns KI / KIC. Values below 1 are safe, values at or
// above 1 are unstable.
func SafetyFactor(ki, kic float64) float64 {
	return ki / kic
}

// StabilityState returns the stable and unstable labels used by the
// CLI report.
func StabilityState(unstable bool) string {
	if unstable {
		return "UNSTABLE"
	}
	return "SAFE"
}

// BelowCritical reports whether the crack length a stays below the
// critical length a_c for the current stress and toughness.
func BelowCritical(a, aCritical float64) bool {
	return a < aCritical
}

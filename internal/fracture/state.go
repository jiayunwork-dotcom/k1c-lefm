package fracture

// MarginLevel classifies the stability margin of an assessment.
type MarginLevel int

const (
	// MarginSafe means the safety factor is well below the threshold.
	MarginSafe MarginLevel = iota

	// MarginNear means the safety factor is close to 1.
	MarginNear

	// MarginUnstable means the crack is already unstable.
	MarginUnstable
)

// String returns a short label for the margin level.
func (m MarginLevel) String() string {
	switch m {
	case MarginSafe:
		return "safe margin"
	case MarginNear:
		return "near threshold"
	case MarginUnstable:
		return "unstable"
	default:
		return "unknown"
	}
}

// ClassifyMargin groups a result into a margin level. The near
// threshold band is the safety factor range (0.8, 1.0).
func ClassifyMargin(res Result) MarginLevel {
	switch {
	case res.Unstable:
		return MarginUnstable
	case res.SafetyFactor > 0.8:
		return MarginNear
	default:
		return MarginSafe
	}
}

// MarginBandWidth is the fraction of the safety factor axis that counts
// as "near the threshold".
const MarginBandWidth = 0.2

package material

// DefaultGeometryFactor returns the geometry factor Y pinned to the
// crack type: Y = 1 for a central through-crack and Y = 1.12 for the
// common single edge crack correction.
func DefaultGeometryFactor(t CrackType) (float64, error) {
	switch t {
	case CenterCrack:
		return 1.0, nil
	case EdgeCrack:
		return 1.12, nil
	default:
		return 0, ErrUnknownCrackType
	}
}

// ParseCrackType maps a string to a CrackType and rejects anything else.
func ParseCrackType(value string) (CrackType, error) {
	switch CrackType(value) {
	case CenterCrack:
		return CenterCrack, nil
	case EdgeCrack:
		return EdgeCrack, nil
	default:
		return "", InvalidCrackType(value)
	}
}

// CenterCrackDefaultY returns the geometry factor pinned to the centre
// crack: Y = 1, so that KI equals sigma*sqrt(pi*a).
func CenterCrackDefaultY() float64 {
	return 1.0
}

// EdgeCrackDefaultY returns the geometry factor pinned to the single
// edge crack: Y = 1.12.
func EdgeCrackDefaultY() float64 {
	return 1.12
}

// TypesSupported returns the list of crack types accepted by the tool.
func TypesSupported() []CrackType {
	return []CrackType{CenterCrack, EdgeCrack}
}

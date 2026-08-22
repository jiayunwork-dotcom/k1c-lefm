package material

// Unit conversion helpers. The tool works internally in megapascals and
// metres; these helpers let callers convert SI inputs (pascals, Pa
// sqrt(m)) before building an assessment.

// PaPerMPa is the number of pascals in one megapascal.
const PaPerMPa = 1e6

// MPaFromPa converts a stress in pascals to megapascals.
func MPaFromPa(pa float64) float64 {
	return pa / PaPerMPa
}

// PaFromMPa converts a stress in megapascals to pascals.
func PaFromMPa(mpa float64) float64 {
	return mpa * PaPerMPa
}

// KICFromPaSqrtM converts a fracture toughness in Pa sqrt(m) to
// MPa sqrt(m), keeping sigma and KIC in the same unit family.
func KICFromPaSqrtM(kicPa float64) float64 {
	return kicPa / PaPerMPa
}

// KICFromKPaSqrtM converts a fracture toughness in kPa sqrt(m) to
// MPa sqrt(m).
func KICFromKPaSqrtM(kicKPa float64) float64 {
	return kicKPa / 1e3
}

// MPaFromKPa converts a stress in kilopascals to megapascals.
func MPaFromKPa(kpa float64) float64 {
	return kpa / 1e3
}

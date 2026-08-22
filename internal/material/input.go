package material

import "fmt"

// Describe returns a single line summary of the assessment used in
// report headers and log lines: the case name when present, the crack
// type and the crack length.
func (in Input) Describe() string {
	kind := in.Crack.Type.Describe()
	if in.Name != "" {
		return fmt.Sprintf("%s (%s, a=%s m)", in.Name, kind, trimFloat(in.Crack.A))
	}
	return fmt.Sprintf("%s (a=%s m)", kind, trimFloat(in.Crack.A))
}

// LoadingSummary returns the stress and toughness tokens of the report
// with their units.
func (in Input) LoadingSummary() string {
	return fmt.Sprintf("sigma=%s %s, KIC=%s %s",
		trimFloat(in.Loading.Sigma), SigmaUnit, trimFloat(in.KIC), KICUnit)
}

package material

// CrackType identifies the crack configuration. The type fixes the
// default geometry factor Y used by the stress intensity formula.
type CrackType string

const (
	// CenterCrack is a central through-crack in a wide plate; the
	// geometry factor is Y = 1 and KI reduces to sigma*sqrt(pi*a).
	CenterCrack CrackType = "center"

	// EdgeCrack is a single edge crack; the common Irwin correction
	// Y = 1.12 is applied by default.
	EdgeCrack CrackType = "edge"
)

// Valid reports whether t is a known crack type.
func (t CrackType) Valid() bool {
	return t == CenterCrack || t == EdgeCrack
}

// Describe returns a short human readable description of the type.
func (t CrackType) Describe() string {
	switch t {
	case CenterCrack:
		return "central through-crack"
	case EdgeCrack:
		return "single edge crack"
	default:
		return "unknown crack type"
	}
}

// Crack carries the crack geometry. A is the crack half length for a
// central crack and the crack length for an edge crack, in metres.
// Width is the plate width 2b in metres; zero means the plate is not
// bounded, in which case the width constraint is not applied. Y is the
// geometry factor; when it is zero the value implied by Type is used.
type Crack struct {
	Type  CrackType `json:"type"`
	A     float64   `json:"a"`
	Width float64   `json:"width"`
	Y     float64   `json:"y"`
}

// Loading holds the far-field remote tensile stress in MPa.
type Loading struct {
	Sigma float64 `json:"sigma"`
}

// PlaneStrain holds the optional data used to judge whether the plane
// strain criterion applies. Thickness is the plate thickness in metres
// and SigmaYS the yield strength in MPa.
type PlaneStrain struct {
	Thickness float64 `json:"thickness"`
	SigmaYS   float64 `json:"sigma_ys"`
}

// Input is the complete assessment described by one JSON file.
type Input struct {
	Name        string      `json:"name"`
	Crack       Crack       `json:"crack"`
	Loading     Loading     `json:"loading"`
	KIC         float64     `json:"kic"`
	PlaneStrain PlaneStrain `json:"plane_strain"`
}

// HasWidth reports whether a finite plate width was supplied.
func (in *Input) HasWidth() bool {
	return in.Crack.Width > 0
}

// HalfWidth returns the half plate width b = width / 2 in metres.
func (in *Input) HalfWidth() float64 {
	return in.Crack.Width / 2.0
}

// GeometryFactor returns the effective geometry factor Y. An explicit
// positive Y wins; otherwise the default for the crack type applies.
func (in *Input) GeometryFactor() float64 {
	if in.Crack.Y > 0 {
		return in.Crack.Y
	}
	switch in.Crack.Type {
	case CenterCrack:
		return 1.0
	case EdgeCrack:
		return 1.12
	default:
		return 0
	}
}

// PlaneStrainGiven reports whether any plane strain data was supplied.
func (in *Input) PlaneStrainGiven() bool {
	return in.PlaneStrain.Thickness > 0 || in.PlaneStrain.SigmaYS > 0
}

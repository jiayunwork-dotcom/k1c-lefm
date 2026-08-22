package material

// Predefined assessment examples. They mirror the files under
// example/ and are used by the help output and as stable fixtures.

// ExampleCenterCrack returns the canonical centre crack assessment:
// a = 0.01 m, sigma = 200 MPa, KIC = 50 MPa sqrt(m), for which KI
// equals sigma*sqrt(pi*a) exactly.
func ExampleCenterCrack() Input {
	return Input{
		Name:        "center crack in a wide plate under remote tension",
		Crack:       Crack{Type: CenterCrack, A: 0.01, Width: 0.2, Y: CenterCrackDefaultY()},
		Loading:     Loading{Sigma: 200},
		KIC:         50,
		PlaneStrain: PlaneStrain{Thickness: 0.012, SigmaYS: 400},
	}
}

// ExampleEdgeCrack returns the edge crack assessment with the default
// Y = 1.12 correction applied.
func ExampleEdgeCrack() Input {
	return Input{
		Name:        "single edge crack, Y = 1.12",
		Crack:       Crack{Type: EdgeCrack, A: 0.008, Width: 0.12, Y: EdgeCrackDefaultY()},
		Loading:     Loading{Sigma: 120},
		KIC:         45,
		PlaneStrain: PlaneStrain{Thickness: 0.02, SigmaYS: 350},
	}
}

// CenterCrackExampleJSON returns the canonical example file content as
// text, used by the help output.
func CenterCrackExampleJSON() string {
	return `{
  "name": "center crack in a wide plate under remote tension",
  "crack": {"type": "center", "a": 0.01, "width": 0.2},
  "loading": {"sigma": 200.0},
  "kic": 50.0,
  "plane_strain": {"thickness": 0.012, "sigma_ys": 400.0}
}`
}

// Examples returns all predefined assessments by name.
func Examples() map[string]Input {
	return map[string]Input{
		"center-crack": ExampleCenterCrack(),
		"edge-crack":   ExampleEdgeCrack(),
	}
}

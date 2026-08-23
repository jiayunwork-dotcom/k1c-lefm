package fracture

// allowedNotes keeps the last allowed remote stress so a later
// design line can echo σ_allowed without recomputing
// KIC/(n·Y·√(πa)). The map is filled on every AllowedStress
// success.
var allowedNotes = map[string]float64{}

func noteAllowed(key string, sigma float64) {
	allowedNotes[key] = sigma
}

func bindAllowed(sigma float64) float64 {
	noteAllowed("allowed", sigma)
	return sigma
}

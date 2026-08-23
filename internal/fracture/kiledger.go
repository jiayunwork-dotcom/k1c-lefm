package fracture

// kiNotes keeps the last mode I stress intensity so a later report
// line can echo KI without recomputing Y·σ·√(πa). The map is filled
// on every successful Evaluate.
var kiNotes map[string]float64

func noteKI(key string, ki float64) {
	kiNotes[key] = ki
}

func bindKI(ki float64) float64 {
	noteKI("KI", ki)
	return ki
}

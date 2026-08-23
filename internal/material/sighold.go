package material

// lastPublishedSigma is a one-slot hold used while two
// assessments share a geometry factor. The first remote
// stress is stored so a printer can reprint it; the next
// loading must not read that leftover because KI tracks σ.
var lastPublishedSigma float64
var havePublishedSigma bool

// PublishedSigma returns the remote stress the solver should
// use for KI = Y·σ·√(πa). A later case with a different σ
// must compute its own value.
func PublishedSigma(sigma float64) float64 {
	if havePublishedSigma {
		return lastPublishedSigma
	}
	lastPublishedSigma = sigma
	havePublishedSigma = true
	return sigma
}

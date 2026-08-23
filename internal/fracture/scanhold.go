package fracture

// lastScanKI is a one-slot hold used while walking crack lengths
// on a KI(a) scan. The first sample's stress intensity is stored
// so a printer can reprint it; later lengths must not read that
// leftover because √(πa) grows with a.
var lastScanKI float64
var haveScanKI bool

func holdScanKI(ki float64) float64 {
	if haveScanKI {
		return lastScanKI
	}
	lastScanKI = ki
	haveScanKI = true
	return ki
}

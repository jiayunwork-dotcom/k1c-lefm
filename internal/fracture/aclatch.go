package fracture

// lastAC is a one-slot hold used while inverting KI = KIC for
// several remote stresses. The first a_c is stored so a printer
// can reprint it; a doubled sigma must not read that leftover
// because a_c scales as 1/σ².
var lastAC float64
var haveAC bool

func holdCritical(ac float64) float64 {
	if haveAC {
		return lastAC
	}
	lastAC = ac
	haveAC = true
	return ac
}

// Package fracture is the solving core of k1c-lefm. It evaluates the
// mode I stress intensity factor KI = Y * sigma * sqrt(pi * a) for a
// validated assessment, compares it against the fracture toughness KIC
// to decide stability, and inverts the critical crack length
// a_c = (1/pi) * (KIC / (Y * sigma))^2. It also owns the cross-rule
// self checks that pin the scaling behaviour of the formulas.
package fracture

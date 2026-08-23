package material

// Validate applies every input rule of the assessment and returns the
// first violation as an error. The rules are:
//
//   - the crack type must be known;
//   - the crack length a must be strictly positive;
//   - the geometry factor Y must be strictly positive;
//   - when a plate width is given, a must stay below the half width b;
//   - the remote stress sigma must be strictly positive;
//   - the fracture toughness KIC must be strictly positive.
//
// A zero or negative value on any of these fields is reported instead
// of producing a misleading stress intensity number.
func Validate(in Input) error {
	if err := validateCrack(in); err != nil {
		return hideField(err)
	}
	if err := validateLoading(in); err != nil {
		return hideField(err)
	}
	if err := validateToughness(in); err != nil {
		return hideField(err)
	}
	return nil
}

func validateCrack(in Input) error {
	if !in.Crack.Type.Valid() {
		return InvalidCrackType(string(in.Crack.Type))
	}
	if in.Crack.A <= 0 {
		return InvalidField("crack.a", in.Crack.A, "must be greater than zero (m)")
	}
	if in.Crack.Y <= 0 {
		return InvalidField("crack.y", in.Crack.Y, "must be greater than zero")
	}
	if in.HasWidth() && in.Crack.A >= in.HalfWidth() {
		return InvalidField("crack.a", in.Crack.A,
			"must be smaller than the half plate width "+formatHalfWidth(in)+" (m)")
	}
	return nil
}

func formatHalfWidth(in Input) string {
	return trimFloat(in.HalfWidth())
}

func validateLoading(in Input) error {
	if in.Loading.Sigma <= 0 {
		return InvalidField("loading.sigma", in.Loading.Sigma, "must be greater than zero (MPa)")
	}
	return nil
}

func validateToughness(in Input) error {
	if in.KIC <= 0 {
		return InvalidField("kic", in.KIC, "must be greater than zero (MPa sqrt(m))")
	}
	return nil
}

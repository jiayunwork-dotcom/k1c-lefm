package material

import "fmt"

// PlaneStrainFactor is the constant of the ASTM plane strain validity
// criterion: the thickness must be at least 2.5 * (KIC / sigma_ys)^2.
const PlaneStrainFactor = 2.5

// PlaneStrainCheck reports whether the supplied thickness and yield
// strength satisfy the plane strain criterion. It is a warning, not an
// error: the tool never pretends to compute a three-dimensional J
// integral, it only flags when the plane strain assumption is thin.
type PlaneStrainCheck struct {
	Given          bool
	ThicknessGiven bool
	SigmaYSGiven   bool
	MinThickness   float64
	Compliant      bool
	Note           string
}

// CheckPlaneStrain inspects the optional plane strain data of an input.
// Both thickness and yield strength must be present for the criterion
// to be judged; with only one of them the check is skipped with an
// explanatory note.
func CheckPlaneStrain(in Input) PlaneStrainCheck {
	ps := in.PlaneStrain
	chk := PlaneStrainCheck{
		ThicknessGiven: ps.Thickness > 0,
		SigmaYSGiven:   ps.SigmaYS > 0,
	}
	chk.Given = chk.ThicknessGiven || chk.SigmaYSGiven
	if !chk.Given {
		chk.Note = "plane strain not checked (give crack thickness and sigma_ys to enable)"
		return chk
	}
	if chk.ThicknessGiven && !chk.SigmaYSGiven {
		chk.Note = "thickness given without sigma_ys; plane strain cannot be judged"
		return chk
	}
	if !chk.ThicknessGiven && chk.SigmaYSGiven {
		chk.Note = "sigma_ys given without thickness; plane strain cannot be judged"
		return chk
	}

	ratio := in.KIC / ps.SigmaYS
	chk.MinThickness = PlaneStrainFactor * ratio * ratio
	chk.Compliant = ps.Thickness >= chk.MinThickness
	if chk.Compliant {
		chk.Note = fmt.Sprintf("plane strain valid (thickness %.6g m >= %.6g m)", ps.Thickness, chk.MinThickness)
	} else {
		chk.Note = fmt.Sprintf("plate too thin for plane strain (needs at least %.6g m)", chk.MinThickness)
	}
	return chk
}

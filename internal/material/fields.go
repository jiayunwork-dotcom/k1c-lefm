package material

import (
	"fmt"
	"strings"
)

// FieldDoc describes one input field of the assessment JSON: its unit,
// whether it is required and the rule it must satisfy.
type FieldDoc struct {
	Name     string
	Unit     string
	Required bool
	Rule     string
}

// FieldDocs returns the documentation of every accepted field.
func FieldDocs() []FieldDoc {
	return []FieldDoc{
		{Name: "crack.type", Unit: "", Required: true, Rule: "\"center\" or \"edge\""},
		{Name: "crack.a", Unit: "m", Required: true, Rule: "crack half length, must be > 0"},
		{Name: "crack.width", Unit: "m", Required: false, Rule: "plate width 2b; a must stay below b"},
		{Name: "crack.y", Unit: "", Required: false, Rule: "geometry factor; default per crack.type"},
		{Name: "loading.sigma", Unit: "MPa", Required: true, Rule: "remote tensile stress, must be > 0"},
		{Name: "kic", Unit: "MPa sqrt(m)", Required: true, Rule: "fracture toughness, must be > 0"},
		{Name: "plane_strain.thickness", Unit: "m", Required: false, Rule: "plate thickness"},
		{Name: "plane_strain.sigma_ys", Unit: "MPa", Required: false, Rule: "yield strength"},
	}
}

// FieldDocsText formats the field documentation as a help block.
func FieldDocsText() string {
	var b strings.Builder
	b.WriteString("input fields:\n")
	for _, d := range FieldDocs() {
		req := "optional"
		if d.Required {
			req = "required"
		}
		if d.Unit != "" {
			fmt.Fprintf(&b, "  %-26s [%s %s] %s\n", d.Name, d.Unit, req, d.Rule)
		} else {
			fmt.Fprintf(&b, "  %-26s [%s] %s\n", d.Name, req, d.Rule)
		}
	}
	return b.String()
}

// RequiredField reports whether the given dotted field path is required.
func RequiredField(name string) bool {
	for _, d := range FieldDocs() {
		if d.Name == name {
			return d.Required
		}
	}
	return false
}

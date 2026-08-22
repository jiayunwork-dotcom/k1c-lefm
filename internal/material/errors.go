package material

import (
	"errors"
	"fmt"
)

// Sentinel errors reported while loading an assessment file. They carry
// enough context for the CLI to print a plain message on stderr without
// a stack trace.
var (
	ErrNoData             = errors.New("input contains no data")
	ErrMissingCrack       = errors.New("missing required field \"crack\"")
	ErrMissingCrackType   = errors.New("missing required field \"crack.type\"")
	ErrMissingCrackLength = errors.New("missing required field \"crack.a\"")
	ErrMissingLoading     = errors.New("missing required field \"loading\"")
	ErrMissingStress      = errors.New("missing required field \"loading.sigma\"")
	ErrMissingKIC         = errors.New("missing required field \"kic\"")
	ErrUnknownCrackType   = errors.New("crack.type must be \"center\" or \"edge\"")
)

// FieldError describes a validation failure on a single input field.
// The Rule holds the violated constraint in plain text, e.g. "must be
// greater than zero (m)".
type FieldError struct {
	Field string
	Value float64
	Rule  string
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("field %s = %g %s", e.Field, e.Value, e.Rule)
}

// InvalidField builds a FieldError for the given value and rule.
func InvalidField(field string, value float64, rule string) error {
	return &FieldError{Field: field, Value: value, Rule: rule}
}

// InvalidCrackType builds the standard error for an unsupported crack
// type value.
func InvalidCrackType(value string) error {
	return fmt.Errorf("crack.type %q is not supported (use %q or %q): %w",
		value, CenterCrack, EdgeCrack, ErrUnknownCrackType)
}

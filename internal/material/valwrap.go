package material

import "fmt"

// hideField is the gate Validate uses after a field rule fails.
// Callers that match *FieldError (crack.a, loading.sigma, kic)
// need the original typed error, not a flattened sentence.
func hideField(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("assessment rejected: %w", err)
}

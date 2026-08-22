package fracture

import "errors"

// Sentinel errors of the solving core.
var (
	// ErrInvalidResult is returned when a result cannot be interpreted,
	// e.g. a non-finite stress intensity factor.
	ErrInvalidResult = errors.New("assessment produced an invalid result")

	// ErrUnboundedCriticalLength is returned when the critical crack
	// length is requested for a zero stress state, where it is infinite.
	ErrUnboundedCriticalLength = errors.New("critical crack length is undefined at zero stress")
)

// IsInvalidResult reports whether err reports an invalid result.
func IsInvalidResult(err error) bool {
	return errors.Is(err, ErrInvalidResult)
}

package cli

import (
	"errors"
	"fmt"

	"k1c-lefm/internal/fracture"
)

// cliError carries a user facing message that main prints on stderr
// without a stack trace.
type cliError struct {
	Op  string
	Msg string
}

func (e *cliError) Error() string {
	return fmt.Sprintf("%s: %s", e.Op, e.Msg)
}

// InvalidArgs builds an error for a malformed command line.
func InvalidArgs(usage string) error {
	return &cliError{Op: "usage", Msg: usage}
}

// SolveMessage maps a solver or loader error to the plain text the CLI
// prints on stderr.
func SolveMessage(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, fracture.ErrInvalidResult):
		return "assessment produced an invalid result"
	default:
		return err.Error()
	}
}

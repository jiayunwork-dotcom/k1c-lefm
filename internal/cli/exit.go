package cli

// Exit codes used by package main.
const (
	// ExitOK marks a successful run.
	ExitOK = 0

	// ExitError marks a failed assessment or a failing cross-rule run.
	ExitError = 1

	// ExitUsage marks a malformed command line.
	ExitUsage = 2
)

// ExitCodeFor maps a runner error to the process exit code. Usage
// errors get their own code so scripts can tell a bad invocation from a
// bad assessment.
func ExitCodeFor(err error) int {
	if err == nil {
		return ExitOK
	}
	if _, ok := err.(*cliError); ok {
		return ExitUsage
	}
	return ExitError
}

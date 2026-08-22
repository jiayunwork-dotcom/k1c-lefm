package cli

import "fmt"

// RequireFile validates that the subcommand received exactly one
// positional argument and returns it as the assessment file path.
func RequireFile(subcommand string, args []string) (string, error) {
	if len(args) != 1 {
		return "", InvalidArgs(fmt.Sprintf("%s needs exactly one assessment JSON file", subcommand))
	}
	if args[0] == "" {
		return "", InvalidArgs(fmt.Sprintf("%s needs a non-empty assessment file path", subcommand))
	}
	return args[0], nil
}

// AtMost returns an error when the subcommand received more than max
// positional arguments.
func AtMost(subcommand string, args []string, max int) error {
	if len(args) > max {
		return InvalidArgs(fmt.Sprintf("%s accepts at most %d arguments, got %d", subcommand, max, len(args)))
	}
	return nil
}

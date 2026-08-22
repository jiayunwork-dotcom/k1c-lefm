package cli

import "fmt"

// formatNum prints a floating point value with six significant
// decimals, which matches the report style of the assessment numbers.
func formatNum(v float64) string {
	return fmt.Sprintf("%.6g", v)
}

// formatLength prints a length in metres with enough precision for
// crack sizes while keeping the report readable.
func formatLength(v float64) string {
	if v == 0 {
		return "0"
	}
	return fmt.Sprintf("%.6g", v)
}

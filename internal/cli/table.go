package cli

import (
	"fmt"
	"strings"

	"k1c-lefm/internal/material"
)

// stringsBuilder wraps strings.Builder so report helpers can append
// formatted lines without returning errors.
type stringsBuilder struct {
	strings.Builder
}

// writeLine appends one formatted line terminated by a newline.
func writeLine(b *stringsBuilder, format string, args ...any) {
	fmt.Fprintf(b, format+"\n", args...)
}

// nameOf returns the case name or a placeholder when it is empty.
func nameOf(in material.Input) string {
	if in.Name != "" {
		return in.Name
	}
	return "unnamed assessment"
}

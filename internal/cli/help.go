package cli

import (
	"io"

	"k1c-lefm/internal/material"
)

// RunHelp prints the field documentation and the canonical example.
func RunHelp(out io.Writer) error {
	var b stringsBuilder
	writeLine(&b, "k1c-lefm input reference")
	writeLine(&b, "%s", material.FieldDocsText())
	writeLine(&b, "canonical example (example/center-crack.json):")
	writeLine(&b, "%s", material.CenterCrackExampleJSON())
	_, err := io.WriteString(out, b.String())
	return err
}

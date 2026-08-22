// Package cli wires the k1c-lefm command line interface: it reads an
// assessment file, runs the solver and prints a plain text report to an
// io.Writer. Every failure is returned as an error so the caller
// (package main) can print it on stderr and exit non-zero.
package cli

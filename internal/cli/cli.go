package cli

import (
	"errors"
	"fmt"
)

// Options contains the parsed command-line options.
type Options struct {
	Format string
	File   string
}

// Command-line parsing errors.
var (
	ErrMissingFormat = errors.New("missing format")
	ErrMissingFile   = errors.New("missing input file")
	ErrUnknownFormat = errors.New("unknown format")
)

// usage contains the command-line usage instructions.
const usage = `Flux - Fixed-width file validator

Usage:
  flux <format> <filename>

Formats:
  -riafam1, -r1    Validate RIA FAM1
  -riafam2, -r2    Validate RIA FAM2
  -fe1,    -f1     Validate FE1

Examples:
  flux -r1 riafam1.txt
  flux -r2 riafam2.txt
  flux -f1 fe1.txt

Options:
  -h, --help       Show this help
`

// Parse validates the command-line arguments and returns the corresponding options.
func Parse(args []string) (Options, error) {
	if len(args) == 0 {
		return Options{}, ErrMissingFormat
	}

	var opts Options

	switch args[0] {
	case "-riafam1", "-r1":
		opts.Format = "riafam1"
	case "-riafam2", "-r2":
		opts.Format = "riafam2"
	case "-fe1", "-f1":
		opts.Format = "fe1"
	default:
		return Options{}, fmt.Errorf("%w: %s", ErrUnknownFormat, args[0])
	}

	if len(args) < 2 {
		return Options{}, ErrMissingFile
	}

	if len(args) > 2 {
		return Options{}, errors.New("too many arguments")
	}

	opts.File = args[1]

	return opts, nil
}

// Usage returns the command-line usage instructions.
func Usage() string {
	return usage
}

// IsHelp reports whether the help option was provided.
func IsHelp(args []string) bool {
	return len(args) > 0 && (args[0] == "-h" || args[0] == "--help")
}

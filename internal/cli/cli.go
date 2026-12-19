package cli

import (
	"fmt"
	"os"
)

func Parse(args []string) (Options, error) {
	if len(args) == 0 {
		return Options{}, ErrMissingFormat
	}

	var opts Options

	switch args[0] {
	case "-ria":
		opts.Format = "ria"
	case "-fe1":
		opts.Format = "fe1"
	case "-fe2":
		opts.Format = "fe2"
	default:
		return Options{}, fmt.Errorf("%w: %s", ErrUnknownFormat, args[0])
	}

	if len(args) < 2 {
		return Options{}, ErrMissingFile
	}

	if len(args) > 2 {
		return Options{}, fmt.Errorf("too many arguments")
	}

	opts.File = args[1]

	return opts, nil
}

func Usage() {
	fmt.Fprintln(os.Stderr, `
FLUX - Fixed Width File Validator

Usage:
  flux <format> <file>

Formats:
  -ria    Validate RIA files
  -fe1    Validate FE1 files
  -fe2    Validate FE2 files

Examples:
  flux -ria file.txt
  flux -fe1 file.txt
  flux -fe2 file.txt

Options:
  flux -h
  flux --help
`)
}

func IsHelp(args []string) bool {
	return len(args) > 0 && (args[0] == "-h" || args[0] == "--help")
}

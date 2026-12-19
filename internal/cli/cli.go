package cli

import (
	"errors"
	"fmt"
	"os"
)

type Options struct {
	Format string
	File   string
}

var (
	ErrMissingFormat = errors.New("missing format")
	ErrMissingFile   = errors.New("missing input file")
	ErrUnknownFormat = errors.New("unknown format")
)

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
  -riafam1, -r1    Validate RIA FAM1 files
  -riafam2, -r2    Validate RIA FAM2 files
  -fe1, -f1        Validate FE1 files

Examples:
  flux -riafam1 file.txt
  flux -r1 file.txt

  flux -riafam2 file.txt
  flux -r2 file.txt

  flux -fe1 file.txt
  flux -f1 file.txt

Options:
  -h, --help       Display usage instructions
`)
}

func IsHelp(args []string) bool {
	return len(args) > 0 && (args[0] == "-h" || args[0] == "--help")
}

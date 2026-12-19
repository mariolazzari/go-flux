package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/mariolazzari/go-flux/internal/fe1"
	"github.com/mariolazzari/go-flux/internal/riafam1"
	"github.com/mariolazzari/go-flux/internal/riafam2"
)

const usage = `FLUX - Fixed Width File Validator

Usage:
  flux [format] filename

Formats:
  -riafam1, -r1    Validate RIA FAM1
  -riafam2, -r2    Validate RIA FAM2
  -fe1, -f1        Validate FE1

Examples:
  flux -r1 fam1.txt
  flux -r2 fam2.txt
  flux -f1 fe1.txt

Options:
  -h, --help       Show this help
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Print(usage)
		return 0
	}

	if args[0] == "-h" || args[0] == "--help" {
		fmt.Print(usage)
		return 0
	}

	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "Error: expected a format and a filename")
		fmt.Print(usage)
		return 2
	}

	format := args[0]
	filename := args[1]

	var err error

	switch format {
	case "-riafam1", "-r1":
		err = riafam1.Validate(filename)

	case "-riafam2", "-r2":
		err = riafam2.Validate(filename)

	case "-fe1", "-f1":
		err = fe1.Validate(filename)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown format %q\n", format)
		fmt.Print(usage)
		return 2
	}

	if err == nil {
		return 0
	}

	if errors.Is(err, riafam1.ErrValidationFailed) ||
		errors.Is(err, riafam2.ErrValidationFailed) {
		return 1
	}

	if errors.Is(err, fe1.ErrNotImplemented) {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}

	fmt.Fprintln(os.Stderr, "Error:", err)
	return 1
}

package main

import (
	"fmt"
	"os"

	"github.com/mariolazzari/go-flux/internal/fe1"
	"github.com/mariolazzari/go-flux/internal/riafam1"
	"github.com/mariolazzari/go-flux/internal/riafam2"
)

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

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return 2
	}

	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Print(usage)
		return 0
	}

	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "Error: expected a format and a filename.")
		fmt.Fprint(os.Stderr, usage)
		return 2
	}

	format := args[0]
	filename := args[1]

	var validate func(string) error

	switch format {
	case "-riafam1", "-r1":
		validate = riafam1.Validate

	case "-riafam2", "-r2":
		validate = riafam2.Validate

	case "-fe1", "-f1":
		validate = fe1.Validate

	default:
		fmt.Fprintf(os.Stderr, "Error: unsupported format %q.\n", format)
		fmt.Fprint(os.Stderr, usage)
		return 2
	}

	if err := validate(filename); err != nil {
		fmt.Fprintf(os.Stderr, "Validation failed: %v\n", err)
		return 1
	}

	return 0
}

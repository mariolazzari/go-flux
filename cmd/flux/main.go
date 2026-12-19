package main

import (
	"fmt"
	"os"

	"github.com/mariolazzari/go-flux/internal/cli"
	"github.com/mariolazzari/go-flux/internal/fe1"
	"github.com/mariolazzari/go-flux/internal/riafam1"
	"github.com/mariolazzari/go-flux/internal/riafam2"
)

// main executes the application and exits with the returned status code.
func main() {
	os.Exit(run(os.Args[1:]))
}

// run parses the command-line arguments and executes the requested validation.
func run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, cli.Usage())
		return 2
	}

	if cli.IsHelp(args) && len(args) == 1 {
		fmt.Print(cli.Usage())
		return 0
	}

	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "Error: expected a format and a filename.")
		fmt.Fprint(os.Stderr, cli.Usage())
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
		fmt.Fprint(os.Stderr, cli.Usage())
		return 2
	}

	if err := validate(filename); err != nil {
		fmt.Fprintf(os.Stderr, "Validation failed: %v\n", err)
		return 1
	}

	return 0
}

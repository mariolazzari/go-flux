package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/mariolazzari/go-flux/internal/cli"
	"github.com/mariolazzari/go-flux/internal/ria"
)

func main() {
	if cli.IsHelp(os.Args[1:]) {
		cli.Usage()
		return
	}

	opts, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		cli.Usage()
		os.Exit(2)
	}

	switch opts.Format {
	case "ria":
		err = ria.Validate(opts.File)
	case "fe1", "fe2":
		err = fmt.Errorf("format %s is not implemented yet", opts.Format)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	_ = errors.Is
}

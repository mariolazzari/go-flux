package cli

import "errors"

type Options struct {
	Format string
	File   string
}

var (
	ErrMissingFormat = errors.New("missing format")
	ErrMissingFile   = errors.New("missing input file")
	ErrUnknownFormat = errors.New("unknown format")
)

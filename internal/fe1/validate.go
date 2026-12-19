package fe1

import (
	"errors"
)

var ErrNotImplemented = errors.New("FE1 validation not implemented")

func Validate(filename string) error {
	return ErrNotImplemented
}

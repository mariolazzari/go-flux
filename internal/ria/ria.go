package ria

import (
	"fmt"
	"os"
)

func Validate(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	fmt.Printf("RIA validator\n")
	fmt.Printf("File: %s\n", filename)

	// RIA validation will be implemented here.

	return nil
}

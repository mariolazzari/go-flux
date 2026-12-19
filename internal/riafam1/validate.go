package riafam1

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// ErrValidationFailed indicates that one or more records failed validation.
var ErrValidationFailed = errors.New("validation failed")

// Issue describes a validation error found in a specific record field.
type Issue struct {
	Line     int
	Field    string
	Position string
	Value    string
	Message  string
}

// Result contains the validation statistics and all detected issues.
type Result struct {
	Total   int
	Valid   int
	Invalid int
	Issues  []Issue
}

// Validate opens the specified file, validates its records and prints a report.
// It returns ErrValidationFailed when one or more records are invalid.
func Validate(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	result, err := validateFile(file)
	if err != nil {
		return err
	}

	printReport(filename, result)

	if result.Invalid > 0 {
		return ErrValidationFailed
	}

	return nil
}

// validateFile scans and validates all records in the input file.
// It normalizes the record length and line endings before writing the file back.
func validateFile(file *os.File) (Result, error) {
	var result Result

	scanner := bufio.NewScanner(file)
	var records []string

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSuffix(scanner.Text(), "\r")

		// Remove trailing spaces and restore the reserved 12-character field.
		line = strings.TrimRight(line, " ") + strings.Repeat(" ", 12)

		result.Total++

		issues := validateRecord(line, lineNumber)

		if len(issues) > 0 {
			result.Invalid++
			result.Issues = append(result.Issues, issues...)
		} else {
			result.Valid++
		}

		records = append(records, line)
	}

	// Return any scanning error instead of silently accepting incomplete input.
	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("reading file: %w", err)
	}

	// Reject empty input files.
	if result.Total == 0 {
		return result, errors.New("input file contains no records")
	}

	// Rebuild the file using Windows-style line endings.
	content := strings.Join(records, "\r\n") + "\r\n"

	// Write the normalized content back to the original file.
	if err := os.WriteFile(file.Name(), []byte(content), 0644); err != nil {
		return result, fmt.Errorf("writing normalized file: %w", err)
	}

	return result, nil
}

// validateRecord checks the structure and business rules of a RIA FAM1 record.
// It returns all validation issues found in the specified line.
func validateRecord(line string, lineNumber int) []Issue {
	var issues []Issue

	// Reject records with an unexpected length before parsing their fields.
	if len(line) != RecordLength {
		return []Issue{{
			Line:     lineNumber,
			Field:    "RECORD",
			Position: "1-80",
			Value:    fmt.Sprintf("%d bytes", len(line)),
			Message:  fmt.Sprintf("expected %d bytes", RecordLength),
		}}
	}

	record := ParseRecord(line)

	// add associates a validation error with its field definition.
	add := func(index int, value, message string) {
		field := fields[index]

		issues = append(issues, Issue{
			Line:     lineNumber,
			Field:    field.Name,
			Position: fmt.Sprintf("%d-%d", field.Start+1, field.End),
			Value:    value,
			Message:  message,
		})
	}

	// Validate identification codes.
	if record.ATSASST != "327" {
		add(0, record.ATSASST, "expected 327")
	}

	if record.Structure != "030428" {
		add(1, record.Structure, "expected 030428")
	}

	// Validate contact date and personal identification.
	if !validDate(record.ContactDate) {
		add(2, record.ContactDate, "invalid date, expected DDMMYYYY")
	}

	if !validTaxCode(record.TaxCode) {
		add(4, record.TaxCode, "expected 16 uppercase alphanumeric characters")
	}

	if record.Sex != "1" && record.Sex != "2" {
		add(5, record.Sex, "expected 1 or 2")
	}

	if !validDate(record.BirthDate) {
		add(6, record.BirthDate, "invalid date, expected DDMMYYYY")
	}

	// Validate residence and contact identification codes.
	if !isDigits(record.Residence) {
		add(7, record.Residence, "expected 6 digits")
	}

	if !isDigits(record.ContactID) {
		add(8, record.ContactID, "expected 8 digits")
	}

	// Validate record control fields.
	if record.Progressive != "00" {
		add(9, record.Progressive, "expected 00")
	}

	if record.Destination != " " {
		add(10, record.Destination, "expected a space")
	}

	if record.RecordType != "1" {
		add(11, record.RecordType, "expected 1")
	}

	if record.Reserved != strings.Repeat(" ", 12) {
		add(12, record.Reserved, "expected 12 spaces")
	}

	return issues
}

// validDate checks whether a value represents a valid calendar date
// in DDMMYYYY format.
func validDate(value string) bool {
	if len(value) != 8 || !isDigits(value) {
		return false
	}

	_, err := time.Parse("02012006", value)
	return err == nil
}

// validTaxCode checks whether a tax code contains exactly 16 uppercase
// alphanumeric ASCII characters.
func validTaxCode(value string) bool {
	if len(value) != 16 {
		return false
	}

	for _, char := range value {
		if !(char >= 'A' && char <= 'Z') &&
			!(char >= '0' && char <= '9') {
			return false
		}
	}

	return true
}

// isDigits reports whether a string contains only ASCII digits.
// Empty strings are considered invalid.
func isDigits(value string) bool {
	if value == "" {
		return false
	}

	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

// printReport displays the validation results, including all detected issues
// and a summary of valid and invalid records.
func printReport(filename string, result Result) {
	fmt.Println()
	fmt.Println("FLUX - RIA FAM1 VALIDATOR")
	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Record length: %d bytes\n", RecordLength)
	fmt.Println(strings.Repeat("-", 50))

	for _, issue := range result.Issues {
		fmt.Printf("\nERROR - Line %d\n", issue.Line)
		fmt.Printf("  Field:    %s\n", issue.Field)
		fmt.Printf("  Position: %s\n", issue.Position)
		fmt.Printf("  Value:    %q\n", issue.Value)
		fmt.Printf("  Error:    %s\n", issue.Message)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("-", 50))
	fmt.Println("SUMMARY")
	fmt.Printf("Total records:   %d\n", result.Total)
	fmt.Printf("Valid records:   %d\n", result.Valid)
	fmt.Printf("Invalid records: %d\n", result.Invalid)

	if result.Invalid == 0 {
		fmt.Println("\nStatus: OK")
	} else {
		fmt.Println("\nStatus: FAILED")
	}
}

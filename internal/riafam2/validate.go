package riafam2

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// ErrValidationFailed is returned when one or more records fail validation.
var ErrValidationFailed = errors.New("validation failed")

// Issue represents a validation error found in a record.
type Issue struct {
	Line     int
	Field    string
	Position string
	Value    string
	Message  string
}

// Result contains the validation statistics and the list of detected issues.
type Result struct {
	Total   int
	Valid   int
	Invalid int
	Issues  []Issue
}

// Validate opens the specified file, validates its records, and prints a report.
// It returns ErrValidationFailed if at least one record is invalid.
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
// It also normalizes the records and rewrites the original file.
func validateFile(file *os.File) (Result, error) {
	var result Result

	scanner := bufio.NewScanner(file)
	var records []string

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		// Remove the carriage return from Windows-style line endings.
		line := strings.TrimSuffix(scanner.Text(), "\r")

		// Remove trailing spaces and restore the six reserved characters.
		line = strings.TrimRight(line, " ") + strings.Repeat(" ", 6)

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

	// Return any error encountered while scanning the input file.
	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("reading file: %w", err)
	}

	// An empty input file is not considered a valid input.
	if result.Total == 0 {
		return result, errors.New("input file contains no records")
	}

	// Rebuild the file using Windows-style CRLF line endings.
	content := strings.Join(records, "\r\n") + "\r\n"

	// Write the normalized content back to the original file.
	if err := os.WriteFile(file.Name(), []byte(content), 0644); err != nil {
		return result, fmt.Errorf("writing normalized file: %w", err)
	}

	return result, nil
}

// validateRecord checks a single RIA FAM2 record against the format rules.
// It returns all validation issues found in the record.
func validateRecord(line string, lineNumber int) []Issue {
	var issues []Issue

	// Check the expected record length before parsing its fields.
	if len(line) != RecordLength {
		return []Issue{{
			Line:     lineNumber,
			Field:    "RECORD",
			Position: "1-218",
			Value:    fmt.Sprintf("%d bytes", len(line)),
			Message:  fmt.Sprintf("expected %d bytes", RecordLength),
		}}
	}

	record := ParseRecord(line)

	// Retrieve a field value by its index in the record layout.
	value := func(index int) string {
		return record.Values[index]
	}

	// Add a validation issue using the field metadata.
	add := func(index int, message string) {
		field := fields[index]

		issues = append(issues, Issue{
			Line:     lineNumber,
			Field:    field.Name,
			Position: fmt.Sprintf("%d-%d", field.Start+1, field.End),
			Value:    value(index),
			Message:  message,
		})
	}

	// Validate the organization and structure identifiers.
	if value(0) != "327" {
		add(0, "expected 327")
	}

	if value(1) != "030428" {
		add(1, "expected 030428")
	}

	// The booking date can be either a valid date or eight spaces.
	if bookingDate := value(2); bookingDate != "        " && !validDate(bookingDate) {
		add(2, "expected a valid DDMMYYYY date or 8 spaces")
	}

	// The contact date is mandatory and must be valid.
	if !validDate(value(3)) {
		add(3, "invalid date, expected DDMMYYYY")
	}

	// Validate the patient provenance code.
	switch value(5) {
	case "1", "2", "3", "9":
	default:
		add(5, "expected 1, 2, 3 or 9")
	}

	// Validate the delivery regime.
	regime := value(6)

	if regime != "1" && regime != "4" {
		add(6, "expected 1 (SSR) or 4 (solvente)")
	}

	// Some fields must be blank when the patient pays privately.
	if regime == "4" {
		if value(7) != strings.Repeat(" ", 16) {
			add(7, "expected 16 spaces for solvente")
		}
		if value(9) != "  " {
			add(9, "expected 2 spaces for solvente")
		}
		if value(10) != "       " {
			add(10, "expected 7 spaces for solvente")
		}
	}

	// Validate the service type.
	switch value(8) {
	case "A", "B":
	default:
		add(8, "expected A or B")
	}

	// Validate the first procedure and its quantity.
	if value(11) != "A0004" {
		add(11, "expected A0004")
	}

	if !isDigits(value(12)) {
		add(12, "expected 3 digits")
	}

	// Procedure 2 is not validated until its specified codes and field width are reconciled.

	// Unused procedure fields must contain spaces.
	if value(15) != "     " ||
		value(17) != "     " ||
		value(19) != "     " ||
		value(21) != "     " ||
		value(23) != "     " ||
		value(25) != "     " {
		add(15, "unused procedure fields must contain 5 spaces")
		add(17, "unused procedure fields must contain 5 spaces")
		add(19, "unused procedure fields must contain 5 spaces")
		add(21, "unused procedure fields must contain 5 spaces")
		add(23, "unused procedure fields must contain 5 spaces")
		add(25, "unused procedure fields must contain 5 spaces")
	}

	// Unused procedure quantities must be zero.
	for _, index := range []int{16, 18, 20, 22, 24, 26} {
		if value(index) != "000" {
			add(index, "expected 000 for unused procedure")
		}
	}

	// Validate the priority class.
	if value(27) != "  " {
		add(27, "expected 2 spaces")
	}

	// Validate the counter.
	if !isDigits(value(28)) {
		add(28, "expected 8 digits")
	}

	// Validate the internal progressive number.
	if value(29) != "00" {
		add(29, "expected 00")
	}

	// Validate the DGR 1375/2005 user indicator.
	if value(30) != "0" {
		add(30, "expected 0")
	}

	// Validate the record type.
	if value(32) != "2" {
		add(32, "expected 2")
	}

	// Validate the unused and reserved fields.
	if value(34) != "     " {
		add(34, "expected 5 spaces")
	}

	if value(35) != "        " {
		add(35, "expected 8 spaces")
	}

	// Validate the suggested prescription indicator.
	if value(36) != "S" && value(36) != " " {
		add(36, "expected S or a space")
	}

	if regime == "4" && value(36) != " " {
		add(36, "expected a space for solvente")
	}

	if value(37) != " " {
		add(37, "expected a space")
	}

	if value(38) != "        " {
		add(38, "expected 8 spaces")
	}

	// The last service date can be blank or a valid date.
	if lastDate := value(39); lastDate != "        " && !validDate(lastDate) {
		add(39, "expected a valid DDMMYYYY date or 8 spaces")
	}

	// Validate the prescription type.
	prescriptionType := value(40)

	if prescriptionType != "  " &&
		prescriptionType != "NA" &&
		prescriptionType != "ND" {
		add(40, "expected NA, ND or 2 spaces")
	}

	// Prescription-related fields must be empty when no prescription is specified.
	if prescriptionType == "  " {
		if value(41) != "      " {
			add(41, "expected 6 spaces without prescription")
		}
		if value(42) != "0000000000" {
			add(42, "expected 10 zeros without prescription")
		}
	}

	if value(43) != "    " {
		add(43, "expected 4 spaces")
	}

	if value(44) != "      " {
		add(44, "expected 6 spaces")
	}

	return issues
}

// validDate reports whether value is a valid date in DDMMYYYY format.
func validDate(value string) bool {
	if len(value) != 8 || !isDigits(value) {
		return false
	}

	_, err := time.Parse("02012006", value)
	return err == nil
}

// isDigits reports whether value contains only ASCII digits.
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

// printReport displays the validation results and all detected issues.
func printReport(filename string, result Result) {
	fmt.Println()
	fmt.Println("FLUX - RIA FAM2 VALIDATOR")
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

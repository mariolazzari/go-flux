package riafam2

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

var ErrValidationFailed = errors.New("validation failed")

type Issue struct {
	Line     int
	Field    string
	Position string
	Value    string
	Message  string
}

type Result struct {
	Total   int
	Valid   int
	Invalid int
	Issues  []Issue
}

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

func validateFile(file *os.File) (Result, error) {
	var result Result

	scanner := bufio.NewScanner(file)
	var records []string

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSuffix(scanner.Text(), "\r")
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

	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("reading file: %w", err)
	}

	if result.Total == 0 {
		return result, errors.New("input file contains no records")
	}

	content := strings.Join(records, "\r\n") + "\r\n"

	if err := os.WriteFile(file.Name(), []byte(content), 0644); err != nil {
		return result, fmt.Errorf("writing normalized file: %w", err)
	}

	return result, nil
}

func validateRecord(line string, lineNumber int) []Issue {
	var issues []Issue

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

	value := func(index int) string {
		return record.Values[index]
	}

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

	if value(0) != "327" {
		add(0, "expected 327")
	}

	if value(1) != "030428" {
		add(1, "expected 030428")
	}

	if bookingDate := value(2); bookingDate != "        " && !validDate(bookingDate) {
		add(2, "expected a valid DDMMYYYY date or 8 spaces")
	}

	if !validDate(value(3)) {
		add(3, "invalid date, expected DDMMYYYY")
	}

	switch value(5) {
	case "1", "2", "3", "9":
	default:
		add(5, "expected 1, 2, 3 or 9")
	}

	regime := value(6)

	if regime != "1" && regime != "4" {
		add(6, "expected 1 (SSR) or 4 (solvente)")
	}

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

	switch value(8) {
	case "A", "B":
	default:
		add(8, "expected A or B")
	}

	if value(11) != "A0004" {
		add(11, "expected A0004")
	}

	if !isDigits(value(12)) {
		add(12, "expected 3 digits")
	}

	// Procedure 2 is not validated until its specified codes and field width are reconciled.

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

	for _, index := range []int{16, 18, 20, 22, 24, 26} {
		if value(index) != "000" {
			add(index, "expected 000 for unused procedure")
		}
	}

	if value(27) != "  " {
		add(27, "expected 2 spaces")
	}

	if !isDigits(value(28)) {
		add(28, "expected 8 digits")
	}

	if value(29) != "00" {
		add(29, "expected 00")
	}

	if value(30) != "0" {
		add(30, "expected 0")
	}

	if value(32) != "2" {
		add(32, "expected 2")
	}

	if value(34) != "     " {
		add(34, "expected 5 spaces")
	}

	if value(35) != "        " {
		add(35, "expected 8 spaces")
	}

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

	if lastDate := value(39); lastDate != "        " && !validDate(lastDate) {
		add(39, "expected a valid DDMMYYYY date or 8 spaces")
	}

	prescriptionType := value(40)

	if prescriptionType != "  " &&
		prescriptionType != "NA" &&
		prescriptionType != "ND" {
		add(40, "expected NA, ND or 2 spaces")
	}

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

func validDate(value string) bool {
	if len(value) != 8 || !isDigits(value) {
		return false
	}

	_, err := time.Parse("02012006", value)
	return err == nil
}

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

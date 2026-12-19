package ria

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

const recordLength = 80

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

		line = strings.TrimRight(line, " ") + "            "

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

	if err := os.WriteFile(file.Name(), []byte(strings.Join(records, "\r\n")+"\r\n"), 0644); err != nil {
		return result, fmt.Errorf("writing normalized file: %w", err)
	}

	return result, nil
}

func validateRecord(line string, lineNumber int) []Issue {
	line = strings.TrimRight(line, " ") + "            "

	var issues []Issue

	if len(line) != recordLength {
		return []Issue{
			{
				Line:     lineNumber,
				Field:    "RECORD",
				Position: "1-80",
				Value:    fmt.Sprintf("%d bytes", len(line)),
				Message:  fmt.Sprintf("expected %d bytes", recordLength),
			},
		}
	}

	record := ParseRecord(line)

	add := func(field Field, value, message string) {
		issues = append(issues, Issue{
			Line:     lineNumber,
			Field:    field.Name,
			Position: fmt.Sprintf("%d-%d", field.Start+1, field.End),
			Value:    value,
			Message:  message,
		})
	}

	if record.ATSASST != "327" {
		add(fields[0], record.ATSASST, "expected 327")
	}

	if record.Structure != "030428" {
		add(fields[1], record.Structure, "expected 030428")
	}

	if !validDate(record.ContactDate) {
		add(fields[2], record.ContactDate, "invalid date, expected DDMMYYYY")
	}

	if record.HealthCode != "        " && len(record.HealthCode) != 8 {
		add(fields[3], record.HealthCode, "expected 8 spaces or 8 characters")
	}

	if !validTaxCode(record.TaxCode) {
		add(fields[4], record.TaxCode, "expected 16 uppercase alphanumeric characters")
	}

	if record.Sex != "1" && record.Sex != "2" {
		add(fields[5], record.Sex, "expected 1 or 2")
	}

	if !validDate(record.BirthDate) {
		add(fields[6], record.BirthDate, "invalid date, expected DDMMYYYY")
	}

	if !isDigits(record.Residence) {
		add(fields[7], record.Residence, "expected 6 digits")
	}

	if !isDigits(record.ContactID) {
		add(fields[8], record.ContactID, "expected 8 digits")
	}

	if record.Progressive != "00" {
		add(fields[9], record.Progressive, "expected 00")
	}

	if record.Destination != " " {
		add(fields[10], record.Destination, "expected a space")
	}

	if record.RecordType != "1" {
		add(fields[11], record.RecordType, "expected 1")
	}

	if record.Reserved != "            " {
		add(fields[12], record.Reserved, "expected 12 spaces")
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
	fmt.Println("FLUX - RIA VALIDATOR")
	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Record length: %d bytes\n", recordLength)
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

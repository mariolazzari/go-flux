package fe1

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
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	result, err := validateFile(file)
	if err != nil {
		return err
	}

	printReport(result)

	if result.Invalid > 0 {
		return ErrValidationFailed
	}

	return nil
}

// validateFile scans the input file and validates each fixed-width record.
// It checks the record length before attempting to parse its fields.
func validateFile(file *os.File) (Result, error) {
	var result Result

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++

		// Remove a trailing carriage return when processing CRLF files.
		line := strings.TrimSuffix(scanner.Text(), "\r")
		result.Total++

		// Reject records with an unexpected length before parsing.
		if len(line) != RecordLength {
			result.Invalid++
			result.Issues = append(result.Issues, Issue{
				Line:     lineNumber,
				Field:    "RECORD",
				Position: fmt.Sprintf("1-%d", RecordLength),
				Value:    fmt.Sprintf("%d characters", len(line)),
				Message:  fmt.Sprintf("record length must be %d characters", RecordLength),
			})
			continue
		}

		record := ParseRecord(line)
		issues := validateRecord(record, lineNumber)

		if len(issues) == 0 {
			result.Valid++
			continue
		}

		result.Invalid++
		result.Issues = append(result.Issues, issues...)
	}

	// Return any scanning error instead of silently accepting incomplete input.
	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("read file: %w", err)
	}

	return result, nil
}

// validateRecord checks all business rules defined for an FE1 record.
// Each validation issue includes the corresponding field position.
func validateRecord(record Record, lineNumber int) []Issue {
	var issues []Issue

	// add associates a validation error with its field definition.
	add := func(fieldIndex int, value, message string) {
		field := fields[fieldIndex]

		issues = append(issues, Issue{
			Line:     lineNumber,
			Field:    field.Name,
			Position: fmt.Sprintf("%d-%d", field.Start+1, field.End),
			Value:    value,
			Message:  message,
		})
	}

	// Validate fixed identification codes.
	if record.ATSCode != "327" {
		add(0, record.ATSCode, "must be 327")
	}

	if record.UDOType != "RIA" {
		add(1, record.UDOType, "must be RIA")
	}

	if record.StructureCode != "327030428" {
		add(2, record.StructureCode, "must be 327030428")
	}

	// Validate the reporting period and guest identification.
	if !validReportingPeriod(record.ReportingPeriod) {
		add(3, record.ReportingPeriod, "must have format AAAA_01, AAAA_02, AAAA_03 or AAAA_04")
	}

	if strings.TrimSpace(record.GuestCode) == "" {
		add(4, record.GuestCode, "must not be empty")
	}

	if !validDate(record.BirthDate) {
		add(5, record.BirthDate, "must be a valid date in YYYYMMDD format")
	}

	// Validate municipality and ATS identification codes.
	if !isDigits(record.ISTATMunicipality) {
		add(6, record.ISTATMunicipality, "must contain 6 digits")
	}

	if !isDigits(record.ATSImputation) {
		add(7, record.ATSImputation, "must contain 3 digits")
	}

	// Validate admission and bed classification information.
	if record.TakeoverType != "1" && record.TakeoverType != "2" {
		add(8, record.TakeoverType, "must be 1 (ordinary) or 2 (respite)")
	}

	if record.BedClassification != "0" && record.BedClassification != "1" {
		add(9, record.BedClassification, "must be 0 or 1")
	}

	if record.BedType != "L" {
		add(10, record.BedType, "must be L")
	}

	if !validUserSpecification(record.UserSpecification) {
		add(11, record.UserSpecification, "invalid user specification")
	}

	// Validate payment status and DRG information.
	if record.SelfPaying != "1" && record.SelfPaying != "2" {
		add(12, record.SelfPaying, "must be 1 (yes) or 2 (no)")
	}

	if record.DRGCode != "   " {
		add(13, record.DRGCode, "must contain 3 spaces")
	}

	// Validate admission and discharge dates.
	if !validDate(record.ConditionStartDate) {
		add(14, record.ConditionStartDate, "must be a valid date in YYYYMMDD format")
	}

	if record.ConditionEndDate != "" && record.ConditionEndDate != "        " &&
		!validDate(record.ConditionEndDate) {
		add(15, record.ConditionEndDate, "must be a valid date in YYYYMMDD format or 8 spaces")
	}

	// Validate the guest's presence status at the end of the reporting period.
	if record.PresentAtEnd != "1" && record.PresentAtEnd != "2" {
		add(16, record.PresentAtEnd, "must be 1 (yes) or 2 (no)")
	} else {
		endDateMissing := strings.TrimSpace(record.ConditionEndDate) == ""

		if endDateMissing && record.PresentAtEnd != "1" {
			add(16, record.PresentAtEnd, "must be 1 when the end date is not specified")
		}

		if !endDateMissing && record.PresentAtEnd == "2" &&
			!validDate(record.ConditionEndDate) {
			add(16, record.PresentAtEnd, "a discharge requires a valid end date")
		}
	}

	// Absence days must be zero for this record type.
	if record.TotalAbsenceDays != "000" {
		add(17, record.TotalAbsenceDays, "must be 000")
	}

	if record.FSRAbsenceDays != "000" {
		add(18, record.FSRAbsenceDays, "must be 000")
	}

	// Validate treatment counts.
	if !isDigits(record.TotalTreatments) {
		add(19, record.TotalTreatments, "must contain 3 digits")
	}

	if !isDigits(record.TreatmentsWithin) {
		add(20, record.TreatmentsWithin, "must contain 3 digits")
	}

	if !isDigits(record.TreatmentsOver1) {
		add(21, record.TreatmentsOver1, "must contain 3 digits")
	}

	if !isDigits(record.TreatmentsOver2) {
		add(22, record.TreatmentsOver2, "must contain 3 digits")
	}

	// Validate treatment tariffs and financial amounts.
	if !isDigits(record.TariffWithin) {
		add(23, record.TariffWithin, "must contain 8 digits")
	}

	if !isDigits(record.TariffOver1) {
		add(24, record.TariffOver1, "must contain 8 digits")
	}

	if !isDigits(record.TariffOver2) {
		add(25, record.TariffOver2, "must contain 8 digits")
	}

	if record.AdditionalTariff != "00000000" {
		add(26, record.AdditionalTariff, "must be 00000000")
	}

	if !isDigits(record.BudgetTariff) {
		add(27, record.BudgetTariff, "must contain 8 digits")
	}

	if !isDigits(record.BaseTicket) {
		add(28, record.BaseTicket, "must contain 8 digits")
	}

	if !isDigits(record.AdditionalTicket) {
		add(29, record.AdditionalTicket, "must contain 8 digits")
	}

	// Self-paying users must not have charges or treatments billed to the FSR.
	if record.SelfPaying == "1" {
		if record.TariffWithin != "00000000" {
			add(23, record.TariffWithin, "must be 00000000 for self-paying users")
		}
		if record.TariffOver1 != "00000000" {
			add(24, record.TariffOver1, "must be 00000000 for self-paying users")
		}
		if record.TariffOver2 != "00000000" {
			add(25, record.TariffOver2, "must be 00000000 for self-paying users")
		}
		if record.BudgetTariff != "00000000" {
			add(27, record.BudgetTariff, "must be 00000000 for self-paying users")
		}
		if record.BaseTicket != "00000000" {
			add(28, record.BaseTicket, "must be 00000000 for self-paying users")
		}
		if record.AdditionalTicket != "00000000" {
			add(29, record.AdditionalTicket, "must be 00000000 for self-paying users")
		}
		if record.TreatmentsOver1 != "000" {
			add(21, record.TreatmentsOver1, "must be 000 for self-paying users")
		}
		if record.TreatmentsOver2 != "000" {
			add(22, record.TreatmentsOver2, "must be 000 for self-paying users")
		}
	}

	return issues
}

// validReportingPeriod checks whether the reporting period follows
// the YYYY_NN format and uses one of the four supported periods.
func validReportingPeriod(value string) bool {
	if len(value) != 7 || value[4] != '_' {
		return false
	}

	if !isDigits(value[:4]) {
		return false
	}

	switch value[5:] {
	case "01", "02", "03", "04":
		return true
	default:
		return false
	}
}

// validDate checks whether a value represents a valid calendar date
// in YYYYMMDD format.
func validDate(value string) bool {
	if len(value) != 8 || !isDigits(value) {
		return false
	}

	_, err := time.Parse("20060102", value)
	return err == nil
}

// validUserSpecification checks whether the user specification
// matches one of the supported FE1 codes.
func validUserSpecification(value string) bool {
	switch value {
	case "RIAAMPRIMCL0AMB",
		"RIAAMGMINCL0AMB",
		"RIAAMIMINCL0AMB",
		"RIAAMINDICL0AMB":
		return true
	default:
		return false
	}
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

// printReport displays the validation summary and all detected issues.
func printReport(result Result) {
	fmt.Println()
	fmt.Println("FE1 validation report")
	fmt.Println("---------------------")
	fmt.Printf("Total records:   %d\n", result.Total)
	fmt.Printf("Valid records:   %d\n", result.Valid)
	fmt.Printf("Invalid records: %d\n", result.Invalid)

	if len(result.Issues) == 0 {
		fmt.Println("\nNo errors found.")
		return
	}

	fmt.Println("\nErrors:")

	for _, issue := range result.Issues {
		fmt.Printf(
			"Line %d | %s | Position %s | Value %q | %s\n",
			issue.Line,
			issue.Field,
			issue.Position,
			issue.Value,
			issue.Message,
		)
	}
}

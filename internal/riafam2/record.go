package riafam2

// RecordLength defines the expected length of a RIA FAM2 record in bytes.
const RecordLength = 218

// Record represents a parsed RIA FAM2 fixed-width record.
// Values contains the extracted field values in the same order as fields.
type Record struct {
	Values [45]string
}

// ParseRecord extracts all field values from a fixed-width record.
// The input line must have exactly RecordLength bytes.
func ParseRecord(line string) Record {
	var record Record

	// Extract each field using its defined start and end positions.
	for i, field := range fields {
		record.Values[i] = line[field.Start:field.End]
	}

	return record
}

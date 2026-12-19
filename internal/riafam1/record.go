package riafam1

// RecordLength defines the expected length of a RIA FAM1 fixed-width record.
const RecordLength = 80

// Record represents a parsed RIA FAM1 fixed-width record.
// Each field contains the original value extracted from its corresponding position.
type Record struct {
	ATSASST     string
	Structure   string
	ContactDate string
	HealthCode  string
	TaxCode     string
	Sex         string
	BirthDate   string
	Residence   string
	ContactID   string
	Progressive string
	Destination string
	RecordType  string
	Reserved    string
}

// ParseRecord extracts all fields from a RIA FAM1 record.
// The input line must have exactly RecordLength characters.
func ParseRecord(line string) Record {
	return Record{
		ATSASST:     line[0:3],
		Structure:   line[3:9],
		ContactDate: line[9:17],
		HealthCode:  line[17:25],
		TaxCode:     line[25:41],
		Sex:         line[41:42],
		BirthDate:   line[42:50],
		Residence:   line[50:56],
		ContactID:   line[56:64],
		Progressive: line[64:66],
		Destination: line[66:67],
		RecordType:  line[67:68],
		Reserved:    line[68:80],
	}
}

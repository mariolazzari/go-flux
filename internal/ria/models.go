package ria

type Field struct {
	Name  string
	Start int
	End   int
}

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

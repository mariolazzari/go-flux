package riafam1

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

const RecordLength = 80

var fields = []Field{
	{Name: "COD. ATSASST", Start: 0, End: 3},
	{Name: "COD. STRUTTURA", Start: 3, End: 9},
	{Name: "DATA CONTATTO", Start: 9, End: 17},
	{Name: "COD. SANIT. ASS.", Start: 17, End: 25},
	{Name: "COD. FISC.", Start: 25, End: 41},
	{Name: "SESSO", Start: 41, End: 42},
	{Name: "DATA NASCITA", Start: 42, End: 50},
	{Name: "RESIDENZA ANAGRAFICA", Start: 50, End: 56},
	{Name: "CONTATTO UNIVOCO PRESTAZ.", Start: 56, End: 64},
	{Name: "PROGRESS. INTERNO PRESCRIZ.", Start: 64, End: 66},
	{Name: "DESTINAZIONE RECORD", Start: 66, End: 67},
	{Name: "TIPO RECORD", Start: 67, End: 68},
	{Name: "CAMPO RISERVA", Start: 68, End: 80},
}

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

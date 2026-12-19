package fe1

// RecordLength defines the expected length of an FE1 fixed-width record.
const RecordLength = 184

// Record represents a parsed FE1 fixed-width record.
// Each field contains the original value extracted from its corresponding position.
type Record struct {
	ATSCode            string
	UDOType            string
	StructureCode      string
	ReportingPeriod    string
	GuestCode          string
	BirthDate          string
	ISTATMunicipality  string
	ATSImputation      string
	TakeoverType       string
	BedClassification  string
	BedType            string
	UserSpecification  string
	SelfPaying         string
	DRGCode            string
	ConditionStartDate string
	ConditionEndDate   string
	PresentAtEnd       string
	TotalAbsenceDays   string
	FSRAbsenceDays     string
	TotalTreatments    string
	TreatmentsWithin   string
	TreatmentsOver1    string
	TreatmentsOver2    string
	TariffWithin       string
	TariffOver1        string
	TariffOver2        string
	AdditionalTariff   string
	BudgetTariff       string
	BaseTicket         string
	AdditionalTicket   string
}

// ParseRecord extracts the fields of an FE1 record using the defined field layout.
// The input line must have exactly RecordLength characters.
func ParseRecord(line string) Record {
	return Record{
		ATSCode:            line[fields[0].Start:fields[0].End],
		UDOType:            line[fields[1].Start:fields[1].End],
		StructureCode:      line[fields[2].Start:fields[2].End],
		ReportingPeriod:    line[fields[3].Start:fields[3].End],
		GuestCode:          line[fields[4].Start:fields[4].End],
		BirthDate:          line[fields[5].Start:fields[5].End],
		ISTATMunicipality:  line[fields[6].Start:fields[6].End],
		ATSImputation:      line[fields[7].Start:fields[7].End],
		TakeoverType:       line[fields[8].Start:fields[8].End],
		BedClassification:  line[fields[9].Start:fields[9].End],
		BedType:            line[fields[10].Start:fields[10].End],
		UserSpecification:  line[fields[11].Start:fields[11].End],
		SelfPaying:         line[fields[12].Start:fields[12].End],
		DRGCode:            line[fields[13].Start:fields[13].End],
		ConditionStartDate: line[fields[14].Start:fields[14].End],
		ConditionEndDate:   line[fields[15].Start:fields[15].End],
		PresentAtEnd:       line[fields[16].Start:fields[16].End],
		TotalAbsenceDays:   line[fields[17].Start:fields[17].End],
		FSRAbsenceDays:     line[fields[18].Start:fields[18].End],
		TotalTreatments:    line[fields[19].Start:fields[19].End],
		TreatmentsWithin:   line[fields[20].Start:fields[20].End],
		TreatmentsOver1:    line[fields[21].Start:fields[21].End],
		TreatmentsOver2:    line[fields[22].Start:fields[22].End],
		TariffWithin:       line[fields[23].Start:fields[23].End],
		TariffOver1:        line[fields[24].Start:fields[24].End],
		TariffOver2:        line[fields[25].Start:fields[25].End],
		AdditionalTariff:   line[fields[26].Start:fields[26].End],
		BudgetTariff:       line[fields[27].Start:fields[27].End],
		BaseTicket:         line[fields[28].Start:fields[28].End],
		AdditionalTicket:   line[fields[29].Start:fields[29].End],
	}
}

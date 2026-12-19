package fe1

const RecordLength = 184

type Field struct {
	Name  string
	Start int
	End   int
}

var fields = []Field{
	{Name: "COD. ATS/ASST", Start: 0, End: 3},
	{Name: "TIPOLOGIA DI UDO", Start: 3, End: 6},
	{Name: "COD. STRUTTURA COMPLETO", Start: 6, End: 15},
	{Name: "PERIODO DI RENDICONTAZIONE", Start: 15, End: 22},
	{Name: "COD. INDIVIDUALE OSPITE", Start: 22, End: 54},
	{Name: "DATA DI NASCITA", Start: 54, End: 62},
	{Name: "COD. ISTAT COMUNE IMPUTAZIONE", Start: 62, End: 68},
	{Name: "COD. ATS DI IMPUTAZIONE", Start: 68, End: 71},
	{Name: "TIPOLOGIA DI PRESA IN CARICO", Start: 71, End: 72},
	{Name: "CLASSIFICAZIONE POSTO", Start: 72, End: 73},
	{Name: "SPECIFICA TIPOLOGIA POSTO", Start: 73, End: 74},
	{Name: "SPECIFICA UTENTE", Start: 74, End: 89},
	{Name: "UTENTE SOLVENTE IN PROPRIO", Start: 89, End: 90},
	{Name: "COD. DRG", Start: 90, End: 93},
	{Name: "DATA INIZIO CONDIZIONE", Start: 93, End: 101},
	{Name: "DATA FINE CONDIZIONE", Start: 101, End: 109},
	{Name: "UTENTE PRESENTE ALLA DATA FINE CONDIZIONE", Start: 109, End: 110},
	{Name: "GIORNATE COMPLESSIVE ASSENZA", Start: 110, End: 113},
	{Name: "TOT. GIORNATE ASSENZA A CARICO FSR", Start: 113, End: 116},
	{Name: "TRATTAMENTI COMPLESSIVI", Start: 116, End: 119},
	{Name: "TRATTAMENTI ENTRO SOGLIA", Start: 119, End: 122},
	{Name: "TRATTAMENTO OLTRE SOGLIA 1", Start: 122, End: 125},
	{Name: "TRATTAMENTO OLTRE SOGLIA 2", Start: 125, End: 128},
	{Name: "TARIFFA DIE/TRATTAMENTO ENTRO SOGLIA", Start: 128, End: 136},
	{Name: "TARIFFA DIE/TRATTAMENTO OLTRE SOGLIA 1", Start: 136, End: 144},
	{Name: "TARIFFA DIE/TRATTAMENTO OLTRE SOGLIA 2", Start: 144, End: 152},
	{Name: "TARIFFA DIE/TRATTAMENTO AGGIUNTIVA", Start: 152, End: 160},
	{Name: "QUOTA TARIFFA DIE A BUDGET", Start: 160, End: 168},
	{Name: "IMPORTO COMPLESSIVO TICKET QUOTA BASE", Start: 168, End: 176},
	{Name: "IMPORTO COMPLESSIVO TICKET QUOTA AGGIUNTIVA", Start: 176, End: 184},
}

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

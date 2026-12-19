package fe1

// Field describes a field's name and its zero-based character boundaries.
// Start is inclusive and End is exclusive.
type Field struct {
	Name  string
	Start int
	End   int
}

// fields defines the layout of an FE1 record.
// Each field is identified by its name and its position within the record.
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

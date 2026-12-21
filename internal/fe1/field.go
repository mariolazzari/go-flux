package fe1

// Field describes a field's name and its zero-based character boundaries.
// Start is inclusive and End is exclusive.
type Field struct {
	Name  string
	Start int
	End   int
}

// fields defines the actual FE1 record layout produced by the TXT concatenation.
var fields = []Field{
	{Name: "COD. ATS/ASST", Start: 0, End: 3},
	{Name: "TIPOLOGIA UO", Start: 3, End: 6},
	{Name: "COD. STRUTTURA", Start: 6, End: 15},
	{Name: "PERIODO RENDICONTAZIONE", Start: 15, End: 22},
	{Name: "COD. FISCALE", Start: 22, End: 54},
	{Name: "DATA NASCITA", Start: 54, End: 62},
	{Name: "COD. ISTAT", Start: 62, End: 68},
	{Name: "COD. ATS", Start: 68, End: 71},
	{Name: "TIPOLOGIA PRESA IN CARICO", Start: 71, End: 72},
	{Name: "CLASSIFICAZIONE POSTO", Start: 72, End: 73},
	{Name: "SPECIFICA TIPOLOGIA POSTO", Start: 73, End: 74},
	{Name: "SPECIFICA UTENTE", Start: 74, End: 89},
	{Name: "UTENTE SOLVENTE IN PROPRIO", Start: 89, End: 90},
	{Name: "COD DRG", Start: 90, End: 93},
	{Name: "DATA INIZIO CONDIZIONE", Start: 93, End: 101},
	{Name: "DATA FINE CONDIZIONE", Start: 101, End: 109},
	{Name: "UTENTE PRESENTE DATA FINE CONDIZIONE", Start: 109, End: 110},
	{Name: "GIORNATE COMPLESS ASSENZA", Start: 110, End: 113},
	{Name: "TOT GIORNATE ASSENZA A CARICO SSN", Start: 113, End: 116},
	{Name: "TRATTAMENTI OLTRE SOGLIA 2", Start: 116, End: 119},
	{Name: "TARIFFA DIE/TRATTAM ENTRO SOGLIA", Start: 119, End: 127},
	{Name: "TARIFFA DIE/TRATTAM OLTRE SOGLIA 1", Start: 127, End: 135},
	{Name: "TARIFFA DIE/TRATTAM OLTRE SOGLIA 2", Start: 135, End: 143},
	{Name: "RSA TARIFFA", Start: 143, End: 151},
	{Name: "QUOTA TARIFFA DIE A BUDGET", Start: 151, End: 159},
	{Name: "IMPORTO COMPLESS TICKET QUOTA BASE", Start: 159, End: 167},
	{Name: "IMPORTO COMPLESSIVO TICKET QUOTA AGGIUNTIVA", Start: 167, End: 175},
}

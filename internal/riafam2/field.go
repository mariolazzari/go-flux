package riafam2

// Field describes a field's name and its zero-based character boundaries.
// Start is inclusive and End is exclusive.
type Field struct {
	Name  string
	Start int
	End   int
}

// fields defines the fixed-width layout of a RIA FAM2 record.
// Each field is identified by its name and its position within the record.
var fields = []Field{
	{Name: "COD. ATS/ASST", Start: 0, End: 3},
	{Name: "COD. STRUTTURA", Start: 3, End: 9},
	{Name: "DATA PRENOTAZIONE", Start: 9, End: 17},
	{Name: "DATA CONTATTO", Start: 17, End: 25},
	{Name: "NUM RICETTA", Start: 25, End: 41},
	{Name: "PROVENIENZA PAZIENTE", Start: 41, End: 42},
	{Name: "REGIME DI EROGAZIONE", Start: 42, End: 43},
	{Name: "COD. MEDICO PRESCRITTORE", Start: 43, End: 59},
	{Name: "TIPO PRESTAZIONE", Start: 59, End: 60},
	{Name: "POSIZIONE TICKET", Start: 60, End: 62},
	{Name: "IMPORTO TICKET", Start: 62, End: 69},
	{Name: "PROCEDURA 1", Start: 69, End: 74},
	{Name: "NUMERO PRESTAZIONI 1", Start: 74, End: 77},
	{Name: "PROCEDURA 2", Start: 77, End: 82},
	{Name: "NUMERO PRESTAZIONI 2", Start: 82, End: 85},
	{Name: "PROCEDURA 3", Start: 85, End: 90},
	{Name: "NUMERO PRESTAZIONI 3", Start: 90, End: 93},
	{Name: "PROCEDURA 4", Start: 93, End: 98},
	{Name: "NUMERO PRESTAZIONI 4", Start: 98, End: 101},
	{Name: "PROCEDURA 5", Start: 101, End: 106},
	{Name: "NUMERO PRESTAZIONI 5", Start: 106, End: 109},
	{Name: "PROCEDURA 6", Start: 109, End: 114},
	{Name: "NUMERO PRESTAZIONI 6", Start: 114, End: 117},
	{Name: "PROCEDURA 7", Start: 117, End: 122},
	{Name: "NUMERO PRESTAZIONI 7", Start: 122, End: 125},
	{Name: "PROCEDURA 8", Start: 125, End: 130},
	{Name: "NUMERO PRESTAZIONI 8", Start: 130, End: 133},
	{Name: "CLASSE DI PRIORITA", Start: 133, End: 135},
	{Name: "CONTATORE", Start: 135, End: 143},
	{Name: "PROGRESSIVO INTERNO", Start: 143, End: 145},
	{Name: "UTENTI EX DGR 1375/2005", Start: 145, End: 146},
	{Name: "CONDIZIONE PATOLOGICA", Start: 146, End: 151},
	{Name: "TIPO RECORD", Start: 151, End: 152},
	{Name: "TARIFFA COMPLESSIVA", Start: 152, End: 159},
	{Name: "IMPORTO GIORNALIERO COMPARTECIPAZIONE", Start: 159, End: 164},
	{Name: "CAMPO VUOTO", Start: 164, End: 172},
	{Name: "PRESCRIZIONE SUGGERITA", Start: 172, End: 173},
	{Name: "ALTRO", Start: 173, End: 174},
	{Name: "DATA COMPILAZIONE", Start: 174, End: 182},
	{Name: "DATA ULTIMA PRESTAZIONE", Start: 182, End: 190},
	{Name: "TIPO RICETTA", Start: 190, End: 192},
	{Name: "CODICE ESENZIONE", Start: 192, End: 198},
	{Name: "IUP", Start: 198, End: 208},
	{Name: "NON UTILIZZATO", Start: 208, End: 212},
	{Name: "CAMPO DI RISERVA", Start: 212, End: 218},
}

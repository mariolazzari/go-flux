package riafam1

// Field describes a field's name and its zero-based character boundaries.
// Start is inclusive and End is exclusive.
type Field struct {
	Name  string
	Start int
	End   int
}

// fields defines the fixed-width layout of a RIA FAM1 record.
// Each field is identified by its name and its position within the record.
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

# Flux

CLI tool written in Go for validating fixed-width healthcare reporting files.

## Supported formats

| Format   | Alias             |  Record length | Status         |
| -------- | ----------------- | -------------: | -------------- |
| RIA FAM1 | `-riafam1`, `-r1` |  80 characters | In testing     |
| RIA FAM2 | `-riafam2`, `-r2` | 218 characters | In development |
| FE1      | `-fe1`, `-f1`     | 189 characters | In development |

## Requirements

- Go 1.27+

## Installation

Clone the repository:

```bash
git clone https://github.com/mariolazzari/flux.git
cd flux
```

Build the executable:

```bash
go build -o flux ./cmd/flux
```

## Usage

```bash
flux <format> <filename>
```

### RIA FAM1

```bash
flux -riafam1 riafam1.txt
flux -r1 riafam1.txt
```

### RIA FAM2

```bash
flux -riafam2 riafam2.txt
flux -r2 riafam2.txt
```

### FE1

```bash
flux -fe1 fe1.txt
flux -f1 fe1.txt
```

Display help:

```bash
flux --help
```

## File formats

### RIA FAM1

RIA FAM1 records have a fixed length of 80 characters and contain 13 fields.

| Field | Description                             | Length |
| ----: | --------------------------------------- | -----: |
|     1 | COD. ATS/ASST                           |      3 |
|     2 | COD. STRUTTURA                          |      6 |
|     3 | DATA CONTATTO / DATA INIZIO PRESTAZIONE |      8 |
|     4 | COD. SANIT. ASS.                        |      8 |
|     5 | COD. FISC.                              |     16 |
|     6 | SESSO                                   |      1 |
|     7 | DATA NASCITA                            |      8 |
|     8 | RESIDENZA ANAGRAFICA                    |      6 |
|     9 | CONTATTO UNIVOCO PRESTAZ.               |      8 |
|    10 | PROGRESS. INTERNO PRESCRIZ.             |      2 |
|    11 | DESTINAZIONE RECORD                     |      1 |
|    12 | TIPO RECORD                             |      1 |
|    13 | CAMPO RISERVA                           |     12 |

The validator checks record length, mandatory values, dates, numeric fields and reserved spaces.

The final 12-character reserved field is normalized with spaces. Normalization is written back to the original file.

### RIA FAM2

RIA FAM2 records have a fixed length of 218 characters and contain 45 fields.

The format includes:

- Patient and prescription information.
- Booking and contact dates.
- Prescriber and service information.
- Procedures and related quantities.
- Priority and exemption information.
- Tariffs and amounts.
- Prescription identifiers and reserved fields.

The final reserved field consists of 6 spaces.

FAM2 validation is implemented independently of FAM1. Cross-validation between the two formats can be added separately.

### FE1

FE1 records have a fixed length of 189 characters and contain 30 fields.

The format includes:

- Healthcare authority and facility identification.
- Reporting period.
- Guest identification and demographic information.
- Admission and placement classification.
- Treatment condition dates.
- Attendance and absence information.
- Treatment counts and thresholds.
- Daily treatment tariffs.
- Budget and ticket amounts.

Important field formats include:

| Field | Description                               | Length |
| ----: | ----------------------------------------- | -----: |
|     4 | Reporting period (`AAAA_01` to `AAAA_04`) |      7 |
|     5 | Guest identification code                 |     32 |
|     6 | Date of birth (`AAAAMMGG`)                |      8 |
|    15 | Condition start date (`AAAAMMGG`)         |      8 |
|    16 | Condition end date (`AAAAMMGG` or spaces) |      8 |
|    20 | Total treatments                          |      3 |
| 21–23 | Treatment counts                          | 3 each |
| 24–30 | Tariffs and ticket amounts                | 8 each |

Monetary values use an 8-character numeric representation without decimal separators. The final two digits represent cents.

Example:

```text
00455000
```

represents €4,550.00.

The FE1 validator is maintained in its own package, independently of the RIA formats.

## Validation results

The CLI returns the following exit codes:

| Exit code | Meaning                                 |
| --------: | --------------------------------------- |
|         0 | Validation completed successfully       |
|         1 | Validation failed or processing error   |
|         2 | Invalid arguments or unsupported format |

Validation reports include the total number of records, valid records, invalid records and detected issues.

## Project structure

```text
flux/
├── cmd/
│   └── flux/
│       └── main.go
├── internal/
│   ├── riafam1/
│   │   ├── record.go
│   │   └── validate.go
│   ├── riafam2/
│   │   ├── record.go
│   │   └── validate.go
│   └── fe1/
│       ├── record.go
│       └── validate.go
├── go.mod
└── README.md
```

Each format has its own record definition, parsing logic and validation implementation.

The CLI is responsible for selecting the appropriate validator based on the supplied format alias.

## Build

Build for the current platform:

```bash
go build -o flux ./cmd/flux
```

Cross-compile for Windows:

```bash
GOOS=windows GOARCH=amd64 go build -o flux.exe ./cmd/flux
```

Cross-compile for Linux:

```bash
GOOS=linux GOARCH=amd64 go build -o flux ./cmd/flux
```

Cross-compile for macOS Intel:

```bash
GOOS=darwin GOARCH=amd64 go build -o flux ./cmd/flux
```

Cross-compile for macOS Apple Silicon:

```bash
GOOS=darwin GOARCH=arm64 go build -o flux ./cmd/flux
```

## Technology

- Go
- Go standard library

## License

TBD

# Flux

**Flux** is a command-line tool written in Go for validating fixed-width healthcare data files.

It checks file structure, field lengths, field formats and data consistency according to the specifications of each supported format.

## Supported formats

| Format | Description | Status |
|---|---|---|
| RIA | Healthcare services reporting | In development |
| FE1 | FE1 reporting | Planned |
| FE2 | FE2 reporting | Planned |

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
flux <format> <file>
```

### Available formats

| Option | Description |
|---|---|
| `-ria` | Validate RIA files |
| `-fe1` | Validate FE1 files |
| `-fe2` | Validate FE2 files |

### Examples

Validate an RIA file:

```bash
flux -ria file.txt
```

Validate an FE1 file:

```bash
flux -fe1 file.txt
```

Validate an FE2 file:

```bash
flux -fe2 file.txt
```

Display usage instructions:

```bash
flux
flux -h
flux --help
```

## RIA format

The RIA validator checks fixed-width records according to the following specification.

**Record length: 80 characters**

| # | Field | Length |
|---:|---|---:|
| 1 | COD. ATSASST | 3 |
| 2 | COD. STRUTTURA | 6 |
| 3 | DATA CONTATTO | 8 |
| 4 | COD. SANIT. ASS. | 8 |
| 5 | COD. FISC. | 16 |
| 6 | SESSO | 1 |
| 7 | DATA NASCITA | 8 |
| 8 | RESIDENZA ANAGRAFICA | 6 |
| 9 | CONTATTO UNIVOCO PRESTAZ. | 8 |
| 10 | PROGRESS. INTERNO PRESCRIZ. | 2 |
| 11 | DESTINAZIONE RECORD | 1 |
| 12 | TIPO RECORD | 1 |
| 13 | CAMPO RISERVA | 12 |

### Field specifications

- ATSASST code: `327`
- Structure code: `030428`
- Contact date: `DDMMYYYY`
- Healthcare assistance code: 8 spaces allowed
- Tax code: 16 characters
- Sex: `1` (male) or `2` (female)
- Birth date: `DDMMYYYY`
- Residence: 6-digit ISTAT municipality code
- Unique service contact: 8-digit progressive number
- Internal prescription progressive: `00`
- Record destination: 1 space
- Record type: `1`
- Reserved field: 12 spaces

## Project structure

```text
flux/
├── cmd/
│   └── flux/
│       └── main.go
├── internal/
│   ├── cli/
│   │   └── cli.go
│   └── ria/
│       └── ria.go
├── go.mod
└── README.md
```

## Technology

- Go
- Go standard library

No external dependencies are required.

## License

To be defined.

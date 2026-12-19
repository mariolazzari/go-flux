# Flux

**Flux** is a command-line tool written in Go for validating and normalizing fixed-width healthcare data files.

It checks record structure, field lengths, field formats and data consistency according to the specifications of each supported format.

## Supported formats

| Format   | Extended option | Short option | Status         |
| -------- | --------------- | ------------ | -------------- |
| RIA FAM1 | `-riafam1`      | `-r1`        | In development |
| RIA FAM2 | `-riafam2`      | `-r2`        | In development |
| FE1      | `-fe1`          | `-f1`        | Planned        |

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

| Option            | Description                           |
| ----------------- | ------------------------------------- |
| `-riafam1`, `-r1` | Validate and normalize RIA FAM1 files |
| `-riafam2`, `-r2` | Validate and normalize RIA FAM2 files |
| `-fe1`, `-f1`     | Validate FE1 files                    |

### Examples

RIA FAM1:

```bash
flux -riafam1 file.txt
flux -r1 file.txt
```

RIA FAM2:

```bash
flux -riafam2 file.txt
flux -r2 file.txt
```

FE1:

```bash
flux -fe1 file.txt
flux -f1 file.txt
```

Display usage instructions:

```bash
flux
flux -h
flux --help
```

## RIA FAM1 format

RIA FAM1 uses fixed-width records.

**Record length: 80 bytes**

|   # | Field                       | Length |
| --: | --------------------------- | -----: |
|   1 | COD. ATSASST                |      3 |
|   2 | COD. STRUTTURA              |      6 |
|   3 | DATA CONTATTO               |      8 |
|   4 | COD. SANIT. ASS.            |      8 |
|   5 | COD. FISC.                  |     16 |
|   6 | SESSO                       |      1 |
|   7 | DATA NASCITA                |      8 |
|   8 | RESIDENZA ANAGRAFICA        |      6 |
|   9 | CONTATTO UNIVOCO PRESTAZ.   |      8 |
|  10 | PROGRESS. INTERNO PRESCRIZ. |      2 |
|  11 | DESTINAZIONE RECORD         |      1 |
|  12 | TIPO RECORD                 |      1 |
|  13 | CAMPO RISERVA               |     12 |

### Field specifications

| Field                       | Validation                           |
| --------------------------- | ------------------------------------ |
| COD. ATSASST                | `327`                                |
| COD. STRUTTURA              | `030428`                             |
| DATA CONTATTO               | Valid date, `DDMMYYYY`               |
| COD. SANIT. ASS.            | 8 spaces allowed                     |
| COD. FISC.                  | 16 uppercase alphanumeric characters |
| SESSO                       | `1` (male) or `2` (female)           |
| DATA NASCITA                | Valid date, `DDMMYYYY`               |
| RESIDENZA ANAGRAFICA        | 6 digits                             |
| CONTATTO UNIVOCO PRESTAZ.   | 8 digits                             |
| PROGRESS. INTERNO PRESCRIZ. | `00`                                 |
| DESTINAZIONE RECORD         | 1 space                              |
| TIPO RECORD                 | `1`                                  |
| CAMPO RISERVA               | 12 spaces                            |

## RIA FAM1 normalization

RIA FAM1 processing includes automatic normalization of the reserved field.

For every record:

1. Trailing spaces are removed.
2. Exactly 12 spaces are appended.
3. The normalized record is validated.
4. The normalized content is written back to the original file.

The resulting record length must be exactly 80 bytes.

**Important:** normalization modifies the original input file. Keep a backup before processing important data.

## RIA FAM2 format

RIA FAM2 uses fixed-width records.

**Record length: 218 bytes**

The format includes 45 fields covering booking information, patient data, prescription details, procedures, costs and record metadata.

The FAM2 validator is being developed independently from FAM1. Its normalization uses a reserved field of 6 spaces.

Detailed field validation rules will be documented as the implementation is finalized.

## FE1 format

FE1 validation is planned.

Its record structure and validation rules will be documented when the format specification is implemented.

## Validation report

Flux reports:

- Total number of records.
- Number of valid records.
- Number of invalid records.
- Line number for each validation error.
- Field name and position.
- Invalid value and error description.

### Exit codes

| Code | Description                                                  |
| ---: | ------------------------------------------------------------ |
|  `0` | Validation successful                                        |
|  `1` | Validation failed or execution error                         |
|  `2` | Invalid command-line arguments or unsupported implementation |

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
│       └── validate.go
├── go.mod
└── README.md
```

Each format has its own Go package, responsible for:

- Record structure and field definitions.
- Fixed-width record parsing.
- Format-specific validation.
- File normalization.
- Validation reporting.

This separation keeps the formats independent and allows future cross-validation between different file types without coupling their parsers.

## Technology

- Go
- Go standard library

No external dependencies are required.

## License

To be defined.

## Build for multiple platforms

Flux supports Windows, Linux and macOS.

Go allows cross-compilation without requiring a separate compiler for each target platform.

### Build for the current platform

```bash
go build -o flux ./cmd/flux
```

### Cross-compilation

Build executables for all supported platforms:

**Windows**

```bash
GOOS=windows GOARCH=amd64 go build -o flux-windows-amd64.exe ./cmd/flux
```

**Linux**

```bash
GOOS=linux GOARCH=amd64 go build -o flux-linux-amd64 ./cmd/flux
```

**macOS Intel**

```bash
GOOS=darwin GOARCH=amd64 go build -o flux-darwin-amd64 ./cmd/flux
```

**macOS Apple Silicon**

```bash
GOOS=darwin GOARCH=arm64 go build -o flux-darwin-arm64 ./cmd/flux
```

### Build matrix

| Operating system | Architecture | Output                   |
| ---------------- | ------------ | ------------------------ |
| Windows          | amd64        | `flux-windows-amd64.exe` |
| Linux            | amd64        | `flux-linux-amd64`       |
| macOS            | amd64        | `flux-darwin-amd64`      |
| macOS            | arm64        | `flux-darwin-arm64`      |

### Build all platforms

Run the following commands from the project root:

```bash
GOOS=windows GOARCH=amd64 go build -o flux-windows-amd64.exe ./cmd/flux

GOOS=linux GOARCH=amd64 go build -o flux-linux-amd64 ./cmd/flux

GOOS=darwin GOARCH=amd64 go build -o flux-darwin-amd64 ./cmd/flux

GOOS=darwin GOARCH=arm64 go build -o flux-darwin-arm64 ./cmd/flux
```

All builds use the Go standard library and do not require external dependencies.

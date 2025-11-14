# PDF Download API

A RESTful API service for downloading PDF files, built with [Goa](https://goa.design/).

## Features

- **Download PDF files** by filename via HTTP GET request
- **List available PDF files** in the server directory
- **Design-first approach** using Goa DSL
- **Auto-generated code** for servers, clients, and OpenAPI documentation
- **Type-safe** endpoints with built-in validation

## Prerequisites

- Go 1.21 or later
- Goa v3 framework (installed automatically via go.mod)

## Installation

1. Clone or navigate to this directory
2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Generate Goa code from design (if needed):
   ```bash
   go run goa.design/goa/v3/cmd/goa gen gosample/design
   ```

## Running the Server

1. Build the server:
   ```bash
   go build -o pdf-server .
   ```

2. Run the server:
   ```bash
   ./pdf-server
   ```

   Or with custom options:
   ```bash
   ./pdf-server -http-port 8080 -pdf-dir ./pdfs
   ```

### Command Line Options

- `-host`: Server host (default: localhost)
- `-http-port`: HTTP port (default: 8080)
- `-pdf-dir`: Directory containing PDF files (default: ./pdfs)
- `-debug`: Enable debug logging
- `-secure`: Use HTTPS (not implemented in this example)

## API Endpoints

### Download PDF

Download a PDF file by filename.

**Request:**
```bash
GET http://localhost:8080/pdf/{filename}
```

**Example:**
```bash
curl http://localhost:8080/pdf/document.pdf -o document.pdf
```

**Response:**
- `200 OK`: PDF file content with `Content-Type: application/pdf` header
- `404 Not Found`: PDF file not found
- `500 Internal Server Error`: Server error

### List PDFs

List all available PDF files.

**Request:**
```bash
GET http://localhost:8080/pdf
```

**Example:**
```bash
curl http://localhost:8080/pdf
```

**Response:**
```json
["document1.pdf", "document2.pdf", "document3.pdf"]
```

## Project Structure

```
.
├── design/
│   └── design.go          # Goa design DSL definition
├── gen/                   # Generated code (do not edit)
│   ├── pdf_download/      # Service interfaces and types
│   └── http/              # HTTP transport layer
├── pdf_download.go        # Service implementation
├── main.go                # Server entry point
├── go.mod                 # Go module dependencies
└── README.md              # This file
```

## Adding PDF Files

Place PDF files in the `pdfs/` directory (or the directory specified by `-pdf-dir`). The server will automatically serve them.

Example:
```bash
mkdir -p pdfs
cp your-file.pdf pdfs/
```

Then access it via:
```bash
curl http://localhost:8080/pdf/your-file.pdf
```

## OpenAPI Documentation

Goa automatically generates OpenAPI specifications:

- `gen/http/openapi.json` - OpenAPI 2.0 (Swagger)
- `gen/http/openapi3.json` - OpenAPI 3.0
- `gen/http/openapi.yaml` - OpenAPI 2.0 YAML
- `gen/http/openapi3.yaml` - OpenAPI 3.0 YAML

You can use these files with tools like Swagger UI or Postman to explore and test the API.

## Security Notes

- The service sanitizes filenames to prevent directory traversal attacks
- Only files with `.pdf` extension are served
- File paths are restricted to the specified PDF directory

## Development

### Modifying the API Design

Edit `design/design.go` and regenerate code:

```bash
go run goa.design/goa/v3/cmd/goa gen gosample/design
```

### Testing

You can test the API using curl or any HTTP client:

```bash
# List PDFs
curl http://localhost:8080/pdf

# Download a PDF
curl http://localhost:8080/pdf/sample.pdf -o sample.pdf
```

## License

This is a sample project for demonstration purposes.


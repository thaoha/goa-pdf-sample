package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gosample/gen/pdf_download"
	"net/http"
)

// pdfDownloadService implements the pdf_download service.
type pdfDownloadService struct {
	pdfDir string
}

// NewPDFDownloadService creates a new pdf-download service.
func NewPDFDownloadService(pdfDir string) pdfdownload.Service {
	// Create PDF directory if it doesn't exist
	if pdfDir == "" {
		pdfDir = "./pdfs"
	}
	os.MkdirAll(pdfDir, 0755)
	return &pdfDownloadService{pdfDir: pdfDir}
}

// Download implements the download method.
func (s *pdfDownloadService) Download(ctx context.Context, p *pdfdownload.DownloadPayload) (*pdfdownload.DownloadResult, error) {
	// Sanitize filename to prevent directory traversal
	filename := filepath.Base(p.Filename)
	if !strings.HasSuffix(strings.ToLower(filename), ".pdf") {
		return nil, fmt.Errorf("file must be a PDF")
	}

	// Construct full path
	fullPath := filepath.Join(s.pdfDir, filename)

	// Check if file exists
	fileInfo, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		// Return a not found error that Goa will map to 404
		return nil, &notFoundError{message: fmt.Sprintf("PDF file not found: %s", filename)}
	}
	if err != nil {
		return nil, fmt.Errorf("error accessing file: %w", err)
	}

	// Read file content
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return &pdfdownload.DownloadResult{
		Length:      fileInfo.Size(),
		ContentType: "application/pdf",
		Data:        data,
	}, nil
}

// List implements the list method.
func (s *pdfDownloadService) List(ctx context.Context) ([]string, error) {
	var files []string

	err := filepath.WalkDir(s.pdfDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".pdf") {
			files = append(files, d.Name())
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error listing PDF files: %w", err)
	}

	return files, nil
}

// notFoundError implements the error interface and indicates a 404 status
type notFoundError struct {
	message string
}

func (e *notFoundError) Error() string {
	return e.message
}

// StatusCode returns the HTTP status code for this error
func (e *notFoundError) StatusCode() int {
	return http.StatusNotFound
}


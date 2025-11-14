package design

import (
	. "goa.design/goa/v3/dsl"
)

// API describes the global properties of the API server.
var _ = API("pdf-download", func() {
	Title("PDF Download Service")
	Description("A service for downloading PDF files")
	Version("1.0")
	Server("pdf-server", func() {
		Host("localhost", func() {
			URI("http://localhost:8080")
		})
	})
})

// PDFDownload service provides endpoints for downloading PDF files
var _ = Service("pdf-download", func() {
	Description("Service for downloading PDF files")

	// Method defines a single service method
	Method("download", func() {
		Description("Download a PDF file by filename")
		
		// Payload defines the input parameters
		Payload(func() {
			Attribute("filename", String, "Name of the PDF file to download", func() {
				Example("document.pdf")
			})
			Required("filename")
		})

		// Result defines the output
		Result(func() {
			Attribute("length", Int64, "Content length", func() {
				Example(1024)
			})
			Attribute("content_type", String, "Content type", func() {
				Example("application/pdf")
			})
			Attribute("data", Bytes, "PDF file content")
			Required("length", "content_type", "data")
		})

		// HTTP defines the HTTP transport mapping
		HTTP(func() {
			GET("/pdf/{filename}")
			Response(StatusOK, func() {
				Header("content_type:Content-Type")
				Header("length:Content-Length")
				Body("data")
			})
			Response(StatusNotFound)
			Response(StatusInternalServerError)
		})
	})

	// List available PDFs
	Method("list", func() {
		Description("List all available PDF files")
		
		Result(ArrayOf(String), func() {
			Example([]string{"document1.pdf", "document2.pdf"})
		})

		HTTP(func() {
			GET("/pdf")
			Response(StatusOK)
			Response(StatusInternalServerError)
		})
	})
})


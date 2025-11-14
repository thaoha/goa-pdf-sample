package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pdfdownload "gosample/gen/pdf_download"
	"gosample/gen/http/pdf_download/server"

	goahttp "goa.design/goa/v3/http"
)

// RequestIDKey is the key used to store request IDs in context
const RequestIDKey = "request-id"

// statusCode implements goahttp.Statuser
type statusCode int

func (s statusCode) StatusCode() int {
	return int(s)
}

func main() {
	// Define command line flags
	var (
		hostF     = flag.String("host", "localhost", "Server host (valid values: localhost)")
		httpPortF = flag.String("http-port", "8080", "HTTP port (overrides host HTTP port specified in service design)")
		dbgF      = flag.Bool("debug", false, "Log request and response bodies")
		pdfDirF   = flag.String("pdf-dir", "./pdfs", "Directory containing PDF files")
	)
	flag.Parse()

	// Setup logger
	var (
		logger *log.Logger
	)
	{
		logger = log.New(os.Stderr, "[pdf-download] ", log.Ltime)
	}

	// Initialize the services
	var (
		pdfDownloadSvc pdfdownload.Service
	)
	{
		pdfDownloadSvc = NewPDFDownloadService(*pdfDirF)
	}

	// Wrap the services with endpoints
	var (
		pdfDownloadEndpoints *pdfdownload.Endpoints
	)
	{
		pdfDownloadEndpoints = pdfdownload.NewEndpoints(pdfDownloadSvc)
	}

	// Provide the transport specific request decoder and response encoder.
	// The goa http package has built-in support for JSON, XML and gob.
	// Other encodings can be used by providing the corresponding codec,
	// see https://pkg.go.dev/goa.design/goa/v3/pkg/codec
	var (
		dec = goahttp.RequestDecoder
		enc = goahttp.ResponseEncoder
	)

	// Build the service HTTP request multiplexer and configure it to serve
	// HTTP requests to the service endpoints.
	var mux goahttp.Muxer
	{
		mux = goahttp.NewMuxer()
	}

	// Wrap the endpoints with the transport specific layers. The generated
	// server packages contains code generated from the design which maps
	// the service input and output data structures to HTTP requests and
	// responses.
	var (
		pdfDownloadServer *server.Server
	)
	{
		eh := errorHandler(logger)
		formatter := errorFormatter()
		pdfDownloadServer = server.New(pdfDownloadEndpoints, mux, dec, enc, eh, formatter)
	}
	// Configure the mux.
	server.Mount(mux, pdfDownloadServer)

	// Wrap the multiplexer with additional middlewares. Middlewares mounted
	// here apply to all the service endpoints.
	var handler http.Handler = mux
	{
		if *dbgF {
			handler = debugMiddleware(handler)
		}
		handler = logMiddleware(logger)(handler)
		handler = requestIDMiddleware(handler)
	}

	// Create channel used by both the signal handler and server goroutines
	// to notify the main goroutine when to stop the server.
	errc := make(chan error, 1)

	// Setup interrupt handler. This optional code configures the process so that
	// SIGINT and SIGTERM signals cause the services to stop gracefully.
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errc <- fmt.Errorf("%s", <-c)
	}()

	// Start HTTP server using default configuration, change the code to
	// configure the server as needed by your service.
	var (
		addr string
	)
	{
		addr = fmt.Sprintf(":%s", *httpPortF)
	}
	go func() {
		errc <- http.ListenAndServe(addr, handler)
	}()

	// Print startup message
	logger.Printf("PDF Download Service starting at http://%s:%s", *hostF, *httpPortF)
	logger.Printf("PDF directory: %s", *pdfDirF)
	logger.Printf("Press Ctrl+C to stop the server")

	// Wait for signal.
	logger.Printf("exiting (%v)", <-errc)
}

// errorHandler returns a function that writes and logs the given error.
// The function also writes and logs the error unique ID so that it's possible
// to correlate.
func errorHandler(logger *log.Logger) func(context.Context, http.ResponseWriter, error) {
	return func(ctx context.Context, w http.ResponseWriter, err error) {
		var id string
		if reqID := ctx.Value(RequestIDKey); reqID != nil {
			id = reqID.(string)
		} else {
			id = "unknown"
		}
		w.Write([]byte(fmt.Sprintf("{\"error\": %q, \"id\": %q}", err.Error(), id)))
		logger.Printf("[%s] ERROR: %s", id, err.Error())
	}
}

// logMiddleware returns a middleware that logs HTTP requests.
func logMiddleware(logger *log.Logger) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			h.ServeHTTP(w, r)
			logger.Printf("method=%s url=%s status=%d time=%s", r.Method, r.URL.String(), getStatusCode(w), time.Since(start))
		})
	}
}

// debugMiddleware enables debug logging of request and response bodies.
func debugMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log request body
		log.Printf("Request: %s %s", r.Method, r.URL.String())
		h.ServeHTTP(w, r)
	})
}

// requestIDMiddleware adds a unique request ID to the context.
func requestIDMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := fmt.Sprintf("%d", time.Now().UnixNano())
		ctx := context.WithValue(r.Context(), RequestIDKey, reqID)
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

// errorFormatter returns a function that formats errors for HTTP responses.
// It checks if the error implements a StatusCode() method to determine the HTTP status.
func errorFormatter() func(context.Context, error) goahttp.Statuser {
	return func(ctx context.Context, err error) goahttp.Statuser {
		// Check if error implements StatusCode() method
		if statusErr, ok := err.(interface{ StatusCode() int }); ok {
			return statusCode(statusErr.StatusCode())
		}
		// Default to 500 for unknown errors
		return statusCode(http.StatusInternalServerError)
	}
}

// getStatusCode extracts the status code from the response writer.
func getStatusCode(w http.ResponseWriter) int {
	// This is a simple implementation. In production, you might want to use
	// a response writer wrapper to track the status code.
	return http.StatusOK
}


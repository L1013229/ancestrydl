package ancestry

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

const (
	httpLogPath = "http_log.txt"
	redacted    = "[redacted]"
)

// loggedHeaders are the headers whose values are safe to write. Every other
// header is logged by name only, so a new credential header stays out of the log.
var loggedHeaders = []string{
	"Accept", "Cache-Control", "Content-Encoding", "Content-Length", "Content-Type",
	"Date", "Retry-After", "User-Agent",
}

// loggingTransport is an http.RoundTripper that logs the outline of each
// request and response, without credentials or bodies.
type loggingTransport struct {
	transport http.RoundTripper
	logFile   *os.File
}

// newLoggingTransport creates a new loggingTransport.
func newLoggingTransport(transport http.RoundTripper) (*loggingTransport, error) {
	// Removing any earlier log and creating a new file, rather than writing into the
	// old one, keeps this run away from anyone who already has the old file open.
	if err := os.Remove(httpLogPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("failed to remove earlier log file: %w", err)
	}
	logFile, err := os.OpenFile(httpLogPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	return &loggingTransport{
		transport: transport,
		logFile:   logFile,
	}, nil
}

// RoundTrip executes a single HTTP transaction, logging the request and response.
func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.log(fmt.Sprintf("\n=== REQUEST: %s %s ===\nTime: %s\n%sBody: %s\n",
		req.Method, redactURL(req.URL), time.Now().Format(time.RFC3339),
		redactHeaders(req.Header), bodySize(req.ContentLength)))

	resp, err := t.transport.RoundTrip(req)
	if err != nil {
		t.log(fmt.Sprintf("--- Request failed: %v ---\n\n", err))
		return nil, err
	}

	t.log(fmt.Sprintf("=== RESPONSE: %d ===\nTime: %s\n%sBody: %s\n%s\n\n",
		resp.StatusCode, time.Now().Format(time.RFC3339),
		redactHeaders(resp.Header), bodySize(resp.ContentLength), strings.Repeat("=", 40)))

	return resp, nil
}

// redactURL keeps the path and the query parameter names.
func redactURL(u *url.URL) string {
	clean := url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}
	query := u.Query()
	names := make([]string, 0, len(query))
	for name := range query {
		names = append(names, url.QueryEscape(name)+"="+redacted)
	}
	slices.Sort(names)
	clean.RawQuery = strings.Join(names, "&")
	return clean.String()
}

func redactHeaders(headers http.Header) string {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	slices.Sort(names)

	var out strings.Builder
	for _, name := range names {
		value := redacted
		if slices.Contains(loggedHeaders, http.CanonicalHeaderKey(name)) {
			value = strings.Join(headers[name], ", ")
		}
		fmt.Fprintf(&out, "%s: %s\n", name, value)
	}
	return out.String()
}

func bodySize(length int64) string {
	if length < 0 {
		return "size not declared"
	}
	return fmt.Sprintf("%d bytes", length)
}

// Close closes the log file.
func (t *loggingTransport) Close() error {
	if t.logFile != nil {
		return t.logFile.Close()
	}
	return nil
}

func (t *loggingTransport) log(msg string) {
	_, err := t.logFile.WriteString(msg)
	if err != nil {
		// Handle the error, e.g., log it to stderr
		_, _ = fmt.Fprintf(os.Stderr, "--- Failed to write to log file: %v ---\n", err)
	}
}

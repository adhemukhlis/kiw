// Package client performs the outgoing HTTP requests for kiw.
package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"kiw/config"
)

// FetchResult holds the outcome of an HTTP request.
type FetchResult struct {
	Status string // e.g. "200 OK • 80ms"
	Body   string
	Err    string
}

// New returns an *http.Client with the configured timeout and connection reuse.
func New() *http.Client {
	return &http.Client{Timeout: config.HTTPTimeout}
}

// Do performs an HTTP request and returns a FetchResult.
// It normalises rawURL (prepends https:// when no scheme is present).
func Do(ctx context.Context, c *http.Client, method, rawURL string) FetchResult {
	rawURL = normaliseURL(rawURL)

	req, err := http.NewRequestWithContext(ctx, method, rawURL, http.NoBody)
	if err != nil {
		return FetchResult{Err: config.TextErrBuildRequest + err.Error()}
	}

	start := time.Now()
	resp, err := c.Do(req)
	if errors.Is(err, context.Canceled) {
		return FetchResult{Err: config.TextRequestCanceled}
	}
	if err != nil {
		return FetchResult{Err: config.TextErrRequestFail + err.Error()}
	}

	b, err := io.ReadAll(resp.Body)
	elapsed := time.Since(start)
	closeErr := resp.Body.Close()
	if errors.Is(err, context.Canceled) {
		return FetchResult{Err: config.TextRequestCanceled}
	}
	if err != nil {
		return FetchResult{Err: config.TextErrReadBody + err.Error()}
	}
	if closeErr != nil {
		return FetchResult{Err: config.TextErrCloseBody + closeErr.Error()}
	}

	return FetchResult{
		Status: fmt.Sprintf("%s • %dms", resp.Status, elapsed.Milliseconds()),
		Body:   string(b),
	}
}

// normaliseURL prepends "https://" when rawURL has no scheme.
func normaliseURL(rawURL string) string {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return "https://" + rawURL
	}
	return rawURL
}

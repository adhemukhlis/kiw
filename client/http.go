package client

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"kiw/config"
)

// FetchResult holds the outcome of an HTTP request.
type FetchResult struct {
	Body string
	Err  string
}

// New returns an *http.Client with the configured timeout and connection reuse.
func New() *http.Client {
	return &http.Client{Timeout: config.HTTPTimeout}
}

// Do performs an HTTP request and returns a FetchResult.
// It normalises rawURL (prepends https:// when no scheme is present).
func Do(c *http.Client, method, rawURL string) FetchResult {
	rawURL = normaliseURL(rawURL)

	req, err := http.NewRequest(method, rawURL, nil)
	if err != nil {
		return FetchResult{Err: "Request error: " + err.Error()}
	}

	resp, err := c.Do(req)
	if err != nil {
		return FetchResult{Err: "Request gagal: " + err.Error()}
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return FetchResult{Err: "Gagal membaca response: " + err.Error()}
	}

	return FetchResult{Body: fmt.Sprintf("%s\n\n%s", resp.Status, b)}
}

// normaliseURL prepends "https://" when rawURL has no scheme.
func normaliseURL(rawURL string) string {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return "https://" + rawURL
	}
	return rawURL
}

// Package downloader fetches a remote file over HTTPS to a local temp file.
package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var client = &http.Client{Timeout: 60 * time.Second}

// Download fetches url and writes it to a temporary file.
// Returns the local file path. Caller is responsible for deletion when done.
func Download(url string) (string, error) {
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server returned %s", resp.Status)
	}

	// Derive a filename from the URL, fallback to generic name.
	base := filepath.Base(url)
	if base == "" || base == "." || base == "/" {
		base = "document.pdf"
	}

	tmp, err := os.CreateTemp("", "webspool-*-"+base)
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	defer tmp.Close()

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("write temp file: %w", err)
	}

	return tmp.Name(), nil
}
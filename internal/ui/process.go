package ui

import (
	"fmt"
	"strings"

	"webspool/internal/downloader"
	"webspool/internal/printer"
)

// processURL downloads and prints the PDF described by rawURL.
// statusFn is called with progress messages (safe to call from any goroutine).
func processURL(rawURL string, statusFn func(string)) {
	fileURL := strings.TrimPrefix(rawURL, "webspool://")
	if !strings.HasPrefix(fileURL, "http") {
		fileURL = "https://" + fileURL
	}

	statusFn(fmt.Sprintf("Downloading %s …", fileURL))
	path, err := downloader.Download(fileURL)
	if err != nil {
		statusFn("ERROR download: " + err.Error())
		return
	}

	statusFn(fmt.Sprintf("Printing %s …", path))
	if err := printer.Print(path); err != nil {
		statusFn("ERROR print: " + err.Error())
		return
	}

	statusFn("✓ Done")
}
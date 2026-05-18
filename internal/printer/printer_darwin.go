//go:build darwin

package printer

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func printDefault(path, printerName string) error {
	if printerName != "" {
		return run("lpr", "-P", printerName, path)
	}

	// No printer — copy to Desktop and open in Preview
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("could not find home directory: %w", err)
	}

	timestamp := time.Now().Format("20060102-150405")
	outPath := filepath.Join(home, "Desktop", fmt.Sprintf("webspool-%s.pdf", timestamp))

	if err := run("cp", path, outPath); err != nil {
		return err
	}

	return run("open", "-a", "Preview", outPath)
}
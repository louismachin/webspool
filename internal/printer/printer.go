// Package printer sends a local PDF file to the printer.
//
// Strategy (in order):
//  1. Foxit Reader (if installed and configured)
//  2. Platform default: SumatraPDF on Windows, lpr on macOS
//
// The path to Foxit (or any other reader) can be overridden at runtime
// via Config.
package printer

import (
	"fmt"
	"os/exec"
)

// Config holds the user-configurable print settings.
// Zero value selects platform defaults.
type Config struct {
	// FoxitPath is the full path to the Foxit Reader executable.
	// Leave empty to use the platform default.
	FoxitPath string

	// PrinterName optionally selects a named printer.
	// Empty means the system default printer.
	PrinterName string
}

var active Config

// SetConfig updates the active printer configuration.
func SetConfig(c Config) { active = c }

// GetConfig returns the active printer configuration.
func GetConfig() Config { return active }

// Print sends path to the printer using the active Config.
func Print(path string) error {
	if active.FoxitPath != "" {
		return printWithFoxit(path, active.FoxitPath, active.PrinterName)
	}
	return printDefault(path, active.PrinterName)
}

// printWithFoxit uses Foxit Reader's /p (silent print) flag.
func printWithFoxit(path, foxitExe, printerName string) error {
	var args []string
	if printerName != "" {
		// Foxit: FoxitPDFReader.exe /p /h file printer
		args = []string{"/p", "/h", path, printerName}
	} else {
		args = []string{"/p", "/h", path}
	}
	return run(foxitExe, args...)
}

// printDefault is implemented per-platform in printer_darwin.go / printer_windows.go
// func printDefault(path, printerName string) error {
// 	return fmt.Errorf("unsupported OS")
// }

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w\noutput: %s", name, err, out)
	}
	return nil
}
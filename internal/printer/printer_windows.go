//go:build windows

package printer

import "os/exec"

// printWindows prints via SumatraPDF (silent, no UI) or falls back to
// the shell "print" verb which uses the Windows default PDF handler.
func printWindows(path, printerName string) error {
	// Try SumatraPDF first — it supports silent printing with a named printer.
	sumatra, err := findSumatra()
	if err == nil {
		args := []string{"-print-to-default", "-silent", path}
		if printerName != "" {
			args = []string{"-print-to", printerName, "-silent", path}
		}
		return run(sumatra, args...)
	}

	// Fall back to Windows shell print verb (opens the default PDF app).
	// This is noisier (may show a dialog) but requires nothing extra installed.
	args := []string{"/c", "start", "", "/wait", path}
	if printerName != "" {
		// rundll32 printui.dll can target a printer but is complex;
		// for now, warn and use default.
		_ = printerName
	}
	return run("cmd.exe", args...)
}

func findSumatra() (string, error) {
	// Common install locations
	candidates := []string{
		`C:\Program Files\SumatraPDF\SumatraPDF.exe`,
		`C:\Program Files (x86)\SumatraPDF\SumatraPDF.exe`,
	}
	for _, p := range candidates {
		if path, err := exec.LookPath(p); err == nil {
			return path, nil
		}
	}
	// Also check PATH
	return exec.LookPath("SumatraPDF.exe")
}
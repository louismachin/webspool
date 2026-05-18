//go:build windows

package urlhandler

func Register(fn func(string)) {
	// Windows receives the URL as a CLI argument, handled in main.go
}
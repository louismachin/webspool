// Package ipc provides single-instance coordination.
//
// When a webspool:// link is clicked the OS launches a fresh process.
// We use a localhost TCP socket so the second process can hand the URL to
// the already-running primary and then exit immediately.
package ipc

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

const port = "127.0.0.1:27842"

// SendURL attempts to deliver url to an already-running instance.
// Returns true if successful (another instance accepted it).
func SendURL(url string) bool {
	conn, err := net.DialTimeout("tcp", port, 500*time.Millisecond)
	if err != nil {
		return false // no listener — we are the first instance
	}
	defer conn.Close()
	fmt.Fprintln(conn, url)
	return true
}

// ListenForURLs starts a TCP server and calls handler for every URL received.
// Blocks until the listener fails; run in a goroutine.
func ListenForURLs(handler func(string)) error {
	ln, err := net.Listen("tcp", port)
	if err != nil {
		return fmt.Errorf("ipc listen: %w", err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go func(c net.Conn) {
			defer c.Close()
			scanner := bufio.NewScanner(c)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line != "" {
					handler(line)
				}
			}
		}(conn)
	}
}
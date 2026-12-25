//go:build !windows

package cli

import (
	"io"
	"os"
)

func isTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != ""
}

func clearConsole(file *os.File) error {
	_, err := io.WriteString(file, "\x1b[2J\x1b[3J\x1b[H")
	return err
}

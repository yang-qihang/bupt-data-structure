package cli

import (
	"fmt"
	"io"
	"os"
	"runtime"
)

// Enable page navigation only when both streams are terminals.
// This keeps escape sequences and pause prompts out of pipes and log files.
func newScreenClearer(in io.Reader, out io.Writer) func() error {
	// The following two type assertions check whether the underlying
	// input and output are OS file objects.
	input, inputIsFile := in.(*os.File)
	output, outputIsFile := out.(*os.File)

	// Then, it goes on to
	// check whether they correspond to terminals rather than ordinary files or pipes
	if !inputIsFile || !outputIsFile ||
		!isTerminal(input) || !isTerminal(output) {
		return nil
	}
	if runtime.GOOS != "windows" && os.Getenv("TERM") == "dumb" {
		return nil
	}

	return func() error {
		return clearConsole(output)
	}
}

func (a *App) startPage(title string) error {
	if a.clearScreen != nil {
		if err := a.clearScreen(); err != nil {
			return fmt.Errorf("clear screen: %w", err)
		}
	}
	_, err := fmt.Fprintln(a.out, title)
	return err
}

package cli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"

	"golang.org/x/term"
)

// Enable page navigation only when both streams are real terminals.
// This keeps escape sequences and pause prompts out of pipes and log files.
func newScreenClearer(in io.Reader, out io.Writer) func() error {
	input, inputIsFile := in.(*os.File)
	output, outputIsFile := out.(*os.File)
	if !inputIsFile || !outputIsFile ||
		!term.IsTerminal(int(input.Fd())) || !term.IsTerminal(int(output.Fd())) {
		return nil
	}
	if runtime.GOOS != "windows" && os.Getenv("TERM") == "dumb" {
		return nil
	}

	return func() error {
		if runtime.GOOS == "windows" {
			// cls works in Windows consoles, including those without ANSI support.
			command := exec.Command("cmd.exe", "/c", "cls")
			command.Stdout = output
			command.Stderr = output
			return command.Run()
		}
		// Clear the visible page (2J), discard saved scrollback (3J), then
		// move the cursor to the top-left corner (H). Clearing only the page
		// leaves previous output accessible by scrolling upward.
		// No external `clear` executable is needed.
		_, err := io.WriteString(output, "\x1b[2J\x1b[3J\x1b[H")
		return err
	}
}

func (a *App) startPage(title string) error {
	if a.clearScreen != nil {
		if err := a.clearScreen(); err != nil {
			return fmt.Errorf("clear screen: %w", err)
		}
	}
	fmt.Fprintln(a.out, title)
	return nil
}

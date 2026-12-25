package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

type App struct {
	in  *bufio.Reader
	out io.Writer
	// Nil for redirected streams; otherwise clears the interactive terminal.
	clearScreen func() error
}

func New(in io.Reader, out io.Writer) *App {
	return &App{
		in:          bufio.NewReader(in),
		out:         out,
		clearScreen: newScreenClearer(in, out),
	}
}

// Run is the entry point for callers that do not need to retain an App.
func Run(in io.Reader, out io.Writer) error {
	return New(in, out).Run()
}

func (a *App) Run() error {
	pageTitles := [...]string{
		"", "Compare sorting algorithms", "Student grade statistics",
		"Compare different input sizes", "Test sorting stability",
	}

	for {
		if err := a.startPage("Sorting Lab"); err != nil {
			return err
		}
		a.printMenu()

		choice, err := a.readInt("Choose an operation (0-4): ", 0, 4)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if choice == 0 {
			fmt.Fprintln(a.out, "Goodbye!")
			return nil
		}

		if err := a.startPage(pageTitles[choice]); err != nil {
			return err
		}

		switch choice {
		case 1:
			err = a.runComparison()
		case 2:
			err = a.runStudentRanking()
		case 3:
			err = a.runScaling()
		case 4:
			err = a.runStability()
		}

		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			a.printError(err)
		}

		// Keep results visible until the user chooses to return.
		// Scripts and tests do not need to supply extra blank lines.
		if a.clearScreen != nil {
			_, err := a.readLine("\nPress Enter to return to the menu...")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				return err
			}
		}
	}
}

func (a *App) printMenu() {
	fmt.Fprintln(a.out, "\n1. Compare sorting algorithms")
	fmt.Fprintln(a.out, "2. Student grade statistics")
	fmt.Fprintln(a.out, "3. Compare different input sizes")
	fmt.Fprintln(a.out, "4. Test sorting stability")
	fmt.Fprintln(a.out, "0. Exit")
}

func (a *App) printError(err error) {
	fmt.Fprintf(a.out, "Error: %v\n", err)
}

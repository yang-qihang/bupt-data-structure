// This file contains reusable helpers for reading and validating input.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func (a *App) readLine(prompt string) (string, error) {
	fmt.Fprint(a.out, prompt)
	line, err := a.in.ReadString('\n')
	// A final line without a newline is still valid input.
	if err != nil && !(errors.Is(err, io.EOF) && len(line) > 0) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func (a *App) readInt(prompt string, min, max int) (int, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return 0, err
		}
		value, err := strconv.Atoi(line)
		if err != nil || value < min || value > max {
			fmt.Fprintf(a.out, "Enter one integer between %d and %d.\n", min, max)
			continue
		}
		return value, nil
	}
}

func (a *App) readSeed(prompt string) (int64, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return 0, err
		}
		if line == "" {
			return 42, nil
		}
		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			fmt.Fprintln(a.out, "Enter a signed 64-bit integer, or press Enter for 42.")
			continue
		}
		return value, nil
	}
}

func (a *App) readNonEmpty(prompt string) (string, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return "", err
		}
		if line != "" {
			return line, nil
		}
		fmt.Fprintln(a.out, "This field cannot be empty.")
	}
}

// readInts reads a whitespace-separated list of integers.
func (a *App) readInts(prompt string, minCount, maxCount int) ([]int, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return nil, err
		}

		fields := strings.Fields(line)
		if len(fields) < minCount || len(fields) > maxCount {
			fmt.Fprintf(a.out, "Enter between %d and %d integers.\n", minCount, maxCount)
			continue
		}

		values := make([]int, 0, len(fields))
		valid := true
		for _, field := range fields {
			value, err := strconv.Atoi(field)
			if err != nil {
				fmt.Fprintf(a.out, "Invalid integer: %q.\n", field)
				valid = false
				break
			}
			values = append(values, value)
		}

		if valid {
			return values, nil
		}
	}
}

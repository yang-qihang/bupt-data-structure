package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var errCancelled = errors.New("operation cancelled; existing data kept")

func (a *App) readLine(prompt string) (string, error) {
	fmt.Fprint(a.out, prompt)
	line, err := a.in.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && len(line) > 0) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func (a *App) readInt(prompt string, low, high int) (int, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return 0, err
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < low || n > high {
			fmt.Fprintf(a.out, "Enter one integer between %d and %d.\n", low, high)
			continue
		}
		return n, nil
	}
}

func (a *App) readKey(prompt string) (int, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return 0, err
		}
		if strings.EqualFold(line, "cancel") {
			return 0, errCancelled
		}
		n, err := strconv.Atoi(line)
		if err == nil {
			return n, nil
		}
		fmt.Fprintln(a.out, "Enter one integer, or 'cancel' to return.")
	}
}

func parseKeys(line string) ([]int, error) {
	fields := strings.Fields(line)
	if len(fields) > 100 {
		return nil, fmt.Errorf("at most 100 keys are allowed")
	}
	keys := make([]int, 0, len(fields))
	for _, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("invalid integer: %s", field)
		}
		keys = append(keys, n)
	}
	return keys, nil
}

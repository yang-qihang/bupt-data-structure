package cli

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func runScript(t *testing.T, script string) (*App, string) {
	t.Helper()
	var out bytes.Buffer
	app := New(strings.NewReader(script), &out)
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	if strings.Contains(text, "\x1b") || strings.Contains(text, "Press Enter") {
		t.Fatal("interactive controls leaked into redirected output")
	}
	return app, text
}

func TestTreeSessionAndNavigation(t *testing.T) {
	app, text := runScript(t, "1\n4\n1\n50 30 70 20 40 60 80 65\n4\n65\n4\n55\n5\n30\n6\n50\n3\n0\n2\n1\n0\n1\n2\n0\n0")
	for _, expected := range []string{"create a tree first", "Search length: 4", "Search length: 3", "Duplicate key; tree unchanged.", "Key deleted.", "Successful ASL:", "Goodbye!"} {
		if !strings.Contains(text, expected) {
			t.Fatal(expected)
		}
	}
	if app.tree.Size() != 7 || app.tree.Search(50).Found || app.table == nil {
		t.Fatal("state lost")
	}
}

func TestInvalidInputAndCancelledReplacement(t *testing.T) {
	app, text := runScript(t, "bad\n9\n1\n1\n2 1 3\n1\n2 bad\ncancel\n4\nnot-an-int\n2\n0\n2\n1\n2\nNo separator\nSomeone | bad1\nFirst | a\nDuplicate | A\ncancel\n0\n0\n")
	for _, expected := range []string{"Enter one integer between", "invalid integer", "Enter one integer, or 'cancel'", "Duplicate pinyin key"} {
		if !strings.Contains(text, expected) {
			t.Fatal(expected)
		}
	}
	if app.tree.Size() != 3 || len(app.table.Records()) != 30 {
		t.Fatal("replacement changed old data")
	}
}

func TestHashSession(t *testing.T) {
	_, text := runScript(t, "2\n4\n1\n3\n4\nA-LAN-TU-LING\n4\nno such person\n4\n图灵\n5\n6\n7\n8\n0\n0\n")
	for _, expected := range []string{"build a table first", "Name: 阿兰·图灵", "Found: false", "pinyin must contain English letters", "Weighted", "Double hashing", "First collision-free prime modulus", "30. 罗伯特·卡恩"} {
		if !strings.Contains(text, expected) {
			t.Fatal(expected)
		}
	}
}

func TestCustomThirtyNames(t *testing.T) {
	var input strings.Builder
	input.WriteString("2\n2\n")
	for i := 0; i < 30; i++ {
		fmt.Fprintf(&input, "Person %d | a%c%c\n", i, 'a'+rune(i/26), 'a'+rune(i%26))
	}
	input.WriteString("4\naaa\n0\n0\n")
	app, text := runScript(t, input.String())
	if app.table == nil || !strings.Contains(text, "Name: Person 0") {
		t.Fatal(text)
	}
}

func TestEOFAtInputStages(t *testing.T) {
	for _, script := range []string{"", "1\n", "1\n1\n", "1\n1\n1 2\n4\n", "2\n2\nName | a\n", "2\n1\n4\n", "0"} {
		runScript(t, script)
	}
}

func TestEmptyTreeAndKeyValidation(t *testing.T) {
	app, text := runScript(t, "1\n1\n\n4\n1\n5\n-1\n6\n-1\n2\n0\n0\n")
	if app.tree.Size() != 0 || !strings.Contains(text, "Search length: 0") || !strings.Contains(text, "(empty tree)") {
		t.Fatal(text)
	}
	if _, err := parseKeys(strings.Repeat("1 ", 101)); err == nil {
		t.Fatal("overlong tree input")
	}
}

func TestInteractivePageTransitions(t *testing.T) {
	var out bytes.Buffer
	// Include the Enter used to dismiss each operation's result page.
	app := New(strings.NewReader("1\n1\n2 1 3\n\n4\n3\n\n0\n0\n"), &out)
	clears := 0
	app.clearScreen = func() error { clears++; return nil }
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if clears != 7 {
		t.Fatalf("expected 7 fresh pages; got %d", clears)
	}
	if strings.Count(out.String(), "Press Enter to return") != 2 {
		t.Fatal("result pages did not pause")
	}
}

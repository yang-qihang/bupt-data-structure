package cli

import (
	"os"
	"testing"
	"unsafe"
)

// Verify the native clear operation against a private console screen buffer.
// The user's active buffer is never selected or modified by this test.
func TestClearWindowsConsoleBuffer(t *testing.T) {
	create := consoleAPI.NewProc("CreateConsoleScreenBuffer")
	makeBuffer := func() uintptr {
		handle, _, _ := create.Call(0xC0000000, 3, 0, 1, 0)
		return handle
	}
	handle := makeBuffer()
	if handle == ^uintptr(0) {
		if err := consoleCall("AllocConsole"); err != nil {
			t.Skipf("no private test console: %v", err)
		}
		defer consoleAPI.NewProc("FreeConsole").Call()
		handle = makeBuffer()
	}
	if handle == ^uintptr(0) {
		t.Fatal("CreateConsoleScreenBuffer failed")
	}
	file := os.NewFile(handle, "private test console")
	defer file.Close()
	if !isTerminal(file) {
		t.Fatal("console output not recognized")
	}
	var info consoleInfo
	if err := consoleCall("GetConsoleScreenBufferInfo", handle, uintptr(unsafe.Pointer(&info))); err != nil {
		t.Fatal(err)
	}
	count := uint32(info.Size.X) * uint32(info.Size.Y)
	var written uint32
	// Put history throughout the buffer, not only in the visible viewport.
	if err := consoleCall("FillConsoleOutputCharacterW", handle, uintptr('X'), uintptr(count), 0, uintptr(unsafe.Pointer(&written))); err != nil {
		t.Fatal(err)
	}
	if err := clearConsole(file); err != nil {
		t.Fatal(err)
	}
	text := make([]uint16, count)
	var read uint32
	if err := consoleCall("ReadConsoleOutputCharacterW", handle, uintptr(unsafe.Pointer(&text[0])), uintptr(count), 0, uintptr(unsafe.Pointer(&read))); err != nil {
		t.Fatal(err)
	}
	if read != count {
		t.Fatalf("read %d of %d cells", read, count)
	}
	for i, c := range text {
		if c != ' ' {
			t.Fatalf("uncleared history at %d: %U", i, c)
		}
	}
	if err := consoleCall("GetConsoleScreenBufferInfo", handle, uintptr(unsafe.Pointer(&info))); err != nil {
		t.Fatal(err)
	}
	if info.Cursor.X != 0 || info.Cursor.Y != 0 {
		t.Fatalf("cursor: %+v", info.Cursor)
	}
}

package cli

import (
	"fmt"
	"io"
	"os"
	"syscall"
	"unsafe"
)

var consoleAPI = syscall.NewLazyDLL("kernel32.dll")

type consoleCoord struct{ X, Y int16 }
type consoleRect struct{ Left, Top, Right, Bottom int16 }
type consoleInfo struct {
	Size              consoleCoord
	Cursor            consoleCoord
	Attributes        uint16
	Window            consoleRect
	MaximumWindowSize consoleCoord
}

func isTerminal(file *os.File) bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Handle(file.Fd()), &mode) == nil
}

func init() {
	// UTF-8 keeps the Chinese display names readable in Windows consoles.
	consoleAPI.NewProc("SetConsoleOutputCP").Call(65001)
	consoleAPI.NewProc("SetConsoleCP").Call(65001)
}

func consoleCall(name string, args ...uintptr) error {
	result, _, err := consoleAPI.NewProc(name).Call(args...)
	if result == 0 {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func clearConsole(file *os.File) error {
	handle := file.Fd()
	var info consoleInfo
	if err := consoleCall("GetConsoleScreenBufferInfo", handle, uintptr(unsafe.Pointer(&info))); err != nil {
		return err
	}
	cells := uint32(info.Size.X) * uint32(info.Size.Y)
	var written uint32
	// Clear the entire buffer, including rows above the visible window.
	if err := consoleCall("FillConsoleOutputCharacterW", handle, uintptr(' '), uintptr(cells), 0, uintptr(unsafe.Pointer(&written))); err != nil {
		return err
	}
	if err := consoleCall("FillConsoleOutputAttribute", handle, uintptr(info.Attributes), uintptr(cells), 0, uintptr(unsafe.Pointer(&written))); err != nil {
		return err
	}
	if err := consoleCall("SetConsoleCursorPosition", handle, 0); err != nil {
		return err
	}
	// Windows Terminal keeps its own scrollback outside the console buffer.
	// Enable VT temporarily to clear that history, then restore the old mode.
	var mode uint32
	if syscall.GetConsoleMode(syscall.Handle(handle), &mode) == nil {
		const enableVT = 0x0004
		if err := consoleCall("SetConsoleMode", handle, uintptr(mode|enableVT)); err == nil {
			_, writeErr := io.WriteString(file, "\x1b[3J\x1b[2J\x1b[H")
			restoreErr := consoleCall("SetConsoleMode", handle, uintptr(mode))
			if writeErr != nil {
				return writeErr
			}
			if restoreErr != nil {
				return restoreErr
			}
		}
	}
	return nil
}

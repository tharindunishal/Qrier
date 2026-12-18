package console

import (
	"os"
	"syscall"
)

// SetConsoleMode isn't wrapped by the standard syscall package, so it's
// loaded from kernel32.dll directly. NewLazyDLL loads the DLL on first use.
var procSetConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

const enableVirtualTerminalProcessing = 0x0004

// enableANSI turns on ANSI escape code support in the Windows console.
// Windows Terminal has it on already. The classic console host (cmd.exe and
// PowerShell windows) supports it since Windows 10 but needs this switch.
// It returns false if the console refuses (very old Windows).
func enableANSI(f *os.File) bool {
	h := syscall.Handle(f.Fd())
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		return false // not a console, e.g. Git Bash's mintty pipe
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	ok, _, _ := procSetConsoleMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
	return ok != 0
}

package console

import (
	"os"
	"syscall"
	"unsafe"
)

// Some console functions aren't wrapped by the standard syscall package,
// so they're loaded from kernel32.dll directly. NewLazyDLL loads the DLL on
// first use; NewProc looks up one function in it.
var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode        = kernel32.NewProc("SetConsoleMode")
	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
)

const enableVirtualTerminalProcessing = 0x0004

// init runs automatically when the program starts. The classic console
// (cmd.exe and PowerShell windows on Windows 10) can't borrow characters
// from other fonts, and its fonts (Consolas, Lucida Console) have no ✓ or
// ✗. Windows Terminal (WT_SESSION) and VS Code's terminal (TERM_PROGRAM)
// can, so only the classic console gets the plainer marks.
func init() {
	if os.Getenv("WT_SESSION") == "" && os.Getenv("TERM_PROGRAM") == "" {
		markOK, markFail = "√", "×"
	}
}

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

// OwnConsole reports whether this program has a console window to itself.
// That's the case when qrier.exe was double-clicked in Explorer: Windows
// opens a new console just for it, and closes it as soon as the program
// exits. When started from cmd, PowerShell or Windows Terminal, the shell
// shares the console, so the list has at least two processes.
func OwnConsole() bool {
	pids := make([]uint32, 4)
	// unsafe.Pointer passes the address of the slice's first element to
	// the Windows function, which fills in the process IDs.
	n, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return n == 1
}

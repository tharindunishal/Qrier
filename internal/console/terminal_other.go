// The build constraint below means "compile this file on every OS except
// Windows". terminal_windows.go has the Windows versions of these
// functions; Go picks that file automatically from its _windows suffix.

//go:build !windows

package console

import "os"

// enableANSI: Linux and macOS terminals understand ANSI codes already.
func enableANSI(*os.File) bool { return true }

// OwnConsole is only meaningful on Windows (see terminal_windows.go).
func OwnConsole() bool { return false }

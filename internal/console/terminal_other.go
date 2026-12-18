// The build constraint below means "compile this file on every OS except
// Windows". terminal_windows.go has the Windows version of enableANSI;
// Go picks that one automatically from the _windows file name suffix.

//go:build !windows

package console

import "os"

// enableANSI: Linux and macOS terminals understand ANSI codes already.
func enableANSI(*os.File) bool { return true }

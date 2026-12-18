package console

import "os"

// IsTerminal reports whether f is an interactive terminal (console), as
// opposed to a pipe or a file. A terminal shows up as a "character device".
func IsTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// SupportsANSI reports whether f is a terminal that understands ANSI escape
// codes (colours and cursor movement). On Windows it also switches them on;
// see enableANSI in terminal_windows.go.
func SupportsANSI(f *os.File) bool {
	if !IsTerminal(f) || os.Getenv("TERM") == "dumb" {
		return false
	}
	return enableANSI(f)
}

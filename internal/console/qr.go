// Package console handles terminal output: the QR code, and (later) the
// receive progress lines and Windows console quirks.
package console

import (
	"bufio"
	"io"

	"rsc.io/qr"
)

// quietZone is the blank border around the QR code, in modules (QR pixels).
// The QR standard asks for 4. Scanners need it to find the code's edges.
const quietZone = 4

// ANSI escape codes. 256-colour 16 is pure black and 231 is pure white;
// the 8 basic colours are often grey-ish, depending on the theme.
const (
	ansiBlackOnWhite = "\x1b[38;5;16;48;5;231m"
	ansiReset        = "\x1b[0m"
)

// WriteQR draws text as a QR code using Unicode half blocks: each character
// cell holds two modules stacked vertically (▀ ▄ █ or space). Terminal cells
// are about twice as tall as they are wide, so the modules come out square.
//
// With colour true, it paints black modules on an explicit white background
// (quiet zone included), so the code scans the same in light and dark
// terminal themes. With colour false (output is not a terminal), it can't
// set colours: it draws the white parts as blocks, which suits the usual
// dark terminal.
func WriteQR(w io.Writer, text string, colour bool) error {
	code, err := qr.Encode(text, qr.M) // M recovers from ~15% damage, e.g. screen glare
	if err != nil {
		return err
	}

	n := code.Size + 2*quietZone
	// dark is a closure: a function value that captures code and n from the
	// surrounding scope. Positions outside the grid count as light.
	dark := func(x, y int) bool {
		x, y = x-quietZone, y-quietZone
		if x < 0 || y < 0 || x >= code.Size || y >= code.Size {
			return false
		}
		return code.Black(x, y)
	}

	bw := bufio.NewWriter(w) // collect output and write it in one go
	for y := 0; y < n; y += 2 {
		bw.WriteString("  ") // left margin, outside the coloured area
		if colour {
			bw.WriteString(ansiBlackOnWhite)
		}
		for x := 0; x < n; x++ {
			top := dark(x, y)
			bottom := y+1 < n && dark(x, y+1)
			if !colour {
				// Inverted drawing: blocks mark light modules. Below the
				// last row there's nothing, so don't draw.
				top, bottom = !top, y+1 < n && !bottom
			}
			bw.WriteString(halfBlock(top, bottom))
		}
		if colour {
			bw.WriteString(ansiReset)
		}
		bw.WriteString("\n")
	}
	return bw.Flush()
}

// halfBlock returns the character that fills the top half, bottom half,
// both or neither of a cell with the foreground colour.
func halfBlock(top, bottom bool) string {
	switch {
	case top && bottom:
		return "█"
	case top:
		return "▀"
	case bottom:
		return "▄"
	default:
		return " "
	}
}

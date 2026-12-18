package console

import (
	"strings"
	"testing"
	"unicode/utf8"

	"rsc.io/qr"
)

func TestWriteQRShape(t *testing.T) {
	for _, colour := range []bool{true, false} {
		var sb strings.Builder
		if err := WriteQR(&sb, "http://192.168.1.23:8765/abcdefghjkmn/", colour); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(sb.String(), "\n"), "\n")

		// Every line must have the same visible width, or the code is skewed.
		width := -1
		for i, line := range lines {
			line = strings.ReplaceAll(line, ansiBlackOnWhite, "")
			line = strings.ReplaceAll(line, ansiReset, "")
			w := utf8.RuneCountInString(line)
			if width == -1 {
				width = w
			} else if w != width {
				t.Fatalf("colour=%v: line %d has width %d, want %d", colour, i, w, width)
			}
		}
		// Width is the margin (2) + modules + quiet zones; QR sizes are
		// 21 + 4k modules, so the module count must be odd and >= 29.
		modules := width - 2
		if modules < 21+2*quietZone || modules%2 == 0 {
			t.Errorf("colour=%v: unexpected width %d", colour, modules)
		}
		if want := (modules + 1) / 2; len(lines) != want {
			t.Errorf("colour=%v: got %d lines, want %d", colour, len(lines), want)
		}
	}
}

// TestWriteQRRoundTrip reads the drawn characters back into a module grid
// and checks it matches the encoder's bitmap exactly, quiet zone included.
func TestWriteQRRoundTrip(t *testing.T) {
	const text = "http://10.0.0.7:8766/23456789abcd/"
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		t.Fatal(err)
	}
	n := code.Size + 2*quietZone
	want := func(x, y int) bool { // is this module dark?
		x, y = x-quietZone, y-quietZone
		return x >= 0 && y >= 0 && x < code.Size && y < code.Size && code.Black(x, y)
	}

	for _, colour := range []bool{true, false} {
		var sb strings.Builder
		if err := WriteQR(&sb, text, colour); err != nil {
			t.Fatal(err)
		}
		out := strings.ReplaceAll(sb.String(), ansiBlackOnWhite, "")
		out = strings.ReplaceAll(out, ansiReset, "")
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")

		for row, line := range lines {
			cells := []rune(strings.TrimPrefix(line, "  "))
			if len(cells) != n {
				t.Fatalf("colour=%v row %d: %d cells, want %d", colour, row, len(cells), n)
			}
			for x, c := range cells {
				top := c == '█' || c == '▀'
				bottom := c == '█' || c == '▄'
				if !colour { // inverted: blocks are light modules
					top = !top
					bottom = !bottom
				}
				y := row * 2
				if top != want(x, y) {
					t.Fatalf("colour=%v module (%d,%d) wrong", colour, x, y)
				}
				if y+1 < n && bottom != want(x, y+1) {
					t.Fatalf("colour=%v module (%d,%d) wrong", colour, x, y+1)
				}
			}
		}
	}
}

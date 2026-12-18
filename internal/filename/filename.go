// Package filename turns the name a phone sends into a safe file name for
// the save folder, and makes "IMG_1234 (1).JPG"-style names when a file
// already exists.
package filename

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MaxBytes is the longest name Sanitize returns, in UTF-8 bytes. Linux
// allows 255 bytes per name; this leaves room for " (123)" and the
// temporary ".<random>.part" suffix.
const MaxBytes = 200

// maxExtBytes: anything after the last dot that's longer than this isn't
// treated as an extension (e.g. "notes.this is not an extension at all").
const maxExtBytes = 16

// Sanitize makes name safe to use as a file name on Linux and Windows.
// It always returns a usable, non-empty name without any path separators.
// Unicode letters (Sinhala, Chinese, emoji and so on) are kept.
func Sanitize(name string) string {
	// Invalid UTF-8 bytes can't be shown or stored reliably: drop them.
	name = strings.ToValidUTF8(name, "")

	// Keep only the last path element, splitting on both / and \, so
	// "../../etc/passwd" and "C:\Users\x\a.jpg" lose their folders.
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}

	// strings.Map calls the function for every character; returning -1
	// drops that character.
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || isBidiControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return -1
		}
		return r
	}, name)

	// Windows can't have names ending in a dot or space (it silently strips
	// them, which can collide with another file). Leading spaces are just
	// confusing. This also turns "." and ".." into "".
	name = strings.TrimLeft(name, " ")
	name = strings.TrimRight(name, ". ")

	name = avoidReserved(name)
	name = limitLength(name)

	if name == "" {
		return "file-" + time.Now().Format("20060102-150405")
	}
	return name
}

// isBidiControl reports characters that change text direction. They can
// disguise a name, e.g. "photo\u202Egpj.exe" displays as "photoexe.jpg".
// Zero-width joiners (U+200C, U+200D) are deliberately kept: Sinhala and
// other scripts need them to form letters.
func isBidiControl(r rune) bool {
	switch {
	case r >= 0x202A && r <= 0x202E, // embeddings and overrides
		r >= 0x2066 && r <= 0x2069,            // isolates
		r == 0x200E, r == 0x200F, r == 0x061C: // direction marks
		return true
	}
	return false
}

// Windows reserves these device names, with or without an extension:
// "con.txt" can't be created either.
var reserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true}

func init() {
	// init functions run once, automatically, when the program starts.
	for i := 1; i <= 9; i++ {
		reserved["COM"+strconv.Itoa(i)] = true
		reserved["LPT"+strconv.Itoa(i)] = true
	}
}

// avoidReserved prefixes "_" to names like "CON" or "nul.txt". The check is
// applied on every OS, so the files can later be copied to Windows.
func avoidReserved(name string) string {
	stem, _, _ := strings.Cut(name, ".")
	if reserved[strings.ToUpper(strings.TrimRight(stem, " "))] {
		return "_" + name
	}
	return name
}

// limitLength shortens name to MaxBytes, keeping the extension and never
// cutting a multi-byte character in half.
func limitLength(name string) string {
	if len(name) <= MaxBytes {
		return name
	}
	stem, ext := splitExt(name)
	if len(ext) >= MaxBytes {
		stem, ext = name, ""
	}
	limit := MaxBytes - len(ext)
	// Step back to the start of a character (UTF-8 continuation bytes
	// can't start one).
	for limit > 0 && !utf8.RuneStart(stem[limit]) {
		limit--
	}
	stem = strings.TrimRight(stem[:limit], ". ")
	return stem + ext
}

// splitExt splits "IMG_1234.JPG" into "IMG_1234" and ".JPG". Names that
// start with their only dot (".bashrc") have no extension.
func splitExt(name string) (stem, ext string) {
	ext = filepath.Ext(name)
	if ext == name || len(ext) > maxExtBytes || strings.ContainsRune(ext, ' ') {
		return name, ""
	}
	return strings.TrimSuffix(name, ext), ext
}

// Numbered returns the n-th alternative for name: n=0 gives name itself,
// n=1 gives "IMG_1234 (1).JPG", and so on.
func Numbered(name string, n int) string {
	if n == 0 {
		return name
	}
	stem, ext := splitExt(name)
	return stem + " (" + strconv.Itoa(n) + ")" + ext
}

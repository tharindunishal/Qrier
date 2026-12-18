package filename

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"IMG_1234.JPG", "IMG_1234.JPG"},
		{"holiday photo.heic", "holiday photo.heic"},
		// Path parts are stripped, with either separator.
		{"../../etc/passwd", "passwd"},
		{`..\..\Windows\System32\evil.dll`, "evil.dll"},
		{`C:\Users\amal\Pictures\a.jpg`, "a.jpg"},
		{"/absolute/path/b.png", "b.png"},
		{"dir/", "file-"}, // nothing left after the last separator
		// Characters Windows doesn't allow, and control characters.
		{`a<b>c:d"e|f?g*h.txt`, "abcdefgh.txt"},
		{"tab\there\x00nul\x1b.txt", "tabherenul.txt"},
		{"new\nline.txt", "newline.txt"},
		// Trailing dots and spaces; leading spaces.
		{"report.pdf. . ", "report.pdf"},
		{"   spaced.txt", "spaced.txt"},
		{"..", "file-"},
		{".", "file-"},
		{"...", "file-"},
		{"", "file-"},
		{"***", "file-"},
		// Windows reserved device names, with and without extensions.
		{"CON", "_CON"},
		{"con.txt", "_con.txt"},
		{"Nul.tar.gz", "_Nul.tar.gz"},
		{"COM1.jpg", "_COM1.jpg"},
		{"lpt9", "_lpt9"},
		{"CON .txt", "_CON .txt"},
		{"CONSOLE.txt", "CONSOLE.txt"}, // only exact device names
		{"COM10.txt", "COM10.txt"},
		// Unicode survives, including Sinhala with zero-width joiners.
		{"ශ්‍රී ලංකාව.jpg", "ශ්‍රී ලංකාව.jpg"},
		{"写真 🌴.png", "写真 🌴.png"},
		{"café.txt", "café.txt"},
		// Direction overrides are removed (they can disguise extensions).
		{"photo\u202Egpj.exe", "photogpj.exe"},
		// Invalid UTF-8 is dropped.
		{"bad\xff\xfename.txt", "badname.txt"},
		// Dotfiles keep their name.
		{".bashrc", ".bashrc"},
	}
	for _, tt := range tests {
		got := Sanitize(tt.in)
		if strings.HasSuffix(tt.want, "-") { // generated fallback name
			if !strings.HasPrefix(got, tt.want) || len(got) != len("file-20060102-150405") {
				t.Errorf("Sanitize(%q) = %q, want a generated %q… name", tt.in, got, tt.want)
			}
			continue
		}
		if got != tt.want {
			t.Errorf("Sanitize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSanitizeLength(t *testing.T) {
	// 300 Sinhala characters (3 bytes each in UTF-8) plus an extension.
	long := strings.Repeat("ක", 300) + ".jpeg"
	got := Sanitize(long)
	if len(got) > MaxBytes {
		t.Errorf("length %d bytes, want <= %d", len(got), MaxBytes)
	}
	if !strings.HasSuffix(got, ".jpeg") {
		t.Errorf("extension lost: %q", got)
	}
	if !utf8.ValidString(got) {
		t.Errorf("cut a character in half: %q", got)
	}

	// No usable extension: just cut, still valid UTF-8.
	got = Sanitize(strings.Repeat("a", 150) + "." + strings.Repeat("é", 100))
	if len(got) > MaxBytes || !utf8.ValidString(got) {
		t.Errorf("bad result for long extension: %d bytes, valid=%v", len(got), utf8.ValidString(got))
	}

	// A short name is untouched.
	if got := Sanitize("short.txt"); got != "short.txt" {
		t.Errorf("got %q", got)
	}
}

func TestSanitizeNeverReturnsPathParts(t *testing.T) {
	// Whatever comes in, the result must be a single, ordinary name.
	inputs := []string{"..", "../..", "a/../..", `..\..`, "./.", "/", `\`, "a/..", ". .", "..\x00"}
	for _, in := range inputs {
		got := Sanitize(in)
		if got == "" || got == "." || got == ".." || strings.ContainsAny(got, `/\`) {
			t.Errorf("Sanitize(%q) = %q, which is not a plain file name", in, got)
		}
	}
}

func TestNumbered(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want string
	}{
		{"IMG_1234.JPG", 0, "IMG_1234.JPG"},
		{"IMG_1234.JPG", 1, "IMG_1234 (1).JPG"},
		{"IMG_1234.JPG", 12, "IMG_1234 (12).JPG"},
		{"README", 1, "README (1)"},
		{".bashrc", 2, ".bashrc (2)"},
		{"archive.tar.gz", 1, "archive.tar (1).gz"},
		{"ශ්‍රී.jpg", 1, "ශ්‍රී (1).jpg"},
	}
	for _, tt := range tests {
		if got := Numbered(tt.name, tt.n); got != tt.want {
			t.Errorf("Numbered(%q, %d) = %q, want %q", tt.name, tt.n, got, tt.want)
		}
	}
}

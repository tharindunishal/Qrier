package savedir

import (
	"bufio"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParseUserDirs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("XDG user dirs are Linux-only")
	}
	home := "/home/amal"
	tests := []struct {
		name, content, want string
		ok                  bool
	}{
		{
			name:    "default",
			content: "# comment\nXDG_DESKTOP_DIR=\"$HOME/Desktop\"\nXDG_DOWNLOAD_DIR=\"$HOME/Downloads\"\n",
			want:    "/home/amal/Downloads", ok: true,
		},
		{
			name:    "localized",
			content: `XDG_DOWNLOAD_DIR="$HOME/බාගැනීම්"`,
			want:    "/home/amal/බාගැනීම්", ok: true,
		},
		{
			name:    "absolute path",
			content: `XDG_DOWNLOAD_DIR="/data/downloads/"`,
			want:    "/data/downloads", ok: true,
		},
		{name: "disabled (points to home)", content: `XDG_DOWNLOAD_DIR="$HOME/"`},
		{name: "relative path is invalid", content: `XDG_DOWNLOAD_DIR="Downloads"`},
		{name: "missing", content: `XDG_MUSIC_DIR="$HOME/Music"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc := bufio.NewScanner(strings.NewReader(tt.content))
			got, ok := parseUserDirs(sc, home)
			if ok != tt.ok || got != filepath.FromSlash(tt.want) {
				t.Errorf("got (%q, %v), want (%q, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

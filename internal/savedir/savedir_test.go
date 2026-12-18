package savedir

import (
	"bufio"
	"os"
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

func TestEnsureCreatesFolder(t *testing.T) {
	// t.Setenv changes an environment variable for this test only.
	home := t.TempDir()
	t.Setenv("HOME", home)        // Linux and macOS
	t.Setenv("USERPROFILE", home) // Windows
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))

	dir, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Downloads", "Qrier"); dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Errorf("folder not created: %v", err)
	}
	// A second call is fine: the folder already exists.
	if _, err := Ensure(); err != nil {
		t.Errorf("second call: %v", err)
	}
}

func TestEnsureUsesXDGDownloadDir(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG user dirs are Linux-only")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	config := filepath.Join(home, "config")
	t.Setenv("XDG_CONFIG_HOME", config)
	os.MkdirAll(config, 0o755)
	os.WriteFile(filepath.Join(config, "user-dirs.dirs"), []byte(`XDG_DOWNLOAD_DIR="$HOME/Téléchargements"`+"\n"), 0o644)

	dir, err := Ensure()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Téléchargements", "Qrier"); dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
}

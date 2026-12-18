// Package savedir decides where received files are saved:
// "Qrier" inside the user's Downloads folder.
package savedir

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// FolderName is the folder created inside Downloads.
const FolderName = "Qrier"

// Ensure works out the save folder, creates it if needed and returns its
// absolute path.
func Ensure() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home folder: %w", err)
	}

	downloads := filepath.Join(home, "Downloads")
	if runtime.GOOS == "linux" {
		if d, ok := xdgDownloadDir(home); ok {
			downloads = d
		}
	}

	dir := filepath.Join(downloads, FolderName)
	// MkdirAll is like `mkdir -p`: it creates parents too, and is fine if
	// the folder already exists. 0o755 = rwxr-xr-x (ignored on Windows).
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create save folder: %w", err)
	}
	return filepath.Abs(dir)
}

// xdgDownloadDir reads the Download folder from ~/.config/user-dirs.dirs,
// which desktop Linux uses for localized or moved folders (for example
// "~/Téléchargements").
func xdgDownloadDir(home string) (string, bool) {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		configDir = filepath.Join(home, ".config")
	}
	f, err := os.Open(filepath.Join(configDir, "user-dirs.dirs"))
	if err != nil {
		return "", false
	}
	// defer runs f.Close() when this function returns, however it returns.
	// It's Go's version of a try/finally block.
	defer f.Close()

	dir, ok := parseUserDirs(bufio.NewScanner(f), home)
	return dir, ok
}

// parseUserDirs finds the XDG_DOWNLOAD_DIR line, written in shell syntax:
//
//	XDG_DOWNLOAD_DIR="$HOME/Downloads"
//
// The value must be "$HOME/..." or an absolute path. A value that points to
// the home folder itself means the user disabled the folder, so it's ignored.
func parseUserDirs(sc *bufio.Scanner, home string) (string, bool) {
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		value, found := strings.CutPrefix(line, "XDG_DOWNLOAD_DIR=")
		if !found {
			continue
		}
		value = strings.Trim(value, `"`)

		var dir string
		switch {
		case value == "$HOME" || strings.HasPrefix(value, "$HOME/"):
			dir = filepath.Join(home, strings.TrimPrefix(value, "$HOME"))
		case strings.HasPrefix(value, "/"):
			dir = filepath.Clean(value)
		default:
			return "", false
		}
		if dir == filepath.Clean(home) {
			return "", false
		}
		return dir, true
	}
	return "", false
}

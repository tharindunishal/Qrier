package web

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// The page must work on a LAN with no internet: no CDNs, fonts or other
// external resources. This fails if any page file mentions an absolute URL.
func TestNoExternalResources(t *testing.T) {
	external := regexp.MustCompile(`(?i)(https?:)?//[a-z0-9.-]+\.[a-z]{2,}`)
	err := fs.WalkDir(Files(), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !strings.HasSuffix(name, ".html") && !strings.HasSuffix(name, ".css") && !strings.HasSuffix(name, ".js") {
			return nil
		}
		b, err := fs.ReadFile(Files(), name)
		if err != nil {
			return err
		}
		// The SVG namespace is an identifier, not something fetched.
		text := strings.ReplaceAll(string(b), "http://www.w3.org/2000/svg", "")
		if m := external.FindString(text); m != "" {
			t.Errorf("%s refers to an external resource: %q", name, m)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedFiles(t *testing.T) {
	for _, name := range []string{"index.html", "app.css", "app.js", "keepawake.js", "keepawake.mp4", "icon.svg", "theme.js"} {
		if _, err := fs.Stat(Files(), name); err != nil {
			t.Errorf("%s is not embedded: %v", name, err)
		}
	}
}

// Package web holds the phone's upload page. The files in static/ are
// compiled into the qrier binary, so there is nothing else to ship.
package web

import (
	"embed"
	"io/fs"
)

// The //go:embed line below is a compiler directive, not an ordinary
// comment: at build time Go copies the static/ folder into this variable.
// It must sit directly above the var it fills.
//
//go:embed static
var files embed.FS

// Files returns the embedded page files, with static/ as the root, so
// "index.html" (not "static/index.html") is the page.
func Files() fs.FS {
	sub, err := fs.Sub(files, "static")
	if err != nil {
		panic(err) // can't happen: "static" is a fixed, valid path
	}
	return sub
}

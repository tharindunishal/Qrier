// Package server is Qrier's HTTP server: it checks the access token, serves
// the embedded upload page and receives uploaded files.
//
// URLs look like http://<ip>:<port>/<token>/ . The page loads its CSS and
// JavaScript with relative paths, and uploads to the relative URL "upload",
// so every request carries the token without any extra work in the page.
package server

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tharindunishal/qrier/internal/token"
)

// Config holds everything the Handler needs.
type Config struct {
	Token    string
	Static   fs.FS    // the embedded web/ files
	SaveDir  string   // absolute path of the folder files are saved in
	Reporter Reporter // shows receive progress; nil means don't report
}

// Handler serves every request. It implements the http.Handler interface,
// which has a single method, ServeHTTP. In Go a type satisfies an interface
// just by having the right methods; there's no "implements" keyword.
type Handler struct {
	cfg Config

	// uploads counts uploads in progress, so shutdown can wait for them to
	// clean up their .part files. A WaitGroup is a counter you can wait on.
	uploads sync.WaitGroup
	// stopping is set at shutdown. atomic.Bool is safe to read and write
	// from many goroutines at once without a mutex.
	stopping atomic.Bool
}

// NewHandler returns a Handler for cfg.
func NewHandler(cfg Config) *Handler {
	if cfg.Reporter == nil {
		cfg.Reporter = nopReporter{}
	}
	return &Handler{cfg: cfg}
}

// NewHTTPServer wraps h in an http.Server with timeouts that are safe for
// multi-GB uploads: slow or stalled clients are dropped while sending
// headers or while idle, but there's deliberately no ReadTimeout or
// WriteTimeout, which would cut off a long upload part-way through.
func NewHTTPServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}

// BeginShutdown makes new uploads fail and marks running ones as stopped.
// Call it before closing the server's connections.
func (h *Handler) BeginShutdown() { h.stopping.Store(true) }

// WaitUploads waits until running uploads have cleaned up, or until
// timeout. It reports whether they all finished.
func (h *Handler) WaitUploads(timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		h.uploads.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest, hasSlash, ok := h.checkToken(r.URL.Path)
	if !ok {
		forbidden(w)
		return
	}
	setSecurityHeaders(w)

	switch {
	case !hasSlash:
		// "/<token>" without the trailing slash: redirect, so relative
		// links in the page resolve inside "/<token>/".
		http.Redirect(w, r, "/"+h.cfg.Token+"/", http.StatusFound)
	case rest == "upload":
		h.handleUpload(w, r)
	case rest == "batch-done":
		h.handleBatchDone(w, r)
	default:
		h.serveStatic(w, r, rest)
	}
}

// checkToken splits "/<token>/<rest>" and checks the token. hasSlash is
// false for a bare "/<token>".
func (h *Handler) checkToken(path string) (rest string, hasSlash, ok bool) {
	path, found := strings.CutPrefix(path, "/")
	if !found {
		return "", false, false
	}
	tok, rest, hasSlash := strings.Cut(path, "/")
	if !token.Equal(tok, h.cfg.Token) {
		return "", false, false
	}
	return rest, hasSlash, true
}

// serveStatic serves one embedded file. Directories are never listed.
func (h *Handler) serveStatic(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if name == "" {
		name = "index.html"
	}
	// fs.ValidPath rejects "..", absolute paths and empty segments. The
	// embedded file system can't reach the disk anyway, but this keeps the
	// intent explicit.
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	f, err := h.cfg.Static.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	// Embedded files support Seek. ServeContent uses it to answer Range
	// requests, which iOS Safari sends for video files.
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	if ct, ok := contentTypes[path.Ext(name)]; ok {
		w.Header().Set("Content-Type", ct)
	}
	http.ServeContent(w, r, name, info.ModTime(), rs)
}

// contentTypes for the page's own files. Go would otherwise ask the OS,
// and some Windows setups map ".js" to text/plain, which browsers refuse
// to run (we send nosniff). Go's own table has no ".mp4" at all.
var contentTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".css":  "text/css; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".svg":  "image/svg+xml",
	".mp4":  "video/mp4",
}

// forbidden answers any request without a valid token. It's the same for
// every path and method, so it reveals nothing about the server.
func forbidden(w http.ResponseWriter) {
	http.Error(w, "Forbidden", http.StatusForbidden)
}

func setSecurityHeaders(w http.ResponseWriter) {
	hdr := w.Header()
	// The token is in the URL; don't leak it to other sites or caches.
	hdr.Set("Referrer-Policy", "no-referrer")
	hdr.Set("Cache-Control", "no-store")
	hdr.Set("X-Content-Type-Options", "nosniff")
	hdr.Set("X-Frame-Options", "DENY")
	// Only this server's own files may be loaded: no CDNs, no inline script.
	hdr.Set("Content-Security-Policy",
		"default-src 'self'; img-src 'self' data:; media-src 'self' data: blob:; "+
			"frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
}

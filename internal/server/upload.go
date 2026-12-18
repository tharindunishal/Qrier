package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tharindunishal/qrier/internal/filename"
	"github.com/tharindunishal/qrier/internal/units"
)

// Reporter is told about each upload so it can show progress. The console
// package provides the terminal version.
type Reporter interface {
	Start(name string, size int64, batch Batch) Transfer
	// EndBatch is called when the page says a batch is over: every file in
	// it was either sent or given up on.
	EndBatch(id string, total int)
}

// Batch says where an upload sits in a group of files the user sent with
// one tap: Index (1-based) of Total. The page makes up the ID. It's the
// zero value Batch{} if the request didn't include valid batch details.
type Batch struct {
	ID           string
	Index, Total int
}

// maxBatchTotal caps the file count a page can claim, to keep numbers sane.
const maxBatchTotal = 100_000

// parseBatch reads batch, index and total from the query. Anything odd
// gives Batch{}: batch details only affect the terminal summary, so a bad
// value is no reason to reject the upload.
func parseBatch(q url.Values) Batch {
	id := q.Get("batch")
	if id == "" || len(id) > 32 || strings.IndexFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	}) >= 0 {
		return Batch{}
	}
	index, err1 := strconv.Atoi(q.Get("index"))
	total, err2 := strconv.Atoi(q.Get("total"))
	if err1 != nil || err2 != nil || total < 1 || total > maxBatchTotal || index < 1 || index > total {
		return Batch{}
	}
	return Batch{ID: id, Index: index, Total: total}
}

// Transfer receives the events of one upload. Progress is called often
// (every few KB); the implementation decides how often to redraw.
type Transfer interface {
	Progress(received int64)
	Done(savedAs string)
	Fail(reason string)
}

// nopReporter is used when no Reporter is configured (e.g. in tests).
// Empty struct types take no memory; they're handy for "do nothing" values.
type nopReporter struct{}
type nopTransfer struct{}

func (nopReporter) Start(string, int64, Batch) Transfer { return nopTransfer{} }
func (nopReporter) EndBatch(string, int)                {}
func (nopTransfer) Progress(int64)                      {}
func (nopTransfer) Done(string)                         {}
func (nopTransfer) Fail(string)                         {}

// copyBufferSize is how much is read from the network and written to disk
// at a time. Memory use per upload stays at this size, whatever the file size.
const copyBufferSize = 256 << 10 // 256 KiB ("<<" shifts bits: 256 × 1024)

// Errors receive can return. errors.Is(err, ErrSizeMismatch) checks for them
// even when they're wrapped with extra detail.
var (
	ErrSizeMismatch   = errors.New("size mismatch")
	ErrConnectionLost = errors.New("connection lost")
)

// handleUpload receives one file. The request is
//
//	POST /<token>/upload?name=<URL-encoded name>&size=<bytes>[&batch=<id>&index=<i>&total=<n>]
//
// with the raw file bytes as the body (not a multipart form).
func (h *Handler) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if h.stopping.Load() {
		http.Error(w, "Qrier is shutting down", http.StatusServiceUnavailable)
		return
	}

	q := r.URL.Query() // decodes the URL-encoding for us
	size, err := strconv.ParseInt(q.Get("size"), 10, 64)
	if err != nil || size < 0 {
		http.Error(w, "Missing or invalid size", http.StatusBadRequest)
		return
	}
	// ContentLength is -1 when the client didn't say (chunked upload).
	if r.ContentLength >= 0 && r.ContentLength != size {
		http.Error(w, fmt.Sprintf("Size mismatch: file is %d bytes but request has %d", size, r.ContentLength), http.StatusBadRequest)
		return
	}

	h.uploads.Add(1)
	defer h.uploads.Done()

	name := filename.Sanitize(q.Get("name"))
	t := h.cfg.Reporter.Start(name, size, parseBatch(q))

	savedAs, err := receive(h.cfg.SaveDir, name, size, r.Body, t.Progress)
	if err != nil {
		reason := err.Error()
		if h.stopping.Load() && errors.Is(err, ErrConnectionLost) {
			reason = "Qrier was stopped"
		}
		t.Fail(reason)

		status := http.StatusInternalServerError // disk problems
		if errors.Is(err, ErrSizeMismatch) || errors.Is(err, ErrConnectionLost) {
			status = http.StatusBadRequest
		}
		http.Error(w, "Upload failed: "+reason, status)
		return
	}

	t.Done(savedAs)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"savedAs": savedAs})
}

// handleBatchDone is called by the page when it has finished a batch:
//
//	POST /<token>/batch-done?batch=<id>&total=<n>
//
// The page knows best when a batch is over, since some of its files may
// never have reached the server.
func (h *Handler) handleBatchDone(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	q.Set("index", q.Get("total")) // reuse parseBatch's checks
	b := parseBatch(q)
	if b.ID == "" {
		http.Error(w, "Missing or invalid batch", http.StatusBadRequest)
		return
	}
	h.cfg.Reporter.EndBatch(b.ID, b.Total)
	w.WriteHeader(http.StatusNoContent)
}

// receive streams body into a temporary .part file in dir, then gives it
// its final name. It reads at most size+1 bytes: one byte too many is
// enough to know the client sent more than it said. On any failure the
// .part file is deleted, so no half-file is ever left behind.
//
// It returns the final file name (without the folder).
func receive(dir, name string, size int64, body io.Reader, progress func(int64)) (savedAs string, err error) {
	// CreateTemp replaces "*" with a random number and creates the file
	// exclusively, so two uploads of the same name never share a .part file.
	part, err := os.CreateTemp(dir, name+".*.part")
	if err != nil {
		return "", fmt.Errorf("can't create file: %w", err)
	}
	partPath := part.Name()

	// This deferred function runs when receive returns. "err" is a named
	// result, so the closure sees the final error value and cleans up only
	// on failure. Close and Remove are safe to call even if already done.
	defer func() {
		if err != nil {
			part.Close()
			os.Remove(partPath)
		}
	}()

	// CreateTemp makes files readable only by you (0600). Use the usual
	// permissions for a downloaded file instead.
	if err := part.Chmod(0o644); err != nil {
		return "", fmt.Errorf("can't set file permissions: %w", err)
	}

	src := &progressReader{r: io.LimitReader(body, size+1), report: progress}
	// io.CopyBuffer reads into buf and writes it out, repeatedly, until
	// the reader is done. Wrapping the file in a struct that only has a
	// Write method stops Go from taking a shortcut that would ignore buf.
	n, err := io.CopyBuffer(struct{ io.Writer }{part}, src, make([]byte, copyBufferSize))
	if err != nil {
		if src.readErr != nil {
			return "", fmt.Errorf("%w after %s of %s", ErrConnectionLost, units.Bytes(n), units.Bytes(size))
		}
		return "", fmt.Errorf("can't write file (disk full?): %w", err)
	}
	if n != size {
		if n > size {
			return "", fmt.Errorf("%w: phone sent more than the expected %s", ErrSizeMismatch, units.Bytes(size))
		}
		return "", fmt.Errorf("%w: received %s of %s", ErrSizeMismatch, units.Bytes(n), units.Bytes(size))
	}

	// Close before renaming: Windows can't rename a file that's still open.
	if err := part.Close(); err != nil {
		return "", fmt.Errorf("can't finish writing file: %w", err)
	}
	return claimName(dir, name, partPath)
}

// claimName renames the finished .part file to name, or to "name (1)",
// "name (2)" and so on if that's taken. Existing files are never replaced.
//
// It's race-safe: rather than check whether a name exists and then use it
// (another upload could take it in between), it reserves the name by
// creating it with O_EXCL, which the OS guarantees only one caller wins.
// The rename then replaces that empty placeholder with the real file.
func claimName(dir, name, partPath string) (string, error) {
	const maxTries = 10000
	for n := range maxTries {
		candidate := filename.Numbered(name, n)
		final := filepath.Join(dir, candidate)
		// Defence in depth: the name is already sanitized, but make sure
		// the result can't be outside the save folder.
		if filepath.Dir(final) != filepath.Clean(dir) {
			return "", fmt.Errorf("unsafe file name %q", candidate)
		}

		f, err := os.OpenFile(final, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue // taken: try the next number
		}
		if err != nil {
			return "", fmt.Errorf("can't create %q: %w", candidate, err)
		}
		f.Close()

		if err := os.Rename(partPath, final); err != nil {
			os.Remove(final)
			return "", fmt.Errorf("can't rename to %q: %w", candidate, err)
		}
		return candidate, nil
	}
	return "", fmt.Errorf("too many files named %q", name)
}

// progressReader passes reads through and reports the running total. It
// remembers read errors so receive can tell "the phone went away" apart
// from "the disk is full".
type progressReader struct {
	r       io.Reader
	total   int64
	report  func(int64)
	readErr error
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.total += int64(n)
	if n > 0 {
		p.report(p.total)
	}
	if err != nil && err != io.EOF {
		p.readErr = err
	}
	return n, err
}

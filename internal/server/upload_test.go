package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// upload sends body as an upload of name with the declared size, into dir.
func upload(t *testing.T, dir, name string, size int64, body io.Reader) *http.Response {
	t.Helper()
	target := "/" + testToken + "/upload?name=" + url.QueryEscape(name) + "&size=" + strconv.FormatInt(size, 10)
	req := httptest.NewRequest("POST", target, body)
	rec := httptest.NewRecorder()
	NewHandler(Config{Token: testToken, Static: testFS, SaveDir: dir}).ServeHTTP(rec, req)
	return rec.Result()
}

// files lists the names in dir, sorted.
func files(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

func savedAs(t *testing.T, res *http.Response) string {
	t.Helper()
	var body struct{ SavedAs string }
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return body.SavedAs
}

func TestUploadSavesFile(t *testing.T) {
	dir := t.TempDir() // a fresh folder, deleted after the test
	data := bytes.Repeat([]byte("qrier"), 100_000)

	res := upload(t, dir, "IMG_1234.JPG", int64(len(data)), bytes.NewReader(data))
	if res.StatusCode != 200 {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d: %s", res.StatusCode, body)
	}
	if got := savedAs(t, res); got != "IMG_1234.JPG" {
		t.Errorf("savedAs = %q", got)
	}
	got, err := os.ReadFile(filepath.Join(dir, "IMG_1234.JPG"))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("saved content differs (err %v)", err)
	}
	if names := files(t, dir); len(names) != 1 {
		t.Errorf("folder has %v, want only the saved file (no .part left)", names)
	}
}

func TestUploadEmptyFile(t *testing.T) {
	dir := t.TempDir()
	res := upload(t, dir, "empty.txt", 0, strings.NewReader(""))
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	if names := files(t, dir); len(names) != 1 || names[0] != "empty.txt" {
		t.Errorf("folder has %v", names)
	}
}

func TestUploadNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "IMG_1234.JPG"), []byte("original"), 0o644)

	for i, want := range []string{"IMG_1234 (1).JPG", "IMG_1234 (2).JPG"} {
		res := upload(t, dir, "IMG_1234.JPG", 3, strings.NewReader("new"))
		if got := savedAs(t, res); got != want {
			t.Errorf("upload %d saved as %q, want %q", i, got, want)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "IMG_1234.JPG")); string(b) != "original" {
		t.Errorf("original was overwritten: %q", b)
	}
}

func TestUploadConcurrentSameName(t *testing.T) {
	// 20 uploads of the same name at once must all get distinct names.
	dir := t.TempDir()
	const n = 20
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := strconv.Itoa(i)
			res := upload(t, dir, "same.txt", int64(len(body)), strings.NewReader(body))
			if res.StatusCode != 200 {
				t.Errorf("upload %d: status %d", i, res.StatusCode)
			}
		}()
	}
	wg.Wait()

	names := files(t, dir)
	if len(names) != n {
		t.Fatalf("got %d files, want %d: %v", len(names), n, names)
	}
	// Every upload's content must be in exactly one file.
	seen := map[string]bool{}
	for _, name := range names {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		if seen[string(b)] {
			t.Errorf("content %q saved twice", b)
		}
		seen[string(b)] = true
	}
}

func TestUploadSizeMismatch(t *testing.T) {
	tests := []struct {
		name     string
		declared int64
		body     io.Reader
	}{
		// httptest sets Content-Length from a bytes/strings reader, so this
		// is rejected before anything is written.
		{"content-length differs", 10, strings.NewReader("12345")},
		// io.MultiReader hides the length (like a chunked upload), so these
		// are only caught after streaming the body to the .part file.
		{"body shorter than declared", 10, io.MultiReader(strings.NewReader("12345"))},
		{"body longer than declared", 3, io.MultiReader(strings.NewReader("12345"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			res := upload(t, dir, "x.bin", tt.declared, tt.body)
			if res.StatusCode != http.StatusBadRequest {
				t.Errorf("status %d, want 400", res.StatusCode)
			}
			if names := files(t, dir); len(names) != 0 {
				t.Errorf("folder has %v, want empty (no half-files)", names)
			}
		})
	}
}

// failingReader returns some data, then an error, like a phone that loses
// Wi-Fi mid-upload.
type failingReader struct{ sent bool }

func (f *failingReader) Read(b []byte) (int, error) {
	if !f.sent {
		f.sent = true
		return copy(b, "partial data"), nil
	}
	return 0, errors.New("connection reset by peer")
}

func TestUploadConnectionLostDeletesPart(t *testing.T) {
	dir := t.TempDir()
	res := upload(t, dir, "video.mp4", 1_000_000, &failingReader{})
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status %d, want 400", res.StatusCode)
	}
	if names := files(t, dir); len(names) != 0 {
		t.Errorf("folder has %v, want empty", names)
	}
}

func TestUploadPathTraversal(t *testing.T) {
	// The save folder is nested so we can see if anything escapes it.
	root := t.TempDir()
	dir := filepath.Join(root, "a", "save")
	os.MkdirAll(dir, 0o755)

	names := []string{
		"../escape.txt",
		"../../escape2.txt",
		`..\..\escape3.txt`,
		"/etc/passwd",
		"..",
		"sub/dir/file.txt",
		"%2e%2e%2fencoded.txt", // stays literal: decoded only once, by the query parser
	}
	for _, name := range names {
		res := upload(t, dir, name, 2, strings.NewReader("hi"))
		if res.StatusCode != 200 {
			t.Errorf("%q: status %d", name, res.StatusCode)
			continue
		}
		saved := savedAs(t, res)
		if strings.ContainsAny(saved, `/\`) || saved == ".." {
			t.Errorf("%q saved as %q", name, saved)
		}
	}

	// Nothing may exist outside dir.
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if !d.IsDir() && filepath.Dir(path) != dir {
			t.Errorf("file written outside the save folder: %s", path)
		}
		return nil
	})
}

func TestUploadBadRequests(t *testing.T) {
	dir := t.TempDir()
	h := NewHandler(Config{Token: testToken, Static: testFS, SaveDir: dir})
	tests := []struct {
		method, target string
		want           int
	}{
		{"POST", "/" + testToken + "/upload?name=a.txt", 400},             // no size
		{"POST", "/" + testToken + "/upload?name=a.txt&size=-1", 400},     // negative
		{"POST", "/" + testToken + "/upload?name=a.txt&size=abc", 400},    // not a number
		{"GET", "/" + testToken + "/upload?name=a.txt&size=1", 405},       // wrong method
		{"POST", "/wrongtoken99/upload?name=a.txt&size=1", 403},           // bad token
		{"POST", "/upload?name=a.txt&size=1", 403},                        // no token
		{"POST", "/" + testToken + "x/upload?name=a.txt&size=1", 403},     // token + extra
		{"PUT", "/" + strings.ToUpper(testToken) + "/upload?size=1", 403}, // wrong case
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, strings.NewReader("x")))
		if rec.Code != tt.want {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.target, rec.Code, tt.want)
		}
	}
	if names := files(t, dir); len(names) != 0 {
		t.Errorf("folder has %v, want empty", names)
	}
}

func TestUploadRejectedWhileStopping(t *testing.T) {
	dir := t.TempDir()
	h := NewHandler(Config{Token: testToken, Static: testFS, SaveDir: dir})
	h.BeginShutdown()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/"+testToken+"/upload?name=a&size=1", strings.NewReader("x")))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status %d, want 503", rec.Code)
	}
}

func TestParseBatch(t *testing.T) {
	tests := []struct {
		query string
		want  Batch
	}{
		{"batch=abc123&index=3&total=10", Batch{"abc123", 3, 10}},
		{"batch=abc123&index=1&total=1", Batch{"abc123", 1, 1}},
		{"", Batch{}},
		{"batch=abc123&index=0&total=10", Batch{}},   // index is 1-based
		{"batch=abc123&index=11&total=10", Batch{}},  // past the end
		{"batch=abc123&index=1&total=0", Batch{}},    // empty batch
		{"batch=abc123&index=1", Batch{}},            // no total
		{"batch=a%20b&index=1&total=2", Batch{}},     // space in ID
		{"batch=%1b%5b2J&index=1&total=2", Batch{}},  // terminal escape codes in ID
		{"batch=abc&index=1&total=9999999", Batch{}}, // implausibly many
		{"batch=" + strings.Repeat("a", 33) + "&index=1&total=2", Batch{}},
	}
	for _, tt := range tests {
		q, _ := url.ParseQuery(tt.query)
		if got := parseBatch(q); got != tt.want {
			t.Errorf("parseBatch(%q) = %+v, want %+v", tt.query, got, tt.want)
		}
	}
}

// recordingReporter remembers EndBatch calls.
type recordingReporter struct {
	nopReporter
	ended []Batch
}

// This method "overrides" the one from the embedded nopReporter: Go has
// no inheritance, but an embedded type's methods are promoted unless the
// outer type defines its own.
func (r *recordingReporter) EndBatch(id string, total int) {
	r.ended = append(r.ended, Batch{ID: id, Total: total})
}

func TestBatchDone(t *testing.T) {
	rep := &recordingReporter{}
	h := NewHandler(Config{Token: testToken, Static: testFS, SaveDir: t.TempDir(), Reporter: rep})
	tests := []struct {
		method, query string
		want          int
	}{
		{"POST", "batch=abc&total=3", 204},
		{"GET", "batch=abc&total=3", 405},
		{"POST", "batch=abc", 400},
		{"POST", "batch=a-b&total=3", 400},
		{"POST", "total=3", 400},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tt.method, "/"+testToken+"/batch-done?"+tt.query, nil))
		if rec.Code != tt.want {
			t.Errorf("%s %s: status %d, want %d", tt.method, tt.query, rec.Code, tt.want)
		}
	}
	if len(rep.ended) != 1 || rep.ended[0] != (Batch{ID: "abc", Total: 3}) {
		t.Errorf("EndBatch calls: %+v", rep.ended)
	}

	// Without the token it's the usual 403.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/batch-done?batch=abc&total=3", nil))
	if rec.Code != 403 {
		t.Errorf("no token: status %d", rec.Code)
	}
}

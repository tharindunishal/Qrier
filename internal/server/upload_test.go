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

package server

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

const testToken = "abcdefghjkmn"

// testFS is an in-memory file system standing in for the embedded web files.
var testFS = fstest.MapFS{
	"index.html":    {Data: []byte("<h1>Qrier</h1>")},
	"app.css":       {Data: []byte("body{}")},
	"app.js":        {Data: []byte("1")},
	"keepawake.mp4": {Data: []byte("\x00\x01\x02\x03")},
	"sub/x.js":      {Data: []byte("x")},
	"../secret":     {Data: []byte("nope")}, // can't be reached via a valid path
	"secret.html":   {Data: []byte("only reachable with the token")},
}

// do sends a request with a raw path. httptest.NewRequest doesn't clean
// paths, so "/../" survives, just like a crafted request off the network.
func do(t *testing.T, method, path string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, "http://192.168.1.2:8765/", nil)
	req.URL.Path = path
	rec := httptest.NewRecorder()
	NewHandler(Config{Token: testToken, Static: testFS, SaveDir: t.TempDir()}).ServeHTTP(rec, req)
	return rec.Result()
}

func TestTokenRequired(t *testing.T) {
	paths := []string{
		"/",
		"/index.html",
		"/app.css",
		"/secret.html",
		"/wrongtoken12/",
		"/ABCDEFGHJKMN/", // tokens are case-sensitive
		"/abcdefghjkm/",  // one character short
		"/abcdefghjkmnx/",
		"/../" + testToken + "/",
		"//" + testToken + "/",
		"/" + testToken + "x/index.html",
		"",
	}
	for _, p := range paths {
		for _, m := range []string{"GET", "POST", "PUT", "HEAD"} {
			res := do(t, m, p)
			if res.StatusCode != http.StatusForbidden {
				t.Errorf("%s %q: status %d, want 403", m, p, res.StatusCode)
			}
			// The 403 must look the same everywhere and reveal nothing.
			body, _ := io.ReadAll(res.Body)
			if m != "HEAD" && strings.TrimSpace(string(body)) != "Forbidden" {
				t.Errorf("%s %q: body %q, want just Forbidden", m, p, body)
			}
		}
	}
}

func TestServesPageWithToken(t *testing.T) {
	res := do(t, "GET", "/"+testToken+"/")
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || string(body) != "<h1>Qrier</h1>" {
		t.Fatalf("got %d %q", res.StatusCode, body)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type %q", ct)
	}
	if res.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Error("missing Referrer-Policy")
	}

	for name, want := range map[string]string{
		"app.css":       "text/css; charset=utf-8",
		"app.js":        "text/javascript; charset=utf-8",
		"keepawake.mp4": "video/mp4",
	} {
		res = do(t, "GET", "/"+testToken+"/"+name)
		if res.StatusCode != 200 || res.Header.Get("Content-Type") != want {
			t.Errorf("%s: %d %q, want %q", name, res.StatusCode, res.Header.Get("Content-Type"), want)
		}
	}
}

func TestVideoRangeRequest(t *testing.T) {
	// iOS Safari fetches videos in pieces with Range requests.
	req := httptest.NewRequest("GET", "/"+testToken+"/keepawake.mp4", nil)
	req.Header.Set("Range", "bytes=0-1")
	rec := httptest.NewRecorder()
	NewHandler(Config{Token: testToken, Static: testFS, SaveDir: t.TempDir()}).ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "\x00\x01" {
		t.Errorf("got %d %q, want 206 with the first 2 bytes", rec.Code, rec.Body.String())
	}
}

func TestRedirectsBareToken(t *testing.T) {
	res := do(t, "GET", "/"+testToken)
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/"+testToken+"/" {
		t.Errorf("got %d Location=%q", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestNoTraversalOrListing(t *testing.T) {
	paths := []string{
		"/" + testToken + "/../secret",
		"/" + testToken + "/sub/../../secret",
		"/" + testToken + "/./index.html",
		"/" + testToken + "//index.html",
		"/" + testToken + "/sub",  // directory: no listing
		"/" + testToken + "/sub/", // directory: no listing
		"/" + testToken + "/missing.js",
		"/" + testToken + "/..\\secret",
	}
	for _, p := range paths {
		if res := do(t, "GET", p); res.StatusCode != http.StatusNotFound {
			t.Errorf("GET %q: status %d, want 404", p, res.StatusCode)
		}
	}
}

func TestMethodNotAllowed(t *testing.T) {
	res := do(t, "DELETE", "/"+testToken+"/index.html")
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", res.StatusCode)
	}
}

func TestListenFallback(t *testing.T) {
	// Occupy a free port, then ask for it again.
	busy, _, err := Listen(0, false) // port 0: the OS picks a free one
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := busy.Addr().(*net.TCPAddr).Port

	if _, _, err := Listen(port, false); err == nil {
		t.Fatal("expected an error for a busy port without fallback")
	}
	ln, got, err := Listen(port, true)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if got == port {
		t.Errorf("got the busy port %d", got)
	}
}

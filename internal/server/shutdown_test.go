package server

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// Hard constraint 5: no overall read/write timeout that would cut off a
// multi-GB upload, but slow headers and idle connections are dropped.
func TestServerTimeoutsAllowLongUploads(t *testing.T) {
	srv := NewHTTPServer(http.NotFoundHandler())
	if srv.ReadTimeout != 0 || srv.WriteTimeout != 0 {
		t.Errorf("ReadTimeout=%v WriteTimeout=%v: these would cut off long uploads", srv.ReadTimeout, srv.WriteTimeout)
	}
	if srv.ReadHeaderTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Errorf("ReadHeaderTimeout=%v IdleTimeout=%v: both should be set", srv.ReadHeaderTimeout, srv.IdleTimeout)
	}
}

// Hard constraint 4: on shutdown, uploads in progress are aborted and
// their .part files deleted. This runs a real server over real TCP, the
// way main does at Ctrl+C.
func TestShutdownAbortsUploadAndDeletesPart(t *testing.T) {
	dir := t.TempDir()
	h := NewHandler(Config{Token: testToken, Static: testFS, SaveDir: dir})
	srv := NewHTTPServer(h)
	ln, _, err := Listen(0, false)
	if err != nil {
		t.Fatal(err)
	}
	go srv.Serve(ln)

	// io.Pipe gives a body we control: write some bytes, then never finish,
	// like a phone in the middle of sending a big video.
	pr, pw := io.Pipe()
	url := "http://" + ln.Addr().String() + "/" + testToken + "/upload?name=big.mov&size=1000000000"
	req, _ := http.NewRequest("POST", url, pr)
	req.ContentLength = 1_000_000_000
	clientDone := make(chan error, 1)
	go func() {
		res, err := http.DefaultClient.Do(req)
		if err == nil {
			res.Body.Close()
		}
		clientDone <- err
	}()
	go pw.Write(make([]byte, 64<<10)) // blocks until read; that's fine

	// Wait until the .part file exists: the upload is under way.
	if !waitFor(func() bool { return countFiles(t, dir, ".part") == 1 }) {
		t.Fatal("upload never started")
	}

	// What main does on Ctrl+C.
	h.BeginShutdown()
	srv.Close()
	if !h.WaitUploads(5 * time.Second) {
		t.Fatal("upload didn't stop within 5 s")
	}
	pw.Close()
	<-clientDone

	if n := countFiles(t, dir, ""); n != 0 {
		t.Errorf("%d files left in the save folder after shutdown, want 0", n)
	}
}

func waitFor(cond func() bool) bool {
	for range 200 {
		if cond() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

// countFiles counts files in dir whose names end in suffix.
func countFiles(t *testing.T, dir, suffix string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), suffix) {
			n++
		}
	}
	return n
}

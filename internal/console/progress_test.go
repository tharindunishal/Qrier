package console

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestFitName(t *testing.T) {
	if got := fitName("a.jpg", 10); got != "a.jpg     " {
		t.Errorf("padding: %q", got)
	}
	got := fitName("IMG_20241225_123456_0001.JPG", 15)
	if utf8.RuneCountInString(got) != 15 || !strings.HasSuffix(got, ".JPG") || !strings.Contains(got, "…") {
		t.Errorf("shortening: %q", got)
	}
	if got := fitName("ශ්‍රී ලංකාව.jpg", 30); utf8.RuneCountInString(got) != 30 {
		t.Errorf("unicode padding: %q", got)
	}
}

func TestBar(t *testing.T) {
	if got := bar(0, 100); got != strings.Repeat("░", barWidth) {
		t.Errorf("empty bar %q", got)
	}
	if got := bar(100, 100); got != strings.Repeat("█", barWidth) {
		t.Errorf("full bar %q", got)
	}
	if got := bar(50, 100); strings.Count(got, "█") != barWidth/2 {
		t.Errorf("half bar %q", got)
	}
	if got := bar(0, 0); got != strings.Repeat("█", barWidth) {
		t.Errorf("empty file bar %q", got)
	}
}

// fakeClock lets the test move time forward by hand.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func TestProgressLiveThrottlesAndFinishes(t *testing.T) {
	var sb strings.Builder
	clock := &fakeClock{t: time.Unix(1_000_000, 0)}
	p := NewProgress(&sb, true)
	p.now = clock.now

	tr := p.Start("video.mp4", 10_000_000, Batch{})
	draws := strings.Count(sb.String(), "\r")

	// 100 quick updates within 100 ms: no redraws (throttled).
	for i := range 100 {
		tr.Progress(int64(i * 1000))
		clock.advance(time.Millisecond)
	}
	if got := strings.Count(sb.String(), "\r"); got != draws {
		t.Errorf("redrew %d times within the throttle window", got-draws)
	}

	clock.advance(300 * time.Millisecond)
	tr.Progress(5_000_000)
	if !strings.Contains(sb.String(), " 50%") {
		t.Errorf("no 50%% line in %q", sb.String())
	}

	clock.advance(time.Second)
	tr.Done("video (1).mp4")
	out := sb.String()
	if !strings.HasSuffix(out, "\n") || !strings.Contains(out, markOK+" video.mp4") || !strings.Contains(out, "saved as video (1).mp4") {
		t.Errorf("final line wrong: %q", out)
	}
}

func TestProgressPlain(t *testing.T) {
	var sb strings.Builder
	p := NewProgress(&sb, false)
	tr := p.Start("a.txt", 3, Batch{})
	tr.Progress(3)
	tr.Fail("connection lost")
	out := sb.String()
	if strings.ContainsAny(out, "\r\x1b") {
		t.Errorf("plain output has control codes: %q", out)
	}
	if !strings.Contains(out, "Receiving a.txt") || !strings.Contains(out, markFail+" a.txt  3 B  failed (connection lost)") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestBatchAndSessionSummary(t *testing.T) {
	var sb strings.Builder
	clock := &fakeClock{t: time.Unix(1_000_000, 0)}
	p := NewProgress(&sb, false)
	p.now = clock.now

	// A batch of 3: two succeed, one fails.
	for i, ok := range []bool{true, false, true} {
		tr := p.Start("f.jpg", 2_000_000, Batch{ID: "b1", Index: i + 1, Total: 3})
		clock.advance(10 * time.Second)
		if ok {
			tr.Done("f.jpg")
		} else {
			tr.Fail("connection lost")
		}
	}
	if strings.Contains(sb.String(), "──") {
		t.Fatalf("summary printed before the batch ended:\n%s", sb.String())
	}
	p.EndBatch("b1", 3)
	if !strings.Contains(sb.String(), "── 2 of 3 files received · 4.0 MB · 30s · 1 failed ──") {
		t.Errorf("missing batch summary:\n%s", sb.String())
	}

	// A batch where the last file never reached the server: the page's
	// count decides, so the missing file shows as failed.
	sb.Reset()
	p.Start("h.jpg", 1000, Batch{ID: "b3", Index: 1, Total: 2}).Done("h.jpg")
	p.EndBatch("b3", 2)
	if !strings.Contains(sb.String(), "── 1 of 2 files received · 1.0 KB · <1s · 1 failed ──") {
		t.Errorf("missing summary for incomplete batch:\n%s", sb.String())
	}

	// A one-file batch gets no extra summary line.
	sb.Reset()
	p.Start("g.jpg", 1000, Batch{ID: "b2", Index: 1, Total: 1}).Done("g.jpg")
	p.EndBatch("b2", 1)
	if strings.Contains(sb.String(), "──") {
		t.Errorf("unexpected summary for a single file:\n%s", sb.String())
	}

	sb.Reset()
	p.Summary()
	if got := sb.String(); got != "Received 4 files (4.0 MB) this session. 1 upload failed.\n" {
		t.Errorf("session summary: %q", got)
	}
}

func TestSummaryNothingReceived(t *testing.T) {
	var sb strings.Builder
	NewProgress(&sb, true).Summary()
	if sb.String() != "No files received.\n" {
		t.Errorf("got %q", sb.String())
	}
}

func TestFormatDuration(t *testing.T) {
	tests := map[time.Duration]string{
		300 * time.Millisecond:                       "<1s",
		42 * time.Second:                             "42s",
		3*time.Minute + 7*time.Second:                "3m 07s",
		2*time.Hour + 5*time.Minute + 59*time.Second: "2h 05m",
	}
	for d, want := range tests {
		if got := formatDuration(d); got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestPrintlnEndsLiveLine(t *testing.T) {
	var sb strings.Builder
	p := NewProgress(&sb, true)
	p.Start("a.bin", 10, Batch{})
	p.Println("Stopping…")
	if !strings.Contains(sb.String(), "\x1b[K\nStopping…\n") {
		t.Errorf("message not on its own line: %q", sb.String())
	}
}

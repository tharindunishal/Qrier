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

	tr := p.Start("video.mp4", 10_000_000)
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
	if !strings.HasSuffix(out, "\n") || !strings.Contains(out, "✓ video.mp4") || !strings.Contains(out, "saved as video (1).mp4") {
		t.Errorf("final line wrong: %q", out)
	}
}

func TestProgressPlain(t *testing.T) {
	var sb strings.Builder
	p := NewProgress(&sb, false)
	tr := p.Start("a.txt", 3)
	tr.Progress(3)
	tr.Fail("connection lost")
	out := sb.String()
	if strings.ContainsAny(out, "\r\x1b") {
		t.Errorf("plain output has control codes: %q", out)
	}
	if !strings.Contains(out, "Receiving a.txt") || !strings.Contains(out, "✗ a.txt  3 B  failed (connection lost)") {
		t.Errorf("unexpected output: %q", out)
	}
}

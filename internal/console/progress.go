package console

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/tharindunishal/qrier/internal/units"
)

const (
	liveInterval  = 250 * time.Millisecond // ~4 redraws a second
	plainInterval = 5 * time.Second        // a plain line every 5 s
	nameWidth     = 24                     // characters of the file name shown
	barWidth      = 20
	ansiClearLine = "\x1b[K" // erase from the cursor to the end of the line
)

// Progress shows one line per received file. In live mode (an ANSI
// terminal) the line is redrawn in place; otherwise plain lines are
// printed now and then.
//
// Uploads run on their own goroutines, so all output goes through one
// mutex (mutual-exclusion lock): only one goroutine writes at a time.
type Progress struct {
	mu   sync.Mutex
	out  io.Writer
	live bool
	// open is the transfer whose line the cursor is on, in live mode;
	// nil when the cursor is at the start of an empty line.
	open *Transfer
	now  func() time.Time // replaced in tests
}

// NewProgress returns a Progress that writes to out.
func NewProgress(out io.Writer, live bool) *Progress {
	return &Progress{out: out, live: live, now: time.Now}
}

// Println prints a message on its own line, below any live progress line.
func (p *Progress) Println(msg string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.endLineLocked()
	fmt.Fprintln(p.out, msg)
}

// endLineLocked moves to a fresh line if a live line is open. The
// "Locked" suffix is a Go naming habit: the caller must hold p.mu.
func (p *Progress) endLineLocked() {
	if p.open != nil {
		fmt.Fprintln(p.out)
		p.open = nil
	}
}

// Transfer is the progress of one file. Its methods are called by the
// server while the file streams in.
type Transfer struct {
	p        *Progress
	name     string
	size     int64
	received int64

	start    time.Time
	lastDraw time.Time

	// Speed is measured over recent samples, not since the start, so it
	// reacts when the Wi-Fi speeds up or slows down.
	sampleTime  time.Time
	sampleBytes int64
	speed       float64 // bytes per second
}

// Start begins showing a new file.
func (p *Progress) Start(name string, size int64) *Transfer {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.now()
	t := &Transfer{p: p, name: name, size: size, start: now, lastDraw: now, sampleTime: now}
	if p.live {
		t.drawLocked()
	} else {
		p.endLineLocked()
		fmt.Fprintf(p.out, "  Receiving %s (%s)\n", name, units.Bytes(size))
	}
	return t
}

// Progress records that received bytes have arrived so far.
func (t *Transfer) Progress(received int64) {
	p := t.p
	p.mu.Lock()
	defer p.mu.Unlock()

	t.received = received
	now := p.now()
	interval := plainInterval
	if p.live {
		interval = liveInterval
	}
	if now.Sub(t.lastDraw) < interval {
		return // throttle: most calls just update the counter
	}
	t.lastDraw = now
	t.updateSpeed(now)

	if p.live {
		t.drawLocked()
	} else {
		fmt.Fprintf(p.out, "  %s  %s of %s  %d%%  %s/s\n",
			t.name, units.Bytes(t.received), units.Bytes(t.size), t.percent(), units.Bytes(int64(t.speed)))
	}
}

// Done ends the line with "✓ saved as <name>".
func (t *Transfer) Done(savedAs string) {
	elapsed := t.p.now().Sub(t.start)
	avg := ""
	if secs := elapsed.Seconds(); secs >= 0.5 {
		avg = fmt.Sprintf(", %s/s", units.Bytes(int64(float64(t.size)/secs)))
	}
	t.finish(fmt.Sprintf("✓ %s  %s  saved as %s  (%s%s)",
		t.name, units.Bytes(t.size), savedAs, formatDuration(elapsed), avg))
}

// Fail ends the line with "✗ failed (reason)".
func (t *Transfer) Fail(reason string) {
	t.finish(fmt.Sprintf("✗ %s  %s  failed (%s)", t.name, units.Bytes(t.size), reason))
}

func (t *Transfer) finish(msg string) {
	p := t.p
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.live && p.open == t {
		// Overwrite our own progress line with the result.
		fmt.Fprint(p.out, "\r  "+msg+ansiClearLine+"\n")
		p.open = nil
		return
	}
	p.endLineLocked()
	fmt.Fprintln(p.out, "  "+msg)
}

// drawLocked redraws this transfer's live line.
func (t *Transfer) drawLocked() {
	p := t.p
	if p.open != t {
		p.endLineLocked() // another file's line is open: start a new one
	}
	speed := ""
	if t.speed > 0 {
		speed = units.Bytes(int64(t.speed)) + "/s"
	}
	// \r returns to the start of the line; the clear code wipes leftovers
	// from a longer previous version of the line.
	fmt.Fprintf(p.out, "\r  %s %9s  %s %3d%%  %s%s",
		fitName(t.name, nameWidth), units.Bytes(t.size), bar(t.received, t.size), t.percent(), speed, ansiClearLine)
	p.open = t
}

func (t *Transfer) updateSpeed(now time.Time) {
	dt := now.Sub(t.sampleTime).Seconds()
	if dt < 0.2 {
		return
	}
	current := float64(t.received-t.sampleBytes) / dt
	if t.speed == 0 {
		t.speed = current
	} else {
		// Exponential moving average: mostly the old value, partly the
		// new one, so the number doesn't jump around.
		t.speed = 0.7*t.speed + 0.3*current
	}
	t.sampleTime, t.sampleBytes = now, t.received
}

func (t *Transfer) percent() int {
	if t.size <= 0 {
		return 100
	}
	return int(t.received * 100 / t.size)
}

// bar draws a progress bar like ███████░░░░░░░░.
func bar(done, total int64) string {
	filled := barWidth
	if total > 0 {
		filled = int(done * barWidth / total)
	}
	filled = min(max(filled, 0), barWidth) // min and max are built in since Go 1.21
	return strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
}

// fitName pads or shortens name to exactly width characters. Long names
// keep their start and end ("IMG_20241…5_0001.JPG"), so the extension shows.
func fitName(name string, width int) string {
	r := []rune(name) // a rune is one Unicode character, however many bytes
	if len(r) > width {
		head := (width - 1) / 2
		tail := width - 1 - head
		return string(r[:head]) + "…" + string(r[len(r)-tail:])
	}
	return name + strings.Repeat(" ", width-utf8.RuneCountInString(name))
}

func formatDuration(d time.Duration) string {
	switch {
	case d < time.Second:
		return "<1s"
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm %02ds", int(d.Minutes()), int(d.Seconds())%60)
	default:
		return fmt.Sprintf("%dh %02dm", int(d.Hours()), int(d.Minutes())%60)
	}
}

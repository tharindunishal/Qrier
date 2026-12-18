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

// Marks at the start of a finished file's line. terminal_windows.go swaps
// them for characters the classic Windows console can show.
var (
	markOK   = "✓"
	markFail = "✗"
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

	batches map[string]*stats // batches in progress, by ID
	session stats             // everything since Qrier started
}

// Batch identifies a group of files the user sent with one tap: this file
// is number Index (1-based) of Total. The zero value means "no batch".
type Batch struct {
	ID           string
	Index, Total int
}

// stats counts finished files.
type stats struct {
	received, failed int
	bytes            int64 // bytes of received files
	start            time.Time
}

// NewProgress returns a Progress that writes to out.
func NewProgress(out io.Writer, live bool) *Progress {
	return &Progress{out: out, live: live, now: time.Now, batches: map[string]*stats{}}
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
	batch    Batch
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
func (p *Progress) Start(name string, size int64, batch Batch) *Transfer {
	p.mu.Lock()
	defer p.mu.Unlock()

	now := p.now()
	if batch.ID != "" && p.batches[batch.ID] == nil {
		p.batches[batch.ID] = &stats{start: now}
	}
	t := &Transfer{p: p, name: name, size: size, batch: batch, start: now, lastDraw: now, sampleTime: now}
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
	t.finish(true, fmt.Sprintf(markOK+" %s  %s  saved as %s  (%s%s)",
		t.name, units.Bytes(t.size), savedAs, formatDuration(elapsed), avg))
}

// Fail ends the line with "✗ failed (reason)".
func (t *Transfer) Fail(reason string) {
	t.finish(false, fmt.Sprintf(markFail+" %s  %s  failed (%s)", t.name, units.Bytes(t.size), reason))
}

func (t *Transfer) finish(ok bool, msg string) {
	p := t.p
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.live && p.open == t {
		// Overwrite our own progress line with the result.
		fmt.Fprint(p.out, "\r  "+msg+ansiClearLine+"\n")
		p.open = nil
	} else {
		p.endLineLocked()
		fmt.Fprintln(p.out, "  "+msg)
	}

	p.session.add(ok, t.size)
	if bs := p.batches[t.batch.ID]; bs != nil {
		bs.add(ok, t.size)
	}
}

// EndBatch prints the summary for a batch, once the page says it's over.
// A batch of one file needs no summary: its own line says it all.
func (p *Progress) EndBatch(id string, total int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	bs := p.batches[id]
	delete(p.batches, id)
	if total <= 1 {
		return
	}
	if bs == nil { // none of its files reached us
		bs = &stats{start: p.now()}
	}
	p.endLineLocked()
	fmt.Fprintln(p.out, "  "+batchSummary(bs, total, p.now().Sub(bs.start)))
}

func (s *stats) add(ok bool, size int64) {
	if ok {
		s.received++
		s.bytes += size
	} else {
		s.failed++
	}
}

// batchSummary reads like "── 10 files received · 4.2 GB · 3m 12s ──", or
// "── 9 of 10 files received · 4.1 GB · 3m 12s · 1 failed ──". Files the
// phone never managed to send at all count as failed.
func batchSummary(bs *stats, total int, took time.Duration) string {
	got := plural(bs.received, "file")
	if bs.received != total {
		got = fmt.Sprintf("%d of %s", bs.received, plural(total, "file"))
	}
	msg := fmt.Sprintf("── %s received · %s · %s", got, units.Bytes(bs.bytes), formatDuration(took))
	if failed := total - bs.received; failed > 0 {
		msg += fmt.Sprintf(" · %d failed", failed)
	}
	return msg + " ──"
}

// Summary prints the totals for the whole session, for when Qrier stops.
func (p *Progress) Summary() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.endLineLocked()

	s := p.session
	if s.received == 0 && s.failed == 0 {
		fmt.Fprintln(p.out, "No files received.")
		return
	}
	msg := fmt.Sprintf("Received %s (%s) this session.", plural(s.received, "file"), units.Bytes(s.bytes))
	if s.failed > 0 {
		msg += fmt.Sprintf(" %s failed.", plural(s.failed, "upload"))
	}
	fmt.Fprintln(p.out, msg)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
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

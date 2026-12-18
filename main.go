// Command qrier receives files from a phone over the local Wi-Fi network.
//
// Run it, scan the QR code it prints with your phone, pick files in the
// browser page that opens, and they are saved to Downloads/Qrier.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tharindunishal/qrier/internal/console"
	"github.com/tharindunishal/qrier/internal/netinfo"
	"github.com/tharindunishal/qrier/internal/savedir"
	"github.com/tharindunishal/qrier/internal/server"
	"github.com/tharindunishal/qrier/internal/token"
	"github.com/tharindunishal/qrier/web"
)

// version is replaced at build time by the Makefile:
//
//	go build -ldflags "-X main.version=0.1.0"
//
// "-X" can only set package-level string variables, which is why this is a
// var and not a const. Builds that skip the Makefile (go install, go build)
// leave it as "dev"; main then asks resolveVersion for a better answer.
var version = "dev"

// resolveVersion picks the version to show. linked is the value set by
// -ldflags (or "dev"); module is the version Go recorded for the main
// module when it built the binary (see main).
//
//   - The Makefile's value always wins.
//   - `go install github.com/tharindunishal/qrier@v0.1.0` records "v0.1.0".
//   - `go build` in a git checkout records the tag, or a pseudo-version such
//     as "v0.1.1-0.20261218095355-a5cac6a7dcdb" for commits after a tag.
//   - `go run` and builds outside git record "(devel)" or nothing: keep "dev".
//
// The leading "v" is dropped to match the Makefile's output ("0.1.0").
func resolveVersion(linked, module string) string {
	if linked != "dev" {
		return linked
	}
	if module == "" || module == "(devel)" {
		return "dev"
	}
	return strings.TrimPrefix(module, "v")
}

// defaultPort is the first port Qrier tries to listen on.
const defaultPort = 8765

func main() {
	// os.Exit skips deferred functions, so all real work happens in run()
	// and main only turns its error into an exit code. This is a common Go
	// pattern for CLIs.

	// debug.ReadBuildInfo returns what the Go toolchain embedded in this
	// binary when it was built, including the main module's version. ok is
	// false only in binaries built without module support.
	if info, ok := debug.ReadBuildInfo(); ok {
		version = resolveVersion(version, info.Main.Version)
	}

	err := run(os.Args[1:])
	if err == nil {
		return
	}
	code := 2 // bad usage: the flag package already printed the problem
	if !errors.Is(err, errBadUsage) {
		fmt.Fprintln(os.Stderr, "Error:", err)
		code = 1
	}
	// Double-clicked on Windows: the console window closes as soon as we
	// exit, so wait for Enter, or nobody could read the error.
	if console.OwnConsole() {
		fmt.Fprint(os.Stderr, "\nPress Enter to close this window.")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
	os.Exit(code)
}

// errBadUsage signals a command-line mistake that has already been reported.
var errBadUsage = errors.New("bad usage")

func run(args []string) error {
	// A FlagSet is a self-contained flag parser. Go's flag package accepts
	// both -port and --port, so the README can document the double-dash form.
	fs := flag.NewFlagSet("qrier", flag.ContinueOnError)
	port := fs.Int("port", defaultPort, "port to listen on (tries the next ports if busy)")
	ipFlag := fs.String("ip", "", "LAN IP address to put in the QR code (auto-detected if empty)")
	showVersion := fs.Bool("version", false, "print the version and exit")
	fs.Usage = func() { printUsage(fs) }

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp { // -h / --help is not an error for the user
			return nil
		}
		return errBadUsage
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (see qrier --help)", fs.Arg(0))
	}

	if *showVersion {
		fmt.Println("qrier", version)
		return nil
	}

	// fs.Visit calls the function for each flag the user actually set. If
	// they chose a port, use exactly that one; only the default falls back
	// to the next free port.
	portSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portSet = true
		}
	})
	if *port < 1 || *port > 65535 {
		return fmt.Errorf("--port must be between 1 and 65535, not %d", *port)
	}

	host, others, err := chooseIP(*ipFlag)
	if err != nil {
		return err
	}
	saveDir, err := savedir.Ensure()
	if err != nil {
		return err
	}
	ln, actualPort, err := server.Listen(*port, !portSet)
	if err != nil {
		return err
	}
	defer ln.Close()

	tok := token.New()
	url := "http://" + net.JoinHostPort(host, strconv.Itoa(actualPort)) + "/" + tok + "/"

	// Check once whether the terminal understands colours and cursor
	// movement; the QR code and the progress lines both depend on it.
	ansi := console.SupportsANSI(os.Stdout)
	printBanner(os.Stdout, ansi, url, saveDir, *port, actualPort, others)

	progress := console.NewProgress(os.Stdout, ansi)
	handler := server.NewHandler(server.Config{
		Token:    tok,
		Static:   web.Files(),
		SaveDir:  saveDir,
		Reporter: reporter{progress},
	})
	srv := server.NewHTTPServer(handler)

	// NotifyContext returns a context that is "cancelled" when Ctrl+C (or a
	// termination signal) arrives. A context is Go's standard way to tell
	// running work to stop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Serve blocks until the server stops, so it runs in a goroutine (a
	// lightweight thread started with `go`). It reports back through a
	// channel, a typed pipe between goroutines.
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	// select waits for whichever happens first.
	select {
	case err := <-serveErr:
		return fmt.Errorf("server stopped: %w", err)
	case <-ctx.Done():
	}

	progress.Println("\nStopping…")
	// Abort uploads in progress: closing their connections makes their
	// reads fail, and each one deletes its .part file. Then wait for that
	// cleanup to finish before exiting.
	handler.BeginShutdown()
	_ = srv.Close()
	if !handler.WaitUploads(5 * time.Second) {
		progress.Println("Some uploads did not stop in time; check the save folder for .part files.")
	}
	progress.Summary()
	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// reporter connects the server to the terminal progress display.
//
// server.Reporter's Start method must return a server.Transfer interface,
// while console.Progress.Start returns a concrete *console.Transfer. Go
// method signatures must match exactly, so this small adapter converts
// one to the other. It keeps the console package independent of the server.
type reporter struct{ p *console.Progress }

func (r reporter) Start(name string, size int64, b server.Batch) server.Transfer {
	return r.p.Start(name, size, console.Batch{ID: b.ID, Index: b.Index, Total: b.Total})
}

func (r reporter) EndBatch(id string, total int) { r.p.EndBatch(id, total) }

// chooseIP returns the address to put in the URL, plus any other candidate
// addresses to mention in case the first guess is wrong.
func chooseIP(flagIP string) (string, []netinfo.Candidate, error) {
	if flagIP != "" {
		addr, err := netip.ParseAddr(flagIP)
		if err != nil || !addr.Is4() {
			return "", nil, fmt.Errorf("--ip %q is not an IPv4 address like 192.168.1.20", flagIP)
		}
		return addr.String(), nil, nil
	}

	cands, err := netinfo.Detect()
	if err != nil {
		return "", nil, fmt.Errorf("list network interfaces: %w", err)
	}
	if len(cands) == 0 {
		return "", nil, errors.New("no Wi-Fi or Ethernet network address found.\n" +
			"Connect this computer to the same Wi-Fi network as your phone, or pass --ip <address>")
	}
	return cands[0].Addr.String(), cands[1:], nil
}

func printBanner(out io.Writer, colour bool, url, saveDir string, wantPort, gotPort int, others []netinfo.Candidate) {
	fmt.Fprintf(out, "\nQrier %s\n\n", version)

	if err := console.WriteQR(out, url, colour); err != nil {
		fmt.Fprintln(out, "  (could not draw the QR code:", err, ")")
	}

	fmt.Fprintf(out, "\n  %s\n\n", url)
	if gotPort != wantPort {
		fmt.Fprintf(out, "Port %d was busy, so Qrier is using port %d.\n", wantPort, gotPort)
	}
	if len(others) > 0 {
		fmt.Fprintln(out, "This computer has other network addresses too:")
		for _, c := range others {
			fmt.Fprintf(out, "  %s (%s)\n", c.Addr, c.Iface)
		}
		fmt.Fprintf(out, "If your phone can't connect, try one of them, e.g.: qrier --ip %s\n", others[0].Addr)
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "Saving files to: %s\n", saveDir)
	if runtime.GOOS == "windows" {
		fmt.Fprintln(out, "If Windows asks about firewall access, allow it on Private networks.")
	}
	fmt.Fprintln(out, "Press Ctrl+C to stop.")
}

func printUsage(fs *flag.FlagSet) {
	out := fs.Output()
	fmt.Fprintf(out, "Qrier %s: send files from your phone to this computer over Wi-Fi.\n\n", version)
	fmt.Fprintln(out, "Usage:")
	fmt.Fprintln(out, "  qrier [flags]")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Flags:")
	fmt.Fprintf(out, "  --port <n>        port to listen on (default %d; tries the next ports if busy)\n", defaultPort)
	fmt.Fprintln(out, "  --ip <address>    LAN IP address to use in the QR code (default: auto-detect)")
	fmt.Fprintln(out, "  --version         print the version and exit")
	fmt.Fprintln(out, "  --help            show this help")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "Files are saved in the Qrier folder inside your Downloads folder.")
}

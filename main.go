// Command qrier receives files from a phone over the local Wi-Fi network.
//
// Run it, scan the QR code it prints with your phone, pick files in the
// browser page that opens, and they are saved to Downloads/Qrier.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

// version is replaced at build time by the Makefile:
//
//	go build -ldflags "-X main.version=0.1.0"
//
// "-X" can only set package-level string variables, which is why this is a
// var and not a const. Plain `go run .` leaves it as "dev".
var version = "dev"

// defaultPort is the first port Qrier tries to listen on.
const defaultPort = 8765

func main() {
	// os.Exit skips deferred functions, so all real work happens in run()
	// and main only turns its error into an exit code. This is a common Go
	// pattern for CLIs.
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, errBadUsage) {
			os.Exit(2) // the flag package already printed the problem and usage
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// errBadUsage signals a command-line mistake that has already been reported.
var errBadUsage = errors.New("bad usage")

func run(args []string) error {
	// A FlagSet is a self-contained flag parser. Go's flag package accepts
	// both -port and --port, so the README can document the double-dash form.
	fs := flag.NewFlagSet("qrier", flag.ContinueOnError)
	port := fs.Int("port", defaultPort, "port to listen on (tries the next ports if busy)")
	ip := fs.String("ip", "", "LAN IP address to put in the QR code (auto-detected if empty)")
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

	// The server is built in step 2. For now, just echo the settings.
	fmt.Printf("Qrier %s\n", version)
	fmt.Printf("port=%d ip=%q (server not implemented yet)\n", *port, *ip)
	return nil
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
}

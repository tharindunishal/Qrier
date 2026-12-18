# AGENTS.md

Guidance for AI coding agents (Claude Code, Copilot, and others) working on Qrier.

## Project purpose

Qrier sends files from a phone (iPhone or Android) to a computer (Linux or Windows) over the local Wi-Fi network. The computer runs a small Go program, `qrier`, from the terminal. The phone needs only its web browser, with no app to install.

1. The user runs `qrier`. It prints a QR code and a URL that carries a random access token.
2. The phone scans the QR code and opens the upload page.
3. The user picks files and taps Send. Files upload one at a time and are saved to `Downloads/Qrier`.

v1 is upload-only: there is no downloading, no file listing and no other file access.

## Architecture and folder structure

```
main.go               CLI flags, startup output, wiring, shutdown, Windows double-click pause
internal/netinfo/     LAN IPv4 detection and network interface filtering
internal/token/       random access token generation and comparison
internal/savedir/     resolves the save folder (Downloads/Qrier, XDG on Linux)
internal/filename/    filename sanitizing and no-overwrite (collision) naming
internal/server/      HTTP server, token check, upload handler (stream to .part, rename)
internal/console/     terminal QR code, receive progress lines, Windows console helpers
internal/units/       human-readable byte sizes (same rules as the page's JS)
web/static/           frontend (HTML, CSS, vanilla JS, keep-awake video), embedded with go:embed
Makefile              run, build, build-all, test
THIRD_PARTY_NOTICES.md  licenses of bundled third-party code (rsc.io/qr, NoSleep.js video, Go stdlib)
```

- The frontend is plain HTML, CSS and JavaScript with no build step. It is compiled into the binary with Go's `embed` package, so the program is a single file.
- URLs are `http://<ip>:<port>/<token>/...`. The page uses relative URLs only, so every request carries the token. Requests without it get a plain `403 Forbidden`.
- Each upload is one request: `POST /<token>/upload?name=<URL-encoded>&size=<bytes>` with the raw file bytes as the body. The server streams the body through a 256 KiB buffer into `<name>.<random>.part` in the save folder (`os.CreateTemp`). If the byte count matches `size`, it reserves the final name with `O_CREATE|O_EXCL` (trying `name (1)`, `name (2)`, ...) and renames the `.part` file onto it. Otherwise it deletes the `.part` file. Success returns `{"savedAs": "<final name>"}`.
- The page tags uploads with `batch=<random id>&index=<i>&total=<n>`. When a run (one tap of Send or Retry) ends, it calls `POST /<token>/batch-done?batch=<id>&total=<n>`, and the terminal prints the batch summary.
- Keep-awake (`web/static/keepawake.js`): Wake Lock needs HTTPS, so the page plays a tiny hidden video while uploading. The video has a silent audio track, is **not** muted, and loops by seeking back rather than with the `loop` attribute. Muted or `loop` videos don't keep the screen on in Android Chrome or iOS Safari. `play()` must first be called inside a tap handler (iOS).
- Theme (`web/static/theme.js`): loaded in `<head>` before the stylesheet so the saved choice applies before the first paint. Light/Dark set `data-theme` on `<html>`; Auto removes it and CSS follows `prefers-color-scheme`. `localStorage` access is always in try/catch. Dark colour values appear twice in `app.css` (for `[data-theme="dark"]` and for the Auto media query): change both.
- No inline `<script>` or `style=""` in HTML: the Content-Security-Policy blocks inline scripts.
- The server sets `Content-Type` explicitly for the page's file types (`contentTypes` in `server.go`); don't rely on the OS MIME table.
- Windows specifics live in `internal/console/terminal_windows.go` (ANSI switch-on, double-click detection via `GetConsoleProcessList`, fallback marks for the classic console), with stubs in `terminal_other.go`. Listening uses `tcp4` so a busy IPv4 port is always detected.
- The server reports progress through the `server.Reporter` / `server.Transfer` interfaces; `main.go` adapts `console.Progress` to them.
- On Ctrl+C, `main` calls `Handler.BeginShutdown`, closes all connections (which makes running uploads fail and delete their `.part` files) and waits for them with `Handler.WaitUploads`.

## Commands

```sh
make run                      # run from source
make run ARGS="--port 9000"   # run with flags
make build                    # ./qrier for this machine
make build-all                # dist/ binaries: linux/amd64, linux/arm64, windows/amd64
make test                     # go test ./...
go vet ./...                  # static checks
gofmt -l .                    # must print nothing
```

The version string is injected at link time (`-X main.version=...`) from `git describe`, so tag releases as `vX.Y.Z`. `qrier --version` prints it. Builds that skip the Makefile (`go install ...@vX.Y.Z`, plain `go build`) fall back to the module version Go records in the binary (`resolveVersion` in `main.go`); `go run` shows `dev`.

## Testing

- Unit tests sit next to the code (`*_test.go`) and are table-driven. Run `make test`.
- `internal/server` tests cover the hard constraints: token checks, path traversal, size mismatch, dropped connections, race-safe naming, shutdown deleting `.part` files over real TCP (`shutdown_test.go`), and the server timeout settings. If you change upload code, these must still pass; don't weaken them.
- `web/web_test.go` fails if a page file references an external URL.
- The race detector (`go test -race`) needs cgo and a C compiler.
- The phone page has no automated tests in the repo. Check UI changes in a real phone browser, or at least a mobile-sized browser window.

## Real-device testing status

As of 0.1.0:

- **Tested:** iPhone (iOS Safari) with Ubuntu, covering scanning, single and multi-file uploads, large files, retry, keep-awake and themes.
- **Not tested:** Windows has never been run on a real Windows PC. The double-click pause, firewall hint, console rendering (cmd, PowerShell, Windows Terminal), √/× marks and closing with the X button are all unverified. Android Chrome and the iOS HEIC→JPEG behaviour described in the README are unverified too.
- **macOS:** planned; not built for release or tested. The code compiles for darwin/arm64 and darwin/amd64 and passes `GOOS=darwin go vet ./...`, but `make build-all` doesn't produce Mac binaries yet. The maintainer plans to test on both Windows and macOS. See "macOS support (planned)" below.
- Don't describe untested platforms as working. When the maintainer reports results, update this section and the README's "Testing status".

## macOS support (planned)

Don't start this work until the maintainer asks.

Already fine on macOS:

- `internal/savedir` falls back to `~/Downloads/Qrier` (the XDG lookup is Linux-only).
- `internal/console/terminal_other.go` (`//go:build !windows`) treats macOS like Linux.
- `internal/netinfo` already skips `utun*` VPN adapters. `awdl0` and `llw0` normally have no IPv4 address, so they're excluded anyway.
- Go's linker ad-hoc signs darwin/arm64 binaries, so they can run on Apple Silicon once the user allows them in Gatekeeper.

To do later:

1. Add `darwin/arm64` and `darwin/amd64` to `PLATFORMS` in the Makefile.
2. `internal/netinfo`: add `"bridge"` to `virtualPrefixes` (macOS Internet Sharing creates `bridge100`). Also improve `ifaceScore`: on macOS, `en0` is usually Wi-Fi, but every `en*` name currently scores as wired Ethernet. Add table-driven tests for both.
3. `main.go`: a macOS startup hint like the Windows firewall one: "If macOS asks whether qrier may accept incoming network connections, click Allow."
4. README: replace "macOS (planned)" with real download steps (Gatekeeper **Open Anyway**, `curl`, `go install`, `chmod +x`).
5. CHANGELOG: add the Mac builds under Added, with a Known issues note until they're tested on a real Mac.
6. Optional: a GitHub Actions workflow on a `macos-latest` runner that runs `go test`. This is a new feature, so ask first.

Not planned: code signing and notarization (they need a paid Apple Developer account).

## Hard constraints

Never break these.

1. **Single executable.** `make build-all` produces one self-contained binary per platform, built with `CGO_ENABLED=0`. Cross-compiling from Ubuntu must work.
2. **Plain HTTP only.** The page is served over `http://<LAN-IP>:<port>`, with no HTTPS and no self-signed certificates. The browser treats it as a non-secure context, so do not depend on any API that requires a secure context (Screen Wake Lock, `crypto.randomUUID`, service workers, Clipboard write and so on). If one is used at all, feature-detect it and never rely on it.
3. **Stream uploads straight to disk.** Never hold a whole file in memory; multi-GB videos must work. Send each file as the raw request body, not a buffered multipart form.
4. **No half-files.** Write to a temporary `.part` file in the save folder. Rename it to the final name only when the received byte count matches the declared size. On failure, size mismatch, cancel or shutdown, delete the `.part` file.
5. **Server timeouts must not kill long uploads.** Use `ReadHeaderTimeout` and `IdleTimeout`, but no overall `ReadTimeout` or `WriteTimeout` that would cut off a multi-GB upload.
6. **Cross-platform code.** Use `path/filepath` and the standard library for OS differences. No shell calls (`os/exec`).
7. **Scope.** Build only what the v1 spec describes. Ask before adding features.

Also:

- **No external resources in the page.** No CDNs, external fonts, analytics or remote images. The page must work on a LAN with no internet.
- **Security.** Every request, including the page itself, needs the valid token. Anything else gets a plain `403` that reveals nothing. Files can only be written inside the save folder.
- **Browsers.** The page must work in iOS Safari 16+ and Android Chrome. Uploads use `XMLHttpRequest`, because `fetch` has no upload progress events.

## Dependencies

- Prefer the Go standard library.
- Current third-party code: `rsc.io/qr` (BSD-3-Clause; only `qr`, `coding` and `gf256` are compiled in) and NoSleep.js's video file `web/static/keepawake.mp4` (MIT).
- **Ask the maintainer before adding any other dependency**, Go or JavaScript. Vendored or bundled third-party code must be credited in the README and its license added to `THIRD_PARTY_NOTICES.md`.

## Coding conventions

- Run `gofmt` on all Go code; `go vet ./...` must pass.
- The maintainer is an experienced PHP/Laravel developer who is new to Go. Keep code readable, and comment non-obvious Go patterns (goroutines, channels, `defer`, interfaces, `context`, `embed`, build tags).
- Return errors with context (`fmt.Errorf("create save folder: %w", err)`) rather than panicking. Only `main` decides how to show an error and exit.
- Keep pure logic (sanitizing, collision naming, interface filtering, token checks) in small functions with table-driven unit tests next to them (`*_test.go`).
- Put Windows-only and Unix-only code in files with build constraints (`_windows.go`, `_unix.go`, or `//go:build`) rather than runtime `if` chains where the code would not compile on the other OS.
- Frontend: vanilla JS, no frameworks or transpiling. Mobile-first, large touch targets.
- Commit messages: short imperative subject line, with a body when the reason isn't obvious.

## Working rules

- **Ask before adding features or dependencies.** If something seems missing from the spec, ask instead of building it.
- Do not `git push`; the maintainer manages the remote.
- Keep `CHANGELOG.md` (Keep a Changelog format) up to date under `Unreleased`.

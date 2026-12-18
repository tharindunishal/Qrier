# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- README: a note at the top of "Download and run" saying there are no ready-made downloads yet, with `go install` and build-from-source instructions and how to ask the maintainer for a ready-to-run version.

## [0.1.1] - 2026-12-18

### Added

- Documentation for planned macOS support (README macOS sections, the macOS to-do list in AGENTS.md). No Mac binaries are built yet, and nothing has been tested on a Mac.
- `GOOS=darwin go vet ./...` in the pre-commit checks.

### Fixed

- `qrier --version` printed `dev` when installed with `go install` or built with plain `go build`. It now shows the version Go records in the binary.

## [0.1.0] - 2026-12-18

First release.

### Added

- **Computer side.**
  - `qrier` command for Linux (amd64, arm64) and Windows (amd64), with the `--port`, `--ip`, `--version` and `--help` flags.
  - LAN IPv4 detection that skips loopback, link-local, and virtual, bridge and VPN adapters. It prefers Wi-Fi and private ranges, and lists other candidates with a `--ip` hint.
  - Listens on all IPv4 interfaces. The default port 8765 falls back to the next free port (up to 20 tries); a port given with `--port` is used exactly.
  - Prints a QR code in the terminal, drawn black-on-white with a quiet zone so it scans in light and dark themes, plus the URL and the save folder.
  - Random 12-character access token in the URL, new on every run. Every request without it gets a plain 403.
  - Save folder `Downloads/Qrier`, or the XDG download folder on Linux, created on startup.
  - Receive progress with one line per file (size, bar, percentage, speed), updated in place, or plain lines when the output isn't a terminal.
  - Summary after each batch of files, and for the whole session on Ctrl+C.
  - Graceful shutdown on Ctrl+C that aborts running uploads and deletes their `.part` files.
  - Windows: if `qrier.exe` is double-clicked and exits with an error, the window stays open until Enter is pressed. A firewall hint is printed, and the classic console shows `√`/`×` instead of `✓`/`✗`, which its fonts lack.
- **Phone page.**
  - Works in iOS Safari and Android Chrome with no app.
  - Pick several files, remove some or add more, then send them one at a time. Shows per-file and overall progress ("File 3 of 10 · 47%"), current speed and clear error messages.
  - Retry for each failed file, "Retry all failed", and a completion screen with "Send more".
  - Keeps the phone's screen on while uploading (a hidden silent video, so no HTTPS is needed) and shows a "Keep this screen open" banner.
  - Warns before leaving or reloading the page while files upload, where the browser supports it.
  - Auto / Light / Dark theme switch. Auto follows the phone's setting live, and the choice is remembered and applied before the first paint.
  - No external resources: works on a LAN without internet.
- **File handling.**
  - Uploads stream straight to a `.part` file in the save folder. It's renamed only when the byte count matches the declared size, and deleted on any failure.
  - Filename sanitizing (path parts, control and Windows-forbidden characters, reserved names, length limit) that keeps Unicode names.
  - No overwriting: existing names get ` (1)`, ` (2)` and so on, reserved race-safely.

### Known issues

- Windows support has not yet been tested on a real Windows PC, and Android Chrome has not been tested on a device. See "Testing status" in the README.

[Unreleased]: https://github.com/tharindunishal/qrier/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/tharindunishal/qrier/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/tharindunishal/qrier/releases/tag/v0.1.0

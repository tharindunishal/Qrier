# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Project scaffold: Go module, Makefile (`run`, `build`, `build-all`, `test`), MIT license and documentation.
- `qrier --version` and `qrier --help`.
- LAN IPv4 detection that skips loopback, link-local, and virtual, bridge and VPN adapters, and lists other candidates with a `--ip` hint.
- `--port` and `--ip` flags. The default port 8765 falls back to the next free port (up to 20 tries). Listens on all IPv4 interfaces.
- Random 12-character access token in the URL; every request without it gets a plain 403.
- QR code in the terminal, drawn black-on-white with a quiet zone so it scans in light and dark themes.
- Save folder `Downloads/Qrier` (XDG download folder on Linux), created on startup.
- Upload page: pick several files, remove or add more, then send them one at a time with per-file and overall progress ("File 3 of 10 · 47%"), current speed and clear error messages.
- Retry for each failed file and "Retry all failed"; a completion screen with "Send more".
- Warning before leaving or reloading the page while files are uploading (where the browser supports it).
- Auto / Light / Dark theme switch on the phone page. Auto follows the phone's setting live; the choice is remembered and applied before the first paint.
- Keeps the phone's screen on while uploading (hidden silent video, no HTTPS needed), and shows a "Keep this screen open" banner.
- Terminal summary after each batch (files, total size, time taken) and for the whole session on Ctrl+C.
- Uploads stream straight to a `.part` file, which is renamed only when the byte count matches the declared size and deleted on any failure.
- Filename sanitizing (path parts, control and Windows-forbidden characters, reserved names, length limit), keeping Unicode names.
- No overwriting: existing names get ` (1)`, ` (2)` and so on, reserved race-safely.
- Terminal receive progress: one line per file with size, bar, percentage and speed, updated in place, or plain lines when the output isn't a terminal.
- Windows: when `qrier.exe` is double-clicked and exits with an error, the window stays open until Enter is pressed; a firewall hint is printed; the classic console shows `√`/`×` instead of `✓`/`✗`, which its fonts lack.
- Graceful shutdown on Ctrl+C, aborting running uploads and deleting their `.part` files.

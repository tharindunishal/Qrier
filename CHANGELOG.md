# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Project scaffold: Go module, Makefile (`run`, `build`, `build-all`, `test`), MIT license and documentation.
- `qrier --version` and `qrier --help`.
- LAN IPv4 detection that skips loopback, link-local, and virtual, bridge and VPN adapters, and lists other candidates with a `--ip` hint.
- `--port` and `--ip` flags. The default port 8765 falls back to the next free port (up to 20 tries).
- Random 12-character access token in the URL; every request without it gets a plain 403.
- QR code in the terminal, drawn black-on-white with a quiet zone so it scans in light and dark themes.
- Save folder `Downloads/Qrier` (XDG download folder on Linux), created on startup.
- Embedded placeholder upload page.
- Graceful shutdown on Ctrl+C.

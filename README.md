# Qrier

*Qrier — send files from your phone to your PC over Wi-Fi. Scan a QR code, pick your files, done. No app, no cable, no cloud.*

Qrier is a small, free program for Linux and Windows. Run it, scan the QR code it shows with your phone's camera, and a page opens in your phone's browser. Pick photos, videos or any other files, tap **Send**, and they land in a folder on your computer. Everything stays on your local network.

> **Status:** under development. This README is a first draft and will be finished for v0.1.0.

<!-- Screenshot placeholder: terminal with QR code on the left, phone upload page on the right. -->
![Qrier screenshot](docs/screenshot.png)

## Features

- Works with iPhone (Safari) and Android (Chrome). Nothing to install on the phone.
- One small program on the computer, with no installer and no setup.
- Sends files of any size, including multi-GB videos, streamed straight to disk.
- Several files at once, sent one after another, with progress, speed and retry.
- Never overwrites: if `IMG_1234.JPG` already exists, the new file is saved as `IMG_1234 (1).JPG`.
- No half-finished files: a file only appears once it has fully arrived.
- Private: each run uses a new random link, and nothing goes through the internet.
- Light and dark themes on the phone.

## Download and run

### Linux

1. Download `qrier-<version>-linux-amd64` (or `linux-arm64` for ARM machines such as a Raspberry Pi) from the Releases page.
2. Make it executable and run it:

   ```sh
   chmod +x qrier-*-linux-amd64
   ./qrier-*-linux-amd64
   ```

### Windows

1. Download `qrier-<version>-windows-amd64.exe` from the Releases page.
2. Double-click it, or run it from Windows Terminal, PowerShell or cmd.
3. If Windows asks about firewall access, allow it on **Private networks**.
4. If Windows SmartScreen says it "protected your PC" (the download isn't signed), choose **More info → Run anyway**.

## How to use

1. Connect your phone and computer to the same Wi-Fi network.
2. Run `qrier` on the computer. It shows a QR code and a link.
3. Scan the QR code with your phone's camera and open the link.
4. Tap to choose files, then tap **Send**.
5. Keep the phone's screen on until the upload finishes.
6. Press **Ctrl+C** on the computer when you're done.

## Flags

| Flag | Meaning |
| --- | --- |
| `--port <n>` | Port to listen on. Without this flag Qrier starts at `8765` and tries the next ports if it's busy; with it, Qrier uses exactly that port or stops with an error. |
| `--ip <address>` | The computer's IP address to put in the QR code, if Qrier picks the wrong one. |
| `--version` | Print the version and exit. |
| `--help` | Show help. |

## Where files are saved

- **Linux:** `~/Downloads/Qrier`, or `Qrier` inside your XDG download folder if you have one configured.
- **Windows:** `C:\Users\<you>\Downloads\Qrier`.

The folder is created if it doesn't exist.

## Troubleshooting

*To be completed.* Planned topics: same Wi-Fi network, Windows firewall, router "client isolation" and guest networks, VPNs, and choosing the right IP address with `--ip`.

## Known behaviour

*To be completed after testing on real devices.* Planned topics: keeping the screen on during uploads, and how iOS converts HEIC photos and compresses videos when you pick from the Photos library compared with the Files app.

## Build from source

You need [Go](https://go.dev/dl/) (latest stable) and `make`.

```sh
git clone https://github.com/tharindunishal/qrier.git
cd qrier
make build        # ./qrier for this machine
make build-all    # Linux and Windows binaries in dist/
make test         # run the tests
```

## Contributing

Issues and pull requests are welcome. Please open an issue to discuss new features before starting on them. Run `make test` and `gofmt` before sending a pull request. See [AGENTS.md](AGENTS.md) for the architecture and project rules.

## License

[MIT](LICENSE) © 2026 Tharindu Perera

## Credits

- [rsc.io/qr](https://github.com/rsc/qr) by Russ Cox (BSD 3-Clause license): QR code encoding.
- [NoSleep.js](https://github.com/richtr/NoSleep.js) by Rich Tibbett (MIT license): Qrier's keep-awake video (`web/static/keepawake.mp4`) is NoSleep.js's tiny silent video, and the technique follows its approach. The license is in [web/third_party/NoSleep.js-LICENSE](web/third_party/NoSleep.js-LICENSE).

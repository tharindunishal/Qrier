# Qrier

*Qrier — send files from your phone to your PC over Wi-Fi. Scan a QR code, pick your files, done. No app, no cable, no cloud.*

Qrier is a small, free program for Linux and Windows. Run it, and it shows a QR code. Scan the code with your phone's camera, and a page opens in the phone's browser. Pick photos, videos or any other files, tap **Send**, and they arrive in a folder on your computer. Everything stays on your own Wi-Fi network: nothing is uploaded to the internet.

<!-- Screenshot placeholder: add docs/screenshot.png (terminal with the QR code on the left, the phone's upload page on the right) and replace this comment with:
![Qrier: the terminal shows a QR code, the phone shows the upload page](docs/screenshot.png)
-->
*Screenshot coming soon.*

## Features

- **Nothing to install on the phone.** Works in Safari on iPhone and Chrome on Android.
- **One small program on the computer.** No installer, no account, no setup.
- **Any file, any size.** Multi-GB videos are streamed straight to disk.
- **Many files at once.** They're sent one after another, with progress, speed and a Retry button for any that fail.
- **Never overwrites.** If `IMG_1234.JPG` already exists, the new file is saved as `IMG_1234 (1).JPG`.
- **No half-finished files.** A file only appears in the folder once all of it has arrived.
- **Private.** Each run creates a new random link, and only someone who has the link can send files.
- **Keeps the phone's screen on** while it's sending.
- **Light and dark themes** on the phone, following the phone's setting or chosen by hand.

## Download and run

> **No ready-made downloads yet.** Until the first release with downloads is published, either [build Qrier from source](#build-from-source) or, if you have [Go](https://go.dev/dl/) installed, run:
>
> ```sh
> go install github.com/tharindunishal/qrier@latest
> ```
>
> Not a programmer? Contact the maintainer by [opening an issue](https://github.com/tharindunishal/Qrier/issues) and ask for a ready-to-run version for your computer.
>
> The steps below are for when downloads are available on the Releases page.

### Linux

1. Download `qrier-<version>-linux-amd64` from the Releases page (or `linux-arm64` for ARM computers such as a Raspberry Pi).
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

> Windows support is new and hasn't been tested on a real Windows PC yet. See [Testing status](#testing-status).

### macOS (planned)

There's no ready-made Mac download yet. The code compiles for Apple Silicon (M1 and later) and Intel Macs, but it hasn't been run on a real Mac.

- Until then, you can build it on your Mac yourself: see [Build from source](#build-from-source). A program you build on your own Mac doesn't trigger the "unidentified developer" warning.
- Sending from an Android phone or iPhone to a Mac works the same as to any other computer: the phone only needs its browser.

See [macOS notes](#macos-notes) for more.

## How to use

1. Connect your phone and your computer to the same Wi-Fi network.
2. Run Qrier on the computer. It shows a QR code and a link.
3. Point your phone's camera at the QR code and tap the link that appears.
4. Tap **Choose files** and pick your files. You can remove files or add more before sending.
5. Tap **Send**. Keep the phone's screen on and stay on the page until it says **All done**.
6. Find your files in the save folder (see below). Send more, or press **Ctrl+C** on the computer to stop Qrier.

The terminal shows each file as it arrives, and a summary after each batch.

## Flags

| Flag | Meaning |
| --- | --- |
| `--port <n>` | Port to listen on. Without this flag, Qrier starts at `8765` and tries the next ports if that one is busy. With it, Qrier uses exactly that port or stops with an error. |
| `--ip <address>` | The computer's IP address to put in the QR code, if Qrier picked the wrong one. |
| `--version` | Print the version and exit. |
| `--help` | Show help. |

## Where files are saved

- **Linux:** `~/Downloads/Qrier`. If your desktop uses a different or translated Downloads folder (set in `~/.config/user-dirs.dirs`), Qrier uses `Qrier` inside that folder.
- **Windows:** `C:\Users\<you>\Downloads\Qrier`.
- **macOS:** `~/Downloads/Qrier`.

Qrier creates the folder if it doesn't exist. File names are kept as they are, except for characters Windows doesn't allow in names, which are removed. Names in any language (Sinhala, Chinese and so on) are kept.

## Troubleshooting

**The phone can't open the page, or it loads forever**

- **Same network:** the phone and the computer must be on the same Wi-Fi network. If your router has a 2.4 GHz and a 5 GHz network, they're usually the same network, but a **guest network** isn't.
- **Client isolation:** some routers (often in offices, hotels and cafés) block devices on the Wi-Fi from talking to each other. This is called "client isolation" or "AP isolation". Turn it off in the router's settings, or use another network, such as your phone's hotspot with the computer connected to it.
- **VPN:** a VPN on the phone or the computer can send the traffic somewhere else. Turn the VPN off while using Qrier.
- **Firewall on Windows:** if you clicked "Cancel" when Windows asked about firewall access, Qrier is blocked. Open **Windows Security → Firewall & network protection → Allow an app through firewall**, find Qrier and tick **Private**. Also check that your Wi-Fi is set as a *Private* network, not *Public* (**Settings → Network & internet → Wi-Fi → your network**).
- **Firewall on Linux:** if `sudo ufw status` says `active`, allow the port: `sudo ufw allow 8765/tcp`.
- **Firewall on macOS:** if the macOS firewall is on, macOS asks whether `qrier` may accept incoming network connections: click **Allow**. If you clicked **Deny**, open **System Settings → Network → Firewall → Options** and set `qrier` to allow incoming connections.

**Qrier picked the wrong IP address**

If your computer has several network connections (Ethernet and Wi-Fi, virtual machines, Docker, a VPN), Qrier might put the wrong address in the QR code. It lists the other addresses it found. Run it again with the right one:

```sh
qrier --ip 192.168.1.20
```

To see your addresses, run `ip -4 addr` on Linux, `ipconfig` on Windows, or `ipconfig getifaddr en0` on macOS (`en0` is usually the Mac's Wi-Fi). Use the one on the same network as your phone, usually starting with `192.168.` or `10.`.

**The phone says the link is no longer valid, or shows "Forbidden"**

Each time Qrier starts, it creates a new link. Scan the QR code that's on the screen now.

**An upload failed**

Tap **Retry** on the file, or **Retry all failed**. The file starts again from the beginning. A file that didn't finish is never left behind on the computer.

## Known behaviour

- **Keep the screen open while sending.** Phones pause web pages that are in the background or behind a locked screen, which stops the upload. Qrier keeps the screen on while sending and shows a reminder. If you lock the phone or switch apps anyway, tap **Retry** when you come back.
- **Music may pause on iPhone.** Qrier keeps the screen on by playing a tiny silent video. On iPhone, this can pause music or podcasts that are playing.
- **Photos from the iPhone's photo library may be converted.** When you pick from **Photo Library**, iOS may convert HEIC photos to JPEG and compress videos before handing them to the browser. Picking the same files with **Choose File** (the Files app) usually sends the originals. *This is how iOS generally behaves; it hasn't been checked with Qrier yet.*
- **iPhone doesn't warn before leaving the page.** Other browsers warn you if you try to leave or reload the page while files are sending. Safari on iPhone doesn't, so the on-screen banner asks you to keep the page open.

## Testing status

Qrier 0.1.0 has been tested with:

- **iPhone (Safari) with Ubuntu:** scanning, single and multiple files, large videos, retry, keeping the screen awake, and themes.

Not yet tested on real devices:

- **Windows:** the program is built for Windows, and its Windows-specific parts (double-click behaviour, firewall message, console display) are written, but they haven't been run on a Windows PC yet.
- **macOS:** the code compiles for Macs and passes `go vet`, but there are no Mac release builds yet and it hasn't been run on a Mac. See [macOS notes](#macos-notes).
- **Android (Chrome).**
- **Photo conversion on iPhone** (see Known behaviour).

If you try Qrier on one of these, please open an issue and say how it went.

### macOS notes

- **Already Mac-friendly:** the save folder (`~/Downloads/Qrier`) and the terminal progress display already work the way they should on macOS.
- **Gatekeeper warning:** macOS blocks unsigned downloads the first time you open them. Open the file once, then go to **System Settings → Privacy & Security** and click **Open Anyway** next to the message about `qrier`. On recent macOS versions, right-click → **Open** no longer gets around this. Removing the warning needs code signing and notarization, which require a paid Apple Developer account.
- **Ways to avoid the warning:** files downloaded with `curl` aren't flagged, programs you build on your own Mac aren't either, and if you have Go installed you can run `go install github.com/tharindunishal/qrier@latest`.
- **Internet Sharing:** if Internet Sharing is on, macOS adds a `bridge100` network adapter with a private address, and Qrier might pick it by mistake. Check the address in the QR code, and use `--ip` if it's wrong (see [Troubleshooting](#troubleshooting)).

## Build from source

You need [Go](https://go.dev/dl/) (latest stable) and `make`. On Ubuntu, install `make` with `sudo apt install make`. On macOS, `make` comes with Apple's Command Line Tools: install them with `xcode-select --install`. There, `make build` builds `./qrier` for that Mac.

```sh
git clone https://github.com/tharindunishal/qrier.git
cd qrier
make run          # run from source; pass flags with: make run ARGS="--port 9000"
make build        # build ./qrier for this computer
make build-all    # Linux (amd64, arm64) and Windows (amd64) binaries in dist/
make test         # run the tests
```

`make build-all` works from Linux for all three platforms; no C compiler is needed. It also copies `LICENSE`, `THIRD_PARTY_NOTICES.md` and this README into `dist/`. Include them with any binaries you share.

The version comes from the latest git tag (for example `v0.1.0`). `qrier --version` prints it. This also works for programs installed with `go install`; only `go run` shows `dev`.

## Contributing

Issues and pull requests are welcome. Please open an issue to discuss a new feature before starting on it. Before sending a pull request, run `gofmt -l .` (it should print nothing), `go vet ./...` and `make test`. [AGENTS.md](AGENTS.md) describes the architecture and the project's rules.

## License

[MIT](LICENSE) © 2026 Tharindu Perera

## Credits

- [rsc.io/qr](https://github.com/rsc/qr) by Russ Cox (BSD 3-Clause license): QR code encoding.
- [NoSleep.js](https://github.com/richtr/NoSleep.js) by Rich Tibbett (MIT license): the keep-awake video (`web/static/keepawake.mp4`) is NoSleep.js's tiny silent video, and the technique follows its approach. Qrier's JavaScript is its own.

The full license texts, including the Go standard library's, are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

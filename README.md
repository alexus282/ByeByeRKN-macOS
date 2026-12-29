> [!WARNING]
> **0.8.1 · First test release**
> No Apple Developer ID signature or notarization. This build is signed locally (ad hoc). Only proceed if you trust the source and have verified the download.
>
> 1. Open the DMG, drag **ByeByeRKN** into **Applications**, eject the disk and launch the app from Applications.
> 2. If macOS cannot verify the developer, dismiss the alert. In **System Settings → Privacy & Security**, find ByeByeRKN, click **Open Anyway**, then **Open**. Stop if macOS reports damage or malware.
> 3. At first launch, **enter your Mac administrator password in the macOS prompt** to install the VPN helper. The app never receives the password. If prompted, allow background activity under **Login Items**.

<p align="center">
  <a href="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-app-not-opened-could-not-verify-free-from-malware.png"><img src="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-app-not-opened-could-not-verify-free-from-malware.png" width="19%" alt="Unverified app alert in macOS"></a>
  <a href="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-system-settings-privacy-and-security-open-app-anyway.png"><img src="https://cdsassets.apple.com/live/7WUAS350/images/macos/sequoia/macos-sequoia-system-settings-privacy-and-security-open-app-anyway.png" width="42%" alt="Open Anyway in macOS Privacy & Security"></a>
  <a href="docs/art/helper-en.png"><img src="docs/art/helper-en.png" width="25%" alt="ByeByeRKN app settings showing the installed system helper"></a>
  <br>
  <a href="https://support.apple.com/en-us/102445">Apple’s example alerts</a> · <a href="docs/art/helper-en.png">Helper settings</a>
</p>

<p align="center">
  <img src="docs/art/readme.webp" width="175" alt="ByeByeRKN">
</p>

<h1 align="center">ByeByeRKN for macOS</h1>

<p align="center">
  English · <a href="README.fa.md">فارسی</a> · <a href="README.ru.md">Русский</a>
</p>

<p align="center">
  <a href="https://github.com/alexus282/ByeByeRKN-macOS/releases/tag/v0.8.1"><img src="https://img.shields.io/github/v/release/alexus282/ByeByeRKN-macOS?include_prereleases&amp;color=blue" alt="0.8.1 · pre-release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-orange" alt="Apache 2.0"></a>
  <a href="https://github.com/alexus282/ByeByeRKN-macOS"><img src="https://img.shields.io/github/languages/code-size/alexus282/ByeByeRKN-macOS?color=blue" alt="Code size"></a>
</p>

ByeByeRKN is an open-source VPN client for Mac. Connect to Cloudflare WARP using AmneziaWG, or run Psiphon through WARP to choose an exit country. Control the connection from the macOS menu bar.

**macOS 13 Ventura or later** · Apple Silicon and Intel · [Android](https://github.com/alexus282/ByeByeRKN) · [Telegram](https://t.me/ByeByeRKN_android)

**[Download DMG · 0.8.1](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.dmg)** · [Get ZIP](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.zip) · [Release notes](https://github.com/alexus282/ByeByeRKN-macOS/releases/tag/v0.8.1)

<details>
<summary>Verify the download</summary>

Compare the result with the SHA-256 below before opening the DMG. For the ZIP, use the separate checksum on the release page.

```sh
cd ~/Downloads
shasum -a 256 ByeByeRKN-macOS-0.8.1-universal.dmg
```

```text
e68927409d606fdda3eac000b01f23a02f2d7d36eaf6d418c918394c46ffa2c7
```

[DMG SHA-256](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.dmg.sha256) · [ZIP SHA-256](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-universal.zip.sha256)

</details>

<p align="center">
  <a href="docs/art/psiphon-en.png"><img src="docs/art/psiphon-en.png" width="100%" alt="Psiphon through WARP with a route to Germany and overall latency"></a>
  <br>
  <a href="docs/art/warp-en.png"><img src="docs/art/warp-en.png" width="32.5%" alt="Cloudflare WARP with a single exit marker"></a>
  <a href="docs/art/details-en.png"><img src="docs/art/details-en.png" width="32.5%" alt="Connection details with WARP, Psiphon and overall latency"></a>
  <a href="docs/art/settings-en.png"><img src="docs/art/settings-en.png" width="32.5%" alt="AmneziaWG, DNS, auto-reconnect and reset server settings"></a>
</p>

_Screenshots of the 0.8.1 interface with sample data. IP addresses are hidden. The speeds and latency are illustrative._

## What you can do

- **Find a WARP server.** The app registers the device with Cloudflare and tests routes. Use **Reset server** in Settings to start a fresh search on the next connection.
- **Choose a Psiphon exit.** Pick one of 12 countries or use automatic selection, which compares latency and transfer speed. Germany is the initial selection.
- **See the route.** The globe shows the exit, WARP data center and live traffic. Click the data center for separate measurements. Overall ping in Psiphon mode measures time to the first response byte over an established HTTPS connection through both tunnels.
- **Use the menu bar.** Connect, disconnect and switch modes without reopening the main window. Enable connect on launch or show download speed next to the shield.
- **Configure WARP.** Choose DNS, change the AmneziaWG profile or opt into experimental Telegram MTProxy. Change the interface language in Settings without reconnecting.

## Frequently asked questions

### Can I choose the country in WARP mode?

Cloudflare selects the WARP exit. Use Psiphon over WARP for country selection. Both modes need a working WARP route.

### Will I need my password every time?

Once the system helper is installed and approved, it handles network changes on demand across launches. A new build may require a helper update. If you declined, go to Settings → App → System helper → Install.

### Does the VPN block traffic during reconnection?

There is no kill switch. Traffic may use your normal connection while the tunnel is down. Per-app split tunneling, MASQUE and WARP+ are not part of this test build.

### Which data leaves my Mac?

Cloudflare handles WARP registration, connection checks and optional IP geolocation. The app checks GitHub for a signed server catalog. Psiphon fetches its server list through WARP. Enabling Telegram proxy downloads a third-party MTProxy list. The WARP key and token are stored locally in settings.json outside Keychain. Never share that file.

[Detailed guide in Russian](GUIDE.ru.md) · [Report an issue](https://github.com/alexus282/ByeByeRKN-macOS/issues/new)

Include your macOS version, processor, mode and the step that failed. Remove public IPs, tokens, keys and usernames.

## Build and license

Build on a Mac with Go 1.26.3 or later, Python 3, Git and Xcode Command Line Tools. The build downloads the pinned Psiphon source and applies the patches in `tools/psiphonpatch`.

```sh
git clone https://github.com/alexus282/ByeByeRKN-macOS.git
cd ByeByeRKN-macOS
python3 build.py
python3 check_macos.py
```

ByeByeRKN is licensed under Apache 2.0. The bundled modified Psiphon Tunnel Core is a separate GPL-3.0-or-later program.

[Apache 2.0](LICENSE) · [Third-party notices](THIRD_PARTY_NOTICES.md) · [Application source](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/ByeByeRKN-macOS-0.8.1-source.zip) · [Modified Psiphon source](https://github.com/alexus282/ByeByeRKN-macOS/releases/download/v0.8.1/psiphon-tunnel-core-515c9365b86d-ByeByeRKN-0.8.1.zip)

Independent project. No affiliation with Cloudflare, Amnezia, Psiphon or Telegram.

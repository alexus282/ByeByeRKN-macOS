# ByeByeRKN for macOS

This experimental macOS port reuses code and artwork from [ByeByeRKN](https://github.com/alexus282/ByeByeRKN) and the author's local Windows port and Android 0.3.0 branch. It includes a modified Go port of the WARP registration, catalog, probes, settings, AmneziaWG configuration, and local CONNECT handler from `masque/usque/androidcore/connect.go`. The app license is in LICENSE.

The optional Telegram integration in `engine/mtproxy` is adapted from the author's local Android `masque/usque/androidcore/mtproxy` package and `TelegramProxies.kt`. The macOS version uses sockets scoped to the WARP interface. The opt-in [public MTProxy list](https://github.com/SoliSpirit/mtproto) is fetched at runtime and is not included in this distribution.

The original Android Psiphon bootstrap URL and **public** verification key come from [Aether](https://github.com/CluvexStudio/Aether/blob/main/aether/src/psiphon.rs) via PsiphonSession.kt. Provider icons are adapted from the local ConnectionIcons.kt.

The offline globe is made with [Natural Earth](https://www.naturalearthdata.com/about/terms-of-use/) public domain map data. The script `tools/earth_data.py` reduces [1:50m country polygons and label positions](https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_50m_admin_0_countries.geojson) and [1:10m populated places](https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_10m_populated_places_simple.geojson) for the built-in atlas. The glow around populated places is illustrative.

The bundled `psiphon` program is a locally modified build of the [Psiphon Tunnel Core ConsoleClient](https://github.com/Psiphon-Labs/psiphon-tunnel-core/tree/515c9365b86dda204e0759e870f2ba6690e043f4), a separate process distributed under GPL-3.0-or-later. ByeByeRKN adds local SSH round-trip reporting and compares connected candidates by latency and sample transfer time in automatic mode. The patch is applied at build time from `tools/psiphonpatch` and `build.py`. See Psiphon-LICENSE, the source archive alongside the application ZIP (which includes vendored dependencies and their notices), and build.py for the exact build commands. Keep the corresponding source available alongside any redistributed binary.

The app uses amneziawg-go/v3 (including WireGuard code), gVisor, purego, google/btree, Go and golang.org/x packages. Dependency versions are recorded in go.mod and go.sum, and license texts are included in Contents/Resources/Licenses. No Android AAR, Wintun DLL or Windows installer is included.

Cloudflare, WARP, WireGuard, Amnezia, Telegram and Psiphon are the marks of their respective owners. This independent project is unaffiliated with them.

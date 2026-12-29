"""Check a built archive on macOS, without an administrator prompt or VPN changes."""
import os
import filecmp
from pathlib import Path
import platform
import plistlib
import shutil
import subprocess as sp
import sys
import tempfile

root = Path(__file__).resolve().parent
if sys.platform != "darwin":
    raise SystemExit("Run this check on macOS.")
archive = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else max((root / "dist").glob("ByeByeRKN-macOS-*-universal.zip"),key=lambda path:path.stat().st_mtime)

def check_image(image, folder, app):
    mount = folder / "volume"
    mount.mkdir()
    sp.run(["/usr/bin/hdiutil", "verify", image], check=True)
    sp.run(["/usr/bin/hdiutil", "attach", "-readonly", "-nobrowse", "-noautoopen",
            "-mountpoint", mount, image], check=True)
    try:
        if os.readlink(mount / "Applications") != "/Applications":
            raise RuntimeError("Unexpected Applications link")
        if any(f.name.startswith(".background") for f in mount.iterdir()):
            raise RuntimeError("Installer unexpectedly includes background artwork")
        src = mount / "ByeByeRKN.app"
        sp.run(["/usr/bin/codesign", "--verify", "--deep", "--strict", src], check=True)
        for name in ("ByeByeRKN", "byebyerkn-net", "byebyerkn-core", "psiphon"):
            rel = Path("Contents/MacOS") / name
            if not (src / rel).stat().st_mode & 0o111:
                raise RuntimeError("Missing executable bit for " + name)
            if app.exists() and not filecmp.cmp(src / rel, app / rel, shallow=False):
                raise RuntimeError("ZIP/DMG mismatch for " + name)
        if not app.exists():
            sp.run(["/usr/bin/ditto", src, app], check=True)
    finally:
        sp.run(["/usr/bin/hdiutil", "detach", mount], check=True)


with tempfile.TemporaryDirectory() as temp:
    app = Path(temp) / "ByeByeRKN.app"
    if archive.suffix == ".dmg":
        check_image(archive, Path(temp), app)
    else:
        sp.run(["/usr/bin/ditto", "-x", "-k", archive, temp], check=True)
        if archive.with_suffix(".dmg").is_file():
            check_image(archive.with_suffix(".dmg"), Path(temp), app)
    binary = app / "Contents" / "MacOS"
    sp.run(["/usr/bin/plutil", "-lint", app / "Contents" / "Info.plist"], check=True)
    info = plistlib.loads((app / "Contents" / "Info.plist").read_bytes())
    if not {"ru", "fa", "en"}.issubset(info.get("CFBundleLocalizations", [])):
        raise RuntimeError("Missing supported app languages")
    if (app / "Contents/_CodeSignature/CodeResources").is_file():
        sp.run(["/usr/bin/codesign", "--verify", "--deep", "--strict", "--verbose=2", app], check=True)
    if sp.run(["/usr/bin/xcode-select", "-p"], capture_output=True).returncode == 0:
        for path in binary.iterdir():
            sp.run(["lipo", path, "-verify_arch", "arm64", "x86_64"], check=True)
    sp.run([binary / "byebyerkn-core", "--check"], timeout=15, check=True)
    sp.run([binary / "ByeByeRKN", "--check-ui"], timeout=30, check=True)
    if shutil.which("go") and (root / "go.mod").is_file():
        sp.run(["go", "test", "-count=1", "-timeout=60s", "./..."], cwd=root,
               env=dict(os.environ, PSIPHON_TEST_CLIENT=str(binary / "psiphon")), check=True)
    print("Startup checks passed on", platform.machine())

"""Build and sign a Universal 2 .app and preserve executable bits in ZIP and DMG."""
from hashlib import sha256
from pathlib import Path
import os
import json
import plistlib
import shutil
import stat
import struct
import subprocess as sp
import sys
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent
WORK = ROOT / ".build"
OUT = ROOT / "dist"
PSI = WORK / "psiphon"
REV = (ROOT / "assets/psiphon.version").read_text().strip()
REPO = "https://github.com/Psiphon-Labs/psiphon-tunnel-core.git"
VERSION = "0.8.1"
ARCHES = ("amd64", "arm64")
TARGETS = {"ByeByeRKN": "app", "byebyerkn-net": "nethelper", "byebyerkn-core": "core", "psiphon": None}
GO = shutil.which("go") or r"C:\android\go\bin\go.exe"
ENV = dict(os.environ, GOTOOLCHAIN="local", CGO_ENABLED="0", GOOS="darwin", GOWORK="off", GOCACHE=str(WORK / "gocache"))


def git(*args):
    return sp.check_output(["git", "-c", "safe.directory=" + PSI.as_posix(), "-C", str(PSI), *args],
                           encoding="utf-8").strip()


def psiphon_source():
    if not PSI.exists():
        PSI.mkdir()
        git("init", "--quiet")
        git("fetch", "--depth=1", REPO, REV)
        git("checkout", "--detach", "FETCH_HEAD")
    if git("rev-parse", "HEAD") != REV or git("status", "--porcelain"):
        raise SystemExit("Expected a clean checkout of psiphon-tunnel-core at " + REV)
    if (PSI / "LICENSE").read_text() != (ROOT / "assets/Psiphon-LICENSE").read_text():
        raise SystemExit("The Psiphon license does not match the pinned source")


def psiphon_overlay():
    # Keep the upstream checkout pristine. The same source bytes go into the
    # Go build overlay and the corresponding source archive.
    src = PSI / "psiphon"
    extra = ROOT / "tools/psiphonpatch"
    code = (src / "controller.go").read_text(encoding="utf-8")
    edits = [
        ("candidateServerEntryCount := 0", "candidateServerEntryCount := 0\n"
         "\t\tnextCandidate := regionalCandidates(iterator, controller.config.EgressRegion == \"\")"),
        ("serverEntry, isDeferred, err := iterator.Next(controller.establishCtx)",
         "serverEntry, isDeferred, err := nextCandidate(controller.establishCtx)"),
        ("case connectedTunnel := <-controller.connectedTunnels:",
         "case connectedTunnel := <-controller.connectedTunnels:\n\t\t\tvar relayRTT time.Duration"),
        ("if isLastTunnel {\n\t\t\t\t\tcontroller.stopEstablishing()",
         """if isLastTunnel {
					// ByeByeRKN: compare a bounded set of already connected
					// tunnels before choosing one for activation.
					if isFirstTunnel && controller.config.EgressRegion == "" {
						connectedTunnel, relayRTT = chooseRelay(controller.runCtx,
							connectedTunnel, controller.connectedTunnels, probeRelay,
							controller.discardTunnel, 1200*time.Millisecond)
					}
					controller.stopEstablishing()"""),
        ("NoticeConnectedServerRegion(connectedTunnel.dialParams.ServerEntry.Region)",
         "NoticeConnectedServerRegion(connectedTunnel.dialParams.ServerEntry.Region)\n"
         "\t\t\tgo reportRelayRTT(connectedTunnel, relayRTT)"),
    ]
    for before, after in edits:
        if code.count(before) != 1:
            raise RuntimeError("Psiphon revision changed, review the RTT integration")
        code = code.replace(before, after)
    patched = WORK / "controller.go"
    patched.write_bytes(code.encode())
    files = {"controller.go": patched, "byebyerkn_selection.go": extra / "selection.go",
             "byebyerkn_monitor.go": extra / "monitor.go.in"}
    overlay = {"Replace": {str(src / name): str(path) for name, path in files.items()}}
    (WORK / "psiphon-overlay.json").write_text(json.dumps(overlay), encoding="utf-8")
    return files


def psiphon_archive(files):
    base = WORK / "psiphon-upstream.zip"
    prefix = "psiphon-tunnel-core/"
    git("archive", "--format=zip", "--prefix=" + prefix, "--output=" + str(base), REV)
    output = OUT / f"psiphon-tunnel-core-{REV[:12]}-ByeByeRKN-{VERSION}.zip"
    changes = {prefix + "psiphon/" + name: path for name, path in files.items()}
    with zipfile.ZipFile(base) as original, zipfile.ZipFile(output, "w", zipfile.ZIP_DEFLATED) as z:
        for info in original.infolist():
            if info.filename not in changes:
                z.writestr(info, original.read(info))
        for name, src in changes.items():
            z.write(src, name)
        z.writestr(prefix + "BYEBYERKN.txt", f"ByeByeRKN {VERSION} applies local RTT reporting and "
                   f"automatic relay selection to {REV}. See psiphon/controller.go and "
                   "psiphon/byebyerkn_*.go. Build ConsoleClient with -mod=vendor and CGO_ENABLED=0.")
    with zipfile.ZipFile(output) as z:
        if z.testzip() is not None or any(z.read(name) != src.read_bytes() for name, src in changes.items()):
            raise RuntimeError("Psiphon source archive verification failed")


def build(name, package, arch, flags=""):
    linker = "-s -w" + (" " + flags if flags else "")
    dest = WORK / (name + "-" + arch)
    overlay = [] if package else ["-overlay", str(WORK / "psiphon-overlay.json")]
    sp.run([GO, "build", *overlay, "-mod=readonly" if package else "-mod=vendor", "-trimpath",
            "-buildvcs=false", "-ldflags", linker, "-o", str(dest),
            "./cmd/" + package if package else "./ConsoleClient"],
           cwd=ROOT if package else PSI, env=dict(ENV, GOARCH=arch), check=True)
    return dest.read_bytes()


def universal(path, parts):
    # FAT_MAGIC, followed by two fat_arch entries. Each slice keeps its
    # Mach-O header and linker-generated signature intact.
    alignment = 14
    offset = 1 << alignment
    headers = []
    with path.open("wb") as out:
        for index, blob in enumerate(parts):
            magic, cpu, subtype, kind = struct.unpack_from("<4I", blob)
            if (magic, cpu, kind) != (0xfeedfacf, (0x1000007, 0x100000c)[index], 2):
                raise ValueError(f"Unexpected Mach-O slice for {path.name}")
            headers.append(struct.pack(">5I", cpu, subtype, offset, len(blob), alignment))
            out.seek(offset)
            out.write(blob)
            offset = ((out.tell() + (1 << alignment) - 1) >> alignment) << alignment
        out.seek(0)
        out.write(struct.pack(">2I", 0xcafebabe, len(parts)) + b"".join(headers))
    path.chmod(0o755)


def licenses(dest):
    dest.mkdir()
    for src in ("LICENSE", "assets/Psiphon-LICENSE", "assets/usque-LICENSE", "THIRD_PARTY_NOTICES.md"):
        shutil.copyfile(ROOT / src, dest / Path(src).name)
    goroot = sp.check_output([GO, "env", "GOROOT"], env=ENV, encoding="utf-8").strip()
    shutil.copyfile(Path(goroot) / "LICENSE", dest / "Go-LICENSE")
    lines = sp.check_output([GO, "list", "-mod=readonly", "-deps", "-f",
                             "{{with .Module}}{{.Path}}|{{.Dir}}{{end}}", "./cmd/..."],
                            env=dict(ENV, GOARCH="arm64"), cwd=ROOT, encoding="utf-8").splitlines()
    for line in sorted(set(filter(None, lines))):
        module, folder = line.split("|")
        if Path(folder).resolve() == ROOT:
            continue
        shutil.copyfile(Path(folder) / "LICENSE", dest / (module.replace("/", "_") + "-LICENSE"))


def bundle(folder):
    app = folder / "ByeByeRKN.app"
    contents = app / "Contents"
    binaries = contents / "MacOS"
    resources = contents / "Resources"
    binaries.mkdir(parents=True)
    resources.mkdir()
    plist = dict(CFBundleExecutable="ByeByeRKN", CFBundleName="ByeByeRKN",
                 CFBundleIdentifier="com.dostup.byebyerkn.macos", CFBundleVersion="10",
                 CFBundleShortVersionString=VERSION, CFBundleInfoDictionaryVersion="6.0",
                 CFBundlePackageType="APPL", CFBundleIconFile="AppIcon.icns",
                 CFBundleDevelopmentRegion="ru", CFBundleLocalizations=["ru","fa","en"], NSHighResolutionCapable=True,
                 LSMinimumSystemVersion="13.0", NSPrincipalClass="NSApplication")
    (contents / "Info.plist").write_bytes(plistlib.dumps(plist))
    shutil.copyfile(ROOT / "assets/AppIcon.icns", resources / "AppIcon.icns")
    identity = os.environ.get("BYEBYERKN_DEVELOPER_ID")
    profile = os.environ.get("BYEBYERKN_NOTARY_PROFILE")
    if (profile or identity) and (sys.platform != "darwin" or not identity):
        raise SystemExit("Developer ID signing requires a Mac with a signing identity.")
    signer = os.environ.get("RCODESIGN") or shutil.which("rcodesign")
    config = folder / "local.toml"
    config.write_text("", encoding="ascii")
    args = ["codesign", "--force", "--sign", identity or "-"]
    if identity:
        args += ["--options", "runtime", "--timestamp"]
        label = "com.dostup.byebyerkn.macos.network"
        jobs = contents / "Library/LaunchDaemons"
        jobs.mkdir(parents=True)
        job = dict(Label=label, BundleProgram="Contents/MacOS/byebyerkn-net",
                   ProgramArguments=["byebyerkn-net", "--service", "0"],
                   Sockets={"Control": dict(SockPathName="/var/run/"+label+".sock",
                                             SockPathMode=0o666, SockType="stream")})
        (jobs / (label + ".plist")).write_bytes(plistlib.dumps(job))
    core = binaries / "byebyerkn-core"
    if sys.platform != "darwin" and not signer:
        raise SystemExit("Set RCODESIGN to the rcodesign executable to seal the core and app.")
    pins = None
    for name in ["ByeByeRKN", "byebyerkn-core", "byebyerkn-net", "psiphon"]:
        print(f"Building {name} for Apple Silicon and Intel", flush=True)
        flags = ("-X main.coreHashes=" + pins) if name == "byebyerkn-net" else ""
        universal(binaries / name, [build(name, TARGETS[name], arch, flags) for arch in ARCHES])
        if sys.platform == "darwin" and name != "ByeByeRKN":
            sp.run(args + [str(binaries / name)], check=True)
        if name == "byebyerkn-core":
            if sys.platform != "darwin":
                # Sign in bundle context so the nested code identifier matches
                # the final pass, before pinning the helper to the core.
                sp.run([signer, "sign", "--config-file", config, app], check=True)
            pins = cdhashes(core)
    licenses(resources / "Licenses")
    if sys.platform == "darwin":
        sp.run(args + [str(app)], check=True)
        sp.run(["codesign", "--verify", "--deep", "--strict", str(app)], check=True)
        sp.run([str(core), "--check"], check=True)
        if profile:
            upload = folder / "to-notarize.zip"
            sp.run(["ditto", "-c", "-k", "--keepParent", app, upload], check=True)
            sp.run(["xcrun", "notarytool", "submit", upload, "--keychain-profile", profile, "--wait"], check=True)
            sp.run(["xcrun", "stapler", "staple", app], check=True)
            sp.run(["xcrun", "stapler", "validate", app], check=True)
            sp.run(["spctl", "--assess", "--type", "execute", app], check=True)
    else:
        sp.run([signer, "sign", "--config-file", config, app], check=True)
        for name in TARGETS:
            check_adhoc(binaries / name, contents if name == "ByeByeRKN" else None)
    if cdhashes(core) != pins:
        raise RuntimeError("Core signature changed during packaging")
    return app


def cdhashes(core):
    # The helper only accepts these two exact signed Mach-O executables.
    data = core.read_bytes()
    hashes = []
    for i in range(2):
        off, size = struct.unpack_from(">II", data, 16 + i * 20)
        blob = memoryview(data)[off:off+size]
        pos = 32
        for _ in range(struct.unpack_from("<I", blob, 16)[0]):
            cmd, step = struct.unpack_from("<II", blob, pos)
            if cmd == 0x1d:
                break
            pos += step
        else:
            raise ValueError("No signed core")
        start = struct.unpack_from("<I", blob, pos + 8)[0]
        slot, offset = struct.unpack_from(">II", blob, start + 12)
        cd = blob[start+offset:]
        magic, length = struct.unpack_from(">II", cd)
        if slot != 0 or magic != 0xfade0c02 or cd[37] != 2:
            raise ValueError("Expected SHA256 CodeDirectory")
        hashes.append(sha256(cd[:length]).hexdigest()[:40])
    return ",".join(hashes)


def check_adhoc(binary, bundle=None):
    data = binary.read_bytes()
    for i in range(2):
        off, size = struct.unpack_from(">II", data, 16 + i * 20)
        blob = memoryview(data)[off:off + size]
        pos = 32
        for _ in range(struct.unpack_from("<I", blob, 16)[0]):
            cmd, step = struct.unpack_from("<II", blob, pos)
            if cmd == 0x1d:  # LC_CODE_SIGNATURE
                break
            pos += step
        else:
            raise ValueError("No code signature: " + binary.name)
        start, length = struct.unpack_from("<II", blob, pos + 8)
        signature = blob[start:start + length]
        if struct.unpack_from(">I", signature)[0] != 0xfade0cc0:
            raise ValueError("Invalid signature container")
        slot, offset = struct.unpack_from(">II", signature, 12)
        cd = signature[offset:]
        magic, _, _, flags, base, _, specials, pages, limit = struct.unpack_from(">9I", cd)
        width, kind, _, exponent = struct.unpack_from("4B", cd, 36)
        page = 1 << exponent
        if (slot, magic, width, kind) != (0, 0xfade0c02, 32, 2) or not flags & 2:
            raise ValueError("Expected ad-hoc SHA-256 code directory")
        if limit != start or pages != (limit + page - 1) // page:
            raise ValueError("Incomplete code directory")
        for n in range(pages):
            digest = sha256(blob[n * page:min((n + 1) * page, limit)]).digest()
            if digest != cd[base + width*n:base + width*(n+1)]:
                raise ValueError("Code page checksum mismatch")
        if bundle:
            for n, name in ((1, "Info.plist"), (3, "_CodeSignature/CodeResources")):
                digest = sha256((bundle / name).read_bytes()).digest()
                if specials < n or digest != cd[base - width*n:base - width*(n-1)]:
                    raise ValueError("Missing or invalid seal for " + name)


def package(app):
    archive = OUT / f"ByeByeRKN-macOS-{VERSION}-universal.zip"
    with zipfile.ZipFile(archive, "w", compression=zipfile.ZIP_DEFLATED) as z:
        for src in sorted(app.rglob("*")):
            if not src.is_file():
                continue
            entry = zipfile.ZipInfo(src.relative_to(app.parent).as_posix())
            entry.create_system = 3
            mode = 0o755 if src.parent.name == "MacOS" else 0o644
            entry.external_attr = (stat.S_IFREG | mode) << 16
            z.writestr(entry, src.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
    with zipfile.ZipFile(archive) as z:
        if z.testzip() is not None:
            raise RuntimeError("Bad archive checksum")
        for name in TARGETS:
            entry = z.getinfo("ByeByeRKN.app/Contents/MacOS/" + name)
            if not (entry.external_attr >> 16) & 0o111:
                raise RuntimeError("Missing executable bits")
            blob = z.read(entry)
            if blob[:8] != bytes.fromhex("cafebabe00000002"):
                raise RuntimeError("Bad Universal 2 header")
            for n, cpu in enumerate((0x1000007, 0x100000c)):
                c, _, pos, size, power = struct.unpack_from(">5I", blob, 8 + 20*n)
                if c != cpu or pos % (1 << power) or pos+size > len(blob):
                    raise RuntimeError("Bad Mach-O layout")
                if struct.unpack_from("<I", blob, pos+4)[0] != cpu:
                    raise RuntimeError("Wrong architecture")
    digest = sha256(archive.read_bytes()).hexdigest()
    archive.with_suffix(".zip.sha256").write_text(digest + "  " + archive.name + "\n", encoding="ascii")
    print(archive, digest)
    image = archive.with_suffix(".dmg")
    env = dict(ENV)
    env.pop("GOOS", None)
    env.pop("GOARCH", None)
    sp.run([GO, "run", "-mod=readonly", ".", archive, image],
           cwd=ROOT / "tools/dmg", env=env, check=True)
    identity = os.environ.get("BYEBYERKN_DEVELOPER_ID")
    profile = os.environ.get("BYEBYERKN_NOTARY_PROFILE")
    if identity:
        sp.run(["codesign", "--sign", identity, "--timestamp", image], check=True)
        if profile:
            sp.run(["xcrun", "notarytool", "submit", image, "--keychain-profile", profile, "--wait"], check=True)
            sp.run(["xcrun", "stapler", "staple", image], check=True)
            sp.run(["xcrun", "stapler", "validate", image], check=True)
    if sys.platform == "darwin":
        sp.run(["hdiutil", "verify", image], check=True)
    digest = sha256(image.read_bytes()).hexdigest()
    image.with_suffix(".dmg.sha256").write_text(digest+"  "+image.name+"\n", encoding="ascii")
    print(image, digest)


if __name__ == "__main__":
    WORK.mkdir(exist_ok=True)
    OUT.mkdir(exist_ok=True)
    psiphon_source()
    changes = psiphon_overlay()
    with tempfile.TemporaryDirectory(dir=WORK) as tmp:
        package(bundle(Path(tmp)))
    psiphon_archive(changes)

#!/usr/bin/env python3
"""Build and locally serve the CompoCD Unraid plugin.

  build   Package a precompiled linux/amd64 binary as .txz plus compocd.plg.
  serve   Same, with URLs pointing here, served over HTTP for a LAN Unraid server.

Standard library only; this script does not compile anything.
"""

from __future__ import annotations

import argparse
import hashlib
import http.server
import ipaddress
import os
import re
import shutil
import subprocess
import sys
import tarfile
import time
import xml.etree.ElementTree as ET
from dataclasses import dataclass
from functools import partial
from pathlib import Path

try:
    import lzma  #required by tarfile's "w:xz" mode)
except ImportError:  # pragma: no cover - depends on how Python was built
    lzma = None

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent.parent
TEMPLATE = SCRIPT_DIR / "compocd.plg.in"
REPO_URL = "https://github.com/EErikas/CompoCD"
DEFAULT_PLUGIN_URL = f"{REPO_URL}/releases/latest/download/compocd.plg"

# Package layout. Each source folder here is named after the folder its files
# end up in on Unraid, and is copied to that full path in the package.
DIRS = {
    "rc.d": "etc/rc.d",
    "logrotate.d": "etc/logrotate.d",
    "install": "install",
    "compocd": "usr/local/emhttp/plugins/compocd",
}
BINARY_PATH = "usr/local/bin/compocd"
# Files that must be executable (paths in the package). Everything else is 0644.
EXECUTABLES = {
    "etc/rc.d/rc.compocd",
    "usr/local/emhttp/plugins/compocd/event/docker_started",
    "usr/local/emhttp/plugins/compocd/event/stopping_docker",
    BINARY_PATH,
}
# Editor and OS clutter that must never end up in the package.
IGNORED_NAMES = re.compile(r"^(\.DS_Store|\._.*|.*~|.*\.swp|Thumbs\.db|__pycache__)$")

# Interfaces an Unraid server on the LAN cannot reach: loopback, VPN tunnels,
# Docker/VM/container bridges.
SKIPPED_INTERFACES = re.compile(
    r"^(lo|utun|tun|tap|wg|tailscale|zt|ppp|ipsec|gif|stf|awdl|llw|anpi|ap|bridge|"
    r"vmnet|vnic|docker|br-|veth|virbr|cni|flannel|cali|kube|podman|lxc|lxd)"
)
LAN_NETWORKS = [ipaddress.ip_network(n) for n in ("10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16")]

VERSION_RE = re.compile(r"^[0-9A-Za-z][0-9A-Za-z.+_-]*$")


class BuildError(Exception):
    """Bad input or sources; reported without a traceback."""


@dataclass
class BuildResult:
    package: Path
    plg: Path
    sha256: str
    plugin_version: str


# --------------------------------------------------------------------------- build


def check_binary(path: Path) -> None:
    """Refuse anything but an x86-64 Linux binary, the only kind Unraid runs."""
    with path.open("rb") as fh:
        header = fh.read(20)
    if header[:4] != b"\x7fELF":
        raise BuildError(f"{path} is not a Linux (ELF) binary; build it with GOOS=linux GOARCH=amd64")
    is_64bit = header[4] == 2
    byteorder = "little" if header[5] == 1 else "big"
    machine = int.from_bytes(header[18:20], byteorder)
    if not is_64bit or machine != 0x3E:  # EM_X86_64
        raise BuildError(f"{path} is not an x86-64 binary; build it with GOOS=linux GOARCH=amd64")


def package_entries(binary: Path) -> dict[str, Path]:
    """Map every file path in the package to its source file."""
    entries: dict[str, Path] = {}
    for src_dir, dest_dir in DIRS.items():
        root = SCRIPT_DIR / src_dir
        if not root.is_dir():
            raise BuildError(f"missing package folder: {root}")
        for path in sorted(root.rglob("*")):
            if any(IGNORED_NAMES.match(part) for part in path.relative_to(root).parts):
                continue
            if path.is_file():
                entries[f"{dest_dir}/{path.relative_to(root).as_posix()}"] = path
    entries[BINARY_PATH] = binary

    missing = sorted(EXECUTABLES - entries.keys())
    if missing:
        raise BuildError("expected executables are missing from the package: " + ", ".join(missing))
    return entries


def source_date_epoch(sources: list[Path]) -> int:
    """Fixed entry timestamp for reproducible builds: SOURCE_DATE_EPOCH or newest source mtime."""
    env = os.environ.get("SOURCE_DATE_EPOCH")
    if env:
        try:
            return int(env)
        except ValueError:
            raise BuildError(f"SOURCE_DATE_EPOCH is not an integer: {env!r}") from None
    return max(int(p.stat().st_mtime) for p in sources)


def _tar_info(name: str, mtime: int, *, size: int = 0, directory: bool = False) -> tarfile.TarInfo:
    info = tarfile.TarInfo(name)
    info.type = tarfile.DIRTYPE if directory else tarfile.REGTYPE
    info.size = size
    info.mtime = mtime
    info.uid = info.gid = 0
    info.uname = info.gname = "root"
    if directory:
        info.mode = 0o755
    else:
        info.mode = 0o755 if name.removeprefix("./") in EXECUTABLES else 0o644
    return info


def write_package(entries: dict[str, Path], target: Path, mtime: int) -> None:
    """Write a Slackware package: an xz tarball rooted at ./ with root ownership."""
    if lzma is None:
        raise BuildError("this Python was built without the lzma module, which is needed for .txz packages")

    directories = {"."}
    for name in entries:
        parent = Path(name).parent
        while str(parent) != ".":
            directories.add(parent.as_posix())
            parent = parent.parent

    with tarfile.open(target, "w:xz", format=tarfile.GNU_FORMAT, preset=9) as tar:
        for directory in sorted(directories):
            name = "./" if directory == "." else f"./{directory}/"
            tar.addfile(_tar_info(name, mtime, directory=True))
        for name in sorted(entries):
            source = entries[name]
            info = _tar_info(f"./{name}", mtime, size=source.stat().st_size)
            with source.open("rb") as fh:
                tar.addfile(info, fh)


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            digest.update(chunk)
    return digest.hexdigest()


def xml_entity_value(value: str) -> str:
    """Escape a value for a quoted <!ENTITY> declaration."""
    return (
        value.replace("&", "&amp;")
        .replace("%", "&#37;")
        .replace("<", "&lt;")
        .replace(">", "&gt;")
        .replace('"', "&quot;")
    )


def render_plg(values: dict[str, str]) -> str:
    text = TEMPLATE.read_text(encoding="utf-8")
    for key, value in values.items():
        placeholder = f"@{key}@"
        if placeholder not in text:
            raise BuildError(f"placeholder {placeholder} not found in {TEMPLATE.name}")
        text = text.replace(placeholder, xml_entity_value(value))
    leftover = re.findall(r"@[A-Z_]+@", text)
    if leftover:
        raise BuildError(f"unfilled placeholders in {TEMPLATE.name}: {', '.join(sorted(set(leftover)))}")
    return text


def check_plg(text: str, *, version: str, plugin_url: str, package_url: str, sha256: str) -> None:
    """Check that Unraid will read the intended values from the manifest."""
    try:
        root = ET.fromstring(text.encode("utf-8"))
    except ET.ParseError as err:
        raise BuildError(f"rendered compocd.plg is not valid XML: {err}") from None
    package = next((f for f in root.iter("FILE") if f.find("URL") is not None), None)
    actual = {
        "version": root.get("version"),
        "pluginURL": root.get("pluginURL"),
        "package URL": package.findtext("URL") if package is not None else None,
        "SHA256": package.findtext("SHA256") if package is not None else None,
    }
    expected = {"version": version, "pluginURL": plugin_url, "package URL": package_url, "SHA256": sha256}
    wrong = [f"{k}: expected {expected[k]!r}, got {actual[k]!r}" for k in expected if actual[k] != expected[k]]
    if wrong:
        raise BuildError("rendered compocd.plg has unexpected values: " + "; ".join(wrong))


def build(
    *,
    version: str,
    binary: Path,
    out: Path,
    plugin_version: str | None = None,
    base_url: str | None = None,
    plugin_url: str = DEFAULT_PLUGIN_URL,
) -> BuildResult:
    version = version.removeprefix("v")
    if not VERSION_RE.match(version):
        raise BuildError(f"invalid version {version!r}: use letters, digits and . + _ -")
    if not binary.is_file():
        raise BuildError(f"binary not found: {binary}")
    check_binary(binary)

    # Slackware package names use "-" as a field separator.
    package_version = version.replace("-", "_")
    # Unraid compares plugin versions with strcmp, so use a sortable UTC timestamp.
    plugin_version = plugin_version or time.strftime("%Y.%m.%d.%H%M", time.gmtime())
    base_url = (base_url or f"{REPO_URL}/releases/download/v{version}").rstrip("/")
    package_name = f"compocd-{package_version}-x86_64-1.txz"
    package_url = f"{base_url}/{package_name}"

    entries = package_entries(binary)
    out.mkdir(parents=True, exist_ok=True)
    for old in out.glob("compocd-*.txz"):
        old.unlink()

    package = out / package_name
    write_package(entries, package, source_date_epoch(list(entries.values())))
    sha256 = sha256_file(package)

    plg_text = render_plg(
        {
            "PLUGIN_VERSION": plugin_version,
            "APP_VERSION": version,
            "PLUGIN_URL": plugin_url,
            "PACKAGE_FILE": package_name,
            "PACKAGE_URL": package_url,
            "PACKAGE_SHA256": sha256,
        }
    )
    check_plg(plg_text, version=plugin_version, plugin_url=plugin_url, package_url=package_url, sha256=sha256)
    plg = out / "compocd.plg"
    plg.write_text(plg_text, encoding="utf-8")
    return BuildResult(package=package, plg=plg, sha256=sha256, plugin_version=plugin_version)


# --------------------------------------------------------------------------- serve


def _run(cmd: list[str]) -> str:
    try:
        return subprocess.run(cmd, capture_output=True, text=True, check=False).stdout
    except OSError:
        return ""


def interface_addresses() -> list[tuple[str, str]]:
    """(interface, IPv4 address) pairs, from `ip` on Linux or `ifconfig` elsewhere."""
    pairs: list[tuple[str, str]] = []
    output = _run(["ip", "-4", "-o", "addr", "show", "scope", "global"])
    if output:
        for line in output.splitlines():
            fields = line.split()
            if len(fields) >= 4 and fields[2] == "inet":
                pairs.append((fields[1], fields[3].split("/")[0]))
        return pairs

    interface = None
    for line in _run(["ifconfig"]).splitlines():
        match = re.match(r"^([A-Za-z0-9_.-]+):", line)
        if match:
            interface = match.group(1)
            continue
        fields = line.split()
        if interface and len(fields) >= 2 and fields[0] == "inet":
            pairs.append((interface, fields[1].removeprefix("addr:")))
    return pairs


def lan_candidates(pairs: list[tuple[str, str]]) -> list[tuple[str, str]]:
    """Private IPv4s on LAN interfaces (not the default route, which may be a VPN)."""
    candidates = []
    for interface, address in pairs:
        if SKIPPED_INTERFACES.match(interface):
            continue
        try:
            ip = ipaddress.ip_address(address)
        except ValueError:
            continue
        if any(ip in network for network in LAN_NETWORKS):
            candidates.append((interface, address))
    return candidates


def serve(*, host: str | None, port: int, bind: str, version: str, binary: Path) -> None:
    site = REPO_ROOT / "dist" / "unraid-dev"
    candidates = lan_candidates(interface_addresses())
    if not host:
        if not candidates:
            raise BuildError("could not detect this machine's LAN address; pass --host <ip>")
        host = candidates[0][1]
    base_url = f"http://{host}:{port}"

    shutil.rmtree(site, ignore_errors=True)
    result = build(
        version=version,
        binary=binary,
        out=site,
        base_url=base_url,
        plugin_url=f"{base_url}/compocd.plg",
    )
    print(f"Built {result.package}")
    print(f"Built {result.plg} (plugin version {result.plugin_version})")

    # Bind before printing the URL so the address is ready as soon as it is shown.
    handler = partial(http.server.SimpleHTTPRequestHandler, directory=str(site))
    try:
        server = http.server.ThreadingHTTPServer((bind, port), handler)
    except OSError as err:
        raise BuildError(f"cannot listen on {bind}:{port}: {err.strerror}") from None

    print(f"\nServing {site} on {bind}:{port}.")
    print("In the Unraid WebGUI open Plugins -> Install Plugin and paste:\n")
    print(f"    {base_url}/compocd.plg\n")
    others = [f"{address} ({interface})" for interface, address in candidates if address != host]
    if others:
        print(f"Wrong address? Other candidates: {', '.join(others)}. Rerun with --host <ip>.\n")
    print("Requests are logged below. Press Ctrl+C to stop.\n", flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nStopped.")
    finally:
        server.server_close()


# --------------------------------------------------------------------------- CLI


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = parser.add_subparsers(dest="command", required=True)

    b = sub.add_parser("build", help="build the .txz package and compocd.plg")
    b.add_argument("--version", required=True, help="CompoCD version, e.g. 1.2.3 (a leading v is dropped)")
    b.add_argument("--binary", required=True, type=Path, help="precompiled linux/amd64 compocd binary to package")
    b.add_argument("--out", type=Path, default=Path("dist/unraid"), help="output directory (default: dist/unraid)")
    b.add_argument(
        "--plugin-version",
        help="plugin version shown in Unraid (default: UTC timestamp YYYY.MM.DD.HHMM, "
        "because Unraid compares versions as strings)",
    )
    b.add_argument("--base-url", help="where the .txz is downloaded from (default: the GitHub release)")
    b.add_argument(
        "--plugin-url",
        default=DEFAULT_PLUGIN_URL,
        help="where Unraid checks for updates (default: compocd.plg of the latest GitHub release)",
    )

    s = sub.add_parser(
        "serve",
        help="build a test copy and serve it to an Unraid server on the LAN",
        description="Build the plugin with every URL pointing at this machine and serve it over HTTP. "
        "Install it in Unraid via Plugins -> Install Plugin. When done testing, remove the plugin and "
        "reinstall it from the GitHub URL, because a test build checks this machine for updates.",
    )
    s.add_argument("--host", help="address the Unraid server can reach this machine on (default: detected LAN IPv4)")
    s.add_argument("--port", type=int, default=8000, help="HTTP port (default: 8000)")
    s.add_argument("--bind", default="0.0.0.0", help="address to listen on (default: 0.0.0.0)")
    s.add_argument("--version", default="0.0.0-dev", help="version for the package name (default: 0.0.0-dev)")
    s.add_argument("--binary", required=True, type=Path, help="precompiled linux/amd64 compocd binary to package")

    args = parser.parse_args(argv)
    try:
        if args.command == "build":
            result = build(
                version=args.version,
                binary=args.binary,
                out=args.out,
                plugin_version=args.plugin_version,
                base_url=args.base_url,
                plugin_url=args.plugin_url,
            )
            print(f"Built {result.package}")
            print(f"Built {result.plg} (plugin version {result.plugin_version})")
        else:
            serve(host=args.host, port=args.port, bind=args.bind, version=args.version, binary=args.binary)
    except BuildError as err:
        print(f"error: {err}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())

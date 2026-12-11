"""Check and extract the original GoReleaser snapshot archives."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import struct
import subprocess
import tarfile
import tempfile


ROOT = Path(__file__).resolve().parents[2]
TARGETS = ("darwin_arm64", "darwin_amd64", "linux_arm64", "linux_amd64")
FILES = {"clisati": 0o755, "LICENSE": 0o644, "THIRD_PARTY_NOTICES.md": 0o644, "README.md": 0o644}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def snapshot_version(sha, dirty=False):
    require(re.fullmatch(r"[a-f0-9]{40}", sha), "expected a full SHA")
    return f"0.0.0-snapshot.{sha}" + ("-dirty" if dirty else "")


def archive_name(version, target):
    return f"clisati_{version}_{target}.tar.gz"


def checksums(directory, version):
    expected = {archive_name(version, target) for target in TARGETS}
    found = {}
    for line in (directory / "checksums.txt").read_text().splitlines():
        match = re.fullmatch(r"([0-9a-f]{64})  (\S+)", line)
        require(match and match[2] not in found, "invalid or duplicate checksum entry")
        found[match[2]] = match[1]
    require(found.keys() == expected, "checksum set differs from the four expected archives")
    require({path.name for path in directory.glob("*.tar.gz")} == expected,
            "downloaded or produced archive set differs from the four targets")
    return found


def extract(directory, name, digest, destination):
    archive = directory / name
    require(hashlib.sha256(archive.read_bytes()).hexdigest() == digest, f"invalid SHA-256: {name}")
    with tarfile.open(archive, "r:gz") as tar:
        members = tar.getmembers()
        require(sorted(member.name for member in members) == sorted(FILES), f"unexpected files: {name}")
        for member in members:
            require(member.isfile() and member.mode == FILES[member.name],
                    f"invalid type or mode: {name}/{member.name}")
            require((member.uname, member.gname) == ("root", "root"),
                    f"unexpected tar owner or group: {name}/{member.name}")
            with tar.extractfile(member) as contents:
                content = contents.read()
            if member.name == "clisati":
                binary = destination / member.name
                binary.write_bytes(content)
                binary.chmod(member.mode)
            else:
                require(content == (ROOT / member.name).read_bytes(),
                        f"document differs from checkout: {name}/{member.name}")
    print(f"OK {name} sha256={digest} files, permissions and documents", flush=True)
    return binary


def verify_binary(binary, target, sha, dirty, go_version):
    os_name, arch = target.split("_")
    with binary.open("rb") as file:
        header = file.read(64)
    if os_name == "linux":
        require(header[:7] == b"\x7fELF\x02\x01\x01", "expected a little-endian 64-bit ELF")
        require(struct.unpack_from("<H", header, 18)[0] == {"amd64": 62, "arm64": 183}[arch], target)
        # PT_INTERP and PT_DYNAMIC are absent from the static Linux executable.
        offset = struct.unpack_from("<Q", header, 32)[0]
        size, count = struct.unpack_from("<HH", header, 54)
        require(count > 0 and size >= 4, "ELF missing program headers")
        with binary.open("rb") as file:
            for index in range(count):
                file.seek(offset + size * index)
                require(struct.unpack("<I", file.read(4))[0] not in (2, 3), "expected a static ELF")
    else:
        require(header[:4] == b"\xcf\xfa\xed\xfe", "expected a thin 64-bit Mach-O")
        require(struct.unpack_from("<I", header, 4)[0] == {"amd64": 0x01000007, "arm64": 0x0100000C}[arch],
                target)
    metadata = json.loads(subprocess.check_output(["go", "version", "-m", "-json", binary]))
    require(metadata["Path"] == "github.com/benabot/clisati/cmd/clisati", "unexpected Go package")
    require(metadata["GoVersion"] == f"go{go_version}", "unexpected Go build version")
    settings = {item["Key"]: item["Value"] for item in metadata["Settings"]}
    expected = {
        "GOOS": os_name, "GOARCH": arch, "CGO_ENABLED": "0", "-trimpath": "true",
        "vcs": "git", "vcs.revision": sha, "vcs.modified": str(dirty).lower(),
        f"GO{arch.upper()}": {"amd64": "v1", "arm64": "v8.0"}[arch],
    }
    for key, value in expected.items():
        require(settings.get(key) == value, f"{target}: {key}={settings.get(key)!r}, expected {value!r}")
    notices = (ROOT / "THIRD_PARTY_NOTICES.md").read_text().split("## Composants Go des binaires inspectés", 1)[1]
    documented = set(re.findall(r"^\| `([^`]+)` \| `([^`]+)` \|", notices.split("\n## ", 1)[0], re.M))
    actual = {(item["Path"], item["Version"]) for item in metadata["Deps"]}
    require(actual == documented and all("Replace" not in item for item in metadata["Deps"]),
            f"{target} modules/notices differ: {actual ^ documented}")
    print(f"OK {target} architecture, Go {go_version} and settings, {len(actual)} module notices", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("sha")
    parser.add_argument("--go", required=True, dest="go_version")
    parser.add_argument("--dirty", action="store_true")
    args = parser.parse_args()
    version = snapshot_version(args.sha, args.dirty)
    sums = checksums(args.directory, version)
    for target in TARGETS:
        with tempfile.TemporaryDirectory() as temp:
            name = archive_name(version, target)
            binary = extract(args.directory, name, sums[name], Path(temp))
            verify_binary(binary, target, args.sha, args.dirty, args.go_version)


if __name__ == "__main__":
    main()

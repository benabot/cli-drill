"""Qualify an extracted snapshot natively with verified network isolation."""

import argparse
from contextlib import ExitStack
import errno
import json
import os
from pathlib import Path
import platform
import re
import shutil
import socket
import stat
import subprocess
import sys
import tempfile

from ssh_smoke import check_ssh
from snapshot import ROOT, TARGETS, archive_name, checksums, extract, require, snapshot_version

sys.path.insert(0, str(ROOT / "testdata"))
import capture_pty


DARWIN = sys.platform == "darwin"


def run(arguments, **kwargs):
    result = subprocess.run(arguments, check=True, capture_output=True, timeout=30, **kwargs)
    require(not result.stderr, f"unexpected stderr from {arguments[0]}: {result.stderr!r}")
    return result.stdout.decode()


def fixture(root):
    data = root / "data"
    data.mkdir()
    return data, {"HOME": str(root), "XDG_DATA_HOME": str(data), "PATH": "", "TERM": "dumb", "NO_COLOR": "1"}


def smoke(binary, version, sha, root):
    data, env = fixture(root)

    def cli(*args, **kwargs):
        return run([binary, *args], env=env, cwd=root, **kwargs)

    expected_version = f"clisati version {version} (SHA {sha})\n"
    require(cli("--version") == expected_version and not list(data.iterdir()), "version or initial storage mismatch")
    require("show the version and build SHA" in cli("--help"), "missing English help")
    chapters = cli("chapters").splitlines()
    require(len(chapters) == 13 and chapters[0].startswith("00-premiers-pas\tUnix first steps\t")
            and sum(int(row.split("\t")[2].split()[0]) for row in chapters) == 446, "unexpected built-in corpus")
    require("Correct answers: 1/1" in cli("train", input=b"pwd\n"), "first text session failed")
    require("Completed exercises: 1" in cli("stats"), "first answer was not recorded")
    cli("prefs", "--language", "fr")
    help_text = cli("--help")
    require("Utilisation:" in help_text and "afficher la version et le SHA de compilation" in help_text
            and "Premiers pas Unix" in cli("chapters"), "missing French help or corpus")
    require(cli("--version") == expected_version, "version depends on language preference")
    saved = data / "clisati"
    progress, prefs = saved / "progress.json", saved / "preferences.json"
    score = json.loads(progress.read_bytes())
    preference = json.loads(prefs.read_bytes())
    require(score["version"] == 1 and score["chapter_scores"]["00-premiers-pas"] == {"attempts": 1, "correct": 1},
            "progress JSON differs")
    require(preference["version"] == 1 and preference["language"] == "fr", "language was not saved")
    require(stat.S_IMODE(saved.stat().st_mode) == 0o700, "unexpected data directory mode")
    require(all(stat.S_IMODE(file.stat().st_mode) == 0o600 for file in (progress, prefs)), "unexpected JSON modes")
    print("OK offline: build version, bilingual help/corpus, training, preferences and progress (empty PATH)", flush=True)


def check_sockets(addresses, isolated):
    for family, address in zip((socket.AF_INET, socket.AF_INET6), addresses):
        with socket.socket(family) as client:
            client.settimeout(2)
            result = client.connect_ex(tuple(address))
            error = errno.errorcode.get(result, "UNKNOWN" if result else "SUCCESS")
            outcome = f"{family.name}: {error} ({result})"
            if isolated:
                allowed_errors = ({errno.EACCES, errno.EPERM} if DARWIN else
                                  {errno.ENETUNREACH, errno.EHOSTUNREACH, errno.ECONNREFUSED})
                if not DARWIN and family == socket.AF_INET6:
                    # A fresh network namespace can have no usable IPv6 source address.
                    allowed_errors.add(errno.EADDRNOTAVAIL)
                require(result in allowed_errors, f"unexpected offline TCP witness result: {outcome}")
                print(f"OK offline TCP witness refused ({outcome})", flush=True)
            else:
                require(result == 0, f"online TCP witness failed: {outcome}")


def offline_child(binary, version, sha, addresses, namespace):
    if not DARWIN:
        require(os.readlink("/proc/self/ns/net") != namespace
                and {name for _, name in socket.if_nameindex()} == {"lo"}, "Linux network namespace is not isolated")
    check_sockets(addresses, isolated=True)
    with tempfile.TemporaryDirectory() as temp:
        smoke(binary, version, sha, Path(temp))
    capture_pty.run_checks(str(binary))


def offline(binary, version, sha):
    with ExitStack() as stack:
        addresses = []
        for family, address in ((socket.AF_INET, "127.0.0.1"), (socket.AF_INET6, "::1")):
            server = stack.enter_context(socket.socket(family))
            server.bind((address, 0))
            server.listen()
            addresses.append(server.getsockname()[:2])
        check_sockets(addresses, isolated=False)
        if DARWIN:
            namespace = ""
            wrapper = ["/usr/bin/sandbox-exec", "-p", '(version 1)(allow default)(deny network*)']
        else:
            namespace = os.readlink("/proc/self/ns/net")
            wrapper = ["sudo", "-n", "unshare", "--net", "--setgid", str(os.getgid()),
                       "--setuid", str(os.getuid()), "--"]
        subprocess.run(
            [*wrapper, sys.executable, "-B", __file__, "--offline-child", binary, version, sha,
             json.dumps(addresses), namespace],
            check=True, timeout=180,
        )
    print("OK network isolation: reachable IPv4/IPv6 witnesses outside, refused inside", flush=True)


def verify_native(target):
    host_arch = {"aarch64": "arm64", "arm64": "arm64", "x86_64": "amd64"}.get(platform.machine())
    require(f"{sys.platform}_{host_arch}" == target, f"runner target differs: {platform.uname()}")
    runner_arch = os.getenv("RUNNER_ARCH")
    if runner_arch:
        require({"X64": "amd64", "ARM64": "arm64"}.get(runner_arch) == host_arch, "RUNNER_ARCH differs from uname")
    print(platform.uname(), flush=True)
    if DARWIN:
        require(run(["/usr/sbin/sysctl", "-in", "sysctl.proc_translated"]).strip() in {"", "0"},
                "translated macOS execution")
        subprocess.run(["sw_vers"], check=True)
    else:
        print(platform.freedesktop_os_release(), flush=True)


def check_shells(binary, version, sha, root):
    data, env = fixture(root)
    invocations = [
        (["/bin/sh", "-c", 'exec "$@"', "clisati"], env),
        (["/bin/bash", "--noprofile", "--norc", "-c", 'exec "$@"', "clisati"], env | {"SHELL": "/bin/bash"}),
    ]
    if Path("/bin/zsh").is_file():
        invocations.append((["/bin/zsh", "-f", "-c", 'exec "$@"', "clisati"], env | {"SHELL": "/no/such/shell"}))
    fish = shutil.which("fish")
    if not DARWIN:
        require(fish, "Fish qualification requires the runner's fish package")
    if fish:
        # Fish creates its own XDG directory at startup, even without profiles.
        fish_data = root / "fish-data"
        fish_data.mkdir()
        invocations.append((
            [fish, "--no-config", "-c", 'set -gx XDG_DATA_HOME "$argv[1]"; and exec $argv[2..-1]', "--", str(data)],
            env | {"SHELL": fish, "XDG_DATA_HOME": str(fish_data)},
        ))
    for launcher, launch_env in invocations:
        output = run([*launcher, binary, "--version"], env=launch_env, cwd=root)
        require(output == f"clisati version {version} (SHA {sha})\n", f"failed launcher {launcher[0]}")
        require("Unix first steps" in run([*launcher, binary, "chapters"], env=launch_env, cwd=root),
                f"launcher did not reach corpus: {launcher[0]}")
        require(not list(data.iterdir()), f"read-only launch via {launcher[0]} created Clisati data")
        print(f"OK shell launch: {launcher[0]} with empty PATH", flush=True)


def check_linux_clipboard(binary, root):
    data, env = fixture(root)
    env["PATH"] = str(root)
    for name in ("wl-copy", "wl-paste", "xclip"):
        utility = root / name
        utility.write_text("#!/bin/sh\nexit 86\n")
        utility.chmod(0o700)
    for display, requested, unexpected in (("", ("xclip",), "wl-copy"), ("fixture", ("wl-copy", "wl-paste"), "xclip")):
        trace = root / "syscalls"
        run([shutil.which("strace"), "-f", "-q", "-e", "trace=%file,%process", "-o", trace,
             binary, "--version"], env=env | {"WAYLAND_DISPLAY": display})
        calls = trace.read_text()
        require(all(f'"{root / name}"' in calls for name in requested)
                and f'"{root / unexpected}"' not in calls, "unexpected Linux clipboard lookup")
        require(len(re.findall(r"\bexecve(?:at)?\(", calls)) == 1, "clipboard lookup executed a tool")
        require("preferences.json" not in calls and "progress.json" not in calls and str(data) not in calls,
                "--version accessed storage")
    require(not list(data.iterdir()), "--version created storage")
    print("OK strace: Linux X11/Wayland clipboard PATH lookups, no helper execution or version-time storage", flush=True)
    capture_pty.check_clipboard_processes(str(binary), wayland=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("target", choices=TARGETS)
    parser.add_argument("sha")
    parser.add_argument("--dirty", action="store_true")
    parser.add_argument("--ssh", action="store_true", help="run the Linux loopback SSH scenario")
    args = parser.parse_args()
    version = snapshot_version(args.sha, args.dirty)
    verify_native(args.target)
    sums = checksums(args.directory, version)
    with tempfile.TemporaryDirectory(prefix="clisati-qualify-") as temp:
        root = Path(temp)
        subprocess.run(["df", "-P", root], check=True)
        name = archive_name(version, args.target)
        binary = extract(args.directory, name, sums[name], root)
        offline(binary, version, args.sha)
        shells = root / "shells"
        shells.mkdir()
        check_shells(binary, version, args.sha, shells)
        if not DARWIN:
            clipboard = root / "clipboard"
            clipboard.mkdir()
            check_linux_clipboard(binary, clipboard)
        if args.ssh:
            ssh = root / "ssh"
            ssh.mkdir()
            check_ssh(binary, ssh)


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "--offline-child":
        _, _, binary, version, sha, addresses, namespace = sys.argv
        offline_child(Path(binary), version, sha, json.loads(addresses), namespace)
    else:
        main()

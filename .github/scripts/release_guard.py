"""Validate release authorization without any publishing operation."""

import argparse
import os
import re
import subprocess
import sys


SEMVER = re.compile(
    r"v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)"
    r"(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?"
    r"(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?"
)
SHA = re.compile(r"[a-f0-9]{40}")


def category(version):
    match = SEMVER.fullmatch(version)
    if not match:
        raise ValueError("invalid SemVer")
    prerelease = (match[4] or "").split(".")
    if any(part.isdigit() and len(part) > 1 and part.startswith("0") for part in prerelease):
        raise ValueError("invalid numeric prerelease identifier")
    if prerelease[0] == "snapshot":
        return "snapshot"
    return "prerelease" if match[4] else "stable"


def resolve(repo, ref):
    result = subprocess.run(
        ["git", "-C", repo, "rev-parse", "--verify", "--end-of-options", ref + "^{commit}"],
        check=False, capture_output=True, text=True,
    )
    if result.returncode or not SHA.fullmatch(result.stdout.strip()):
        raise ValueError("required Git ref does not resolve to a commit")
    return result.stdout.strip()


def validate(repo, event, ref, expected, built, channel, authorization):
    if event not in {"push", "workflow_dispatch"} or not ref.startswith("refs/tags/v"):
        raise ValueError("publication requires a version tag event")
    tag = ref.removeprefix("refs/tags/")
    kind = category(tag)
    if kind == "snapshot":
        raise ValueError("snapshots cannot be published")
    if channel == "homebrew-stable" and kind != "stable":
        raise ValueError("the stable Homebrew channel requires a stable release")
    if not SHA.fullmatch(expected) or not SHA.fullmatch(built):
        raise ValueError("expected and built revisions must be full commit SHAs")
    if expected != built or expected != resolve(repo, ref) or expected != resolve(repo, "HEAD"):
        raise ValueError("tag, checkout and built commit differ")
    if authorization != f"{tag} {expected} {channel}":
        raise ValueError("missing or different release authorization")
    if kind == "stable" and expected != resolve(repo, "refs/remotes/origin/main"):
        raise ValueError("stable release must match the fetched tip of origin/main")
    return kind


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", default=".")
    parser.add_argument("--event", required=True)
    parser.add_argument("--ref", required=True)
    parser.add_argument("--expected-sha", required=True)
    parser.add_argument("--built-sha", required=True)
    parser.add_argument("--channel", choices=("github", "homebrew-stable"), required=True)
    args = parser.parse_args()
    try:
        kind = validate(
            args.repo, args.event, args.ref, args.expected_sha, args.built_sha,
            args.channel, os.environ.get("CLISATI_RELEASE_AUTHORIZATION"),
        )
    except ValueError as error:
        sys.exit(f"Release refused: {error}")
    print(f"Release authorization verified ({kind})")


if __name__ == "__main__":
    main()

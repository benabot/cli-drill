"""Run pinned source scanners and fail on diagnostics outside the reviewed baseline."""

from collections import Counter
import json
import os
from pathlib import Path
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[2]


def location(file, line, column):
    path = Path(file).resolve().relative_to(ROOT)
    source = (ROOT / path).read_text().splitlines()[line - 1].strip()
    return f"{path}:{line}:{column}", source


def messages(stream):
    decoder = json.JSONDecoder()
    while stream.strip():
        message, end = decoder.raw_decode(stream.lstrip())
        stream = stream.lstrip()[end:]
        yield message


def vulnerabilities(env):
    result = subprocess.run(
        ["govulncheck", "-json", "./..."], env=env, check=True, stdout=subprocess.PIPE, text=True,
    )
    config = None
    inventory = False
    findings = []
    for message in messages(result.stdout):
        if "config" in message:
            config = message["config"]
        if "SBOM" in message:
            inventory = bool(message["SBOM"]["roots"])
        if "finding" in message:
            findings.append(message["finding"])
    if not config or config["scan_level"] != "symbol" or not inventory:
        raise ValueError("govulncheck did not complete a symbol scan with an inventory")
    print(f"govulncheck {config['scanner_version']}, DB {config['db_last_modified']}", flush=True)
    for finding in findings:
        expected = finding["osv"] == "GO-2026-5024" and finding["trace"] == [
            {"module": "golang.org/x/sys", "version": "v0.30.0"},
        ]
        if not expected:
            print("Unexpected govulncheck finding:", json.dumps(finding), flush=True)
            raise ValueError("unreviewed vulnerability finding")
        print("Reviewed GO-2026-5024 at module level (Windows only)", flush=True)


def diagnostics(tool, env):
    command = {"gosec": ["gosec", "-quiet", "-fmt=json", "./..."],
               "staticcheck": ["staticcheck", "-f", "json", "./..."]}[tool]
    result = subprocess.run(command, env=env, check=False, stdout=subprocess.PIPE, text=True)
    if result.returncode not in (0, 1):
        raise subprocess.CalledProcessError(result.returncode, command)
    findings = []
    if tool == "gosec":
        report = json.loads(result.stdout)
        if report["Golang errors"] or report["Stats"]["files"] == 0:
            raise ValueError(f"go list or gosec analysis failed: {report['Golang errors']}")
        for issue in report["Issues"] or []:
            position, source = location(issue["file"], int(issue["line"]), int(issue["column"]))
            findings.append((issue["rule_id"], position, issue["details"], source))
    else:
        for issue in messages(result.stdout):
            pos = issue["location"]
            position, source = location(pos["file"], pos["line"], pos["column"])
            findings.append((issue["code"], position, issue["message"].strip(), source))
    if bool(result.returncode) != bool(findings):
        raise ValueError(f"{tool} exit status disagrees with diagnostics")
    return Counter(findings)


def main():
    baseline = json.loads(Path(__file__).with_name("scanner-baseline.json").read_text())
    for target in ("linux", "darwin"):
        print(f"Checking {target}/amd64 with CGO disabled", flush=True)
        env = os.environ | {"GOOS": target, "GOARCH": "amd64", "CGO_ENABLED": "0"}
        vulnerabilities(env)
        for tool in ("gosec", "staticcheck"):
            allowed = Counter(
                tuple(entry[2:]) for entry in baseline if entry[0] == tool and entry[1] in ("all", target)
            )
            actual = diagnostics(tool, env)
            unexpected = actual - allowed
            for finding in actual:
                print(f"{tool} {'unexpected' if finding in unexpected else 'reviewed'}: {finding}", flush=True)
            if unexpected:
                raise ValueError(f"unreviewed {tool} findings on {target}")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, subprocess.CalledProcessError) as error:
        sys.exit(f"Quality checks failed: {error}")

"""Check real TUI frames across PTY resizes, including terminal scrollback.

Requires Node and @xterm/headless 6.0.0 in NODE_PATH; see the rendering report.
Only synthetic preferences/progress are used. No terminal GUI is controlled.
"""

import argparse
import base64
import contextlib
import fcntl
import json
import os
from pathlib import Path
import pty
import select
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import time

sys.dont_write_bytecode = True
from capture_pty import Capture


@contextlib.contextmanager
def session(binary, language, color):
    with tempfile.TemporaryDirectory(prefix="cli-drill-render-data-") as temp:
        root = Path(temp)
        preferences = root / "cli-drill" / "preferences.json"
        preferences.parent.mkdir()
        preferences.write_text(json.dumps({"version": 1, "language": language}))
        saved = preferences.read_bytes()
        progress = root / "progress.json"
        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
        before = termios.tcgetattr(slave)
        env = {"HOME": temp, "XDG_DATA_HOME": temp, "TERM": "xterm-256color"}
        env.update({"CLICOLOR_FORCE": "1"} if color else {"NO_COLOR": "1"})
        process = subprocess.Popen(
            [binary, "--progress", str(progress)],
            stdin=slave, stdout=slave, stderr=slave, env=env,
        )
        capture = Capture(process, master, slave, progress, "00-premiers-pas")
        try:
            yield capture
            assert preferences.read_bytes() == saved
            after = termios.tcgetattr(slave)
            for attrs in (before, after):
                attrs[3] &= ~getattr(termios, "PENDIN", 0)
            assert before == after, (before, after)
        finally:
            if process.poll() is None:
                process.kill()
                process.wait()
            termios.tcsetattr(slave, termios.TCSANOW, before)
            os.close(master)
            os.close(slave)


def record(binary, language, color):
    events = []
    with session(binary, language, color) as capture:
        output = bytearray()

        def pump():
            if select.select([capture.master], [], [], 0.02)[0]:
                data = os.read(capture.master, 65536)
                output.extend(data)
                capture.pending += data
            for request, response in capture.probes:
                if request in capture.pending:
                    capture.pending = capture.pending.replace(request, b"", 1)
                    os.write(capture.master, response)

        capture.pump = pump

        def frame(label, marker=None):
            if marker:
                capture.expect(marker)
            else:
                capture.wait(lambda: bool(output))
            # A quiet interval longer than one renderer tick closes the frame.
            # Bound this even if unexpected output keeps arriving.
            deadline = time.monotonic() + 2
            while select.select([capture.master], [], [], 0.08)[0]:
                assert time.monotonic() < deadline, "terminal output never settled"
                capture.pump()
            events.append({"label": label, "output": base64.b64encode(output).decode()})
            output.clear()
            capture.pending = b""

        title = "Premiers pas Unix" if language == "fr" else "Unix first steps"
        prompt = "Affiche le chemin" if language == "fr" else "Print the current working"
        ending = "symboliques." if language == "fr" else "involved."

        def resize(width, height, label):
            events.append({"resize": [width, height]})
            fcntl.ioctl(capture.slave, termios.TIOCSWINSZ,
                        struct.pack("HHHH", height, width, 0, 0))
            capture.process.send_signal(signal.SIGWINCH)
            frame(label, title)

        frame("home", "Commencer" if language == "fr" else "Start training")
        capture.send(b"\x1b[B\r")
        frame("browser", title)
        capture.send(b"\r")
        frame("detail")
        capture.send(b"\r")
        frame("training", prompt)
        # A second shrink/grow cycle brings stale normal-buffer frames back
        # into view. Clearing an emulated screen on resize would hide this.
        for index, (width, height) in enumerate(((40, 12), (96, 47), (30, 10),
                                                  (96, 47), (60, 20), (96, 47))):
            resize(width, height, f"training-resize-{index}")
        capture.send(b"pwd\r")
        frame("feedback", "Correct.")
        resize(40, 12, "feedback-resize")
        capture.send(b"\x1b[6~")
        frame("feedback-bottom", ending)
        capture.send(b"\x1b[5~")
        frame("feedback-top", "Correct.")
        resize(96, 47, "feedback-wide")
        capture.assert_score(1, 1)
        capture.send(b"\x1b")
        frame("detail-return")
        capture.send(b"g")
        frame("home-return", "Commencer" if language == "fr" else "Start training")
        capture.send(b"q")
        assert capture.finish() == 0
        capture.assert_score(1, 1)
        events.append({"label": "exit", "output": base64.b64encode(output).decode()})
    return events


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=lambda p: str(Path(p).resolve()))
    parser.add_argument("--artifacts", type=Path)
    parser.add_argument("--language", action="append", choices=("en", "fr"))
    args = parser.parse_args()
    artifacts = args.artifacts or Path(tempfile.mkdtemp(prefix="cli-drill-render-frames-"))
    artifacts.mkdir(parents=True, exist_ok=True)
    records = []
    for language in args.language or ("en", "fr"):
        for color in (False, True):
            record_path = artifacts / f"{language}-{'color' if color else 'no-color'}.json"
            record_path.write_text(json.dumps(record(args.binary, language, color)))
            records.append(str(record_path))
    result = subprocess.run(["node", str(Path(__file__).with_name("tui_render_replay.cjs")), *records])
    print(f"Rendering artifacts: {artifacts}", flush=True)
    return result.returncode


if __name__ == "__main__":
    sys.exit(main())

"""Unix PTY regression checks. Pass the path to a built clisati binary."""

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


class Capture:
    def __init__(self, process, master, slave, progress, chapter_id):
        self.process = process
        self.master = master
        self.slave = slave
        self.progress = progress
        self.chapter_id = chapter_id
        self.pending = b""
        self.probes = [
            (b"\x1b]11;?\x1b\\", b"\x1b]11;rgb:0000/0000/0000\x1b\\"),
            (b"\x1b[6n", b"\x1b[1;1R"),
        ]

    def pump(self):
        if select.select([self.master], [], [], 0.02)[0]:
            self.pending += os.read(self.master, 8192)
        for request, response in self.probes:
            if request in self.pending:
                self.pending = self.pending.replace(request, b"", 1)
                os.write(self.master, response)

    def wait(self, condition):
        deadline = time.monotonic() + 5
        while not condition():
            if time.monotonic() >= deadline:
                raise AssertionError(f"PTY timeout: {self.pending[-1500:]!r}")
            self.pump()

    def expect(self, value):
        value = value.encode()
        self.wait(lambda: value in self.pending)
        self.pending = self.pending.split(value, 1)[1]

    def is_raw(self):
        return not bool(termios.tcgetattr(self.slave)[3] & termios.ICANON)

    def send(self, value, raw=True):
        self.wait(lambda: self.is_raw() == raw)
        remaining = memoryview(value)
        while remaining:
            remaining = remaining[os.write(self.master, remaining):]

    def finish(self):
        self.wait(lambda: self.process.poll() is not None)
        self.pump()
        return self.process.returncode

    def assert_score(self, attempts, correct):
        if attempts == 0:
            assert not self.progress.exists(), self.progress
            return
        state = json.loads(self.progress.read_text())
        assert state["version"] == 1, state
        assert state["chapter_scores"][self.chapter_id] == {
            "attempts": attempts, "correct": correct,
        }, state


@contextlib.contextmanager
def session(binary, difficulty="beginner", all_exercises=False, chapter_id="01-raccourcis-terminal", language=None, preferences_may_change=False, wayland=False):
    with tempfile.TemporaryDirectory(prefix="clisati-capture-") as temp:
        progress = Path(temp) / "progress.json"
        marker = Path(temp) / "clipboard-called"
        for name in ("pbpaste", "pbcopy", "xclip", "xsel", "wl-paste", "wl-copy",
                     "termux-clipboard-get", "termux-clipboard-set", "powershell.exe", "clip.exe"):
            sentinel = Path(temp) / name
            sentinel.write_text('#!/bin/sh\nprintf "%s\\n" "${0##*/}" >> "$CLIPBOARD_SENTINEL"\nprintf synthetic-clipboard\n')
            sentinel.chmod(0o700)
        preferences = Path(temp) / "clisati" / "preferences.json"
        if language is not None:
            preferences.parent.mkdir()
            preferences.write_text(json.dumps({"version": 1, "language": language}))
        saved_preferences = preferences.read_bytes() if preferences.exists() else None
        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
        before = termios.tcgetattr(slave)
        args = [binary, "--progress", str(progress)]
        if difficulty is not None:
            args.extend(["train", chapter_id, "--difficulty", difficulty])
        if all_exercises:
            args.append("--all")
        process = subprocess.Popen(
            args,
            stdin=slave, stdout=slave, stderr=slave,
            env={"HOME": temp, "XDG_DATA_HOME": temp, "XDG_CONFIG_HOME": temp, "XDG_STATE_HOME": temp,
                 "PATH": temp, "CLIPBOARD_SENTINEL": str(marker), "TERM": "xterm-256color", "NO_COLOR": "1",
                 "WAYLAND_DISPLAY": "clisati-fixture" if wayland else ""},
        )
        capture = Capture(process, master, slave, progress, chapter_id)
        capture.preferences = preferences
        capture.clipboard_marker = marker
        try:
            yield capture
            if not preferences_may_change:
                assert (preferences.read_bytes() if preferences.exists() else None) == saved_preferences
            after = termios.tcgetattr(slave)
            # Darwin may mark pending input for retyping after a mode change.
            # PENDIN is a transient state flag, not a terminal setting.
            for attrs in (before, after):
                attrs[3] &= ~getattr(termios, "PENDIN", 0)
            assert before == after, (before, after, capture.pending)
        finally:
            if process.poll() is None:
                process.kill()
                process.wait()
            termios.tcsetattr(slave, termios.TCSANOW, before)
            os.close(master)
            os.close(slave)


def check_signals(binary):
    for language in ("en", "fr"):
        for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP, signal.SIGQUIT, signal.SIGTSTP):
            with session(binary, language=language) as capture:
                capture.expect("Édition de ligne dans Bash et Zsh" if language == "fr" else "Line editing in Bash and Zsh")
                capture.expect("En attente d’une touche" if language == "fr" else "Waiting for key")
                capture.send(b"\x02")
                capture.expect("Correct.")
                capture.wait(capture.is_raw)
                capture.process.send_signal(sig)
                capture.expect("capture clavier interrompue" if language == "fr" else "keyboard capture interrupted")
                assert capture.finish() == 128 + sig
                capture.assert_score(1, 1)
            print(f"OK {language} {sig.name}: localized diagnostic, terminal restored, saved answer preserved")


def check_escape_and_labels(binary):
    for exit_key in (b"\x1b", b"\x03"):
        with session(binary) as capture:
            capture.expect("Waiting for key")
            capture.send(b"\x1b[A\x1bOP\x1b[200~test\x1b[201~")
            capture.expect("Waiting for key")
            capture.assert_score(0, 0)
            for key, label in ((b"\x02", "Ctrl+B"), (b"\x06", "Ctrl+F"),
                               (b"\x7f", "DEL (Backspace)"), (b"\t", "Tab (Ctrl+I)")):
                capture.send(key)
                capture.expect("Received: " + label)
                capture.expect("Correct.")
                capture.send(b"\r")
                capture.expect("Waiting for key")
            capture.send(exit_key)
            capture.expect("Session interrupted")
            assert capture.finish() == 0
            capture.assert_score(4, 4)
        print(f"OK {exit_key!r}: unsupported sequences and exit do not count")


def check_horizontal_arrows(binary):
    for prefix in (b"\x1b[", b"\x1bO"):
        with session(binary) as capture:
            for key, label in ((b"D", "←"), (b"C", "→")):
                capture.expect("Waiting for key")
                capture.send(prefix + key)
                capture.expect("Received: " + label)
                capture.expect("Correct.")
                capture.send(b"\r")
            capture.expect("Waiting for key")
            capture.send(prefix + b"D")
            capture.expect("Waiting for key")
            capture.send(b"\x1b")
            capture.expect("Session interrupted")
            capture.expect("Correct answers: 2/2")
            assert capture.finish() == 0
            capture.assert_score(2, 2)
    print("OK capture: CSI and SS3 arrows accepted on matching exercises")


def check_mixed_session(binary):
    keys = (b"\x04", b"\x14", b"\x10", b"\x0e", b"\x1f", b"\x07")
    with session(binary, "intermediate", all_exercises=True) as capture:
        for key in (b"x", *keys[1:]):
            capture.expect("Waiting for key")
            capture.send(key)
            if key == b"\x1f":
                capture.expect("Received: Ctrl+_")
            capture.expect("Not yet." if key == b"x" else "Correct.")
            capture.send(b"\r")
        capture.expect("Exercise 7/11")
        capture.send(b"\x1b\r", raw=False)
        capture.expect("Session interrupted")
        capture.expect("Correct answers: 5/6")
        assert capture.finish() == 0
        assert b"r Review mistakes" not in capture.pending
        capture.assert_score(6, 5)
    print("OK mixed session: text escape exits without opening the review")

    with session(binary, "intermediate", all_exercises=True) as capture:
        for key in keys:
            capture.expect("Waiting for key")
            capture.send(key)
            capture.expect("Correct.")
            capture.send(b"\r")
        for index, answer in enumerate((
            "git switch |sauvegarde", "git status| --short", "grep | serveur.log",
            "Cancel the current input with Ctrl+C.",
            "Add n to the prefix, then request completion again.",
        ), 7):
            capture.expect(f"Exercise {index}/11")
            capture.send((answer + "\r").encode(), raw=False)
            capture.expect("Correct.")
        capture.expect("Correct answers: 11/11")
        assert capture.finish() == 0
        assert b"Batch summary" not in capture.pending
        capture.assert_score(11, 11)
    print("OK mixed session: one score covers both formats")


def check_short_mixed_visit(binary):
    with session(binary, "intermediate") as capture:
        for index, key in enumerate((b"x", b"\x14", b"\x10", b"\x0e", b"\x1f", b"\x07"), 1):
            capture.expect(f"Progress: {index}/6")
            capture.expect("Waiting for key")
            capture.send(key)
            capture.expect("Not yet." if key == b"x" else "Correct.")
            capture.send(b"\r")
        capture.expect("Batch summary")
        capture.expect("Correct answers: 5/6")
        capture.expect("r Review mistakes")
        capture.send(b"r")
        capture.expect("Progress: 1/1")
        capture.expect("Waiting for key")
        capture.send(b"\x04")
        capture.expect("Correct.")
        capture.send(b"\r")
        capture.expect("Review summary")
        capture.expect("Correct answers: 1/1")
        capture.expect("Initial batch: 5/6")
        capture.expect("c Continue")
        capture.send(b"c")
        capture.expect("Exercise 1/5")
        capture.send(b"git switch |sauvegarde\r", raw=False)
        capture.expect("Correct.")
        capture.expect("Exercise 2/5")
        capture.send(b"\x1b\r", raw=False)
        capture.expect("Session interrupted")
        assert capture.finish() == 0
        capture.assert_score(8, 7)
    print("OK short visit: six captures, one retry, then the text batch")


def check_tui_return(binary):
    with session(binary, difficulty=None) as capture:
        capture.expect("Start training")
        capture.send(b"\x1b[B\x1b[B\r")
        capture.expect("Waiting for key")
        capture.send(b"\x02")
        capture.expect("Correct.")
        capture.send(b"\x1b")
        capture.expect("Start training")
        capture.send(b"q")
        assert capture.finish() == 0
        capture.assert_score(1, 1)
    print("OK TUI: escape returns to the home screen and preserves the answer")


def check_tui_full_count(binary):
    with session(binary, difficulty=None, chapter_id="00-premiers-pas") as terminal:
        terminal.expect("Start training")
        terminal.send(b"\x1b[B\r")
        terminal.expect("/ search")
        terminal.send(b"/")
        terminal.expect("type to filter")
        terminal.send(b"00-premiers-pas")
        terminal.expect("00-premiers-pas")
        terminal.send(b"\r")
        terminal.expect("esc clear filter")
        terminal.send(b"\r")
        terminal.expect("My session")
        terminal.send(b"a")
        terminal.expect("Full chapter (12)")
        terminal.send(b"\r")
        terminal.expect("Exercise 1/12")
        terminal.send(b"pwd\r")
        terminal.expect("Correct.")
        terminal.send(b"\x03")
        assert terminal.finish() == 0
        terminal.assert_score(1, 1)
    print("OK TUI: full beginner session displays Exercise 1/12")


def check_clipboard_processes(binary, wayland=False):
    observed = {}
    for route in ("answer", "filter"):
        with session(binary, difficulty=None, chapter_id="00-premiers-pas", wayland=wayland) as terminal:
            terminal.expect("Start training")
            terminal.send(b"\r" if route == "answer" else b"\x1b[B\r")
            if route == "answer":
                terminal.expect("Print the current working directory")
            else:
                terminal.expect("/ search")
                terminal.send(b"/")
                terminal.expect("type to filter")
            terminal.send(b"\x16")
            # Wait for the clipboard command on the base, or the guidance after the fix.
            terminal.wait(lambda: terminal.clipboard_marker.exists() or b"Paste with your terminal" in terminal.pending)
            if terminal.clipboard_marker.exists():
                observed[route] = terminal.clipboard_marker.read_text().splitlines()
            terminal.send(b"\x03")
            assert terminal.finish() == 0
            terminal.assert_score(0, 0)
    assert not observed, observed
    print("OK TUI: Ctrl+V in the answer and chapter filter launched no clipboard command")


def check_capture_paste(binary):
    start, end = b"\x1b[200~", b"\x1b[201~"
    with session(binary) as terminal:
        terminal.expect("Waiting for key")
        terminal.expect("\x1b[?2004h")
        for fragments in ((start + end,), (start[:4], start[4:], b"\x02\r\n\x16h\x03\x1b[", b"20", b"1~"),
                          (start, b"x" * 8192, end)):
            for fragment in fragments:
                terminal.send(fragment)
                if len(fragments) > 1:
                    time.sleep(0.12)  # Deliberately exceed the key escape inter-byte gap.
            terminal.wait(lambda: b"Waiting for key" in terminal.pending or terminal.progress.exists())
            terminal.assert_score(0, 0)
            terminal.expect("Waiting for key")
            terminal.expect("\x1b[?2004h")
        terminal.send(b"\x02")
        terminal.expect("Received: Ctrl+B")
        terminal.expect("Correct.")
        terminal.send(b"\x1b")
        assert terminal.finish() == 0
        terminal.assert_score(1, 1)
    with session(binary) as terminal:
        terminal.expect("Waiting for key")
        terminal.expect("\x1b[?2004h")
        terminal.send(start + b"\x02\x03")
        time.sleep(0.12)
        terminal.assert_score(0, 0)
        terminal.process.send_signal(signal.SIGTERM)
        terminal.expect("\x1b[?2004l")
        terminal.expect("keyboard capture interrupted")
        assert terminal.finish() == 128 + signal.SIGTERM
        terminal.assert_score(0, 0)
    for language, waiting, diagnostic in (
        ("en", "Waiting for key", "capture stopped after an incomplete paste"),
        ("fr", "En attente d’une touche", "capture arrêtée après un collage incomplet"),
    ):
        with session(binary, language=language) as terminal:
            terminal.expect(waiting)
            terminal.expect("\x1b[?2004h")
            terminal.send(start[:4])
            terminal.expect("\x1b[?2004l")
            terminal.expect(diagnostic)
            assert terminal.finish() == 1
            terminal.assert_score(0, 0)
    with session(binary) as terminal:
        terminal.expect("Waiting for key")
        terminal.expect("\x1b[?2004h")
        terminal.send(start + b"\x02\r")
        # No terminator at all: the absolute receive budget must return
        # control and restore termios even though the PTY remains open.
        terminal.expect("\x1b[?2004l")
        terminal.expect("capture stopped after an incomplete paste")
        assert terminal.finish() == 1
        terminal.assert_score(0, 0)
    print("OK capture: empty, multiline, fragmented, large and interrupted pastes, then authentic key")


def check_tui_terminal_paste(binary):
    start, end = b"\x1b[200~", b"\x1b[201~"
    with session(binary, difficulty=None, chapter_id="00-premiers-pas") as terminal:
        terminal.expect("\x1b[?2004h")
        terminal.expect("Start training")
        terminal.send(start + b"q\r" + end)
        terminal.expect("Paste is unavailable here.")
        terminal.send(b"p")
        terminal.expect("Default difficulty")
        terminal.send(start + b"s\r" + end)
        terminal.expect("Paste is unavailable here.")
        terminal.send(b"\x1b")
        terminal.expect("Start training")
        terminal.send(b"\x1b[B\r")
        terminal.expect("/ search")
        terminal.send(b"/")
        terminal.expect("type to filter")
        terminal.send(start + b"00-premiers-")
        time.sleep(0.12)
        terminal.send(b"pas" + end[:3])
        time.sleep(0.12)
        terminal.send(end[3:])
        terminal.expect("00-premiers-pas")
        terminal.send(start + b"\r\n" + end)
        terminal.expect("single line")
        terminal.send(b"\r")
        terminal.expect("esc clear filter")
        terminal.send(b"\r")
        terminal.expect("My session")
        terminal.send(b"\r")
        terminal.expect("Exercise 1/6")
        terminal.send(start + b"pw")
        time.sleep(0.12)
        terminal.send(b"d" + end[:2])
        time.sleep(0.12)
        terminal.send(end[2:])
        terminal.expect("pwd")
        terminal.assert_score(0, 0)
        terminal.send(start + b"\r\nls" + end)
        terminal.expect("single line")
        terminal.send(b"\r")
        terminal.send(start + b"x" * 2048 + end)
        terminal.expect("1024 characters")
        terminal.assert_score(0, 0)
        terminal.send(start + b" " + end)
        terminal.send(b"\r")
        terminal.expect("Correct.")
        terminal.send(b"\x03")
        terminal.expect("\x1b[?2004l")
        assert terminal.finish() == 0
        terminal.assert_score(1, 1)
        assert not terminal.clipboard_marker.exists()
    print("OK TUI: fragmented native paste, filter, refusals, explicit submission and no external command")


def check_guarded_tui_input(binary):
    start, end = b"\x1b[200~", b"\x1b[201~"
    with session(binary, difficulty=None, chapter_id="00-premiers-pas") as terminal:
        terminal.expect("Start training")
        terminal.send(b"\r")
        terminal.expect("Exercise 1/6")
        terminal.send(b"p")
        terminal.expect("> p")
        # Queue ESC and '[' together so the scheduler cannot turn the first
        # fragment into a standalone Escape. Still split the CSI opener.
        terminal.send(start[:2])
        time.sleep(0.12)
        terminal.send(start[2:4])
        time.sleep(0.12)
        terminal.send(start[4:] + b"wd" + end)
        terminal.expect("> pwd")
        terminal.assert_score(0, 0)
        terminal.send(start + b"x" * 32768 + b"\r\x03" + end)
        terminal.expect("1024 characters")
        terminal.send(b"\r")
        # Give the program time to process the key and publish any attempt.
        time.sleep(0.10)
        terminal.pump()
        terminal.assert_score(0, 0)
        terminal.send(start + b"still receiving")
        terminal.expect("paste timed out")
        terminal.send(b"\r\x03q" + end)
        terminal.assert_score(0, 0)
        terminal.send(b"\r")
        # Give the program time to process the key and publish any attempt.
        time.sleep(0.10)
        terminal.pump()
        terminal.assert_score(0, 0)
        terminal.send(b" ")
        terminal.send(b"\r")
        terminal.expect("Correct.")
        terminal.send(b"\x03")
        terminal.expect("\x1b[?2004l")
        assert terminal.finish() == 0
        terminal.assert_score(1, 1)
        assert not terminal.clipboard_marker.exists()
    with session(binary, difficulty=None, chapter_id="00-premiers-pas") as terminal:
        terminal.expect("Start training")
        terminal.send(b"\r")
        terminal.expect("Exercise 1/6")
        terminal.send(start + b"pwd\r")
        terminal.process.send_signal(signal.SIGTERM)
        terminal.expect("\x1b[?2004l")
        assert terminal.finish() == 0
        terminal.assert_score(0, 0)
    print("OK TUI S4: split opener, oversized and timed-out frames preserve the draft and progress")


def check_guarded_text_input(binary):
    with session(binary, chapter_id="00-premiers-pas") as terminal:
        terminal.expect("Exercise 1/6")
        terminal.send(b"\x1b[200~pwd\r", raw=False)
        terminal.expect("input stopped after an incomplete paste")
        assert terminal.finish() == 1
        terminal.assert_score(0, 0)
    print("OK text CLI S4: a marked paste with no closing marker times out without an attempt")


def check_text_escape(binary):
    with session(binary, chapter_id="00-premiers-pas") as terminal:
        terminal.expect("Exercise 1/6")
        terminal.send(b"pwd\r", raw=False)
        terminal.expect("Correct.")
        terminal.expect("Exercise 2/6")
        for line in (b"\x1b[D", b"\x1b[C", b"\x1b[A", b"\x1b[B", b"\x1bOP", b"l\x1b[Ds", b""):
            terminal.send(line + b"\r", raw=False)
            terminal.expect("Exercise 2/6")
            terminal.assert_score(1, 1)
        terminal.send(b"ls\r", raw=False)
        terminal.expect("Correct.")
        terminal.expect("Exercise 3/6")
        terminal.send(b"\x1b\r", raw=False)
        terminal.expect("Session interrupted.")
        terminal.expect("Correct answers: 2/2")
        assert terminal.finish() == 0
        terminal.assert_score(2, 2)
    print("OK text CLI: arrow sequences ignored, standalone Escape exits with saved answers")


def check_cli_localization(binary):
    for language in ("en", "fr"):
        with tempfile.TemporaryDirectory(prefix="clisati-cli-") as temp:
            preferences = Path(temp) / "clisati" / "preferences.json"
            preferences.parent.mkdir()
            preferences.write_text(json.dumps({"version": 1, "language": language}))
            original = preferences.read_bytes()
            env = {"HOME": temp, "XDG_DATA_HOME": temp, "XDG_CONFIG_HOME": temp, "XDG_STATE_HOME": temp,
                   "TERM": "dumb", "LANG": "fr_FR.UTF-8" if language == "en" else "en_US.UTF-8"}
            for args, text, code in (
                (["train", "--help"], "Utilisation:" if language == "fr" else "Usage:", 0),
                (["train", "--unknown"], "option inconnue" if language == "fr" else "unknown flag", 1),
                ([], "terminal en entrée et en sortie" if language == "fr" else "terminal for input and output", 1),
            ):
                result = subprocess.run([binary, *args], env=env, input=b"", capture_output=True, timeout=10)
                assert result.returncode == code, result
                assert text.encode() in result.stdout + result.stderr, result
                assert b"\x1b" not in result.stdout + result.stderr, result
                if code:
                    assert not result.stdout, result
                else:
                    assert not result.stderr, result
            master, slave = pty.openpty()
            before = termios.tcgetattr(slave)
            try:
                process = subprocess.Popen([binary], stdin=slave, stdout=slave, stderr=slave, env=env)
                capture = Capture(process, master, slave, Path(temp) / "unused-progress.json", "")
                capture.expect("TERM=dumb")
                assert capture.finish() == 1
                assert termios.tcgetattr(slave) == before
            finally:
                if process.poll() is None:
                    process.kill()
                    process.wait()
                os.close(master)
                os.close(slave)
            assert preferences.read_bytes() == original
            assert not (preferences.parent / "progress.json").exists()
        print(f"OK {language} CLI: help, early error, redirected output and dumb PTY, no writes")


def check_tui_language_changes(binary):
    with session(binary, difficulty=None, language="fr", preferences_may_change=True) as capture:
        capture.expect("Commencer")
        history = b'{"version":1,"completed_exercises":["retired/item"],"chapter_scores":{"retired":{"attempts":3,"correct":1}},"streak":2}'
        capture.progress.write_bytes(history)
        capture.send(b"p")
        capture.expect("Difficulté par défaut")
        capture.send(b"\x16")
        capture.send(b"G")
        capture.expect("Langue: Français")
        capture.send(b"\r")
        capture.expect("Langue: English")
        assert json.loads(capture.preferences.read_bytes())["language"] == "fr"
        capture.send(b"s")
        capture.expect("Preferences saved.")
        assert json.loads(capture.preferences.read_bytes())["language"] == "en"
        capture.send(b"\x1b")
        capture.expect("Start training")
        capture.send(b"\r")
        capture.expect("Unix first steps")
        capture.expect("Print the current working directory")
        capture.send(b"\x16")
        capture.expect("Paste with your terminal")
        capture.send(b"\x1b")
        capture.expect("My session")
        capture.send(b"g")
        capture.expect("Start training")
        capture.send(b"p")
        capture.expect("Default difficulty")
        capture.send(b"G")
        capture.expect("Language: English")
        capture.send(b"\r")
        capture.expect("Language: Français")
        capture.send(b"s")
        capture.expect("Préférences enregistrées.")
        assert json.loads(capture.preferences.read_bytes())["language"] == "fr"
        saved = capture.preferences.read_bytes()
        capture.send(b"\x1b")
        capture.expect("Commencer")
        capture.send(b"\r")
        capture.expect("Premiers pas Unix")
        capture.expect("Affiche le chemin du répertoire")
        capture.send(b"\x16")
        capture.expect("Colle avec le raccourci")
        capture.send(b"\x1b")
        capture.expect("Ma séance")
        capture.send(b"g")
        capture.expect("Commencer")
        capture.send(b"p")
        capture.expect("Difficulté par défaut")
        capture.send(b"G")
        capture.expect("Langue: Français")
        capture.send(b"\r")
        capture.expect("Langue: English")
        capture.send(b"\x1b")
        capture.expect("Commencer")
        assert capture.preferences.read_bytes() == saved
        # Fail a real save, keeping both the French catalogue and the file intact.
        capture.send(b"p")
        capture.expect("Difficulté par défaut")
        capture.send(b"G")
        capture.expect("Langue: Français")
        capture.send(b"\r")
        capture.expect("Langue: English")
        capture.preferences.chmod(0o400)
        try:
            capture.send(b"s")
            capture.expect("Enregistrement impossible")
            assert capture.preferences.read_bytes() == saved
        finally:
            capture.preferences.chmod(0o600)
        capture.send(b"\x1b")
        capture.expect("Commencer")
        assert capture.progress.read_bytes() == history
        # Enter the dedicated capture after the in-process language changes.
        capture.send(b"\x1b[B\x1b[B\r")
        capture.expect("En attente d’une touche")
        capture.send(b"\x1b")
        capture.expect("Session interrompue.")
        capture.expect("Commencer")
        capture.send(b"\x16")
        capture.send(b"\x1b[B\r")
        capture.expect("/ rechercher")
        capture.send(b"/")
        capture.expect("saisir pour filtrer")
        capture.send(b"\x16")
        capture.expect("Colle avec le raccourci")
        capture.send(b"\x1b")
        capture.expect("/ rechercher")
        capture.send(b"q")
        assert capture.finish() == 0
        assert capture.progress.read_bytes() == history
        assert not capture.clipboard_marker.exists()
    print("OK TUI FR → EN → FR: immediate switch, cancel, failed save, capture and return, unchanged progress")


def check_french_training(binary):
    with session(binary, language="fr", chapter_id="00-premiers-pas") as capture:
        capture.expect("Exercice 1/6")
        capture.send(b"pwd\r", raw=False)
        capture.expect("Correct.")
        capture.expect("Explication")
        capture.expect("Exercice 2/6")
        capture.send(b"\x1b\r", raw=False)
        capture.expect("Session interrompue.")
        capture.expect("Bonnes réponses : 1/1")
        assert capture.finish() == 0
        capture.assert_score(1, 1)
    print("OK FR text session: localized interface, original corpus, saved answer")


def run_checks(binary):
    check_cli_localization(binary)
    check_tui_language_changes(binary)
    check_french_training(binary)
    check_text_escape(binary)
    check_signals(binary)
    check_escape_and_labels(binary)
    check_horizontal_arrows(binary)
    check_mixed_session(binary)
    check_short_mixed_visit(binary)
    check_tui_return(binary)
    check_tui_full_count(binary)
    check_clipboard_processes(binary)
    check_capture_paste(binary)
    check_tui_terminal_paste(binary)
    check_guarded_tui_input(binary)
    check_guarded_text_input(binary)


if __name__ == "__main__":
    run_checks(str(Path(sys.argv[1]).resolve()))

#!/usr/bin/env python3
"""Native CLI on all targets; real child PTY on POSIX, not a GUI emulator."""
import errno
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import tempfile

binary = str(Path(sys.argv[1]).resolve())
out = Path(sys.argv[2]).resolve()
out.mkdir(parents=True, exist_ok=True)
report = {"host": platform.platform(), "machine": platform.machine(),
          "binary": Path(binary).name, "cli": {}, "pty": []}
csi = re.compile(rb"\x1b\[[0-?]*[ -/]*[@-~]")
osc = re.compile(rb"\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)")


def plain(raw):
    return csi.sub(b"", osc.sub(b"", raw)).decode("utf-8", "replace")


def cli(label, args, expected_code, required):
    result = subprocess.run([binary, "-no-save", *args], capture_output=True,
                            timeout=20)
    text = (result.stdout + result.stderr).decode("utf-8", "replace")
    (out / f"{label}.txt").write_text(text, encoding="utf-8")
    if result.returncode != expected_code or any(s not in text for s in required):
        raise RuntimeError(f"{label}: code={result.returncode}, output={text!r}")
    report["cli"][label] = "pass"


def posix_session(theme, symbols):
    import fcntl
    import pty
    import select
    import signal
    import struct
    import termios
    import time

    label = f"{theme}-{symbols}"
    env = dict(os.environ, TERM="xterm-256color", COLORTERM="truecolor",
               LANG="en_US.UTF-8", COLUMNS="120", LINES="40")
    for key in ("CI", "NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE"):
        env.pop(key, None)
    pid, fd = pty.fork()
    if pid == 0:
        fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 120, 0, 0))
        os.execve(binary, [binary, "-no-save", "-seed", "42", "-manual",
                           "-theme", theme, "-symbols", symbols,
                           "-background", "dark"], env)
    transcript = bytearray()
    reaped = False

    def read_one(timeout):
        if not select.select([fd], [], [], timeout)[0]:
            return b""
        try:
            data = os.read(fd, 65536)
        except OSError as exc:
            if exc.errno == errno.EIO:
                return b""
            raise
        transcript.extend(data)
        for code, rgb in ((11, b"1111/1414/1616"), (10, b"dddd/dddd/dddd")):
            query = b"\x1b]" + str(code).encode() + b";?"
            if query in data:
                os.write(fd, b"\x1b]" + str(code).encode() + b";rgb:" + rgb + b"\x1b\\")
        return data

    def screen(name, marker, key=None, size=None):
        data = bytearray()
        if size:
            width, height = size
            fcntl.ioctl(fd, termios.TIOCSWINSZ,
                        struct.pack("HHHH", height, width, 0, 0))
        if key:
            os.write(fd, key)
        deadline = time.monotonic() + 12
        while time.monotonic() < deadline:
            data.extend(read_one(0.15))
            if marker in plain(data):
                until = time.monotonic() + 0.3
                while time.monotonic() < until:
                    data.extend(read_one(0.05))
                (out / f"{label}-{name}.txt").write_text(plain(data), encoding="utf-8")
                print(f"{label}/{name}: PASS", flush=True)
                return
        raise RuntimeError(f"{label}/{name}: missing {marker!r}: {plain(data)[-1500:]!r}")

    try:
        initial = "Классика" if theme == "classic" else "Тёмное фэнтези"
        other = "Тёмное фэнтези" if theme == "classic" else "Классика"
        screen("menu", "[V] Тема: " + initial)
        screen("toggle-theme", "[V] Тема: " + other, b"v")
        screen("restore-theme", "[V] Тема: " + initial, b"v")
        screen("english", "[Enter/Space] Embark", b"l")
        screen("belarusian", "[Enter/Прабел]", b"l")
        screen("russian", "[Enter/Пробел]", b"l")
        screen("dungeon", "РАЗВЕДКА ТЕРРИТОРИИ", b"\r")
        screen("undersized", "Окно слишком маленькое", size=(39, 23))
        screen("restored", "РАЗВЕДКА ТЕРРИТОРИИ", size=(120, 40))
        screen("character", "ПЕРСОНАЖИ [P]", b"h")
        screen("back", "РАЗВЕДКА ТЕРРИТОРИИ", b"\x1b")
        os.write(fd, b"q")
        deadline = time.monotonic() + 10
        while time.monotonic() < deadline:
            read_one(0.1)
            done, status = os.waitpid(pid, os.WNOHANG)
            if done:
                reaped = True
                if os.waitstatus_to_exitcode(status) != 0:
                    raise RuntimeError(f"{label}: exit status {status}")
                break
        if not reaped:
            raise RuntimeError(f"{label}: quit did not exit")
        if b"\x1b[" not in transcript:
            raise RuntimeError(f"{label}: missing terminal escape sequences")
        report["pty"].append({"theme": theme, "symbols": symbols, "result": "pass"})
    finally:
        (out / f"{label}-session.ansi").write_bytes(transcript)
        os.close(fd)
        if not reaped:
            try:
                os.kill(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            os.waitpid(pid, 0)


try:
    cli("version", ["-version"], 0, ["dccag v0.0.0-ci"])
    cli("help", ["-h"], 0, ["-seed", "-no-save", "-theme", "-symbols", "-background"])
    cli("invalid-theme", ["-theme", "invalid"], 2, ["invalid -theme"])
    cli("invalid-background", ["-background", "invalid"], 2, ["background"])
    if os.name == "posix":
        for theme, symbols in (("classic", "unicode"), ("dark-fantasy", "ascii")):
            posix_session(theme, symbols)
    else:
        report["interactive"] = "not run: Windows ConPTY/console interaction requires separate test"
    report["status"] = "pass"
except Exception as exc:
    report["status"] = "failure"
    report["error"] = str(exc)
    raise
finally:
    (out / "native-report.json").write_text(json.dumps(report, ensure_ascii=False, indent=2),
                                            encoding="utf-8")

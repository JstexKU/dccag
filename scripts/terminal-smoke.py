#!/usr/bin/env python3
"""Linux-only smoke of the built executable, not a terminal emulator."""
import errno
import fcntl
import os
from pathlib import Path
import pty
import re
import select
import signal
import struct
import sys
import termios
import time
import unicodedata

binary = str(Path(sys.argv[1]).resolve())
out = Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
csi = re.compile(rb"\x1b\[[0-?]*[ -/]*[@-~]")
osc = re.compile(rb"\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)")


def plain(raw):
    return csi.sub(b"", osc.sub(b"", raw)).decode("utf-8", "replace")


def run(theme, symbols):
    label = f"{theme}-{symbols}"
    env = dict(os.environ, TERM="xterm-256color", COLORTERM="truecolor",
               LANG="C.UTF-8", COLUMNS="120", LINES="40")
    # termenv v0.16.0's isTTY explicitly returns false when CI is set,
    # even for a real PTY. Isolate only the child terminal environment.
    # Keep strict RGB validation rather than forcing a lower color profile.
    for name in ("CI", "NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE"):
        env.pop(name, None)
    pid, fd = pty.fork()
    if pid == 0:
        fcntl.ioctl(0, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 120, 0, 0))
        os.execve(binary, [binary, "-no-save", "-seed", "42", "-manual",
                           "-theme", theme, "-symbols", symbols], env)
    transcript = bytearray()
    collected = bytearray()
    waited = False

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
        collected.extend(data)
        # Reply to the common terminal background/foreground probes.
        for code, rgb in ((11, b"1111/1414/1616"), (10, b"dddd/dddd/dddd")):
            query = b"\x1b]" + str(code).encode() + b";?"
            if query in data:
                os.write(fd, b"\x1b]" + str(code).encode() + b";rgb:" + rgb + b"\x1b\\")
        return data

    def screen(name, marker, key=None, size=None):
        collected.clear()
        if size is not None:
            width, height = size
            fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", height, width, 0, 0))
        if key is not None:
            os.write(fd, key)
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            read_one(0.15)
            if marker in plain(collected):
                # Collect the remainder of the frame after the marker.
                until = time.monotonic() + 0.25
                while time.monotonic() < until:
                    read_one(0.05)
                raw = bytes(collected)
                (out / f"{label}-{name}.ansi").write_bytes(raw)
                visible = plain(raw)
                if symbols == "ascii" and name in ("creator", "dungeon", "character", "armory", "codex", "library", "tactics", "stats"):
                    invalid = sorted({c for c in visible if ord(c) > 127 and (unicodedata.category(c)[0] in "SP" or c in "\ufe0f\ufe0e")})
                    if invalid:
                        raise RuntimeError(f"{label}/{name}: unexpected graphics {invalid!r}")
                (out / f"{label}-{name}.txt").write_text(visible, encoding="utf-8")
                print(f"{label}/{name}: {len(raw)} bytes, marker={marker!r}", flush=True)
                # Print a bounded excerpt of actual output to Actions logs.
                lines = [s.strip() for s in visible.replace("\r", "\n").splitlines()
                         if marker in s]
                print(lines[0][:200], flush=True)
                return raw
        raise RuntimeError(f"{label}/{name}: expected {marker!r}; got {plain(collected)[-1000:]!r}")

    try:
        initial = "Классика" if theme == "classic" else "Тёмное фэнтези"
        other = "Тёмное фэнтези" if theme == "classic" else "Классика"
        screen("menu", "[V] Тема: " + initial)
        screen("menu-minimum", "[Enter/Пробел]", size=(40, 24))
        screen("menu-speed", "230 мс/тик", b"+")
        screen("menu-speed-preset", "280 мс/тик", b"1")
        screen("menu-mode-auto", "Автоигра", b"m")
        screen("menu-mode-manual", "Ручное управление", b"m")
        screen("menu-lang-en", "[Enter/Space] Embark", b"l")
        screen("menu-lang-be", "[Enter/Прабел]", b"l")
        screen("menu-lang-ru", "[Enter/Пробел]", b"l")
        screen("menu-medium", "[Enter/Пробел]", size=(66, 24))
        screen("menu-wide", "[Enter/Пробел]", size=(120, 40))
        screen("toggle", "[V] Тема: " + other, b"v")
        screen("restore", "[V] Тема: " + initial, b"v")
        symbol_name = "Unicode" if symbols == "unicode" else "ASCII"
        other_symbol = "ASCII" if symbols == "unicode" else "Unicode"
        screen("symbol-toggle", "[U] Символы: " + other_symbol, b"u")
        screen("symbol-restore", "[U] Символы: " + symbol_name, b"u")
        screen("creator", "СОЗДАНИЕ ОТРЯДА", b"c")
        screen("menu-return", "[V] Тема: " + initial, b"\x1b")
        screen("dungeon", "РАЗВЕДКА ТЕРРИТОРИИ", b"\r")
        screen("resize-minimum", "[Q]", size=(40, 24))
        screen("resize-too-small", "Окно слишком маленькое", size=(39, 23))
        screen("resize-portrait", "ХРОНИКИ ЭКСПЕДИЦИИ", size=(60, 80))
        screen("resize-restored", "[Q]", size=(120, 40))
        for name, key, marker in (
            ("character", b"h", "ПЕРСОНАЖИ [P]"),
            ("armory", b"e", "АРСЕНАЛ ОТРЯДА"),
            ("codex", b"i", "КОДЕКС ЗНАНИЙ"),
            ("library", b"b", "БИБЛИОТЕКА СТОЛИЦЫ"),
            ("tactics", b"t", "ТАКТИКА АВТОПИЛОТА"),
            ("stats", b"s", "ЭКИПИРОВКА, НАСЛЕДИЕ"),
        ):
            screen(name, marker, key)
            screen(name + "-return", "РАЗВЕДКА ТЕРРИТОРИИ", b"\x1b")
        # Seed 42 reaches the first pack seven cells east of the entrance.
        for _ in range(6):
            os.write(fd, b"\x1b[C")
            read_one(0.05)
        screen("combat", "Ваш ход", b"\x1b[C")
        overview = screen("combat-overview", "Очередь:", b"o")
        target = re.search(r"(?:▶|>)E(\d+)", plain(overview))
        if target is None:
            raise RuntimeError(f"{label}: overview has no selected enemy")
        resized = screen("combat-minimum", "Очередь:", size=(40, 24))
        if not re.search(r"(?:▶|>)E" + target.group(1) + r"\b", plain(resized)):
            raise RuntimeError(f"{label}: selected enemy changed during resize")
        numbers = re.findall(r"(?m)^ *(?:(?:▶|>))?E(\d+) ", plain(resized))
        if target.group(1) not in numbers or len(numbers) < 2:
            raise RuntimeError(f"{label}: incomplete overview at minimum size")
        next_number = numbers[(numbers.index(target.group(1)) + 1) % len(numbers)]
        target_mark = ">" if symbols == "ascii" else "▶"
        switched = screen("combat-switch-target", target_mark + "E" + next_number, b"\x1b[C")
        new_target = re.search(r"(?:▶|>)E(\d+)", plain(switched))
        if new_target is None or new_target.group(1) == target.group(1):
            raise RuntimeError(f"{label}: target did not change")
        guard = screen("combat-guard", "Последнее действие", b"d")
        if "защитную" not in plain(guard):
            raise RuntimeError(f"{label}: guard action missing from the overview")
        screen("combat-auto", "Автобой", b"m")
        screen("journal-open", "[G/Esc]", b"g")
        history = screen("journal-history", "[End]", b"\x1b[H")
        counts = re.findall(r"\+(\d+) \[End\]", plain(history))
        if not counts:
            raise RuntimeError(f"{label}: reading position has no newer-event count")
        count = max(map(int, counts))
        collected.clear()
        deadline = time.monotonic() + 3
        while time.monotonic() < deadline:
            read_one(0.1)
            newer = re.findall(r"\+(\d+) \[End\]", plain(collected))
            if any(int(value) > count for value in newer):
                break
        else:
            raise RuntimeError(f"{label}: new combat events did not update the history count")
        latest = screen("journal-latest", "[G/Esc]", b"\x1b[F")
        headings = [line for line in plain(latest).splitlines() if "[G/Esc]" in line and "ХРОНИКИ" in line]
        if not headings or "[End]" in headings[-1]:
            raise RuntimeError(f"{label}: End did not resume the latest journal")
        os.write(fd, b"q")
        deadline = time.monotonic() + 8
        while time.monotonic() < deadline:
            read_one(0.1)
            done, status = os.waitpid(pid, os.WNOHANG)
            if done:
                waited = True
                if os.waitstatus_to_exitcode(status) != 0:
                    raise RuntimeError(f"{theme}: binary exited with {status}")
                break
        if not waited:
            raise RuntimeError(f"{theme}: quit did not exit")
        if b"\x1b[" not in transcript:
            raise RuntimeError(f"{theme}: missing terminal escapes")
        if theme == "dark-fantasy" and not re.search(rb"\x1b\[[0-9;]*38;2;", transcript):
            raise RuntimeError("dark-fantasy: no RGB foreground sequences captured")
    finally:
        (out / f"{label}-session.ansi").write_bytes(transcript)
        os.close(fd)
        if not waited:
            try:
                os.kill(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            os.waitpid(pid, 0)


for selected in ("classic", "dark-fantasy"):
    for symbols in ("unicode", "ascii"):
        run(selected, symbols)
print("All four executable sessions passed.")

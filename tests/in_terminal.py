"""Runs a command in a terminal of its own, and leaves once a text appears.

Usage: in_terminal.py <text> <command> [arguments...]
"""

import fcntl
import os
import pty
import select
import signal
import struct
import sys
import termios
import time

TIME_LIMIT = 60
PAUSE = 0.5
CTRL_C = b"\x03"

expected, command = sys.argv[1].encode(), sys.argv[2:]
process, terminal = pty.fork()
if process == 0:
    os.environ.update(TERM="xterm-256color", ELO_MOTION="off")
    os.execvp(command[0], command)

fcntl.ioctl(terminal, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 120, 0, 0))
shown, found, started = b"", False, time.monotonic()
while time.monotonic() - started < TIME_LIMIT:
    if not select.select([terminal], [], [], PAUSE)[0]:
        continue
    # A terminal without programs is an error on Linux, and has nothing to read on macOS.
    try:
        output = os.read(terminal, 65536)
    except OSError:
        break
    if not output:
        break
    shown += output
    if not found and expected in shown:
        found = True
        os.write(terminal, CTRL_C)

else:
    os.kill(process, signal.SIGKILL)
    sys.stderr.buffer.write(shown[-2000:])
    sys.exit("the command ignored Ctrl+C" if found else "the text did not appear")

if not found:
    sys.stderr.buffer.write(shown[-2000:])
    sys.exit("the text did not appear")
ending = os.waitstatus_to_exitcode(os.waitpid(process, 0)[1])
# A command whose last words are the text may be ending when Ctrl+C arrives, and dies of it.
sys.exit(0 if ending in (-signal.SIGINT, 128 + signal.SIGINT) else ending)

#!/usr/bin/env python3
"""Offline stand-in for the API of Feed The Beast, for tests of any Elo executable.

Usage: fake_ftb.py <address-file> <files-directory>

Writes the address it listens on to the first file. The directory has a folder for each
version of its only modpack, such as 1.0/mods/example.jar.
"""

import hashlib
import json
import re
import sys
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from urllib.parse import unquote, urlsplit

from fake_modrinth import Server

FILES = Path(sys.argv[2])
VERSIONS = {"11": "1.0", "12": "2.0"}
TARGETS = [
    {"type": "game", "name": "minecraft", "version": "1.21.1"},
    {"type": "modloader", "name": "neoforge", "version": "21.1.2"},
]


def pack() -> dict:
    versions = [
        {"id": int(version), "name": name, "type": "release", "released": int(version), "targets": TARGETS}
        for version, name in VERSIONS.items()
    ]
    return {"id": 125, "name": "Fixture Evolution", "slug": "fixture-evolution", "installs": 42, "versions": versions}


def described(address: str, file: Path) -> dict:
    content = file.read_bytes()
    relative = file.relative_to(FILES)
    return {
        "path": "./" + "/".join(relative.parts[1:-1]),
        "name": file.name,
        "url": "https://edge.forgecdn.net/needs-a-key",
        "mirrors": [f"{address}/files/{relative.as_posix()}"],
        "size": len(content),
        "hashes": {"sha512": hashlib.sha512(content).hexdigest()},
        "serveronly": file.name.startswith("server"),
    }


def answer(address: str, endpoint: str) -> dict | None:
    if endpoint in ("125", "fixture-evolution"):
        return pack()
    if re.fullmatch(r"(popular|search|updated)/.*|all", endpoint):
        return {"packs": [125]}
    version = re.fullmatch(r"125/(\d+)(/changelog)?", endpoint)
    if version is None or version[1] not in VERSIONS:
        return None
    if version[2]:
        return {"content": f"What is new in {VERSIONS[version[1]]}"}
    files = sorted(file for file in (FILES / VERSIONS[version[1]]).rglob("*") if file.is_file())
    return {"targets": TARGETS, "files": [described(address, file) for file in files]}


class Handler(BaseHTTPRequestHandler):
    def do_GET(self) -> None:
        path = unquote(urlsplit(self.path).path)
        if path.startswith("/files/"):
            self.reply((FILES / path.removeprefix("/files/")).read_bytes())
            return
        found = answer(f"http://{self.headers['Host']}", path.removeprefix("/public/modpack/"))
        self.reply(json.dumps(found).encode(), 200 if found else 404)

    def reply(self, content: bytes, status: int = 200) -> None:
        self.send_response(status)
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    def log_message(self, *_: object) -> None:
        """Keeps the output of the tests clean."""


def main() -> None:
    server = Server(("127.0.0.1", 0), Handler)
    ready = Path(sys.argv[1])
    unfinished = ready.with_suffix(".tmp")
    unfinished.write_text(f"http://127.0.0.1:{server.server_port}", encoding="utf-8")
    unfinished.rename(ready)
    server.serve_forever()


if __name__ == "__main__":
    main()

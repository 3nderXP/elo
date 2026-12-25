#!/usr/bin/env python3
"""Offline stand-in for the Modrinth API, for tests of any Elo executable.

Usage: fake_modrinth.py <address-file> <request-log> [<files-directory>]

Writes the address it listens on to the first file, and every request, decoded, to
the second one. The directory has the files of /data/. Its fixture.mrpack is the only
release of a modpack, with the hash in fixture.mrpack.sha512.
"""

import hashlib
import json
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from socketserver import TCPServer
from urllib.parse import parse_qs, unquote_plus, urlsplit

CONTENT = b"fixture addon\n"

PROJECTS = {
    "sodium01": ("sodium", "Sodium", "mod"),
    "fabric01": ("fabric-api", "Fabric API", "mod"),
    "second01": ("second", "Second Mod", "mod"),
    "broken01": ("broken", "Broken Mod", "mod"),
    "shader01": ("psx-core", "PSX-Core Shader", "shader"),
    "pack01": ("fixture-pack", "Fixture Pack", "modpack"),
}

# Release: project, number, file, supported Minecraft versions (none means any),
# required projects.
RELEASES = {
    "sodiumver": ("sodium01", "1.0", "sodium.jar", ["1.21.1"], ["fabric01"]),
    "sodiumver-new": ("sodium01", "1.1", "sodium-new.jar", ["1.21.2"], ["fabric01"]),
    "fabver": ("fabric01", "2.0", "fabric-api.jar", ["1.21.1"], []),
    "fabver-new": ("fabric01", "2.1", "fabric-api-new.jar", ["1.21.2"], []),
    "secondver": ("second01", "1.0", "second.jar", [], ["fabric01"]),
    "brokenver": ("broken01", "1.0", "broken.jar", [], ["fabric01"]),
    "shaderver": ("shader01", "0.1.6", "psx-core.zip", [], []),
}


def project(identifier: str) -> dict | None:
    for project_id, (slug, title, kind) in PROJECTS.items():
        if identifier in (project_id, slug):
            return {"id": project_id, "slug": slug, "title": title, "project_type": kind}
    return None


def release(address: str, release_id: str) -> dict | None:
    if release_id not in RELEASES:
        return None
    project_id, number, filename, _, needed = RELEASES[release_id]
    content = b"something else" if release_id == "brokenver" else CONTENT
    return {
        "id": release_id,
        "project_id": project_id,
        "version_number": number,
        "loaders": ["iris", "optifine"] if project_id == "shader01" else ["fabric"],
        "files": [
            {
                "url": f"{address}/files/{filename}",
                "filename": filename,
                "primary": True,
                "hashes": {"sha512": hashlib.sha512(content).hexdigest()},
            }
        ],
        "dependencies": [
            {"project_id": other, "version_id": None, "dependency_type": "required"} for other in needed
        ],
    }


def modpack_release(address: str) -> dict:
    return {
        "id": "packver",
        "project_id": "pack01",
        "version_number": "1.0.0",
        "loaders": ["fabric"],
        "files": [
            {
                "url": f"{address}/data/pack01/versions/packver/fixture.mrpack",
                "filename": "fixture.mrpack",
                "primary": True,
                "hashes": {"sha512": stored("fixture.mrpack.sha512").decode().strip()},
            }
        ],
        "dependencies": [],
    }


def stored(filename: str) -> bytes | None:
    path = Path(sys.argv[3]) / filename
    return path.read_bytes() if path.is_file() else None


def compatible(address: str, project_id: str, versions: list[str]) -> list[dict]:
    return [
        release(address, release_id)
        for release_id, (owner, _, _, supported, _) in RELEASES.items()
        if owner == project_id and (not supported or not versions or set(supported) & set(versions))
    ]


def search(query: str) -> dict:
    if query == "no-results":
        return {"hits": [], "total_hits": 0}
    slug, title, kind = PROJECTS["sodium01"]
    hit = {"project_id": "sodium01", "slug": slug, "title": title, "project_type": kind, "downloads": 42}
    return {"hits": [hit], "total_hits": 201}


class Handler(BaseHTTPRequestHandler):
    def do_GET(self) -> None:
        with Path(sys.argv[2]).open("a", encoding="utf-8") as log:
            log.write(unquote_plus(self.path) + "\n")
        if self.path.startswith("/files/"):
            self.reply(CONTENT)
            return
        if self.path.startswith("/data/"):
            content = stored(self.path.rsplit("/", 1)[1])
            self.reply(content or b"", 404 if content is None else 200)
            return
        answer = self.answer()
        self.reply(json.dumps(answer).encode(), 404 if answer is None else 200)

    def answer(self) -> dict | list | None:
        address = f"http://{self.headers['Host']}"
        url = urlsplit(self.path)
        values = {name: found[0] for name, found in parse_qs(url.query).items()}
        match url.path.strip("/").split("/"):
            case ["search"]:
                return search(values["query"])
            case ["project", identifier]:
                return project(identifier)
            case ["project", "pack01", "version"]:
                return [modpack_release(address)]
            case ["project", identifier, "version"]:
                if project(identifier) is None:
                    return None
                return compatible(address, identifier, json.loads(values.get("game_versions", "[]")))
            case ["version", release_id]:
                return release(address, release_id)
            case ["versions"]:
                found = (release(address, release_id) for release_id in json.loads(values["ids"]))
                return [each for each in found if each]
        return None

    def reply(self, content: bytes, status: int = 200) -> None:
        self.send_response(status)
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    def log_message(self, *_: object) -> None:
        """Keeps the output of the tests clean."""


class Server(ThreadingHTTPServer):
    def server_bind(self) -> None:
        """Skips the search for the name of the host, which can take many seconds on macOS."""
        TCPServer.server_bind(self)
        self.server_name, self.server_port = self.server_address[:2]


def main() -> None:
    server = Server(("127.0.0.1", 0), Handler)
    ready = Path(sys.argv[1])
    unfinished = ready.with_suffix(".tmp")
    unfinished.write_text(f"http://127.0.0.1:{server.server_port}", encoding="utf-8")
    unfinished.rename(ready)
    server.serve_forever()


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Offline stand-in for the Modrinth API, for tests of any Elo executable.

Usage: fake_modrinth.py <address-file> <request-log> [<files-directory>]

Writes the address it listens on to the first file, and every request, decoded, to
the second one. The directory has the files of /data/. Its fixture.mrpack is a release
of a modpack, with the hash in fixture.mrpack.sha512. A fixture-2.mrpack beside it is
the next one.
"""

import hashlib
import io
import json
import re
import sys
import zipfile
from dataclasses import dataclass, field
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from socketserver import TCPServer
from urllib.parse import parse_qs, unquote_plus, urlsplit

PROJECTS = {
    "sodium01": ("sodium", "Sodium", "mod"),
    "fabric01": ("fabric-api", "Fabric API", "mod"),
    "second01": ("second", "Second Mod", "mod"),
    "broken01": ("broken", "Broken Mod", "mod"),
    "minimap1": ("minimap", "Minimap", "mod"),
    "addition": ("addition", "Minimap Addition", "mod"),
    "shader01": ("psx-core", "PSX-Core Shader", "shader"),
    "pack01": ("fixture-pack", "Fixture Pack", "modpack"),
}


@dataclass
class Release:
    project: str
    number: str
    filename: str
    # Without any, it is for every version of Minecraft.
    games: list[str] = field(default_factory=list)
    requires: list[str] = field(default_factory=list)
    # What the file itself asks for, which the provider does not know.
    depends: dict[str, str] = field(default_factory=dict)
    channel: str = "release"

    def content(self) -> bytes:
        slug, title, kind = PROJECTS[self.project]
        if kind != "mod":
            return f"{title} {self.number}\n".encode()
        about = {"schemaVersion": 1, "id": slug, "version": self.number, "name": title, "depends": self.depends}
        file = io.BytesIO()
        with zipfile.ZipFile(file, "w") as archive:
            # A fixed date gives the same hash every time.
            archive.writestr(zipfile.ZipInfo("fabric.mod.json"), json.dumps(about))
        return file.getvalue()


# The newest release of each project comes first.
RELEASES = {
    "sodiumver-new": Release("sodium01", "1.1", "sodium-new.jar", ["1.21.2"], ["fabric01"]),
    "sodiumver": Release("sodium01", "1.0", "sodium.jar", ["1.21.1"], ["fabric01"]),
    "fabver-new": Release("fabric01", "2.1", "fabric-api-new.jar", ["1.21.2"]),
    "fabver": Release("fabric01", "2.0", "fabric-api.jar", ["1.21.1"]),
    "secondver": Release("second01", "1.0", "second.jar", [], ["fabric01"]),
    "brokenver": Release("broken01", "1.0", "broken.jar", [], ["fabric01"]),
    "minimapver-beta": Release("minimap1", "3.0", "minimap-3.0.jar", channel="beta"),
    "minimapver-2": Release("minimap1", "2.0", "minimap-2.0.jar"),
    "minimapver-1": Release("minimap1", "1.0", "minimap-1.0.jar"),
    "additionver": Release("addition", "1.0", "addition.jar", [], ["minimap1"], {"minimap": "<2"}),
    "shaderver": Release("shader01", "0.1.6", "psx-core.zip"),
}


def project(identifier: str) -> dict | None:
    for project_id, (slug, title, kind) in PROJECTS.items():
        if identifier in (project_id, slug):
            return {"id": project_id, "slug": slug, "title": title, "project_type": kind}
    return None


def release(address: str, release_id: str) -> dict | None:
    if release_id in PACKS:
        return modpack_release(address, release_id)
    if release_id not in RELEASES:
        return None
    found = RELEASES[release_id]
    content = found.content()
    promised = b"something else" if release_id == "brokenver" else content
    age = list(RELEASES).index(release_id)
    return {
        "id": release_id,
        "project_id": found.project,
        "version_number": found.number,
        "version_type": found.channel,
        "date_published": f"2026-01-{28 - age:02}T00:00:00Z",
        "changelog": f"What is new in {found.number}",
        "game_versions": found.games,
        "loaders": ["iris", "optifine"] if found.project == "shader01" else ["fabric"],
        "files": [
            {
                "url": f"{address}/files/{found.filename}",
                "filename": found.filename,
                "primary": True,
                "size": len(content),
                "hashes": {"sha512": hashlib.sha512(promised).hexdigest()},
            }
        ],
        "dependencies": [
            {"project_id": other, "version_id": None, "dependency_type": "required"} for other in found.requires
        ],
    }


# The newest one comes first.
PACKS = {"packver-2": ("2.0.0", "fixture-2.mrpack"), "packver": ("1.0.0", "fixture.mrpack")}


def modpack_release(address: str, release_id: str) -> dict | None:
    number, filename = PACKS[release_id]
    content, promised = stored(filename), stored(f"{filename}.sha512")
    if content is None or promised is None:
        return None
    return {
        "id": release_id,
        "project_id": "pack01",
        "version_number": number,
        "date_published": f"2026-02-0{number[0]}T00:00:00Z",
        "loaders": ["fabric"],
        "files": [
            {
                "url": f"{address}/data/pack01/versions/{release_id}/{filename}",
                "filename": filename,
                "primary": True,
                "size": len(content),
                "hashes": {"sha512": promised.decode().strip()},
            }
        ],
        "dependencies": [],
    }


def stored(filename: str) -> bytes | None:
    if len(sys.argv) < 4:
        return None
    path = Path(sys.argv[3]) / filename
    return path.read_bytes() if path.is_file() else None


def published(filename: str) -> bytes | None:
    return next((found.content() for found in RELEASES.values() if found.filename == filename), None)


def compatible(address: str, project_id: str, games: list[str]) -> list[dict]:
    return [
        release(address, release_id)
        for release_id, found in RELEASES.items()
        if found.project == project_id and (not found.games or not games or set(found.games) & set(games))
    ]


def identified(address: str, hashes: list[str]) -> dict[str, dict]:
    known = {}
    for release_id, found in RELEASES.items():
        digest = hashlib.sha512(found.content()).hexdigest()
        if digest in hashes:
            known[digest] = release(address, release_id)
    return known


def newest(address: str, asked: dict) -> dict[str, dict]:
    answers = {}
    for digest, installed in identified(address, asked["hashes"]).items():
        for candidate in compatible(address, installed["project_id"], asked.get("game_versions", [])):
            if candidate["version_type"] in asked.get("version_types", ["release"]):
                answers[digest] = candidate
                break
    return answers


def search(query: str) -> dict:
    if query == "no-results":
        return {"hits": [], "total_hits": 0}
    slug, title, kind = PROJECTS["sodium01"]
    hit = {"project_id": "sodium01", "slug": slug, "title": title, "project_type": kind, "downloads": 42}
    return {"hits": [hit], "total_hits": 201}


class Handler(BaseHTTPRequestHandler):
    def do_GET(self) -> None:
        self.write_down()
        filename = self.path.rsplit("/", 1)[1]
        if self.path.startswith("/files/"):
            self.reply_with_file(published(filename))
            return
        if self.path.startswith("/data/"):
            self.reply_with_file(stored(filename))
            return
        self.reply_with_json(self.answer())

    def do_POST(self) -> None:
        self.write_down()
        asked = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        match self.path.strip("/"):
            case "version_files":
                self.reply_with_json(identified(self.address(), asked["hashes"]))
            case "version_files/update":
                self.reply_with_json(newest(self.address(), asked))
            case _:
                self.reply_with_json(None)

    def write_down(self) -> None:
        with Path(sys.argv[2]).open("a", encoding="utf-8") as log:
            log.write(unquote_plus(self.path) + "\n")

    def address(self) -> str:
        return f"http://{self.headers['Host']}"

    def answer(self) -> dict | list | None:
        address = self.address()
        url = urlsplit(self.path)
        values = {name: found[0] for name, found in parse_qs(url.query).items()}
        match url.path.strip("/").split("/"):
            case ["search"]:
                return search(values["query"])
            case ["projects"]:
                return present(project(identifier) for identifier in json.loads(values["ids"]))
            case ["project", identifier]:
                return project(identifier)
            case ["project", "pack01", "version"]:
                return present(release(address, release_id) for release_id in PACKS)
            case ["project", identifier, "version"]:
                if project(identifier) is None:
                    return None
                return compatible(address, identifier, json.loads(values.get("game_versions", "[]")))
            case ["version", release_id]:
                return release(address, release_id)
            case ["versions"]:
                return present(release(address, release_id) for release_id in json.loads(values["ids"]))
        return None

    def reply_with_json(self, answer: dict | list | None) -> None:
        self.reply(json.dumps(answer).encode(), 404 if answer is None else 200)

    def reply_with_file(self, content: bytes | None) -> None:
        if content is None:
            self.reply(b"", 404)
            return
        part = re.fullmatch(r"bytes=(\d+)-(\d+)", self.headers.get("Range", ""))
        if part is None:
            self.reply(content)
            return
        first, last = (int(number) for number in part.groups())
        self.reply(content[first : last + 1], 206)

    def reply(self, content: bytes, status: int = 200) -> None:
        self.send_response(status)
        self.send_header("Content-Length", str(len(content)))
        self.end_headers()
        self.wfile.write(content)

    def log_message(self, *_: object) -> None:
        """Keeps the output of the tests clean."""


def present(found) -> list[dict]:
    return [each for each in found if each]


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

#!/usr/bin/env python3
"""Write the wall of contributors into the page, with their pictures.

Who wrote code, opened a pull request, or opened an issue is on the wall. The list and the
pictures are made before the publication, so the page asks nothing of GitHub for them.
Needs Pillow. GH_TOKEN raises the limit of requests, but is optional:

    python3 scripts/gen-contributors.py
"""
import html
import io
import json
import os
import pathlib
import re
import sys
import urllib.request

from PIL import Image

ROOT = pathlib.Path(__file__).resolve().parents[1]
HTML = ROOT / "site" / "index.html"
PICTURES = ROOT / "site" / "assets" / "img" / "people"
API = "https://api.github.com/repos/3nderXP/elo"
SLOT = re.compile(r"(<!-- people:start -->\n).*?( *<!-- people:end -->)", re.DOTALL)

# The page shows each picture at twice this size, so the pixels look like the ones of the game.
SIDE = 40

# GitHub says that these accounts are of users, not of bots.
LANGUAGE_MODELS = {
    "chatgpt-codex-connector", "claude", "codex", "copilot", "copilot-swe-agent", "cursoragent",
    "devin-ai-integration", "gemini-code-assist", "google-labs-jules", "openai-codex", "sweep-ai",
}

# Who asks to leave the wall goes here.
LEFT_OUT = set()

PERSON = """        <li data-person><a class="portrait" href="https://github.com/{login}" target="_blank" rel="noopener"><img src="assets/img/people/{file}" width="80" height="80" alt="" loading="lazy"><span class="portrait__name">{login}</span></a></li>
"""


def fetch(address):
    headers = {"User-Agent": "site-build", "Accept": "application/vnd.github+json"}
    if address.startswith(API) and os.environ.get("GH_TOKEN"):
        headers["Authorization"] = "Bearer " + os.environ["GH_TOKEN"]
    with urllib.request.urlopen(urllib.request.Request(address, headers=headers), timeout=30) as answer:
        return answer.read()


def pages(path):
    number = 1
    while found := json.loads(fetch(f"{API}/{path}per_page=100&page={number}")):
        yield from found
        number += 1


def is_person(account):
    login = account["login"].lower()
    return account["type"] == "User" and not login.endswith("[bot]") and login not in LANGUAGE_MODELS | LEFT_OUT


def find_people():
    """Issues that GitHub returns include the pull requests. The label "invalid" marks spam."""
    accounts = list(pages("contributors?"))
    for issue in pages("issues?state=all&"):
        if issue["user"] and "invalid" not in {label["name"] for label in issue["labels"]}:
            accounts.append(issue["user"])
    people = {account["login"]: account for account in accounts if is_person(account)}
    return sorted(people.values(), key=lambda account: account["login"].lower())


def draw(account):
    picture = Image.open(io.BytesIO(fetch(f"{account['avatar_url']}&s={SIDE * 4}"))).convert("RGB")
    path = PICTURES / f"{account['login'].lower()}.png"
    picture.resize((SIDE, SIDE), Image.Resampling.BOX).quantize(64).save(path, optimize=True)
    return path


def main():
    people = find_people()
    PICTURES.mkdir(parents=True, exist_ok=True)
    pictures = {draw(account) for account in people}
    for old in set(PICTURES.glob("*.png")) - pictures:
        old.unlink()

    rows = "".join(
        PERSON.format(login=html.escape(account["login"]), file=html.escape(account["login"].lower()) + ".png")
        for account in people
    )
    page, written = SLOT.subn(lambda slot: slot[1] + rows + slot[2], HTML.read_text())
    if written != 1:
        sys.exit("the page needs one pair of people:start and people:end marks")
    HTML.write_text(page)
    print(f"{len(people)} on the wall: " + ", ".join(account["login"] for account in people))


if __name__ == "__main__":
    main()

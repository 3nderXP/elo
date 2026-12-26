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
from collections import Counter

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

# Who made Elo has a frame of their own. After that, the ones who helped the most have a special
# one: this many people at most, with at least this many commits and solved issues.
CREATOR = "3nderXP"
CHAMPIONS, LEAST = 3, 2

PERSON = """        <li data-person><a class="portrait{kind}" href="https://github.com/{login}" target="_blank" rel="noopener"><img src="assets/img/people/{file}" width="80" height="80" alt="" loading="lazy">{frame}<span class="portrait__name">{login}{role}</span></a></li>
"""
FRAME = '<span class="portrait__frame" aria-hidden="true"></span>'
ROLE = ' <span class="portrait__role" data-i18n="{key}">{text}</span>'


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
    """Everyone, and how many commits and solved issues each one has.

    Issues that GitHub returns include the pull requests. The label "invalid" marks spam.
    """
    accounts, accepted = {}, Counter()
    for account in pages("contributors?"):
        accounts[account["login"]] = account
        accepted[account["login"]] += account["contributions"]
    for issue in pages("issues?state=all&"):
        author = issue["user"]
        if not author or "invalid" in {label["name"] for label in issue["labels"]}:
            continue
        accounts.setdefault(author["login"], author)
        # The commits of a pull request already count.
        if issue["state_reason"] == "completed" and "pull_request" not in issue:
            accepted[author["login"]] += 1
    people = filter(is_person, accounts.values())
    return sorted(people, key=lambda account: account["login"].lower()), accepted


def find_champions(people, accepted):
    logins = [account["login"] for account in people]
    helped = [login for login in logins if login != CREATOR and accepted[login] >= LEAST]
    return sorted(helped, key=lambda login: -accepted[login])[:CHAMPIONS]


def write(account, champions):
    login = account["login"]
    kind = role = frame = ""
    if login == CREATOR:
        kind, role = " portrait--special portrait--synthwave", ROLE.format(key="pe.creator", text="Created Elo")
    elif login in champions:
        kind, role = " portrait--special portrait--champion", ROLE.format(key="pe.champion", text="Top contributor")
    if kind:
        frame = FRAME
    login = html.escape(login)
    return PERSON.format(login=login, file=login.lower() + ".png", kind=kind, frame=frame, role=role)


def draw(account):
    picture = Image.open(io.BytesIO(fetch(f"{account['avatar_url']}&s={SIDE * 4}"))).convert("RGB")
    path = PICTURES / f"{account['login'].lower()}.png"
    picture.resize((SIDE, SIDE), Image.Resampling.BOX).quantize(64).save(path, optimize=True)
    return path


def main():
    people, accepted = find_people()
    champions = find_champions(people, accepted)
    PICTURES.mkdir(parents=True, exist_ok=True)
    pictures = {draw(account) for account in people}
    for old in set(PICTURES.glob("*.png")) - pictures:
        old.unlink()

    rows = "".join(write(account, champions) for account in people)
    page, written = SLOT.subn(lambda slot: slot[1] + rows + slot[2], HTML.read_text())
    if written != 1:
        sys.exit("the page needs one pair of people:start and people:end marks")
    HTML.write_text(page)
    print(f"{len(people)} on the wall: " + ", ".join(account["login"] for account in people))
    print("with a special frame: " + ", ".join([CREATOR, *champions]))


if __name__ == "__main__":
    main()

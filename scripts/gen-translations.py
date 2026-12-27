#!/usr/bin/env python3
"""Write the page of each translation, at an address of its own.

Search engines read one language at each address, and never see the one that JavaScript puts in
place. So each translation is a copy of site/index.html with the words of its catalog. Run it
after any change in the page or in a catalog:

    python3 scripts/gen-translations.py
    python3 scripts/gen-translations.py --check   # only tells if a page is out of date
"""
import html
import json
import pathlib
import re
import sys
from html.parser import HTMLParser

ROOT = pathlib.Path(__file__).resolve().parents[1]
SITE = ROOT / "site"
SOURCE = SITE / "index.html"
SOURCE_LANGUAGE = "en"

# The folder of each translation, which is also its address.
FOLDERS = {"pt-BR": "pt-br"}

CATALOG = re.compile(r"window\.ELO_I18N\[[^\]]+\] = (\{.*\});", re.DOTALL)
VOID = {"br", "hr", "img", "input", "link", "meta", "source"}
NOTICE = "<!-- Written by scripts/gen-translations.py. Change site/index.html or the catalog instead. -->\n"


def read_catalog(language):
    text = (SITE / "assets" / "i18n" / f"{language}.js").read_text()
    return json.loads(CATALOG.search(text)[1])


def set_attribute(tag, name, value):
    return re.sub(rf'(\s{name}=")[^"]*', lambda found: found[1] + html.escape(value), tag, count=1)


class Translator(HTMLParser):
    """Finds what changes in the page, as (start, end, new text)."""

    def __init__(self, page, language):
        super().__init__(convert_charrefs=False)
        self.page = page
        self.language = language
        self.words = read_catalog(language)
        self.changes = []
        self.open = []
        self.lines = [0]
        for line in page.splitlines(keepends=True):
            self.lines.append(self.lines[-1] + len(line))
        self.host = re.search(r'rel="canonical" href="([^"]+)"', page)[1]
        self.address = f"{self.host}{FOLDERS[language]}/"

    def translate(self):
        self.feed(self.page)
        self.close()
        page = self.page
        for start, end, text in sorted(self.changes, reverse=True):
            page = page[:start] + text + page[end:]
        # The words are already in the page.
        page = page.replace(f'<script src="../assets/i18n/{self.language}.js" defer></script>\n', "")
        return page.replace("<!DOCTYPE html>\n", "<!DOCTYPE html>\n" + NOTICE, 1)

    def here(self):
        line, column = self.getpos()
        return self.lines[line - 1] + column

    def handle_starttag(self, name, attributes):
        attributes = dict(attributes)
        start, tag = self.here(), self.get_starttag_text()
        end = start + len(tag)
        if not self.is_inside_translation():
            self.changes.append((start, end, self.change_tag(name, attributes, tag)))
        if name not in VOID:
            self.open.append((name, end, attributes))

    def handle_endtag(self, name):
        opened, start, attributes = self.open.pop()
        if opened != name:
            sys.exit(f"line {self.getpos()[0]}: </{name}> closes <{opened}>")
        if self.is_inside_translation():
            return
        if attributes.get("data-i18n") in self.words:
            self.changes.append((start, self.here(), self.words[attributes["data-i18n"]]))
        elif attributes.get("type") == "application/ld+json":
            self.changes.append((start, self.here(), self.change_data(self.page[start:self.here()])))

    def is_inside_translation(self):
        return any(attributes.get("data-i18n") in self.words for _, _, attributes in self.open)

    def change_tag(self, name, attributes, tag):
        for attribute in ("aria-label", "content"):
            key = attributes.get(f"data-i18n-{attribute}")
            if key in self.words:
                tag = set_attribute(tag, attribute, self.words[key])
        if name == "html":
            return set_attribute(tag, "lang", self.language)
        if attributes.get("rel") == "canonical":
            return set_attribute(tag, "href", self.address)
        if "data-lang" in attributes:
            return self.change_language_link(attributes["data-lang"], tag)
        match attributes.get("property"):
            case "og:url":
                return set_attribute(tag, "content", self.address)
            case "og:locale":
                return set_attribute(tag, "content", self.language.replace("-", "_"))
            case "og:locale:alternate":
                return set_attribute(tag, "content", "en_US")
        return re.sub(r'(\s(?:src|href)=")assets/', r"\1../assets/", tag)

    def change_language_link(self, language, tag):
        is_this = language == self.language
        address = "./" if is_this else "../" + (f"{FOLDERS[language]}/" if language in FOLDERS else "")
        tag = set_attribute(tag, "href", address)
        return set_attribute(tag, "class", "lang__item is-active" if is_this else "lang__item")

    def change_data(self, text):
        data = json.loads(text)
        for thing in data["@graph"]:
            if "description" in thing:
                thing["description"] = self.words["meta.desc"]
        return "\n" + json.dumps(data, ensure_ascii=False, indent=2) + "\n"


def main():
    if sys.argv[1:] not in ([], ["--check"]):
        sys.exit("usage: gen-translations.py [--check]")
    source = SOURCE.read_text()
    outdated = []
    for language, folder in FOLDERS.items():
        page = Translator(source, language).translate()
        path = SITE / folder / "index.html"
        if path.exists() and path.read_text() == page:
            continue
        outdated.append(str(path.relative_to(ROOT)))
        if "--check" not in sys.argv:
            path.parent.mkdir(exist_ok=True)
            path.write_text(page)
    if outdated and "--check" in sys.argv:
        sys.exit("out of date, run scripts/gen-translations.py: " + ", ".join(outdated))
    print("written: " + ", ".join(outdated) if outdated else "up to date")


if __name__ == "__main__":
    main()

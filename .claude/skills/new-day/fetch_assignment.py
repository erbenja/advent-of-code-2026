#!/usr/bin/env python3
"""Fetch an Advent of Code 2026 puzzle description and print it as Markdown.

Usage: fetch_assignment.py <day>
Part 2 is only on the page once you've solved part 1 and you're logged in.
To include it, set AOC_SESSION to your adventofcode.com session cookie value.
"""
import os
import re
import sys
import urllib.request
from html.parser import HTMLParser

YEAR = 2026


class ArticleToMarkdown(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.depth = 0  # >0 while inside <article class="day-desc">
        self.out = []
        self.pre = False
        self.href = None

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "article" and "day-desc" in (attrs.get("class") or ""):
            self.depth += 1
            return
        if not self.depth:
            return
        if tag == "h2":
            self.out.append("\n\n## ")
        elif tag == "p":
            self.out.append("\n\n")
        elif tag == "pre":
            self.pre = True
            self.out.append("\n\n```\n")
        elif tag == "code" and not self.pre:
            self.out.append("`")
        elif tag == "em" and not self.pre:
            self.out.append("**")
        elif tag == "li":
            self.out.append("\n- ")
        elif tag in ("ul", "ol"):
            self.out.append("\n")
        elif tag == "a":
            self.href = attrs.get("href")
            self.out.append("[")

    def handle_endtag(self, tag):
        if not self.depth:
            return
        if tag == "article":
            self.depth -= 1
            self.out.append("\n")
        elif tag == "h2":
            self.out.append("\n")
        elif tag == "pre":
            self.pre = False
            self.out.append("\n```" if not "".join(self.out).endswith("\n") else "```")
        elif tag == "code" and not self.pre:
            self.out.append("`")
        elif tag == "em" and not self.pre:
            self.out.append("**")
        elif tag == "a":
            href = self.href or ""
            if href.startswith("/"):
                href = "https://adventofcode.com" + href
            self.out.append(f"]({href})")
            self.href = None

    def handle_data(self, data):
        if self.depth:
            self.out.append(data if self.pre else data.replace("\n", " "))

    def markdown(self):
        text = "".join(self.out)
        text = text.replace("## --- ", "## ").replace(" ---\n", "\n")
        text = re.sub(r"`\*\*(.+?)\*\*`", r"**`\1`**", text)  # bold code renders, code bold doesn't
        text = "\n".join(line.rstrip() for line in text.splitlines())
        text = re.sub(r"\n{3,}", "\n\n", text)
        return text.strip() + "\n"


def main():
    if len(sys.argv) != 2 or not sys.argv[1].isdigit():
        sys.exit(__doc__)
    day = int(sys.argv[1])
    url = f"https://adventofcode.com/{YEAR}/day/{day}"
    req = urllib.request.Request(url, headers={"User-Agent": "aoc-assignment-fetcher"})
    session = os.environ.get("AOC_SESSION")
    if session:
        req.add_header("Cookie", f"session={session}")
    with urllib.request.urlopen(req) as resp:
        html = resp.read().decode("utf-8")
    parser = ArticleToMarkdown()
    parser.feed(html)
    md = parser.markdown()
    if not md.strip():
        sys.exit(f"No puzzle description found at {url}")
    print(f"<!-- Source: {url} -->\n")
    print(md, end="")


if __name__ == "__main__":
    main()

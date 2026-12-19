#!/usr/bin/env python3
"""Download the publisher's FAQ pages as Markdown.

Writes local/rulebooks/08-faq/md/<Name>.md, one file per game: every question
as a heading and its answer below it, in the page's order. Pictures in an
answer are saved in local/rulebooks/08-faq/images/. Each run fetches every page
again and replaces the files. The text is the publisher's, so everything stays
local (local/ is gitignored).

    python3 -I scripts/rulebooks/fetch-faqs.py             every page
    python3 -I scripts/rulebooks/fetch-faqs.py knights     only names containing "knights"

Needs curl. The pages are listed in docs/rulebooks/index.md.
"""
import datetime
import html.parser
import pathlib
import re
import subprocess
import sys
import urllib.parse

DEST = pathlib.Path(__file__).resolve().parents[2] / "local" / "rulebooks" / "08-faq"
BASE = "https://www.catan.com/faq/"
PAGES = {
	"CATAN-FAQ": "catan",
	"Seafarers-FAQ": "seafarers",
	"Cities-and-Knights-FAQ": "cities-knights",
	"Traders-and-Barbarians-FAQ": "traders-barbarians",
	"Explorers-and-Pirates-FAQ": "explorer-pirates",
	"Helpers-FAQ": "catan-helpers",
	"Treasures-Dragons-and-Adventurers-FAQ": "treasures-dragons-adventurers",
	"Frenemies-FAQ": "frenemies",
	"Oil-Springs-FAQ": "oil-springs",
}
ITEM = "node--type-faq-question-answer"
VOID = {"br", "img", "input", "hr", "meta", "link", "source", "wbr"}


def fetch(url):
	return subprocess.run(["curl", "-fsSL", "--retry", "3", "-m", "60", url], capture_output=True, check=True).stdout


class Page(html.parser.HTMLParser):
	"""Collects [question, answer Markdown, [image URL]] from one FAQ page."""

	def __init__(self, url):
		super().__init__()
		self.url, self.items = url, []
		self.depth, self.part, self.ends = 0, None, 0

	def add(self, text):
		if self.part is not None:
			self.items[-1][self.part] += text

	def handle_starttag(self, tag, attrs):
		attrs = dict(attrs)
		css = attrs.get("class") or ""
		if tag not in VOID:
			self.depth += 1
		if self.part is None:
			if ITEM in css:
				self.items.append(["", "", []])
			elif self.items and "field--name-title" in css:
				self.part, self.ends = 0, self.depth
			elif self.items and "field--name-field-answer" in css:
				self.part, self.ends = 1, self.depth
			return
		if tag in ("p", "ul", "ol", "div", "table", "tr"):
			self.add("\n\n")
		elif tag == "li":
			self.add("\n- ")
		elif tag == "br":
			self.add("\n")
		elif tag in ("strong", "b"):
			self.add("**")
		elif tag in ("em", "i"):
			self.add("*")
		elif tag == "img" and attrs.get("src"):
			self.items[-1][2].append(urllib.parse.urljoin(self.url, attrs["src"]))
			self.add(f"\n\n![{attrs.get('alt') or 'Figure'}](IMAGE{len(self.items[-1][2]) - 1})\n\n")

	def handle_endtag(self, tag):
		if tag in VOID:
			return
		if self.part is not None:
			if self.depth == self.ends:
				self.part = None
			elif tag in ("strong", "b"):
				self.add("**")
			elif tag in ("em", "i"):
				self.add("*")
			elif tag in ("p", "ul", "ol"):
				self.add("\n\n")
		self.depth -= 1

	def handle_data(self, data):
		self.add(re.sub(r"\s+", " ", data))


def clean(text):
	text = re.sub(r"\*\*\s*\*\*", " ", text)
	text = "\n".join(re.sub(r"[ \t\xa0]+", " ", line).strip() for line in text.split("\n"))
	text = re.sub(r"(?m)^-\s*\n+(?=\S)", "- ", text)
	text = re.sub(r"(?m)^Image\n+(?=!\[)", "", text)  # the site's hidden field label
	return re.sub(r"\n{3,}", "\n\n", text).strip()


def convert(name, slug):
	url = BASE + slug
	raw = fetch(url).decode("utf-8")
	page = Page(url)
	page.feed(raw)
	want = len(re.findall(ITEM, raw))
	if not want or len(page.items) != want or any(not clean(q) or not clean(a) for q, a, _ in page.items):
		raise SystemExit(f"{name}: read {len(page.items)} of {want} questions, or one came out empty; page layout changed?")
	out = ["---", f"source: {url}", f"title: {name.replace('-', ' ')}", f"questions: {want}",
		f"fetched: {datetime.date.today()}", "method: automatic", "---", "", f"# {name.replace('-', ' ')}", ""]
	for number, (question, answer, images) in enumerate(page.items, 1):
		answer = clean(answer)
		for i, src in enumerate(images):
			ext = pathlib.PurePosixPath(urllib.parse.urlsplit(src).path).suffix or ".jpg"
			file = DEST / "images" / f"{name}-{number}-{i + 1}{ext}"
			file.parent.mkdir(parents=True, exist_ok=True)
			file.write_bytes(fetch(src))
			answer = answer.replace(f"(IMAGE{i})", f"(../images/{file.name})")
		out += [f"## {number}. {' '.join(clean(question).split())}", "", answer, ""]
	dest = DEST / "md" / f"{name}.md"
	dest.parent.mkdir(parents=True, exist_ok=True)
	dest.write_text("\n".join(out).rstrip() + "\n")
	return f"{name}: {want} questions, {sum(len(i[2]) for i in page.items)} images"


def main():
	want = sys.argv[1].lower() if len(sys.argv) > 1 else ""
	for name, slug in PAGES.items():
		if want in name.lower():
			print(convert(name, slug), flush=True)


if __name__ == "__main__":
	main()

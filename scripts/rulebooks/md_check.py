#!/usr/bin/env python3
"""Check a Markdown transcription of a rulebook PDF against the PDF's text layer.

Usage: python3 -I scripts/rulebooks/md_check.py PDF MD [PDF MD ...]

Reports, per file:
  - missing or out-of-order <!-- page N --> markers
  - word coverage: share of distinct words (4+ letters) in the PDF text that
    also appear in the Markdown, plus the missing words
  - numbers in the PDF text that never appear in the Markdown
  - heading-level skips and GFM tables whose rows have the wrong column count

The PDF text layer also contains text from card art, tiles and player aids, so
not every missing word or number is a real omission. Look at each one on the
rendered page and decide. Exit status is 1 if a hard check (page markers,
headings, tables) fails.
"""
import re
import subprocess
import sys

IGNORE_NUMBERS = re.compile(r"^(\d{6,}|\d+\.\d{6,})$")  # version stamps like 250401


def pdf_pages(pdf):
    out = subprocess.run(["pdfinfo", pdf], capture_output=True, text=True, check=True).stdout
    return int(re.search(r"^Pages:\s+(\d+)", out, re.M).group(1))


def pdf_text(pdf):
    return subprocess.run(["pdftotext", "-layout", pdf, "-"], capture_output=True,
                          text=True, check=True).stdout


def dehyphen(text):
    return re.sub(r"(\w)-\n\s*(\w)", r"\1\2", text)


def words(text):
    return {w.lower() for w in re.findall(r"[A-Za-zÀ-ÿ]{4,}", text)}


def numbers(text):
    # Standalone numbers only: skips product codes such as CN3081.
    return {n for n in re.findall(r"(?<![A-Za-z\d])\d+(?![A-WYZa-wyz\d])", text)
            if not IGNORE_NUMBERS.match(n)}


def check(pdf, md_path):
    hard_fail = False
    md = open(md_path, encoding="utf-8").read()
    n = pdf_pages(pdf)
    print(f"== {md_path}  ({n} pages)")

    markers = [int(m) for m in re.findall(r"<!-- page (\d+) -->", md)]
    if markers != list(range(1, n + 1)):
        hard_fail = True
        missing = sorted(set(range(1, n + 1)) - set(markers))
        print(f"  FAIL page markers: found {markers}; missing {missing}")
    else:
        print("  ok   page markers 1..%d" % n)

    src = dehyphen(pdf_text(pdf))
    src_words, md_words = words(src), words(md)
    missing_words = sorted(src_words - md_words)
    cov = 100.0 * (len(src_words) - len(missing_words)) / max(1, len(src_words))
    flag = "ok  " if cov >= 90 else "WARN"
    print(f"  {flag} word coverage {cov:.1f}% of {len(src_words)} distinct words")
    if missing_words:
        print("       missing words: " + ", ".join(missing_words[:80])
              + (" ..." if len(missing_words) > 80 else ""))

    missing_nums = sorted(numbers(src) - numbers(md), key=int)
    if missing_nums:
        print("  WARN numbers in PDF but not in Markdown: " + ", ".join(missing_nums))
    else:
        print("  ok   every number in the PDF text appears")

    body = re.sub(r"^---\n.*?\n---\n", "", md, flags=re.S)
    body = re.sub(r"```.*?```", "", body, flags=re.S)
    last = 0
    for line in body.splitlines():
        m = re.match(r"^(#{1,6}) ", line)
        if m:
            lvl = len(m.group(1))
            if last and lvl > last + 1:
                hard_fail = True
                print(f"  FAIL heading skips a level: {line.strip()}")
            last = lvl

    rows = []
    for line in body.splitlines() + [""]:
        s = re.sub(r"^\s*(>\s*)*", "", line).strip()
        if s.startswith("|"):
            rows.append(s)
            continue
        if rows:
            cols = [len(re.split(r"(?<!\\)\|", r.strip("|"))) for r in rows]
            if len(set(cols)) > 1:
                hard_fail = True
                print(f"  FAIL table column counts differ {cols}: {rows[0][:60]}")
            rows = []

    if re.search(r"[a-z]- [a-z]", body):
        for m in re.finditer(r"\b\w+- \w+\b", body):
            print(f"  WARN possible leftover hyphenation: {m.group(0)}")

    return hard_fail


def main(args):
    if len(args) < 2 or len(args) % 2:
        print(__doc__)
        return 2
    failed = False
    for pdf, md in zip(args[::2], args[1::2]):
        failed |= check(pdf, md)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

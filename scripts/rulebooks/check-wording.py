#!/usr/bin/env python3
"""Flag wording a spec file shares with the rulebook transcriptions.

The spec in docs/spec/ must be written in our own words. This finds every
run of N or more consecutive words (default 8) that a spec file shares with
any Markdown transcription under local/rulebooks/ and prints it, so copied sentences
can be rewritten. Table rows and other data (numbers, costs, hex lists) are
compared too, but runs that are mostly numbers (board layouts, token
lists) or only short words are skipped: facts like those are data, not
wording.

    python3 -I scripts/rulebooks/check-wording.py                 every docs/spec/*.md
    python3 -I scripts/rulebooks/check-wording.py docs/spec/01-base.md
    python3 -I scripts/rulebooks/check-wording.py -n 6 docs/spec/02-seafarers.md

Exit status 1 when anything is flagged. Needs the local transcriptions
(local/rulebooks/**/md/*.md), which are not in the repository.
"""

import argparse
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
WORD = re.compile(r"[a-z0-9]+(?:'[a-z]+)?")


def words(text):
	return WORD.findall(text.lower())


def shingles(tokens, n):
	return {tuple(tokens[i:i + n]) for i in range(len(tokens) - n + 1)}


def main():
	ap = argparse.ArgumentParser()
	ap.add_argument("-n", type=int, default=8, help="run length in words")
	ap.add_argument("files", nargs="*")
	args = ap.parse_args()

	sources = sorted(ROOT.glob("local/rulebooks/**/md/*.md"))
	if not sources:
		print("no transcriptions under local/rulebooks/; run scripts/rulebooks/fetch-rulebooks.sh and convert first", file=sys.stderr)
		return 2
	source_set = set()
	for path in sources:
		source_set |= shingles(words(path.read_text(errors="replace")), args.n)

	files = [pathlib.Path(f) for f in args.files] or sorted((ROOT / "docs" / "spec").glob("*.md"))
	flagged = 0
	for path in files:
		# Code spans (file paths, commands) are ours, not rulebook wording.
		tokens = words(re.sub(r"`[^`\n]*`", " ", path.read_text()))
		hits = [i for i in range(len(tokens) - args.n + 1)
			if tuple(tokens[i:i + args.n]) in source_set
			and sum(len(t) > 3 for t in tokens[i:i + args.n]) >= args.n // 2
			and sum(t.isdigit() for t in tokens[i:i + args.n]) * 3 < args.n]
		# Merge overlapping hits into runs.
		runs = []
		for i in hits:
			if runs and i <= runs[-1][1]:
				runs[-1][1] = i + args.n
			else:
				runs.append([i, i + args.n])
		for start, end in runs:
			print(f"{path.name}: {' '.join(tokens[start:end])}")
		flagged += len(runs)
		print(f"{path.name}: {len(runs)} shared run(s) of {args.n}+ words", file=sys.stderr)
	return 1 if flagged else 0


if __name__ == "__main__":
	sys.exit(main())

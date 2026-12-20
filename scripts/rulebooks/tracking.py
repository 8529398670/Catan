#!/usr/bin/env python3
"""Write docs/rulebooks/tracking.md: what we have for every expansion.

One row per expansion: the official rulebook, its Markdown, an English version,
our spec, and whether the app plays it. The expansions come from
EXPANSIONS.md, the rulebooks from the table below, and every status from the
files that exist, so run it again after adding a rulebook, translation or spec.

    python3 -I scripts/rulebooks/tracking.py            write the table
    python3 -I scripts/rulebooks/tracking.py --check    exit 1 if it is out of date

Needs the downloaded rulebooks in local/rulebooks/ (see converting.md).
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
RULES = ROOT / "local" / "rulebooks"
SPEC = ROOT / "docs" / "spec"
DEST = ROOT / "docs" / "rulebooks" / "tracking.md"

TB = "04-traders-and-barbarians/Traders-and-Barbarians-2025-Rulebook"
PACK = "07-scenario-packs/"
# BoardGameGeek id: (rulebooks, spec file or "", note). A rulebook is a path
# under local/rulebooks/ without ".pdf". A missing spec file counts as not
# written yet, so name it here when one is started.
BOOKS = {
	325: (["02-seafarers/Seafarers-2025-Rulebook"], "02-seafarers", ""),
	926: (["03-cities-and-knights/Cities-and-Knights-2025-Rulebook"], "03-cities-and-knights", ""),
	27760: ([TB], "04-traders-and-barbarians", ""),
	135378: (["05-explorers-and-pirates/Explorers-and-Pirates-2025-Rulebook",
		"05-explorers-and-pirates/Explorers-and-Pirates-2025-Missions"], "05-explorers-and-pirates", ""),
	2807: (["01-base/CATAN-2025-5-6-Rulebook"], "01-base", ""),
	4103: (["02-seafarers/Seafarers-2025-5-6-Rulebook"], "02-seafarers", ""),
	4101: (["03-cities-and-knights/Cities-and-Knights-2025-5-6-Rulebook"], "03-cities-and-knights", ""),
	34691: (["04-traders-and-barbarians/Traders-and-Barbarians-2025-5-6-Rulebook"], "04-traders-and-barbarians", ""),
	144419: (["05-explorers-and-pirates/Explorers-and-Pirates-2025-5-6-Rules"], "05-explorers-and-pirates", ""),
	19343: ([PACK + "Fishermen-of-Catan-Original"], "", "the Traders & Barbarians version is in 04"),
	20038: ([TB], "04-traders-and-barbarians", "rules are in Traders & Barbarians"),
	42147: ([TB], "04-traders-and-barbarians", "rules are in Traders & Barbarians"),
	21046: ([PACK + "Atlantis-German"], "", ""),
	20247: ([PACK + "Atlantis-German"], "", "variant of this name in Atlantis"),
	293222: ([PACK + "Atlantis-German"], "", "scenario \"Im Dschungel\" in Atlantis"),
	293224: ([PACK + "Atlantis-German"], "", "variant \"Vulkane auf Catan\" in Atlantis"),
	21443: ([PACK + "Atlantis-German"], "", "variant of this name in Atlantis"),
	26079: ([PACK + "Great-Caravan-German"], "", ""),
	56157: ([PACK + "Treasures-Dragons-and-Adventurers"], "", ""),
	84977: ([PACK + "Chocolate-Market-German"], "", ""),
	86669: ([PACK + "archive/Helpers-of-Catan-1st-Edition"], "12-helpers", ""),
	196928: ([PACK + "Catanimals-German"], "09-catanimals", ""),
	110794: ([PACK + "Oil-Springs"], "07-oil-springs", ""),
	131958: ([PACK + "Frenemies"], "11-frenemies", ""),
	189097: ([PACK + "Easter-Bunny"], "", ""),
	223171: ([PACK + "Legend-of-the-Sea-Robbers"], "", ""),
	259397: ([PACK + "Crop-Trust-Rules-and-Almanac"], "", ""),
	265141: ([PACK + "Legend-of-the-Conquerors"], "", ""),
	307518: ([PACK + "We-Stay-Home-German"], "08-we-stay-home", ""),
	367791: ([PACK + "Helpers-2nd-Edition"], "12-helpers", ""),
	381626: ([PACK + "Soccer-Fever", PACK + "Soccer-Fever-League-Sheet"], "", ""),
	352073: ([PACK + "Plush-Robbers-German"], "10-plush-robbers", ""),
	306: ([], "", "fan translations only"),
	1361: ([], "", "fan translations only"),
	436417: ([], "", "see Historische Szenarien"),
	1137: ([], "", "one scenario has rules: The Colonies, below"),
}
COMBOS = sorted(str(p.relative_to(RULES))[:-4] for p in RULES.glob("06-combinations/*.pdf"))
# Rulebooks with no entry of their own on the lists: name, year, books, spec, in the app, note.
OTHERS = [
	("CATAN, the base game", "1995", ["01-base/CATAN-2025-Rulebook"], "01-base", "Playable", ""),
	("Combination sheets", "", COMBOS, "06-combinations", "Partly playable", ""),
	("25th Anniversary Edition", "2020", [PACK + "25th-Anniversary-Rules-and-Almanac"], "", "On the to-do list", ""),
	("The Colonies, ten-year Seafarers anniversary scenario", "2007",
		[PACK + "Seafarers-Anniversary-Colonies-German"], "", "On the to-do list", "revised from Das Buch zum Spielen"),
	("Big Game event kit", "2016", [PACK + "Big-Game-Event-Kit-German"], "", "On the to-do list", ""),
]
KINDS = {
	"The four main expansions": "Big expansion",
	"5-6 player extensions": "5-6 players",
	"Scenarios, small expansions and promos": "Scenario or promo",
	"Maps and scenarios of real places": "Real place",
	"Accessories": "Accessory",
	"Sets for several games": "Several games",
	"Fan-made and third-party": "Fan-made",
}


def listed():
	"""[(kind, year, name link, id, last column)] from EXPANSIONS.md."""
	out, kind = [], ""
	for line in (ROOT / "EXPANSIONS.md").read_text().splitlines():
		if line.startswith("## "):
			kind = KINDS.get(line[3:], "")
		m = re.match(r"\| (\d{4}|\?) \| (\[.*\]\(https://boardgamegeek\.com/boardgameexpansion/(\d+)\)) \| ?(.*?) ?\|$", line)
		if m and kind:
			out.append((kind, m[1], m[2], int(m[3]), m[4]))
	return out


def state(books):
	"""(rulebook, Markdown, English) for a list of rulebooks."""
	ways, english, german = set(), True, False
	for book in books:
		pdf = RULES / f"{book}.pdf"
		if not pdf.exists():
			raise SystemExit(f"missing {pdf.relative_to(ROOT)}; run scripts/rulebooks/fetch-rulebooks.sh")
		md = pdf.parent / "md" / f"{pdf.stem}.md"
		if not md.exists():
			ways.add("no")
		else:
			head = md.read_text()[:700]
			ways.add("OCR, not proofread" if "not proofread" in head else
				"automatic" if "method: automatic" in head else "hand-checked")
		if pdf.stem.endswith("-German"):
			german = True
			english = english and (md.parent / f"{pdf.stem[:-7]}-English.md").exists()
	return "German" if german else "English", ", ".join(sorted(ways)), (
		"official" if not german else "our translation" if english else "no")


def row(kind, year, name, books, spec, app, note):
	rulebook, markdown, english = state(books) if books else ("none found", "", "")
	if not books and kind in ("Fan-made", "Accessory", "Several games"):
		rulebook = "not applicable"
	if note:
		rulebook += f" ({note})"
	if len(books) > 2:
		rulebook += f", {len(books)} files"
	done = bool(spec) and (SPEC / f"{spec}.md").exists()
	cell = f"[{spec[:2]}](../spec/{spec}.md)" if done else "no" if books else ""
	return {"have": bool(books), "md": bool(books) and markdown != "no", "en": english in ("official", "our translation"),
		"spec": done, "kind": kind, "text": f"| {kind} | {year} | {name} | {rulebook} | {markdown} | {english} | {cell} | {app} |"}


def build():
	rows, items = [], listed()
	if len(items) < 100:
		raise SystemExit(f"read only {len(items)} expansions from EXPANSIONS.md; layout changed?")
	lost = set(BOOKS) - {i[3] for i in items}
	if lost:
		raise SystemExit(f"not in EXPANSIONS.md: {sorted(lost)}")
	for kind, year, name, number, app in items:
		books, spec, note = BOOKS.get(number, ([], "", ""))
		if kind in ("Accessory", "Several games", "Fan-made"):
			app = "" if app == "Playmat" else "On the to-do list"  # their last column is not a status
		rows.append(row(kind, year, name, books, spec, app, note))
	other = [row("Not on the lists", year, name, books, spec, app, note)
		for name, year, books, spec, app, note in OTHERS]
	kinds = [*KINDS.values(), "Not on the lists"]
	everything = rows + other
	summary = []
	for kind in kinds:
		group = [r for r in everything if r["kind"] == kind]
		summary.append(f"| {kind} | {len(group)} | " + " | ".join(
			str(sum(r[k] for r in group)) for k in ("have", "md", "en", "spec")) + " |")
	summary.append(f"| **Total** | **{len(everything)}** | " + " | ".join(
		f"**{sum(r[k] for r in everything)}**" for k in ("have", "md", "en", "spec")) + " |")
	return "\n".join([
		"# Tracking: rulebooks, translations and specs", "",
		"Generated by `scripts/rulebooks/tracking.py`; never edit by hand. One row for",
		f"each of the {len(items)} expansions on BoardGameGeek's list (BoardMatch has the same list",
		"without the \"Several games\" kind), then the rulebooks those lists leave out.", "",
		"## Summary", "",
		"| Kind | Entries | Rulebook | Markdown | In English | Spec |", "|---|---|---|---|---|---|", *summary, "",
		"## Every expansion", "",
		"- **Rulebook:** the language of the official rulebook we downloaded. \"None found\"",
		"  means it is not on the rules page of catan.com or catan.de (checked",
		"  2026-12-19). Links are in [index.md](index.md).",
		"- **Markdown:** how the text copy was made ([converting.md](converting.md)). \"OCR, not",
		"  proofread\" still has to be compared with the page images.",
		"- **English:** the official text, or our own translation of the German.",
		"- **Spec:** the file in [docs/spec/](../spec/README.md).",
		"- **In the app:** as in [EXPANSIONS.md](../../EXPANSIONS.md).", "",
		"| Kind | Year | Name | Rulebook | Markdown | English | Spec | In the app |",
		"|---|---|---|---|---|---|---|---|", *(r["text"] for r in everything), ""])


def main():
	if not RULES.is_dir():
		raise SystemExit("local/rulebooks/ is missing; run scripts/rulebooks/fetch-rulebooks.sh first")
	text = build()
	if "--check" in sys.argv[1:]:
		same = DEST.exists() and DEST.read_text() == text
		print("up to date" if same else "out of date; run scripts/rulebooks/tracking.py")
		return 0 if same else 1
	DEST.write_text(text)
	print(f"wrote {DEST.relative_to(ROOT)}")
	return 0


if __name__ == "__main__":
	sys.exit(main())

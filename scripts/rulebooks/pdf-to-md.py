#!/usr/bin/env python3
"""Convert rulebook PDFs to Markdown automatically.

For each local/rulebooks/<dir>/<Name>.pdf that has no hand-checked
md/<Name>.md, writes md/<Name>.md: every page's image, then its text. The text
comes from the PDF's text layer (exact letters, in the order the PDF stores
them); headings, bold and italics come from its fonts. A page with almost no
text layer is read with tesseract instead, and says so. A PDF whose permissions
forbid copying text is read with tesseract throughout; its text layer is not
used.

Run scripts/rulebooks/extract-pages.sh first; it makes the page images. Output is
not proofread, and tables and text on artwork can come out jumbled, so each
page links its image. Files written here carry "method: automatic" and are
replaced on the next run; any other md/ file is left alone. Everything stays
local (local/ is gitignored).

    python3 -I scripts/rulebooks/pdf-to-md.py          every PDF
    python3 -I scripts/rulebooks/pdf-to-md.py oil      only paths containing "oil"

Needs poppler, tesseract for pages without text, and ImageMagick for PDFs
stored upside down. Corrections from proofreading the OCR go in
local/rulebooks/ocr-fixes.tsv and are applied on every run.
"""
import collections
import concurrent.futures
import html
import os
import pathlib
import re
import statistics
import subprocess
import sys
import tempfile

RULES = pathlib.Path(__file__).resolve().parents[2] / "local" / "rulebooks"
MARK = "method: automatic"
SYMBOL_FONTS = re.compile(r"webdings|wingdings|dingbats|symbol", re.I)
BULLET = re.compile(r"^([•●▪■◆◦‣·]\s*|[-–]\s+)")
LIGATURE = {"ﬀ": "ff", "ﬁ": "fi", "ﬂ": "fl", "ﬃ": "ffi", "ﬄ": "ffl"}
PRINTER = re.compile(r"\.indd\s+\d+|^\d{1,2}/\d{1,2}/\d{2}\s+\d{1,2}:\d{2}")  # crop-mark notes
OCR_BELOW = 15  # words on a page
FIXES = RULES / "ocr-fixes.tsv"
DICT = pathlib.Path("/usr/share/dict/words")
WORDS = {w.strip().lower() for w in DICT.open()} if DICT.exists() else set()


def run(*cmd):
	return subprocess.run(cmd, capture_output=True, check=True).stdout.decode("utf-8", "replace")


def copy_allowed(pdf):
	info = run("pdfinfo", str(pdf))
	return not re.search(r"^Encrypted:.*copy:no", info, re.M)


def load(pdf):
	"""Return [(page number, [span])] with each span's position and style."""
	xml = run("pdftohtml", "-xml", "-i", "-stdout", str(pdf))
	fonts, pages = {}, []
	for m in re.finditer(r'<page number="(\d+)"[^>]*height="(\d+)" width="(\d+)"|<fontspec id="(\d+)" size="(-?\d+)" family="([^"]*)"'
			r'|<text top="(-?\d+)" left="(-?\d+)" width="(-?\d+)" height="(-?\d+)" font="(\d+)">(.*?)</text>', xml, re.S):
		if m[1]:
			pages.append((int(m[1]), []))
			high, wide = int(m[2]), int(m[3])
		elif m[4]:
			fonts[m[4]] = (int(m[5]), m[6])
		else:
			size, family = fonts[m[11]]
			raw = m[12]
			at, left, width = int(m[7]), int(m[8]), int(m[9])
			# Some PDFs store pages upside down: widths come out negative (and
			# too small), positions count from the opposite corner.
			flipped = width < 0
			if flipped:
				at, left, width = high - at, wide - left, int(len(re.sub(r"<[^>]+>", "", raw)) * size * 0.35)
			pages[-1][1].append({
				"top": at, "left": left, "right": left + width, "size": size, "flipped": flipped,
				"bold": "<b>" in raw or bool(re.search(r"bold|black|heavy|-bd", family, re.I)),
				"italic": "<i>" in raw, "symbol": bool(SYMBOL_FONTS.search(family)),
				"text": re.sub("([ﬀ-ﬄ]) ?", lambda m: LIGATURE[m[1]], html.unescape(re.sub(r"<[^>]+>", "", raw))),
			})
	return pages


def lines(spans):
	"""Join spans that sit side by side on one line."""
	out = []
	for s in spans:
		if not s["text"].strip() and not out:
			continue
		if out:
			last = out[-1][-1]
			near = abs(s["top"] - last["top"]) <= max(4, last["size"] * 0.35)
			gap = s["left"] - last["right"]
			if near and (-6 <= gap <= last["size"] * 2.5 or s["flipped"] and s["left"] >= last["left"] and gap <= last["size"] * 6):
				if (not s["flipped"] and gap >= max(2, last["size"] * 0.12)
						and not last["text"].endswith(" ") and not s["text"].startswith(" ")):
					s = dict(s, text=" " + s["text"])
				out[-1].append(s)
				continue
		if s["text"].strip():
			out.append([s])
	# A bullet glyph is often stored just after the blank span it belongs to.
	return out


def by_column(rows):
	"""Put a two-column page's text in column order.

	The PDF may store the right column first. Rows are cut into threads where
	the text jumps up or across; if nearly all of it sits in one half or the
	other, threads are sorted left column first, then top to bottom.
	"""
	if not rows:
		return rows
	lo = min(r[0]["left"] for r in rows)
	mid = (lo + max(r[-1]["right"] for r in rows)) / 2
	threads = []
	for r in rows:
		if threads:
			last = threads[-1][-1]
			if r[0]["top"] >= last[0]["top"] and (r[0]["left"] >= mid - 12) == (last[0]["left"] >= mid - 12):
				threads[-1].append(r)
				continue
		threads.append([r])
	fits = [(r[0]["left"] >= mid - 12) or (r[-1]["right"] <= mid + 12) for r in rows]
	right = [r for r in rows if r[0]["left"] >= mid - 12]
	if sum(fits) < 0.9 * len(rows) or not 0.2 < len(right) / len(rows) < 0.8:
		return rows
	threads.sort(key=lambda t: (t[0][0]["left"] >= mid - 12, t[0][0]["top"]))
	return [r for t in threads for r in t]


def styled(line):
	"""Markdown for one line, merging neighbouring spans of the same style."""
	runs = []
	for s in line:
		if s["symbol"]:
			continue
		key = (s["bold"], s["italic"])
		if runs and (runs[-1][0] == key or not s["text"].strip()):
			runs[-1][1] += s["text"]
		else:
			runs.append([key, s["text"]])
	return runs


def join(runs):
	out = ""
	for (bold, italic), text in runs:
		core = re.sub(r"\s+", " ", text)
		body = core.strip()
		if not body:
			out += " "
			continue
		mark = "***" if bold and italic else "**" if bold else "*" if italic else ""
		if not re.search(r"\w", body):
			mark = ""
		lead = " " if core[0] == " " else ""
		tail = " " if core[-1] == " " else ""
		out += lead + mark + body.replace("*", "\\*") + mark + tail
	out = re.sub(r"(\w*f[il]) (?=[a-z])", r"\1", out)  # "fi gure": a split ligature
	out = re.sub(r"(?<=[\w)”’]) (?=[.,;:](\s|$))", "", out)
	return re.sub(r"\s+", " ", out).strip()


def add_runs(para, new):
	"""Append a line's runs to a paragraph, undoing a line-break hyphen."""
	if not new:
		return
	if para:
		last = para[-1][1].rstrip()
		if re.search(r"[^\W\d_]-$", last) and re.match(r"\s*[a-zà-ÿ]", new[0][1]):
			para[-1][1] = last[:-1]
			new = [[new[0][0], new[0][1].lstrip()]] + new[1:]
		elif not para[-1][1].endswith(" "):
			para[-1][1] += " "
	for key, text in new:
		if para and para[-1][0] == key:
			para[-1][1] += text
		else:
			para.append([key, text])


def read_words(image, lang, dpi, mode):
	"""One tesseract pass: [word], with boxes scaled to 300 dpi."""
	tsv = run("tesseract", image, "-", "-l", lang, "--dpi", str(dpi), "--psm", str(mode), "tsv")
	words, k = [], 300 / dpi
	for row in tsv.splitlines()[1:]:
		c = row.split("\t")
		if len(c) < 12 or c[0] != "5" or not c[11].strip():
			continue
		x, y, w, h = (int(v) * k for v in c[6:10])
		words.append({"para": (int(c[2]), int(c[3])), "line": int(c[4]), "x": x, "y": y, "w": w, "h": h,
			"conf": float(c[10]), "text": c[11]})
	# An unsure word stays if the rest of its line is read well ("a sea hex").
	lines_ = collections.defaultdict(list)
	for w in words:
		lines_[w["para"], w["line"]].append(w["conf"])
	return [w for w in words if w["conf"] >= 30 or w["conf"] >= 5 and re.search(r"\w", w["text"])
		and len(lines_[w["para"], w["line"]]) > 2 and statistics.median(lines_[w["para"], w["line"]]) >= 75]


def paragraphs(words):
	"""Group words into (top, left, right, line height, text), dropping specks."""
	paras = collections.OrderedDict()
	for w in words:
		paras.setdefault(w["para"], collections.OrderedDict()).setdefault(w["line"], []).append(w)
	out = []
	for rows in paras.values():
		# Tesseract can put a heading or a bullet in the paragraph above it.
		groups, prev = [], None
		for row in rows.values():
			first = row[0]["text"]
			high = [w["h"] for w in row if re.search(r"[A-ZÄÖÜbdfhklt]", w["text"])]
			tall = statistics.median(high) if len(high) > 1 else prev or row[0]["h"]
			if (prev is None or re.fullmatch(r"[•¢*°e]", first) and len(row) > 1 and row[1]["text"][:1].isupper()
					or re.fullmatch(r"-", first) or re.match(r"\d\.$", first) and len(row) > 1 and row[1]["text"][:1].isupper()
					or tall > prev * 1.35):
				groups.append([])
			groups[-1].append(row)
			prev = tall
		for group in groups:
			flat = [w for row in group for w in row]
			text = "\n".join(" ".join(w["text"] for w in row) for row in group)
			text = re.sub(r"([^\W\d_])-\n(?=[a-zà-ÿ])", r"\1", text).replace("\n", " ").strip()
			sure = statistics.mean(w["conf"] for w in flat)
			# Specks read off artwork: short and unsure.
			if not re.search(r"[^\W\d_]{3}", text) or (len(flat) < 4 and sure < 70) or sure < 45:
				continue
			tall = [w["h"] for w in flat if re.search(r"[A-ZÄÖÜbdfhklt]", w["text"])] or [w["h"] for w in flat]
			out.append((min(w["y"] for w in flat), min(w["x"] for w in flat), max(w["x"] + w["w"] for w in flat),
				statistics.median(tall), text))
	return out


def ocr(pdf, number):
	"""Read one page with tesseract: [(line height, text)], one per paragraph.

	No single setting finds every box on a decorated page, so the page is read
	twice; words only the second pass found are added where they stand.
	"""
	lang = "deu" if "German" in pdf.stem else "eng"
	with tempfile.TemporaryDirectory() as tmp:
		for name, args in (("a", ["-r", "400", "-gray"]), ("b", ["-r", "300"])):
			run("pdftoppm", *args, "-png", "-singlefile", "-f", str(number), "-l", str(number), str(pdf), f"{tmp}/{name}")
		main_ = read_words(f"{tmp}/a.png", lang, 400, 3)
		other = read_words(f"{tmp}/b.png", lang, 300, 1)

	def covered(w):
		x, y = w["x"] + w["w"] / 2, w["y"] + w["h"] / 2
		return any(m["x"] - 8 <= x <= m["x"] + m["w"] + 8 and m["y"] - 8 <= y <= m["y"] + m["h"] + 8 for m in main_)

	# A word missing from a line the first pass did read goes back into that line.
	rows, rest = collections.defaultdict(list), []
	for w in main_:
		rows[w["para"], w["line"]].append(w)
	for w in [w for w in other if not covered(w)]:
		for key, row in rows.items():
			beside = min(abs(m["x"] - w["x"] - w["w"]) if m["x"] > w["x"] else abs(w["x"] - m["x"] - m["w"]) for m in row)
			y = w["y"] + w["h"] / 2
			level = [m for m in row if m["y"] - 4 <= y <= m["y"] + m["h"] + 4]
			if level and beside < 45 and w["h"] < 2 * max(m["h"] for m in row):
				row.append(dict(w, para=key[0], line=key[1]))
				break
		else:
			rest.append(w)
	main_ = [w for row in rows.values() for w in sorted(row, key=lambda w: w["x"])]

	out = paragraphs(main_)
	for extra in paragraphs(rest):
		# After the last paragraph that starts above it in the same column.
		above = [i for i, p in enumerate(out) if p[0] <= extra[0] and p[1] < extra[2] and extra[1] < p[2]]
		out.insert(max(above, key=lambda i: out[i][0]) + 1 if above else 0 if not out or extra[0] < min(p[0] for p in out) else len(out), extra)
	return [(p[3], tidy(p[4])) for p in out]


def tidy(text):
	"""Undo misreadings of the rulebooks' italic and logo lettering."""
	text = re.sub(r"\bCA[7TZ1]{1,2}AN\b", "CATAN", text)
	text = re.sub(r"\b7(?=(he|his|hen|hey|here|hese|hus)\b)", "T", text)
	text = re.sub(r"\b([Ii]f)(?=(you|your|all|the|a)\b)", r"\1 ", text)
	text = re.sub(r"\bIst\b", "1st", text)

	def swash(m):
		word = m[0].lower()
		return "f" + m[0][1:] if word not in WORDS and "f" + word[1:] in WORDS else m[0]
	return re.sub(r"\bJ[a-z]+\b", swash, text) if WORDS else text


def load_fixes():
	"""Corrections found by proofreading: name, page, wrong, right, tab-separated."""
	fixes = collections.defaultdict(list)
	if FIXES.exists():
		for row in FIXES.read_text().splitlines():
			if row.strip() and not row.startswith("#"):
				name, page, wrong, right = row.split("\t")
				fixes[name, int(page)].append((wrong, right))
	return fixes


def fix_pages(name, text, fixes):
	"""Apply the corrections page by page; returns the text and those not found."""
	parts, lost = re.split(r"(?m)^(?=<!-- page \d+ -->)", text), []
	for i, part in enumerate(parts):
		m = re.match(r"<!-- page (\d+) -->", part)
		for wrong, right in fixes.get((name, int(m[1])), []) if m else []:
			wrong, right = wrong.replace("\\n", "\n"), right.replace("\\n", "\n")
			if parts[i].count(wrong) != 1:
				lost.append(f"page {m[1]}: {wrong!r} found {parts[i].count(wrong)} times")
				continue
			parts[i] = parts[i].replace(wrong, right)
	return "".join(parts), lost


def write_ocr(out, found, body):
	"""Add OCR paragraphs; a short one in clearly larger print is a heading."""
	for size, text in found:
		big = size >= body * 1.3 and len(text) < 70 and not re.search(r"[.,;:]$", text)
		if re.match(r"^[•e*°¢]\s+(?=[A-Z])", text) and not big:
			text = "- " + text[2:].lstrip()
		out += [("## " if big else "") + text, ""]


def turn(pdf, number, image):
	"""Redo an upside-down page's image the right way up."""
	with tempfile.TemporaryDirectory() as tmp:
		run("pdftoppm", "-r", "150", "-png", "-singlefile", "-f", str(number), "-l", str(number), str(pdf), f"{tmp}/p")
		run("magick", f"{tmp}/p.png", "-rotate", "180", "-quality", "85", str(image))


def convert(pdf):
	name, top = pdf.stem, pdf.parent
	allowed = copy_allowed(pdf)
	count = int(re.search(r"^Pages:\s+(\d+)", run("pdfinfo", str(pdf)), re.M)[1])
	pages = load(pdf) if allowed else [(n, []) for n in range(1, count + 1)]
	images = sorted((top / "pages" / name).glob("p-*.jpg"))
	if len(images) != len(pages):
		return f"SKIP {name}: {len(images)} page images for {len(pages)} pages; run extract-pages.sh"

	sizes = collections.Counter()
	for _, spans in pages:
		for s in spans:
			sizes[s["size"]] += len(s["text"])
	body = sizes.most_common(1)[0][0] if sizes else 12
	# Larger sizes used for real headings, biggest first; the rest share a level.
	big = sorted((z for z in sizes if z >= body * 1.15), reverse=True)
	groups = []
	for z in big:
		if not groups or groups[-1][-1] - z > 2:
			groups.append([z])
		else:
			groups[-1].append(z)
	level = {z: min(2 + i, 4) for i, g in enumerate(groups[-3:]) for z in g}
	for g in groups[:-3]:
		level.update({z: 2 for z in g})

	out = ["---", f"source: {pdf.relative_to(RULES.parent.parent)}", f"title: {name.replace('-', ' ')}",
		f"pages: {len(pages)}", MARK, "---", "", f"# {name.replace('-', ' ')}", ""]
	if not allowed:
		checked = any(key[0] == name for key in load_fixes())
		out += ["> Note (conversion): read by OCR from the page images" + (
			"; compared with the images and corrected (local/rulebooks/ocr-fixes.tsv)." if checked else ", not proofread."), ""]
	depth, ocred = 1, []
	wanted = [n for n, spans in pages if sum(len(s["text"].split()) for s in spans) < OCR_BELOW]
	with concurrent.futures.ThreadPoolExecutor(os.cpu_count()) as pool:
		scans = dict(zip(wanted, pool.map(lambda n: ocr(pdf, n), wanted)))
	heights = [size for found in scans.values() for size, text in found for _ in text.split()]
	ocr_body = statistics.median(heights) if heights else 1
	for (number, spans), image in zip(pages, images):
		out += [f"<!-- page {number} -->", "", f"![Page {number}](../pages/{name}/{image.name})", ""]
		if sum(len(s["text"].split()) for s in spans) < OCR_BELOW:
			if scans[number]:
				ocred.append(number)
				if allowed:
					out += ["> Note (conversion): this page has no usable text layer; read by OCR.", ""]
				write_ocr(out, scans[number], ocr_body)
			continue
		para, kind, prev = [], "", None

		def flush():
			nonlocal para, kind, depth
			text = join(para)
			if text:
				if kind.startswith("h"):
					depth = min(int(kind[1]), depth + 1)
					plain = re.sub(r"\*+", "", text)
					if re.search(r"\b(?!Mc)\w*[a-z][A-Z]", plain):
						plain = plain.upper()  # small capitals stored in mixed case
					out.extend(["#" * depth + " " + plain, ""])
				else:
					out.extend([("- " if kind == "li" else "") + text, ""])
			para, kind = [], ""

		for line in by_column(lines(spans)):
			symbol = any(s["symbol"] for s in line)
			real = [s for s in line if not s["symbol"] and s["text"].strip()]
			text = "".join(s["text"] for s in line if not s["symbol"]).strip()
			if not real:
				if symbol:
					flush()
					kind, prev = "li", dict(line[0], bold=False, text="")
				continue
			if re.fullmatch(r"\d{1,3}", text) and (line[0]["top"] > 1080 or len(real[0]["text"]) < 3 and real[0]["size"] >= body and line[0]["top"] > 900):
				continue  # printed page number
			if PRINTER.search(text):
				continue
			first = real[0]
			size = max(s["size"] for s in real)
			caps = re.search(r"[^\W\d_]{2}", text)
			new = "p"
			if size in level and caps and len(text) < 90:
				new = f"h{level[size]}"
			elif all(s["bold"] for s in real) and size >= body - 1 and len(text) < 60 and caps and not re.search(r"[.,:;]$", text):
				new = "h5"
			bullet = symbol or BULLET.match(text)
			numbered = re.match(r"^(\d{1,2}[.)]|[a-z]\))\s", text)
			brk = prev is None
			if not brk:
				gap = first["top"] - prev["top"]
				brk = (gap < -prev["size"] or gap > max(size, prev["size"]) * 1.45
					or abs(size - prev["size"]) > 1 or first["left"] > prev["right"])
				indent = first["left"] - prev["left"]
				if first["bold"] and re.match(r"[A-Z][\w ]{2,24}:", first["text"].strip()):
					brk = True  # "Note:", "Example:" starts its own paragraph
				if not brk and kind == "p" and size * 0.5 <= indent <= size * 1.5 and re.match(r"[\"“A-ZÄÖÜ]", text):
					brk = True
			same_item = kind == "li" and not para
			if new == "h5":
				new = "h4"
				# Bold run-in text inside a paragraph is not a heading.
				ended = prev and not prev["bold"] and re.search(r"[.!?)”]$", prev["text"])
				if not brk and not kind.startswith("h") and not ended:
					new = "p"
			if (brk and not same_item) or bullet or numbered or (new != kind and (new[0] == "h" or kind[:1] == "h")):
				if not (same_item and not bullet):
					flush()
				elif new[0] != "h":
					new = "li"
			if not para:
				if bullet or kind == "li":
					kind = "li"
				else:
					kind = new
			runs = styled(line)
			if bullet and runs:
				runs[0][1] = BULLET.sub("", runs[0][1].lstrip())
			add_runs(para, runs)
			prev = {"top": first["top"], "left": first["left"], "right": max(s["right"] for s in real), "size": size,
				"bold": all(s["bold"] for s in real), "text": text}
		flush()

	for (number, spans), image in zip(pages, images):
		if sum(s["flipped"] for s in spans) * 2 > len(spans):
			turn(pdf, number, image)
	dest = top / "md" / f"{name}.md"
	dest.parent.mkdir(exist_ok=True)
	text, lost = fix_pages(name, "\n".join(out).rstrip() + "\n", load_fixes())
	dest.write_text(text)
	note = f", OCR pages {ocred}" if ocred else ""
	note += "".join(f"\n  correction not applied, {x}" for x in lost)
	return f"{dest.relative_to(RULES)}: {len(pages)} pages{note}"


def main():
	os.environ["OMP_THREAD_LIMIT"] = "1"  # pages run in parallel instead
	want = sys.argv[1].lower() if len(sys.argv) > 1 else ""
	for pdf in sorted(RULES.glob("**/*.pdf")):
		if want not in str(pdf.relative_to(RULES)).lower():
			continue
		md = pdf.parent / "md" / f"{pdf.stem}.md"
		if md.exists() and MARK not in md.read_text(errors="replace")[:600]:
			continue
		print(convert(pdf), flush=True)


if __name__ == "__main__":
	main()

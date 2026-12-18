#!/usr/bin/env python3
"""Convert rulebook PDFs to Markdown automatically.

For each official-docs/rules/<dir>/<Name>.pdf that has no hand-checked
md/<Name>.md, writes md/<Name>.md: every page's image, then its text. The text
comes from the PDF's text layer (exact letters, in the order the PDF stores
them); headings, bold and italics come from its fonts. A page with almost no
text layer is read with tesseract instead, and says so. A PDF whose permissions
forbid copying text is read with tesseract throughout; its text layer is not
used.

Run official-docs/extract-pages.sh first; it makes the page images. Output is
not proofread, and tables and text on artwork can come out jumbled, so each
page links its image. Files written here carry "method: automatic" and are
replaced on the next run; any other md/ file is left alone. Everything stays
local (official-docs/rules/ is gitignored).

    python3 -I official-docs/pdf-to-md.py          every PDF
    python3 -I official-docs/pdf-to-md.py oil      only paths containing "oil"

Needs poppler, tesseract for pages without text, and ImageMagick for PDFs
stored upside down.
"""
import collections
import html
import pathlib
import re
import statistics
import subprocess
import sys
import tempfile

RULES = pathlib.Path(__file__).resolve().parent / "rules"
MARK = "method: automatic"
SYMBOL_FONTS = re.compile(r"webdings|wingdings|dingbats|symbol", re.I)
BULLET = re.compile(r"^([•●▪■◆◦‣·]\s*|[-–]\s+)")
LIGATURE = {"ﬀ": "ff", "ﬁ": "fi", "ﬂ": "fl", "ﬃ": "ffi", "ﬄ": "ffl"}
PRINTER = re.compile(r"\.indd\s+\d+|^\d{1,2}/\d{1,2}/\d{2}\s+\d{1,2}:\d{2}")  # crop-mark notes
OCR_BELOW = 15  # words on a page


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


def ocr(pdf, number):
	"""Read one page with tesseract: [(line height, text)], one per paragraph."""
	with tempfile.TemporaryDirectory() as tmp:
		run("pdftoppm", "-r", "300", "-png", "-singlefile", "-f", str(number), "-l", str(number), str(pdf), f"{tmp}/p")
		lang = "deu" if "German" in pdf.stem else "eng"
		tsv = run("tesseract", f"{tmp}/p.png", "-", "-l", lang, "--dpi", "300", "--psm", "1", "tsv")
	paras = collections.OrderedDict()
	for row in tsv.splitlines()[1:]:
		c = row.split("\t")
		if len(c) < 12 or c[0] != "5" or not c[11].strip() or float(c[10]) < 30:
			continue
		key = (c[2], c[3])
		paras.setdefault(key, collections.OrderedDict()).setdefault(c[4], []).append((int(c[9]), c[11], float(c[10])))
	out = []
	for rows in paras.values():
		words = [w for row in rows.values() for w in row]
		text = "\n".join(" ".join(w[1] for w in row) for row in rows.values())
		text = re.sub(r"([^\W\d_])-\n(?=[a-zà-ÿ])", r"\1", text).replace("\n", " ")
		# Specks read off artwork: short and unsure.
		if not re.search(r"[^\W\d_]{3}", text) or (len(words) < 4 and statistics.mean(w[2] for w in words) < 70):
			continue
		tall = [w[0] for w in words if re.search(r"[A-ZÄÖÜbdfhklt]", w[1])] or [w[0] for w in words]
		out.append((statistics.median(tall), text.strip()))
	return out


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
		out += ["> Note (conversion): read by OCR from the page images, not proofread.", ""]
	depth, ocred = 1, []
	scans = {n: ocr(pdf, n) for n, spans in pages if sum(len(s["text"].split()) for s in spans) < OCR_BELOW}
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
	dest.write_text("\n".join(out).rstrip() + "\n")
	note = f", OCR pages {ocred}" if ocred else ""
	return f"{dest.relative_to(RULES)}: {len(pages)} pages{note}"


def main():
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

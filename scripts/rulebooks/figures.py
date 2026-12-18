#!/usr/bin/env python3
"""Figure images for the rulebook Markdown.

Each rulebook local/rulebooks/<dir>/<Name>.pdf has
  local/rulebooks/<dir>/md/<Name>.md                  text-only transcription (source of truth)
  local/rulebooks/<dir>/images/<Name>/manifest.json   which figures get a cropped image
  local/rulebooks/<dir>/images/<Name>/*.jpg           the crops (rebuilt from the manifest)
  local/rulebooks/<dir>/md-images/<Name>.md           the md/ file with images inserted (generated)

Commands (run as python3 -I scripts/rulebooks/figures.py from the repo root):

  list PDF
      Number every "> **Figure:**" and "> **Example:**" block in the PDF's md/ file and show its page
      and opening text. Figure numbers are what the manifest refers to.

  crop PDF PAGES X0 Y0 X1 Y1 OUT.jpg
      Render PAGES ("6", or "4-5" for a two-page spread joined side by side) at
      150 dpi and crop the box given as fractions of the rendered image (0-1,
      origin top left). Use it to try a box, then view OUT.jpg.

  render PDF
      Re-create every crop listed in the PDF's manifest.

  build [PDF ...]
      Write md-images/<Name>.md for the given PDFs (default: every PDF), inserting
      each manifest image right after its target. A PDF with no manifest gets a
      plain copy, so every rulebook has both versions. Also validates manifests.

Manifest format (JSON list), one entry per image:
  {"figure": 7, "pages": "4-5", "box": [0.42, 0.04, 0.80, 0.97],
   "file": "p04-fixed-setup-board.jpg", "alt": "Fixed setup board"}
"figure" is the number from `list`; "pages" must be the page (or spread) the
figure is on. For a picture with no Figure/Example block, use
"anchor": "<text found on exactly one line>" instead of "figure"; the image
goes after that line's paragraph. Several entries may share a figure number (e.g. a 3-player and a
4-player map described in one block).
"""
import json
import os
import re
import subprocess
import sys
import tempfile

DPI = 150
QUALITY = "85"


def paths(pdf):
    d, base = os.path.split(pdf)
    name = base[:-4]
    return {
        "name": name,
        "md": os.path.join(d, "md", name + ".md"),
        "imgdir": os.path.join(d, "images", name),
        "manifest": os.path.join(d, "images", name, "manifest.json"),
        "out": os.path.join(d, "md-images", name + ".md"),
    }


def figures(md_text):
    """Return [(number, page, start_line, end_line, first_text, indent)].

    A block starts at a line beginning '> **Figure' or '> **Example' (possibly
    indented)
    and runs through the following contiguous quoted lines.
    """
    lines = md_text.split("\n")
    out, page, i, n = [], None, 0, 0
    while i < len(lines):
        m = re.search(r"<!-- page (\d+) -->", lines[i])
        if m:
            page = int(m.group(1))
        if re.match(r"^\s*>\s*\*\*(Figure|Example)", lines[i]):
            n += 1
            start = i
            indent = re.match(r"^(\s*)", lines[i]).group(1)
            while i + 1 < len(lines) and re.match(r"^\s*>", lines[i + 1]):
                i += 1
            text = re.sub(r"^\s*>\s*\*\*(Figure|Example):?\*\*:?\s*", r"[\1] ", lines[start])
            out.append((n, page, start, i, text, indent))
        i += 1
    return out


def render_pages(pdf, pages, tmp):
    parts = [int(p) for p in str(pages).split("-")]
    first, last = parts[0], parts[-1]
    prefix = os.path.join(tmp, "pg")
    subprocess.run(["pdftoppm", "-r", str(DPI), "-png", "-f", str(first), "-l", str(last),
                    pdf, prefix], check=True)
    files = sorted(f for f in os.listdir(tmp) if f.startswith("pg") and f.endswith(".png"))
    files = [os.path.join(tmp, f) for f in files]
    if len(files) == 1:
        return files[0]
    joined = os.path.join(tmp, "spread.png")
    subprocess.run(["magick"] + files + ["+append", "+repage", joined], check=True)
    return joined


def crop(pdf, pages, box, out):
    x0, y0, x1, y1 = [float(v) for v in box]
    if not (0 <= x0 < x1 <= 1 and 0 <= y0 < y1 <= 1):
        raise SystemExit(f"bad box {box}: need 0 <= x0 < x1 <= 1 and 0 <= y0 < y1 <= 1")
    with tempfile.TemporaryDirectory() as tmp:
        img = render_pages(pdf, pages, tmp)
        w, h = (int(v) for v in subprocess.run(
            ["magick", "identify", "-format", "%w %h", img],
            capture_output=True, text=True, check=True).stdout.split())
        geom = f"{round((x1 - x0) * w)}x{round((y1 - y0) * h)}+{round(x0 * w)}+{round(y0 * h)}"
        os.makedirs(os.path.dirname(os.path.abspath(out)), exist_ok=True)
        subprocess.run(["magick", img, "-crop", geom, "+repage", "-strip",
                        "-quality", QUALITY, out], check=True)
    print(f"wrote {out} ({geom} of {w}x{h})")


def load_manifest(pdf):
    p = paths(pdf)
    if not os.path.exists(p["manifest"]):
        return None
    with open(p["manifest"], encoding="utf-8") as f:
        return json.load(f)


def page_of(lines, idx):
    page = None
    for line in lines[:idx + 1]:
        m = re.search(r"<!-- page (\d+) -->", line)
        if m:
            page = int(m.group(1))
    return page


def place(entry, lines, figs):
    """Return (insert_after_line, page, indent) for an entry, or an error string.

    An entry targets either a numbered figure/example block ("figure") or, for
    pictures with no such block, a line of text ("anchor": a substring that must
    occur on exactly one line). An anchored image goes after that line's
    paragraph.
    """
    if "anchor" in entry:
        hits = [i for i, line in enumerate(lines) if entry["anchor"] in line]
        if len(hits) != 1:
            return f"anchor {entry['anchor']!r} matches {len(hits)} lines (need exactly 1)"
        end = hits[0]
        while end + 1 < len(lines) and lines[end + 1].strip():
            end += 1
        indent = re.match(r"^(\s*)", lines[hits[0]]).group(1)
        return end, page_of(lines, hits[0]), indent
    fig = {f[0]: f for f in figs}.get(entry.get("figure"))
    if fig is None:
        return f"figure {entry.get('figure')} does not exist ({len(figs)} figures)"
    return fig[3], fig[1], fig[5]


def validate(pdf, entries, md):
    errors, files = [], set()
    lines, figs = md.split("\n"), figures(md)
    for e in entries:
        for key in ("pages", "box", "file", "alt"):
            if key not in e:
                errors.append(f"entry missing '{key}': {e}")
        if ("figure" in e) == ("anchor" in e):
            errors.append(f"entry needs exactly one of 'figure' or 'anchor': {e}")
            continue
        where = place(e, lines, figs)
        if isinstance(where, str):
            errors.append(where)
            continue
        page = where[1]
        pages = [int(x) for x in str(e.get("pages", "0")).split("-")]
        if page is not None and not any(abs(page - q) <= 1 for q in pages):
            errors.append(f"{e.get('file')}: target is on page {page}, manifest says {e.get('pages')}")
        if not re.match(r"^[a-z0-9][a-z0-9-]*\.jpg$", e.get("file", "")):
            errors.append(f"bad file name {e.get('file')} (lowercase, digits, hyphens, .jpg)")
        if e.get("file") in files:
            errors.append(f"duplicate file name {e.get('file')}")
        files.add(e.get("file"))
    return errors


def build(pdf):
    p = paths(pdf)
    md = open(p["md"], encoding="utf-8").read()
    entries = load_manifest(pdf) or []
    errors = validate(pdf, entries, md)
    for e in entries:
        if not os.path.exists(os.path.join(p["imgdir"], e["file"])):
            errors.append(f"missing image {e['file']} (run: figures.py render {pdf})")
    if errors:
        print(f"FAIL {pdf}")
        for err in errors:
            print("  " + err)
        return False
    lines, figs = md.split("\n"), figures(md)
    groups = {}
    for e in entries:
        end, _, indent = place(e, lines, figs)
        groups.setdefault(end, (indent, []))[1].append(e)
    # Insert from the bottom up so line numbers stay valid.
    for end in sorted(groups, reverse=True):
        indent, group = groups[end]
        ins = [""]
        for e in group:
            alt = e["alt"].replace("[", "(").replace("]", ")")
            ins.append(f"{indent}![{alt}](../images/{p['name']}/{e['file']})")
        lines[end + 1:end + 1] = ins
    os.makedirs(os.path.dirname(p["out"]), exist_ok=True)
    with open(p["out"], "w", encoding="utf-8") as f:
        f.write("\n".join(lines))
    print(f"ok   {p['out']} ({len(entries)} images)")
    return True


def all_pdfs():
    out = []
    for root, _, files in os.walk("local/rulebooks"):
        if os.sep + "images" in root or root.endswith(("md", "md-images")):
            continue
        out += [os.path.join(root, f) for f in files if f.endswith(".pdf")]
    return sorted(out)


def main(a):
    if not a:
        print(__doc__)
        return 2
    cmd = a[0]
    if cmd == "list" and len(a) == 2:
        for n, page, _, _, text, _ in figures(open(paths(a[1])["md"], encoding="utf-8").read()):
            print(f"{n:3d}  p{page:<3}  {text[:110]}")
        return 0
    if cmd == "crop" and len(a) == 8:
        crop(a[1], a[2], a[3:7], a[7])
        return 0
    if cmd == "render" and len(a) == 2:
        p = paths(a[1])
        entries = load_manifest(a[1]) or []
        errors = validate(a[1], entries, open(p["md"], encoding="utf-8").read())
        if errors:
            print("\n".join(errors))
            return 1
        for e in entries:
            crop(a[1], e["pages"], e["box"], os.path.join(p["imgdir"], e["file"]))
        return 0
    if cmd == "build":
        targets = a[1:] or all_pdfs()
        ok = all([build(t) for t in targets])
        return 0 if ok else 1
    print(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

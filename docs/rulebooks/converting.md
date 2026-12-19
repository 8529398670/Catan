# Rulebook PDFs and their Markdown copies

How the official PDFs get onto this machine and become searchable text. All of
it lives in `local/rulebooks/`, which is gitignored: the rulebooks are
copyrighted, and so is a word-for-word transcription. The tools are ours and
are in `scripts/rulebooks/`. The list of PDFs and links is [index.md](index.md);
what is converted, translated and specced is in [tracking.md](tracking.md).

## Quick start

```bash
scripts/rulebooks/fetch-rulebooks.sh           # download the PDFs not here yet
scripts/rulebooks/extract-pages.sh             # one image per page
python3 -I scripts/rulebooks/pdf-to-md.py      # automatic Markdown
python3 -I scripts/rulebooks/fetch-faqs.py     # the publisher's FAQ pages
python3 -I scripts/rulebooks/tracking.py       # rebuild tracking.md
```

Each takes a word to limit it to matching paths (`seafarers`, `oil`).
`fetch-rulebooks.sh --check` compares sizes with the publisher's server without
downloading, and `--list` prints the table. To add a rulebook, add its line to
`fetch-rulebooks.sh` and its link to [index.md](index.md), then run the first
three. Put `de:` before the path of a file on the German site, and end its name
in `-German` so OCR reads it as German. A new expansion also needs its line in
the table at the top of `tracking.py`.

## Two kinds of Markdown

| | Hand-checked | Automatic |
|---|---|---|
| Which | 46 core and combination PDFs | 23 PDFs: `07-scenario-packs` and `Seafarers+CK-3D-*` |
| Made by | page-by-page conversion, below | `pdf-to-md.py`; the file says `method: automatic` |
| Can be rebuilt | **no: nothing can regenerate them, and they have no backup** | yes |
| Trust | positions marked "approximate" and `Note (conversion)` lines need checking against the PDF | check the page image for tables and text on artwork |

Seven automatic ones (25th Anniversary, both Helpers, Legend of the
Conquerors, both Soccer Fever files, Treasures) are read by OCR, because the
publisher's PDFs do not permit copying text. Each OCR page is read twice and
merged. Those seven were compared with their page images on 2026-12-18; the
corrections are in `local/rulebooks/ocr-fixes.tsv` and `pdf-to-md.py` applies
them on every run. Still image-only: board maps, the Conquerors index and
filled-in Chronicle examples (pages 3, 5, 31), and the Soccer Fever league
sheet pairings.

Two German ones are also read by OCR, and were proofread on 2026-12-19: the
Great Caravan (copying not permitted) and the anniversary Colonies scenario (a
scan with no text layer).

## Where files go

Beside each `local/rulebooks/<dir>/<Name>.pdf` (older editions are in
`<dir>/archive/`, laid out the same way):

| Path | What |
|---|---|
| `md/<Name>.md` | the text; the source of truth, never edited for images |
| `pages/<Name>/p-NN.jpg` | page images, for the automatic ones |
| `images/<Name>/manifest.json` | which figures get an image, and the crop box for each |
| `images/<Name>/*.jpg` | the crops, generated from the manifest; 353 in all |
| `md-images/<Name>.md` | generated: the md/ file with its images inserted |

## Converting a rulebook by hand

"Faithful" means: every rule, number, cost, table, exception and example in the
PDF is in the Markdown, in the same order, with the same section structure.
Nothing is summarized, merged, reworded or "fixed".

### Tools on this machine

- `pdftotext -layout FILE -` and `pdftotext -f N -l N -layout FILE -` (poppler):
  the raw text layer. Every PDF has one, but columns, sidebars and callout boxes
  come out interleaved, and it also contains garbled fragments from text printed
  on card art, tiles, player aids and rotated components ("immediately" may
  appear as "immed iately", "CN3081", "v6.250401", "5 of 5"). Treat it as a
  spelling and number reference only, never as the structure.
- `pdftoppm -r 110 -png -f N -l N FILE OUTPREFIX`: renders a page to PNG, which
  the agent then views with the Read tool. This is the primary source.
- ImageMagick (`magick`) for detail work. Python has no PIL here, so use it:
  - Zoom into small print or icons: render at `-r 200` and crop, e.g.
    `magick page.png -crop 400x300+800+500 +repage zoom.png`.
  - Boards spread across two facing pages: crop the inner halves and join them,
    e.g. `magick L.png R.png +append +repage spread.png`, then read the whole
    board at once.
- `pdfinfo FILE`: page count.
- `python3 -I scripts/rulebooks/md_check.py PDF MD`: the checks below.

### Method (per PDF)

1. `pdfinfo` for the page count.
2. For each page, in order:
   - Get the text with `pdftotext -f N -l N -layout`.
   - Render the page to PNG in the scratchpad and look at it.
   - Write that page's Markdown, using the image for structure (reading order,
     columns, headings, tables, callouts) and the text layer for exact wording
     and numbers. When they disagree on a word or number, the image wins.
3. Write the file, then run the checks below.

Work page by page; do not try to do a whole booklet from one text dump.

### Markdown conventions

File header:

```markdown
---
source: local/rulebooks/01-base/CATAN-2025-Rulebook.pdf
title: CATAN - The Game, Rulebook (2025)
pages: 12
converted: 2026-12-05
---
```

Body:

- A page marker before each page's content: `<!-- page 3 -->`. Keeps the
  Markdown traceable back to the PDF.
- Headings follow the booklet's own hierarchy: `#` for the document title once,
  `##` for top-level sections, `###` and `####` below. Keep the booklet's
  section titles verbatim, including any numbering.
- Body text as paragraphs. Join lines broken by the PDF layout; undo
  hyphenation from line breaks ("set-\ntlement" -> "settlement").
- Lists as Markdown lists when the booklet shows bullets or numbered steps.
- Tables (building costs, card counts, setup tables, almanac indexes) as GFM
  tables. If a table is too irregular for GFM, use a list and say so in a
  `> Note (conversion):` line.
- Sidebars, "Example" boxes, tips and callouts as blockquotes with their own
  label: `> **Example:** ...`, `> **Tip:** ...`.
- Almanac entries: one `###` per entry, keeping alphabetical order and the
  booklet's cross-references ("see Robber") as plain text.
- Game icons and resource symbols inline in text: write the word in brackets,
  e.g. `[brick]`, `[wool]`, `[victory point]`.
- Pictures, board diagrams and setup maps: do not skip them. Write a
  `> **Figure:** ...` blockquote describing what the figure shows that matters
  for the rules: for setup maps, the tile layout, number tokens, harbors and
  starting positions as far as they can be read; for illustrated examples, the
  situation and outcome. If something can't be read, say so rather than guess.
- Headers, footers, page numbers, copyright lines and decorative art: leave out,
  except keep the copyright/edition line once at the very end of the file.
- No emojis, no commentary, no "summary" sections. The only text that isn't from
  the booklet is page markers, figure descriptions and `Note (conversion):` lines.

### Checks

Run `python3 -I scripts/rulebooks/md_check.py PDF MD` (several PDF MD pairs may be
given at once). It reports:

1. Page markers: every page 1..N has `<!-- page N -->`, in order. Hard fail.
2. Word coverage: share of distinct 4+-letter words from the PDF text that also
   appear in the Markdown, and the list of missing words. Aim for 90% or more.
   Go through the missing list: fragments of card art ("iately", "ceiv",
   "nother") are expected; any real word (e.g. "earned", "opponent") means
   something was dropped, so find it on the page image and add it.
3. Numbers: standalone numbers in the PDF text that never appear in the
   Markdown. Each one is either a real omission (fix it) or art/version noise
   (say so in the report).
4. Headings that skip a level, and GFM tables with uneven column counts. Hard
   fail.

### The worked example

`local/rulebooks/01-base/md/CATAN-2025-Rulebook.md` was converted by the main session
with this method and passes the checks (93.7% word coverage; the missing words
and numbers left are all art fragments). It is the worked example. Lessons it
set as conventions:

- Text printed on components (cards, tiles, player aids) is transcribed once,
  where the booklet presents those components, not repeated every time the art
  appears again in a figure.
- Setup boards are recorded as a row-by-row table, top to bottom, hexes left to
  right, each as `terrain number` (e.g. `fields 8`). Harbors are listed
  clockwise from the top left with their type (3:1 or 2:1 + resource) and the
  hexes they sit by. Settlements are named by the three hexes they touch, roads
  by the two hexes their edge separates. Say when a position is approximate.
- Check derived facts against the booklet itself: the pilot's map tile counts
  and number discs were matched against the components list, and the starting
  pieces against the starting-resources picture. Do the same for scenario maps
  (count tiles against the scenario's component list).
- Number-disc or token orders that exist only in a figure (such as the A-R
  letter sequence in Variable Setup) get written out as a table; these are
  rules the engine needs.
- Figures of examples get a one- or two-sentence description of the situation,
  not a pixel inventory.
- Credits and copyright text: keep once at the end, as a list.

## Translating a German rulebook

A PDF named `<Name>-German.pdf` gets `md/<Name>-German.md` (the German text,
made by `pdf-to-md.py`) and `md/<Name>-English.md` (our translation). The
translation is of the publisher's text, so it stays in `local/` like the rest.
Specs are written from the English file; `check-wording.py` covers it too.

1. If the German file says it was read by OCR, proofread it first: compare each
   page with its image at `pages/<Name>-German/`, add the corrections to
   `local/rulebooks/ocr-fixes.tsv`, and run `pdf-to-md.py` again. The German
   file itself is overwritten on every run, so never edit it.
2. Translate page by page with the page image open. The image decides the
   reading order, tables, numbers and icons; the text gives the wording.
   Everything is translated, nothing summarized or added.
3. Follow "Markdown conventions" above, including tables for setup data and
   `> **Figure:**` blocks that record a board's hexes, numbers and harbors.
4. Where the German is ambiguous or seems to contradict itself, translate it as
   it stands and say so in a `> Note (conversion):` line. Never resolve it
   silently: a wrong guess becomes a wrong rule.
5. Header: `method: translation` and `translated: <date>`.

Use the game's English terms: Rohstoff = resource, Lehm = brick, Holz =
lumber, Wolle = wool, Getreide = grain, Erz = ore, Hügelland = hills, Wald =
forest, Weideland = pasture, Ackerland = fields, Gebirge = mountains, Wüste =
desert, Landschaftsfeld = terrain hex, Zahlenchip = number token, Kreuzung =
intersection, Weg = path, Siedlung = settlement, Stadt = city, Straße = road,
Längste Handelsstraße = Longest Road, Größte Rittermacht = Largest Army,
Räuber = robber, Ritter = knight, Entwicklungskarte = development card,
Siegpunkt = victory point, Gründungsphase = set-up phase, Binnenhandel =
domestic trade, Seehandel = maritime trade, Hafen = harbor, Seefahrer =
Seafarers, Städte & Ritter = Cities & Knights.

"Wer über 12 Siegpunkte verfügt" means "whoever **has** 12 victory points":
"über" belongs to "verfügen über". "More than 12" would be "über mehr als 12".

Worked example: `local/rulebooks/07-scenario-packs/md/We-Stay-Home-English.md`.

## Image versions

Each rulebook also gets a copy of its Markdown with cropped pictures of its
maps and rule diagrams, next to the text-only version.

All of it is driven by `scripts/rulebooks/figures.py` (run `python3 -I
scripts/rulebooks/figures.py` for help):

1. `list PDF` numbers every `> **Figure:**` and `> **Example:**` block in the
   md/ file and shows its page. The manifest refers to these numbers.
2. Decide which blocks get an image (below), view the page, and try a crop:
   `crop PDF PAGES X0 Y0 X1 Y1 out.jpg`. The box is fractions (0-1) of the
   page rendered at 150 dpi, origin top left; PAGES is `6`, or `4-5` for a
   two-page spread joined side by side. Look at the result and adjust.
3. Write the entries into `manifest.json`, then `render PDF` (makes all the
   crops) and `build PDF` (writes md-images/ and validates the manifest).

Which figures get an image ("maps + rule diagrams"):

- Yes: setup boards and scenario maps (every one), harbor/port layouts, rule
  examples that show a board situation (robber, road and distance rule, longest
  route, trades, ships, knights, barbarians), charts and tracks (city
  improvement boards, barbarian track, wagon board), player aids, and lookup
  tables drawn as pictures (e.g. the T&B Ultimate mini-boards: one image each).
- No: covers, advertisements, decorative art, box photos, credits, component
  photos (unless the component itself carries rules, like a chart), and
  examples that only show cards changing hands with nothing to read.

Crop rules:

- Never cut off part of the figure (coast, harbors, labels, arrows). Leave a
  little margin; some neighbouring text in the crop is fine when the layout
  puts text against the art.
- For boards that cross the page gutter, use the two-page spread.
- One figure block can have several images (e.g. a board and its score table,
  or a 3-player and a 4-player map described together).
- File names: `pNN-short-description.jpg`, lowercase with hyphens, NN the
  (first) page number, e.g. `p06-four-islands-3-player-map.jpg`. `alt` is a
  short plain description.
- Worked example: `local/rulebooks/01-base/images/CATAN-2025-Rulebook/manifest.json`
  (14 images) and the generated `local/rulebooks/01-base/md-images/CATAN-2025-Rulebook.md`.

## How the first 46 were made

Done in December 2026; kept for the next time a batch this size comes up.
About 420 pages were converted by parallel agents.

### Batches for Sonnet agents

Model: Sonnet, not Haiku. The work looks mechanical but isn't: reading order
across columns and sidebars, rebuilding tables, and describing setup maps all
take judgment, and a dropped exception or misread number is costly here.

Nine agents, one per batch, run in parallel. No two batches touch the same
folder, so they can't collide.

| # | Batch | Files | Pages |
|---|---|---|---|
| 1 | Base game (rest) | `01-base/CATAN-2025-5-6-Rulebook.pdf`, `01-base/archive/*` (not the pilot) | 28 |
| 2 | Seafarers current | `02-seafarers/*.pdf` (not archive) | 32 |
| 3 | Seafarers archive | `02-seafarers/archive/*` | 56 |
| 4 | Cities & Knights | `03-cities-and-knights/**` | 44 |
| 5 | T&B current | `04-traders-and-barbarians/*.pdf` (not archive) | 36 |
| 6 | T&B archive | `04-traders-and-barbarians/archive/*` | 36 |
| 7 | E&P current | `05-explorers-and-pirates/*.pdf` (not archive) | 44 |
| 8 | E&P archive | `05-explorers-and-pirates/archive/*` | 22 |
| 9 | Combination sheets | `06-combinations/*` (25 files) | 63 |

Batch 3 is the largest and scenario-heavy (many maps); if it runs long, split
the 2021 and 2023 books into two agents.

### Brief template for each agent

> You are converting official board-game rulebook PDFs into faithful Markdown
> transcriptions in the repo at `/Users/morpheous/WORKSPACE/PROJECTS/Catan`.
>
> Read `docs/rulebooks/converting.md` in full, then read the worked example
> `local/rulebooks/01-base/md/CATAN-2025-Rulebook.md` next to its PDF to see the expected
> result. Follow the plan's method, conventions and checks exactly.
>
> Your files: <list from the batch table, full paths>.
> Write each output to the `md/` folder beside its PDF. Touch nothing else in
> the repo: no edits outside those `md/` folders, no git commands.
> Put rendered page images and any temp files in your scratchpad, not the repo.
> The check script is `scripts/rulebooks/md_check.py`; run it with `python3 -I` on
> every file you write.
>
> When done, report for each file: output path, page count, word-coverage
> percentage, any numbers the check flagged and how you resolved them, and every
> place you were unsure (unreadable figure, ambiguous reading order, table you
> couldn't fit). Do not claim a file is complete if a check failed.

### Review (main session, after the agents report)

1. Run the check script across all 46 outputs.
2. Read each agent's report; open any file with low coverage or flagged numbers.
3. Spot-check by eye one page per file against the rendered PDF, weighting
   tables and scenario setups, which are where transcription errors hide.
4. Fix or send back anything that fails, then add a "Markdown copies" note to
   `docs/rulebooks/index.md` pointing at the `md/` folders.

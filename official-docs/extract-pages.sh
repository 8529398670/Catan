#!/bin/bash
# Make working copies of the downloaded rulebook PDFs, for writing spec/ files.
#
# For each official-docs/rules/<dir>/<Name>.pdf with no md/<Name>.md yet:
#   <dir>/pages/<Name>/p-NN.jpg   one image per page
#   <dir>/text/<Name>.txt         the PDF's own text layer, raw reading order
#
# Both are plain machine output and stay local (official-docs/rules/ is
# gitignored). spec/check-wording.py compares the spec with the text files.
#
#   official-docs/extract-pages.sh            every PDF not converted yet
#   official-docs/extract-pages.sh oil        only paths containing "oil"
#
# Needs poppler (pdftoppm, pdftotext).
set -euo pipefail
cd "$(dirname "$0")/rules"
filter="${1:-}"

find . -name '*.pdf' | sort | while IFS= read -r pdf; do
	if [ -n "$filter" ] && ! printf '%s' "$pdf" | grep -qi -- "$filter"; then
		continue
	fi
	dir=$(dirname "$pdf")
	name=$(basename "$pdf" .pdf)
	if [ -f "$dir/md/$name.md" ]; then
		continue
	fi
	mkdir -p "$dir/pages/$name" "$dir/text"
	pdftoppm -r 150 -jpeg -jpegopt quality=85 "$pdf" "$dir/pages/$name/p"
	pdftotext "$pdf" "$dir/text/$name.txt"
	echo "$dir/$name"
done

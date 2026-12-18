#!/bin/bash
# Make one image per page of the downloaded rulebook PDFs:
#   local/rulebooks/<dir>/pages/<Name>/p-NN.jpg
#
# Skips PDFs with a hand-checked md/<Name>.md. Run scripts/rulebooks/pdf-to-md.py
# afterwards to turn the rest into Markdown. Everything stays local
# (local/ is gitignored).
#
#   scripts/rulebooks/extract-pages.sh            every PDF without a hand-checked copy
#   scripts/rulebooks/extract-pages.sh oil        only paths containing "oil"
#
# Needs poppler (pdftoppm).
set -euo pipefail
cd "$(dirname "$0")/../../local/rulebooks"
filter="${1:-}"

find . -name '*.pdf' | sort | while IFS= read -r pdf; do
	if [ -n "$filter" ] && ! printf '%s' "$pdf" | grep -qi -- "$filter"; then
		continue
	fi
	dir=$(dirname "$pdf")
	name=$(basename "$pdf" .pdf)
	if [ -f "$dir/md/$name.md" ] && ! head -8 "$dir/md/$name.md" | grep -q '^method: automatic'; then
		continue
	fi
	mkdir -p "$dir/pages/$name"
	pdftoppm -r 150 -jpeg -jpegopt quality=85 "$pdf" "$dir/pages/$name/p"
	echo "$dir/$name"
done

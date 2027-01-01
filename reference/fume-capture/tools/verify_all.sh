#!/bin/sh
# Re-run every check on the fume-capture evidence set.
#
# Needs the untracked local source store, research_notes/<round>/sources/text/
# (see ../README.md). Without it the quote check cannot run.
#
# usage: sh reference/fume-capture/tools/verify_all.sh      (from anywhere)
# Exits 0 only if every quotation verifies and every citation in the findings
# document matches a ledger line.
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
cd "$root" || exit 1
out=$(mktemp)
for f in reference/fume-capture/notes/*/[a-z]*.md reference/08-*.md reference/09-*.md reference/10-*.md reference/11-*.md; do
  python3 -I "$here/checkquotes.py" "$f" \
    "research_notes/Zinc loss and capture in kilns/sources/text" \
    "research_notes/Tin fume in hot metal processes/sources/text" \
    "research_notes/Tin loss rates and fume capture/sources/text" \
    "research_notes/Kiln volatile metal capture/sources/text" | tail -1
done | tee "$out"
python3 -I "$here/check_findings.py" | head -1 | tee -a "$out"
bad=$(grep -c -v -e ", 0 failed$" -e "citation failures: 0$" "$out")
rm -f "$out"
[ "$bad" -eq 0 ] && echo "ALL CHECKS PASSED" || { echo "$bad FILE(S) WITH FAILURES"; exit 1; }

#!/usr/bin/env python3
"""Verify that every QUOTE line in a notes file is a verbatim substring of the
saved source text it cites.

usage: checkquotes.py <notes.md> <sources/text dir> [<more text dirs> ...]

Recognised line form (one line per quote):
    QUOTE [ID p.N]: "verbatim text copied from sources/text/ID.txt"
ID is the file stem in the text dir. Whitespace, line-break hyphenation,
ligatures and typographic quotes/dashes are normalised before comparing.
"""
import sys, re, os, unicodedata

PAT = re.compile(r'QUOTE\s*\[([A-Za-z0-9_.\-]+)([^\]]*)\]\s*:\s*"(.*)"\s*$')


def norm(s):
    s = unicodedata.normalize("NFKC", s)
    s = s.replace("\u00ad", "")
    s = re.sub(r"[\u2018\u2019\u201a\u2032]", "'", s)
    s = re.sub(r"[\u201c\u201d\u201e\u2033]", '"', s)
    s = re.sub(r"[\u2010-\u2015\u2212]", "-", s)
    s = re.sub(r"-\s*\n\s*", "", s)      # line-break hyphenation
    s = re.sub(r"\s+", "", s)            # compare ignoring all whitespace
    return s.lower()


def main():
    notes, tdirs = sys.argv[1], sys.argv[2:]
    cache, ok, bad, n = {}, 0, [], 0
    for ln, line in enumerate(open(notes, encoding="utf-8"), 1):
        m = PAT.search(line)
        if not m:
            continue
        n += 1
        sid, loc, q = m.group(1), m.group(2).strip(), m.group(3)
        if sid not in cache:
            cache[sid] = None
            for tdir in tdirs:
                path = os.path.join(tdir, sid + ".txt")
                if os.path.exists(path):
                    cache[sid] = norm(open(path, encoding="utf-8", errors="replace").read())
                    break
        src = cache[sid]
        if src is None:
            bad.append((ln, sid, "NO SOURCE TEXT FILE", q[:80]))
            continue
        # allow an elision marker [...] inside a quote: every piece must match, in order
        pieces = [p for p in re.split(r"\s*\[(?:\.\.\.|…)\]\s*", q) if p.strip()]
        if len(norm(q)) < 25 or not pieces:
            bad.append((ln, sid, "QUOTE TOO SHORT (<25 chars) TO COUNT", q[:80]))
            continue
        pos, good = 0, True
        for p in pieces:
            i = src.find(norm(p), pos)
            if i < 0:
                good = False
                break
            pos = i + 1
        if good:
            ok += 1
        else:
            bad.append((ln, sid, "QUOTE NOT FOUND IN SOURCE TEXT", q[:80]))
    print(f"{notes}: {n} quotes, {ok} verified, {len(bad)} failed")
    for b in bad:
        print("  FAIL line %d [%s] %s: %s" % b)
    sys.exit(1 if bad or n == 0 else 0)


if __name__ == "__main__":
    main()

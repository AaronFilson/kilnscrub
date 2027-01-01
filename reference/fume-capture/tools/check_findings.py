"""Check the citations in docs/KILN_FUME_CAPTURE_FINDINGS.md against the evidence
ledgers of the four reference reports (reference/08 to 11).

For every [ID location] citation it looks for a QUOTE or FIGURE-READ line with the
same source ID and location in a report ledger, and it lists numbers in the cited
sentence that do not appear in those quotations (source years and digits split by
scan errors show up here and need a look by hand).

usage: check_findings.py [findings.md] [--table out.md]
With --table it also writes the "Sources cited" table for the citations found.
Run from anywhere; paths are resolved from this file's location."""
import re, sys, json, glob, os, unicodedata
base = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", ".."))
reports = ["08-kiln-volatile-metal-capture", "09-tin-loss-rates-and-fume-capture", "10-tin-fume-in-hot-metal-processes", "11-zinc-loss-and-capture-in-kilns"]
args = [a for a in sys.argv[1:] if not a.startswith("--")]
table_out = None
if "--table" in sys.argv:
    i = sys.argv.index("--table")
    table_out = sys.argv[i + 1] if i + 1 < len(sys.argv) else "sources_table.md"
    args = [a for a in args if a != table_out]
doc = args[0] if args else os.path.join(base, "docs", "KILN_FUME_CAPTURE_FINDINGS.md")
def norm(s):
    s = unicodedata.normalize("NFKC", s)
    return re.sub(r"\s+", " ", s).strip()
# ledger: (short id, location) -> list of evidence text
led = {}
byid = {}
calc_text = []
for r in reports:
    inapp = False
    for line in open(f"{base}/reference/{r}.md", encoding="utf-8"):
        if line.startswith("## Appendix"): inapp = True; continue
        if not inapp: continue
        m = re.search(r"(QUOTE|FIGURE-READ)(?:\s*\([^)]*\))?\s*\[([A-Z]-\d+)([A-Za-z0-9_.\-]*)\s*([^\]]*)\]\s*:\s*(.*)$", line)
        if m:
            sid, loc, txt = m.group(2), norm(m.group(4)), norm(m.group(5))
            led.setdefault((sid, loc), []).append(txt)
            byid.setdefault(sid, []).append(txt)
        if "CALC:" in line: calc_text.append(norm(line))
calc_text.append(norm(open(f"{base}/reference/fume-capture/design_basis_calculations.md", encoding="utf-8").read()))
calc_text.append(norm(open(f"{base}/reference/fume-capture/zinc_design_basis_calculations.md", encoding="utf-8").read()))
calc_blob = " ".join(calc_text)
# body text of the three reports (for "number appears in a report body" check)
body_blob = ""
for r in reports:
    t = open(f"{base}/reference/{r}.md", encoding="utf-8").read()
    body_blob += " " + norm(t.split("\n## Appendix")[0])
numre = re.compile(r"(?<![A-Za-z\-])\d[\d,]*(?:\.\d+)?")
def nums(s):
    out = []
    for n in numre.findall(s):
        n2 = n.rstrip(",.")
        if n2: out.append(n2)
    return out
cited = set(); bad = []; flags = []; ncite = 0
for ln, line in enumerate(open(doc, encoding="utf-8"), 1):
    if not line.strip() or line.startswith("#"): continue
    cells = line.split("|") if line.lstrip().startswith("|") else [line]
    for cell in cells:
        pos = 0
        for m in re.finditer(r"\[([^\]]+)\]", cell):
            seg = cell[pos:m.start()]; pos = m.end()
            ev = []
            for c in m.group(1).split(";"):
                c = norm(c)
                mm = re.match(r"([A-Z]-\d+)\s*(.*)$", c)
                if not mm: bad.append((ln, c, "not a citation")); continue
                ncite += 1
                sid, loc = mm.group(1), mm.group(2)
                cited.add(sid)
                if (sid, loc) in led: ev += led[(sid, loc)]
                elif sid in byid: bad.append((ln, c, "location not in any ledger for this ID"))
                else: bad.append((ln, c, "ID not in any ledger"))
            # last sentence(s) of the segment that this citation closes
            evblob = " ".join(ev)
            is_calc = "calculation" in seg or "read from" in seg
            for n in nums(seg):
                plain = n.replace(",", "")
                if n in evblob or plain in evblob.replace(",", ""): continue
                if is_calc and (n in calc_blob or plain in calc_blob.replace(",", "")): continue
                flags.append((ln, n, seg.strip()[-110:]))
print(f"citations: {ncite}; distinct sources cited: {len(cited)}; citation failures: {len(bad)}")
for b in bad: print("  BAD line", b[0], "|", b[1], "|", b[2])
print(f"numbers not found in the cited quotations (review by hand): {len(flags)}")
for f in flags: print(f"  line {f[0]}: {f[1]!r} in ...{f[2]}")
# numbers anywhere in doc not present in any report body
miss = []
for ln, line in enumerate(open(doc, encoding="utf-8"), 1):
    t = re.sub(r"\[[^\]]*\]", " ", line)
    for n in nums(t):
        if n not in body_blob and n.replace(",", "") not in body_blob.replace(",", ""):
            miss.append((ln, n))
print("numbers not present in any report body:", miss)
if table_out:
    cat = {}
    for f in sorted(glob.glob(base + "/reference/fume-capture/notes/*/*.md")):
        for line in open(f, encoding="utf-8"):
            if not re.match(r"\|\s*`?[A-Z]-\d+", line): continue
            cells = [c.strip() for c in line.strip().strip("|").split("|")]
            sid = re.match(r"`?([A-Z]-\d+)", cells[0]).group(1)
            cat.setdefault(sid, cells)
    def key(s): return (s[0], int(s[2:]))
    out = ["| ID | Source | Year | Type | Retrieved from |", "|---|---|---|---|---|"]
    for sid in sorted(cited, key=key):
        c = cat.get(sid)
        if not c: out.append(f"| {sid} | NOT IN CATALOG | | | |"); continue
        out.append(f"| {sid} | {c[1]} | {c[2]} | {c[-1]} | {c[3]} |")
    open(table_out, "w", encoding="utf-8").write("\n".join(out) + "\n")
    print("sources table rows:", len(out) - 2)

#!/usr/bin/env python3
"""Re-extract every raw source and compare with the saved text file.

usage: provenance.py <sources dir> <tmp out dir>
Prints one line per raw file: SAME / DIFF / NOTEXT / EXTRACTFAIL, plus the raw
file's magic type, and a summary.
"""
import sys, os, subprocess, collections, concurrent.futures as cf

src, tmp = sys.argv[1], sys.argv[2]
raw, text = os.path.join(src, "raw"), os.path.join(src, "text")
py = sys.executable
extract = os.path.join(os.path.dirname(os.path.abspath(__file__)), "extract.py")


def one(name):
    stem = os.path.splitext(name)[0]
    rp, tp, op = os.path.join(raw, name), os.path.join(text, stem + ".txt"), os.path.join(tmp, stem + ".txt")
    with open(rp, "rb") as f:
        head = f.read(5)
    kind = "pdf" if head.startswith(b"%PDF") else "non-pdf"
    r = subprocess.run([py, "-I", extract, rp, op], capture_output=True, text=True)
    if not os.path.exists(op):
        return name, "EXTRACTFAIL", kind
    if not os.path.exists(tp):
        return name, "NOTEXT", kind
    a = open(op, encoding="utf-8", errors="replace").read()
    b = open(tp, encoding="utf-8", errors="replace").read()
    if a == b:
        return name, "SAME", kind
    if "".join(a.split()) == "".join(b.split()):
        return name, "SAME-WS", kind
    return name, f"DIFF(re={len(a.split())}w saved={len(b.split())}w)", kind


names = sorted(n for n in os.listdir(raw) if not n.startswith("."))
cnt = collections.Counter()
with cf.ThreadPoolExecutor(6) as ex:
    for name, res, kind in ex.map(one, names):
        cnt[(res.split("(")[0], kind)] += 1
        if res != "SAME":
            print(res, kind, name)
print(dict(cnt))
stems = {os.path.splitext(n)[0] for n in names}
orphans = [t for t in os.listdir(text) if os.path.splitext(t)[0] not in stems]
print("text files with no raw file:", orphans)

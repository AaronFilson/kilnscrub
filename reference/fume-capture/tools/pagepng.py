"""Render one PDF page to PNG: pagepng.py <pdf> <page number, 1-based> <out.png> [width px]"""
import sys, subprocess, os
from pypdf import PdfReader, PdfWriter
src, page, out = sys.argv[1], int(sys.argv[2]), sys.argv[3]
width = sys.argv[4] if len(sys.argv) > 4 else "1600"
r = PdfReader(src)
w = PdfWriter()
w.add_page(r.pages[page - 1])
tmp = out + ".page.pdf"
with open(tmp, "wb") as f:
    w.write(f)
subprocess.run(["sips", "-s", "format", "png", "--resampleWidth", width, tmp, "--out", out], check=True, stdout=subprocess.DEVNULL)
os.remove(tmp)
print("wrote", out)

#!/usr/bin/env python3
"""Extract plain text from a downloaded source (PDF or HTML/text).

usage: extract.py <raw_file> <out_txt>

PDF pages are separated by lines of the form  ===== PAGE n =====  (n = 1-based
PDF page index, not the printed page number).
Refuses to write output that is too short to be a full text.
"""
import sys, re, html
from html.parser import HTMLParser


class _Strip(HTMLParser):
    SKIP = {"script", "style", "noscript", "svg", "head"}
    BLOCK = {"p", "div", "br", "li", "tr", "h1", "h2", "h3", "h4", "h5", "h6",
             "table", "section", "article", "td", "th", "figcaption", "caption"}

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.out, self.skip = [], 0

    def handle_starttag(self, tag, attrs):
        if tag in self.SKIP:
            self.skip += 1
        elif tag in self.BLOCK:
            self.out.append("\n")

    def handle_endtag(self, tag):
        if tag in self.SKIP and self.skip:
            self.skip -= 1
        elif tag in self.BLOCK:
            self.out.append("\n")

    def handle_data(self, data):
        if not self.skip:
            self.out.append(data)


def main():
    raw, out = sys.argv[1], sys.argv[2]
    with open(raw, "rb") as f:
        head = f.read(8)
    if head.startswith(b"%PDF"):
        import pypdf
        r = pypdf.PdfReader(raw)
        parts = []
        for i, page in enumerate(r.pages, 1):
            try:
                t = page.extract_text() or ""
            except Exception as e:  # keep going on a bad page
                t = f"[extract error: {e}]"
            parts.append(f"\n===== PAGE {i} =====\n{t}")
        text = "\n".join(parts)
        kind = f"pdf, {len(r.pages)} pages"
    else:
        data = open(raw, "rb").read()
        s = data.decode("utf-8", errors="replace")
        if re.search(r"<html|<body|<div|<p[ >]", s, re.I):
            p = _Strip()
            p.feed(s)
            text = html.unescape("".join(p.out))
            kind = "html"
        else:
            text, kind = s, "text"
        text = re.sub(r"[ \t]+\n", "\n", text)
        text = re.sub(r"\n{3,}", "\n\n", text)
    words = len(text.split())
    with open(out, "w", encoding="utf-8") as f:
        f.write(text)
    print(f"{kind}; {words} words -> {out}")
    if words < 800:
        print("WARNING: under 800 words. This is probably an abstract page, a "
              "paywall/landing page, a bot-block page, or a scanned PDF with no "
              "text layer. It does NOT count as a retrieved full text.")
        sys.exit(2)


if __name__ == "__main__":
    main()

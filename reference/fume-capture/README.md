# Fume-capture evidence set

This folder holds the working evidence behind the research on capturing tin, zinc and other materials that volatilize from clay and glazes in a kiln. It was gathered in four rounds between 2026-12-27 and 2026-12-28 under one rule set by the project owner: a source counts only if its full text was retrieved and saved, and every finding must be tied to a verbatim quotation from that text.

## Where to start

| Read this | For |
|---|---|
| [`docs/KILN_FUME_CAPTURE_FINDINGS.md`](../../docs/KILN_FUME_CAPTURE_FINDINGS.md) | The condensed findings a designer works from: what leaves the kiln, what the fume is, what catches it, design numbers, hazards, limits, design reasoning, and what is still unknown. About 5,500 words plus a table of the 107 sources it cites. |
| [`reference/08-kiln-volatile-metal-capture.md`](../08-kiln-volatile-metal-capture.md) | Round 1: all volatile materials from clay and glazes, capture technologies, residues, limits. |
| [`reference/09-tin-loss-rates-and-fume-capture.md`](../09-tin-loss-rates-and-fume-capture.md) | Round 2: tin by duty case, vapor-pressure ceilings, fume size, collector efficiencies, liquor chemistry. |
| [`reference/10-tin-fume-in-hot-metal-processes.md`](../10-tin-fume-in-hot-metal-processes.md) | Round 3: evidence from soldering, welding, smelting, foundries, galvanizing and glass coating. |
| [`reference/11-zinc-loss-and-capture-in-kilns.md`](../11-zinc-loss-and-capture-in-kilns.md) | Round 4: zinc. |

Each of the four reports ends with an evidence ledger that gives the exact quotation behind every number. Where the reports differ, the later round takes precedence. All design reasoning is kept in sections labelled as reasoning; it is not sourced fact.

## What is in this folder

| Path | Contents |
|---|---|
| `notes/<round>/*.md` | The 24 research notes files. Every finding is a `CLAIM` followed by a `QUOTE [source ID location]: "verbatim text"`. Values read from a figure or page image are marked `FIGURE-READ`; arithmetic on quoted numbers is marked `CALC`. Each file ends with its sources table, the documents it could not retrieve, and what it looked for and did not find. |
| `notes/<round>/PROTOCOL.md` | The evidence rules given to the research threads in rounds 2 to 4 (historical). |
| `design_basis_calculations.md` | Equilibrium upper bounds for tin leaving a kiln, computed from the tables of source A-02. |
| `zinc_design_basis_calculations.md` | The same for zinc, with a comparison to tin. |
| `source-index.csv` | All 835 sources: citation, year, type, the address each was fetched from, how it was retrieved, the licence statement found in it, how many words of it are quoted, whether its downloaded file is still in the local store, and its status. |
| `removed-unquoted-sources.txt` | The 232 downloaded files that were deleted on 2026-12-27 because no report quotes them. Their extracted texts were kept. |
| `tools/` | The scripts used to extract text, check quotations, check the findings document and produce the two calculation files. |

## What is not in the repository

The downloaded source files (about 1.4 GB) and their extracted texts (about 125 MB) are kept in the untracked folder `research_notes/<round name>/sources/raw/` and `.../sources/text/`, which `.gitignore` excludes. Most of them are copyrighted papers, theses, standards and reports, and they were not licence-checked for redistribution the way the files in [`reference/sources/`](../sources/) were. `source-index.csv` gives the address each one was fetched from, so the store can be rebuilt.

The notes and reports do contain short verbatim quotations from those sources, about 116,000 words across 835 sources. The largest amount from one source is about 5,200 words, from a European Union reference document; the largest from any source that is not a government document is under 1,000 words, from a doctoral thesis. The `quoted_words` column of `source-index.csv` gives the figure for every source.

## Verifying

The quotation check needs the local source store. From the repository root:

```sh
sh reference/fume-capture/tools/verify_all.sh
```

This runs `checkquotes.py` on the 24 notes files and the four reports (8,343 quotations) and `check_findings.py` on the findings document (188 citations). It prints `ALL CHECKS PASSED` when every quotation is found in its saved source text and every citation in the findings document matches a ledger line. That was the result on 2027-01-01, after the files were moved into this layout.

`check_findings.py` also lists numbers in a cited sentence that it cannot find in the cited quotations. Ten are listed at present and all have been looked at by hand: five are the years of sources, and five are digits that a scan split (for example `0. 193` and `16°9`).

The two calculation files can be regenerated with the project binary:

```sh
cd reference/fume-capture
python3 tools/design_basis_calc.py ../../bin/kilnscrub
python3 tools/zinc_design_basis_calc.py ../../bin/kilnscrub
```

`extract.py` and `pagepng.py` need the `pypdf` package; `pagepng.py` also uses the macOS `sips` command. The other scripts use only the Python standard library.

## What was checked, and what was not

Checked first-hand for all four rounds:

- every quotation in the notes and reports matches the saved source text (machine check);
- every saved source re-extracts to the same text as the saved text file (checked before the unquoted files were deleted; J-42 needed a manual extraction because the script fails on it, and U-24 differs only in whitespace);
- the equilibrium calculations for tin and zinc were done from the source tables as read from the page images, and the zinc result agrees with an independent data set (source G-76).

Checked first-hand in part:

- `CALC` lines: every one in rounds 3 and 4 was recomputed. In round 2, every one in the hardware, fixation-chemistry, studio-practice and fume-size notes was recomputed, the main ones in the melts-and-glazes notes, and only the core equilibrium in the vapor-pressure notes. Round 1 has none.
- `FIGURE-READ` lines: every one in rounds 3 and 4 was confirmed against the page image. In round 2 only the A-02 table rows behind the tin calculation were re-read.

Not checked:

- that each `CLAIM` says no more than its quotation. The checker proves a quotation is in its source, not that the sentence built on it is no stronger. The decision sections of each report were read against their quotations; the body sections were not read sentence by sentence.
- the secondary tin calculations in the round 2 vapor-pressure notes (tin chlorides, steam, sulfide, free evaporation). They are marked in the round 2 report as not independently recomputed.
- the "looked for, not found" lists. They record what the research threads searched for; they do not prove a document does not exist.

## Corrections and open items

- **B-23 is retracted.** Liu, Chen and Huang, *Scientific Reports* 5:17270 (2015), was retracted by its authors in 2017 (the notice is source Z-03). It is cited in the round 1 report, which now carries a correction notice. It is not used in the findings document or the zinc report.
- **T-24 and T-31 are set aside.** The web search tool refused the topic and two historical books were then downloaded directly. They are not used in any report.
- **N-22 and N-23** were found through bibliographic indexes after a search on the same topic was refused. They are used, and they carry the only tin-specific evidence that tin(II) oxide fume re-evaporates when kept hot without oxygen.
- **Sources from alternative hosts.** Some documents were taken from an archive snapshot, a publisher's file host, or a third-party copy because the original host refused automated download. Each is named in the provenance section of the report that uses it.
- **Edited raw files.** The downloaded files of V-02 and V-03 had `<` replaced by `(` so that the extraction script would keep their passages.
- **Figure-read values and calculations** are labelled wherever they are used. Whether they count as evidence under the full-text rule has not been ruled on.

## Source ID prefixes

| Prefix | Round | Subject |
|---|---|---|
| A | 1 | Tin volatility |
| B | 1 | Heavy metals in glazes |
| C | 1 | Volatiles from the clay body |
| D | 1 | Industrial emission controls |
| E | 1 | Fume physics and sorbents |
| F | 1 | Studio scale, limits, residues |
| G | 2 | Tin vapor pressure and rates |
| H | 2 | Tin loss from melts and glazes |
| J | 2 | Tin fume size and filtration |
| K | 2 | Small-scale capture hardware |
| L | 2 | Tin fixation chemistry |
| M | 2 | Studio practice and measurements |
| N | 3 | Soldering and tinning fume |
| P | 3 | Welding fume formation |
| Q | 3 | Metal fume collectors |
| R | 3 | Tin smelting and fuming |
| S | 3 | Foundry and galvanizing fume |
| T | 3 | Tin in glass and electronics |
| U | 4 | Zinc vaporization thermochemistry and rates |
| V | 4 | Zinc in glazes and kiln emissions |
| W | 4 | Zinc oxide fume and collectors |
| X | 4 | Zinc in scrubber water and residues |
| Y | 4 | Zinc exposure limits and measurements |
| Z | 4 | Zinc fixation by hot solids |

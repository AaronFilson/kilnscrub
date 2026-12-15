# Part 5 Working Notes: Review Under the Five-Citation Rule, and the Un-cited Inventory

**Baseline:** commit `13d5d81` (`main`, after PR #18). **Date:** 2026-12-13.
**Earlier rounds:** [`part-4-working-notes.md`](part-4-working-notes.md), [`SCIENCE_REVIEW_PART4.md`](SCIENCE_REVIEW_PART4.md), [`HVAC_ADVERSARIAL_REVIEW.md`](HVAC_ADVERSARIAL_REVIEW.md).
**Outputs of this round:** [`UNCITED_INVENTORY.md`](UNCITED_INVENTORY.md), [`uncited_inventory.csv`](uncited_inventory.csv), [`uncited_inventory_residual_lines.csv`](uncited_inventory_residual_lines.csv), [`reference/06-uncited-inventory-sources.md`](../reference/06-uncited-inventory-sources.md).

These notes record two pieces of work done in one session, what each found, and how.

1. A review of the project under a new rule: a change is allowed only if it has five citations dated after 1990. One candidate change was tested in depth and did not qualify. No code was changed.
2. An inventory of formulas, constants and figures in the Go code that carry no citation, and a first attempt to source them. 1,374 items were listed and 60 were checked against a source.

No Go file was modified in either piece of work. The only files added are the five listed above and this one, plus an index entry in `reference/README.md`.

## Evidence rule

Every statement below was checked first-hand in this session by one of:

- **[code]** reading the cited line at `13d5d81`;
- **[run]** running the tool built from `13d5d81`, or a script over the repository files;
- **[text]** reading the text of a source (HTML text, or the text layer of a PDF);
- **[arith]** arithmetic from confirmed inputs, with the formula stated.

Work done by parallel readers is marked **[reader]** and says what was and was not re-checked. Anything that could not be checked is in section 7 and is not used elsewhere.

## Gate status [run]

`gofmt -l` clean, `go vet ./...` clean, `go test -race -count=1 ./...` passes in all 8 packages. Coverage, `make build-full` and the e2e suites were not run.

---

## 1. The review rule and how it was applied

The rule as given: "the only changes allowed need to have 5 citations, after 1990." It was later clarified that the rule applies to review work only, not to the inventory and sourcing task in sections 4–6.

How it was read for the review:

| Point | Reading used |
|---|---|
| "after 1990" | Publication year 1991 or later |
| "5 citations" | Five distinct sources, each supporting the specific change, not just the topic |
| What counts as a citation | Only a source whose text was opened in this session. Two publications of the same experiment count once |
| Non-science changes (comment fixes, test fixes) | Treated as covered by the rule, so none were made |

The first three readings were not confirmed by the project owner.

## 2. Review scope and the candidate tested

| Read | Not reviewed |
|---|---|
| `pkg/scrubber/blower.go` in full; everything changed since `00bc00e` in `pkg/model/types.go`, `pkg/scrubber/venturi.go`, `pkg/scrubber/packedbed.go`, `pkg/scrubber/scrubber.go` | `pkg/studio` (including the plume model and `hvac_potter.go`), `internal/control`, the web UI, CAD export, the other documents in `docs/`, and the claims inside dossiers 01–05 in `reference/` |

### Candidate: replace Nukiyama–Tanasawa as the default Stage 2 drop-size model

- The default input sets `VenturiDropletDiameter: 0`, which selects the Nukiyama–Tanasawa correlation (`pkg/model/types.go:222`, `pkg/scrubber/venturi.go:202-203`). [code]
- The default `wood_salt_24` design prints `mode=passive_throat_shear (d_32=83.9 um)`, NaCl capture 77.1%, at 78.0 m/s and L/G 0.0012. [run]

| Source (post-1990) | How checked | What it says | Counts toward the five? |
|---|---|---|---|
| Alonso, Azzopardi, Gonçalves & Coury (2001), *J. Braz. Soc. Mech. Sci.* 23(4):471–480 | Full text [text] | Cylindrical venturi, 50–90 m/s, 0.5–2.0 L/m³, jets at the start of the throat. "The Nukiyama & Tanasawa (1938) equation overpredicts considerably the D3,2"; sizes "are well correlated by the equation proposed by Boll et al. (1974)" | Yes |
| Costa, Henrique, Gonçalves & Coury (2004), *Braz. J. Chem. Eng.* 21(2):335–343 | Full text [text] | Rectangular venturi, 0.07–0.27 L/m³. Boll slightly better (39% against 45% deviation); "Neither ... satisfactorily represented these results" | No (mixed) |
| Fernández Alonso et al. (2001), *Chem. Eng. Sci.* 56:4901–4911 | Bibliographic record only | Not opened. Same group and apparatus as the first row | No |
| Breitenmoser et al. (2021), *Int. J. Multiphase Flow* 142:103694 | Search summary only | Not opened | No |

**Result: one clean source of five. The change is not allowed under the rule.** The Boll equation appears only as an image in both papers that were opened, so the size of the effect was not computed.

## 3. Other review findings

### Citation checks [text] [code]

- Guerra et al. (2011), cited at `pkg/model/types.go:200`, exists as cited: *J. Braz. Soc. Mech. Sci. Eng.* 33(spe1):233–236 (Crossref record). It states an optimal relative jet penetration between 0.25 and 0.40 and that film fraction increases with axial distance.
- The value `F_0 = 0.14` attributed to it (`types.go:438-442`) does not appear in the paper's text. The film-fraction numbers are in figures, which were not read.
- The default assumes jets "sized near optimal penetration" (`types.go:200`). A search of `pkg` finds the word "penetration" in this sense only in comments; nothing computes jet penetration. [run]

### Constants with no source value behind them [code]

| Constant | Where |
|---|---|
| `kDepPerOverD = 0.06506`, commented "calibrated so ... == 0.2200" | `pkg/model/types.go:443` |
| SO₂ liquid-resistance multiplier `1.18 + 0.12*max(0, 8 - pH)` | `pkg/scrubber/packedbed.go:972` |
| Sump S(IV) estimate: floor 0.05 M, factor 0.5 | `packedbed.go:981` |
| Cornell `psi_h`: base 82 / 95, slope 0.008 per % flood, size exponent 0.35 | `packedbed.go:610-618` |
| Demister cassette free-area fraction 0.35 | `packedbed.go:26` |
| Blower windage multiplier 1.45 and gap ratio 0.08 | `pkg/scrubber/blower.go:14-15` |
| Gas molar mass 0.024 kg/mol in the diffusion-capture density estimate | `packedbed.go:1199` |

These are also rows of the inventory in section 4.

### Motor selection [code] [run]

The motor is selected from hot shaft power (`blower.go:257`). The default design prints "2.09 shaft HP (3.12 HP cold start) -> 3.00 HP motor" and a warning to limit VFD frequency until the gas warms.

---

## 4. The un-cited inventory: what was done

The task: list every formula, constant and figure with no citation, then try to source them.

### What counts as cited

An item is cited only if a comment on its line, directly above it, or in the doc comment of the enclosing function or const block names a specific source for that value: author and year, a standard with its number, a handbook table or equation, or a manufacturer datasheet or part number. A function-level citation covers the formula it is about, not the other numbers in the function.

Items with a source named but no table, equation or page, or where the source covers the method but not the number, are listed and flagged as weak.

### What was skipped

Unit conversions, drawing and layout arithmetic, rounding steps, numerical tolerances and iteration limits, Modbus and serial protocol numbers, test files, and the text of `docs/` and `reference/`. The web UI (`web/`) was not swept.

### Steps

| Step | What was done | Result |
|---|---|---|
| 1. Mechanical scan [run] | A script read every non-test `.go` file under `pkg`, `internal/control` and `cmd`, found each line with a non-trivial numeric literal, and tested the line's own comment and the comment block directly above for citation markers (a year in parentheses, "et al", "Eq.", "Table", a standards body, "Handbook", "datasheet", and similar) | 2,556 code lines with numbers; 2,484 with no citation on or directly above the line; 834 further lines with numbers only inside strings and no citation |
| 2. Physics core, first-hand [code] | `pkg/scrubber`, `pkg/thermo` and `pkg/model` were read from the scan output with their comment context, and each un-cited item was written down with a text snippet. A script resolved each snippet to its line number | 120 items |
| 3. The rest, by parallel readers [reader] | Six readers were each given a written brief (the definitions above) and a set of files, told to read every line, and told not to add sources from their own knowledge | 1,254 items |
| 4. Verification [run] | A script checked every entry: the file exists, the line exists, and the entry's literal value appears on that line | 1,374 of 1,374 pass |
| 5. Cross-check of "un-cited" [run] | Each entry's line and the comment block above it were tested for citation markers | 51 entries have a marker nearby that the entry does not record. Those sampled refer to something else in the same string (for example "NEMA 4X", "ASME BPVC"). They are kept and flagged in the CSV |
| 6. Residual list [run] | Scan lines with no citation that are not within 4 lines of any listed item were written to a second CSV | 763 lines: 587 in model and studio files, 176 in drawing and protocol files. Not classified |

Reader assignments and counts:

| Reader | Files | Items |
|---|---|---|
| 1 | `pkg/studio/frugal.go` | 276 |
| 2 | `pkg/studio/options.go`, `recirc.go`, `hvac_potter.go` | 244 |
| 3 | `pkg/studio/urban.go`, `chimney_spray.go`, `presets.go` | 216 |
| 4 | `pkg/studio/plan.go`, `packet.go` | 199 |
| 5 | `pkg/studio/cots.go`, `guide.go`, `pkg/cad/bom.go` | 224 |
| 6 | `internal/control` (`controller.go`, `interlock.go`, `config.go`, `sim_hal.go`, `filter.go`, `daemon.go`), `pkg/studio/svg.go`, `cmd/kilnscrub/main.go` | 95 |

What was re-checked for the reader-listed items: the line number and the literal value of every entry (step 4), and the citation-marker test (step 5). About 350 entries were read back. The readers' descriptions of what each number means were not individually checked against the code, and the readers' completeness was not independently repeated; the residual list in step 6 is the measure of what may have been missed.

### Counts

| Kind | Count |
|---|---|
| Constants | 776 |
| Figures stated in user-facing text | 438 |
| Formulas | 112 |
| Price tables and cost fits | 48 |
| **Total** | **1,374** |

The per-file table and the full physics-core list are in [`UNCITED_INVENTORY.md`](UNCITED_INVENTORY.md). Every row is in [`uncited_inventory.csv`](uncited_inventory.csv).

## 5. Sourcing: how sources were found and read

| Method | Used for |
|---|---|
| Direct fetch of a known public address with `curl` | NIST CODATA pages, NIST Chemistry WebBook species pages and water saturation tables, NIST journal PDFs, EPA cost manual chapters, DOI links to SciELO papers |
| Crossref bibliographic search | Finding and confirming volume, issue and pages (Guerra 2011, Alonso 2001, Costa 2004) |
| Web search | Locating openable copies (316L data sheets, a source quoting Ergun, the acid dew-point formula). Search summaries were never used as evidence; only the pages then opened were |
| HTML | Tags stripped by a small script; text read and searched |
| PDF | Text layer extracted page by page with a PDF text library installed in the session scratch folder; no page images were read |
| Arithmetic | Unit conversions and comparisons, done in the open and shown in the source dossier |

What did not work:

| Attempt | Outcome |
|---|---|
| OpenAlex abstract lookups | One record returned (no abstract), then the shared keyless daily limit was reached |
| NIOSH pages for the carbon monoxide IDLH | HTTP 403 |
| NASA Glenn atmosphere-model pages | Connection failed |
| Cleveland-Cliffs 316/316L bulletin | Encrypted PDF; the decryption dependency did not install, so two other 316L data sheets were used |
| IOS Press open-access paper on acid dew point | Only a landing page was returned |
| ScienceDirect and ACS abstract pages | Not retried; they returned HTTP 403 in the Part 4 pass |

Every source opened, with the passage read and the item it bears on, is in [`reference/06-uncited-inventory-sources.md`](../reference/06-uncited-inventory-sources.md).

## 6. Sourcing: what was found

60 of the 1,374 items were checked against a source that was opened.

| Result | Count |
|---|---|
| Source matches | 41 |
| Source supports part of the item | 5 |
| Source gives a different value | 7 |
| No openable source found | 7 |
| Not attempted | 1,314 |

### Source gives a different value

| Item | Code | Source |
|---|---|---|
| Venturi throat length (`pkg/scrubber/venturi.go:560`) | `max(0.08, 1.5*throatDiam)` | EPA cost manual Sec. 6 Ch. 2: "a throat length to throat diameter ratio of 3:1 is the minimum recommended" |
| Minimum wetting flux (`pkg/scrubber/packedbed.go:19`) | 0.0014 m/s = 5.0 m³/(m² h) | EPA cost manual Sec. 5.2 Ch. 1: minimum wetting rate 1.3 ft²/hr times packing area; 25 m³/(m² h) for 207 m²/m³ [arith] |
| Demister pressure drop (`packedbed.go:122-128`) | 0.25 inWC printed for the default design; floor 35 Pa | EPA Sec. 6 Ch. 2: "0.5 to 1.0 inches of water column" |
| Demister capture claim (`pkg/studio/cots.go:1079`) | "captures >99%" | EPA Sec. 6 Ch. 2: "between 90% and 99%" |
| Venturi converging and diverging angles (`venturi.go:20-21`) | 25° and 7° included | EPA Sec. 6 Ch. 2 mentions only "a 30° converging section, a 10° to 12° diverging section", as the basis of a correlation |
| NaCl particle density (`pkg/model/units.go:69`) | 2160 kg/m³ | PubChem (HSDB record): 2.17 at 25 °C |

The angle item counts twice (two constants), which gives seven rows in the CSV.

### Source matches

Physical constants (gas constant, standard gravity, standard atmosphere, Boltzmann constant) against NIST CODATA; molar masses against the NIST WebBook; water heat of vaporization, heat capacity and density against the NIST water saturation table; methane heating value by arithmetic from the WebBook heat of combustion; the 66 nm mean free path against Kim et al. (2005); the 75% flood limit, the 70% warning and the column-to-packing ratio of 15 against the EPA cost manual; the default venturi liquid-to-gas ratio against the EPA cost manual; the Ergun constants from a dissertation that quotes Ergun; 316L density against two data sheets.

### A cited constant set that does not match its source

`pkg/scrubber/packedbed.go:384-407` cites Goldberg & Parker (1985) for the SO₂ equilibrium constants. The paper's text gives −26.97, −17.80 and −3.65 kJ/mol for the three enthalpies; the code has −26.15, −17.4 and −12.1. The equilibrium constants at 298.15 K match. With the code's own extrapolation to 357.5 K, the second ionization pK is 7.54 with the coded enthalpy (the value the tool prints) and 7.29 with the paper's [arith]. Where the coded enthalpies come from was not established. This is not an un-cited item and is not in the CSV.

## 7. Not confirmed — excluded from the findings

| Item | Status |
|---|---|
| Completeness of the 1,254 reader-listed items | Not independently repeated. The residual CSV lists 763 numeric lines outside the inventory, unclassified |
| The readers' descriptions of each item | Line and value verified; wording not individually checked |
| What the other venturi drop-size papers say (Viswanathan 2005, Guerra 2009, Silva 2009, Lee & No 2019, Breitenmoser 2021, the *Chem. Eng. Sci.* version of Alonso 2001) | Not opened |
| Film-fraction values in Guerra et al. (2011) | In figures; not read |
| The Boll et al. (1974) equation and the drop size it would give for the default design | Equation is an image in both papers opened; not read |
| Critical compressibility and dipole moments in `pkg/thermo/shomate.go` | Not checked |
| Verhoff–Banchero dew-point coefficients (`packedbed.go:1123`) | Seen only in search summaries, which disagree on one coefficient |
| NIOSH IDLH for carbon monoxide (1,200 ppm) | Pages returned HTTP 403 |
| Barometric pressures for the regional presets in `pkg/studio/frugal.go` | Source could not be reached |
| Steam-property fits in `frugal.go:655-656` above 100 °C | Compared with NIST only at 20, 60 and 100 °C |
| Ergun (1952) itself | Not opened |
| The origin of the coded SO₂ enthalpies | Not established |
| Coverage, `make build-full`, e2e suites | Not run |

## 8. Where things are

| Thing | Location | Durable? |
|---|---|---|
| Inventory summary, per-file counts, sourcing tables, physics-core list | `docs/UNCITED_INVENTORY.md` | Yes |
| All 1,374 items with sourcing columns | `docs/uncited_inventory.csv` | Yes |
| 763 unclassified numeric lines | `docs/uncited_inventory_residual_lines.csv` | Yes |
| Sources opened, passages read, items they bear on | `reference/06-uncited-inventory-sources.md` | Yes |
| Scan, verification and build scripts; reader output files; downloaded source copies and extracted text | Session scratch folder | No. Temporary; nothing was copied into the repository |

The new files are uncommitted.

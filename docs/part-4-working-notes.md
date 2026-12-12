# Part 4 Working Notes: Review of the Codebase Against Scientific and Engineering Sources

**Baseline:** commit `00bc00e` ("Triple review of science."), branch `science-review-12-10`. **Date:** 2026-12-11.
**Earlier rounds:** [`SCIENCE_REVIEW_PART2.md`](SCIENCE_REVIEW_PART2.md), [`SCIENCE_REVIEW_PART2_PLAN.md`](SCIENCE_REVIEW_PART2_PLAN.md), [`SCIENCE_REVIEW_PART3_PLAN.md`](SCIENCE_REVIEW_PART3_PLAN.md), [`part-3-working-notes.md`](part-3-working-notes.md) (decisions `D8`–`D13`).

These notes record a review of the code at `00bc00e`, which implements the Part 3 packages `P1`–`P7` and the decisions `D8`–`D13`. Only scientific and engineering sources were accepted as support for a claim: peer-reviewed papers, agency reports, handbooks, standards, reference data tables and manufacturer datasheets. Magazine articles, practitioner book chapters and conference panels were not.

The build is healthy. The main result is that three of the six Part 3 decisions rest on citations that are either not scientific sources or have never been opened, and one of them now sets the headline HCl figure.

## Evidence rule

Every statement in sections 1–6 was checked first-hand in this pass by one of:

- **[code]** reading the cited line at `00bc00e`;
- **[run]** running the tool built from `00bc00e`, or a scratch harness that imports the repo packages unmodified;
- **[text]** reading the text layer of the source;
- **[image]** reading the page image of the source;
- **[arith]** arithmetic from confirmed inputs, with the formula stated.

Anything that could not be checked this way is in section 7 and is not used anywhere else.

## Scope

| Read in full | Read in part | Not reviewed |
|---|---|---|
| Part 2 review and plan, Part 3 plan, Part 3 decision notes, `pkg/scrubber` (`venturi.go`, `packedbed.go`, `scrubber.go`) | `pkg/model/types.go` (defaults, salt split, wall film, flow-switch model), `pkg/thermo/shomate.go` (liquid-water properties, mixture rules), `pkg/studio/urban.go` (plume), `internal/control/interlock.go`, `controller.go` (quench law), the README review-document table | Web UI, CAD and BOM export, the rest of `pkg/studio`, Modbus and simulator code, and the other 15 documents in `docs/` |

## Gate status [run]

`gofmt -l` clean, `go vet ./...` clean, `go test -race -count=1 ./...` passes in all 8 packages, coverage 94.0% line / 81.7% AST branch (gate 85 / 72). `make build-full` and `make e2e-live` were not run.

---

## 1. Decisions that lack a valid citation

### `H1` — Default salt partition (`D13`): 10% to HCl, 90% to NaCl fume

- `DefaultSaltToHClFraction = 0.10`, `DefaultSaltToFumeFraction = 0.90` (`pkg/model/types.go:172-173`), cited to "Meanley & Byers 1996; Shynkaruk 1997; Stengel 2010". [code]
- No opened source gives a 90/10 split. Stengel, in *The Salt Glaze Surface* (2010), is a practitioner chapter. It states [text]:
  - "Most of the salt introduced into a salt kiln exits as salt, around 96% or more."
  - Shynkaruk "determined that around 2% of NaCl introduced in a kiln combines with clay."
  - "the lack of peer review and the liability lawsuit fear … are still shutting down salt kilns."
  - "This neither proves nor disproves theories about salt kiln emissions. It just means that because of the lack of data, we in the ceramic arts community will have to conduct our own scientific studies."
- The other two citations are a magazine article (*Ceramic Review* 157) and a conference panel. Neither has been opened in any round.
- The Part 3 plan recommended keeping 100% → HCl as the absorber bound and adding the fume bound beside it. The decision notes replaced the default instead.

Consequences on `wood_salt_24` [run]:

| Case | HCl into Stage 3 | HCl out (central / +30% band) | HCl at stack | NaCl fume at stack | Bed depth |
|---|---|---|---|---|---|
| Default (10% to HCl) | 105 ppm | 1.0 / 2.9 ppm | 0.54 g/hr | 146.2 g/hr (928 mg/dscm) | 1.55 m |
| `--chlorine-hcl-fraction 1.0` | 1048 ppm | 10.1 / 29.4 ppm | 5.44 g/hr | 0 | 1.55 m |

- The bed is sized on fractional removal, so the split does not change the hardware. It changes the reported HCl figure and the alkali consumption by a factor of ten (NaHCO₃ 0.149 kg/hr at the default, 1.485 kg/hr with all chlorine to HCl).
- Under the default the dominant emission is salt fume. Its capture (82.1% combined across Stages 2 and 3) depends on an uncited size distribution (`H9`).

A scientific source that bears on the split is available. The NIST-JANAF tables for NaCl(g), H₂O(g), NaOH(g) and HCl(g) [text] give, for NaCl(g) + H₂O(g) → NaOH(g) + HCl(g):

| T | ΔG° = ΔfG°(NaOH) + ΔfG°(HCl) − ΔfG°(NaCl) − ΔfG°(H₂O) | K = exp(−ΔG°/RT) |
|---|---|---|
| 1500 K | −166.067 − 103.815 + 233.452 + 164.376 = +127.9 kJ/mol | 3.5 × 10⁻⁵ |
| 1600 K | −156.900 − 104.388 + 229.633 + 158.639 = +127.0 kJ/mol | 7.2 × 10⁻⁵ |

With the tool's kiln-exit composition (`y_H2O = 0.131`, total salt `y = 0.00206`) [run], solving `x²/(1 − x) = K·y_H2O/y_salt` gives 4.6% conversion at 1500 K and 6.5% at 1600 K [arith]. This is homogeneous gas-phase equilibrium only. It ignores the silica and alumina sink that drives HCl formation at the glaze, the NaCl dimer, and recombination on cooling, so it is not a prediction of the stack split. It confirms the direction stated in `D13` and shows that a citable basis exists.

### `H2` — Venturi wall-film fraction (`D8`): 30% of throat liquid treated as inactive

- `DefaultVenturiWallFilmFraction = 0.30` (`types.go:188`), cited to Viswanathan et al. (1983, 1997), Azzopardi et al. (1991) and Pulley (1997); the tool output also cites Rudnick et al. (1986). [code]
- None of these has been opened in any round. The Part 3 plan lists Rudnick (1986) as "no abstract or text obtained". In this pass the ACS and ScienceDirect abstract pages for Rudnick (1986), Viswanathan (1997) and Pulley (1997) returned HTTP 403, and the Semantic Scholar records carry no abstract.
- The decision notes say evaluating Eq. 5-45 on `(1 − 0.30)·(L/G)` "shifts d₅₀ by 1/√(1 − 0.30) = +19.5% (0.145 → 0.190 µm)", matching the roughly 20% found by Parker, Le & Calvert (1982). The tool prints 0.145 µm zero-film and 0.189 µm with film, which is +30% [run]. `0.145 × 1.195 = 0.173` [arith], so the stated numbers do not agree with each other.
- The scaling for throats above 8 cm, `max(0.08, 0.30 × 0.08/D)` (`types.go:407-409`), has no citation. [code]
- The film reduces reported capture (NaCl 88.1% → 78.5%), and pressure drop is still computed on the full liquid rate, so the assumption is conservative in both directions. [run]

### `H3` — Diluter plume model (`D12`)

- `CondensingMomentumJetVisibleReach` (`pkg/studio/urban.go:759-876`) is a custom Lagrangian integration credited to Lee & Chu (2003), Schatzmann & Policastro (1984) and, in the notes, Jirka (2004). No text of any of the three exists in any saved source archive.
- The decision notes specify a crossflow entrainment constant of 0.60, a visible-to-momentum radius ratio of 0.28/0.60, and a diluted reach of about 14.0 m (46 ft). The code uses `betaV = 0.40` and `peakR = 2.0` (`urban.go:777-778`) [code]. The tool prints about 6 ft (1.7 m) for the same case [run].
- When the diluter is included, this figure replaces the bare-stack length as the plume length used in the assessment (`urban.go:1104-1107`). [code]
- The bare-stack path implements Hanna, Briggs & Hosker (1982) Eq. 11.7 and 11.8 in the form the Part 3 plan read from the page image, and prints 172 ft (52.3 m). [code] [run]

### `H4` — Polypropylene critical surface tension (`D9`): 0.0308 N/m

- `defaultPPCriticalSigmaNM = 0.0308` (`pkg/scrubber/packedbed.go:37`). The supporting reference `[S31]` in the decision notes reads "e.g., *J. Adhesion Sci. Technol.* / Chalmers polymer surface characterization studies (2015–2024)". It has no author, title, volume or page. [code]
- The value sits between the two that have been read: 0.0285 N/m for polypropylene and 0.033 N/m for polyethylene (Gossett et al. 1985, read in Part 3).

---

## 2. Code that does not match its cited source

### `H5` — Critical surface tension table citation

`packedbed.go:35-36` and `:38-39` cite "Perry's 8th ed. Table 14-17, p. 14-60" for 33.0 mN/m (plastic) and 61 dyn/cm (ceramic). Table 14-17 is "Relative Fabricated Cost for Metals Used in Tray-Tower Construction" [text]. The saved excerpt (pp. 14-58 to 14-129) contains no critical surface tension values. Both values are in Flagiello et al. (2021) Table 1: ceramic 0.061, steel 0.075, plastic 0.033, carbon 0.056 N/m [text]. The comment at `scrubber_test.go:706` repeats the wrong table.

### `H6` — Default 50 µm venturi droplet

- `DefaultVenturiDropletMicrons = 50.0` cites "U.S. EPA Air Pollution Control Cost Manual, EPA/452/B-02-001, Sec. 6 Ch. 2" (`types.go:179-182`). The text of that chapter contains no 50 µm droplet value. §2.4.1.6 says: "In venturi scrubbers, the droplet size is controlled by the L/G and the gas velocity in the throat." [text]
- EPA-600/2-77-172 p. 64 lists the model's assumptions; assumption (7) is "Liquid drop diameter is that predicted by Nukiyama and Tanasawa correlation." [image] The default mode applies Eq. 5-45 with a fixed 50 µm drop instead.

| Mode | Drop size | NaCl capture (with film / zero film) | NaCl fume at stack |
|---|---|---|---|
| `fine_hydraulic_fog` (default) | 50.0 µm | 78.5% / 88.1% | 146.2 g/hr |
| `passive_throat_shear` (Nukiyama–Tanasawa at sump temperature) | 90.7 µm | 70.5% / 81.2% | 201.6 g/hr |

[run]

### `H7` — Billet–Schultes gas-side constants are size-specific

`ComputeBilletSchultesGasHTU` (`packedbed.go:329-332`) uses 0.446 for every plastic packing and 0.410 for every ceramic packing. Flagiello et al. (2021) Table 4 [text]:

| Packing | Size | a (m²/m³) | ε | C_L | C_V |
|---|---|---|---|---|---|
| Pall ring, plastic | 25 mm | 225 | 0.887 | 0.905 | 0.446 |
| Pall ring, plastic | 38 mm | 151.1 | 0.906 | 0.856 | 0.38 |
| Pall ring, plastic | 50 mm | 111.1 | 0.919 | 1.139 | 0.368 |
| Raschig ring, ceramic | 25 mm | 190 | 0.68 | 1.361 | 0.412 |
| Raschig ring, ceramic | 15 mm | 312 | 0.69 | 1.276 | 0.401 |
| Raschig ring, ceramic | 13 mm | 370 | 0.64 | 1.367 | 0.265 |
| Raschig ring, ceramic | 38 mm | 118 | 0.68 | 1.536 | 0.23 |

- For 13 mm ceramic rings the coded constant is `0.410/0.265 = 1.55×` the tabulated one [arith].
- The code applies the 25 mm plastic constant with `a = 207 m²/m³`; the tabulated row is for 225.
- The code comment says the constants are in "Table 1"; they are in Table 4. The ceramic value is 0.412, not 0.410.
- This basis is selectable, not the default.

### `H8` — Eductor mode reports the inline venturi's fume capture

The `eductor_dry_fan` guide prints "146.7 g/hr NaCl fume", against 146.2 g/hr for the inline venturi. The same guide warns that the eductor has "~0.5 inWC unrecovered throat loss vs 18.5 inWC inline Venturi" and "yields lower 0.3-0.5 um submicron NaCl fume capture than a high-energy inline Venturi". The fume emission is not recomputed for the eductor throat. HCl is recomputed (0.92 g/hr against 0.54). [run]

### `H9` — Gas mean free path is fixed at 66 nm

- `DefaultMeanFreePathM = 6.6e-8` is used at every temperature and pressure (`venturi.go:17`). [code]
- Kim et al. (2005), *J. Res. NIST* 110:31 [text]: reference value 67.3 nm for air at 23 °C and 101.3 kPa, and "it can be corrected for any pressure and temperature with Willeke's relation", `λ = λ₀ (T/T₀)(P₀/P)(1 + 110.4/T₀)/(1 + 110.4/T)`.
- At the 357.5 K quench state this gives 85.2 nm for air [arith]. The gas there is about 56% water vapour; no mean free path for that mixture was looked up.
- Effect on `wood_salt_24` [run]: NaCl 78.5% → 79.6%; wood smoke 60.9% → 63.5%. The current value understates capture slightly.

### `H10` — Flow-switch catalog details

Gems datasheets [text]:

| Part | Datasheet | Code (`types.go:572-620`) |
|---|---|---|
| FS-925 | Set point accuracy ±10%; differential 15% maximum; fixed 0.10, 0.25, 0.50, 0.75, 1.00, 1.50 GPM; 1/4" NPT | Differential 20% |
| FS-925 and FS-10798 | −20 to +300 °F with brass or stainless piston; −20 to +225 °F with polysulfone piston. In a brass housing the water version has a polysulfone piston | 300 °F for both |
| FS-10798 | 0.5–20 GPM adjustable; ±10% maximum; differential 15% maximum; 1/2" NPT | Matches |

The 20% differential is the conservative direction for the release check. The quench supply line is cold water, so the temperature point is a labelling matter.

### `H11` — Wrong references in comments

| Where | Says | Verified |
|---|---|---|
| `packedbed.go:62`, `:91` | Haque & Palanki (2025), "ChemEngineering 9:137" | *Processes* 2025, 13, 424 [text] |
| `packedbed.go:290` | Perry's Table 14-16, "p. 14-59" | p. 14-79 [text] |
| `packedbed.go:310` | Flagiello Table 1 for the Billet–Schultes constants | Table 4 [text] |
| `venturi.go:189` | Eq. 5-8, "p. 34" | p. 64; the report attributes the curve to Dickinson and Marshall (1968) [image] |

---

## 3. Tests [run]

Four overlay mutants of `stepQuenchOverrideLocked` (`controller.go:157-200`), run against `internal/control`, `pkg/studio`, `cmd/kilnscrub` and `internal/web` with the repository files untouched:

| Mutant | Failing tests |
|---|---|
| Constant output | `TestDirectActingPIDSignNoRunaway`, `TestClosedLoopWoodStokingHeatSpikeRejection`, `TestStokeHoldFreezesVFDWhileKeepingQuenchAndSafetyActive`, `TestQuenchRespondsBeforeTripOnRamp`, `TestQuenchStepResponseAfterLongHold`, `TestQuenchLawMutantsFail` |
| Inverted error sign | Four control tests and `TestGeneratedConfigClosedLoop` |
| Output floor removed | `TestDirectActingPIDSignNoRunaway`, `TestClosedLoopOutputFloorProtectsColdLightOff` |
| Integral term removed | `TestQuenchLawMutantsFail` |

- Every mutant is killed by at least one test.
- `TestGeneratedConfigClosedLoop` passes under the constant-output and floor-removed mutants. Its comment (`studio_test.go:3474-3475`) says it constrains them.
- The 12 tests the Part 3 plan listed as missing now exist by name.
- `TestEPAAcidGasWorkedExample` now uses the EPA inputs (22,288 acfm, abscissa 0.0485, 70% of flood) and asserts ordinate 0.1757 ± 0.002. [code]

---

## 4. Confirmed sound

| Item | Where | Evidence |
|---|---|---|
| Closed form and small-`K` series for the finite-throat integral | `venturi.go:225-270` | Substituting `t = √(1 − u)` in Eq. 5-44 gives `4∫t⁴/(t² + a)² dt`, whose antiderivative is the coded `F(t)`; the series is its term-by-term expansion [arith] |
| Drag law, Reynolds number at throat entry, single-drop target efficiency `(K_p/(K_p + 0.7))²` | `venturi.go:192-197`, `:292` | EPA-600/2-77-172 p. 64, Eq. 5-7, 5-8, 5-10 [image] |
| Leva flooding polynomial, `f(ρ_L)`, `f(μ_L)` and ordinate | `packedbed.go:68-125` | Haque & Palanki (2025) Table 2, term by term [text] |
| Minimum wetting rate: polypropylene 4.0, unglazed ceramic 0.5 m³/(m²·h), `(200/a_p)^0.5` scaling, doubling for water | `packedbed.go:295-305` | Perry's 8th ed. Table 14-16, Eq. 14-166 and the accompanying text, p. 14-79 [text] |
| Ceramic Raschig constants: 13 mm 370 m²/m³, 64% voids, `F_p` 1900 (dry 1705) m⁻¹; 25 mm 190 m²/m³, 74% voids, `F_p` 587 (dry 492) m⁻¹ | `D11`, options code | Perry's 8th ed. Table 14-13, p. 14-60 [text] |
| 25 mm plastic Pall ring constants `ε = 0.887`, `C_L = 0.905`, `C_V = 0.446` | `packedbed.go:329` | Flagiello et al. (2021) Table 4 [text] |
| Budget Combo: 26 risers at 65.7% of flood, with `F_p = 1900 m⁻¹` for 1/2" ceramic rings | generated guide; `options.go:881` | [run] [code] |
| `daemon --reset` with no latch path exits 1 with an explicit message; latch write failures are logged and kept in state | `cmd/kilnscrub/main.go:1216-1217`, `interlock.go:125-147` | [run] [code] |
| Example config carries `latch_state_path`, `design_evaporation_gpm`, `header_capacity_gpm`, `kiln_input` | `configs/kilnscrub.example.json` | [code] |
| "297 L", `0.6245` and bare `NFB24-SR` no longer appear in the README, the non-review docs, `pkg` or `scripts` | repository search | [run] |
| README links the review documents | `README.md:115-117` | [code] |

---

## 5. Constants with no citation in the code [code]

| Constant | Where |
|---|---|
| SO₂ transfer units taken as the HCl value ÷ 1.45 | `packedbed.go:690` |
| Irrigated-to-dry pressure-drop multiplier 1.70 | `packedbed.go:29` |
| Demister loss factor 55 velocity heads | `packedbed.go:25` |
| The `empirical_cornell` HTU formula | `packedbed.go:595` |
| Wall-film scaling above 8 cm | `types.go:407-409` |
| NaCl fume median 0.55 µm, σ_g 1.8, and the 0.35 / 0.85 µm bounds | `venturi.go:582-619` |
| Ash median 1.5 µm, σ_g 2.0 | `venturi.go:614` |
| Batch-charge peak multiplier `min(4, max(1.25, interval/5 min))` | `scrubber.go:527-531` |

The Stage 2 HCl pre-scrub constants are also uncited, but the code and output now label that figure as unvalidated and do not credit it by default.

---

## 6. Sources read in this pass

| Source | Evidence | Used for |
|---|---|---|
| Stengel, in *The Salt Glaze Surface* (2010) | text | `H1` |
| NIST-JANAF Thermochemical Tables: HCl(g), NaCl(g), NaOH(g), H₂O(g) | text | `H1` |
| Yung, Calvert & Barbarika (1977), EPA-600/2-77-172, p. 64 | image | `H6`, `H11`, section 4 |
| U.S. EPA, *Air Pollution Control Cost Manual*, Sec. 6 Ch. 2 | text | `H6` |
| *Perry's Chemical Engineers' Handbook*, 8th ed., Sec. 14, pp. 14-58 to 14-129 | text | `H5`, `H11`, section 4 |
| Flagiello, Parisi, Lancia & Di Natale (2021), *ChemEngineering* 5:43, Tables 1 and 4 | text | `H5`, `H7` |
| Haque & Palanki (2025), *Processes* 13:424, Table 2 and references 11–12 | text | `H11`, section 4 |
| Kim, Mulholland, Kukuck & Pui (2005), *J. Res. NIST* 110:31, §3.2 and Eq. 11 | text | `H9` |
| Gems Sensors catalog pages: FS-925; FS-10798 (30-JUL-14) | text | `H10` |

The copies are in session scratch folders left by earlier rounds. Those folders are temporary and should be copied somewhere durable if the copies are wanted.

---

## 7. Not confirmed — excluded from the findings

| Item | Status |
|---|---|
| What Rudnick et al. (1986), Viswanathan (1997), Pulley (1997), Azzopardi et al. (1991) and Gonçalves et al. (2003, 2004) say about wall-film fraction or model ranking | Not opened. Abstract pages returned HTTP 403 in this pass |
| Lee & Chu (2003), Jirka (2004), Schatzmann & Policastro (1984): entrainment constants and any condensing-plume validation | Not opened |
| Meanley & Byers (1996) and Shynkaruk (1997) | Not opened; neither is a scientific publication |
| Seider, Seader & Lewin Eq. 19.15–19.18 in the book itself | The saved search snippets show the same coefficients and the 0.3–20 cP and 0.65–1.4 limits, but the OCR is partly illegible |
| Issue number of Leva (1992), *Chem. Eng. Prog.* 88:65–72 | The code says 88(7), the Part 3 plan says 88(1), and Haque's reference list gives only volume and pages |
| A mean free path for the 56% water-vapour quench gas | Not looked up; `H9` uses the air value |
| The Wilson–Geankoplis correlation used for Brownian capture in the packed bed (`packedbed.go:890-912`) and its stated range | Source not opened |
| EPA Table B-1 values used for 5/8" Pall rings and 1" ceramic Raschig rings | Not re-read in this pass |
| `make build-full`, `make e2e-live` | Not run |

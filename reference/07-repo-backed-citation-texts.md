# Dossier 07 — Repo-Backed Citation Texts for the Un-cited Inventory

**Baseline:** commit `13d5d81` (`main`). **Date:** 2026-12-14. **Go code modified:** none.

This dossier indexes the **26 verbatim, license-verified citation text files** added to [`reference/sources/`](sources/) and reconciles them against the 1,374-item un-cited inventory in [`docs/UNCITED_INVENTORY.md`](../docs/UNCITED_INVENTORY.md) and [`docs/uncited_inventory.csv`](../docs/uncited_inventory.csv).

---

## 1. The Repo-Addable Citation Rule

Under the strict repo-backing rule applied here, **a citation reference only counts if its verbatim supporting text can legally be committed into this MIT-licensed repository and is physically stored under [`reference/sources/`](sources/):**

1. **First-hand verification:** Every source was downloaded directly from its canonical server and read from the full PDF, XML, HTML, JSON, or source file (never from search snippets, abstracts, or memory). Scanned pages lacking clean OCR (*U.S. Standard Atmosphere, 1976*, *EPA Cost Manual 7th Ed. Table B-1*, and *NACA Report 1135* p. 616) were visually verified from rendered page images.
2. **MIT-compatible legal license:** Only three license classes are permitted in `reference/sources/`:
   - **`US-PD`** — U.S. Federal Government works in the public domain under 17 U.S.C. § 105 or non-copyrightable federal regulations (eCFR), excluding NIST Standard Reference Data compilations covered by 15 U.S.C. § 290e.
   - **`CC-BY-4.0`** — Creative Commons Attribution 4.0 International, verified directly in the publisher's page or Europe PMC full-text XML (`https://creativecommons.org/licenses/by/4.0/`). Any `CC-BY-NC` (NonCommercial) or `CC-BY-ND` article is **excluded**.
   - **`MIT`** — Open-source scientific reference libraries (`CoolProp`, `CalebBell/chemicals`, `CalebBell/fluids`, `CalebBell/ht`), with full verbatim MIT copyright and permission notices preserved in each source file.
3. **Repo-resident text:** Every counted inventory row in [`docs/uncited_inventory.csv`](../docs/uncited_inventory.csv) populates both `repo_source_file` (verified to exist on disk) and `source_license`.

---

## 2. License Audit of Part 5 Sources (`06-uncited-inventory-sources.md`)

[`06-uncited-inventory-sources.md`](06-uncited-inventory-sources.md) recorded 13 external sources opened in Part 5 whose downloaded copies were discarded in a temporary session scratch folder (*"Nothing was copied into the repository"*). Re-auditing those 13 sources directly against their legal notices gave the following disposition:

| Part 5 Tag | Source | Verified Legal Status | Repo-Addable? | Disposition & Replacement |
|---|---|---|---|---|
| `N1` | NIST CODATA 2022 (`physics.nist.gov`) | `US-PD` (17 U.S.C. § 105; SI defined constants) | **Yes** | Kept verbatim in [`S01`](sources/S01-nist-codata-2022.md) |
| `N2` | NIST Chemistry WebBook species pages (**SRD 69**) | **Copyrighted** by U.S. Secretary of Commerce under **15 U.S.C. § 290e** (verified from NIST copyright notice) | **No** | **Disqualified**; replaced by MIT `CoolProp` ([`S24`](sources/S24-coolprop-mit-reference-eos.md)), MIT `chemicals` ([`S25`](sources/S25-chemicals-mit-iapws95-and-properties.md)), and `US-PD` PubChem ([`S13`](sources/S13-osha-and-pubchem-hazard-and-chem-data.md)) |
| `N3` | NIST Chemistry WebBook water fluid tables (**SRD 69**) | **Copyrighted** under **15 U.S.C. § 290e** | **No** | **Disqualified**; replaced by MIT `chemicals/iapws.py` exact IAPWS-95 Helmholtz EOS evaluation across `273.16–453.15 K` ([`S25`](sources/S25-chemicals-mit-iapws95-and-properties.md)) |
| `N4` | Kim et al. (2005), *J. Res. NIST* 110(1):31–54 | `US-PD` (17 U.S.C. § 105; NIST federal authors) | **Yes** | Kept verbatim in [`S03`](sources/S03-nist-kim-2005-mean-free-path.md) |
| `N5` | Goldberg & Parker (1985), *J. Res. NBS* 90(5):341–358 | `US-PD` (17 U.S.C. § 105; NBS federal authors) | **Yes** | Kept verbatim in [`S04`](sources/S04-nist-goldberg-parker-1985-so2.md) |
| `E1` | EPA Cost Manual Sec. 5.2 Ch. 1 (6th Ed., 2002) | `US-PD` (17 U.S.C. § 105) | **Yes** | Kept & expanded with **7th Ed. (May 2021)** incl. Table B-1 & Table C-1 in [`S05`](sources/S05-epa-cost-manual-packed-towers.md) |
| `E2` | EPA Cost Manual Sec. 6 Ch. 2 (6th Ed., 2002) | `US-PD` (17 U.S.C. § 105) | **Yes** | Kept & expanded (Eq. 2.18 Calvert, Eq. 2.40 `6356`, `0.075 lb/ft³`) in [`S06`](sources/S06-epa-cost-manual-wet-pm-scrubbers.md) |
| `P1` | PubChem / NIH NLM HSDB federal records | `US-PD` (verified from `ncbi.nlm.nih.gov/home/about/policies/`; audited to federal-agency entries only) | **Yes** | Kept & expanded with OSHA `chemicaldata/462` and federal PubChem records in [`S13`](sources/S13-osha-and-pubchem-hazard-and-chem-data.md) |
| `D1`, `D2` | Allegheny Ludlum & United Performance Metals 316L datasheets | **Copyrighted** commercial datasheets | **No** | **Disqualified**; 316L density (`8,000 kg/m³`) and melting range (`2,552–2,615 °F`) replaced by `CC-BY-4.0` [`S20`](sources/S20-316l-stainless-pmc8128905-ccby.md). Air-oxidation scaling threshold (`1,600–1,700 °F`) remains unbacked (`U0074` = `PARTIAL`). |
| `K1` | Kumar dissertation (`arXiv:1501.05333`) | Default arXiv non-exclusive license (not CC-BY) | **No** | **Disqualified**; Ergun constants `150` & `1.75` replaced by `CC-BY-4.0` `PMC8226772` ([`S15`](sources/S15-ergun-pmc8226772-ccby.md)) + MIT `fluids/packed_bed.py` ([`S26`](sources/S26-fluids-and-ht-mit-engineering-correlations.md)) |
| `G1`, `A1`, `C1` | Guerra (2011), Alonso (2001), Costa (2004) on SciELO | **`CC-BY-NC 4.0`** (NonCommercial, verified directly on SciELO DOI pages) | **No** | **Disqualified**; incompatible with MIT repo. No PD/CC-BY/MIT replacement found -> **`U0108` marked `EXCLUDED-LICENSE`** and removed from the repo-backed count. |

Additionally, Europe PMC XMLs checked during research that lacked a `creativecommons.org/licenses/by/` grant (e.g., `PMC12169690` ACS, `PMC8459388` Elsevier) were rejected and never quoted.

---

## 3. Summary Counts (CSV Bijection Verified)

| Status | Part 5 (`06` temp scratch) | Repo-Backed (`S01`–`S26`) | Physics Core (`U0001`–`U0120`) | Notes |
|---|---:|---:|---:|---|
| **`MATCH`** | 41 | **82** | 24 | Every row has verbatim text in `reference/sources/` |
| **`PARTIAL`** | 5 | **31** | 18 | Includes `U0362`–`U0364` (80–180 °C drift), `U0338` (Nairobi), `U0071` (CO IDLH), `U0041` (ceramic voidage) |
| **`DIFFERS`** | 7 | **9** | 6 | Part 5's 7 + `U0797` (`360.9` vs `341.0 m²/m³`) + `U0870` (`0.68` vs `0.74`) |
| **Total Repo-Backed** | *(0 in repo)* | **122** | **48** | **100% backed by `US-PD`, `CC-BY-4.0`, or `MIT` files in `reference/sources/`** |
| **`EXCLUDED-LICENSE`** | — | **1** | 1 | `U0108` (`CC-BY-NC 4.0` SciELO; not counted as repo-backed) |
| **`NOT FOUND`** | 7 | **0** | 0 | All 7 Part 5 `NOT FOUND` items resolved (`5 MATCH`, `2 PARTIAL`) |
| **`UNCHECKED`** | 1,314 | **1,251** | 71 | Mostly design picks, tuning gains, cost fits, or paywalled-only handbooks/catalogs |
| **Total Inventory Rows** | **1,374** | **1,374** | **120** | Exact row preservation in `docs/uncited_inventory.csv` |

*(Plus [`S04`](sources/S04-nist-goldberg-parker-1985-so2.md), which stores the verbatim `US-PD` text of Goldberg & Parker 1985 for the cited-but-mismatched SO₂ equilibrium constants at `pkg/scrubber/packedbed.go:384-407` outside the un-cited CSV.)*

---

## 4. Index of Repo-Resident Verbatim Source Files (`reference/sources/`)

### U.S. Federal Public Domain (`US-PD`, 13 files)

| Tag | File | Source | Covered Inventory Items |
|---|---|---|---|
| `S01` | [`S01-nist-codata-2022.md`](sources/S01-nist-codata-2022.md) | NIST CODATA 2022 (`allascii.txt`) | `U0052`, `U0115`, `U0116`, `U0117`, `U1353`, `U1364` |
| `S02` | [`S02-us-standard-atmosphere-1976.md`](sources/S02-us-standard-atmosphere-1976.md) | NOAA/NASA/USAF *U.S. Standard Atmosphere, 1976* (NTRS `19770009539`, visually verified) | `U0014`, `U0059`, `U0115`, `U0116`, `U0323`, `U0327`, `U0329`, `U0338`, `U1216`, `U1353` |
| `S03` | [`S03-nist-kim-2005-mean-free-path.md`](sources/S03-nist-kim-2005-mean-free-path.md) | Kim et al. (2005), *J. Res. NIST* 110(1):31–54 | `U0012`, `U0076`, `U0133` |
| `S04` | [`S04-nist-goldberg-parker-1985-so2.md`](sources/S04-nist-goldberg-parker-1985-so2.md) | Goldberg & Parker (1985), *J. Res. NBS* 90(5):341–358 | *(Cited discrepancy: `packedbed.go:384-407`)* |
| `S05` | [`S05-epa-cost-manual-packed-towers.md`](sources/S05-epa-cost-manual-packed-towers.md) | U.S. EPA Cost Manual Sec. 5.2 Ch. 1 (6th Ed. 2002 & 7th Ed. May 2021, Tables B-1 & C-1) | `U0016`, `U0020`, `U0033`, `U0066`, `U0067`, `U0106`, `U0304`, `U0505`, `U0583`, `U0751`, `U0762`, `U0783`, `U0795`, `U0797`, `U0802`, `U1008` |
| `S06` | [`S06-epa-cost-manual-wet-pm-scrubbers.md`](sources/S06-epa-cost-manual-wet-pm-scrubbers.md) | U.S. EPA Cost Manual Sec. 6 Ch. 2 (6th Ed., EPA/452/B-02-001) | `U0030`, `U0065`, `U0077`, `U0078`, `U0082`, `U0104`, `U0289`, `U0767`, `U0781`, `U0817`, `U0819`, `U1363` |
| `S07` | [`S07-epa-ap42-coal-and-wood-fuels.md`](sources/S07-epa-ap42-coal-and-wood-fuels.md) | U.S. EPA AP-42 Sec. 1.1 (Bituminous Coal) & Sec. 1.6 (Wood Residue) | `U0055`, `U0057` |
| `S08` | [`S08-doe-condensing-hx-verhoff-banchero.md`](sources/S08-doe-condensing-hx-verhoff-banchero.md) | U.S. DOE/NETL OSTI `1037725` (Levy et al., Verhoff–Banchero Eq. 1 & Colburn–Hougen) | `U0050`, `U0991` |
| `S09` | [`S09-doe-fan-system-sourcebook.md`](sources/S09-doe-fan-system-sourcebook.md) | U.S. DOE *Improving Fan System Performance* (`DOE/GO-102003-1294`, OSTI `15003715`) | `U0005`, `U0008`, `U1363` |
| `S10` | [`S10-doe-hanna-1982-and-epa-aermod-plumes.md`](sources/S10-doe-hanna-1982-and-epa-aermod-plumes.md) | Hanna, Briggs & Hosker (1982, `DOE/TIC-11223`) & EPA AERMOD MFD (Eq. 91) | `U0611`, `U1211` |
| `S11` | [`S11-nasa-brokaw-naca1135-sp8072.md`](sources/S11-nasa-brokaw-naca1135-sp8072.md) | NASA TN D-4496 (Brokaw 1968), NACA Report 1135 (1953, p. 616), NASA SP-8072 (1971) | `U0031`, `U0400`, `U0401`, `U0405`, `U1078`, `U1192`, `U1200` |
| `S12` | [`S12-ecfr-federal-regulations.md`](sources/S12-ecfr-federal-regulations.md) | eCFR 40 CFR § 403.5(b), 40 CFR § 63.11444, 29 CFR § 1910.1000 Table Z-1 | `U0071`, `U1147`, `U1248` |
| `S13` | [`S13-osha-and-pubchem-hazard-and-chem-data.md`](sources/S13-osha-and-pubchem-hazard-and-chem-data.md) | OSHA Chemical Data 462 (CO) & PubChem federal-only records (CAMEO/EPA/NIOSH/USCG/DOE PAC/NLM HSDB) | `U0031`, `U0058`, `U0071`, `U0119`, `U0340`–`U0343`, `U1114`–`U1116`, `U1119`, `U1122`, `U1123` |

### Creative Commons Attribution 4.0 International (`CC-BY-4.0`, 10 files)

| Tag | File | Source | Covered Inventory Items |
|---|---|---|---|
| `S14` | [`S14-flagiello-2021-packed-bed-ccby.md`](sources/S14-flagiello-2021-packed-bed-ccby.md) | Flagiello et al. (2021), *ChemEngineering* 5(3):43 (Tables 1 & 4) | `U0034`, `U0041`, `U0105`, `U0794`, `U0869`, `U0870` |
| `S15` | [`S15-ergun-pmc8226772-ccby.md`](sources/S15-ergun-pmc8226772-ccby.md) | *Materials* 2021 (`PMC8226772`) — Ergun (1952) constants `150`, `1.75` | `U0028` |
| `S16` | [`S16-haaland-pmc8964684-pmc13817025-ccby.md`](sources/S16-haaland-pmc8964684-pmc13817025-ccby.md) | *Sci. Rep.* 2022 (`PMC8964684`) & *Biotechnol. Bioeng.* 2026 (`PMC13817025`) — Haaland (1983) | `U0013` |
| `S17` | [`S17-schiller-ranz-spalding-pmc8597718-ccby.md`](sources/S17-schiller-ranz-spalding-pmc8597718-ccby.md) | *Phys. Fluids* 2021 (`PMC8597718`) — Schiller–Naumann, Ranz–Marshall, Spalding $B_T$ | `U0124`, `U0130`, `U0131` |
| `S18` | [`S18-stokes-einstein-cunningham-pmc13788993-ccby.md`](sources/S18-stokes-einstein-cunningham-pmc13788993-ccby.md) | Tsalikis et al. (2026), *J. Nanopart. Res.* (`PMC13788993`) — Stokes–Einstein–Cunningham | `U0139` |
| `S19` | [`S19-vogel-water-viscosity-pmc10027447-ccby.md`](sources/S19-vogel-water-viscosity-pmc10027447-ccby.md) | *Biophys. J.* 2023 (`PMC10027447`) & *J. Fungi* 2021 (`PMC7915640`) — Vogel water viscosity | `U0099` |
| `S20` | [`S20-316l-stainless-pmc8128905-ccby.md`](sources/S20-316l-stainless-pmc8128905-ccby.md) | *Sci. Rep.* 2021 (`PMC8128905`) & *Materials* 2026 (`PMC13514712`) — 316L density & solidus/liquidus | `U0074`, `U1264` |
| `S21` | [`S21-wood-ash-and-soot-density-ccby.md`](sources/S21-wood-ash-and-soot-density-ccby.md) | *Materials* 2026 (`PMC13412870`) & *Toxics* 2023 (`PMC10748019`) — WFA & black-carbon density | `U0120`, `U0152` |
| `S22` | [`S22-so2-so3-oxidation-and-biomass-fuels-ccby.md`](sources/S22-so2-so3-oxidation-and-biomass-fuels-ccby.md) | *Sci. Rep.* 2024 (`PMC10704640`, `PMC11680580`) & *Molecules* 2026 (`PMC13860780`) | `U0049`, `U0056`, `U0057`, `U0068` |
| `S23` | [`S23-lighthill-and-alduchov-ccby.md`](sources/S23-lighthill-and-alduchov-ccby.md) | *Sensors* 2020 (`PMC7570753`) & *Bull. Volcanol.* 2014 (`PMC4456075`) — Lighthill $v^8$ & Alduchov | `U0655`, `U1078`, `U1209` |

### MIT-Licensed Scientific Reference Libraries (`MIT`, 3 files)

| Tag | File | Source | Covered Inventory Items |
|---|---|---|---|
| `S24` | [`S24-coolprop-mit-reference-eos.md`](sources/S24-coolprop-mit-reference-eos.md) | `CoolProp/CoolProp` reference EOS fluid JSONs (Span, Wagner, Lemmon, Thol, Gao) | `U0014`, `U0095`, `U1216` |
| `S25` | [`S25-chemicals-mit-iapws95-and-properties.md`](sources/S25-chemicals-mit-iapws95-and-properties.md) | `CalebBell/chemicals` (`iapws.py` exact IAPWS-95, `elements.py`, ATcT 1.112, CCCBDB dipoles, `lennard_jones.py`) | `U0031`, `U0032`, `U0054`, `U0058`, `U0095`–`U0098`, `U0118`, `U0122`, `U0128`, `U0340`–`U0343`, `U0362`–`U0364`, `U0366`, `U0369`, `U0461`, `U0470`, `U0973`, `U0981`, `U0985`, `U1114`–`U1116`, `U1119`, `U1123`, `U1209`, `U1213`–`U1215`, `U1217` |
| `S26` | [`S26-fluids-and-ht-mit-engineering-correlations.md`](sources/S26-fluids-and-ht-mit-engineering-correlations.md) | `CalebBell/fluids` (`friction.py`, `packed_bed.py`, `piping.py`, `compressible.py`, `atmosphere.py`) & `CalebBell/ht` (`core.py` LMTD) | `U0009`, `U0013`, `U0028`, `U0405`, `U0788`, `U0995` |

---

## 5. Resolution of All Part 5 Open / `NOT FOUND` Items & Newly Surfaced Findings

1. **All 7 Part 5 `NOT FOUND` items resolved:**
   - `U0050` (**Verhoff–Banchero acid dew point**, `packedbed.go:1123`): **MATCH** — exact digit-for-digit match ($\times 1000$) to DOE/NETL OSTI `1037725` Ch. 3 Eq. (1) ([`S08`](sources/S08-doe-condensing-hx-verhoff-banchero.md)).
   - `U0099` (**Vogel liquid water viscosity**, `shomate.go:527`): **MATCH** — exact formula and constants (`2.414e-5 Pa·s`, `247.8 K`, `140 K`) verbatim in `CC-BY-4.0` `PMC10027447` ([`S19`](sources/S19-vogel-water-viscosity-pmc10027447-ccby.md)).
   - `U0323`, `U0327`, `U0329` (**Kathmandu, Tonalá/Puebla, Cusco ambient pressures**): **MATCH** — within `0.02%–0.25%` of *U.S. Standard Atmosphere, 1976* Table I & Eq. (33a) ([`S02`](sources/S02-us-standard-atmosphere-1976.md)).
   - `U0338` (**Nairobi `83,500 Pa` @ `1,660 m`**): **PARTIAL** — *U.S. Standard Atmosphere, 1976* Eq. (33a) gives `82,913 Pa` at `1,660 m` (coded `83,500 Pa` corresponds to `1,603 m`, `+0.71%` high) and `81,545 Pa` at `1,795 m` (matching the code comments' `81.5 kPa` at `1,795 m`), revealing an internal code/comment discrepancy ([`S02`](sources/S02-us-standard-atmosphere-1976.md)).
   - `U0071` (**CO warning & NIOSH IDLH `1,200 ppm`**): **PARTIAL** — OSHA `chemicaldata/462` ([`S13`](sources/S13-osha-and-pubchem-hazard-and-chem-data.md)) confirms NIOSH IDLH `1,200 ppm` (and 29 CFR § 1910.1000 PEL `50 ppm` in [`S12`](sources/S12-ecfr-federal-regulations.md)), resolving the Part 5 NIOSH HTTP 403 block; the reduction-firing exhaust band `10,000–50,000 ppm CO` remains unsourced.
2. **All 6 scientific "Not confirmed" items in Part 5 resolved:**
   - `U0095` (`speciesConstantsTable` `Zc` & dipoles): upgraded to **MATCH** via [`S24`](sources/S24-coolprop-mit-reference-eos.md) + [`S25`](sources/S25-chemicals-mit-iapws95-and-properties.md).
   - `U0058` (sulfur molar mass `0.032065`): upgraded to **MATCH** via IUPAC `S = 32.065` in [`S25`](sources/S25-chemicals-mit-iapws95-and-properties.md).
   - `U0362`, `U0363`, `U0364` (`frugal.go:655-657` `satSteamProps` across `80–180 °C`): evaluated against exact IAPWS-95 ([`S25`](sources/S25-chemicals-mit-iapws95-and-properties.md)). At `180 °C`, errors reach **`-0.46%` (`hf`)**, **`+0.64%` (`hg`)**, and **`-0.85%` (`sf`)**, exceeding the code comment's `< 0.25%` claim above `~132–165 °C` -> all three classified **`PARTIAL`**.
3. **Newly surfaced discrepancies (`DIFFERS` / `PARTIAL`):**
   - `U0797` (`options.go:864`, 5/8" PP Pall `specAreaM2M3 = 341.0`): EPA Cost Manual 7th Ed. Table B-1 ([`S05`](sources/S05-epa-cost-manual-packed-towers.md)) gives `110 ft²/ft³ = 360.9 m²/m³` (`5.5%` higher) -> **`DIFFERS`**.
   - `U0870` (`options.go:1713`, 1" ceramic Raschig voidage `0.74`): Flagiello et al. (2021) Table 4 ([`S14`](sources/S14-flagiello-2021-packed-bed-ccby.md)) gives `0.68` -> **`DIFFERS`**.
   - `U0041` (`packedbed.go:771`, ceramic voidage test `<= 0.78`): holds for 10–38 mm ceramic Raschig/Berl/Intalox (`0.64–0.78`), but fails for 50 mm ceramic Raschig (`0.83`) and 38–50 mm ceramic Hiflow/Pall (`0.788–0.809`) in Flagiello Table 4 ([`S14`](sources/S14-flagiello-2021-packed-bed-ccby.md)) -> **`PARTIAL`**.
   - `U0096` (`shomate.go:300`, `WaterPsat` 5th-degree residual): confirmed against exact IAPWS-95 ([`S25`](sources/S25-chemicals-mit-iapws95-and-properties.md)) to reduce error from `4.76e-5` to `<= 1.01e-7` across `300–373.15 K` -> **`MATCH`**.

---

## 6. Why the Remaining 1,252 Items Are Not Repo-Backed

The remaining **1,251 `UNCHECKED`** items (plus `1 EXCLUDED-LICENSE` item, `U0108`) fall into two distinct groups:

1. **Project-specific engineering & software choices (vast majority):** Safety factors, column/quench minimum dimensions, clamp bounds, PID loop gains and filter constants (`internal/control/`), equipment pricing tables and weight fits (`pkg/studio/cots.go`, `frugal.go`, `options.go`, `plan.go`, `pkg/cad/bom.go`), and studio guidance text heuristics. These are internal project choices rather than external physical constants.
2. **Copyrighted, paywalled, or NC-licensed technical literature that cannot legally be added to an MIT repository:**
   - Commercial handbooks and monographs (*Perry's Chemical Engineers' Handbook*, *Poling, Prausnitz & O'Connell 5th Ed.*, *Strigle*, *Sinnott & Towler*, *Idelchik*, *Balje*, *ASHRAE Handbooks*, *ACGIH Industrial Ventilation*, *Olsen's The Kiln Book*).
   - Closed consensus standards (*ASME BPVC*, *NFPA 54/86/211*, *UL 103/959*, *AMCA 201/210*, *NEMA MG 1*, *IMC/IFGC*).
   - Commercial vendor catalogs and datasheets (*Ward Burner Systems*, *New York Blower*, *Spraying Systems*, *Koch-Glitsch*, *Gems Sensors*, *Dwyer*, *Allegheny Ludlum*, *United Performance Metals*).
   - NonCommercial (`CC-BY-NC`) journal articles (SciELO `Guerra 2011`, `Alonso 2001`, `Costa 2004`) and paywalled primary papers (*Hikita 1977*, *Cornell 1960*, *Boll 1973*, *Stichlmair 1989*, *Buck 1981* over-ice coefficients).

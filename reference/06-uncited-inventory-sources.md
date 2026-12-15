# 06 — Sources Opened for the Part 5 Review and the Un-cited Inventory

**Used by:** [`docs/part-5-working-notes.md`](../docs/part-5-working-notes.md), [`docs/UNCITED_INVENTORY.md`](../docs/UNCITED_INVENTORY.md), [`docs/uncited_inventory.csv`](../docs/uncited_inventory.csv).
**Baseline:** commit `13d5d81`. **All sources accessed:** 2026-12-13.

This dossier records each source that was opened, how it was read, the passage or value that was read, and the code item it bears on. A source is listed here only if its own text was read. Sources that were looked for and could not be opened are in the last section and are not used anywhere.

The tags (`N1`, `E1`, ...) are the ones used in the inventory files. They are local to this dossier and do not continue the `[R-xx]` numbering of dossiers 01–05. Item IDs (`U0001`, ...) are rows of `docs/uncited_inventory.csv`.

## How the sources were read

| Evidence tag | Meaning |
|---|---|
| **[html]** | Page fetched with `curl`, tags stripped, text read |
| **[pdf-text]** | PDF fetched with `curl`, text layer extracted page by page, text read. Page numbers below are pages of the PDF file, not printed page labels |
| **[ocr]** | As [pdf-text], but the text layer is a scan's OCR and some symbols are garbled. The values are transcribed with the symbols restored; the digits are as in the text layer |
| **[json]** | Database record fetched as JSON and read |
| **[arith]** | Arithmetic from values read in the source, with the formula stated |

No page images were read in this pass, so equations that appear only as images (for example the Boll and Nukiyama–Tanasawa equations in `A1` and `C1`) were not read.

---

## N1 — NIST, CODATA recommended values of the fundamental physical constants (2022)

- **URL:** <https://physics.nist.gov/cgi-bin/cuu/Value?r> (also `?gn`, `?stdatm`, `?k`). **[html]**

| Constant | Value on the page | Code | Item | Result |
|---|---|---|---|---|
| Molar gas constant | 8.314 462 618... J mol⁻¹ K⁻¹ (exact) | `8.314462618` (`pkg/model/units.go:65`) | U0117 | Match |
| Standard acceleration of gravity | 9.806 65 m s⁻² (exact) | `9.80665` (`units.go:63`) | U0116 | Match |
| Standard atmosphere | 101 325 Pa (exact) | `101325.0` (`units.go:61`) | U0115 | Match |
| Boltzmann constant | 1.380 649 × 10⁻²³ J K⁻¹ (exact) | `1.380649e-23` (`pkg/scrubber/packedbed.go:1224`) | U0052 | Match |

## N2 — NIST Chemistry WebBook, NIST Standard Reference Database 69 (species pages)

- **URL pattern:** `https://webbook.nist.gov/cgi/cbook.cgi?ID=<CAS id>&Units=SI&Mask=4` (phase change), `Mask=1` (gas phase), `Mask=2` (condensed phase). **[html]**
- **Pages read:** N₂ `C7727379`, CO₂ `C124389`, H₂O `C7732185`, O₂ `C7782447`, HCl `C7647010`, SO₂ `C7446095`, CH₄ `C74828`, NaCl `C7647145`, Na₂CO₃ `C497198`, Ca(OH)₂ `C1305620`, K₂CO₃ `C584087`.

### Molecular weights

| Species | Page | Code | Result |
|---|---|---|---|
| N₂ | 28.0134 | 28.0134 (`pkg/thermo/shomate.go:61`) | Match |
| CO₂ | 44.0095 | 44.0095 | Match |
| H₂O | 18.0153 | 18.01528 | Match to the page's digits |
| O₂ | 31.9988 | 31.9988 | Match |
| HCl | 36.461 | 36.46094 | Match to the page's digits |
| SO₂ | 64.064 | 64.0638 | Match to the page's digits |
| NaCl | 58.443 | 0.0584428 kg/mol (`pkg/scrubber/scrubber.go:75`, `pkg/studio/frugal.go:457`) | Match to the page's digits |
| Na₂CO₃ | 105.9884 | 0.1059888 kg/mol (`frugal.go:458`) | Differs in the fourth decimal |
| Ca(OH)₂ | 74.093 | 0.074093 kg/mol (`frugal.go:459`) | Match |
| K₂CO₃ | 138.2055 | 0.138205 kg/mol (`frugal.go:460`) | Match to the code's digits |

The NaHCO₃ page (`C144558`) opened but printed no molecular weight in its text. Sulfur was not looked up.

### Critical constants (phase-change pages)

The pages list several literature values each. The values below are the ones closest to the code. Item U0095 (`pkg/thermo/shomate.go:55-107`).

| Species | Quantity | Page (reference shown on the page) | Code | Result |
|---|---|---|---|---|
| N₂ | T_c | 126.19 K (Jacobsen, Stewart, et al., 1986) | 126.192 K | Match to two decimals |
| N₂ | P_c | 33.978 bar (Jacobsen, Stewart, et al., 1986); 34.00 bar (Angus, de Reuck, et al., 1979) | 33.958 bar | Not matched |
| CO₂ | T_c | 304.18 K (Suehiro et al., 1996); 304.1 (Weber, 1989); 304.200 (Morrison, 1981) | 304.1282 K | Not matched exactly |
| CO₂ | P_c | 73.80 bar (Suehiro et al., 1996); 73.825 bar (Angus et al., 1976) | 73.773 bar | Not matched |
| H₂O | T_c | "647. ± 2. K", average of 7 values | 647.096 K | Consistent, not exact |
| H₂O | P_c | 220.64 bar (Sato et al., 1991; Aleksandrov, 1986; Sifner, 1985) | 220.64 bar | Match |
| O₂ | T_c | 154.58 K (Pentermann and Wagner, 1978; Wagner, Ewers, et al., 1976) | 154.581 K | Match |
| O₂ | P_c | 50.43 bar (Wagner, Ewers, et al., 1976) | 50.43 bar | Match |
| HCl | T_c | 324.68 K (Henderson, Lewis, et al., 1986) | 324.68 K | Match |
| HCl | P_c | 82.56 bar (Henderson, Lewis, et al., 1986) | 83.135 bar | Not matched (0.7% higher in code) |
| SO₂ | T_c | 430.34 K (Travers and Usher, 1906) | 430.8 K | Not matched |
| SO₂ | P_c | none listed | 78.84 bar | Not checked |

Critical compressibility and dipole moments were not checked. The code comment gives the Python `chemicals` library as the origin of this table; that library was not opened.

### Methane heat of combustion (gas-phase page)

- "Δ_cH° gas −890.7 ± 0.4 kJ/mol", Pittam and Pilcher, 1972; "−890.35 ± 0.30 kJ/mol", Prosen and Rossini, 1945.
- These are for liquid water as product. Subtracting 2 × 43.99 kJ/mol (heat of vaporization at 298.15 K from `N3`) gives 802.7 and 802.4 kJ/mol **[arith]**.
- **Code:** `methaneLHVJPerMol = 802300.0` (`pkg/scrubber/scrubber.go:41`), item U0054. **Result:** match within 0.05%.

## N3 — NIST Chemistry WebBook, Thermophysical Properties of Fluid Systems: water, saturation properties

- **URL:** <https://webbook.nist.gov/chemistry/fluid/> (saturation properties by temperature, water `C7732185`, default reference state; queried at 273.16 K, 298.15 K and 293.15–373.15 K in 10 K steps). **[html]**

| T (K) | Liquid density (kg/m³) | h liquid (kJ/kg) | h vapor (kJ/kg) | h_fg (kJ/kg) [arith] | Liquid C_p (J/(g K)) | Liquid viscosity (Pa s) |
|---|---|---|---|---|---|---|
| 273.16 | 999.79 | ≈ 0 | 2500.9 | 2500.9 | 4.2199 | 0.0017914 |
| 293.15 | 998.16 | 83.914 | 2537.4 | 2453.5 | 4.1844 | 0.0010016 |
| 298.15 | 997.00 | 104.83 | 2546.5 | 2441.7 | 4.1816 | 0.00089004 |
| 303.15 | 995.61 | 125.73 | 2555.5 | 2429.8 | 4.1801 | 0.00079722 |
| 313.15 | 992.18 | 167.53 | 2573.5 | 2406.0 | 4.1796 | 0.00065272 |
| 323.15 | 988.00 | 209.34 | 2591.3 | 2382.0 | 4.1815 | 0.00054650 |
| 333.15 | 983.16 | 251.18 | 2608.8 | 2357.6 | 4.1851 | 0.00046602 |
| 343.15 | 977.73 | 293.07 | 2626.1 | 2333.0 | 4.1902 | 0.00040353 |
| 353.15 | 971.77 | 335.01 | 2643.0 | 2308.0 | 4.1969 | 0.00035404 |
| 363.15 | 965.30 | 377.04 | 2659.5 | 2282.5 | 4.2053 | 0.00031417 |
| 373.15 | 958.35 | 419.17 | 2675.6 | 2256.4 | 4.2157 | 0.00028158 |

Saturated vapor C_p: 1.8844 J/(g K) at 273.16 K, 1.9059 at 293.15 K.

| Code item | Code value | Comparison | Result |
|---|---|---|---|
| U0097 `waterHfg298JPerMol` (`pkg/thermo/shomate.go:353`) | 43,987.9 J/mol | 2441.67 kJ/kg × 18.01528 g/mol = 43,987 J/mol | Match |
| U0098 `liquidWaterCpJPerMolK` (`shomate.go:355`) | 75.34 J/(mol K) | 4.1816 × 18.01528 = 75.33 | Match |
| U0118 `WaterDensity` (`pkg/model/units.go:67`) | 998.2 kg/m³ | 998.16 at 293.15 K | Match |
| U0099 liquid viscosity formula `2.414e-5 * 10^(247.8/(T-140))` (`shomate.go:527`) | 1.0018e-3 at 293.15 K; 3.510e-4 at 353.15 K; 2.790e-4 at 373.15 K | +0.02%, −0.9%, −0.9% against the table | Values agree within 1%. No source for the formula itself was found |
| `frugal.go:1317`, `plan.go:1099` latent heat | 2260 kJ/kg | 2256.4 at 373.15 K | Match within 0.2% |
| `plan.go:1140` latent heat of condensation | 2340 kJ/kg | 2333.0 at 343.15 K, 2357.6 at 333.15 K | Match (about 67 °C) |
| `chimney_spray.go:227` `hfg` | 2,310,000 J/kg | 2308.0 kJ/kg at 353.15 K | Match |
| `urban.go:781` `hFg0J` | 2,501,000 J/kg | 2500.9 kJ/kg at 273.16 K | Match |
| `urban.go:779` `cpVapJ` | 1890 J/(kg K) | 1.8844 at 273.16 K, 1.9059 at 293.15 K | Match |
| `urban.go:780` `cpLiqJ`, `frugal.go:679` `cpFeedWater` | 4186 J/(kg K) | 4.1844 at 293.15 K | Match |
| `chimney_spray.go:189` `rhoL` | 1000 kg/m³ | 998.16 at 293.15 K, 958.35 at 373.15 K | Match at ambient |
| `frugal.go:655` saturated-liquid enthalpy fit `4.180 t + 0.00022 t²` | 83.69 / 251.59 / 420.2 kJ/kg at 20 / 60 / 100 °C | −0.27% / +0.16% / +0.25% | Match. Not checked above 100 °C; the function claims 80–180 °C |
| `frugal.go:656` saturated-vapor enthalpy fit `2504.0 + 1.84 t − 0.00124 t²` | 2609.9 / 2675.6 kJ/kg at 60 / 100 °C | 2608.8 / 2675.6 | Match. Not checked above 100 °C |

## N4 — Kim, Mulholland, Kukuck & Pui (2005)

- **Citation:** Kim, J. H., Mulholland, G. W., Kukuck, S. R., & Pui, D. Y. H. (2005). Slip correction measurements of certified PSL nanoparticles using a nanometer differential mobility analyzer (Nano-DMA) for Knudsen number from 0.5 to 83. *J. Res. Natl. Inst. Stand. Technol.* 110(1):31–54.
- **URL:** <https://nvlpubs.nist.gov/nistpubs/jres/110/1/j110-1kim.pdf>. **[pdf-text]**, 24 pages.
- **PDF p. 1:** "C = 1 + Kn (α + β exp(–γ/Kn)), with α = 1.165, β = 0.483, and γ = 0.997."
- **PDF p. 3:** "We have used a mean free path of 67.3 nm at a standard temperature of 23 ºC and a standard ..." and, in the Table 1 caption, "All parameters were modified for the mean free path of 67.3 nm at 101.3 kPa and 23 ºC".
- **Bears on:** U0076 `DefaultMeanFreePathM = 6.6e-8` (`pkg/scrubber/venturi.go:17`). The paper's temperature relation, read in the Part 4 pass (`docs/part-4-working-notes.md`, `H9`), gives 66.4 nm at 20 °C **[arith]**. **Result:** match.
- **Not a match for:** the slip constants in `CunninghamSlip` (`venturi.go:63`), which are 1.257, 0.4 and 1.1 and are cited in the code to Davies (1945).

## N5 — Goldberg & Parker (1985)

- **Citation:** Goldberg, R. N., & Parker, V. B. (1985). Thermodynamics of solution of SO₂(g) in water and of aqueous sulfur dioxide solutions. *J. Res. Natl. Bur. Stand.* 90(5):341–358.
- **URL:** <https://nvlpubs.nist.gov/nistpubs/jres/090/jresv90n5p341_A1b.pdf>. **[ocr]**, 18 pages.
- **PDF p. 1 (abstract):** for SO₂(g) = SO₂(aq), "the selected 'best' values are: K = 1.23 ± 0.05 mol kg⁻¹ bar⁻¹, ΔG° = −0.51 ± 0.10 kJ mol⁻¹, ΔH° = −26.97 ± 0.30 kJ mol⁻¹".
- **PDF p. 3:** "we have selected the data of Huss and Eckert [24], K_A = 0.0139 ± 0.004 mol kg⁻¹".
- **PDF p. 4:** "We adopt a value of ΔH_A = −17.80 ± 0.40 kJ mol⁻¹".
- **PDF p. 5:** "a value of −3.65 ± 0.10 kJ mol⁻¹ is adopted" for the second ionization; "the tentative selected values are: K = (6.5 ± 0.5) × 10⁻⁸ mol kg⁻¹"; "It will later be necessary to modify ΔG° ... resulting in a predicted K of (6.72 ± 0.5) × 10⁻⁸ mol kg⁻¹."
- **Bears on:** `ComputeSO2EquilibriumBackPressurePPM` (`pkg/scrubber/packedbed.go:384-407`), which cites this paper. This is a cited item, not an un-cited one.

| Quantity | Code | Paper | Result |
|---|---|---|---|
| Henry constant, 298.15 K | 1.23 | 1.23 ± 0.05 mol kg⁻¹ bar⁻¹ | Match |
| Enthalpy of solution | −26.15 kJ/mol | −26.97 ± 0.30 | Differs |
| First ionization constant | 0.0139 | 0.0139 | Match |
| First ionization enthalpy | −17.4 kJ/mol | −17.80 ± 0.40 | Differs |
| Second ionization constant | 6.5e-8 | (6.5 ± 0.5)e-8 tentative; (6.72 ± 0.5)e-8 adjusted | Match to the tentative value |
| Second ionization enthalpy | −12.1 kJ/mol | −3.65 ± 0.10 | Differs |

Effect of the second-ionization enthalpy at 357.5 K, using the code's own constant-enthalpy form `K(T) = K(298.15) · exp(−(ΔH/R)(1/T − 1/298.15))` **[arith]**: 6.5e-8 × 0.4447 = 2.89e-8 (pK 7.54, the value the tool prints) with −12.1 kJ/mol; 6.5e-8 × 0.7832 = 5.09e-8 (pK 7.29) with −3.65 kJ/mol. The paper also gives heat-capacity terms, which this arithmetic ignores. Where the coded enthalpies come from was not established.

## E1 — U.S. EPA, Air Pollution Control Cost Manual, Section 5.2 Chapter 1

- **Citation:** U.S. EPA, *EPA Air Pollution Control Cost Manual*, 6th ed., EPA/452/B-02-001, Section 5 (SO₂ and Acid Gas Controls), Section 5.2 (Post-Combustion Controls), Chapter 1, "Wet Scrubbers for Acid Gas".
- **URL:** <https://www.epa.gov/sites/default/files/2020-07/documents/cs5-2ch1.pdf>. **[pdf-text]**, 60 pages.

| PDF page | Passage | Bears on | Result |
|---|---|---|---|
| 11 | "Most packed towers operate at 60 to 70 percent of the gas flooding velocity, as it is not practical to operate a tower in a flooded condition." | U0016 `packedBedMaxFloodPct = 75.0`; U0066 flood warning at 70; `cots.go:1385`, `guide.go:71`, `plan.go:1410`, `options.go:445, 684, 959` | Match |
| 19–20 | "To prevent flooding, the column is operated at a fraction of G_sfr,i. The value of f typically ranges from 0.60 to 0.75." | same | Match |
| 20 | "As a rule of thumb, the diameter of the column should be at least 15 times the size of the packing used in the column. If this is not the case, the column diameter should be recalculated using a smaller diameter packing." | U0067 column-to-packing limit of 15 (`scrubber.go:353`) | Match |
| 20 | "(L_sfr,i)min = MWR ρ_L a (1.24) where MWR is defined as the minimum wetting rate (ft²/hr), and a is the surface area to volume ratio of the packing (ft²/ft³). An MWR value of 0.85 ft²/hr is recommended for ring packings larger than 3 inches and for structured grid packings. For other packings, an MWR of 1.3 ft²/hr is recommended." | U0020 `packedBedMinWettingFlux = 0.0014` m/s | Differs |
| 11 | "The pressure drop in a packed tower generally ranges from 0.5 to 1.0 in. H2O/ft of packing." | Not tied to a listed item. The default design prints 2.09 inWC over a 1.55 m bed | Recorded only |
| 9 | "Liquid redistributors are generally required for every 8 to 20 feet of random packing depth." | Not tied to a listed item | Recorded only |

Arithmetic for the wetting-rate row **[arith]**: a = 207 m²/m³ = 63.1 ft²/ft³; 1.3 × 63.1 = 82.0 ft/hr = 25.0 m³/(m² h). The coded 0.0014 m/s is 5.0 m³/(m² h).

## E2 — U.S. EPA, Air Pollution Control Cost Manual, Section 6 Chapter 2

- **Citation:** U.S. EPA, *EPA Air Pollution Control Cost Manual*, 6th ed., EPA/452/B-02-001, Section 6 (Particulate Matter Controls), Chapter 2, "Wet Scrubbers for Particulate Matter" (Mussatti & Hemmer).
- **URL:** <https://www.epa.gov/sites/default/files/2020-07/documents/cs6ch2.pdf>. **[pdf-text]**, 62 pages.

| PDF page | Passage | Bears on | Result |
|---|---|---|---|
| 19 | "Liquid flow rates between 7 and 10 gal/1000 ft3 give optimum performance. L/G ratios in this range produce fairly constant collection efficiencies given a constant pressure drop [13]." | U0104 default venturi L/G 0.0012 m³/m³ = 9.0 gal/1000 ft³ **[arith]**; `options.go:617` (0.0012), `options.go:1113` (0.001 = 7.5 gal/1000 ft³) | Match |
| 20 | "The highest gas velocity occurs at the center point of the narrowest cross-section, generally ranging from 45 to 150 meters per second (m/s) (150 to 500 feet per second (ft/s)). The resulting pressure loss of the gas stream across the venturi is in the range of 10 to 80 in w.c." | U0065 "recommended studio range" 50–90 m/s (`scrubber.go:341`) | Partial: the coded band is inside the range but is not stated in the source |
| 22 | "For a cylindrical throat, a throat length to throat diameter ratio of 3:1 is the minimum recommended [13]." | U0082 throat length `max(0.08, 1.5*throatDiam)` (`venturi.go:560`) | Differs |
| 40 | "A relationship between C and L/G was developed for venturis with a 30° converging section, a 10° to 12° diverging section, and a gas density of 0.06 lb/ft3 [12]" | U0077, U0078 converging 25° and diverging 7° included angles (`venturi.go:20-21`) | Differs. This is the only angle statement found in the chapter, and it describes a correlation's basis, not a recommendation |
| 18 | "Mist eliminators remove between 90% and 99% of the liquid droplets from the waste gas stream [1]." | `cots.go:1079` text "captures >99% entrained mist droplets" | Differs |
| 18 | "Pressure drop across a mist eliminator is low, 0.5 to 1.0 inches of water column (in w.c.)" | U0030 demister pressure drop (`packedbed.go:122-128`); the default design prints 0.25 inWC and the floor is 35 Pa (0.14 inWC) | Differs |

Conversion used **[arith]**: 1 gal/1000 ft³ = 3.785411784 L / 28,316.85 L = 1.3368 × 10⁻⁴ m³/m³.

## D1 — Allegheny Ludlum, Types 316, 316L, 317, 317L technical data

- **Citation:** Allegheny Ludlum, *Stainless Steels Chromium-Nickel-Molybdenum Types 316 (S31600), 316L (S31603), 317 (S31700), 317L (S31703)*, technical data sheet. No date found in the text layer.
- **URL (copy hosted by the Princeton Plasma Physics Laboratory NCSX project):** <https://ncsx.pppl.gov/NCSX_Engineering/Materials/StainlessSteel/316_317data.pdf>. **[pdf-text]**, 14 pages.
- **PDF p. 5:** "Melting Range: 2540-2630°F (1390-1440°C)"; "Density: 0.29 lb/in3 (8.027 g/cm3)".
- **PDF p. 5:** "The Type 316 and 317 alloys exhibit excellent resistance to oxidation and a low rate of scaling in air atmospheres at temperatures up to 1600-1650°F (871-899°C)."
- **Bears on:** U0074 warning text "loses structural strength and oxidizes rapidly above 1,600-1,700 F (melting ~2,500 F)" (`scrubber.go:379`): oxidation limit consistent, melting range higher than the text says. `pkg/cad/bom.go:14` `density316LSS = 8000.0`: match within 0.3%.

## D2 — United Performance Metals, Alloy 316/316L data sheet

- **URL:** <https://www.upmet.com/sites/default/files/datasheets/316-316l.pdf>. **[pdf-text]**, 3 pages.
- **PDF p. 2:** "Density 0.29 lb/in3 (8.027 g/cm3)"; "Melting Range 2540-2630°F (1390-1440°C)".
- **Bears on:** same items as `D1`; same results.

## P1 — PubChem, sodium chloride (compound 5234), Density

- **URL:** <https://pubchem.ncbi.nlm.nih.gov/compound/5234> (record fetched as `pug_view` JSON, heading "Density"). **[json]**
- **Record:** "2.17 at 25 °C/4 °C", attributed in the record to the Hazardous Substances Data Bank (HSDB).
- **Bears on:** U0119 `NaClParticleDensity = 2160.0` (`pkg/model/units.go:69`). **Result:** differs by 0.5%. PubChem is a database quoting HSDB; HSDB's own source was not opened.

## K1 — Kumar (doctoral dissertation), secondary source for the Ergun constants

- **Citation:** Kumar, P., doctoral dissertation, Aix-Marseille University, IUSTI UMR 7343 CNRS, on the geometrical and thermo-hydraulic properties of Kelvin-like solid foams. arXiv:1501.05333.
- **URL:** <https://arxiv.org/abs/1501.05333>. **[pdf-text]**, 321 pages.
- **PDF p. 193:** "Ergun (1952) obtained E1=150 and E2=1.75 that were actually determined for packed bed of spheres."
- **Bears on:** U0028 `ErgunPressureDrop` constants 150 and 1.75 (`pkg/scrubber/packedbed.go:55-56`). **Result:** match, from a source that quotes Ergun. Ergun (1952), *Chem. Eng. Prog.* 48:89–94, was not opened.

## G1 — Guerra, Guerra, Coury & Gonçalves (2011)

- **Citation:** Guerra, V. G., Guerra, V. G., Coury, J. R., & Gonçalves, J. A. S. (2011). Film fraction in a vertical circular Venturi scrubber. *J. Braz. Soc. Mech. Sci. Eng.* 33(spe1):233–236. DOI 10.1590/s1678-58782011000500004. Volume, issue and pages confirmed from the Crossref record.
- **URL:** <https://doi.org/10.1590/s1678-58782011000500004> (SciELO, open access). **[html]**
- **Abstract:** "Film fraction was measured in a vertically mounted laboratory scale Venturi scrubber with a 0.020 m throat diameter. The liquid was injected at the throat by one to six 0.001 m holes. The throat gas velocity varied from 50 to 90 m/s and the relative jet penetration varied between 0.05 and 0.85. ... There exists an optimal relative jet penetration (between 0.25 and 0.40) which minimizes film fraction. Film fraction increased with axial distance in the range studied, up to 3.375 throat diameters after the injection point."
- **Conclusions:** "Film fraction is strongly dependent on jet penetration. It is higher for both small and excessive jet penetrations, and reaches a minimum for intermediate jet penetrations."
- **Bears on:** U0108 wall-film constants (`pkg/model/types.go:438-443`) and the default 0.22 (`types.go:205`), which cite this paper. **Result:** partial. The optimal penetration range and the axial trend are confirmed. The value 0.14 does not appear in the text layer; the film-fraction numbers are in figures that were not read. The paper's throat is 20 mm; the default design's is 44 mm.

## A1 — Alonso, Azzopardi, Gonçalves & Coury (2001)

- **Citation:** Alonso, D. F., Azzopardi, B. J., Gonçalves, J. A. S., & Coury, J. R. (2001). Drop size measurements in a laboratory scale Venturi scrubber. *J. Braz. Soc. Mech. Sci.* 23(4):471–480. DOI 10.1590/s0100-73862001000400008.
- **URL:** <https://doi.org/10.1590/s0100-73862001000400008> (SciELO, open access). **[html]**
- **Abstract:** "drop sizes in a cylindrical laboratory scale venturi scrubber were measured using a laser diffraction technique. Gas velocity and liquid to gas ratios varied from 50 to 90 m/s and 0.5 to 2.0 l/m3, respectively. Water was inserted as perpendicular jets at the beginning of the throat."
- **Conclusions:** "Gas velocity is the determinant factor influencing drop sizes in venturi scrubbers. Liquid to gas ratio plays a minor, if not negligible role." "The Nukiyama & Tanasawa (1938) equation overpredicts considerably the D3,2, particularly for high gas velocities. This correlation exaggerates the effect of liquid to gas ratio." "The Sauter mean diameters are well correlated by the equation proposed by Boll et al. (1974)."
- **Bears on:** the default Stage 2 drop-size model, `passive_throat_shear` with the Nukiyama–Tanasawa correlation (`pkg/model/types.go:222`, `pkg/scrubber/venturi.go:202-203`). Used in the Part 5 review as the one clean post-1990 source for the candidate change.

## C1 — Costa, Henrique, Gonçalves & Coury (2004)

- **Citation:** Costa, M. A. M., Henrique, P. R., Gonçalves, J. A. S., & Coury, J. R. (2004). Droplet size in a rectangular Venturi scrubber. *Braz. J. Chem. Eng.* 21(2):335–343. DOI 10.1590/s0104-66322004000200024.
- **URL:** <https://doi.org/10.1590/s0104-66322004000200024> (SciELO, open access). **[html]**
- **Abstract:** "Droplet size distribution was measured as a function of gas velocity (58.3 to 74.9 m/s), liquid-to-gas ratio (0.07 to 0.27 l/m³), and distance from liquid injection point (64 to 173 mm)."
- **Results:** "A comparison of the present results with the predictions of the correlations of Nukiyama and Tanasawa (1938) and Boll et al. (1974) show a slightly better overall performance for the more recent correlation, with an average percentage deviation of 39 % against 45 %."
- **Conclusions:** "Neither the correlation of Nukiyama and Tanasawa (1938) nor that of Boll et al. (1974) satisfactorily represented these results."
- **Bears on:** same item as `A1`. Counted in the Part 5 review as mixed, not as support. Its liquid-to-gas ratios are 4 to 17 times below the default design's 1.2 L/m³.

---

## Looked for and not opened (not used anywhere)

| Source | What happened |
|---|---|
| Fernández Alonso, Gonçalves, Azzopardi & Coury (2001), *Chem. Eng. Sci.* 56(16):4901–4911, DOI 10.1016/s0009-2509(01)00140-3 | Bibliographic record confirmed from Crossref; no abstract or text obtained |
| Breitenmoser et al. (2021), *Int. J. Multiphase Flow* 142:103694 | Seen only as a search-result summary |
| Viswanathan, Lim & Ray (2005), *Ind. Eng. Chem. Res.* 44(19):7458–7468; Guerra, Gonçalves & Coury (2009); Silva, Teixeira & Teixeira (2009); Lee & No (2019) | Seen only as search-result summaries |
| Verhoff & Banchero (1974), *Chem. Eng. Prog.* (acid dew point) | Not opened. Search summaries quote the coefficients and disagree on one of them. The one open-access page tried (IOS Press, DOI 10.3233/ATDE220102) returned only a landing page |
| NIOSH, carbon monoxide IDLH (`cdc.gov/niosh/idlh/630080.html`, `cdc.gov/niosh/npg/npgd0105.html`) | HTTP 403 on both |
| NASA Glenn Research Center, Earth atmosphere model pages | Connection failed on two addresses |
| Cleveland-Cliffs (AK Steel) 316/316L product data bulletin | PDF is encrypted and could not be read with the tools available |
| Ergun (1952), *Chem. Eng. Prog.* 48:89–94 | Not found in an openable form; see `K1` |
| A source for the liquid-water viscosity formula in `shomate.go:527` | One web page gives the same formula without attribution; not used |
| OpenAlex (abstract lookups) | One record retrieved (no abstract), then the shared keyless daily limit was reached |

The downloaded copies and extracted text are in the session scratch folder, which is temporary. Nothing was copied into the repository.

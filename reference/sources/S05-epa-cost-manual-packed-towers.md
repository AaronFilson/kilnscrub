# S05 — U.S. EPA Air Pollution Control Cost Manual: Wet Packed-Tower Acid Gas Scrubbers (6th & 7th Eds.)

- **Citations:**
  1. U.S. EPA (2002). *EPA Air Pollution Control Cost Manual*, 6th Edition, **EPA/452/B-02-001**, Section 5.2, Chapter 1: *"Wet Scrubbers for Acid Gas"*.
  2. U.S. EPA (May 2021). *EPA Air Pollution Control Cost Manual*, 7th Edition, Section 5, Chapter 1: *"Wet and Dry Scrubbers for Acid Gas Control"* (incl. Appendix B Table B-1 & Appendix C Table C-1).
- **Canonical URLs:**
  - 6th Ed. PDF: <https://www.epa.gov/sites/default/files/2020-07/documents/cs5-2ch1.pdf>
  - 7th Ed. PDF: <https://www.epa.gov/sites/default/files/2021-05/documents/wet_and_dry_scrubbers_section_5_chapter_1_control_cost_manual_7th_edition.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105.
- **Inventory Items Covered:** `U0016`, `U0020`, `U0033`, `U0066`, `U0067`, `U0106`, `U0304`, `U0505`, `U0583`, `U0751`, `U0762`, `U0783`, `U0795`, `U0797`, `U0802`, `U1008`.

## Verbatim Excerpts (6th Ed. PDF & 7th Ed. PDF)

- **Flooding velocity operating range (6th Ed. PDF p. 11 & pp. 19–20; 7th Ed. PDF p. 79, Sec. 1.3.2.3):**
  > "Most packed towers operate at 60 to 70 percent of the gas flooding velocity, as it is not practical to operate a tower in a flooded condition."
  > "To prevent flooding, the column is operated at a fraction of Gsfr,i. The value of f typically ranges from 0.60 to 0.75.[4]"
- **Column-to-packing diameter ratio (6th Ed. PDF p. 20; 7th Ed. PDF p. 79):**
  > "As a rule of thumb, the diameter of the column should be at least 15 times the size of the packing used in the column. If this is not the case, the column diameter should be recalculated using a smaller diameter packing.[38]"
- **Minimum wetting rate (6th Ed. PDF p. 20; 7th Ed. PDF p. 79, Eq. 1.80):**
  > "(Lsfr,i)min = MWR ρ_L a (1.80) where MWR is defined as the minimum wetting rate (ft²/hr), and a is the surface area to volume ratio of the packing (ft²/ft³). An MWR value of 0.85 ft²/hr is recommended for ring packings larger than 3 inches and for structured grid packings. For other packings, an MWR of 1.3 ft²/hr is recommended.[8, 41]"
  *(Arithmetic: for `a = 207 m²/m³ = 63.1 ft²/ft³`, `MWR·a = 1.3 × 63.1 = 82.0 ft/hr = 25.0 m³/(m²·h) = 0.00694 m/s`, vs. coded `packedBedMinWettingFlux = 0.0014 m/s = 5.0 m³/(m²·h)` -> **DIFFERS** for `U0020`.)*
- **Packing height from NTU & HTU (7th Ed. PDF pp. 79–80, Eq. 1.81–1.82):**
  > "The required depth of packing (Hpack) is determined from the theoretical number of overall transfer units (Ntu) needed to achieve a specific removal efficiency, and the height of the overall transfer unit (Htu): Hpack = Ntu Htu (1.81)"
  *(For dilute irreversible absorption with `m ≈ 0`, `N_tu = ln(y_i / y_o) = -ln(1 - η) => η = 1 - exp(-H_pack / H_tu)`, backing `U0505` and `U0762`.)*
- **Packed-tower pressure drop & redistributors (6th Ed. PDF pp. 9, 11):**
  > "Liquid redistributors are generally required for every 8 to 20 feet of random packing depth."
  > "The pressure drop in a packed tower generally ranges from 0.5 to 1.0 in. H2O/ft of packing."

## Verbatim Table B-1 — Packing Factors and Specific Surface Areas (7th Ed. PDF p. 116, Visually Verified)

*Table B-1: Packing Factors for Various Packing Materials for Wet Packed Tower Absorbers* (units: $F_p$ in $\text{ft}^{-1}$, $a$ in $\text{ft}^2/\text{ft}^3$; SI conversions `× 3.28084` shown in parentheses):

| Packing Type | Construction | Nominal Diameter (in) | $F_p$ (ft⁻¹) [m⁻¹] | $a$ (ft²/ft³) [m²/m³] |
|---|---|---|---|---|
| Raschig rings | Ceramic | 1/2 | 640 [2,100] | 111 [364.2] |
| Raschig rings | Ceramic | 5/8 | 380 [1,247] | 100 [328.1] |
| Raschig rings | Ceramic | 3/4 | 255 [837] | 80 [262.5] |
| Raschig rings | Ceramic | 1 | 160 [524.9] | 58 [190.3] |
| Raschig rings | Ceramic | 1 1/2 | 95 [311.7] | 38 [124.7] |
| Raschig rings | Ceramic | 2 | 65 [213.3] | 28 [91.9] |
| Pall rings | Polypropylene | 5/8 *(printed "58" typo in PDF)* | **97** [**318.2**] | **110** [**360.9**] |
| Pall rings | Polypropylene | 1 | **52** [**170.6**] | **63** [**206.7**] |
| Pall rings | Polypropylene | 1 1/2 | 32 [105.0] | 39 [128.0] |
| Pall rings | Polypropylene | 2 | 25 [82.0] | 31 [101.7] |

- **`U0106` (`types.go:227`, `PackingFactor = 170.0` m⁻¹ for 1" PP Pall):** Table B-1 gives `52 ft⁻¹ = 170.6 m⁻¹` -> **MATCH**.
- **`U0795` (`options.go:849`, `specAreaM2M3 = 207.0` m²/m³ for 1" PP Pall):** Table B-1 gives `63 ft²/ft³ = 206.7 m²/m³` -> **MATCH**.
- **`U0797` (`options.go:864`, `specAreaM2M3 = 341.0` m²/m³ for 5/8" PP Pall):** Table B-1 gives `110 ft²/ft³ = 360.9 m²/m³` (code uses `341.0`, `5.5%` lower) -> **DIFFERS**.

## Verbatim Table C-1 — HCl Gas Diffusivity in Air (7th Ed. PDF p. 119)

| Pollutant | Molecular Weight | Diffusivity in Air at 25 °C (cm²/sec) | Diffusivity in Water at 20 °C (cm²/sec × 10⁵) |
|---|---|---|---|
| Hydrogen Chloride | 36 | `0.187` (`1.87 × 10⁻⁵ m²/s`) | `2.64` |

- **`U0033` (`packedbed.go:341`, HCl diffusivity fallback `2.33e-5 m²/s`):** At 25 °C dry air EPA Table C-1 gives `1.87e-5 m²/s`; scaling by `(T/298.15)^1.75` to 84 °C (357.5 K) gives `~2.57e-5 m²/s` (`2.33e-5` is consistent with warm flue gas at ~65 °C, though fallback has no temperature scaling) -> **PARTIAL**.

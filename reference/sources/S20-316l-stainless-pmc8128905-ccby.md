# S20 — AISI 316L Stainless Steel Density and Solidus/Liquidus Temperatures (*Sci. Rep.* 2021 & *Materials* 2026)

- **Citations:**
  1. *Non-oxide precipitates in additively manufactured austenitic stainless steel*. *Scientific Reports*, 2021. DOI: `10.1038/s41598-021-89873-2`, PMCID: `PMC8128905`.
  2. Balcı, A., & Lian, Y. (2026). *Multi-Modal Physics-Informed Neural Network for Single-Track Geometry Prediction in Powder-Bed Arc Additive Manufacturing of 316L Stainless Steel*. *Materials*, 2026, 19(16):3454. DOI: `10.3390/ma19163454`, PMCID: `PMC13514712`.
- **Canonical URLs:**
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC8128905/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC13514712/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in both Europe PMC full-text XMLs: `https://creativecommons.org/licenses/by/4.0/`). Replaces commercial copyrighted datasheets `D1`/`D2` from Part 5 for density and melting range.
- **Inventory Items Covered:** `U1264`, `U0074` (melting range part).

## Verbatim Excerpts (Europe PMC Full-Text XMLs)

- **`PMC8128905` (*Scientific Reports*, 2021 — 316LSS properties table & text):**
  > "`ρ (kg m⁻³) = 8000`"
  > "Above the equilibrium liquidus temperature i.e., above `1703 K (1430 °C)`. Below the equilibrium solidus i.e., `1673 K (1400 °C)`..."
- **`PMC13514712` (*Materials*, 2026 — 316L stainless steel thermal properties):**
  > "The values `c_p = 500 J/(kg·K)`, `T_L = 1708 K` [`1435 °C = 2615 °F`]..."

## Verification Against Code

- **`U1264` (`pkg/cad/bom.go:14`, `density316LSS = 8000.0` kg/m³):** Exact match (`8000 kg/m³`) -> **MATCH**.
- **`U0074` (`pkg/scrubber/scrubber.go:379`, `1,600-1,700 F (melting ~2,500 F)`):** Solidus–liquidus range is `1400–1435 °C = 2,552–2,615 °F` (higher than code's `~2,500 °F`); the `1,600–1,700 °F` air-oxidation scaling threshold was not confirmed from a repo-addable PD/CC-BY text -> **PARTIAL**.

# S22 — High-Temperature SO₂→SO₃ Oxidation and Peat/Agricultural-Biomass Fuel Ranges (CC-BY 4.0)

- **Citations:**
  1. *Homogeneous oxidation of SO₂ in the tail gas incinerator of sulfur recovery unit*. *Scientific Reports*, 2024. PMCID: `PMC10704640`.
  2. Kazimierski, P., et al. (2026). *Fuel Quality Assessment of Selected Agricultural Husks Based on Energy Properties and Ash Composition*. *Molecules*, 2026, 31(23):4257. DOI: `10.3390/molecules31234257`, PMCID: `PMC13860780`.
  3. *Extraction and chemical characterization of humic acid produced from lignite coals of arid region*. *Scientific Reports*, 2024. DOI: `10.1038/s41598-024-81861-6`, PMCID: `PMC11680580`.
- **Canonical URLs:**
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC10704640/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC13860780/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC11680580/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in all three Europe PMC full-text XMLs: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0049`, `U0056`, `U0057`, `U0068`.

## Verbatim Excerpts (Europe PMC Full-Text XMLs)

- **`PMC10704640` (*Scientific Reports*, 2024 — Homogeneous SO₂→SO₃ conversion & acid dew point):**
  > "The formation of O radicals at high temperature contributes to the SO₂ oxidation which results in conversion of **1% at 1000 °C**. This is consistent with the finding by Bayless [27]."
  > "the dew point of the sulfuric acid in the flue gas from the sulphur tail gas incinerator is typically **120–170 °C** [6]."
- **`PMC13860780` (*Molecules*, 2026 — Agricultural husks energy content):**
  > "HHV of all materials from **16.75–26.31 MJ kg⁻¹** for the raw husks..."
- **`PMC11680580` (*Scientific Reports*, 2024 — Low-rank peat/lignite characteristics):**
  > "It has high content of moisture (**> 30%**), less heating value (< 19.3 MJ kg⁻¹ [printed kJ kg⁻¹ typo in source]), more ash (up to 25%)..."

## Verification Against Code

- **`U0049` (`pkg/scrubber/packedbed.go:1120`, `0.015` = 1.5% SO₂→SO₃) & `U0068` (`pkg/scrubber/scrubber.go:363`):** `PMC10704640` measures `~1%` homogeneous oxidation at 1,000 °C (consistent with a 1–2% industrial rule-of-thumb; `1.5%` is a reasonable mid-band estimate, though exact 1.5% and the `184 F` water/HCl dew point are not both stated in this source) -> **PARTIAL**.
- **`U0056` (`scrubber.go:55`, peat: 30% moisture, 5% ash, LHV 13.5 MJ/kg) & `U0057` (`scrubber.go:63`, ag-biomass: 12% moisture, 8% ash, LHV 16.5 MJ/kg):** Broadly consistent with raw agricultural husk HHV (`16.75–26.31 MJ/kg`) and peat moisture (`>= 30%`), though the specific elemental stoichiometry constants are representative project picks -> **PARTIAL**.

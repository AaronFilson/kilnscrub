# S21 — Wood Fly-Ash Density and Black-Carbon Soot Density (*Materials* 2026 & *Toxics* 2023)

- **Citations:**
  1. *Wood Ash Valorisation for Sustainable Materials: Circular Manufacturing, Characterization, and Applications*. *Materials*, 2026, 19(14):2939. DOI: `10.3390/ma19142939`, PMCID: `PMC13412870`.
  2. *The Measurement of Atmospheric Black Carbon: A Review*. *Toxics*, 2023, 11(12):975. DOI: `10.3390/toxics11120975`, PMCID: `PMC10748019`.
- **Canonical URLs:**
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC13412870/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC10748019/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in both Europe PMC full-text XMLs: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0120`, `U0152`.

## Verbatim Excerpts (Europe PMC Full-Text XMLs)

- **`PMC13412870` (*Materials*, 2026, Sec. 2.1 — Wood Bottom Ash vs. Wood Fly Ash):**
  > "The reported mean values of specific surface area, particle size, density, and pH for WBA [wood bottom ash] generally fall within the ranges of 0.80–1.8 m² g⁻¹, 100–300 μm, 2.6–2.9 g cm⁻³, and 11.75–12.50, respectively. In comparison, WFA [wood fly ash] typically exhibits a lower specific surface area but finer particle size, with reported ranges of 0.05–0.85 m² g⁻¹, 10–140 μm, **2.4–2.5 g cm⁻³**, and 12.70–13.75, respectively [76–82]."
- **`PMC10748019` (*Toxics*, 2023 — Black Carbon / Soot Material Density):**
  > "when detecting solid BC [black carbon] with a bulk density of **1800 kg/m³** [172]."

## Verification Against Code

- **`U0120` (`pkg/model/units.go:71`, `WoodAshParticleDensity = 2400.0` kg/m³):** `2.4–2.5 g/cm³ = 2,400–2,500 kg/m³` -> **MATCH**.
- **`U0152` (`pkg/studio/chimney_spray.go:483`, `rhoSmokeSoot = 1800.0` kg/m³):** `1800 kg/m³` -> **MATCH**.

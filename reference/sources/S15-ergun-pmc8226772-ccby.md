# S15 — Ergun (1952) Packed-Bed Pressure-Drop Equation (*Materials* 2021, PMC8226772)

- **Citation:** *Review and a Theoretical Approach on Pressure Drop Correlations of Flow through Open-Cell Metal Foam*. *Materials*, 2021, 14(12):3153. PMCID: `PMC8226772`.
- **DOI / URL:** <https://doi.org/10.3390/ma14123153> (<https://pmc.ncbi.nlm.nih.gov/articles/PMC8226772/>)
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in Europe PMC full-text XML: `https://creativecommons.org/licenses/by/4.0/`). Replaces the unlicensed default-arXiv `K1` source from Part 5.
- **Inventory Items Covered:** `U0028`.

## Verbatim Excerpt (Europe PMC Full-Text XML)

> "Ergun (1952) proposed one of the first empirical equations for calculating the pressure drop in porous media consisting of packed spheres where A and B are set as 150 and 1.75, respectively."

*(Corroborated identically by MIT-licensed `fluids/packed_bed.py` in `S26`: `ΔP = 150 μ (1-ε)² v_s L / (ε³ d_p²) + 1.75 (1-ε) ρ v_s² L / (ε³ d_p)`.)*

## Verification Against Code

- **`U0028` (`pkg/scrubber/packedbed.go:55-56`, Ergun viscous constant `150.0` and inertial constant `1.75`):** Exact match -> **MATCH**.

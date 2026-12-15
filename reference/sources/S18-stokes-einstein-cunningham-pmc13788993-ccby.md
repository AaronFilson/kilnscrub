# S18 — Stokes–Einstein–Cunningham Particle Diffusivity (*J. Nanopart. Res.* 2026, PMC13788993)

- **Citation:** Tsalikis, D. G., et al. (2026). Pushing the limit of aerosol nanoscale engineering: tiny nanoparticle diffusion. *Journal of Nanoparticle Research*, 2026. DOI: `10.1007/s11051-026-06810-y`, PMCID: `PMC13788993`.
- **Canonical URL:** <https://pmc.ncbi.nlm.nih.gov/articles/PMC13788993/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in Europe PMC full-text XML: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0139` (and corroborates Davies 1945 slip constants in `venturi.go:63`).

## Verbatim Excerpts (Europe PMC Full-Text XML)

- **Einstein relation (Eq. 2):**
  > "`D = (Z k_B T) / q`, where `k_B` is Boltzmann's constant (`1.38065 × 10⁻²³ J/K`) and `q = z e`."
- **Electrical mobility via Stokes–Cunningham drag (Eq. 4):**
  > "`Z = (e C_C) / (3 π η d)` (4). Here, `η` is the gas viscosity while `C_C` is the Cunningham slip-correction factor that extends the applicability of Stokes' law into the free-molecule regime:"
- **Cunningham slip factor (Eq. 5):**
  > "`C_C = 1 + Kn (1.257 + 0.40 exp(-1.1 / Kn))` (5), where `Kn` is the Knudsen number, the ratio of twice the gas MFP to the particle diameter."

Combining Eq. (2) and Eq. (4) for `z = 1` (`q = e`) yields directly:
`D = (k_B T C_C) / (3 π η d)`.

## Verification Against Code

- **`U0139` (`pkg/studio/chimney_spray.go:281`, `(kBoltzmann * tK * cc) / (3.0 * math.Pi * muG * dParticleM)`):** Exact match -> **MATCH**.

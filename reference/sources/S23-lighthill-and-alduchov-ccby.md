# S23 — Lighthill Eighth-Power Jet Noise Law & Alduchov–Eskridge Saturation Vapor Pressure (CC-BY 4.0)

- **Citations:**
  1. *Time-Frequency Distribution Map-Based Convolutional Neural Network for Jet Acoustic Diagnosis*. *Sensors*, 2020, 20(18):5040. DOI: `10.3390/s20185040`, PMCID: `PMC7570753`.
  2. Woodhouse, M. J., & Behnke, S. A. (2014). *Charge structure in volcanic plumes: a comparison of plume properties and lightning during the 2010 eruption of Eyjafjallajökull, Iceland*. *Bulletin of Volcanology*, 2014. DOI: `10.1007/s00445-014-0828-4`, PMCID: `PMC4456075`.
- **Canonical URLs:**
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC7570753/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC4456075/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in both Europe PMC full-text XMLs: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0655` (Lighthill v^8 part), `U1078`, `U1209` (partial — confirms Alduchov & Eskridge 1996 Magnus framework; exact ice coefficients `22.452 / 272.55` not yet in an open CC-BY/PD text).

## Verbatim Excerpts (Europe PMC Full-Text XMLs)

- **`PMC7570753` (*Sensors*, 2020 — Lighthill's Eighth-Power Law):**
  > "In 1952, Lighthill [31, 32] proposed an acoustic analogy method based on the gas motion equation. ... According to Lighthill’s eighth power velocity theory, the total sound power is proportional to the eighth power jet velocity and is proportional to the square of the nozzle diameter..."
- **`PMC4456075` (*Bulletin of Volcanology*, 2014 — Alduchov & Eskridge 1996 Magnus form):**
  > "Saturation vapour pressure (from Alduchov and Eskridge 1996):
  > `e_s(T) = 610.94 exp( 17.625 (T - 273.15) / (T - 30.01) )`"
  *(Note: this is the over-liquid-water branch; the over-ice Magnus constants `22.452` and `272.55` in `urban.go:703` `U1209` are attributed to Buck 1981 / Alduchov & Eskridge 1996, whose triple-point prefactor `611.657 Pa` matches MIT IAPWS-95 `S25`, while the exact `22.452 / 272.55` over-ice constants were not found verbatim in an open CC-BY/PD file -> `U1209` is **PARTIAL**.)*

## Verification Against Code

- **`U1078` (`pkg/studio/plan.go:2802`, `Lighthill v^8`):** Exact match -> **MATCH**.
- **`U0655` (`pkg/studio/guide.go:646`, `~52 dBA @ 3 ft` with Lighthill `v^8` reduction):** Lighthill `v^8` scaling law verified, while the absolute `~52 dBA @ 3 ft` estimate is an unverified project figure -> **PARTIAL**.

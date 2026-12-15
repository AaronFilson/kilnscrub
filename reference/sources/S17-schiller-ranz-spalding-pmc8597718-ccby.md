# S17 — Schiller–Naumann Drag, Ranz–Marshall Convection, and Spalding Evaporation (*Phys. Fluids* 2021, PMC8597718)

- **Citation:** *Challenges in simulating and modeling the airborne virus transmission: A state-of-the-art review*. *Physics of Fluids*, 2021. DOI: `10.1063/5.0061469`, PMCID: `PMC8597718`.
- **Canonical URL:** <https://pmc.ncbi.nlm.nih.gov/articles/PMC8597718/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in Europe PMC full-text XML: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0124`, `U0130`, `U0131`.

## Verbatim Excerpts (Europe PMC Full-Text XML)

- **Schiller–Naumann drag correction factor (Eq. 3):**
  > "The correction factor to the Stokes drag is [29]:
  > `f(Re_p) ≡ 1 + 0.15 (ρ_air d_p |v_rel| / μ_air)^0.687` (3)"
  *(giving `C_D = (24 / Re_p)(1 + 0.15 Re_p^0.687)`).*
- **Ranz–Marshall convective heat and mass transfer (Eqs. 19–20):**
  > "The mass transfer coefficient and the heat transfer coefficient are as follows:
  > `h_m = (D_v / D_d) (2 + 0.6 Re_d^0.5 Sc^(1/3))` (19)
  > `h = (k / D_d) (2 + 0.6 Re_d^0.5 Pr^(1/3))` (20)"
  *(yielding `Nu = 2 + 0.6 Re^0.5 Pr^(1/3)` and `Sh = 2 + 0.6 Re^0.5 Sc^(1/3)`).*
- **Spalding heat transfer number $B_T$ and $\ln(1 + B_T)$ droplet evaporation law (Eq. 24):**
  > `dm/dt` proportional to `ln(1 + B_T) * (2 + 0.6 Re^0.5 Pr^(1/3))`, where
  > "`B_T = C_pv (T_a - T_d) / h_fg` ... where `k` is the thermal conductivity and `B_T` is the Spalding heat transfer number [89]."
  *(Integrating `d(d²)/dt = -K_evap` yields `K_evap = (4 k_g Nu / (ρ_L c_p,g)) ln(1 + B_T)`.)*

## Verification Against Code

- **`U0124` (`pkg/studio/chimney_spray.go:200`, `(1.0 + 0.15*math.Pow(re, 0.687))`):** Exact match -> **MATCH**.
- **`U0130` (`pkg/studio/chimney_spray.go:239`, `2.0 + 0.6*math.Sqrt(reD)*math.Cbrt(prG)`):** Exact match -> **MATCH**.
- **`U0131` (`pkg/studio/chimney_spray.go:242`, `(4.0 * kG * nu / (rhoL * cpG)) * ln1pB`):** Exact Spalding $d^2$-law evaporation form -> **MATCH**.

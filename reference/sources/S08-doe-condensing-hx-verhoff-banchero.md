# S08 — U.S. DOE/NETL Report (OSTI 1037725): Verhoff–Banchero Acid Dew Point & Colburn–Hougen Condensation

- **Citation:** Levy, E., Bilirgen, H., DuPont, J., et al. (Energy Research Center, Lehigh University, prepared for U.S. Department of Energy, National Energy Technology Laboratory, Award No. DE-FC26-06NT42727). *Recovery of Water from Boiler Flue Gas Using Condensing Heat Exchangers* (Final Technical Report, OSTI ID **1037725**).
- **Canonical URLs:**
  - Record: <https://www.osti.gov/biblio/1037725>
  - Direct PDF: <https://www.osti.gov/servlets/purl/1037725>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Department of Energy federally funded technical report distributed openly via DOE OSTI (`osti.gov`, unrestricted public release).
- **Inventory Items Covered:** `U0050` (previously `NOT FOUND`!), `U0991`.

## Verbatim Excerpts (PDF Text Layer, 155 pages)

- **PDF p. 44 (Chapter 3, p. 3-2) — Verhoff & Banchero (1974) Sulfuric Acid Dew Point Correlation:**
  > "The molar composition of the flue gas is expressed in terms of the mole fraction or partial pressure of water vapor in the gas phase and the partial pressure or concentration of H2SO4 vapor in ppm’s. The correlation by Banchero and Verhoff (Ref. 2) was used in this study to express acid dew point temperature (T) as a function of pw and pπ (Equation 1). In the Banchero and Verhoff correlation, T is in degrees Kelvin and pw and pπ are in mm Hg."
  >
  > ```text
  > 1/T = 0.002276 − 0.00002943 ln(pw) − 0.0000858 ln(pπ) + 0.00000620 (ln(pw) × ln(pπ))   (1)
  > ```
- **PDF p. 48 (Chapter 3 References, p. 3-6):**
  > "1. Verhoff, F.H. and J.T. Banchero, “Predicting Dew Points of Flue Gas,” Chemical Engineering Progress, Vol. 70, No. 8, pp 71-72, 1974."
- **PDF p. 100 — Colburn–Hougen Condensing Heat & Mass Transfer Balance:**
  > "along with the Colburn-Hougen equation, which when condensation occurs, is used to calculate the liquid-vapor interface temperature, Ti. In the absence of condensation, Ti is replaced by the tube wall temperature, Tw."
  >
  > ```text
  > hg (Tg − Ti) + km * hfg (yh2o − yi) = UO (Ti − Tw)
  > ```

## Verification Against Code

- **`U0050` (`pkg/scrubber/packedbed.go:1123`):** Multiplying DOE OSTI 1037725 Eq. (1) by `1000` yields:
  `1000/T = 2.276 - 0.02943*ln(p_H2O) - 0.0858*ln(p_SO3) + 0.00620*ln(p_H2O)*ln(p_SO3)`
  with `p` in mmHg and `T` in K — **EXACT DIGIT-FOR-DIGIT MATCH** to `packedbed.go:1123` (resolving the `NOT FOUND` status from Part 5!) -> **MATCH**.
- **`U0991` (`pkg/studio/plan.go:1151`, `uCondWM2K = 115.0`):** Confirms the Colburn–Hougen non-condensable gas/steam condensation framework cited in the code comment, while the specific lumped design value `115.0 W/(m²·K)` is a project sizing pick -> **PARTIAL**.

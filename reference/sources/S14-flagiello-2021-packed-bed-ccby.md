# S14 — Flagiello, Parisi, Lancia & Di Natale (2021), *ChemEngineering* 5(3):43

- **Citation:** Flagiello, D., Parisi, A., Lancia, A., & Di Natale, F. (2021). A Review on Gas-Liquid Mass Transfer Coefficients in Packed-Bed Columns. *ChemEngineering*, 5(3), Article 43.
- **DOI / URL:** <https://doi.org/10.3390/chemengineering5030043> (<https://www.mdpi.com/2305-7084/5/3/43>)
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International.
- **Verbatim License Notice from Page:** *"© 2021 by the authors. Licensee MDPI, Basel, Switzerland. This article is an open access article distributed under the terms and conditions of the Creative Commons Attribution (CC BY) license (https://creativecommons.org/licenses/by/4.0/)."*
- **Inventory Items Covered:** `U0034`, `U0041`, `U0105`, `U0794`, `U0869`, `U0870`.

## Verbatim Table 1 — Onda Critical Surface Tension $\sigma_c$ [N/m]

| Packing Material | Critical Surface Tension $\sigma_c$ [N/m] |
|---|---|
| Ceramic | `0.061` |
| Steel | `0.075` |
| Plastic | `0.033` |
| Carbon | `0.056` |

## Verbatim Table 4 Excerpt — Billet & Schultes (1999) Random Packing Characteristics & Constants

| Packing Type | Material | Size [mm] | $a_n$ [m²/m³] | $\varepsilon_p$ [-] | $C_L^{\text{BS}}$ [-] | $C_V^{\text{BS}}$ [-] |
|---|---|---|---|---|---|---|
| Raschig rings | Ceramic | 50 | 95 | 0.83 | 1.416 | 0.210 |
| Raschig rings | Ceramic | 38 | 118 | 0.68 | 1.536 | 0.230 |
| Raschig rings | Ceramic | 25 | 190 | 0.68 | 1.361 | 0.412 |
| Raschig rings | Ceramic | 15 | 312 | 0.69 | 1.276 | 0.401 |
| Raschig rings | Ceramic | 13 | 370 | 0.64 | 1.367 | 0.265 |
| Raschig rings | Ceramic | 10 | 440 | 0.65 | 1.303 | 0.272 |
| Berl saddles | Ceramic | 38 | 164 | 0.70 | 1.568 | 0.244 |
| Berl saddles | Ceramic | 25 | 260 | 0.68 | 1.246 | 0.387 |
| Berl saddles | Ceramic | 13 | 545 | 0.65 | 1.364 | 0.232 |
| Intalox saddles | Ceramic | 13 | 625 | 0.78 | 1.677 | 0.488 |
| Pall rings | Plastic (PP) | 25 | 225 | 0.887 | 0.905 | 0.446 |
| Pall rings | Plastic (PP) | 38 | 151.1 | 0.906 | 0.856 | 0.380 |
| Pall rings | Plastic (PP) | 50 | 111.1 | 0.919 | 1.139 | 0.368 |

## Verification Against Code

- **`U0034` (`pkg/scrubber/packedbed.go:477`, `<= 20 mm` PP Pall row `0.446, 0.905, 341.0, 0.870`):** Confirms Table 4 contains only 25, 38, and 50 mm plastic Pall rings; the `<= 20 mm` row copies the 25 mm `C_V = 0.446, C_L = 0.905` onto a smaller packing geometry (`341.0, 0.870`) not tabulated in Table 4 -> **PARTIAL** (25 mm constants verified; <=20 mm extrapolation is unverified).
- **`U0869` (`pkg/studio/options.go:1709`, 1/2" / 13 mm ceramic Raschig voidage `0.64`):** Exact match (`0.64`) -> **MATCH**.
- **`U0870` (`pkg/studio/options.go:1713`, 1" / 25 mm ceramic Raschig voidage `0.74`):** Table 4 gives `0.68` for 25 mm ceramic Raschig (while Perry's Table 14-13 lists `0.74` for thinner-wall stoneware rings) -> **DIFFERS** vs. Flagiello Table 4 (`0.68` vs. `0.74`).
- **`U0105` (`pkg/model/types.go:225`) & `U0794` (`pkg/studio/options.go:848`, 1" PP Pall voidage `0.90`):** Table 4 gives `0.887` (`1.5%` lower than coded `0.90`) -> **PARTIAL**.
- **`U0041` (`pkg/scrubber/packedbed.go:771`, ceramic packing test `voidage <= 0.78`):** Separates 10–38 mm ceramic Raschig rings (`0.64–0.69`), 13–38 mm ceramic Berl saddles (`0.65–0.70`), and 13 mm ceramic Intalox saddles (`0.78`) from plastic Pall rings (`0.887–0.919`), **but fails** for 50 mm ceramic Raschig rings (`0.83`) and 38–50 mm ceramic Hiflow/Pall rings (`0.788–0.809`) in Table 4 -> **PARTIAL** (heuristic works for <=38 mm ceramic Raschig/Berl/Intalox, not universally across ceramic packings).

# S04 — Goldberg & Parker (1985), *J. Res. NBS* 90(5):341–358

- **Citation:** Goldberg, R. N., & Parker, V. B. (1985). Thermodynamics of solution of SO₂(g) in water and of aqueous sulfur dioxide solutions. *Journal of Research of the National Bureau of Standards*, 90(5):341–358.
- **Canonical URL:** <https://nvlpubs.nist.gov/nistpubs/jres/090/jresv90n5p341_A1b.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105 (*Journal of Research of NBS*, authored by NBS/NIST federal staff).
- **Code Scope:** Cited in `pkg/scrubber/packedbed.go:384-407` (`ComputeSO2EquilibriumBackPressurePPM` — a cited constant set whose coded enthalpies disagree with the cited paper).

## Verbatim Excerpts (PDF OCR Text Layer, 18 pages)

- **PDF p. 1 (Abstract):**
  > "For the process SO₂(g) = SO₂(aq), the selected 'best' values are: K = 1.23 ± 0.05 mol kg⁻¹ bar⁻¹, ΔG° = −0.51 ± 0.10 kJ mol⁻¹, ΔH° = −26.97 ± 0.30 kJ mol⁻¹..."
- **PDF p. 3 (First ionization constant):**
  > "we have selected the data of Huss and Eckert [24], K_A = 0.0139 ± 0.004 mol kg⁻¹"
- **PDF p. 4 (First ionization enthalpy):**
  > "We adopt a value of ΔH_A = −17.80 ± 0.40 kJ mol⁻¹"
- **PDF p. 5 (Second ionization constant & enthalpy):**
  > "a value of −3.65 ± 0.10 kJ mol⁻¹ is adopted"
  > "the tentative selected values are: K = (6.5 ± 0.5) × 10⁻⁸ mol kg⁻¹"
  > "It will later be necessary to modify ΔG° ... resulting in a predicted K of (6.72 ± 0.5) × 10⁻⁸ mol kg⁻¹."

## Discrepancy Record (`pkg/scrubber/packedbed.go:384-407`)

| Quantity | Coded (`packedbed.go`) | Goldberg & Parker (1985) | Status |
|---|---|---|---|
| $K_H(298.15\text{ K})$ | `1.23` | `1.23 ± 0.05` mol kg⁻¹ bar⁻¹ | Match |
| $\Delta H_{\text{sol}}^\circ$ | `-26.15` kJ/mol | `-26.97 ± 0.30` kJ/mol | **Differs** |
| $K_{a1}(298.15\text{ K})$ | `0.0139` | `0.0139 ± 0.004` mol/kg | Match |
| $\Delta H_{a1}^\circ$ | `-17.4` kJ/mol | `-17.80 ± 0.40` kJ/mol | **Differs** |
| $K_{a2}(298.15\text{ K})$ | `6.5e-8` | `(6.5 ± 0.5)e-8` tentative; `(6.72 ± 0.5)e-8` adjusted | Match to tentative |
| $\Delta H_{a2}^\circ$ | `-12.1` kJ/mol | `-3.65 ± 0.10` kJ/mol | **Differs (3.3×)** |

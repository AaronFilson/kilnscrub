# S03 — Kim, Mulholland, Kukuck & Pui (2005), *J. Res. NIST* 110(1):31–54

- **Citation:** Kim, J. H., Mulholland, G. W., Kukuck, S. R., & Pui, D. Y. H. (2005). Slip correction measurements of certified PSL nanoparticles using a nanometer differential mobility analyzer (Nano-DMA) for Knudsen number from 0.5 to 83. *Journal of Research of the National Institute of Standards and Technology*, 110(1):31–54.
- **Canonical URL:** <https://nvlpubs.nist.gov/nistpubs/jres/110/1/j110-1kim.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105 (*Journal of Research of NIST*, authored by NIST federal staff).
- **Inventory Items Covered:** `U0076`, `U0012`, `U0133`.

## Verbatim Excerpts (PDF Text Layer)

- **PDF p. 1 (Abstract):**
  > "C = 1 + Kn (α + β exp(–γ/Kn)), with α = 1.165, β = 0.483, and γ = 0.997."
- **PDF p. 3 (Sec. 1 & Table 1 caption):**
  > "We have used a mean free path of 67.3 nm at a standard temperature of 23 ºC and a standard pressure of 101.3 kPa for the results shown in Table 1."
  > "All parameters were modified for the mean free path of 67.3 nm at 101.3 kPa and 23 ºC."
- **PDF pp. 4–5 (Sec. 2.2, *Viscosity of Air* and *Mean Free Path of Air*):**
  > "In 1945, Birge [19] reported the weighted average value of air viscosity, μ₂₃ = (1.83245 ± 0.00069) × 10⁻⁵ kg m⁻¹ s⁻¹ from six different results, correcting for temperature by using the Sutherland equation."
  > "The mean free path of air, λ, cannot be directly measured, but instead is determined from the kinetic theory relationship for viscosity..."
  > "67.3 nm with φ = 0.491 for the mean free path of air at 101.3 kPa and 23 ºC in determining their slip correction factor experimentally. This value for φ is derived by assuming hard elastic spheres with repulsive forces..." (Table 2 lists the kinetic-theory proportionality constant φ = 0.499 for hard elastic spheres and φ = 0.491 for Chapman–Enskog air.)
  > Eq. (11) scales reference mean free path λ₀ = 67.30 nm (at T₀ = 296.15 K, P₀ = 101.3 kPa) via Sutherland constant S = 110.4 K:
  > `λ = λ₀ (T / T₀) (P₀ / P) ((1 + 110.4/T₀) / (1 + 110.4/T))`

## Verification Against Code

- **`U0076` (`pkg/scrubber/venturi.go:17`, `DefaultMeanFreePathM = 6.6e-8`):** Evaluating Eq. (11) at 20 °C (293.15 K) and 101.325 kPa gives `λ = 66.4 nm` (code `66 nm`, `-0.6%`) -> **MATCH**.
- **`U0133` (`pkg/studio/chimney_spray.go:257`, `lambda = (mu/P)*sqrt(pi*R*T/(2*M))`):** From kinetic theory `μ = φ ρ c̄ λ` with mean molecular speed `c̄ = sqrt(8 R T / (π M))` and ideal-gas density `ρ = P M / (R T)`, `λ = (μ / (φ P)) sqrt(π R T / (8 M))`. Using the hard-sphere limit `φ = 0.499 ≈ 1/2` gives `1 / (0.5 sqrt(8)) = 1 / sqrt(2)`, yielding `λ = (μ / P) sqrt(π R T / (2 M))` (within 0.2% of `φ = 0.499`, and 1.8% below `φ = 0.491`) -> **MATCH**.
- **`U0012` (`pkg/scrubber/blower.go:98`, `muOp = 1.9e-5` Pa·s fallback):** Birge/Kim air viscosity at 23 °C is `1.83245e-5 Pa·s`; Sutherland scaling gives `1.90e-5 Pa·s` at ~37 °C (warm duct gas) -> **PARTIAL** (consistent with warm air at ~37 °C; fallback is a fixed project choice rather than a temperature-dependent value).

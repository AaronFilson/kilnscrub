# S19 — Vogel Empirical Liquid Water Dynamic Viscosity (*Biophys. J.* 2023 & *J. Fungi* 2021)

- **Citations:**
  1. *Vast heterogeneity in cytoplasmic diffusion rates revealed by nanorheology and Doppelgänger simulations*. *Biophysical Journal*, 2023. DOI: `10.1016/j.bpj.2023.01.040`, PMCID: `PMC10027447`.
  2. *A Three-Dimensional Model of the Yeast Transmembrane Sensor Wsc1 Obtained by SMA-Based Lipid Particle Isolation*. *Journal of Fungi*, 2021, 7(2):118. DOI: `10.3390/jof7020118`, PMCID: `PMC7915640`.
- **Canonical URLs:**
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC10027447/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC7915640/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in both Europe PMC full-text XMLs: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0099` (previously `NOT FOUND` in Part 5!).

## Verbatim Excerpts (Europe PMC Full-Text XMLs)

- **`PMC10027447` (*Biophysical Journal*, 2023, parameter table):**
  > "`η_w`: dynamic viscosity of water = `2.414 × 10⁻⁸ × 10^(247.8 / (T - 140))` (`8 × 10⁻⁷ pN·ms/nm²` at 30 °C)"
  *(Unit conversion: `1 pN·ms/nm² = (10⁻¹² N)(10⁻³ s)/(10⁻¹⁸ m²) = 10³ Pa·s`, so `2.414 × 10⁻⁸ pN·ms/nm² = 2.414 × 10⁻⁵ Pa·s`, giving `μ(T) = 2.414 × 10⁻⁵ × 10^(247.8 / (T - 140)) Pa·s`, which evaluates to `7.975 × 10⁻⁴ Pa·s = 7.975 × 10⁻⁷ pN·ms/nm²` at 303.15 K / 30 °C!)*
- **`PMC7915640` (*J. Fungi*, 2021):**
  > "Viscosity was estimated by ... with `a = 2.414 · 10⁻⁵ Pa s`, `b = 247.8 K`, and `c = 140 K`." *(Note: PMC7915640 misprints the base as `exp(-b/(T-c))` in prose whereas PMC10027447 prints the correct base-10 positive exponent `10^(247.8/(T-140))`.)*

## Verification Against Code

- **`U0099` (`pkg/thermo/shomate.go:527`, `muPaS = 2.414e-5 * math.Pow(10.0, 247.8/(tK-140.0))`):** Exact match to the formula and all three constants (`2.414e-5 Pa·s`, `247.8 K`, `140 K`), resolving the `NOT FOUND` status from Part 5 -> **MATCH**.

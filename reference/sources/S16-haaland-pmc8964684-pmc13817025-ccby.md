# S16 — Haaland (1983) Explicit Turbulent Friction Factor (*Sci. Rep.* 2022 & *Biotechnol. Bioeng.* 2026)

- **Citations:**
  1. *Application of the effective diameters of porous media to the non-Darcy flow analyses*. *Scientific Reports*, 2022. DOI: `10.1038/s41598-022-08135-x`, PMCID: `PMC8964684`.
  2. *A General Workflow for Tangential Flow Filtration Perfusion Scale-Up*. *Biotechnology and Bioengineering*, 2026. DOI: `10.1002/bit.70335`, PMCID: `PMC13817025`.
- **Canonical URLs:**
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC8964684/>
  - <https://pmc.ncbi.nlm.nih.gov/articles/PMC13817025/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `CC-BY-4.0` — Creative Commons Attribution 4.0 International (verified in both Europe PMC full-text XMLs: `https://creativecommons.org/licenses/by/4.0/`).
- **Inventory Items Covered:** `U0013` (Haaland formula; paired with MIT `fluids/friction.py` `S26` for `Re_crit = 2300`).

## Verbatim Excerpts (Europe PMC Full-Text XMLs)

- **`PMC8964684` (*Scientific Reports*, 2022):**
  > "In this study, the Haaland formula [51], proposed later and widely used as an alternative explicit formula, was chosen to evaluate the turbulent friction factor:"
  > `1 / f_turb^(0.5) ≈ -1.8 log10( C_1 / Re_e + C_2 )  where C_1 = 6.9, C_2 = ((ε / D) / 3.7)^1.11`
- **`PMC13817025` (*Biotechnol. Bioeng.*, 2026, Eq. 13):**
  > "To calculate the friction factor in turbulent flow regimes, the Haaland equation was used:
  > `1 / sqrt(f) = -1.8 log10( (ε/D / 3.7)^1.11 + 6.9 / Re )` (13)
  > where ε is the absolute roughness of the tube or lumen [m], ε/D is the relative roughness."

## Verification Against Code

- **`U0013` (`pkg/scrubber/blower.go:158-167`, `Re < 2300` laminar switch + Haaland turbulent branch):** Haaland formula (`-1.8`, `3.7`, `1.11`, `6.9`) matches verbatim, and `Re_crit = 2300` is corroborated by MIT `fluids/friction.py` (`S26`) -> **MATCH** (note: the guard fallback `f = 0.02` is a defensive numerical guard).

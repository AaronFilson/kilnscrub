# S10 — Hanna, Briggs & Hosker (1982, DOE/TIC-11223) and U.S. EPA AERMOD Model Formulation

- **Citations:**
  1. Hanna, S. R., Briggs, G. A., & Hosker, R. P., Jr. (1982). *Handbook on Atmospheric Diffusion*. U.S. Department of Energy Technical Information Center, Report **DOE/TIC-11223**, OSTI ID **5591108**.
  2. U.S. EPA, Office of Air Quality Planning and Standards. *AERMOD: Description of Model Formulation and Evaluation* (`aermod_mfd.pdf`).
- **Canonical URLs:**
  - DOE/TIC-11223 PDF: <https://www.osti.gov/servlets/purl/5591108>
  - EPA AERMOD MFD PDF: <https://gaftp.epa.gov/Air/aqmg/SCRAM/models/preferred/aermod/aermod_mfd.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government works in the public domain under 17 U.S.C. § 105 (U.S. DOE & U.S. EPA).
- **Inventory Items Covered:** `U0611`, `U1211`.

## Verbatim Excerpts — DOE/TIC-11223 (Hanna, Briggs & Hosker 1982, 110 pages)

- **Chapter 11, Sec. 11-2.1 (Visible plume height `< 100 m` limit):**
  > "Since ambient variables, such as q_e, q_s, and u, are assumed to be constant with height in this method, use of the method is limited to visible plume heights less than about 100 m"
- **Chapter 2, Sec. 2-3.2 (Bent-over plume & momentum-jet entrainment):**
  > "Consistent with the recommendations, β = 0.6 is used with the F_0 term in Eq. 2.14 and β = 0.4 + 1.2 (u/w_o) is used with the M_0 term. For buoyancy-dominated plumes, Eq. 2.14 becomes z = 1.6 F_0^(1/3) u^(-1) x^(2/3) (2.15)"
- **Chapter 2, Sec. 2-6 (Stack-tip downwash threshold `w_0 / u > 1.5`):**
  > "Downwash can be effectively prevented by maintaining the efflux velocity (w_o) at a magnitude greater than the crosswind velocity (u). The fact that downwash will not occur for w_o/u greater than 1.5 has been generally recognized. For w_o/u less than 1.5, Briggs (1973) suggests that the distance (h_d) that the plume downwashes below the top of the stack can be obtained by the following formula..."

## Verbatim Excerpts — EPA AERMOD MFD (Sec. 5.6.1, PDF p. 96, Eq. 91)

> "The plume rise for the direct source is given by the superposition of source momentum and buoyancy effects following Briggs (1984):
> `Δh_d = (3 F_m x / (β_j² u_p²) + 3 F_b x² / (2 β_1² u_p³))^(1/3)` (91)
> where `F_m = (T/T_s) w_s² r_s²` is the stack momentum flux, `F_b = g w_s r_s² (ΔT/T_s)` is the stack buoyant flux, `r_s` is the stack radius corrected for stack tip downwash, and `β_1 (= 0.6)` is an entrainment parameter."

## Verification Against Code

- **`U0611` (`pkg/studio/guide.go:335`, `< 100 m` height limit for Hanna Eq. 11.8):** Exact verbatim match to DOE/TIC-11223 Ch. 11 -> **MATCH**.
- **`U1211` (`pkg/studio/urban.go:751`, `z³ = (3/β²)(F_m/u²)x` with `β = 1/3 + u/w_0`):** The trajectory form `z³ = (3/β²)(F_m/u²)x` matches AERMOD Eq. (91) / DOE/TIC-11223 Eq. (2.14) (`F_b = 0` limit), while DOE/TIC-11223 gives `β_j = 0.4 + 1.2 (u/w_0) = 1.2 * (1/3 + u/w_0)` (a 20% higher entrainment coefficient than Briggs's 1984 `1/3 + u/w_0` used in the code) -> **PARTIAL**.

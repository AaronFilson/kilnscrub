# Science & Engineering Review, Part 3: Verified Findings and Remediation Plan

**Baseline:** commit `4ed6e1a` ("Upgrade science part 2."), branch `science-review-12-10`. **Date:** 2026-12-11.
**Reviews:** [`SCIENCE_REVIEW_PART2.md`](SCIENCE_REVIEW_PART2.md) (findings `F17`–`F40`, sources `[R1]`–`[R54]`) and [`SCIENCE_REVIEW_PART2_PLAN.md`](SCIENCE_REVIEW_PART2_PLAN.md) (`WP1`–`WP7`, marked complete).

## Evidence rule

Every statement in sections 2–5 was checked first-hand in this pass by one of:

- **[code]** reading the cited line at `4ed6e1a`;
- **[run]** running the tool built from `4ed6e1a` (CLI output, generated packet, or a scratch harness that imports the repo packages unmodified);
- **[image]** reading the page image of the source;
- **[text]** reading the text layer of the source PDF/HTML;
- **[snippet]** reading saved full-text-search snippets of a library scan (OCR, no page image). Used only where marked; treat page numbers from snippets as index-derived.

Anything that could not be checked this way is in section 6 and is not used by the plan. Numbers described as "arithmetic" are computed from confirmed inputs and the formula is stated.

Gate status at `4ed6e1a` **[run]**: `gofmt -l` clean, `go vet ./...` clean, `go test -race -count=1 ./...` passes (8 packages), coverage 93.7% line / 81.8% AST branch (gate 85 / 72). Three packages are individually below 72% branch: `pkg/scrubber` 70.0%, `pkg/model` 71.8%, `internal/web` 71.9%. `make build-full` and `make e2e-live` were not run.

---

## 1. Adversarial review of the previous review's findings

| # | Earlier finding | Verdict | Evidence |
|---|---|---|---|
| 1 | Latch `--reset` as documented does nothing | **Confirmed** | `G1` |
| 2 | Example config stale; feedforward inert on it | **Confirmed** | `G2` |
| 3 | Primary/trim ratios differ from plan `D1` (1.45/1.05 vs 1.35/1.15) | **Confirmed** | `types.go:491-494` [code] |
| 4 | `fully_modulated` `MinOutput` 0.65 deviates from plan | **Withdrawn** | Plan says `>= 0.55`; 0.65 satisfies it |
| 5 | Switch list is 23 values, not the six FS-380 ratings; 0.70 GPM is a fallback | **Confirmed, refined** | `G3` |
| 6 | `plan.go:645` prints a false inequality | **Confirmed** | `G3` |
| 7 | Venturi capture does not match the cited equation | **Confirmed** | `G5` |
| 8 | Off-grid packed-bed capture does not match the cited equation | **Confirmed** | `G6` |
| 9 | Budget Combo flooding uses an unsourced packing factor | **Confirmed** | `G9` |
| 10 | Eductor: pump, HCl and cut sheet not propagated | **Confirmed** | `G12` |
| 11 | `0.6245` still in `urban.go` | **Confirmed** | `G11` |
| 12 | Duplicate `P9` plumbing line | **Confirmed** | `G13` |
| 13 | Reclaimer coolant 18.2 GPM vs plan 24.5 GPM is a defect | **Withdrawn** | Tool states 100 °F supply / 128 °F return; 18.2 GPM is consistent with 71.5 kW at 28 °F. The plan's 24.5 GPM assumed 20 °F |
| 14 | Manifold packing restriction (`5c`) not delivered | **Confirmed** | `G9` |
| 15 | `F33` closed without mass-emission outputs; `--chlorine-hcl-fraction` unusable | **Confirmed** | `G14` |
| 16 | Stage 2 pre-scrub is an unsourced estimate | **Confirmed** | `G8` |
| 17 | "Kister 1.0 cP" floor has no reference | **Confirmed** | `G7` |
| 18 | Perry's wetting criterion not reported | **Confirmed** | Appears only in a comment, `frugal.go:122` [code] |
| 19 | 12 of 32 plan-named tests missing | **Confirmed** | `G15` |
| 20 | "About six of 32 rows matched" | **Not re-counted** | Excluded; `G15` lists only tests re-read in this pass |
| 21 | Control-law mutants survive `TestGeneratedConfigClosedLoop` | **Confirmed** | `G15` |
| 22 | Onda test tolerances "10–14× looser" | **Corrected** | 14× on `a_w/a_t`, 8× on HTU (`G15`) |
| 23 | Vacuum-guard test asserts the opposite of its plan row | **Confirmed** | `G15` |
| 24 | Oracle fixtures restate the Go formulas | **Confirmed** | `G15` |
| 25 | Part 2 benchmark numbers the tool does not print | **Confirmed** | `G16` |
| 26 | `[R50]` Turton attribution wrong | **Confirmed** | `G7` |
| 27 | `[R49]` Vol. 6 Ch. 11 does not carry the Morris & Jackson values | **Confirmed** [snippet] | `C3` |
| 28 | `[R45]` never cited | **Confirmed** | 0 occurrences of `[R45]` in the three Part 2 files |
| 29 | `[R4]` equation numbering and `f` | **Confirmed, refined** | `G5` |
| 30 | `[R35]` is an equal-density water jet pump | **Confirmed** | `C5` |
| 31 | `[R46]` table and wood type | **Confirmed** | `C6` |
| 32 | `[R52]` author list; 0.15–0.25 not found | **Confirmed in part** | `C4` |
| 33 | `[R14]` pages and "recommended" | **Confirmed** | `C7` |
| 34 | `[R18]` does not cover frozen devices | **Corrected** | p. 34 (clause 11.9.2) does cover stale transmitters and final-element feedback. It gives no damper timings, and clause 11.2.7 is about reset (`C8`) |
| 35 | `[R6]` worked example uses 70% of flood | **Confirmed** | `G7` |
| 36 | `[R7]` page numbers | **Confirmed** | `C9` |
| 37 | FS-380P rated to 212 °F; Belimo motor time 95 s | **Confirmed** | `G3`, `G4` |
| 38 | `[R40]` Stengel: about 96% leaves as salt | **Confirmed, reframed** | `G14` |
| 39 | `[R26]` HCl diffusivity "about 20% below" EPA | **Corrected** | 16–17% (`G10`) |
| 40 | `[R24]`/`[R25]`: 0.033 N/m is polyethylene | **Confirmed** | `G10` |
| 41 | Docs stale (README sample, 297 L, `ENGINEERING_VALIDATION.md:375`, `TEST_COVERAGE.md`, triplicated doc) | **Confirmed** | `G16` |
| 42 | Earlier notes on `[R9]`, `[R16]`, `[R22]`, `[R44]`, `[R48]`, `[R51]`, `[R53]` | **Not re-verified** | Excluded |

---

## 2. Confirmed findings

### Safety and controls

**`G1` — The documented latch reset is a no-op.**
- `docs/CONTROL_ALTERNATIVES_AND_RPI_BOM.md:139` gives `sudo kilnscrub daemon --reset --config /etc/kilnscrub/daemon.json`. No config file in the repo contains `latch_state_path`; only the systemd unit passes `--latch-file`. [code]
- With a latched file on disk, that command printed `interlock reset OK (latch_file="")`, exited 0, and left the file latched. Adding `--latch-file <path>` cleared it. [run]
- `BindLatchFile` is called once, in `NewController` (`controller.go:67`), so a running daemon does not see a file reset until it restarts; the doc does not say so. [code]
- Persist errors on trip are discarded: `_ = i.persistLatchLocked(...)` at `interlock.go:211,215,256`. [code]

**`G2` — `configs/kilnscrub.example.json` predates Part 2.** [code]
- The systemd install steps copy it to `/etc/kilnscrub/daemon.json`.
- It has `quench_pid.kd = 0.005` (default is now 0.0, `types.go:1046`), `min_output = 0.35`, and none of `design_evaporation_gpm`, `header_capacity_gpm`, `latch_state_path`, `kiln_input`.
- `evaluateQuenchFlowMarginLocked` returns immediately when `DesignEvaporationGPM <= 0` (`controller.go:355-358`), and the floor/trip validation at `types.go:1146` is skipped. On this config the Part 2 feedforward and hierarchy checks do nothing.

**`G3` — The hardwired flow switch is not specified against a real part.**
- Gems FS-380 datasheet (15-JUL-19) [text]: fixed settings `0.15, 0.25, 0.50, 1.00, 1.50, 2.00 GPM`; set point accuracy `±20% maximum`; differential `20% maximum`; `-20 to +275 °F`; "Flow settings are calibrated using water @ 70°F on **increasing** flow".
- Gems FS-380P [text]: operating temperature `0 to 212 °F` (50 PSI at 212 °F). `types.go:426` and `F18` say it is limited to 150 °F.
- Code (`types.go:427-430,520-552`) uses a 23-value list labelled "Gems FS-380 / FS-480 / FS-200 & Dwyer V6", treats each value as a **decreasing**-flow trip, and adds 10% for reset. [code]
- Datasheets [text]: FS-480 offers `0.50, 1.00, 1.50, 2.00, 3.00`; Dwyer V6 low-flow is adjustable (actuate `0.04–0.75`, de-actuate `0.03–0.60 GPM`, 1/2" pipe); a fixed `0.75 GPM` exists on FS-925 (±10%, 1/4" NPT, calibrated on increasing flow), not on FS-380 or FS-480; FS-10798 is adjustable `0.5–20 GPM`, 1/2" NPT, ±10%, differential 15% max, to 300 °F with brass/SS piston.
- For `wood_salt_24` no listed value fits, so the code falls through to an "adjustable piston" branch: `0.70 GPM` trip, `0.77 GPM` reset. [run]
- `plan.go:645` then prints "`0.67 GPM software trip > 0.70 GPM COTS switch`". [code]
- Arithmetic from the datasheet limits: a ±20% switch set at 0.70 GPM spans 0.56–0.84 GPM; design evaporation is 0.578 GPM and the unvalved primary is 0.838 GPM.
- Stale text: README lines 17 and 484 ("0.66 sw / 0.75 hw"), `CONTROL_ALTERNATIVES_AND_RPI_BOM.md:65` ("0.75 GPM"), `CUSTOM_FAB_DELUXE_GUIDE.md:284,289` ("1.35x evap = 0.78 GPM … above the 0.75 GPM FS-380 switch"), `scripts/generate_gifs.py:1148,1151,1167` (`< 0.25`). [code]

**`G4` — Damper actuator timings in code do not match the datasheet.**
- Belimo NFB24-SR-S datasheet (2025-12-23) [text]: motor running time `95 s / 90°`; fail-safe `<20 s @ -20…50 °C, <60 s @ -30 °C`.
- `interlock.go:19` comments "~150 s motor drive close"; `F19` says 75–150 s. The 180 s close timeout still exceeds 95 s.
- The 30 s open timeout (`interlock.go:18`) is shorter than the datasheet's `<60 s` at -30 °C.
- `NFB24-SR` without `-S` remains at `CONTROL_ALTERNATIVES_AND_RPI_BOM.md:132,189,244`. [code]

### Stage 2 venturi

**`G5` — The coded "Yung–Calvert finite-throat" penetration is not the equation it cites.**
- EPA-600/2-77-172 pp. 108–109 [image]: Eq. 5-44 is `ln Pt / B = -2 ∫₀^{u_d*} (1-u)^1.5 / (1-u+0.7/K_po)² du`; Eq. 5-45 is its closed form; Eq. 5-46 to 5-49 define `u_d*`, `x`, `K_po = d_pa² u_Gt / (9 μ_G d_d)` and `B = (Q_L/Q_G)(ρ_L/ρ_G)/C_Do`; Eq. 5-51 is the infinite-throat limit. None contains `f`.
- Same report p. 30 [image]: `f` belongs to Calvert's earlier model (Eq. 3-29/3-30): "For hydrophobic aerosols a value of 0.25 is suggested by Calvert … For hydrophilic particle materials it is usually equal to 0.5." p. 127 [image]: "equation 5-23 … contains no empirical constants."
- Same report p. 64 [image]: the drag law is Eq. 5-8, `C_Do = 0.22 + (24/N_Re)(1 + 0.15 N_Re^0.6)`.
- Code (`venturi.go:204-272`) uses a different integrand with `u = K_po·f/0.7`, `f = 0.5` (0.25 for smoke) and `C_D0 = 24/Re + 4/Re^(1/3)`, and cites "Environ. Sci. Technol. 12(4):456-459, Eq. 14; EPA-600/2-77-172, Eq. 5-44". [code]
- Numerical integration of Eq. 5-44 and the closed form 5-45 as printed (rounded constants 4.2 and 5.02) agree within 0.03%. [run]
- Results at the `wood_salt_24` state (357.52 K, `μ_G = 1.6038e-5 Pa·s`, `ρ_G = 0.8062`, `ρ_L = 969.0 kg/m³`, 70 m/s, `L/G = 0.0012`, throat 0.08 m, NaCl 2160 kg/m³, log-normal 0.55 µm, `σ_g = 1.8`, Davies slip, `λ = 66 nm`) [run]:

| Droplet | Tool | Eq. 5-45 with Eq. 5-8 drag | `F26` stated |
|---|---|---|---|
| 50 µm | 70.9% | 88.1% | 87.8% |
| 90.7 µm | 57.6% | 81.3% | 81.9% |
| 109.0 µm | 52.9% | 78.2% | 78.8% |

- The same substitution changes wood ash from 84.8% to 94.9% and wood smoke from 32.2% to 72.1% at 50 µm (the report's equation has no hydrophobic factor). [run]
- Published checks on that equation:
  - Parker, Le & Calvert (1982), p. 54 [image]: "For all conditions studied, the experimental cut diameters are larger than predicted by theory. This implies that the theory over-predicts the Venturi scrubber collection efficiency. For a liquid-to-gas ratio of 1 to 2 ℓ/m³ … the predicted cut diameters are approximately 20% smaller than those measured."
  - Huang, Tsai & Wang (2007), PDF p. 7 [text]: "Unlike Calvert's theory, Yung's theory does not contain the empirical factor f"; best-fit Calvert `f` was 0.38 for SiO₂ and 0.55 for NaCl in their submicron tests.
- The journal paper is 1978, not 1977 (Crossref: Environ. Sci. Technol. 12(4):456–459, DOI 10.1021/es60140a009). Its "Eq. 14" could not be read (section 6).
- `venturiDiffuserLossK = 0.25` cites "Idelchik Diagram 5-2". That diagram's expansion term at 6–8° and small area ratio is 0.07–0.11 of the inlet velocity head [image]. A 0.15–0.25 range was not found in it.

### Stage 3 absorber and packed beds

**`G6` — Off-grid packed-bed particle capture is overstated about 7× in the exponent.**
- EPA-600/7-79-020 pp. 65–66 [image]: `Pt = exp[-C₁ (Z/d_c) K_p]`, `K_p = d_p² C' ρ_p u_G / (9 μ_G d_c)` with `u_G` the superficial velocity and `d_c` the packing diameter, `C₁ = π / (2 (j + j²) ε)`.
- EPA-650/2-74-119-b p. 84 and Table 6-2 [image]: same form with `(ε - H_d)`; `j = 0.192` (1.27 cm), `0.190` (2.54 cm), `0.165` (3.8 cm).
- Code (`packedbed.go:686-700`) uses `j = 0.17`, puts `j·d_ring` in both `K_p` and the exponent, and uses interstitial velocity. The exponent coefficient becomes `π/(2 j² ε) = 73.45` at `ε = 0.74`; the source formula gives `9.39` (`j = 0.190`). [code] [run]
- At `F24`'s bed (`Z = 0.95 m`, `u_G = 0.353 m/s`, `ε = 0.74`, `d_c = 25.4 mm`, `μ_G = 1.6038e-5`) [run]:

| Particle | Code (impaction) | Source equation, `j = 0.190` |
|---|---|---|
| Smoke 0.30 µm, 1800 kg/m³, monodisperse / log-normal `σ_g` 1.75 | 6.50% / 9.57% | 0.85% / 1.36% |
| NaCl 0.55 µm, 2160 kg/m³, monodisperse / log-normal `σ_g` 1.8 | 20.2% / 26.9% | 2.84% / 4.81% |
| Ash 5 µm, 2400 kg/m³ | 100.0% | 87.7% |
| Ash 2 µm, 2400 kg/m³ | 93.6% | 29.6% |

- The source-equation column reproduces `F24`. `TestPackedBedImpactionAndDiffusionReference` asserts none of these numbers and requires `5 µm > 0.95`. [code]

**`G7` — Flooding correlation: wrong attribution, and the ordinate is not the one printed with the polynomial.**
- The cubic `ln Y = -3.7121 - 1.0371 ln X - 0.1501 (ln X)² - 0.007544 (ln X)³` is printed in Haque & Palanki (2025), Table 2, attributed to Leva (1992) via Seider, Seader & Lewin, 3rd ed. [text], and in Seider et al. as Eq. 19.15, "The Leva flooding correlation fits the following equation" [snippet]. A full-text search of the 2003 and 2009 Turton editions found neither coefficient [snippet].
- Code comments and the option name `turton_leva` attribute it to Turton (`packedbed.go:53-56,72`; `types.go`). [code]
- Haque's Table 2 gives the ordinate that goes with it: `Y = (U_f² F_p / g)(ρ_G/ρ_H2O) f(ρ_L) f(μ_L)`, `f(ρ_L) = -0.8787 + 2.6776 r - 0.6313 r²` with `r = ρ_H2O/ρ_L`, `f(μ_L) = 0.96 μ_L^0.19` [text]. Seider states the viscosity function applies "for liquid viscosities from 0.3 cP to 20 cP" and density ratios 0.65–1.4 [snippet].
- Code uses `Y = U² F_p μ^0.2 (ρ_G/ρ_L) / g` with `μ` floored at 1.0 cP and attributes the floor to "Kister (Distillation Design, 1992, Sec. 8.2.4) & Strigle" (`packedbed.go:368-371`). [code] No accessible source states that floor (section 6).
- The EPA flooding kernel itself is sound: with the EPA example's own inputs (abscissa 0.0485, 70% of flood) it returns ordinate 0.1764 and D = 8.72 ft, against EPA's 0.1757 and 8.74 ft. [run] [text]
- `TestEPAAcidGasWorkedExample` does not use those inputs: it uses 20,000 acfm (EPA: 22,288), abscissa 0.045 (EPA: 0.0485), 60% of flood (EPA: 70%), and a ±0.20 ft window around 8.85 ft. With the EPA abscissa at 60% the kernel gives 9.42 ft. [code] [run]

**`G8` — Stage 2 HCl pre-scrub credit.** [code] [run]
- `ComputeVenturiHClPreScrub` (`packedbed.go:318-350`) uses a 0.45 slip factor, a 0.35 "effectiveness" factor, an NTU cap of 1.10 and an output cap of 0.75; none has a reference.
- It uses throat length `max(0.08, 3.0·D_th)` = 0.141 m; `SizeVenturi` uses `max(0.08, 1.5·D_th)` = 0.080 m.
- It returns 28.6%; `F22` computed 43.9–69.7%. The value is printed everywhere and applied only with `--credit-upstream-hcl`.

**`G9` — Parallel-manifold packing.**
- `options.go:580-660` still specifies 0.25", 0.375", 0.5" "PP Mini Intalox Saddles" with `F_p = 520, 390, 310 m⁻¹`. EPA Cost Manual (2021) Table B-1 lists polypropylene Pall rings starting at 5/8" (`F_p = 97 ft⁻¹`). [code] [text]
- For `diy_ceramic_rings` the code scales to `310 × 420/170 = 765.9 m⁻¹` (`options.go:705`). [code]
- Published values for 1/2" (13 mm) ceramic Raschig rings: Perry's 8th Table 14-13, normal 1900 / dry 1705 m⁻¹ [text]; EPA Table B-1, 640 ft⁻¹ = 2100 m⁻¹ [text].
- The Budget Combo prints "17 × 4" … 66.1% flood". [run] The coded flooding velocity scales as `F_p^-0.5`, so the same 17 pipes are at 98.6%, 104.1% and 109.4% of flood for 1705, 1900 and 2100 m⁻¹ (arithmetic).

**`G10` — Onda inputs and applicability.**
- Critical surface tension: `packedbed.go:33` uses 0.033 N/m for polypropylene and cites "Perry's 8th ed. Table 14-15". That table is "Overall Coefficients for Representative Packings, CO₂-air-caustic system" (p. 14-68) [text]. 0.033 N/m is the polyethylene value; Gossett et al. (1985) p. 43 gives "33 dynes/cm for polyethylene, 28.5 dynes/cm for polypropylene (Fowkes, 1964)" [text], and Staudinger (1986) p. 181 tabulates the same [text].
- With `PackingCriticalSurfaceTension = 0.0285` the tool gives `a_w/a_t = 0.398`, HTU 0.349 m and a 1.65 m bed (default: 0.432, 0.321 m, 1.50 m). [run]
- Onda (1968) p. 56 [text]: the wetted-area equation was shown "within ±20% error to the column packed with Raschig rings, Berl saddles, Spheres and rods made of ceramic, glass, and polyvinylchloride, and also coated with paraffine film." Pall rings and polypropylene are not in that set.
- Gossett et al. (1985), abstract [text]: for polypropylene Pall rings 5/8–2", "agreement with measured values was within 20 percent" — for liquid-controlled `K_La` in air stripping, not gas-film HCl absorption.
- Diffusivity: `HClGasDiffusivityEPAAirScaled` cites "Table 1.2 … 0.16 cm²/s at 273.15 K" (`packedbed.go:240-242`). EPA Table 1.2 is "Random Packing Costs"; the value is in Table 1.8, 0.187 cm²/s at 25 °C. [text]
- Tang, Cox & Kalberer (2014) Table 6 [text]: measured HCl in air 122 Torr·cm²/s at 296 K (0.161 cm²/s); the EPA-scaled function gives 0.184 at 296 K, 15% higher. [run]
- The coded Brokaw binary HCl–N₂ value against the measurements in that table [run]:

| T (K) | Measured (Torr·cm²/s) | Code | Difference |
|---|---|---|---|
| 296 (preferred) | 118 ± 7 | 131.9 | +11.8% |
| 324 | 132 | 155.6 | +17.8% |
| 373 | 198 | 200.4 | +1.2% |
| 423 | 259 | 250.5 | −3.3% |
| 474 | 318 | 305.9 | −3.8% |
| 523 | 370 | 363.1 | −1.9% |

  `F22`'s statement that the Brokaw value "matches" the 296 K measurement is 12% off. The design point (357.5 K) lies between the 324 K and 373 K rows. No measured HCl–water-vapour diffusivity was found (section 6).

### Urban models and options

**`G11` — The visible-plume length is not Hanna Eq. 11.7–11.8.**
- Hanna, Briggs & Hosker (1982) pp. 76–77 [image]: `V/V₀ = [1 + 0.28 (z/R₀)(u/w₀)^½]²` (11.4); `z_l = 3.6 R₀ (w₀/u)^½ [((q_p0+q_L0)/(q_s-q_e))^½ - 1]` (11.7); `x_l = 3.4 R₀^(3/2) u^(3/4) w₀^(3/4) F₀^(-1/2) [ … ]^(3/2)` (11.8). The text derives 0.28 from a moisture-plume radius 0.71× the thermal radius, itself 1/1.5 of the momentum radius. "Use of the method is limited to visible plume heights less than about 100 m."
- Code (`urban.go:841-878`) uses `R = R₀ + 0.60 z` and `V/V₀ = u R² / (w₀ R₀²)`. [code] At large `z` this dilutes `(0.60/0.28)² = 4.6×` faster than Eq. 11.4 (arithmetic).
- Evaluating Eq. 11.7–11.8 with the tool's own `R₀`, `w₀`, 5 mph wind, buoyancy flux and required dilution ratio (instrumented scratch build, repo untouched) [run]:

| Case | Tool prints | Eq. 11.7–11.8, same inputs |
|---|---|---|
| Bare stack (`R₀ = 0.089 m`, `w₀ = 4.86 m/s`, ratio 142.7) | 15.8 m (52 ft) | 52.1 m (171 ft) |
| With diluter (`R₀ = 0.127 m`, `w₀ = 16.4 m/s`, ratio 20.8) | 1.2 m (4 ft) | 41.0 m (134 ft) |

  Eq. 11.8 assumes a buoyancy-dominated bent-over plume; the diluter exit is a momentum jet (`F_m = 4.08` vs `F_b = 0.14`), so the second row is outside the equation's stated basis.
- `urban.go:703,736` still use `0.6245`. ASHRAE Fundamentals 2017, Ch. 1: `18.015268/28.966 = 0.621945` [text].

**`G12` — Eductor mode.** [run]
- Guide prints a 1.95" jet and 4.50" throat; `shop_plan.json` cut sheets in the same packet still say "8.0" -> 1.85" throat".
- `options.go:365` checks flooding at `0.0028 × Q_mix`; guide and both BOMs keep the 5.4 GPM pump.
- The guide prints "~9.8 ppm HCl", identical to the inline design, alongside "motive air dilutes Stage 3 inlet y_HCl by 2.48x".
- `[R35]` (Sanger, NASA TN D-4445) is a water jet pump: "both fluids are incompressible and of equal density" [text].

**`G13` — Reclaimer shop plan has two lines with ID `P9`** (18.2 GPM glycol loop; 0.32 GPM "Acid-Condensate Return & Outdoor Dry-Cooler Loop"), and `P8` is also a condensate return. [run]

### Inputs, outputs, tests and docs

**`G14` — Salt partition and emissions output.**
- `--chlorine-hcl-fraction 0.5` fails: "salt partition fractions (hcl=0.5000 + fume=0.0000 + retained=0.0000 = 0.5000) must sum to 1.0". There are no flags for the other two fractions. [run]
- The design JSON has no particulate mass rate, particulate concentration, HCl mass rate or opacity field. [run] Plan `WP6` lists `F33` as closed.
- Salt-charge inputs exist in the model but have no CLI flag, and no "time average" wording exists in `web/src`. [code]
- Stengel (2010) p. 3 [text]: "Most of the salt introduced into a salt kiln exits as salt, around 96% or more." This is the author's summary of work by Shynkaruk and Meanley; the article gives no concentrations or citations. No primary measurement was opened (section 6). The default (100% to HCl) is therefore an upper bound for HCl and implies zero salt fume load.

**`G15` — Tests.** [code] [run]
- Missing by name (12): `TestPlumeLengthHannaAndPropertyLineStatus`, `TestEductorTwoDiametersAndPumpConsistent`, `TestManifoldDropInBlowerAndBudgetComboNoFlood`, `TestCondensingReclaimerFullSizing`, `TestWaterTotalsReconcile`, `TestUFCOctaveNoiseModel`, `TestReadmeNumbersMatchTool`, `TestFiringRateByConstruction`, `TestSaltSplitConservesChlorineAndSumpBrine`, `TestHClFigureStatesTimeAverage`, `TestBlowerVacuumGuardAndEjectorNoDeadClamp`, `TestExpandedOracleFixtures`.
- Overlay mutants of `controller.go`, re-run in this pass:
  - constant output: 7 control tests fail; `pkg/studio` (which holds `TestGeneratedConfigClosedLoop`) passes;
  - inverted error sign: 5 control tests fail; `pkg/studio` passes;
  - output floor removed: only `TestDirectActingPIDSignNoRunaway` fails, and it steps the controller once with no plant.
- `TestOndaWettedAreaAndHTUReference` accepts `a_w/a_t` in 0.38–0.52 (plan: ±0.005) and HTU in 0.28–0.38 m (plan: ±0.006).
- `TestFiniteThroatConvergesAndOrdersDroplets` asserts ordering and smoothness only.
- `TestBlowerVacuumGuards` asserts `StandardAirStaticPressure` returns `(0, 0)` at total vacuum; the plan row says it must never return 0 silently.
- `scripts/generate_oracle.py:294-317` is the same finite-throat formula as the Go code; fixture metadata reads `chemicals 1.5.2 (embedded IEEE-754 parity)`.

**`G16` — Documents.** [code] [run]
- Part 2 benchmark vs tool: HCl band 16.0–45.9 ppm vs 9.8–28.8; pre-scrub ~45% vs ~29%; HTU 0.325 m vs 0.321 m; switch / reset 0.75 / 0.83 GPM vs 0.70 / 0.77.
- README sample output (lines 373–382) is pre-Part 2: 84.2% NaCl, `Z_pack = 1.050 m`, 10.0 ppm, 21.21 inWC. README lines 92, 223 (21.2 / 33.4 inWC) and 283 (`+$2,850`; tool prints `+$3425`) are stale.
- "297 L" remains in `CHIMNEY_TOP_SPRAY_CASE_STUDY.md:186,192` and `ARCHITECTURE_TRADE_STUDY.md:206`.
- `ENGINEERING_VALIDATION.md:375` describes the 0.226 m / 1.05 m absorber as current.
- `TEST_COVERAGE.md` shows 95.8 / 95.6 / 85.3%; measured 94.0 / 93.7 / 81.8%.
- `SCIENCE_REVIEW_PART2_FINDINGS_AND_PLAN.md` has 10 lines not found in the other two Part 2 files.
- README links none of the science-review documents.
- `SCIENCE_REVIEW_PLAN.md:31,232` still cite only Åström & Murray; the wood LHV comment (`scrubber.go:29-31`) is unchanged.

---

## 3. Citation corrections

| ID | Part 2 says | Verified |
|---|---|---|
| `C1` | `[R50]` Turton et al. | Seider, Seader & Lewin, *Product and Process Design Principles*, 3rd ed., Eq. 19.15 (Leva 1992 correlation); reproduced in Haque & Palanki (2025) Table 2 (`G7`) |
| `C2` | `[R4]` "1977 Eq. 14"; Eq. 5-45 is the infinite-throat form | Report is EPA-600/2-77-172 (1977); Eq. 5-45 is finite-throat, Eq. 5-51 infinite-throat; journal paper is 1978 (`G5`) |
| `C3` | `[R49]` C&R Vol. 6 Ch. 11 confirms Morris & Jackson | Vol. 6 §11.14.6 refers the reader to Vol. 2 and quotes Kister and Norman instead [snippet]. Morris & Jackson (1953): 0.85 ft³/hr·ft (0.08 m³/hr·m) "for all packings except rings of diameter greater than 3 in. and grids of pitch greater than 2 in."; 1.3 ft³/hr·ft (0.12) for the rest [snippet]. EPA (2021 edition, PDF p. 79) states the reverse assignment [text], which supports `F38`. `[R45]` (slide: "MWR = 0.08 … for dp < 75 mm; 0.12 … for dp > 75 mm" [text]) is listed but never cited |
| `C4` | `[R52]` "Leith, Martin & Cooper (1985)"; K = 0.15–0.25 | Leith, Cooper & Rudnick (1985), *Aerosol Sci. Technol.* 4(2):239–243 (Crossref). The 0.15–0.25 range was not found in any opened source (`G5`) |
| `C5` | `[R35]` supports a variable-density gas eductor | Equal-density incompressible water jet pump (`G12`). Open alternatives that treat unlike gases: Flügel, NACA TM 982 (1941), §IV "Jet pumps for dissimilar substances" [text]; Manganiello & Bogatsky, NACA Report 818 (1945), exhaust-gas ejectors pumping air, pressure rise as a function of "temperature ratio of exhaust gas to air" [text] |
| `C6` | `[R46]` Table 4.3; "mean dry hardwood" | Table 4.3 is elemental composition. 18.73 MJ/kg is in the text: "average net calorific value of billets and chopped and split logs on a dry basis" [text] |
| `C7` | `[R14]` pp. 4-48, 4-70; "required" | §4.4.5 is on pp. 4-76 to 4-77: "The following safety interlocks relating to the scrubber operation are recommended" [text] |
| `C8` | `[R18]` clause 11.2.7 for frozen devices and damper timing | Clause 11.2.7 is manual reset. Stale-signal and feedback diagnostics are in clause 11.9.2 (printed p. 34). No damper or stroke time appears in the standard [text] |
| `C9` | `[R7]` pp. 14-69 to 14-72 | Table 14-13 is on pp. 14-60 to 14-61; Table 14-16 on p. 14-79. The text adds: "For water (σ = 70 mN/m) the author believes that double the values from Table 14-16 is reasonable" [text] |
| `C10` | `[R6]` example at 60% of flood, X = 0.01 | 70% of flood, abscissa 0.0485, ordinate 0.1757, A = 60 ft², D = 8.74 ft (`G7`) |
| `C11` | Code: "Perry's Table 14-15: 33 dyn/cm" | Not in that table (`G10`) |
| `C12` | Code: "EPA Table 1.2 … 0.16 cm²/s at 273.15 K" | Table 1.8, 0.187 cm²/s at 25 °C (`G10`) |
| `C13` | `F18`, `types.go:426`: FS-380P ≤ 150 °F | 0 to 212 °F (`G3`) |
| `C14` | `F19`: damper travel 15–20 s / 75–150 s `[R18]` | Belimo datasheet: <20 s (<60 s at -30 °C) / 95 s (`G4`) |

---

## 4. Sources used (new or re-verified)

| ID | Source | Evidence | Used for |
|---|---|---|---|
| `S1` | Yung, Calvert & Barbarika (1977), *Venturi Scrubber Performance Model*, EPA-600/2-77-172, pp. 30, 64, 108–109, 127 | image | `G5` |
| `S2` | Parker, Le & Calvert (1982), "Investigation of Venturi Scrubber Efficiency and Pressure Drop", EPA-600/9-82-005c, pp. 51–59 | image | `G5` caveat |
| `S3` | Huang, Tsai & Wang (2007), *J. Environ. Eng.* 133(4):454–461 | text | `G5` caveat |
| `S4` | Calvert, Yung & Leung (1975), EPA-650/2-74-119-b, pp. 83–86, Tables 6-1, 6-2 | image | `G6` |
| `S5` | Yung et al. (1979), EPA-600/7-79-020, pp. 65–66 | image | `G6` |
| `S6` | Haque & Palanki (2025), *Processes* 13(2):424, Table 2 | text | `G7` |
| `S7` | Seider, Seader, Lewin & Widagdo, *Product and Process Design Principles*, 3rd ed., Ch. 19, Eq. 19.15–19.18 | snippet | `G7` |
| `S8` | U.S. EPA, *Air Pollution Control Cost Manual*, Sec. 5.2 Ch. 1 (worked example, Table 1.8) and 2021 edition (Table B-1; minimum-wetting text on PDF p. 79) | text | `G7`, `G9`, `G10`, `C3` |
| `S9` | *Perry's Chemical Engineers' Handbook*, 8th ed., Tables 14-13, 14-15, 14-16, Eq. 14-166 | text | `G9`, `G10`, `C9` |
| `S10` | Onda, Takeuchi & Okumoto (1968), *J. Chem. Eng. Japan* 1(1):56–62 | text | `G10` |
| `S11` | Gossett et al. (1985), ESL-TR-85-18 (DTIC ADA158811), abstract and p. 43 | text | `G10` |
| `S12` | Staudinger (1986), MS thesis, Virginia Tech, pp. 81, 181 | text | `G10` |
| `S13` | Tang, Cox & Kalberer (2014), *Atmos. Chem. Phys.* 14:9233–9247, Table 6 | text | `G10` |
| `S14` | Hanna, Briggs & Hosker (1982), *Handbook on Atmospheric Diffusion*, DOE/TIC-11223, pp. 76–77 | image | `G11` |
| `S15` | ASHRAE Handbook—Fundamentals (2017), Ch. 1, Eq. 8 and 20 | text | `G11` |
| `S16` | Gems Sensors catalog pages: FS-380 (15-JUL-19), FS-380P, FS-480, FS-925, FS-10798 (30-JUL-14); Dwyer V6 datasheet DS-V6 Rev. 4 (1/21) | text | `G3` |
| `S17` | Belimo NFB24-SR-S technical data sheet (2025-12-23) | text | `G4` |
| `S18` | Idel'chik, *Handbook of Hydraulic Resistance*, AEC-tr-6630 (1966), Diagram 5-2 | image | `G5` |
| `S19` | Flügel, NACA TM 982 (1941); Manganiello & Bogatsky, NACA Report 818 (1945); Sanger, NASA TN D-4445 (1968) | text | `C5` |
| `S20` | Stengel, in *The Salt Glaze Surface* (2010), pp. 2–3 | text | `G14` |
| `S21` | IS/IEC 61511-2:2003, clauses 10.3.1, 11.2.7, 11.9.2 | text | `C8`, `P1` |
| `S22` | Flagiello et al. (2021), *ChemEngineering* 5:43, Table 4 (Billet & Schultes constants: plastic Pall ring 25 mm, a = 225 m²/m³, ε = 0.887, C_L = 0.905, C_V = 0.446) | text | `P3` option |
| `S23` | Morris & Jackson (1953), *Absorption Towers*; Coulson & Richardson Vol. 2 (5th ed.) and Vol. 6 (1996) | snippet | `C3` |

Downloaded copies are in the session scratch folder (`refs-a`, `refs-b`, `refs-c`, `p3-a`, `p3-b`, `p3-c`); that folder is temporary and should be copied somewhere durable if the copies are wanted.

---

## 5. Plan

Gates after every package, as in Part 2: `make check`, `make coverage-branch`, and `make build-full` + `make e2e-live` for UI or schema changes. Each acceptance value below was computed or read in this pass.

### Decisions needed first

| # | Decision | Options | Recommendation |
|---|---|---|---|
| `D8` | Venturi capture model | (a) EPA-600/2-77-172 Eq. 5-45 exactly, with Eq. 5-8 drag and no `f`; (b) Calvert Eq. 3-29/3-30 with `f`, labelled as the infinite-throat model | (a) as the labelled default, with the Parker (1982) over-prediction statement printed beside every capture figure. The current formula is neither and should not ship under either name |
| `D9` | Polypropylene critical surface tension | 0.033 N/m (polyethylene value) or 0.0285 N/m (Fowkes 1964 via Gossett 1985) | 0.0285; the default bed becomes 1.65 m |
| `D10` | Hardwired flow switch | Fixed FS-380 rating; adjustable FS-10798 (0.5–20 GPM, ±10%); or drop the mechanical switch in favour of the flowmeter plus the 200 °F snap-disc | Owner's call; `P2` implements whichever is chosen against datasheet tolerances |
| `D11` | DIY ceramic ring packing factor | Perry's 1900 m⁻¹ / EPA 2100 m⁻¹ for 13 mm ceramic Raschig, or a measured value | Use 1900 m⁻¹ until a measurement exists; label the DIY ring as unmeasured |
| `D12` | Plume model | Eq. 11.4/11.7/11.8 as printed, or keep the current law under a non-Hanna label | Implement as printed; keep the diluter case flagged as outside the equation's buoyant-plume basis |
| `D13` | Default salt partition | Keep 100% → HCl (HCl upper bound); or report a second bound with salt leaving as fume | Keep the HCl bound for absorber sizing and add the fume bound for Stage 2 loading and emissions (`P6`) |

### `P1` — Latch reset, example config, damper timing (closes `G1`, `G2`, `G4`)

| # | Change | Where |
|---|---|---|
| 1a | Add `latch_state_path` to `configs/kilnscrub.example.json`; regenerate that file from the current `wood_salt_24` packet `daemon.json` so it carries `design_evaporation_gpm`, `header_capacity_gpm`, `primary_unvalved_gpm`, `kiln_input` and `kd = 0` | `configs/`, `packet.go` |
| 1b | Make `daemon --reset` return a non-zero error when the resolved latch path is empty | `cmd/kilnscrub/main.go:1121-1136` |
| 1c | Log (do not discard) persist errors on trip; surface them in `ControlStatus` | `interlock.go:211,215,256` |
| 1d | Document that the running service must be restarted after `--reset`, and give the full command including `--latch-file` | `CONTROL_ALTERNATIVES_AND_RPI_BOM.md:139`, service file header |
| 1e | Correct the actuator comments to 95 s motor / <20 s spring (<60 s at -30 °C) `[S17]`; raise the default open timeout above 60 s or state the -20 °C limit; replace `NFB24-SR` with `NFB24-SR-S` at lines 132, 189, 244 | `interlock.go:18-19`, docs |

Tests: reset with no latch path exits non-zero; reset with the example config clears a latched file; a controller started on the example config raises `LOW_SPRAY_MARGIN` when flow drops below 1.25× design evaporation; a failing latch write is reported.

### `P2` — Flow-switch model and hierarchy text (closes `G3`; needs `D10`)

| # | Change | Where |
|---|---|---|
| 2a | Replace `cotsFlowSwitchRatingsGPM` with per-product records from `[S16]`: settings, accuracy, differential, calibration direction, temperature limit, port size | `pkg/model/types.go` |
| 2b | Model the switch as actuating at setting `S` on rising flow and releasing no lower than `S·(1 − differential)` on falling flow, each widened by the accuracy tolerance. Require worst-case release above design evaporation and worst-case actuation below the minimum normal flow; report "no catalog part fits" instead of inventing a setting | `ComputeQuenchSpraySpec` |
| 2c | Fix the printed chain so every `>` is true, and drive README, `CONTROL_ALTERNATIVES…:65`, `CUSTOM_FAB_DELUXE_GUIDE.md:284,289` and `generate_gifs.py` from the helper | `plan.go:645`, docs, script |
| 2d | Remove the "150 F-limited FS-380P" statements | `types.go:426`, Part 2 `F18` |

Tests: for every preset and mode, each printed inequality holds numerically; the selected part exists in the table with its tolerance band inside the stated limits; a preset with no fitting part produces the explicit message.

### `P3` — Stage 3 absorber (closes `G7`, `G8`, `G10`; needs `D9`)

| # | Change | Where |
|---|---|---|
| 3a | Rename `turton_leva` to `leva_1992` (keep the old name as an accepted alias) and cite `[S6]`, `[S7]` | `types.go`, `packedbed.go`, CLI help, docs |
| 3b | Before changing the ordinate, read Seider 3rd ed. p. 506 (Eq. 19.16–19.18) against Haque's Table 2. If they agree, implement `Y = (U_f² F_p/g)(ρ_G/ρ_H2O) f(ρ_L) f(μ_L)` with the stated validity limits and remove the 1.0 cP floor; warn outside 0.3–20 cP or density ratio 0.65–1.4 | `EckertFloodingVelocity` |
| 3c | If 3b cannot be confirmed, keep the present ordinate, delete the Kister/Strigle attribution and label the 1.0 cP floor as a project conservatism | `packedbed.go:368-371` |
| 3d | Set the polypropylene default per `D9`; correct the two table citations (`C11`, `C12`) | `packedbed.go:33-34,240-242` |
| 3e | Print with the HTU: the packings Onda was fitted to `[S10]`, and the measured-vs-Brokaw table from `G10` as the basis for the diffusivity uncertainty | CLI, guide |
| 3f | Pre-scrub: use the venturi's own throat length; either source the 0.45 / 0.35 / 1.10 / 0.75 constants or print the figure as "unvalidated estimate" and stop quoting it in headline text | `ComputeVenturiHClPreScrub`, `main.go`, `guide.go` |
| 3g | Print Perry's Table 14-16 polypropylene minimum wetting rate (4.0 m³/(m²·h) × (200/a_p)^0.5, doubled for water per the handbook text) beside the tool's liquid flux | `packedbed.go`, CLI |

Tests:
- `TestEPAAcidGasWorkedExample` rewritten to EPA's inputs: abscissa 0.0485, 70% of flood, 3,263 lb-mol/h × 29 lb/lb-mol, `F_p = 65 ft⁻¹`; assert ordinate 0.1757 ± 0.002 and D = 8.74 ± 0.05 ft.
- `TestOndaWettedAreaAndHTUReference`: at the `wood_salt_24` state assert `a_w/a_t = 0.432 ± 0.005` and HTU `0.321 ± 0.006 m` for `σ_c = 0.033`, and `0.398 ± 0.005` / `0.349 ± 0.006 m` for `σ_c = 0.0285`.
- New diffusivity test: Brokaw HCl–N₂ within the percentages in `G10` at the six temperatures.

### `P4` — Stage 2 venturi (closes `G5`; needs `D8`)

| # | Change | Where |
|---|---|---|
| 4a | Implement Eq. 5-45 with Eq. 5-46 to 5-49 and Eq. 5-8 drag, no `f`; keep `CalvertPenetration` (Eq. 3-29/3-30 with `f`) as a separately named comparison | `venturi.go` |
| 4b | Replace the citation string with "EPA-600/2-77-172 Eq. 5-45 (finite throat), Eq. 5-51 (infinite throat)"; remove "1977 Eq. 14" everywhere, including fixture metadata and Part 2 | `venturi.go`, `generate_oracle.py`, docs |
| 4c | Print with every capture figure: predicted cut diameters about 20% smaller than measured in the authors' own pilot tests `[S2]` | CLI, guide, UI |
| 4d | Relabel `venturiDiffuserLossK = 0.25` as a project allowance; cite Idelchik Diagram 5-2 only for the dry expansion term it tabulates | `venturi.go:18-21` |
| 4e | Oracle: replace the same-formula Python with direct numerical integration of Eq. 5-44 | `generate_oracle.py`, fixtures |

Tests:
- Closed form equals numerical integral within 0.03%. Reference values of `-ln Pt / B` (closed form as printed):

| `K_po` | `u_d* = 0.25` | `0.50` | `0.75` | `1.00` |
|---|---|---|---|---|
| 0.5 | 0.07889 | 0.13892 | 0.17519 | 0.18524 |
| 2 | 0.27227 | 0.53104 | 0.74641 | 0.83903 |
| 10 | 0.45880 | 0.97096 | 1.55008 | 2.04786 |
| 50 | 0.51899 | 1.12657 | 1.89323 | 2.99606 |

- `wood_salt_24`, 50 µm: `Re = 175.94`, `C_Do = 0.8116`, `u_d* = 0.7142`, `B = 1.7772`; monodisperse 0.55 µm NaCl 91.65%; log-normal NaCl 88.05%, 81.25%, 78.19% at 50, 90.7, 109.0 µm (tolerance ±0.1 point).

### `P5` — Packed-bed particle capture (closes `G6`)

| # | Change | Where |
|---|---|---|
| 5a | Implement `Pt = exp[-π/(2 (j + j²)(ε − H_d)) · (Z/d_c) · K_p]` with `K_p` on superficial velocity and packing diameter; `j` from Table 6-2 by packing size | `PackedBedImpactionEfficiency` |
| 5b | Correct the comment: the equation is in `[S4]` p. 84 and `[S5]` p. 65; note that `[S4]` prints "Pt = 1 − exp[…]" while `[S5]` prints "Pt = exp[…]" for the same model | `packedbed.go:680-685` |
| 5c | Regenerate the off-grid capture sentences from the corrected kernel | `frugal.go:1494-1510` |

Tests: the source-equation column of the `G6` table at the stated inputs (±0.05 point), replacing the current `5 µm > 0.95` assertion.

### `P6` — Options and outputs (closes `G9`, `G11`, `G12`, `G13`, `G14`; needs `D11`–`D13`)

| # | Change | Where |
|---|---|---|
| 6a | Manifold: remove the 0.25–0.5" plastic entries or source them; size pipe count from the active media's sourced `F_p` (`D11`) | `options.go:580-760` |
| 6b | Plume: implement Eq. 11.4, 11.7, 11.8; state the 100 m limit and the buoyant-plume basis; replace `0.6245` with `0.621945` | `urban.go:703,736,841-878` |
| 6c | Eductor: use the same recirculation flow for the flood check, pump, BOMs and plumbing lines; recompute Stage 3 inlet and outlet HCl on the diluted stream; cut sheets use the nozzle and throat diameters; replace `[R35]` with `[S19]` | `options.go`, `guide.go`, `plan.go`, `cots.go`, `urban.go` |
| 6d | Give the two reclaimer lines distinct IDs and remove the duplicated condensate return | `plan.go:741,1822` |
| 6e | Add `--salt-fume-fraction` and `--salt-retained-fraction`, or derive the remainder when only the HCl fraction is given; add salt-charge flags | `cmd/kilnscrub/main.go` |
| 6f | Add HCl mass rate and, for a stated partition, salt-fume mass rate and concentration at the stack; print both `D13` bounds. Do not add opacity (no sourced model) | `scrubber.go`, `types.go`, CLI, UI |

Tests: Budget Combo at `F_p = 1900 m⁻¹` reports ≤ 75% of flood; plume test reproduces 52.1 m for the bare-stack inputs in `G11`; eductor pump, flood-check flow and plumbing line agree; shop-plan IDs are unique; chlorine is conserved across any partition and `--chlorine-hcl-fraction 0.5` alone is accepted.

### `P7` — Tests and documents (closes `G15`, `G16`, section 3)

| # | Change |
|---|---|
| 7a | Add the 12 missing tests with the assertions their Part 2 plan rows state, updated by `P2`–`P6` where the target number changed |
| 7b | Make `TestGeneratedConfigClosedLoop` fail under the constant-output and inverted-sign mutants (assert the valve responds to an imposed inlet surge and returns), and add a closed-loop assertion that fails when the output floor is removed |
| 7c | `StandardAirStaticPressure` returns an error at total vacuum; update `TestBlowerVacuumGuards` |
| 7d | Add `TestReadmeNumbersMatchTool`: parse the README sample block and headline figures and compare with tool output |
| 7e | Apply `C1`–`C14` to Part 2 and to code comments; cite or remove `[R45]`; update `SCIENCE_REVIEW_PLAN.md:31,232` and the wood LHV comment |
| 7f | Replace the Part 2 benchmark block and the README sample with regenerated output; fix "297 L", `ENGINEERING_VALIDATION.md:375`, README lines 92, 223, 283; regenerate `TEST_COVERAGE.md` |
| 7g | Delete `SCIENCE_REVIEW_PART2_FINDINGS_AND_PLAN.md` or reduce it to links; link the science-review documents from the README; change the Part 2 "Execution Status" heading to reflect what is open |

Order: `P1` and `P2` first (safety), then `P5` and `P4` (overstated capture and wrong model), `P3`, `P6`, `P7`. `P7b` should land with `P1`.

---

## 6. Not confirmed — excluded from the plan

| Item | Status |
|---|---|
| Yung, Calvert & Barbarika (1978) journal text, including its "Eq. 14" and author list (one secondary source adds Sparks) | Publisher access refused; not read |
| Rudnick et al. (1986), *Environ. Sci. Technol.* 20(3):237–242: which model fitted best | Citation confirmed (PubMed 22200356); no abstract or text obtained |
| Boll (1973) and Leith, Cooper & Rudnick (1985) body text; any 0.15–0.25 diffuser loss statement | Not read |
| Leva (1992), *Chem. Eng. Prog.* 88(1):65–72: whether it prints the polynomial | Not read |
| Kister, *Distillation Design* (1992) §8.2.4 and any 1.0 cP viscosity floor | Not read; no accessible source states the floor |
| Seider Eq. 19.16 and the 0.19 viscosity exponent in the book itself | OCR illegible; known only through Haque's Table 2 |
| Fowkes (1964), the primary source of 28.5 dyn/cm for polypropylene | Known only through Gossett (1985) |
| A measured HCl–water-vapour binary diffusivity | None found. Tang (2014) Table 6 has HCl rows only for air and N₂ [text]; the search of Marrero & Mason (1972) and NIST TN 2279 was done by a retrieval agent and not re-read |
| A published comparison of Onda's effective area with measurements on plastic Pall rings | None opened (Bravo & Fair 1982 and Wang et al. 2005 are closed) |
| Billet & Schultes hydraulic constants for plastic Pall rings | Not found in an open source |
| A primary measurement of the HCl / NaCl-fume split or stack concentrations for a salt kiln | None opened. Leads located by a retrieval agent and not re-read: Meanley & Byers, "Something in the Air", *Ceramic Review* 157 (Jan/Feb 1996); Stengel, "The Truth About Salt", *Ceramics Monthly*, Sept. 1998; Shynkaruk (NCECA 1997). The same agent's text searches of AP-42 §11.3 and §11.7, the EU ceramics BREF and UK SG7 found no salt-glaze data |
| A numeric rule for trip-setting margin | IEC 61511-2 clause 10.3.1 and the HSE guidance state the principle only |
| Packing factor of thin-wall potter-made stoneware rings | No source; `D11` |
| Count of Part 2 plan test rows fully matched; earlier notes on `[R9]`, `[R16]`, `[R22]`, `[R44]`, `[R48]`, `[R51]`, `[R53]` | Not re-verified in this pass |
| `make build-full`, `make e2e-live` | Not run |

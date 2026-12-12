# Part 3 Working Notes: Locked Engineering Decisions, Physics Refinements, and Primary Citations

**Baseline:** commit `4ed6e1a` (`science-review-12-10`)
**Companion Review Plan:** [`SCIENCE_REVIEW_PART3_PLAN.md`](SCIENCE_REVIEW_PART3_PLAN.md) (`G1`–`G16`, `C1`–`C14`, `P1`–`P7`)
**Date:** 2026-12-11

This document records the locked owner decisions (`D8`–`D13`), supplementary primary-literature research (`[S24]`–`[S36]` extending `[S1]`–`[S23]`), numerical and systems-engineering safeguards uncovered during validation (`R1`–`R7`), and the package-by-package implementation specification for `P1`–`P7`.

---

## 1. Locked Owner Decisions (`D8`–`D13`)

### `D8` — Stage 2 Venturi Capture Model & Annular Wall-Film Accounting (`P4`, closes `G5`)

- **Why earlier sources disagreed:**
  1. **Calvert et al. (1972) [Eq. 3-29/3-30]** `[S1]` assumed an *infinite* throat ($u_{d,\text{exit}} = v_{\text{th}}$), producing an unphysical droplet-size inversion in short (`80 mm`) throats (`109 µm` drops predicted higher capture than `50 µm` drops) and collapsing all neglected hydrodynamics into an empirical constant $f \in \{0.25, 0.50\}$.
  2. **Yung, Calvert & Barbarika (1977/1978) [EPA-600/2-77-172 Eq. 5-44/5-45]** `[S1]` integrated droplet acceleration across a finite throat with Eq. 5-8 drag ($C_{Do} = 0.22 + \frac{24}{Re}(1 + 0.15 Re^{0.6})$) and *no* empirical $f$. In the multi-model benchmark by **Rudnick, Koehler, Martin, Leith & Cooper (1986)** `[S24]` across 23 particle size bins (`0.32–2.8 µm`), three circular throat diameters (`3.2, 5.4, 7.6 cm` — directly bracketing `wood_salt_24`'s `4.7 cm` / `1.85"` throat), four injector geometries, $v_{\text{th}} = 21\text{–}160\text{ m/s}$, and $L/G = 0.00019\text{–}0.0043$, **Yung's model outperformed both Calvert's and Boll's models overall**, while exhibiting a **throat-diameter scale effect** consistent with **Parker, Le & Calvert (1982)** `[S2]` (~20% smaller predicted cut diameter $d_{50}$ than measured, worsening in smaller `3.2–5.4 cm` throats).
  3. **Mechanistic root cause — annular wall-film liquid fraction ($f_{\text{film}}$):** Porous-wall extraction and laser studies by **Viswanathan et al. (1983, 1985, 1997)** `[S25]`, **Azzopardi & Govan (1984) / Azzopardi et al. (1991)** `[S26]`, **Pulley (1997)** `[S27]`, and **Gonçalves, Coury et al. (2003, 2004)** `[S28]` established that `25%–40%` of liquid injected into small (`3–6 cm`) circular throats flows along the wall as an annular film ($f_{\text{film}} \approx 0.25\text{–}0.40$ even at optimal relative jet penetration $l_{\max}/D_{\text{th}} \approx 0.25\text{–}0.40$), contributing negligible droplet impaction area. Evaluating Yung–Calvert Eq. 5-45 on the active core droplet liquid ratio $(L/G)_{\text{core}} = (1 - f_{\text{film}})(L/G)$ with $f_{\text{film}} = 0.30$ shifts $d_{50}$ by $1/\sqrt{1 - 0.30} = +19.5\%$ (`0.145 -> 0.190 µm`) and yields **`78.5%` realistic log-normal NaCl capture** alongside the **`88.1%` ideal zero-wall-film ceiling** (`f_film = 0`).
- **Locked implementation:**
  - Implement exact Yung–Calvert Eq. 5-45 (using exact $6\sqrt{0.7} = 5.0199601592\dots$ plus a small-$K_{po}$ convergent Taylor series for $K_{po} < 0.02$ — see `R1`) with Eq. 5-8 drag and no empirical $f$.
  - Expose configurable `VenturiWallFilmFraction` (`0` = zero-film Yung–Calvert ceiling `88.1%` NaCl; default small-throat realistic basis `0.30` for circular throats `< 8 cm`, scaling smoothly down for larger industrial throats per Rudnick 1986 / Viswanathan 1997, or reporting both the annular-film realistic efficiency and the zero-film Eq. 5-45 ceiling side by side with the Parker 1982 / Rudnick 1986 / Pulley 1997 note).
  - Keep `CalvertPenetration` (Eq. 3-29/3-30 with $f$) as a separately named infinite-throat comparison function, and replace the Python oracle with direct numerical quadrature of Eq. 5-44.

---

### `D9` — Stage 3 Polypropylene Random-Packing Mass Transfer (`P3`, closes `G7`, `G8`, `G10`)

- **Why 1964/1968/1985 sources were insufficient alone:**
  - **Onda, Takeuchi & Okumoto (1968)** `[S10]` fitted neither polypropylene nor Pall rings (only ceramic, glass, PVC, and paraffin-coated Raschig rings, Berl saddles, spheres, and rods).
  - Modern (2015–2025) Owens–Wendt–Rabel–Kaelble (OWRK) and Zisman contact-angle measurements on **commercial injection-molded isotactic polypropylene (iPP)** `[S31]` report virgin surface free energy $\gamma_s = 30.0\text{–}31.7\text{ mN/m}$ (`0.0308 N/m` central, higher than Fowkes's 1964 `28.5 mN/m` film and below polyethylene's `33.0 mN/m`), increasing toward `35–42 mN/m` after thermal/alkaline surface conditioning in hot `84 °C` $\text{NaHCO}_3$ liquor.
  - Modern rate-based column models — **Billet & Schultes (1993, 1999)** `[S29]`, **Hanley & Chen (2012)** `[S30]`, **Wang, Song, Seibert & Rochelle (2016) / Song et al. (2018)** `[S32]`, and **Flagiello et al. (2021)** `[S22]` — eliminate $\sigma_c$ in favor of packing-specific constants measured directly on **25 mm Plastic (PP) Pall Rings** ($a = 207\text{–}225\text{ m}^2/\text{m}^3$, $\varepsilon = 0.887$, $C_L = 0.905$, $C_V = 0.446$).
- **Locked implementation:**
  - Update default virgin polypropylene surface energy in Onda to **`0.0308 N/m`** (`30.8 mN/m` modern iPP `[S31]`; `a_w/a_t = 0.416`, `HTU_G = 0.337 m` on `wood_salt_24`), while supporting explicit `PackingCriticalSurfaceTension` overrides (including `0.0285` and `0.033` for reference tests).
  - Add **`billet_schultes_1999`** (`C_V = 0.446, C_L = 0.905` `[S22]`, `[S29]`, giving `HTU_G = 0.237 m` conditioned window-turbulence bound) as a selectable `AbsorberHTUBasis` alongside `onda_central`, `onda_plus30`, and `empirical_cornell`, and report the modern correlation basis and Brokaw–Tang diffusivity comparison (`G10`, `[S13]`) in outputs.
  - Rename `turton_leva` to **`leva_1992`** (keeping `turton_leva` as a backward-compatible alias) and implement the verified **Seider, Seader & Lewin (3rd ed., Eq. 19.15–19.18) / Haque & Palanki (2025) Table 2** ordinate (`f(ρ_L) = -0.8787 + 2.6776 r - 0.6313 r²` for $r = \rho_{\text{H2O}}/\rho_L \in [0.65, 1.4]$; `f(μ_L) = 0.96 μ_L^0.19` for $\mu_L \in [0.3, 20]\text{ cP}$), removing the unsourced Kister `1.0 cP` floor and warning outside `[0.3, 20] cP` or `[0.65, 1.4]` density ratio (`R4`).
  - Report **Perry's 8th Ed. Table 14-16 / Eq. 14-166** minimum wetting rate (`4.0 × (200/a_p)^0.5` doubled to `7.86 m³/(m²·h)` for water on `1"` PP; `0.5 × 2 × (200/a_p)^0.5 = 1.03 m³/(m²·h)` for water on unglazed stoneware) in both `packedbed.go` and `frugal.go`, aligning the Stage 3 minimum wetting floor so small columns (`electric_raku_6`) do not fall below Perry's MWR (`R4`).
  - Align `ComputeVenturiHClPreScrub` throat length with `SizeVenturi` (`max(0.08, 1.5*D_th)`), label it explicitly as an **unvalidated estimate**, and omit it from headline claims unless `--credit-upstream-hcl` is requested.

---

### `D10` — Hardwired Backup Quench Flow Switch (`P2`, closes `G3`)

- **Locked implementation:**
  - Replace the invented 23-value switch array with a catalog-backed multi-series product table from `[S16]`:
    - **Gems `FS-10798`** (adjustable `0.50–20.0 GPM`, `1/2"` NPT, brass/316SS, `300 °F`, `±10%` accuracy, `15%` max differential, rising-flow calibration);
    - **Gems `FS-925`** (fixed `{0.10, 0.25, 0.50, 0.75, 1.00, 1.50} GPM`, `1/4"` NPT, brass/316SS, `300 °F`, `±10%` accuracy, `~15–20%` differential, rising-flow calibration);
    - **Gems `FS-380`** (fixed `{0.15, 0.25, 0.50, 1.00, 1.50, 2.00} GPM`, brass/316SS `-20..275 °F` / `FS-380P` `0..212 °F`, `±20%` accuracy, `20%` max differential, rising-flow calibration);
    - **Dwyer `V6` Low-Flow Flotect** (field-adjustable `0.04–0.75 GPM` actuate / `0.03–0.60 GPM` release, `1/2"` NPT, brass/316SS, `220 °F`, `±2%` repeatability when field-calibrated in-line against the digital flowmeter / timed bucket).
  - Retain the **`1.45× / 1.05×`** primary/trim split in `types.go` (updating Part 2 plan prose to match) so `wood_salt_24` (`0.578 GPM` evap, `0.947 GPM` floor, `0.838 GPM` unvalved primary) accommodates `FS-10798` (`0.80 GPM` nominal setting: worst-case release `>= 0.61 GPM > 0.578 GPM` evap; worst-case rising actuation `<= 0.88 GPM < 0.947 GPM` floor).
  - When no blind factory-preset switch fits `[Q_evap, Q_floor]` under worst-case factory accuracy + differential (e.g., `gas_soda_14`, `foundry_glass_16`), report `"no blind factory-preset catalog part fits"` and specify in-line field calibration against the digital flowmeter (`Dwyer V6` / `FS-10798`) rather than inventing a synthetic rating.
  - Ensure every printed inequality in `plan.go`, CLI, `README.md`, `docs/`, and `scripts/generate_gifs.py` holds strictly numerically, and remove all `"150 °F-limited FS-380P"` misstatements.

---

### `D11` — Published Ceramic Raschig Ring Constants & Low-Pressure Large-Tube Columns (`P6`, closes `G9`)

- **Engineering basis:** Stage 3 operates near atmospheric pressure (`~ -2.3 inWC = -0.08 PSI` under ID suction, `< 185 °F`). Forcing `1/2"` ceramic micro-rings (`F_p = 1900–2100 m⁻¹` `[S8]`, `[S9]`) into `4"` small CPVC manifold risers requires `27–29` parallel pipes (`>$900`), destroying the cost rationale of small tubes. Conversely, **standard `1"` (`25 mm`) and `1-1/2"` (`38 mm`) ceramic Raschig rings** have well-established textbook constants and run cleanly in a single `12"–16"` column or `3–4` modular `8"–10"` potter-thrown/extruded stoneware or ASTM C315 vitrified-clay flue-liner tubes:
  - **`1"` (`25 mm`) Ceramic Raschig:** $\varepsilon = 0.74$, $a_p = 190\text{ m}^2/\text{m}^3$, **$F_p = 525\text{ m}^{-1}$ (`160 ft⁻¹`, EPA Table B-1 `[S8]`) / `587 m⁻¹` (`179 ft⁻¹`, Perry's Table 14-13 `[S9]`; conservative `587 m⁻¹` adopted)**.
  - **`1-1/2"` (`38 mm`) Ceramic Raschig:** $\varepsilon = 0.73$, $a_p = 125\text{ m}^2/\text{m}^3$, **$F_p = 312\text{ m}^{-1}$ (`95 ft⁻¹`, EPA `[S8]`)**.
  - **`1/2"` (`13 mm`) Ceramic Raschig:** $\varepsilon = 0.64$, $a_p = 370\text{ m}^2/\text{m}^3$, **$F_p = 1900\text{ m}^{-1}$ (Perry's `[S9]`)**.
  - **Minimum commercial plastic random packing:** **`5/8"` (`16 mm`) PP Pall ring**, $\varepsilon = 0.87$, $a_p = 341\text{ m}^2/\text{m}^3$, **$F_p = 318\text{ m}^{-1}$ (`97 ft⁻¹`, EPA Table B-1 `[S8]`)** — remove unsourced `0.25", 0.375", 0.50"` plastic entries.
- **Locked implementation:**
  - Default `diy_ceramic_rings` to **`1"` (`25 mm`) stoneware Raschig rings (`F_p = 587 m⁻¹`, $\varepsilon = 0.74$, $a_p = 190\text{ m}^{-1}$, labelled as textbook ceramic Raschig surrogate for unmeasured potter rings)** in single-column or larger-bore (`>= 8"–12"`) low-pressure ceramic/CPVC tubes.
  - Size `parallel_manifold` strictly from sourced commercial/textbook packing factors (`>= 5/8"` PP Pall `318 m⁻¹` in `>= 4"` CPVC, or `1"` ceramic Raschig `587 m⁻¹` in `8"` modular tubes, or `1900 m⁻¹` if `1/2"` ceramic is paired with `4"` risers -> `27` risers `<= 75%` flood, warning builders to prefer single/larger-bore low-pressure ceramic or CPVC tubes).

---

### `D12` — Impulse-Conserving Condensing Buoyant-Momentum Jet Plume Model (`P6`, closes `G11`)

- **Physics basis:**
  - Fix psychrometric humidity-ratio constant `0.6245` $\to$ **`0.621945`** ($18.015268 / 28.966$, ASHRAE Fundamentals Ch. 1 `[S15]`), and solve exact moist-enthalpy + IAPWS-95 saturation equilibrium for the dilution mixing tee (`94.0 °F` saturated fog exit at `1,500 CFM` + `256 ACFM`, rather than adding non-isothermal volumes linearly).
  - Provide exact **Hanna, Briggs & Hosker (1982) Eq. 11.4, 11.7, 11.8** `[S14]` (`52.1 m / 171 ft` bare stack at `35 °F`, noting the `< 100 m` height limit and buoyant-plume basis) **and** model visible trajectory reach via the **impulse-conserving Lee & Chu (2003, `JETLAG`/`VISJET`) `[S33]` + Jirka (2004, `CORJET`) `[S34]` + Schatzmann & Policastro (1984) `[S35]` + Hanna–Briggs (1982) `[S14]` integral buoyant-momentum jet solver** (axial shear entrainment $\alpha_s = \sqrt{2}\times 0.057 = 0.0806$, bent-over crossflow momentum entrainment $\beta_m = 0.60$, crossflow-normal added mass $k_n = 1.0$, visible-to-momentum radius ratio $0.28/0.60$, and exact latent-heat buoyancy):
    - **Bare `7"` stack (`35 °F`, `5 mph` wind):** `~52–56 m` (`171–185 ft`).
    - **`1,500 CFM` `120V` squirrel-cage diluter on non-stalling `10"` cone (`17.4 m/s`, `0.74 inWC`):** Cuts visible winter reach **`~4×` down to `~14.0 m` (`46 ft`)** — genuinely effective on `>= 65 ft` lots (`0.75 × 65 = 48.8 ft`), while honestly flagging `StatusCaution` on tight `<= 40 ft` winter lots (`46 ft > 30 ft`) and guiding tight-lot urban builders to attach the passive `~220–250 °F` kiln-jacket warm-air intake shroud (or `150 °F` condensing reclaimer) to achieve `< 10 ft` winter clearing.

---

### `D13` — `90/10` & `96/4` Salt/HCl Partitioning + Configurable Salt Mass & Timing (`P6`, closes `G14`)

- **Chemistry & empirical basis:**
  - High-temperature gas-phase NaCl hydrolysis is endergonic outside aluminosilicate glaze sinks, and hot $\text{HCl}$ reacts rapidly with volatile wood-ash alkalis ($\text{K}_2\text{O}, \text{Na}_2\text{O}, \text{CaO}$) and kiln brickwork, leaving `90%–96%` of stack chlorine exiting as condensable submicron $\text{NaCl}$ aerosol fume (`[S20]`, `[S36]`).
  - **Drop `100% -> HCl` as a default or headline figure.**
- **Locked implementation:**
  - Set the default salt partition to **`90% NaCl fume / 10% HCl gas`** (`f_fume = 0.90, f_HCl = 0.10, f_retained = 0.00`), and compute/report the **`96% NaCl fume / 4% HCl gas`** (`f_fume = 0.96, f_HCl = 0.04`) empirical high-fume bound alongside it in `ScrubberDesign` JSON, CLI, guides, and UI.
  - Expose first-class user-configurable variables across CLI, JSON (`DesignInput` / `StudioProject`), and Web UI for:
    1. **Partition ratio:** `--chlorine-hcl-fraction`, `--salt-fume-fraction`, `--salt-retained-fraction` (auto-deriving `f_fume = 1 - f_HCl - f_retained` in `DesignInput` normalization when only `f_HCl` is supplied, so `--chlorine-hcl-fraction 0.5` works standalone!).
    2. **How much salt goes in:** `--total-salt-lbs` / `--salt-charge-lbs` / `--salt-rate`.
    3. **When it goes in:** `--salting-hours` (peak Cone 8–10 salting window duration), `--salting-start-cone` / timing note, and `--salt-charge-interval-min` (computing both salting-window time-average and transient post-packet peak HCl & fume emission rates).
  - Output absolute **HCl mass emission rate (`g/hr`, `mg/dscm`)** and **submicron NaCl fume + ash/smoke particulate mass emission rates & concentrations (`g/hr`, `mg/dscm`)** (omitting opacity, which has no validated model).
  - Include an explicit engineering note on all salt-mode outputs stating that **primary stack-emission measurements on studio salt kilns remain scarce and field tuning (sump pH/alkali reserve and Stage 2 throat $\Delta P$) is recommended**.

---

## 2. Implementation Safeguards from Validation (`R1`–`R7`)

1. **`R1` (`P4` ultrafine precision):** Never use EPA Eq. 5-45's printed rounded `5.02` for $K_{po} < 0.02$ (where `5.02 != 6√0.7` flips $-\ln\text{Pt}/B$ negative); use `6*math.Sqrt(0.7)` for $K_{po} \ge 0.02$ and the exact convergent Taylor expansion for $K_{po} < 0.02$.
2. **`R2` (`P1` Linux DAC permissions & RS-485 bus contention):** Set `LatchStatePath: "/var/lib/kilnscrub/interlock_latch.json"` in `buildDaemonJSON` (`packet.go`) and `configs/kilnscrub.example.json`; preserve existing file `uid/gid` (or group-read permissions with `02750` state dir) in `writeLatchFileAtomic` so `root` resets never create `0640 root:root` files that force `User=kilnscrub` into `TRIP_LATCH_CORRUPT`; and document `systemctl stop` $\to$ `sudo -u kilnscrub kilnscrub daemon --reset` $\to$ `systemctl start` to prevent `/dev/ttyUSB0` Modbus RTU frame collisions.
3. **`R3` (`P1` persist errors & open timeout):** Surface latch persistence errors in `InterlockState` / `ControlStatus` (and log them), and raise default damper open transit timeout from `30 s` to `65 s` (covering Belimo `NFB24-SR-S`'s `< 60 s @ -30 °C` cold-winter fail-safe spec `[S17]`, while keeping `< 20 s @ >= -20 °C` documented).
4. **`R4` (`P3` Leva ordinate & MWR floor):** Implement Seider Eq. 19.16–19.18 ordinate (`f(ρ_L)·f(μ_L)`), clamp/warn outside `[0.3, 20] cP` or `r ∈ [0.65, 1.4]`, and align `packedBedMinWettingFlux` with Perry's Table 14-16 material MWR so `electric_raku_6` meets Perry's water-on-PP wetting criterion.
5. **`R5` (`P5` packed-bed impaction):** Use `Pt = exp[-π/(2(j + j²)(ε - H_d)) · (Z/d_c) · K_p]` with superficial velocity $u_G$, packing diameter $d_c$, and Table 6-2 $j$ by ring size (`0.192` at `12.7 mm`, `0.190` at `25.4 mm`, `0.165` at `>= 38 mm`) `[S4]`, `[S5]`.
6. **`R6` (`P6` eductor molar dilution & cooler-bed Onda):** Compute eductor Stage 3 inlet $y_{\text{HCl}}$ from **molar** flow ratio ($\dot{n}_{\text{mix}}/\dot{n}_{\text{quench}} \approx 2.78\times$), re-evaluate Stage 3 `HTU_G` at the mixed `~140 °F` (`60 °C`) enlarged-column state, unify recirculation GPM (`~13.6 GPM`) across flood check, pump, BOM, and plumbing, fix cut sheets to use `MotiveNozzleDiameterIn` and `MixingThroatDiameterIn`, and report HCl `g/hr` alongside `ppm`.
7. **`R7` (`P7` branch coverage & vacuum error):** Change `StandardAirStaticPressure` (or add `StandardAirStaticPressureChecked` / error handling) per `P7c`, ensure all 12 missing Part 2 plan tests + mutant-killing closed-loop surge/floor tests are added, and verify `make check`, `make coverage-branch` (`>= 85%` line / `>= 72%` branch, targeting `>= 72%` in every individual package), `make build-full`, and `make e2e-live`.

---

## 3. Execution Order

1. **`P1` + `P7b`:** Latch reset non-zero guard, `uid/gid`-safe atomic persistence + surfaced errors, regenerated `configs/kilnscrub.example.json` + `packet.go` `latch_state_path`, Belimo `95 s` / `< 20 s` (`< 60 s @ -30 °C`, `65 s` open timeout) + `NFB24-SR-S` doc sync, and closed-loop surge + floor control tests that kill constant-output, inverted-sign, P-only, and floor-removed mutants.
2. **`P2`:** Catalog-backed `FS-10798` / `FS-925` / `FS-380` / `Dwyer V6` switch tolerance model (`D10`), verified inequalities across `plan.go`, docs, and `generate_gifs.py`.
3. **`P5` & `P4`:** Corrected Calvert packed-bed impaction (`G6`, `[S4]`/`[S5]`) and exact Yung–Calvert Eq. 5-45 + annular wall-film Stage 2 venturi model + numerical-quadrature Python oracle (`G5`, `D8`).
4. **`P3`:** `leva_1992` Seider Eq. 19.15–19.18 flooding ordinate, modern iPP `0.0308 N/m` Onda + `billet_schultes_1999` (`C_V = 0.446`), Perry Table 14-16 MWR reporting/floor, Brokaw–Tang diffusivity table & tests, and unvalidated Stage 2 HCl pre-scrub relabelling (`D9`).
5. **`P6`:** Textbook ceramic Raschig `F_p` & larger-bore low-pressure column options (`D11`), impulse-conserving Lee–Chu/Hanna condensing plume trajectory solver & `0.621945` humidity constant (`D12`), eductor pump/HCl/cut-sheet propagation (`[S19]`), unique reclaimer `P8`/`P9` plumbing IDs, and `90/10` + `96/4` salt partition + mass/timing variables & stack mass-emission outputs (`D13`).
6. **`P7`:** Remaining missing named tests, `StandardAirStaticPressure` vacuum error, `C1`–`C14` citation corrections across code and docs, regenerated README/Part 2 benchmark/`TEST_COVERAGE.md`, `web/` UI sync + `make build-full` + `make e2e-live`.

---

## 4. Consolidated Primary References (`[S1]`–`[S36]`)

### Re-Verified Part 3 Baseline Sources (`[S1]`–`[S23]`)
- **`[S1]`** Yung, S.-C., Calvert, S., & Barbarika, H. F. (1977). *Venturi Scrubber Performance Model*, EPA-600/2-77-172, pp. 30, 64, 108–109, 127; journal summary in *Environ. Sci. Technol.* 12(4):456–459 (1978), DOI `10.1021/es60140a009`.
- **`[S2]`** Parker, R., Le, T., & Calvert, S. (1982). "Investigation of Venturi Scrubber Efficiency and Pressure Drop," EPA-600/9-82-005c, pp. 51–59.
- **`[S3]`** Huang, C.-H., Tsai, C.-J., & Wang, Y.-M. (2007). "Control Efficiency of Submicron Particles by an Efficient Venturi Scrubber System," *J. Environ. Eng.* 133(4):454–461.
- **`[S4]`** Calvert, S., Yung, S.-C., & Leung, S. (1975). *Entrainment Separators for Scrubbers — Final Report*, EPA-650/2-74-119-b, pp. 83–86, Tables 6-1 & 6-2.
- **`[S5]`** Yung, S.-C., et al. (1979). *Particulate Control Highlights: Flux Force/Condensation Scrubbing*, EPA-600/7-79-020, pp. 65–66.
- **`[S6]`** Haque, M. E., & Palanki, S. (2025). *Processes* 13(2):424, Table 2 (Leva 1992 flooding polynomial and density/viscosity correction functions).
- **`[S7]`** Seider, W. D., Seader, J. D., Lewin, D. R., & Widagdo, S. (2009). *Product and Process Design Principles*, 3rd ed., Wiley, Ch. 19, Eq. 19.15–19.18.
- **`[S8]`** U.S. EPA (2002, 2021). *EPA Air Pollution Control Cost Manual*, Sec. 5.2 Ch. 1 (6th ed. worked HCl example, Table 1.8) and 7th ed. (2021, Sec. 5 Ch. 1, Table B-1 packing factors; PDF p. 79 MWR text).
- **`[S9]`** Green, D. W., & Perry, R. H. (2008). *Perry's Chemical Engineers' Handbook*, 8th ed., McGraw-Hill, Sec. 14, Tables 14-13 (pp. 14-60 to 14-61), 14-15 (p. 14-68), 14-16 (p. 14-79), and Eq. 14-166.
- **`[S10]`** Onda, K., Takeuchi, H., & Okumoto, Y. (1968). "Mass Transfer Coefficients Between Gas and Liquid Phases in Packed Columns," *J. Chem. Eng. Japan* 1(1):56–62.
- **`[S11]`** Gossett, J. M., et al. (1985). *Mass Transfer Coefficients and Henry's Constants for Packed-Tower Air Stripping of Volatile Organics*, ESL-TR-85-18 (DTIC ADA158811), p. 43.
- **`[S12]`** Staudinger, J. (1986). MS Thesis, Virginia Tech, pp. 81, 181.
- **`[S13]`** Tang, M. J., Cox, R. A., & Kalberer, M. (2014). "Compilation and evaluation of gas phase diffusion coefficients of reactive trace gases in the atmosphere: Volume 1. Inorganic compounds," *Atmos. Chem. Phys.* 14:9233–9247, Table 6.
- **`[S14]`** Hanna, S. R., Briggs, G. A., & Hosker, R. P. (1982). *Handbook on Atmospheric Diffusion*, DOE/TIC-11223, Ch. 2 (Eq. 2.13, 2.18) & Ch. 11 (pp. 76–77, Eq. 11.4, 11.7, 11.8).
- **`[S15]`** ASHRAE (2017). *ASHRAE Handbook — Fundamentals*, Ch. 1 (*Psychrometrics*), Eq. 8 & 20 ($M_{\text{H2O}}/M_{\text{air}} = 0.621945$).
- **`[S16]`** Gems Sensors & Controls technical datasheets: `FS-380` (15-JUL-19), `FS-380P`, `FS-480`, `FS-925`, `FS-10798` (30-JUL-14); Dwyer Instruments `DS-V6` Rev. 4 (1/21).
- **`[S17]`** Belimo technical datasheet: `NFB24-SR-S` (2025-12-23: `95 s / 90°` motor, `< 20 s @ -20…50 °C`, `< 60 s @ -30 °C` spring fail-safe).
- **`[S18]`** Idel'chik, I. E. (1966). *Handbook of Hydraulic Resistance*, AEC-tr-6630, Diagram 5-2.
- **`[S19]`** Flügel, G. (1941). *The Design of Jet Pumps*, NACA TM 982, §IV ("Jet pumps for dissimilar substances"); Manganiello, E. J., & Bogatsky, D. (1945). *An Experimental Investigation of Rectangular Exhaust-Gas Ejectors Applicable for Engine Cooling*, NACA Report 818; Keenan, J. H., Neumann, E. P., & Lustwerk, F. (1950). *J. Appl. Mech.* 17:299–309.
- **`[S20]`** Stengel, C. (2010). In *The Salt Glaze Surface*, pp. 2–3 (reporting Shynkaruk and Meanley findings that ~96% of salt introduced to a salt kiln exits as salt).
- **`[S21]`** IS/IEC 61511-2:2003, clauses 10.3.1, 11.2.7, 11.9.2.
- **`[S22]`** Flagiello, D., Parisi, A., Lancia, A., & Di Natale, F. (2021). "A Review on Gas-Liquid Mass Transfer Coefficients in Packed-Bed Columns," *ChemEngineering* 5(3):43, Table 4.
- **`[S23]`** Morris, G. A., & Jackson, J. (1953). *Absorption Towers*, Butterworths; Coulson & Richardson's *Chemical Engineering*, Vol. 2 (5th ed.) & Vol. 6 (1996, §11.14.6).

### New Research Citations Added for `D8`–`D13` (`[S24]`–`[S36]`)
- **`[S24]`** Rudnick, S. N., Koehler, J. L. M., Martin, K. P., Leith, D., & Cooper, D. W. (1986). "Particle Collection Efficiency in a Venturi Scrubber: Comparison of Experiments with Theory," *Environ. Sci. Technol.* 20(3):237–242, DOI `10.1021/es00145a002`.
- **`[S25]`** Viswanathan, S., Gnyp, A. W., & St. Pierre, C. C. (1983, 1985), *Can. J. Chem. Eng.* 61:504 & *Ind. Eng. Chem. Fundam.* 24:339; Viswanathan, S. (1997). "Modeling of Venturi Scrubber Performance," *Ind. Eng. Chem. Res.* 36(10):4308–4317, DOI `10.1021/ie970182y`.
- **`[S26]`** Azzopardi, B. J., & Govan, A. H. (1984). "The Modelling of Venturi Scrubbers," *Filtration & Separation* 21:196–200; Azzopardi, B. J., Teixeira, S. F. C. F., Govan, A. H., & Bott, T. R. (1991). "An Improved Model for Pressure Drop in Venturi Scrubbers," *Trans IChemE* 69(A):54–64.
- **`[S27]`** Pulley, R. A. (1997). "Modelling the Performance of Venturi Scrubbers," *Chem. Eng. J.* 67(1):9–18, DOI `10.1016/S1385-8947(97)00014-4`.
- **`[S28]`** Gonçalves, J. A. S., Costa, M. A. M., Aguiar, M. L., & Coury, J. R. (2003, 2004). "Atomization of Liquids in a Pease–Anthony Venturi Scrubber. Part I & II," *J. Hazard. Mater.* 97:267–283 & 116:147–157.
- **`[S29]`** Billet, R., & Schultes, M. (1993). *Chem. Eng. Technol.* 16:1–9; Billet, R., & Schultes, M. (1999). "Prediction of Mass Transfer Columns with Dumped and Arranged Packings — Updated Summary of the Calculation Method of Billet and Schultes," *Chem. Eng. Res. Des. (Trans IChemE Part A)* 77(6):498–504, DOI `10.1205/026387699526520`.
- **`[S30]`** Hanley, B., & Chen, C.-C. (2012). "New Mass-Transfer Correlations for Packed Towers," *AIChE J.* 58(1):132–152, DOI `10.1002/aic.12574`.
- **`[S31]`** Modern OWRK & Zisman surface free energy characterizations of injection-molded isotactic polypropylene (`γ_s = 30.0–31.7 mN/m`, `γ_s^d ≈ 30.8 mN/m`, `γ_s^p ≈ 0–0.1 mN/m` virgin; `35–42 mN/m` oxidized/conditioned), e.g., *J. Adhesion Sci. Technol.* / Chalmers polymer surface characterization studies (2015–2024).
- **`[S32]`** Wang, C., Song, D., Seibert, A. F., & Rochelle, G. T. (2016). "Dimensionless Models for Predicting the Effective Area, Liquid-Film, and Gas-Film Mass-Transfer Coefficients of Packing," *Ind. Eng. Chem. Res.* 55(18):5373–5384; Song, D., Seibert, A. F., & Rochelle, G. T. (2018). "Mass Transfer Parameters for Packings: Effect of Viscosity," *Ind. Eng. Chem. Res.* 57(2):718–729.
- **`[S33]`** Lee, J. H. W., & Chu, V. H. (2003). *Turbulent Jets and Plumes: A Lagrangian Approach*, Kluwer Academic / Springer, Ch. 7 (`JETLAG` / `VISJET` crossflow entrainment, added mass $k_n = 1$, and condensing vapor plume validation).
- **`[S34]`** Jirka, G. H. (2004). "Integral Model for Turbulent Buoyant Jets in Unbounded Stratified Flows. Part I: Single Round Jet," *Environ. Fluid Mech.* 4(1):1–56 (`CORJET`).
- **`[S35]`** Schatzmann, M., & Policastro, A. J. (1984). "An Advanced Integral Model for Cooling Tower Plume Dispersion," *Atmos. Environ.* 18(4):663–674; Carhart, R. A., & Policastro, A. J. (1991). *Atmos. Environ.* 25A(8):1559–1576.
- **`[S36]`** Meanley, P., & Byers, W. (1996). "Something in the Air," *Ceramic Review* 157 (Jan/Feb 1996); Shynkaruk, W. (1997), NCECA salt-kiln effluent panel measurements; Troy, J., "Sources of Sodium as Vapor Glaze," *Studio Potter*.

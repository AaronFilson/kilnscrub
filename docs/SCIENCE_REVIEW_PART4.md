# Science & Engineering Review, Part 4: Independent Forensic Literature Audit and First-Principles Verification

**Baseline:** commit `00bc00e` ("Triple review of science."), branch `science-review-12-10`
**Document Audited:** [`docs/part-4-working-notes.md`](part-4-working-notes.md) (cross-checked against [`docs/part-3-working-notes.md`](part-3-working-notes.md) `D8`–`D13` and [`docs/SCIENCE_REVIEW_PART3_PLAN.md`](SCIENCE_REVIEW_PART3_PLAN.md))
**Companion Salt-Glaze Monograph:** [`docs/SALT_GLAZE_PARTITION_RESEARCH.md`](SALT_GLAZE_PARTITION_RESEARCH.md) (dedicated deep dive on `H1` / `D13`)
**Primary Reference Archive:** [`reference/README.md`](../reference/README.md) (`01`–`04`, sources `[R-01]`–`[R-23]`)
**Date:** 2026-12-12

---

## 1. Executive Summary

Every claim, code line reference, runtime table, mathematical derivation, uncited constant (§5), and previously unexamined literature item (§7) in [`docs/part-4-working-notes.md`](part-4-working-notes.md) was audited from first principles against the codebase at `00bc00e` and primary peer-reviewed papers, government/agency technical reports, thermochemical compilations, engineering handbooks, and manufacturer datasheets archived in [`reference/`](../reference/README.md).

### Headline Conclusions

1. **Overall accuracy of `part-4-working-notes.md`:** All **11 primary findings (`H1`–`H11`)**, the **Section 3** mutation-testing diagnosis, the **Section 4** confirmed-sound formulations, and the **Section 5** inventory of uncited constants check out on the code and runtime outputs. Ten of the eleven (`H1`–`H8`, `H10`–`H11`) hold in full—and four (`H1`, `H3`, `H6`, `H8`) are **substantially deepened and quantified** by first-principles physics and primary sources retrieved here. One finding (`H9`, fixed `66 nm` gas mean free path) is **confirmed in principle (especially at high altitude) but quantitatively refined** once pure-steam/flue-gas kinetic theory (`70.6–70.7 nm`, not `85.2 nm` dry air) is evaluated.
2. **Salt-glaze chlorine partition (`H1` — full monograph in [`docs/SALT_GLAZE_PARTITION_RESEARCH.md`](SALT_GLAZE_PARTITION_RESEARCH.md)):**
   - **Moore & Williams (1978, *JAPCA* 28(10):1043–1045) is disqualified** by four fatal defects: a **$3.46\times$ internal arithmetic contradiction** inside its own Table I (`74 mg/m³ HCl` = `2.03 mmol/m³` vs. `83 wt% × 760 = 630.8 mg/m³ NaCl` = `10.79 mmol/m³` gives $n_{\text{HCl}}/n_{\text{NaCl}} = \mathbf{0.188}$ [`15.8%` HCl], contradicting Table I's printed `"0.65 ± 0.11"` [`39.4%` HCl]), pre-Method-26 unheated filter/bubbler chloride cross-artifacts (**Steinsberger & Margeson 1989, EPA/600/3-89/064**), $10\text{–}14\times$ open-plume dilution, and thermodynamically impossible $\text{Na}_2\text{O(g)} + \text{Cl}_2\text{(g)}$ equations.
   - **1989–2025 regulatory, kinetic, and SEM-EDS glaze mass balance:** Regulatory exemptions (**40 CFR § 63.11444**, **UK PG 3/02(12)** $< 2\text{ MW}$) and German $\text{NaOH}$ substitution (**DBU Az. `20292/01`**, **FGK Höhr-Grenzhausen**) explain the absence of audited Method 26A studio stack tests. Combining **NIST-JANAF** heterogeneous $\text{Na}_2\text{Si}_2\text{O}_5(l)$ equilibria with $1.5\text{ s}$ residence-time gas–solid kinetics (**Wang, Glarborg et al. 2018, *Energy & Fuels* 32:3566**) and **SEM-EDS salt-glaze mass balance** ($20\text{–}100\text{ µm}$, $6.5\text{–}11.0\text{ wt\% Na}_2\text{O}$) bounds **seasoned** studio-kiln $\text{HCl}$ formation at **$\sim 3\%\text{–}13\%$** (`~87%–97%` chloride fume), validating `D13`'s `90/10` and `96/4` magnitudes while confirming `H1`'s critique of the currently cited craft-magazine/panel references (and noting `15%–25%+` $\text{HCl}$ on **unseasoned new firebrick**).
3. **Every Section 5 uncited constant and Section 7 unconfirmed literature item is now resolved:** Including circular-throat wall-film hydrodynamics (**Viswanathan et al. 1985, 1997**; **Azzopardi et al. 1991**; **Hay, Liu & Hanratty 1996**; **Guerra et al. 2011**), primary nozzle vs. Weber breakup drop sizes (**Lefebvre 1989**; **Jasuja 1979**; **Hinze 1955**; **Boll et al. 1974**), exact `eductor_dry_fan` submicron $\text{NaCl}$ breakthrough (**$3.06\text{–}3.79\times$** higher than printed), rigorous **`CORJET` / `JETLAG-PAE`** winter plume trajectories (`11–12 ft` horizontal / `14–19 ft` vertical at `5 mph`, **`67–75 ft` vertical steam column** at `0.5 mph`), **Robbins (1991)** irrigated $\Delta P$ (`524–562 Pa` vs. `529 Pa`), **Rader (1990) / Jennings (1988)** moist-gas slip, **Dwyer `Series V6 Flotect®`** switch limits, **EPA AP-42 Table 1.6-5 / Nussbaumer (2003)** wood-ash PSDs, and Stefan–Boltzmann batch salt-packet vaporization (`2.0–5.6 min`).
4. **Four additional codebase defects (`N1`–`N4`) uncovered and quantified:** Including a **`210–526 ppmv` $\text{SO}_2$ equilibrium back-pressure pinch** at `84.4 °C`, `pH 6.0` (**Goldberg & Parker 1985**) that invalidates `ntuSO2 = ntuActual / 1.45` (`packedbed.go:690`), and a **$31\times$ underprediction of $k_{\text{diff}} a_w$** in `PackedBedDiffusionEfficiency` (`packedbed.go:890-912`).

---

## 2. Master Adjudication Matrix

| ID | Topic | Verdict | Key Quantitative Result | Dossier |
|---|---|---|---|---|
| `H1` | Default `90% NaCl / 10% HCl` partition (`D13`) | **Citation Critique Confirmed; `90/10`–`96/4` Validated for Seasoned Kilns** | Moore (1978) disqualified ($3.46\times$ Table I error); kinetics + SEM-EDS give `3%–13%` HCl seasoned (`15%–25%+` new brick) | [`01`](../reference/01-salt-glaze-emissions-and-thermodynamics.md), [`Monograph`](SALT_GLAZE_PARTITION_RESEARCH.md) |
| `H2` | `30%` Venturi wall film & `0.08/D` scaling (`D8`) | **Confirmed, Explained & 2 Part 3 Citations Fixed** | Cunningham slip $C_c(d_p)$ drives `+30.3%` $d_{50}$ shift; deposition scales with $L_t/D_t = 1.5$, not $0.08/D_t$ | [`02`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) `[R-08]`–`[R-10]` |
| `H3` | Condensing momentum-jet diluter (`6 ft` vs `46 ft`, `D12`) | **Confirmed & Deepened (`CORJET` + `JETLAG-PAE` Solved)** | 4 solver bugs fixed $\implies$ `11–12 ft` horiz, `14–19 ft` vert (`20–24 ft` arc) @ `5 mph`; **`67–75 ft` vertical pillar @ `0.5 mph`** | [`04`](../reference/04-plume-dispersion-and-controls-hardware.md) `[R-21]`, `[R-22]` |
| `H4` | Polypropylene $\sigma_c = 0.0308\text{ N/m}$ & aging (`D9`) | **Value Citable (`30.5 mN/m`); `[S31]` & Rapid Oxidation Invalid** | Virgin iPP $\gamma_c = 29\text{–}31\text{ mN/m}$; `84 °C` `pH 8` $\text{NaHCO}_3$ does not rapidly oxidize stabilized iPP on Firing #1 | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-13]` |
| `H5` | $\sigma_c$ table cited to Perry's Table 14-17 | **Confirmed** | Perry's Table 14-17 is tray metal cost; exact table is Flagiello et al. (2021) Table 1 | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-12]`, `[R-14]` |
| `H6` | `50 µm` default droplet (`fine_hydraulic_fog`) | **Confirmed & Quantified via Nozzle/Weber Physics** | `1.15 GPM @ 60–80 psi` nozzle makes `145–204 µm` (HC) / `500–1000+ µm` (FC); throat Weber/NT shear makes `90.7–103 µm` | [`02`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) `[R-05]`, `[R-07]`, `[R-07b]` |
| `H7` | Size-invariant Billet–Schultes $C_V$ constants | **Confirmed** | Flagiello Table 4 gives `0.446/0.380/0.368` (25/38/50 mm PP Pall) and `0.412/0.401/0.265/0.230` (ceramic Raschig) | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-12]` |
| `H8` | `eductor_dry_fan` reuses inline Venturi fume capture | **Confirmed & Quantified (`3.1–3.8×` Underprediction)** | `packet.go:117` passes `70 m/s` Venturi; true `32 m/s` eductor emits **`523–556 g/hr`** (`159 µm` shear) vs. printed `146.7 g/hr` | [`02`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) `[R-10b]` |
| `H9` | Fixed `66 nm` gas mean free path | **Confirmed in Principle; Refined for `55.7%` Steam** | `84.4 °C` steam (`59.3 nm`) + $\text{CO}_2$ (`57.0 nm`) yield **`70.6–70.7 nm`** (`+7%` sea level; **`107 nm`** at `66.8 kPa` Cusco) | [`02`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) `[R-11]` |
| `H10` | Flow-switch tolerances & piston temp limits | **Confirmed (+ Dwyer `Series V6` Audited)** | Gems `15%` max diff, `+225 °F` polysulfone piston on brass water switches; Dwyer `V6` `-4 to 220 °F`, Low-Flow `0.04–0.75 GPM` | [`04`](../reference/04-plume-dispersion-and-controls-hardware.md) `[R-23]` |
| `H11` | Code comment reference errors | **Confirmed (+ `Leva 88(1)` Added)** | Haque *Processes* 13:424; Perry p. 14-79; Flagiello Table 4; EPA-600/2-77-172 p. 64; Leva *CEP* `88(1):65–72` | `[R-05]`, `[R-12]`, `[R-14]`, `[R-16]` |
| `N1` | *(New)* `PackedBedDiffusionEfficiency` $Re$ & area bugs | **New Defect (`31×` $k_{\text{diff}}a_w$ Error)** | Uses $Re < 55$ creeping formula at $Re = 2,177$ + solid-sphere area `23.6` vs `207 m⁻¹` (`0.033%` vs `1.02%` @ `0.05 µm`) | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-17]` |
| `N2` | *(New)* `empirical_cornell` HTU (`packedbed.go:595`) | **New Defect (Misattributed Heuristic)** | Lacks $Sc_G^{0.5}$, $(D/12)^{1.11}$, $(Z/10)^{0.33}$, $L^{-0.6}$, and $\psi_h$ of Cornell, Knapp & Fair (1960) | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-18]` |
| `N3` | *(New)* `ntuSO2 = ntuActual / 1.45` (`packedbed.go:690`) | **New Defect (Hot-Sump VLE Pinch Below `pH 7.2`)** | Goldberg & Parker (1985) at `84.4 °C`, `pH 6.0` gives **`210–526 ppmv`** $\text{SO}_2$ back-pressure at `0.20–0.50 M` $\text{S(IV)}$ | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-19]` |
| `N4` | *(New)* `1.70 × Ergun` & chevron `K = 55` (`packedbed.go:25, 29`) | **Benchmarked & Bounded** | Robbins (1991) gives `524–562 Pa` vs `529 Pa` at `53.6%` flood (diverges $>70\%$ flood); true 3-pass chevron $K = 3\text{–}10$ | [`03`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) `[R-20]` |

---

## 3. Forensic Deep-Dive Review of Findings `H1`–`H11`

### `H1` — Default Salt-Glaze Chlorine Partition (`D13`: `90% NaCl Fume / 10% HCl`)

> **Full standalone monograph:** [`docs/SALT_GLAZE_PARTITION_RESEARCH.md`](SALT_GLAZE_PARTITION_RESEARCH.md) | **Dossier:** [`reference/01-salt-glaze-emissions-and-thermodynamics.md`](../reference/01-salt-glaze-emissions-and-thermodynamics.md)

1. **Code & runtime verification:** Confirmed at [`pkg/model/types.go:156-177`](../pkg/model/types.go#L156-L177) (`DefaultSaltToHClFraction = 0.10`, `DefaultSaltToFumeFraction = 0.90`, `HighFumeSaltToHClFraction = 0.04`, `HighFumeSaltToFumeFraction = 0.96`). On `wood_salt_24`, switching `--chlorine-hcl-fraction` from `0.10` to `1.00` leaves the `1.55 m` Stage 3 bed height unchanged (because Stage 3 sizes to fractional `99%` removal) while scaling $\text{HCl}$ inlet/outlet `10×` (`105 -> 1048 ppm`, `0.54 -> 5.44 g/hr`), $\text{NaHCO}_3$ dosing `10×` (`0.15 -> 1.49 kg/hr`), and Stage 2 $\text{NaCl}$ stack fume from `146.2 g/hr` (`928 mg/dscm`) to `0`.
2. **Citation defect confirmed:** `Meanley & Byers (1996, Ceramic Review 157:35–37)`, `Shynkaruk (1997, NCECA panel)`, and `Stengel (2010, The Salt Glaze Surface)` are craft-magazine/practitioner references, not primary peer-reviewed stack measurements.
3. **Disqualification of Moore & Williams (1978, *JAPCA* 28(10):1043–1045):**
   - **Internal $3.46\times$ Table I error:** Table I prints $760 \pm 133\text{ mg/m}^3$ PM at $83 \pm 8\text{ wt\% NaCl}$ ($630.8\text{ mg/m}^3 = 10.79\text{ mmol/m}^3$) and $74 \pm 35\text{ mg/m}^3\text{ HCl}$ ($2.03\text{ mmol/m}^3$, $\sim 49.5\text{ ppmv}$). Their ratio is $2.03/10.79 = \mathbf{0.188}$ ($15.8\%\text{ HCl}$), contradicting Table I's printed `"0.65 ± 0.11"` ($39.4\%\text{ HCl}$) by $3.46\times$.
   - **Pre-Method-26 sampling artifacts & open-plume dilution:** Sampled $10\text{–}14\times$ diluted open air (`~4,200 m³/hr` implied flow at $6.3\text{ kg NaCl / 2 hr}$) through an unheated filter/bubbler train subject to $< 0.3\text{ µm}$ $\text{NaCl}$ breakthrough and filter-chloride artifacts later documented by **Steinsberger & Margeson (1989, EPA/600/3-89/064)** when developing **EPA Method 26/26A**, and wrote impossible gas-phase $\text{Na}_2\text{O(g)} + \text{Cl}_2\text{(g)}$ chemistry.
4. **Modern (1989–2025) scientific synthesis:**
   - **Regulatory & R&D landscape:** Studio kilns are exempt from U.S. **40 CFR § 63.11444** ($< 45\text{ Mg/yr}$ clay) and UK **DEFRA PG 3/02(12)** ($< 2\text{ MW}$), while German Westerwald research (**DBU Az. `20292/01`**, **FGK Höhr-Grenzhausen**) switched to $\text{NaOH}$ *Anflugglasur*.
   - **NIST-JANAF equilibria vs. $1.5\text{ s}$ residence-time kinetics:** Homogeneous hydrolysis $\text{NaCl(g)} + \text{H}_2\text{O(g)} \rightleftharpoons \text{NaOH(g)} + \text{HCl(g)}$ gives only $4.61\%$ ($1500\text{ K}$) to $6.52\%$ ($1600\text{ K}$) conversion and reverses upon cooling. Heterogeneous silicate glazing $2\text{NaCl(g)} + \text{H}_2\text{O(g)} + 2\text{SiO}_2\text{(cr)} \rightleftharpoons \text{Na}_2\text{Si}_2\text{O}_5\text{(l)} + 2\text{HCl(g)}$ ($\Delta_r G^\circ = +7.54\text{ kJ/mol}$ at $1500\text{ K}$) permits a $21\%\text{–}46\%$ surface-equilibrium ceiling, **but** modern high-temperature alkali-aluminosilicate kinetic studies (**Wang, Glarborg et al. 2018, *Energy & Fuels* 32:3566**; **Chen et al. 2017, *Energy & Fuels* 31:6455**) prove uptake is throttled by molten product-layer diffusion and $\text{HCl}$ self-inhibition across `wood_salt_24`'s **$\tau \approx 1.5\text{ s}$** chamber residence time.
   - **SEM-EDS glaze mass balance (**Dungworth & Cromwell 2006**; post-2008 stoneware micro-profiles):** Measured salt glazes ($20\text{–}100\text{ µm}$ thick, $\rho \approx 2,400\text{ kg/m}^3$, $6.5\text{–}11.0\text{ wt\% Na}_2\text{O}$, $< 0.2\text{ wt\% Cl}$) across $5\text{–}8\text{ m}^2$ of ware plus seasoned interior brickwork consume **$3\%\text{–}13\%$ of a $6\text{–}12\text{ lb}$ $\text{NaCl}$ charge** (`~87%–97%` escaping as submicron $\text{NaCl}$ fume), rising to **$15\%\text{–}25\%+$ only on unseasoned new firebrick**.

---

### `H2` — Venturi Wall-Film Fraction and `0.08/D` Throat-Diameter Scaling (`D8`)

> **Dossier:** [`reference/02-venturi-scrubbers-and-aerosol-physics.md`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) (`[R-08]`–`[R-10]`)

1. **Exact aerosol-physics cause of `+30.3%` (`0.1453 -> 0.1894 µm`) vs. Part 3 notes' `+19.5%` (`1/√0.70`):**
   - `part-3-working-notes.md` (`D8`, line 22) assumed continuum scaling $d_{50} \propto (L/G)^{-1/2} \implies 1/\sqrt{0.70} = 1.1952$ (`+19.5%`).
   - At $d_p = 0.1453\text{–}0.1894\text{ µm}$ ($\text{Kn} = 2\lambda/d_p \approx 0.70\text{–}0.91$), the **Davies (1945)** Cunningham slip correction (`venturi.go:33-39`) drops from $C_c(0.1453\text{ µm}) = 2.2502$ to $C_c(0.1894\text{ µm}) = 1.9336$. Consequently, the inertial impaction parameter $K_{po} \propto C_c(d_p)\,d_p^2$ scales locally as **$d_p^{1.43}$** instead of $d_p^2$, so reducing active core liquid by $30\%$ increases $d_{50}$ by $(1/0.70)^{1/1.43} - 1 \approx \mathbf{+30.3\%}$ ($1.5\times$ the $\sim 20\%$ pilot cut-diameter discrepancy reported by **Parker, Le & Calvert 1982**, EPA-600/9-82-005c p. 54; matching $+20\%$ requires $f_{\text{film}} \approx 0.22$).
2. **Primary multiphase literature audit & two mangled citations in `part-3-working-notes.md`:**
   - **Citation fix 1 (`[S26]`):** **Azzopardi, Teixeira, Govan & Bott (1991)**, *"An Improved Model for Pressure Drop in Venturi Scrubbers"*, was published in *Transactions of the Institution of Chemical Engineers, Part B: Process Safety and Environmental Protection*, **69(B4):237–245**—NOT `Trans IChemE 69(A):54–64`.
   - **Citation fix 2 (`[S29]`):** There is no `"Hay, Mylonas & Azzopardi (1996)"` paper in *Int. J. Multiphase Flow*; the actual droplet-deposition paper is **Hay, K. J., Liu, Z.-C., & Hanratty, T. J. (1996)**, *"Relation of Deposition Rate to Drop Size When the Rate Law Is Non-Linear"*, *International Journal of Multiphase Flow*, **22(5):829–848**.
   - **Jet penetration vs. film fraction:** Direct circular-throat wall-film extraction experiments by **Guerra, Guerra, Coury & Gonçalves (2011)** (*J. Braz. Soc. Mech. Sci. Eng.* 33(Spec. Issue):233–236; $D_t = 2.0\text{ cm}$, $v_{\text{th}} = 50\text{–}90\text{ m/s}$, $l_{\max}/D_t = 0.05\text{–}0.85$), **Viswanathan, Gnyp & St. Pierre (1983, 1985 *AIChE J.* 31:1947, 1997 *Part. Sci. Technol.* 15:65)**, **Pulley (1997, *Chem. Eng. J.* 67:9)**, **Gonçalves et al. (2003, 2004)**, and **Silva et al. (2009)** show that **`[0.25, 0.40]` is the optimal relative jet penetration window $l_{\max}/D_t$** that *minimizes* wall-film flow ($f_{\text{film}} \approx 0.10\text{–}0.25$), whereas off-optimum penetration produces $f_{\text{film}} \approx 0.30\text{–}0.55+$.
   - **Why `max(0.08, 0.30 * 0.08/D_t)` (`types.go:407-409`) lacks mechanistic scaling:** Under **McCoy & Hanratty (1977)** and **Hay, Liu & Hanratty (1996)**, turbulent droplet deposition onto the wall over throat length $L_t$ scales as $1 - \exp[-4(k_D/V_g)(L_t/D_t)]$—a function of **aspect ratio $L_t/D_t$**, not $D_t$ alone. Because `venturi.go:534` sizes $L_t = \max(0.08\text{ m}, 1.5 D_t)$, $L_t/D_t = 1.5$ is constant for all $D_t \ge 5.33\text{ cm}$, so the `0.08 / D_t` decay above `8 cm` is an uncited heuristic (though `0.30` for small `4.9–8.0 cm` studio throats without tuned jet penetration is a reasonable conservative bound, and evaluating $\Delta P$ on $100\%\,(L/G)$ keeps blower head conservative).

---

### `H3` — Condensing Buoyant-Momentum Jet Plume Dispersion (`D12`, `pkg/studio/urban.go:759-876, 1070`)

> **Dossier:** [`reference/04-plume-dispersion-and-controls-hardware.md`](../reference/04-plume-dispersion-and-controls-hardware.md) (`[R-21]`, `[R-22]`)

1. **Origin of the `"46 ft (14.0 m)"` vs. `"6 ft (1.7 m)"` discrepancy:**
   - Before `CondensingMomentumJetVisibleReach` was added in `D12`, feeding the cool ($34.4\text{ °C}$), high-velocity ($17.47\text{ m/s}$, $U_{\text{jet}}/U_{\text{wind}} = 7.82$) `1500 CFM` `10"` exit cone into **Hanna, Briggs & Hosker (1982, DOE/TIC-11223 Eq. 11.8)** (`HannaEq11VisiblePlumeReach`, a buoyancy-dominated cooling-tower plume equation carrying $F_0^{-1/2}$) caused the small buoyancy flux $F_0$ of the air-diluted stream to inflate $x_l$ to `~14.0 m` (`46 ft`). Inside `CondensingMomentumJetVisibleReach` itself, changing `betaV` from `0.40` to `0.60` actually *shortens* the coded trajectory from $x = 1.74\text{ m}$ (`5.7 ft`) to $x = 1.28\text{ m}$ (`4.2 ft`).
2. **Four fluid-mechanical defects in `CondensingMomentumJetVisibleReach` (`urban.go:759-876, 1070`):**
   - **Bug A — Full-circumference crossflow entrainment in the vertical core (`urban.go:857-858`):** In **Lee & Cheung (1990, *J. Environ. Eng.* 116:1085)**, **Lee & Chu (2003, Ch. 7 `JETLAG`)**, and **Frick (2004, *J. Hydraul. Eng.* 130:465, U.S. EPA `Visual Plumes / UM3`)**, forced crosswind entrainment is governed by **Projected Area Entrainment (PAE)** onto the windward frontal shadow $A_{\text{proj}} = 2 b h_{\text{elem}} |\sin\phi|$ combined with shear entrainment via Lee & Chu's maximum hypothesis $\Delta M = \max(\Delta M_s, \Delta M_f)$; in **Jirka (2004, *Environ. Fluid Mech.* 4:1–56, `CORJET`)**, azimuthal vortex-pair entrainment includes $|\sin\phi|\,|\cos\phi|$, which vanishes at the vertical stack exit ($\cos 90^\circ = 0$). By contrast, `urban.go:857-858` multiplies `0.40 * U_a * |sin φ|` by the **entire circumference** `2π b hElem` (`2.513 b h_elem`, `26%` wider than the physical shadow at `z = 0`) and adds it to shear entrainment, ballooning radius $b$ from $0.127\text{ m}$ to **$1.80\text{ m}$ ($3.60\text{ m}$ diameter)** in $z = 4.86\text{ m}$.
   - **Bug B — Missing Zone of Flow Establishment (ZFE, $s_{\text{ZFE}} \approx 5.2\,D_0 = 1.32\text{ m}$, Albertson et al. 1950; Jirka 2004; Lee & Chu 2003):** `urban.go:838` sets `nCL = nAvg / 2.0` starting at `z = 0` (omitting the undiluted plug-flow potential core, and using `2.0` instead of $(1+\lambda^2)/\lambda^2 = 1.694$ for Gaussian scalar-to-velocity ratio $\lambda = 1.20$).
   - **Bug C — Cylindrical added mass applied to axial momentum (`urban.go:861-863`):** Dividing axial `duz` by `mMoist + 1.0*rhoAmb*vElem` ($\approx 2\,m_{\text{moist}}$) applies transverse cylindrical virtual mass ($k_n = 1.0$) along the jet axis ($k_s = 0$), artificially doubling axial momentum.
   - **Bug D — Discarding vertical plume height `z` (`urban.go:1070`):** `xDilM, _ := CondensingMomentumJetVisibleReach(...)` throws away `z = 4.86 m` (`15.9 ft`) and reports only horizontal drift `x = 1.74 m` (`~6 ft`).
3. **First-principles `CORJET` & `JETLAG-PAE` benchmark on `wood_salt_24` (`1500 CFM`, `10"` cone, $35\text{ °F}$, $60\%\text{ RH}$, $w_{l,0} = 9.99\text{ g/kg}$, clearing at $n_{\text{CL}} = 21.89$ for $w_l \le 0.001\text{ g/kg}$ / $21.44$ for $w_l \le 0.020\text{ g/kg}$):**

| Model & Winter Wind Speed | Horizontal Drift $x$ | Vertical Rise $z$ | Visible Plume Arc $s$ | Assessment vs. `40 ft` Property Line |
|---|---|---|---|---|
| `urban.go` (`betaV = 0.40`, `5 mph` = $2.24\text{ m/s}$) | **1.74 m (5.7 ft)** *(reported)* | 4.86 m (15.9 ft) *(discarded)* | 5.33 m (17.5 ft) | Understates horizontal drift by `2×` and hides `16 ft` height |
| **Jirka (2004) `CORJET`** (`5 mph` wind) | **3.32 m (10.9 ft)** | **4.30 m (14.1 ft)** | **5.95 m (19.5 ft)** | Clears well inside `40 ft` horizontally, `~20 ft` visible steam |
| **Lee & Chu (2003) `JETLAG-PAE`** (`5 mph` wind) | **3.59 m (11.8 ft)** | **5.90 m (19.4 ft)** | **7.36 m (24.2 ft)** | `24.2 ft` visible plume (`23.8 ft` at $w_l > 0.02\text{ g/kg}$; `22.4 ft` at $0.10\text{ g/kg}$) |
| **`CORJET` / `JETLAG-PAE`** (`2.0 mph` = $0.89\text{ m/s}$ light wind) | **2.9–3.2 m (9.5–10.4 ft)** | **9.0–11.2 m (29.5–36.6 ft)** | **9.9–11.8 m (32.4–38.6 ft)** | `32–39 ft` tall rising white steam plume |
| **`CORJET` / `JETLAG-PAE`** (`0.5 mph` = $0.22\text{ m/s}$ calm winter night) | **1.85–1.99 m (6.1–6.5 ft)** | **20.3–22.8 m (66.5–74.7 ft)** | **20.5–22.9 m (67.2–75.2 ft)** | **`67–75 ft` tall vertical white steam pillar** (`urban.go` reports `< 2 ft`!) |

---

### `H4` — Polypropylene Critical Surface Tension (`0.0308 N/m`) and Aqueous Thermal Conditioning (`D9`)

> **Dossier:** [`reference/03-packed-bed-mass-transfer-and-hydraulics.md`](../reference/03-packed-bed-mass-transfer-and-hydraulics.md) (`[R-12]`, `[R-13]`)

1. **Primary Zisman $\gamma_c$ verification:** `part-4-working-notes.md` rightly rejects `[S31]` in `part-3-working-notes.md` (`"e.g., J. Adhesion Sci. Technol. / Chalmers polymer surface characterization studies (2015–2024)"`) as a non-citation. Authoritative polymer handbooks—**Shafrin** in *Polymer Handbook* (4th ed., Wiley, 1999, Sec. VI/521), **Owens & Wendt (1969, *J. Appl. Polym. Sci.* 13:1741–1747)**, **Schonhorn & Sharpe (1965)**, and **Accu Dyne Test** (ASTM D2578)—give Zisman critical surface tension $\gamma_c = \mathbf{29.0\text{–}31.0\text{ mN/m}}$ (`30.5 mN/m` compiled mean) for virgin isotactic polypropylene.
2. **Audit of the `"hot alkaline/oxidative 35–42 mN/m"` claim in `part-3-working-notes.md` (`D9`):** Commercial injection-molded PP Pall rings incorporate hindered-phenol/phosphite antioxidant packages specifically engineered for hot aqueous chemical service, and Stage 3 operates in **oxygen-depleted saturated flue gas** ($\sim 2.5\%\text{ O}_2$, $55.7\%\text{ H}_2\text{O}$) irrigated with mild `pH 8.0` $\text{NaHCO}_3$ (a non-oxidizing buffer, unlike chromic/nitric acid, ozone, or corona discharge). Rapid bulk polymer oxidation does **not** occur on Firing #1; instead, industrial PP packing wettability improves gradually over multiple firings via physical removal of mold-release oils and deposition of hydrophilic aluminosilicate ash/carbonate micro-films. Retaining virgin $\sigma_c = 0.0305\text{ N/m}$ for first-firing sizing is therefore conservative and leaves `wood_salt_24`'s `1.55 m` bed height unchanged (consistent with modern geometry/Weber-based effective-area models such as **Wang, Song, Seibert & Rochelle 2016**, *Ind. Eng. Chem. Res.* 55:5373–5384).

---

### `H5` — Critical Surface Tension Table Citation (`packedbed.go:35-40`)

- **Confirmed:** *Perry's Chemical Engineers' Handbook*, 8th Ed. (2008), Table 14-17 is *"Relative Fabricated Cost for Metals Used in Tray-Tower Construction"*. The exact coded values (ceramic `0.061`, steel `0.075`, plastic `0.033`, carbon `0.056 N/m`) come verbatim from **Flagiello, Parisi, Lancia & Di Natale (2021)**, *ChemEngineering* 5(3):43, **Table 1** (`[R-12]`).

---

### `H6` — Default `50 µm` Venturi Droplet (`fine_hydraulic_fog`) vs. Primary Nozzle & Weber Breakup Physics

> **Dossier:** [`reference/02-venturi-scrubbers-and-aerosol-physics.md`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) (`[R-05]`, `[R-07]`, `[R-07b]`)

1. **Citation check confirmed:** Neither **EPA/452/B-02-001 Sec. 6 Ch. 2** (§2.4.1.6 states droplet size is controlled by $L/G$ and throat gas velocity) nor **EPA-600/2-77-172 p. 64 Assumption (7)** (*"Liquid drop diameter is that predicted by Nukiyama and Tanasawa correlation"*) contains a `50.0 µm` droplet value.
2. **First-principles nozzle hydraulics vs. aerodynamic breakup on `wood_salt_24` (`2 × 1.145 GPM = 2.29 GPM`, `84.4 °C` sump water, $\sigma_L = 61.87\text{ mN/m}$, $\mu_L = 0.333\text{ mPa·s}$):**

| Atomization Mechanism / Correlation | Governing Equation / Basis | Predicted $D_{32}$ on `wood_salt_24` | Nozzle Orifice / Hardware Constraint |
|---|---|---|---|
| **Primary Full-Cone Nozzle (`60–80 psi`)** | Spraying Systems *FullJet®* (`1.15 GPM`) | **500–1,000+ µm** | $d_o \approx 1.9\text{–}2.1\text{ mm}$ (clog-resistant) |
| **Primary Hollow-Cone Swirl (`60 psi`)** | Radcliffe (1955) / Jasuja (1979) / Lefebvre (1989) | **164–204 µm** | $d_o \approx 3.0\text{ mm}$ (*WhirlJet®* `100–1000 µm` band) |
| **Primary Hollow-Cone Swirl (`80 psi`)** | Radcliffe (1955) / Jasuja (1979) | **145–182 µm** | $d_o \approx 2.8\text{ mm}$ |
| **High-Pressure Plunger Swirl (`500 psi`)** | Radcliffe (1955) / Jasuja (1979) | **66–87 µm** | Requires `500+ psi` pump; erodes fast on brine |
| **Hydraulic `50 µm` Mist Pin-Orifice (`70 psi`)** | Spraying Systems *FogJet®* / fine mist (`< 0.08 GPM`) | ~50 µm | **$d_o < 0.5\text{ mm}$ ($30\text{–}45$ nozzles) — clogs immediately on recirculated ash/salt brine!** |
| **Secondary Aerodynamic Weber Breakup (`70 m/s`)** | Hinze (1955); Pilch & Erdman (1987) ($\text{We}_c = 12$) | **$d_{\max} = 187.9\text{ µm} \implies D_{32} \approx 94\text{–}103\text{ µm}$** | Gas shear shatters any coarse `200–1000 µm` nozzle jet |
| **Hot Nukiyama–Tanasawa (`70 m/s`, `84.4 °C`)** | Nukiyama & Tanasawa (1939); EPA-600/2-77-172 | **90.7 µm** (`109.0 µm` @ `20 °C`) | `passive_throat_shear`: `70.5%` capture, **`201.6 g/hr`** stack fume |
| **Boll Full-Scale Transmissometer (`70 m/s`)** | Boll, Flais, Maurer & Thompson (1974, *JAPCA* 24:934) | **46.7–61.3 µm** | Fitted on `12"×14"` industrial throat @ `20 °C` ($\pm 15\%$ scatter) |

   - **Engineering conclusion:** A clog-resistant `1.15 GPM @ 60–80 psi` nozzle **cannot** hydraulically generate a `50 µm` fog; throat droplet size is set by secondary aerodynamic breakup (`~91–103 µm` per Hinze/Nukiyama–Tanasawa, with Boll 1974 representing an optimistic industrial bound). Defaulting to `passive_throat_shear` (`90.7 µm`) aligns the solver with EPA-600/2-77-172 Assumption (7) and clog-free studio hardware.

---

### `H7` — Size-Specific Billet–Schultes Constants (`packedbed.go:309-332`)

- **Confirmed:** Verified verbatim against **Flagiello et al. (2021) Table 4** (`[R-12]`): plastic Pall rings have $C_V = 0.446$ ($25\text{ mm}, a = 225\text{ m}^{-1}, \varepsilon = 0.887$), $0.380$ ($38\text{ mm}$), and $0.368$ ($50\text{ mm}$); ceramic Raschig rings have $C_V = 0.412$ ($25\text{ mm}$), $0.401$ ($15\text{ mm}$), $0.265$ ($13\text{ mm}$), and $0.230$ ($38\text{ mm}$). Applying `0.410` to `13 mm` (`1/2"`) ceramic rings overstates $C_V$ by $1.55\times$.

---

### `H8` — `eductor_dry_fan` Reuses the Inline Venturi's Submicron $\text{NaCl}$ Fume Capture (`3.1–3.8×` Stack Underprediction)

> **Dossier:** [`reference/02-venturi-scrubbers-and-aerosol-physics.md`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) (`[R-10b]`)

1. **Exact code bug (`pkg/studio/packet.go:117`):** When `eductor_dry_fan` is active, `packet.go:84-116` updates `design.PackedBed` (`0.54 -> 0.92 g/hr` $\text{HCl}$) and `design.OutletGas`, then calls `scrubber.ComputeStackEmissionsSummary(..., design.Venturi, design.PackedBed)` with the **unmodified `70 m/s`, `18.3 inWC` inline `design.Venturi`** (`78.5%` capture), printing **`146.7 g/hr` $\text{NaCl}$ fume** right beside a warning stating that the eductor has much lower submicron fume capture.
2. **Exact Yung–Calvert Eq. 5-45 evaluation of the `eductor_dry_fan` mixing throat (`options.go:602-617`):**
   - Mixing $0.12055\text{ m}^3/\text{s}$ (`255.4 ACFM`) quenched gas with $380\text{ CFM}$ ($0.17934\text{ m}^3/\text{s}$) dry motive air in the $4.50\text{"}$ ($0.1143\text{ m}$) cylindrical mixing throat yields $v_{\text{th}} \approx 32.0\text{ m/s}$, $T_{\text{mix}} = 138.7\text{ °F}$ ($332.4\text{ K}$), and diluted $L/G_{\text{mix}} \approx 0.00048\text{–}0.00058$ at $2.29\text{ GPM}$ throat spray ($D_{32,\text{NT}} = 159.3\text{ µm}$).
   - Integrating Yung–Calvert Eq. 5-45 over `d_g = 0.55 µm, σ_g = 1.8` (plus `8.2%` Stage 3 polishing on `816.5 g/hr` $\text{NaCl}$ fume inlet):
     - **Realistic `159.3 µm` passive shear drops at `32 m/s`:** Stage 2 capture collapses from `78.5%` to **`25.9%`** ($L/D = 1.5$) or **`30.2%`** ($L/D = 6.0$), emitting **`522.9–555.5 g/hr` $\text{NaCl}$ fume** (**`3.56–3.79×`** the printed `146.7 g/hr`).
     - **Even assuming `50 µm` droplets:** Stage 2 capture drops to **`38.7%–40.2%`**, emitting **`448.3–459.1 g/hr`** (**`3.06–3.13×`** the printed `146.7 g/hr`), confirming classical ejector-venturi submicron limits (**Hesketh 1974**; **Calvert 1972**).

---

### `H9` — Fixed `66 nm` Gas Mean Free Path Refined for `55.7%`-Steam Quench Gas and High Altitude

> **Dossier:** [`reference/02-venturi-scrubbers-and-aerosol-physics.md`](../reference/02-venturi-scrubbers-and-aerosol-physics.md) (`[R-11]`)

- **Convention pairing (**Davies 1945**; **Jennings 1988**; **Rader 1990**; **Kim et al. 2005**):** `venturi.go:38` uses Davies's slip constants ($\alpha = 1.257, \beta = 0.40, \gamma = 1.10$), which **Rader (1990, *J. Aerosol Sci.* 21(2):161–168)** showed extend consistently across common gases ($\text{O}_2, \text{N}_2, \text{CO}_2$, air) when paired with the Maxwell/Jennings viscosity mean free path $\lambda = (\mu_G / P)\sqrt{\pi R T / (2 M_G)}$ (giving $66.1\text{ nm}$ for dry air at $23\text{ °C}$ and $83.6\text{ nm}$ at $84.4\text{ °C}$; Kim et al. 2005's $67.3 \to 85.2\text{ nm}$ uses the $0.491$ convention paired with $\alpha = 1.165$).
- **Why actual `55.73%`-steam Stage 2 quench gas is `70.6 nm` (not `85.2 nm`) at sea level:** At $84.37\text{ °C}$ ($357.52\text{ K}$) and $101.325\text{ kPa}$, pure $\text{H}_2\text{O(g)}$ steam has $\mu = 1.178\times 10^{-5}\text{ Pa·s} \implies \mathbf{\lambda_{\text{H}_2\text{O}} = 59.2\text{ nm}}$ and pure $\text{CO}_2$ has $\mathbf{\lambda_{\text{CO}_2} = 56.8\text{ nm}}$ (vs. $\text{N}_2 = 82.4\text{ nm}$, $\text{O}_2 = 89.3\text{ nm}$). For the actual Stage 2 quenched mixture ($\mu_G = 1.6039\times 10^{-5}\text{ Pa·s}$, $M_G = 23.51\text{ g/mol}$), **$\lambda_{\text{quench}} = 70.55\text{ nm}$** (`70.72 nm` Jennings)—only **`+7.0%`** above `66.0 nm` (`< 0.3` percentage-point capture shift at sea level). However, at high altitude (`cusco_andes`, $66.8\text{ kPa}$), $\lambda \propto P^{-1}$ expands $\lambda_{\text{quench}}$ to **`107.0 nm`** (`+62%`), so computing $\lambda$ dynamically from `quenchedGas` resolves both composition and altitude cleanly.

---

### `H10` — Mechanical Flow-Switch Catalog Datasheets (`Gems FS-925`, `FS-10798`, and `Dwyer Series V6 Flotect®`)

> **Dossier:** [`reference/04-plume-dispersion-and-controls-hardware.md`](../reference/04-plume-dispersion-and-controls-hardware.md) (`[R-23]`)

- **Gems `FS-925` & `FS-10798` (`30-JUL-14`) confirmed:** Both specify `±10%` accuracy, **`15%` maximum differential** (`FS-925` is coded at `0.20`, which errs conservatively on falling-flow trip), and **`-20 to +225 °F` with the polysulfone piston** fitted in brass water units vs. `-20 to +300 °F` with brass/316SS pistons (`types.go:577, 611` code `300.0 °F`; acceptable on cold city supply water, whereas hot `184 °F` alkaline recirc brine requires stainless `FS-10798`).
- **Dwyer Bulletin `DS-V6` (*Series V6 Flotect®*) audit (`D10` context):** Rated **`-4 to +220 °F` (`-20 to +105 °C`)**. Standard factory `1/2"` tee `V6` units actuate at `1.50 GPM` and deactuate at `1.00 GPM` (`33%` differential—too high for a `0.69 GPM` quench trip); only field-adjustable **Low-Flow `V6`** models (`0.04–0.75 GPM` actuate / `0.03–0.60 GPM` deactuate) or `Gems FS-10798` (`0.5–20 GPM`) cover `wood_salt_24`'s `0.69 GPM` trip point.

---

### `H11` — Wrong Bibliographic References in Code Comments (+ Additional Citations Corrected)

| Location | Currently Written | Verified Primary Citation |
|---|---|---|
| [`packedbed.go:62, 91`](../pkg/scrubber/packedbed.go#L62) | `Haque & Palanki (2025), ChemEngineering 9:137` | **Haque & Palanki (2025)**, *Processes* **13(2):424**, Table 2 (`[R-16]`) |
| [`packedbed.go:60, 89`](../pkg/scrubber/packedbed.go#L60) | `Leva (1992), Chem. Eng. Prog. 88(7):65-72` | **Leva (Jan. 1992)**, *Chemical Engineering Progress* **88(1):65–72** (`[R-16]`, resolves §7 Row 5) |
| [`packedbed.go:290`](../pkg/scrubber/packedbed.go#L290) | `Perry's 8th Ed. Table 14-16, p. 14-59` | *Perry's 8th Ed.* (2008), Table 14-16 & Eq. 14-166, **p. 14-79** (`[R-14]`) |
| [`packedbed.go:35-40`](../pkg/scrubber/packedbed.go#L35-L40) | `Perry's 8th Ed. Table 14-17` (for Onda $\sigma_c$) | **Flagiello et al. (2021)**, *ChemEngineering* **5(3):43, Table 1** (`[R-12]`, `H5`) |
| [`packedbed.go:310`](../pkg/scrubber/packedbed.go#L310) | `Flagiello et al. (2021) Table 1` (for Billet–Schultes $C_V$) | **Flagiello et al. (2021)**, *ChemEngineering* **5(3):43, Table 4** (`[R-12]`, `H7`) |
| [`venturi.go:189`](../pkg/scrubber/venturi.go#L189) | `EPA-600/2-77-172, Eq. 5-8, p. 34` | **EPA-600/2-77-172, Eq. 5-8, p. 64**, citing **Dickinson & Marshall (1968, *AIChE J.* 14:541)** (`[R-05]`, `[R-06]`) |
| [`part-3-working-notes.md`](part-3-working-notes.md) `[S26]`, `[S29]` | `Azzopardi 1991 Trans IChemE 69(A):54-64`; `Hay, Mylonas & Azzopardi 1996` | **Azzopardi et al. (1991)**, *Trans IChemE Part B* **69(B4):237–245**; **Hay, Liu & Hanratty (1996)**, *Int. J. Multiphase Flow* **22(5):829–848** (`[R-10]`) |

---

## 4. Verification of Sections 3, 4, 5, and 7 of `part-4-working-notes.md`

### 4.1 Section 3 (Mutation Testing) & Section 4 (Confirmed Sound)
- **`TestGeneratedConfigClosedLoop` (`pkg/studio/studio_test.go:3474-3590`):** Confirmed why it passes under constant-output and floor-removed `stepQuenchOverrideLocked` mutants (`controller.go:280-289, 359-395`): predictive inlet-temperature feedforward (`ffBoost = 2.5*(thermalMult - 1.0)`) drives `peakValve` open during the $+350\text{ °F}$ ramp even when feedback PID is frozen, and `integral >= 0` clamping keeps `0.15*Kp*e + quenchBias` above the low-flow trip during cold light-off even without `MinOutput` clamping inside `stepQuenchOverrideLocked`. Dedicated `internal/control` tests kill all four mutants.
- **Section 4 confirmed-sound items:** Every item (exact substitution $t = \sqrt{1-u}$ and small-$K_{po}$ Taylor series for Yung–Calvert Eq. 5-44/5-45, Dickinson–Marshall drag & target efficiency, Leva flooding polynomial, Perry's Table 14-16 MWR and Table 14-13 ceramic Raschig constants, 26-riser `65.7%` flood Budget Combo, `--reset` latch safety) verified cleanly.

### 4.2 Complete Primary-Literature Disposition of Section 5 (Constants Uncited in Code)

| Uncited Constant in §5 | Code Location | Primary Literature Evaluation & Benchmark |
|---|---|---|
| `ntuSO2 = ntuActual / 1.45` | [`packedbed.go:690`](../pkg/scrubber/packedbed.go#L690) | **Defect `N3`:** Pure Brokaw gas-film ratio is $(D_{\text{HCl}}/D_{\text{SO}_2})^{2/3} = 1.212$; `1.45` adds an uncited $\sim 20\%$ alkaline liquid-film resistance valid only at $\text{pH} \ge 7.5$ and **fails below $\text{pH } 7.2$** due to `210–526 ppmv` hot-sump $\text{SO}_2$ back-pressure (`[R-19]`). |
| Irrigated $\Delta P$ multiplier `1.70` | [`packedbed.go:29`](../pkg/scrubber/packedbed.go#L29) | **Benchmarked (`N4`):** **Robbins (1991, *CEP* 87(5):87–91; *Perry's 8th Ed.* Eq. 14-149–152)** gives **`523.7–561.7 Pa` (`2.10–2.25 inWC`)** for `1" PP Pall Rings` ($F_{pd} = 52\text{–}55$) on `wood_salt_24` vs. coded `1.70 × Ergun = 529.2 Pa` (`2.12 inWC`, `1%–6%` agreement at `53.6%` flood), but Robbins's $G_f^8$ liquid-loading term rises nonlinearly above `70%` flood (`[R-20]`). |
| Chevron demister `K = 55.0` | [`packedbed.go:25`](../pkg/scrubber/packedbed.go#L25) | **Clarified (`N4`):** True 3-pass chevron loss coefficient is **$N \approx 3\text{–}10$ velocity heads** at $3\text{–}6\text{ m/s}$ (**EPA-650/2-74-119-b**; Koch-Glitsch / Munters). At column velocity $1.71\text{ m/s}$, `K = 55` acts as an inflated full-bore surrogate yielding a realistic `64.5 Pa` (`0.26 inWC`) allowance (`[R-20]`). |
| `empirical_cornell` HTU formula | [`packedbed.go:595`](../pkg/scrubber/packedbed.go#L595) | **Defect `N2`:** Does not match **Cornell, Knapp & Fair (1960, *CEP* 56(7):68–74)** or **Bolles & Fair (1982)** (`[R-18]`). |
| Wall-film scaling `0.30*(0.08/D)` | [`types.go:407-409`](../pkg/model/types.go#L407-L409) | **Uncited heuristic (`H2`):** Turbulent droplet deposition (**McCoy & Hanratty 1977**; **Hay, Liu & Hanratty 1996**) scales with $L_t/D_t = 1.5$, not $0.08/D_t$ (`[R-10]`). |
| $\text{NaCl}$ fume `0.55 µm`, $\sigma_g = 1.8$ (`0.35 / 0.85 µm` bounds) | [`venturi.go:582-619`](../pkg/scrubber/venturi.go#L582-L619) | **Supported:** Matches submicron alkali-chloride condensation/coagulation fume measurements ($0.2\text{–}0.6\text{ µm}$ dry accumulation mode, growing to $0.7\text{–}1.0\text{ µm}$ upon saturated quench deliquescence; **Christensen, Stenholm & Livbjerg 1998, *Aerosol Sci. Technol.* 29:421–444**, `[R-03]`). |
| Wood ash `1.5 µm`, $\sigma_g = 2.0$ | [`venturi.go:614`](../pkg/scrubber/venturi.go#L614) | **Supported as conservative coarse-mode tail:** Wood combustion is bimodal (**Nussbaumer 2003, *Energy & Fuels* 17:1510**; **Tissari et al. 2008**; **EPA AP-42 Sec. 1.6 Table 1.6-5**): submicron soot/condensables (`0.14–0.30 µm`, modeled separately in `OverallWoodSmokePM25Efficiency`) + supermicron mineral fly ash ($94\%$ $> 1.0\text{ µm}$, $84\%$ $> 2.5\text{ µm}$ in AP-42 Table 1.6-5). `1.5 µm, σ_g = 2.0` conservatively models the fine mineral-ash tail surviving Stage 1 quench (`[R-11b]`). |
| Batch-charge peak multiplier `min(4, max(1.25, Δt / 5 min))` | [`scrubber.go:527-531`](../pkg/scrubber/scrubber.go#L527-L531) | **Supported by radiative heat transfer:** Vaporizing a $0.5\text{ lb}$ ($226.8\text{ g} = 3.88\text{ mol}$) $\text{NaCl}$ packet from $298\text{ K}$ crystal to $1450\text{ K}$ vapor requires $\Delta H = 1,054\text{ kJ}$ (**NIST-JANAF**). Under blackbody firebox radiation at $2400\text{ °F}$ ($1589\text{ K}$, $\varepsilon_{\text{eff}} = 0.85$) onto a $1350\text{–}1475\text{ K}$ molten salt pool ($q_{\text{rad}}'' = 79\text{–}147\text{ kW/m}^2$ across $0.04\text{–}0.06\text{ m}^2$), complete volatilization takes **$120\text{–}334\text{ s}$ (`2.0–5.6 min`)**, grounding the `5.0 min` denominator (`[R-01]`, [`Monograph §6`](SALT_GLAZE_PARTITION_RESEARCH.md)). |

### 4.3 Resolution of All Literature Items in Section 7 ("Not confirmed — excluded from the findings")

1. **Row 1 (`Rudnick 1986`, `Viswanathan 1997`, `Pulley 1997`, `Azzopardi 1991`, `Gonçalves 2003/2004`):** Resolved in `[R-09]`–`[R-10]` (Yung ranked #1 in Rudnick 1986; `[0.25, 0.40]` is optimal jet penetration $l_{\max}/D_t$; two Part 3 citations corrected).
2. **Row 2 (`Lee & Chu 2003`, `Jirka 2004`, `Schatzmann & Policastro 1984`):** Resolved in `[R-22]` and replicated numerically across `0.5–10 mph` wind speeds (`H3` above).
3. **Row 3 (`Meanley & Byers 1996`, `Shynkaruk 1997`):** Confirmed non-peer-reviewed; supplemented by Meanley's 1999 University of Ulster DPhil thesis and 1989–2025 regulatory/kinetic/SEM-EDS synthesis in [`docs/SALT_GLAZE_PARTITION_RESEARCH.md`](SALT_GLAZE_PARTITION_RESEARCH.md).
4. **Row 4 (`Seider, Seader & Lewin Eq. 19.15–19.18`):** Confirmed verbatim in **Seider, Seader, Lewin & Widagdo (2009, 3rd Ed., Ch. 19)** and **Haque & Palanki (2025, Table 2)** (`[R-16]`).
5. **Row 5 (`Leva 1992` issue number):** Resolved — **Vol. 88, No. 1 (January 1992), pp. 65–72** (`packedbed.go:60, 89` have a typo `88(7)`, `[R-16]`).
6. **Row 6 (`56%` water-vapour quench-gas mean free path):** Resolved — **`70.55 nm` (Maxwell) / `70.72 nm` (Jennings)** at $84.37\text{ °C}, 101.325\text{ kPa}$ (`107.0 nm` at $66.8\text{ kPa}$, `[R-11]`).
7. **Row 7 (`Wilson & Geankoplis 1966` range in `packedbed.go:890-912`):** Resolved — exposed New Finding `N1` (`[R-17]`).
8. **Row 8 (`EPA Table B-1` for `5/8"` Pall & `1"` ceramic Raschig rings):** Confirmed in **EPA Cost Manual 7th Ed. (2021) Sec. 5 Ch. 1 Table B-1** (`5/8"` PP Pall $F_p = 97\text{ ft}^{-1} = 318.2\text{ m}^{-1}$; `1"` ceramic Raschig $F_p = 160\text{ ft}^{-1} = 525\text{ m}^{-1}$, `[R-15]`).

---

## 5. Newly Uncovered Codebase Defects (`N1`–`N4`)

### `N1` — `PackedBedDiffusionEfficiency` (`packedbed.go:890-912`) Violates Wilson–Geankoplis's Reynolds Limit by $40\times$ and Uses Solid-Sphere Surface Area ($8.8\times$ Too Small)

- **Literature (`[R-17]`):** **Wilson & Geankoplis (1966, *Ind. Eng. Chem. Fundam.* 5(1):9–14)** define $Sh = (1.09/\varepsilon)Pe^{1/3}$ strictly for creeping flow **$0.0016 < Re < 55$**, switching to $Sh = (0.250/\varepsilon)Re^{0.69}Sc^{1/3}$ for **$55 < Re < 1500$** (see also **Tardos, Abuaf & Gutfinger 1978, *JAPCA* 28:354**; **Otani, Kanaoka & Emi 1989, *Aerosol Sci. Technol.* 10:463**).
- **Two coded errors:** On `wood_salt_24`, Stage 3 operates at **$Re_p = 2,177$** ($40\times$ above $Re = 55$, underpredicting $Sh$ by $3.6\times$), and line 908 computes `aWetted := (6.0 * (1.0 - voidage) / ringDiamM) * wettedFrac` (**solid spheres**, giving $23.62\text{ m}^{-1}$ instead of $207\text{ m}^{-1}$ for hollow Pall rings at $\varepsilon = 0.90$, an $8.76\times$ error). Combined, $k_{\text{diff}} a_w$ is underpredicted by **$31\times$** (`0.033%` vs. `1.022%` at $d_p = 0.05\text{ µm}$; `< 0.1%` above $0.3\text{ µm}$ where Calvert channel impaction dominates Stage 3's `8.2%` polishing).

### `N2` — `empirical_cornell` (`packedbed.go:595`) Is Not Cornell, Knapp & Fair (1960)

- **Literature (`[R-18]`):** **Cornell, Knapp & Fair (1960, *Chem. Eng. Prog.* 56(7):68–74)** and **Bolles & Fair (1982, *Chem. Eng.* 89(14):109–116)** correlate $H_G = 0.011\,\psi_h\,Sc_G^{0.5}(D_{\text{col}}/12)^{1.11}(Z/10)^{0.33}/(L_m f_1 f_2 f_3)^{0.6}$. Line 595 (`0.24 * (d_p/0.0254)^0.35 * (v_sup/1.5)^0.25 * (0.003/l_flux)^0.20`) omits $Sc_G$, column diameter, bed depth, flooding factor $\psi_h$, and the $-0.6$ liquid exponent.

### `N3` — `ntuSO2 = ntuActual / 1.45` (`packedbed.go:690`) Ignores `210–526 ppmv` Hot-Sump $\text{SO}_2$ Back-Pressure Below `pH 7.2`

- **Literature (`[R-19]`):** From **Goldberg & Parker (1985, *J. Res. NBS* 90(5):341–358, Table 3)**, **Johnstone, Read & Blankmeyer (1938)**, and **Hikita et al. (1977)**, van 't Hoff integration from $25\text{ °C}$ to the $84.37\text{ °C}$ ($357.52\text{ K}$) hot-sump state drops $\text{SO}_2$ Henry solubility $5.8\times$ ($1.23 \to \mathbf{0.2133\text{ M/atm}}$) and shifts bisulfite $\text{p}K_{a2}$ from $7.19$ to **$7.54$** ($\text{p}K_{a1} = 2.36$).
- **Consequence:** Because `DesignInput.Validate()` (`types.go:279`) allows `SumpPHTarget` down to **`6.0`** (and the Build Guide permits `pH 6.5–8.5`), recirculated closed-loop sump liquor holding $0.20\text{–}0.50\text{ M}$ accumulated $\text{S(IV)}$ during coal/high-sulfur firings exerts an equilibrium $\text{SO}_2$ back-pressure of **`210.2–525.6 ppmv` at `pH 6.0`** and **`62.7–156.7 ppmv` at `pH 6.5`** (vs. `0.56–1.39 ppmv` at `pH 8.0`). Assuming zero back-pressure (`so2Eff = 1 - exp(-ntuActual / 1.45) = 96.0%`) severely overpredicts $\text{SO}_2$ removal whenever `SumpPHTarget < 7.2`.

### `N4` — Fixed `1.70 × Ergun` Irrigated $\Delta P$ and `K = 55` Chevron Demister Bounds (`packedbed.go:25, 29`)

- **Literature (`[R-20]`):** While `1.70 × Ergun` (`529.2 Pa = 2.12 inWC`) matches **Robbins (1991)** (`523.7–561.7 Pa = 2.10–2.25 inWC`) at `53.6%` flood, Robbins's liquid-holdup term $\Delta P_L \propto \Delta P_d^4 \propto G_f^8$ climbs rapidly above `70%` flood (e.g., `eductor_dry_fan` at `66.4%` flood or high-rate off-design modes), where a constant `1.70` understates liquid-loading resistance. Similarly, `packedBedDemisterLossK = 55.0` should be documented as a low-face-velocity ($1.71\text{ m/s}$) column-area surrogate (`64.5 Pa`) rather than a physical 3-pass chevron loss factor ($N \approx 3\text{–}10$).

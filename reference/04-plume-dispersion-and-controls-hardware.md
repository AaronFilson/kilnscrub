# 04 — Condensing Plume Dispersion Models and Mechanical Flow-Switch Datasheets

**Applies to:** `H3` (`D12` `CondensingMomentumJetVisibleReach` in `pkg/studio/urban.go:759-876, 1070-1107`), `H10` (`D10` `cotsFlowSwitchCatalog` in `pkg/model/types.go:572-620`), and Section 7 Row 2.

---

## 1. Condensing Plume and Buoyant-Momentum Jet Dispersion (`H3`, §7 Row 2)

### `[R-21]` Hanna, S. R., Briggs, G. A., & Hosker, R. P., Jr. (1982); Wigley & Slawson (1971)
- **Full Citations:**
  - Hanna, Steven R., Gary A. Briggs, and Rayford P. Hosker, Jr. (NOAA Atmospheric Turbulence and Diffusion Laboratory). *Handbook on Atmospheric Diffusion*. U.S. Department of Energy Report **DOE/TIC-11223** (DE82002045), 1982, Chapter 2 (Eq. 2.13, 2.18) and Chapter 11 (*"Cooling Tower Plumes and Drift Deposition"*, pp. 76–77, Eq. 11.4, 11.7, 11.8).
  - Wigley, T. M. L., and P. R. Slawson (1971). *"On the Condensation of Buoyant, Moist, Bent-Over Plumes."* *Journal of Applied Meteorology*, Vol. 10, No. 2, pp. 253–259.
- **Verified Bare-Stack Equations (`urban.go:725-757`):**
  - Visible plume height ($z_l \lesssim 100\text{ m}$, bent-over buoyant regime): $z_l = 3.6\,R_0 (w_0 / u)^{1/2}\left[(V_f/V_0)^{1/2} - 1\right]$ (Eq. 11.7).
  - Downwind visible plume length ($F_0 = g \frac{\rho_a - \rho_0}{\rho_a} w_0 R_0^2$): $x_l = 3.4\,R_0^{3/2} u^{3/4} w_0^{3/4} F_0^{-1/2}\left[(V_f/V_0)^{1/2} - 1\right]^{3/2}$ (Eq. 11.8).
  - **Resolution of the `"46 ft (14.0 m)"` Figure in `part-3-working-notes.md` (`D12`):** Before `CondensingMomentumJetVisibleReach` was added, feeding the cool ($34.4\text{ °C}$), high-velocity ($17.47\text{ m/s}$) `1500 CFM` `10"` dilution cone into Hanna Eq. 11.8 caused small buoyancy flux $F_0$ in $F_0^{-1/2}$ to inflate $x_l$ to `~14.0 m` (`46 ft`). Inside `CondensingMomentumJetVisibleReach` itself, setting `betaV = 0.60` actually yields **$x = 1.28\text{ m}$ (`4.2 ft`), $z = 3.61\text{ m}$ (`11.8 ft`)** — even shorter than `betaV = 0.40` ($x = 1.74\text{ m}$ / `5.7 ft`, $z = 4.86\text{ m}$ / `15.9 ft`).

### `[R-22]` Lee & Cheung (1990); Lee & Chu (2003 `JETLAG`); Frick (2004 EPA `UM3`); Jirka (2004 `CORJET`); Carhart & Policastro (1991); CERC ADMS
- **Full Citations:**
  - Lee, Joseph H. W., and Valiant Cheung (1990). *"Generalized Lagrangian Model for Buoyant Jets in Current."* *Journal of Environmental Engineering (ASCE)*, Vol. 116, No. 6, pp. 1085–1106. DOI: `10.1061/(ASCE)0733-9372(1990)116:6(1085)`.
  - Lee, Joseph H. W., and Vincent H. Chu (2003). *Turbulent Jets and Plumes: A Lagrangian Approach*. Kluwer Academic Publishers / Springer, Boston, Chapter 7 (`JETLAG` / `VISJET`).
  - Frick, Walter E. (U.S. EPA, 2004). *"Visual Plumes Mixing Zone Modeling Software."* *Journal of Hydraulic Engineering (ASCE)*, Vol. 130, No. 5, pp. 465–478 (`UM3` Three-Dimensional Lagrangian Projected-Area Entrainment model). DOI: `10.1061/(ASCE)0733-9429(2004)130:5(465)`.
  - Jirka, Gerhard H. (2004). *"Integral Model for Turbulent Buoyant Jets in Unbounded Stratified Flows. Part I: Single Round Jet."* *Environmental Fluid Mechanics*, Vol. 4, No. 1, pp. 1–56 (`CORJET`). DOI: `10.1023/B:EFMC.0000016428.48920.8b`.
  - Schatzmann, Michael, and Anthony J. Policastro (1984). *"An Advanced Integral Model for Cooling Tower Plume Dispersion."* *Atmospheric Environment*, Vol. 18, No. 4, pp. 663–674.
  - Carhart, R. A., and A. J. Policastro (1991). *"A Second-Generation Model for Cooling Tower Plume Rise and Dispersion — I. Single Sources."* *Atmospheric Environment*, Vol. 25A, No. 8, pp. 1559–1576.
  - Cambridge Environmental Research Consultants (CERC). *ADMS Technical Specification: Plume Visibility Module (`P18/02`)* (default condensed liquid water threshold $0.002\text{ kg/kg}$ automatic visibility + Gultepe optical visible depth criterion; cooling-tower models typically evaluate $w_l > 0.001\text{–}0.02\text{ g/kg}$).
- **Primary Formulations vs. Four Mechanistic Bugs in `CondensingMomentumJetVisibleReach` (`urban.go:759-876, 1070`):**
  1. **Projected-Area Forced Entrainment vs. Full-Perimeter Over-Entrainment (`urban.go:857-858`):**
     - In **Lee & Cheung (1990)**, **Lee & Chu (2003, Ch. 7 `JETLAG`)**, and **Frick (2004, `UM3`)**, forced crossflow entrainment is governed by the **Projected Area Entrainment (PAE)** hypothesis: ambient wind $U_a$ sweeps into the **projected frontal windward shadow** $A_{\text{proj}} = 2 b h_{\text{elem}} |\sin\phi|$ (combined with shear entrainment $\Delta M_s = 2\pi b h_{\text{elem}} \rho_a \alpha_s |u - U_a\cos\phi|\,\Delta t$ via Lee & Chu's maximum hypothesis $\Delta M = \max(\Delta M_s, \Delta M_f)$), while in **Jirka (2004, `CORJET`)** azimuthal vortex-pair entrainment carries an explicit $|\sin\phi|\,|\cos\phi|$ factor that **vanishes at the vertical nozzle exit ($\cos 90^\circ = 0$)** before the kidney-vortex pair develops.
     - By contrast, `urban.go:857-858` multiplies `betaV * U_a * |sin φ|` (`0.40`) by the **entire cylinder circumference** `2 * π * b * hElem` (`2π × 0.40 = 2.513 b h_elem`, `26%` larger than the full windward geometric shadow even at `z = 0`!) and sums it directly with shear entrainment inside the vertical core, ballooning top-hat radius $b$ from $0.127\text{ m}$ to **$1.80\text{ m}$ ($3.60\text{ m}$ diameter)** in $z = 4.86\text{ m}$.
  2. **Missing Zone of Flow Establishment (ZFE, $s_{\text{ZFE}} \approx 5.2\,D_0 = 1.32\text{ m}$, Albertson et al. 1950; Jirka 2004; Lee & Chu 2003):** `urban.go:838` sets `nCL = nAvg / 2.0` from `z = 0` (ignoring the undiluted plug-flow potential core, and using `2.0` rather than $(1+\lambda^2)/\lambda^2 = 1.694$ for $\lambda = 1.20$).
  3. **Cylindrical Added Mass Applied to Axial Momentum (`urban.go:861-863`):** Dividing axial `duz` by `mMoist + 1.0 * rhoAmb * vElem` ($\approx 2\,m_{\text{moist}}$) applies normal virtual mass ($k_n = 1.0$) along the cylinder axis (where $k_s = 0$), artificially doubling axial jet momentum.
  4. **Discarded Vertical Plume Rise `z` (`urban.go:1070`):** `xDilM, _ := CondensingMomentumJetVisibleReach(...)` discards `zReachM` (`4.86 m = 15.9 ft` even in the buggy code) and reports only horizontal drift `x = 1.74 m` (`5.7 ft` $\to$ `~6 ft`).
- **First-Principles Benchmark on `wood_salt_24` (`1500 CFM`, `10"` cone, $T_0 = 34.4\text{ °C}$, $w_{l,0} = 9.99\text{ g/kg}$, $u_0 = 17.47\text{ m/s}$, $35\text{ °F}$, $60\%\text{ RH}$, required centerline dilution $n_{\text{CL}} = 21.89$ at $w_l \le 0.001\text{ g/kg}$ / $21.44$ at $w_l \le 0.020\text{ g/kg}$):**

| Model & Wind Condition | Horizontal Drift $x$ | Vertical Rise $z$ | Visible Centerline Arc $s$ | Engineering Reality |
|---|---|---|---|---|
| `urban.go` (`betaV = 0.40`, `5 mph` wind) | **1.74 m (5.7 ft)** *(reported)* | 4.86 m (15.9 ft) *(discarded)* | 5.33 m (17.5 ft) | Reports `"~6 ft"` (`StatusReady`) by throwing away `15.9 ft` height |
| `urban.go` (`betaV = 0.60`, `5 mph` wind) | 1.28 m (4.2 ft) | 3.61 m (11.8 ft) | 3.97 m (13.0 ft) | Higher `betaV` makes coded reach *shorter*, not `46 ft` |
| **Jirka (2004) `CORJET`** (`5 mph` = $2.24\text{ m/s}$ wind) | **3.32 m (10.9 ft)** | **4.30 m (14.1 ft)** | **5.95 m (19.5 ft)** | Clears inside `40 ft` fence horizontally, `~20 ft` visible plume |
| **Lee & Chu (2003) `JETLAG-PAE`** (`5 mph` wind, $w_l > 0.001\text{ g/kg}$) | **3.59 m (11.8 ft)** | **5.90 m (19.4 ft)** | **7.36 m (24.2 ft)** | `24 ft` visible diagonal plume (`23.8 ft` at $w_l > 0.02\text{ g/kg}$) |
| **`CORJET` / `JETLAG-PAE`** (`2.0 mph` = $0.89\text{ m/s}$ light wind) | **2.9–3.2 m (9.5–10.4 ft)** | **9.0–11.2 m (29.5–36.6 ft)** | **9.9–11.8 m (32.4–38.6 ft)** | `32–39 ft` tall rising white steam plume |
| **`CORJET` / `JETLAG-PAE`** (`0.5 mph` = $0.22\text{ m/s}$ calm winter night) | **1.85–1.99 m (6.1–6.5 ft)** | **20.3–22.8 m (66.5–74.7 ft)** | **20.5–22.9 m (67.2–75.2 ft)** | **`67–75 ft` vertical white steam pillar** (`urban.go` reports `< 2 ft`!) |

---

## 2. Mechanical Flow-Switch Manufacturer Datasheets (`H10`)

### `[R-23]` Gems Sensors & Controls (`FS-925`, `FS-10798`, `FS-380`) & Dwyer Instruments (`Series V6 Flotect®`)
- **Full Citations:**
  - Gems Sensors & Controls. *FS-925 Series — General Purpose Inline Piston Flow Switches*, Catalog Datasheet (`gemssensors.com`).
  - Gems Sensors & Controls. *FS-10798 Series — Externally Adjustable Inline Flow Switches*, Catalog Datasheet (Rev. `30-JUL-14`, `gemssensors.com`).
  - Gems Sensors & Controls. *FS-380 / FS-380P Series — Inline Flow Switches*, Catalog Datasheet (Rev. `15-JUL-19`, `gemssensors.com`).
  - **Dwyer Instruments, Inc. Bulletin `DS-V6`:** *Series V6 Flotect® Mini-Size Flow Switch — Specifications & Installation Manual* (`dwyeromega.com`).
- **Verified Specifications vs. `pkg/model/types.go:572-620`:**

| Specification | `Gems FS-925` Datasheet | `Gems FS-10798` Datasheet | `Dwyer Series V6 Flotect®` | Coded (`types.go:572-620`) | Assessment |
|---|---|---|---|---|---|
| Port Size | `1/4" NPT` | `1/2" NPT` | `1/2" to 2" NPT` tees | `1/4"` / `1/2" NPT` | Exact match |
| Flow Range (Water) | Fixed `0.10, 0.25, 0.50, 0.75, 1.00, 1.50 GPM` | Adjustable `0.5–20.0 GPM` | Standard `1/2"` tee: `1.50 GPM` actuate / `1.00 GPM` deactuate; **Low-Flow `V6`**: `0.04–0.75 GPM` actuate / `0.03–0.60 GPM` deactuate | Matches Gems | Standard `1/2"` `V6` (`1.5/1.0 GPM`) is too high for `0.69 GPM` trip; only Low-Flow `V6` or `FS-10798` fits |
| Set Point Accuracy | `±10%` | `±10%` max | Field-calibrated vane | `0.10` (`±10%`) | Exact match |
| Differential (Hysteresis) | **`15%` maximum** | **`15%` maximum** | `~20%` (low-flow) to `33%` (`1/2"` tee) | `FS-925`: **`20%`**; `FS-10798`: `15%` | **Confirms `H10`** (`20%` on `FS-925` is conservative on falling trip) |
| Max Temperature | `-20 to +300 °F` (brass/SS piston); **`-20 to +225 °F` (polysulfone piston on brass water units)** | `-20 to +300 °F` (brass/SS piston); **`-20 to +225 °F` (polysulfone piston on brass water units)** | **`-4 to +220 °F` (`-20 to +105 °C`)** | `300.0 °F` for both Gems switches | **Confirms `H10`** (cold city makeup water is `50–70 °F`; hot alkaline recirc brine `184 °F` requires SS housing/piston) |

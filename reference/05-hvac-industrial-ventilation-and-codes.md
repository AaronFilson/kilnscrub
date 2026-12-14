# 05 — HVAC, Industrial Ventilation, Turbomachinery, Wet-Stack Physics, High-Temperature Dampers, and Freeze Protection

**Applies to:** Adversarial pre-HVAC-expert review (`docs/HVAC_ADVERSARIAL_REVIEW.md`) of proposed improvements `HV1`–`HV7`, newly uncovered codebase defects `NV1`–`NV4`, and statutory/engineering scope boundaries separating general residential/commercial building codes from specialized ceramic-kiln and wet-scrubber equipment against baseline commit `db65f0f`.

Only peer-reviewed journal articles, consensus engineering standards, agency/institute technical reports, engineering handbooks, and manufacturer technical datasheets are included. Both **supporting ("For")** and **contradicting/limiting ("Against")** findings are recorded for each source.

---

## 1. Combustion Air, Building Pressure Balance, and Appliance Backdrafting (`HV1`)

### `[R-24]` International Fuel Gas Code (IFGC, 2021/2024) §304 & NFPA 54 / ANSI Z223.1 §9.3
- **Full Citations:**
  - International Code Council (ICC). *International Fuel Gas Code (IFGC)*, 2021 / 2024 Editions, Section 304 (*"Combustion, Ventilation and Dilution Air"*): §304.5 (*Indoor Combustion Air*), §304.5.1 (*Standard Method*), §304.5.2 (*Known Air-Infiltration-Rate Method*), §304.6 (*Outdoor Combustion Air*), §304.6.1 (*Two-Permanent-Openings Method*), §304.6.2 (*One-Permanent-Opening Method*), and §304.10 (*Louvers and Grilles*).
  - National Fire Protection Association. *NFPA 54 / ANSI Z223.1: National Fuel Gas Code*, 2021 / 2024 Editions, Section 9.3 (*"Air for Combustion and Ventilation"*).
- **Verified Numerical Criteria (Analytical Summary):**
  1. **Indoor Volume Threshold (§304.5.1 / §304.5.2):** Relying solely on indoor room air requires at least $50\text{ ft}^3$ of unobstructed room volume per $1,000\text{ Btu/h}$ of aggregate appliance heat input, and is disallowed outright in tight structures whose known infiltration rate is below $0.40\text{ ACH}$ (where §304.5.2 scales required volume inversely with $\text{ACH}$).
  2. **Outdoor Permanent Opening Net Free Area (§304.6.1 / §304.6.2):**
     - *Two permanent openings (within $12\text{ in}$ of top and bottom of enclosure):* minimum net free area (NFA) of $1\text{ in}^2$ per $4,000\text{ Btu/h}$ each when communicating directly outdoors or via vertical ducts; $1\text{ in}^2$ per $2,000\text{ Btu/h}$ each when routed through horizontal ducts.
     - *Single permanent upper opening (where appliance clearances permit):* minimum NFA of $1\text{ in}^2$ per $3,000\text{ Btu/h}$ (and no less than the combined cross-sectional area of all vent connectors).
  3. **Louver / Screen Free-Area Multipliers (§304.10):** Where manufacturer free-area certification is absent, metal louvers are credited at $75\%$ free area ($A_{\text{gross}} = \text{NFA}/0.75$), wood louvers at $25\%$ free area ($A_{\text{gross}} = \text{NFA}/0.25$), and protective mesh screens must be $\ge 1/4\text{ in}$. Motorized dampers/louvers must prove open before burner ignition.
- **Evidence Direction on `HV1`:**
  - **For (listed low-pressure `<= 0.5 psig` gas appliances inside IFGC-regulated enclosed rooms):** Shows that an enclosed $3,600\text{ ft}^3$ ($20\times 20\times 9\text{ ft}$) garage/studio housing a listed low-pressure gas appliance (`gas_soda_14` at $191,658\text{ Btu/h} \implies 9,583\text{ ft}^3$; `foundry_glass_16` at $269,525\text{ Btu/h} \implies 13,476\text{ ft}^3$) falls $2.7\times\text{–}3.7\times$ below §304.5.1's draft-hood-calibrated room-volume rule and requires outdoor makeup openings.
  - **Against (specialized potter kilns outside IFGC scope — see `[R-38]` & `[R-40]`):** IFGC §304 **does not apply** to electric kilns (`UL 499`), solid-fuel wood/coal/peat kilns, open-pavilion outdoor kilns, or industrial/process gas kilns operating under **NFPA 86** / high-pressure (`1–10 psig`) atmospheric Venturi burners (`IFGC §101.2.4` / `NFPA 54 §1.1.1.2`), which have no residential Category I draft hood and require $\sim 10\text{ scf}$ stoichiometric air per $1,000\text{ Btu}$ (`~0.18–0.21 SCFM / kBtu/h` with excess air) rather than IFGC's draft-hood-inflated $50\text{ ft}^3/\text{kBtu/h}$.

### `[R-25]` International Mechanical Code (IMC, 2021/2024) §501.4 & ANSI/RESNET/ICC 380 / BPI-1200 Depressurization Limits
- **Full Citations:**
  - International Code Council (ICC). *International Mechanical Code (IMC)*, 2021 / 2024 Editions, Section 501.4 (*"Pressure Equalization"*) and Chapter 7 (*"Combustion Air"*).
  - Building Performance Institute (BPI). *ANSI/BPI-1200-S-2017: Standard Practice for Basic Analysis of Buildings*, Table 1 (*Combustion Appliance Zone Worst-Case Depressurization Limits*: $-2\text{ to }-5\text{ Pa}$ for natural-draft atmospheric water heaters/furnaces).
  - ASHRAE. *ASHRAE Handbook — HVAC Systems and Equipment* (2020/2024), Chapter 35 (*"Chimneys, Venting Systems, and Fireplace Systems"*), and ACGIH *Industrial Ventilation: A Manual of Recommended Practice for Design*, 30th/31st Ed., Ch. 10 (*Replacement / Make-Up Air*).
- **Verified Numerical Criteria:**
  - IMC §501.4 requires mechanical exhaust systems to be balanced by passive or mechanical makeup air whenever exhaust exceeds supply.
  - Atmospheric/natural-draft domestic water heaters and furnaces experience flue spillage and backdrafting at room depressurization magnitudes of $-3\text{ to }-5\text{ Pa}$ ($-0.012\text{ to }-0.020\text{ inWC}$). Drawing `380 CFM` (`eductor_dry_fan`) or `500–3,000 CFM` (`include_plume_diluter`) from an enclosed room rapidly depressurizes the envelope. **Scope caveat (`[R-39]`, `[R-40]`):** ANSI/BPI-1200 applies strictly to single-family residential living envelopes containing domestic natural-draft heating/water-heating appliances—not detached kiln sheds or dedicated industrial art studios, where kiln pressure is governed by firebox/flue draft physics (including intentional `+0.01 to +0.03 inWC` upper-chamber pressure during Cone 10 reduction).

---

## 2. Fan Rating Definitions, System Effect, Low-$N_s$ Turbomachinery, and Silencers (`HV2`, `HV7`, `NV1`, `NV2`)

### `[R-26]` ANSI/AMCA Standard 210-16 / ASHRAE Standard 51-16
- **Full Citation:** Air Movement and Control Association International & ASHRAE. *ANSI/AMCA Standard 210-16 / ASHRAE 51-16: Laboratory Methods of Testing Fans for Certified Aerodynamic Performance Rating*, Arlington Heights, IL (2016).
- **Verified Equations:**
  - Fan Total Pressure: $P_t = P_{t2} - P_{t1} = (P_{s2} + P_{v2}) - (P_{s1} + P_{v1})$.
  - Fan Velocity Pressure: $P_v = P_{v2}$ (evaluated at fan discharge area $A_2$).
  - Fan Static Pressure:
    $$P_s = P_t - P_{v2} = P_{s2} - P_{t1} = P_{s2} - P_{s1} - P_{v1}$$
- **Evidence Direction on `HV2`:**
  - **Against adding open-stack exit $P_{v,\text{exit}}$ to $P_s$:** When a uniform-area discharge duct ($A_{\text{stack}} = A_2$) vents freely to atmosphere ($P_{s,\text{exit}} = 0$), $P_{t2} = \Delta P_{\text{out,fric}} + P_{v2} \implies P_{s2} = \Delta P_{\text{out,fric}}$. Adding $P_{v,\text{exit}}$ to $P_s$ double-counts leaving velocity pressure already subtracted in ANSI/AMCA 210's definition of $P_s$. Only static-pressure regain/loss from area changes $(P_{v,\text{exit}} - P_{v2}) + \Delta P_{\text{transition}}$ enters $P_{s2}$.

### `[R-27]` AMCA Publication 201-02 (R2011) — *Fans and Systems*
- **Full Citation:** Air Movement and Control Association International. *AMCA Publication 201-02 (R2011): Fans and Systems*, Arlington Heights, IL.
- **Verified Criteria:**
  - **100% Effective Outlet Duct Length ($L_{\text{eff}}$):** Requires $2.5\,D_e$ of straight unobstructed duct downstream of the fan outlet for outlet velocities $V_o \le 2,500\text{ FPM}$ ($12.7\text{ m/s}$), increasing by $+1.0\,D_e$ per additional $1,000\text{ FPM}$ above $2,500\text{ FPM}$:
    $$\frac{L_{\text{eff}}}{D_e} = \begin{cases} 2.5, & V_o \le 2,500\text{ FPM} \\ 2.5 + \dfrac{V_o - 2,500}{1,000}, & V_o > 2,500\text{ FPM} \end{cases}$$
  - **Inlet Swirl & Close-Coupled Elbows:** Non-uniform inlet axial velocity or pre-swirl from an unvaned $90^\circ$ elbow within $< 2.5\text{–}3\,D_i$ of the fan inlet eye degrades fan pressure-flow curves via AMCA 201 System Effect Curves (`0.8–2.4` inlet velocity heads depending on $R/D$ and straight collar length).
- **Evidence Direction on `HV2`:**
  - **Against large `7"–8"` stack friction significance:** At `255.4 ACFM` in a `7.0"` stack ($956\text{ FPM}$, $P_v = 0.038\text{ inWC}$), `12 ft` of CPVC/FRP stack friction is `0.017 inWC` (`0.08%` of `21.94 inWC`).
  - **For narrow pressure-blower scroll outlet transitions:** Real `3500 RPM` pressure blowers (`[R-29]`) discharge through `4"–5"` outlets ($V_o = 2,927\text{ FPM}$ at `4"`, $P_{v2} = 0.35\text{ inWC}$, $L_{\text{eff}} = 2.93 D = 11.7\text{"}$), so abrupt expansion or an immediate elbow/tee at the scroll cutoff incurs `0.3–0.6+ inWC` loss unless a gradual $\le 15^\circ$ diffuser or $\ge 2.5\text{–}3\,D$ straight collar is fitted.

### `[R-28]` Fantech `LD` Series Circular Duct Silencer Submittal & ASHRAE *HVAC Applications* Ch. 49 (`HV2`, `NV2`)
- **Full Citations:**
  - Fantech (Systemair Group). *LD Series Circular Duct Silencers (`LD 4` through `LD 16`) Technical Submittal* (`2"` mineral-wool acoustic insulation behind perforated galvanized steel straight-through liner).
  - ASHRAE. *ASHRAE Handbook — HVAC Applications* (2019/2023), Chapter 49 (*"Noise and Vibration Control"*), §"Duct Silencers" (film-lined / bagged media and packless silencers for wet, corrosive, or particulate-laden airstreams; $< 500\text{ FPM}$ enclosure louver/labyrinth face velocity to avoid regenerated air noise).
- **Verified Data & Evidence Direction:**
  - **Against `HV2` `0.25–0.50 inWC` silencer $\Delta P$ claim:** Unpodded straight-through circular silencers (`LD 6`, `LD 8`) maintain full duct cross-section; at `732–956 FPM` (`wood_salt_24`), static pressure loss is **`0.008–0.013 inWC`** (`2–3.3 Pa`), refuting the `0.25–0.50 inWC` podded-splitter estimate by `20×–40×`.
  - **Establishes New Defect `NV2` (`pkg/studio/cots.go:708-717`):** `cots.go:712-713` specifies `"Galvanized/FRP Outer Shell, Moisture-Resistant Acoustic Baffle"` from `"Fantech"`. Exposed perforated galvanized steel corrodes rapidly in wet `HCl` condensate (`Zn + 2HCl -> ZnCl2 + H2`, the same failure mode eliminated in `C12` on the plume diluter tee), and unbagged mineral wool saturates with condensing `183.9°F` brine, collapsing insertion loss (`LD 8`: `16 dB @ 500 Hz`, `21 dB @ 1 kHz`, `23 dB @ 2 kHz` dry). Wet acid scrubbers require **PVDF/Tedlar film-bagged FRP/CPVC/316L silencers** or **packless reactive silencers**.

### `[R-29]` The New York Blower Company — *Bulletin 451 (Pressure Blowers)* & *Bulletin 589 (FRP Pressure Blowers & FRP Radial Fume Exhausters)* (`HV7`, `NV1`)
- **Full Citations:**
  - The New York Blower Company (nyb). *Engineering Bulletin 451: Pressure Blowers* (`3500 RPM` direct/belt-drive, Sizes `1904` through `2608`; dual-taper cast aluminum wheels rated to `200°F`, welded steel / stainless straight-radial wheels rated to `300°F` standard / `600°F` heat-fan construction).
  - The New York Blower Company (nyb). *Engineering Bulletin 589: FRP Radial Fume Exhausters (`RFE`, up to `7,500 CFM` and `14" WG`) & FRP Pressure Blowers (`FPB-18`, `FPB-22`, `FPB-28`, one-piece vinyl-ester radial wheels, `18"–28"` wheel diameters, up to `5,000 CFM`, `36" WG`, and `250°F` / `120°C`)*.
  - Hartzell Air Movement. *Series 41 FRP Backward-Curved Centrifugal Fans* (`12"–60"` RTM vinyl-ester wheels, up to `30" WG` industrial / `12" WG` Series `41P` packaged).
- **Verified Catalog Benchmarks:**
  - **Wheel Diameter Confirmation:** Reaching `34.6" WG` (`inWC`) AMCA standard-air static pressure at `3500 RPM` requires `22"–28"` impellers (`Bulletin 451` Sizes `2204`/`2404`; `Bulletin 589` `FPB-22`/`FPB-28`), confirming that `blower.go:203`'s `0.650 m` (`25.6"`) diameter is physically required by tip speed ($u_{\text{tip}} \approx 120\text{ m/s}$), **while** standard *FRP Radial Fume Exhausters* (`RFE`, `14" WG` cap) cannot reach `34.6" WG` (must specify **`FRP Pressure Blower` `FPB`** or alloy pressure blower!).
  - **Shaft BHP & Efficiency Refutation (`NV1`):** In Bulletin 451 at `3500 RPM`, `Type 1904` delivering `340 CFM @ 28" WG` (`1.50 AHP`) already requires **`~3.0 BHP`** ($\eta_s \approx 50\%$ on dual-taper aluminum, and Bulletin 451 notes straight-radial steel/316L wheels run **up to 10 percentage points lower efficiency**, i.e. **`~38–42%`**), while `Type 2204` / `2404` reference curves draw `3.0–7.8 BHP`. `blower.go:12`'s fixed `62%` efficiency (`1.51 BHP` hot $\to$ `2.0 HP` motor) underpredicts real `270 ACFM @ 34.6" WG` 316L/FRP radial pressure-blower shaft power (`~2.1–2.5 BHP` hot / `3.1–3.7 BHP` cold $\implies$ **`3.0 HP`–`5.0 HP` motor**).

### `[R-36]` Balje (1981) *Turbomachines* & Daily & Nece (1960) Enclosed Rotating-Disk Friction (`HV7`, `NV1`)
- **Full Citations:**
  - Balje, O. E. (1981). *Turbomachines: A Guide to Design, Selection, and Theory*. John Wiley & Sons, New York, Ch. 4 & Ch. 6 (Cordier $N_s$–$D_s$ diagrams, pressure coefficient $\psi$, and low-specific-speed parasitic disk-friction degradation).
  - Daily, James W., and Ronald E. Nece (1960). *"Chamber Dimension Effects on Induced Flow and Frictional Resistance of Enclosed Rotating Disks."* *Journal of Basic Engineering (Trans. ASME, Series D)*, Vol. 82, No. 1, pp. 217–232. DOI: `10.1115/1.3662532`.
- **Verified Equations & Quantitative Evaluation on `wood_salt_24`:**
  - **Pressure Coefficient Conventions:** `blower.go:14, 195` defines $\psi_q = \Delta P / (\frac{1}{2}\rho u_{\text{tip}}^2) = 1.00$, corresponding to $\psi_{\text{Euler}} = \Delta P / (\rho u_{\text{tip}}^2) = 0.50$.
  - **Specific Speed & Specific Diameter at `wood_salt_24` (`270 ACFM`, `34.6" WG` std, `3518 RPM`, $D = 0.650\text{ m}$):**
    $$N_{s,\text{US}} = \frac{N\sqrt{Q_{\text{CFM}}}}{\Delta P_{\text{inWC}}^{3/4}} = 4,052, \qquad \omega_s = \frac{\omega\sqrt{Q}}{(\Delta P/\rho)^{3/4}} = 0.168, \qquad D_s = \frac{D(\Delta P/\rho)^{1/4}}{\sqrt{Q}} = 16.78, \qquad \phi = \frac{4Q}{\pi D^2 u_{\text{tip}}} = 0.00321$$
    Notice $\phi = 0.00321$ is **$43.6\times$ smaller** than `blowerFlowCoeffPhi = 0.14` (`blower.go:15`) because line 203 scales `wheelDiam` up from `0.098 m` to `0.650 m` to satisfy `rpm <= 3550` without adjusting `blowerStaticEfficiency = 0.62`.
  - **Daily & Nece (1960) Regime IV Turbulent Separated-Boundary-Layer Disk Friction ($Re_R = \rho \omega R^2 / \mu = 1.843 \times 10^6$, axial gap ratio $G = s/R \approx 0.08$):**
    $$C_M = 0.102\,G^{0.1}\,Re_R^{-0.2} = 0.00442, \qquad P_{\text{df,2-face}} = \frac{1}{2} C_M \rho \omega^3 R^5 = 304\text{ W}\;(0.41\text{ HP hot} \,/\, 0.61\text{ HP cold})$$
    Accounting for the shrouded radial impeller's external hub + front-shroud surfaces and off-BEP recirculation ($\sim 1.75\times$ smooth flat disk $= 532\text{ W} = 0.71\text{ HP}$ hot) alongside $696.5\text{ W}$ ($0.934\text{ HP}$) ideal air work yields $\eta_s \approx \mathbf{38\%\text{–}45\%}$ (`2.08–2.46 BHP` hot, `3.11–3.69 BHP` cold), matching NYB Bulletin 451 (`[R-29]`).

---

## 3. Exhaust Stack Rain Entry, Downwash, and Wet-Stack Liquid Stripping (`HV3`)

### `[R-30]` ACGIH *Industrial Ventilation* (`VS-99-01`), ASHRAE *HVAC Applications* Ch. 46, & Briggs (1973) / EPA AERMOD Stack-Tip Downwash
- **Full Citations:**
  - American Conference of Governmental Industrial Hygienists (ACGIH). *Industrial Ventilation: A Manual of Recommended Practice for Design*, 30th/31st Ed., Chapter 5 & Design Plate **VS-99-01** (*Vertical Discharge Stacks — No-Loss Stackhead & Drain*).
  - ASHRAE. *ASHRAE Handbook — HVAC Applications* (2019/2023), Chapter 46 (*"Building Air Intake and Exhaust Design"*).
  - Briggs, Gary A. (1973). *Diffusion Estimation for Small Emissions*. NOAA Atmospheric Turbulence and Diffusion Laboratory Contribution File No. **ATDL-106**, Oak Ridge, TN; codified in U.S. EPA *AERMOD Model Formulation and Evaluation* (**EPA-454/B-23-008**):
    $$h_s' = h_s + 2 D_s \left(\frac{w_0}{U_H} - 1.5\right) \quad \text{for } w_0 < 1.5\,U_H$$
- **Verified Findings:**
  - Inverted conical rain caps deflect toxic/corrosive gases (`HCl`, `SO2`, `CO`) downward and zero out vertical momentum plume rise; both ACGIH and ASHRAE prohibit them on hazardous exhaust.
  - Stack-tip downwash begins when $w_0 / U_H < 1.5$, pulling the plume down up to $3\,D_s$ into the leeward stack wake. On `wood_salt_24` ($D_s = 7.0\text{"}$, $w_0 = 4.85\text{ m/s} = 956\text{ FPM}$), $\Delta h_d = 0$ at $5\text{ mph}$ ($2.24\text{ m/s}$, $w_0/U_H = 2.17$) and $\Delta h_d = -0.48\text{ ft}$ at $10\text{ mph}$ ($4.47\text{ m/s}$).

### `[R-31]` Gunn, R., & Kinzer, G. D. (1949) — Terminal Fall Velocity of Raindrops
- **Full Citation:** Gunn, Ross, and Gilbert D. Kinzer (1949). *"The Terminal Velocity of Fall for Water Droplets in Stagnant Air."* *Journal of Meteorology*, Vol. 6, No. 4, pp. 243–248. DOI: `10.1175/1520-0469(1949)006<0243:TTVOFF>2.0.CO;2`.
- **Verified Data:** Measured stagnant-air terminal fall velocity at $20\text{ °C}$, $101.3\text{ kPa}$ rises from $4.03\text{ m/s}$ ($793\text{ FPM}$) for $1.0\text{ mm}$ drops and $6.49\text{ m/s}$ ($1,278\text{ FPM}$) for $2.0\text{ mm}$ drops to **$9.17\text{ m/s}$ ($1,805\text{ FPM}$)** at the $5.8\text{ mm}$ aerodynamic breakup ceiling. Consequently, open stacks operating above $2,000\text{–}2,500\text{ FPM}$ eject all rain while running, whereas `kilnscrub`'s bare `331–973 FPM` stacks admit rain and require the bottom stack drain loop (`guide.go:288`) or an ACGIH `VS-99-01` offset concentric rain sleeve.

### `[R-32]` EPRI Report `TR-107099` (1996) — *Wet Stacks Design Guide* (`HV3` Adversarial Counter-Source)
- **Full Citation:** Rosenberg, H. S., G. H. Koch, G. Betenson, and R. E. Moser (1996). *Wet Stacks Design Guide*. Electric Power Research Institute Report **EPRI TR-107099**, Palo Alto, CA (and EPRI/CICIND Wet Stack Design Guidelines).
- **Verified Physical Limit (Against Unconditional `3,000 FPM` Nozzle on Saturated Stacks):**
  - Unlike dry laboratory fume stacks (`ANSI/ASSP Z9.5`, `3,000 FPM`), an unheated stack downstream of a wet scrubber handles $100\%$ saturated vapor (`183.9°F` dew point) that continuously condenses onto cooler stack walls.
  - EPRI `TR-107099` demonstrates that accelerating saturated flue gas above critical wall-film shear stripping thresholds ($\sim 40\text{–}50\text{ ft/s} = 2,400\text{–}3,000\text{ FPM}$ in smooth vertical FRP liners, and lower across abrupt contractions/cones without an upstream annular liquid collector ring/scupper) tears condensed acidic droplets off the wall and causes **"stack spitting / stack liquid discharge (SLD)"**.
  - **Adversarial Consequence:** Shrinking `wood_salt_24`'s bare `7.0"` wet stack tip to a `3.95"` `3,000 FPM` cone without dry dilution air or an internal liquid-collection ring induces acidic droplet spitting (plus $+0.39\text{ inWC}$ backpressure). High-velocity (`~3,400 FPM`) exit cones belong strictly on the **air-diluted** plume-diluter assembly (`include_plume_diluter`), while undiluted wet stacks should remain low-velocity (`800–1,500 FPM`) uncapped vertical pipes with bottom condensate drains (or an ACGIH concentric rain collar).

---

## 4. High-Temperature Bypass Dampers, Metallurgy, and NFPA 211 / ASHRAE Ch. 35 Chimneys (`HV4`, `HV5`, `NV3`)

### `[R-33]` Belimo `NFB24-SR-S` Datasheet, Greenheck/Ruskin High-Temp Damper Specs, ASME 316L Limits, Santoleri et al. (2000), & ASHRAE Ch. 35 Chimney Draft (`HV4`, `NV3`)
- **Full Citations:**
  - Belimo Aircontrols (USA), Inc. *NFB24-SR-S Technical Data Sheet* (`90 in-lb` / `10 Nm` spring-return fail-safe actuator with `2× SPDT` auxiliary switches: ambient operating temperature **`-22°F to +122°F` [`-30°C to +50°C`]**, spring-return time `< 20 s` @ `-4...122°F`, `< 60 s` @ `-22°F`).
  - Greenheck Fan Corp. *Heavy-Duty Industrial Control Dampers (`HCD` / `HB` High-Temperature Options)* & Ruskin Co. *`CDRI95` High-Temperature Industrial Damper Specifications* (outboard standoff ball bearings / self-lubricating carbon-graphite sleeve bearings, double-gland stuffing boxes, and extended thermal actuator standoffs up to **`1,000°F` [`538°C`]** max metal-damper rating).
  - ASME. *Boiler and Pressure Vessel Code, Section II, Part D (Properties)* & ASM International *Metals Handbook* (Type 316L `UNS S31603`: continuous air oxidation/scaling ceiling **`1,600–1,650°F` [`870–899°C`]**, ASME pressure-code temperature cap `850°F` [`1,500°F` for Type 316/316H], melting range `2,500–2,550°F` [`1,375–1,400°C`]).
  - Santoleri, Joseph J., Joseph Reynolds, and Louis Theodore (2000). *Introduction to Hazardous Waste Incineration*, 2nd Ed., Wiley-Interscience, Ch. 9 (*Quench / Wet Scrubbers*) & Ch. 11 (*Emergency Vent / Abort Stack Cap Dampers & Interlocks*).
  - ASHRAE. *ASHRAE Handbook — HVAC Systems and Equipment* (2020/2024), Chapter 35 (*"Chimneys, Venting Systems, and Fireplace Systems"*), Theoretical Draft Equation:
    $$\Delta p_{\text{theo}}\;[\text{inWC}] = 0.2554 \, B_{\text{inHg}} \, H_{\text{ft}} \left(\frac{1}{T_{o,^\circ\text{R}}} - \frac{1}{T_{m,^\circ\text{R}}}\right), \qquad \Delta p_{\text{theo}}\;[\text{Pa}] = 0.03413 \, P_{\text{Pa}} \, H_{\text{m}} \left(\frac{1}{T_{o,\text{K}}} - \frac{1}{T_{m,\text{K}}}\right)$$
  - NFPA. *NFPA 211: Standard for Chimneys, Fireplaces, Vents, and Solid Fuel-Burning Appliances* (High-heat appliance refractory chimneys, `36 in` unreduced clearance to combustibles, and `3 ft` roof penetration / `2 ft` above any building portion within `10 ft` termination rule).
- **Verified Quantitative Findings:**
  1. **Belimo Thermal Isolation:** Direct mounting on a hot flue breaches `122°F`; 1D fin conduction on a `1/2"` 316L shaft exiting a `1,400°F` wall requires $\ge 12\text{"}$ ventilated standoff + heat slinger to drop shaft temperature to `100–108°F` (`<= 122°F` at `95°F` ambient).
  2. **New Defect `NV3` (`2,400°F` Blade Creep/Seizure at `cots.go:796, 809, 837`):** Even with a `12"` actuator standoff, a `$419` 316L butterfly damper blade sitting directly in a `2,400°F` kiln exit tee exceeds commercial high-temp metal damper ratings (`1,000°F`) by `1,400°F` and exceeds 316L's `1,650°F` scaling/creep limit by `750°F`. Validated `2,400°F` abort architectures (`Santoleri et al. 2000`) use a **hinged refractory-faced top-of-bypass-stack cap damper** (actuated at the cool top of the dead-leg vertical abort stack) paired with a **cold-end (`<= 200°F`) Stage 3/4 isolation damper** (or a **refractory/SiC slab guillotine slide gate**).
  3. **Bypass Chimney Diameter vs. Height (`wood_salt_24` at `95°F` ambient, `-0.050 inWC` net kiln draft):** A `7.0"` ID bypass stack needs **$19.5\text{–}21.5\text{ ft}$** of height to overcome `0.10–0.12 inWC` entry/tee velocity losses at peak firing (`1,400–1,800°F` mean gas temp), whereas stepping up to a **`10.0"` clear-ID** high-heat refractory bypass chimney (**never** residential UL 103 `"Class A"` `1,000°F` chimney pipe — see `[R-41]`, `NV4`) cuts required height to **`8.0–12.0 ft`** across `600–1,800°F` trips (governed in practice by NFPA 211's `3-2-10` roofline clearance).

### `[R-34]` ASHRAE *Fundamentals* Ch. 21 (*Duct Design*) & Moody (1944) — Refractory Roughness vs. Bore Choking (`HV5`)
- **Full Citations:**
  - ASHRAE. *ASHRAE Handbook — Fundamentals* (2021), Chapter 21 (*"Duct Design"*), Absolute Roughness Categories (brick / rough concrete / castable refractory $\varepsilon \approx 1.0\text{–}5.0\text{ mm}$ vs. commercial steel `0.045–0.15 mm`).
  - Moody, Lewis F. (1944). *"Friction Factors for Pipe Flow."* *Transactions of the ASME*, Vol. 66, No. 8, pp. 671–684.
- **Verified Arithmetic (`wood_salt_24`, $L = 3.0\text{ m}$, $K_{\text{minor}} = 2.5$):**
  - **Against roughness significance:** Raising $\varepsilon$ from `0.15 mm` (`blower.go:19`) to `3.0 mm` at `7.0"` clear ID shifts `DuctInWC` from `0.166` to `0.181 inWC` (`+0.015 inWC` = `0.07%` of `21.94 inWC`).
  - **For clear-ID specification:** Lining `2.5"` IFB (`scrubber.go:377`) inside a `7.0"` nominal shell leaves a `2.0"` clear bore, blowing $\Delta P_{\text{duct}}$ up **`347×`** (`0.166 -> 57.6 inWC`). `DuctDiameter` must be explicitly labeled **clear refractory ID** (`OD = ID + 5.0"`).

---

## 5. Freeze Protection and Enclosed-Motor Thermal Dissipation (`HV6`, `HV7`)

### `[R-35]` Watts `Series LF009` ASSE 1013 Datasheet, IPC §608.15.2 / §608.14.2, & Spears Schedule 80 CPVC Manual (`HV6`)
- **Full Citations:**
  - Watts Water Technologies. *Series LF009 / 009 Reduced Pressure Zone Assemblies Engineering Datasheet `ES-LF009`* (Certified to **ASSE 1013 / AWWA C511**: working water temperature range **`33°F to 180°F` [`0.5°C to 82°C`]**).
  - International Code Council (ICC). *International Plumbing Code (IPC)*, 2021 / 2024 Editions, Section 608.15.2 (formerly §608.14.2, *Protection of Backflow Preventers* in freezing environments; **ASSE 1060** outdoor heated enclosures or union removal/indoors).
  - Spears Manufacturing Company. *CPVC Schedule 80 Pipe & Fittings Engineering and Installation Guide* (sub-freezing impact embrittlement and $\sim 9\%$ volumetric water-to-ice expansion rupture of rigid thermoplastic piping/valves below `32°F` [`0°C`]).
- **Evidence Direction on `HV6`:** Confirms freeze-rupture hazard below `32°F` (`33°F` Watts `LF009` floor, already breached by `coop_wood_48` at `30°F` and slider range down to `0°F`) on cold makeup lines (`P1`) and idle stagnant piping (`140–184°F` active sump brine does not freeze mid-firing). **Scope boundary (`[R-42]`):** Do **not** impose permanent municipal `ASSE 1060` heated outdoor RPZ vaults on intermittent hose-fed studio scrubbers; an overhead **ASME A112.1.2 unobstructed vertical Air Gap** into the vented sump/break tank + post-firing hose disconnection and low-point gravity drain valves eliminates all freeze-sensitive mechanical RPZ diaphragms at `$0` enclosure cost.

### `[R-37]` NEMA Standards Publication `MG 1-2021` — Part 30 & Table 12-12 (`HV7`)
- **Full Citation:** National Electrical Manufacturers Association (NEMA). *ANSI/NEMA MG 1-2021: Motors and Generators*, Part 12, **Table 12-12** (*Full-Load Efficiencies for 60 Hz NEMA Premium® Enclosed Electric Motors*: `2 HP` 2-pole TEFC nominal efficiency **`86.5%`**, `3 HP` 2-pole TEFC **`88.5%`**, `40°C / 104°F` max ambient rating) and **Part 30** (*Application Considerations for Constant Speed Motors Used on a Sinusoidal Bus with Harmonic Content and General Purpose Motors Used with Adjustable-Voltage or Adjustable-Frequency Controls*).
- **Evidence Direction on `HV7`:**
  - **Against low-Hz VFD overheating on centrifugal fans:** Under variable-torque affinity scaling ($T \propto f^2, P \propto f^3$), motor current and $I^2 R$ heating fall rapidly during VFD turndown (`15–45 Hz`), so standard TEFC motors do not overheat from VFD turndown on fan duty.
  - **For 60 Hz full-load acoustic-box ventilation sizing:** At `85%` of `2.0–3.0 HP` full load inside the `2"` Rockwool enclosure (`plan.go:941, 1782`), motor electrical + PWM harmonic losses (`214–267 W`), combined with `~240 W` casing heat if the `183.9°F` scroll is enclosed, require **`38–56 CFM`** (motor-only enclosure) or **`80–107 CFM`** (scroll + motor enclosed, requiring **`>= 23–31 in²`** Z-labyrinth free cross-section at `<= 500 FPM` per `[R-28]`) to hold internal temperature rise $\Delta T \le 15\text{–}18\text{ °F}$.

---

## 6. Statutory Building-Code Scope Exemptions vs. Specialized Ceramic-Kiln & Wet-Scrubber Engineering (`HV1`, `HV3`, `HV4`, `HV6`, `NV3`, `NV4`)

### `[R-38]` IFGC §101.2.4, NFPA 54 / ANSI Z223.1 §1.1.1.2, NFPA 86 §1.1, UL 499, & *North American Combustion Handbook* (`HV1` Scope Exclusion)
- **Full Citations:**
  - International Code Council (ICC). *International Fuel Gas Code (IFGC)*, Section 101.2 & 101.2.4 (*Scope & Systems/Equipment Exempt from IFGC* — excluding non-gas appliances and industrial/process furnaces and kilns governed by specialized standards).
  - National Fire Protection Association. *NFPA 54 / ANSI Z223.1: National Fuel Gas Code*, Section 1.1.1.1 & 1.1.1.2 (*Non-Applicability / Industrial Process Equipment Excluded*).
  - National Fire Protection Association. *NFPA 86: Standard for Ovens and Furnaces*, Section 1.1 (*Scope — Class A, B, C, and D industrial/commercial thermal processing ovens, furnaces, and kilns*) & Chapter 5/6 (*Ventilation and Combustion Air*).
  - Underwriters Laboratories. *ANSI/UL 499: Standard for Electric Heating Appliances* (governing electric ceramic hobby/studio kilns — zero fuel combustion).
  - Reed, Richard J. / North American Manufacturing Co. (1986/1997). *North American Combustion Handbook, Vol. I: Combustion, Fuels, Stoichiometry, Heat Transfer, Fluid Flow*, 3rd Ed., Cleveland, OH (stoichiometric air demand of natural gas and propane $\approx 9.5\text{–}10.0\text{ scf}$ air per $1,000\text{ Btu}$ gross heat release, or $0.16\text{–}0.17\text{ SCFM}$ per $1,000\text{ Btu/h}$; $0.18\text{–}0.21\text{ SCFM}$ per $1,000\text{ Btu/h}$ at $10\%\text{–}25\%$ excess air).
- **Verified Scope Boundaries & Physics:**
  1. **Three Preset Classes Outside IFGC/NFPA 54 Entirely:**
     - *Electric kilns (`electric_raku_6`, `UL 499`):* Zero fuel combustion; applying fuel-gas room-volume or louver rules is a category error.
     - *Solid-fuel wood, coal, and peat kilns (`wood_salt_24`, `coop_wood_48`, `bourry_wood_20`, `portable_wood_6`):* Non-gaseous solid fuels are excluded by IFGC §101.2 and NFPA 54 §1.1.1.1.
     - *Unlisted high-pressure Venturi & NFPA 86 process gas kilns:* Unlisted studio/industrial ceramic kilns operating high-pressure gas manifolds (`1–10 psig`, `[R-40]`) or designed as Class A/B thermal processing kilns under **NFPA 86** fall outside domestic low-pressure (`<= 0.5 psig` / `14" WC`) IFGC appliance assumptions.
  2. **Why Residential IFGC §304.5.1 Over-Prescribes Air by $1.6\times\text{–}2.0\times$:** IFGC's $50\text{ ft}^3$ per $1,000\text{ Btu/h}$ rule ($0.333\text{ SCFM/kBtu/h}$ at $0.40\text{ ACH}$) includes $\sim 100\%$ extra room **dilution air** drawn through the open draft hood of a residential Category I water heater or furnace. A direct-connected downdraft ceramic kiln scrubber has **no draft hood**; its true air consumption is strictly burner stoichiometric + excess air (`39.7 SCFM` on `gas_soda_14` at `191.7 kBtu/h` = `0.207 SCFM/kBtu/h`, already computed in `scrubber.go:173`) plus any indoor-intake auxiliary fan flow.

### `[R-39]` ANSI/BPI-1200-S-2017 §1.3 — Residential Single-Family Home Audit Scope (`HV1` Scope Exclusion)
- **Full Citation:** Building Performance Institute (BPI). *ANSI/BPI-1200-S-2017: Standard Practice for Basic Analysis of Buildings*, Section 1.1 & Section 1.3 (*Scope — Existing Detached Single-Family Dwellings and Townhouses with Independent Residential Mechanical Systems*).
- **Verified Scope Boundary:** ANSI/BPI-1200 is a residential home-weatherization diagnostic standard created to prevent bathroom fans, range hoods, and clothes dryers from backdrafting a domestic natural-draft water heater or furnace inside a dwelling's Combustion Appliance Zone (CAZ). It does **not** govern detached kiln sheds, outdoor pavilions, or commercial/industrial pottery studios; `-3 to -5 Pa` CAZ spillage limits apply **only** when a potter locates a kiln or indoor-intake fan inside a residential garage or basement sharing air with a domestic draft-hood water heater or furnace.

### `[R-40]` Specialized Ceramic Kiln Engineering — Olsen (*The Kiln Book*), Rhodes (*Kilns*), Ward Burner Systems, & Saint-Gobain *Advancer®* Silicon Carbide (`HV1`, `HV4`, `NV3`)
- **Full Citations:**
  - Olsen, Frederick L. (2001/2011). *The Kiln Book: Materials, Specifications & Construction*, 3rd/4th Ed., Krause Publications / American Ceramic Society (Cone 10 downdraft/crossdraft flue & chimney sizing, reduction firing damper throttling, and silicon carbide slide damper slabs).
  - Rhodes, Daniel (1968/1981). *Kilns: Design, Construction, and Operation*, Chilton Book Co., Philadelphia (high-heat firebrick flues, slotted guillotine refractory dampers, and reduction atmosphere pressure distribution).
  - Ward Burner Systems / Gas Appliance Co. (GACO). *MR-100 & MR-750 Atmospheric Venturi Kiln Burner Technical Specifications* (low-pressure `7" WC` NG / `11" WC` LP or high-pressure `1–10 psig` orifice jets aspirating primary air at the external Venturi bell; secondary air drawn passively around the burner port by kiln draft).
  - Saint-Gobain Performance Ceramics & Refractories. *Advancer® / Cryston® Nitride-Bonded Silicon Carbide (`NBSiC`) Technical Data Sheet* (maximum continuous service temperature **`1,450°C` / `2,642°F` [Cone 16]**, high hot modulus of rupture without creep/sag in Cone 10–12 reduction and salt/soda vapor atmospheres).
- **Verified Potter-Specific Engineering Principles:**
  1. **Intentional Cone 10 Reduction Backpressure:** Unlike residential HVAC furnaces (which require continuous negative overfire draft), Cone 10 reduction potters deliberately push the flue damper inward to build slight positive pressure (`+0.01 to +0.03 inWC`) in the upper kiln crown/spyholes—forcing oxygen-starved `CO`/`H2` gases evenly around the ware and preventing parasitic air in-leakage—while maintaining slight negative suction (`-0.02 to -0.06 inWC`) only at the exit flue throat.
  2. **Ceramic Guillotine Damper Slabs vs. HVAC Sheet-Metal Butterfly Dampers (`NV3`):** Ceramic kilns never install commercial HVAC sheet-metal butterfly blades or `122°F` duct actuators (`cots.go:796, 809, 837`) inside `2,300–2,400°F` flues. Proven potter hardware uses either a **nitride/oxide-bonded Silicon Carbide (`SiC`, `2,642°F` rating) or mullite refractory guillotine slide slab** moving through a slotted brick channel (actuated/latched via an external `>= 12"` cool linkage) or a **top-of-refractory-bypass-stack hinged refractory dump cap** (`[R-33]`).

### `[R-41]` UL 103 / UL 103HT ("Class A" Residential Chimney `1,000°F` Limit) vs. UL 959 (`1,800°F`) vs. NFPA 211 High-Heat (`> 1,800°F`) Refractory Kiln Chimneys (`NV4`)
- **Full Citations:**
  - Underwriters Laboratories. *ANSI/UL 103: Standard for Factory-Built Chimneys for Residential Type and Building Heating Appliances* (maximum continuous flue-gas rating **`1,000°F` [`538°C`]**, `1,400°F` 1-hr brief excursion, and `2,100°F` [`1,149°C`] `3 × 10-min` chimney-fire survival test for Type `HT` "Class A" insulated stainless chimney pipe).
  - Underwriters Laboratories. *ANSI/UL 959: Standard for Medium Heat Appliance Factory-Built Chimneys* (maximum continuous flue-gas rating **`1,800°F` [`982°C`]**).
  - National Fire Protection Association. *NFPA 211: Standard for Chimneys, Fireplaces, Vents, and Solid Fuel-Burning Appliances*, Appliance Classification Table & High-Heat Chimney Chapters (classifying **Low-Heat** appliances at $\le 1,000\text{°F}$, **Medium-Heat** at $> 1,000\text{°F}$ to $1,800\text{°F}$, and **High-Heat** appliances—explicitly including ceramic kilns—at **$> 1,800\text{°F}$** continuous flue gas, requiring firebrick masonry or refractory-lined steel stacks laid in ASTM C199 high-duty refractory mortar).
- **Establishes New Codebase Building-Code Defect `NV4` (`pkg/studio/cots.go:796, 810, 838`):**
  - `cots.go:796, 810, 838` instructs builders to connect the emergency hot-gas bypass to an **`"NFPA 211 Class A bypass chimney"`**. `"Class A"` refers to residential **UL 103 / UL 103HT** woodstove/furnace pipe rated to **`1,000°F` continuous**—which is **`1,230–1,400°F` below** a Cone 6–11 ceramic kiln's `2,232–2,400°F` exit gas! Even `UL 959` medium-heat pipe caps out at `1,800°F`. High-fire (`> 1,800°F`) emergency bypass stacks must be **firebrick masonry or `>= 2.5"–4.5"` IFB/castable refractory-lined steel kiln chimneys** (`[R-40]`), never residential Class A stove pipe (`UL 103HT` is permissible only on low-fire `< 1,000°F` quenched/diluted flues, or `UL 959` on `<= 1,800°F` Cone 06 bisque/raku if verified `< 1,800°F`).

### `[R-42]` ASME A112.1.2 Unobstructed Air Gap vs. Permanent Municipal `ASSE 1013` RPZ + `ASSE 1060` Heated Vaults (`HV6` Re-Scoping)
- **Full Citations:**
  - ASME. *ASME A112.1.2: Air Gaps in Plumbing Systems (For Plumbing Fixtures and Water-Connected Receptors)* (unobstructed vertical atmospheric gap $\ge 2\times$ effective supply pipe opening diameter, minimum $1.0\text{ in}$ [$\ge 1.5\text{ in}$ on $3/4\text{ in}$ line] above receptor flood-level rim).
  - ICC *International Plumbing Code (IPC)* Table 608.1 & §608.15.1 (*Air Gap* — highest high-hazard protection against both backpressure and backsiphonage) vs. §608.15.2 (**ASSE 1013** RPZ & **ASSE 1060** heated outdoor backflow enclosures).
- **Potter-Equipment vs. Municipal-Plumbing Distinction:** For intermittent batch pottery firings (`2–12 firings/yr`, hose- or tank-fed), feeding makeup water across an **ASME A112.1.2 unobstructed vertical Air Gap** into the open atmospheric sump/break-tank funnel satisfies the strictest high-hazard potable isolation standard while eliminating `$185+` freeze-sensitive `33°F` RPZ check/relief diaphragms, `$500–$1,500` commercial `ASSE 1060` heated outdoor vaults, and annual municipal RPZ certification fees. Freeze protection reduces to **disconnecting the supply hose after firing and opening low-point gravity drain plugs** on the sump, pump, and CPVC manifold whenever `AmbientWinterF <= 32°F` (reserving indoor-mounted `ASSE 1013` RPZ assemblies strictly for permanently hard-plumbed commercial/institutional studios).

### `[R-43]` IMC §101.2 / §510.1 vs. IRC Detached Studio & Outdoor Process Equipment Scope (`HV3` / Setback Framing)
- **Full Citations:**
  - ICC *International Mechanical Code (IMC)* Section 101.2 (*Scope & IRC Exception for detached one- and two-family dwellings and accessory structures*) and Section 510.1 (*Hazardous Exhaust Systems* — fire-rated indoor shafts, indoor duct suppression, and penetrations for hazardous exhaust routed *inside* commercial/institutional buildings).
  - U.S. OSHA 29 CFR 1910.1000 Table Z-1 (`5 ppm` HCl ceiling PEL; `50 ppm` CO TWA PEL) & ACGIH *Industrial Ventilation* (`[R-30]`).
- **Potter-Equipment vs. Commercial-Building Distinction:** Commercial indoor `IMC §510` duct-shaft/sprinkler rules and dry commercial lab-hood stack cones (`ANSI/ASSP Z9.5` `3,000 FPM`, refuted for wet stacks by EPRI `TR-107099` `[R-32]`) do not govern an **outdoor ground-mounted pottery scrubber skid** beside an open kiln pavilion or detached residential accessory studio. Conversely, the **physical hazard** of unabsorbed reduction `CO` (`10,000–50,000 ppm` in a cool `184°F` low-buoyancy plume) and residual `HCl`/`SO2` (`> 5 ppm` ceiling PEL) is occupancy-independent—requiring strictly outdoor elevated vertical discharge (`>= 10–15 ft`), zero inverted HVAC rain cap (`[R-30]`), and physical breathing-zone/window separation (presenting `IMC §501.3.1` `30 ft` / `10 ft` distances transparently as commercial model-code reference benchmarks subject to local AHJ scope).

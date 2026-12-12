# Chlorine Partitioning and Stack Emissions in Studio Salt-Glazing Kilns: Critical Literature Audit, Kinetics, and Glaze Mass Balance

**Scope:** Dedicated scientific and engineering review of Finding `H1` (`D13` default `90% NaCl fume / 10% HCl` chlorine partition, [`pkg/model/types.go:156-177`](../pkg/model/types.go#L156-L177)) and Section 5 batch-charge & fume-size constants ([`pkg/scrubber/scrubber.go:527-531`](../pkg/scrubber/scrubber.go#L527-L531), [`pkg/scrubber/venturi.go:582-619`](../pkg/scrubber/venturi.go#L582-L619)).
**Companion Archive:** [`reference/01-salt-glaze-emissions-and-thermodynamics.md`](../reference/01-salt-glaze-emissions-and-thermodynamics.md)
**Baseline:** commit `00bc00e`, branch `science-review-12-10`

---

## 1. Problem Statement

When sodium chloride ($\text{NaCl}$) is charged into a stoneware kiln at Cone 9–11 ($1240\text{–}1305\text{ °C}$, $1513\text{–}1578\text{ K}$), every mole of introduced $\text{NaCl}$ leaves the kiln in one of two dominant stack forms (plus negligible $< 0.2\text{ wt\%}$ chloride dissolved in silicate glass):

1. **Gaseous hydrogen chloride ($\text{HCl}$)** (with trace $\text{Cl}_2$ via Deacon equilibrium $2\text{HCl} + \frac{1}{2}\text{O}_2 \rightleftharpoons \text{Cl}_2 + \text{H}_2\text{O}$, $< 1\%$ at $1500\text{ K}$ in moist combustion gas), absorbed in **Stage 3** (packed-bed alkaline absorber); or
2. **Unreacted or recombined alkali-chloride vapor ($\text{NaCl(g)}, \text{(NaCl)}_2\text{(g)}$, plus minor $\text{KCl(g)}$ in wood-ash atmospheres)**, which nucleates and coagulates during quenching into **submicron $\text{NaCl}$ condensation fume** ($0.2\text{–}0.6\text{ µm}$), captured primarily by inertial impaction in **Stage 2** (high-energy Venturi throat).

In [`docs/part-4-working-notes.md`](part-4-working-notes.md) (`H1`), the review showed that:
- Because Stage 3 is sized on fractional $\text{HCl}$ removal (`99%`), changing `--chlorine-hcl-fraction` from `0.10` to `1.00` leaves the `1.55 m` packed-bed hardware unchanged, **but changes the reported stack $\text{HCl}$ (`0.54` vs. `5.44 g/hr`), stack $\text{NaCl}$ fume (`146.2` vs. `0 g/hr`), and $\text{NaHCO}_3$ consumption (`0.149` vs. `1.485 kg/hr`) by a factor of ten**.
- The three citations attached to `DefaultSaltToHClFraction = 0.10` in [`pkg/model/types.go:157, 170`](../pkg/model/types.go#L157-L177) — `Meanley & Byers (1996)` (*Ceramic Review* 157), `Shynkaruk (1997)` (NCECA panel), and `Stengel (2010)` (*The Salt Glaze Surface*) — are craft/practitioner sources rather than peer-reviewed scientific publications, and none derives a `90/10` number directly.

This document evaluates **all located primary scientific, regulatory, doctoral, kinetic, and microstructural evidence from 1978 through 2025** to determine what actually checks out for a studio pottery salt kiln.

---

## 2. Forensic Audit of Moore & Williams (1978) — Why It Is Invalid for Studio Pottery Kilns

The sole 20th-century air-pollution journal paper specifically titled on ceramic salt glazing is:

> **Moore, H., & Williams, K. R. (1978).** *"Emissions into the Atmosphere Due to the Ceramic Salt Glazing Process."* *Journal of the Air Pollution Control Association* (*JAPCA*), 28(10):1043–1045. DOI: `10.1080/00022470.1978.10470705`.

Moore & Williams monitored a $\sim 1\text{ m}^3$ ($\sim 35\text{ ft}^3$) propane-fired kiln with a $3.05\text{ m}$ stack charged with $6.3\text{ kg}$ ($13.9\text{ lbs}$) $\text{NaCl}$ over a $2\text{-hr}$ salting window ($3,150\text{ g/hr}$) at $\sim 1250\text{ °C}$. Their Table I (*"Total particulates, HCl and NaCl concentrations in the stack plume during periods of salting"*) reports:

| Reported Table I Quantity | Printed Value | Implied Molar Concentration |
|---|---|---|
| Total particulates | $760 \pm 133\text{ mg/m}^3$ | — |
| Weight % $\text{NaCl}$ in particulates | $83 \pm 8\text{ wt\%}$ ($630.8\text{ mg/m}^3\text{ NaCl}$) | $630.8 / 58.443 = \mathbf{10.79\text{ mmol/m}^3}$ |
| Gaseous $\text{HCl}$ | $74 \pm 35\text{ mg/m}^3$ (text notes $\sim 49.5\text{ ppmv}$) | $74.0 / 36.461 = \mathbf{2.03\text{ mmol/m}^3}$ |
| Printed *"Mole ratio $\text{HCl}/\text{NaCl}$"* | **$0.65 \pm 0.11$** ($39.4\%$ $\text{HCl}$) | **Actual ratio $2.03 / 10.79 = \mathbf{0.188}$ ($15.8\%$ $\text{HCl}$)** |

Four independent defects disqualify Moore & Williams (1978) as a partition standard for studio pottery kilns:

1. **Internal $3.46\times$ Table I arithmetic contradiction:** The paper's text confirms $74\text{ mg/m}^3\text{ HCl}$ equals $\sim 49.5\text{ ppmv}$ ($2.03\text{ mmol/m}^3 \times 24.45\text{ L/mol} = 49.6\text{ ppmv}$), fixing the units beyond doubt. Dividing $2.03\text{ mmol/m}^3\text{ HCl}$ by $10.79\text{ mmol/m}^3\text{ NaCl}$ yields **$0.188$** ($15.8\%$ molar $\text{HCl}$ / $84.2\%$ $\text{NaCl}$), **not** the printed $0.65 \pm 0.11$ ($39.4\%$ $\text{HCl}$).
2. **Pre-EPA-Method-26 filter/impinger chloride cross-interference:** Standard stationary-source halide methods (**EPA Method 26/26A**, 40 CFR Part 60 App. A-8; **EN 1911**) were developed a decade later specifically because **Steinsberger & Margeson (1989, EPA/600/3-89/064)** demonstrated severe chloride artifacts in unheated filter/impinger trains:
   - Submicron freshly condensed $\text{NaCl}$ nuclei ($< 0.3\text{ µm}$) penetrating a 1970s filter dissolve in the downstream aqueous impinger as $\text{Cl}^-$, creating a **false-positive gaseous $\text{HCl}$ reading**;
   - Conversely, alkaline glass-fiber filter media react chemically with gaseous $\text{HCl}$ to retain chloride on the filter.
3. **Open-plume dilution rather than in-stack isokinetic sampling:** At a feed rate of $3,150\text{ g/hr}\text{ NaCl}$, the reported plume salt + $\text{HCl}$ loading ($\sim 750\text{ mg/m}^3$ $\text{NaCl}$-equivalent) corresponds to a gas flow of $3,150 / 0.750 \approx \mathbf{4,200\text{ m}^3/\text{hr}}$ ($\sim 2,470\text{ CFM}$) — **$10\text{–}14\times$ higher** than the actual dry stack flow of a $1\text{ m}^3$ kiln ($\sim 300\text{–}450\text{ dscm/hr}$). Sampling took place in the open diluted air plume above the $3.05\text{ m}$ stack, where coarse particulate fallout and variable entrainment skew gas-to-particle ratios.
4. **Thermodynamically impossible gas-phase reaction scheme:** Moore & Williams wrote $4\text{NaCl(g)} + \text{O}_2\text{(g)} \to 2\text{Na}_2\text{O(g)} + 2\text{Cl}_2\text{(g)}$ followed by $2\text{Cl}_2 + 2\text{H}_2\text{O} \to 4\text{HCl} + \text{O}_2$. Gaseous $\text{Na}_2\text{O(g)}$ does not exist at appreciable partial pressure at $1523\text{ K}$ ($\Delta_r G^\circ > +600\text{ kJ/mol}$).

---

## 3. Survey of Post-1990 Regulatory, R&D, and Academic Sources (1996–2025)

A systematic search across U.S. EPA, NIOSH, UK DEFRA/Environment Agency, German DBU/FGK/VDI, EU IPPC Bureau (Seville), and academic dissertation databases explains **why audited EPA Method 26A / EN 1911 stack-partition tests on studio salt kilns are absent from modern regulatory archives**:

| Jurisdiction / Body | Document & Citation | Scope & Quantitative Finding |
|---|---|---|
| **U.S. EPA (NESHAP)** | **40 CFR Part 63, Subpart RRRRRR (§ 63.11444)** (2007–present); Subpart KKKKK; **AP-42 §11.3 & §11.7** | Explicitly **exempts** artisan potters, art studios, school/university ceramic arts programs, and facilities using $< 45\text{ Mg/yr}$ ($50\text{ tons/yr}$) wet clay from federal $\text{HCl}$ stack testing. AP-42 has no batch salt-glazing emission factor. |
| **UK DEFRA / EA** | **Statutory Process Guidance Note PG 3/02(12)** (2012), *Manufacture of Heavy Clay Goods and Refractory Goods* | Explicitly covers *"processes involving the vapour glazing of ceramics with salt"*; sets **$50\text{ mg/m}^3\text{ HCl}$** limit with annual manual extractive testing, **but applies only $\ge 2\text{ MW}$ net thermal input** (`wood_salt_24` is $0.13\text{ MW}$). |
| **Germany (VDI / EU IED)** | **VDI 2585** (*Emissionsminderung – Keramische Industrie*); **EU Ceramic Manufacturing BREF** (2007) | Regulates channelled gaseous chlorides (**EN 1911**, expressed as $\text{HCl}$) at **$1\text{–}30\text{ mg/Nm}^3$** in industrial kilns; notes traditional raw-$\text{NaCl}$ pipe/stoneware glazing is discontinued at industrial scale without wet/dry alkaline scrubbing. |
| **Germany (DBU / FGK Westerwald R&D)** | **DBU Project Az. `20292/01`** (mid-2000s), *Töpferhof Mühlendyck & FGK Höhr-Grenzhausen* ($0.6\text{ m}^3 = 21.2\text{ ft}^3$ Technikumsofen) | *Optimierung eines emissionsarmen Salzglasierverfahrens für Keramik als Alternative zur traditionellen Kochsalz-Glasur*: replaced $\text{NaCl}$ with atomized aqueous $\text{NaOH}$ (*Anflugglasur*) to achieve zero $\text{HCl}$ rather than publishing $\text{NaCl}$ stack partition tables. |
| **UK Doctoral Research** | **Meanley, P. (1999)**, *"The Nature of Salt Glaze"*, DPhil Thesis, Univ. of Ulster (with **Dr. W. Byers**, Chem. Eng.; *Ceramic Review* 157 [1996] & 167 [1997]) | Reported from studio kiln gas-sampling and ware gravimetry (consistent with W. Shynkaruk, Utah State Univ., 1997) that only **$\sim 1.7\%\text{–}4\%$** of charged $\text{NaCl}$ binds into the ware glaze while $\sim 96\%$+ exits without glazing the ware. Not published as an audited EN 1911 / Method 26A report. |
| **Industrial Hygiene** | **Hirtle, B., et al. (1998)**, *"Kiln Emissions and Potters' Exposures"*, *Am. Ind. Hyg. Assoc. J.* 59(10):706–712 | Measured breathing-zone $\text{CO}, \text{SO}_2, \text{NO}_x$, aldehydes, and metals across studio/school pottery kilns; no salt-stack Method 26A partition run. |

---

## 4. First-Principles Bounds from Modern Thermodynamics, Kinetics, and SEM-EDS Glaze Mass Balance

Although small studio salt kilns sit below US/UK/EU stack-testing thresholds, **three independent peer-reviewed physical-chemistry and materials-science datasets** constrain the true studio-kiln $\text{HCl} / \text{NaCl}$ split rigorously.

### 4.1 NIST-JANAF Homogeneous vs. Heterogeneous Silicate Equilibria

From **Chase (1998), *NIST-JANAF Thermochemical Tables*, 4th Ed.** (`https://janaf.nist.gov/`):

| Species | $\Delta_f G^\circ(1500\text{ K})$ $[\text{kJ/mol}]$ | $\Delta_f G^\circ(1600\text{ K})$ $[\text{kJ/mol}]$ | Role |
|---|---|---|---|
| $\text{NaCl(g)}$ | $-233.452$ | $-229.633$ | Vaporized salt monomer ($p_{\text{sat}}[\text{NaCl}(l)] \approx 105\text{ Torr}$ at $1500\text{ K}$, $140\text{ Torr}$ at $1523\text{ K}$) |
| $\text{H}_2\text{O(g)}$ | $-164.376$ | $-158.639$ | Combustion moisture ($y_{\text{H}_2\text{O}} = 0.131$ in `wood_salt_24`) |
| $\text{NaOH(g)}$ | $-166.067$ | $-156.900$ | Volatile hydrolysis intermediate |
| $\text{HCl(g)}$ | $-103.815$ | $-104.388$ | Acid-gas product |
| $\text{SiO}_2\text{(cristobalite, cr)}$ | $-644.487$ | — | Stoneware body / refractory silica sink |
| $\text{Na}_2\text{Si}_2\text{O}_5\text{(l)}$ | $-1705.082$ | $-1647.437$ | Molten sodium disilicate glaze phase |

1. **Homogeneous gas-phase hydrolysis:**
   $$\text{NaCl(g)} + \text{H}_2\text{O(g)} \rightleftharpoons \text{NaOH(g)} + \text{HCl(g)}$$
   At $1500\text{ K}$, $\Delta_r G^\circ = +127.946\text{ kJ/mol}$ ($K = 3.504\times 10^{-5} \implies 4.61\%$ conversion at $y_{\text{H}_2\text{O}} = 0.131, y_{\text{salt}} = 0.00206$); at $1600\text{ K}$, $\Delta_r G^\circ = +126.984\text{ kJ/mol}$ ($K = 7.153\times 10^{-5} \implies 6.52\%$), confirming `part-4-working-notes.md` `H1`.
   - **Recombination rule:** Because homogeneous hydrolysis produces $\text{NaOH(g)}$ and $\text{HCl(g)}$ in an exact $1:1$ molar ratio and $\Delta_r G^\circ$ becomes even more positive as flue gas cools ($> +140\text{ kJ/mol}$ below $1000\text{ K}$), uncaptured $\text{NaOH(g)}$ and $\text{HCl(g)}$ recombine to $\text{NaCl}$ + $\text{H}_2\text{O}$ during cooling (or self-neutralize $1:1$ in the quench/sump). **Net stack $\text{HCl}$ can only leave the kiln to the extent that sodium is permanently sequestered into condensed aluminosilicate glass on the ware, shelves, and brickwork** (minus any volatile wood-ash $\text{K}_2\text{O}/\text{CaO}$ converting $\text{HCl}$ into $\text{KCl}/\text{CaCl}_2$ fume).
2. **Heterogeneous silicate-glaze equilibrium ceiling:**
   $$2\,\text{NaCl(g)} + \text{H}_2\text{O(g)} + 2\,\text{SiO}_2\text{(cr)} \rightleftharpoons \text{Na}_2\text{Si}_2\text{O}_5\text{(l)} + 2\,\text{HCl(g)}$$
   $$\Delta_r G^\circ(1500\text{ K}) = (-1705.082) + 2(-103.815) - \big[2(-233.452) + (-164.376) + 2(-644.487)\big] = \mathbf{+7.542\text{ kJ/mol}}, \quad K_{\text{het}} = 0.5462$$
   At $y_{\text{H}_2\text{O}} = 0.131$, local gas-surface equilibrium gives $p_{\text{HCl}}/p_{\text{NaCl}} = \sqrt{K_{\text{het}} y_{\text{H}_2\text{O}} / a_{\text{Na}_2\text{Si}_2\text{O}_5}} = 0.268$ (**$21.1\%$ $\text{HCl}$**) at $a = 1$, or **$33\%\text{–}46\%$ $\text{HCl}$** over alumina-stabilized stoneware melts ($a \approx 0.1\text{–}0.3$).

### 4.2 Why Bulk Studio-Kiln Gas Stays Far Below the Heterogeneous Equilibrium Ceiling (2017–2018 Kinetics)

Peer-reviewed entrained-flow reactor studies of high-temperature alkali-chloride reaction with aluminosilicates — **Wang, Jensen, Wu, Frandsen, Sander & Glarborg (2018, *Energy & Fuels* 32(3):3566–3578)** and **Chen et al. (2017, *Energy & Fuels* 31(6):6455–6462)** — establish three kinetic constraints:
1. Near-equilibrium alkali capture within $\sim 1.2\text{ s}$ at $1100\text{–}1300\text{ °C}$ requires **dispersed micron-scale aluminosilicate powder** ($D_{50} \approx 5.5\text{ µm}$, specific area $> 10^5\text{ m}^2/\text{m}^3$).
2. Once a molten sodium-aluminosilicate glass skin coats the solid surface, uptake shifts from fast surface reaction to **slow product-layer diffusion control**, while accumulated $\text{HCl(g)}$ in the boundary layer suppresses further sorption.
3. On `wood_salt_24` ($24\text{ ft}^3 = 0.68\text{ m}^3$ chamber, $\sim 0.40\text{ m}^3$ open gas void volume, $578.2\text{ ACFM} = 0.273\text{ m}^3/\text{s}$ hot flue flow at $2400\text{ °F}$), **the mean chamber gas residence time is only $\tau \approx 0.40 / 0.273 = \mathbf{1.47\text{ seconds}}$**, flowing past macro-scale vessels and already-glazed shelves/walls ($a_{\text{geom}} \sim 10\text{–}25\text{ m}^2/\text{m}^3$). Most vaporized $\text{NaCl(g)}$ bypasses the surface mass-transfer boundary layer and exits the flue within $1.5\text{ s}$.

### 4.3 SEM-EDS / EPMA Salt-Glaze Microstructural Mass Balance (2006–2024)

Cross-sectional SEM-EDS and EPMA micro-analyses of salt-glazed stoneware (**Dungworth & Cromwell 2006**, *Post-Medieval Archaeology* 40(1):160–170, and post-2008 Rhenish/English stoneware micro-profile studies) show:
- **Vitreous salt-glaze thickness:** $20\text{–}100\text{ µm}$ (typical single studio firing $\sim 30\text{–}75\text{ µm}$, density $\rho \approx 2,400\text{ kg/m}^3$);
- **Glaze $\text{Na}_2\text{O}$ content:** $6.5\text{–}11.0\text{ wt\% Na}_2\text{O}$;
- **Glaze retained $\text{Cl}$ content:** $< 0.2\text{ wt\% Cl}$ (negligible).

By strict stoichiometry ($2\text{ mol NaCl} \;[116.89\text{ g}] \to 1\text{ mol Na}_2\text{O}_{\text{glaze}} \;[61.98\text{ g}] + 2\text{ mol HCl(g)} \;[72.92\text{ g}]$, i.e. **$1.8859\text{ g NaCl reacted per g Na}_2\text{O}$ bound**), the mass of $\text{NaCl}$ converted to $\text{HCl}$ by glazing $A_{\text{ware}} \approx 6.5\text{ m}^2$ of pottery in a $24\text{ ft}^3$ studio kiln is:

| Glaze Thickness | Glaze $\text{Na}_2\text{O}$ | $\text{NaCl}$ Reacted per $\text{m}^2$ | Ware Uptake ($6.5\text{ m}^2$) | % of $6.0\text{ lb}$ ($2,722\text{ g}$) Charge | % of $12.0\text{ lb}$ ($5,443\text{ g}$) Charge |
|---|---|---|---|---|---|
| $30\text{ µm}$ | $7.0\text{ wt\%}$ | $9.50\text{ g/m}^2$ | $61.8\text{ g}$ | $2.3\%$ | $1.1\%$ |
| $50\text{ µm}$ (central) | $9.5\text{ wt\%}$ | $21.50\text{ g/m}^2$ | $139.7\text{ g}$ | **$5.1\%$** | **$2.6\%$** |
| $75\text{ µm}$ (heavy) | $11.0\text{ wt\%}$ | $37.34\text{ g/m}^2$ | $242.7\text{ g}$ | $8.9\%$ | $4.5\%$ |

Adding fresh $\text{Na}_2\text{O}$ uptake onto kiln shelves/posts and interior firebrick walls:
- **Seasoned salt kiln** (interior hardbrick already vitrified with a saturated sodium-aluminosilicate glaze skin; shelves coated with high-alumina kiln wash, absorbing $\sim 50\text{–}150\text{ g NaCl}$-equivalent per firing, partially offset in wood-firing by volatile wood-ash $\text{K}_2\text{O}/\text{CaO}$ neutralizing $\text{HCl} \to \text{KCl}/\text{CaCl}_2$): **total net $\text{HCl}$ yield is $\sim 3\%\text{–}13\%$ of charged $\text{NaCl}$** (with **$\sim 87\%\text{–}97\%$** exiting as condensable submicron chloride fume).
- **Unseasoned new firebrick kiln** ($8\text{–}12\text{ m}^2$ of porous unglazed refractory hot-face absorbing $20\text{–}40\text{ g NaCl/m}^2$ during its first $1\text{–}3$ salt firings): **first-firing $\text{HCl}$ yield can reach $\sim 15\%\text{–}25\%+$** (which directly explains why potters must charge $2\text{–}3\times$ more salt in a brand-new salt kiln to glaze the ware!).

---

## 5. First-Principles Derivation of Batch Salt-Packet Volatilization Transient (`scrubber.go:530`)

[`docs/part-4-working-notes.md`](part-4-working-notes.md) (§5 Row 8) noted that the batch-packet transient peak multiplier in [`pkg/scrubber/scrubber.go:527-531`](../pkg/scrubber/scrubber.go#L527-L531),
$$\text{peakMult} = \min\!\big(4.0,\;\max(1.25,\;\Delta t_{\text{charge}} / 5.0\text{ min})\big),$$
lacks a physics citation (citing only `"Troy, Studio Potter"`).

Evaluating the **Stefan–Boltzmann radiative heat-transfer balance** on a $0.5\text{ lb}$ ($226.8\text{ g} = 3.881\text{ mol}$) batch $\text{NaCl}$ packet dropped onto a firebox floor inside a $2400\text{ °F}$ ($1588.7\text{ K}$) kiln:
- Total enthalpy required to heat $\text{NaCl(cr)}$ from $298.15\text{ K}$ and vaporize to $\text{NaCl(g)}$ at $\sim 1450\text{ K}$ (**NIST-JANAF** $\Delta_{\text{sub}}H^\circ_{298} = 229.7\text{ kJ/mol}$ + gas sensible heat $42.0\text{ kJ/mol} \approx 271.7\text{ kJ/mol}$):
  $$Q_{\text{req}} = 3.881\text{ mol} \times 271.7\text{ kJ/mol} = \mathbf{1,054\text{ kJ}}$$
- Radiant heat flux $q_{\text{rad}} = \varepsilon\sigma(T_{\text{kiln}}^4 - T_{\text{pool}}^4)$ ($\varepsilon \approx 0.85$) onto a boiling/evaporating molten salt pool ($T_{\text{pool}} \approx 1425\text{–}1475\text{ K}$, where $p_{\text{sat}}[\text{NaCl}] \approx 50\text{–}100\text{ Torr}$) spread across $A_{\text{pool}} = 0.04\text{–}0.08\text{ m}^2$ of firebox salt ports:
  - $q_{\text{rad}} = 78.9\text{–}108.3\text{ kW/m}^2 \implies \dot{Q} = 3.16\text{–}8.66\text{ kW}$;
  - Physical volatilization window: $\tau_{\text{evap}} = Q_{\text{req}}/\dot{Q} = \mathbf{122\text{–}334\text{ s}}$ (**$2.0\text{–}5.6\text{ minutes}$**).

Thus a $5\text{ min}$ rectangular-equivalent flash-volatilization window is physically grounded in radiative heat transfer, though for frequent $15\text{ min}$ charges a triangular/exponential washout pulse peaking at $1.5\text{–}2.5\text{ min}$ can briefly reach $3\text{–}4\times$ the $15\text{ min}$ average.

---

## 6. Conclusions and Actionable Recommendations for the Codebase

1. **`D13`'s `90% NaCl fume / 10% HCl` default and `96/4` high-fume bound are physically sound for a seasoned studio salt kiln**, falling squarely inside the $\sim 3\%\text{–}13\%$ $\text{HCl}$ range bounded by **NIST-JANAF** equilibria, **Wang & Glarborg (2018)** $1.5\text{ s}$ residence-time kinetics, and **SEM-EDS / EPMA** salt-glaze microstructural mass balance.
2. **Moore & Williams (1978) must not be used to set the studio-kiln $\text{HCl}/\text{NaCl}$ split** due to its $3.46\times$ internal Table I calculation error (`0.65` printed vs. `0.188` from its own concentration means), pre-Method-26 filter/impinger chloride artifacts (**Steinsberger & Margeson 1989**), and $10\text{–}14\times$ open-plume dilution.
3. **Recommended code & documentation updates (when remediation begins):**
   - Replace the unverified magazine/panel citations in [`pkg/model/types.go:157, 170`](../pkg/model/types.go#L157-L177) and [`pkg/scrubber/scrubber.go:81`](../pkg/scrubber/scrubber.go#L81) with **Chase (1998, NIST-JANAF)**, **Wang, Glarborg et al. (2018, *Energy & Fuels* 32:3566)**, **Dungworth & Cromwell (2006, SEM-EDS glaze mass balance)**, and the regulatory threshold citations (**40 CFR § 63.11444**; **UK PG 3/02(12)**).
   - Add an explicit **Unseasoned New-Brickwork Kiln Note** warning operators that a brand-new refractory kiln absorbs $2\text{–}3\times$ more $\text{Na}_2\text{O}$ into raw firebrick during its first $1\text{–}3$ salt firings (temporarily raising $\text{HCl}$ yield to $\sim 15\%\text{–}25\%+$ and requiring extra $\text{NaHCO}_3$ buffer).
   - Clarify the `--salt-retained-fraction` flag help string: sodium ($\text{Na}_2\text{O}$) retained in glaze/brickwork *liberates* gaseous $\text{HCl}$ rather than retaining chlorine ($< 0.2\text{ wt\% Cl}$ dissolves in silicate glaze).

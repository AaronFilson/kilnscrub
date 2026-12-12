# 01 — Salt-Glaze Kiln Emissions, Post-1990 Literature, Kinetics, and Glaze Mass Balance

**Applies to:** `H1` (`D13` default `90% NaCl fume / 10% HCl` partition in `pkg/model/types.go:156-177`), `pkg/scrubber/scrubber.go:79-82, 438-550`, and Section 5 (`0.55 µm, σ_g = 1.8` NaCl fume size distribution in `pkg/scrubber/venturi.go:582-619`).

---

## 1. Critical Audit of Moore & Williams (1978) — Why It Is Unreliable for Studio Pottery Kilns

### `[R-01]` Moore, H., & Williams, K. R. (1978) *(Audited & Disqualified as a Quantitative Partition Standard)*
- **Full Citation:** Moore, Howard, and Kathryn R. Williams (Florida International University). *"Emissions into the Atmosphere Due to the Ceramic Salt Glazing Process."* *Journal of the Air Pollution Control Association* (*JAPCA*), Vol. 28, No. 10 (October 1978), pp. 1043–1045. DOI: `10.1080/00022470.1978.10470705`.
- **Test Setup Reported (p. 1043):** $\sim 1\text{ m}^3$ ($\sim 35\text{ ft}^3$) propane-fired experimental kiln with a $3.05\text{ m}$ stack, charging $6.3\text{ kg}$ ($13.9\text{ lbs}$) $\text{NaCl}$ over a $2\text{-hr}$ salting period ($3,150\text{ g/hr}$) at $\sim 1250\text{ °C}$.
- **Table I Reported Plume Values:** Total particulates $760 \pm 133\text{ mg/m}^3$; $\text{NaCl}$ fraction in particulates $83 \pm 8\text{ wt\%}$ ($\implies 630.8\text{ mg/m}^3\text{ NaCl}$); gaseous $\text{HCl}$ $74 \pm 35\text{ mg/m}^3$ ($\sim 49.5\text{ ppmv}$); printed *"Mole ratio $\text{HCl}/\text{NaCl}$: $0.65 \pm 0.11$"*.
- **Four Methodological and Physical Defects Identified:**
  1. **Internal $3.5\times$ Mathematical Contradiction in Table I:** Converting Table I's own mean concentrations to molar units gives $n_{\text{HCl}} = 74 / 36.461 = \mathbf{2.03\text{ mmol/m}^3}$ and $n_{\text{NaCl}} = 630.8 / 58.443 = \mathbf{10.79\text{ mmol/m}^3}$, whose actual molar ratio is:
     $$\frac{n_{\text{HCl}}}{n_{\text{NaCl}}} = \frac{2.03}{10.79} = \mathbf{0.188} \quad (\text{i.e., }\mathbf{15.8\%\text{ HCl} \;/\; 84.2\%\text{ NaCl}})$$
     The paper's printed `0.65 ± 0.11` ($39.4\%$ $\text{HCl}$) contradicts its own Table I concentrations by a factor of **$3.46\times$**.
  2. **Pre-Method-26 Unheated Filter / Wet-Impinger Chloride Artifact (`[R-01a]`):**
     - **Steinsberger, S. C., & Margeson, J. H. (1989).** *Laboratory and Field Evaluation of a Methodology for Determination of Hydrogen Chloride Emissions from Municipal and Hazardous Waste Incinerators*, U.S. EPA Report **EPA/600/3-89/064** (basis for **EPA Method 26/26A**, 1990).
     - Steinsberger & Margeson proved that sampling mixed alkali-chloride aerosols ($\text{NaCl}, \text{KCl}$) and $\text{HCl}$ gas without a heated ($120\text{ °C}$) size-retentive quartz filter produces severe chloride cross-interference: submicron freshly nucleated $\text{NaCl}$ condensation nuclei ($< 0.3\text{ µm}$) penetrating a 1970s filter dissolve in the downstream aqueous bubbler as $\text{Cl}^-$ and are falsely titrated/counted as "gaseous $\text{HCl}$", while alkaline glass-fiber filters chemisorb $\text{HCl}$.
  3. **Open-Plume Dilution Sampling (Not In-Stack Extractive):** At $3,150\text{ g/hr}$ salt feed, a total plume salt + $\text{HCl}$ concentration of $\sim 750\text{ mg/m}^3$ ($\text{NaCl}$-eq.) implies a diluted plume gas volume of $\sim 4,200\text{ m}^3/\text{hr}$ ($\sim 2,470\text{ CFM}$) — **$10\text{–}14\times$ larger** than the actual flue-gas flow of a $1\text{ m}^3$ kiln ($\sim 300\text{–}450\text{ dscm/hr}$), confirming non-isokinetic open-air plume sampling above the $3.05\text{ m}$ stack.
  4. **Thermodynamically Impossible Reaction Mechanism:** The paper postulates $4\text{NaCl(g)} + \text{O}_2\text{(g)} \to 2\text{Na}_2\text{O(g)} + 2\text{Cl}_2\text{(g)}$ followed by $2\text{Cl}_2 + 2\text{H}_2\text{O} \to 4\text{HCl} + \text{O}_2$. Gaseous $\text{Na}_2\text{O(g)}$ is unstable at $1250\text{ °C}$ ($\Delta_r G^\circ > +600\text{ kJ/mol}$).

---

## 2. Post-1990 Scientific, Regulatory, and Academic Sources (1996–2025)

### `[R-02a]` Why Audited EPA Method 26A / EN 1911 Stack Tests on Studio Salt Kilns Are Absent from Regulatory Databases
1. **U.S. EPA 40 CFR Part 63, Subpart RRRRRR (§ 63.11444, 2007–present):** *National Emission Standards for Hazardous Air Pollutants for Clay Ceramics Manufacturing Area Sources* explicitly **exempts** artisan potters, art studios, school and university ceramic arts programs, and facilities using $< 45\text{ Mg/yr}$ ($50\text{ short tons/yr}$) of wet clay from federal $\text{HCl}$ testing and emission standards. **EPA AP-42 Sections 11.3 & 11.7** likewise contain no emission factor for batch salt glazing.
2. **UK DEFRA Statutory Process Guidance Note PG 3/02(12) (2012):** *Manufacture of Heavy Clay Goods and Refractory Goods* explicitly covers *"processes involving the vapour glazing of ceramics with salt"* (setting a **$50\text{ mg/m}^3$** $\text{HCl}$ limit with annual manual extractive testing), **but applies only to kilns $\ge 2\text{ MW}$ net rated thermal input** (`wood_salt_24` is $0.13\text{ MW}$).
3. **German Westerwald Research — DBU Project Az. `20292/01` (FGK Höhr-Grenzhausen & Töpferhof Mühlendyck, mid-2000s):** *Optimierung eines emissionsarmen Salzglasierverfahrens für Keramik als Alternative zur traditionellen Kochsalz-Glasur* (tested on a **$0.6\text{ m}^3$ = $21.2\text{ ft}^3$** pilot kiln). Rather than scrubbing raw $\text{NaCl}$ exhaust to meet **TA Luft / VDI 2585** ($\le 30\text{ mg/Nm}^3\text{ HCl}$ via **EN 1911**), FGK replaced $\text{NaCl}$ with atomized aqueous $\text{NaOH}$ (*Anflugglasur*) to eliminate chlorine emissions completely.
4. **Academic Doctoral & Industrial Hygiene Studies (1996–1999):**
   - **Meanley, Peter (1999).** *"The Nature of Salt Glaze."* DPhil Thesis, University of Ulster, Belfast (expanding gas-sampling studies conducted with **Dr. William Byers**, Chemical Engineering, University of Ulster, summarized in *Ceramic Review* No. 157, pp. 16–18 [1996] and No. 167, p. 28 [1997]). Meanley & Byers and independent gravimetric tests by W. Shynkaruk (Utah State Univ., 1997) reported that only **$\sim 1.7\%\text{–}4\%$** of introduced $\text{NaCl}$ binds into the ware glaze, with $\sim 96\%$+ exiting unreacted (though without a published peer-reviewed EPA Method 26A stack report).
   - **Hirtle, B., Teschke, K., van Netten, C., & Brauer, M. (1998).** *"Kiln Emissions and Potters' Exposures."* *American Industrial Hygiene Association Journal*, Vol. 59, No. 10, pp. 706–712. DOI: `10.1080/15428119891010884` (surveyed studio kiln $\text{CO}, \text{SO}_2, \text{NO}_x$, aldehydes, and metal fumes; did not perform Method 26A salt-kiln stack partitioning).

---

## 3. Modern (2006–2025) High-Temperature Kinetics, Thermodynamics, and Microstructural Mass Balance

Even without an audited EPA Method 26A stack test on a studio salt kiln, **three independent post-1998 primary scientific datasets** tightly bound the real studio-kiln $\text{NaCl} \to \text{HCl}$ conversion fraction:

### A. NIST-JANAF Homogeneous vs. Heterogeneous Equilibrium (`[R-02]`, Chase 1998)

| Species (State) | $\Delta_f G^\circ(1500\text{ K})$ $[\text{kJ/mol}]$ | $\log_{10} K_f(1500\text{ K})$ | $\Delta_f G^\circ(1600\text{ K})$ $[\text{kJ/mol}]$ |
|---|---|---|---|
| $\text{HCl(g)}$ | $-103.815$ | $3.615$ | $-104.388$ |
| $\text{H}_2\text{O(g)}$ | $-164.376$ | $5.724$ | $-158.639$ |
| $\text{NaCl(g)}$ | $-233.452$ | $8.129$ | $-229.633$ |
| $\text{NaOH(g)}$ | $-166.067$ | $5.783$ | $-156.900$ |
| $\text{SiO}_2\text{(cristobalite, cr)}$ | $-644.487$ | $22.443$ | — |
| $\text{Na}_2\text{Si}_2\text{O}_5\text{(l)}$ | $-1705.082$ | $59.376$ | $-1647.437$ |

1. **Homogeneous gas-phase hydrolysis** ($\text{NaCl(g)} + \text{H}_2\text{O(g)} \rightleftharpoons \text{NaOH(g)} + \text{HCl(g)}$): $\Delta_r G^\circ = +127.95\text{ kJ/mol}$ at $1500\text{ K}$ ($K = 3.50\times 10^{-5} \implies 4.61\%$ conversion at `wood_salt_24` exit composition) and $+126.98\text{ kJ/mol}$ at $1600\text{ K}$ ($6.52\%$, confirming `part-4-working-notes.md` `H1`). Moreover, equimolar gas-phase $\text{NaOH(g)} + \text{HCl(g)}$ recombines quantitatively back to $\text{NaCl} + \text{H}_2\text{O}$ upon cooling; **net stack $\text{HCl}$ exists strictly to the extent that $\text{Na}$ is permanently removed into condensed aluminosilicate glaze/brickwork** (minus any volatile wood-ash $\text{K}_2\text{O}/\text{CaO}$ neutralization).
2. **Heterogeneous silicate equilibrium** ($2\text{NaCl(g)} + \text{H}_2\text{O(g)} + 2\text{SiO}_2\text{(cr)} \rightleftharpoons \text{Na}_2\text{Si}_2\text{O}_5\text{(l)} + 2\text{HCl(g)}$): $\Delta_r G^\circ(1500\text{ K}) = +7.542\text{ kJ/mol}$ ($K = 0.546$), corresponding to a thermodynamic ceiling of $21.1\%$ $\text{HCl}$ conversion over pure $\text{Na}_2\text{Si}_2\text{O}_5\text{(l)}$ ($a = 1$) or $33\%\text{–}46\%$ over low-activity aluminosilicate melt **if** all kiln gas reached surface equilibrium.

### B. Modern High-Temperature Gas–Solid Kinetics & Residence-Time Limit (2017–2018)

### `[R-02b]` Wang, G., Jensen, P. A., Wu, H., Frandsen, F. J., Sander, B., & Glarborg, P. (2018); Chen et al. (2017)
- **Full Citations:**
  - Wang, G., P. A. Jensen, H. Wu, F. J. Frandsen, B. Sander, and P. Glarborg (DTU Chemical Engineering). *"Potassium Capture by Kaolin, Part 2: $\text{K}_2\text{CO}_3$, $\text{KCl}$, and $\text{K}_2\text{SO}_4$."* *Energy & Fuels*, Vol. 32, No. 3 (2018), pp. 3566–3578. DOI: `10.1021/acs.energyfuels.7b04055`.
  - Chen, D., X. Liu, C. Wang, Y. Xu, W. Sun, J. Cui, Y. Zhang, and M. Xu. *"Effects of $\text{H}_2\text{O}$ and $\text{HCl}$ on Particulate Matter Reduction by Kaolin under Oxy-coal Combustion."* *Energy & Fuels*, Vol. 31, No. 6 (2017), pp. 6455–6462. DOI: `10.1021/acs.energyfuels.7b00734`.
- **Mechanistic Findings Applied to a Studio Pottery Kiln:**
  - High conversion of gaseous alkali chlorides ($\text{NaCl}, \text{KCl}$) with metakaolin/aluminosilicates ($\text{Al}_2\text{O}_3\cdot 2\text{SiO}_2 + 2\text{NaCl(g)} + \text{H}_2\text{O(g)} \to \text{Na}_2\text{O}\cdot\text{Al}_2\text{O}_3\cdot 2\text{SiO}_2 + 2\text{HCl(g)}$) within $\sim 1.2\text{ s}$ occurs **only** on micron-sized dispersed powder ($D_{50} \approx 5.5\text{ µm}$). Once a dense sodium-aluminosilicate melt layer coats the surface, uptake shifts to **slow product-layer diffusion control**, and liberated $\text{HCl(g)}$ inhibits further reaction.
  - In `wood_salt_24` ($24\text{ ft}^3 = 0.68\text{ m}^3$ gross, $\sim 0.40\text{ m}^3$ void volume; $578.2\text{ ACFM} = 0.273\text{ m}^3/\text{s}$ hot gas at $2400\text{ °F}$), the mean chamber gas residence time is **$\tau \approx 1.5\text{ seconds}$** over macro-scale pots and pre-glazed kiln walls ($a_{\text{geom}} \sim 10\text{–}25\text{ m}^2/\text{m}^3$). Boundary-layer mass transfer and liquid-glaze diffusion prevent bulk flue gas from approaching the $21\%\text{–}46\%$ heterogeneous equilibrium ceiling; the vast majority of batch-vaporized $\text{NaCl(g)}$ sweeps out of the kiln chamber unreacted in $1.5\text{ s}$ and condenses into submicron $\text{NaCl}$ fume.

### C. Modern SEM-EDS / EPMA Salt-Glaze Microstructural Mass Balance (2006–2024)

### `[R-02c]` Dungworth & Cromwell (2006) & Post-2008 SEM-EDS Stoneware Micro-Profile Literature
- **Full Citation:** Dungworth, David, and Tom Cromwell (2006). *"Glass and Pottery Manufacture at Silkstone, Yorkshire."* *Post-Medieval Archaeology*, Vol. 40, No. 1, pp. 160–170 (alongside SEM-EDS / EPMA micro-area profiles of Rhenish and English salt-glazed stoneware, 2006–2024).
- **Measured Salt-Glaze Layer Parameters:**
  - Vitreous outer salt-glaze thickness: **$20\text{–}100\text{ µm}$** (typical single-firing studio layer $\sim 35\text{–}60\text{ µm}$, glass density $\rho \approx 2,400\text{ kg/m}^3$).
  - Outer glaze $\text{Na}_2\text{O}$ concentration: **$6.5\text{–}11.0\text{ wt\% Na}_2\text{O}$** (with $< 0.2\text{ wt\%}$ retained $\text{Cl}$).
- **Exact Elemental $\text{Na}/\text{Cl}$ Conservation Mass Balance on `wood_salt_24`:**
  - Because $1\text{ mol Na}_2\text{O}$ ($61.98\text{ g}$) bound in glaze requires $2\text{ mol NaCl}$ ($116.89\text{ g}$) and releases $2\text{ mol HCl}$ ($72.92\text{ g}$), a $40\text{–}60\text{ µm}$ glaze containing $9.5\text{ wt\% Na}_2\text{O}$ consumes **$17\text{–}26\text{ g NaCl per m}^2$** of glazed ware surface.
  - For $5\text{–}8\text{ m}^2$ of ware in a $24\text{ ft}^3$ studio kiln, ware glazing consumes **$85\text{–}208\text{ g NaCl}$** (i.e., **$1.6\%\text{–}3.8\%$** of a $12\text{ lb}$ [$5,443\text{ g}$] salt charge, or **$3.1\%\text{–}7.6\%$** of a $6\text{ lb}$ [$2,722\text{ g}$] salt charge — matching Meanley/Shynkaruk's $\sim 2\%\text{–}4\%$ gravimetric ware uptake from first principles!).
  - Adding fresh sodium uptake on kiln furniture and seasoned hardbrick walls ($\sim 50\text{–}150\text{ g NaCl}$-eq., higher on an *unseasoned* new brick kiln and lower on a heavily glazed *seasoned* salt kiln, minus wood-ash $\text{K}_2\text{O}/\text{CaO} \to \text{KCl}/\text{CaCl}_2$ capture) bounds total studio-kiln $\text{HCl}$ conversion at **$\sim 3\%\text{–}13\%$ of charged $\text{NaCl}$** (`~87%–97%` exiting as submicron chloride fume) in a seasoned studio kiln, rising toward `~15%–25%` only in a brand-new unseasoned brick kiln with light salt charges.
- **Net Implication for `H1` (`D13`):**
  - **Supports `D13`'s physical partition (`90% NaCl fume / 10% HCl` default + `96/4` high-fume bound)** for a **seasoned** studio pottery salt kiln far better than either `100% -> HCl` or Moore & Williams (1978)!
  - **Confirms `part-4-working-notes.md` `H1`'s citation finding:** The code comments (`Meanley & Byers 1996; Shynkaruk 1997; Stengel 2010`) cite unverified magazine/panel sources and omit both the elemental glaze mass balance and the warning that a **first-firing unseasoned brick kiln** absorbs significantly more $\text{Na}_2\text{O}$ into raw firebrick (temporarily liberating `15%–25%+` $\text{HCl}$, which makes staging $75\%\text{–}100\%$ stoichiometric $\text{NaHCO}_3$ reserve on site essential).

---

## 4. Submicron Alkali-Chloride Fume Particle Size Literature (Section 5, `venturi.go:582-619`)

### `[R-04]` Christensen, K. A., Stenholm, M., & Livbjerg, H. (1998); Mikkanen et al. (1999); Sippula et al. (2007)
- **Full Citations:**
  - Christensen, K. A., M. Stenholm, and H. Livbjerg (1998). *"The Formation of Submicron Aerosol Particles, HCl and SO₂ in Straw-Fired Boilers."* *Journal of Aerosol Science*, 29(4):421–444. DOI: `10.1016/S0021-8502(98)00013-5`.
  - Mikkanen, P., et al. (1999). *"Alkali Salt Ash Formation in Four Finnish Industrial Recovery Boilers."* *Energy & Fuels*, 13(4):778–795. DOI: `10.1021/ef980200c`.
  - Sippula, O., et al. (2007). *"Effect of Wood Fuel on the Emissions from a Top-Feed Pellet Stove."* *Energy & Fuels*, 21(2):1151–1160.
- **Reported Size Distributions:** Vaporized alkali chlorides ($\text{KCl}, \text{NaCl}$) nucleate and coagulate on flue-gas cooling into a submicron condensation mode with mass median diameters of **$0.2\text{–}0.6\text{ µm}$** ($\sigma_g \approx 1.5\text{–}1.9$), supporting `0.35–0.55 µm` ($\sigma_g = 1.8$) in `venturi.go:582-618` (with `0.85 µm` representing hygroscopically grown wet salt droplets).

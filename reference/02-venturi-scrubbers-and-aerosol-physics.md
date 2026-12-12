# 02 — Venturi Scrubbers, Spray Atomization, Wall-Film Hydrodynamics, Eductors, and Moist-Gas Slip

**Applies to:** `H2` (`D8` 30% wall-film fraction & `0.08/D` scaling in `pkg/model/types.go:184-188, 397-411`), `H6` (`50 µm` default droplet in `types.go:179-182`), `H8` (`eductor_dry_fan` fume reuse in `pkg/studio/packet.go:117`), `H9` (`66 nm` fixed mean free path in `pkg/scrubber/venturi.go:17`), `H11` (`venturi.go:189`), Section 5 (`venturi.go:582-619` aerosol PSDs), and Section 7 (Rows 1 & 6).

---

## 1. Finite-Throat Venturi Theory, Primary Nozzle Atomization, and Aerodynamic Breakup (`H6`, `H11`, §4)

### `[R-05]` Yung, S.-C., Calvert, S., & Barbarika, H. F. (1977, 1978)
- **Full Citations:**
  - Yung, Shui-Chow, Seymour Calvert, and Harry F. Barbarika (A.P.T., Inc.). *Venturi Scrubber Performance Model*. U.S. Environmental Protection Agency Report **EPA-600/2-77-172** (NTIS PB273514), August 1977.
  - Yung, S.-C., S. Calvert, and H. F. Barbarika (1978). *"Venturi Scrubber Performance Model."* *Environmental Science & Technology*, Vol. 12, No. 4, pp. 456–459. DOI: `10.1021/es60140a009`.
- **Verified Equations & Page Locations in EPA-600/2-77-172:**
  - **Page 64 (Section 5, Assumptions & Drag Law):**
    - **Assumption (7):** *"Liquid drop diameter is that predicted by Nukiyama and Tanasawa correlation."* (No fixed `50 µm` drop size is used anywhere in Yung's model.)
    - **Eq. 5-8 (p. 64, NOT p. 34 as written at `venturi.go:189`):**
      $$C_{Do} = 0.22 + \frac{24}{N_{Reo}}\left(1 + 0.15\,N_{Reo}^{0.6}\right)$$
      explicitly attributed to **Dickinson, D. R., & Marshall, W. R., Jr. (1968)**, *"The Rates of Evaporation of Sprays,"* *AIChE Journal*, Vol. 14, No. 4, pp. 541–552, DOI `10.1002/aic.690140404` (`[R-06]`).
    - **Eq. 5-10 (p. 64):** Single-drop inertial target efficiency $\eta_d = \left(\frac{K_p}{K_p + 0.7}\right)^2$, with no empirical factor $f$.
  - **Pages 108–109:** Eq. 5-44 (finite-throat penetration integral), Eq. 5-45 (closed-form antiderivative; prints rounded `5.02` for exact $6\sqrt{0.7} = 5.0199601592\dots$), Eq. 5-46/5-47 (droplet exit-velocity fraction $u_d^*$), Eq. 5-48 ($B = (Q_L/Q_G)(\rho_L/\rho_G)/C_{Do}$), Eq. 5-49 (dimensionless throat length $l_t$).

### `[R-07]` U.S. EPA Air Pollution Control Cost Manual, 6th Ed. (2002), Sec. 6 Ch. 2
- **Full Citation:** U.S. Environmental Protection Agency (2002). *EPA Air Pollution Control Cost Manual*, Sixth Edition, **EPA/452/B-02-001**, Section 6, Chapter 2: *"Wet Scrubbers for Particulate Matter"* (July 2002).
- **Verified Text (§2.4.1.6):** *"In venturi scrubbers, the droplet size is controlled by the L/G and the gas velocity in the throat."* (Contains no `50 µm` reference value.)

### `[R-07b]` Primary Hydraulic Spray Atomization vs. Secondary Aerodynamic Gas-Shear Breakup
- **Full Citations:**
  - Lefebvre, Arthur H. (1989). *Atomization and Sprays*. Hemisphere Publishing / Taylor & Francis, New York, Chapter 6 (*Drop Sizes from Pressure-Swirl Atomizers*, Radcliffe 1955 & Jasuja 1979 correlations).
  - Jasuja, A. K. (1979). *"Atomization of Crude and Residual Fuel Oils."* *ASME Journal of Engineering for Power*, Vol. 101, No. 2, pp. 250–258. DOI: `10.1115/1.3446480`.
  - Spraying Systems Co., *Industrial Hydraulic Spray Products Catalog 75* (*FullJet®* Full-Cone & *WhirlJet®* Hollow-Cone Drop-Size Ranges, Bulletin 459C).
  - Hinze, J. O. (1955). *"Fundamentals of the Hydrodynamic Mechanism of Splitting in Dispersion Processes."* *AIChE Journal*, Vol. 1, No. 3, pp. 289–295. DOI: `10.1002/aic.690010303`.
  - Pilch, M., & Erdman, C. A. (1987). *"Use of Breakup Time Data and Velocity History Data to Predict the Maximum Size of Stable Fragments for Acceleration-Induced Breakup of a Liquid Drop."* *International Journal of Multiphase Flow*, Vol. 13, No. 6, pp. 741–757. DOI: `10.1016/0301-9322(87)90063-2`.
  - Boll, R. H., Flais, L. R., Maurer, P. W., & Thompson, W. L. (Babcock & Wilcox Co., 1974). *"Mean Drop Size in a Full Scale Venturi Scrubber via Transmissometer."* *Journal of the Air Pollution Control Association (JAPCA)*, Vol. 24, No. 10, pp. 934–938. DOI: `10.1080/00022470.1974.10469991`.
  - Boll, R. H. (1973). *"Particle Collection and Pressure Drop in Venturi Scrubbers."* *Industrial & Engineering Chemistry Fundamentals*, Vol. 12, No. 1, pp. 40–50. DOI: `10.1021/i160045a008`.
- **First-Principles Droplet-Size Audit on `wood_salt_24` (`2 × 1.145 GPM = 2.29 GPM` at `84.4 °C`, $\sigma_L = 61.87\text{ mN/m}$, $\mu_L = 0.333\text{ mPa·s}$, $\rho_L = 968.9\text{ kg/m}^3$):**
  1. **Primary Hydraulic Nozzle SMD (`fine_hydraulic_fog` claim audit):**
     - Standard pressure-swirl correlations (**Radcliffe 1955**: $D_{32} = 7.3\,\sigma_L^{0.6}\nu_L^{0.2}\dot{m}_L^{0.25}\Delta P_L^{-0.40}$; **Jasuja 1979**: $D_{32} = 4.4\,\sigma_L^{0.6}\nu_L^{0.16}\dot{m}_L^{0.22}\Delta P_L^{-0.43}$ in SI) evaluated at $\dot{V}_{\text{noz}} = 1.145\text{ GPM}$ ($7.22\times 10^{-5}\text{ m}^3/\text{s}$, requiring a clog-resistant $2.8\text{–}3.0\text{ mm}$ hollow-cone or $1.9\text{–}2.1\text{ mm}$ full-cone orifice) predict:
       - At **$60\text{ psi}$ ($413.7\text{ kPa}$):** **$D_{32} = 164\text{–}204\text{ µm}$** (hollow cone; Spraying Systems *WhirlJet* `100–1000 µm` catalog band) and **$500\text{–}1000+\text{ µm}$** (full cone; Spraying Systems *FullJet*).
       - At **$80\text{ psi}$ ($551.6\text{ kPa}$):** **$D_{32} = 145\text{–}182\text{ µm}$** (hollow cone).
       - Even at **$500\text{ psi}$ ($3.45\text{ MPa}$ plunger pump):** **$D_{32} = 66\text{–}87\text{ µm}$** at `1.145 GPM`/nozzle.
     - Reaching `50 µm` purely by low-pressure (`60–80 psi`) hydraulic atomization requires $< 0.05\text{–}0.08\text{ GPM}$ fine-mist pin orifices ($d_o < 0.5\text{ mm}$), which would require $30\text{–}45$ nozzles in a $4.9\text{ cm}$ throat and plug immediately on recirculated wood-ash/salt brine.
  2. **Secondary Aerodynamic Gas-Shear Breakup in the `70 m/s` Throat:**
     - **Critical Weber limit (Hinze 1955; Pilch & Erdman 1987):** At $\text{We}_c = \rho_G v_{\text{th}}^2 d_{\max}/\sigma_L \approx 12$ ($\rho_G = 0.806\text{ kg/m}^3$, $v_{\text{th}} = 70\text{ m/s}$), any primary nozzle drop larger than **$d_{\max} = 187.9\text{ µm}$** undergoes aerodynamic bag/stripping breakup, yielding **$D_{32} \approx 0.50\text{–}0.55\,d_{\max} = 94\text{–}103\text{ µm}$**.
     - **Nukiyama & Tanasawa (1939) at `84.4 °C`:** **$D_{32} = 90.7\text{ µm}$** (`109.0 µm` at `20 °C`).
     - **Boll, Flais, Maurer & Thompson (1974) full-scale transmissometer correlation:** $D_{32} = \left[0.0422 + 5.776\times 10^{-3}(Q_L/Q_G)^{1.932}\right]V_{\text{rel}}^{-1.602}$ (SI, meters) yields **$46.7\text{–}61.3\text{ µm}$** at $70\text{ m/s}$ (fitted on a $12\text{"}\times 14\text{"}$ industrial throat at $20\text{ °C}$ with $\pm 15\%$ scatter; noted large divergence from Nukiyama–Tanasawa outside $\sim 150\text{ ft/s}$).
  - **Verdict on `H6`:** **Confirms and deepens `H6`.** `50 µm` cannot be attributed to EPA/452/B-02-001 or to a `60–80 psi`, `1.15 GPM` hydraulic nozzle (`fine_hydraulic_fog`). Throat droplet size is governed by aerodynamic gas shear (`90.7 µm` hot Nukiyama–Tanasawa in `passive_throat_shear`, which is strictly consistent with EPA-600/2-77-172 Assumption 7).

---

## 2. Pilot-Scale Venturi Benchmarks, Annular Wall-Film Hydrodynamics, and Eductor Impaction (`H2`, `H8`)

### `[R-08]` Parker, R., Le, T., & Calvert, S. (1982)
- **Full Citation:** Parker, R., T. Le, and S. Calvert (1982). *"Investigation of Venturi Scrubber Efficiency and Pressure Drop."* In *Symposium on the Transfer and Utilization of Particulate Control Technology*, Vol. III, **EPA-600/9-82-005c**, pp. 51–59 (p. 54).
- **Verified Finding:** Experimental cut diameters $d_{50}$ were consistently $\sim 20\%$ larger than predicted by Yung–Calvert zero-film theory at $L/G = 1\text{–}2\text{ L/m}^3$.

### `[R-09]` Rudnick, S. N., Koehler, J. L. M., Martin, K. P., Leith, D., & Cooper, D. W. (1986)
- **Full Citation:** Rudnick, S. N., J. L. M. Koehler, K. P. Martin, D. Leith, and D. W. Cooper (1986). *"Particle Collection Efficiency in a Venturi Scrubber: Comparison of Experiments with Theory."* *Environmental Science & Technology*, Vol. 20, No. 3, pp. 237–242. DOI: `10.1021/es00145a002`.
- **Verified Findings:** Measured collection across 23 particle size intervals ($0.32\text{–}2.8\text{ µm}$) in circular throats of **$3.2$, $5.4$, and $7.6\text{ cm}$** ($v_{\text{th}} = 21\text{–}160\text{ m/s}$). **Yung et al. (1978) outperformed Calvert ($f=0.25$) and Boll (1973)**, with agreement improving as throat diameter increased from $3.2$ to $7.6\text{ cm}$.

### `[R-10]` Annular Wall-Film Measurements, Models, and Part 3 Citation Corrections
- **Verified Primary Citations (including corrections to `part-3-working-notes.md` `[S26]` and `[S29]`):**
  - Viswanathan, S., Gnyp, A. W., & St. Pierre, C. C. (1983). *"Jet Penetration Measurements in a Venturi Scrubber."* *Canadian Journal of Chemical Engineering*, Vol. 61, No. 4, pp. 504–508.
  - Viswanathan, S., Gnyp, A. W., & St. Pierre, C. C. (1985). *"Annular Flow Pressure Drop Model for Pease-Anthony-Type Venturi Scrubbers."* *AIChE Journal*, Vol. 31, No. 12, pp. 1947–1959. DOI: `10.1002/aic.690311204`.
  - Viswanathan, S., Gnyp, A. W., & St. Pierre, C. C. (1997). *"Estimating Film Flow Rate in a Venturi Scrubber."* *Particulate Science and Technology*, Vol. 15, No. 1, pp. 65–76. DOI: `10.1080/02726359708906710`.
  - Viswanathan, S. (1997). *"Modeling of Venturi Scrubber Performance."* *Industrial & Engineering Chemistry Research*, Vol. 36, No. 10, pp. 4308–4317. DOI: `10.1021/ie970182y`.
  - **Azzopardi, B. J., Teixeira, S. F. C. F., Govan, A. H., & Bott, T. R. (1991).** *"An Improved Model for Pressure Drop in Venturi Scrubbers."* *Transactions of the Institution of Chemical Engineers, Part B: Process Safety and Environmental Protection*, **Vol. 69, No. B4, pp. 237–245**. *(Correction: `part-3-working-notes.md` `[S26]` mis-cited this as `Trans IChemE 69(A):54–64`.)*
  - Pulley, R. A. (1997). *"Modelling the Performance of Venturi Scrubbers."* *Chemical Engineering Journal*, Vol. 67, No. 1, pp. 9–18. DOI: `10.1016/S1385-8947(97)00014-4`.
  - McCoy, D. D., & Hanratty, T. J. (1977). *"Rate of Deposition of Droplets in Annular Two-Phase Flow."* *International Journal of Multiphase Flow*, Vol. 3, No. 4, pp. 319–331.
  - **Hay, K. J., Liu, Z.-C., & Hanratty, T. J. (1996).** *"Relation of Deposition Rate to Drop Size When the Rate Law Is Non-Linear."* *International Journal of Multiphase Flow*, **Vol. 22, No. 5, pp. 829–848**. *(Correction: `part-3-working-notes.md` `[S29]` mis-cited a non-existent `"Hay, Mylonas & Azzopardi 1996"` paper.)*
  - Gonçalves, J. A. S., Costa, M. A. M., Aguiar, M. L., & Coury, J. R. (2003, 2004). *"Atomization of Liquids in a Pease–Anthony Venturi Scrubber. Part I: Jet Dynamics"* & *"Part II: Droplet Dispersion."* *Journal of Hazardous Materials*, Vol. 97, pp. 267–283 & Vol. 116, pp. 147–157.
  - Silva, Â. M., Teixeira, J. C. F., & Teixeira, S. F. C. F. (2009). *"Experiments in a Large-Scale Venturi Scrubber: Part I: Pressure Drop"* & *"Part II: Droplet Size."* *Chemical Engineering and Processing: Process Intensification*, Vol. 48, No. 1, pp. 59–67 & 424–431.
  - Guerra, A. P., Guerra, V. G., Coury, J. R., & Gonçalves, J. A. S. (2011). *"Film Fraction in a Vertical Circular Venturi Scrubber."* *Journal of the Brazilian Society of Mechanical Sciences and Engineering*, Vol. 33 (Special Issue), pp. 233–236.
- **Mechanistic Synthesis (`H2` & §7 Row 1):**
  1. **Jet Penetration vs. Film Fraction (`[0.25, 0.40]`):** Guerra et al. (2011) (`20 mm` circular throat, $50\text{–}90\text{ m/s}$, $l_{\max}/D_t = 0.05\text{–}0.85$) and Viswanathan et al. (1983, 1997) establish that $l_{\max}/D_t \in [0.25, 0.40]$ is the **optimal relative jet penetration window** that *minimizes* initial wall impingement (yielding $f_{\text{film}} \approx 0.10\text{–}0.25$), whereas under-penetrating wall-wash or over-penetrating opposite-wall impingement produces $f_{\text{film}} \approx 0.30\text{–}0.55+$.
  2. **Why `0.30 * (0.08 / D_t)` (`types.go:407-409`) Lacks Physical Scaling:** Under McCoy & Hanratty (1977) and Hay, Liu & Hanratty (1996), turbulent core-droplet deposition onto the throat wall follows $1 - F(z) = (1 - F_0)\exp[-4(k_D/V_g)(z/D_t)]$, scaling with dimensionless aspect ratio **$L_t/D_t$**, not $D_t$ alone. Because `venturi.go:534` fixes $L_t = \max(0.08\text{ m}, 1.5 D_t)$, $L_t/D_t = 1.5$ is invariant for all $D_t \ge 5.33\text{ cm}$; hence `0.30 * (0.08 / D_t)` has neither a literature citation nor a turbulent-deposition scaling basis.
  3. **Cunningham-Slip Cause of `+30.3%` vs. `+19.5%` $d_{50}$ Shift:** At $d_p = 0.1453\text{–}0.1894\text{ µm}$ ($\text{Kn} \approx 0.70\text{–}0.91$), Davies slip drops from $C_c = 2.250$ to $1.934$, so $K_{po} \propto C_c(d_p) d_p^2 \propto d_p^{1.43}$, making a $30\%$ core-liquid reduction shift $d_{50}$ by $+30.3\%$ (`0.1453 -> 0.1894 µm`) rather than $1/\sqrt{0.70} - 1 = +19.5\%$.

### `[R-10b]` First-Principles Eductor / Coaxial Gas-Jet Mixing Throat Capture (`H8`)
- **Literature Basis:** Calvert, S., Goldshmid, J., Leith, D., & Mehta, D. (1972), *Scrubber Handbook*, APTD-1161; Hesketh, H. E. (1974), *Fine Particle Collection Efficiency Related to Pressure Drop*, *JAPCA* 24(10):939–942 — low-energy ejector/jet venturis operating at $< 2\text{–}4\text{ inWC}$ throat shear loss exhibit cut diameters $\ge 1.0\text{ µm}$ and low capture on $0.3\text{–}0.5\text{ µm}$ fume.
- **Exact `wood_salt_24` `eductor_dry_fan` Evaluation (`options.go:602-617`, `packet.go:117`):**
  - Quenched kiln gas $Q_q = 0.12055\text{ m}^3/\text{s}$ (`255.4 ACFM`) mixes with $380\text{ CFM}$ ($0.17934\text{ m}^3/\text{s}$) dry motive air in a $D_t = 4.50\text{"}$ ($0.1143\text{ m}$) vertical mixing throat ($v_{\text{th}} \approx 32.0\text{ m/s}$, $T_{\text{mix}} = 138.7\text{ °F} = 332.4\text{ K}$, diluted $L/G_{\text{mix}} \approx 0.00048\text{–}0.00058$ at $2.29\text{ GPM}$ throat spray).
  - Evaluating `kilnscrub`'s own Yung–Calvert Eq. 5-45 integration (`d_g = 0.55 µm, σ_g = 1.8`, plus `8.2%` Stage 3 polishing on `816.5 g/hr` $\text{NaCl}$ fume inlet):
    - **Passive gas-shear droplet (`159.3 µm` at `32 m/s`):** Stage 2 $\text{NaCl}$ capture falls from `78.5%` to **`25.9%`** ($L/D = 1.5$) or **`30.2%`** ($L/D = 6.0$), yielding **`522.9–555.5 g/hr`** stack $\text{NaCl}$ fume (**`3.56–3.79×`** the falsely reported `146.7 g/hr`).
    - **Even assuming `50 µm` fine droplets:** Stage 2 capture falls to **`38.7%–40.2%`**, yielding **`448.3–459.1 g/hr`** (**`3.06–3.13×`** the falsely reported `146.7 g/hr`).

---

## 3. Multi-Component Moist-Gas Slip and Bimodal Wood-Combustion Aerosols (`H9`, §5, §7 Row 6)

### `[R-11]` Kim et al. (2005); Rader (1990); Jennings (1988); Davies (1945)
- **Full Citations:**
  - Kim, J. H., Mulholland, G. W., Kukuck, S. R., & Pui, D. Y. H. (2005). *"Slip Correction Measurements of Certified PSL Nanoparticles..."* *Journal of Research of NIST*, Vol. 110, No. 1, pp. 31–54. DOI: `10.6028/jres.110.005`.
  - **Rader, Daniel J. (1990).** *"Momentum Slip Correction Factor for Small Particles in Nine Common Gases."* *Journal of Aerosol Science*, Vol. 21, No. 2, pp. 161–168. DOI: `10.1016/0021-8502(90)90001-E`. (Confirms universality of the free-molecular slip sum $\alpha + \beta \approx 1.647\text{–}1.657$ across air, $\text{O}_2$, $\text{CO}_2$, $\text{N}_2\text{O}$, $\text{Ar}$, $\text{He}$ when $\text{Kn}$ is defined via viscosity-based mean free path.)
  - Jennings, S. G. (1988). *"The Mean Free Path in Air."* *Journal of Aerosol Science*, Vol. 19, No. 2, pp. 159–166.
  - Davies, C. N. (1945). *"Definitive Equations for the Fluid Resistance of Spheres."* *Proc. Phys. Soc.*, Vol. 57, pp. 259–270 ($\alpha = 1.257, \beta = 0.40, \gamma = 1.10$, paired with Maxwell/Jennings viscosity mean free path).
- **Pure-Component and Stage 2 Mixture Mean Free Paths at $84.37\text{ °C}$ ($357.52\text{ K}$), $101.325\text{ kPa}$:**

| Gas / Mixture | $T$ $[\text{K}]$ | $\mu_G$ $[\text{Pa·s}]$ | $M$ $[\text{g/mol}]$ | $\lambda_{\text{Maxwell}}$ $[\text{nm}]$ | $\lambda_{\text{Jennings}}$ $[\text{nm}]$ |
|---|---|---|---|---|---|
| Dry Air ($23\text{ °C}$ reference) | 296.15 | $1.832\times 10^{-5}$ | 28.96 | 66.09 | 66.25 |
| Dry Air ($84.4\text{ °C}$) | 357.52 | $2.110\times 10^{-5}$ | 28.96 | 83.61 | 83.82 *(Willeke/Kim 0.491: 85.20)* |
| Pure $\text{H}_2\text{O(g)}$ steam ($84.4\text{ °C}$) | 357.52 | $1.178\times 10^{-5}$ | 18.02 | **59.19** | **59.34** |
| Pure $\text{CO}_2$ ($84.4\text{ °C}$) | 357.52 | $1.768\times 10^{-5}$ | 44.01 | **56.84** | **56.98** |
| Pure $\text{N}_2$ ($84.4\text{ °C}$) | 357.52 | $2.046\times 10^{-5}$ | 28.01 | 82.44 | 82.65 |
| Pure $\text{O}_2$ ($84.4\text{ °C}$) | 357.52 | $2.368\times 10^{-5}$ | 32.00 | 89.27 | 89.50 |
| **Stage 2 Quench Gas (`55.73% H2O`)** | **357.52** | **$1.604\times 10^{-5}$** | **23.51** | **70.55** | **70.72** |

  - At sea level, $\lambda_{\text{quench}} = 70.6\text{–}70.7\text{ nm}$ is only **$+7.0\%$** above `66.0 nm` (not $+29\%$), shifting `wood_salt_24` $\text{NaCl}$ capture by $< 0.3\text{ percentage points}$; at high altitude ($66.8\text{ kPa}$, `3,400 m`), $\lambda_{\text{quench}}$ expands to **$107.0\text{ nm}$** ($+62\%$).

### `[R-11b]` Bimodal Wood-Combustion Aerosol Size Distributions (§5 `venturi.go:614`)
- **Full Citations:**
  - U.S. EPA (2003). *AP-42: Compilation of Air Pollutant Emission Factors*, Fifth Edition, Chapter 1, Section 1.6: *"Wood Residue Combustion in Boilers"* (Sept. 2003), **Table 1.6-5** (*Cumulative Particle Size Distribution*).
  - Nussbaumer, Thomas (2003). *"Combustion and Co-combustion of Biomass: Fundamentals, Technologies, and Primary Measures for Emission Reduction."* *Energy & Fuels*, Vol. 17, No. 6, pp. 1510–1521. DOI: `10.1021/ef030031q`.
  - Tissari, J., Lyyränen, J., Hytönen, K., Sippula, O., Tapper, U., Frey, A., Saarnio, K., Pennanen, A. S., Hillamo, R., Salonen, R. O., Hirvonen, M.-R., & Jokiniemi, J. (2008). *"Fine Particle and Gas Emissions from Normal and Smoldering Wood Combustion in a Conventional Masonry Heater."* *Atmospheric Environment*, Vol. 42, No. 34, pp. 7862–7873. DOI: `10.1016/j.atmosenv.2008.07.019`.
  - Kleeman, M. J., Schauer, J. J., & Cass, G. R. (1999). *"Size and Composition Distribution of Fine Particulate Matter Emitted from Wood Burning, Meat Charbroiling, and Cigarettes."* *Environmental Science & Technology*, Vol. 33, No. 20, pp. 3516–3523 (already cited at `venturi.go:594`).
- **Grounding for `venturi.go:614` (`overallAsh`: $d_g = 1.5\text{ µm}, \sigma_g = 2.0$):** Wood combustion emits a bimodal aerosol comprising (1) a submicron soot/alkali-condensation mode ($0.05\text{–}0.4\text{ µm}$, modeled separately in `OverallWoodSmokePM25Efficiency` via Kleeman et al. 1999) and (2) a supermicron mechanically entrained mineral fly-ash mode ($\text{Ca/Si/Mg/Al}$ oxides spanning $1\text{–}30+\text{ µm}$; EPA AP-42 Table 1.6-5 stoker fly ash without reinjection has $94\%$ mass $> 1.0\text{ µm}$ and $84\%$ $> 2.5\text{ µm}$). Using $d_g = 1.5\text{ µm}, \sigma_g = 2.0$ for `overallAsh` conservatively represents the fine micron-scale tail of the mineral fly-ash mode that survives Stage 1 quench settling.

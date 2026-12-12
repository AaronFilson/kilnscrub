# 03 — Packed-Bed Mass Transfer, Polymer Aging, Irrigated Hydraulics, $\text{SO}_2$ Equilibria, and Particle Diffusion

**Applies to:** `H4` (`defaultPPCriticalSigmaNM = 0.0308` in `pkg/scrubber/packedbed.go:34-37`), `H5` ($\sigma_c$ table citation in `packedbed.go:35-40`), `H7` (Billet–Schultes constants in `packedbed.go:307-333`), `H11` (comment citations in `packedbed.go`), Section 4, Section 5 (`N2`–`N4`), and Section 7 (`Wilson–Geankoplis` `N1`, `Leva 1992` issue, `Seider` equations, `EPA Table B-1`).

---

## 1. Onda Critical Surface Tensions, Billet–Schultes Constants, and Modern Packing Models (`H5`, `H7`, `H11`)

### `[R-12]` Flagiello, D., Parisi, A., Lancia, A., & Di Natale, F. (2021); Billet & Schultes (1999); Wang, Song, Seibert & Rochelle (2016)
- **Full Citations:**
  - Flagiello, Domenico, Arianna Parisi, Amedeo Lancia, and Francesco Di Natale (2021). *"A Review on Gas-Liquid Mass Transfer Coefficients in Packed-Bed Columns."* *ChemEngineering*, Vol. 5, No. 3, Article 43 (MDPI Open Access). DOI: `10.3390/chemengineering5030043`.
  - Billet, R., and M. Schultes (1999). *"Prediction of Mass Transfer Columns with Dumped and Arranged Packings — Updated Summary of the Calculation Method of Billet and Schultes."* *Chemical Engineering Research and Design (Trans IChemE, Part A)*, Vol. 77, No. 6, pp. 498–504. DOI: `10.1205/026387699526520`.
  - Wang, Chao, Di Song, A. Frank Seibert, and Gary T. Rochelle (UT Austin Separations Research Program, 2016). *"Dimensionless Models for Predicting the Effective Area, Liquid-Film, and Gas-Film Mass-Transfer Coefficients of Packing."* *Industrial & Engineering Chemistry Research*, Vol. 55, No. 18, pp. 5373–5384. DOI: `10.1021/acs.iecr.6b00140`. (Confirms that modern random-packing wetted-area models depend on packing geometry/mixing-point density and liquid Weber/Reynolds numbers rather than Onda's 1968 static Zisman $\sigma_c$ exponential alone, and supports keeping Billet–Schultes 1999 as a packing-specific check alongside Onda's conservative $+30\%$ maldistribution margin.)
- **Verified Table 1 of Flagiello et al. (2021) — Onda Critical Surface Tension $\sigma_c$ (`H5`):**
  - **Ceramic:** $0.061\text{ N/m}$ ($61\text{ dyn/cm}$)
  - **Steel:** $0.075\text{ N/m}$
  - **Plastic:** $0.033\text{ N/m}$ ($33.0\text{ mN/m}$)
  - **Carbon:** $0.056\text{ N/m}$
  *(Confirms `H5`: `packedbed.go:35-40` and `scrubber_test.go:706` erroneously cite Perry's 8th Ed. Table 14-17, which is "Relative Fabricated Cost for Metals Used in Tray-Tower Construction".)*
- **Verified Table 4 of Flagiello et al. (2021) — Billet–Schultes Random-Packing Parameters (`H7`, `H11`):**

| Packing Type | Material | Size $[\text{mm}]$ | $a_n$ $[\text{m}^2/\text{m}^3]$ | $\varepsilon_p$ $[-]$ | $C_{L,\text{BS}}$ $[-]$ | $C_{V,\text{BS}}$ $[-]$ |
|---|---|---|---|---|---|---|
| Pall ring | Plastic (PP) | 25 | 225 | 0.887 | 0.905 | **0.446** |
| Pall ring | Plastic (PP) | 38 | 151.1 | 0.906 | 0.856 | **0.380** |
| Pall ring | Plastic (PP) | 50 | 111.1 | 0.919 | 1.139 | **0.368** |
| Raschig ring | Ceramic | 25 | 190 | 0.680 | 1.361 | **0.412** |
| Raschig ring | Ceramic | 15 | 312 | 0.690 | 1.276 | **0.401** |
| Raschig ring | Ceramic | 13 | 370 | 0.640 | 1.367 | **0.265** |
| Raschig ring | Ceramic | 38 | 118 | 0.680 | 1.536 | **0.230** |

  *(Confirms `H7` and `H11`: constants are in **Table 4**, not Table 1; 25 mm ceramic Raschig is `0.412`, not `0.410`; and `ComputeBilletSchultesGasHTU` applies `0.446` / `0.410` regardless of ring diameter, overstating $k_V$ by $0.410/0.265 = 1.55\times$ on 13 mm ceramic rings and pairing $C_V = 0.446$ with $a = 207\text{ m}^{-1}$ instead of $225\text{ m}^{-1}$.)*

---

## 2. Polypropylene Zisman Critical Surface Tension and Aqueous Thermal Aging (`H4`)

### `[R-13]` Shafrin (1999) in *Polymer Handbook*, 4th Ed.; Owens & Wendt (1969); Schonhorn & Sharpe (1965)
- **Full Citations:**
  - Shafrin, Elaine G. *"Critical Surface Tensions of Polymers."* In Brandrup, J., E. H. Immergut, and E. A. Grulke (Eds.), *Polymer Handbook*, 4th Edition, John Wiley & Sons, New York (1999), Section VI/521.
  - Owens, D. K., and R. C. Wendt (1969). *"Estimation of the Surface Free Energy of Polymers."* *Journal of Applied Polymer Science*, Vol. 13, No. 8, pp. 1741–1747. DOI: `10.1002/app.1969.070130815`.
  - Schonhorn, H., and L. H. Sharpe (1965). *"Surface Tension of Molten Polypropylene."* *Journal of Polymer Science Part B: Polymer Letters*, Vol. 3, No. 3, pp. 235–237.
  - Diversified Enterprises / Accu Dyne Test Reference Table (`https://www.accudynetest.com/polytable1.html`, ASTM D2578).
- **Verified Values & Polymer-Chemistry Evaluation of Hot Aqueous Conditioning:**
  1. **Virgin Isotactic Polypropylene (iPP) at $20\text{–}25\text{ °C}$:** Zisman critical surface tension $\gamma_c = \mathbf{29.0\text{–}31.0\text{ mN/m}}$ (`30.5 mN/m` compiled mean; *Polymer Handbook* up to `32 mN/m`).
  2. **Audit of `part-3-working-notes.md` `D9` Oxidation Claim:** `part-3-working-notes.md` (`[S31]`, line 30) both cited a non-bibliographic placeholder (*"e.g., J. Adhesion Sci. Technol. / Chalmers polymer surface characterization studies (2015–2024)"*) and claimed that `"hot alkaline/oxidative exposure rapidly conditions PP surfaces to 35–42 mN/m"`. In reality, commercial injection-molded PP tower packings are compounded with hindered-phenol/phosphite antioxidant stabilizers specifically to resist hot aqueous degradation, and a kiln scrubber column operates in **oxygen-depleted saturated flue gas** ($\sim 2.5\%\text{ O}_2$, $55.7\%\text{ H}_2\text{O}$) irrigated with mild `pH 8.0` $\text{NaHCO}_3$ (a non-oxidizing buffer, unlike chromic/nitric acid, ozone, or corona plasma). Actual wettability improvement of industrial PP Pall rings over multiple firings occurs primarily via **physical conditioning** (washing off mold-release oils and depositing hydrophilic aluminosilicate ash / carbonate micro-films), which is absent during Firing #1.
  3. **Verdict on `H4`:** Retaining virgin iPP $\sigma_c \approx 30.5\text{ mN/m}$ (`0.0305 N/m`, replacing uncited `0.0308` and placeholder `[S31]` with *Polymer Handbook* 4th Ed. / Owens & Wendt 1969) is conservative and physically sound for first-firing sizing (leaving `wood_salt_24`'s `1.55 m` bed height unchanged).

---

## 3. Perry's 8th Edition, EPA Table B-1, and Leva (1992) Flooding (`H11`, §4, §7)

### `[R-14]` Green, D. W., & Perry, R. H. (2008) — *Perry's Chemical Engineers' Handbook*, 8th Ed.
- **Verified Section 14 Locations:**
  - **Table 14-13 (pp. 14-60 to 14-61):** Ceramic Raschig rings: $1/2\text{"}$ ($13\text{ mm}$): $a_p = 370\text{ m}^2/\text{m}^3$, $\varepsilon = 64\%$, $F_p = 1900\text{ m}^{-1}$ (dry $1705\text{ m}^{-1}$); $1\text{"}$ ($25\text{ mm}$): $a_p = 190\text{ m}^2/\text{m}^3$, $\varepsilon = 74\%$, $F_p = 587\text{ m}^{-1}$ (dry $492\text{ m}^{-1}$); $1\text{"}$ plastic Pall rings: $a_p = 207\text{ m}^2/\text{m}^3$, $\varepsilon = 90\%$, $F_p = 55\text{ ft}^{-1}$ ($180\text{ m}^{-1}$; dry $52\text{ ft}^{-1} = 171\text{ m}^{-1}$).
  - **Table 14-16 & Eq. 14-166 (p. 14-79, NOT p. 14-59 as commented at `packedbed.go:290`):** *Glitsch's Rule of Thumb for Minimum Wetting Rate* — Unglazed ceramic $0.5\text{ m}^3/(\text{m}^2\cdot\text{h})$, PVC/CPVC $3.5$, Polypropylene $4.0$, PTFE $5.0$, scaled by $(200/a_p)^{0.5}$ and doubled for aqueous systems ($\sigma \approx 70\text{ mN/m}$).

### `[R-15]` U.S. EPA Air Pollution Control Cost Manual, 7th Ed. (2021), Sec. 5 Ch. 1, Table B-1 (§7 Row 8)
- **Full Citation:** U.S. EPA (2021). *EPA Air Pollution Control Cost Manual*, 7th Ed., Section 5, Chapter 1: *"Wet and Dry Scrubbers for Acid Gas Control"*, Appendix B, **Table B-1**.
- **Verified Entries:**
  - **5/8-inch Polypropylene Pall Rings:** $F_p = \mathbf{97\text{ ft}^{-1}}$ ($318.2\text{ m}^{-1}$, matching `318.0` in `pkg/studio/options.go:811`; specific area $320\text{–}361\text{ m}^2/\text{m}^3$, voidage $87\text{–}88\%$).
  - **1-inch Ceramic Raschig Rings:** $F_p = \mathbf{160\text{ ft}^{-1}}$ ($525\text{ m}^{-1}$; code uses Perry's conservative $179\text{ ft}^{-1} = 587\text{ m}^{-1}$).

### `[R-16]` Leva (1992); Seider, Seader, Lewin & Widagdo (2009); Haque & Palanki (2025) (`H11`, §4, §7 Rows 4–5)
- **Full Citations:**
  - Leva, Max (1992). *"Reconsider Packed-Tower Pressure-Drop Correlations."* *Chemical Engineering Progress*, **Vol. 88, No. 1 (January 1992)**, pp. 65–72. *(Resolves §7 Row 5: issue is **No. 1**, NOT `88(7)` as written in `packedbed.go:60, 89`.)*
  - Seider, W. D., J. D. Seader, D. R. Lewin, and S. Widagdo (2009). *Product and Process Design Principles*, 3rd Ed., Wiley, Ch. 19, Eq. 19.15–19.18 (and Seader, Henley & Roper, *Separation Process Principles*, 3rd Ed., 2011).
  - Haque, Md. Emdadul, and Srinivas Palanki (2025). *"Advanced Process Control Strategies for Efficient Methanol Production from Natural Gas."* *Processes*, Vol. 13, No. 2, Article 424. DOI: `10.3390/pr13020424`, Table 2. *(Confirms `H11`: `packedbed.go:62, 91` mislabels journal as "ChemEngineering 9:137".)*

---

## 4. Deep-Dive Audit of Open & Uncited Packed-Bed Correlations (§5 & §7 Row 7)

### `[R-17]` Wilson & Geankoplis (1966); Tardos, Abuaf & Gutfinger (1978); Otani, Kanaoka & Emi (1989) — New Finding `N1`
- **Full Citations:**
  - Wilson, E. J., and C. J. Geankoplis (1966). *"Liquid Mass Transfer at Very Low Reynolds Numbers in Packed Beds."* *Ind. Eng. Chem. Fundam.*, Vol. 5, No. 1, pp. 9–14. DOI: `10.1021/i160017a002`.
  - Tardos, G. I., Abuaf, N., & Gutfinger, C. (1978). *"Dust Deposition in Granular Bed Filters: Theories and Experiments."* *JAPCA*, Vol. 28, No. 4, pp. 354–363.
  - Otani, Y., Kanaoka, C., & Emi, H. (1989). *"Experimental Study of Aerosol Filtration by the Granular Bed Over a Wide Range of Reynolds Numbers."* *Aerosol Science and Technology*, Vol. 10, No. 3, pp. 463–474.
- **Quantitative Verification on `wood_salt_24` ($Re_p = 2,177$, $Z = 1.55\text{ m}$, $a_t = 207\text{ m}^{-1}$, $a_w/a_t = 0.416$):**
  - `PackedBedDiffusionEfficiency` (`packedbed.go:890-912`) applies Wilson & Geankoplis's creeping-flow branch $Sh = (1.09/\varepsilon)Pe^{1/3}$ (valid strictly for $0.0016 < Re < 55$) at $Re_p = 2,177$ ($40\times$ out of domain; moderate-$Re$ branch is $Sh = (0.250/\varepsilon)Re^{0.69}Sc^{1/3}$ for $55 < Re < 1500$) AND substitutes solid-sphere specific area $6(1-\varepsilon)/d_c = 23.62\text{ m}^{-1}$ instead of $207\text{ m}^{-1}$ ($8.76\times$ error).
  - Numerical impact across particle diameters:
    - $d_p = 0.05\text{ µm}$ ($Pe = 1.32\times 10^7$): coded `0.033%` vs. high-$Re$/true-area `1.022%` ($31\times$ underprediction).
    - $d_p = 0.10\text{ µm}$ ($Pe = 4.59\times 10^7$): coded `0.014%` vs. high-$Re$/true-area `0.447%`.
    - $d_p = 0.55\text{ µm}$ ($Pe = 5.60\times 10^8$): coded `0.003%` vs. high-$Re$/true-area `0.085%` (Stage 3's `8.2%` $\text{NaCl}$ polishing is dominated by Calvert curved-channel impaction rather than Brownian diffusion above $0.2\text{ µm}$).

### `[R-18]` Cornell, D., Knapp, W. G., & Fair, J. R. (1960) — New Finding `N2`
- **Full Citation:** Cornell, D., W. G. Knapp, and J. R. Fair (1960). *"Mass Transfer Efficiency — Packed Columns (Part 1)."* *Chem. Eng. Prog.*, Vol. 56, No. 7, pp. 68–74 (updated by Bolles & Fair 1982, *Chem. Eng.* 89(14):109–116).
- **Verdict:** Published equation $H_G = 0.011\,\psi_h\,Sc_G^{0.5}(D_{\text{col}}/12)^{1.11}(Z/10)^{0.33}/(L_m f_1 f_2 f_3)^{0.6}$ bears no resemblance to `packedbed.go:595` (`0.24*(d_p/0.0254)^0.35*(v_sup/1.5)^0.25*(0.003/l_flux)^0.20`).

### `[R-19]` Goldberg & Parker (1985); Johnstone, Read & Blankmeyer (1938); Hikita et al. (1977) — Quantitative $\text{SO}_2$ VLE Audit (`N3`)
- **Full Citations:**
  - **Goldberg, Robert N., & Parker, Vivian B. (1985).** *"Thermodynamics of Solution of $\text{SO}_2(\text{g})$ in Water and of Aqueous Sulfur Dioxide Solutions."* *Journal of Research of the National Bureau of Standards*, Vol. 90, No. 5, pp. 341–358 (Table 3).
  - Johnstone, H. F., Read, H. J., & Blankmeyer, H. C. (1938). *"Recovery of Sulfur Dioxide from Waste Gases: Equilibrium Partial Vapor Pressures over Solutions of the Ammonia–Sulfur Dioxide–Water System [and Sodium Sulfite–Bisulfite]."* *Industrial & Engineering Chemistry*, Vol. 30, No. 1, pp. 101–109.
  - Hikita, H., Asai, S., & Tsuji, T. (1977). *"Absorption of Sulfur Dioxide into Aqueous Sodium Hydroxide and Sodium Sulfite Solutions."* *AIChE Journal*, Vol. 23, No. 4, pp. 536–544.
  - Kohl, A. L., & Nielsen, R. B. (1997). *Gas Purification*, 5th Ed., Gulf Publishing, Ch. 7.
- **Exact Thermodynamic Evaluation at Hot-Sump State ($T = 84.37\text{ °C} = 357.52\text{ K}$):**
  - From Goldberg & Parker (1985) Table 3 at $298.15\text{ K}$ ($K_H = 1.23\text{ mol/(kg·atm)}, \Delta H^\circ = -26.15\text{ kJ/mol}$; $K_{a1} = 0.0139\text{ mol/kg}, \Delta H_1^\circ = -17.4\text{ kJ/mol}$; $K_{a2} = 6.5\times 10^{-8}\text{ mol/kg}, \Delta H_2^\circ = -12.1\text{ kJ/mol}$), van 't Hoff integration to $357.52\text{ K}$ yields:
    $$H_{\text{SO}_2}(84.4\text{ °C}) = \mathbf{0.2133\text{ M/atm}} \text{ ($5.8\times$ lower than at $25\text{ °C}$)}, \quad \text{p}K_{a1} = \mathbf{2.36}, \quad \text{p}K_{a2} = \mathbf{7.54}$$
  - Equilibrium $\text{SO}_2$ back-pressure $y_{\text{SO}_2}^* = [\text{SO}_2(\text{aq})]/H_{\text{SO}_2}$ over recirculated closed-loop sump liquor containing accumulated total $\text{S(IV)} = 0.05\text{–}0.50\text{ M}$:

| Sump $\text{pH}$ | $\alpha_0 = [\text{SO}_2(\text{aq})]/[\text{S(IV)}]$ | $y_{\text{SO}_2}^*$ at $0.05\text{ M S(IV)}$ | $y_{\text{SO}_2}^*$ at $0.20\text{ M S(IV)}$ | $y_{\text{SO}_2}^*$ at $0.50\text{ M S(IV)}$ |
|---|---|---|---|---|
| **6.0** *(allowed by `types.go:279`)* | $2.24\times 10^{-4}$ | **52.6 ppmv** | **210.2 ppmv** | **525.6 ppmv** |
| **6.5** *(Build Guide lower bound)* | $6.69\times 10^{-5}$ | **15.7 ppmv** | **62.7 ppmv** | **156.7 ppmv** |
| **7.0** | $1.79\times 10^{-5}$ | 4.2 ppmv | 16.8 ppmv | 42.0 ppmv |
| **8.0** *(nominal `SumpPHTarget`)* | $5.93\times 10^{-7}$ | **0.14 ppmv** | **0.56 ppmv** | **1.39 ppmv** |

  - **Verdict on `N3`:** At $\text{pH } 8.0$, $y_{\text{SO}_2}^* \le 1.4\text{ ppmv}$ is small (and Brokaw gas-film scaling gives $(D_{\text{HCl}}/D_{\text{SO}_2})^{2/3} = 1.212$, so `ntuActual / 1.45` includes a $\sim 20\%$ liquid-film allowance). Below $\text{pH } 7.0\text{–}7.2$, hot-sump bisulfite back-pressure pinches off $\text{SO}_2$ absorption completely (`210–526 ppmv` at `pH 6.0`), invalidating pH-independent `ntuSO2 = ntuActual / 1.45` (`packedbed.go:690`).

### `[R-20]` Robbins (1991) Irrigated Pressure Drop & Chevron Mist Eliminators (`N4`)
- **Full Citations:**
  - **Robbins, Lanny A. (1991).** *"Improve Pressure-Drop Prediction with a New Correlation."* *Chemical Engineering Progress*, Vol. 87, No. 5, pp. 87–91 (*Perry's 8th Ed.* Section 14, Eq. 14-149 to 14-152: $\Delta P_d = C_3 G_f^2 10^{C_4 L_f}$, $\Delta P_L = 0.4(L_f/20000)^{0.1}\Delta P_d^4$, $C_3 = 7.4\times 10^{-8}$, $C_4 = 2.7\times 10^{-5}$).
  - Calvert, S., Yung, S.-C., & Leung, S. (1975). *Entrainment Separators for Scrubbers — Final Report*, **EPA-650/2-74-119-b**.
- **Exact Numerical Benchmark on `wood_salt_24` (`1" PP Pall Rings`, $Z = 1.55\text{ m} = 5.085\text{ ft}$, $F_s = 1.255\text{ (ft/s)(lb/ft}^3)^{0.5}$, $L = 3,411\text{ lb/(hr·ft}^2)$):**
  - At dry packing factor $F_{pd} = 52\text{–}55\text{ ft}^{-1}$, Robbins (1991) yields $G_f = 1,995\text{–}2,052$, $L_f = 5,083\text{–}5,228$, dry $\Delta P_d = 0.295\text{–}0.312\text{ inWC/ft}$, and **irrigated $\Delta P_t = 0.413\text{–}0.443\text{ inWC/ft}$** (`1.40–1.42×` Robbins dry), totaling **$523.7\text{–}561.7\text{ Pa}$ (`2.10–2.25 inWC`)** across $1.55\text{ m}$ — agreeing within **$1\%\text{–}6\%$** with `packedbed.go:29`'s `1.70 × Ergun` (**$529.2\text{ Pa} = 2.12\text{ inWC}$**) at $53.6\%$ of flood, while noting that Robbins's $\Delta P_d^4 \propto G_f^8$ loading term rises steeply above $70\%$ flood where a fixed `1.70` multiplier underpredicts liquid holdup loading.
  - **3-pass chevron mist eliminator (`packedbed.go:25`):** True 3-pass chevron loss factor is $N \approx 3\text{–}10$ velocity heads (Koch-Glitsch *FLEXICHEVRON* / Munters / Perry's Sec. 14); `packedBedDemisterLossK = 55.0` is $5\text{–}10\times$ higher to yield a conservative $64.5\text{ Pa}$ ($0.26\text{ inWC}$) allowance at $1.71\text{ m/s}$ column face velocity.

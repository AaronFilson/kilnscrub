# S25 — Caleb Bell `chemicals` Reference Library: IAPWS-95 Water/Steam, IUPAC Weights, ATcT, Dipoles & Neufeld Collision Integral (MIT License)

- **Citation:** Bell, C., & Contributors (2016–2026). *chemicals: Chemical properties component of Chemical Engineering Design Library (ChEDL)*. GitHub: `CalebBell/chemicals`.
- **Canonical URL:** <https://github.com/CalebBell/chemicals>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `MIT` — MIT License (compatible with this MIT-licensed repository; full copyright & permission notice preserved below). Replaces copyrighted NIST Chemistry WebBook SRD 69 (`15 U.S.C. § 290e`) for water/steam saturation properties, molar masses, dipoles, and methane LHV.
- **Inventory Items Covered:** `U0031` (dipoles), `U0032` (Neufeld collision integral), `U0054`, `U0058`, `U0095`, `U0096`, `U0097`, `U0098`, `U0118`, `U0122`, `U0128`, `U0340`–`U0343`, `U0362`–`U0364`, `U0366`, `U0369`, `U0461`, `U0470`, `U0973`, `U0981`, `U0985`, `U1114`–`U1116`, `U1119`, `U1123`, `U1213`–`U1215`, `U1217`.

## Verbatim MIT License Notice (`CalebBell/chemicals/LICENSE.txt`)

```text
MIT License

Copyright (C) 2016, 2017, 2018, 2019, 2020, 2021 Caleb Bell <Caleb.Andrew.Bell@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## 1. Exact IAPWS-95 Water/Steam Constants & Saturation Table (`chemicals/iapws.py`, Wagner & Pruß 2002)

Verbatim constants from `chemicals/iapws.py`:
- `iapws95_R = 461.51805` J/(kg·K) *(matches `U0366` `rVapor = 461.5` in `frugal.go:676`)*
- `iapws95_MW = 18.015268` g/mol *(matches `U0461`, `U0981`, `U1217`)*
- `iapws95_Tc = 647.096` K, `iapws95_Pc = 22064000.0` Pa, `iapws95_rhoc = 322.0` kg/m³, `iapws95_Tt = 273.16` K

Exact saturation table evaluated directly from `chemicals/iapws.py` Helmholtz EOS (`273.16–453.15 K`):

| $T$ (K) | $T$ (°C) | $P_{\text{sat}}$ (Pa) | $\rho_L$ (kg/m³) | $h_f$ (kJ/kg) | $h_g$ (kJ/kg) | $h_{fg}$ (kJ/kg) | $s_f$ (kJ/(kg·K)) | $c_{p,L}$ (kJ/(kg·K)) | $c_{p,V}$ (kJ/(kg·K)) |
|---|---|---|---|---|---|---|---|---|---|
| 273.16 | 0.01 | 611.65 | 999.793 | 0.001 | 2500.915 | 2500.915 | 0.0000 | 4.2199 | 1.8844 |
| 293.15 | 20.00 | 2339.32 | 998.162 | 83.914 | 2537.433 | 2453.519 | 0.2965 | 4.1844 | 1.9059 |
| 298.15 | 25.00 | 3169.93 | 997.003 | 104.829 | 2546.505 | 2441.676 | 0.3672 | 4.1816 | 1.9118 |
| 313.15 | 40.00 | 7384.94 | 992.175 | 167.533 | 2573.510 | 2405.977 | 0.5724 | 4.1796 | 1.9314 |
| 333.15 | 60.00 | 19946.43 | 983.160 | 251.180 | 2608.835 | 2357.655 | 0.8313 | 4.1851 | 1.9648 |
| 343.15 | 70.00 | 31200.93 | 977.734 | 293.065 | 2626.096 | 2333.031 | 0.9551 | 4.1902 | 1.9862 |
| 353.15 | 80.00 | 47414.47 | 971.766 | 335.012 | 2643.016 | 2308.004 | 1.0756 | 4.1969 | 2.0120 |
| 363.15 | 90.00 | 70181.77 | 965.295 | 377.039 | 2659.530 | 2282.491 | 1.1929 | 4.2053 | 2.0429 |
| 373.15 | 100.00 | 101418.00 | 958.349 | 419.166 | 2675.570 | 2256.404 | 1.3072 | 4.2157 | 2.0800 |
| 393.15 | 120.00 | 198674.42 | 943.107 | 503.812 | 2705.926 | 2202.114 | 1.5279 | 4.2435 | 2.1770 |
| 413.15 | 140.00 | 361539.10 | 926.134 | 589.162 | 2733.443 | 2144.281 | 1.7392 | 4.2826 | 2.3109 |
| 433.15 | 160.00 | 618234.62 | 907.450 | 675.473 | 2757.441 | 2081.968 | 1.9426 | 4.3354 | 2.4883 |
| 453.15 | 180.00 | 1002810.54 | 886.999 | 763.054 | 2777.215 | 2014.161 | 2.1392 | 4.4050 | 2.7129 |

- **Verification of `shomate.go:300` `WaterPsat` 5th-degree residual polynomial (`U0096`):** Against exact `iapws95_Psat`, raw Wagner–Pruß (1993) Eq. 2.5 auxiliary error reaches `4.76e-5` (at 330 K); applying the coded 5th-degree polynomial reduces relative error to **`<= 1.01e-7`** across 300–373.15 K (matching the code comment's `<= 2e-7` claim) -> **MATCH**.
- **Verification of `frugal.go:655-657` `satSteamProps` fits across 80–180 °C (`U0362`, `U0363`, `U0364`):**
  - `hf = 4.180*tC + 0.00022*tC²`: `+0.24%` (80 °C), `+0.25%` (100 °C), `-0.04%` (150 °C), **`-0.46%` (180 °C)** (exceeds comment's `<0.25%` above ~165 °C -> **PARTIAL**).
  - `hg = 2504.0 + 1.84*tC - 0.00124*tC²`: `+0.01%` (80 °C), `0.00%` (100 °C), `+0.22%` (150 °C), **`+0.64%` (180 °C)** (exceeds `<0.25%` above ~152 °C -> **PARTIAL**).
  - `sf = 4.190*ln(tK/273.15)`: `+0.07%` (80 °C), `-0.01%` (100 °C), `-0.42%` (150 °C), **`-0.85%` (180 °C)** (exceeds `<0.25%` above ~132 °C -> **PARTIAL**).
- **Water constants verified directly from table above:** `U0097` (`2441.676 × 18.015268 = 43,987.45 J/mol` vs `43,987.9`), `U0098` (`4.1816 × 18.015268 = 75.333` vs `75.34`), `U0118` (`998.162` vs `998.2`), `U0122` (`998.2` vs `1000`), `U0128` (`2308.0` @ 80 °C vs `2310`), `U0369`/`U1214` (`4.1844` @ 20 °C vs `4.186`), `U0470`/`U0973` (`2256.4` @ 100 °C vs `2260`), `U0985` (`2333–2358` @ 60–70 °C vs `2340`), `U1213` (`1.884–1.906` @ 0–20 °C vs `1.890`), `U1215` (`2500.9` @ 0.01 °C vs `2501.0`).

## 2. Verbatim IUPAC Standard Atomic Weights (`chemicals/elements.py`)

| Element | Symbol | Atomic Weight (g/mol) |
|---|---|---|
| Hydrogen | H | `1.00794` |
| Carbon | C | `12.0107` |
| Nitrogen | N | `14.0067` |
| Oxygen | O | `15.9994` |
| Sodium | Na | `22.98977` |
| Sulfur | S | **`32.065`** |
| Chlorine | Cl | `35.453` |
| Potassium | K | `39.0983` |
| Calcium | Ca | `40.078` |

Exact derived molar masses (matching code to 6–7 digits): S `32.065` (`U0058` -> **MATCH**), H₂O `18.01528`, HCl `36.46094` (`U1114`), NaCl `58.44277` (`U0340`, `U1115`), SO₂ `64.0638` (`U1119`), Ca(OH)₂ `74.09268` (`U0342`), NaHCO₃ `84.00661` (`U1116`), Na₂CO₃ `105.98844` (`U0341`), Na₂SO₃ `126.04274` (`U1123`), K₂CO₃ `138.2055` (`U0343`).

## 3. Verbatim Argonne ATcT 1.112 Gas-Phase Enthalpies of Formation (`chemicals/Reactions/ATcT 1.112 (g).tsv`)

```text
CAS       Chemical        Formula   Hfg_0K    Hfg (298.15 K, J/mol)  uncertainty
74-82-8   Methane         CH4 (g)   -66564    -74534                 57
124-38-9  Carbon dioxide  CO2 (g)   -393108   -393474                15
7732-18-5 Water           H2O (g)   -238919   -241822                27
7782-44-7 Oxygen molecule O2 (g)    0         0                      0
```

Reaction `CH₄(g) + 2 O₂(g) → CO₂(g) + 2 H₂O(g)`:
`LHV(CH₄, 298.15 K) = -(-393,474 + 2 × (-241,822) - (-74,534)) = 802,584 J/mol` (code `U0054` `802,300 J/mol`, `-0.035%` -> **MATCH**).

## 4. Verbatim Dipole Moments (`chemicals/Misc/cccbdb.nist.gov Dipoles.csv`) & Inorganic Critical Data (`Mathews1972InorganicCriticalProps.tsv`, `Yaws Collection.tsv`)

- **Dipoles (Debye):** `N₂ = 0`, `CO₂ = 0`, `O₂ = 0`, `H₂O = 1.85`, `HCl = 1.08`, `SO₂ = 1.63` — **EXACT MATCH** to `shomate.go` (`U0095`) and `packedbed.go` (`U0031`).
- **SO₂ Critical Constants:** Mathews (1972): `Tc = 430.8 K, Pc = 7,884,098.25 Pa, Zc = 0.268`; Yaws: `Tc = 430.75 K, Pc = 7,884,000 Pa` — matches `shomate.go:103-105` (`430.8, 7884000, 0.269`).

## 5. Verbatim Neufeld, Janzen & Aziz (1972) Collision Integral (`chemicals/lennard_jones.py`, `collision_integral_Neufeld_Janzen_Aziz`)

```python
# For l == 1 and s == 1 (diffusion collision integral Omega_D):
A, B, C, D, E, F, G, H = 1.06036, 0.1561, 0.193, 0.47635, 1.03587, 1.52996, 1.76474, 3.89411
# Omega_D = A / T*^B + C / exp(D*T*) + E / exp(F*T*) + G / exp(H*T*)
```

Matches all 8 coefficients in `pkg/scrubber/packedbed.go:299-302` (`U0032` -> **PARTIAL**; the 8 Neufeld coefficients match verbatim, while the `0.00266` Chapman–Enskog prefactor and `0.19 delta²/T*` Brokaw polar term are from Poling et al. Sec. 11-4, a copyrighted handbook not added to the repo).

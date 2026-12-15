# S02 — U.S. Standard Atmosphere, 1976 (NOAA / NASA / USAF)

- **Citation:** National Oceanic and Atmospheric Administration (NOAA), National Aeronautics and Space Administration (NASA), and United States Air Force (USAF). *U.S. Standard Atmosphere, 1976*. Report **NOAA-S/T 76-1562** / **NASA-TM-X-74335**, U.S. Government Printing Office, Washington, D.C. (October 1976).
- **Canonical URLs:**
  - Record: <https://ntrs.nasa.gov/citations/19770009539>
  - Direct PDF: <https://ntrs.nasa.gov/api/citations/19770009539/downloads/19770009539.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105.
- **Verified NASA NTRS Rights Metadata:** `determinationType = "GOV_PUBLIC_USE_PERMITTED"`, `containsThirdPartyMaterial = False`.
- **How Read:** Original 1976 printed pages visually verified from PDF pages 18 (p. 2), 19 (p. 3), 26 (p. 10), 28 (p. 12), 68 (p. 53), and 69 (p. 54), and independently cross-checked numerically with MIT `fluids/atmosphere.py` (`S26`).
- **Inventory Items Covered:** `U0014`, `U0059`, `U0115`, `U0116`, `U0323`, `U0327`, `U0329`, `U0338`, `U1216`, `U1353`.

## Verbatim Adopted Constants — Table 2 (Printed p. 2, PDF p. 18)

| Symbol | Adopted Value | Quantity |
|---|---|---|
| $R^*$ | $8.31432 \times 10^3\text{ N}\cdot\text{m}/(\text{kmol}\cdot\text{K})$ | Gas constant (1962/1976 Standard) |
| $g_0$ | $9.80665\text{ m/s}^2$ | Sea-level acceleration of gravity |
| $g_0'$ | $9.80665\text{ m}^2/(\text{s}^2\cdot\text{m}')$ | Geopotential dimensional constant |
| $P_0$ | $1.013250 \times 10^5\text{ N/m}^2$ (or Pa) | Standard sea-level atmospheric pressure |
| $r_0$ | $6.356766 \times 10^3\text{ km}$ | Effective Earth radius |
| $T_0$ | $288.15\text{ K}$ | Sea-level kinetic temperature |
| $\gamma$ | $1.40$ (dimensionless) | Ratio of specific heats $c_p/c_v$ |
| $L_{M,0}$ | $-6.5\text{ K/km}'$ ($0$ to $11\text{ km}'$, Table 4, p. 3) | Tropospheric molecular-scale temperature gradient |

## Verbatim Sea-Level Dry Air Composition — Table 3 (Printed p. 3, PDF p. 19)

| Gas species | Molecular weight $M_i$ (kg/kmol) | Fractional volume $F_i$ (dimensionless) |
|---|---|---|
| $\text{N}_2$ | 28.0134 | 0.78084 |
| $\text{O}_2$ | 31.9988 | 0.209476 |
| $\text{Ar}$ | 39.948 | 0.00934 |
| $\text{CO}_2$ | 44.00995 | 0.000314 |
| $\text{Ne}$ | 20.183 | 0.00001818 |
| $\text{He}$ | 4.0026 | 0.00000524 |
| $\text{Kr}$ | 83.80 | 0.00000114 |
| $\text{Xe}$ | 131.30 | 0.000000087 |
| $\text{CH}_4$ | 16.04303 | 0.000002 |
| $\text{H}_2$ | 2.01594 | 0.0000005 |

Summing $\sum F_i M_i$ gives the standard sea-level dry air mean molecular weight $M_0 = \mathbf{28.9644\text{ kg/kmol}}$ ($0.0289644\text{ kg/mol}$). Note on combustion air ratio (`U0059`): $(\text{N}_2 + \text{Ar} + \text{CO}_2)/\text{O}_2 = (0.78084 + 0.00934 + 0.000314)/0.209476 = 3.7737$, and inert $\text{N}_2 + \text{Ar} = 79.018\%$ vs. $\text{O}_2 = 20.948\%$ (commonly rounded in combustion engineering to $79\% / 21\% = 3.7619$).

## Verbatim Hydrostatic Pressure Equation — Eq. (33a) (Printed p. 12, PDF p. 28)

> "Two forms result from this integration, one for the case when $L_{M,b}$ for a particular layer is not equal to zero, and the other when the value $L_{M,b}$ is zero. The first of these two expressions is
> $$P = P_b \cdot \left[\frac{T_{M,b}}{T_{M,b} + L_{M,b} \cdot (H - H_b)}\right]^{\frac{g_0' \cdot M_0}{R^* \cdot L_{M,b}}} \qquad (33\text{a})$$
> The reference-level value for $P_b$ for $b = 0$ is the defined sea-level value, $P_0 = 101325.0\text{ N/m}^2$ ($1013.250\text{ mb}$)."

## Verbatim Table I Rows — Geometric / Geopotential Altitude (Printed pp. 53–54, PDF pp. 68–69)

| Printed Table | Altitude $Z$ (m) | $H$ (m) | $T$ (K) | Pressure $P$ (mb) | $P$ (Pa) | Density $\rho$ (kg/m³) |
|---|---|---|---|---|---|---|
| Table I (p. 53) | 0 | 0 | 288.150 | $1.01325 \times 10^3$ | 101,325 | 1.2250 |
| Table I (p. 53) | 1,350 | 1,350 | 279.377 | $8.6127 \times 10^2$ | **86,127** | 1.0740 |
| Table I (p. 53) | 1,600 | 1,600 | 277.753 | $8.3527 \times 10^2$ | **83,527** | 1.0476 |
| Table I (p. 53) | 1,650 | 1,650 | 277.428 | $8.3015 \times 10^2$ | **83,015** | 1.0424 |
| Table I (p. 53) | 1,700 | 1,700 | 277.103 | $8.2505 \times 10^2$ | **82,505** | 1.0372 |
| Table I (p. 53) | 1,800 | 1,799 | 276.453 | $8.1494 \times 10^2$ | **81,494** | 1.0269 |
| Table I (p. 54) | 3,402 | 3,400 | 266.050 | $6.6615 \times 10^2$ | **66,615** | 0.87226 |

Evaluating Eq. (33a) exactly at geometric altitudes (`H = r_0 Z / (r_0 + Z)`):
- `Z = 1,350 m` (Kathmandu): $P = 86,127.1\text{ Pa}$ vs. coded `86,200 Pa` (`+0.08%`, `U0323` -> **MATCH**)
- `Z = 1,650 m` (Tonalá/Puebla): $P = 83,015.5\text{ Pa}$ vs. coded `83,000 Pa` (`-0.02%`, `U0327` -> **MATCH**)
- `Z = 3,400 m` (Cusco/Altiplano): $P = 66,630.6\text{ Pa}$ vs. coded `66,800 Pa` (`+0.25%`, `U0329`, `U1353` -> **MATCH**)
- `Z = 1,660 m` / `1,795 m` (Nairobi, `U0338`): Eq. (33a) gives **$82,913\text{ Pa}$** at `1,660 m` (vs. coded `83,500 Pa`, which instead corresponds to `1,603 m`, `+0.71%` high) and **$81,545\text{ Pa}$** at `1,795 m` (matching the code comments' `81.5 kPa` at `1,795 m` to `-0.05%`) -> **PARTIAL** (internal discrepancy between coded `83,500 Pa` / `1,660 m` and comment `81.5 kPa` / `1,795 m`).

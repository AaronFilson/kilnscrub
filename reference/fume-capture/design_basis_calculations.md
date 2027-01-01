# Design-basis calculations (coordinator, first-hand)

Produced by `tools/design_basis_calc.py` (see its header for inputs and meaning). The table-2 and table-3 rows of source A-02 used here were read from the page images by the coordinator and agree with the FIGURE-READ lines in `tin_vapor_pressure_and_rates.md`. Sections 3, 4 and the last column of 5 are equilibrium saturation upper bounds, not predictions: they assume the whole exhaust stream is saturated with SnO over pure SnO2 at the stated temperature.

## 1. SnO2(s) = SnO(g) + 1/2 O2, recomputed from A-02 Tables 2 and 3

| T (degC) | K1 (atm^1.5) | p(SnO) air, pO2 0.21 (atm) | mg Sn/Nm3 air | mg Sn/Nm3 pO2 0.05 | mg Sn/Nm3 pO2 0.01 | K1 if dfH(SnO)=2.5 kK |
|---|---|---|---|---|---|---|
| 900 | 4.16e-13 | 9.08e-13 | 4.81e-06 | 9.86e-06 | 2.2e-05 | 4.53e-13 |
| 1000 | 4.36e-11 | 9.51e-11 | 0.000504 | 0.00103 | 0.00231 | 4.71e-11 |
| 1100 | 2.27e-09 | 4.96e-09 | 0.0263 | 0.0538 | 0.12 | 2.44e-09 |
| 1200 | 6.81e-08 | 1.48e-07 | 0.786 | 1.61 | 3.6 | 7.28e-08 |
| 1250 | 3.13e-07 | 6.83e-07 | 3.62 | 7.42 | 16.6 | 3.34e-07 |
| 1300 | 1.3e-06 | 2.84e-06 | 15.1 | 30.8 | 69 | 1.39e-06 |

## 2. Reduction limit: Sn(l)/SnO2 oxygen pressure and the largest p(SnO) over SnO2

| T (degC) | pO2 at Sn(l)/SnO2, A-02 (atm) | same, USBM emf eq. G-02 (atm; fitted 815-1237 K) | max p(SnO) = K1/sqrt(pO2) (atm) | mg Sn/Nm3 at that maximum | ratio to air value |
|---|---|---|---|---|---|
| 900 | 1.74e-15 | 1.58e-15 | 9.98e-06 | 52.8 | 1.1e+07 |
| 1000 | 1.74e-13 | 1.67e-13 | 0.000104 | 553 | 1.1e+06 |
| 1100 | 8.75e-12 | 9.01e-12 | 0.000768 | 4.07e+03 | 1.55e+05 |
| 1200 | 2.56e-10 | 2.82e-10 | 0.00425 | 2.25e+04 | 2.87e+04 |
| 1250 | 1.17e-09 | 1.33e-09 | 0.00917 | 4.86e+04 | 1.34e+04 |
| 1300 | 4.82e-09 | 5.7e-09 | 0.0188 | 9.94e+04 | 6.6e+03 |

## 3. Saturation upper bound on tin leaving the kiln, oxidizing firing

Kiln exhaust flow and oxygen fraction are the model's own values for each preset at its peak temperature.
Bound = p(SnO)/1 atm x molar flow x 118.71 g/mol, with p(SnO) = K1(T)/sqrt(x_O2).

| Preset | Peak T (degC) | Exhaust (mol/s) | Exhaust (Nm3/h) | O2 fraction | p(SnO) sat. (atm) | mg Sn/Nm3 | g Sn per hour at peak, if saturated |
|---|---|---|---|---|---|---|---|
| electric_raku_6 | 999 | 0.222 | 17.9 | 0.045 | 1.96e-10 | 0.00104 | 1.86e-05 |
| gas_soda_14 | 1288 | 0.937 | 75.6 | 0.045 | 4.38e-06 | 23.2 | 1.75 |
| wood_salt_24 | 1316 | 2.093 | 168.9 | 0.042 | 9.68e-06 | 51.3 | 8.66 |
| coop_wood_48 | 1316 | 4.186 | 337.8 | 0.042 | 9.68e-06 | 51.3 | 17.3 |
| foundry_glass_16 | 1204 | 1.317 | 106.3 | 0.045 | 3.7e-07 | 1.96 | 0.208 |
| bourry_wood_20 | 1305 | 1.509 | 121.8 | 0.016 | 1.17e-05 | 62 | 7.55 |
| portable_wood_6 | 1305 | 1.508 | 121.7 | 0.016 | 1.17e-05 | 62 | 7.54 |

## 4. Same bound at fixed temperatures for one kiln (gas_soda_14 exhaust flow and O2 fraction)

Exhaust 0.937 mol/s, O2 fraction 0.045.

| T (degC) | g Sn/h oxidizing, saturated | g Sn/h at the Sn(l)/SnO2 limit, saturated |
|---|---|---|
| 900 | 7.87e-07 | 3.99 |
| 1000 | 8.24e-05 | 41.8 |
| 1100 | 0.0043 | 307 |
| 1200 | 0.129 | 1.7e+03 |
| 1250 | 0.592 | 3.67e+03 |
| 1300 | 2.46 | 7.51e+03 |

## 5. Reducing gas: p(SnO) over SnO2 against the CO/CO2 ratio

CO + 1/2 O2 = CO2 with log K = logKf(CO2) - logKf(CO) from NIST-JANAF (sources G-06, G-07), so
sqrt(pO2) = (CO2/CO)/K_CO and p(SnO) = K1 x K_CO x (CO/CO2), up to the ratio at which SnO2 reduces to liquid tin.

| T (K) | T (degC) | CO/CO2 at the Sn(l)/SnO2 limit | mg Sn/Nm3 at CO/CO2 = 0.001 | 0.01 | 0.05 | 0.1 | g Sn/h at 0.01, gas_soda_14 flow, if saturated |
|---|---|---|---|---|---|---|---|
| 1200 | 927 | 0.216 | 0.479 | 4.79 | 24 | 47.9 | 0.362 |
| 1300 | 1027 | 0.209 | 4.67 | 46.7 | 233 | 467 | 3.53 |
| 1400 | 1127 | 0.205 | 32.2 | 322 | 1.61e+03 | 3.22e+03 | 24.4 |
| 1500 | 1227 | 0.202 | 170 | 1.7e+03 | 8.5e+03 | 1.7e+04 | 129 |
| 1600 | 1327 | 0.199 | 720 | 7.2e+03 | 3.6e+04 | 7.2e+04 | 544 |

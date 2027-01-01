# Zinc design-basis calculations (coordinator's first-hand calculation)

Produced by `tools/zinc_design_basis_calc.py`. Inputs: the Gibbs-energy-function rows for O2(g), Zn(l), Zn(g), ZnO(s) and ZnO(g) in Table 2 and the enthalpies of formation in Table 3 of Lamoreaux, Hildenbrand and Brewer (1987), source A-02, read from the page images (PDF pages 6 and 8); NIST-JANAF log Kf for CO and CO2 (sources G-06, G-07); and the project model's exhaust flow and oxygen fraction for each kiln preset. Values read from A-02 (dfH298/R in kK): Zn(g) 15.69, ZnO(s) -42.15, ZnO(g) 10.9.

Every figure below assumes pure zinc oxide at unit activity and a gas stream fully saturated with zinc at the stated temperature. Zinc dissolved in a glaze melt, or bound as silicate or aluminate, has a lower activity, and a kiln exhaust is not saturated. These are upper bounds, not predictions. Section 0 is a check: the same tables put zinc's vapor pressure at 0.986 atm at 907 degC, its boiling point.

## 0. Check of the tabulated functions: boiling point of zinc

Zn(l) = Zn(g) from the same tables; zinc should reach 1 atm near its boiling point.

| T (K) | T (degC) | p(Zn) over liquid zinc (atm) |
|---|---|---|
| 1000 | 727 | 0.117 |
| 1100 | 827 | 0.417 |
| 1150 | 877 | 0.723 |
| 1180 | 907 | 0.986 |
| 1200 | 927 | 1.2 |

## 1. ZnO(s) = Zn(g) + 1/2 O2 and ZnO(s) = ZnO(g), from A-02 Tables 2 and 3

| T (degC) | K1 (atm^1.5) | p(Zn) in air, pO2 0.21 (atm) | mg Zn/Nm3 air | mg Zn/Nm3 pO2 0.05 | mg Zn/Nm3 pO2 0.01 | p(ZnO gas) (atm) | mg Zn/Nm3 as ZnO gas |
|---|---|---|---|---|---|---|---|
| 900 | 5.56e-11 | 1.21e-10 | 0.000354 | 0.000725 | 0.00162 | 2.77e-11 | 8.08e-05 |
| 1000 | 2.44e-09 | 5.33e-09 | 0.0155 | 0.0318 | 0.0712 | 8.74e-10 | 0.00255 |
| 1100 | 6.12e-08 | 1.34e-07 | 0.39 | 0.798 | 1.79 | 1.65e-08 | 0.0481 |
| 1200 | 9.82e-07 | 2.14e-06 | 6.25 | 12.8 | 28.6 | 2.07e-07 | 0.603 |
| 1250 | 3.42e-06 | 7.47e-06 | 21.8 | 44.6 | 99.8 | 6.45e-07 | 1.88 |
| 1300 | 1.1e-05 | 2.4e-05 | 69.9 | 143 | 320 | 1.87e-06 | 5.44 |

## 2. Saturation upper bound on zinc leaving the kiln, oxidizing firing

Kiln exhaust flow and oxygen fraction are the model's own values for each preset at its peak temperature.
Bound = (p(Zn) + p(ZnO gas))/1 atm x molar flow x 65.38 g/mol, with p(Zn) = K1(T)/sqrt(x_O2).

| Preset | Peak T (degC) | Exhaust (mol/s) | Exhaust (Nm3/h) | O2 fraction | p(Zn)+p(ZnO) sat. (atm) | mg Zn/Nm3 | g Zn per hour at peak, if saturated |
|---|---|---|---|---|---|---|---|
| electric_raku_6 | 999 | 0.222 | 17.9 | 0.045 | 1.19e-08 | 0.0348 | 0.000622 |
| gas_soda_14 | 1288 | 0.937 | 75.6 | 0.045 | 4.07e-05 | 119 | 8.98 |
| wood_salt_24 | 1316 | 2.093 | 168.9 | 0.042 | 7.82e-05 | 228 | 38.5 |
| coop_wood_48 | 1316 | 4.186 | 337.8 | 0.042 | 7.82e-05 | 228 | 77 |
| foundry_glass_16 | 1204 | 1.317 | 106.3 | 0.045 | 5.43e-06 | 15.8 | 1.68 |
| bourry_wood_20 | 1305 | 1.509 | 121.8 | 0.016 | 9.84e-05 | 287 | 34.9 |
| portable_wood_6 | 1305 | 1.508 | 121.7 | 0.016 | 9.84e-05 | 287 | 34.9 |

## 3. Reducing gas: p(Zn) over ZnO against the CO/CO2 ratio

CO + 1/2 O2 = CO2 with log K = logKf(CO2) - logKf(CO) from NIST-JANAF (sources G-06, G-07), so
sqrt(pO2) = (CO2/CO)/K_CO and p(Zn) = K1 x K_CO x (CO/CO2).  K3 = K1 x K_CO is the constant of
ZnO(s) + CO = Zn(g) + CO2.  Above the boiling point of zinc no liquid forms, so the only cap is the total pressure.

| T (K) | T (degC) | K3 = p(Zn) x CO2/CO (atm) | p(Zn) at CO/CO2 = 0.001 (atm) | 0.01 | 0.1 | mg Zn/Nm3 at 0.001 | 0.01 | 0.1 | ratio of p(Zn) at 0.01 to the value in air |
|---|---|---|---|---|---|---|---|---|---|
| 1200 | 927 | 0.00943 | 9.43e-06 | 9.43e-05 | 0.000943 | 27.5 | 275 | 2.75e+03 | 2.64e+05 |
| 1300 | 1027 | 0.0401 | 4.01e-05 | 0.000401 | 0.00401 | 117 | 1.17e+03 | 1.17e+04 | 3.01e+04 |
| 1400 | 1127 | 0.137 | 0.000137 | 0.00137 | 0.0137 | 401 | 4.01e+03 | 4.01e+04 | 4.69e+03 |
| 1500 | 1227 | 0.398 | 0.000398 | 0.00398 | 0.0398 | 1.16e+03 | 1.16e+04 | 1.16e+05 | 940 |
| 1600 | 1327 | 1.01 | 0.00101 | 0.0101 | 0.101 | 2.93e+03 | 2.93e+04 | 2.93e+05 | 231 |

## 4. Saturation upper bound under reduction for one kiln (gas_soda_14 exhaust flow, 0.937 mol/s)

| T (K) | T (degC) | g Zn/h oxidizing (model O2 fraction 0.045), saturated | g Zn/h at CO/CO2 = 0.001 | 0.01 | 0.1 |
|---|---|---|---|---|---|
| 1200 | 927 | 0.000187 | 2.08 | 20.8 | 208 |
| 1300 | 1027 | 0.00679 | 8.84 | 88.4 | 884 |
| 1400 | 1127 | 0.147 | 30.3 | 303 | 3.03e+03 |
| 1500 | 1227 | 2.11 | 87.7 | 877 | 8.77e+03 |
| 1600 | 1327 | 21.5 | 222 | 2.22e+03 | 2.22e+04 |

## 5. Zinc against tin under the same conditions

Tin values are from `reference/fume-capture/design_basis_calculations.md`, computed the same way from the same review.

| T (degC) | mg Zn/Nm3 in air | mg Sn/Nm3 in air | zinc/tin by mass | zinc/tin by moles |
|---|---|---|---|---|
| 1000 | 0.0181 | 0.000504 | 35.9 | 65.2 |
| 1100 | 0.438 | 0.0263 | 16.7 | 30.3 |
| 1200 | 6.86 | 0.786 | 8.72 | 15.8 |
| 1250 | 23.7 | 3.62 | 6.54 | 11.9 |
| 1300 | 75.4 | 15.1 | 5.01 | 9.09 |

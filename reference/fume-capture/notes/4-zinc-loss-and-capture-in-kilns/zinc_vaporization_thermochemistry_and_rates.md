# Zinc vaporization from zinc oxide and zinc-bearing oxides: equilibrium thermochemistry and measured rates

Thread prefix U (round 4, zinc). Every finding is a CLAIM with a verbatim QUOTE from a saved text. IDs in QUOTE lines are the full file stems of the saved texts. Sources with prefixes G, H are in `Tin loss rates and fume capture/sources/text/`; R, S in `Tin fume in hot metal processes/sources/text/`; U in this round's folder. Several U texts are OCR of scans or text extracted from Japanese-language papers with English abstracts; OCR misprints are copied as they stand in the saved text and explained in the CLAIM.

Reading notes that apply throughout:
- "K" for ZnO(s) = Zn(g) + 1/2 O2 means pZn x pO2^0.5 in atm^1.5.
- None of the rates below was measured on a glaze in a kiln. Each CLAIM names its process.
- FIGURE-READ lines are values I read from a rendered page image; they are approximate.

## Decision numbers

- CLAIM (D1, equilibrium check, US Bureau of Mines Bulletin 672 table): for Zn(g) + 0.5 O2(g) = ZnO(c) above the boiling point of zinc, the tabulated log Kf (last column) is 8.213 at 1300 K, 6.870 at 1400 K, 5.711 at 1500 K and 4.700 at 1600 K.
  QUOTE [G-76-pankratz-1982-usbm-b672-elements-oxides p.490]: "[Formation: Zn(c,l,g) + 0.502(g) = ZnO(c)] [...] 1300 13.020 27.400 18.248 11.898 -111.995 -48.853 8.213 1400 13.210 28.370 18.934 13.210 -111.613 -44.006 6.870 1500 13.390 29.290 19.597 14.540 -111.215 -39.196 5.711 1600 13.570 30.160 20.230 15.888 -110.802 -34.408 4.700"
- CALC (D1a): K = pZn x pO2^0.5 = 10^(-log Kf): 1300 K 10^-8.213 = 6.12e-9; 1400 K 10^-6.870 = 1.35e-7; 1500 K 10^-5.711 = 1.95e-6; 1600 K 10^-4.700 = 2.00e-5 atm^1.5. Zinc pressure over pure ZnO in air, pZn = K / 0.21^0.5 = K / 0.4583: 1.34e-8, 2.94e-7, 4.25e-6 and 4.35e-5 atm ; inputs from the QUOTE line directly above (0.21 atm oxygen is the composition of air, not a source value)
- CLAIM (D2, Knudsen-cell measurement of ZnO sublimation, laboratory, vacuum): measured equilibrium constants, printed in column 5 of the table under a heading "(x 109)" (K x 10^9), were 17.0 at 1326 K, 3.73 at 1282 K, 210.0 at 1404 K and 414.0 at 1428 K (first column is temperature in K; OCR splits some digits).
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.10]: "1428 . 69. 6 8. 45 8.529 414.0 1404 120.9 9. 42 8. 525 210.0 1326 357.4 5.35 8.514 17. 0 1282 704.8 3. 90 8. 509 3. 73"
- CLAIM (D3, mass spectrometry over ZnO, laboratory): zinc oxide sublimes congruently to zinc atoms and oxygen molecules only; no gaseous zinc oxide molecule was detected.
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.5]: "Zinc oxide was found to sublime congruently by dissociation to zinc atoms and oxygen molecules only."
- CALC (D4, reduction equilibrium ZnO(s) + CO = Zn(g) + CO2): log K = log Kf(CO2) - log Kf(CO) - log Kf(ZnO): 1300 K 15.918 - 9.099 - 8.213 = -1.394 (K = 0.040 atm); 1400 K 14.784 - 8.771 - 6.870 = -0.857 (K = 0.139); 1500 K 13.800 - 8.485 - 5.711 = -0.396 (K = 0.402); 1600 K 12.939 - 8.234 - 4.700 = 0.005 (K = 1.01), so pZn = K x pCO/pCO2 ; inputs from the G-76 QUOTE lines in section 1 (finding 1.5) and D1
- CLAIM (D5, free evaporation of ZnO single-crystal faces into vacuum, laboratory microbalance): at 1107 °C (printed "ll07" by the OCR) the zinc face vaporized about three times as fast as the oxygen face, and the oxygen flux leaving the surface was approximately 0.01 times the flux from an equilibrium surface.
  QUOTE [U-22-leonard-searcy-1971-ucrl20392-zno-cds-vaporization-rates p.12]: "The zinc face vaporized at a rate about three times as great as did the oxygen face at ll07°C. The oxygen flux from the vaporizing surface was ~pproximately 0.01 times the flux from an equiiibrium surface."
- CLAIM (D6, same vacuum experiments): the vaporization flux was about 10^16 O2 molecules per cm2 per second (superscript lost in the saved text, printed "1016") at 1107°C.
  QUOTE [U-22-leonard-searcy-1971-ucrl20392-zno-cds-vaporization-rates p.12]: "tion flux of about 1016 o2 molecules/cm2-sec at the vaporization temperature of 1107°C."
- CALC (D6a): ZnO mass flux = 2 x 1e16 / 6.022e23 x 81.38 g/mol = 2.70e-6 g cm-2 s-1 = 97 g m-2 h-1 (two ZnO per O2; vacuum, 1107 °C) ; inputs from the QUOTE line directly above
- FIGURE-READ (D7) [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.25 Table IV]: tube furnace, three pressed ZnO disks in flowing helium. Row "ZnO": 44.4 hr, 1056 °C, He 77.0 cm3/min, weight loss of ZnO 3.8 mg, measured rate 8.56 x 10^-5 g/hr, rate expected for the dissociation reaction 1.31 x 10^-4 g/hr. Row "ZnO + Zn": 19.97 hr, 1019 °C, 64.8 cm3/min, PZn 1.45 x 10^-2, 387.6 mg, 1.94 x 10^-2 g/hr against 3.7 x 10^-12 expected. Rows "ZnO + Fe": 22.8 hr, 1019 °C, 75.8 cm3/min, 128.7 mg, 5.64 x 10^-3 g/hr against 5.79 x 10^-5 expected; and 26.3 hr, 1006 °C, 65.2 cm3/min, 152.8 mg, 5.81 x 10^-3 against 3.72 x 10^-5. Printed table read from the page image; reading uncertainty small (exponents are clear).
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.24]: "of.loss of the zinc oxide sample are given in column 8. In column 9"
- CALC (D7a): ZnO carried per volume of metered helium = 8.56e-5 g/h / (77.0 cm3/min x 60 min/h x 1e-6 m3/cm3) = 8.56e-5 / 4.62e-3 = 0.0185 g/m3 (18.5 mg/m3) at 1056 °C with no reductant; with iron wire in the gas stream 5.64e-3 / (75.8 x 60e-6) = 1.24 g/m3 at 1019 °C; ratio of the two measured rates 5.64e-3 / 8.56e-5 = 66 ; inputs from the FIGURE-READ line directly above
- CLAIM (D8, same tube-furnace study): the authors conclude the high transport rates of ZnO reported in "zinc vapor" were caused by hydrogen and/or carbon monoxide (formed from trace water or CO2) reacting with the zinc oxide, not by catalysis.
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.28]: "We conclude that the increase in sublimation [...] rate, attributed by Moore and Williams to a catalytic effect of zinc [...] in fact was caused by a reaction"
- CLAIM (D9, thermogravimetry of ZnO, relayed by a crystal-growth review): mass loss becomes remarkable above 1200°C in vacuum, above 1300°C in argon and above 1450°C in air.
  QUOTE [U-25-klimm-2011-arxiv1111.4302-bulk-zno-growth p.3]: "thermogravimetry measurements the mass loss becomes remarkable at >1200°C in vacuum (10−6 bar), >1300°C in argon, and >1450°C in air"
- CLAIM (D10, reduction of dense ZnO pellets by CO, laboratory, flowing CO-rich gas): the chemical reaction rate constant between 1,273 and 1,473 K has an activation energy of 162 kJ/mol and the surface chemical reaction controls the overall rate.
  QUOTE [U-09-itoh-azakami-1992-shigen-zno-fe-co-reduction p.1]: "and the activation energy is 162kJ-mol-1 in the temperature range 1,273-1,473 K. The chemical surface reaction controlls the overall reaction rate under the present experimental conditions."
- CLAIM (D10b, same paper, body text): the fitted rate constant is kc/(10^-2 m/s) = exp{9.766 - 161.7 x 10^3/(RT)} (superscripts lost in the saved text).
  QUOTE [U-09-itoh-azakami-1992-shigen-zno-fe-co-reduction p.4]: "=exp{9.766-161.7×103/(RT)}"
- CALC (D10c): kc = 1e-2 x exp(9.766 - 161700/(8.314 x T)) m/s: at 1273 K 4.04e-5 m/s; at 1473 K 3.21e-4 m/s. Flux for a first-order irreversible reaction in CO (the model the paper states it uses) = kc x C_CO, with C_CO = 101325/(8.314 x T) for pure CO at 1 atm: 1273 K 4.04e-5 x 9.574 = 3.87e-4 mol m-2 s-1 = 113 g ZnO m-2 h-1; 1473 K 3.21e-4 x 8.274 = 2.66e-3 mol m-2 s-1 = 779 g ZnO m-2 h-1; scale linearly with the CO fraction (1 percent CO: 1.1 and 7.8 g m-2 h-1). This is the surface-reaction ceiling; it ignores the back reaction with CO2 and gas-film transport ; inputs from the QUOTE line directly above
- CLAIM (D11, carbothermic reduction-volatilization of zinc from ferromanganese dust, laboratory thermogravimetry in nitrogen): 99% of the zinc was removed in 20 min at 1198 K with 9 mass% carbon; the reaction started above 973 K and was very fast above 1023 K.
  QUOTE [U-13-matertrans-2010-zinc-volatilization-manganese-dust p.1]: "Experimentally, the rate of this reaction was demonstrated by the removal of 99% zinc in 20 min at 1198 K under a carbon addition amount of 9 mass%. The reduction-volatilization reaction started at above 973 K and proceeded very fast at above 1023 K."
- CLAIM (D12, hydrogen reduction of brass slag, laboratory tube furnace in pure hydrogen): first-order rate constant for ZnO to Zn(g) rose from 1.4 ± 0.13 × 10^-3 s^-1 at 900 °C to 2.18 ± 0.15 × 10^-2 s^-1 at 1050 °C (activation energy 233.2 kJ/mol); for zinc aluminate ZnO·Al2O3 it was 1.54 × 10^-5 s^-1 at 900 °C and 1.09 × 10^-3 s^-1 at 1050 °C (376.7 kJ/mol).
  QUOTE [U-08-kona-2016-brass-slag-zinc-hydrogen-reduction p.1]: "1.4 ± 0.13 × 10–3 s–1 at 900 °C to 2.18 ± 0.15 × 10–2 s–1 at 1050 °C. This reaction had an activation energy of 233.2 ± 26.1 kJ/mol. Secondly, the conversion of ZnO·Al2O3 to Zn(g) and Al2O3 increased from 1.54 ± 0.21 × 10–5 s–1 at 900 °C to 1.09 ± 0.19 × 10–3 s–1 at 1050 °C, and the activation energy was 376.7 ± 22.4 kJ/mol."
- FIGURE-READ (D13) [G-05-arxiv1902.05005-sossi-fegley p.42 Fig.10b]: fraction of zinc remaining in a ferrobasalt melt after 15 minutes, against log fO2 (points read to about ±0.03): at 1300°C about 1.05 at log fO2 -0.7 (air), 1.0 at -3.4, 0.85 at -5.6, 0.03 at -8; at 1400°C 0.91 at -3, 0.35 at -5.5, 0.0 at -8 and -10; at 1500°C 0.91 at -0.7 (air), 0.29 at -2.7, 0.0 at -5.5; at 1550°C 0.77 at -0.7 (air), 0.25 at -2.6, 0.0 at -6.
  QUOTE [G-05-arxiv1902.05005-sossi-fegley p.42]: "Fig. 10. The fraction remaining in the melt (Xt/X0) at t = 15 minutes, where X = a) Cu and b) Zn as a function of logfO2."
- CLAIM (D14, stirred basalt melt at 1300°C under flowing CO/CO2, laboratory; zinc is the last column pair of Extended Data Table 2): zinc was 535.4 ppm in the starting glass and 550.7 ppm after 60 min at log fO2 -7 (run F008), 314.2 after 180 min at -7 (F010), 328.6 after 60 min at -9 (F014), 259.4 after 60 min at -11 (F018) and 69.2 after 60 min at -13 (F019).
  QUOTE [H-01-norris-wood-2017-nature Extended Data Table 2]: "Starting 41 394.5 40.3 454.0 20.1 482.6 17.3 333.7 6.7 413.4 13.2 692.6 76.6 321.6 51.5 535.4 12.8 [...] F008 101 492.3 25.0 463.4 33.2 218.4 39.6 155.7 9.8 215.2 20.2 836.7 29.1 799.3 34.9 550.7 34.3 F010 38 579.6 26.4 153.5 18.4 11.7 6.8 57.8 6.5 27.0 3.6 949.3 24.4 987.3 32.1 314.2 23.4 [...] F014 31 458.4 14.0 291.9 28.4 101.0 34.1 64.5 5.5 163.2 15.5 844.8 20.6 750.9 24.1 328.6 27.3 [...] F018 31 442.9 12.2 164.5 6.8 5.7 0.4 66.6 2.8 51.4 2.1 811.1 20.9 710.2 25.5 259.4 9.3 F019 63 245.2 134.8 52.7 44.9 1.1 0.5 12.8 11.5 28.6 23.4 767.6 16.4 633.0 81.1 69.2 46.3"
  QUOTE [H-01-norris-wood-2017-nature Extended Data Table 1]: "F008 EBT1 60 1300 -7 [...] F010 EBT1 180 1300 -7 [...] F014 EBT1 60 1300 -9 [...] F018 EBT1 60 1300 -11 [...] F019 EBT1 60 1300 -13"
- CALC (D14a): fraction of zinc remaining = product/starting: F008 550.7/535.4 = 1.03; F010 314.2/535.4 = 0.59; F014 328.6/535.4 = 0.61; F018 259.4/535.4 = 0.48; F019 69.2/535.4 = 0.13 ; inputs from the QUOTE line directly above (run conditions from the H-01 QUOTE in finding 3.4)
- CLAIM (D15, pilot Joule-heated glass melter at a nominal glass temperature of 1150°C, bubbled, oxidizing, glass with 2.74 wt% ZnO; columns Feed mg/min, Output mg/min, % Emitted, DF, for two tests side by side): zinc in the melter exhaust particulate was 0.03 and 0.15 percent of the zinc fed.
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.77]: "Zn 3302 1.07 0.03 3089 3302 4.81 0.15 686"
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.35]: "glass temperature of 1150°C with a constant 14 lpm melt pool bubbling flow rate"
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.45]: "Table 2.2. Oxide Composition of AN-105 LAW Simulant and Glass Composition for Melter Tests (wt%). [...] ZnO - 2.74 2.74 0.00 3.41 3.41"
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.77]: "Feed# (mg/min) Output (mg/min) % Emitted DF"
- CLAIM (D16, zinc slag fuming with coal or methane reductant, plant and model data relayed by a review): average fuming rates are 0.2–0.35 wt.-% Zn/min at 1227 °C for slag with 18 wt.-% ZnO, and 0.09–0.27 wt.-% Zn/min for 9–10 wt.-% ZnO slags in coal-fired fuming plants.
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.43]: "Average fuming rates are equal to 0.2–0.35 wt.-% Zn/min (for a global temperature of 1227 ◦C, 18 wt.-% ZnO in the feed slag and with CH4 as fuel and coal as reductant), which are higher than rates for fuming plants utilizing coal as fuel and reductant (0.09–0.27 wt.-% Zn/min for 9–10 wt.-% ZnO in the feed slag) [86]."
- CLAIM (D17, zinc vapor in CO2-CO-H2O-N2 streams cooled in a laboratory flow reactor, zinc partial pressures 0.0005 to 0.01 atm): oxidation of zinc vapor by H2O or CO2 does not occur above 1108 K, even for highly oxidizing streams.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.2]: "oxidation of zinc vapor by H2OorCO2 does not occur above 1108 K"
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.4]: "Zinc partial pressures were varied within the range of 0.0005 to 0.01 atm"
- CLAIM (D18, same study): cooling at 500 K/s gave significantly more metallic zinc relative to zinc oxide than cooling at 250 K/s.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.2]: "It was proven that a rapid cooling rate (500 K/s) significantly increases the ratio of metallic zinc to zinc oxide as opposed to a slow cooling rate (250 K/s)."
- CLAIM (D19, equilibrium decomposition of zinc sulfate to oxide, NBS critical compilation; K2 is for ZnSO4(c) = ZnO(c) + SO2 + 1/2 O2): log K2 is -7.169 at 800 K, -4.784 at 900 K (K2 = 1.64 x 10^-5) and -2.895 at 1000 K (K2 = 1.27 x 10^-3).
  QUOTE [U-04-stern-weise-1966-nsrds-nbs7-sulfates p.44-45]: "(2) ZnS04(c) ZnO(c)+S02(g)+1/2 02(g) [...] T log Ki Ki log K2 K2 [...] 800 -5.661 2.18 x 10-6 -7.169 [...] 900 -3.986 1.03 x 10-4 -4.784 1.64 x 10-5 1000 -2.661 2.18 x 10-3 -2.895 1.27 x 10-3"
- CALC (D19a): ZnO converts to sulfate where pSO2 x pO2^0.5 exceeds K2. With 100 ppm SO2 and 10 percent O2: 1e-4 x 0.1^0.5 = 3.16e-5 atm^1.5, above K2 at 900 K (1.64e-5), below K2 at 1000 K (1.27e-3): sulfate is the stable solid at 900 K (627 °C) and oxide at 1000 K (727 °C). With 10 ppm SO2: 3.16e-6, below K2 at 900 K and above K2 at 800 K (10^-7.169 = 6.8e-8): sulfate stable at 800 K (527 °C), oxide at 900 K ; inputs from the QUOTE line directly above (gas compositions are illustrative, not source values)
- CLAIM (D20, chlorination of ZnO-Fe2O3 with CaCl2 in nitrogen, laboratory; background statement in the paper): the boiling points of zinc and lead chlorides are 1 004 and 1 223 K.
  QUOTE [U-06-isij-2010-zno-fe2o3-cacl2-chlorination p.1]: "boiling point of zinc and lead chlorides are 1 004 and 1 223 K,7) respectively"
- FIGURE-READ (D21) [U-07-isij-2011-zinc-phases-cacl2-air p.3 Fig.2]: briquettes with 0.2 mass% Zn roasted with CaCl2 in air for 10 min at Cl/Zn mole ratio 2.4: zinc removal from ZnO about 23.0 % at 1025 °C, 23.3 % at 1075 °C, 24.7 % at 1125 °C and 23.7 % at 1175 °C; from ZnS 22.5 to 27.0 %; from zinc ferrite 11.0 % at 1025 °C rising to 16.9 % at 1175 °C (read to about ±0.3 percentage points).
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.3]: "Fig. 2. Effect of temperature on Zn removal rates from zinc phases (chlorinating for 10 min, nCl/nZn = 2.4:1)."
- CLAIM (D22, formation of willemite from the oxides, assessment table quoting Kitchener and Ignatowicz for 1073-1275 K; columns reaction, temperature region K, reaction enthalpy kJ/mol, reaction entropy J/(mol K)): for 2ZnO + SiO2 = Zn2SiO4 the enthalpy is -29.82774 kJ/mol and the entropy -0.96232 J/(mol K).
  QUOTE [U-18-isomaki-2019-zno-sio2-assessment-aalto p.12]: "2ZnO+SiO2=Zn2SiO4 1073-1275 -29.82774 -0.96232"
- CALC (D22a): at 1275 K, Gibbs energy = -29827.74 - 1275 x (-0.96232) = -28601 J per mol Zn2SiO4; activity of ZnO in willemite coexisting with silica = exp(-28601 / (2 x 8.314 x 1275)) = exp(-1.349) = 0.26, so the zinc pressure over willemite plus silica is 0.26 of that over free ZnO at the same oxygen potential ; inputs from the QUOTE line directly above

## 1. ZnO(s) = Zn(g) + 1/2 O2: equilibrium, gas species, oxygen and CO/CO2 dependence, metal boundary

### Takeaway
Two independent sources (a Bureau of Mines table and a Knudsen-cell study) agree within about a factor of 1.6 on K for ZnO dissociation near 1300 to 1400 K, and the only gas species is atomic zinc; K rises about 3000-fold between 1300 and 1600 K. Under CO/CO2 the zinc pressure is K' x CO/CO2 with K' = 0.04 atm at 1300 K and 1.0 at 1600 K, so a few percent CO raises zinc pressure by orders of magnitude over air.

### Cited Findings
- 1.1 CLAIM (US Bureau of Mines Bulletin 672, table for ZnO(c)): see D1; the same page gives the phase changes of the reference element, melting of zinc at 692.73 K and boiling at 1180 K.
  QUOTE [G-76-pankratz-1982-usbm-b672-elements-oxides p.490]: "Phase changes: 692.73 K, melting point of Zn; llHo = 1.750 kcal/mol. 1180 K, boiling point of Zn; llHo = 27.565 kcal/mol."
- 1.2 CLAIM (same bulletin, table for Zn(g) formed from liquid zinc): log Kf at 1000 K is -.927 (last column), which is the logarithm of the vapor pressure of liquid zinc in atm.
  QUOTE [G-76-pankratz-1982-usbm-b672-elements-oxides p.489]: "1000 4.968 44.463 40.976 3.487 28.022 4.240 -.927"
- CALC (1.2a): vapor pressure of liquid zinc at 1000 K = 10^-0.927 = 0.118 atm; zinc vapor below this pressure at 1000 K cannot condense as liquid metal ; input from the QUOTE line directly above
- 1.3 CLAIM (Knudsen-cell study, laboratory): the equilibrium constants calculated from weight loss are those in column 5 of its Table I (see D2).
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.11]: "constants are recorded in column 5 of Table I"
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.10]: "1282 704.8 3. 90 8. 509 3. 73 1295 290.5 1. 95 8. 577 4. 94"
- CALC (1.3a, comparison of the two sources): G-76 at 1300 K K = 6.12e-9 against the Knudsen values 4.94e-9 at 1295 K and 17.0e-9 at 1326 K; G-76 at 1400 K K = 1.35e-7 against the Knudsen value 2.10e-7 at 1404 K; ratio 2.10e-7/1.35e-7 = 1.6 ; inputs from D1a, the D2 QUOTE and the QUOTE line directly above
- 1.4 CLAIM (mass spectrometer over ZnO, laboratory): no gaseous zinc oxide molecules of any kind were detected.
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.15]: "No gaseous zinc oxide moleculesof any kind were detected."
- 1.5 CLAIM (Bureau of Mines Bulletin 672, tables for CO(g) and CO2(g); last column is log Kf): for CO, 9.099 at 1300 K, 8.771 at 1400 K, 8.485 at 1500 K and 8.234 at 1600 K; for CO2, 15.918 at 1300 K, 14.784 at 1400 K, 13.800 at 1500 K and 12.939 at 1600 K.
  QUOTE [G-76-pankratz-1982-usbm-b672-elements-oxides p.101]: "1300 8.263 ·58.157 52.299 7.616 -27.217 -54.123 9.099 1400 8.346 58.772 52.739 8.446 -27.378 -56.187 8.771 1500 8.417 59.351 53.161 9.285 -27.542 -58.240 8.485 1600 8.480 59.896 53.565 10.130 -27. 709. -60.279 8.234"
  QUOTE [G-76-pankratz-1982-usbm-b672-elements-oxides p.102]: "1300 13.656 67.839 58.617 11.988 -94.463 -94.688 15.918 1400 13.815 68.857 59.313 13.362 -94.512 -94.704 14.784 1500 13.953 69.815 59.982 14.750 -94.562 -94.717 13.800 1600 14.074 70.720 60.625 16.152 -94.611 -94.725 12.939"
- CALC (1.5a, worked example of D4): at 1500 K (1227 °C) pZn = 0.402 x CO/CO2: CO/CO2 = 0.01 gives 4.0e-3 atm, against 4.25e-6 atm in air (D1a), a ratio of 4.0e-3/4.25e-6 = 950; zinc vapor reaches 1 atm over ZnO when CO/CO2 = 1/0.402 = 2.5 at 1500 K and 1/0.040 = 25 at 1300 K ; inputs from D4 and D1a
- 1.6 CLAIM (Bureau of Mines report on brass-smelter dust, general statement, conflicts with 1.5a): it states that at 1,200° C the partial pressures of water in hydrogen and of CO2 in CO must be on the orders of 10-1 and 10-2 atm or less for reduction (the OCR prints water as "~O").
  QUOTE [S-41-usbm-ri7880-brass-smelter-dust-1974 p.6]: "at 1,200° C the partial pressures of ~O in hydrogen, and CO2 in CO must be on the orders of 10-1 and 10-2 (or less) atm, respectively."
- 1.7 CLAIM (crystal-growth review, chemical vapor transport of ZnO with hydrogen): the equilibrium constant of the hydrogen transport reaction is about 1 around 1200°C.
  QUOTE [U-25-klimm-2011-arxiv1111.4302-bulk-zno-growth p.4]: "Reasonable growth rates require conditions yielding equilibrium constant k ≈ 1. This is the case around 1200°C."
- 1.8 CLAIM (1923 reference treatise relaying retort zinc smelting practice): zinc oxide is reduced by carbon or carbon monoxide at a temperature above the boiling point of the metal, in retorts heated to 1200°-1300°.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc, extraction, book p.411]: "is heated to 1200°-1300°. The heat has to pass through the walls of the retort, which are poor heat conductors. The retorts are accordingly made comparatively small. The zinc oxide is reduced by the carbon or carbon monoxide at a temp. higher than the b.p. of the metal."
- 1.9 CLAIM (same treatise, relaying a historic laboratory observation by Kumpmann; "zine" is the OCR's spelling): zinc oxide sublimed unchanged in a mixture of 90 volumes of carbon dioxide and 10 of carbon monoxide.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc oxide, chemical properties, book p.517]: "that zine oxide sublimed unchanged in a mixture of 90 vols. of carbon dioxide and 10 of carbon monoxide"

### Inferences
- The G-76 table and the Knudsen data bracket K within a factor of about 1.6 at 1300 to 1400 K; either may be used as a check on the A-02 review the coordinator is computing from.
- The S-41 statement (1.6) does not match the CALC from the same publisher's tables (1.5a gives pCO2/pCO of 0.4, not 0.01, for 1 atm zinc at about 1500 K); S-41 gives no derivation, so the tabulated data should take precedence.
- Above 1180 K zinc metal cannot exist as a liquid at 1 atm, so in a kiln at 1000 to 1300 °C reduced zinc leaves as vapor; liquid or solid metal can only appear on cooling.

### Gaps
- NIST-JANAF has no ZnO table: the JANAF zinc index lists only ZnSO4(cr), Zn (cr, l, g) and the ions, so JANAF cannot serve as an independent check on ZnO.
- No saved source gives a hydrogen/steam equilibrium table for ZnO; 1.7 is a one-line statement from a review.

## 2. Measured rates of zinc loss from ZnO (vacuum, inert gas, air; CO, H2, carbon)

### Takeaway
Neutral or oxidizing gas carries very little zinc from ZnO below about 1300 °C (18.5 mg ZnO per m3 of helium at 1056 °C; mass loss in air "remarkable" only above 1450 °C), while any reductant makes the loss fast: surface-reaction ceilings of order 100 to 800 g m-2 h-1 in pure CO at 1273 to 1473 K, complete removal in tens of minutes with carbon at 925 to 1100 °C. Traces of H2 or CO in a nominally inert gas raised ZnO transport 66-fold in one study.

### Cited Findings
- 2.1 CLAIM (vacuum microbalance, ZnO single crystals): see D5, D6, D6a. Small added pressures of oxygen, methane, carbon monoxide or water vapor did not measurably change the steady-state vaporization rate.
  QUOTE [U-22-leonard-searcy-1971-ucrl20392-zno-cds-vaporization-rates p.18]: "Since steady state rates of vaporization of the basal planes of zinc oxide were not measurably affected by the increased pressures of oxygen, methane, carbon monoxide or water vapor"
- 2.2 CLAIM (same study): introducing 7 x 10-4 torr of oxygen produced no measurable change in vaporization rate for powder or single crystal.
  QUOTE [U-22-leonard-searcy-1971-ucrl20392-zno-cds-vaporization-rates p.13]: "The introduction of 7 x 10-4 torr of oxygen produced no measurable change in vaporization rate either for the powder samples or for the single crystal."
- 2.3 CLAIM (earlier thesis, vacuum evaporation of ZnO single crystals; the face is printed "(1000}"): the activation enthalpy of evaporation was 85 ± 8 kcal/mole, and crystals annealed in oxygen evaporated more slowly until the excess oxygen diffused out.
  QUOTE [U-21-leonard-1966-ucrl17108-zno-evaporation-rate p.6]: "but excess oxygen caused the evaporation rate to drop sharply. The evaporation rate slowly increased to a constant rate as the oxygen diffused out. The activation enthalpy for the (1000} face, which is crystallographically stable during evaporation, was found to be 85 ± 8 kcal/mole."
- 2.4 CLAIM (tube-furnace transport, flowing purified helium): see D7, D7a. The sample was pressed ZnO disks 1.3 cm in diameter and 0.3 cm thick (OCR prints "em" for cm).
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.22]: "into disks 1.3 em in diam and 0.3 em"
- 2.5 CLAIM (same study): when iron wire, which is not volatile but reduces water to hydrogen and carbon dioxide to carbon monoxide, was heated in the gas stream, ZnO sublimation rates were comparable to those with zinc vapor present, and the iron was severely oxidized afterwards.
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.28]: "iron wire was substituted for zinc. Iron has negligible volatility at the temperature of our experiments but can reduce water [...] to hydrogen and carbon dioxide to carbon monoxide. The sublimation rates of zinc oxide measured when iron was heated [...] parable to those obtained when zinc had been present. Furthermore, after each experiment the iron was severely oxidized."
- 2.6 CLAIM (thermogravimetry thresholds): see D9. The same review states that ZnO dissociates completely on heating and the evaporation rate depends on the surrounding atmosphere.
  QUOTE [U-25-klimm-2011-arxiv1111.4302-bulk-zno-growth p.3]: "dissociates completely and the vapor pressure of its constituents Zn and O2 becomes so large, that the solid starts to evaporate. The evaporation rate depends on the surrounding atmosphere"
- 2.7 CLAIM (1923 treatise relaying Doeltz and Graumann, calcination of ZnO in air; heating time for the higher temperatures is not given; "0°06" is the OCR's rendering of 0.06): volatilization is inappreciable at 1000° and begins at 1200°; at 1300° the oxide loses about one per cent and at 1400° 13 per cent; oxide calcined at 1000° loses 0.06 to 0.09 per cent when recalcined for 2 hrs at the same temperature.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc oxide, physical properties, book p.512]: "volatilization is inappreciable at 1000°, but begins at 1200°; at 1300°, the oxide loses about one per cent. ; at 1400°, 13 per cent. ; and at 1700°, the volatilization is very rapid."
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc oxide, physical properties, book p.512]: "in air for an hour at 1000°, loses 0°06 to 0°09 per cent. when recalcined for 2 hrs. at the same temp."
- 2.8 CLAIM (same treatise relaying Hasenclever and Stahlschmidt, ZnO heated in a stream of carbon monoxide; "16°9 to 17°8" is the OCR's rendering of 16.9 to 17.8): ZnO begins to volatilize at about 970° and at 1054° lost 16.9 to 17.8 per cent of its weight in 30 mins.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc oxide, physical properties, book p.511-512]: "found that zinc oxide begins to volatilize at about 970°, and at 1054° it lost 16°9 to 17°8 per cent. in weight when heated for 30 mins."
- 2.9 CLAIM (solar thermal dissociation of a packed bed of ZnO in inert gas, laboratory, relayed by a review): isothermal runs at 1,800–2,100 K fitted a zero-order Arrhenius law per unit exposed area with apparent activation energy 361 ± 53 kJ/mol and pre-exponential factor 14.03 × 10^6 kg m-2 s-1 (superscript lost in the saved text).
  QUOTE [U-05-loutzenhiser-2010-materials-zn-zno-cycle-review 3. Kinetic Analyses]: "Isothermal runs were performed in the range 1,800–2,100 K and fitted to a zero-order Arrhenius rate law"
  QUOTE [U-05-loutzenhiser-2010-materials-zn-zno-cycle-review 3. Kinetic Analyses]: "The corresponding apparent activation energy, Ea = 361 ± 53 kJ mol-1, and pre-exponential factor, k0 = 14.03 × 106 ± 2.73 × 106 kg m−2 s−1, were determined from linear regression with 95% confidence interval."
- CALC (2.9a): rate at the low end of the fitted range, 1800 K = 14.03e6 x exp(-361000/(8.314 x 1800)) = 14.03e6 x 3.34e-11 = 4.7e-4 kg m-2 s-1. Not evaluated at kiln temperatures because the fit covers 1,800–2,100 K only ; inputs from the QUOTE line directly above
- 2.10 CLAIM (reduction of ZnO pellets with CO-CO2 mixtures at 973 to 1173 K, laboratory): activation energy 240 kJ/mol (the unit is garbled in the saved text; the fitted equation that follows prints 240.3 x 10^3 in the exponent, superscript lost), rate controlled by chemical reaction.
  QUOTE [U-16-itoh-1989-shigen-zno-pellets-co-co2 p.1]: "(2) For zinc oxide pellets the reaction rate constant kc 1 are expressed by the following equation and the activation energy was 240 kJ [...] =exp{23.33-240.3×103/(RT)}"
  QUOTE [U-16-itoh-1989-shigen-zno-pellets-co-co2 p.1]: "pure zinc oxide pellet in the temperature range from 973 to 1173 K"
  QUOTE [U-16-itoh-1989-shigen-zno-pellets-co-co2 p.1]: "overall rate is controlled by chemical reaction under the experimental conditions."
- 2.11 CLAIM (reduction by CO at 1,273-1,473 K): see D10, D10b, D10c.
- 2.12 CLAIM (carbothermic reduction of ZnO powder mixed with carbon, laboratory weight-loss in nitrogen, 1173–1373 K): shrinking-core kinetics under surface chemical reaction control with an activation energy of 224 kJ/mol for the ZnO-C system.
  QUOTE [U-10-kim-2006-matertrans-zno-carbothermic-additives p.1]: "which had an activation energy of 224 kJ/mol (53 kcal/mol) for ZnO-C reaction system"
  QUOTE [U-10-kim-2006-matertrans-zno-carbothermic-additives p.1]: "were measured in the temperature range of 1173–1373 K under nitrogen atmosphere"
- FIGURE-READ (2.12a) [U-10-kim-2006-matertrans-zno-carbothermic-additives p.2 Fig.2]: reduction ratio X of ZnO mixed with carbon in nitrogen: after 30 min about 0.01 at 1173 K, 0.19 at 1273 K, 0.40 at 1323 K, 0.53 at 1373 K; after 60 min about 0.05, 0.33, 0.61 and 0.77 (read to about ±0.02).
  QUOTE [U-10-kim-2006-matertrans-zno-carbothermic-additives p.2]: "Fig. 2 Effect of temperature on the ZnO-C reaction system."
- 2.13 CLAIM (same study): nitrogen flow rate between 0.2 and 1.2 L/min had no effect on the reaction rate.
  QUOTE [U-10-kim-2006-matertrans-zno-carbothermic-additives p.2]: "effect of nitrogen flow rate in the range of 0.2–1.2 L/min, it can be seen that there is no effect of the gas flow rate on the reaction rate"
- 2.14 CLAIM (manganese-furnace dust with carbon): see D11; the fitted activation energy was 173 kJ/mol.
  QUOTE [U-13-matertrans-2010-zinc-volatilization-manganese-dust p.1]: "control was found to be useful in describing the reduction-volatilization reaction rate, which had an activation energy of 173 kJ/mol"
- 2.15 CLAIM (manganese furnace dust containing tar, laboratory sintering tests): zinc oxide was reduced by the tar above 800°C, with almost complete zinc removal at 1 100°C.
  QUOTE [U-14-isij-2006-zno-manganese-furnace-dust-tar p.1]: "Zinc oxide was reduced by tar in the furnace dust above 800°C. The reduction rate increased with increasing temperature with almost complete zinc removal at 1 100°C."
- 2.16 CLAIM (brass-smelter dust, 500-gram charges with 10 pct charcoal at 1,050° C, Bureau of Mines tube furnace; values for 0.5, 1.0, 2.0 and 4.0 hr): zinc vaporized was 57.3, 68.8, 87.4 and 94.2 pct.
  QUOTE [S-41-usbm-ri7880-brass-smelter-dust-1974 p.9]: "TABLE 3. - Reduction of dust Z under varying reduction time Reduction time 0.5 hr 1.0 hr 2.0 hr 4.0 hr Zn vaporized [...] 57. 3 68.8 87 .4 94.2"
  QUOTE [S-41-usbm-ri7880-brass-smelter-dust-1974 p.8]: "Reduction of 500-gram charges of dust Z, containing 10 pct charcoal, was carried out for various reduction times at 1,050° C"
- 2.17 CLAIM (hydrogen reduction of brass slag): see D12. The zinc was recovered as spherical powder of approximately 1~6 μm.
  QUOTE [U-08-kona-2016-brass-slag-zinc-hydrogen-reduction p.6]: "process, with recovery of Zn powder (spherical particles, size: approximately 1~6 μm)."
- 2.18 CLAIM (1923 treatise relaying Glaser, ZnO in hydrogen; "1:25" is the OCR's rendering of 1.25): hydrogen reacts slowly with ZnO at 454°; after an hour at 600° 1.25 per cent of the metal is volatilized, and after another hour at 670° about half.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc oxide, chemical properties, book p.514-515]: "hydrogen reacts slowly with zinc oxide at 454°; and after heating for an hour at 600°, 1:25 per cent. of metal is volatilized, and after heating for another hour at 670°, about half the metal had sublimed."

### Inferences
- Rate control: the laboratory reduction studies (2.10 to 2.13, D10) find chemical-reaction control with activation energies of 160 to 240 kJ/mol when gas is supplied freely, whereas the neutral-gas transport rate in D7 matched carrier-gas saturation (measured 8.56e-5 against 1.31e-4 g/h expected). In a kiln, loss in oxidizing gas is therefore bounded by saturation of whatever gas sweeps the ware, and loss in reducing gas by the supply of reductant to the surface and the surface reaction.
- D10c is a ceiling for dense ZnO in CO; the measured 16.9 to 17.8 per cent loss in 30 min at 1054° in CO (2.8) and the 66-fold increase from trace reductant (D7a) are consistent with reduction, not thermal dissociation, being the loss route below about 1300 °C.
- The two CO rate equations (2.10 and D10b) cover different temperature ranges with different activation energies; the 1992 paper itself reports the change near 1,200 K. Only D10b applies in the kiln range.

### Gaps
- No rate of ZnO loss in air per unit area in the 1000 to 1300 °C range was found in a saved text; D9 and 2.7 are thresholds and percentage losses without area or gas flow.
- No kinetic data for ZnO with methane were saved (the vacuum study in 2.1 added methane only at about 8 x 10-4 torr).
- The primary thermogravimetric study behind D9 (reference [2] of U-25) was not retrieved.

## 3. Zinc in silicate melts, slags and glasses

### Takeaway
In silicate melts zinc evaporates as Zn(g) by a two-electron reduction, so loss depends steeply on oxygen potential: at 1300 °C no measurable loss in 15 to 60 min down to log fO2 of about -7, about half lost in 60 min at -9 to -11 and 87 percent at -13. An oxidizing glass melter at 1150 °C emitted 0.03 to 0.22 percent of its zinc, less than its general solids carryover.

### Cited Findings
- 3.1 CLAIM (review Table 2 of metal oxide activity coefficients in complex silicate melts, relaying Reyes and Gaskell 1983; columns oxide, temperature K, composition, activity coefficient, reference): for ZnO in CaO-Al2O3-SiO2 (CAS) melts at 1673 – 1823 K the activity coefficient is 0.25 – 0.58.
  QUOTE [G-05-arxiv1902.05005-sossi-fegley p.24]: "Oxide Temperature (K) Composition Activity Coefficient References [...] ZnO 1673 – 1823 CAS 0.25 – 0.58 Reyes and Gaskell 1983"
- 3.2 CLAIM (same review, on evaporation experiments from ferrobasalt melt): zinc evaporation conforms to an n = 2 reaction, ZnO(l) = Zn(g) + 1/2 O2, and in air the proportions of copper and zinc remaining in the glass are equivalent.
  QUOTE [G-05-arxiv1902.05005-sossi-fegley p.41]: "becomes more volatile relative to Zn, such that, in air, the proportion of Cu and Zn remaining in the glass is equivalent. Using Equation (33) to fit the experimental data shows that Cu evaporation is consistent with an n = 1 transition, whereas Zn conforms to an n = 2 reaction."
- 3.3 FIGURE-READ [G-05-arxiv1902.05005-sossi-fegley p.42 Fig.10b and Fig.11b]: see D13 for the fractions remaining. Fig. 11b prints the fitted effective free energy for ZnO(l) = Zn(g) + 1/2 O2 as ΔG* = -0.253T + 548.5 kJ/mol (printed on the figure; read exactly), with points for 15, 60 and 120 minute runs between about 1573 and 1823 K.
  QUOTE [G-05-arxiv1902.05005-sossi-fegley p.43]: "Fig. 11. The calculated ΔG*(r) for (a) Cu and (b) Zn as a function of temperature for given run times"
- 3.4 CLAIM (stirred basalt melt, 1300°C, flowing CO/CO2): see D14, D14a; run conditions from Extended Data Table 1 (run, starting mix, minutes, °C, log fO2): F008 60 min at -7, F010 180 min at -7, F014 60 min at -9, F018 60 min at -11, F019 60 min at -13.
  QUOTE [H-01-norris-wood-2017-nature Extended Data Table 1]: "F008 EBT1 60 1300 -7 [...] F010 EBT1 180 1300 -7 [...] F014 EBT1 60 1300 -9 [...] F018 EBT1 60 1300 -11 [...] F019 EBT1 60 1300 -13"
- 3.5 CLAIM (same paper): at fO2 of 10-7 atm the order of volatility was Cd>Ag>Cu>In>Zn.
  QUOTE [H-01-norris-wood-2017-nature Figure 2 caption]: "Note that the order of volatility is Cd>Ag>Cu>In>Zn"
- 3.6 CLAIM (pilot glass melter): see D15. In the two further tests of the same table zinc emission was 0.19 and 0.22 percent of feed; solids carryover in these tests was 0.36 to 0.56 percent of feed solids; the glass contained 2.74 wt% ZnO.
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.78]: "Zn 3467 6.43 0.19 539 3645 8.12 0.22 449"
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.32]: "Solids carryover from the melter ranged from 0.36 to 0.56 percent of feed solids for the three new additive blends tested"
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.45]: "Table 2.2. Oxide Composition of AN-105 LAW Simulant and Glass Composition for Melter Tests (wt%). [...] ZnO - 2.74 2.74 0.00 3.41 3.41"
  QUOTE [H-14-osti3007291-vsl15r3570-law-additives p.35]: "glass temperature of 1150°C with a constant 14 lpm melt pool bubbling flow rate"
- 3.7 CLAIM (zinc slag fuming, review): see D16. The fuming temperature is 1150–1300 °C at an oxygen partial pressure of 10^-10 atm (superscript lost in the saved text), and zinc concentration falls linearly with time.
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.42]: "The respective temperature is 1150–1300 ◦C and the partial pressure of oxygen is equal to 10−10 atm."
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.43]: "The relationship between average zinc concentration reduction and time is linear."
- 3.8 CLAIM (same review, modelling of slag fuming): ZnO reduction in the slag is controlled by ZnO mass transfer to the gas–slag interface and by the rate of the Boudouard reaction.
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.43]: "reduction within the slag is controlled by the ZnO mass transfer rate to the gas–slag interface (from the slag bulk) and by the rate of the Boudouard reaction"
- 3.9 CLAIM (same review, pilot top-submerged-lance smelting of electric-arc-furnace dust): half-time values for zinc reduction from the slag are in the range of 25 min.
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.44]: "respective slag are in the range of 25 min [74]."
- 3.10 CLAIM (laboratory thermobalance, reducing gas blown onto or bubbled through molten slag with about 9% ZnO; the abstract's temperature line has unreadable degree characters in the saved text and is not quoted; English abstract of a Japanese paper): zinc fuming obeyed first-order kinetics in zinc concentration; with CO bubbling below 60 Nml/min the rate was close to that for gas leaving in equilibrium with the slag.
  QUOTE [U-17-shigen-1976-zno-reduction-zinciferous-slags p.6]: "onto or through molten zinciferous slags containing about 9% ZnO."
  QUOTE [U-17-shigen-1976-zno-reduction-zinciferous-slags p.6]: "(1) The zinc fuming rates obeyed the first order kinetics over a wide range of the concentrations of zinc in slag. (2) In the case of CO bubbling at flow rates less than 60 Nml/min, the reduction rates were close to those calculated on the assumption that the slag and gas reached an equilibrium."
- 3.11 CLAIM (EU reference document, Waelz kiln treating zinc-bearing dusts with coke): normal operating temperature about 1200 °C, average solids residence time between 4 and 6 hours; zinc is reduced in the bed, evaporated, and re-oxidised by surplus air in the kiln.
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.403]: "The normal operating temperature inside a Waelz kiln is about 1200 °C."
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.403]: "material has an average residence time between 4 and 6 hours in the kiln."
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.403]: "As there is a surplus of air in the kiln, the metal vapours are oxidised."
- 3.12 CLAIM (Knudsen effusion over FeO-CaO-SiO2-Al2O3 slags with added ZnO, laboratory, vacuum): without chlorine, metallic Zn is the only vapor species; zinc vapor pressure was measured at 1383–1583 K.
  QUOTE [U-11-matertrans-2006-zn-zncl2-vapor-pressure-slag p.1]: "for slag samples without Cl addition, it suggests that metallic Zn is the only vapor species."
  QUOTE [U-11-matertrans-2006-zn-zncl2-vapor-pressure-slag p.3]: "range (1383–1583 K) has been determined considering these"

### Inferences
- D13, D14 and D15 agree: under oxidizing conditions a silicate melt at 1150 to 1300 °C holds its zinc over the time scale of a firing, and loss becomes significant only when the oxygen potential falls to roughly log fO2 -8 or lower at 1300 °C. These melts were stirred or bubbled, which a glaze film is not, so they bound a glaze from above for transport inside the melt; a glaze film is much thinner, which works in the other direction.
- An activity coefficient of 0.25 to 0.58 (3.1) and a glaze ZnO mole fraction of a few percent put the ZnO activity of a zinc glaze one to two orders of magnitude below that of free ZnO; this is my arithmetic on the quoted range, not a measured glaze value, and the range was measured at 1673 to 1823 K.
- Slag fuming rates (D16) come from melts injected with coal and gas at oxygen potentials near 10^-10 atm; they are an upper bound for a heavily reduced zinc glaze, not an estimate.

### Gaps
- The primary activity study (Reyes and Gaskell 1983) and the primary evaporation study (Sossi et al.) were not retrieved; both are used through the G-05 review.
- No measurement of zinc evaporation from a borosilicate or soda-lime glass melt was saved by this thread (another thread holds a 1976 report on zinc borosilicate glass, V-04).
- The UBC thesis with in-plant slag fuming kinetics could not be retrieved (see Excluded).

## 4. Water vapor

### Takeaway
No saved source reports a gaseous zinc hydroxide or a zinc pressure in steam. Where water vapor raised ZnO transport, the documented mechanism is reduction by hydrogen formed from the water, followed by re-oxidation downstream; water vapor is also an oxidant for zinc vapor and hydrolyses zinc chloride to ZnO.

### Cited Findings
- 4.1 CLAIM (tube-furnace transport of ZnO): the abstract attributes the high transport of ZnO in zinc vapor to water vapor and/or carbon dioxide reacting with the metal to give hydrogen and/or carbon monoxide, which reduce the ZnO to zinc vapor and regenerate water or CO2. See also D8 and 2.5.
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.5]: "monoxide, which reduces the zinc oxide to. zinc vapor with regeneration of water vapor and/or carbon dioxide."
- 4.2 CLAIM (review of evaporation experiments on meteorite material, relaying Wänke et al. 1984): volatility of several refractory elements is enhanced in an oxidising steam atmosphere relative to a more reducing nitrogen-rich one, whereas Zn and In show the opposite behaviour.
  QUOTE [G-05-arxiv1902.05005-sossi-fegley p.38]: "oxidising, H2O-steam atmosphere relative to a more reducing N2-rich atmosphere, whereas Zn and In show the opposite behaviour."
- 4.3 CLAIM (same review): the calculations, volcanic-gas models and evaporation studies it reviews all imply zinc volatility is governed by evaporative loss as atomic zinc ("Zn0" is Zn with a superscript zero).
  QUOTE [G-05-arxiv1902.05005-sossi-fegley p.48]: "Zn volatility is governed by its evaporative loss as Zn0."
- 4.4 CLAIM (1923 treatise relaying Deville and Troost): ZnO sublimed in a stream of hydrogen by reduction to metal followed by re-oxidation of the metal by the water formed; no sublimation occurred in a stream of inert gas.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc oxide, physical properties, book p.512]: "concluded that the oxide is first reduced by the hydrogen, forming water, and that the metal is then oxidized by the water, reforming the oxide. No sublimation occurred in a stream of inert gas."
- 4.5 CLAIM (vacuum evaporation of ZnO crystals): see 2.1; water vapor at the small pressures used did not measurably change the steady-state rate.
- 4.6 CLAIM (zinc vapor in cooling gas, relayed from earlier work by the U-03 authors): adding hydrogen to a Zn-CO-CO2 stream increased the zinc oxidation rate by an order of magnitude, because hydrogen and CO2 form water.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.4]: "hydrogen in the system increased the oxidation rate by an order of magnitude (H2 reacted with CO2 to make H2O according to the water gas shift reaction)."
- 4.7 CLAIM (evaporation of molten ZnCl2 at 873 K in argon with water vapor, laboratory): formation of zinc oxide by reaction of zinc chloride with water vapor was confirmed, and the oxide layer suppressed further evaporation.
  QUOTE [U-12-isij-2009-zncl2-evaporation-ar-o2-h2o p.1]: "and water vapor in Ar–H2O atmosphere was confirmed. It is concluded that zinc oxide formed by the reaction on surface of melt prevented the contact between zinc chloride and gas phase, and the evaporation of zinc chloride."
  QUOTE [U-12-isij-2009-zncl2-evaporation-ar-o2-h2o p.1]: "Evaporation behavior of ZnCl2 melts and ZnCl2–ZnO mixtures in Ar–O2–H2O atmosphere was observed at 873 K"

### Inferences
- For a kiln the effect of steam is indirect: steam alone (oxidizing) should not raise zinc loss, but steam together with any reductant (CO, hydrocarbons, carbon, hot iron) supplies hydrogen that reduces ZnO; this rests on 4.1, 4.4 and D7a.

### Gaps
- Looked for and not found: any measured or tabulated pressure of Zn(OH)2(g) or ZnOH(g) over ZnO. The round-2 text G-72 (Jackson 1971) lists ZNOH and ZN(OH)2 among estimated gaseous hydroxides, but its OCR is too garbled to quote a number.

## 5. Chloride

### Takeaway
Zinc chloride boils at 1004 K, far below kiln temperature, and chloride converts ZnO to ZnCl2 vapor: with CaCl2 in air about a quarter of the zinc left oxide briquettes in 10 minutes at 1025 to 1175 °C, rising to about 37 percent at a Cl/Zn mole ratio of 6. On cooling in moist gas ZnCl2 reverts to ZnO.

### Cited Findings
- 5.1 CLAIM (boiling point): see D20.
- 5.2 CLAIM (ZnO-Fe2O3 sintered mixtures with CaCl2, 1 173 to 1 323 K, flowing nitrogen, laboratory gravimetry): weight loss was mainly volatilization of ZnCl2; apparent activation energy between 110 and 175 kJ/mol.
  QUOTE [U-06-isij-2010-zno-fe2o3-cacl2-chlorination p.5]: "(1) The weight loss of specimen was mainly due to the volatilization of ZnCl2."
  QUOTE [U-06-isij-2010-zno-fe2o3-cacl2-chlorination p.5]: "CaCl2 system was investigated by gravimetry from 1 173 to 1 323 K with N2 gas of 600 cm3/min."
  QUOTE [U-06-isij-2010-zno-fe2o3-cacl2-chlorination p.5]: "ZnO–Fe2O3–CaCl2 system was in the range between 110 and 175 kJ/mol."
- 5.3 CLAIM (oxidizing-chloridizing roasting with CaCl2 in air, 1 025–1 175°C, laboratory briquettes with 0.2 mass% Zn): see D21.
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.1]: "of 1 025–1 175°C in air by simulating the chloridizing roasting process of pyrite cinder and metallurgy slag"
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.1]: "compositions of briquettes (0.2 mass% Zn) which used to"
- FIGURE-READ (5.3a) [U-07-isij-2011-zinc-phases-cacl2-air p.4 Fig.5]: at 1 125°C and Cl/Zn = 2.4, zinc removal from ZnO about 23.2 % after 5 min, 24.2 % after 10 min, 24.6 % after 15 min and 26.5 % after 20 min (±0.3).
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.4]: "Fig. 5. Effect of time on Zn removal rate from various zinc phases"
- FIGURE-READ (5.3b) [U-07-isij-2011-zinc-phases-cacl2-air p.4 Fig.6]: at 1 125°C for 10 min, zinc removal from ZnO about 22.9 % at Cl/Zn 1.2, 24.3 % at 2.4, 29.3 % at 3.6, 34.5 % at 4.8 and 36.7 % at 6; from zinc ferrite 10.6, 16.3, 21.0, 30.9 and 38.3 % (±0.5).
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.4]: "Fig. 6. Effect of Cl dosage on Zn removal rate from various zinc phases (chlorinating at 1 125°C for 10 min)."
- FIGURE-READ (5.3c) [U-07-isij-2011-zinc-phases-cacl2-air p.3 Fig.3]: standard Gibbs energy of 1/2 ZnO + HCl = 1/2 ZnCl2 + 1/2 H2O is negative over the whole plotted range: about -39 kJ/mol at 100 °C, about -8 kJ/mol at about 730 °C (the kink at the ZnCl2 boiling point) and about -16 kJ/mol at 1300 °C (±2).
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.3]: "Fig. 3. Relationships between Gibbs free energy of zinc phases"
- 5.4 CLAIM (same study): in the oxidizing roast, more than 80% of ZnS is oxidized to ZnO within 5 min in air at 850°C.
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.3]: "more than 80% ZnS has been oxidized to ZnO within 5 min in air at 850°C"
- 5.5 CLAIM (Knudsen effusion over slag with chlorine added): with chlorine, gaseous ZnCl2 is predominant; because zinc chloride gives much higher vapor pressure than metallic zinc the chloride was measured at 973 to 1058 K (against 1383–1583 K for metallic zinc, finding 3.12).
  QUOTE [U-11-matertrans-2006-zn-zncl2-vapor-pressure-slag p.1]: "In the case of Cl addition, gaseous ZnCl2 is predominant and the formation ratio of metallic Zn and FeCl2 can be neglected."
  QUOTE [U-11-matertrans-2006-zn-zncl2-vapor-pressure-slag p.4]: "vapor pressure than metallic Zn, the temperature range of the measurement is set at between 973 and 1058 K."
- 5.6 CLAIM (molten ZnCl2 at 873 K, flowing gas at 400 cm3/min, laboratory crucible): the rate of weight loss was 0.049 g/min in pure argon and 0.037 g/min in Ar–5%H2O.
  QUOTE [U-12-isij-2009-zncl2-evaporation-ar-o2-h2o p.2]: "was 0.049 g/min with pure Ar atmosphere, and it decreased with increasing water vapor content to 0.037 g/min with Ar–5%H2O atmosphere."
  QUOTE [U-12-isij-2009-zncl2-evaporation-ar-o2-h2o p.2]: "ZnCl2 in Ar–H2O atmosphere at 873 K with 400 cm3/ min gas flow rate."
- 5.7 CLAIM (same study, ZnCl2–ZnO mixture in Ar–H2O): the residue was converted to zinc oxide after 60 min.
  QUOTE [U-12-isij-2009-zncl2-evaporation-ar-o2-h2o p.1]: "nated at about 50% of initial weight in Ar–H2O atmosphere, and the residue was converted to zinc oxide after 60 min experiments."
- 5.8 CLAIM (brass-smelter dust reduced with 10 pct charcoal at 1,050° C; table columns: pct vaporized Zn, Pb, ratio, residue): adding 4 pct NaCl to dust X raised zinc vaporized from 83.0 to 95.8 pct; water-leaching the sodium and chloride from dust Z lowered it from 95.5 to 72.3 pct.
  QUOTE [S-41-usbm-ri7880-brass-smelter-dust-1974 p.11]: "None (Na + Cl = 1.3 pct in original dust) 83.0 15.9 0.19 22.2 4 pct NaCl [...] 95.8 26.0 .27 10.4"
  QUOTE [S-41-usbm-ri7880-brass-smelter-dust-1974 p.11]: "None (Na+ Cl = 3.4 pct in original dust) 95.5 33.6 .35 14.6 Water-leached dust (Na + Cl <0. 2 pct) [...] 72.3 .1 - 25.8"
  QUOTE [S-41-usbm-ri7880-brass-smelter-dust-1974 p.11]: "These dusts were mixed with 10 pct charcoal and reduced at 1,050° C."

### Inferences
- In salt or soda firing the chloride route does not need reduction: 5.3 was in air. The removal fractions in 5.3 are from briquettes of iron oxide with 0.2 percent zinc and solid CaCl2 mixed in; a glaze surface meeting HCl or NaCl vapor has much less intimate contact, so these are upper bounds for the same time.
- 5.6 and 5.7 imply that zinc leaving as chloride meets water vapor on cooling and converts at least partly to ZnO (releasing HCl), so the catch downstream should be expected as a mixture of oxide, chloride and oxychloride, not pure ZnCl2. The study was at 873 K on a melt surface, not on an aerosol.

### Gaps
- No vapor-pressure table or equation for ZnCl2 was saved; only the boiling point (D20).
- No kinetics for ZnO with HCl gas, Cl2 or NaCl vapor at 600 to 1300 °C were found in a retrievable text; the saved chlorination studies use solid or molten CaCl2 in contact with the oxide.
- Zinc chloride smoke literature was not searched (out of scope under the protocol).

## 6. Sulfur

### Takeaway
Zinc sulfate decomposes through an oxysulfate at about 840 to 1020 °C when heated, and by equilibrium it is the stable solid only below roughly 530 to 630 °C for 10 to 100 ppm SO2 in oxygen-bearing flue gas; so ZnO fume can sulfate in the cool part of a flue but not in the kiln. Zinc sulfide is only slightly volatile at 1000° and in air it oxidizes to ZnO within minutes.

### Cited Findings
- 6.1 CLAIM (NBS compilation, equilibrium): see D19, D19a. The tabulated pressures are calculated and involve an extrapolation of the free-energy function of ZnSO4 above 1000 °K.
  QUOTE [U-04-stern-weise-1966-nsrds-nbs7-sulfates p.44]: "The pressures tabulated below are based on high temperature thermal data in [2], and involve an extrapolation of the free-energy function of ZnS04 above 1000 °K."
- 6.2 CLAIM (same compilation, relaying thermogravimetry by Terem and Akalan): ZnSO4 decomposed in two steps, to an oxysulfate between 1113 and 1173 °K and from the oxysulfate to ZnO between 1233 and 1293 °K.
  QUOTE [U-04-stern-weise-1966-nsrds-nbs7-sulfates p.44]: "using a thermogravimetric technique. Between 1113 and 1173 °K, Ea for the reaction"
  QUOTE [U-04-stern-weise-1966-nsrds-nbs7-sulfates p.44]: "is 212 kj (50.6 kcal). Between 1233 and 1293 °KEa for the reaction"
- 6.3 CLAIM (same compilation, ranking by equilibrium SO3 pressure at 1000 °K): ZnSO4 to ZnO has 2.18 x 10-3 atm, between CuSO4 (1.36 x 10-2) and PbSO4 (1.30 x 10-7), with CaSO4 at 4.74 x 10-12.
  QUOTE [U-04-stern-weise-1966-nsrds-nbs7-sulfates p.45]: "CuS04 CuO 1.36 X 10-2 BeS04 BeO 1.19 X 10-2 ZnS04 ZnO 2.18 x 10-3 Th(S04 )-2 Th02 1.56 x 10-3 MnS04 Mn304 7.19 x 10-4 PbS04 PbO (yellow) 1.30 x 10-7 CaS04 CaO 4.74 x 10- 12"
- 6.4 CLAIM (NIST-JANAF table for ZnSO4(cr), independent tabulation; columns T/K, Cp, S, -[G-H(Tr)]/T, H-H(Tr), enthalpy of formation, Gibbs energy of formation in kJ/mol, log Kf): at 1000 K the Gibbs energy of formation is -598.031 kJ/mol; the table records an alpha-beta transition at 1013.000 K.
  QUOTE [U-01-janaf-znso4-cr table]: "1000 142.005 274.954 177.110 97.844 -1032.317 -598.031 31.238 1013.000 142.130 276.789 178.377 99.691 ALPHA <--> BETA"
- 6.5 CLAIM (1923 treatise relaying Doeltz and Graumann and Biltz; "zine" is the OCR's spelling): zinc blende and artificial zinc sulphide are but slightly volatile at 1000° and copiously at 1200°; zinc blende begins to sublime at 1178°.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc sulphide, book p.597]: "and artificial zinc sulphide are but slightly volatile at 1000°, but copiously at 1200° ; and, according to W. Biltz, zinc blende begins to sublime at 1178°"
- 6.6 CLAIM (oxidation of ZnS in air): see 5.4.
- 6.7 CLAIM (review of top-submerged-lance smelting): sulfate formation in the cooler sections of the off-gas path depends on the oxygen potential.
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.27]: "Fe+3 (slag)/Fe+2 (slag) and sulfate formation in cooler sections of the off gas path depend on the oxygen potential."

### Inferences
- D19a places the oxide-to-sulfate boundary in the duct, well downstream of a kiln at 1000 to 1300 °C; whether sulfate actually forms there depends on kinetics for which no source was found.
- A sulfur-bearing reduction atmosphere could in principle carry zinc as sulfide vapor above about 1200 °C (6.5), but 5.4 shows the sulfide does not survive oxidizing gas.

### Gaps
- The primary Zn-S-O equilibrium study (Ingraham and Kellogg 1963) could not be retrieved (see Excluded); 6.1 rests on a compilation that flags its own extrapolation above 1000 K.
- No rate of sulfation of ZnO fume by SO2/O2 at 300 to 650 °C was found.

## 7. Stable zinc compounds that hold zinc back: willemite, gahnite, zinc ferrite

### Takeaway
Combination with silica, alumina or iron oxide lowers ZnO activity (0.26 for willemite with silica at 1275 K, 0.037 for ferrite with hematite at 1100 K, both by calculation from quoted Gibbs energies) and slows reduction: zinc aluminate reduced 20 to 90 times more slowly than free ZnO in hydrogen at 900 to 1050 °C.

### Cited Findings
- 7.1 CLAIM (willemite): see D22, D22a. The assessed melting point of willemite is 1512 °C (1785 K), and the assessed enthalpy of formation from the oxides at 298 K is -31.4 kJ/mol.
  QUOTE [U-18-isomaki-2019-zno-sio2-assessment-aalto p.9]: "The assessed melting point of willemite is 1512 °C (1785 K)"
  QUOTE [U-18-isomaki-2019-zno-sio2-assessment-aalto p.11]: "298 K is -31.4 kJ/mol, which is very well in the range of the experimental literature data."
- 7.2 CLAIM (zinc ferrite, e.m.f. study at 1,100 K printed "1.100 K"; English abstract of a Japanese paper): the standard Gibbs energy of ZnO(s) + Fe2O3(s) = ZnFe2O4(s) is -30160 J/mol.
  QUOTE [U-19-shigen-1993-feo-zno-znfe2o4-activities p.1]: "actions at 1.100 K were also obtained as follows:"
  QUOTE [U-19-shigen-1993-feo-zno-znfe2o4-activities p.1]: "and ZnO(s)+ Fe2O3(s)= ZnFe2O4(s),-30160J"
- CALC (7.2a): activity of ZnO in zinc ferrite coexisting with Fe2O3 at 1100 K = exp(-30160 / (8.314 x 1100)) = exp(-3.298) = 0.037 ; inputs from the QUOTE lines directly above
- 7.3 CLAIM (zinc aluminate against free ZnO in hydrogen): see D12.
- CALC (7.3a): ratio of rate constants, free ZnO to ZnO·Al2O3: 1.4e-3 / 1.54e-5 = 91 at 900 °C; 2.18e-2 / 1.09e-3 = 20 at 1050 °C ; inputs from the D12 QUOTE
- 7.4 CLAIM (zinc ferrite in chloridizing roasting in air): see D21 and 5.3b; the paper states that ZnFe2O4 is refractory to remove because of the gangue present, and that the difference disappears if enough chloride is added.
  QUOTE [U-07-isij-2011-zinc-phases-cacl2-air p.1]: "It is shown that ZnS and ZnO is much easier to remove, ZnFe2O4 is refractory to remove because of the presence of gangues. If enough chloride additives were added, the differences of Zn removal rate among ZnS, ZnO and ZnFe2O4 would disappear."
- 7.5 CLAIM (1923 treatise, zinc smelting practice; "Zine" is the OCR's spelling): zinc silicate ores, willemite and hemimorphite, are also reduced by carbon but at a higher temperature than is required for the oxide.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc, extraction, book p.411]: "silicate ores—willemite and hemimorphite—are also reduced by carbon, but at a higher temp. than is required for the oxide."
- 7.6 CLAIM (Knudsen-cell study of ZnO): mixing fused silica particles with the ZnO lowered the apparent equilibrium constants measured, while alumina had no effect on ZnO evaporation.
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.24]: "Next, some particles of fused silica were mixed with the zinc oxide sample in the alumina cell. The apparent equilibrium constants measured after this addition (experiments 32, 34, 35, and 36) are lower than the"
  QUOTE [U-02-anthrop-searcy-1964-zno-sublimation-ucrl10708 p.24]: "This fact implies that alumina has no effect on the zinc oxide evaporation."

### Inferences
- A zinc-saturated crystalline glaze carries zinc both in willemite crystals and in the melt; D22a suggests willemite with free silica lowers the zinc pressure about fourfold relative to raw ZnO, which is a modest protection compared with the 1000-fold effect of the gas atmosphere (1.5a).
- 7.6 (alumina without effect in a Knudsen cell at about 1300 to 1430 K over hours) and D12 (aluminate reducing 20 to 90 times more slowly) are not in conflict: the first concerns loose mixtures that had not reacted, the second a formed spinel.

### Gaps
- No Gibbs energy of formation for gahnite (ZnAl2O4) was found in a retrievable text; the usual primary source (Jacob 1976) is not open (see Excluded).
- D22a uses a single literature line from the assessment's comparison table at the top of its stated range; the assessment's own optimized function was not evaluated.

## 8. Re-oxidation and condensation of zinc vapor on cooling

### Takeaway
Zinc vapor does not re-oxidize in CO2/H2O-bearing gas until it has cooled below about 835 °C; below that ZnO grows mainly on surfaces (walls, existing dust), fastest with water vapor present, and with fast quenching part of the zinc arrives as metal particles of micrometres and below. With free oxygen and no nucleation sites, zinc vapor and oxygen can coexist metastably.

### Cited Findings
- 8.1 CLAIM (laboratory flow reactor, Zn in CO2-CO-H2O-N2): see D17, D18. Almost all experiments, including CO2:CO = 40/7 with 5 pct water, had their highest deposition temperature below 1108 K.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.7]: "including experiments with CO2:CO = 40/7 and 5 pct water content, had their highest temperature of deposition below 1108 K"
- 8.2 CLAIM (same study, fitted surface-reaction rates in mol m-2 s-1; the extraction garbles the equations, printing 50.2 as "50:2" and 32.9 as "32:9", minus signs as "/C0"): rate of oxidation by CO2 = 406 exp(-50.2 kJ/mol / RT)(pZn pCO2 - pCO/Keq); by H2O = 32.9 exp(-13.7 kJ/mol / RT)(pZn pH2O - pH2/Keq).
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.2]: "406 exp /C050:2kJ=mol RT /C18/C19 pZnpCO2 /C0 pCO=Keq;CO2"
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.2]: "32:9 exp /C013:7kJ=mol RT /C18/C19 pZnpH2O /C0 pH2 =Keq;H2O"
- 8.3 CLAIM (same study): the fitted rates predict measured deposition only to within about one order of magnitude.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.9]: "experiments, deviations from the predicted rate and the experimental rate were around one order of magnitude"
- 8.4 CLAIM (same study, deposit form): ZnO formed heterogeneously as a hard uniform thin white layer on the tube wall; metallic zinc caught on the off-gas filter was at most 2 micrometres ("2 lm" in the extraction) with most particles nanoparticle agglomerations.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.7]: "ated from the wall of the quartz tubing, was a hard uniform thin white layer on the inside of the quartz sections."
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.7]: "The largest particles are 2 lm in diameter, whereas most particles are nanoparticle agglomerations"
- 8.5 CLAIM (same study): homogeneous ZnO (loose white powder of tetrapod-shaped crystals) was seen in only two experiments, those held at 1223 K as long as possible; all other ZnO deposition was heterogeneous.
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.7]: "observed in any other experiments and all other ZnO deposition was determined to be heterogeneous formations"
  QUOTE [U-03-bronson-2017-osti1364542-zinc-fume-oxidation-condensation p.7]: "one of only two experiments (4.1 to 4.2, where temperatures were held at (1223 K) 950"
- 8.6 CLAIM (re-oxidation of zinc vapor in CO-CO2, laboratory, English abstract of a Japanese paper): oxidation accelerated with CO2/CO ratio; dusts such as FeO, Fe2O3, coke and fly ash accelerated it; the ZnO deposited easily on silica wool or the silica tube as hexagonal pyramid or prism crystals, becoming a fine powder as zinc vapor concentration increased.
  QUOTE [U-15-shigen-1995-oxidation-kinetics-zinc-vapor p.1]: "Dusts such as FeO, Fe2O3, coke and fly ash also accelerated the oxidation rate."
  QUOTE [U-15-shigen-1995-oxidation-kinetics-zinc-vapor p.1]: "Deposited crystals of zinc oxide were hexagonal pyramid or prism shape. The particle size decreased to fine powder with an increase in concentration of zinc vapor."
- 8.7 CLAIM (zinc vapor with oxygen, solar ZnO dissociation work relayed by a review): oxidation of zinc is heterogeneous and, without nucleation sites, Zn(g) and O2 can coexist in a meta-stable state.
  QUOTE [U-05-loutzenhiser-2010-materials-zn-zno-cycle-review 4. Solar Reactor Technology]: "It was found that the oxidation of Zn is a heterogeneous process and, in the absence of nucleation sites, Zn(g) and O2 can coexist in a meta-stable state."
- 8.8 CLAIM (same review, quench of Zn(g) + O2 from a 10 kW solar reactor by argon injection): the deposited solids were spherical particles of 0.1–30 μm; with argon quench at 20,000 to 120,000 K/s the zinc content of collected particles was 40–94% for Ar/Zn(g) dilutions of 170 to 1,500.
  QUOTE [U-05-loutzenhiser-2010-materials-zn-zno-cycle-review 4. Solar Reactor Technology]: "revealed the formation of spherical particles of sizes in the 0.1–30 μm range"
  QUOTE [U-05-loutzenhiser-2010-materials-zn-zno-cycle-review 4. Solar Reactor Technology]: "cooling rates from 20,000 to 120,000 K s-1, suppressing the formation of ZnO in the gas phase and at the walls. Zinc content of the collected particles downstream varied in the range 40–94% for Ar/Zn(g) dilutions of 170 to 1,500"
- 8.9 CLAIM (1923 treatise, retort zinc condensers, concentrated zinc vapor in carbon monoxide; "zine" is the OCR's spelling): zinc vapor condensed below about 415° forms a powder, zinc dust or blue powder, usually metallic zinc with 8 to 10 per cent of zinc oxide; above 550° it does not condense at all.
  QUOTE [U-24-mellor-1923-treatise-vol4-zinc-ocr §Zinc, extraction, book p.411]: "When the zinc vapour is condensed below about 415°, it forms a powder—called zine dust, blue powder, zine fume, or poussiére > which is usually a mixture of 8 to 10 per cent. of zinc oxide with metallic zinc ; if the temp. of the receiver exceeds 550° the vapour does not condense at all."
- 8.10 CLAIM (Waelz kiln and slag fuming): see 3.11; in the review of fuming the zinc and lead are oxidized above the bath to their oxides, creating dust.
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.29]: "Zinc and lead are oxidized above the bath to their respective oxides, thus creating"

### Inferences
- A kiln exhaust cools far more slowly than 250 K/s and is dilute, so by D17, D18 and 8.5 the zinc should arrive at the collector as ZnO, much of it deposited on duct walls and on other dust between about 835 °C and a few hundred degrees, the rest as fine oxide. Metallic zinc particles are expected only if oxygen-free reducing gas is quenched fast.
- 8.7 (metastable Zn + O2) was observed in inert-diluted, particle-free laboratory gas; kiln gas carries nuclei, so it should not be relied on to keep zinc in the vapor.

### Gaps
- No measured size distribution of ZnO formed by oxidation of dilute zinc vapor in combustion gas was saved by this thread (collectors and fume are another thread's topic).
- The thesis with residence-time data for Zn(g) oxidation by steam and CO2 (Venstrom 2012) exceeds the file-size limit (see Excluded).

## Sources (new in this thread)

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence statement | Type |
|---|---|---|---|---|---|---|---|
| U-01 | NIST-JANAF Thermochemical Tables, Zinc Sulfate (ZnSO4), cr; table dated March 1979 | 1979 (table date) | https://janaf.nist.gov/tables/O-071.html | curl | 250 (complete short document: one data table) | not determined | government |
| U-02 | Anthrop D.F., Searcy A.W. Sublimation and thermodynamic properties of zinc oxide. Lawrence Radiation Laboratory report UCRL-10708 Rev. (submitted to J. Phys. Chem.) | 1964 | https://escholarship.org/content/qt9kf9b7tn/qt9kf9b7tn.pdf | WebFetch (curl got an empty challenge response); scanned, OCR errors | 8514 | US Government work disclaimer page; licence not determined | government |
| U-03 | Bronson T.M., Ma N., Zhu L.Z., Sohn H.Y. Oxidation and condensation of zinc fume from Zn-CO2-CO-H2O streams relevant to steelmaking off-gas systems. Accepted manuscript LA-UR-16-25438, Metall. Mater. Trans. B, doi 10.1007/s11663-016-0910-8 | 2017 | https://www.osti.gov/pages/servlets/purl/1364542 | curl; equations extract with garbled symbols | 7040 | "Approved for public release" | peer-reviewed |
| U-04 | Stern K.H., Weise E.L. High temperature properties and decomposition of inorganic salts, Part 1. Sulfates. NSRDS-NBS 7 | 1966 | https://nvlpubs.nist.gov/nistpubs/Legacy/NSRDS/nbsnsrds7.pdf | curl; scanned, OCR errors | 22614 | not determined (US Government publication) | government |
| U-05 | Loutzenhiser P.G., Meier A., Steinfeld A. Review of the two-step H2O/CO2-splitting solar thermochemical cycle based on Zn/ZnO redox reactions. Materials 3(11), 4922-4938 | 2010 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC5445778/fullTextXML | curl | 6619 | "open access article distributed under the terms and conditions of the Creative Commons Attribution" licence | peer-reviewed (review) |
| U-06 | Guo T., Hu X., Matsuura H., Tsukihashi F., Zhou G. Chlorination of zinc in the ZnO–Fe2O3–CaCl2 system (title line not read in the saved text; subject from its conclusions). ISIJ International 50(8), 1084–1088 | 2010 | https://www.jstage.jst.go.jp/article/isijinternational/50/8/50_8_1084/_pdf | curl | 3144 | not determined | peer-reviewed |
| U-07 | Zhu D., Chen D., Pan J., Zheng G. Chlorination behaviors of zinc phases by calcium chloride in high temperature oxidizing-chloridizing roasting. ISIJ International 51(11), 1773-1777 | 2011 | https://www.jstage.jst.go.jp/article/isijinternational/51/11/51_11_1773/_pdf | curl | 2802 | not determined | peer-reviewed |
| U-08 | Lee T.-H., Joo S.-H., Nersisyan H.H., Kong M.-S., Lee J.-W., Park K.-W., Lee J.-H. Reduction kinetics of zinc powder from brass converter slag by pyrometallurgical method using hydrogen gas. KONA Powder and Particle Journal 33, 278-286 | 2016 | https://www.jstage.jst.go.jp/article/kona/33/0/33_2016009/_pdf | curl | 4186 | not determined | peer-reviewed |
| U-09 | Itoh S., Azakami T. Reduction rates of zinc oxide with metallic iron and carbon monoxide. Shigen-to-Sozai 108(12), 843 (Japanese, English abstract and captions) | 1992 | https://www.jstage.jst.go.jp/article/shigentosozai1989/108/12/108_12_843/_pdf | curl | 2799 | not determined | peer-reviewed |
| U-10 | Kim B.-S., Yoo J.-M., Park J.-T., Lee J.-C. A kinetic study of the carbothermic reduction of zinc oxide with various additives. Materials Transactions 47(9), 2421-2426 | 2006 | https://www.jstage.jst.go.jp/article/matertrans/47/9/47_9_2421/_pdf | curl | 4024 | not determined | peer-reviewed |
| U-11 | Zhang Y., Shibata E., Kasai E., Nakamura T. Vapor pressure of zinc and zinc chloride in the FetO-CaO-SiO2-Al2O3 slag system. Materials Transactions 47(5), 1341-1346 | 2006 | https://www.jstage.jst.go.jp/article/matertrans/47/5/47_5_1341/_pdf | curl | 4635 | not determined | peer-reviewed |
| U-12 | Yajima K., Matsuura H., Tsukihashi F. Evaporation behavior of zinc chloride in Ar–O2–H2O atmosphere. ISIJ International 49(1), 10-16 | 2009 | https://www.jstage.jst.go.jp/article/isijinternational/49/1/49_1_10/_pdf | curl | 4057 | not determined | peer-reviewed |
| U-13 | Kim B.-S., Lee J.-C., Jeong S.-B., Lee H.-I., Kim C.W. Kinetics of the volatilization removal of zinc from manganese dust. Materials Transactions 51(7) | 2010 | https://www.jstage.jst.go.jp/article/matertrans/51/7/51_M2010108/_pdf | curl | 4074 | not determined | peer-reviewed |
| U-14 | Shen R., Zhang G., Dell'Amico M., Brown P., Ostrovski O. Reduction of zinc oxide in manganese furnace dust with tar. ISIJ International 46(1), 8–13 | 2006 | https://www.jstage.jst.go.jp/article/isijinternational/46/1/46_1_8/_pdf | curl | 4099 | not determined | peer-reviewed |
| U-15 | Noguchi F., Nakamura T., Ueda Y. Oxidation kinetics of zinc vapor. Shigen-to-Sozai 111, 186-190 (Japanese, English abstract) | 1995 | https://www.jstage.jst.go.jp/article/shigentosozai1989/111/3/111_3_186/_pdf | curl | 2640 | not determined | peer-reviewed |
| U-16 | Itoh S., Ohta M., Nakazawa S., Azakami T. Reduction rates of hematite, zinc oxide pellets with CO-CO2 gas mixtures. Shigen-to-Sozai 105(12), 951 (Japanese, English abstract) | 1989 | https://www.jstage.jst.go.jp/article/shigentosozai1989/105/12/105_12_951/_pdf | curl | 3742 | not determined | peer-reviewed |
| U-17 | Azuma K., Okamura K., Fukutomi M. Reduction rates of zinc oxide in zinciferous slags. Journal of the Mining and Metallurgical Institute of Japan 92(1057), 171-176 (Japanese, English abstract) | 1976 | https://www.jstage.jst.go.jp/article/shigentosozai1953/92/1057/92_1057_171/_pdf | curl | 1828 | not determined | peer-reviewed |
| U-18 | Isomäki I., Zhang R., Xia L., Hellstén N., Taskinen P.A. Thermodynamic assessment of ZnO-SiO2 system. Transactions of Nonferrous Metals Society of China (Aalto University repository copy; its citation line gives 2018, the file name 2019) | 2018 | https://acris.aalto.fi/ws/portalfiles/portal/32861213/CHEM_Isom_ki_et_al_ZnO_SiO2_assessment_2019_Transactions_of_Nonferrous_Metals.pdf | curl | 5686 | CC BY-NC-ND (stated on the repository copy) | peer-reviewed |
| U-19 | Itoh S., Azakami T. Phase relations and activities of the FeO-ZnO-ZnFe2O4-Fe3O4 system. Shigen-to-Sozai 109, 179-184 (Japanese, English abstract) | 1993 | https://www.jstage.jst.go.jp/article/shigentosozai1989/109/3/109_3_179/_pdf | curl | 3086 | not determined | peer-reviewed |
| U-21 | Leonard R.B. Effects of light and oxygen content on the evaporation rate of zinc oxide. M.S. thesis, University of California, Berkeley; UCRL-17108 | 1966 | https://escholarship.org/content/qt7qq559h1/qt7qq559h1.pdf | WebFetch; scanned, OCR errors | 4011 | US Government work disclaimer page; licence not determined | thesis |
| U-22 | Leonard R.B., Searcy A.W. The variation of vaporization rates with orientation for basal planes of zinc oxide and cadmium sulfide. Lawrence Radiation Laboratory report UCRL-20392 | 1971 | https://escholarship.org/content/qt5ks8b7r5/qt5ks8b7r5.pdf | WebFetch; scanned, OCR errors | 5883 | US Government work disclaimer page; licence not determined | government |
| U-24 | Mellor J.W. A Comprehensive Treatise on Inorganic and Theoretical Chemistry, vol. IV (Ra and Ac families, Be, Mg, Zn, Cd, Hg). Longmans, Green and Co., London. Internet Archive OCR text of item comprehensivetre0004jwme; no page markers, cited by section and book page | 1923 | https://archive.org/download/comprehensivetre0004jwme/comprehensivetre0004jwme_djvu.txt | curl; the host's own OCR text saved as the raw file | 809219 | not determined (1923 publication) | other (reference treatise, secondary compilation) |
| U-25 | Klimm D., Schulz D., Ganschow S., Galazka Z., Uecker R. Growth techniques for bulk ZnO and related compounds. arXiv:1111.4302 | 2011 | https://arxiv.org/pdf/1111.4302 | curl | 4338 | not determined | preprint (review) |

IDs U-20 and U-23 were used for downloads that were deleted (not cited): U-20 a USGS bulletin whose tables extracted unusably and two blocked thesis pages; U-23 a ten-page preprint whose numbers exist only in a figure. Raw files for this thread total 43 MB.

Earlier-round sources cited here by existing ID: G-05, G-76, H-01, H-14 (round 2 folder); R-13, R-27, S-41 (round 3 folder).

## Excluded - full text not retrieved

- Richards G.G. Kinetics of the zinc slag fuming process. PhD thesis, University of British Columbia, 1983. https://open.library.ubc.ca/media/download/pdf/831/1.0078664/1 . Routes tried: curl and WebFetch on the UBC download link; both returned the university's "request was blocked" page. No other open copy looked for beyond a web search. UNVERIFIED LEAD: in-plant slag sampling showed zinc elimination roughly linear in time, controlled by coal entrainment and ferrous iron oxidation.
- Venstrom L.J. The oxidation of zinc vapor and non-stoichiometric ceria by water and carbon dioxide to produce hydrogen and carbon monoxide. PhD thesis, University of Minnesota, 2012. https://conservancy.umn.edu (item 4b359e69-2cdf-4305-90cc-7157f95529df). The PDF is 34.7 MB, over the 20 MB limit; the repository's text bitstream held only 85 words. UNVERIFIED LEAD: more than 85 percent of Zn(g) converted to ZnO in under 1 s at 800 to 1150 K by heterogeneous reaction.
- ETH Zurich theses on ZnO dissociation and zinc re-oxidation (for example Melchior 2009, https://www.research-collection.ethz.ch/mapping/eserv/eth:1119/eth-1119-02.pdf). The repository returned an "Access Restricted" page to curl and a title-only page to WebFetch; the CORE copy (https://core.ac.uk/download/159152459.pdf) returned an HTML stub. UNVERIFIED LEAD: reactor models coupling ZnO dissociation kinetics with heat transfer.
- Ingraham T.R., Kellogg H.H. Thermodynamic properties of zinc sulfate, zinc basic sulfate and the system Zn-S-O. Canada Mines Branch Research Report R122, 1963. https://download-telecharger.services.geo.ca/pub/nrcan_rncan/publications/STPublications_PublicationsST/306/306886/cmb_rr_r122.pdf . curl and WebFetch both returned HTTP 404. UNVERIFIED LEAD: decomposition pressures of ZnSO4 and ZnO·2ZnSO4.
- Okura T. et al., reduction of zinc oxide sinter by CO, High Temperature Materials and Processes 21 (2002) 59. https://www.degruyterbrill.com/document/doi/10.1515/HTMP.2002.21.1-2.59/pdf . curl returned an empty body. UNVERIFIED LEAD: activation energy about 124 kJ/mol below 1273 K.
- Guger C.E., Manning F.S. Kinetics of zinc oxide reduction with carbon monoxide. Metallurgical Transactions 2 (1971). Publisher page only (link.springer.com returned HTTP 503 to curl on two other articles tried the same day); not fetched. UNVERIFIED LEAD: activation energy 159 kJ/mol, which U-09 says agrees with its own value.
- Cheng et al., Metall. Mater. Trans. B 2022 (doi 10.1007/s11663-022-02449-x) and a JOM 2023 article (doi 10.1007/s11837-023-05732-7) on zinc fuming from fayalite slag: link.springer.com returned HTTP 503 "Service Unavailable" pages. UNVERIFIED LEAD: liquid-phase mass transfer of ZnO is the likely rate-controlling step.
- Jacob K.T. Gibbs free energies of formation of ZnAl2O4 and ZnCr2O4. Thermochimica Acta 15 (1976) 79-87. Repository record (repository.ias.ac.in/94758) states full text not available. UNVERIFIED LEAD: formation of ZnAl2O4 from the oxides about -10,750 + 1.57T cal.
- Montanuniversität Leoben theses on hydrogen reduction of electric-arc-furnace dust and zinc ferrite (pureadmin.unileoben.ac.at/portal/files/28421781/AC17237010.pdf and .../10614270/AC16726422.pdf): curl received 5 kB HTML pages, not the PDFs. UNVERIFIED LEAD: none drawn.
- Natha et al., Reduction of ZnO using hydrogen: a kinetic study (McMaster record experts.mcmaster.ca/scholarly-works/3763285): abstract page only. UNVERIFIED LEAD: activation energies 104 to 118 kJ/mol at 600 to 1000 °C.
- Robie R.A., Hemingway B.S., Fisher J.R., USGS Bulletin 1452 (20.9 MB) and Bulletin 2131 (21.8 MB): over the 20 MB limit, not downloaded. USGS Bulletin 1259 (9.8 MB) was downloaded, but its high-temperature tables extract with the columns separated, so it was deleted and not used.
- Sossi P.A. et al., Evaporation of moderately volatile elements from silicate melts: experiments and theory, Geochim. Cosmochim. Acta 2019: only institutional record pages found; used through the G-05 review instead.

## Looked for, not found

- Gaseous zinc hydroxide pressures over ZnO in steam: web searches "Zn(OH)2 gas zinc hydroxide volatility water vapor ZnO high temperature thermodynamics" and "Zn(OH)2(g) OR gaseous zinc hydroxide ZnO volatility steam transpiration measured partial pressure"; grep of the earlier rounds' texts (B-54, G-72, G-05). Nothing quotable.
- A ZnO table in NIST-JANAF: the JANAF zinc index page (janaf.nist.gov/tables/Zn-index.html) lists ZnSO4 and elemental zinc only.
- Area-specific evaporation rate of ZnO in air at 1000 to 1300 °C: web search "ZnO weight loss sintering evaporation rate air 1200 1300 1400 °C zinc oxide ceramics volatilization measured mg/cm2"; Europe PMC title searches on zinc evaporation/volatilization; J-STAGE title search "zinc evaporation". Only thresholds (D9) and historic percentages (2.7) were found.
- Open-access activity measurements of ZnO in iron-free CaO-SiO2-Al2O3 or borosilicate melts: web search "activity coefficient ZnO silicate slag CaO-SiO2-Al2O3 measurement open access"; J-STAGE searches "ZnO slag activity", "ZnO activity coefficient" (no hits). Only the relayed range in G-05.
- ZnCl2 vapor-pressure equation or table; kinetics of ZnO with HCl, Cl2 or NaCl vapor: web search "chlorination volatilization zinc oxide CaCl2 NaCl roasting temperature volatilization percent open access"; J-STAGE "zinc chloride vapor pressure". Only CaCl2 contact studies and a boiling point.
- Zinc evaporation from glass melts: web search "zinc evaporation from glass melt ZnO volatilization borosilicate glass melting rate" returned patents and an abstract; nothing new saved by this thread.
- Kinetics of ZnO reduction by methane: no retrievable text found in the solar-thermochemical review route (ETH repository blocked).
- Rate of sulfation of ZnO by SO2/O2 at flue temperatures: web search "zinc sulfate thermal decomposition temperature SO2 O2 equilibrium ZnO·2ZnSO4 report" returned equilibrium sources only.
- Europe PMC proved a poor route for this literature (title searches on zinc reduction kinetics, electric-arc-furnace dust, willemite, zinc chloride roasting returned biomedical and nanomaterial papers).

Denied or refused: no permission prompt and no search-tool policy refusal occurred in this thread. Host blocks met (not worked around): UBC Library, ETH Research Collection, CORE, De Gruyter, Leoben, Springer (HTTP 503), eScholarship to curl (its PDFs were fetched with WebFetch, which the protocol lists as a retrieval route).

## What this changes for the kiln design (my reasoning, not sourced fact)

1. Oxidizing firing (electric kiln, or fuel kiln with excess air), 1000 to 1300 °C. Zinc is a small load. The supports are D1a (zinc pressure over pure ZnO in air 1.3e-8 atm at 1300 K to 4.4e-5 atm at 1600 K), D7a (18.5 mg ZnO per m3 of sweeping gas at 1056 °C even in oxygen-free helium), D9 (mass loss in air remarkable only above 1450 °C), D13 (no measurable zinc loss from a silicate melt in air in 15 min at 1300 °C) and D15 (a 1150 °C glass melter emitted 0.03 to 0.22 percent of its zinc, less than its dust carryover). Transfer: D15 and D13 are melts like a glaze but bubbled or stirred; D7a is free ZnO, which over-states a glaze whose ZnO activity is lower (3.1). The coordinator's saturation ceiling from A-02 will bound this case; my thread adds that the real number should sit well below saturation of the whole exhaust, because only gas touching the ware saturates.
2. Reduction firing. This is the case that sizes a zinc capture stage. D4 and 1.5a give a zinc pressure about 1000 times that in air at CO/CO2 of only 0.01 at 1500 K, and 1 atm zinc at CO/CO2 of 2.5; D10c gives a surface-reaction ceiling near 1 to 8 g m-2 h-1 per percent of CO at 1273 to 1473 K over free ZnO; D14a shows a stirred silicate melt at 1300 °C losing about half its zinc in an hour at log fO2 -9 to -11 and 87 percent at -13; D11 and 2.15 show complete removal in tens of minutes when carbon touches the oxide. Transfer: the potter's CO/CO2 ratio is unknown (as in the tin rounds), the glaze is unstirred, and the CO rate constant is for dense ZnO pellets in CO-rich gas. I would treat "most of the zinc in the glaze surface layer can leave during a heavy reduction hold" as the design ceiling and inventory (grams of ZnO on the ware) as the practical bound, exactly as round 2 did for tin.
3. Water vapor does not create a separate duty. No hydroxide species was found; steam matters only as a carrier of hydrogen under reducing conditions (4.1, D7a) and as the fastest oxidant of zinc vapor on cooling (8.2, 4.6).
4. Salt and soda firing. Chloride moves zinc without reduction (D21: about a quarter of the zinc in 10 min at 1025 to 1175 °C from intimate CaCl2 mixtures in air), ZnCl2 boils at 1004 K (D20), and moist cooling converts it back toward ZnO with release of HCl (5.6, 5.7). So zinc in a salt kiln is expected in the exhaust as chloride vapor above roughly 730 °C and as oxide or oxychloride aerosol plus HCl after cooling: an addition to the salt-aerosol and HCl duty already identified, not a new stage. Transfer is weak: no source used NaCl vapor over a glaze.
5. Where the zinc lands. D17 and 8.4 say zinc vapor stays as vapor until below about 835 °C and then grows as oxide on surfaces; D18 and 8.8 say metal particles need quench rates of hundreds of K/s or more. For a kiln flue this points to ZnO deposits on the first cool surfaces (damper, flue, first duct) and ZnO fume beyond, with no metallic zinc unless a reducing exhaust is water-quenched while still above about 835 °C and oxygen-free. That matters for the hydrogen hazard already listed in the condensed findings (metallic zinc dust in sodium hydroxide liquor): burning out CO with air before the quench, which the tin rounds already recommend, also removes this route.
6. Sulfur. D19a puts sulfate formation at about 530 to 630 °C and below for 10 to 100 ppm SO2, so zinc sulfate (water-soluble) can form on collected fume in the cool duct or filter; it cannot form in the kiln. No rate was found, so this is a possibility to test in the catch, not a design load.
7. Glaze chemistry. Willemite and spinel formation help only modestly against thermodynamics (D22a: factor of about 4; 7.2a: factor of about 27 for ferrite at 1100 K) but can slow reduction strongly (7.3a: 20 to 90 times for aluminate in hydrogen). A matured, alumina-bearing glaze should therefore lose zinc more slowly under reduction than raw zinc oxide or an early-stage glaze layer; reduction begun before the glaze melts is the worse case.

## Checker

Run with the protocol's command plus the round-3 text folder appended as a fourth directory, because R-13, R-27 and S-41 are cited (protocol rule 3 allows them) and their texts are in `Tin fume in hot metal processes/sources/text`, which the command as printed in rule 8 does not list. The checker itself was not modified. Summary lines are pasted below.

With the four directories:
`zinc_vaporization_thermochemistry_and_rates.md: 136 quotes, 136 verified, 0 failed`

With the three directories exactly as printed in protocol rule 8:
`zinc_vaporization_thermochemistry_and_rates.md: 136 quotes, 120 verified, 16 failed`
All 16 are "NO SOURCE TEXT FILE" for R-13 (7 quotes), R-27 (3) and S-41 (6), the round-3 texts that the three-directory command does not search; none is a text mismatch. The coordinator should add `Tin fume in hot metal processes/sources/text` when re-running, or drop those 16 quote lines if round-3 IDs are not wanted here.

Page numbers in QUOTE lines are the `===== PAGE n =====` index of the saved text (filled by locating each quote in the text). For R-13, whose PDF carries a proof layout and a final layout, the index is that of the first occurrence. U-05 and H-01 are XML and are cited by section; U-24 has no page markers and is cited by section and the book's running page number; U-01 is a single table.

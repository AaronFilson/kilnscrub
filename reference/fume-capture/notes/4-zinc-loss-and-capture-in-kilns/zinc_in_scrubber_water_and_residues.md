# Zinc in scrubber water, its treatment and the solid residue (thread X)

Scope: what zinc oxide fume, zinc chloride and zinc metal dust do once they are in a recirculating sodium hydroxide or lime liquor; how zinc-bearing water is treated in practice; what the residue is under US, EU and UK rules. Gas-phase chemistry, collectors and air limits belong to other threads.

How to read this file:

- Every finding is a CLAIM with a verbatim QUOTE from a saved text. The ID in a QUOTE is the file stem of the saved text.
- IDs starting X- are new and are in `Zinc loss and capture in kilns/sources/text/`. IDs starting F- are in `Kiln volatile metal capture/sources/text/`. IDs starting Q-, S- and T- are in `Tin fume in hot metal processes/sources/text/`, which the checker command printed in the protocol does not list; it must be added as a fourth directory (see the last section).
- "p.N" is the `===== PAGE n =====` index of the saved text, not the printed page number.
- Several tables are flattened by text extraction. Where a CLAIM reads a value by its position in a flattened row, it says so.
- The zinc hydroxide solubility table (X-01 p.285 and p.286) prints the heading "10^5 C_Zn / mol kg^-1" with the exponents detached, so it appears in the text as "5 -1 ... pH 10 CZn/mol kg". The numbers are therefore in units of 10^-5 mol of zinc per kg.

## Decision numbers

D1. Lowest solubility and where it sits.

- CLAIM: For crystalline zinc hydroxide equilibrated about two weeks at 25.0 °C in water adjusted with HCl or NaOH (laboratory solubility study compiled by IUPAC), the measured zinc concentration, in units of 10^-5 mol/kg, was 0.31 at pH 10.14 and 0.38 at pH 9.43, against 1.30 at pH 8.41, 5.74 at pH 12.29, 67.3 at pH 12.97 and 178 at pH 13.19.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.285]: "pH 10 CZn/mol kg pH 10 Czn/mol kg pH 10 CZn/mol kg [...] temp., 25.0o C 13.19 178 10.14 0.31 8.41 1.30 12.97 67.3 9.43 0.38 7.90 4.74 12.77 28.3 9.18 0.54 7.63 17.2 12.52 11.2 8.97 0.61 7.44 32.1 12.29 5.74 8.91 0.92 7.31 49.7 11.05 0.54 8.72 0.84 7.00 204 10.84 0.46 8.67 1.22"
- CLAIM: A UK waste-classification guide takes the atomic weight of zinc as 65.4 (used below only for unit conversion).
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.25]: "The atomic weight of zinc is 65.4, and for oxygen is 16"
- CALC: zinc at 25 °C in mg per kg of solution = (table value × 10^-5 mol/kg) × 65.4 g/mol × 1000 mg/g: pH 10.14: 0.31e-5 × 65.4 × 1000 = 0.20 mg/kg; pH 8.41: 1.30e-5 × 65.4 × 1000 = 0.85 mg/kg; pH 7.00: 204e-5 × 65.4 × 1000 = 133 mg/kg; pH 12.29: 5.74e-5 × 65.4 × 1000 = 3.75 mg/kg; pH 12.97: 67.3e-5 × 65.4 × 1000 = 44.0 mg/kg; pH 13.19: 178e-5 × 65.4 × 1000 = 116 mg/kg ; inputs from the QUOTE lines directly above

D2. Heat moves the window down the pH scale and raises everything.

- CLAIM: In the same study at 50.0 °C the zinc concentration (10^-5 mol/kg) was 0.76 at pH 9.55, 33.7 at pH 11.99 and 261 at pH 12.50.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.285]: "temp. , 50.0°C 12.50 261 10.75 1.38 8.27 1.45 12.24 88.7 10.25 0.92 8.04 1.84 11.99 33.7 10.02 0.84 7.82 2.43 11.76 14.8 9.55 0.76 7.54 4.97"
- CLAIM: In the same study at 75.0 °C the zinc concentration (10^-5 mol/kg) was 1.68 at pH 8.93, 29.1 at pH 11.35 and 1029 at pH 12.22.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.286]: "temp. , 75.0°C 12.22 1029 10.54 3.06 8.55 1.84 11.95 319 10.22 2.14 8.38 2.06 11.68 104 10.01 2.06 8.08 2.06 11.35 29.1 9.71 1.84 7.89 1.99 11.14 12.6 9.54 1. 76 7.65 2.37 10.85 5.27 8.93 1.68 7.18 7.22"
- CALC: zinc in mg/kg = value × 10^-5 × 65.4 × 1000: 50 °C pH 9.55: 0.76e-5 × 65.4 × 1000 = 0.50; 50 °C pH 11.99: 33.7e-5 × 65.4 × 1000 = 22.0; 50 °C pH 12.50: 261e-5 × 65.4 × 1000 = 171; 75 °C pH 8.93: 1.68e-5 × 65.4 × 1000 = 1.10; 75 °C pH 11.35: 29.1e-5 × 65.4 × 1000 = 19.0; 75 °C pH 12.22: 1029e-5 × 65.4 × 1000 = 673 ; inputs from the two QUOTE lines directly above and the atomic weight quoted in D1

D3. Zinc oxide in dilute caustic.

- CLAIM: Solid zinc oxide kept a month at 25.0 °C in sodium hydroxide of 0.116, 0.289 and 0.578 mol/dm3 gave dissolved zinc oxide of 3.8, 29.7 and 87.5 × 10^-4 mol/dm3 (third column of the flattened table; laboratory).
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.246]: "Solubility of ZnO in aqueous NaOH at 25.0°C.a Concn. of NaOH mol -3 mol -1 4 -3dm kg 10 CznO /mo1 dm 0.578 0.581 87.5 0.520 0.521 75.4 0.462 0.462 55.7 0.405 0.404 48.6 0.347 0.345 31.1 0.289 0.287 29.7 0.231 0.229 13.4 0.173 0.171 7.5 0.116 0.114 3.8 0.058 0.057 5.9"
- CALC: zinc in mg/dm3 = value × 10^-4 mol/dm3 × 65.4 g/mol × 1000: 0.116 mol/dm3 NaOH: 3.8e-4 × 65.4 × 1000 = 24.9; 0.289 mol/dm3: 29.7e-4 × 65.4 × 1000 = 194; 0.578 mol/dm3: 87.5e-4 × 65.4 × 1000 = 572 ; inputs from the QUOTE line directly above and the atomic weight quoted in D1

D4. Operating pH and what plants reach.

- CLAIM: The EU surface-treatment reference document gives hydroxide precipitation of transition metals at pH 9 to 11.
  QUOTE [T-30-stm-bref-2006 p.399]: "The removal of the transition metals is made via neutralisation and then precipitation at pH values of 9 - 11."
- CLAIM: At one metal processing plant using lime, coagulant and sedimentation, zinc went from 250 mg/l to 0.31 mg/l on the day the effluent pH was 8.5 to 8.7 (EPA sampling; flattened table read by position: TSS, copper, zinc in then out).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.192]: "TSS Copper Zinc 39 312 250 8.5-8.7 8 0.22 0. 31"
- CLAIM: At a plant using lime and sodium hydroxide, polyelectrolyte and sedimentation, zinc went from 18.5, 16.2 and 17.0 mg/l to 0.027, 0.0044 and 0.01 mg/l on three days (EPA sampling).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.194]: "Effectiveness of Lime and Sodium Hydroxide for Metals Removal [...] Zn 18.5 0.027 16.2 0.0044 17.0 0.01"
- CLAIM: EPA's combined data for hydroxide precipitation and settling give zinc a mean of 0.30 mg/l, a one-day maximum of 1.33, a 10-day average maximum of 0.56 and a 30-day average maximum of 0.41 mg/l (columns read by position).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.223]: "COMBINED METALS DATA EFFLUENT VALUES (mg/1) [...] Zn 0.30 1. 33 0.56 0.41"
- CLAIM: In a patent example, a 103 ppm zinc stream brought to pH 9.0 with sodium hydroxide, stirred 15 minutes with filter aid and vacuum filtered left 2.6 ppm zinc; the same at pH 10.0 left less than 1 ppm (applicant's bench examples).
  QUOTE [X-31-us6036929-zinc-recovery-process-streams Examples]: "containing 103 ppm zinc and having a pH of 2.3 was charged to a 2000 mL beaker. After adding 0.5 grams of Dicalite filter aid the pH of the stream was adjusted to 9.0 with aqueous sodium hydroxide with stirring at room temperature. After stirring for 15 minutes after the pH adjustment the suspension was vacuum filtered on a Buchner funnel. The concentration of zinc in the filtrate was 2.6 ppm as zinc."
  QUOTE [X-31-us6036929-zinc-recovery-process-streams Examples]: "A procedure as in example 1 was followed except that the pH was adjusted to 10.0. The concentration of zinc in the filtrate was less than 1 ppm."

D5. Sulfide and iron co-precipitation reach lower.

- CLAIM: EPA's reliably attainable effluent for sulfide precipitation and sedimentation lists eight parameters ending with zinc, and the eighth value is 0.01 mg/l (read by position).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.197]: "SULFIDE PRECIPITATION-SEDIMENTATION PERFORMANCE Parameter Treated Effluent Cd Cr Cu Pb Hg Ni Ag Zn [...] 0.01 0.05 0.05 0.01 0.03 0.05 0.05 0.01"
- CLAIM: In EPA's ferrite co-precipitation table zinc, fourth in the list, went from 18 mg/l (printed "1 8") to 0.016 mg/l (read by position).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.198]: "Metal Mercury Cadmium Copper Zinc Chromium Manganese Nickel Iron Bismuth Lead Influent(mg/1) 7.4 240 1 0 1 8 1 0 1 2 1,000 600 240 475 [...] 'Effluent(mg/1) 0.001 0.008 0.010 0.016"

D6. Zinc metal in alkali: where hydrogen starts.

- CLAIM: A corrosion paper on galvanized steel, relaying earlier work in calcium-free solutions, gives slow dissolution of the zinc layer between pH 12 and 12.8, hydrogen release above pH 12.8 ± 0.1, and complete dissolution above pH 13.3.
  QUOTE [X-29-materials-2022-galvanized-alkaline-sulfate Introduction]: "In the range of 12 < pH < 12.8, the galvanized layer dissolves at a slow speed. In the range of 12.8 < pH < 13.3, the galvanized layer is capable of being covered with a protective layer that insulates it. However, at pH > 12.8 ± 0.1, hydrogen release occurs. At a value of pH > 13.3, the galvanizing layer dissolves completely."
- CLAIM: In that paper's own test at pH 12.7 with sulfate, galvanized wire started at a corrosion current of 97.24 µA/cm2 with hydrogen evolution and, after passivating, ended at 0.28 µA/cm2 (laboratory electrochemistry).
  QUOTE [X-29-materials-2022-galvanized-alkaline-sulfate Results]: "begins with active Icorr (97.24 µA/cm2) and a fairly electronegative Ecorr (−1.4 V). Initial values recorded for Ecorr and Icorr indicate that the galvanized layer upon contact with the alkaline medium dissolves anodically, with consequent evolution of hydrogen on the galvanized surface [6,7]. After ten days of testing, these electrochemical parameters changed. The wire became covered with a passive layer and the hydrogen evolution process slowed down. Icorr values decreased and reached 0.28 µA/cm2 by the end of the test."
- CLAIM: A dezincing patent reports that galvanized sheet in 20% sodium hydroxide at 60° C for 16 hours did not visibly change and evolved hydrogen only very slowly, and attributes this to the high hydrogen overpotential on pure zinc (applicant's statement).
  QUOTE [X-30-us5302260-galvanic-dezincing Description]: "did not significantly change in appearance after being immersed in a 20% sodium hydroxide solution at 60° C. for 16 hours. A regular, but very slow rate of evolution of hydrogen was observed on the galvanized surface in this experiment."
- CLAIM: The same patent states that contact with a metal of low hydrogen overvoltage greatly accelerates zinc corrosion, and with such a cathode coupled to the sheet at 50 gpl NaOH total dissolution took 31 minutes (applicant's bench data).
  QUOTE [X-30-us5302260-galvanic-dezincing Description]: "It is known that the corrosion of pure zinc in aqueous solutions can be greatly accelerated if the zinc is put in contact with a metal of low hydrogen overvoltage such as platinum"
  QUOTE [X-30-us5302260-galvanic-dezincing Description]: "At 50 gpl NaOH the reaction rate was significantly increased, with total dissolution requiring 31 minutes."

D7. Residue classification thresholds.

- CLAIM: UK waste-classification guidance lists zinc powder or dust as an H260 substance releasing hydrogen with water, with a threshold figure of 0.3 in its table of threshold concentrations (a percentage by weight, per the calculation method quoted next).
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.104]: "Zinc powder / zinc dust (pyrophoric) H260 Zn + 2H2O → Zn(OH)2 + H2 0.3"
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.103]: "multiply it by 100 to give a percentage by weight, and thus the limiting concentration for HP 3 (fifth indent) of substance R."
- CLAIM: The same guidance classifies zinc oxide as H400 and H410, and makes a waste ecotoxic (HP 14) when 100 times the summed concentration of H410 substances, plus the other weighted terms, reaches 25%, with a 0.1% cut-off.
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.28]: "Lead Sulphate 0.16% (Note 1) H400, H410 Zinc Oxide 0.18% H400, H410"
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.139]: "[ 100 x Σc (H410)) + 10 x Σc (H411) + Σc (H412) ≥ 25% ] (equation 3)"
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.139]: "A cut-off value of 0.1% applies to substances classified as H410"
- CALC: concentration of an H410 substance that alone satisfies equation 3 = 25% / 100 = 0.25% ; inputs from the QUOTE lines directly above
- CLAIM: The US universal treatment standard for zinc is 2.61 mg/l in wastewater and 4.3 mg/l TCLP in nonwastewater, and the zinc entry carries footnote 5, which says such constituents are not underlying hazardous constituents in characteristic wastes.
  QUOTE [X-10-ecfr-40cfr268-48-uts § 268.48 Table UTS]: "Zinc 5 7440-66-6 2.61 4.3 mg/l TCLP"
  QUOTE [X-10-ecfr-40cfr268-48-uts § 268.48 Table UTS]: "These constituents are not “underlying hazardous constituents” in characteristic wastes, according to the definition at § 268.2(i)."
- CLAIM: The EU landfill acceptance criteria (text as retained in UK law) set zinc leaching limits, at L/S = 10 l/kg, of 4 mg/kg for inert-waste landfills, 50 mg/kg for non-hazardous waste and 200 mg/kg for hazardous-waste landfills (middle figure of each row).
  QUOTE [X-20-eu-2003-33-landfill-wac 2.1.2.1]: "Component L/S = 2 l/kg L/S = 10 l/kg C0 (percolation test) mg/kg dry substance mg/kg dry substance mg/l [...] Zn 2 4 1,2"
  QUOTE [X-20-eu-2003-33-landfill-wac 2.2.2]: "2.2.2.Limit values for non-hazardous waste [...] Zn 25 50 15"
  QUOTE [X-20-eu-2003-33-landfill-wac 2.4.1]: "2.4.Criteria for waste acceptable at landfills for hazardous waste2.4.1.Leaching limit values [...] Zn 90 200 60"

D8. Discharge limits.

- CLAIM: The US metal finishing pretreatment standard for existing sources discharging to a public sewer limits total zinc to 2.61 mg/l on any one day and 1.48 mg/l as a monthly average.
  QUOTE [X-07-ecfr-40cfr433-metal-finishing § 433.15]: "PSES for All Plants Except Job Shops and Independent Printed Circuit Board Manufacturers Pollutant or pollutant property Maximum for any 1 day Monthly average shall not exceed Milligrams per liter (mg/l) Cadmium (T) 0.69 0.26 Chromium (T) 2.77 1.71 Copper (T) 3.38 2.07 Lead (T) 0.69 0.43 Nickel (T) 3.98 2.38 Silver (T) 0.43 0.24 Zinc (T) 2.61 1.48"
- CLAIM: For zinc casting, the US pretreatment standard for melting furnace scrubber water is written per volume of air scrubbed: total zinc 1.54 kg per 62.3 million standard cubic metres on any one day and 0.588 as a monthly average.
  QUOTE [X-13-ecfr-40cfr464-subpartD-zinc-casting § 464.45]: "(c) Melting Furnace Scrubber Operations. PSES Pollutant or pollutant property Maximum for any 1 day Maximum for monthly average kg/62.3 million Sm 3 (pounds per billion SCF) of air scrubbed Copper (T) 1.56 0.852 Lead (T) 1.07 0.527 Zinc (T) 1.54 0.588"
- CALC: one-day zinc allowance per cubic metre of air scrubbed = 1.54 kg × 1,000,000 mg/kg / 62,300,000 Sm3 = 0.0247 mg/Sm3; monthly = 0.588 × 1,000,000 / 62,300,000 = 0.0094 mg/Sm3 ; inputs from the QUOTE line directly above
- CLAIM: The EU surface-treatment reference document associates 0.2 to 2.0 mg/l zinc with discharges from plants using a range of BAT.
  QUOTE [T-30-stm-bref-2006 p.8]: "Emission levels associated with some plants using a range of BAT* [...] Zn 0.2 – 2.0 0.02 – 0.2 0.2 – 2.2"

D9. Why the limits are low.

- CLAIM: The US federal toxics rule shows zinc freshwater aquatic-life criteria of 110 µg/L (maximum) and 100 µg/L (continuous), and saltwater 90 and 81 µg/L, as dissolved metal at a total hardness of 100 mg/L.
  QUOTE [X-15-ecfr-40cfr131-36-toxics-criteria § 131.36(b)(1)]: "13 Zinc 7440666 110 e 100 e 90 m 81 m"
  QUOTE [X-15-ecfr-40cfr131-36-toxics-criteria § 131.36(b)(1) footnote e]: "For comparative purposes, the values displayed in this matrix are shown as dissolved metal and correspond to a total hardness of 100 mg/L and a water effect ratio of 1.0."

D10. Recycling floor.

- CLAIM: For cupola dust the EU foundry reference document puts technically possible zinc recovery (Waelz process) above an 18 % Zn level and cost-neutral recovery at a minimum of 40 % zinc.
  QUOTE [S-20-eu-sf-bref-2005 p.335]: "Recovery is technically possible above an 18 % Zn level. Cupolas with a Zn-rich charge have Zn-levels in the dust >20 %, without recirculation. A minimal content of 40 % Zinc is needed for cost neutral recovery."

## 1. Solubility of zinc oxide and hydroxide versus pH, temperature and other ions; dissolution rate

### Takeaway

Zinc's low-solubility window is about pH 9 to 10 at 25 °C (about 0.2 mg/kg) and moves to about pH 8.5 to 10 at 75 °C (about 1 to 1.4 mg/kg); by pH 12.2 to 12.5 the dissolved zinc is hundreds of mg/kg at 50 to 75 °C. Carbonate, fluoride, sulfite, chloride and sulfate do not hold zinc down; ammonia raises it; calcium forms a calcium zincate solid but no solubility number for it was retrieved.

### Cited Findings

Position and depth of the minimum (see also D1 and D2):

- CLAIM: The IUPAC evaluator concludes that zinc hydroxide solubility has a minimum located at about pH 9 to 10 and that the solubility at the minimum rises with temperature.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.184]: "Both papers show that the solubility of Zn(OH)2 has a minimum value above pH • 8. It appears to be located more precisely at pH • 9 to 10 and the solubility at the minimum increases with increasing temperature."
- CLAIM: Extrapolated minimum solubilities at 298 K are 4 × 10^-6 and 2.6 × 10^-6 mol/kg in two studies, and the evaluator tentatively adopts 3 × 10^-6 mol/kg.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.187]: "Such extrapolation gives a value of 4 x 10-6 mol kg-1 (25) and 2.6 x 10-6 mol kg-1 (45) at 298 K."
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.187]: "the value of K8 is tentatively given as 3 x 10-6 mol kg-1 at 298 K"
- CLAIM: The evaluator puts the solubility of zinc oxide in plain water at the order of 10^-5 mol/dm3.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.177]: "values of the order of 10-5 mol dm-3 are more likely to be the true values"
- CLAIM: The solubility study behind D1 and D2 shook the mixtures about two weeks and measured zinc by atomic absorption and pH by glass electrode; the evaluator cautions that no alkaline correction of the glass electrode is reported, so absolute values at high pH are uncertain.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.285]: "Equilibrium was approached isothermally by shaking the mixtures gently for about two weeks in a constant temperature bath."
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.184]: "The pH was measured with a glass electrode, and there is no indication that any correction was made for this in the alkaline region. Therefore, there is a question about the absolute values in the higher pH region."
- CLAIM: A WHO criteria document, relaying a clay-adsorption study, states that zinc returned to solution as zincate above pH 10.5.
  QUOTE [X-05-who-ehc221-zinc-2001 4.1.2 Water and sediment]: "At pH > 10.5 zinc returned to solution as the zincate, although such a high pH is unlikely to exist in the environment."
- CLAIM: The US toxicological profile states that hydroxide precipitation removes zinc particularly above pH 8.
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.173]: "removal of zinc by precipitation of the hydroxide is possible, particularly when the pH is >8"

Zincate in sodium hydroxide (see also D3):

- CLAIM: The recommended constant for solid zinc hydroxide plus one hydroxide ion giving Zn(OH)3- is 1.3 × 10^-3 at 298 K (ratio of zincate activity to hydroxide activity).
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.190]: "The values for KI0 are: 1.32 x 10-3 (45) and 1.20 x 10-3 (25). The recommended value at 298 K is 1.3 x 10-3"
- CLAIM: At 30.0 °C a sodium hydroxide solution of 11.8 mass % Na2O held 2.6 mass % ZnO in equilibrium with solid ZnO (phase-diagram study).
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.216]: "Solubility of ZnO in aqueous NaOH at 30.0°C. mass % Na 20 mass % ZnO mass % H2O Solid phase [...] 11.8 2.6 85.6 ZnO"
- CLAIM: In one study, sodium hydroxide of 4.11 mol/kg at 25.0 °C held 0.287 mol/kg ZnO over solid ZnO (phase B), while at 75.0 °C sodium hydroxide of 3.77 mol/kg held 0.989 mol/kg (fourth and fifth columns of the flattened tables).
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.250]: "Table I. Solubility in the system Na20-H20-ZnO at 25.0°C. [...] 11.06 2.03 86.91 4.11 0.287 B"
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.251]: "Table II. Solubility in the system Na 20-H20-ZnO at 75.0°C. [...] 9.77 6.72 83.51 3.77 0.989"
- CLAIM: The evaluator reads that study as showing significantly larger zinc oxide solubility in sodium hydroxide at 348 K than at 298 K.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.180]: "The solubility of ZnO in aqueous NaOH is significantly larger at 348 than at 298 K (33)."
- CLAIM: Supersaturated zincate solutions slowly lose dissolved zinc until they match equilibrium with ZnO, a process taking about a year at room temperature.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.176]: "undergo a gradual decrease in concentration of dissolved zinc species until the dissolved zinc content is the same as that for solutions in equilibrium with ZnO (18). This process is completed in about a year at room temperature."
- CLAIM: The evaluator records a claim that zinc hydroxide in caustic solution is partly colloidal.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.176]: "The claim has been made that solutions of Zn(OH)2 in aqueous KOH are partly in colloidal form (16)."

What the solid is, and why fresh precipitate is more soluble:

- CLAIM: Mixing sodium hydroxide with zinc sulfate or chloride solutions and ageing at 25, 50 and 70 °C gave basic zinc sulfates, a basic zinc chloride matching ZnCl2·4Zn(OH)2, and zinc oxide, depending on the hydroxide-to-zinc ratio; crystalline zinc hydroxide did not form (laboratory, X-ray identification).
  QUOTE [X-06-takada-1978-kyoto-ph-zinc-compounds p.2]: "In the presence of chlorides, a basic zinc chloride and/or oxide were formed depending on the R values as shown in Fig. 1(b). The X-ray diffraction data of the basic chloride was identical with those of ZnC12.4Zn(OH)2."
  QUOTE [X-06-takada-1978-kyoto-ph-zinc-compounds p.4]: "indicate that the formation of a crystalline precipitate of Zn(OH)2 does not proceed in a mixture of aqueous solutions of an alkali and a zinc salt."
- CLAIM: The evaluator treats solubility results from freshly precipitated zinc hydroxide as suspect, and notes the solid ages toward lower solubility.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.176]: "Results obtained from working with freshly precipitated Zn(OH)2 are suspect"
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.175]: "It has also been observed that Zn(OH)Z undergoes a change on standing, especially in the presence of alkalies (10). This change is a decrease in solubility and is often ascribed to a loss of water."
- CLAIM: Zinc oxide made at lower temperature and of smaller particle size is more soluble in alkali, and its rate of dissolution depends on its history (laboratory work relayed by the evaluator).
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.175]: "The rate of solubility, and to some extent the solubility itself, of ZnO in an alkali solution was found to be dependent on the previous history of the ZnO (1)."
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.178]: "As expected, they also found that the solubility increased with decreasing particle size."

Carbonate:

- CLAIM: A NIST-journal critical review gives tentative zinc carbonate solubility in water at 298.15 K of 1.64 × 10^-4 mol/L at a carbon dioxide pressure of 0.00032 bar (air) and 1.98 × 10^-3 mol/L at 0.987 bar.
  QUOTE [X-02-jpcrd-1992-clever-zn-cd-sparingly-soluble p.7]: "ZnC03 298.15 1.98 x lO-3 mol L -1 T 42 at P co2 = 0.987 bar 298.15 1.64 x lO-4 mol L-l T 42 at Peo2 = 0.00032 bar"
- CALC: zinc from zinc carbonate in water under air = 1.64e-4 mol/L × 65.4 g/mol × 1000 = 10.7 mg/L; under about 1 bar carbon dioxide = 1.98e-3 × 65.4 × 1000 = 129.5 mg/L ; inputs from the QUOTE line directly above and the atomic weight quoted in D1
- CLAIM: An EPA development document, citing a chemistry handbook, tabulates a theoretical zinc solubility of 1.1 mg/l as hydroxide and 7.0 × 10^-4 mg/l as carbonate in pure water (read by position). This conflicts with the evaluated carbonate value above by about four orders of magnitude.
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.195]: "THEORETICAL SOLUBILITIES OF HYDROXIDES AND SULFIDES OF SELECTED METALS IN PURE WATER [...] Zinc (Zn++) 1 . 1 7.0 X 10-4"
- CLAIM: The US toxicological profile relays a study finding that zinc hydroxide precipitates faster than zinc carbonate.
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.175]: "who found that zinc hydroxide precipitates faster than zinc carbonate"
- CLAIM: The review lists hydrozincite among the zinc basic salts for which data are tabulated.
  QUOTE [X-02-jpcrd-1992-clever-zn-cd-sparingly-soluble p.8]: "Data on a number of zinc basic salts are in Table 62. These include Zn4(OH)7CI04, Zn4(OH)6S04, and ZnS(OH)6(C03)2 (hydrozincite)."

Fluoride, sulfite, chloride:

- CLAIM: The tentative solubility of zinc fluoride tetrahydrate in water at 298.15 K is 0.1552 mol/kg.
  QUOTE [X-02-jpcrd-1992-clever-zn-cd-sparingly-soluble p.7]: "ZnF2'4H2O 298.15 0.1552 mol kg-1 T 3"
- CLAIM: Sparingly soluble zinc hydroxide fluorides form when sodium hydroxide reacts with zinc fluoride (precipitation studies relayed by the review).
  QUOTE [X-02-jpcrd-1992-clever-zn-cd-sparingly-soluble p.9]: "The sparingly soluble zinc hydroxide fluorides, Zn(OH)1.5Fo.s and Zns(OH)sFz, were characterized by Feitknecht and Bucher4 in precipitation studies reacting NaOH and ZnF2"
- CLAIM: Zinc sulfite solubility in water at 293.2 K is listed as 0.01230 mol/kg.
  QUOTE [X-02-jpcrd-1992-clever-zn-cd-sparingly-soluble p.23]: "TABLE 22. The solubility of zinc sulfite in water [...] 293.2 0.01230 2.5 Margulis, Rodin, 1981 149"
- CLAIM: Zinc chloride has a reported solubility of 437 g per 100 g of water at 30 °C.
  QUOTE [X-24-parnsf-10386100 p.1]: "Zinc chloride is one of the most soluble metal chloride salts, with a reported solubility of 437 g/100 g H2O"
- CLAIM: Zinc chloride solutions of wood-preserving strength were reported to deposit a white sludge thought to be a basic zinc chloride.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.198]: "Solutions of ZnClz of concentrations suitable for timber injection would deposit a white sludge. The suggestion was made that the sludge may have been a basic zinc chloride"
- CALC: zinc held by fluoride = 0.1552 mol/kg × 65.4 g/mol = 10.15 g/kg; zinc held by sulfite = 0.01230 mol/kg × 65.4 g/mol = 0.80 g/kg ; inputs from the QUOTE lines directly above and the atomic weight quoted in D1

Dissolved salts and ammonia:

- CLAIM: The EU surface-treatment reference document states that metal solubility rises with neutral salt concentration, and names zinc as a metal whose solubility increases when water saving concentrates dissolved salts.
  QUOTE [T-30-stm-bref-2006 p.399]: "The solubility of the metals increases with increased neutral salt concentrations."
  QUOTE [T-30-stm-bref-2006 p.439]: "increased concentration of dissolved salts increases the solubility of some metals, such as zinc"
- CLAIM: In ammonium hydroxide of 0.1569 mol/dm3 at 25 °C, zinc hydroxide dissolved to 4.916 thousandths of a mole per mole of alkali (laboratory; first pair of columns).
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.219]: "temp. , 25°C temp. O°C. 0.1569 4.916 0.5099 20.07"
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.219]: "a R = number of moles of Zn(OH)2 per mole of alkali."
- CALC: zinc in 0.1569 mol/dm3 ammonium hydroxide = 0.1569 × 4.916 / 1000 = 7.71e-4 mol/dm3; × 65.4 g/mol × 1000 = 50.4 mg/dm3 ; inputs from the QUOTE lines directly above and the atomic weight quoted in D1
- CLAIM: Zinc hydroxide solubility rises with ammonium hydroxide concentration to a maximum near 8 mol/dm3 at 298 K.
  QUOTE [X-01-iupac-sds23-dirkse-1986-oxides-hydroxides p.197]: "The solubility of Zn(OH)2 increases with increasing NH40H concentration and, at 298 K, reaches a maximum in a solution having a NH40H concentration of about 8 mol dm-3"

Calcium:

- CLAIM: A review of cement stabilization states that zinc is soluble as hydroxyl complexes in the highly alkaline cement environment, and that these complexes react with calcium ions to precipitate a calcium zincate hydrate.
  QUOTE [X-21-materials-2023-cement-heavy-metal-review Zn immobilization]: "Zinc is a typically amphoteric metal that makes it soluble in a high alkaline environment, which is provided by cement hydration, and exists in the form of a hydroxyl complex"
  QUOTE [X-21-materials-2023-cement-heavy-metal-review Zn immobilization]: "it reacted with Ca2+, which resulted in the precipitation of a calcium zincate hydrate"
- CLAIM: The US toxicological profile, relaying a soil study, names calcium zincate among the solids that precipitate zinc at high pH in calcareous soil.
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.177]: "At a high pH, zinc in solution is precipitated as Zn(OH)2, zinc carbonate (ZnCO3), or calcium zincate (Saeed and Fox 1977)."

Dissolution rate of zinc oxide particles:

- CLAIM: In a pH 7.2 buffered test medium at 8 mg Zn/L, zinc oxide particles under 5 µm showed 35% of the zinc dissolved at the first measurement and nearly 95% after 120 h, while particles under 50 nm showed 50% at first and 66% after 120 h; zinc chloride dissolved at once (ecotoxicology laboratory).
  QUOTE [X-33-etc-2019-zno-particle-dissolution Results]: "Zinc chloride had near instantaneous and complete dissolution, whereas the ZnO NPs and MPs had initial dissolved Zn concentrations representing 50 and 35% of the initial concentration, respectively."
  QUOTE [X-33-etc-2019-zno-particle-dissolution Results]: "The final 120‐h dissolved Zn concentration was significantly higher for the ZnO MPs, with nearly 95% of the particles dissolved, relative to 66% of the total concentration for the NPs."
  QUOTE [X-33-etc-2019-zno-particle-dissolution Methods]: "ensuring that the pH of the NCM was maintained at 7.2 before use"
- CLAIM: Microwave-assisted leaching of steelmaking dust in 5 M NaOH extracted at most 50.3% of the zinc in 60 minutes, and the zinc bound as franklinite did not leach (laboratory).
  QUOTE [X-39-amm-2020-laubertova-eaf-alkaline p.1]: "50.3% in 60 minutes using 5 M NaOH at 750 W and L:S ratio 20"
  QUOTE [X-39-amm-2020-laubertova-eaf-alkaline p.1]: "Zinc presents in the flue dust in the form of franklinite (ZnFe2O4), its leaching in sodium hydroxide does not occur under the examined conditions, because it is enclosed in a matrix of iron."

### Inferences

- The zinc window sits two to three pH units above tin's (pH 7 to 8 in the earlier rounds). A single liquor pH cannot be best for both: at pH 7 zinc is at about 133 mg/kg at 25 °C (D1), and at pH 10 tin is beginning to dissolve as stannate.
- A hot quench sump matters more for zinc than the 25 °C figures suggest: the same pH 12.3 to 12.5 that leaves about 4 to 7 mg/kg at 25 °C (5.74 and 11.2 × 10^-5 mol/kg in the D1 quote) leaves 171 to 673 mg/kg at 50 to 75 °C (D1, D2).
- The solid first formed in a chloride- or sulfate-bearing liquor is a basic salt or freshly precipitated hydroxide, so dissolved zinc in a working scrubber should be expected above the aged-crystal values in D1 and D2.
- Carbon dioxide absorbed from flue gas will not polish zinc below the hydroxide minimum; the evaluated carbonate solubility is about 50 times higher than the hydroxide minimum (10.7 against 0.2 mg/kg).

### Gaps

- No solubility number for calcium zincate or for zinc in saturated lime water was retrieved; the one paper located on it is paywalled.
- No evaluated zinc borate solubility; the review only lists zinc borate in a table whose values did not extract.
- No measured dissolution rate of zinc oxide fume in sodium hydroxide at scrubber strength (pH 9 to 12); the caustic data are for 5 M NaOH on steelmaking dust.
- No source gives the effect of sodium sulfate or sodium chloride concentration on the minimum as a number.

## 2. Precipitation practice for zinc-bearing wastewater

### Takeaway

Practice is hydroxide precipitation at about pH 9 to 10 with a flocculant and settling or filtration, giving a few tenths of a mg/l as a long-run mean; sulfide or iron co-precipitation reaches about 0.01 to 0.02 mg/l. Metals that need pH above 10 (cadmium, lead, nickel) pull the other way from zinc and tin.

### Cited Findings

- CLAIM: EPA states that pH control is essential for precipitation and settling, and shows a day when the pH slipped to 5.0 to 6.0 and zinc left at 25 mg/l from 32.5 mg/l in (flattened and partly garbled row; "25,0" is the printed outlet value).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.191]: "control of pH is absolutely essential for favorable performance of precipitation-sedimentation technologies."
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.192]: "Day 2 In Out : 1.0-3.0 l 6 120 32.5 5.0-6.0 l 9 5. l 2 25,0"
- CLAIM: A wastewater patent forms the zinc hydroxide floc at pH about 9.0 to 9.4 after first removing iron at lower pH (applicant's description).
  QUOTE [X-32-us5128047-sequential-ph-precipitation Description]: "is quickly neutralized to a pH of preferably about 9.0 to about 9.2 and then adjusted to a preferable pH level of about 9.2 to about 9.4 to form the hydrated zinc hydroxide floc."
- CLAIM: A recovery patent precipitates zinc with sodium hydroxide at pH about 9.5 to 11 and specifies a filter able to retain 0.5 micron particles to reach not more than 2 ppm zinc in the filtrate (claim text).
  QUOTE [X-31-us6036929-zinc-recovery-process-streams Claims]: "subjecting the suspension of step (1) to filtration using a filter which is capable of filtering particles having a particle size of 0.5 micron to obtain a solid comprising zinc hydroxide and a filtrate which contains not more than 2 ppm zinc"
- CLAIM: The EU surface-treatment reference document says precipitation at the high pH needed for cadmium, lead and nickel can redissolve zinc, chromium, tin and aluminium, so a separate lower-pH precipitation may be needed.
  QUOTE [T-30-stm-bref-2006 p.399]: "Under these conditions, it is possible that other metal hydroxides, e.g. zinc, chromium, tin and aluminium, will be redissolved, so it may become necessary to have a separate precipitation at lower pH values"
- CLAIM: The same document notes that co-precipitating cadmium with ferrous iron at pH 9 can bring cadmium below 0.1 mg/l.
  QUOTE [T-30-stm-bref-2006 p.399]: "the co-precipitation of cadmium and FeII at pH 9. The emission value of cadmium in this case can be lower than 0.1mg/l."
- CLAIM: Metal hydroxides are colloidal, so coagulants are added; the EU document says iron(III) chloride, lime or polyelectrolyte are needed because metals partly precipitate as very fine particles.
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.190]: "Because metal hydroxides tend to be colloidal in nature, coagulating agents may also be added"
  QUOTE [T-30-stm-bref-2006 p.399]: "The metals partly precipitate in very fine particles (especially lead and tin), therefore the addition of flocculating agents (iron (III) chloride, lime) and/or flocculants (polyelectrolyte) are necessary"
- CLAIM: Below about 3 mg/l zinc the effluent needs polishing filtration, and the settled floc is about 5 % solids before dewatering (EU reference document).
  QUOTE [T-30-stm-bref-2006 p.176]: "For low discharge levels (for example, below about 3 mg/l for zinc), the effluent will require polishing (tertiary treatment) by filtration using sand, mixed media, cartridge or pressure filters."
  QUOTE [T-30-stm-bref-2006 p.176]: "The settled floc or filtrate will contain about 5 % solids"
- CLAIM: With lime, settling and filtration, no zinc value in 103 data points from one plant exceeded 1.02 mg/l, and each full 30-day average was below 0.31 mg/l (EPA).
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.233]: "no zinc value of the 103 data points exceeded the 1-day zinc value of 1.02 mg/1."
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.233]: "averages was ,less than the Table VII-20 value of 0.31 mg/1."
- CLAIM: EPA describes iron as improving removal by co-precipitating with the toxic metal and by improving settleability.
  QUOTE [F-60-epa-porcelain-enameling-dd-1982 p.198]: "the iron co-precipitates with toxic metals forming a stable precipitate which desolubilizes the toxic metal; the iron improves the settleability of the precipitate"
- CLAIM: The EU document notes that zinc can be removed from a process bath with a cation exchanger, and that sulphide or selective ion exchange may follow hydroxide precipitation.
  QUOTE [T-30-stm-bref-2006 p.351]: "Zn(II) can be removed using a cationic ion exchanger."
  QUOTE [T-30-stm-bref-2006 p.399]: "Sometimes a post-treatment is also necessary, for example with sulphide and/or selective ion exchangers."
- CLAIM: Zinc processing plants lime their liquid effluents and settle zinc as hydroxide; spill disposal includes ferric hydroxide precipitation and cement-based fixation (US toxicological profile).
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.157]: "effluents are limed and allowed to settle so that zinc can precipitate out as the hydroxide"
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.157]: "Disposal procedures for spills include ferric hydroxide precipitation and cement-based fixation processes"

### Inferences

- The plant results in D4 (0.0044 to 0.31 mg/l) are at or near the D1 minimum of about 0.2 mg/kg, which says a well-run settle-and-filter step is limited by solids capture, not by solubility.
- For a combined tin and zinc stream the documented practice points to two steps or a compromise near pH 8.5 to 9, where the 25 °C zinc value is about 0.4 to 0.9 mg/kg (D1 rows at pH 8.41 to 9.18, 0.54 to 1.30 × 10^-5 mol/kg) and tin is still near its plateau.

### Gaps

- No sludge volume per kg of zinc, settling velocity or flocculant dose specific to zinc hydroxide was found.
- No adsorption or ion-exchange polishing capacity with numbers was retrieved.
- The EPA metal finishing development document (the main compilation) was not saved; see the excluded list.

## 3. Zinc metal dust in caustic or acidic liquor: hydrogen and passivation

### Takeaway

Zinc metal is thermodynamically able to release hydrogen at any pH, is slow on its own because hydrogen forms reluctantly on zinc, passivates between about pH 7 and 12, and becomes active above about pH 12.8 and in acid. Contact with iron or another low-overvoltage metal removes the kinetic protection. Calcium builds a protective calcium hydroxyzincate film, but over weeks.

### Cited Findings

(See also D6.)

- CLAIM: A WHO criteria document states that zinc dissolves in strong alkalis and mineral acids with evolution of hydrogen.
  QUOTE [X-05-who-ehc221-zinc-2001 2.2.1 Zinc metal]: "Zinc is amphoteric and dissolves in strong alkalis and mineral acids with evolution of hydrogen and soluble zinc salts."
- CLAIM: A battery-materials review states that hydrogen evolution can drive zinc oxidation over the whole pH range but is slow because of the high overpotential on zinc.
  QUOTE [X-22-frontiers-2020-zinc-electrode-corrosion p.2]: "the hydrogen evolution reaction can always drive the oxidation of Zn in the whole pH range. But actually, the overpotential of HER on Zn electrode is high so that the hydrogen evolution rate is not that obvious"
- CLAIM: For a zinc sheet coupled to iron in 3% NaCl, the galvanic current settled at 0.04 mA/cm2 at pH 6.85; at pH 14 it started at 8 mA/cm2 and settled at 0.15 mA/cm2 (laboratory).
  QUOTE [X-27-jstage-mt-60-306 Results]: "jgal decreased after the beginning of the test and eventually remained nearly constant at 0.04 mA·cm−2."
  QUOTE [X-27-jstage-mt-60-306 Results]: "jgal recorded a high value of 8 mA·cm−2 at the beginning of the test and then decreased gradually before becoming constant at 0.15 mA·cm−2."
- CLAIM: The same study found the galvanic current low between pH 7 and 12 because of a protective film, and much higher on either side.
  QUOTE [X-27-jstage-mt-60-306 Results]: "jgal was relatively low in the pH range of 7–12, primarily due to the formation of a protective film of corrosion products on the zinc surface. However, jgal increased considerably on either side in the pH range 7–12 because zinc is an amphoteric metal and dissolves readily in acidic or strongly alkaline solutions."
- CLAIM: The dezincing patent describes zinc in solutions of pH 11 to 15.5 dissolving as bizincate or zincate with hydrogen evolving on cathodic sites.
  QUOTE [X-30-us5302260-galvanic-dezincing Description]: "an aqueous solution having a pH between 11 and 15.5, local electrochemical cells are established with zinc dissolving anodically as bizincate ion (HZnO2 -) or zincate ion (ZnO2 -), and hydrogen evolving on cathodic sites."
- CLAIM: A Sandia report relays a literature rate for zinc metal at 99 C and pH 9.8 in borated water of 6.0 × 10^-6 standard cubic metres of hydrogen per square metre per hour (OCR text; the exponent on m is lost).
  QUOTE [X-19-nureg-cr-3361-h2-galvanized p.18]: "Ref. 9; Zinc metal @ 99 C, pH 9.8, 2270 ppm B, rate constant = 6.0 X-10-6 SCM/m -hr."
- CLAIM: That report measured hydrogen from galvanized steel at 100 to 175 C and found near-neutral demineralized water a more efficient hydrogen producer than the buffered alkaline solutions.
  QUOTE [X-19-nureg-cr-3361-h2-galvanized p.4]: "obtained over a temperature range of 100 to 175 C and indicate that in a boiling water reactor (BWR) water chemistry, the reaction is faster than in those of two pressurized water reactors (PWR's)."
- CLAIM: Calcium ions can limit zinc corrosion in alkali through a calcium hydroxyzincate layer, with pH 13.3 ± 0.1 reported as the limit for passivation; adding calcium halved the initial corrosion current to 47.26 µA/cm2 in the pH 12.7 test.
  QUOTE [X-29-materials-2022-galvanized-alkaline-sulfate Introduction]: "Some authors [7,8] have identified a value of pH 13.3 ± 0.1 as the limit for the passivation of galvanized steel."
  QUOTE [X-29-materials-2022-galvanized-alkaline-sulfate Results]: "the initial Icorr value of 47.26 µA/cm2 was half of the Icorr value from Solution 1 and was the lowest value of all solutions."
- CLAIM: The calcium hydroxyzincate film takes several weeks or more to cover zinc in a calcium-bearing solution.
  QUOTE [X-23-jstage-mt-64-zinc-cement Introduction]: "A problem is that it takes several weeks or more for the CHZ to cover the entire zinc surface and provide high corrosion resistance."
- CLAIM: In the one accident found, metal dust containing aluminium and zinc reached sodium hydroxide at the bottom of a scrubber column and produced hydrogen, which the hot dust ignited (French accident database).
  QUOTE [Q-28-aria-50150 accident summary]: "Metal dust came off, reacted with the sodium hydroxide at the bottom of the column, and produced hydrogen."

### Inferences

- A liquor held at pH 9 to 10 for zinc solubility is also inside the passive range for zinc metal; the hydrogen hazard rises with a caustic excursion above about pH 12.8, with acid, with heat, and with iron or steel in contact with the dust.
- The accident involved aluminium as well as zinc and a hot sump; the zinc-only sources here describe a slow reaction unless a second metal is present, so the accident does not by itself size the zinc hazard.

### Gaps

- No measured hydrogen volume per gram of zinc dust per hour in sodium hydroxide at any concentration was found; the rates here are for sheet, wire and galvanized steel.
- No source gives a hydrogen rate for zinc dust in dilute acid quench water.

## 4. Zinc chloride and zinc sulfate in a wet scrubber; materials

### Takeaway

Zinc chloride is deliquescent, dissolves at once and makes an acidic solution; in a neutralized liquor it ends as basic chloride, hydroxide or oxide. A supplier chart rates 316 stainless steel as not resistant to zinc chloride and PVDF as not resistant to sodium hydroxide; polypropylene and PVC are rated resistant to both.

### Cited Findings

- CLAIM: A WHO criteria document lists zinc chloride as deliquescent and soluble in water, and states that zinc halides are hygroscopic.
  QUOTE [X-05-who-ehc221-zinc-2001 2.2.2 Zinc compounds, Table 2]: "Zinc chloride 136.29 283 732 2.907 (25) hexagonal, deliquescent soluble H2O, acid, acetone, alcohol"
  QUOTE [X-05-who-ehc221-zinc-2001 2.2.2 Zinc compounds]: "Zinc halogenides are hygroscopic."
- CLAIM: The same document states that concentrated zinc chloride solutions behave like strong acids.
  QUOTE [X-05-who-ehc221-zinc-2001 2.2.2 Zinc compounds]: "Thus, concentrated zinc chloride solutions react like strong acids because of the formation of the acids H[ZnCl2OH] and H2[ZnCl2(OH)2]"
- CLAIM: Soluble zinc salts such as the chloride and sulfate hydrolyze in solution, forming zinc hydroxide precipitates and lowering pH (US toxicological profile).
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.175]: "Soluble inorganic zinc compounds hydrolyze in solution, forming zinc hydroxide precipitates. Hydrolysis may lower pH"
- CLAIM: A metering-pump supplier's chart rates zinc chloride 1 (resistant) for PVDF, polypropylene and PVC and 3 (not resistant) for 316 stainless steel, with 1 for Hastelloy, PTFE and the listed elastomers (column order from the chart heading).
  QUOTE [X-37-emec-chemical-compatibility-2013 p.2]: "Chemical Formula PVDFPPPVCSS 316PMMAHastelloyPTFEFPMEPDMWAXPE"
  QUOTE [X-37-emec-chemical-compatibility-2013 p.13]: "Zinc Chloride ZnCl2 1 1 1 3 1 1 1 1 1 1 1"
  QUOTE [X-37-emec-chemical-compatibility-2013 p.1]: "Resistance rating Resistant 1 Fairly resistant 2 Not resistant 3"
- CLAIM: The same chart rates sodium hydroxide 3 for PVDF, 1 for polypropylene, PVC and 316 stainless steel, and 2 for the fluorocarbon and nitrile seals, and zinc sulphate 2 for 316 stainless steel.
  QUOTE [X-37-emec-chemical-compatibility-2013 p.11]: "Sodium Hydroxide (Caustic Soda) NaOH 3 1 1 1 1 1 1 2 1 2 1"
  QUOTE [X-37-emec-chemical-compatibility-2013 p.13]: "Zinc Sulphate ZnSO4 1 1 1 2 1 1 1 1 1 1 1"
- CLAIM: In hot dip galvanizing, spent stripping acid holds zinc as chloride at 160 to 200 g/l (EU reference document), a measure of how much zinc an acidic chloride liquor carries.
  QUOTE [S-27-eu-fmp-bref-2001 p.387]: "Iron (as FeCl2) < 10 % of zinc content1 Zinc (as ZnCl2) 160 - 200 g/l HCl (free acid) < 10 g/l"

### Inferences

- Zinc chloride arriving at the quench will not stay as a salt deposit; it dissolves and acidifies the first wet surface, which is the stage least protected by alkali. The chart rating points to plastics rather than 316 stainless steel there.

### Gaps

- No deliquescence relative humidity for zinc chloride or zinc sulfate was found in a retrievable text.
- No corrosion rate in mm per year for any alloy in zinc chloride or zincate liquor; the chart gives three-level ratings without temperature or concentration.
- No rating for glass-reinforced plastic was found.

## 5. Scrubber blowdown and sludge as actually practised

### Takeaway

Industry either returns zinc-bearing scrubber liquor and dust to a process that wants zinc (galvanizing flux make-up, Waelz kilns) or stabilizes and landfills it; the dividing line is the zinc content, about 16 to 20 % for recovery.

### Cited Findings

(See also D10.)

- CLAIM: Some galvanizers use venturi scrubbers on the kettle and reuse the scrubber blowdown as flux solution make-up.
  QUOTE [S-27-eu-fmp-bref-2001 p.381]: "Some operators apply venturi scrubbers and use the scrubber blowdown for flux solution make-up."
- CLAIM: Galvanizing waste water from water baths and floor washing was reported at 5 to 25 mg/l zinc and pH 6 to 10.
  QUOTE [S-27-eu-fmp-bref-2001 p.384]: "Finland reported waste water discharge from water baths and floor washing with zinc contents of 5 – 25 mg/l and pH-value of 6 – 10."
- CLAIM: UK galvanizing guidance lists scrubber liquors and sludges among the main wastes and names scrubber sludge as the impact on land.
  QUOTE [S-19-uk-ippc-sg5-galvanising-sector-guidance p.36]: "scrubber liquors and sludges, and output from the effluent treatment plant"
  QUOTE [S-19-uk-ippc-sg5-galvanising-sector-guidance p.36]: "Water: Not significant. Land: Scrubber sludge. Air: Fugitive dust from handling and transfer."
- CLAIM: In the United States, steelmaking dust with zinc on the order of 20 percent goes to metals recovery, and dust with less zinc is generally stabilized and landfilled (EPA report).
  QUOTE [X-28-epa-2009-lead-eaf-dust p.52]: "In general, EAF dust having a relatively high zinc concentration (i.e., on the order of 20 percent) is processed for metals recovery. By comparison, EAF dust having lower concentrations of zinc is generally treated by stabilization and then disposed of in landfills."
- CLAIM: About two thirds of roughly 1 million metric tons of this dust a year is processed for metals recovery.
  QUOTE [X-28-epa-2009-lead-eaf-dust p.19]: "Approximately two thirds of the approximately 1 million metric tons of EAF dust produced annually is processed for metals recovery"
- CLAIM: A metallurgy paper gives zinc in steelmaking dust as 4 to 45 wt% and more than 16 wt% as the content needed for Waelz kiln economics.
  QUOTE [X-34-amm-2020-rudnik p.1]: "Concentration of zinc in the EAF dusts ranges from 4 wt% to 45 wt%"
  QUOTE [X-34-amm-2020-rudnik p.1]: "zinc content in the dust must be higher than 16 wt% to guarantee economics of the process"
- CLAIM: Stabilization of this dust aims to reduce metal leachability so the treated, delisted material can go to a non-hazardous landfill.
  QUOTE [X-28-epa-2009-lead-eaf-dust p.58]: "reduce the leachability of metals from the EAF dust such that the treated material (if delisted) can be disposed of in a non‐hazardous waste landfill."

### Inferences

- A studio's zinc-bearing sludge is far too small for a Waelz route and, mixed with clay dust, gypsum and other metals, is unlikely to reach the 16 to 20 % zinc that recyclers work to; disposal as a classified waste is the realistic route unless a glaze supplier or galvanizer will take it.

### Gaps

- No composition of brass-foundry scrubber sludge, and no leaching-test result for any zinc-bearing scrubber sludge, was found in a saved text.
- No typical TCLP zinc value for steelmaking dust was retrieved (search snippets only).

## 6. Rules for discharge and disposal

### Takeaway

Zinc is not one of the US toxicity-characteristic metals, so a zinc-only residue is not hazardous by that test, though the lead, cadmium or chromium caught with it can make it so; in the EU and UK the aquatic-toxicity classification of zinc oxide makes a residue hazardous at about a quarter of a percent. Sewer limits where a categorical standard applies are about 1.5 to 3 mg/l.

### Cited Findings

(See also D7 and D8.)

United States, waste:

- CLAIM: The toxicity characteristic table lists contaminants with regulatory levels, beginning with arsenic at 5.0 mg/L, barium at 100.0 mg/L and cadmium at 1.0 mg/L.
  QUOTE [X-08-ecfr-40cfr261-24-toxicity-characteristic § 261.24 Table 1]: "D004 Arsenic 7440-38-2 5.0 D005 Barium 7440-39-3 100.0 D018 Benzene 71-43-2 0.5 D006 Cadmium 7440-43-9 1.0"
- Observation on the saved text (not a quotation): a search of the complete saved text of § 261.24 for "zinc" returns no line; the metals carrying D-codes in it are D004 to D011.
- CLAIM: Emission control dust or sludge from primary steel production in electric furnaces is listed hazardous waste K061.
  QUOTE [X-09-ecfr-40cfr261-32-k-list § 261.32]: "K061 Emission control dust/sludge from the primary production of steel in electric furnaces (T)"
- CLAIM: The treatment standard for K061 nonwastewater includes zinc at 4.3 mg/L TCLP, with cadmium at 0.11 and lead at 0.75 mg/L TCLP.
  QUOTE [X-11-ecfr-40cfr268-40-treatment-standards § 268.40 table, K061]: "Cadmium 7440-43-9 0.69 0.11 mg/L TCLP Chromium (Total) 7440-47-3 2.77 0.60 mg/L TCLP Lead 7439-92-1 0.69 0.75 mg/L TCLP"
  QUOTE [X-11-ecfr-40cfr268-40-treatment-standards § 268.40 table, K061]: "Zinc 7440-66-6 NA 4.3 mg/L TCLP"
- CLAIM: Zinc fertilizers made from hazardous secondary materials are excluded from the definition of solid waste if they meet contaminant limits per unit (1%) of zinc of 0.3 ppm arsenic, 1.4 cadmium, 0.6 chromium, 2.8 lead and 0.3 mercury.
  QUOTE [X-16-ecfr-40cfr261-4-exclusions § 261.4(a)(21)]: "Maximum Allowable Total Concentration in Fertilizer, per Unit (1%) of Zinc (ppm) Arsenic 0.3 Cadmium 1.4 Chromium 0.6 Lead 2.8 Mercury 0.3"
- CLAIM: Sewage sludge may not be land-applied above a ceiling of 7500 mg zinc per kg dry weight, and the monthly-average pollutant concentration for zinc is 2800 mg/kg.
  QUOTE [X-14-ecfr-40cfr503-13-biosolids-limits § 503.13 Table 1]: "Ceiling concentration (milligrams per kilogram) 1 Arsenic 75 Cadmium 85 Copper 4300 Lead 840 Mercury 57 Molybdenum 75 Nickel 420 Selenium 100 Zinc 7500"
  QUOTE [X-14-ecfr-40cfr503-13-biosolids-limits § 503.13 Table 3]: "Monthly average concentration (milligrams per kilogram) 1 Arsenic 41 Cadmium 39 Copper 1500 Lead 300 Mercury 17 Nickel 420 Selenium 100 Zinc 2800"

United States, water:

- CLAIM: The metal finishing standard for new sources discharging to a sewer keeps zinc at 2.61 and 1.48 mg/l while tightening cadmium to 0.11 and 0.07 mg/l.
  QUOTE [X-07-ecfr-40cfr433-metal-finishing § 433.17]: "PSNS Pollutant or pollutant property Maximum for any 1 day Monthly average shall not exceed Milligrams per liter (mg/l) Cadmium (T) 0.11 0.07 Chromium (T) 2.77 1.71 Copper (T) 3.38 2.07 Lead (T) 0.69 0.43 Nickel (T) 3.98 2.38 Silver (T) 0.43 0.24 Zinc (T) 2.61 1.48"
- CLAIM: The general pretreatment rule forbids any user from introducing pollutants that cause pass through or interference, and discharges with pH below 5.0.
  QUOTE [X-17-ecfr-40cfr403-5-prohibited-discharges § 403.5]: "A User may not introduce into a POTW any pollutant(s) which cause Pass Through or Interference."
  QUOTE [X-17-ecfr-40cfr403-5-prohibited-discharges § 403.5]: "but in no case Discharges with pH lower than 5.0, unless the works is specifically designed to accommodate such Discharges"
- CLAIM: For primary zinc, the limit for wet air pollution control on zinc reduction furnaces is mass-based: zinc 1.702 mg per kg of zinc reduced on any one day and 0.701 as a monthly average.
  QUOTE [X-12-ecfr-40cfr421-subpartH-primary-zinc § 421.83]: "(a) Subpart H—Zinc Reduction Furnace Wet Air Pollution Control. BAT Effluent Limitations Pollutant or pollutant property Maximum for any 1 day Maximum for monthly average mg/kg (pounds per million pounds) of zinc reduced Cadmium .334 .134 Copper 2.135 1.018 Lead .467 .217 Zinc 1.702 .701"

European Union and United Kingdom:

- CLAIM: A sewer operator's limit quoted in the EU reference document is 3.0 mg/l zinc (Helsinki), beside a Baltic recommendation of 2.0 mg/l.
  QUOTE [T-30-stm-bref-2006 p.493]: "Substance Example of emission limit values to Helsinki waste water treatment works Helcom Recommendation guidelines (23/7) [...] Zinc 3.0 mg/l 2.0 mg/l Tin 2.0 mg/l"
- CLAIM: The UK guidance's worked example finds a soil with 0.18% zinc oxide, 0.16% lead sulphate and 1.25% petroleum hydrocarbons ecotoxic because equation 3 gives 46.5%, above 25%.
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.28]: "Equation 3 (100 x 0.16%) + (100 x 0.18%) + (10 x 1.25%) = 46.5% which is greater than 25%"
- CLAIM: The waste list in that guidance has entries for ceramics manufacture that fit a kiln scrubber: sludges and filter cakes from gas treatment, solid wastes from gas treatment containing hazardous substances (a starred, mirror entry), and sludge from on-site effluent treatment.
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.59]: "10 12 05 sludges and filter cakes from gas treatment AN"
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.59]: "10 12 09* solid wastes from gas treatment containing hazardous substances MH"
  QUOTE [X-26-ea-wm3-waste-classification-v1.2gb p.59]: "10 12 13 sludge from on-site effluent treatment AN"
- CLAIM: Under the landfill criteria, zinc limits for hazardous waste accepted at a non-hazardous landfill equal the non-hazardous figures: 25 mg/kg at L/S 2, 50 mg/kg at L/S 10, 15 mg/l in the first eluate.
  QUOTE [X-20-eu-2003-33-landfill-wac 2.3.1]: "2.3.1.Leaching limit values [...] Zn 25 50 15"

### Inferences

- Under the US rules the residue's status turns on the other metals caught with the zinc, and on the leach test; under the EU and UK approach zinc oxide itself decides it, at about 0.25% by weight (D7 CALC), a level any zinc-glaze scrubber sludge would exceed.
- The zinc casting scrubber allowance of 0.0247 mg per cubic metre of air scrubbed (D8 CALC) is a mass benchmark that does not bind a studio; applied to an exhaust of 1000 m3/h it would be about 25 mg of zinc per hour in the discharged water (my arithmetic: 0.0247 × 1000).

### Gaps

- The EU regulation defining the ecotoxic property (2017/997) and the EU classification entries for zinc oxide and zinc chloride were not retrieved as full texts; the UK guidance is the only saved statement of them, and it does not mention zinc chloride.
- No UK or EU surface-water standard for zinc and no UK trade-effluent consent value was saved.
- No US local-limit value for zinc was found in the saved local-limits guidance (F-61); it explains the method but prints no zinc limit.

## 7. Toxicity of zinc to aquatic life

### Takeaway

Criteria are set at tens to low hundreds of micrograms per litre and tighten in soft water, which is why discharge limits are three or more orders of magnitude below what a caustic liquor can carry.

### Cited Findings

(See also D9.)

- CLAIM: EPA's 1980 criteria document set the freshwater criterion at 47 µg/l as a 24-hour average (the micro sign is printed as "~" in the scan), with hardness-dependent maxima of 180, 320 and 570 µg/l at hardnesses of 50, 100 and 200 mg/l.
  QUOTE [X-18-epa-1980-awqc-zinc p.7]: "life as derived using the Guidelines is 47 ~g/l as a 24-hour average"
  QUOTE [X-18-epa-1980-awqc-zinc p.7]: "100, and 200 mg/l as CaC03 the concentration of total recoverable zinc should not exceed 180, 320, and 570 ~g/l at any time."
- CLAIM: The same document set the saltwater criterion at 58 µg/l as a 24-hour average and 170 µg/l at any time.
  QUOTE [X-18-epa-1980-awqc-zinc p.7]: "life as derived using the Guidelines is 58 ~g/l as a 24-hour average and the concentration should not exceed 170 ~g/l at any time."
- CLAIM: The WHO criteria document gives acute toxicity values for freshwater invertebrates from 0.07 mg/litre for a water flea to 575 mg/litre for an isopod.
  QUOTE [X-05-who-ehc221-zinc-2001 1.9 Effects on other organisms in the laboratory and field]: "Acute toxicity values of dissolved zinc to freshwater invertebrates range from 0.07 mg/litre for a water flea to 575 mg/litre for an isopod."
- CLAIM: The federal rule expresses freshwater metals criteria as a function of hardness and sets a minimum hardness of 25 mg/l for the equations.
  QUOTE [X-15-ecfr-40cfr131-36-toxics-criteria § 131.36(c)(4)]: "the minimum hardness allowed for use in those equations shall not be less than 25 mg/l"

### Inferences

- A liquor at pH 12.3 and 25 °C (3.75 mg/kg, D1 CALC) is about 34 times the 110 µg/L acute criterion (my arithmetic: 3750 / 110), and at 75 °C and pH 12.2 several thousand times; untreated blowdown cannot go to surface water.

### Gaps

- The 1987 update of the EPA zinc criteria document was not found; the saved document is the 1980 edition.

## What this changes for the kiln design (my reasoning, not sourced fact)

1. Run the zinc-bearing liquor at pH 9 to 10, not at pH 7 to 8 and not above 11. This rests on D1 and D2 (aged crystalline hydroxide in pure water, laboratory). Transfer to a kiln liquor is partial: a working liquor holds salts, chloride and fresh precipitate, all of which the sources say raise dissolved zinc, so the numbers are floors.
2. This conflicts with the tin advice from the earlier rounds (pH 7 to 8). For a stream carrying both, either compromise near pH 8.5 to 9 or settle in two steps; the surface-treatment document describes exactly this conflict for metals with different optima (section 2). That document is about plating effluent, which is far more concentrated in metals than kiln blowdown.
3. Keep the sump cool before settling. D2 shows a hot liquor at pH 12 carrying hundreds of mg/kg; a quench sump at 50 to 75 °C is in that range. The data are laboratory equilibria and transfer directly as chemistry, but the kiln's actual sump temperature and pH are not known.
4. Do not rely on carbonate from flue gas, on calcium fluoride chemistry or on sulfite to hold zinc; section 1 shows all three zinc salts are more soluble than the hydroxide. Calcium may help through calcium zincate, but no number supports sizing on it.
5. Finish with a flocculant and a fine filter, and expect a few tenths of a mg/l (D4). These are industrial plants with steady flow; a batch studio system with small volumes should do as well on filtration but has no evidence behind it.
6. For hydrogen: keep caustic dosing from overshooting pH 12.8, keep iron and steel out of contact with settled dust, vent the sump headspace, and do not let hot dust fall into strong caustic (D6, section 3). The rates are for sheet and wire; zinc dust has far more surface, so the transfer is in direction only. Zinc metal reaching the scrubber at all depends on a reduction firing producing metal that survives re-oxidation, which is another thread's question.
7. Use polypropylene or PVC at the quench and in the sump; avoid 316 stainless steel where zinc chloride can concentrate and PVDF in the caustic loop (section 4). This rests on one supplier chart with no temperature or concentration basis.
8. Treat the sludge as a classified waste from the start. In the UK and EU a quarter of a percent of zinc oxide is enough (D7); in the US it depends on the leach test for the other metals. Recycling needs 16 to 20 % zinc and industrial tonnage (D10, section 5).
9. Blowdown cannot go to a drain untreated; sewer limits where they exist are 1.5 to 3 mg/l (D8, section 6), and a studio is governed by its local sewer authority, whose zinc limit was not found here.

## Sources (new in this thread)

IDs X-03, X-25, X-35, X-36, X-38 and X-40 were tried and discarded (scanned without text, not in English, off-topic or failed download) and are not on disk.

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence | Type |
|---|---|---|---|---|---|---|---|
| X-01 | Dirkse T.P. (ed.), Copper, Silver, Gold and Zinc, Cadmium, Mercury Oxides and Hydroxides. IUPAC Solubility Data Series vol. 23, Pergamon (NIST-hosted scan with OCR text; reading errors) | 1986 | https://srdata.nist.gov/solubility/IUPAC/SDS-23/SDS-23.pdf | curl | 121310 | not determined | other (critical data compilation) |
| X-02 | Clever H.L., Derrick M.E., Johnson S.A. The Solubility of Some Sparingly Soluble Salts of Zinc and Cadmium in Water and in Aqueous Electrolyte Solutions. J. Phys. Chem. Ref. Data 21, 941 (OCR text) | 1992 | https://srd.nist.gov/jpcrdreprint/1.555909.pdf | curl | 41756 | not determined | peer-reviewed (critical review) |
| X-04 | ATSDR. Toxicological Profile for Zinc | 2005 | https://www.atsdr.cdc.gov/toxprofiles/tp60.pdf | curl | 118959 | not determined | government |
| X-05 | WHO/IPCS. Environmental Health Criteria 221: Zinc (HTML; micro signs and dashes decode as replacement characters, quotes avoid them) | 2001 | https://www.inchem.org/documents/ehc/ehc/ehc221.htm | curl | 110908 | not determined | government (intergovernmental) |
| X-06 | Takada T., Kiyama M., Torii H., Asai T., Takano M., Nakanishi N. Effect of pH Values on the Formation and Solubility of Zinc Compounds. Bull. Inst. Chem. Res., Kyoto Univ. 56(5) (running header of the scan misprints "Lead (II) Compounds") | 1978 | https://repository.kulib.kyoto-u.ac.jp/server/api/core/bitstreams/a6fcc659-746c-440a-808a-f2334b7d7cf0/content | curl | 1851 | not determined | peer-reviewed (institute bulletin) |
| X-07 | 40 CFR Part 433, Metal Finishing Point Source Category (eCFR, version date 2026-12-01) | 2026 | https://www.ecfr.gov/api/versioner/v1/full/2026-12-01/title-40.xml?part=433 | curl --compressed | 2318 | not determined | government (regulation) |
| X-08 | 40 CFR 261.24, Toxicity characteristic. Complete short document | 2026 | same API, ?part=261&section=261.24 | curl --compressed | 431 | not determined | government (regulation) |
| X-09 | 40 CFR 261.32, Hazardous wastes from specific sources | 2026 | same API, ?part=261&section=261.32 | curl --compressed | 3898 | not determined | government (regulation) |
| X-10 | 40 CFR 268.48, Universal treatment standards | 2026 | same API, ?part=268&section=268.48 | curl --compressed | 1552 | not determined | government (regulation) |
| X-11 | 40 CFR 268.40, Applicability of treatment standards | 2026 | same API, ?part=268&section=268.40 | curl --compressed | 17540 | not determined | government (regulation) |
| X-12 | 40 CFR Part 421 Subpart H, Primary Zinc | 2026 | same API, ?part=421&subpart=H | curl --compressed | 1758 | not determined | government (regulation) |
| X-13 | 40 CFR Part 464 Subpart D, Zinc Casting | 2026 | same API, ?part=464&subpart=D | curl --compressed | 2928 | not determined | government (regulation) |
| X-14 | 40 CFR 503.13, Pollutant limits (sewage sludge land application). Complete short document | 2026 | same API, ?part=503&section=503.13 | curl --compressed | 513 | not determined | government (regulation) |
| X-15 | 40 CFR 131.36, Toxics criteria for those States not complying with Clean Water Act section 303(c)(2)(B) | 2026 | same API, ?part=131&section=131.36 | curl --compressed | 5456 | not determined | government (regulation) |
| X-16 | 40 CFR 261.4, Exclusions | 2026 | same API, ?part=261&section=261.4 | curl --compressed | 15194 | not determined | government (regulation) |
| X-17 | 40 CFR 403.5, National pretreatment standards: Prohibited discharges | 2026 | same API, ?part=403&section=403.5 | curl --compressed | 894 | not determined | government (regulation) |
| X-18 | US EPA. Ambient Water Quality Criteria for Zinc. EPA 440/5-80-079 (scan with OCR text) | 1980 | https://19january2021snapshot.epa.gov/sites/static/files/2018-12/documents/ambient-wqc-zinc.pdf | curl (EPA's own archive-snapshot host; www.epa.gov refuses curl) | 36733 | not determined | government |
| X-19 | Loyola V.M., Womelsduff J.E. The Effect of Water Chemistry on the Rates of Hydrogen Generation From Galvanized Steel Corrosion at Post-LOCA Conditions. NUREG/CR-3361, SAND83-1326, Sandia (scan; heavy OCR errors) | 1984 | https://www.nrc.gov/docs/ML2010/ML20106E627.pdf | curl | 10353 | not determined | government |
| X-20 | Council Decision 2003/33/EC, criteria and procedures for the acceptance of waste at landfills (version retained and amended in UK law, legislation.gov.uk XML) | 2003 | https://www.legislation.gov.uk/eudn/2003/33/data.xml | curl | 12074 | not determined | government (regulation) |
| X-21 | Liu, Wu, Tan, Yu et al. Review of the Interactions between Conventional Cementitious Materials and Heavy Metal Ions in Stabilization/Solidification Processing. Materials 16, 3444 | 2023 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC10179848/fullTextXML | curl | 12940 | Creative Commons Attribution (CC BY) | peer-reviewed (review) |
| X-22 | Lei L., Sun Y., Wang X., Jiang Y., Li J. Strategies to Enhance Corrosion Resistance of Zn Electrodes for Next Generation Batteries. Front. Mater. 7:96 | 2020 | https://www.frontiersin.org/journals/materials/articles/10.3389/fmats.2020.00096/pdf | curl | 4651 | Creative Commons (as stated in the text) | peer-reviewed (mini review) |
| X-23 | Doi K., Hiromoto S. Rapid Formation of Calcium Hydroxy Zincate on Zinc by Hyperbaric-Oxygen. Materials Transactions 64, 1232 | 2023 | https://www.jstage.jst.go.jp/article/matertrans/64/6/64_MT-C2023001/_html/-char/en | curl | 5934 | not determined | peer-reviewed |
| X-24 | Pillai S.B., Wilcox R.J., Hillis B.G., Losey B.P., Martin J.D. Understanding the Water-in-Salt to Salt-in-Water Characteristics across the Zinc Chloride : Water Phase Diagram. J. Phys. Chem. B 126, 2265-2278 (public-access copy) | 2022 | https://par.nsf.gov/servlets/purl/10386100 | curl | 13123 | not determined | peer-reviewed |
| X-26 | Environment Agency and UK regulators. Waste Classification: Guidance on the classification and assessment of waste, Technical Guidance WM3, 1st Edition v1.2.GB | 2021 | https://assets.publishing.service.gov.uk/media/6152d0b78fa8f5610b9c222b/Waste_classification_technical_guidance_WM3.pdf | curl | 58850 | not determined | government |
| X-27 | Kitahara G., Tsuji A., Asada T., Suzuki T., Horikawa K., Kobayashi H. Assessment of Hydrogen Absorption into Steel during Sacrificial Dissolution of Zinc and Zinc Coatings in Various pH Solutions. Materials Transactions 60(2) | 2019 | https://www.jstage.jst.go.jp/article/matertrans/60/2/60_M2018343/_html/-char/en | curl | 6092 | not determined | peer-reviewed |
| X-28 | US EPA. Assessing the Management of Lead in Scrap Metal and Electric Arc Furnace Dust, Final Report. EPA530-R-09-004 | 2009 | https://archive.epa.gov/epawaste/hazard/wastemin/web/pdf/lead-2.pdf | curl | 37082 | not determined | government |
| X-29 | Bonilla, Argiz, Moragues, Gálvez. Effect of Sulfate Ions on Galvanized Post-Tensioned Steel Corrosion in Alkaline Solutions and the Interaction with Other Ions. Materials 15, 3950 | 2022 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC9181929/fullTextXML | curl | 5376 | Creative Commons Attribution (CC BY) | peer-reviewed |
| X-30 | LeRoy R.L., Janjua M.B.I. Galvanic dezincing of galvanized steel. US 5,302,260, Noranda Inc | 1994 | https://patents.google.com/patent/US5302260A/en | curl | 7792 | not determined | patent |
| X-31 | Brown W.T., Carman H.E., Goins R.D. Process for the recovery of zinc from aqueous process streams. US 6,036,929 | 2000 | https://patents.google.com/patent/US6036929A/en | curl | 3672 | not determined | patent |
| X-32 | Stewart J.M., Chan G. Sequential separation of metals by controlled pH precipitation. US 5,128,047, Rhone Poulenc Inc | 1992 | https://patents.google.com/patent/US5128047A/en | curl | 16103 | not determined | patent |
| X-33 | Wu, Harper, Harper, Abdelmonem et al. Comparative dissolution, uptake, and toxicity of zinc oxide particles in individual aquatic species and mixed populations. Environ. Toxicol. Chem. 38, 591 | 2019 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC6446720/fullTextXML | curl | 9726 | CC BY (as marked in the XML) | peer-reviewed |
| X-34 | Rudnik E. Recovery of Zinc from Steelmaking Flue Dust by Hydrometallurgical Route. Arch. Metall. Mater. 65(2), 601-608 | 2020 | https://journals.pan.pl//Content/116035/PDF/AMM-2020-2-12-Rudnik.pdf | curl | 4889 | CC BY-NC 4.0 | peer-reviewed |
| X-37 | EMEC. Chemical Compatibility Table (metering pump materials), April 2013 | 2013 | https://cdn.shopify.com/s/files/1/0007/1702/9439/files/EMEC-Chemical-Compatibility-Table-April-2013_464a388b-a063-4b67-92b2-fcb0e8000853.pdf | curl | 7169 | not determined | manufacturer |
| X-39 | Laubertova M., Havlik T., Parilak L., Derin B., Trpcevska J. The Effects of Microwave-Assisted Leaching on the Treatment of Electric Arc Furnace Dusts (EAFD). Arch. Metall. Mater. 65(1), 321-328 | 2020 | https://journals.pan.pl//Content/115064/PDF/AMM-2020-1-40-Laubertova.pdf | curl | 3918 | CC BY-NC 4.0 | peer-reviewed |

Earlier-round sources cited here by existing ID: F-60 (EPA porcelain enameling development document, 1982), Q-28 (French accident database entry 50150), S-19 (UK galvanizing sector guidance), S-20 (EU foundries reference document, 2005), S-27 (EU ferrous metals processing reference document, 2001), T-30 (EU surface treatment of metals and plastics reference document, 2006).

Provenance notes: X-18 came from EPA's archive-snapshot host, as L-34 and Q-10 did in earlier rounds. The eCFR API refuses uncompressed responses, so those files were fetched with curl's `--compressed` option; nothing else about the client was changed. X-20 is the UK-retained text of the EU decision because EUR-Lex answers curl with an empty "202 Accepted" page.

## Excluded - full text not retrieved

- US EPA, Development Document for Effluent Limitations Guidelines and Standards for the Metal Finishing Point Source Category, EPA 440/1-83/091, 1983. https://www.epa.gov/sites/production/files/2015-10/documents/metal-finishing_dd_1983.pdf. Not saved: the host's own page gives 25.9 MB, over the 20 MB limit, and www.epa.gov refuses curl. UNVERIFIED LEAD: the technical basis of the 40 CFR 433 zinc limits.
- Reichle R.A., McCurdy K.G., Hepler L.G., Zinc hydroxide: solubility product and hydroxy-complex stability constants from 12.5-75 °C, Can. J. Chem. 53, 3841 (1975). Tried the publisher (403) and a scholarly aggregator PDF (403). Its data are used here through the IUPAC compilation X-01. UNVERIFIED LEAD: the original gives the pH of minimum solubility at each temperature.
- Ziegler F., Johnson C.A., The solubility of calcium zincate (CaZn2(OH)6·2H2O), Cement and Concrete Research 31 (2001) 1327-1332. Paywalled; no thesis or repository copy found by web search. UNVERIFIED LEAD: the solubility number for calcium zincate.
- Thomas S., Birbilis N. et al., Corrosion of zinc as a function of pH, Corrosion (2012). Repository records found, no open full text. UNVERIFIED LEAD: a corrosion-rate curve from pH 1 to 13.
- Council Regulation (EU) 2017/997 (ecotoxic property HP 14). EUR-Lex returns an empty 202 page to curl; the legislation.gov.uk copy is a revoked stub without the annex text and was deleted. UNVERIFIED LEAD: the same equations as quoted from X-26.
- The Water Framework Directive (Standards and Classification) Directions (England and Wales) 2015. The file fetched under the expected name was a different instrument (groundwater direction) with no zinc content and was deleted. UNVERIFIED LEAD: a bioavailable zinc standard for English fresh waters.
- European Union Risk Assessment Report, zinc oxide. The chemicals agency host returned 403 and the research-centre repository redirected to an unavailability page. UNVERIFIED LEAD: predicted no-effect concentrations for zinc.
- Sofilić T. et al., Leaching properties of electric arc furnace dust prior/following alkaline extraction (2007). Abstract records only. UNVERIFIED LEAD: leach-test zinc before and after caustic extraction.
- Clever et al. 1992 as a second file (srd.nist.gov/JPCRD/jpcrd448.pdf): scanned without a text layer (104 words); deleted. The same paper is saved with text as X-02.
- A Thai-language paper on zinc removal from rubber-thread wastewater and a Croatian paper on steelmaking dust used to treat galvanizing wastewater were downloaded and deleted because their body text is not in English and could not be quoted reliably.

## Looked for, not found

- Deliquescence relative humidity of zinc chloride or zinc sulfate: one web search, one Europe PMC full-text search ("ZnCl2" with "deliquescence relative humidity"), and the property sections of X-04, X-05 and X-24. Only the words "deliquescent" and "hygroscopic" were found.
- Hydrogen evolved per gram of zinc dust in sodium hydroxide: two web searches, an OSTI search, and X-19, X-22, X-27, X-29, X-30. Rates exist only for sheet, wire and galvanized steel.
- Solubility of calcium zincate or of zinc in saturated lime water: two web searches, a Europe PMC search, a search of X-01's zinc section for calcium hydroxide systems (none), and X-21, X-23.
- Zinc borate solubility: X-02 lists the compound in a table whose values did not extract; X-01 mentions borates only under hydrothermal conditions without data.
- Leach-test (TCLP) zinc values for steelmaking dust or any scrubber sludge: one web search (snippets only), X-28 (gives lead, not zinc).
- Composition and treatment of brass-foundry wet scrubber sludge: searched S-20, S-41, S-42 and K-09 texts for scrubber liquor, sludge and blowdown; nothing on zinc in the water phase.
- UK or EU surface-water zinc standard and a UK trade-effluent consent value: one web search; the two documents tried failed (see excluded list); a Scottish regulator PDF returned "not found".
- EU classification of zinc chloride as a waste constituent: X-26 has no entry for it.
- Sludge volume, settling rate and flocculant dose for zinc hydroxide: F-60, T-30 and L-34 searched; only the 5 % solids figure for settled floc.
- Ion-exchange or adsorbent capacity for zinc polishing with numbers: T-30 searched; qualitative only.
- A US local sewer limit for zinc: F-61 searched; method only, no zinc limit printed.

## Denied or refused

- Nothing was denied by the permission system and the web search tool refused no query.
- Hosts that refused plain curl and were not pursued further: cdnsciencepub.com (403), typeset.io (403), core.ac.uk (403), mdpi.com article PDF (403), echa.europa.eu (403), eur-lex.europa.eu (empty 202), the JRC publications repository (redirect to an unavailability page).

## Checker

The protocol's command lists three text directories; the Q-, S- and T- texts are in a fourth, `Tin fume in hot metal processes/sources/text`, which must be appended or those quotes report "NO SOURCE TEXT FILE". Summary line with the fourth directory appended:

`zinc_in_scrubber_water_and_residues.md: 147 quotes, 147 verified, 0 failed`

With only the three directories of the protocol's printed command the same file reports `147 quotes, 128 verified, 19 failed`; all 19 are "NO SOURCE TEXT FILE" for the Q-28, S-19, S-20, S-27 and T-30 quotations, whose texts are in the fourth directory.

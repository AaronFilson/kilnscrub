# Welding, brazing and thermal-cutting fume as a source term (thread P)

Scope: how much metal fume welding-type processes make, from what, at what particle size and by what mechanism, read as an analogue for tin oxide fume in a small kiln exhaust. Every finding below is a CLAIM with a verbatim QUOTE from a full text saved under `sources/text/` (IDs are the file stems). Several saved texts are scans or two-column PDFs whose extraction carries artifacts (missing spaces, "}" for an en dash, "m^" for m3, "pan"/"pm"/"jum" for µm, "0" for the degree sign, "02" for O2); the quotes reproduce these as they stand in the saved text. Fume-control hardware and health epidemiology were out of scope and are not covered.

Abbreviations: SMAW/MMA/SMA = shielded (manual) metal arc welding with covered stick electrodes; GMAW/GMA/MIG = gas metal arc welding with solid wire; FCAW/FCA = flux-cored arc welding; GTAW/GTA/TIG = gas tungsten arc welding; SAW = submerged arc welding; FFR/FGR = fume formation/generation rate; MMAD = mass median aerodynamic diameter; GSD = geometric standard deviation; CMD = count median diameter; MFF = metal fume fever.

## Decision numbers

- CLAIM: Chamber measurements of arc welding relayed by a peer-reviewed aerosol paper put GMAW fume formation rates at 0.035 to 0.37 g per minute depending on alloy and arc voltage (the saved text prints the unit as "g min/p92/p16", an artifact for g min-1).
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.2]: "the FFRs for gas metal arc welding (GMAW) processes varied from 0.035 to 0.37 g min [...] depending upon the alloy selected and the arc voltage (Heile & Hill, 1975)"
- CLAIM: The same paper relays flux-cored arc welding fume formation rates of 0.75 to 2.5 g per minute.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.2]: "arc welding (FCAW) processes had higher FFRs with values ranging from 0.75 to 2.5 g min"
- CALC: 2.5 g/min × 60 min/h = 150 g/h ; 0.035 g/min × 60 min/h = 2.1 g/h ; inputs from the two QUOTE lines directly above
- CLAIM: In a NIOSH chamber study of mild-steel welding processes, total fume generation ranged from 35 mg per minute (cold metal transfer GMAW) to almost 400 mg per minute (axial-spray GMAW).
  QUOTE [P-03-keane2014-mild-steel-profiling p.6]: "results range from 35 (CMT) to almost 400 mg min−1 (AXS)"
- CALC: 400 mg/min × 60 min/h = 24 000 mg/h = 24 g/h ; 35 mg/min × 60 min/h = 2 100 mg/h = 2.1 g/h ; inputs from the QUOTE line directly above
- CLAIM: A welding-journal modelling paper uses an average fume production of 0.5% of the weld metal laid down (arc welding in general; stated as an average, basis not given in the quote).
  QUOTE [P-44-redding2002-fume-model-gmaw p.1]: "Based on an average fume production of 0.5% of weld metal, an estimated five thousand tons of fume are produced"
- CLAIM: Arc welding processes are reported to produce fume concentrations on the order of 100 to 400 mg per m3 in the rising column of heated air directly above the arc (introduction of a peer-reviewed paper; the saved text prints the range as "100}400").
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.1]: "These processes generate fumes on the order of 100}400 mg m"
- CLAIM: Undiluted stainless-steel GMAW fume drawn through a flexible trunk from beside the arc of a robotic welder to an exposure chamber ran at 90–150 mg/m3.
  QUOTE [P-31-antonini2006-robotic-welding-fume-generator p.2]: "gas metal arc welding was performed using a stainless steel electrode. A flexible trunk was attached to the robotic arm of the welder and was used to collect and transport fume from the vicinity of the arc to the animal exposure chamber. Undiluted fume concentrations consistently ranged from 90–150 mg/m3 in the animal chamber during welding."
- CLAIM: Near a mild-steel GMAW arc the particle number concentration was 1.6 × 10^7 per cm3 at 0–5 cm and 3.2 × 10^6 per cm3 at 15–20 cm (earlier study relayed), and 2.7 × 10^6 per cm3 at 30 cm in a closed chamber (exponents are flattened in the saved text: "107" is 10^7, "106" is 10^6).
  QUOTE [P-01-cena2016-evolution-time-distance p.5]: "They measured 1.6 × 107 particles/cm3 at 0–5 cm from the arc and 3.2 × 106 particles/cm3 at 15–20 cm from the arc. In our experiments, we measured 2.7 × 106 particles/cm3 at 30 cm from the arc"
- CLAIM: Sampled 19.2 cm above the arc (about 3.2 s after formation), mild-steel GMAW fume had a count median mobility diameter of 149 nm and self-shielded FCAW fume 352 nm.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.8]: "arc centerline at a vertical distance of 19.2 cm with a corresponding residence of approximately 3.2 [...] the aerosols generated from the GMAW alloy were smaller than that of the FCAW alloy (count median particle diameters of 149 and 352 nm, respectively)"
- CLAIM: After a short burst of GMAW fume into a stagnant chamber, the two size modes grew from about 90 and 246 nm at 15 s to 200 and 352 nm at 480 s while total number fell 56%.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.12]: "started at 15 s after the initial welding burst has modes corresponding approximately to 90 and 246 nm [...] the SMPS run conducted 480 s after the welding burst showed a further increase in the two modes to particle diameters of 200 and 352 nm, respectively. In addition, a 56% decrease in the total particle number concentration was noted"
- CLAIM: By cascade impactor the mass median aerodynamic diameter of welding fume was 0.59 and 0.46 µm for SMAW mild-steel and stainless consumables and 0.25 µm for both GMAW consumables.
  QUOTE [P-45-hewett1995-size-density-surface-area p.2]: "means for the SMAW-MS and SMA W-SS consumables were 0.59 and 0.46 µm aerodynamic equivalent diameter (AED), respectively, and 0.25 µm AED for both the GMA W-MS and GMAW-SS consumables"
- CLAIM: Bulk (pycnometer) density of collected SMAW fume was 3.4 g/cm3 and of GMAW fume 5.7 and 5.9 g/cm3.
  QUOTE [P-45-hewett1995-size-density-surface-area p.8]: "welding rods were, after rounding, identical at 3.4 g/cm3 [...] welding wires were 5.7 and 5.9 g/cm3"
- CLAIM: Specific surface area of collected fume was 18.0 and 19.4 m2/g for the two SMAW fumes and 27.2 and 39.6 m2/g for the two GMAW fumes.
  QUOTE [P-45-hewett1995-size-density-surface-area p.8]: "SMAW-SS fumes were similar at 18.0 and 19.4 m2/g [...] and GMAW-SS fumes were 27.2 and 39.6 m2/g, respectively"
- CLAIM: Less than 10% of GMAW fume mass is coarse "microspatter" above one micrometre, whereas FCAW fume is approximately 30% microspatter by weight.
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.1]: "Less than 10% of the fume by weight is microspatter, which is larger than a micrometer. [...] Flux cored arc welding (FCAW) fume contains more microspatter, approximately 30% by weight."
- CLAIM: Primary particles of argon-shielded GMAW fume seen by electron microscope were of the order of 0.005 to 0.1 micron (the first words of the quote are on the previous page of the saved text).
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.5]: "when argon-based shielding was used, no fume could be collected on the upper [...] stages of the sorter. Electron micrographs revealed fume particle sizes on the order of 0.005 to 0.1 microns."
- CLAIM: With no consumable electrode (GTA welding of steel in argon) the fume formation rate was essentially zero at every current from 50 to 450 A.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.5]: "Fume formation in GTA welding of steel using 3 mm and 5 mm thoriated tungsten electrodes with argon shielding gas was studied. The FFRs for all currents between 50 and 450 A were essentially zero."
- CLAIM: A brazing-alloy manufacturer's table gives the vapour pressure of tin metal as 7.4 x 10-6, 8.5 x 10-5 and 3.8 x 10-4 mmHg at 700, 800 and 900 °C (columns read by position; the saved text prints the column heads as "6000C 7000C 8000C 9000C"), against 60, 232 and 703 mmHg for zinc at the same temperatures.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.4]: "Element Melting Point Boiling Point Vapour Pressure in mmHg 6000C 7000C 8000C 9000C [...] Zinc 420ºC 907ºC 11 60 232 703 [...] Tin 232ºC 2260ºC -- 7.4 x 10-6 8.5 x 10-5 3.8 x 10-4"
- CALC: zinc-to-tin vapour pressure ratio at 700 °C = 60 / 7.4e-6 = 8.1e6 ; inputs from the QUOTE line directly above
- CLAIM: The same source states that tin oxide is most unlikely to be found in silver-brazing fume in hazardous quantities because its vapour pressure is very low at brazing temperatures (manufacturer's statement, no tin measurement given).
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.6]: "Tin oxide is insoluble in nitric acid and cannot be determined by this method, but since the TLV is high, 10 mg/m3 for SnO2, and the vapour pressure is very low at brazing temperatures it is most unlikely to be found in the fume in hazardous quantities."
- CLAIM: Freshly formed zinc oxide fume, the chemically closest well-studied analogue, is described by NIOSH as having particle sizes between 0.01 and 0.4 µm (the scanned text prints the unit as "pan").
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.22]: "of its small particle size, ranging between 0.01 and 0.4 pan."
- CLAIM: Plasma cutting of stainless steel plate at 20 A to 50 A arc current emitted 16.5 to 119.0 mg of fume per minute.
  QUOTE [P-24-wang2017-plasma-cutting-stainless-fume p.1]: "ranged from 16.5 mg min−1 at 20 A to 119.0 mg min−1 at 50 A"
- CLAIM: In laboratory air-plasma cutting of steel, stainless and aluminium plate the fine particle group had an MMAD of 0.05 to 0.5 µm with a GSD of about 2.5, and the coarse group an MMAD generally above 5 µm with a GSD of about 3.
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.18]: "The MMAD of the larger size particles was generally greater than 5 µm with a geometric standard deviation of about 3. The particles of the smaller size group showed a MMAD in the range 0.05 to 0.5 µm with a GSD of about 2.5."
- CLAIM: Fume from a fluoride-flux (low-hydrogen) welding rod grew from 0.54 µm to 0.70 µm mass median aerodynamic diameter when the air went from 22 °C and 45% relative humidity to 37.1 °C and 99% (result of another study relayed by a NIOSH author).
  QUOTE [P-46-hewett1995-lung-deposition p.5]: "increased approximately 30%, from 0.54 µm aerodynamic diameter to 0.70 µm aerodynamic diameter when the temperature and relative humidity increased from 22°C and 45% to 37.1°C and 99%"
- CLAIM: Occupational limit values for welding fume are generally 5 mg/m3, with 1 mg/m3 over 8 hours in the Netherlands since 2010.
  QUOTE [P-49-iarc118-welding-exposure-data p.31]: "Limit values for occupational exposure to welding fumes are generally set at 5 mg/m3; exceptions are in the People’s Republic of China (limit value of 4 mg/m3) and the Netherlands where, on 1 April 2010, a limit value of 1 mg/m3 over 8 hours came into force."

## 1. Fume generation rates by process and what drives them

### Takeaway
A single manual arc makes roughly 0.02 to 0.6 g of fume per minute for solid-wire and stick welding of steel and up to 2.5 g/min (more for some hardfacing and aluminium-magnesium wires) for flux-cored and high-volatility consumables, which is from about 0.02% (pulsed stainless GMAW) to about 4% (cellulosic stick electrodes) of the consumable mass; rates rise with current, voltage, droplet size and the oxidizing potential of the gas, and fall to essentially zero when there is no consumable electrode.

### Cited Findings

Arc welding, rate per unit time

- CLAIM: In this literature the fume formation rate is the mass of aerosol collected on a filter per unit time in a test chamber (the headline ranges are in Decision numbers).
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.2]: "The fume formation rate (FFR) (mass of aerosol collected per unit time) was frequently used to characterize"
- CLAIM: For stainless-steel welding processes in the companion NIOSH study, total fume generation ranged from 15 mg/min (pulsed axial-spray GMAW) to 230 mg/min (SMAW).
  QUOTE [P-04-keane2016-stainless-profiling p.5]: "range from 15 (AX-P) to 230 mg/min (SMAW)"
- CLAIM: An exposure-modelling paper compiles SMAW emission rates of 387 to 598 mg/min at 93 to 115 A from one 2008 study.
  QUOTE [P-07-koivisto2025-welding-emission-determinants sec. Emission rates]: "et al. (2008): 387 mg/min (93 A, 27.1 V, electrode diameter N/A) to 598 mg/min (115 A, 30.8 V), uniform distribution"
- CLAIM: The same compilation selects 387 to 589 mg/min for E6010 electrodes and 180 to 365 mg/min for E7018 electrodes (the upper E6010 figure is printed differently in the line quoted just above; both are as printed).
  QUOTE [P-07-koivisto2025-welding-emission-determinants sec. Emission rates]: "Emission rates for E6010 electrode was 387 to 589 mg/min, uniform range, and E7018 electrode was 180 to 365 mg/min"
- CLAIM: Five brands of E308-16 stainless covered electrodes gave total fume generation rates of 0.39 to 0.51 g/min (US Bureau of Mines chamber tests).
  QUOTE [P-18-usbm-ri8793-mcilwain1983-welding-fume-generation p.6]: "Five brands of coated, AWS-type E308-16 stainless steel electrodes were tested. Total fume generation rates of 0.39 to 0.51 g/min were measured."
- CLAIM: Two high-manganese hardfacing electrodes gave fume generation rates of 0.84 g/min (SMAW) and 3.1 g/min (FCAW).
  QUOTE [P-39-gonser2010-high-mn-fume p.1]: "0.84 and 3.1 g/min for the SMAW and FCAW electrodes, respectively"
- CLAIM: Steady-current GMAW with ER5356 aluminium-magnesium wire gave about 3 to over 6 g/min, far above steel wires.
  QUOTE [P-42-castner1996-fgr-stainless-nickel-aluminum p.1]: "measured for the ER5356 electrode with steady current range from about 3 to over 6 g/min"
- CLAIM: For stainless-steel FCAW electrodes a review relays fume generation rates of 189-344, 389-698 and 682-1157 mg/min at low, optimal and high heat input.
  QUOTE [P-47-gonser-hogan2011-fume-formation-characterization p.9]: "The FGRs ranged from 189-344, 389-698, and 682-1157 mg/min at low, optimal, and high heat input, respectively."
- CLAIM: A purpose-built chamber reproduced GMAW fume rates with a standard deviation of ± 5% over more than 150 tests, against 15% to 20% reported for established chamber designs (the scan prints the plus-minus sign as "_+").
  QUOTE [P-43-quimby-ulrich1999-fume-formation-rates-gmaw p.8]: "Other researchers report standard deviations of _+ 15% to 20% using established U.S. and European fume chamber designs. [...] With more than 150 test results, many of them replicates, the standard deviation was ± 5%."

Arc welding, rate per mass of consumable

- CLAIM: Per gram of electrode consumed, mild-steel fume emission was highest for SMAW at about 13 mg/g and lowest for pulsed-spray GMAW (about 1.5 mg/g) and cold-metal-transfer GMAW (about 1 mg/g).
  QUOTE [P-03-keane2014-mild-steel-profiling p.1]: "Fume emission rates per gram of electrode consumed were highest for SMAW (~13 mg fume g−1 electrode) and lowest for GMAW processes such as pulsed spray (~1.5 mg g−1) and CMT (~1 mg g−1)."
- CLAIM: For stainless steel the per-gram range was 0.2 mg/g (pulsed-spray GMAW) to 8 mg/g (SMAW).
  QUOTE [P-04-keane2016-stainless-profiling p.2]: "were lowest for GMAW processes such as pulsed-spray mode (0.2 mg/g), and highest for SMAW (8 mg fume/g electrode)"
- CLAIM: Heile and Hill ranked continuous-electrode processes by mg of fume per g of metal deposited: 5 for GMAW in argon-based gas and 22 for self-shielded FCAW, a number they found roughly constant over the usable current range.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.10]: "Of the continuous electrode processes studied, GMA with argon-based shielding gas, scored 5, while FCA with selfshielded electrodes, scored 22."
- FIGURE-READ [P-11-epa-ap42-12-19-electric-arc-welding p.4 Table 12.19-1]: total fume emission factors, g per kg of electrode consumed, read from the rendered page (the table extracted column-wise): SMAW E6010 25.6, E6011 38.4, E6012 8.0, E6013 19.7, E7018 18.4, E7024 9.2, E308 10.8, E316 10.0, 14Mn-4Cr 81.6; GMAW E70S 5.2, E308L 5.4, ER316 3.2, ER1260 20.5, ER5154 24.1. No reading uncertainty (printed digits).
  QUOTE [P-11-epa-ap42-12-19-electric-arc-welding p.4]: "Table 12.19-1 (Metric And English Units). PM-10 EMISSION FACTORS FOR WELDING OPERATIONSa"
- CLAIM: The EPA factor for submerged arc welding with EM12K wire is 0.05 g per kg of electrode, the lowest in the table (row read: electrode, SCC suffix, factor, rating).
  QUOTE [P-11-epa-ap42-12-19-electric-arc-welding p.5]: "SAWg (SCC 3-09-054) EM12K (-10)ff 0.05 C"
- CLAIM: The EPA factors were taken at 102 to 229 A and 21 to 34 V for SMAW.
  QUOTE [P-11-epa-ap42-12-19-electric-arc-welding p.5]: "c Current = 102 to 229 A; voltage = 21 to 34 V."
- CLAIM: An exposure-modelling paper converts an EPA factor of 25.6 mg per g of electrode into 329 mg/min at a 12.9 g/min electrode use rate.
  QUOTE [P-07-koivisto2025-welding-emission-determinants sec. Emission rates]: "US-EPA (1994): 25.6 mg/g-electrode, 329 mg/min for 12.9 g/min use rate."

What drives the rate

- CLAIM: EPA states that only electric arc welding generates particulate in substantial quantities and attributes the lower fume of other welding processes to their lower operating temperatures.
  QUOTE [P-11-epa-ap42-12-19-electric-arc-welding p.3]: "Only electric arc welding generates these pollutants in substantial quantities. The lower operating temperatures of the other welding processes cause fewer fumes to be released."
- CLAIM: NIOSH ranks flux-cored and shielded metal arc welding as generating many more fumes than gas metal arc and gas tungsten arc welding.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.190]: "Flux-cored arc and shielded metal arc welding generate many more fumes than gas metal arc and gas tungsten arc welding."
- CLAIM: NIOSH states that raising the welding current tends to raise the rate of fuming.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.190]: "increase in the welding current tends to increase the rate of fuming"
- CLAIM: In mild-steel GMAW the fume formation rate rose with the oxidizing potential of the shielding gas; the authors attribute the higher rate in CO2 to oxide species.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.7]: "the higher FFR for C02 compared with argon-based shield gases is believed to be caused by the greater contribution of oxide species resulting from the increased oxidizing potential of the C02 shielding gas"
- CLAIM: In a NIOSH/university GMAW study, raising the carbon dioxide fraction of the shield gas raised the number of nucleated particles, which the authors attribute to oxygen increasing the mass transfer rate from the evaporating droplets.
  QUOTE [P-15-zimmer2002-gmaw-operating-parameters-size p.1]: "It appears that oxygen may have facilitated chemical reactions with the alloy constituents, thereby increasing the mass transfer rate from the evaporating metal droplets in the plasma."
- CLAIM: Conditions that give the smallest electrode droplet and lowest droplet surface temperature minimise total fume but give the fume richest in volatile metals such as manganese.
  QUOTE [P-32-jenkins-mendez-eagar2005-electrode-temperature-vapor-fume p.3]: "conditions that create the smallest electrode droplet, and lower surface temperature, are the same as those that create fume containing the greatest fractions of volatile metals (e.g., manganese). Such conditions also minimize total fume formation."
- CLAIM: Pulsed-current GMAW cut the minimum fume generation rate of austenitic stainless wires to between 25 and 50% of the steady-current rate ("tilat" is an OCR error for "that").
  QUOTE [P-42-castner1996-fgr-stainless-nickel-aluminum p.9]: "austenitic stainless steel electrode wires to a level that is between 25 and 50% of tilat using steady current"
- CLAIM: For each wire feed speed there is a voltage of minimum fume, and the rate rises on both sides of it.
  QUOTE [P-41-castner1995-gmaw-fume-pulsed-current p.10]: "There is a range of welding voltage that produces the minimum fume generation rate for each wire feed speed with both pulsed and steady current."

Cutting

- CLAIM: See Decision numbers for plasma cutting of stainless steel at 16.5 to 119.0 mg/min (20 to 50 A).
  QUOTE [P-24-wang2017-plasma-cutting-stainless-fume p.5]: "ranged from 16.5 ± 2.6 mg min−1 at 20 A arc current to 119.0 ± 38.7 mg min−1 at 50 A arc current"
- CLAIM: In laboratory plasma cutting the respirable mass generation rate for 6.35 mm mild steel plate was 180 mg/min with 1.53 percent of the kerf mass respirable (row of a flattened table; columns read by position: cutting rate 0.34 m/min, fine-mode MMAD 0.18 and GSD 2.54, coarse-mode MMAD 7.26 and GSD 2.9, length 3.66 m, respirable mass 1.94 g, total mass 126.51 g, percent respirable 1.53, rate 180 mg/min).
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.35]: "Mild steel plate (6.35 mm) 0.34 0.18 2.54 7.26 2.9 3.66 1.94 126.51 1.53 180"
- CLAIM: In the same report only about 2% of the mild-steel kerf became respirable, 0.2% to about 4% for stainless steel and 0.3% to 6.2% for aluminium, higher for thinner metal.
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.18]: "For mild steel, respirable fraction is about 2%. For stainless steel, respirable mass varied from 0.2% to about 4%, depending on the metal thickness, values increasing with decrease in metal thickness. For aluminum, respirable fraction varied from 0.3% to 6.2%."
- CLAIM: An earlier decommissioning study relayed in that report found 2 to 7% of the release respirable for plasma cutting of stainless pipe and 3 to 8% for an oxy-acetylene torch.
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.18]: "observed the fraction of respirable part as 2 to 7% of the total release. Their respirable fraction was 3 to 8% of the release for an oxy-acetylene cutting torch."
- CLAIM: The same report tabulates aerosol concentrations measured in that earlier study of 15 ± 11 mg/m3 for an oxy-acetylene torch and 60 ± 80 mg/m3 for a plasma torch cutting stainless pipe (flattened table, columns read by position: cutting time, MMAD, GSD, concentration).
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.25]: "Oxy-Acetylene Torch 3.6 0.1 – 0.3 2.3 15 ± 11 Plasma Torch 0.6 0.2 – 0.3 2.7 60 ± 80"

### Inferences
- (Reasoning.) By the two CALC lines in Decision numbers, one welding arc emits roughly 2 to 150 g of metal-oxide fume per hour while burning. The round-2 report's saturation bounds for a studio kiln were 0.129 to 2.46 g of tin per hour in oxidizing firing and 129 g/h at CO/CO2 = 0.01, so the mass flow a welding-fume source presents to its collector brackets the kiln tin case; welding fume is a same-order mass-rate analogue, not only a same-kind one.
- (Reasoning.) The EPA GMAW factors of about 5 g/kg (FIGURE-READ above) and the "0.5% of weld metal" average agree with each other; SMAW and FCAW run 2 to 8 times higher per kg.

### Gaps
- No full text with a fume generation rate for oxy-fuel welding, torch brazing, laser cutting or air-carbon-arc gouging in mass per time was retrieved; the cutting numbers above are plasma only, plus one relayed concentration for oxy-acetylene. The AP-42 reference documents that hold the underlying chamber data (American Welding Society "Fumes and Gases in the Welding Environment", 1979, and others) are on the EPA server only as scans with no text layer.
- No fume generation rate was found for any tin-bearing consumable (tin bronze, CuSn MIG-brazing wire, babbitt).

## 2. Particle size, structure, density and how they change with time and humidity

### Takeaway
Welding-type fume leaves the source as primary spheres of a few nanometres to about 0.1 µm at 10^6 to 10^7 per cm3, and within one to a few seconds is already chain or cluster agglomerates with a count median near 0.1 to 0.35 µm and a mass median aerodynamic diameter of 0.2 to 0.6 µm (GSD 1.4 to 2), plus a separate coarse spatter mode of 1 to 20 µm that carries under 10% (solid wire) to about 30% (flux-cored) of the mass; after that first second coagulation is slow (minutes).

### Cited Findings

Primary particles and agglomerate structure

- CLAIM: A critical review describes welding fume as individual particles of 0.01 to 0.10 µm aggregated in the air into longer chains of primary particles.
  QUOTE [P-25-antonini2003-health-effects-of-welding p.3]: "many of the individual particles are in the ultrafine size range (0.01 to 0.10 µm) and had aggregated together in the air to form longer chains of primary particles"
- CLAIM: Primary-particle diameters of mild-steel GMAW fume by electron-microscope image analysis were 10–200 nm at both sampling distances from the arc.
  QUOTE [P-01-cena2016-evolution-time-distance p.6]: "Primary-particle diameters were similar in both cases (10–200 nm in diameter)"
- CLAIM: A review of arc-welding fume states that individual spherical particles below 20 nm form by vapor condensation and aggregates of 20 nm particles form by collision of primary particles.
  QUOTE [P-47-gonser-hogan2011-fume-formation-characterization p.6]: "Individual spherical particles less than 20 nm are formed by vapor condensation, while aggregates of 20 nm particles are formed by the collision of primary particles."
- CLAIM: The Welding Journal size study describes three modes: a nucleation mode of individual particles, an accumulation mode of agglomerated, aggregated and coalesced particles formed from it, and a coarse mode of unagglomerated particles (the size bounds are printed with OCR-damaged symbols and are not quoted).
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.1]: "agglomerated, aggregated, and coalesced particles formed from the nucleation mode, and a coarse mode of unagglomerated particles in the range of"
- CLAIM: The primary particles sit in fractal-like agglomerates or aggregates, the latter fused and the former held by electrostatic or van der Waals forces.
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.1]: "The particles formed from nucleation are called primary particles whenever found in fractal-like agglomerates or aggregates."
- CLAIM: GMAW agglomerates are homogeneous chains, attributed to magnetite primary particles whose magnetic forces give a simple linear structure; FCAW fume mixes chain-like and spherical structures.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.10]: "with magnetic forces dictating the simple linear structure of the agglomerates"
- CLAIM: In a doctoral thesis on welding-fume morphology the smallest primary particles were most often found in chain-like agglomerates and larger primaries in densely packed ones.
  QUOTE [P-20-breskey-thesis-ultrafine-welding-fume-shape p.19]: "smallest primary particle size groups were more often associated with chain-like agglomerates while larger primary particle size groups were more often associated with densely packed"
- CLAIM: SMAW fume particles from three electrode types were agglomerates (most common), spheres and irregular particles, many with a metal-oxide core coated by a shell of more volatile elements.
  QUOTE [P-38-sowards2010-smaw-fume-part2-chemistry p.1]: "shell structure where a core, rich in metal oxides, was coated with a shell consisting of more volatile elements (Si, Na, Mg)"
- CLAIM: Laser cutting of steel, stainless, galvanized, aluminium and titanium sheet gave agglomerates of spherical primary particles, most of them 5–50 nm.
  QUOTE [P-09-hammer2022-laser-cutting-particles sec. Results]: "Most particles were in the size range of 5–50 nm"
- CLAIM: Plasma-cutting fume from stainless steel was ultrafine primary particles under 100 nm and larger chain-like agglomerates formed from them.
  QUOTE [P-24-wang2017-plasma-cutting-stainless-fume p.7]: "ultrafine primary particles that were <100 nm and larger chain-like agglomerates formed from the inter-coagulation of fine particles"
- CLAIM: Silver-brazing fume collected by electrostatic precipitation appeared as droplet-like particles of about 0.3 to 3 µm, the largest being clusters of much smaller particles, some only 4 nm.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.3]: "the fume can be seen as droplet-like particles ranging in size between about 0.3 and 3µm (Figure 1). The largest particles appear to be clusters of much smaller particles, some of which are only 4 nm in diameter."
- CLAIM: Resistance spot welding of galvanized steel gave mostly agglomerated chain-like structures of nanometre-size primary particles.
  QUOTE [P-08-antonini2017-spot-welding-galvanized sec. Results]: "The majority of particles were arranged as agglomerated, chain-like structures of nanometer-size primary particles."

Mobility (number) size

- CLAIM: The number distribution of mild-steel GMAW fume in a closed chamber had a main mode peaking at about 200 nm at both sampling distances, with a secondary mode between 15 and 50 nm only at the nearer point.
  QUOTE [P-01-cena2016-evolution-time-distance p.5]: "a main mode that peaks at about 200 nm. The principal distinction between the two measurements is in the presence of a secondary mode between 15 and 50 nm that only appeared at the shorter distance from the arc."
- CLAIM: The fine mode of plasma-cutting fume had geometric mean sizes from 96 to 235 nm, growing with arc current.
  QUOTE [P-24-wang2017-plasma-cutting-stainless-fume p.1]: "A high concentration of a fine fraction of particles with geometric mean sizes from 96 to 235 nm was observed."
- CLAIM: Number distributions of E6010 and E308-16 stick-electrode fume by electrical low-pressure impactor had most particles in the 0.1–0.2 µm range.
  QUOTE [P-37-sowards2008-smaw-fume-part1-size-distribution p.6]: "number distributions of E6010 and E308-16, which both exhibited distributions with the majority of the particles falling in the 0.1–0.2 μm size range"

Aerodynamic (mass) size

- CLAIM: The mass distributions of all four fumes in that study (two SMAW and two GMAW consumables) were unimodal and lognormal.
  QUOTE [P-45-hewett1995-size-density-surface-area p.2]: "The mass distributions for all four consumables were unimodal and well described by a lognormal distribution"
- CLAIM: With an Andersen-type impactor the accumulation mode alone (bottom three stages) had MMAD and GSD of 0.43 µm and 1.4 for FCAW, 0.33 and 1.5 for globular GMAW, 0.25 and 1.6 for spray GMAW and 0.24 and 1.7 for pulsed GMAW (flattened table; values read by position, second number pair of each process block; the heading prints "mm" for µm).
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.6]: "Bottom Three Stages Only [...] (Accumulation Mode) [...] FCAW [...] 0.43 1.4 [...] globular [...] 0.33 1.5 [...] spray GMAW [...] 0.25 1.6 [...] pulsed GMAW [...] 0.24 1.7"
- CLAIM: The mass distribution of mild-steel GMAW fume in a closed chamber had an MMAD of 350 nm with GSD 1.5 at the sampling point nearer the arc.
  QUOTE [P-01-cena2016-evolution-time-distance p.5]: "(MMAD) at this location is 350 nm (0.35 μm) and the geometric standard deviation is 1.5."
- CLAIM: At the farther sampling point the distribution was unimodal with MMAD 299 nm and GSD 1.367.
  QUOTE [P-01-cena2016-evolution-time-distance p.5]: "the mass distribution is unimodal with MMAD of 299 nm (0.3 μm) and GSD of 1.367"
- CLAIM: Spot welding of galvanized steel gave a single submicron mode with MMAD 0.38 µm and GSD 2.7.
  QUOTE [P-08-antonini2017-spot-welding-galvanized sec. Results]: "spot welding of galvanized steel generated a single, submicron distribution mode with a mass median aerodynamic diameter (MMAD) of 0.38 μm and a geometric standard deviation (GSD) of 2.7"
- CLAIM: The E7018 stick-electrode mass distribution peaked at approximately 0.6 µm.
  QUOTE [P-37-sowards2008-smaw-fume-part1-size-distribution p.6]: "The mass distribution of E7018 peaks at approximately 0.6 μm average diameter with a geometric mean diameter of 0.75 μm."
- CLAIM: EPA treats all welding fume as PM-10 and most of it as submicron.
  QUOTE [P-11-epa-ap42-12-19-electric-arc-welding p.3]: "Most of the particulate matter produced by welding is submicron in size and, as such, is considered to be all PM-10"
- CLAIM: Oxygen-torch cutting of a thick mild-steel tank gave an impactor distribution with MMAD 0.61 µm and a very wide GSD of 5.81, the fine and coarse modes not being resolved.
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.34]: "Mass median aerodynamic diameter: 0.61 µm Geometric standard deviation: 5.81"
- CLAIM: In plasma cutting of mild steel plate the coarse mode had MMAD 7.26 µm and GSD 2.90 (worked example in the report, from a fitted line with intercept 1.98 and slope 1.064).
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.17]: "Anti-log of 1.98 is 7.26. Thus, MMAD is 7.26 µm. [...] Anti-logarithm of 1.064 is 2.90, the geometric standard deviation."
- CLAIM: In the impactor table for that cut, 2.92% of the collected mass passed the last stage (0.051 µm cut) to the backup filter and 9.71% was below 0.091 µm (columns: stage, cut diameter µm, mass mg, mass %, cumulative % undersize, ln diameter).
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.32]: "9A 0.091 1.097 8.08 9.71 -2.397 10A 0.051 0.922 6.79 2.92 -2.976 Filter <0.051 0.396 2.92"

Spatter fraction

- CLAIM: FCAW fume is approximately 30% microspatter by weight.
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.1]: "Flux cored arc welding (FCAW) fume contains more microspatter, approximately 30% by weight."
- CLAIM: The authors conclude that GMAW fume rate rises with welding parameters because of more evaporation, not more microspatter (the scan prints a stray full stop before "but").
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.8]: "GMAW FFR does not increase with welding parameters because of greater rates of microspatter formation. but because of increased evaporation of the electrode."
- CLAIM: Spatter spheres of 0.5–4 µm were found in the samples taken near the arc (the source goes on to say none were seen at the farther point).
  QUOTE [P-01-cena2016-evolution-time-distance p.6]: "These samples contained large spheres (0.5–4 μm in diameter) generated by the welding spatter as well as smaller agglomerated particles."

Change with time and distance (coagulation)

- CLAIM: Between sampling heights of 4.8 and 19.2 cm above a GMAW arc the number of particles below 40 nm fell 20-fold.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.11]: "when the sample height changed from 4.8 to 19.2 cm, the particle number concentration decreased by 20-fold for particle diameters less than 40 nm"
- CLAIM: The 4.8 cm sampling point corresponds to a residence time of 0.8 s.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.10]: "a vertical height of 4.8 cm (corresponding to a residence time of 0.8 s)"
- CLAIM: In the 2 s burst experiment the modes 15 s after the burst were at about 90 and 246 nm (the later values are in Decision numbers).
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.12]: "started at 15 s after the initial welding burst has modes corresponding approximately to 90 and 246 nm"
- CLAIM: In a closed chamber the concentration of 95-nm particles at the farther sampling point fell from about 1.1 × 10^6 to 6.5 × 10^5 per cm3 in 150 s, a 40% decrease (exponents flattened in the saved text).
  QUOTE [P-01-cena2016-evolution-time-distance p.6]: "the concentration of 95-nm particles during fume generation was about 1.1 × 106 particle/cm3 and after 150 s it decreased to 6.5 × 105 particle/cm3, or a 40% decrease"
- CLAIM: Mass concentration at the farther distance fell by 31% in 5 min and a further 13% by 10 min after welding stopped.
  QUOTE [P-01-cena2016-evolution-time-distance p.1]: "mass concentrations at the farther distance decreased by 31% (6.2 mg/m3) after 5 min and an additional 13% (5.4 mg/m3) after 10 min"
- CLAIM: The size study attributes the larger accumulation-mode MMAD of higher-rate processes to faster agglomeration at higher particle concentration.
  QUOTE [P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw p.7]: "The accumulation MMAD of globular GMAW fume may be larger than those of spray or pulsed GMAW fumes because the initial particle concentration is greater"
- CLAIM: In an early animal-exposure experiment relayed by NIOSH, arc-cutting fume above 275 mg/m3 could not be maintained because the particles aggregated as fast as they were produced (the scan prints m3 as "m^").
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.55]: "Concentrations above 275 mg/m^ were difficult to maintain, since at these increased concentrations, the particles from the fumes aggregated as rapidly as they were produced"

Density and surface area

- CLAIM: See Decision numbers; SMAW fume bulk density was 3.4 g/cm3 for both mild and stainless rods.
  QUOTE [P-45-hewett1995-size-density-surface-area p.8]: "welding rods were, after rounding, identical at 3.4 g/cm3"
- CLAIM: The author attributes the lower SMAW density to calcium, potassium and fluorine in the fume, GMAW fume being almost entirely metal oxides.
  QUOTE [P-45-hewett1995-size-density-surface-area p.8]: "contain large percentages of low density elements, such as calcium, potassium, and fluorine"
- CLAIM: GMAW fume specific surface areas were 27.2 and 39.6 m2/g.
  QUOTE [P-45-hewett1995-size-density-surface-area p.8]: "and GMAW-SS fumes were 27.2 and 39.6 m2/g, respectively"

Humidity

- CLAIM: In the same relayed humidity experiment, fumes that contained no fluorides grew less than the fluoride-flux fume.
  QUOTE [P-46-hewett1995-lung-deposition p.5]: "Smaller increases were observed for the other fumes studied, none of which contained fluorides."
- CLAIM: Agglomerates that can be wetted by a vapor tend to collapse to spheres (finding of another study relayed by the NIOSH author).
  QUOTE [P-46-hewett1995-lung-deposition p.6]: "showed that agglomerates tend to collapse to spheres if they are capable of being wetted by a vapor"
- CLAIM: A NIOSH field paper classes welding fume in general as nonhygroscopic submicron particles.
  QUOTE [P-28-cena2015-field-nano-fraction p.2]: "Nonhygroscopic submicron particles such as welding fumes are well suited for deposition-based samplers."

### Inferences
- (Reasoning, not a protocol CALC because the formula is not from the source.) The sphere relation d = 6 / (density × specific surface area) applied to the quoted values gives 6 / (5.7e6 g/m3 × 27.2 m2/g) = 39 nm for GMAW mild-steel fume and 6 / (3.4e6 g/m3 × 18.0 m2/g) = 98 nm for SMAW mild-steel fume.
- (Reasoning.) A surface-equivalent primary size of tens of nanometres, against a mass median aerodynamic diameter of 0.25 to 0.6 µm, is the measured gap between primary and agglomerate size that round 2 lacked for tin oxide: for iron-oxide fume formed at comparable number concentrations the agglomerates arriving at a collector within seconds are 5 to 10 times the primary size and sit squarely in the 0.1 to 0.5 µm most-penetrating band.
- (Reasoning.) No fractal dimension or effective (mobility-based) density for welding-fume agglomerates was found as a number in any saved text; sources say "fractal-like" and "chain-like" only.

### Gaps
- Fractal dimension and effective density of welding-fume agglomerates as numbers: not found in the saved texts (the thesis P-20 discusses shape classes; no value was located by keyword search of its 56,000 words).
- Size distribution of fume from torch brazing, oxy-fuel welding or air-carbon-arc gouging: only the electron-microscope description of silver-brazing fume above.
- The MIT doctoral thesis that holds the fullest impactor and composition-by-size data is bot-blocked (see Excluded).

## 3. Formation mechanism: evaporation and condensation, spatter, oxygen-enhanced evaporation, enrichment of volatile elements

### Takeaway
The fine fume is condensed vapor from the hottest liquid surface (the electrode tip and droplets at up to about 3100 K), not from the cooler weld pool; elements appear in it in proportion to their vapor pressure and activity, a volatile lower oxide formed at an oxygen-starved surface (SiO, FeO) multiplies the loss by up to an order of magnitude, and volatile flux species (alkali, fluoride) condense last as a shell on the oxide particles.

### Cited Findings

- CLAIM: Heile and Hill conclude that fume is produced by two mechanisms, direct vaporization with condensation and vaporization enhanced by formation of a more volatile oxide on the molten electrode surface.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.10]: "The second is enhanced vaporization due to the formation of a more volatile oxide on the surface of the molten electrode followed by condensation and, perhaps, further oxidation."
- CLAIM: The vaporization takes place at the wire tip and in the arc, not in the weld puddle to any comparable degree ("occuring" as printed).
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.7]: "the vaporization of elemental and oxide species is occuring at the wire tip and in the welding arc, but not in the weld puddle to any comparable degree"
- CLAIM: Calculated and pyrometric surface temperatures at the tip of a mild-steel GMAW electrode droplet are approximately 3100K, close to the boiling point of iron.
  QUOTE [P-32-jenkins-mendez-eagar2005-electrode-temperature-vapor-fume p.3]: "Both found that the surface temperature at the tip of the electrode droplet was approximately 3100K."
- CLAIM: Evaporative heat loss caps the weld-pool temperature of steel GTA welding at 2300K to 2800K.
  QUOTE [P-32-jenkins-mendez-eagar2005-electrode-temperature-vapor-fume p.1]: "an upper limit of 2300K to 2800K exists for the temperature of the weld pool of steel gas tungsten arc welding (GTAW)"
- CLAIM: The elemental composition of GMAW fume is almost the same as that of the vapor leaving the electrode, and vaporization is controlled by surface temperature.
  QUOTE [P-32-jenkins-mendez-eagar2005-electrode-temperature-vapor-fume p.5]: "The elemental composition of gas metal arc welding fume is almost the same as the elemental composition of vapor coming from the electrode."
- CLAIM: A temperature change as small as 20K measurably changes the iron-manganese vapor composition.
  QUOTE [P-32-jenkins-mendez-eagar2005-electrode-temperature-vapor-fume p.5]: "Even a small temperature change (e.g. 20K) can have noticeable effect."
- CLAIM: Silicon, which has negligible elemental vapor pressure over steel, enters the fume through gaseous silicon monoxide formed where oxygen is insufficient to form a continuous SiO2 layer ("Si02" as printed).
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.6]: "Silicon monoxide is a gas at all temperatures of interest, 1500-3000 K. It is often formed when insufficient oxygen is available to form continuous Si02 layers over silicon-bearing liquids. It has a high vapor pressure."
- CLAIM: Measured silicon emission in globular transfer stood in the ratio 7.9 to 2.6 to 1.0 for CO2, argon-5% oxygen and argon-2% oxygen shielding.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.6]: "Si(C02)/Si(5%02)/Si(2%02) = 7.9/2.6/1.0"
- CLAIM: The authors assign manganese to elemental vaporization, silicon to SiO formation and iron to elemental plus FeO vaporization.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.6]: "It is felt that the Mn component comes strictly from elemental vaporization, the Si component from SiO formation, and the Fe component from elemental plus FeO vaporization."
- CLAIM: The oxide-enhanced route can be minimized by lowering the oxidation potential of the shielding gas and improving arc stability.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.10]: "The second can be minimized by lowering the oxidation potential of the shielding gas and by improving arc stability."
- CLAIM: Volatile-element enrichment example: in GMAW with 5356 aluminium wire the fume Mg/Al ratio was 1/8 against 1/16 in the wire ("AI" as printed).
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.7]: "Note that the Mg content of the 5356 fume (Mg/AI = 1/8) is enriched over that of the wire (Mg/AI = 1/16)."
- CLAIM: For covered electrodes the content of an element in the fume rises linearly with its content in the covering, with a steeper slope the higher its vapor pressure.
  QUOTE [P-40-kobayashi1983-chemical-composition-fumes p.1]: "The higher the vapor pressure, the larger the regression coefficient."
- CLAIM: In flux-cored and stick welding the fume also contains directly vaporized and condensed oxide and fluoride flux species, with significant quantities of low-melting flux components.
  QUOTE [P-33-heile-hill1975-particulate-fume-generation p.7]: "the fume results from the V-C-0 of elemental and lower oxide species, and the V-C of oxide and fluoride flux species"
- CLAIM: Mild-steel GMAW fume is predominantly magnetite with about 10% of the cations manganese, several times the manganese fraction of a typical wire (next finding).
  QUOTE [P-35-jenkins-eagar2005-chemical-analysis-fume-particles p.6]: "mild steel GMAW fume is predominately magnetite in which the cations are approximately 10% Mn"
- CLAIM: The ER70S-6 mild-steel GMAW wire used in the NIOSH/university aerosol study is 97.5% iron and 1.2–1.6% manganese by weight (the saved text prints the range with "}").
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.7]: "97.5% iron, 1.2}1.6% manganese"
- CLAIM: Evaporation into an oxidizing atmosphere approached the free (Langmuir) rate for iron in low-temperature experiments but was less than 10% of it for manganese.
  QUOTE [P-44-redding2002-fume-model-gmaw p.2]: "case of Mn, the oxidation-enhanced rates were less than 10% of the Langmuir rate"
- CLAIM: Most of the metal vapor is thought to recondense without becoming fume; one fume model used a fixed 90% condensed.
  QUOTE [P-44-redding2002-fume-model-gmaw p.6]: "The Dennis Model used an average value of 90% condensed in the calculations for FFR."
- CLAIM: The same paper states that most metal vapor condenses without forming fume and that the part leaving the arc region reacts with oxygen to form metal oxide fume.
  QUOTE [P-44-redding2002-fume-model-gmaw p.1]: "Most of the metal vapor is thought to condense without forming fume but some leaves the arc region and reacts with oxygen to form metal oxide fume."
- CLAIM: Collected GMAW fume is taken as typically 65% metal with the remainder mainly oxygen.
  QUOTE [P-44-redding2002-fume-model-gmaw p.7]: "oxidized metal and is typically 65% metal with the remainder mainly oxygen"
- CLAIM: The aerosol sequence is nucleation of metal vapors followed by competing coagulation and condensation.
  QUOTE [P-23-zimmer2002-influence-of-metallurgy p.1]: "Welding aerosols are formed primarily through the nucleation of metal vapors followed by competing growth mechanisms such as coagulation and condensation."
- CLAIM: Fume forms directly from vapor off superheated droplets and indirectly from ejected spatter particles.
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.4]: "directly from volatilization of the metal vapor from the superheated molten droplets, and indirectly from spatter particles ejected during the welding process"
- CLAIM: In globular transfer, explosive droplet detachment ejects micro-droplets, the smaller of which persist as fume.
  QUOTE [P-43-quimby-ulrich1999-fume-formation-rates-gmaw p.8]: "Some droplets, or "spatter," are too large to remain in the atmosphere, but smaller droplets, or "sputter," persist as fume."
- CLAIM: In thermal cutting the two mechanisms are the same: condensation of vaporized material with rapid aggregate formation, and ejection of melted material from the cutting zone.
  QUOTE [P-13-ebadian2001-metal-cutting-particulate-osti793521 p.18]: "condensation of vaporized material and subsequent rapid formation of aggregates and ejection of melted material or fragments from the cutting zone"
- CLAIM: A brazing-alloy manufacturer lists the factors that set fume quantity in torch brazing as the vapour pressures of the elements at the temperature reached, the melting range, the concentration of the volatile component, the molten surface area exposed and the time held molten.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.3]: "d) The surface area of molten alloy exposed to the atmosphere. e) The time for which the alloy is held molten."

### Inferences
- (Reasoning.) The silicon result is the closest welding analogue of the tin case in round 2: an element with little vapor pressure as metal or as its highest oxide leaves through a volatile lower oxide (SiO there, SnO for tin) when the surface is short of oxygen, and reoxidizes in the gas. The measured factor of 7.9 between the most and least oxidizing gas in P-33 is for an arc at 2000–3000 K and cannot be carried over as a number, but the direction matches the round-2 finding that tin loss scales with CO/CO2.
- (Reasoning.) The arc literature also shows the opposite oxygen effect to keep in mind: more oxygen in an argon arc raises fume, because there the starting point is metal, whereas in a kiln the starting point is SnO2 and less oxygen raises SnO. Both are the same statement: the intermediate oxide is the carrier.

### Gaps
- No quantitative enrichment factor for tin, lead, zinc or cadmium in arc-welding fume relative to the consumable was found in a saved text (manganese, magnesium and silicon only).
- No welding source gives the fraction of evaporated metal that deposits on nearby cold surfaces by direct measurement; the 90% figure is a model assumption.

## 4. Tin specifically, and zinc/cadmium fume as the nearest analogues

### Takeaway
No retrieved full text reports tin measured in welding, brazing or cutting fume from any tin-bearing alloy or coating; what exists is a vapour-pressure table showing tin metal six to seven orders of magnitude less volatile than zinc at brazing temperatures, one Norwegian database row for thermite welding (mean 1.07 mg Sn/m3), and a large zinc literature in which welding on zinc coatings gives tens to nearly 200 mg/m3 of 0.01–0.4 µm zinc oxide fume in an enclosure.

### Cited Findings

Tin

- CLAIM: The manufacturer's vapour-pressure table gives cadmium 36, 342 and 760 mmHg in its first three temperature columns and zinc 11, 60, 232 and 703 mmHg in all four, against 7.4 x 10-6 mmHg for tin in the second column (columns read by position; see Decision numbers for the column heads).
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.4]: "Zinc 420ºC 907ºC 11 60 232 703 Cadmium 321ºC 765ºC 36 342 760 [...] Tin 232ºC 2260ºC -- 7.4 x 10-6"
- CALC: cadmium-to-tin vapour pressure ratio in the second temperature column = 342 / 7.4e-6 = 4.6e7 ; inputs from the QUOTE line directly above
- CLAIM: When zinc and cadmium are major constituents of a silver brazing alloy they form the greater part of the fume (closed-cabinet brazing tests by the manufacturer).
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.3]: "zinc and cadmium are major constituents of a brazing alloy it is these elements which form the greater part of the fume produced"
- CLAIM: Concentrations of silver and the other alloy constituents (the alloy table includes tin-bearing compositions) in the fume were low enough to be discounted under normal circumstances.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.3]: "The concentration of the silver and other brazing alloy constituents [...] in the fume were found to be low enough to be discounted as possible health hazards under normal circumstances."
- CLAIM: Silver brazing fluxes and alloys work at 550 to 800 °C (printed "8000C").
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.2]: "For silver brazing alloys this is 550 to 8000C."
- CLAIM: In the Norwegian exposure database, six personal samples from railway repair/thermite welding averaged 1.07 mg Sn/m3 with a range of 0.01-5.68 (the source prints "termite"; columns: number of samples, mean, range).
  QUOTE [P-60-neg-decos2002-tin-inorganic-compounds p.12]: "Railway repair/termite welding 6 1.07 0.01-5.68"
- CLAIM: Of 3407 eight-hour personal air filters analysed for tin in that database, 420 were above the detection limit of 0.002 mg Sn/m3.
  QUOTE [P-60-neg-decos2002-tin-inorganic-compounds p.11]: "Of the 3407 air filters (8-hours personal monitoring) [...] analysed for tin, 420 contained amounts above the detection limit (0.002 mg"
- CLAIM: The Nordic criteria document states that metal fume fever from inorganic tin has not been documented.
  QUOTE [P-60-neg-decos2002-tin-inorganic-compounds p.30]: "Metal fume fever caused by inorganic tin has not been documented (16)."
- CLAIM: The same document relays a study of workers exposed to condensation aerosols from tin smelting, mainly SnO2, at total dust of 3 to 70 mg/m3 (smelting, not welding; recorded here because it is a tin oxide fume concentration).
  QUOTE [P-60-neg-decos2002-tin-inorganic-compounds p.32]: "workers exposed to condensation aerosols formed during the smelting of tin and consisting mainly of SnO2. Total silica concentration in the aerosols did not exceed 3%. Total dust concentration in air varied between 3 and 70 mg/m3."
- CLAIM: A clinical case report describes hearth tinning of copper utensils with molten tin and ammonium chloride as producing fume including tin oxide (spelling as printed; no measurement).
  QUOTE [P-61-dergipark-tin-review p.3]: "During this procedure fume including tin oxide was produced."
- CLAIM: A NIOSH-authored book chapter lists tin in welding as coming from bronze and solder alloys with metal fume fever as the listed hazard (table row; no data).
  QUOTE [P-48-antonini2014-health-effects-welding-chapter p.9]: "Tin Bronze and solder alloy Metal fume fever"

Zinc (galvanized and zinc-primed steel)

- CLAIM: In an enclosure, electric-arc welding of galvanized steel gave zinc oxide concentrations of 31.0 to 185.0 mg/cu m (average 109.0) in four samples.
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.48]: "Four samples collected during the welding of galvanized steel with the electric arc showed zinc oxide concentrations between 31.0 and 185.0 mg/cu m, with an average of 109.0 mg/cu m"
- CLAIM: Oxyacetylene welding on galvanized steel gave 30.0-107.0 mg/cu m (average 64.0) in the same enclosure tests.
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.48]: "oxyacetylene welding on galvanized steel produced a range of 30.0-107.0 mg/cu m in 5 samples, with an average of 64.0 mg/cu m"
- CLAIM: Without the enclosure, breathing-zone samples for the same work were 7.0 to 20.0 mg/cu m.
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.48]: "4 breathing zone samples employing both materials and both types of welding showed concentrations between 7.0 and 20.0 mg/cu m"
- CLAIM: NIOSH relays a mean zinc concentration of 6.63 mg/m3 for electric arc welding of galvanized steel in a confined space (printed "mg/m^").
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.47]: "Electric arc welding of galvanized steel produced a mean zinc concentration of 6.63 mg/m^."
- CLAIM: Welding plate treated with zinc primers gave fume with up to 74 mg zinc per m3 when ventilation was poor.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.47]: "74 mg zinc/m^ when ventilation was poor"
- CLAIM: Metal fume fever thresholds have been described at about 60 mg/cu m for zinc oxide powder and of the order of 15 mg/cu m for zinc fume in welding.
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.58]: "thresholds having been described for zinc oxide powder in the vicinity of 60 mg/cu m, and for oxidized zinc fumes encountered in welding operations on the order of 15 mg/cu m"
- CLAIM: At 8-12 mg/cu m of zinc oxide no zinc fume fever was recorded.
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.45]: "At airborne levels of 8-12 mg/cu m of zinc oxide no cases of zinc fume fever were recorded."
- CLAIM: The primary metals in fume from resistance spot welding of galvanized steel were iron and zinc.
  QUOTE [P-08-antonini2017-spot-welding-galvanized sec. Highlights]: "The primary metals present in galvanized spot welding fumes were iron and zinc."
- CLAIM: Among laser-cut sheet metals the particulate mass concentration was highest for galvanized steel.
  QUOTE [P-09-hammer2022-laser-cutting-particles sec. Results]: "The amount (mg/m3) of PM was highest for the sample collected during the laser cutting of GS sheets (Table 3)."
- CLAIM: Zinc- and copper-containing welding fumes are partially soluble in pH-neutral fluids (statement in a toxicology paper citing earlier work).
  QUOTE [P-54-krabbe2022-zn-cu-welding-fume sec. Discussion]: "Zinc- and copper-containing welding fumes are partially soluble in pH neutral fluids"

Cadmium and lead

- CLAIM: Cadmium-bearing alloys were used in more than 50% of all brazed joints (older figure relayed by NIOSH).
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.43]: "bearing alloys are used in more than 50% of all brazed joints"
- CLAIM: In silver brazing the particulate fluoride emission tracked the cadmium emission, and electron microscopy suggested composite particles of flux fragments and metal.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.5]: "suggests that the particles may be composite ones containing both flux fragments and metal particles"
- CLAIM: Lead impurity in zinc coatings gave breathing-zone lead during welding of zinc-coated steel in an unventilated confined space (NIOSH summary of a 1960 study).
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.45]: "lead can be generated when welding zinc-primed steel or steel that has been hot-dipped in zinc"

### Inferences
- (Reasoning.) These ratios are for the metals. They explain why hot-metal trades see zinc and cadmium fume but almost never tin fume below about 900 °C, and they agree with the round-2 finding that tin metal is far less volatile than SnO. They say nothing about SnO over SnO2 at 1200–1300 °C, which is the kiln mechanism.
- (Reasoning.) The zinc numbers show what a volatile-metal source does at close range without dilution (tens to about 200 mg/m3); the round-2 reduction-case tin bounds (hundreds to thousands of mg Sn/Nm3 before dilution) are of the same or higher order, so zinc-fume experience is a fair guide to the loading a tin-capture stage could meet in the worst case.

### Gaps
- Tin content of fume from tin bronze, tin brass, tinplate, terne-coated steel, babbitt, pewter or CuSn brazing wire: not found in any retrieved full text. Routes tried are listed under "Looked for, not found".
- The thermite-welding tin row has no explanation of the tin source in the saved text.

## 5. Chemistry of the collected fume and co-pollutants

### Takeaway
Solid-wire steel fume is an iron-manganese oxide spinel (magnetite type) that is relatively insoluble and non-hygroscopic; stick and flux-cored fume adds alkali and alkaline-earth fluorides and potassium-rich oxides, carries 11 to 23% fluoride, is highly water soluble in part and takes up water at high humidity; the gas phase carries ozone, nitrogen oxides and carbon monoxide.

### Cited Findings

- CLAIM: X-ray diffraction of the bulk fume from three stick-electrode types found a magnetite (Fe3O4) type compound as the predominant phase.
  QUOTE [P-37-sowards2008-smaw-fume-part1-size-distribution p.1]: "X-ray diffraction revealed that the predominant phase in fume generated by all electrodes was a Fe3O4 compound (magnetite) with some substitution of Mn and Si for Fe in"
- CLAIM: The low-hydrogen E7018 electrode fume also showed strong diffraction peaks for calcium fluoride and sodium fluoride.
  QUOTE [P-37-sowards2008-smaw-fume-part1-size-distribution p.6]: "has strong peaks for Fe3O4, CaF2, and NaF"
- CLAIM: Mild-steel SMAW fume contained a complex alkali/alkaline-earth fluoride phase and an oxide spinel phase, with metal cation fractions of about 27% Fe, 10% Mn, 28% K and 25% Ca ("10% S" as printed).
  QUOTE [P-35-jenkins-eagar2005-chemical-analysis-fume-particles p.6]: "The metal cation fraction of that fume was approximately 27% Fe, 10% Mn, 10% S, 28% K, 25% Ca."
- CLAIM: Fume from low-hydrogen (fluorspar-containing) electrodes contained 11% to 18% fluoride in one study relayed by NIOSH.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.44]: "contained 11% to 18% fluoride"
- CLAIM: The second study relayed by NIOSH found 14% to 23% fluoride.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.44]: "the fumes contained 14% to 23% fluoride when"
- CLAIM: Only negligible hydrogen fluoride gas was detected in welding emissions; the fluoride is particulate.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.44]: "Only negligible amounts of hydrogen fluoride were detected in the welding emissions."
- CLAIM: Stick-electrode (MMAW) fume was highly water soluble whereas GMAW fume was relatively insoluble.
  QUOTE [P-25-antonini2003-health-effects-of-welding p.3]: "MMAW welding were found to be highly water soluble, whereas GMAW fumes were relatively"
- CLAIM: In stainless GMAW fume, water-soluble manganese was 0.2 to 0.9% of fume mass and acid-soluble Mn2+ compounds 2.6 to 9.3%.
  QUOTE [P-57-keane2010-mn-species-gmaw-ss p.1]: "in the fume ranged from 0.2 to 0.9%, acid-soluble Mn2+ compounds ranged from 2.6 to 9.3%"
- CLAIM: Hexavalent chromium emission from stainless welding processes ranged from 50–7800 µg/min, and 1–270 µg per g of electrode.
  QUOTE [P-04-keane2016-stainless-profiling p.2]: "Emission rates of Cr6+ ranged from 50–7800 µg/min, and Cr6+ generation rates per g electrode ranged from 1–270 µg/g."
- CLAIM: Plasma cutting of stainless steel emitted 219.8–480.0 µg of hexavalent chromium per minute.
  QUOTE [P-24-wang2017-plasma-cutting-stainless-fume p.1]: "Cr6+ emissions (219.8–480.0 µg min−1) from the plasma cutting were higher than welding fume in a previous study."
- CLAIM: Most of the chromium and more than half of the nickel and manganese in field welding fume were in particles smaller than 300 nm.
  QUOTE [P-28-cena2015-field-nano-fraction p.1]: "most of the Cr and more than half of the Ni and Mn in the fumes were in the fraction smaller than 300 nm"
- CLAIM: Magnetite was identified by X-ray diffraction in laser-cutting particulate from both galvanized and stainless steel.
  QUOTE [P-09-hammer2022-laser-cutting-particles sec. Results]: "magnetite was found in both GS (red line) and SS (green line) samples"
- CLAIM: Carbon monoxide near CO2-shielded GMAW often approached 300 ppm.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.48]: "found CO concentrations often approaching 300 ppm when"
- CLAIM: Ozone in argon-shielded arc welding of aluminium averaged 5.1 ppm after 3 to 5 min at 200 A in one study.
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.49]: "found that after 3 to 5 min with a 200-ampere (A) current density, ozone concentrations averaged 5.1 ppm"
- CLAIM: Nitrogen dioxide emission rates in plasma arc cutting of thin sheet were 50 mg/sec for mild steel and 40 mg/sec for alloy steel (older study relayed by NIOSH).
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.49]: "rates were 50 mg/sec for mild steel, 40 mg/sec for alloy steel"
- CLAIM: In torch brazing a reducing flame gives some carbon monoxide and an oxidising flame gives oxides of nitrogen; fluoride-borate fluxes may give hydrogen fluoride and boron trifluoride.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.5]: "heating of these fluxes, namely, hydrogen fluoride (HF) and boron trifluoride (BF3)"
- CLAIM: Tin oxide in collected brazing fume does not dissolve in the nitric acid leach used for the other metals, so the standard filter analysis misses it (analytical caution from the manufacturer).
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.6]: "With the exception of tin oxide these metal fumes will be leached from the filter along with the cadmium"

### Inferences
- (Reasoning.) The split between oxide-only fume (insoluble, non-hygroscopic, dense) and flux-bearing fume (part soluble, hygroscopic, lighter) is the welding counterpart of the kiln split between an oxidizing or reduction firing (tin and other oxides) and a salt or soda firing (oxide plus sodium chloride or carbonate). The humidity growth measured on fluoride-flux fume is a direct warning for any dry filter placed after a water quench.

### Gaps
- No saved text gives a measured deliquescence humidity, cake stickiness or filter-loading behaviour for welding fume; filter behaviour belongs to the control-hardware thread.
- Chloride-bearing fume (from chloride fluxes) was not characterised in any retrieved text.

## 6. Measured workplace and duct concentrations, and limits

### Takeaway
Welders' breathing-zone fume has medians of about 1 to 8 mg/m3 by process against limits of 1 to 5 mg/m3; undiluted plume and capture-trunk concentrations are 45 to 400 mg/m3; tin oxide has its own limit of 2 mg/m3 as Sn in most lists.

### Cited Findings

- CLAIM: In 241 German welders the median breathing-zone concentration was 2.48 mg/m3 inhalable and 1.29 mg/m3 respirable, excluding users of powered respirators.
  QUOTE [P-06-lehnert2012-inhalable-respirable-ultrafine sec. Abstract]: "Personal sampling of respirable and inhalable particles was carried out in the breathing zone of 241 welders. Median mass concentrations were 2.48 mg m−3 for inhalable and 1.29 mg m−3 for respirable particles when excluding 26 users of powered air-purifying respirators (PAPRs)."
- CLAIM: Personal respirable fume had a median of 8.02 mg/m3 for flux-cored welding and values often below detection for TIG.
  QUOTE [P-06-lehnert2012-inhalable-respirable-ultrafine sec. Results]: "varied by welding process with higher concentrations for FCAW (median 8.02 mg m−3) and measurements frequently below LOD for TIG"
- CLAIM: In a closed chamber, average mass concentration during mild-steel GMAW was 45 mg/m3 near the arc and 9 mg/m3 at the farther distance.
  QUOTE [P-01-cena2016-evolution-time-distance p.1]: "Average mass concentrations measured near the arc were 45 mg/m3 and 9 mg/m3 at the farther distance."
- CLAIM: The aerosol paper that gives the plume range in Decision numbers calls breathing-zone levels of 5 mg/m3 typical throughout the industry (unit printed as "mg m/p18").
  QUOTE [P-14-zimmer-biswas2001-welding-aerosol-characterization p.2]: "but levels of 5 mg m/p18 are typical throughout the industry (Ulfvarson, 1981)"
- CLAIM: The United Kingdom withdrew its generic 5 mg/m3 welding-fume limit in 2005 as not protective.
  QUOTE [P-49-iarc118-welding-exposure-data p.31]: "of 5 mg/m3 as total inhalable particulate (TIP) was withdrawn in 2005"
- CLAIM: The NIOSH criteria document's appendix lists the ACGIH value for tin oxide and inorganic compounds as 2 mg/m3 as Sn, 8-hr TWA (column assignment by position in a flattened table; the scan prints SnH4 as "SnH^").
  QUOTE [P-12-niosh1988-criteria-welding-brazing-cutting p.223]: "Oxide and inorganic compounds, except SnH^ (as Sn): 2 mg/m3, 8-hr TWA"
- CLAIM: The Nordic criteria document's limit table lists for Finland 2 mg/m3 as Sn and 5 mg/m3 for tin oxide fume (flattened table: country, mg/m3, comments, year, reference; the years and reference numbers are part of the row).
  QUOTE [P-60-neg-decos2002-tin-inorganic-compounds p.54]: "Finland 2 as Sn 1998 2 5 as Sn, tin oxide, fume 1998 2"
- CLAIM: The same table's United States rows give 2 mg/m3 as Sn for tin oxides (SnO, SnO2) and 2 mg/m3 for inorganic tin except oxides under NIOSH, and 2 mg/m3 except oxides under OSHA (the trailing 2000 and 10 are year and reference number).
  QUOTE [P-60-neg-decos2002-tin-inorganic-compounds p.54]: "(NIOSH) 2 as Sn, except oxides 2000 10 2 as Sn, SnO, SnO2 2000 10 (OSHA) 2 as Sn, except oxides 2000 10"
- CLAIM: A clinical case review restates the NIOSH recommended exposure limit for tin oxide as 2 mg/m3 as Sn.
  QUOTE [P-61-dergipark-tin-review p.3]: "recommended exposure limit for tin oxide (as Sn) of 2 milligrams per cubic meter (mg/m3) of air as a time-weighted"
- CLAIM: The federal zinc oxide fume standard cited by NIOSH was 5 mg ZnO per cubic metre.
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.55]: "average of 5 mg ZnO/cu m (29 CFR 1910.1000)"
- CLAIM: The UK list current when the brazing paper was written gave tin oxide a TLV of 10 mg/m3 as SnO2 with a notified change to 2 mg/m3.
  QUOTE [P-59-heathcote-fumes-silver-brazing-alloys p.6]: "since the TLV is high, 10 mg/m3 for SnO2 [...] There is notice of an intended change of TLV with tin from the one given here down to 2 mg/m3"

### Inferences
- (Reasoning.) Tin oxide's own limit (2 mg/m3 as Sn) is between the welding-fume limits of 1 and 5 mg/m3, so a collector specified to bring welding fume from plume concentration to workplace-limit level is being asked for about the same decontamination factor a tin stage would need.

### Gaps
- No measured concentration inside a welding extraction duct downstream of a hood (as opposed to a research trunk) was found in this thread; the control thread may have it.
- Current German, EU or ACGIH numeric values for welding fume and tin oxide were not re-fetched here; earlier rounds hold EH40 and the NIOSH Pocket Guide.

## What this changes for the kiln design (researcher's reasoning, not sourced statements)

1. Agglomerate size is no longer unknown in kind. For metal-oxide fume condensed from vapor at 10^6–10^7 particles per cm3, the measured aerosol 1 to 3 s after formation has a count median of about 150 to 350 nm and an MMAD of 0.25 to 0.6 µm with GSD 1.4 to 2 (P-14, P-45, P-36, P-01). Transfer: good in kind, weak in number. Welding vapor is released at about 3000 K into a small plume and quenched in milliseconds; kiln SnO leaves at 1500–1600 K, far more dilute and cools over seconds in the flue. Lower vapor concentration means fewer, smaller agglomerates: the K-41 studio measurement in round 2 (15 to 40 nm at the vent) is consistent with that. The welding numbers are therefore an upper bracket on agglomerate size for a kiln, reached only if the fume is concentrated (heavy reduction, small flow). The collector must be chosen for the range 20 nm to 0.6 µm, which again points at diffusion-plus-interception media and not at inertial devices.
2. Coagulation will not rescue an inertial collector. After the first second, modes moved only from 90/246 nm to 200/352 nm in 8 minutes at chamber concentrations, and 95-nm particles fell 40% in 150 s at about 10^6 per cm3 (P-14, P-01). A kiln flue offers seconds, not minutes, and lower number concentrations after dilution. Transfer: direct (coagulation physics does not depend on the metal).
3. The mass rate is comparable. One arc gives about 2 to 150 g/h of fume (section 1). Welding-fume extraction units are therefore built for the same fume mass flow as the worst-case tin source of a studio kiln, at similar air flows; that is the argument for looking at that hardware class in the control thread. Transfer: good for mass loading; the gas temperature at the collector differs (welding fume reaches the filter near ambient after capture-hood dilution; a kiln stream must be cooled or diluted first).
4. A spatter-like coarse mode is absent in a kiln. Up to 30% of welding "fume" mass is 1–20 µm ejected droplets (P-36), which inflates mass-based collector efficiencies measured on welding fume. A kiln's tin fume has no such mode, so mass efficiencies from welding tests overstate what the same device would do on kiln fume; number- or size-resolved efficiencies are the ones to use.
5. Oxide-only versus salt-bearing fume behave differently in moisture. Oxide spinel fume is non-hygroscopic and dense (5.7–5.9 g/cm3 bulk); fluoride/alkali fume is lighter (3.4 g/cm3), part soluble, and grew 30% in aerodynamic size at 99% humidity (P-45, P-46). Transfer: by analogy only (fluoride and potassium salts there, sodium chloride/carbonate in a salt or soda kiln), but it supports keeping a dry tin filter out of saturated gas and treating salt-firing fume as a separate, wet duty.
6. The lower-oxide route is general. Silicon in arc fume (via SiO) rises 7.9-fold from the least to the most oxidizing shield gas (P-33); zinc and cadmium dominate brazing fume because their metal vapour pressures are 10^6 to 10^7 times tin's at 700 °C (P-59). Transfer: qualitative. It confirms that below about 900 °C in air tin is not a fume source worth a dedicated stage (soldering, brazing, bronze work), and that the kiln case depends entirely on SnO at high temperature and low oxygen, as round 2 found.
7. Nothing in this thread measured tin in a welding, brazing or cutting fume, so no tin-specific size or efficiency number comes from here.

## Sources (new in this thread)

"How retrieved" is plain curl with the default user agent unless stated. Licence is given only where a statement was found in the saved text.

| ID | Citation | Year | URL fetched | How retrieved | Words | Licence | Type |
|---|---|---|---|---|---|---|---|
| P-01-cena2016-evolution-time-distance | Cena, Chen, Keane. Evolution of welding-fume aerosols with time and distance from the source. Welding Journal 95 (author manuscript) | 2016 | https://stacks.cdc.gov/view/cdc/42150/cdc_42150_DS1.pdf | curl | 4672 | not determined | peer-reviewed |
| P-02-takahashi2020-cast-iron-fgr | Takahashi, Nakashima, Fujii. Fume particle size distribution and fume generation rate during arc welding of cast iron. Ind Health | 2020 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC7417507/fullTextXML | curl | 5207 | CC BY-NC-ND 4.0 (licence URL in XML) | peer-reviewed |
| P-03-keane2014-mild-steel-profiling | Keane, Siert, Chen, Stone. Profiling mild steel welding processes to reduce fume emissions and costs in the workplace. Ann Occup Hyg 58 | 2014 | https://stacks.cdc.gov/view/cdc/199706/cdc_199706_DS1.pdf | curl | 5661 | not determined | peer-reviewed |
| P-04-keane2016-stainless-profiling | Keane, Siert, Stone, Chen. Profiling stainless steel welding processes to reduce fume emissions, hexavalent chromium emissions and operating costs. J Occup Environ Hyg 13 | 2016 | https://stacks.cdc.gov/view/cdc/201600/cdc_201600_DS1.pdf | curl | 3591 | not determined | peer-reviewed |
| P-05-cena2014-size-distribution-metals | Cena et al. Size distribution and estimated respiratory deposition of total chromium, hexavalent chromium, manganese, and nickel in GMAW fume aerosols. Aerosol Sci Technol (author manuscript) | 2014 | https://stacks.cdc.gov/view/cdc/37891/cdc_37891_DS1.pdf | curl | 7530 | not determined | peer-reviewed |
| P-06-lehnert2012-inhalable-respirable-ultrafine | Lehnert et al. Exposure to inhalable, respirable, and ultrafine particles in welding fume. Ann Occup Hyg 56 | 2012 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC3387834/fullTextXML | curl | 6030 | CC BY-NC 3.0 (licence URL in XML) | peer-reviewed |
| P-07-koivisto2025-welding-emission-determinants | Koivisto et al. Quantifying relevant exposure determinants and conditions of use for welding emissions. Open Res Europe | 2025 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC12432495/fullTextXML | curl | 12959 | Creative Commons Attribution 4.0 (statement in XML) | peer-reviewed (open review platform) |
| P-08-antonini2017-spot-welding-galvanized | Antonini et al. Aerosol characterization and pulmonary responses in rats after short-term inhalation of fumes generated during resistance spot welding of galvanized steel. Toxicol Rep 4 | 2017 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC5615112/fullTextXML | curl | 7021 | CC BY-NC-ND 4.0 (licence URL in XML) | peer-reviewed |
| P-09-hammer2022-laser-cutting-particles | Eriksen Hammer et al. Characterisation of particles emitted during laser cutting of various metal sheets and an exposure assessment for the laser operators. Int J Environ Res Public Health 19 | 2022 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC9408184/fullTextXML | curl | 6092 | CC BY 4.0 (licence URL in XML) | peer-reviewed |
| P-10-kirichenko2018-covered-electrodes | Kirichenko et al. Characterization of fume particles generated during arc welding with various covered electrodes. Sci Rep 8 | 2018 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC6249245/fullTextXML | curl | 5983 | CC BY 4.0 (licence URL in XML) | peer-reviewed |
| P-11-epa-ap42-12-19-electric-arc-welding | US EPA. AP-42 5th ed., section 12.19 Electric Arc Welding | 1995 | https://gaftp.epa.gov/ap42/ch12/s19/final/c12s19_1995.pdf | curl | 2459 | not determined | government |
| P-12-niosh1988-criteria-welding-brazing-cutting | NIOSH. Criteria for a Recommended Standard: Welding, Brazing, and Thermal Cutting. Publication 88-110 (OCR scan) | 1988 | https://stacks.cdc.gov/view/cdc/19474/cdc_19474_DS1.pdf | curl | 92624 | not determined | government |
| P-13-ebadian2001-metal-cutting-particulate-osti793521 | Hemispheric Center for Environmental Technology, Florida International University. Size distribution and rate of production of airborne particulate matter generated during metal cutting. HCET-2000-D052-001-04 | 2001 | https://www.osti.gov/servlets/purl/793521 | curl | 9338 | not determined | government (DOE contractor report) |
| P-14-zimmer-biswas2001-welding-aerosol-characterization | Zimmer, Biswas. Characterization of the aerosols resulting from arc welding processes. J Aerosol Sci 32:993-1008 | 2001 | https://stacks.cdc.gov/view/cdc/199018/cdc_199018_DS1.pdf | curl | 5053 | not determined | peer-reviewed |
| P-15-zimmer2002-gmaw-operating-parameters-size | Zimmer, Baron, Biswas. The influence of operating parameters on number-weighted aerosol size distribution generated from a gas metal arc welding process. J Aerosol Sci 33:519-531 | 2002 | https://stacks.cdc.gov/view/cdc/199214/cdc_199214_DS1.pdf | curl | 5731 | not determined | peer-reviewed |
| P-16-hovde-raynor2007-voltage-wire-feed-fume | Hovde, Raynor. Effects of voltage and wire feed speed on weld fume characteristics. J Occup Environ Hyg 4:903-912 | 2007 | https://stacks.cdc.gov/view/cdc/188533/cdc_188533_DS1.pdf | curl | 6705 | not determined | peer-reviewed |
| P-17-usbm-ri9105-mcilwain1987-smaw-electrode-fumes | McIlwain, Neumeier. Fumes from shielded metal arc welding electrodes. US Bureau of Mines RI 9105 (OCR scan, damaged in places) | 1987 | https://stacks.cdc.gov/view/cdc/10510/cdc_10510_DS1.pdf | curl | 9128 | not determined | government |
| P-18-usbm-ri8793-mcilwain1983-welding-fume-generation | McIlwain, Neumeier. The generation, collection, and analysis of welding fumes. US Bureau of Mines RI 8793 (OCR scan) | 1983 | https://stacks.cdc.gov/view/cdc/10737/cdc_10737_DS1.pdf | curl | 5525 | not determined | government |
| P-19-richman2011-mn-vs-primary-particle-size | Richman, Livi, Geyh. A scanning transmission electron microscopy method for determination of manganese composition in welding fume as a function of primary particle size. J Aerosol Sci 42 | 2011 | https://stacks.cdc.gov/view/cdc/216742/cdc_216742_DS1.pdf | curl | 8153 | not determined | peer-reviewed |
| P-20-breskey-thesis-ultrafine-welding-fume-shape | Breskey. Ultrafine and nano-size welding fume exposure assessment: size, shape and chemical characterization. Doctoral thesis, University of Illinois at Chicago | 2011 | https://stacks.cdc.gov/view/cdc/214195/cdc_214195_DS1.pdf | curl | 56191 | not determined | thesis |
| P-22-antonini1998-how-welding-fumes-affect-welder | Antonini et al. How welding fumes affect the welder. Welding Journal | 1998 | https://stacks.cdc.gov/view/cdc/198181/cdc_198181_DS1.pdf | curl | 3807 | not determined | practitioner/trade journal |
| P-23-zimmer2002-influence-of-metallurgy | Zimmer. The influence of metallurgy on the formation of welding aerosols. J Environ Monit 4 | 2002 | https://stacks.cdc.gov/view/cdc/199207/cdc_199207_DS1.pdf | curl | 3993 | not determined | peer-reviewed |
| P-24-wang2017-plasma-cutting-stainless-fume | Wang, Hoang, Floyd, Regens. Characterization of particulate fume and oxides emission from stainless steel plasma cutting. Ann Work Expo Health 61:311-320 | 2017 | https://stacks.cdc.gov/view/cdc/210289/cdc_210289_DS1.pdf | curl | 6079 | not determined | peer-reviewed |
| P-25-antonini2003-health-effects-of-welding | Antonini. Health effects of welding. Crit Rev Toxicol 33:61-103 | 2003 | https://stacks.cdc.gov/view/cdc/196846/cdc_196846_DS1.pdf | curl | 28801 | not determined | peer-reviewed (review) |
| P-26-park2014-spark-discharge-simulated-fume | Park et al. Physicochemical characterization of simulated welding fume from a spark discharge system. Aerosol Sci Technol (author manuscript) | 2014 | https://stacks.cdc.gov/view/cdc/41975/cdc_41975_DS1.pdf | curl | 6293 | not determined | peer-reviewed |
| P-27-sriram2015-modifying-process-parameters | Sriram et al. Modifying welding process parameters can reduce the neurotoxic potential of manganese-containing welding fumes. Toxicology (author manuscript) | 2015 | https://stacks.cdc.gov/view/cdc/37132/cdc_37132_DS1.pdf | curl | 11071 | not determined | peer-reviewed |
| P-28-cena2015-field-nano-fraction | Cena, Chisholm, Keane, Chen. A field study on the respiratory deposition of the nano-sized fraction of mild and stainless steel welding fume metals. J Occup Environ Hyg (author manuscript) | 2015 | https://stacks.cdc.gov/view/cdc/37459/cdc_37459_DS1.pdf | curl | 5638 | not determined | peer-reviewed |
| P-29-niosh1975-criteria-zinc-oxide | NIOSH. Criteria for a Recommended Standard: Occupational Exposure to Zinc Oxide (OCR scan) | 1975 | https://stacks.cdc.gov/view/cdc/19347/cdc_19347_DS1.pdf | curl | 20494 | not determined | government |
| P-30-mff-review | Metal fume fever: a review of the literature and cases. J La State Med Soc 161 | 2009 | https://stacks.cdc.gov/view/cdc/187899/cdc_187899_DS1.pdf | curl | 2456 | not determined | peer-reviewed (review; saved, not quoted) |
| P-31-antonini2006-robotic-welding-fume-generator | Antonini et al. Design, construction, and characterization of a novel robotic welding fume generator and inhalation exposure system for laboratory animals. J Occup Environ Hyg 3:194-203 | 2006 | https://stacks.cdc.gov/view/cdc/190709/cdc_190709_DS1.pdf | curl | 6643 | not determined | peer-reviewed |
| P-32-jenkins-mendez-eagar2005-electrode-temperature-vapor-fume | Jenkins, Mendez, Eagar. Effect of arc welding electrode temperature on vapor and fume composition. Trends in Welding Research conference paper | 2005 | https://sites.ualberta.ca/~pmendez/Publications/Papers/2005_TWR_fumes.pdf | curl | 3502 | not determined | conference paper (author-hosted) |
| P-33-heile-hill1975-particulate-fume-generation | Heile, Hill. Particulate fume generation in arc welding processes. Welding Journal 54(7):201s-210s (scan with text layer) | 1975 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_1975_07_s201.pdf | curl (publisher's open storage) | 9350 | not determined | peer-reviewed |
| P-34-tandon1984-fume-generation-melting-rates-smaw | Tandon et al. Fume generation and melting rates of shielded metal arc welding electrodes. Welding Journal 63(8):263s (saved, not quoted) | 1984 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_1984_08_s263.pdf | curl | 2985 | not determined | peer-reviewed |
| P-35-jenkins-eagar2005-chemical-analysis-fume-particles | Jenkins, Eagar. Chemical analysis of welding fume particles. Welding Journal 84(6):87s | 2005 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_2005_06_s87.pdf | curl | 6123 | not determined | peer-reviewed |
| P-36-jenkins-pierce-eagar2005-particle-size-gmaw-fcaw | Jenkins, Pierce, Eagar. Particle size distribution of gas metal and flux cored arc welding fumes. Welding Journal 84(10):156s | 2005 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_2005_10_s156.pdf | curl | 5851 | not determined | peer-reviewed |
| P-37-sowards2008-smaw-fume-part1-size-distribution | Sowards, Lippold, Dickinson, Ramirez. Characterization of welding fume from SMAW electrodes, Part I. Welding Journal 87(4):106s | 2008 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_2008_04_s106.pdf | curl | 5487 | not determined | peer-reviewed |
| P-38-sowards2010-smaw-fume-part2-chemistry | Sowards, Ramirez, Dickinson, Lippold. Characterization of welding fume from SMAW electrodes, Part II. Welding Journal 89(4):82s | 2010 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/wj-2010-04-s082.pdf | curl | 7713 | not determined | peer-reviewed |
| P-39-gonser2010-high-mn-fume | Gonser, Lippold, Dickinson, Sowards, Ramirez. Characterization of welding fume generated by high-Mn consumables. Welding Journal 89(2):25s | 2010 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/wj-2010-02-s025.pdf | curl | 6516 | not determined | peer-reviewed |
| P-40-kobayashi1983-chemical-composition-fumes | Kobayashi, Maki, Hashimoto, Suga. Investigations on chemical composition of welding fumes. Welding Journal 62(7):190s | 1983 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_1983_07_s190.pdf | curl | 4944 | not determined | peer-reviewed |
| P-41-castner1995-gmaw-fume-pulsed-current | Castner. Gas metal arc welding fume generation using pulsed current. Welding Journal 74(2):59s | 1995 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_1995_02_s59.pdf | curl | 9438 | not determined | peer-reviewed |
| P-42-castner1996-fgr-stainless-nickel-aluminum | Castner. Fume generation rates for stainless steel, nickel and aluminum alloys. Welding Journal 75(12):393s | 1996 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_1996_12_s393.pdf | curl | 6923 | not determined | peer-reviewed |
| P-43-quimby-ulrich1999-fume-formation-rates-gmaw | Quimby, Ulrich. Fume formation rates in gas metal arc welding. Welding Journal 78(4):142s | 1999 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_1999_04_s142.pdf | curl | 6555 | not determined | peer-reviewed |
| P-44-redding2002-fume-model-gmaw | Redding. Fume model for gas metal arc welding. Welding Journal 81(6):95s | 2002 | https://s3.us-east-1.amazonaws.com/WJ-www.aws.org/supplement/WJ_2002_06_s95.pdf | curl | 7538 | not determined | peer-reviewed |
| P-45-hewett1995-size-density-surface-area | Hewett. The particle size distribution, density, and specific surface area of welding fumes from SMAW and GMAW mild and stainless steel consumables. Am Ind Hyg Assoc J 56:128-135 | 1995 | https://stacks.cdc.gov/view/cdc/205755/cdc_205755_DS1.pdf | curl | 6422 | not determined | peer-reviewed |
| P-46-hewett1995-lung-deposition | Hewett. Estimation of regional pulmonary deposition and exposure for fumes from SMAW and GMAW mild and stainless steel consumables. Am Ind Hyg Assoc J 56 | 1995 | https://stacks.cdc.gov/view/cdc/204650/cdc_204650_DS1.pdf | curl | 5831 | not determined | peer-reviewed |
| P-47-gonser-hogan2011-fume-formation-characterization | Gonser, Hogan. Arc welding health effects, fume formation mechanisms, and characterization methods. In: Arc Welding, InTech | 2011 | https://cdn.intechopen.com/pdfs/25071.pdf | curl | 8611 | not determined (open-access publisher) | book chapter (review) |
| P-48-antonini2014-health-effects-welding-chapter | Antonini. Health effects associated with welding. Comprehensive Materials Processing vol. 8 (author's copy) | 2014 | https://stacks.cdc.gov/view/cdc/200216/cdc_200216_DS1.pdf | curl | 18601 | "Provided for non-commercial research and educational use only" | book chapter (review) |
| P-49-iarc118-welding-exposure-data | IARC Monographs vol. 118, Welding: section 1 Exposure Data | 2018 | https://publications.iarc.who.int/download/mono118-C01.pdf | curl (follows the site's own redirect) | 22291 | not determined | government/international agency |
| P-50-nsrp0587-fcaw-emission-factors | NSRP 0587. Emission factors for flux core rod used in gas shielded processes (saved, not quoted) | 2000 | https://www.sdapcd.org/content/dam/sdapcd/documents/permits/emissions-calculation/welding/NSRP-0587-Emission-Factors.pdf | curl | 6556 | not determined | government-sponsored report |
| P-51-ctc-emission-factors-shipbuilding-electrodes | Concurrent Technologies Corp. Developing emission factors for electrodes commonly used for shipbuilding (saved, not quoted) | n.d. | https://www.sdapcd.org/content/dam/sdapcd/documents/permits/emissions-calculation/welding/CTC-Developing-EFs-for-Electrodes-Commonly-used-for-Shipbuilding.pdf | curl | 20184 | not determined | government-sponsored report |
| P-52-sailabaht2018-art-welding-fume | Sailabaht, Wang, Cherrie. Extension of the Advanced REACH Tool (ART) to include welding fume exposure. Int J Environ Res Public Health 15 (saved, not quoted) | 2018 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC6211129/fullTextXML | curl | 8725 | CC BY 4.0 (licence URL in XML) | peer-reviewed |
| P-53-yang2018-mass-size-metals-pipeline | Yang, Lin, Young, Chang. Mass-size distribution and concentration of metals from personal exposure to arc welding fume in pipeline construction. Ind Health 56 (saved, not quoted) | 2018 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC6066430/fullTextXML | curl | 5225 | CC BY-NC-ND 4.0 (licence URL in XML) | peer-reviewed |
| P-54-krabbe2022-zn-cu-welding-fume | Krabbe et al. Welding fume instillation in isolated perfused mouse lungs: effects of zinc- and copper-containing welding fumes. Int J Mol Sci 23 | 2022 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC9408907/fullTextXML | curl | 5233 | CC BY 4.0 (licence URL in XML) | peer-reviewed |
| P-55-adamiec2025-hybrid-laser-arc-fume-morphology | Adamiec et al. Morphology of fumes from hybrid laser-arc welding of X5CrNi18-10 stainless steel. Materials 18 (saved, not quoted) | 2025 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC12735081/fullTextXML | curl | 5660 | CC BY 4.0 (licence URL in XML) | peer-reviewed |
| P-56-noskov2020-ufp-laser-additive | Noskov et al. Characterization of ultrafine particles emitted during laser-based additive manufacturing of metal parts. Sci Rep 10 (saved, not quoted) | 2020 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC7710759/fullTextXML | curl | 6803 | CC BY 4.0 (licence URL in XML) | peer-reviewed |
| P-57-keane2010-mn-species-gmaw-ss | Keane, Stone, Chen. Welding fumes from stainless steel gas metal arc processes contain multiple manganese chemical species. J Environ Monit 12:1133-1140 | 2010 | https://stacks.cdc.gov/view/cdc/188115/cdc_188115_DS1.pdf | curl | 6023 | not determined | peer-reviewed |
| P-59-heathcote-fumes-silver-brazing-alloys | Heathcote (Johnson Matthey Research Centre). Fumes produced during brazing with silver brazing alloys. Reprinted from Health and Safety at Work, November 1981 | 1981 | https://vrfwizard.com/wp-content/uploads/2018/02/Fumes-Produced-during-Brazed.pdf | curl (third-party copy of a manufacturer reprint) | 5695 | not determined | manufacturer |
| P-60-neg-decos2002-tin-inorganic-compounds | Nordic Expert Group and Dutch Expert Committee on Occupational Standards. 130. Tin and inorganic tin compounds. Arbete och Hälsa 2002:10 | 2002 | https://www.inchem.org/documents/kemi/kemi/ah2002_10.pdf | curl | 20049 | not determined | government (criteria document) |
| P-61-dergipark-tin-review | Clinical case report and short review on stannosis in a tinner (Turkish journal, English text) | 2020s | https://dergipark.org.tr/en/download/article-file/3824699 | curl | 2286 | not determined | peer-reviewed (case report) |

Saved and read but not quoted in the findings above (kept because they are full texts on the topic that a later pass may mine): P-02, P-05, P-10, P-16, P-17, P-19, P-22, P-26, P-27, P-30, P-34, P-50, P-51, P-52, P-53, P-55, P-56. IDs P-21 and P-58 were not used. Total raw size of this thread's files is about 76 MB; the largest are P-20 (14.9 MB), P-17 (7.7 MB) and P-18 (7.3 MB).

## Excluded - full text not retrieved

- Jenkins NT. Chemistry of airborne particles from metallurgical processing. PhD thesis, MIT, 2003. https://dspace.mit.edu/bitstream/1721.1/17033/2/54496815-MIT.pdf . Route tried: curl returned a "Human Verification" page from the repository; not pursued further and no archive snapshot of the blocked URL was fetched. Its three derived journal papers were saved instead (P-32, P-35, P-36). UNVERIFIED LEAD: search-engine summary says it reports cascade-impactor composition by size for GMAW and FCAW fume.
- EPA AP-42 section 12.19 reference documents 7 to 18 (American Welding Society "Fumes and Gases in the Welding Environment" 1979, "Characterization of Arc Welding Fume" 1983, "The Welding Environment" 1973, and others), https://gaftp.epa.gov/ap42/ch12/s19/reference/ . Route tried: files ref_07 to ref_10 downloaded; all are scans with no text layer (36 to 128 words extracted), so they do not count and were deleted; ref_11 to ref_18 not fetched for the same reason. UNVERIFIED LEAD: these hold the chamber data behind the AP-42 factors, including brazing and thermal-cutting chapters.
- US shipyard welding emission reports on DTIC (ADA455525, ADA446586, ADA446312). https://apps.dtic.mil/sti/pdfs/ADA455525.pdf . Route tried: curl returned HTTP 403; not retried another way. Two related reports from another host were saved (P-50, P-51). UNVERIFIED LEAD: shipyard welding and cutting emission factor development for the National Shipbuilding Research Program.
- Newton GJ, Hoover MD, Barr EB, Wong BA, Ritter PD. Collection and characterization of aerosols from metal cutting techniques typically used in decommissioning nuclear facilities. Am Ind Hyg Assoc J 48:922-932, 1987. OSTI record 5472979 has no full text. Its numbers enter above only as relayed by P-13. UNVERIFIED LEAD: primary source for oxy-acetylene, plasma and arc cut-rod aerosol size and production rate.
- "Dismantling of evaporators by laser cutting: measurement of secondary emissions", conference paper 2006, OSTI/ETDE record 20995530: record only, no full text link. UNVERIFIED LEAD: laser-cutting aerosol mode near 0.45 µm (search-engine summary).
- Dennis JH et al. A model for prediction of fume formation rate in gas metal arc welding. Ann Occup Hyg 45, 2001: not attempted beyond a search hit on a third-party PDF aggregator (typeset.io), which was not used. UNVERIFIED LEAD: the "Dennis Model" discussed in P-44.
- Gonser and Hogan chapter copy at core.ac.uk returned a "Just a moment" challenge page; the publisher's own PDF was saved instead (P-47).
- Europe PMC full-text XML for NIH/CDC author manuscripts that are not in the open-access subset (PMC4993166, PMC4690206) returned HTTP 500; the same papers were saved from CDC Stacks (P-01, P-03).

## Looked for, not found

- Tin in welding, brazing or cutting fume from tin bronze, tin brass, tinplate, terne plate, babbitt, pewter or CuSn brazing wire. Routes: keyword search for tin/Sn/SnO2/stannic/stannous/stannosis across all 59 saved texts of this thread (hits only in P-12 limits table, P-48 hazard table, P-59, P-60, P-61 and reference lists); one extended web search on tin bronze/tin brass/babbitt/pewter/tinplate fume measurements (returned safety data sheets and reviews only); CDC Stacks site search via web search for brazing, soldering and galvanized fume. Nothing with a measured tin value in welding-type fume except the thermite-welding row in P-60.
- A fume generation rate (mass per time) for torch brazing, oxy-fuel welding, oxy-fuel cutting, laser cutting and air-carbon-arc gouging. Routes: OSTI API searches (five query strings on cutting aerosols and filter loading), web search restricted to stacks.cdc.gov, osti.gov and hse.gov.uk, the NIOSH criteria document text. Found: plasma cutting only (P-13, P-24), and one relayed oxy-acetylene concentration.
- Fractal dimension, effective density or dynamic shape factor of welding-fume agglomerates. Routes: keyword search of all saved texts ("fractal dimension", "effective density", "Df"); Europe PMC title and author searches. Not found as numbers.
- Deliquescence or measured hygroscopic growth factors for welding fume beyond the one relayed MMAD pair in P-46; stickiness of collected fume.
- Enrichment factors for zinc, lead, cadmium or tin in arc fume relative to the consumable or coating.
- HSE (UK) research reports and IFA/BGIA reports on fume emission rates: one web search restricted to hse.gov.uk with osti.gov and stacks.cdc.gov returned no HSE fume-rate report; not pursued further within this thread's budget.
- Europe PMC searches (title and author queries for Brand, Berlinger, Oprya, Stabile, Buonanno welding-fume size papers) returned no open full text for those specific papers.

## Permission-system denials

None. No action in this thread was denied by the permission system. Two hosts refused plain curl (MIT DSpace human-verification page; DTIC HTTP 403) and one aggregator returned a challenge page (core.ac.uk); none was retried with any other client.

## Checker summary

`Tin fume in hot metal processes/welding_fume_formation.md: 167 quotes, 167 verified, 0 failed`

Page numbers stated in the QUOTE tags were also machine-checked against the `===== PAGE n =====` markers of the saved texts; where a quote with an elision spans two pages the tag gives the page of its first or last piece.

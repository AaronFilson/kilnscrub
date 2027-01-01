# Zinc fixation and release by hot solids: sorbents, refractories, ash and clay (thread Z)

Scope: what hot solids do to zinc vapor and zinc compounds, and how chlorine, sulfur and alkali change it. Evidence is from waste and biomass combustion, coal gasification gas cleaning, fly-ash and dust treatment, zinc retorts, blast furnaces, cement kilns and refractory tests. Nothing here was measured on a potter's kiln.

Reading notes:
- Source IDs are the file stems in `sources/text/`. IDs Z-05, Z-25 and Z-26 are unused (dropped duplicates or sources judged out of scope and deleted).
- R-05, R-14 and S-37 are earlier-round texts in `Tin fume in hot metal processes/sources/text`. The checker command printed in PROTOCOL.md rule 8 lists three folders and not that one, so I ran the checker with that folder added as a fourth argument (checker unmodified). Without it those six quotes report "NO SOURCE TEXT FILE".
- Z-18 and Z-19 are Internet Archive OCR texts of 1903 and 1922 books. The OCR prints decimal points as hyphens in Z-18 ("21-47%" is 21.47%) and has letter errors; quotes are copied as the OCR prints them.
- Z-06 and Z-07 extract with many word spaces lost; the quotes are typed with normal spacing (the checker ignores whitespace).
- PROVENANCE WARNING for the coordinator: B-23 (Liu, Chen, Huang, Sci. Rep. 5:17270, 2015), which the condensed report cites for copper release with NaCl, was retracted by its authors in 2017. The notice is saved as Z-03. B-23 should not be used.

## Decision numbers

Sorbent capture of zinc vapor

- CLAIM: In an 18 kW laboratory down-fired combustor burning zinc-doped distillate oil, kaolinite powder injected above the zinc dewpoint reactively captured 30% of the zinc without sulfur and 40% with sulfur present.
  QUOTE [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.48]: "Sorbent was added above the dewpoint of the zinc vapor.  Using the method of aerosol fractionation (Gale and Wendt, 2002), 30% of the Zn was reactively captured by the sorbent in the absence of sulfur and 40% was captured with sulfur present."
- CLAIM: In that combustor test the kaolinite (Burgess 80) feed was 1 gram per minute, injected at the centerline 1 meter below the furnace top, just after the flame.
  QUOTE [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.20]: "gram per minute of sorbent Burgess 80 (B80) was injected at the centerline, 1 meter below from the top of the furnace, which was immediately after the post flame."
- CLAIM: The zinc level aimed for in the flue gas of that combustor test was 100 ppm, and the predicted zinc dewpoint was 1350K (equilibrium calculation by the authors).
  QUOTE [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.20]: "The desired Zn and/or S concentrations of each element in the flue gas were 100 ppm."
  QUOTE [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.21]: "temperature was above the predicted dewpoint of 1350K, as determined from chemical equilibrium [13]."
- CALC: dewpoint in Celsius = 1350 - 273 = 1077 °C ; input from the QUOTE line directly above
- CLAIM: In a laboratory fixed bed at 750 ºC in synthetic coal-gasification gas (reducing), kaolinite held at most 1.5 mg of zinc per g at 19 % efficiency without HCl (Mixture I) and 1 mg per g at 18 % with HCl (Mixture II); columns read as MRC then E for each mixture.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.5]: "Table 3. Maximum retention capacities (MRC, mg g-1) and efficiencies (E, %) in kaolinite Mixture I Mixture II Mixture III Element T (ºC) MRC E MRC E MRC E [...] Zn 750 1.5 19 1 18"
- CLAIM: In the same fixed-bed test limestone held at most 0.5 mg of zinc per g at 2 % efficiency without HCl and 0.2 mg per g at 3 % with HCl.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.6]: "Table 4. Maximum retention capacities (MRC,mg g-1) and efficiencies (E,%) in limestone Mixture I Mixture II Mixture III Element T (ºC) MRC E MRC E MRC E [...] Zn 750 0.5 2 0.2 3"
- CLAIM: In the same fixed-bed test fluidized-bed coal fly ash held at most 16 mg of zinc per g at 21 % efficiency without HCl and 3 mg per g at 11 % with HCl.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.7]: "Mixture I Mixture II Mixture III Element T (ºC) MRC E MRC E MRC E 550 16 100 — — 17 73 As [...] Zn 750 16 21 3 11"
- CLAIM: In the same fixed-bed test activated alumina held at most 14 mg of zinc per g at 77 % efficiency without HCl and 52 mg per g at 78 % with HCl, the highest of the sorbents tested.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.7]: "Table 6. Maximum retention capacities (MRC, mg g-1) and efficiencies (E,%)  in alumina Mixture I Mixture II Mixture III Element T (ºC) MRC E MRC E MRC E [...] Zn 750 14 77 52 78"
- CALC: alumina capacity as mass fraction = 52 mg / 1000 mg = 0.052 = 5.2 % of sorbent mass ; input from the QUOTE line directly above

What the kiln's own clay refractory takes up

- CLAIM: Fireclay zinc-distillation retorts discarded after use contained 6% Zn or more, and from 6 to 15% in Kansas and Missouri practice (1903 text, OCR).
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.540-541]: "Such old retorts will be found upon analysis to contain 6% Zn or more."
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.541]: "In Kansas and Missouri they contain usually from 6 to 15%."
- CALC: zinc held per kg of fired clay at the 6% assay = 0.06 x 1000 g = 60 g ; input from the QUOTE line directly above
- CLAIM: One old retort assayed 19-34% Zn (19.34%), having weighed 103 lb. new and gained 22-9 lb. (22.9 lb) in service (1903 text, OCR).
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.541]: "In 1894 an old retort at the same works showed 19-34% Zn; its weight when new was 103 lb., and it gained 22-9 lb."
- CALC: weight gain of that retort = 22.9 / 103 = 0.222 = 22 % of its new weight ; inputs from the QUOTE line directly above
- CLAIM: A retort in use for eight days already assayed 13-5% Zn (13.5%), one used 20 days 12-75% Zn and one used 135 days 15-15% Zn, so most of the uptake is early (1903 text, OCR).
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.543]: "A retort that had been in use for eight days weighed 163 lb. and assayed 13-5% Zn. Another one, used for 20 days, weighed 171-25 lb. and assayed 12-75% Zn. Still another, used for 135 days, weighed 176-6 lb. and assayed 15-15% Zn."

Where zinc stays solid and where it flies

- CLAIM: Equilibrium calculations for waste-ash systems without chlorine or sulfur give gaseous zinc above 400◦C at air ratio 0.8 (reducing), release only above about 1000◦C under oxidizing conditions, and solid ZnO stable to about 1180◦C.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.40]: "At λ = 0.8, elemental Zn 0(g) is formed at temperatures > 400◦C. At oxidizing conditions, Zn 0(g) is released over ca. 1000◦C; solid ZnO is stable up to ca. 1180◦C."
- CLAIM: With enough chlorine present the same calculations give zinc volatilization from 200◦C as ZnCl2, whatever the air ratio.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.46]: "As long as enough Cl is present, the air ratio has no influence on the volatilization temperature of Zn: Without S, Zn volatilization starts from 200◦C with ZnCl2 being the most important compound (also in solid state)."
- CLAIM: On a 0.5 MW pilot waste grate, radio-tracer zinc evaporated up to 100% where temperature was high and conditions reducing, and only 50% in the wet, oxidising run, because zinc oxide formed and stopped further evaporation (OCR text).
  QUOTE [Z-10-biollaz-beckmann-bottom-ash-grate-zinc-evaporation p.10]: "and can reach up to 100% evaporation. For the run yielding only 50% evaporation of the radio tracer (wet, oxidising) we expect the following:"
  QUOTE [Z-10-biollaz-beckmann-bottom-ash-grate-zinc-evaporation p.10]: "More and more zinc oxide is produced which is not volatile and therefore a further zinc evaporation is stopped."
- CLAIM: Municipal-waste fly ash holding 14.48% chloride, heated in the laboratory, lost less than 26% of its zinc up to 800 °C, 54% at 900 °C and 90% at 1100 °C.
  QUOTE [B-24-materials-2025-flyash-volat sec. 3.3 Heavy Metal Volatilization]: "It was stable until 800 °C with less than 26% of volatilization but increased sharply to 54% at 900 °C and to 90% at 1100 °C."
  QUOTE [B-24-materials-2025-flyash-volat sec. 3.3 Heavy Metal Volatilization]: "For the fly ash in this research, the chloride content via XRF analysis was 14.48%."
- CLAIM: Sewage sludge ash pelletized with CaCl2 (150 g Cl per kilogram of ash) lost 95% of its Zn after 25 min at 1050◦C in a laboratory rotary reactor, more than 50% of it within the 2 min heat-up.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.5]: "Treating a pelletized mixture of sewage sludge ash and CaCl2 (150 g Cl added per kilogram of ash) in a laboratory-scale rotary reactor, at 1050◦C, more than 99% of Cd, approximately 97% of Cu, 95% of Pb, and 95% of Zn can be removed after 25 min. More than 50% of these heavy metals are already volatilized during the heat-up period (i. e. after 2 min when heating from ambient temperature)."

What the zinc becomes in the cooling gas

- CLAIM: At a waste-to-energy plant, zinc in fine (<1 μm) in-flight fly ash was almost wholly potassium zinc chlorides, zinc in coarse particles was aluminate, ferrite and silicates, and about 50% of the zinc was in the fine fraction.
  QUOTE [Z-06-gorjatsova-2026-zn-speciation-inflight-fly-ash p.2]: "Fine particles were dominated by Cl, K, and Na with Zn almost exclusively present as potassium zinc chlorides. Coarse particles were heterogeneous, with Zn occurring in stable forms such as aluminate, ferrite, and silicates (e.g., gehlenite)."
  QUOTE [Z-06-gorjatsova-2026-zn-speciation-inflight-fly-ash p.2]: "Although coarse particles constitute the major mass of the FA, about 50% of the Zn was found in the fine fraction."
- CLAIM: A 1 : 1 molar ZnCl2-KCl salt mixture melts at 240°C (stated by a molten-salt corrosion study as the property of its test salt).
  QUOTE [Z-22-pmc4158463-zncl2-kcl-molten-salt-corrosion sec. 2 Experimental]: "Dried chloride salts were first weighted in desired 1 : 1 mole ratio (240°C melting point)"
- CLAIM: Equilibrium condensation temperatures evaluated for waste-incinerator flue gas put zinc above 500 – 700 oC, leaving only Hg, Cd and Pb in the gas below about 400 oC.
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.35]: "that most of the trace elements (including As, Zn, Cu) have relative high condensation temperatures (> 500 – 700 oC), and only Hg, Cd and Pb may be expected to be still in the gas phase at temperatures below ~400 oC."

Alkali undoes the aluminate

- CLAIM: Dense sintered zinc aluminate exposed to sodium carbonate vapor at 1371◦C for 24 h (ASTM C987-10 vapor attack test) decomposed at its surface to a porous ZnO layer 332 ± 24 µm thick, with NaAlO2.
  QUOTE [Z-24-osti3364711-alkali-vapor-corrosion-spinel-gahnite p.1]: "was studied, according to ASTM C987-10, at 1371◦C for 24 h using sodium carbonate (Na2 CO3 )."
  QUOTE [Z-24-osti3364711-alkali-vapor-corrosion-spinel-gahnite p.13]: "In contrast, ZnAl2 O4 formed a porous ZnO layer (332 ± 24 µm thick) beneath a semicontinuous dense ZnO layer (16 ± 6 µm"

Wood firing

- CLAIM: At one wood-chip heating plant, paired ash samples averaged 110 mg/kg zinc in bottom ash against 3787 mg/kg in cyclone ash (columns: bottom-ash mean, standard deviation, cyclone-ash mean, standard deviation).
  QUOTE [Z-14-sustainability-2021-wood-ashes-grate-fired-heavy-metals p.12]: "Parameter Unit Bottom Ash Cyclone Ash Mean * Standard Deviation Mean * Standard Deviation [...] Zinc mg/kg d.b. 110 25.4 3787 788.1"

## 1. Sorbent capture of zinc vapor at high temperature

### Takeaway
Two tests exist in the saved texts, and they disagree with the lead and cadmium picture: kaolinite captured only 30 to 40% of zinc when injected into an oxidizing flame gas above the dewpoint, and in a reducing fixed bed at 750 ºC kaolinite and limestone were poor (1.5 and 0.5 mg/g) while high-surface alumina was good (14 mg/g, 52 mg/g with HCl, about 77% efficiency, product stable to heat and water). No test of bauxite, silica, zeolite, metakaolin or lime on zinc under oxidizing kiln-like gas was found.

### Cited Findings

Oxidizing combustion gas, injected kaolinite (laboratory combustor)

- CLAIM: The zinc aerosol in that combustor was generated by burning distillate oil doped with zinc naphthenate (and thiophene for sulfur) in a nominally 18kW down-fired furnace.
  QUOTE [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.20]: "(nominally) 18kW downfired furnace, this time firing doped distillate oil and modified as shown on Fig. 6.  1.89 liters per hour of doped distilled fuel oil were introduced into top of the furnace."
- FIGURE-READ [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.20 Fig.6]: gas temperature at the sorbent injection port (about 1.07 m furnace distance) about 1500 K, reading uncertainty ±20 K; gas cooled to about 1120 K at 4.7 m, the last point; axes "Temperature, K" and "Furnace distance, m".
  QUOTE [Z-21-wendt-2003-osti822024-final-report-sludge-coal p.20]: "Figure 6: Average flue gas temperature profile of the nominally 18kW downflow"
- CLAIM: The authors read the 1/dp trend of zinc content on the larger particles as reaction of zinc on the kaolinite surface or in its pores, not physical condensation.
  QUOTE [Z-20-wendt-2002-osti803843-sludge-coal-zinc-kaolinite p.12]: "suggest external surface or pore diffusion controlled reaction of the Zn on the kaolinite (in contrast to film diffusion controlled physical condensation)."
- CLAIM: Without sorbent, the authors' equilibrium calculation gave ZnO particles without sulfur and ZnSO4 with sulfur, and the size distribution had one nucleation mode between 0.1 µm and 1µm.
  QUOTE [Z-20-wendt-2002-osti803843-sludge-coal-zinc-kaolinite p.11]: "Equilibrium calculations suggest that the particles collected would consist of ZnO without sulfur present, and of ZnSO4 with sulfur present."
  QUOTE [Z-20-wendt-2002-osti803843-sludge-coal-zinc-kaolinite p.11]: "There is one nucleation mode between 0.1 µm and 1µm, indicating that vaporization has"
- CLAIM: The report's conclusion is that kaolinite injected downstream of the flame but above the zinc dewpoint sequesters the zinc as a new species.
  QUOTE [Z-20-wendt-2002-osti803843-sludge-coal-zinc-kaolinite p.13]: "Injection of a kaolinite sorbent downstream of the flame, but above the Zn dewpoint, can sequester the Zn, and react it to form a new species"

Reducing gas, fixed bed at 750 ºC (laboratory; coal gasification gas cleaning)

- CLAIM: The fixed-bed gas was 58% CO, 3% CO2, 19% H2 and 4% H2O in nitrogen, with 0.05% of HCl added in Mixture II, at 0.5 l min-1.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.3]: "containing 58% CO, 3% CO2, 19% H2 and 4% H2O, balanced with N2 were employed. Mixture I only contained gases. Mixture II also had 0.05% of HCl"
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.3]: "in vapour phase at a flow rate of 0.5 l min-1."
- CLAIM: The bed was 1 g of sorbent mixed with 3 g of sand, 2.5 cm in diameter and 1.1 cm in height.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.3]: "The sorbent bed, 2.5 cm in diameter and 1.1 cm in height, was prepared by mixing 1 g of sorbent with 3 g of sand."
- CLAIM: The alumina was the only high-surface sorbent: 118 m2 g-1 as received, 82.5 m2 g-1 after conditioning at 900ºC.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.4]: "The original alumina had a surface area of 118 m2 g-1 which decreased to 82.5 m2 g-1 after thermal treatment at 900ºC before the solids were used as sorbents."
- CLAIM: Zinc held by the alumina with HCl in the gas (about 50 mg per g at 750ºC) stayed on the sorbent when reheated in zinc-free gas and did not dissolve in the water test.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.7]: "In the gas atmosphere containing HCl, alumina retained about 50 mg of zinc per g of sorbent at 750ºC, with an efficiency close to 70%. Arsenic, selenium and cadmium were eliminated during post-retention heating while the zinc retained was thermally stable. Moreover, only Zn, did not dissolve during the water solubility tests."
- CLAIM: The authors explain kaolinite's poor showing in this gas by the absence of the oxidant its capture reactions need.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.5]: "However, as these species require an oxidant atmosphere, these reactions do not occur in a gasification atmosphere."
- CLAIM: The authors rank fly ash second to alumina for zinc, and alumina with HCl best.
  QUOTE [Z-01-diaz-somoano-2006-gnest-sorbents p.8]: "cadmium, and may be considered as the second most efficient for retaining zinc. Nevertheless, the best sorbent for zinc was alumina in a gas atmosphere containing HCl."

Fluidized sand bed and coarse ash as unplanned sorbents (pilot and full-scale biomass combustion)

- CLAIM: In circulating fluidized-bed combustion of forest residue and willow, zinc was enriched in the bottom ash, less than 3 % was in fine fly ash, and the authors attribute this to reaction of volatile zinc with the quartz sand bed or its ash coating.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.22]: "Zn was clearly enriched in the bottom ash with both fuels. The enrichment was presumably due to a reaction of volatile Zn with the quartz sand particles or the ash layer on the surface of the sand particles. Less than 3 % of Zn was found in the fine fly ash particles upstream of the convective pass."
- CLAIM: X-ray absorption analysis of that fly ash found zinc as a thin ZnO layer on particles, which the authors take as vapor that reacted with or adsorbed on coarse fly ash.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.23]: "findings that Zn was found as a thin layer on the fly ash particles confirms that zinc volatilised during combustion and ended up in the coarse fly ash fraction by a surface reaction or adsorption of the gas phase zinc compounds forming a thin ZnO layer on the fly ash particles."
- CLAIM: In a cement kiln system, vaporized substances condense largely on the counterflowing raw meal and fine dust (review statement).
  QUOTE [Z-16-achternbosch-2003-fzka6923-heavy-metals-cement p.163]: "The substances existing in the gas phase condense largely as a function of temperature on the counterflowing raw meal particles and the fine dust."
- CLAIM: In a blast furnace the amount of zinc condensed is described as directly proportional to the surface of the material it meets.
  QUOTE [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.3]: "Generally, the amount of condensed zinc is directly proportional to the material surface."

Zinc metal vapor on hot metal surfaces (vacuum, national-laboratory tests; analogue for zinc metal vapor only)

- CLAIM: Under high vacuum with zinc vaporized at 350°C, zinc deposited loosely at low surface temperature, alloyed with copper and bronze in an intermediate range, and did not deposit above 500°C.
  QUOTE [Z-28-srnl-2012-osti1054281-copper-bronze-zinc-capture p.6]: "At an intermediate temperature range (350‐450°C), the deposit formed an alloy with both copper and bronze materials.  At higher temperatures (> 500°C) the zinc did not deposit on the surfaces likely due to its high vapor pressure."
- CLAIM: The same report's conclusions give the brass-forming window as between 200°C and 335°C; the two ranges in the report differ (the summary may quote heater set points).
  QUOTE [Z-28-srnl-2012-osti1054281-copper-bronze-zinc-capture p.20]: "There is a relatively small temperature range between 200°C and 335°C in which zinc vapors are captured and converted via a diffusion mechanism to brass."
- CLAIM: A 20µm sintered stainless filter heated to between 120 and 200°C was judged an effective physical trap for zinc metal vapor in that vacuum system.
  QUOTE [Z-27-srnl-2011-osti1026832-summary-zinc65-contamination-control p.3]: "it is determined that a 20µm filter heated to between 120 and 200°C will act as an effective physical trap for zinc vapors."

### Inferences
- The two real sorbent tests bracket a kiln poorly: one is reducing at 750 ºC with zinc as metal vapor, the other oxidizing at about 1500 K falling to 1120 K with zinc at 100 ppm. Neither has chloride at salt-kiln levels, and neither reports residence time or a sorbent-to-zinc ratio.
- Kaolinite is weaker for zinc than the earlier rounds found for lead and cadmium: 30 to 40% in the flame-gas test, 1.5 mg/g in the reducing bed. Surface area looks more important than chemistry: the alumina that worked had 82.5 m2 g-1, every other sorbent 4.9 to 11.9 m2 g-1 (Z-01 Table 1).
- HCl helped alumina (14 to 52 mg/g) and hurt fly ash (16 to 3 mg/g) in reducing gas. This is opposite in sign to the lead and cadmium finding for kaolinite, and is one laboratory's result.
- Sulfur in the gas raised kaolinite capture from 30% to 40% in the oxidizing test; no mechanism is given.

### Gaps
- No capacity or efficiency for bauxite, silica, zeolite, metakaolin, lime or clay grog on zinc in oxidizing gas at any temperature. No effect of water vapor. No residence time. No zinc test with chloride in oxidizing gas.
- The dedicated zinc paper of the Z-01 group (Energy and Fuels 19, 442-446, 2005) was not retrievable; Z-01 is the group's own summary of it.

## 2. Partitioning of zinc in combustion; what it condenses to; deposits

### Takeaway
Zinc leaves the solid as metal vapor where the bed is hot and reducing, or as chloride at low temperature when chlorine is available; under oxidizing, chlorine-poor conditions it stays as ZnO to about 1170 to 1180 °C (equilibrium). In real waste furnaces between about one third and 54% of the zinc reaches the fly ash. Zinc that condensed from vapor is found as potassium zinc chloride on submicron particles; zinc on coarse particles is aluminate, ferrite and silicate carried over from the bed. Mixed zinc and potassium chlorides are molten near 240 °C.

### Cited Findings

Fraction volatilized, full scale and pilot

- CLAIM: One full-scale municipal waste incinerator balance relayed by a thesis found 54% of the zinc in the feed volatilized and recovered from the flue gas, the rest in bottom ash.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.18]: "Morf et al. [9] reported that 90% of Cd, 6% of Cu, 54% of Pb, and 54% of Zn contained in the waste feed were volatilized and found in the flue gas; the rest remained in the bottom ash."
- CLAIM: A survey of Japanese municipal incinerators found about two-thirds of the zinc in bottom ash, and explains it by zinc already being oxide in the waste, which limits conversion to ZnCl2.
  QUOTE [R-05-jung-2004-metal-distribution-msw-residues p.3]: "About two-third of Pb and Zn was found in bottom ash despite their high volatility."
  QUOTE [R-05-jung-2004-metal-distribution-msw-residues p.12]: "However, the conversion into ZnCl2 is limited since a substantial amount of the zinc is already present in the waste in the oxide form. Eventually, the bulk of the zinc remained in the bottom ash."
- CLAIM: In a laboratory fixed bed burning waste fractions, zinc was released to the gas to a significant extent above 750 oC.
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.32]: "K, Na, Zn and Pb were all released to a significant extent to the gas phase above 750 oC, under the conditions prevailing in the fixed bed."
- CLAIM: At a full-scale waste incinerator the six major elements of the aerosol by weight included zinc.
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.30]: "In all experiments the six major elements in the aerosols by weight were Cl, Na, K, S, Zn and Pb."
- CLAIM: Entrained-flow combustion of sewage sludge at 1100 °C with KCl added evaporated 55% of the zinc.
  QUOTE [E-30-pmc12199034-sludge-kcl Abstract]: "combined with the addition of KCl evaporated 51% of Cu, 55% of Zn,"
- CLAIM: The same study's equilibrium calculation found that KCl raised the temperature needed for zinc evaporation, and the bottom ash of the KCl-dosed sludge showed lower zinc evaporation.
  QUOTE [E-30-pmc12199034-sludge-kcl sec. 3 Results and Discussion]: "According to TEC, KCl in tSS+ increased the temperature required for Zn evaporation. In the bottom ash from PSSC of tSS+, Zn evaporation was lower, aligning with TEC."

Equilibrium statements on atmosphere, chlorine, sulfur and potassium

- CLAIM: For wood fuels in oxidising furnace gas, zinc is predicted solid as ZnO up to 1,170°C while cadmium and lead are gaseous above 700 and 600°C.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.23]: "gas phase (> 700 and 600°C) in the main part of the furnace, while Zn is predicted to be solid as ZnO up to 1,170°C."
- CLAIM: Under the reducing conditions inside fuel particles and below the secondary air, the same calculations put zinc volatilisation at 600 to 700 °C.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.23]: "Zn and Cu volatilise from 600 to 700 and 950 to 1050°C, respectively."
- CLAIM: With chlorine present, gaseous elemental zinc appears above 600◦C at air ratio 0.8 and above 1100◦C at air ratio 1.2 (equilibrium).
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.46]: "Depending on the air ratio, elemental gaseous Zn 0 is formed at temperatures over 600◦C (λ = 0.8) or 1100◦C (λ = 1.2)."
- CLAIM: Small amounts of sulfur give solid zinc sulfide (reducing) or sulfate (oxidizing), and more sulfur immobilizes zinc only at lower temperatures and very low chlorine (equilibrium).
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.46]: "Minor amounts of S lead to the formation of solid Zn sulfide (λ = 0.8) and sulfate (λ = 1.2)."
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.46]: "Higher S concentrations will only lead to the immobilization of Zn at lower temperatures and at very low Cl concentrations."
- CLAIM: With potassium present at a potassium ratio below 1 and oxidizing conditions, zinc is held as solid K2ZnCl4 below 400◦C, which is 200◦C higher than without potassium, and evaporates as ZnCl2 and KZnCl3 above that (equilibrium).
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.56]: "At λ = 1.2 and γ < 1, Zn volatilizes at temperatures above 400◦C (i. e. 200◦C more, as if no K was present). Below that temperature, Zn is bound in solid K2ZnCl4. Zn evaporates as ZnCl2 and KZnCl3; at > 1100◦C also Zn 0 is formed."
- CLAIM: The boiling point of ZnCl2 is given as 732◦C.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.30]: "Volatile heavy metal compounds, mainly chlorides, are formed (e. g. boiling point of ZnCl2: 732◦C [52])."

Form of the zinc after cooling (waste-to-energy plants)

- CLAIM: Potassium zinc chloride K2ZnCl4 was 41–64 % of the zinc in grate-boiler fly ash and 19 % in fluidized-bed fly ash.
  QUOTE [Z-07-rissler-2024-zn-speciation-mswi-fly-ash-xas p.2]: "potassium zinc chloride salts (K2ZnCl4) emerged as the predominant form in GB fly ash representing 41–64 % of the zinc content, while less for FB fly ash (19 %)."
- CLAIM: The authors infer that zinc ferrite and zinc aluminate in fly ash are not condensation products but bed fragments carried in the gas.
  QUOTE [Z-07-rissler-2024-zn-speciation-mswi-fly-ash-xas p.8]: "Given that neither ZnFe2O4 nor ZnAl2O4 in the fly ash are products of condensation processes, it is inferred that these particles likely originate as fragments transported from the incineration bed entrained in the flue gas."
- CLAIM: Zinc in coarse in-flight particles was fitted as zinc in amorphous gehlenite (25-40%), zinc aluminate (15-23%) and zinc on ferrihydrite (12-41%).
  QUOTE [Z-06-gorjatsova-2026-zn-speciation-inflight-fly-ash p.9]: "(25-40%), Zn-aluminate (ZnAl2O4) (15-23%), and zinc adsorbed/incorporated into ferrihydrite (Zn_Fhy) (12-41%)."
- CLAIM: Boiler deposits taken where the gas cools from about 800 to 500 °C resembled the coarse particles, while deposits at about 200 °C also carried zinc chlorides.
  QUOTE [Z-06-gorjatsova-2026-zn-speciation-inflight-fly-ash p.4]: "where the flue gas cools from ∼800 to ∼500 °C, and BoAb further down the boiler at ∼200 °C."
  QUOTE [Z-06-gorjatsova-2026-zn-speciation-inflight-fly-ash p.11]: "the coarse-mode particles, while BoAb (collected further downstream, where the flue gas was ∼200 °C) showed characteristics of both particle modes."
- CLAIM: K2ZnCl4 is hygroscopic and hydroxylates to Zn5(OH)8Cl2⋅H2O on exposure to humid air.
  QUOTE [Z-07-rissler-2024-zn-speciation-mswi-fly-ash-xas p.9]: "K2ZnCl4 is a hygroscopic salt that easily takes up water vapor from the air."
- CLAIM: Across 12 ash samples from three plants the commonest zinc compounds were aluminate, ferrite, silicate and oxide, with chloride and basic carbonate.
  QUOTE [Z-08-rissler-2020-cu-zn-forms-mswi-ash-xanes p.2]: "The most commonly occurring Zn compounds were the aluminate, ferrite, silicate, and oxide along with chloride, basic carbonate (hydrozincite), and occasionally metallic forms, probably alloyed with Cu in brass."
- CLAIM: In matter re-condensed from heated fly ash and chloride mixtures zinc is found as Na2ZnCl4 · 3 H2O and K2ZnCl4, although in the ash it was hydrozincite, willemite and gahnite (review statement in a thesis).
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.28]: "willemite Zn2SiO4, and gahnite ZnAl2O4 [91], is found as Na2ZnCl4 · 3 H2O and K2ZnCl4 in re-condensed matter [89]."

Blast furnace (the cleanest industrial zinc vapor cycle)

- CLAIM: Reduced zinc evaporates at once and returns with the gas to the cooler upper furnace.
  QUOTE [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.2]: "The reduced zinc immediately evaporates and returns with the gas to the upper parts of the furnace, where the temperature is lower."
- CLAIM: Operators remove zinc by keeping the furnace centre above 400 °C so that it leaves with the top gas as fine ZnO particles, which the gas cleaning retains almost completely (EU reference document).
  QUOTE [S-37-eu-iron-steel-bref-2012 p.320]: "that the temperature in the centre of the furnace is kept above 400 °C. The zinc is then more likely to be removed with the top gas as fine ZnO particles, which are almost completely retained in the BF gas treatment"

### Inferences
- Atmosphere is the main switch. In an oxidizing kiln without chloride the equilibrium texts keep zinc as solid ZnO to about 1170 to 1180 °C; a reducing bed releases it from 400 to 700 °C.
- Chloride moves the release to a few hundred degrees and changes the product from ZnO fume to alkali zinc chloride on submicron particles, a salt that melts near 240 °C when mixed 1 : 1 with KCl and takes up water from air. That is a sticky, corrosive, hygroscopic deposit, unlike ZnO.
- Potassium and sulfur push the other way in the calculations (K2ZnCl4 solid to 400◦C, sulfate at low temperature), and E-30's measurement with KCl agrees in sign.

### Gaps
- No measured dew point of ZnCl2 or of zinc in a flue; all condensation temperatures above are equilibrium calculations.
- The Åbo Akademi theses on zinc and lead chloride deposits and corrosion (the main body of work on low-melting zinc chloride mixtures in boilers) could not be retrieved; Z-22's one line is the only melting point saved.

## 3. Thermal treatment of fly ash and furnace dust

### Takeaway
Without added chloride, zinc in chloride-bearing waste fly ash is mostly held below 800 °C and mostly lost by 1100 °C. With CaCl2 or MgCl2, 80 to 95% leaves within 25 to 60 minutes at 1000 to 1050◦C, much of it during heat-up. Removal is limited by the supply of HCl or Cl2 and by zinc locked in silicate and aluminate. One of the two studies the earlier rounds relied on (B-23) has been retracted.

### Cited Findings

- CLAIM: The authors of B-23 retracted it, stating they cannot guarantee its results; among the reasons given are mixed hydrous and anhydrous chlorinating agents and treatment times of 3 h, 4 h, and 5 h.
  QUOTE [Z-03-pmc5238387-retraction-notice-b23 retraction notice]: "The authors cannot guarantee the accuracy of the results and conclusions in this Article and wish to retract it."
- CLAIM: The retraction notice itself states that crystallization water from hydrous chlorides becomes water vapour that may react with volatile metal chlorides to form more stable oxides.
  QUOTE [Z-03-pmc5238387-retraction-notice-b23 retraction notice]: "the crystallization water will become water vapour which may react with volatile metal chlorides and form higher stable oxides, which affects the distribution of heavy metals."
- CLAIM: Municipal waste fly ash given 230 g Cl per kilogram as CaCl2 released 80% of its Zn after 45 min at 1050◦C, less than sewage sludge ash under the same procedure.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.5]: "even when using 230 g Cl per kilogram of ash, at 1050◦C after 45 min approximately 95% of Cd, 60% Cu, 97% Pb, and 80% Zn can be released."
- CLAIM: Unpelletized municipal fly ash with CaCl2 (150 g Cl per kilogram) lost up to 80% of its Zn after 60 min at 1000◦C; pelletized, 60% after 45 min.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.6]: "of ash) and a treatment temperature of 1000◦C, up to 80% of Cu and Zn are volatilized after 60 min. If pelletized before treating thermally, 25% of Cu and 60% of Zn can be removed after 45 min."
- CLAIM: The thesis gives a competing fixation reaction in which adsorbed zinc chloride reacts with silica and water vapor to zinc silicate and HCl, and solid-state formation of the aluminate.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.30]: "ZnCl2 + SiO2 + H2O −→ ZnSiO3 + 2 HCl. (2.5)"
- CLAIM: By the thesis's calculations zinc aluminate resists HCl but can be chlorinated by Cl2.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.74]: "ZnAl2O4 is only stable in HCl but can react with Cl2."
- CLAIM: The thesis concludes zinc can be removed as long as Cl2 or HCl are available.
  QUOTE [Z-02-nowak-2012-tuwien-thesis-ash-chlorination p.75]: "Zinc: According to the calculations, it is possible to remove Zn as long as Cl2 or HCl are available."
- CLAIM: Chloride volatilization of zinc from electric arc furnace dust with CaCl2 had an activation energy of 123 ± 27 kJ/mol, and 84 ± 4 kJ/mol once the dust's carbon was burned out (non-isothermal laboratory kinetics).
  QUOTE [Z-17-iwase-okumura-2021-isij-eaf-dust-cacl2 p.1]: "The activation energy in the dust–CaCl2 reaction system was 123 ± 27 kJ/mol; when the dust was decarburized, the activation energy was reduced to 84 ± 4 kJ/mol."
- CLAIM: Ash with unburned carbon creates its own reducing zone on heating, and because zinc metal is far more volatile than its oxide this raises zinc vaporisation.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.13]: "Due to the fact that metallic Zn  and Cd are significantly more volatile than their respective oxides, the vaporisation of these metals is enhanced by the reactions with Ccomb."

### Inferences
- A salt or soda charge supplies exactly what these ash treatments add on purpose. A zinc glaze or zinc-bearing kiln deposit exposed to salt vapor at 1000 to 1100 °C should be expected to give up most of its accessible zinc as chloride within the time of a salting, but no source measured this in a kiln.
- The retraction notice and reaction 2.5 point the same way: water vapor converts zinc chloride back to oxide or silicate on a silica surface. A wet combustion gas therefore works against chloride transport of zinc, by an amount no saved text quantifies.

### Gaps
- No percent-volatilized curve for electric arc furnace dust with NaCl, PVC or HCl was retrieved in full text; Z-17 gives kinetics, not yields.
- The Jakob, Stucki and Struis papers (1995 to 1997), which measured ZnCl2 evaporation against hydrolysis on silica and alumina, are paywalled and not saved.

## 4. Zinc and refractories or kiln furniture

### Takeaway
Fireclay exposed to zinc vapor in a reducing retort soaked up zinc quickly, to 6 to 20% of its weight, mostly in the first week, as blue zinc aluminate spinel inside and a zinc silicate glaze outside. Dense bodies absorbed less than porous ones. In blast furnaces zinc condenses in lining pores as ZnO and cracks the lining. Zinc aluminate, once formed, is stable to heat but sodium vapor decomposes it back to ZnO. Nothing was found on silicon carbide shelves, cordierite or insulating firebrick.

### Cited Findings

Zinc retorts (fireclay at about 1200 to 1400 °C in zinc vapor and CO; 1903 and 1922 texts, OCR)

- CLAIM: The uptake is described as zinc combining with the clay as zinc aluminate, an artificial spinel, which colors old retorts deep purplish blue.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.540]: "with which it combines as a zinc aluminate: i.e., an artificial zinc spinel."
- CLAIM: A series of old retorts at one works ran from 21-47% ZnO (21.47%), dark blue, down to 6-10% (6.10%), nearly white.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.541]: "the following results : 2147% ; 18-09% ; 15-72% ; 10-72% ; 6-10% ; the first was dark blue; the last was nearly white."
- CLAIM: Absorption takes place chiefly during the first week of a retort's use.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.543]: "The absorption of zinc by the retorts takes place chiefly during the first week of their use, during which period the new retort produces comparatively little spelter."
- CLAIM: At one works the zinc held in discarded retorts came to 0-63% (0.63%) of the spelter output, and at an American works 1-12% (1.12%) of the zinc in the ore.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.541]: "would mean a loss of approximately 50-4 metric tons of zinc by absorption or 0-63% on the output of 8000 tons of spelter."
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.541]: "loses 1-12% ftf the zinc in the ore distilled by absorption in the retorts, which assay 8% Zn when thrown away"
- CLAIM: Penetration depends on the number and depth of cracks and on the thickness and fluidity of the glaze that forms on the retort.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Absorption by Retorts, printed p.543]: "The degree of penetrability of zinc vapor into the walls of the retorts depends upon the nature and number of the cracks which form in them and the thickness and fluidity of the glaze which forms on them."
- CLAIM: Denser, hydraulically pressed retorts lost less zinc by absorption and penetration.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. retort manufacture by hydraulic pressure]: "density reducing the loss of zinc by absorption and penetration"
  QUOTE [Z-19-hofman-1922-metallurgy-zinc-cadmium-ia-djvu sec. comparison of methods of making retorts]: "contains the least water and shows the greatest density; it is strong and can have thin walls, absorbs little zinc"
- CLAIM: Old retort material is a grog changed through by absorbed zinc vapor into zinc spinel and tridymite.
  QUOTE [Z-18-ingalls-1903-metallurgy-zinc-cadmium-ia-djvu sec. Old Material]: "of the zinc vapor absorbed in it, which with the alumina forms zinc spinel and tridymite."
- CLAIM: Analysis of the altered part of an old retort found bluish zinc spinel of Zn 42.60 and Al2O3 55-61 per cent (figures as the OCR prints them).
  QUOTE [Z-19-hofman-1922-metallurgy-zinc-cadmium-ia-djvu sec. 31 Zinc Aluminate, printed p.44]: "the altered part of an old retort bluish zinc spinel of the composition Zn 42.60, FeO 0.12, AI2O3 55-61 per cent."
- CLAIM: The outer part of the retort was glazed with a zinc silicate of ZnO 56.11 and SiO2 42.7 per cent.
  QUOTE [Z-19-hofman-1922-metallurgy-zinc-cadmium-ia-djvu sec. 117 Old Retorts and Condensers, printed p.223]: "the outer part of the retort was glazed with zinc silicate of the composition: ZnO 56.11, Fe203 0.81, Si02 42.7 per cent"
- CLAIM: One authority cited by the 1922 text held that the blue spinel zone, once formed, strengthens the retort and cuts further absorption to a minimum.
  QUOTE [Z-19-hofman-1922-metallurgy-zinc-cadmium-ia-djvu sec. 117 Old Retorts and Condensers, printed p.223]: "Steger who holds that it gives additional strength and reduces the absorption of zinc to a minimum."
- CLAIM: Besides absorbing zinc the retorts pass zinc vapor through pores and cracks into the firing chamber.
  QUOTE [Z-19-hofman-1922-metallurgy-zinc-cadmium-ia-djvu printed p.208]: "The retorts absorb Zn and slag ZnO; they allow zinc vapor to pass through the pores and cracks into the combustion chamber."

Blast furnace linings

- CLAIM: Zinc accumulates in the colder parts of the furnace and often penetrates the lining; the deposits were mainly well-crystallized zinc oxide.
  QUOTE [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.3]: "accumulate in the colder parts of the blast furnace and often penetrates into the lining."
  QUOTE [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.3]: "The deposits contained mainly zinc oxide found in well-developed crystals."
- FIGURE-READ [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.3 Fig.2]: zinc content of lining samples by furnace height, bars read as about 8, 12, 50, 30, 22, 24, 46, 43, 16 and 4 % from the 1 m label downward at about 3 m steps to about 28 m; reading uncertainty ±2 %; axes "Content of zinc / %" and "Height / m". The text does not say whether the samples were brick or accretion on the brick.
  QUOTE [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.3]: "Figure 2 Content of zinc in the blast furnace lining"
- CLAIM: Oxidation of zinc to ZnO inside carbon brick pores was calculated to expand the volume by 56.94%, which the authors give as the main cause of brick erosion.
  QUOTE [Z-12-deng-2020-isij-zinc-carbon-brick-blast-furnace p.1]: "thermodynamic behavior of zinc was analyzed and the volume expansion rate (56.94%) was calculated when Zn oxidizes into ZnO."
- CLAIM: Lining deposits that break off are reduced again lower in the furnace and the zinc re-enters the cycle; part of the oxidized zinc vapour condenses on the walls of the upper furnace.
  QUOTE [Z-13-besta-2013-metalurgija-zinc-cycle-blast-furnace p.3]: "In the case when they break off, the reduction of zinc will take place in the lower parts of the blast furnace again, and, after evaporation, zinc returns to the continuous cycle. The research has shown that part of oxidized zinc vapour condenses on the walls in the upper parts of the blast furnace."

Formation and stability of zinc aluminate in alumina refractories

- CLAIM: In alumina castables containing ZnO, zinc aluminate was identified mainly above 800 °C and all the ZnO had been consumed after firing at 1200 °C (5 h firings).
  QUOTE [Z-09-scielo-matres-znal2o4-alumina-castables sec. 4 Conclusions]: "On the other hand, ZnAl2O4 generation was mainly identified above 800 °C, which favored an earlier sintering of the samples."
  QUOTE [Z-09-scielo-matres-znal2o4-alumina-castables sec. 3 Results and Discussion]: "All ZnO was consumed for ZnAl2O4 formation when firing the samples at 1200 °C (Figure 3)."
- CLAIM: Single-phase zinc aluminate aggregate was made from industrial ZnO and reactive alumina by firing at 1050℃ and then 1700℃.
  QUOTE [Z-23-mandal-2022-osti1883903-znal2o4-aggregates-sintering p.1]: "Al2O3 by two-stage firing at 1050℃ and 1700℃ resulting in 0% open porosity."
- CLAIM: The same paper gives the zinc pressure over ZnO as 9x10-4 Pa at 1000℃ and notes that sublimation is faster in hydrogen or carbon monoxide.
  QUOTE [Z-23-mandal-2022-osti1883903-znal2o4-aggregates-sintering p.17]: "(pZn 9x10-4 Pa at 1000℃) as compared to Al2O3 (pAl 4x10-13 Pa) and MgO (pMg 4x10-18 Pa).[20] The sublimation rate of ZnO is even higher in an atmosphere containing hydrogen or carbon monoxide"
- CLAIM: In the sodium vapor test the corrosion products of zinc aluminate were ZnO and NaAlO2, and zinc aluminate was the least resistant of the three spinels tested.
  QUOTE [Z-24-osti3364711-alkali-vapor-corrosion-spinel-gahnite p.1]: "MgO in MgAl2 O4 , ZnO in ZnAl2 O4 , Mg0.77 Zn0.23 O, and NaAlO2 were detected as the corrosion products"
  QUOTE [Z-24-osti3364711-alkali-vapor-corrosion-spinel-gahnite p.1]: "The corrosion resistance increased in the following order: Mg0.5 Zn0.5 Al2 O4 > MgAl2 O4 > ZnAl2 O4 ."

### Inferences
- A fireclay kiln lining, shelves and unglazed ware are themselves a zinc sink of real size under reduction: at the retort figure of 6% Zn, each kilogram of exposed porous clay can hold about 60 g. The retort is an extreme case (near-pure zinc vapor, weeks at temperature), so a kiln lining would load far more slowly, but the direction and the product (aluminate inside, silicate glaze outside) transfer.
- Most uptake is early and a dense or glazed surface slows it. A lining therefore stops being a sink as it saturates or glazes over, and cannot be counted on as a steady capture stage.
- Zinc held as aluminate in a lining is not re-released by heat alone (Z-01's reheating test, section 1), but soda or salt vapor can turn it back into free ZnO at the surface, which reduction could then re-volatilize. A kiln used for both zinc glazes and soda firing could move stored zinc this way; no source observed it.
- Zinc oxidizing inside pores swells and cracks the host. This is a reason not to use a porous refractory bed as a deliberate zinc trap downstream of a reducing kiln unless it is treated as a consumable.

### Gaps
- No data on silicon carbide, cordierite, mullite kiln furniture or insulating firebrick with zinc vapor or ZnO. The Russian refractory papers reporting mullite attack by ZnO at 900 °C, and the Waelz kiln and "zinc and refractories" wear studies, are paywalled.
- No measured rate of zinc uptake by a refractory per unit area and time.
- No source on zinc in a galvanizing kettle furnace lining or a brass furnace lining.

## 5. Solid-state fixation of zinc in fired ceramic bodies

### Takeaway
The saved texts establish the phases (zinc aluminate from about 800 °C, complete by 1200 °C in an alumina-rich matrix; zinc bound in clinker silicates in cement kilns) but not the number asked for: no full text gave the percent of zinc retained against volatilized when zinc-bearing waste is fired into brick or tile.

### Cited Findings

- CLAIM: A Japanese brick process described in a US patent fired a mix with 30 to 50 weight percent raw electric arc furnace dust at between 630° and 830° C. and collected volatilized and recondensed heavy metals in a baghouse on the kiln exhaust (patent's account of prior art).
  QUOTE [Z-04-us5278111-eaf-dust-brick Description, background]: "raw EAF dust is added in quantities from 30 to 50 weight percent to a normal clay brick mix, and fired in a tunnel kiln at between 630° and 830° C. in a normal manner. Volatilized and recondensed heavy metals are collected in a baghouse on the kiln exhaust."
- CLAIM: In the patent's own process the dust is calcined first and the off-gas cooled to about 200° C., at or above which the metals are said to condense as particulate that a baghouse captures (patent statement).
  QUOTE [Z-04-us5278111-eaf-dust-brick Description]: "volatilized heavy metals are cooled to about 200° C. At or above this temperature the heavy metals condense in a particulate form that is easily captured in a baghouse."
- CLAIM: In cement clinker, zinc is among the low-volatility elements bound mainly in the main clinker phases, with synthetic incorporation above 1% reported, and is not enriched in the kiln's fly ash (review).
  QUOTE [Z-16-achternbosch-2003-fzka6923-heavy-metals-cement p.85]: "than 1% were reported for barium, cobalt, chromium, copper, nickel, zinc, and vanadium. In fact, these elements are not enriched in fly ash (s. table 15)."
- CLAIM: The same review notes batch-wise discharge with clinker that points to zinc-rich deposits, possibly ZnO, forming in the rotary kiln.
  QUOTE [Z-16-achternbosch-2003-fzka6923-heavy-metals-cement p.85]: "Obviously, zinc and antimony-rich deposits – possibly as ZnO or Ca3(SbO4)2 – contribute substantially to the discharge with clinker and might cause concentration peaks."

### Inferences
- A cement kiln is the strongest industrial case of a hot oxidizing solid stream keeping zinc: lime-silicate solids at 1450 °C with counterflowing feed, and zinc reports to the product, not the dust. It supports the view that in an oxidizing kiln zinc is a solid-phase element. It says nothing about a reducing or chloride-dosed kiln.

### Gaps
- Percent of zinc retained against volatilized on firing zinc-bearing bodies at 900 to 1200 °C; effect of atmosphere and chloride on it; leaching of fired product. The spinel-stabilization literature (University of Hong Kong group) and the Korean dust-clay sintering papers were located but their hosts refused or did not answer.

## 6. Wood firing and zinc in wood ash

### Takeaway
Wood carries enough zinc for it to be the most concentrated heavy metal in the fly ash of wood furnaces. Grate furnaces send it to the fine ash (cyclone ash about 34 times the bottom-ash concentration at one plant); a fluidized sand bed keeps it. No text gives numbers for a wood-fired pottery kiln, for galvanised fasteners or for painted wood.

### Cited Findings

- CLAIM: In grate-fired forest-residue plants the enrichment factor of zinc in electrostatic-precipitator fly ash over the mixed bottom and cyclone ash was above 10.
  QUOTE [Z-15-pmc7175683-grate-fired-biomass-enrichment-factors sec. Results and Discussion]: "A significant enrichment with EFs higher than 10 was found for Cl−, SO4 2−, Cd, Pb and Zn."
- CALC: cyclone-ash to bottom-ash zinc ratio at the wood-chip plant = 3787 / 110 = 34 ; inputs from the Z-14 Table 6 QUOTE in Decision numbers
- CLAIM: In grate-fired biomass plants zinc is depleted in the bottom ash and its concentration rises as fly ash particle size falls; X-ray absorption found it as ZnO or as four-fold oxygen-coordinated zinc such as silicate.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.29]: "The Zn is depleted in the bottom ash, and Zn concentration also increases with decreasing fly ash particle size. XAFS analyses showed that Zn can be present as ZnO or as Zn2+ bound in four-fold co-ordination by oxygen"
- CLAIM: In a fluidized-bed test a relatively large fraction of the zinc stayed in the bed material, with more reaching the filter ash at the highest temperature, which the authors read as volatilisation under reducing conditions in the bed followed by condensation to ZnO.
  QUOTE [Z-11-obernberger-dahl-fractionated-heavy-metal-biomass p.24]: "A relatively large fraction of Zn was retained in the bed material, although a significant enrichment in the filter fly ash compared to the cyclone ash was obtained at the highest temperature."
- CLAIM: A review of wood-furnace data reports that at combustion chamber temperatures between 830 and 920 ◦C zinc accumulates in the fly ashes.
  QUOTE [Z-14-sustainability-2021-wood-ashes-grate-fired-heavy-metals p.13]: "combustion chamber temperatures between 830 and 920 ◦C, Cd, Pb and Zn accumulate"

### Inferences
- A wood-fired kiln has a reducing fuel bed at well above 700 °C, so wood's own zinc should leave the firebox as vapor and arrive at the flue as ZnO or, with the wood's potassium and chlorine, partly as chloride on fine ash. This adds a zinc load that does not depend on the glaze.

### Gaps
- Zinc content of clean or waste wood per kg of fuel was not extracted here (Z-11 and Z-14 hold fuel tables that could be mined); no data on galvanised fasteners or painted wood.

## Sources (new in this thread)

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence statement in source | Type |
|---|---|---|---|---|---|---|---|
| Z-01 | Díaz-Somoano M., López-Antón M.A., Martínez-Tarazona M.R. Trace element removal from hot gasification flue gases using solid sorbents. Global NEST Journal 8(2), 137-145 | 2006 | https://journal.gnest.org/sites/default/files/Journal%20Papers/137-145_SOMOANO_368_8-2.pdf | curl | 4955 | "Copyright© 2006 Global NEST" | peer-reviewed |
| Z-02 | Nowak B. Heavy metal separation from incineration ashes by chlorination and thermal treatment (title as in the repository file name). Doctoral thesis, Vienna University of Technology | 2012 | https://repositum.tuwien.at/bitstream/20.500.12708/11383/2/Nowak%20Benedikt%20-%202012%20-%20Heavy%20metal%20separation%20from%20incineration%20ashes%20by...pdf | curl | 28786 | not determined | thesis |
| Z-03 | Retraction: Heavy metal removal from MSS fly ash by thermal and chlorination treatments. Sci. Rep. 7:40459 (retracts B-23). Complete short document | 2017 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC5238387/fullTextXML | curl | 330 | Creative Commons Attribution 4.0 | peer-reviewed (retraction notice) |
| Z-04 | US Patent 5,278,111, Electric arc furnace dust as raw material for brick (Google Patents page; filed 1992-04-10, published 1994-01-11) | 1994 | https://patents.google.com/patent/US5278111A/en | curl | 10600 | not determined | patent |
| Z-06 | Gorjatšova E., Bergman F., Sigfridsson Clauss K.G.V., Skoglund N., Karlfeldt Fedje K., Rissler J. Zinc speciation in fine and coarse fly ash particles collected in-flight at a waste incinerator. ACS Environ. Au 6, 283-294 | 2026 | https://research.chalmers.se/publication/550608/file/550608_Fulltext.pdf | curl | 7824 | not determined | peer-reviewed |
| Z-07 | Rissler J., Karlfeldt Fedje K., Klementiev K., et al. Zinc speciation in fly ash from MSWI using XAS: novel insights and implications. J. Hazard. Mater. 477, 135203 | 2024 | https://research.chalmers.se/publication/542318/file/542318_Fulltext.pdf | curl | 8808 | "open access article under the CC BY license" | peer-reviewed |
| Z-08 | Rissler J., Klementiev K., Dahl J., Steenari B.-M., Edo M. Identification and quantification of chemical forms of Cu and Zn in MSWI ashes using XANES. Energy Fuels 34, 14505-14514 | 2020 | https://research.chalmers.se/publication/522198/file/522198_Fulltext.pdf | curl | 8643 | not determined | peer-reviewed |
| Z-09 | Fini D.S., de Mauro C.L.C., Bezerra B.P., Luz A.P. Phase transformations and properties evolution of alumina-based refractory castables containing ZnO and SiO2. Materials Research 26 | 2023 | https://scielo.br/j/mr/a/87pPSy3FT9zR7xZwHmZZtSf/?lang=en | curl (journal HTML page) | 8250 | not determined | peer-reviewed |
| Z-10 | Biollaz S., Beckmann M., Davidovic M., Jentsch T. Improvement of bottom ash quality from incineration of municipal solid waste by process integrated measures at grate systems. Proc. INFUB 2000, 5th European Conference on Industrial Furnaces and Boilers, Porto, April 2000 (scanned, OCR errors) | 2000 | https://tu-dresden.de/ing/maschinenwesen/ifvu/evt/ressourcen/dateien/Veroeffentlichungen/Beckmann_90-07/Be-44.pdf | curl | 4658 | not determined | other (conference paper) |
| Z-11 | Obernberger I., Dahl J. Fractionated heavy metal separation and ash utilization in biomass combustion and gasification plants. Technical University Graz; EU JOULE project report (file JOR3950001; project period January 1, 1996 to June 30, 1998) | report date not read in saved text (project ended 1998) | https://cordis.europa.eu/docs/projects/files/JOR/JOR3950001/47698331-6_en.pdf | curl | 19900 | not determined | government (EU project report) |
| Z-12 | Deng Y., Lyu Q., Zhang J., Jiao K. Erosion of carbon brick by zinc in hearth of blast furnace. ISIJ International 60(2), 226-232 | 2020 | https://www.jstage.jst.go.jp/article/isijinternational/60/2/60_ISIJINT-2019-142/_pdf | curl | 4280 | "© 2020 ISIJ" | peer-reviewed |
| Z-13 | Besta P., Janovská K., Samolejová A., Beránková A., Vozňáková I., Hendrych M. The cycle and effect of zinc in the blast-furnace process. Metalurgija 52(2), 197-200 | 2013 | https://hrcak.srce.hr/file/136335 | curl | 2647 | not determined | peer-reviewed |
| Z-14 | Wood ashes from grate-fired heat and power plants: evaluation of nutrient and heavy metal contents. Sustainability 13, 5482 (authors not transcribed) | 2021 | https://mdpi-res.com/d_attachment/sustainability/sustainability-13-05482/article_deploy/sustainability-13-05482.pdf | curl | 10292 | Creative Commons Attribution (CC BY) | peer-reviewed |
| Z-15 | Grate-fired biomass combustion plants using forest residues as fuel: enrichment factors for components in the fly ash. Waste and Biomass Valorization, doi 10.1007/s12649-016-9565-6 (authors not transcribed) | year not read in saved text (Europe PMC lists 2017) | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC7175683/fullTextXML | curl | 3337 | Creative Commons Attribution 4.0 | peer-reviewed |
| Z-16 | Achternbosch M., Bräutigam K.-R., Gleis M., Hartlieb N., Kupsch C., Richers U., Stemmermann P. Heavy metals in cement and concrete resulting from the co-incineration of wastes in cement kilns with regard to the legitimacy of waste utilisation. Forschungszentrum Karlsruhe, FZKA 6923 | 2003 | https://www.itas.kit.edu/pub/v/2003/acua03b.pdf | curl | 63198 | not determined | government (national research centre report) |
| Z-17 | Iwase G., Okumura K. Nonisothermal investigation of reaction kinetics between electric arc furnace dust and calcium chloride under carbon-containing conditions. ISIJ International 61(10) | 2021 | https://www.jstage.jst.go.jp/article/isijinternational/61/10/61_ISIJINT-2021-128/_pdf | curl | 3637 | CC BY-NC-ND 4.0 | peer-reviewed |
| Z-18 | Ingalls W.R. The Metallurgy of Zinc and Cadmium. Internet Archive OCR text of item metallurgyzinca01ingagoog (the text file is the raw file) | 1903 | https://archive.org/download/metallurgyzinca01ingagoog/metallurgyzinca01ingagoog_djvu.txt | curl | 290299 | not determined | other (historic textbook) |
| Z-19 | Hofman H.O. Metallurgy of Zinc and Cadmium. Internet Archive OCR text of item dli.ernet.162546 (the text file is the raw file) | 1922 | https://archive.org/download/dli.ernet.162546/162546-Metallurgy%20Of%20Zinc%20And%20Cadmium_djvu.txt | curl | 113941 | not determined | other (historic textbook) |
| Z-20 | Wendt J.O.L. NOx, fine particle and toxic metal emissions from the combustion of sewage sludge/coal mixtures: a systematic assessment. Quarterly report 7, DOE award DE-FG26-00NT40838 (OSTI 803843) | 2002 | https://www.osti.gov/servlets/purl/803843 | curl | 7181 | not determined | government |
| Z-21 | Wendt J.O.L., Seames W.S., Fernandez A., Witten M.L. Fine particle and toxic metal emissions from the combustion of sewage sludge/coal mixtures: a systematic assessment. Final report (OSTI 822024) | 2003 | https://www.osti.gov/servlets/purl/822024 | curl | 16533 | not determined | government |
| Z-22 | Porcayo-Calderón J. et al. Electrochemical study of Ni20Cr coatings applied by HVOF process in ZnCl2-KCl at high temperatures. J. Anal. Methods Chem., article 503618 | 2014 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC4158463/fullTextXML | curl | 4406 | Creative Commons Attribution 3.0 | peer-reviewed |
| Z-23 | Mandal S., Hemrick J.G., Mahapatra M.K. Zinc aluminate (ZnAl2O4) refractory aggregates: dilatometric sintering studies and thermal expansion coefficient. Accepted manuscript (OSTI 1883903); J. Eur. Ceram. Soc. | 2022 | https://www.osti.gov/servlets/purl/1883903 | curl | 7726 | not determined | peer-reviewed (accepted manuscript) |
| Z-24 | Ramteke R.D., Hemrick J.G., Mahapatra M.K. Alkali vapor corrosion of spinel (MgAl2O4) and gahnite (ZnAl2O4) refractories: a comparative study. J. Am. Ceram. Soc. (OSTI 3364711) | 2026 | https://www.osti.gov/servlets/purl/3364711 | curl | 12912 | "open access article under the terms of the Creative Commons Attribution License" | peer-reviewed |
| Z-27 | Korinko P. Summary report for zinc 65 contamination control. Savannah River National Laboratory, SRNL-STI-2011-00472 (OSTI 1026832) | 2011 | https://www.osti.gov/servlets/purl/1026832 | curl | 2061 | US Government licence statement on title page | government |
| Z-28 | Korinko P.S. Effectiveness of copper and bronze for zinc capture. Savannah River National Laboratory, SRNL-STI-2012-00616 (OSTI 1054281) | 2012 | https://www.osti.gov/servlets/purl/1054281 | curl | 5370 | not determined | government |

Earlier-round sources quoted here by existing ID: B-24, E-30 (Kiln volatile metal capture); R-05, R-14, S-37 (Tin fume in hot metal processes).

Raw files for this thread total 54 MB; the largest is 10.4 MB.

## Excluded - full text not retrieved

- Díaz-Somoano M., Martínez-Tarazona M.R., Retention of zinc compounds in solid sorbents during hot gas cleaning processes, Energy and Fuels 19, 442-446 (2005). Routes: web search for an open copy; only abstract aggregators found. UNVERIFIED LEAD: the dedicated zinc paper behind Z-01.
- Jones F., Characterisation of waste for combustion, with special reference to the role of zinc, Åbo Akademi thesis (2013), https://www.doria.fi/bitstream/10024/93783/2/jones_frida.pdf. Routes: curl (403, bot challenge), WebFetch (403). UNVERIFIED LEAD: sources and forms of zinc in waste fuels.
- Bankiewicz D., Corrosion behaviour of boiler tube materials during combustion of fuels containing Zn and Pb, Åbo Akademi thesis (2012), https://core.ac.uk/download/39946855.pdf and urn.fi. Routes: curl (403). UNVERIFIED LEAD: laboratory corrosion by zinc chloride mixtures at 300 to 400 °C.
- Kinnunen H., The role and corrosivity of lead in recycled wood combustion, Åbo Akademi thesis (2019), doria.fi. Routes: curl (403). UNVERIFIED LEAD: deposit melting temperatures with lead and zinc.
- Jakob A., Stucki S., Kuhn P., Environ. Sci. Technol. 29, 2429-2436 (1995); Jakob, Stucki, Struis, Environ. Sci. Technol. 30, 3275-3283 (1996); Stucki S., Jakob A., Waste Management 17, 231-236 (1997). Routes: web search; EPFL record page (abstract only). UNVERIFIED LEAD: measured ZnCl2 evaporation against hydrolysis and fixation on silica and alumina.
- Cai X. et al., Characterization of zinc vapor condensation in fly ash particles using synchrotron X-ray absorption spectroscopy, J. Zhejiang Univ.-Sci. A 16, 70-80 (2015). Routes: web search; aggregator abstract only. UNVERIFIED LEAD: sulfur to chlorine ratio governs zinc condensation.
- Gregurek D. et al., Zinc and refractories: a nasty relation (2016), and the refractory chapter of PbZn 2020, https://link.springer.com/content/pdf/10.1007/978-3-030-37070-1_2.pdf. Routes: curl twice (503); OneMine listing is paywalled. UNVERIFIED LEAD: post-mortem wear of bricks by zinc oxide.
- Two papers in Refractories (Springer, doi 10.1007/BF01398359 and 10.1007/BF01283064). Routes: search listing only; paywalled. UNVERIFIED LEAD: mullite reacting with zinc oxide at 900 °C.
- HAL document emse-01493380, https://hal-emse.ccsd.cnrs.fr/emse-01493380/document. Routes: curl twice (504 and no response). Content not seen.
- University of Alabama at Birmingham dissertation on gahnite and spinel refractories, https://digitalcommons.library.uab.edu/etd-collection/7399. Routes: curl (403, bot challenge).
- Tang Y., Shih K. and co-workers on zinc aluminate spinel in kaolinite and sludge ceramics, https://hub.hku.hk/bitstream/10722/159449/1/Content.pdf. Routes: curl (403). UNVERIFIED LEAD: aluminate predominates over silicate above 1150 °C; leaching far lower from the aluminate.
- Korean papers on electric arc furnace dust and clay bodies, https://koreascience.kr/article/JAKO200503018247277.pdf and JAKO200617317985410. Routes: curl (no connection, code 000; one attempt timed out). UNVERIFIED LEAD: evaporation of zinc rises with temperature and dust content and falls with clay content.
- Quijorna N. et al., accepted manuscript at Imperial College, https://spiral.imperial.ac.uk/bitstream/10044/1/34355/4/... Routes: curl (404); repository API returned nothing usable.
- White Rose thesis https://etheses.whiterose.ac.uk/24977/1/489069.pdf: 20.85 MB, over the 20 MB limit; deleted unread.
- RSC paper https://pubs.rsc.org/en/content/articlepdf/2026/em/d5em00651a: curl 403.
- Daniel P.L., Paul L.D., Barna J., Fire-side corrosion in refuse-fired boilers (OSTI 6904805): record has no full text. UNVERIFIED LEAD: carbon steel at 260 °C attacked fastest by salt mixtures containing ZnCl2.
- Energiforsk report 2018:494 on boiler corrosion at lower temperatures: downloaded, found to be a 20-page summary mostly in Swedish, deleted and not used.

Downloaded, judged outside this thread's scope and deleted without use: a Chalmers paper on wet zinc recovery from fly ash; two TU Delft papers (gas-cleaning sorbents for sulfur and HCl; zinc reduction from metallurgical wastes); SRNL reports OSTI 1025511 and 1025512 (summarized by Z-27); a University of Utah conference paper; Wendt quarterly report 9 (OSTI 820750, same file as 820423); a second copy of B-24 from Europe PMC.

## Looked for, not found

- A sorbent test on zinc in oxidizing gas at 600 to 1200 °C with bauxite, silica, zeolite, metakaolin, lime or limestone; any zinc sorbent test with water vapor or residence time as a variable; any zinc sorbent test with chloride in oxidizing gas. Searches: web search on zinc vapor with kaolin, ZnCl2 with kaolin or metakaolin or silica or alumina, lime and ZnCl2 in fluidized beds, kaolin additive and zinc in drop-tube furnaces; Europe PMC full-text queries; OSTI queries on zinc with kaolinite and sorbent. Found only Z-01 and Z-20/Z-21. The Lamar University fluidized-bed sorbent reports on OSTI do not include zinc.
- Zinc vapor or zinc oxide attack on silicon carbide, cordierite, mullite kiln furniture or insulating firebrick with numbers. Web searches on kiln furniture, galvanizing kettle furnace linings, Waelz kiln linings and cement kiln linings returned patents, supplier pages and paywalled chapters.
- Percent of zinc retained against volatilized when zinc-bearing waste is fired into brick or tile at 900 to 1200 °C. Web searches (including SciELO and MDPI); Europe PMC title queries returned nothing.
- Any measurement of zinc in a salt, soda or wood-fired pottery kiln, or of zinc from galvanised fasteners or painted wood in a wood fire.
- A measured dew point or deposition temperature for ZnCl2 in a flue; a phase diagram source for ZnCl2 with KCl and NaCl.
- Zinc transfer factors for cement kilns: Z-16 says they were calculated in an Austrian study but prints figures only for lead, mercury and cadmium.
- Whether a refractory releases absorbed zinc again on later firings: only the alkali result (Z-24) and the blast-furnace break-off statement (Z-13).

Denied or refused: no permission prompt and no search-tool policy refusal occurred. Hosts that refused plain curl: doria.fi, core.ac.uk, hub.hku.hk, digitalcommons.library.uab.edu, journals.iucr.org, pubs.rsc.org, www.mdpi.com (the mdpi-res.com file host served the same article). link.springer.com returned 503. No workaround was attempted on any of them.

## What this changes for the kiln design (my reasoning, not sourced fact)

1. A hot kaolin or lime bed is not a design basis for zinc. The only oxidizing-gas test captured 30 to 40% with kaolinite injected at about 1500 K (Z-21 p.48, Fig.6), and in reducing gas kaolinite and limestone held 1.5 and 0.5 mg/g (Z-01 Tables 3 and 4). These are laboratory tests at 100 ppm zinc or with a pure zinc source; a kiln exhaust is cooler at the flue, more dilute and wetter, all of which should lower capture further. This matches the earlier rounds' verdict for tin (hot lime or clay bed not relied on) and is weaker than what they found for lead and cadmium.
2. If a hot sorbent were ever tried, the evidence points to high-surface alumina, not clay: 14 mg/g and 77% in reducing gas, 52 mg/g with HCl, product stable to reheating and to water (Z-01 Table 6, p.7). Transfer is limited: one laboratory, 750 ºC, a bed 1.1 cm deep at 0.5 l/min, reducing gas only. It has not been shown in oxidizing gas, and Z-24 shows sodium vapor destroys the aluminate product at 1371◦C, so it should not be placed where soda or salt vapor reaches it hot.
3. Duty cases. Oxidizing, no chloride: the texts keep zinc as solid ZnO to about 1170 to 1180 °C at equilibrium (Z-11 p.23, Z-02 p.40) and a cement kiln keeps it in the product (Z-16 p.85), so zinc load to the exhaust should be small and the existing verdict (dry barrier filter for general metal fume) stands. Reduction: zinc leaves as metal vapor from 400 to 700 °C at equilibrium and up to 100% from a reducing waste bed (Z-02 p.40, Z-11 p.23, Z-10 p.10); it re-oxidizes to ZnO fume, which is the filterable solid the blast-furnace practice relies on (S-37 p.320). The earlier rounds' sequence (burn out CO hot, cool, filter dry on a precoated medium) fits zinc; the pilot-grate number is from a waste bed with carbon in contact, a ceiling for a glaze. Salt and soda: chloride moves zinc release down to a few hundred degrees and the product to potassium or sodium zinc chloride on submicron particles (Z-02 p.46 and p.28, Z-06 p.2); a 1 : 1 ZnCl2-KCl mixture melts at 240°C (Z-22) and the salt is hygroscopic (Z-07 p.9). A dry filter in this duty would see a sticky, wet-prone salt, which supports the earlier verdict to keep the wet route for salt firing and not put a dry filter first.
4. Where a first cool section is used, expect zinc there. Equilibrium condensation for zinc in flue gas is above 500 to 700 °C (R-14 p.35), and boiler deposits at 800 to 500 °C already hold zinc as silicate and spinel on coarse particles while chlorides appear by 200 °C (Z-06 p.4, p.11). This is waste-boiler evidence with far more ash than a kiln has; in a kiln with little carrier dust more of the zinc should nucleate as fume and pass on to the filter.
5. The kiln is a zinc sink, and a sodium-sensitive one. Under reduction, porous fireclay took up 6 to 20% zinc within days in retort service (Z-18), far harsher than a kiln; but any reduction firing of zinc glazes will load unglazed lining, shelves and furniture with aluminate and silicate, and oxidation of zinc in pores damages the host (Z-12, Z-13). Soda or salt vapor can decompose stored aluminate to ZnO (Z-24). For measurement planning this means zinc found in a salt or soda kiln exhaust may come from earlier firings, and a mass balance on one firing can mislead.
6. Wood firing adds its own zinc, concentrated in the fine ash (Z-14 Table 6, Z-15), so the particulate stage of a wood kiln carries zinc whether or not the glazes do.
7. Still unmeasured and needed: zinc in any studio-kiln exhaust by duty case; the split between ZnO fume and chloride in a salt firing; zinc uptake of shelves and lining per firing.

## Checker

Command run: checkquotes.py on this file with the three text folders named in PROTOCOL.md rule 8 plus "research_notes/Tin fume in hot metal processes/sources/text" as a fourth argument (needed for R-05, R-14 and S-37).

Summary line: zinc_fixation_by_hot_solids.md: 111 quotes, 111 verified, 0 failed (four-folder run; the three-folder run as printed in PROTOCOL.md reports 105 verified, 6 failed, all six "NO SOURCE TEXT FILE" for R-05, R-14 and S-37)

Note: the Figure 6 caption quoted for Z-21 also appears in that report's list of figures on p.5; the figure itself is on p.20.

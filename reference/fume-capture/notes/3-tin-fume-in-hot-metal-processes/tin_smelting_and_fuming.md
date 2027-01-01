# Tin volatilization and tin fume collection in extractive metallurgy, metal recycling and waste incineration (thread R)

Scope of this thread: tin smelting, tin slag and concentrate fuming, tin refining and detinning, and where tin goes (metal, slag, dust) in copper, lead, zinc and electronic-scrap smelting, steelmaking and waste incineration. Everything below was measured or described for those processes, none of it on a ceramic kiln. Source IDs R-01 to R-27 are new and saved under `sources/`; IDs with other prefixes (D-, K-, L-) are sources saved in rounds 1 and 2 that are mined here for facts the earlier reports did not use. Several texts are OCR or flattened tables; quotations reproduce the saved text including its errors ("tm" for tin in R-16, "pet" for pct in R-01 and R-02, "fag/m3)" for µg/m3 in R-21).

## Decision numbers

D1. How fast sulfide fuming strips tin from a stirred slag (laboratory, 1300 °C).
- CLAIM: In laboratory tin slag fuming tests on 400 g of slag held at 1300 °C, gas was bubbled through the melt at 600 cm3/min for 120 min.
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "In each test 400 g of slag was melted in an alumina crucible held in a graphite susceptor inside a silica tube and heating of the susceptor was by means of a high frequency induction furnace; the temperature of the slag was held at 1300° C.± 7° C. in all four tests."
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "In tests 1 and 2 the thermally balanced mixture was passed through the molten slag at a rate of 600 cm3 /min. for a total of 120 mins"
- CLAIM: In those tests the slag started at 10.6% Sn and after 120 min held 1.85 and 1.63% Sn with a sulfur-bearing gas mixture (tests 1 and 2) and 2.73 and 3.24% Sn with pyrite additions under argon (tests 3 and 4) (tin slag fuming, laboratory; table rows read in column order Test 1 to Test 4).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description, Table 1]: "(a) inntial weight 398.3 398.2 395.5 389.8 of Slag at 10.6% Sn, g. [...] (d) % Sn after 120min. 1.85 1.63 2.73 3.24"
- CLAIM: The patent's velocity constants for those four tests are 0.0145, 0.0156, 0.0113 and 0.0099, with the reaction time t in mins, and the weights of tin volatilized were 35.69, 36.41, 31.30 and 29.11 g (tin slag fuming, laboratory; the patent's rate expression is an image that did not extract, and the CALC below shows that the values reproduce as first-order constants per minute).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description, Table 1]: "(f) Sn volatilized, g. 35.69 36.41 31.30 29.11 [...] (k) velocity constant 0.0145 0.0156 0.0113 0.0099"
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "(k) the velocity constant for the reaction calculated from the expression: ##EQU1## in which t is the reaction time in mins."
- CALC: fraction of the tin charge volatilized in 120 min, test 1 = 35.69 / (398.3 x 0.106) = 35.69 / 42.22 = 0.845; test 4 = 29.11 / (389.8 x 0.106) = 29.11 / 41.32 = 0.705 ; inputs from the QUOTE lines directly above
- CALC: check of the velocity constant as a first-order constant, test 1 = ln(10.6 / 1.85) / 120 = 1.746 / 120 = 0.0145 per min ; half-life = 0.693 / 0.0145 = 48 min ; inputs from the QUOTE lines directly above

D2. The same thing at plant scale (Vinto, Bolivia, pyrite fuming furnace, as relayed by the patent from a 1974 trade article).
- CLAIM: At the Vinto smelter's tin fuming furnace, slag charged with 10.5% tin was tapped at 0.2% tin after 390 min of treatment with a pyrite addition of 25% of the slag weight (tin slag fuming, plant data relayed second-hand in a patent).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "tin content of slag charged, 10.5% [...] tin content of slag tapped, 0.2% [...] time of treatment, 390 mins [...] pyrite addition, 25% of slag weight."
- CLAIM: From those plant figures the patent calculates a sulphur utilization of 22% and a velocity constant of 0.0101, close to its laboratory pyrite tests (tin slag fuming, plant).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "From these results are calculated a sulphur utilization of 22% and velocity constant of 0.0101 which is in close agreement with the results obtained in tests 3 and 4."
- CALC: ln(10.5 / 0.2) / 390 = 3.961 / 390 = 0.0102 per min ; half-life = 0.693 / 0.0101 = 69 min ; inputs from the QUOTE lines directly above

D3. Sulfide ("matte") fuming of a whole ore at 1250 °C sends more than nine tenths of the tin to fume.
- CLAIM: In a laboratory matte fuming test on a 600 g charge, with ore added to matte at 1250° C, the volatiles carried 92.8% of the tin, the matte 5.3% and the slag 1.9% (tin ore matte fuming, laboratory; last column of the table is "% Sn Distribution").
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 1]: "Matte 340 56.7 0.15 5.3 Slag 168 28.0 0.11 1.9 Volatiles 92 15.3 * 92.8 Feed 600 100.0 1.6 100.0"
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 1]: "When the temperature of the molten matte reached 1250° C., 300 g. of a pyritic tin ore"
- CLAIM: In a submerged-lance test of the same process on 90 Kg of ore holding 0.93% Sn, the bath was kept above 1300° C, over 95% of the tin was extracted, and the collected fume analysed 45% Sn (tin ore matte fuming, pilot scale).
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 12]: "A large scale test was carried out in which 90 Kg of pyritic tin ore (0.93% Sn) was treated [...] the temperature was maintained above 1300° C. [...] Over 95% of the tin was extracted and slag tin levels were lower than in any previous tests [...] Fume analysed 45% Sn and was contaminated to some extent by ore and slag dust."

D4. Unintended fuming during ordinary reductive slag treatment.
- CLAIM: In submerged-lance (Sirosmelt) reduction of tin smelter slag at 1200 to 1300 °C, 10 to 20% of the tin was fumed as SnO gas with molten slag feed and 20 to 25% with solid slag feed (tin slag reduction in a top submerged lance furnace, plant practice relayed by a review).
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.3]: "The process temperature ranged from 1200 to 1300 ◦C. The tin was fumed during operation, as SnO (gas) was 10 to 20% for molten slag feed and 20 to 25% for solid slag feed."

D5. Temperature and time dependence of sulfide volatilization from a solid charge (no melt).
- CLAIM: In laboratory roasting of a tin-bearing iron concentrate in SO2 plus CO, the tin volatilization ratio rose from 27.0% at 900 °C to 80.6% at 1050 °C and fell to 74.8% at 1100 °C (sulfidation roasting, laboratory).
  QUOTE [L-09-metals-2022-so2-co-tin-removal p.7]: "These resulted in an increased the Sn volatilization ratio from 27.0% to 80.6% with the roasting temperature from 900 ◦C to 1050 ◦C seen in Figure 6a. However, with the roasting temperature further increased to 1100 ◦C, the Sn volatilization ratio decreased to 74.8%."
- CLAIM: In the same study, lengthening the residence time from 20 min to 60 min raised the tin volatilization from 19.9% to 92.1% (sulfidation roasting, laboratory).
  QUOTE [L-09-metals-2022-so2-co-tin-removal p.9]: "With the residence time prolonged from 20 min to 60 min, the Sn volatilization rate increased from 19.9% to 92.1%."

D6. Volatilization from a solid concentrate in an inert gas when sulfides are present.
- CLAIM: A US Bureau of Mines tube-furnace test heated a flotation concentrate holding 1.7 percent Sn to 1,000 °C for 3 h after a 30 min nitrogen purge, with no sulfide added, and extracted 77 pct of the tin into the fume, leaving 23 pct in the boat residue at 0.49 pct Sn (tin concentrate fuming, laboratory; degree sign printed as a detached "0" in the OCR text).
  QUOTE [R-02-usbm-ri9356-coal-creek-tin-1991 p.24]: "contained, in percent, 1.7 Sn, 4.4 Fe, 0.33 Zn"
  QUOTE [R-02-usbm-ri9356-coal-creek-tin-1991 p.24]: "furnace was used to heat the concentrate to 1,000 0 C for 3 h. The one inch diameter reaction chamber was purged with nitrogen for 30 min prior to heating."
  QUOTE [R-02-usbm-ri9356-coal-creek-tin-1991 p.24]: "The fume residue in the boat assayed 0.49 pet Sn, which accounted for only 23 pct of the tin; i.e., 77 pct extraction was achieved without sulfide addition."

D7. Sodium silicate slag with a reductant and sulfate: tin to the gas phase against slag basicity and temperature.
- CLAIM: In laboratory carbothermic smelting of a tin by-product containing Na2SO4, the share of tin that went to the gas phase rose from 4.0% at a Na2O/SiO2 ratio of 0.55 to 13.7% at 0.32 (tin recovery smelting, laboratory, at 1200 °C and 2 h).
  QUOTE [R-20-metals-2021-tin-carbothermic-na2o-sio2-slag p.4]: "The effect of Na2O/SiO2 on the recovery of tin was studied in the range of 0.3–0.7 at 1200 °C and 2 h."
  QUOTE [R-20-metals-2021-tin-carbothermic-na2o-sio2-slag p.5]: "As Na2O/SiO2 decreased, more tin was volatilized and distributed into the gas phase from 4.0% at 0.55 of Na2O/SiO2 to 13.7% at 0.32 of Na2O/SiO2."
- CLAIM: In the same study the share of tin going to gas rose from 5.0% at 1150 °C to 10.5% at 1300 °C at a Na2O/SiO2 ratio of 0.55, and from 8.2% to 18.0% at a ratio of 0.40 (tin recovery smelting, laboratory).
  QUOTE [R-20-metals-2021-tin-carbothermic-na2o-sio2-slag p.7]: "At 0.55 of Na2O/SiO2, the distribution rate of tin into gas phase with temperature increased from 5.0% at 1150 °C to 10.5% at 1300 °C, and at 0.40 of Na2O/SiO2, it increased from 8.2% at 1150 °C to 18.0% at 1300 °C."
- CLAIM: The condensed product of the volatilized tin in that study was tin dioxide, attributed to oxidation of SnO gas during cooling (tin recovery smelting, laboratory).
  QUOTE [R-20-metals-2021-tin-carbothermic-na2o-sio2-slag p.7]: "The condensed phase of volatilized tin was determined to be tin dioxide (SnO2) from the stoichiometric point of view for the composition analyzed by SEM/EDX"

D8. Tin split between metal, slag and fume in a secondary copper smelter (Brixlegg, Austria, plant mass balance relayed by a thesis).
- CLAIM: At the Montanwerke Brixlegg secondary copper smelter the fume took 3% of the tin in the blast furnace, 43% in the converter and 7% in the anode furnace (black copper smelting, plant mass balance; columns are Metal, Slag, Fume).
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.60]: "Blast furnace 70% 27% 3% Converter 8% 49% 43% Anode furnace 28% 65% 7%"

D9. Tin split in electronic-scrap smelting, pilot and plant.
- CLAIM: In pilot tests of an electronic-scrap top submerged lance (ISASMELT) furnace, 19% of the tin went to slag, 57% to metal and 24% to fume (e-scrap smelting to black copper, pilot plant; columns are Slag, Metal, Fume).
  QUOTE [R-18-processes-2023-escrap-isasmelt-black-copper p.11]: "Element Slag Metal Fume Sn 19% 57% 24%"
- CLAIM: In those pilot tests the fine dust held 7.46 wt% Sn against 1.76 wt% in the coarse dust, 0.43 wt% in the slag and 4.58 wt% in the black copper (e-scrap smelting, pilot plant).
  QUOTE [R-18-processes-2023-escrap-isasmelt-black-copper p.11]: "Component Slag Black Copper Coarse Dust Fine Dust Sn (wt%) 0.43 4.58 1.76 7.46"
- CLAIM: In an operating Chinese e-waste smelter with a slag temperature of 1280 ± 50 °C and halogen-bearing feed, 79.1% of the tin entered the crude copper and 19.7% ended up in the dust (e-waste smelting, plant mass balance over a multi-year campaign).
  QUOTE [R-17-metals-2021-ewaste-smelting-balance-china p.7]: "79.1% Sn entered the crude copper phase, and 19.7% of the total ended up in the dust phase."
  QUOTE [R-17-metals-2021-ewaste-smelting-balance-china p.4]: "slag temperature, 1280 ± 50 ◦C; Fe/SiO2 mass ratio in the slag, 0.8–1.4"
- CLAIM: The European reference document of 2001 gives measured ranges of tin in copper-process dusts of 0.1 – 1% for the electrostatic precipitator dust of a concentrate-to-matte smelting furnace, 0.2 – 5% for blast furnace dust, 1 – 20% for scrap converter dust and 0.1 – 4% for matte converter precipitator dust (primary and secondary copper production, plant data collected for the EU; flattened table, columns read by position).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.275]: "The following table shows the measured ranges of metals in dust from a number of copper processes."
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.275]: "Component Concentrate to matte smelting furnace EP dust Blast furnace dust Scrap converter dust Matte converter EP dust [...] Sn% 0.1 – 1 0.2 – 5 1 – 20 0.1 – 4 [...] Table 3.10: Main constituents of dust from copper processes"

D10. What collected tin fume is.
- CLAIM: Fume recovered from direct fuming of low-grade tin concentrates is a 45 to 60 pct Sn concentrate (tin concentrate fuming, industry survey).
  QUOTE [R-01-usbm-ic9086-tin-availability-1986 p.33]: "The recovered fume (tin dust) yields a 45- to 60-pet Sn concentrate."
- CLAIM: A sample of tin smelter flue dust analysed 72.0 percent tin by weight with tungsten 3.0, iron 0.7, zinc 0.4, aluminum 0.2 and calcium 0.1 percent (tin smelter dust, patent example).
  QUOTE [R-24-us4410358-plasma-recovery-tin-smelter-dust Description]: "Analysis of a random sample of the powder revealed a tin content of 72.0 percent by weight. The sample also contained the following percentages of other metals--tungsten (3.0), iron (0.7), zinc (0.4), aluminum (0.2), and calcium (0.1)."
- CLAIM: The same patent states that tin smelter dust may amount to up to about ten percent by weight of the ore feed (tin smelting, inventors' statement).
  QUOTE [R-24-us4410358-plasma-recovery-tin-smelter-dust Description]: "Since the smelter dust may amount to up to about ten percent by weight of the ore feed material, long-term storage or disposal of the large quantities generated presents problems."

D11. Where the fume lands between the furnace and the filter, and incomplete oxidation of sulfide fume.
- CLAIM: After a pilot tin slag reduction and sulfur fuming run in a closed electric furnace, a large quantity of fume was found in the gas cooling pipework immediately next to the furnace and a smaller amount further on and in the baghouse; the fume near the furnace held 44.6 percent tin and 6.9 per cent sulphur, the later pipe and baghouse fume 65 per cent tin and fifteen per cent sulphur (tin slag fuming, pilot scale).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.12]: "A large quantity of fume was found in the pipework immediately adjacent to the furnace and smaller amount in the subsequent pipework and baghouse. The fume near to the furnace contained 44.6 percent tin and 6.9 per cent sulphur. The latter pipe and baghouse fume contained 65 per cent tin and fifteen per cent sulphur."
- CLAIM: In that run the baghouse temperature climbed rapidly to 125°C when furnace gas was first pumped through it, and pumping was stopped to protect the bags (tin slag reduction, pilot).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.12]: "The baghouse temperature rapidly climbed to 125°C and pumping was stopped to prevent burning the bag material."

D12. Gas-handling trains named for tin furnaces.
- CLAIM: A tin producer's patent puts a waste heat boiler and then an electric dust collector (electrostatic precipitator) on the top-blown smelting furnace off-gas (tin smelting, patent; no flows or efficiencies given).
  QUOTE [K-29-us12319980-tin-smelting-system Description]: "the downstream of the top-blown furnace waste heat boiler is connected with the top-blown furnace electric dust collector"
- CLAIM: At the Vinto tin smelter in Bolivia the high-grade furnaces exhausted to a series of wet scrubbers and then to baghouse filters or electrostatic precipitators (tin smelting, reverberatory and fuming furnaces, plant description by NIOSH).
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.5]: "Emissions from the Alta Ley furnaces are exhausted to a series of wet scrubbers (for treatment of CO2, and SO2) and then to baghouse filters or electrostatic precipitators (for treatment of particulate heavy metals)."
- CLAIM: At an operating e-waste copper smelter the off-gas passes a secondary combustion chamber, a waste heat boiler, an instant water-spray quench and then a bag filter ahead of denitration and desulfurization (e-waste smelting, plant).
  QUOTE [R-17-metals-2021-ewaste-smelting-balance-china p.4]: "There was a secondary combustion chamber in the gas uptake [...] Off-gas passed through the waste heat boiler and was then instantly quenched with water spraying, which reduced the amount of newly formed dioxin. As-treated gases then passed the bag ﬁlter and the denitration and desulfurization unit and lastly the vent from the stack."

D13. Generic collector figures from non-ferrous smelters (not measured on tin fume).
- CLAIM: The EU reference document of 2001 compares bag filter systems used in the non-ferrous metals industries: air to cloth ratio 80 –90 m/h for a pulse jet filter, 70 – 90 m/h for a membrane fibre glass filter and 30 – 35 m/h for a fibre glass filter, with temperature limits of 200, 280 and 280 ºC, pressure drops of 2.0, 2.0 and 2.5 kPa and bag lives of up to 30 months, 6 –10 years and 6 – 10 years (non-ferrous smelter fabric filters, supplier data relayed by the EU document; flattened table, columns read by position).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.179]: "Parameter Pulse Jet Filter Membrane Fibre [...] Air to cloth ratio 80 –90 m/h 70 – 90 m/h 30 – 35 m/h Temperature limits 200 ºC 280 ºC 280 ºC [...] Pressure drop 2.0 kPa 2.0 kPa 2.5 kPa Bag life Up to 30 months 6 –10 years 6 – 10 years"
- CALC: 80 m/h = 80 / 60 = 1.33 m/min = 80 / 3600 = 0.022 m/s ; 90 m/h = 1.5 m/min = 0.025 m/s ; 30 m/h = 0.5 m/min = 0.0083 m/s ; 35 m/h = 0.58 m/min = 0.0097 m/s ; inputs from the QUOTE line directly above
- CLAIM: The same document's table of dust abatement examples gives, for a fabric filter, a particle size of 0.01 µm, a collection efficiency at 1 µm above 99.5 %, a maximum operating temperature of 220 °C and achievable emissions of < 1 - 5 mg/Nm3; for a ceramic filter 0.001 µm, 99.5 %, 900 °C and 0.1 - 1 mg/Nm3; and for a wet scrubber 1 - 3 µm, > 80 - 99 % and < 4 - 50 mg/Nm3 (non-ferrous metals industries, EU document; flattened table read by position; "um" and a garbled micro sign as printed).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.191]: "Technique. Particle Size um. % Collection Efficiency at 1ìm. Maximum Operating Temperature  °C. Range of Achievable Emissions mg/Nm3."
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.191]: "Fabric Filter. 0.01 > 99.5 220 < 1 - 5 [...] Ceramic Filter. 0.001 99.5 900 0.1 - 1 [...] Wet Scrubber. 1 - 3 > 80 - 99 Inlet 1000 Outlet 80 < 4 - 50"
- CLAIM: Measured dust emission behind an afterburner, cooler and fabric filter in the secondary copper industry is given as 1 – 5 mg/Nm3 (secondary copper smelting, EU document).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.196]: "Afterburner, cooler and fabric filter. Copper industry (secondary) 1 – 5 Table 2.14: Measured performance of dust removal systems when using various dust abatement techniques with suitable dusts"
- CLAIM: The document states that particles retained in the depth of the cloth are what let fabric filters reach high efficiencies on sub-micron fumes, and that filtration velocities generally lie between 0.01 and 0.04 m/s (non-ferrous metals industries, EU document).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.178]: "particles deposited within the depth of the cloth help to reduce the pore size between the fibres, thus enabling high efficiencies to be achieved on sub-micron fumes."
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.178]: "Filtration velocities generally lie in the range 0.01 to 0.04 m/s according to the application, the filter type and the cloth."

D14. A small rotary unit that burns tin-bearing wastes and recovers the tin oxide in a pulse-jet baghouse.
- CLAIM: A patent for a rotary "thermal reductor" treating tin-bearing wastes cools the gas leaving its oxidation chamber in a heat exchanger to below 400° F ahead of the bag house (waste thermal treatment with tin oxide recovery, patent).
  QUOTE [R-25-us4245571-thermal-reductor-tin-oxide-baghouse Description]: "The heat exchanger 56 preferably has sufficient surface area to extract waste heat and cool the gases exhausted from oxidation chamber 46, upon their being passed through the heat exchanger 56, to a maximum effluent air temperature, say, below 400° F."
- CLAIM: The same patent reports that nonwoven felted nylon filter tubes filter tin oxides satisfactorily and that the system recovers 95% or more of the tin oxide (waste thermal treatment, inventors' statement; no test data).
  QUOTE [R-25-us4245571-thermal-reductor-tin-oxide-baghouse Description]: "nonwoven felted nylon tubes have been found to satisfactorily filter tin oxides"
  QUOTE [R-25-us4245571-thermal-reductor-tin-oxide-baghouse Description]: "has resulted in an overall operating efficiency to effect 95% or more tin oxide recovery"
- CALC: 400 °F = (400 - 32) x 5/9 = 204 °C ; input from the QUOTE line above

D15. Emission limits written for tin.
- CLAIM: Germany's TA Luft places tin and its compounds in class III of dust-forming inorganic substances, with a limit of a mass flow of 5 g/h or a mass concentration of 1 mg/m3 (general emission limit, regulation; German text).
  QUOTE [R-07-ta-luft-2021 5.2.2]: "Zinn und seine Verbindungen, angegeben als Sn den Massenstrom 5 g/h oder die Massenkonzentration 1 mg/m3."
- CLAIM: China's emission standard for the tin, antimony and mercury industries sets, for tin smelting at new enterprises, 30 mg/m3 for particulate and 4 mg/m3 for tin and its compounds (row for tin smelting, columns in the printed order sulfur dioxide 400, particulate 30, sulfuric acid mist -, nitrogen oxides 200, fluoride 3, tin and compounds 4, antimony and compounds 1, mercury 0.01, cadmium 0.05, lead 2, arsenic 0.5; flattened table, columns read by position).
  QUOTE [R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard p.10]: "表 5  新建企业大气污染物排放浓度限值 [...] 2 锡冶炼 全部 400 30 - 200 3 4 1 0.01 0.05 2 0.5"
- CLAIM: The same standard's limits for existing tin smelters (its Table 4, applicable from 2015年1月1日 to 2015年12月31日) were 80 mg/m3 for particulate and 8 mg/m3 for tin and its compounds (flattened table, columns read by position: sulfur dioxide 750, particulate 80, sulfuric acid mist -, nitrogen oxides 300, fluoride 6, tin 8).
  QUOTE [R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard p.10]: "2 锡冶炼 全部 750 80  - 300 6 8 8 0.015 0.05 8 0.5"
  QUOTE [R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard p.9]: "4.2.1  自2015年1月1日起至2015年12月31日止，现有企业执行表4规定的大气污染物排放限值。"
- CLAIM: The European Union's best-available-technique conclusions for lead and/or tin production name the bag filter as the technique for charging, smelting and tapping emissions and associate a dust level of 2-4 mg/Nm3 with it (regulation; this thread found no separate air value for tin in that text, see "Looked for, not found").
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions BAT 96]: "BAT-associated emission levels for dust and lead emissions to air (other than those that are routed to the sulphuric acid or liquid SO2 plant) from charging, smelting and tapping in primary and secondary lead and/or tin production Parameter BAT-AEL (mg/Nm3) Dust 2-4"
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions BAT 96]: "from charging, smelting and tapping in primary and secondary lead and/or tin production, BAT is to use a bag filter."

D16. Tin in the air of a working tin smelter.
- CLAIM: Time-weighted-average personal air samples on 15 workers at the Vinto tin smelter had a geometric mean tin concentration of 101 and a maximum of 970 (µg/m3; the table header is OCR-damaged, the unit is confirmed by the report text giving the arsenic geometric mean of 14 and maximum of 390 in µg/m3, printed ":g/m 3"; columns As, Bi, Cd, Fe, Pb, Sb, Sn, Zn are read by position) (tin smelting, workplace air, NIOSH evaluation).
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.35]: "Metals TWA** Exposure Monitoring Results for 15 Workers [...] As Bi Cd Fe Pb Sb Sn Zn [...] Geometric Mean: 14 3 8 132 42 5 101 27 Minimum: 0.04 1 0.5 10 7.4 1 Z 0.Z Maximum: 390 5 230 760 280 4500 970 180"
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.13]: "As, 14 :g/m 3 (range: none detected (ND) to 390 :g/m 3)"
- CLAIM: Settled dust on the floor near a furnace in the high-grade building of that smelter held 550000 µg/g of tin, and the geometric mean of the dust samples was 95303 µg/g (tin smelting, settled dust; columns read by position, tin is the seventh value).
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.38]: "Dust Floor near oven, Alta Ley 9300 3300 150 34000 6800 2800 550000 2700 Dusts Geometric Mean 5210 1746 348 49994 7342 2330 95303 7435"
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.39]: "Notes: 1:g/g =micrograms per gram; 10,000 :g/g = 1% by weight."
- CALC: 550000 µg/g / 10000 = 55 % tin by weight ; inputs from the two QUOTE lines directly above

D17. Waste incineration: fly-ash tin was highest when chlorine-rich fractions (which added no tin) or tin-rich shredder waste were fired; single runs, suggestive only.
- CLAIM: In full-scale tests at a Danish grate incinerator, fly ash from the reference waste held 356 mg/kg (dry) of tin; with added salt it held 573, with PVC 503 and with shoes 898.5, and with maximum oxygen 91.2 against 197.6 with minimum oxygen (municipal waste incineration, full-scale test; flattened table read by position in the order Reference, Undefined conditions, Min O2, Max O2, Decreased secondary air, [increased secondary air: no sample], Salt, Batteries, Shredder waste, Impregnated wood, PVC, Shoes, one-year fly ash, one-year APC residue).
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.58]: "Sn mg/kg TS 356 410.0 197.6 91.2 235.4  573 203 791.7 419 503 898.5 400 120"
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.58]: "Element Units Reference Undef. Cond. Min O2 Max O2 Dec. Sec. Inc. Sec.a Salt Batteries Shredde r Waste Imp. Wood PVC Shoes FA APC"
- CLAIM: The study lists the elements that were elevated in each added waste fraction: sodium and chlorine in the road salt, cadmium and chlorine in the shoes and in the PVC, and a list that includes tin only for the automobile shredder waste (municipal waste incineration, full-scale test).
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.7]: "Road De-icing Salt: Na, Cl [...] Shoes: Cd, Cl [...] Automobile Shredder Waste: Ba, Cu, Fe, Mn, Mo, Ni, Pb, Sb, Sn, V, Zn [...] PVC: Cd, Cl"
- CLAIM: The bottom ash in the same tests held 325 mg/kg (dry) of tin with reference waste, 92.9 with salt, 133.5 ± 132.2 with PVC and 58.2 with shoes (municipal waste incineration, full-scale test; flattened table read by position in the order Reference, Min O2, Max O2, Decreased secondary air, Increased secondary air, Undefined, PVC, Impregnated wood, Shredder, Shoes, Salt, Batteries).
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.59]: "Sn mg/kg TS 325 117 91.8 173 53.2 143  133.5 ± 132.2 160 462 58.2 92.9 49.4"
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.59]: "Element Units Reference Min O2 Max O2 Dec..sec. Inc.sec. Undefined  PVC a Imp. wood Shredder Shoes Salt Batteries"

D18. Steelmaking: tin leaves liquid iron slowly, and mainly as sulfide.
- CLAIM: Apparent first-order evaporation rate constants of tin from levitated carbon-saturated liquid iron droplets were 0.8 to 1.8 x 10^-6 m/s between 1680 and 1760 °C (steelmaking research, laboratory).
  QUOTE [R-12-pmc9323924-as-sn-evaporation-liquid-iron-bof sec. 4.2 Effect of Temperature on As and Sn Evaporations]: "kAs=1.0–2.7×10−7 m s−1 and kSn=0.8–1.8×10−6 m s−1 in the temperature range of 1680∼1760 °C"
- CLAIM: The same study found that tin hardly evaporated from liquid iron at 1400 °C in a small crucible test (steelmaking research, laboratory).
  QUOTE [R-12-pmc9323924-as-sn-evaporation-liquid-iron-bof sec. 7 Conclusions]: "Evaporation rates of As and Sn from liquid iron were slow: a small crucible test showed that As and Sn hardly evaporated at 1400 °C."

## 1. Tin fuming of slags and concentrates: rates, percent volatilized, carrier species, slag activity

### Takeaway
Stirred, sulfur-fed slag at about 1250 to 1300 °C loses tin with a first-order constant near 0.01 to 0.016 per minute in both a 400 g crucible and the Vinto plant furnace, and sulfide fuming of whole ores or concentrates puts 77 to more than 95% of the tin into the gas; without sulfur, reductive slag treatment at 1200 to 1300 °C still fumes 10 to 25% of the tin as SnO. The carriers named throughout are SnS when sulfur is present and SnO under reduction, both burned or oxidized to SnO2 before collection.

### Cited Findings
(See also Decision numbers D1 to D7.)

- CLAIM: The patent literature describes two fuming routes for low grade tin materials: a fume of stannous oxide obtained by control of oxidation/reduction conditions, or a fume of stannous sulphide obtained by injecting sulphur or pyrites together with fuel (tin slag fuming, patent background).
  QUOTE [R-03-us4274868-tin-sulphide-fuming Description]: "to remove tin from the system either as a fume of stannous oxide SnO (by appropriate control of oxidation/reduction conditions) or as a fume of stannous sulphide SnS (by injection of sulphur or pyrites to control sulphidizing conditions, together with coal or a hydrocarbon fuel to control reduction conditions)"
- CLAIM: Processes that volatilize stannous sulphide without a carrier gas rely on 1300 to 1500 °C to get adequate volatilization (tin sulphide volatilization processes, patent background).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "reliance is placed on the attainment of a high temperature (1300°-1500° C.) to secure adequate volatilization of the tin content of the starting material"
- CLAIM: A cyclone furnace supplies plenty of entrainment gas but greatly reduces the time available for stannous sulphide to volatilize (tin cyclone smelting, patent background).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "thus providing an adequate supply of entrainment gas but greatly reducing the time available for volatilization of stannous sulphide"
- CLAIM: In the matte fuming laboratory test of Decision number D3, air was blown at 3 l/min. for 75 minutes after the ore addition (tin ore matte fuming, laboratory).
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 1]: "Therefore, at the addition rate of 3 l/min., 75 minutes of oxidation would deliver the stoichiometric amount of oxygen required."
- CLAIM: With a matte bath the rate of fuming of tin was approximately twice that with a slag bath in paired crucible tests, and the off-gas of the slag fuming test contained 2 to 5 percent oxygen while that of the matte test contained none detectable (tin ore fuming, laboratory).
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 14]: "the rate of fuming of tin was approximately twice as fast in the matte fuming test as in the slag fuming test"
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 14]: "whereas in the matte fuming operation the oxygen was not detectable, in the slag fuming test oxygen contents of 2 to 5 percent were recorded"
- CLAIM: Conventional pyrite fuming brings the tin content of slag down to between 0.1 and 0.3 per cent (tin slag fuming, patent background).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.4]: "This process allows the tin content of the slag to be reduced to between 0.1 to 0.3 per cent and overcomes the problems of the iron-tin distribution."
- CLAIM: A current Chinese tin producer's patent holds the fuming furnace flue gas at 1050-1150° C during smelting and ends sulfur fuming when the melt holds no more than 0.3 wt. % tin (tin slag and residue fuming, patent example).
  QUOTE [R-23-us12492446-yunnan-tin-intermediate-materials Description]: "keeping the temperature of furnace flue gas at 1050-1150° C."
  QUOTE [R-23-us12492446-yunnan-tin-intermediate-materials Description]: "the tin is volatilized when the tin content in the high-temperature melt in the fuming furnace is less than or equal to 0.3 wt. %"
- CLAIM: At the one United States tin smelter described by the EPA, residues were smelted in a Kaldo furnace at 2,000 to 2,400 °F and pyrite was added once the slag had fallen to 5 to 7 percent tin, to drive off the rest as tin sulfide (secondary tin smelting, plant description; OCR text).
  QUOTE [L-34-epa-nfmm-dd-1989-vol7-secondary-tin p.446]: "residues (and sometimes coticentrates) are smelted in a kaldo furnace with limestone, magnesium oxide, and coke at 2,000 to 2,400oF. When the tin content of the residual slag reaches 5 to 7 percent, pyrite is added to liberate additional tin as volatile tin sulfide."
- CALC: 2,000 °F = (2000 - 32) x 5/9 = 1093 °C ; 2,400 °F = (2400 - 32) x 5/9 = 1316 °C ; inputs from the QUOTE line above
- CLAIM: Direct fuming is applied to concentrates of 5 to 25 pct tin, and reject slags after conventional smelting assay 0.5 to 0.8 pct Sn (tin smelting, industry survey).
  QUOTE [R-01-usbm-ic9086-tin-availability-1986 p.33]: "Fuming is performed when the tin grade is between 5 and 25 pct."
  QUOTE [R-01-usbm-ic9086-tin-availability-1986 p.35]: "The discarded reject slag assays only 0.5 to 0.8 pct Sn and 8 to 12 pct Fe."
- CLAIM: For optimum recovery by fuming a concentrate, a sulfur source at a sulfur-to-tin ratio of 3:1 to 5:1 is required (tin concentrate fuming, Bureau of Mines statement citing earlier work).
  QUOTE [R-02-usbm-ri9356-coal-creek-tin-1991 p.24]: "pyrite at a sulfur-to-tin ratio of 3:1 to 5:1 is required for"
- CLAIM: In roasting of tin-bearing iron concentrate in SO2 and CO, raising the SO2 partial pressure from 0.001 to 0.005 raised the tin volatilization ratio from 60.1% to 72.4% (sulfidation roasting, laboratory).
  QUOTE [L-09-metals-2022-so2-co-tin-removal p.5]: "Sn volatilization ratio increased from 60.1% to 72.4% with the PSO2 from 0.001 to 0.005"
- CLAIM: With 5.00 mass% pyrite at 1 473.0 K for 60 min under nitrogen, the tin content of an iron concentrate fell to 0.07 mass%, and more pyrite than that obstructed SnS evaporation (sulfidation roasting, laboratory).
  QUOTE [L-07-isij-2016-pyrite-tin-roasting p.1]: "Tin content of the concentrate is decreased to 0.07 mass% and hematite is reduced to magnetite completely under the conditions of N2 flow rate of 5.00×10−6 m3/s, roasting temperature of 1 473.0 K, residence time of 60 min, pyrite addition amounts of 5.00 mass%"
  QUOTE [L-07-isij-2016-pyrite-tin-roasting p.1]: "When pyrite amounts exceed 5.00 mass%, some of the produced magnetite will be sulfurated to FeS and the evaporation of SnS (g) will also be obstructed."
- CLAIM: The same research group summarizes that reduction roasting, which removes tin as SnO gas, reaches only approximately 80 wt.% removal because Fe–Sn spinel or alloy forms, while removal as SnS gas exceeds 90% (roasting of tin-bearing iron concentrates, authors' summary of earlier work).
  QUOTE [L-06-isij-2020-gypsum-tin-removal p.1]: "the tin removal in the form of SnO(g) is only approximately 80 wt.%, which is ascribed to the considerable formation of Fe–Sn spinel or Fe–Sn alloy"
  QUOTE [L-06-isij-2020-gypsum-tin-removal p.1]: "SnS(g) exceeds 90% while using pyrite"
- CLAIM: Chloride roasting of tin-bearing iron concentrates is credited with tin removal up to 94%, with corrosion of the facilities as its drawback (chlorination roasting, authors' summary of earlier work).
  QUOTE [L-08-isij-2016-high-sulfur-coal-tin p.1]: "In the method of chlorination, tin phases are transformed to chlorides and evaporated making tin removal rate up to 94%, but the shortcoming is the corrosion to the facilities"
- CLAIM: Stannous sulfide was noted as volatile at 1075 °C in tin blast furnace practice (tin smelting, old monograph; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.119]: "interesting to note at this point that the stannous sulfide was volatile at 1075° C , whereas the temperature of the blast might go as high as 1400° C."
- CLAIM: Activity coefficients of SnO reported for iron silicate slag at 1200 to 1300 °C lie between 0.8 and 2.0, and rise with CaO content to about 6 in a high-lime ferrous calcium silicate slag (copper smelting slags, thesis literature review).
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.72]: "The value of γSnO(l)  in iron silicate slag at 1200 °C - 1300 °C  is between 0.8 to 2.0."
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.72]: "for ferrous calcium silicate slag with CaO/SiO 2 = 1 and a high CaO content γSnO(l) will be close to 6"

### Inferences
- The laboratory (0.0099 to 0.0156 per min at 1300 °C, R-04) and plant (0.0101 per min, Vinto, R-04) constants agree, so sulfide fuming of a stirred melt behaves as a first-order loss with a half-life of roughly 45 to 70 minutes regardless of scale; the rate is set by sulfur supply and stirring rather than by vessel size.
- The fall in volatilization above 1050 °C in L-09 and the "obstruction" at high pyrite in L-07 show that more heat or more sulfur does not always mean more tin in the gas: tin can be locked into iron-tin alloy, spinel or matte. A kiln charge is not a stirred melt, and these lock-in effects are the closer analogue for a glaze or clay body.
- Higher lime raises the SnO activity coefficient (R-08), which in a reducing gas means a higher SnO pressure over a lime-rich melt at the same tin content.

### Gaps
- No rate per unit area (g per cm2 per hour) for SnO or SnS leaving a slag was found in any retrievable full text of this thread; all the rates are bulk first-order constants or percentages over a stated time.
- No full-text measurement for a Waelz-type or rotary kiln chloride volatilization of tin beyond the Bureau of Mines report already used in round 2 (G-79).
- The primary sources behind the Vinto figures (World Mining 1974), the Sirosmelt fuming figures (AusIMM 1970s papers) and Wright's 1974 and 1982 works were not retrievable; they appear here only as relayed by R-04 and R-13.

## 2. Kinetic measurements: SnO2 reduction and volatilization, SnS evaporation, the oxygen window

### Takeaway
New kinetic numbers in this thread are bulk ones: a half-life of thirty-three minutes for tin reduction from stirred slag at 1250 °C, the first-order fuming constants of section 1, and metal-side evaporation constants of 10^-6 to 10^-5 m/s for tin leaving liquid iron. They show that tin oxide vapor loss is largest when tin is held in a melt as SnO under reducing gas, and that at a copper converter's oxidizing oxygen pressure tin sits as involatile SnO2 unless a reductant lowers the oxygen pressure locally.

### Cited Findings
- CLAIM: In a pilot electric furnace with mechanical stirring at 1250°C, the reduction of tin from slag by coal followed pseudo first order kinetics with a half-life of thirty-three minutes (tin slag reduction, pilot; 172 kg of slag at 18.2 per cent tin was added to the furnace).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.11]: "172 kg of slag containing 18.2 per cent tin and 29.4 per cent iron was added to the furnace. The power to the furnace was adjusted to obtain a fully fluid bath at temperature of 1250°C."
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.12]: "the rate of tin reduction from the slag can be represented as a pseudo first order reaction with a half-life equal to thirty-three minutes"
- CLAIM: Gas-stirred reduction of tin slags creates favourable conditions for fuming, so the exit gas necessarily carries a significant amount of tin together with carbon monoxide and hydrogen, which loads the gas cleaning plant (tin slag reduction with submerged lances, patent background).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.4]: "Two major disadvantages of using a pneumatic method to reduce tin slags are that this method also produces favourable conditions for tin fuming and the exit gases must of necessity contain a significant amount of tin, carbon monoxide and hydrogen."
- CLAIM: In black copper converting, tin is expected to be present as involatile SnO2 at the prevailing oxygen partial pressure, and coke is added to lower the oxygen partial pressure locally in the slag so that it is reduced to the much more volatile SnO (secondary copper converting, thesis description of practice).
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.59]: "Coke is therefore added to reduce the oxygen partial pressure locally in the slag so that SnO 2 is reduced to the much more volatile SnO."
- CLAIM: The same practice is described for e-scrap black copper: the converter is run hot with coal or coke to fume off the tin, which vaporises as SnO gas under reducing conditions, and the removal is called not efficient (secondary copper converting, review of practice).
  QUOTE [R-18-processes-2023-escrap-isasmelt-black-copper p.6]: "converter is run hot, with the addition of coal or coke to fume off the tin (which is vaporised as SnO(g) under reducing conditions)"
  QUOTE [R-18-processes-2023-escrap-isasmelt-black-copper p.6]: "However, the removal of tin with this process is not efﬁcient and this leads to high recirculating loads of tin and other base metals in the smelter."
- CLAIM: In equilibrium experiments on copper alloy and iron silicate slag across oxygen partial pressures of 10−10 to 10−5 atm, notable vaporization of tin was observed only at the most oxidizing conditions, those of the converting stage (secondary copper smelting, laboratory equilibration).
  QUOTE [R-09-klemettinen-2019-minerals-tin-antimony-secondary-copper p.8]: "Notable vaporization was observed only in the most oxidizing conditions of this study, corresponding to the converting stage of secondary copper smelting."
  QUOTE [R-09-klemettinen-2019-minerals-tin-antimony-secondary-copper p.2]: "oxygen partial pressure range of 10−10–10−5 atm, covering the different process steps in copper smelting"
- CLAIM: A closed-system equilibrium model of the Brixlegg converter predicted very little tin in the gas where the plant sends around 43% of the tin to fume, which the author attributes to the real reactor being an open system swept by a large gas volume (secondary copper converting, thesis modelling against plant data).
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.190]: "The result for tin is contrary to Brixlegg data where around 43% of the input tin reported to fume.  This again may be due to the fact that the oxidation stage is an open system with a large volume of gas passing through the reactor."
- CLAIM: In vacuum treatment (10 Pa) of iron melts holding 0.3 to 0.6 mass% Sn, tin removal was enhanced by sulphur through evaporation of SnS, and evaporation of SnO was not confirmed at oxygen contents below 0.024 mass% (steel scrap melt refining, laboratory vacuum induction furnace).
  QUOTE [R-11-isij-2000-tin-evaporation p.1]: "Iron-based melts containing 0.3 to 0.6 mass% Sn were treated in a laboratory-scale vacuum induction melting furnace at a pressure of 10 Pa."
  QUOTE [R-11-isij-2000-tin-evaporation p.1]: "(1) It was conﬁrmed that detinning is enhanced by increasing the sulphur content of liquid iron."
  QUOTE [R-11-isij-2000-tin-evaporation p.1]: "(2) Evaporation of volatile SnO from steel melts containing less than 0.024 mass% oxygen was not confirmed."
- FIGURE-READ [R-11-isij-2000-tin-evaporation p.7, text checked against the page image]: the first-order rate constant for tin removal in the oxygen-bearing vacuum tests is printed on the page as 0.8 x 10^-5 to 2.5 x 10^-5 m·s^-1; the saved text flattens the multiplication sign and the superscripts (reading uncertainty: none, the page is typeset text).
  QUOTE [R-11-isij-2000-tin-evaporation p.7]: "The ﬁrst-order rate constant k remains in the range of 0.831025 to 2.531025 m·s21 (Table 3)."
- CLAIM: The activation energy for tin evaporation from liquid iron droplets was 338 kJ/mol, and the authors extrapolate rate constants of 10^-9 to 10^-7 m/s for tin over 1250 to 1650 °C (steelmaking research, laboratory).
  QUOTE [R-12-pmc9323924-as-sn-evaporation-liquid-iron-bof sec. 4.2 Effect of Temperature on As and Sn Evaporations]: "EAAs and EASn were obtained to be 407 kJ mol−1 and 338 kJ mol−1, respectively. Accordingly, kAs and kSn would be in the range of 10−10∼10−8 m s−1 and 10−9∼10−7 m s−1, respectively, in the temperature range of liquid iron (1250∼1650 °C) during the BOF process."

### Inferences
- R-09 (notable vaporization only at the oxidizing end, 10^-5 atm, over a copper alloy) and R-08/R-18 (SnO2 involatile at converting oxygen pressure unless coke is added) look contradictory but describe different reservoirs: when tin sits in a metal alloy, raising the oxygen pressure moves it into the slag as SnO from which it can evaporate; when it already sits in slag as SnO2, it must be reduced to evaporate. Round 2's conclusion that the SnO pressure over SnO2 rises with CO/CO2 is the second case and is the one that applies to a glaze.
- The Brixlegg comparison (R-08) is a plant-scale demonstration that a flowing gas removes much more tin than a closed-box equilibrium predicts; the same holds for a ventilated kiln.

### Gaps
- No new measurement of an area-normalized evaporation rate of SnO2 in CO/CO2 or H2, or of SnS in nitrogen, was found in an open full text; the Metallurgical Transactions papers that hold them (e.g. "Fuming of Stannous Oxide from Slags", 1978) are not open.
- The oxygen-pressure window in which SnO loss is fastest was not measured in any source of this thread; it is covered only by the round 2 equilibrium calculations.

## 3. What collected tin fume is

### Takeaway
Collected tin fume is a white oxide powder of roughly 45 to 72% tin that picks up arsenic, lead and zinc from the sulfur source and feed, retains sulfur (up to fifteen per cent in one pilot baghouse catch), and in halogen-bearing e-scrap smelting carries bromine and chlorine; no source of this thread gives a particle size distribution, bulk density, resistivity or filter-cake property measured on tin fume.

### Cited Findings
(See also Decision numbers D10 and D11.)

- CLAIM: In fuming, the sulfide vapor is burned in the presence of oxygen to a fine stannous oxide powder that is returned to the smelting furnace (tin slag fuming, industry survey; the source calls the product stannous oxide but gives its formula as SnO2 on the same page).
  QUOTE [R-01-usbm-ic9086-tin-availability-1986 p.33]: "The sulfide vapor is then burned off in the presence of oxygen to produce a fine stannous oxide powder, which is directed to the smelting furnace."
  QUOTE [R-01-usbm-ic9086-tin-availability-1986 p.33]: "in the presence of air, oxidizes back into a stannous oxide (Sn02), or"
- CLAIM: Tin oxide collected from the matte fuming laboratory test analysed 59.2% Sn, and a cleaner pilot-test fume contained 55% Sn (tin ore matte fuming, laboratory and pilot).
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 1]: "*A sample of tin oxide analysed 59.2% Sn."
  QUOTE [R-03-us4274868-tin-sulphide-fuming Example 13]: "The fume from this test was noticeably cleaner, and contained 55% Sn."
- CLAIM: Pyrite used for fuming frequently carries small amounts of lead, zinc and arsenic compounds which also fume off and concentrate in the tin fume (tin slag fuming, patent background).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.5]: "The iron pyrites used for sulphidization frequently contains small amounts of lead, zinc, and arsenic compounds which also fume off."
- CLAIM: A second patent makes the same point: arsenic and lead from pyrites contaminate the fumed product (tin slag fuming, patent background).
  QUOTE [R-04-us4191560-extracting-metal-from-melt Description]: "Pyrites generally contains volatile impurities such as arsenic and lead and these impurities contaminate the desired product."
- CLAIM: A patent on tin smelter flue dust describes it as typically 60-72 percent tin by weight, with tin monoxide as the major constituent and tin dioxide the minor one (tin smelter dust, inventors' statement; contradicts the SnO2 identification in R-01, R-03 and R-20).
  QUOTE [R-24-us4410358-plasma-recovery-tin-smelter-dust Description]: "typically has a tin content of about 60-72 percent by weight"
  QUOTE [R-24-us4410358-plasma-recovery-tin-smelter-dust Description]: "tin monoxide (SnO), the major constituent of the flue dust, and equations (3) and (4) show similar reactions for tin dioxide (SnO2), which comprises a minor proportion of the flue dust"
- CLAIM: A Chinese producer routes fuming dust by its impurity content: dust with less than 5 wt. % antimony plus bismuth goes straight back to reduction smelting (tin residue fuming, patent).
  QUOTE [R-23-us12492446-yunnan-tin-intermediate-materials Description]: "when the antimony and bismuth content of the tin dust is less than 5 wt. %, returning the low antimony bismuth tin dust directly to the main production process for reduction smelting in the top-blown converter"
- CLAIM: Waste heat boiler dust and bag filter dust from an e-waste copper smelter held 1.88 and 1.94 wt.% tin respectively (e-waste smelting, plant; flattened tables, tin is the eighth value after Cu, Au, Ag, Pd, Fe, Pb, Ni).
  QUOTE [R-17-metals-2021-ewaste-smelting-balance-china p.4]: "Table 3. Chemical composition of the waste heat boiler (WHB) dust, wt.%. Element Cu Au(g/t) Ag(g/t) Pd(g/t) Fe Pb Ni Sn Zn Sb Cr Content 14.84 4.18 300.46 0.008 6.87 5.38 1.06 1.88 9.20 1.08 0.02"
  QUOTE [R-17-metals-2021-ewaste-smelting-balance-china p.5]: "Table 4. Chemical composition of the bag ﬁlter dust, wt.%. Element Cu Au(g/t) Ag(g/t) Pd(g/t) Fe Pb Ni Sn Zn Sb Cr Content 13.54 3.49 173.62 0.001 6.12 4.95 0.06 1.94 7.35 0.46 0.05"
- CLAIM: Particulate from secondary lead reverberatory smelting furnaces analysed 20 to 30 percent tin alongside 38 to 42 percent lead (secondary lead smelting, EPA emission-factor document; this source and passage were already used in the round 1 report and are repeated here only to place tin in lead-smelter dust).
  QUOTE [D-11-ap42-12-11-secondary-lead p.9]: "Two chemical analyses by electron spectroscopy have shown the particulate to consist of 38 to 42 percent lead, 20 to 30 percent tin, and about 1 percent zinc."

### Inferences
- The fifteen per cent sulphur in the baghouse catch of R-10 against 6.9 per cent near the furnace means sulfide fume was not fully burned to oxide before it cooled; the finest, last-collected fraction was the most sulfidic. Where SnS is the carrier, a hot oxidation zone with excess air ahead of cooling is part of the capture train (it is in R-03, R-10 and L-34).
- The fine dust in R-18 is 4 times richer in tin than the coarse dust (7.46 against 1.76 wt%), the signature of vapor-condensed fume as opposed to carried-over feed.
- Whether smelter dust is SnO or SnO2 is in dispute between sources (R-24 against R-01, R-03, R-20); none of them reports a phase analysis except R-20 (SEM/EDX stoichiometry).

### Gaps
- Particle size, bulk density, electrical resistivity, stickiness or filter-cake behaviour of tin fume: not found in any retrievable full text (searched as "tin fume particle size", "tin oxide fume micron smelter", "fuming dust characterization", patents on tin smoke dust). Round 1 gap G7 and the round 2 gap stand.
- Fluoride and chloride content of tin smelter fume: not found; the only halogen data are bromine in e-waste smelter dust (R-17 tables).

## 4. Gas-handling trains at tin smelters and fuming plants

### Takeaway
Every described train burns the furnace gas, cools it (waste heat boiler, surface cooler, drop-out box, water quench or heat exchanger) and ends in a bag filter or, on the larger smelting furnaces, an electrostatic precipitator, with sulfur dioxide handled by a wet scrubber placed either before or after the dust collector; recovered dust is recycled to smelting. None of the texts gives an air-to-cloth ratio, a collection efficiency or a stack tin concentration measured on tin fume; the only collector design figures are generic ones for non-ferrous smelter fabric filters (D13).

### Cited Findings
(See also Decision numbers D11, D12, D13 and D14.)

- CLAIM: In conventional and matte fuming the gases leaving the bath are burned with air above the slag and pass through a waste heat boiler and a fume collection system on the way to an acid plant (tin fuming, patent description of usual practice).
  QUOTE [R-03-us4274868-tin-sulphide-fuming Description]: "These gases would usually be burned with stoichiometric air above the slag and pass through a waste heat boiler and fume collection system (as in conventional slag fuming) to an acid plant."
- CLAIM: In the closed-furnace fuming scheme the furnace gas is mixed with oxygen and burned in a secondary combustion chamber to turn tin sulphide into tin oxide, cooled, and filtered in a baghouse (tin slag fuming, patent process steps).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.10]: "The gas leaving the furnace is mixed with oxygen and burned in the secondary combustion chamber 27 to oxidise the tin sulphide to tin oxide and sulphur dioxide. 16. After cooling the gases are filtered in the baghouse"
- CLAIM: The Sirosmelt tin slag furnace needed an after-burner for reducing gases and used a drop-out box to collect fumes, with the gas cooled before release (tin slag reduction, early top submerged lance plant relayed by a review).
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.3]: "An after-burner was required to combust reducing gases (e.g., CO, H2); a drop-out box was utilized to collect fumes;"
- CLAIM: At a modern top submerged lance tin smelter, fumes from all process stages are recycled to the smelting feed (tin smelting, review of plant flowsheet).
  QUOTE [R-13-kandalam-2023-metals-tsl-review-part2 p.4]: "fumes from all process stages are recycled to the feed of the smelting stage"
- CLAIM: At the United States tin smelter described by the EPA, sulfur dioxide from the smelting furnace was controlled by a scrubber using a slurry of finely ground aragonite and water (secondary tin smelting, plant description; OCR text; the baghouse on the same furnace was reported in the previous round).
  QUOTE [L-34-epa-nfmm-dd-1989-vol7-secondary-tin p.446]: "smelting furnace are controlled with a scrubber employing a slurry of finely ground ar~gonite and water as the scrubbing solution."
- CLAIM: At Vinto the low-grade smelter used a cyclone furnace whose slag went to a volatilization furnace, with the volatile powders later reduced in an electric furnace (tin smelting, plant description).
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.5]: "The slag from the cyclone furnace is processed in a volatilization furnace, and the volatile powders are later reduced in an electric furnace."
- CLAIM: At Vinto the filter operators had some of the highest exposures to heavy metals and sulfur dioxide, and NIOSH notes that handling filters and filter dust in conventional baghouses is typically very dusty (tin smelting, workplace evaluation).
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.14]: "Handling of filters and filter dust in baghouses of conventional design is typically a very dusty operation, which is hazardous due to the toxic metals in the dust, and gases present in the furnace emissions."
- CLAIM: Reverberatory tin smelting at 1200 to 1300°C produces a large volume of combustion gas that must be cooled and treated to recover entrained tin fume (tin smelting, patent background).
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.2]: "reverberatory furnace and smelted at a temperature of 1200 to 1300°C"
  QUOTE [R-10-ep0077190-young-smelting-fuming-tin-concentrate p.2]: "there is a large volume of combustion gas which must be cooled and treated to recover the entrained tin fume."
- CLAIM: By the time of the Bureau of Mines survey, losses of tin in slag had replaced stack losses as the largest source of tin loss, because recovery of tin from smelter off-gas had improved (tin smelting, industry survey).
  QUOTE [R-01-usbm-ic9086-tin-availability-1986 p.33]: "Losses of tin in slag have replaced stack losses as the single largest source of tin loss because methods of recovering tin from offgasses during smelting have been improved."
- CLAIM: In the old monograph's account, dust collection on the flue end of tin reverberatory smelting was often electrostatic, and a Lodge electrostatic collector on flue gas at the Penpoll smelter is illustrated (tin smelting; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.112]: "Some type of dust-collecting equipment is usually found on the flue end of a smelting system A modern dust collector as shown m Figure 47, is often of the electrostatic precipitation type"
- CLAIM: At the Maurer, New Jersey plant, fumes from the tin blast furnace were collected in a bag house and returned to the process by sintering with fresh ore (secondary tin smelting, old monograph; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.120]: "Fumes from the blast furnace were collected m the bag house, returning to the process by mixing and sintering with fresh ore"
- CLAIM: Volatile roasting products from tin concentrates, particularly arsenious oxide, were collected in bag houses or Cottrell installations (tin concentrate roasting, old monograph; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.101]: "m bag houses, Cottrell installations, or other dust-collecting equipment"
- CLAIM: The rotary thermal reductor patent runs its ignition chamber for tin-bearing wastes from about 800° F and its oxidation chamber between about 1800° F and about 2100° F, and cleans the bags with a timed air pulse jet (waste thermal treatment with tin oxide recovery, patent).
  QUOTE [R-25-us4245571-thermal-reductor-tin-oxide-baghouse Description]: "The operating temperature within the ignition chamber 24 for tin bearing waste compounds, e.g., is preferably maintained between a normal minimum temperature of about 800° F."
  QUOTE [R-25-us4245571-thermal-reductor-tin-oxide-baghouse Description]: "In processing the above noted tin bearing waste streams, it has been found satisfactory to permit the temperature within the oxidation chamber 46 to vary between a normal minimum of about 1800° F. [...] to a normal maximum temperature of about 2100° F."
  QUOTE [R-25-us4245571-thermal-reductor-tin-oxide-baghouse Description]: "by a timed air pulse jet system"
- CALC: 1800 °F = (1800 - 32) x 5/9 = 982 °C ; 2100 °F = (2100 - 32) x 5/9 = 1149 °C ; 800 °F = (800 - 32) x 5/9 = 427 °C  ; inputs from the QUOTE lines directly above
- CLAIM: In a lead smelting converter process that also fumes tin, volatilized tin(II) oxide is oxidized to tin(IV) oxide and separated in a wet gas cleaning plant as an oxidic sludge (lead smelting in a top-blown rotary converter, patent).
  QUOTE [R-19-us4571260-boliden-tin-zinc-fuming-kaldo Description]: "Volatilized tin(II)oxide may accompany the outgoing process gas and may thereafter be oxidized to tin(IV)oxide, which is solid at actual temperatures and, thus, will be separated from the gas in a wet-gas purification plant as a tin-containing oxidic sludge or slime."

### Inferences
- The two Yunnan Tin trains (K-29) show the industry's own split: an electrostatic precipitator on the high-volume, hotter smelting furnace gas and a surface cooler plus bag filter on the fuming furnace, whose fume is the finest. Vinto (R-21) placed wet scrubbers ahead of the dry collectors, the e-waste plant (R-17) a water quench ahead of the bag filter, the US plant (L-34) an SO2 scrubber on a baghouse-equipped furnace; wet and dry stages are combined in both orders.
- The 125°C excursion in R-10 and the 400° F (204 °C) cooling target in R-25 bracket the operating temperature of fabric collectors on tin fume in these texts; both rely on cooling surface ahead of the filter, and R-10 shows that cooling surface is also where much of the fume deposits.

### Gaps
- No air-to-cloth ratio, pressure drop, bag life, measured collection efficiency or stack tin concentration for any tin smelter or fuming plant was found; D13 gives generic non-ferrous figures only. The 2017 EU reference document for non-ferrous metals, which holds plant emission tables, could not be saved (39 MB, over the disk limit; the saved 2001 edition R-27 has no tin smelter emission table in the part retrieved), and the Australian emission-estimation manual with a tin smelter fume-assay table and a stack test table could not be fetched from any host.
- No emission factor (kg of tin or dust per tonne) for tin smelting was found in a saved full text.

## 5. Where tin goes in copper, lead, zinc, e-scrap smelting, steelmaking and waste incineration

### Takeaway
In secondary copper and e-scrap smelting about a fifth to a quarter of the tin leaves the smelting furnace in the dust (19.7% plant, 24% pilot) a coke-fed converter can send 43% to fume, and scrap converter dust holds 1 to 20% tin; a lead smelting converter example sent about a third of its tin to the gas cleaning system; in steelmaking tin stays in the metal unless sulfur and vacuum are applied; in waste incineration tin divides between bottom ash and fly ash, and in one full-scale test series fly-ash tin was highest when chlorine-rich fractions or tin-rich shredder waste were added.

### Cited Findings
(See also Decision numbers D8, D9, D17 and D18.)

- CLAIM: In the blast furnace stage of black copper smelting zinc, lead and tin are vaporised as elements, oxidised in the gas phase and discharged with the off-gas; in the converter part of the lead and tin is volatilised to the gas cleaning plant (secondary copper smelting, thesis description of practice).
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.43]: "zinc, lead and tin are vaporised as elements, then oxidised in the gas phase and discharged with furnace off gases."
  QUOTE [R-08-anindya-2012-rmit-thesis-weee-copper-tin p.43]: "Some of the lead and tin are volatilised and discharged into the gas cleaning plant"
- CLAIM: Some copper smelters use the flue dust of the secondary copper converter, and sometimes of the blast furnace, as the feed for tin recovery: under reducing conditions zinc is volatilised and recovered as oxide while lead and tin are produced as an alloy (secondary copper smelting, EU reference document).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.258]: "Another method practised in other copper smelters uses the flue dust from the secondary copper converter (sometimes also from the blast furnace) as feed material. Under reducing conditions zinc is volatilised and recovered as oxide while lead and tin are produced in the form of an alloy."
- CLAIM: In converting of black copper together with matte, tin and lead are fumed faster at the start of the slag blow (secondary copper converting, review).
  QUOTE [R-18-processes-2023-escrap-isasmelt-black-copper p.7]: "The tin and lead are fumed faster at the start of the slag blow."
- CLAIM: The e-waste plant study attributes the movement of metals into its dusts to halogens and organics in the feed (e-waste smelting, plant; authors' interpretation).
  QUOTE [R-17-metals-2021-ewaste-smelting-balance-china p.5]: "the as-produced dusts were rich in Cu, Au, Ag, Ni, Sn, Pb, and Zn, which indicates that halogens and organic components in raw materials had obvious inﬂuence on the smelting behavior of these metals"
- CLAIM: In a Kaldo converter example smelting 24 tons and 6 tons of lead concentrates, each with 1.0% Sn, a period at about 1100° C lasting 18 minutes fumed off mainly zinc while the tin content also decreased; the final 8 tons of slag held 0.2% Sn and approximately 0.1 tons of tin was recovered from the furnace gas in the gas cleaning system (lead concentrate smelting with zinc and tin fuming, patent example at plant scale).
  QUOTE [R-19-us4571260-boliden-tin-zinc-fuming-kaldo Example]: "A mixture comprising 24 tons of a lead concentrate containing, inter alia, 59.3% Pb, 7.5% Zn, 1.0% Sn [...] together with 6 tons of a further lead concentrate containing 58.1% Pb, 8.3% Zn, 1.0% Sn"
  QUOTE [R-19-us4571260-boliden-tin-zinc-fuming-kaldo Example]: "The temperature was raised slightly to about 1100° C. and maintained at this level for a further 18 minutes, whereupon mainly zinc was fumed-off. The zinc content then fell from about 15% to about 1%. Also the tin content decreased essentially. Upon completion of the zinc-reduction period, 8 tons of slag containing 1.5% Pb, 1.0% Zn, 0.2% Sn"
  QUOTE [R-19-us4571260-boliden-tin-zinc-fuming-kaldo Example]: "Approximately 2 tons of zinc and 0.1 tons of tin were recovered from the exiting furnace gas in a gas cleaning system."
- CALC: tin fed = (24 + 6) x 0.010 = 0.30 tons ; share recovered from the gas = 0.1 / 0.30 = 0.33 ; tin left in slag = 8 x 0.002 = 0.016 tons ; inputs from the QUOTE lines directly above
- CLAIM: The same patent sets 1150°-1250° C as the reduction temperature range for fuming off zinc and tin (lead smelting slag fuming, patent).
  QUOTE [R-19-us4571260-boliden-tin-zinc-fuming-kaldo Description]: "When fuming-off zinc and tin, the reduction temperature should lie within the range of 1150°-1250° C."
- CLAIM: Tinplate scrap usually holds 0.2 to 0.4 mass% Sn, and tin stays in the steel because it is not oxidised ahead of iron and cannot be removed with conventional slags (steelmaking, paper introduction).
  QUOTE [R-11-isij-2000-tin-evaporation p.1]: "scrap3) contains usually 0.2 to 0.4 mass% Sn."
  QUOTE [R-11-isij-2000-tin-evaporation p.1]: "because it is not oxidised preferentially to the base metal Fe and therefore cannot be removed with conventional slags"
- CLAIM: The condensate collected from the walls of a vacuum furnace after treating a sulfur-bearing iron melt was rich in tin and sulphur, which the authors take as proof that the evaporating species is SnS (steel scrap melt refining, laboratory, 10 Pa and 1 673 K).
  QUOTE [R-11-isij-2000-tin-evaporation p.8]: "was treated at a pressure of 10 Pa and a temperature of 1 673 K for 30 min"
  QUOTE [R-11-isij-2000-tin-evaporation p.8]: "The high contents of tin and sulphur in the condensate are a proof of the evaporation of a volatile compound of Sn and S."
- CLAIM: In a survey of Japanese municipal waste incinerators, tin was found only in the fly ash at most plants, and the authors note that tin can volatilize under reducing circumstances (municipal waste incineration, plant survey).
  QUOTE [R-05-jung-2004-metal-distribution-msw-residues p.12]: "Tin can volatilize in reducing circumstances, thermodynamically (Verhulst et al. 1996). Tin was found only in fly ash for most plants except A2 plant."
- CLAIM: In that survey of 19 stoker and 7 fluidized bed plants the tin content of stoker fly ash reached a maximum of 714 and averaged 202, stoker bottom ash reached 876 and averaged 46, and fluidized bed fly ash reached 234 and averaged 113 (concentration units as in the paper's Table 5; the unit line did not extract; columns read by position as Min, Max, Average, CV for stoker fly ash, stoker bottom ash and fluidized bed fly ash).
  QUOTE [R-05-jung-2004-metal-distribution-msw-residues p.21]: "Stoker (n=19)  Fluidized bed (n=7) [...] Sn - 714 202 106 [...] - 876 46 436  - 234 113 95 0.8"
- CLAIM: Tin in fly ash, with cadmium, lead, antimony and selenium, correlated with the share of shredded bulky waste in the feed (municipal waste incineration, Japan).
  QUOTE [R-05-jung-2004-metal-distribution-msw-residues p.10]: "Cd, Pb, Sb, Se and Sn for fly ash and Cu, Sb and Zn for bottom ash were confirmed to be correlated with the ratio of bulky waste residue"
- CLAIM: The base-load waste in the Danish full-scale tests held an average of 48 g of tin per tonne with a standard deviation of 33 (municipal waste incineration; flattened table read by position, the first two values being average and standard deviation).
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.19]: "Average Standard Dev.  Salt Shoes Shredder Batteries PVC Wood [...] Sn 48 33    640"
- CLAIM: The Danish study found that chlorine-rich waste fractions shifted lead toward vaporization and recovery in fly ash and aerosol, while sulfur-rich fractions did the opposite (municipal waste incineration, full-scale; the statement is about lead, tin was not a target element of that part of the study).
  QUOTE [R-14-dtu-2010-pso5784-residues-waste-incineration p.30]: "When firing Cl-rich waste fractions (PVC, salt, shoes), the partitioning of Pb seemed to shift towards increased vaporization (and subsequent recovery in fly ash and aerosol fractions)"

### Inferences
- The Danish tin rows (D17) are single test runs without a tin mass balance. Fly-ash tin with the three chlorine-rich fractions (573, 503 and 898.5 mg/kg) lies above every run on reference waste alone (91.2 to 410 mg/kg), although the study does not list tin as elevated in salt, shoes or PVC; that points to chlorine-assisted transfer of tin to fly ash, as round 2 concluded for chloride with a locally reducing bed. The bottom-ash values under those feeds (58.2 to 133.5 mg/kg) are inside the range of the other non-reference runs (53.2 to 173 mg/kg), so no bottom-ash depletion can be claimed; the reference bottom-ash value (325) stands alone. Shredder waste raised both ashes because it brought tin with it.
- The oxygen contrast in the same table (fly ash 91.2 mg/kg at maximum oxygen against 197.6 at minimum) points the same way as R-05's remark that tin volatilizes in reducing circumstances.
- In copper and lead smelters tin behaves as a semi-volatile: tens of percent to dust wherever a reductant and a sweeping gas are present, a few percent otherwise (3% in the Brixlegg blast furnace, 7% in the anode furnace).

### Gaps
- Tin content of electric arc furnace or basic oxygen furnace dust from tinplate-bearing scrap: no open full text with a number was found (searches: "EAF dust tin content tinplate", Europe PMC full-text query on EAF dust and Sn).
- A transfer coefficient for tin in municipal or hazardous waste incineration with a closed mass balance (Belevi and Moench 2000; Pedersen et al. 2009) was not retrievable as open full text.
- Zinc slag fuming plant data with a tin balance: not found; only the Kaldo patent example (R-19).

## 6. Tin refining and detinning: chloride emissions and control

### Takeaway
United States detinning in 1998 and the detinning described for the EU in 2001 were alkaline (hot sodium hydroxide, with electrolysis or sodium nitrite), a route without tin chloride; the chlorine process is described only in the 1929 monograph, where exhaust gases with volatilized stannic chloride are drawn off by suction. No measurement of tin chloride emissions from refining or detinning, and no control efficiency, was found.

### Cited Findings
- CLAIM: In 1998 scrap tin was generated in the United States at 5 detinning plants, where tinplate scrap is immersed in heated sodium hydroxide solution and the tin is deposited electrolytically (detinning, USGS report).
  QUOTE [R-22-usgs-of01-433-tin-recycling-1998 p.7]: "In 1998, scrap tin was generated domestically at 5 detinning plants and 46 secondary nonferrous-metal-processing plants."
  QUOTE [R-22-usgs-of01-433-tin-recycling-1998 p.8]: "There, they are immersed in a heated sodium hydroxide solution, which is a batch process that is essentially the reverse of the original tin electroplating process."
- CLAIM: The EU reference document describes detinning of steel scrap by electrolytic or chemical leaching with caustic soda and sodium nitrite, the chemical route releasing 0.048 kg of ammonia per kg of tin (detinning, EU reference document).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.258]: "Steel scrap is de-tinned by either electrolytic or chemical leaching processes using caustic  soda and sodium nitrite [tm 9, HMIP-Sn 1993].  In the latter case, ammonia is released (0.048 kg per kg of tin)."
- CLAIM: Pyrometallurgical tin refining removes iron by liquation, copper by adding sulphur, and arsenic or antimony by adding aluminium or sodium, with the tin melted in kettles like those used for lead (tin refining, EU reference document).
  QUOTE [R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy p.258]: "In the case of tin refining, iron is removed by liquation, copper is removed by the addition of sulphur and arsenic or antimony are removed by the addition of aluminium or sodium."
- CLAIM: In the Goldschmidt chlorine detinning process, after detinning the remaining gases are drawn off by suction together with any volatilized stannic chloride (chlorine detinning of tinplate scrap, old monograph; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.343]: "been completed, the remaimng gases aie drawn off by suction, along with any volatilized stanmc chloride, and the detmned bales of scrap washed and dried"
- CLAIM: In the Von Schutz variant, where diluted dry chlorine is drawn through the scrap by suction, little trouble with clogging of pipes by deposited stannic chloride is reported (chlorine detinning, old monograph; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.343]: "Little trouble is experienced with clogging of the pipes, due to the deposit of stannic chloride"
- CLAIM: The EU conclusions for remelting, refining and casting of lead and/or tin call for keeping the melt bath at the lowest possible temperature in combination with a bag filter for pyrometallurgical processes, and a wet scrubber for hydrometallurgical ones (lead and tin refining, regulation).
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions BAT 97]: "For pyrometallurgical processes: maintain the temperature of the melt bath at the lowest possible level according to the process stage in combination with a bag filter [...] For hydrometallurgical processes: use a wet scrubber"

### Inferences
- The only regulatory technique named for tin refining kettles is temperature control plus a bag filter (R-06), which treats refining fume as a particulate, not a chloride-vapor, problem.

### Gaps
- Tin chloride emissions and their control in fire refining with chlorine or in chlorine detinning: no measurement found. The 2001 EU reference document (R-27) describes the refining steps without emission values; the 2017 edition was not retrievable within the disk limit.

## 7. Measured tin concentrations and limits written for tin

### Takeaway
Three written limits were found for tin in exhaust: 1 mg/m3 (or 5 g/h) in Germany's general rule, 4 mg/m3 for tin smelters in China (8 mg/m3 for existing plants in 2015), and a dust-only level of 2-4 mg/Nm3 for EU lead and tin smelting; China also sets 0.24 mg/m3 at the plant boundary. The only measured tin-in-air values in this thread are workplace samples in a tin smelter.

### Cited Findings
(See also Decision numbers D15 and D16.)

- CLAIM: The Chinese standard's special limits for sensitive regions keep tin and its compounds at 4 mg/m3 for tin smelting while tightening particulate to 10 mg/m3 (regulation; flattened table read by position: sulfur dioxide 100, particulate 10, sulfuric acid mist -, nitrogen oxides 100, fluoride 3, tin 4).
  QUOTE [R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard p.11]: "表 6  大气污染物特别排放限值 [...] 2 锡冶炼 100 10 - 100 3 4 1 0.01 0.05 2 0.5"
- CLAIM: The Chinese standard sets a limit of 0.24 mg/m3 for tin and its compounds at the enterprise boundary for both the tin and the antimony industry, with metals counted as the element (regulation).
  QUOTE [R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard p.11]: "表 7  现有企业和新建企业边界大气污染物限值 [...] 3 锡及其化合物 1) 0.24 0.24"
- CLAIM: The Chinese standard's reference exhaust volume for smelting is 63000 m3 per tonne of product (regulation).
  QUOTE [R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard p.11]: "6 单位产品基准排气 量（m3/吨产品） 冶炼 63000"
- CALC: tin allowed per tonne of product at the limit = 63000 m3/t x 4 mg/m3 = 252,000 mg = 252 g of tin per tonne of product ; inputs from the QUOTE line above and from the Table 5 row quoted under D15
- CLAIM: TA Luft also includes tin in a sum limit of 0.5 mg/m3 for a group of metals in the exhaust of cement kilns (regulation, German text; the passage sits in the cement works section).
  QUOTE [R-07-ta-luft-2021 cement works section]: "Zinn und seine Verbindungen, angegeben als Zinn, insgesamt 0,5 mg/m3."
- CLAIM: NIOSH judged that none of the measured worker exposures to tin at the Vinto smelter represented a health hazard, all being well below the exposure criteria (tin smelting, workplace air).
  QUOTE [R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia p.13]: "None of the worker exposures measured for Fe, Sn, and Zn represent a health hazard, all were well below the respective occupational exposure criteria"
- CLAIM: The EU conclusions assign a dust level of no more than 5 mg/Nm3, with a bag filter, to raw material preparation in lead and/or tin production (regulation).
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions BAT 94]: "BAT-associated emission levels for dust emissions to air from raw material preparation in primary and secondary lead and/or tin production Parameter BAT-AEL (mg/Nm3) (78) Dust ≤ 5"

### Inferences
- The German value is the strictest written limit found that names tin, and it is a general rule that would apply to any installation it covers above the 5 g/h mass-flow threshold; the round 2 upper bounds for a reduction-fired kiln (grams to over a hundred grams of tin per hour if the exhaust were saturated) sit above that threshold, the oxidizing bounds mostly below it.

### Gaps
- A measured tin concentration in the stack or duct of a tin smelter, fuming plant, copper smelter or incinerator: not found in any saved full text.
- Permit texts naming a tin limit: none retrieved.

## 8. Old practice: volatilization losses before fume recovery

### Cited Findings
- CLAIM: In old Saxon shaft-furnace tin smelting the loss of metal was said to reach 15%, of which 8 to 9% was due to volatilization (tin smelting, old text relaying older German writers).
  QUOTE [R-15-louis-1911-metallurgy-of-tin printed p.34]: "The loss of metal is very great; it is said by Lampadius to reach 15%, 8 to 9% being due to volatilization."
- CLAIM: At Chinese furnaces in the Malay Peninsula most volatilization seemed to take place at the tap-hole, where incrustations consisting largely of oxide of tin could be scraped from the furnace arch (tin smelting, old text).
  QUOTE [R-15-louis-1911-metallurgy-of-tin printed p.60]: "Most of the volatilization that takes place seems to be at the tap-hole; incrustations, consisting largely of oxide of tin, can generally be scraped from the arch of the furnace above the tap-hole"
- CLAIM: The Saxon furnace had a hood leading to a series of dust chambers to catch fume and fine ore carried up by the blast (tin smelting, old text).
  QUOTE [R-15-louis-1911-metallurgy-of-tin printed p.32-33]: "communicating with a series of dust chambers in which any fumes escaping from the furnace, and more especially any fine ore carried up by the blast, are caught and collected."
- CLAIM: Tin metal heated in air below its ignition temperature readily gives off white fumes but loses very little weight (general property, old text).
  QUOTE [R-15-louis-1911-metallurgy-of-tin printed p.4]: "temperatures it readily gives off white fumes, but loses very little weight"
- CLAIM: Volatilization and mechanical losses are described as high in tin blast furnaces (secondary tin smelting, old monograph; OCR text).
  QUOTE [R-16-mantell-1929-tin printed p.327]: "The volatilization and mechanical losses are high m blast furnaces"

### Inferences
- A hot, carbon-fuelled, blast-driven furnace with no fume recovery lost on the order of a tenth of its tin as vapor (R-15); this is the historical upper anchor for an unabated, strongly reducing, strongly ventilated source, and the oxide crust above the tap-hole is the same first-cool-surface deposit seen in the R-10 pipework.

## Sources (new in this thread)

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence statement found in source | Type |
|---|---|---|---|---|---|---|---|
| R-01-usbm-ic9086-tin-availability-1986 | Bleiwas D.I., Sabin A.E., Peterson G.R. Tin Availability - Market Economy Countries: A Minerals Availability Appraisal. US Bureau of Mines Information Circular 9086 | 1986 | https://stacks.cdc.gov/view/cdc/236151/cdc_236151_DS1.pdf | curl (CDC Stacks), 4.3 MB | 37735 | not determined | government (OCR scan) |
| R-02-usbm-ri9356-coal-creek-tin-1991 | Johnson J.L., Parker T. Tin and Silver Recovery From Coal Creek, AK. US Bureau of Mines Report of Investigations 9356 | 1991 | https://stacks.cdc.gov/view/cdc/10266/cdc_10266_DS1.pdf | curl (CDC Stacks), 1.9 MB | 14244 | not determined | government (OCR scan) |
| R-03-us4274868-tin-sulphide-fuming | US Patent 4,274,868. Recovery of tin from ores or other materials (matte fuming; Australian applicants; filed 1979) | 1981 | https://patents.google.com/patent/US4274868A/en | curl (Google Patents) | 12336 | not determined | patent |
| R-04-us4191560-extracting-metal-from-melt | US Patent 4,191,560. Method of extracting a metal from a melt containing the metal (sulphur dioxide/hydrocarbon mixtures for tin sulphide fuming) | 1980 | https://patents.google.com/patent/US4191560A/en | curl (Google Patents) | 7815 | not determined | patent |
| R-05-jung-2004-metal-distribution-msw-residues | Jung C.H., Matsuto T., Tanaka N., Okada T. Metal distribution in incineration residues of municipal solid waste (MSW) in Japan. Waste Management 24(4), 381-391 (author manuscript, Hokkaido University repository) | 2004 | https://eprints.lib.hokudai.ac.jp/repo/huscap/all/13701/wm2004.pdf | curl (institutional repository), 1.0 MB | 6222 | not determined | peer-reviewed (author manuscript) |
| R-06-eu-2016-1032-nfm-bat-conclusions | Commission Implementing Decision (EU) 2016/1032 establishing best available techniques (BAT) conclusions for the non-ferrous metals industries | 2016 | https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32016D1032 | curl (EUR-Lex HTML) | 26115 | not determined | government (regulation) |
| R-07-ta-luft-2021 | Neufassung der Ersten Allgemeinen Verwaltungsvorschrift zum Bundes-Immissionsschutzgesetz (Technische Anleitung zur Reinhaltung der Luft - TA Luft), 18 August 2021 (German; the extractor mis-decodes umlauts as a replacement character, quotes avoid them) | 2021 | https://www.verwaltungsvorschriften-im-internet.de/bsvwvbund_18082021_IGI25025005.htm | curl | 77189 | not determined | government (regulation) |
| R-08-anindya-2012-rmit-thesis-weee-copper-tin | Anindya A. Minor elements distribution during the smelting of WEEE with copper scrap. PhD thesis, RMIT University | 2012 | https://ndownloader.figshare.com/files/50726496 (file listed by the RMIT research repository record 27332964) | curl, 4.7 MB | 51183 | not determined in the text (the repository record lists "All rights reserved") | thesis |
| R-09-klemettinen-2019-minerals-tin-antimony-secondary-copper | Klemettinen L., Avarmaa K., O'Brien H., Taskinen P., Jokilaakso A. Behavior of Tin and Antimony in Secondary Copper Smelting Process. Minerals 9, 39 | 2019 | https://aaltodoc.aalto.fi/server/api/core/bitstreams/a7a142a0-5f21-4299-bd5e-39f35474aa62/content | curl (Aalto University repository), 2.8 MB | 11563 | repository cover page: "protected by copyright and other intellectual property rights" | peer-reviewed |
| R-10-ep0077190-young-smelting-fuming-tin-concentrate | European Patent Application EP 0 077 190 A2 (Unisearch Ltd). Method and apparatus for the smelting and fuming of tin concentrates (OCR of scan, double-spaced text) | 1983 | https://data.epo.org/publication-server/rest/v1.2/patents/EP0077190NWA2/document.pdf | curl (EPO publication server), 0.8 MB | 4246 | not determined | patent |
| R-11-isij-2000-tin-evaporation | Savov L., Tu S., Janke D. Methods of Increasing the Rate of Tin Evaporation from Iron-based Melts. ISIJ International 40(7), 654-663 (superscripts flattened in the extracted text) | 2000 | https://www.jstage.jst.go.jp/article/isijinternational1989/40/7/40_7_654/_pdf | curl (J-STAGE), 0.3 MB | 8391 | not determined | peer-reviewed |
| R-12-pmc9323924-as-sn-evaporation-liquid-iron-bof | Kim D.-H., Park W.-B., Park S.-C., Kang Y.-B. Evaporation of As and Sn from Liquid Iron: Experiments and a Kinetic Model during Top-Blown Oxygen Steelmaking Process. Materials 15, 4771 | 2022 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC9323924/fullTextXML | curl (Europe PMC REST) | 7291 | "open access article distributed under the terms and conditions of the Creative Commons Attribution (CC BY) license" | peer-reviewed |
| R-13-kandalam-2023-metals-tsl-review-part2 | Kandalam A., Reuter M.A., Stelter M., Reinmöller M., Gräbner M., Richter A., Charitos A. A Review of Top Submerged Lance (TSL) Processing - Part II: Thermodynamics, Slag Chemistry and Plant Flowsheets. Metals 13, 1742 (the PDF carries both the final and a proof layout, so passages appear twice) | 2023 | https://mdpi-res.com/d_attachment/metals/metals-13-01742/article_deploy/metals-13-01742-v2.pdf | curl of the publisher's own file host, the address the journal page redirects to (www.mdpi.com itself returns 403 to curl), 14.7 MB | 50906 | "open access article ... Creative Commons Attribution (CC BY)" | peer-reviewed (review) |
| R-14-dtu-2010-pso5784-residues-waste-incineration | Astrup T., Pedersen A.J., Hyks J., Frandsen F.J. Residues from waste incineration. Final report, PSO-5784, Technical University of Denmark | 2009, revised 2010 | https://backend.orbit.dtu.dk/ws/files/130446620/5784_Residues_from_waste_incineration.pdf | curl (DTU Orbit), 1.6 MB | 27600 | not determined | other (university research report) |
| R-15-louis-1911-metallurgy-of-tin | Louis H. Metallurgy of Tin. McGraw-Hill, New York (OCR text file hosted by the Internet Archive; saved raw file is the Archive's own text version) | 1911 | https://archive.org/download/metallurgyoftin00louiuoft/metallurgyoftin00louiuoft_djvu.txt | curl (Internet Archive text file) | 42501 | not determined (1911 publication) | other (public-domain monograph, OCR) |
| R-16-mantell-1929-tin | Mantell C.L. Tin: Its Mining, Production, Technology, and Applications. Chemical Catalog Company, New York (OCR text file hosted by the Internet Archive; saved raw file is the Archive's own text version; the Archive's PDF is 30.9 MB and was not saved) | 1929 | https://archive.org/download/in.ernet.dli.2015.206177/2015.206177.Tin_djvu.txt | curl (Internet Archive text file) | 137543 | "All rights reserved" (1929 imprint) | other (monograph, OCR) |
| R-17-metals-2021-ewaste-smelting-balance-china | Ye F., Liu Z., Xia L. Materials and Energy Balance of E-Waste Smelting - An Industrial Case Study in China. Metals 11, 1814 | 2021 | https://mdpi-res.com/d_attachment/metals/metals-11-01814/article_deploy/metals-11-01814-v2.pdf | curl of the publisher's own file host (see R-13), 1.5 MB | 7236 | "open access article" (CC BY) | peer-reviewed |
| R-18-processes-2023-escrap-isasmelt-black-copper | Nicol S., Hogg B., Mendoza O., Nikolic S. Extraction and Recovery of Critical Metals from Electronic Waste Using ISASMELT Technology. Processes 11, 1012 | 2023 | https://mdpi-res.com/d_attachment/processes/processes-11-01012/article_deploy/processes-11-01012.pdf | curl of the publisher's own file host (see R-13), 1.7 MB | 8297 | "open access article" (CC BY) | peer-reviewed |
| R-19-us4571260-boliden-tin-zinc-fuming-kaldo | US Patent 4,571,260 (Boliden AB). Method for recovering the metal values from materials containing tin and/or zinc | 1986 | https://patents.google.com/patent/US4571260A/en | curl (Google Patents) | 8421 | not determined | patent |
| R-20-metals-2021-tin-carbothermic-na2o-sio2-slag | Chang J., Sohn H. The Recovery of Metallic Tin from an Industrial Tin-Bearing By-Product Containing Na2SO4 by Reduction Smelting Process. Metals 11, 1697 (two layouts in one PDF, so passages appear twice) | 2021 | https://mdpi-res.com/d_attachment/metals/metals-11-01697/article_deploy/metals-11-01697.pdf | curl of the publisher's own file host (see R-13), 2.9 MB | 9579 | "open access article" (CC BY) | peer-reviewed |
| R-21-niosh-heta-94-0109-vinto-tin-smelter-bolivia | NIOSH Health Hazard Evaluation and Technical Assistance Report HETA 94-0109, Empresa Nacional de Fundiciones (National Smelting Company), Oruro, Bolivia | 1995 (survey March 1994) | https://stacks.cdc.gov/view/cdc/5723/cdc_5723_DS1.pdf | curl (CDC Stacks), 1.9 MB | 13390 | not determined | government (OCR; tables flattened) |
| R-22-usgs-of01-433-tin-recycling-1998 | Carlin J.F. Jr. Tin Recycling in the United States in 1998. US Geological Survey Open-File Report 01-433 | 2001 | https://pubs.usgs.gov/of/2001/of01-433/of01-433.pdf | curl (USGS), 0.3 MB | 4837 | not determined | government |
| R-23-us12492446-yunnan-tin-intermediate-materials | US Patent 12,492,446 B2. System for treating tin smelting intermediate materials and method for treating same (Chinese tin producer) | 2025 | https://patents.google.com/patent/US12492446B2/en | curl (Google Patents) | 16029 | not determined | patent |
| R-24-us4410358-plasma-recovery-tin-smelter-dust | US Patent 4,410,358. Plasma recovery of tin from smelter dust | 1983 | https://patents.google.com/patent/US4410358A/en | curl (Google Patents) | 9371 | not determined | patent |
| R-25-us4245571-thermal-reductor-tin-oxide-baghouse | US Patent 4,245,571. Thermal reductor system and method for recovering valuable metals from waste | 1981 | https://patents.google.com/patent/US4245571A/en | curl (Google Patents) | 10899 | not determined | patent |
| R-26-gb30770-2014-china-tin-antimony-mercury-emission-standard | GB 30770-2014. Emission standards of pollutants for stannum, antimony and mercury industries (release draft posted by the ministry; Chinese; tables flattened; complete short document, the word count is low because Chinese text is not space-delimited: 14,813 characters) | 2014 | https://www.mee.gov.cn/ywgz/fgbz/bz/bzwb/dqhjbh/dqgdwrywrwpfbz/201405/W020140530533213253195.pdf | curl (Ministry of Ecology and Environment of China), 0.2 MB | 1910 | not determined | standard |
| R-27-eu-nfm-bref-2001-part1-spanish-prtr-copy | European Commission. Integrated Pollution Prevention and Control (IPPC) Reference Document on Best Available Techniques in the Non Ferrous Metals Industries (title page dated "XXX 2001"; first of two parts as hosted, 453 pages: chapters 1 to 3 and chapter 5 up to Table 5.47) | 2001 | https://ca.prtr-es.miteco.gob.es/Data/images//BREF%20Metalurgia%20no%20f%C3%A9rrea%20I-4CDE805E16D2361F.pdf | curl (Spanish pollutant release register site), 4.8 MB | 175520 | not determined | government (EU reference document, superseded by the 2017 edition) |

Earlier-round sources cited above by their existing IDs: K-29 (Yunnan Tin smelting system patent), L-34 (EPA 1989 development document, secondary tin), L-06, L-07, L-08, L-09 (roasting of tin-bearing iron concentrates; saved in round 2 and not cited in the round 2 report), D-11 (AP-42 secondary lead; already cited in round 1).

Total raw size saved for this thread: 48 MB in 27 files; largest file 14.7 MB.

## Excluded - full text not retrieved

- European Commission JRC. Best Available Techniques Reference Document for the Non-Ferrous Metals Industries (2017), https://eippcb.jrc.ec.europa.eu/sites/default/files/2020-01/JRC107041_NFM_bref2017.pdf. Not among the saved sources of rounds 1 and 2 (grep of both text folders). Routes tried: the JRC host and the JRC publications repository both redirect to a "temporary unavailability of services" page; an archived copy answered a size query with 39,271,484 bytes, which is over the 25 MB per-file limit, so it was not downloaded. The superseded 2001 edition was found on another host and saved in part as R-27. UNVERIFIED LEAD: the 2017 edition's lead and tin chapter is the likeliest place for plant dust-emission tables for tin production.
- Australian National Pollutant Inventory. Emission Estimation Technique Manual for Non-Ferrous Metal Manufacture (1999, version 1.1 2001), https://www.agriculture.gov.au/sites/default/files/documents/fnonferm.pdf. Routes tried: curl (HTTP/2 stream error, then time-out over HTTP/1.1), the dcceew.gov.au and npi.gov.au addresses (time-out), WebFetch (403), a UNITAR copy (host name does not resolve). UNVERIFIED LEAD: a search summary says it has a table of typical fume assays from tin smelter processes and a stack sample test table.
- UNECE. Guidance document on best available techniques for controlling emissions of heavy metals. Routes tried: Swiss federal office copy (404), unece.org (403). UNVERIFIED LEAD: a search summary mentions a second filter stage at a tin/lead alloy works reaching 1 mg/Nm3 of dust.
- Deb Roy T. et al. Fuming of Stannous Oxide from Slags (Metallurgical Transactions B, 1978). Only repository records (Missouri S&T, Penn State) without full text. UNVERIFIED LEAD: fuming rates of SnO from slags under CO-CO2, CO-Ar, hydrogen bubbling and reduced pressure.
- Conochie D.S., Foo K.A., Lightfoot B.W. Design, construction and commissioning of a 4 tonne/hour matte fuming pilot plant (AusIMM 1984). Paywalled at AusIMM and OneMine.
- Mineral Resources Tasmania open-file report 99_4342 (feasibility of fuming Zeehan slags and tin concentrates), https://www.mrt.tas.gov.au/mrtdoc/tasxplor/download/99_4342/99-4342.pdf: 403 to curl; not pursued.
- Colorado School of Mines theses: Shuey (2006) Pyrometallurgical processing of post-consumer electronics (81.6 MB) and Hohn (2009) Recovery of metals and energy from pyrolyzed electronic scrap (78.0 MB): over the size limit, not downloaded. Mirabal (1976) Metallurgical study on a Bolivian tin ore (7.8 MB): downloaded, scanned without a text layer, deleted.
- Sukhomlinov D. et al. Behavior of Ga, In, Sn, and Te in copper matte smelting (Metall. Mater. Trans. B 2019) and two Metall. Mater. Trans. B papers on Sn and SnS evaporation from Fe-C-S melts (2014): link.springer.com returned 503 to curl; no other open copy located. UNVERIFIED LEAD: a later paper says the first found tin vaporizing strongly at 1300 °C, mainly as SnS.
- Pedersen A.J. et al. A full-scale study on the partitioning of trace elements in municipal solid waste incineration (Energy & Fuels 2009); Belevi H., Moench H. (Environ. Sci. Technol. 2000); Verhulst D. et al. (1996): publisher copies not open; no repository copy found by search. The DTU report R-14 is the open companion to the first.
- CORE-hosted PDFs (core.ac.uk/download/76992945, 15032298, 297714679, 43956444): Cloudflare challenge page to curl; not retried.
- HAL records hal-01632390 (Partitioning of heavy metals in MSW pyrolysis, gasification and incineration) and hal-01178191 (carbothermal reduction of SnO2): connection hung twice; not retrieved.
- NTIS PB89112437 (1987 report on Yunnan Tin Corporation; chloridizing and sulphidizing volatilization of tin middlings): catalogue record only.
- Wright P.A., Extractive Metallurgy of Tin (1982), and Belyayev, The Metallurgy of Tin (1963): no open copy found. Mantell's 1949 second edition exists on the Internet Archive as a lending copy and was not used.
- Tetsu-to-Hagane 83(6), 353 (1997), tin removal as SnS to dust in scrap melting: Japanese text, not fetched.

## Looked for, not found

- A measured tin concentration in the stack or ducts of a tin smelter or fuming plant, before or after a collector (web searches on tin smelter stack emission, bag filter efficiency at Indonesian, Malaysian and Thai smelters, Capper Pass emissions; CDC Stacks, EPA documents saved earlier). Only workplace air (R-21) was found.
- Particle size distribution, bulk density, resistivity or filter behaviour of tin fume (web searches; patents R-24, R-25, K-29, R-23; old monographs R-15, R-16).
- Air-to-cloth ratio, pressure drop or bag life for a baghouse on tin fume; efficiency of an electrostatic precipitator on tin smelter gas.
- An emission factor for tin smelting; AP-42 has no tin smelting section (the secondary lead section D-11 gives tin percentages in lead-smelter particulate only).
- Area-normalized evaporation rates of SnO2 under CO/CO2 or of SnS (searches on reduction kinetics of SnO2, SnS evaporation kinetics; Europe PMC and DOAJ queries on tin volatilization and fuming returned no open metallurgy paper beyond those saved).
- US Bureau of Mines reports on tin slag fuming or on the Texas City smelter's gas cleaning (searches restricted to CDC Stacks, UNT digital library, HathiTrust, USGS; only IC 9086 and RI 9356 had usable text; RI 5327 on tin smelter slags was identified by title only).
- Tin content of steelmaking dust from tinplate scrap; tin transfer coefficients with a closed mass balance for waste incineration; tin behaviour in hazardous waste incinerators.
- Tin chloride emission measurements from chlorine refining or chlorine detinning.
- Permits with a tin limit; a tin-specific air BAT-AEL in the EU conclusions (a search of the saved text of R-06 for "tin" and "Sn" found tin only as a water monitoring parameter and in process names).
- Europe PMC queries run: title tin with volatilization/fuming/sulfidation (0 hits); title tin with slag/smelting/cassiterite/stannite (7 hits, 0 usable beyond the saved review A-13); full text "tin fuming"/"stannous sulfide" with slag or smelting (9 hits, R-12 kept); tin in fly ash partitioning (0 hits); EAF dust with tin (0 hits).

## What this changes for the kiln design (researcher's reasoning, not sourced statements)

1. Sulfur is a second strong carrier for tin, alongside reduction and chloride. Round 2 treated the sulfur question as open ("the oxygen and sulfur pressures at which tin sulfide rather than SnO2 is stable" was a listed gap). The process evidence here (D1 to D6; R-01, R-03, L-06 to L-09) is that wherever sulfur and a reductant meet tin oxide at 900 to 1300 °C, most of the tin leaves as SnS within about an hour, even from a solid charge (27.0% at 900 °C, 80.6% at 1050 °C, L-09; 77 pct at 1,000 °C in 3 h, R-02). Transfer to a kiln: the temperatures match kiln firing; the metallurgical tests supply sulfur and reductant deliberately and in intimate contact, which a glaze firing does not, so these are ceilings. The cases to flag are reduction firing of sulfur-bearing clays or sulfate-bearing glazes and wood or coal firing; an oxidizing electric firing is not this case.
2. Size the first cool surface as a collector, because it will act as one. In R-10 a large quantity of fume was found in the pipe immediately next to the furnace; in R-15 oxide crusts formed above the tap-hole; R-13 mentions a drop-out box. Transfer: qualitative only (no deposition fraction was measured), but it supports round 2's expectation that the first cooled flue section takes part of the tin, and it argues for a cleanable, accessible quench inlet or drop-out section ahead of the venturi.
3. If the carrier is sulfide, oxidize before cooling. The baghouse catch in R-10 still held fifteen per cent sulphur; industrial practice burns the gas with air above the bath or in a secondary chamber (R-03, R-10, L-34, R-25 at about 1800 to 2100 °F). Transfer: a kiln exhaust already carries excess air at the damper in oxidizing firings; in reduction the afterburning zone the project already needs for carbon monoxide does this job.
4. Industry's answer to tin fume is a dry barrier filter on cooled gas, or a precipitator on large flows, with wet stages for sulfur dioxide either side (D12, D13, D14, R-06, R-21, L-34, K-29). The temperatures printed are 125°C (bag damage threshold in one pilot, R-10) and below 400° F (R-25). The single wet-collection statement for tin oxide fume is a patent's description of a wet gas cleaning plant yielding an oxidic sludge (R-19), with no efficiency. Transfer: this agrees with the round 2 recommendation (dry barrier filter on cooled gas as the tin stage; wet train for acid gas) and adds only generic numbers for non-ferrous smelter filters (D13: 30 to 90 m/h air to cloth ratio, about 2 kPa, outlet dust of a few mg/Nm3, none measured on tin fume); the scale of all of these is thousands of times a studio kiln except R-25, which is a small rotary unit without test data.
5. Expect the fume to be impure and partly recyclable-grade only at industrial scale. Fume is 45 to 72% tin (D10) with arsenic, lead and zinc riders (R-10, R-04). Transfer: a kiln's catch will be dominated by other glaze volatiles and by salt in vapor firings; the tin content matters for classifying the residue, not for recovery.
6. Design targets that name tin now exist: 1 mg/m3 or 5 g/h (R-07), 4 mg/m3 (R-26), and a dust level of 2-4 mg/Nm3 with a bag filter (R-06). Transfer: these are written for licensed industrial installations and do not legally bind a studio kiln, but 1 mg/m3 of tin is a defensible outlet target, and against the round 2 saturation bounds for reduction firing (hundreds to thousands of mg Sn/Nm3) it implies a required removal above 99.9% in the worst case, which only the barrier-filter class reached in round 2's size-resolved data.
7. How much of the tin can leave: the plant mass balances put the "semi-volatile, swept by gas, reductant present" case at 19.7 to 43% of the tin to dust (D8, D9) and deliberate fuming at 77 to more than 95% (D3, D6). Transfer: these are stirred melts or reactive solid charges with far more gas contact than a glaze film on ware; they bound the fraction from above. Round 2's stirred-melt figure (0.354 lost in 10 minutes under CO/CO2) is of the same order, so the two rounds agree that under reduction the tin inventory, not saturation, is the practical limit.
8. Chloride plus a burning bed appears to move tin in full-scale combustion as well (D17): salt, PVC and shoes, none listed as tin-rich, each gave fly ash richer in tin than any run on reference waste. Transfer: weakly supports treating a reduction-fired salt or soda kiln as the combined worst case named in round 2 section 2.3; the incinerator data are single runs without a tin mass balance, and the bottom-ash values do not show a matching depletion.

## Notes on denied or failed actions

- No action was denied by the permission system in this thread.
- Hosts that refused or failed plain curl: www.mdpi.com (403), link.springer.com (503), core.ac.uk (challenge page), www.agriculture.gov.au and www.dcceew.gov.au (HTTP/2 error or time-out; WebFetch 403), unece.org (403), www.mrt.tas.gov.au (403), eippcb.jrc.ec.europa.eu and publications.jrc.ec.europa.eu (temporary-unavailability redirect), hal.science (hang). For the four MDPI articles the PDF was taken with plain curl from the publisher's own file host (mdpi-res.com), the address to which the journal's PDF link redirects; no client disguise was used. This is flagged so the coordinator can exclude R-13, R-17, R-18 and R-20 if that route is judged to fall under the bot-block rule.

## Checker summary

`tin_smelting_and_fuming.md: 162 quotes, 162 verified, 0 failed` (checkquotes.py run against the three text folders named in the protocol; a second script of my own confirmed that every quote cited by PDF page number sits on that page of the saved text).

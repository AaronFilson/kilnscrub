# Zinc in air: exposure limits, metal fume fever dose-response, emission limits and measured concentrations

Scope: what concentration of zinc in air is treated as acceptable (workplace and stack), what dose of
zinc oxide fume actually does something to people, and what zinc concentrations have been measured in
workplaces and in stacks around kilns, furnaces and hot zinc work. Prefix Y. Sources X-04 and X-05
(ATSDR profile, WHO EHC 221) were saved into this round's `sources/` by a parallel thread of the same
round, not by me; their text files are on disk and all quotes from them pass the checker. Earlier
rounds' IDs (P-, S-, R-, F-, B-, K-) are cited per protocol rule 3.

## Decision numbers

- CLAIM: The German MAK Commission's 2009 values for zinc and its inorganic compounds are 2 mg/m3 in the inhalable fraction and 0.1 mg/m3 in the respirable fraction, measured as zinc, and the IFA report judges its measurement data against them (government institute report).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.4]: "Evaluation includes comparison of the measurement results with the MAK occupational exposure limits for zinc published in 2009 of 2 mg/m³ for the inhalable fraction and 0.1 mg/m³ for the respirable fraction."
- CLAIM: The respirable MAK value of 0.1 mg/m3 was obtained from the Beckett 2-hour study at 0.5 mg/m3 ZnO by linear time extrapolation to an 8-hour shift, with no assessment factor, and is not legally binding in Germany (peer-reviewed commentary by the group that ran the later human studies).
  QUOTE [S-34-pmc10474974-zno-systemic-inflammatory-exposure-limits sec. Introduction]: "Based on the Beckett study, the German MAK Commission of the DFG proposed in 2009 a lowered limit value for zinc and its compounds of 2.0 mg/m3 for the inhalable fraction (E-dust) and 0.1 mg/m3 for the respirable fraction (A-dust) by linear extrapolation from a 2-h exposure time to an 8-h shift (DFG 2012) (0.5 mg/m3 ZnO A-dust for 2 h extrapolated to 8 h results in 0.125 mg/m3 ZnO which equals about 0.1 mg/m3 Zn). The derived limit value is not legally binding in Germany, since the MAK Commission only provides scientific advice to the responsible regulatory authority, but is still under discussion."
- CLAIM: In a controlled 4-hour human inhalation study of pure nano-sized ZnO at 0.5, 1.0 and 2.0 mg/m3, significant systemic effects appeared from 1.0 mg/m3 upward (peer-reviewed human study).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Abstract]: "Significant effects were detected with ZnO concentrations of 1.0 mg/m3 or higher, with the most sensitive parameters being inflammatory markers in blood."
- CLAIM: In the same study the airway (sputum) markers were already raised at the lowest concentration tested, 0.5 mg/m3 ZnO (peer-reviewed human study).
  QUOTE [Y-02-monse2019-zno-airway-inflammation-volunteers sec. Abstract]: "The group comparison between filtered air and ZnO exposures showed statistically significant increases of neutrophils and interleukin-8 (IL-8), interleukin-6 (IL-6), matrix metalloproteinase (MMP-9) and tissue inhibitors of metalloproteinases (TIMP-1) in sputum starting at the lowest ZnO concentration of 0.5 mg/m3."
- CLAIM: Fever in that study appeared in 2 of 16 subjects at 1.0 mg/m3 and 6 of 16 at 2.0 mg/m3, peaking 8 to 10 hours after exposure (peer-reviewed human study).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Results]: "Only two subjects exposed to 1.0 mg/m3 ZnO reported increased temperatures of ≥37.5 °C; whereas, six subjects had elevated temperatures upon exposure to 2.0 mg/m3 ZnO. [...] All temperature increases occurred between 8 to 10 h post exposure, with the maximum reported temperature of 39.5 °C in females and 38.6 °C in males."
- CLAIM: The United States limits are 5 mg/m3 8-hour TWA for zinc oxide fume (OSHA, with a 10 mg/m3 STEL in the remanded 1989 rule) and a NIOSH 10-hour TWA of 5 mg/m3 with a 15-minute ceiling of 15 mg/m3 (government rule documentation).
  QUOTE [Y-08-osha-pel88-zinc-oxide sec. Zinc oxide]: "OSHA's former exposure limit for zinc oxide fume was 5 mg/m3 as an 8-hour TWA. The ACGIH recommends a 5 mg/m3 TWA and also has a STEL of 10 mg/m3. NIOSH recommends a 5 mg/m3 10-hour TWA limit with a 15-minute ceiling of 15 mg/m3."
- CLAIM: Zinc chloride fume carries a limit five times lower than zinc oxide: 1 mg/m3 8-hour TWA with a 2 mg/m3 STEL (government rule documentation).
  QUOTE [Y-09-osha-pel88-zinc-chloride-fume sec. Zinc chloride fume]: "OSHA's former PEL for zinc chloride was 1 mg/m3 as an 8-hour TWA. The Agency proposed a TWA of 1 mg/m3, with a STEL of 2 mg/m3, for this substance, based on the ACGIH recommendation."
- CLAIM: Zinc chloride fume irritates at a few mg/m3: a 30-minute exposure to 4.8 mg/m3 produced respiratory distress and 120 mg/m3 for 2 minutes irritated the nose and upper airway (government IDLH documentation).
  QUOTE [Y-11-niosh-idlh-zinc-chloride-fume sec. Human data]: "A 30-minute exposure to 4.8 mg/m3 has been reported to produce respiratory distress [Ferry 1974]. Exposure to 80 mg/m3 has caused nausea and coughing and 120 mg/m3 for 2 minutes has caused nose and upper respiratory system irritation [Cullumbine 1957]."
- CLAIM: Across all German metal-industry sectors measured from 2000 to 2011, the 90th percentile of zinc in the respirable fraction was 0.426 mg/m3 and in the inhalable fraction 0.313 mg/m3, from 1,198 and 2,467 shift measurements (government institute report; columns: number of measurements, plants, values below the limit of quantification, largest limit of quantification, percent at or below the limit value, then 50th, 90th and 95th percentiles).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.24]: "A 1 198 509 173/14,4 0,0273 74,8 0,0169 * 0,426 0,803"
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.24]: "E 2 467 1 002 479/19,4 0,081 98,1 0,011 * 0,313 0,753"
- CLAIM: Personal respirable-zinc measurements in German non-ferrous foundries had a median of 0.289 mg/m3 and a 90th percentile of 3.82 mg/m3, with only 27.3 percent at or below 0.1 mg/m3 (government institute report; same column order, personal sampling row).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.26]: "an der Person 22 12 2/9,1 0,01 27,3 0,289 3,82 6,18"
- CLAIM: At German hot-dip galvanizing kettles, personal respirable zinc had a median of 0.104 mg/m3 and a 90th percentile of 0.349 mg/m3, with 44.4 percent at or below 0.1 mg/m3 (government institute report; personal sampling row).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.29]: "an der Person 36 21 0 n. z. 44,4 0,104 0,349 0,506"
- CLAIM: Metal fume fever did not appear in Chinese zinc-foundry workers despite personal exposures up to 36.3 mg/m3 over less than four hours (peer-reviewed field study).
  QUOTE [Y-18-martin1999-zinc-exposure-chinese-foundry-workers p.1]: "No cases of metal fume fever were observed during the study period despite exposures to as high as 36.3 mg/m3 over less than 4 hr."
- CLAIM: ATSDR summarises the experimental record as fever not manifesting fully below about 75 mg zinc/m3, while 14 mg zinc/m3 for 8 hours and 8 to 12 mg zinc/m3 for 1 to 3 hours produced no metal fume fever (government toxicological profile).
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.34]: "Exposure to lower levels of zinc oxide, either for acute (14 mg zinc/m3 for 8 hours or 45 mg zinc/m3 for 20 minutes) or chronic (8-12 mg zinc/m3 for 1-3 hours and 0.034 mg zinc/m3 for 6-8 hours) duration did not result in the symptoms of metal fume fever."
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.34]: "the precursor events for the development of metal fume fever begin to occur even at very low zinc concentrations, the condition itself does not appear to fully manifest until exposure levels reach much higher (>75 mg/m3) levels."
- CLAIM: Germany's general air rule does not name zinc in its dust-metal classes: class III, at 5 g/h or 1 mg/m3, runs from antimony to tin without a zinc entry, while a zinc mass concentration of 1 mg/m3 is imposed only on hydrometallurgical zinc plants (national regulation; the saved text mis-decodes umlauts, so quotes avoid them).
  QUOTE [R-07-ta-luft-2021 5.2.2]: "Vanadium und seine Verbindungen, angegeben als V Zinn und seine Verbindungen, angegeben als Sn den Massenstrom 5 g/h oder die Massenkonzentration 1 mg/m3."
  QUOTE [R-07-ta-luft-2021 5.4.3.3a]: "In Anlagen zur Herstellung von Zink nach dem hydrometallurgischen Verfahren [...] die Emissionen an Zink die Massenkonzentration 1 mg/m3 nicht"
- CLAIM: The Swiss air ordinance caps lead and zinc together at 1 mg/m3 for cement and lime kilns and at 5 mg/m3 for waste-wood incinerators, and sets an ambient deposition limit of 400 µg per square metre per day for zinc in dust fall (national regulation).
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.36]: "Die Emissionen von Blei und Zink sowie deren Verbindungen, angegeben als Metalle, dürfen als Summe 1 mg/m3 nicht überschreiten."
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.54]: "Die Emissionen von Blei und Zink dürfen zusammen 5 mg/m3 nicht überschreiten."
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.88]: "Zink (Zn) im Staubniederschlag 400 µg/(m2 × d) Jahresmittelwert"
- CLAIM: Ontario's ambient air quality criterion for zinc is 120 µg/m3 as a 24-hour average on a particulate basis, and 10 µg/m3 1-hour for zinc chloride on a health basis (provincial criteria list; columns: number, CAS number, contaminant, criterion in µg/m3, averaging time, basis).
  QUOTE [Y-13-ontario-aaqc-2020 p.42]: "333 7440-66-6 Zinc 120 24-Hour Particulate"
  QUOTE [Y-13-ontario-aaqc-2020 p.42]: "334 7646-85-7 Zinc chloride 10 1-Hour Health"
- CLAIM: Texas screening levels put zinc oxide and zinc chloride fume at 20 µg/m3 short-term and 2 µg/m3 long-term as PM10 (state agency list; columns: substance, CAS number, short-term ESL, short-term ppb, long-term ESL, long-term ppb, date, status, bases).
  QUOTE [Y-16-tceq-esl-list-2014 p.115]: "zinc oxide 1314-13-2 20 (PM10) -- 2 (PM10) -- 5/20/2010 Interim Health Health"
  QUOTE [Y-16-tceq-esl-list-2014 p.115]: "zinc chloride fume 7646-85-7 20 (PM10) -- 2 (PM10) -- 5/20/2010 Interim Health Health"
- CLAIM: ZnO is a major element (above 1 percent of the particulate) in the measured channelled emissions of both the tile firing stage and the frit melting stage of the Spanish ceramic cluster, and uncontrolled firing stacks carried 11 ± 5 mg/Nm3 of total particulate at 160 to 210 °C against 415 ± 318 mg/Nm3 for uncontrolled frit melting (peer-reviewed measurement campaign; columns: process stage, cleaning system, number of samplings, gas temperature, total particulate, then PM10, PM2.5 and PM1 mass fractions).
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.10]: "Firing Na2O, K2O, ZnO, PbO S, Tl, As, Cr, Rb, Cs, Cu"
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.9]: "Firing None 2 160–210 11 ± 5 99.4 93.9 75.9"
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.9]: "Frits melting None 3 110–260 415 ± 318 74.9 59.1 43.9"
- CLAIM: In a potter's shop NIOSH found zinc the highest airborne element at 12 to 18 µg/m3, which it called well below the 5 mg/m3 limit (government health hazard evaluation).
  QUOTE [F-13-niosh-hhe-pottery-shop-2008 p.15]: "The highest concentration was zinc, which was found in three locations between 12 and 18 μg/m3 (by the reduction kiln, shop area, and administrative desk), which is well below the NIOSH REL for zinc oxide dust of 5 mg/m3. All other airborne elements were present at concentrations below 5 μg/m3."
- CLAIM: On a galvanizing kettle fitted with lip extraction and a bag filter, zinc in the gas fell from 6.2 to 0.017 mg/m3 while chloride only fell from 7.4 to 2.7 mg/m3 (European reference document; columns As, Cd, Pb, Zn, NH4+, Cl-, dust).
  QUOTE [S-27-eu-fmp-bref-2001 p.420]: "Crude gas 3.6 5.1 49.0 6.2 17.5 7.4 24.1 Cleaned gas 0.1 0.1 1.8 0.017 9.0 2.7 0.1"
  QUOTE [S-27-eu-fmp-bref-2001 p.420]: "Zn2+ [mg/m3] NH4 + [mg/m3] Cl- [mg/m3] Dust [mg/m3]"
- CLAIM: Freshly formed zinc oxide fume is submicrometre, with sizes given as 0.01 to 0.4 micrometres (government criteria document; the unit is printed "pan" by the scan's character recognition).
  QUOTE [S-22-niosh-1975-criteria-zinc-oxide p.22]: "of its small particle size, ranging between 0.01 and 0.4 pan."

## Occupational exposure limits for zinc oxide and zinc chloride, with stated basis

### Takeaway

Two limits are in force and they differ by a factor of fifty. The legally enforceable United States
limit is 5 mg/m3 of zinc oxide fume, traceable through the ACGIH to 1920s human experiments; the
German MAK Commission's 2009 scientific value is 0.1 mg/m3 of zinc in the respirable fraction, from
a modern human chamber study extrapolated to a shift. Zinc chloride fume is limited at 1 mg/m3
everywhere the saved texts cover it. No SCOEL recommendation for zinc oxide was found.

### Cited findings

- CLAIM: NIOSH's recommended standard for zinc oxide is 5 mg ZnO/m3 as a 10-hour TWA with a 15-minute ceiling of 15 mg/m3 (government criteria document, 1975).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.10]: "greater than 5 mg ZnO/cu m determined as a time-weighted average (TWA) exposure for up to a 10-hour workday, 40-hour workweek, with a ceiling of 15 mg ZnO/cu m as determined by a sampling time of 15 minutes."
- CLAIM: NIOSH justified keeping 5 mg/m3 and adding the ceiling on the grounds that fume fever is transitory but chronic respiratory effects could not be dismissed (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.59]: "It is appropriate to retain the current federal standard of 5 mg/cu m, as a time-weighted average, and to recommend a ceiling of 15 mg/cu m, as determined by a sampling time of 15 minutes, to prevent the incidence of metal fume fever associated with zinc oxide inhalation and the possible development of pathological tissue changes in the lungs."
- CLAIM: The 15 mg/m3 limit of 1946 was lowered to 5 mg/m3 in 1962 because zinc chills were occurring in non-ferrous foundries where the fume rarely exceeded 15 mg/m3 (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.55]: "recommendation for zinc oxide fume, though the terminology eventually changed to Threshold Limit Value (TLV), remained at 15 mg/cu m until 1962 when it was revised downward to 5 mg/cu m. This figure has remained unchanged since. [...] the industrial observation that zinc chills (metal fume fever) occurred in nonferrous foundries where concentrations of zinc fume rarely exceeded 15 mg/cu m."
- CLAIM: NIOSH's own review concluded that the earlier 15 mg/m3 threshold was not supported by the data behind it, which concerned zinc oxide powder rather than fume (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.31]: "A concentration of 15 mg/cu m of zinc oxide was suggested as the threshold limit for an 8-hour workday. However, this figure does not seem to have been derived from the extensive dose-response calculations described."
- CLAIM: OSHA in 1989 recorded that experience showed fume fever can occur even at 5 mg/m3, against the older belief that it was unlikely below 15 mg/m3 (government rule documentation; the rule was later remanded).
  QUOTE [Y-08-osha-pel88-zinc-oxide sec. Zinc oxide]: "Early studies (Drinker, Thomson, and Finn 1927/Ex. 1-356) suggested that metal fume fever was unlikely to occur at concentrations below 15 mg/m3, but subsequent experience shows that exposures even at 5 mg/m3 can cause this syndrome (Hickish 1963 and Wall 1970, both as cited in ACGIH 1986/Ex. 1-3, p. 646)."
- CLAIM: The saved pocket-guide page gives zinc oxide an IDLH of 500 mg/m3, a NIOSH REL of 5 mg/m3 TWA for both dust and fume with a 15 mg/m3 ceiling for dust and a 10 mg/m3 short-term limit for fume, and OSHA PELs of 5 (fume), 15 (total dust) and 5 mg/m3 (respirable dust) (government handbook; complete short document).
  QUOTE [F-26-npg-zinc-oxide sec. Exposure Limits]: "NIOSH REL Dust: TWA 5 mg/m3 C 15 mg/m3 Fume: TWA 5 mg/m3 ST 10 mg/m3"
- CLAIM: The revised IDLH for zinc oxide, 500 mg/m3, rests on the 1944 crushed-stone and 1927 chamber data, and the earlier documentation found no evidence that any acute concentration would impede escape (government IDLH documentation).
  QUOTE [Y-10-niosh-idlh-zinc-oxide sec. Revised IDLH]: "The revised IDLH for zinc oxide is 500 mg/m3 based on acute inhalation toxicity data in humans [Hammond 1944; Sturgis and Thompson 1927]."
  QUOTE [Y-10-niosh-idlh-zinc-oxide sec. Basis for original IDLH]: "The available toxicological data contains no evidence that an acute exposure to a high concentration of zinc oxide fume would impede escape within 30 minutes or cause any irreversible health effects."
- CLAIM: OSHA's Table Z-1 lists zinc chloride fume at 1, zinc oxide fume at 5 and zinc oxide total dust at 15 mg/m3 (United States regulation).
  QUOTE [F-01-29cfr1910-1000 sec. Table Z-1]: "Zinc chloride fume  7646-85-7  1  Zinc oxide fume  1314-13-2  5  Zinc oxide  1314-13-2  Total dust  15  Respirable fraction  5"
- CLAIM: The United Kingdom's limit list gives zinc chloride fume 1 mg/m3 long-term and 2 mg/m3 short-term, and carries no entry for zinc oxide between yttrium and zinc distearate (government limit list).
  QUOTE [F-63-hse-eh40-2020 p.21]: "Yttrium 7440-65-5 - 1 - 3 Zinc chloride, fume 7646-85-7 - 1 - 2"
- CLAIM: ATSDR's regulations table reproduces the same American set: zinc chloride fume 1 mg/m3, zinc oxide dust and fume 5 mg/m3, short-term 2 and 10 mg/m3, a 15 mg/m3 ceiling for the dust and IDLH values of 50 and 500 mg/m3 (government toxicological profile; values are listed in a column beside the stacked descriptions).
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.227]: "Zinc and zinc oxide 1 mg/m3 5 mg/m3 2 mg/m3 10 mg/m3 15 mg/m3 50 mg/m3 500 mg/m3"
- CLAIM: Germany had an earlier binding workplace value of 1 mg/m3 for zinc oxide fume, and since 2005 the binding list has carried no value for zinc at all, so the MAK values are used as the assessment benchmark (government institute report).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.19]: "Seit 2005 werden in der TRGS 900 [8] keine AGW für Zink und seine Verbindungen geführt."
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.19]: "Für Zink und seine anorganischen Verbindungen veröffentlichte die Senatskommission zur Prüfung gesundheitsschädlicher Arbeitsstoffe der DFG im Jahr 2009 zwei MAK-Werte (Tabelle 2). Der MAK-Wert von 2 mg/m³ bezieht sich auf Zink in der E-Fraktion, der MAK-Wert von 0,1 mg/m³ auf Zink in der A-Fraktion."
- CLAIM: The German limit history runs 15 mg ZnO/m3 in 1958, 5 mg ZnO/m3 with an excursion factor of 4 in 1963, and in 2004 2 mg/m3 for processes above 850 °C in the respirable fraction (government institute report; columns: designation, limit in mg ZnO/m3, excursion factor, year).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.19]: "Bezeichnung Grenzwert (mg ZnO/m³) Überschreitungsfaktor Jahr Zinkoxid-Rauch 15  1958 [5] Zinkoxid-Rauch 5 4 1963 [6]"
- CLAIM: For zinc melt baths at or below 850 °C the general German dust limits of 3 mg/m3 respirable and 10 mg/m3 inhalable have applied since 2001 as the upper bound (government institute report).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.19]: "Für zinkhaltige Emissionen aus Zinkschmelzbädern (Verfahren mit einer Badtemperatur von ≤ 850 °C) gilt seit 2001 der allgemeine Staubgrenzwert von 3 mg/m³ (A-Fraktion) bzw. 10 mg/m³ (E-Fraktion) als Obergrenze."
- CLAIM: To compare a zinc result with an older zinc oxide value the German report multiplies zinc by 1.245 (government institute report).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.21]: "müssen die „Zink“-Werte mit einem stöchiometrischen Faktor von 1,245 multipliziert werden, um sie mit Angaben zu Zinkoxid vergleichen zu können."
- CLAIM: A 2023 review tabulates national zinc limits of 0.1 mg/m3 (Germany, proposal; Switzerland; New Zealand), 0.04 (Denmark, proposal), 0.5 (Latvia), 2 (Finland, Belgium) and 5 mg/m3 (USA, Hungary, Norway, South Korea) (peer-reviewed commentary; the table lists country, TWA and STEL).
  QUOTE [S-34-pmc10474974-zno-systemic-inflammatory-exposure-limits sec. Table 1]: "Germany* 0.1 0.4 Denmark* 0.04 Finland 2 10 (15 min average value) Belgium 2 10 (15 min average value) Switzerland 0.1 0.4 USA 5 10 Hungary 5 New Zealand 0.1 0.5 Norway 5 South Korea 5 10 Latvia 0.5"
- CLAIM: The Danish working group derived its proposal by applying an assessment factor of five to the 0.5 mg/m3 no-effect concentration, while the authors of the human studies argue a higher limit is defensible (peer-reviewed commentary).
  QUOTE [S-34-pmc10474974-zno-systemic-inflammatory-exposure-limits sec. Discussion]: "In their summary the Danish working group proposed an assessment factor of five due to the large interindividual variation (NFA 2021). The German MAK Commission proposed an OEL of 0.1 mg/m3 for zinc in 2009, derived from the Beckett study (Beckett et al. 2005) by linear time extrapolation without an assessment factor."
- CLAIM: That commentary states that several countries still hold 5 mg/m3 although fume fever is known to be triggered below it (peer-reviewed commentary).
  QUOTE [S-34-pmc10474974-zno-systemic-inflammatory-exposure-limits sec. Introduction]: "Several countries still have OELs or limit value proposals for zinc of 5 mg/m3 (see Table 1), although it is known that health problems such as metal fume fever can be triggered below these concentrations."
- CLAIM: WHO records that many countries regulate zinc oxide fume and dust between 5 and 10 mg/m3 to prevent respiratory effects and metal fume fever (intergovernmental criteria document).
  QUOTE [X-05-who-ehc221-zinc-2001 sec. 5.3 Occupational levels]: "Many countries regulate workplace levels of zinc oxide fume and dust at levels between 5 and 10 mg/m3 (ILO, 1991) to prevent adverse respiratory effects and metal-fume fever."

### Inferences

- The two defensible targets for room air are 5 mg/m3 (enforceable, United States) and 0.1 mg/m3
  respirable zinc (German scientific value). A studio that wants a margin against the lower of the
  two should treat 0.1 mg/m3 as the room-air design target, which is 0.0125 mg/m3 per percent if the
  fume were pure ZnO.
- The regulatory trend over a century has been downward by a factor of 150 (15 mg/m3 to 0.1 mg/m3),
  all of it driven by human chamber studies rather than epidemiology; a design should not be sized
  to the current enforceable number alone.

### Gaps

- No SCOEL recommendation for zinc oxide was found; the search tool returned only the Danish and
  German work, and the ECHA-hosted EU risk assessment report refused plain curl and WebFetch (403).
- The DFG MAK documentation itself was not retrieved; its content is cited here only through the
  IFA report and the peer-reviewed commentary, both of which quote the two values and their basis.

## Metal fume fever: what dose did and did not cause it

### Takeaway

Classic fume fever needs tens to hundreds of mg/m3 for minutes to hours; measurable inflammation
starts around 0.5 to 1 mg/m3 for a few hours. Tolerance is real and fast, which is why workplace
surveys at 10 to 36 mg/m3 can report no cases. The fume that does it is submicrometre.

### Cited findings

- CLAIM: Two subjects exposed in a chamber to about 600 mg/m3 of freshly generated zinc oxide fume as zinc, for 10.5 to 12 minutes, developed classic metal fume fever, having retained an estimated 24 and 37 mg of zinc (government criteria document relaying Sturgis 1927).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.28]: "Both were exposed in the same exposure chamber to an average concentration of 600 mg/cu m of high purity zinc oxide fume calculated as elemental zinc. [...] It was calculated that the first subject retained 24 mg of zinc and the second 37 mg of zinc during these exposures."
- CLAIM: Peak fever came 4 to 7 hours after exposure and body temperature returned to normal within 12 hours, with vital capacity falling by 18 and 53 percent and recovering within 36 hours (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.28]: "the maximum febrile reaction being reached in the first subject about 7 hours after exposure, in the second subject about 4 hours after exposure. The body temperature of both subjects returned to normal within 12 hours."
- CLAIM: Re-exposure at a higher concentration the next day produced a much milder attack, which the authors read as acquired resistance (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.29]: "Twenty-four hours after the first exposure, he was reexposed at 610 mg Zn/cu m and experienced a much milder attack of metal fume fever, peaking at about 12 hours after exposure."
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.29]: "It was concluded that acquired resistance to the effects of zinc oxide fume inhalation had occurred, thereby attenuating or preventing the fever altogether, despite"
- CLAIM: A technician exposed in a brass foundry to an average of 52 mg/m3 of zinc for about 5 hours had fume fever that night; at 330 mg/m3 for 3 hours the next day he had only prodromal symptoms, and on the third day none (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.29]: "Subsequent analyses of samples showed that one of the subjects could have inhaled an average of 52 mg Zn/cu m air. That night the subject experienced symptoms of metal fume fever."
- CLAIM: For zinc oxide powder rather than fume, the threshold was near 57 to 70 mg/m3 inhaled slowly and deeply for 15 minutes, so the response depends strongly on particle size (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.58]: "found that an individual unaccustomed to zinc, breathing zinc oxide dust slowly and deeply at concentrations of approximately 57-70 mg/cu m for 15 minutes or more, developed a low grade metal fume fever reaction."
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.58]: "The incidence of zinc oxide-induced metal fume fever seems strongly dependent on particle size with thresholds having been described for zinc oxide powder in the vicinity of 60 mg/cu m, and for oxidized zinc fumes encountered in welding operations on the order of 15 mg/cu m."
- CLAIM: In the crushed-stone industry, men pouring molten zinc at 8 to 12 mg/m3 never had fume fever, while torch cutters at 400 to 870 mg/m3 for 1 to 3 hours all did at some time (government criteria document).
  QUOTE [P-29-niosh1975-criteria-zinc-oxide p.45]: "At airborne levels of 8-12 mg/cu m of zinc oxide no cases of zinc fume fever were recorded. At airborne levels of 400-870 mg/cu m of"
- CLAIM: Minimal changes in expiratory flow followed a 15 to 30-minute exposure to 77 mg zinc/m3, and bronchoalveolar lavage after up to 2 hours at a mean 16.4 mg/m3 showed raised cytokines and cell counts (government toxicological profile).
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.34]: "Minimal changes in forced expiratory flow were observed 1 hour after a 15-30-minute exposure to 77 mg zinc/m3 as zinc oxide, while at higher levels (300-600 mg/m3, from 10 minutes to 3 hours), shortness of breath, nasal passage irritation, cough, substernal chest pain, persistent rales of the lung base, and a decreased vital capacity have been reported."
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.34]: "analysis by bronchoalveolar lavage of volunteers exposed to zinc oxide for up to 2 hours (mean concentration 16.4 mg zinc/m3) revealed an increase in levels of the cytokines TNF, IL-6 and IL-8"
- CLAIM: In welding-fume chamber challenges at an estimated mean 70 to 140 mg/m3 of zinc oxide, 2 of 26 welders developed a picture consistent with fume fever, and a separate study produced mild fever in 10 of 13 subjects at 5 mg/m3 for 2 hours (peer-reviewed field study relaying Blanc 1991 and Fine 1997).
  QUOTE [Y-18-martin1999-zinc-exposure-chinese-foundry-workers p.1]: "In a study of 26 welders subjected to welding fume challenges with an estimated mean air zinc oxide concentration of between 70–140 mg/m3, two individuals developed a clinical picture consistent with metal fume fever [Blanc et al., 1991, 1993]. In a recent study, Fine et al. [1997] produced a mild fever"
- CLAIM: In the Chinese foundry study three workers had estimated 8-hour exposures of 7.5, 11.2 and 18.6 mg/m3 without developing fume fever, which the authors attribute to tolerance (peer-reviewed field study).
  QUOTE [Y-18-martin1999-zinc-exposure-chinese-foundry-workers p.4]: "Three subjects had estimated 8-hr exposures of 7.5 (subject 15), 11.2 (subject 8), and 18.6 (subject 14) mg/m3. Subject 14's exposure was particularly high over the afternoon half of the shift (36.4 mg/m3). Thus, despite sufficient exposure, metal fume fever did not develop in the workers studied."
- CLAIM: The modern chamber study used flame-generated ZnO whose agglomerates ran from 48 nm at 0.5 mg/m3 to 86 nm at 2.0 mg/m3, from primaries of about 10 nm (peer-reviewed human study).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Methods]: "The mobility diameter of the generated primary particles was about 10 nm. Depending on the ZnO concentration the primary particles formed aggregates and agglomerates in a range from 48 nm (0.5 mg/m3 ZnO) to 86 nm (2.0 mg/m3 ZnO)."
- CLAIM: Modelled deposition of those particles was high: 78 percent of inhaled ZnO at 47.8 nm deposited in the respiratory tract, 48 percent of it in the alveolar region (peer-reviewed human study; columns: particle concentration, median diameter, deposition rate summed over tracheobronchial, inhalable and alveolar, then alveolar).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Table 4]: "0.5 47.8 78% 48% 1.0 62.8 74% 47% 2.0 85.8 66% 44%"
- CLAIM: At 2.0 mg/m3 for 2 hours, micro-sized and nano-sized ZnO produced one febrile subject each, with temperature rising 18 to 20 hours after exposure (peer-reviewed human study).
  QUOTE [Y-03-monse2021-micro-nano-zno-volunteers sec. Results]: "One male subject exposed to micro-sized ZnO particles measured an increased temperature of 38.9 °C and one female participant had an increased temperature (37.9 °C) after exposure to ZnO nanoparticles. Both temperature increases occurred 18 to 20 h after the ZnO exposure."
- CLAIM: The same group describes the clinical picture as a latency of about 4 to 12 hours and spontaneous resolution within 48 hours (peer-reviewed human study).
  QUOTE [Y-03-monse2021-micro-nano-zno-volunteers sec. Introduction]: "Typical symptoms are dyspnea, fever, and flu-like symptoms occurring with a latency period of about 4–12 h and resolving spontaneously within 48 h (Nemery 1990)."
- CLAIM: Earlier experimental work put fume fever in nearly all volunteers at 5 mg/m3 ZnO for 2 hours, and a slight but significant temperature rise at 2.5 mg/m3 for 2 hours (peer-reviewed human study relaying Gordon 1992 and Fine 1997).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Background]: "In previous human experimental inhalation studies, nearly all volunteers developed zinc fever after exposure to 5 mg/m3 ZnO for 2 h [2, 3]. Conversely, lower ZnO concentrations of 2.5 mg/m3 for 2 h only induced a slight but significant increase in body temperature [3]."
- CLAIM: Welding-fume studies place the no-observed-effect level for systemic inflammation at welding-fume concentrations of 1.4 to 2.0 mg/m3 containing 1.1 to 1.5 mg/m3 of ZnO (peer-reviewed human study relaying Brand).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Background]: "The authors defined a No Observed Effect Level (NOEL) for systemic inflammation for welding fume concentrations (PM10) between 1.4 and 2.0 mg/m3 (containing 1.1 to 1.5 mg/m3 ZnO), but did not rule out that the effects may be different for other processes, even with the same zinc content [9]."
- CLAIM: Tolerance to zinc oxide fume is reversible after a few exposure-free days (peer-reviewed human study).
  QUOTE [Y-01-monse2018-zno-concentration-dependent-volunteers sec. Background]: "Tolerance, which may develop after repeated exposures, has been shown to be reversible after several exposure-free days [1]."
- CLAIM: Workers welding zinc-primed bus frames reported weekly evening chills and fever, and one needed hospital treatment with a decreased blood oxygen pressure and raised zinc excretion, at measured 4-hour breathing-zone levels of 0.4, 0.8 and 6.4 mg/m3 (government health hazard evaluation).
  QUOTE [Y-20-niosh-heta-82-061-1152-neoplan-zinc-oxide-fume p.6]: "The levels for these 4-hour samples were 0.4, 0.8, and 6.4 mg/M3. This operation is continuous; therefore, it is assumed that an 8-hour sample would have shown on overexposure."
  QUOTE [Y-20-niosh-heta-82-061-1152-neoplan-zinc-oxide-fume p.7]: "Five gave histories of evening chills, fever, and feeling ill into the following morning. This undoubtedly represents"
- CLAIM: At that plant a follow-up survey after process changes found eight breathing-zone samples from 0.06 to 1.32 mg/m3, all below the criterion, yet symptoms continued (government health hazard evaluation).
  QUOTE [Y-20-niosh-heta-82-061-1152-neoplan-zinc-oxide-fume p.6]: "levels ranged from 0.06 to 1.32 mg/M3. All levels were all below the evaluation criteria of 5.0 mg/1'13."
- CLAIM: In a zinc oxide blending and bagging plant, mean exposure in the bagging area was 10,195 µg/m3 of zinc oxide dust, over the 5 mg/m3 criterion, and three samples also exceeded the 15 mg/m3 nuisance-dust limit (government health hazard evaluation).
  QUOTE [Y-19-niosh-heta-81-356-1183-sherwin-williams-zinc-oxide p.10]: "Zinc exposures were greater than the evaluation criterion of 5000 ug/M3 in 6 of 11 samples collected in the ozark and ozide areas, and 3 exceeded the OSHA nuisance dust standard of 15 mg/M3."
- CLAIM: For zinc chloride fume the human record in the IDLH documentation is irritation and pneumonitis rather than fever, with a rat no-effect level for intratracheal fibrosis of 90 mg/m3 (government IDLH documentation).
  QUOTE [Y-11-niosh-idlh-zinc-chloride-fume sec. Other animal data]: "It has been reported that 90 mg/m3 is the no observed adverse effect level (NOEL) for rat intratracheal fibrosis [Richards et al. 1989]."
- CLAIM: OSHA's documentation for zinc chloride fume records a fatal case of pulmonary fibrosis and describes the fume as highly caustic to the airway lining (government rule documentation).
  QUOTE [Y-09-osha-pel88-zinc-chloride-fume sec. Zinc chloride fume]: "Zinc chloride fume is highly caustic and damages the mucous membranes of the nasopharynx and respiratory tract."

### Inferences

- The effect that sets the modern limit is not fever but sub-clinical inflammation after a shift's
  exposure; the number to design against is therefore about 1 mg/m3 for hours, not the 15 to 600
  mg/m3 of the fever literature.
- Because the deposited fraction of 50-nm ZnO is near 80 percent, room concentration translates
  almost directly into dose; dilution ventilation is not a substitute for capture at the source.

### Gaps

- The Beckett 2005 chamber study (ultrafine versus fine ZnO at 0.5 mg/m3), which is the direct basis
  of the German value, could not be retrieved: Europe PMC returns HTTP 500 for its full text and the
  article is not open access. It is quoted here only through S-34, Y-01 and Y-03.
- Zinc chloride fume from industrial fluxes: no controlled human dose-response beyond the irritation
  figures above. Military smoke literature was excluded by the task.

## Emission limits and ambient or deposition criteria naming zinc

### Takeaway

Almost no air rule sets a zinc-specific stack limit outside zinc production itself. Germany omits
zinc from its dust-metal classes and from its deposition table; Switzerland limits lead plus zinc
together for cement kilns and incinerators but not for ceramic kilns; the United Kingdom's own note
for zinc processes sets no zinc limit, only 20 mg/m3 of total particulate; China's ceramics standard
names lead, cadmium, nickel, fluoride and chloride but not zinc. Ambient criteria that do name zinc
(Ontario 120 µg/m3, Texas 20 µg/m3) are far above anything a kiln is likely to produce at a fence line.

### Cited findings

- CLAIM: The United Kingdom's statutory guidance for zinc and zinc alloy processes limits total particulate from melting to 20 mg/m3 and names cadmium, nickel, lead, copper, chromium and vanadium in its metals row, with no zinc limit (government guidance; columns: row, substance, source, emission limit, monitoring type, frequency).
  QUOTE [Y-24-uk-pg2-07-13-zinc-and-zinc-alloy-processes p.15]: "1 Total particulate matter  Melting processes 20 mg/m3 Indicative  Continuous"
  QUOTE [Y-24-uk-pg2-07-13-zinc-and-zinc-alloy-processes p.15]: "Cadmium 1 mg/m3 Nickel 5 mg/m3 Lead 2 mg/m3 Copper 5 mg/m3 Chromium Total emission in combination 1mg/m3 Vanadium"
- CLAIM: That note nevertheless identifies overheated melt as the source of zinc oxide fume and chloride fluxes as the source of chloride emissions (government guidance).
  QUOTE [Y-24-uk-pg2-07-13-zinc-and-zinc-alloy-processes p.13]: "The melting of metal may give rise to metals emitted in the form of oxide fume (particulate fraction). The metal compounds emitted will depend upon the ingot make up. If the melt is overheated it is likely to emit zinc oxide fumes."
- CLAIM: The parallel note for copper alloy processes limits copper at 20, lead 2, nickel 5 and tin 5 mg/m3 and likewise sets no zinc value, even though it says zinc-bearing alloys emit more fume (government guidance).
  QUOTE [K-37-uk-pg2-08-13-copper-alloy sec. Table 4.1]: "6 Tin and tin com pounds (expressed as tin) From melting and holding furnaces and from pouring 5 mg/m3 Manual extractive test Annual"
  QUOTE [K-37-uk-pg2-08-13-copper-alloy sec. 3 Pollutants]: "Alloys that contain zinc will have a greater emission due to the low boiling point of zinc, which is released as zinc oxide."
- CLAIM: The United Kingdom note for hot dip galvanizing sets 15 mg/m3 of particulate matter at galvanizing baths and no zinc-specific limit (government guidance; columns: row, substance, source, limit, monitoring type, frequency).
  QUOTE [S-18-uk-pg2-02-13-hot-dip-galvanizing sec. Table 4.1]: "2 Particulate matter Galvanizing Baths 15mg/m3 Manual Extractive Test Annual"
- CLAIM: European BAT conclusions for non-ferrous metals set zinc in air at 1 mg/Nm3 or below for hydrometallurgical zinc plants and dust at 5 mg/Nm3 or below for zinc ingot melting and zinc powder production (European Union decision).
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions sec. Table 30]: "BAT-associated emission levels for zinc and sulphuric acid emissions to air from leaching, purification and electrolysis and for arsane and stibane emissions from purification Parameter BAT-AEL (mg/Nm3) (95) Zn ≤ 1"
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions sec. Table 37]: "BAT-associated emission levels for dust emissions to air from the melting, alloying and casting of zinc ingots and zinc powder production Parameter BAT-AEL (mg/Nm3) (108) Dust ≤ 5"
- CLAIM: For pyrometallurgical zinc production the dust level is 2 to 5 mg/Nm3 with a bag filter (European Union decision).
  QUOTE [R-06-eu-2016-1032-nfm-bat-conclusions sec. Table 31]: "BAT-associated emission levels for dust emissions to air (other than those that are routed to the sulphuric acid plant) from pyrometallurgical zinc production Parameter BAT-AEL (mg/Nm3) (96) (97) Dust 2-5"
- CLAIM: For hot dipping after fluxing, the European Union requires collection and waste-gas treatment to reduce dust and zinc, but expresses the level as dust below 2 to 5 mg/Nm3 rather than as zinc (European Union decision).
  QUOTE [S-26-eu-2022-2110-fmp-bat-conclusions sec. BAT 26]: "BAT 26. In order to reduce emissions to air of dust and zinc from hot dipping after fluxing in hot dip coating of wires and in batch galvanising, BAT is to reduce the generation of emissions by using technique (b) or techniques (a) and (b), to collect the emissions by using technique (c) or technique (d), and to treat the waste gases by using technique (e) given below."
  QUOTE [S-26-eu-2022-2110-fmp-bat-conclusions sec. Table 1.24]: "BAT-associated emission level (BAT-AEL) for channelled dust emissions to air from hot dipping after [...] Dust mg/Nm3 < 2–5"
- CLAIM: The 2024 European foundry conclusions require yearly monitoring of zinc and its compounds in air from metal melting but set no zinc emission level (European Union decision; columns: substance, process, sector, frequency, BAT reference).
  QUOTE [S-21-eu-2024-2974-sf-bat-conclusions p.25]: "Zinc and its compounds Metal melting (4) All Once every year"
- CLAIM: Germany's air rule sets no deposition value for zinc: its deposition table names only arsenic, lead, cadmium and nickel (national regulation; the saved text mis-decodes umlauts).
  QUOTE [R-07-ta-luft-2021 4.5.1]: "Arsen und seine anorganischen Verbindungen, angegeben als As 4 μg/m2d Jahr Blei und seine anorganischen Verbindungen, angegeben als Pb 100 μg/m2d Jahr Cadmium und seine anorganischen Verbindungen, angegeben als Cd 2 μg/m2d Jahr Nickel und seine anorganischen Verbindungen, angegeben als Ni 15 μg/m2d Jahr"
- CLAIM: A German state monitoring programme states plainly that there is no immission value for zinc deposition in the air rule and therefore borrows the soil ordinance's permissible annual load of 1200 g/ha/yr, equal to 329 µg/m2/day (state government report).
  QUOTE [Y-15-niedersachsen-nordenham-2021-immission p.17]: "Für die Beurteilung der Belastung durch Zink-Depositionen existiert kein Immissionswert in der TA Luft. Hilfsweise wird die nach BBodSchV [1] zulässige jährliche Fracht (1200 g/(ha·a), entsprechend 329 µg/(m²d)), als Bewertungsgrundlage herangezogen."
- CLAIM: The German soil ordinance's permissible additional annual load for zinc over all input paths is 1,200 g/ha/yr, against 200 for lead and 5 for cadmium, and its precautionary soil values for zinc are 60, 150 and 200 mg/kg for sand, loam/silt and clay (national regulation).
  QUOTE [Y-12-bbodschv-2021 sec. Anlage 1 Tabelle 3]: "Arsen    35 Blei  200 Cadmium    5 Chromgesamt  150 Kupfer  300 Nickel   75 Quecksilber    1 Thallium      1,5 Zink 1 200"
  QUOTE [Y-12-bbodschv-2021 sec. Anlage 1 Tabelle 1]: "Thallium   0,5  1  1 Zink6 60 150 200"
- CLAIM: The Swiss ordinance's general metal classes for inorganic dusts end at tin at 3 mg/m3 and contain no zinc entry, the list being alphabetical so that zinc would stand immediately before tin (national regulation).
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.24]: "Tellur und seine Verbindungen Te 2 Thallium und seine Verbindungen Tl 1 Vanadium und seine Verbindungen V 3 Zinn  und seine Verbindungen Sn 3"
- CLAIM: The Swiss rules for kilns firing ceramic products limit only fluorine compounds, nitrogen oxides and organic substances, with no metal provisions (national regulation).
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.37]: "12 Anlagen zum Brennen von keramischen Erzeugnissen unter Verwendung von Ton 121 Bezugsgrösse Die Emissionsgrenzwerte beziehen sich auf einen Sauerstoffgehalt im Abgas von 18 Prozent (% vol).  122 Fluorverbindungen"
- CLAIM: For Swiss hot-dip galvanizing the dust limit is 10 mg/m3 referred to an extracted volume of 3,000 m3 per square metre of bath per hour, with at least 80 percent capture required (national regulation).
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.44]: "45 Verzinkungsanlagen 451 Staub Die staubförmigen Emissionen dürfen gesamthaft 10 mg/m3 nicht überschreiten."
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.44]: "Die Emissionsgrenzwerte beziehen sich auf eine Abluftmenge von 3000 m3 je Quadratmeter Zinkbadoberfläche und Stunde."
- CLAIM: Germany requires capture and cleaning of galvanizing kettle off-gas to 5 mg/m3 of dust, measured only over the dipping time (national regulation).
  QUOTE [R-07-ta-luft-2021 5.4.3.9.1]: "Emissionen im Abgas des Verzinkungskessels [...] die Massenkonzentration 5 mg/m3 nicht"
- CLAIM: China's ceramics industry standard limits new plants' kilns to 30 mg/m3 particulate, 0.1 mg/m3 lead, 0.1 cadmium, 0.2 nickel, 3.0 fluoride and 25 mg/m3 chloride as HCl, with no zinc item (national standard; columns are spray dryer and roller/tunnel/shuttle kiln by fuel type).
  QUOTE [Y-25-gb25464-2010-ceramics-industry p.12]: "铅及其化合物 — 0.1 镉及其化合物 — 0.1 镍及其化合物 — 0.2 氟化物 — 3.0 氯化物（以 HCl 计） — 25"
  QUOTE [Y-25-gb25464-2010-ceramics-industry p.12]: "生产工序 原料制备、干燥 烧成、烤花 监控位置 生产设备 喷雾干燥塔 辊道窑、隧道窑、梭式窑"
- CLAIM: That standard's fence-line limit for the ceramics industry is 1.0 mg/m3 of particulate as a 1-hour average, again with no zinc item (national standard).
  QUOTE [Y-25-gb25464-2010-ceramics-industry p.12]: "表 6  现有企业和新建企业厂界无组织排放限值 单位：mg/m3 序号 污染物项目 最高浓度限值 1 颗粒物 1.0"
- CLAIM: China's lead and zinc industry standard limits new plants to 80 mg/m3 particulate, 8 mg/m3 lead at smelting and 0.05 mg/m3 mercury, and expresses zinc only as a water-discharge limit, 2.0 mg/l of total zinc in the table quoted (national standard; the row order is suspended solids, ammonia, total phosphorus, total nitrogen, total zinc, total copper, sulfide).
  QUOTE [Y-17-gb25466-2010-lead-zinc-industry p.11]: "1 颗粒物 所有 80 车间或生产设施排气筒 2 二氧化硫 所有 400 3 硫酸雾 制酸 20 4 铅及其化合物 熔炼 8 5 汞及其化合物 烧结、熔炼 0.05"
  QUOTE [Y-17-gb25466-2010-lead-zinc-industry p.9]: "7 总锌 2.0 2.0 8 总铜 0.5 0.5 9 硫化物 1.0 1.0"
- CLAIM: Its fence-line limits are 1.0 mg/m3 particulate, 0.006 lead and 0.0003 mg/m3 mercury as any 1-hour average, with no zinc item (national standard).
  QUOTE [Y-17-gb25466-2010-lead-zinc-industry p.11]: "1 二氧化硫 0.5 2 颗粒物 1.0 3 硫酸雾 0.3 4 铅及其化合物 0.006 5 汞及其化合物 0.000 3"
- CLAIM: Ontario's criteria list zinc at 120 µg/m3 over 24 hours on a particulate basis, meaning the metal measured in a stated particulate size fraction (provincial criteria list).
  QUOTE [Y-13-ontario-aaqc-2020 p.5]: "For some metals, AAQCs for particulate matter of different size fractions are provided in the list."
- CLAIM: Texas assigns unlisted substances a default short-term screening level of 2 µg/m3, so the zinc values of 20 and 2 µg/m3 sit an order of magnitude above the default (state agency list).
  QUOTE [Y-16-tceq-esl-list-2014 p.1]: "Substance CASNo. Short-term ESL (ug/m3) Short-term ESL (ppb) Long-term ESL (ug/m3) Long-term ESL (ppb) Date Derived Status Short-term ESL Basis Long-term ESL Basis"
- CLAIM: Studio potters are outside the United States area-source rule for clay ceramics, and the metals that rule regulates are chromium, lead, manganese and nickel, not zinc (United States regulation).
  QUOTE [F-08-40cfr63-RRRRRR sec. 63.11454 definitions]: "Clay ceramics metal HAP means an oxide or other compound of chromium, lead, manganese, or nickel, which were listed for Clay Ceramics Manufacturing in the Revised Area Source Category List (67 FR 70428, November 22, 2002)."
  QUOTE [F-08-40cfr63-RRRRRR sec. 63.11454 definitions]: "For the purposes of this area source rule, the following types of facilities are not part of the regulated category: artisan potters, art studios, school and university c"

### Inferences

- No rule anywhere in the saved set imposes a zinc limit on a ceramic kiln. The nearest binding
  numbers that could be borrowed as an outlet target are 1 mg/m3 zinc (German hydrometallurgical zinc
  plants; Swiss cement kilns as lead plus zinc) and 5 mg/Nm3 dust (zinc melting, galvanizing kettles).
- A fence-line or deposition test is not a plausible compliance route for a studio: Ontario's 120
  µg/m3 and the German borrowed load of 329 µg/m2/day are set for smelter neighbourhoods.

### Gaps

- Japan's air rules were not retrieved; no open English or Japanese primary text was located in the
  searches run.
- The current Texas toxicity factor database supersedes the 2014 list saved here; the agency's own
  page says current values live in a database that was not retrieved.
- GB 25466-2010 has been replaced for air by GB 25466.1-2025, whose text was not retrieved.

## Measured zinc in workplace air

### Takeaway

Hot zinc work puts 0.1 to 6 mg/m3 of respirable zinc into a worker's breathing zone; the same tasks
measured as area samples are three to ten times lower. Pottery and art-studio measurements are three
orders of magnitude lower still, in the tens of µg/m3, but they are area samples taken without a
glaze being sprayed or a reduction firing being vented into the room.

### Cited findings

- CLAIM: In German iron and steel foundries up to 87 percent of respirable zinc measurements exceeded 0.1 mg/m3, with the melting of galvanized sheet named as the cause; the combined personal and area median was 0.233 mg/m3 (government institute report).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.26]: "Die Messdaten in Tabelle 10 zeigen, dass in Eisen- und Stahlgießereien bis zu 87 % der Messwerte in der A-Fraktion über dem MAK-Wert von 0,1 mg/m³ liegen. Ursächlich für die hohen Messwerte ist das Einschmelzen verzinkter Bleche."
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.27]: "stationär und an der Person 15 5 0 n. z. 13,3 0,233 1,647 2,309"
- CLAIM: In non-ferrous foundries up to 73 percent of measurements lay above the MAK values (government institute report; the elided words are the sector name "Nicht-Eisen-Metallgiessereien", which the source hyphenates across a line break so that it cannot be quoted verbatim).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.26]: "Die Messdaten in den Tabellen 8 und 9 zeigen, dass in [...] bis zu 73 % der Messwerte über den MAK-Werten liegen."
- CLAIM: In German non-ferrous foundry melting shops the respirable-zinc median was 0.153 mg/m3 with a 90th percentile of 1.37 mg/m3 (government institute report; combined personal and area evaluation by work area).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.26]: "Schmelzerei 35 19 2/5,7 0,01 40 0,153 1,37 1,78"
- CLAIM: Across German industry about 75 percent of all respirable-zinc measurements were below the MAK value, with exceedances concentrated in foundries, galvanizing plants and some welding workplaces (government institute article).
  QUOTE [Y-06-grdl-2013-zink-mega-expositionen p.1]: "lich, dass über alle Branchen hinweg fast 75 % der Messwerte unter dem MAK-Wert liegen. In einigen Branchen und Arbeitsbereichen kann der Wert von 0,1 mg/m3 für Zink und seine Verbindungen in der A-Fraktion"
- CLAIM: The institute states that the proposed 0.1 mg/m3 value evidently cannot be complied with in all areas (government institute article).
  QUOTE [Y-06-grdl-2013-zink-mega-expositionen p.1]: "proposed value of 0.1 mg/m³ evidently cannot be complied with in all"
- CLAIM: In a dedicated 2014-2017 German galvanizing measurement programme at enclosed, extracted kettles, personal respirable zinc had a median of 0.04 mg/m3, a 90th percentile of 0.19 and a maximum of 0.25 mg/m3, with 68 percent at or below 0.1 mg/m3 (peer-reviewed government institute article; columns: number of results, plants, percent at or below the limit, number below the limit of quantification, minimum, 50th, 90th, 95th percentile, maximum).
  QUOTE [Y-07-gefahrstoffe-2020-feuerverzinken-expositionen p.4]: "Zink und seine Verbindungen in der A-Fraktion, an der Person 31 30 68 0 0,0047 0,04 0,19 0,2 0,25"
- CLAIM: At the same kettles the inhalable fraction was entirely below 2 mg/m3, with a personal median of 0.18 and a maximum of 0.69 mg/m3 (government institute article).
  QUOTE [Y-07-gefahrstoffe-2020-feuerverzinken-expositionen p.4]: "Zink und seine Verbindungen in der E-Fraktion, an der Person 31 30 100 0 0,026 0,18 0,36 0,45 0,69"
- CLAIM: That programme measured hydrogen chloride from open pickling baths with a median of 0.56 and a maximum of 6.15 mg/m3 against a 3 mg/m3 limit, while enclosed pickling stayed below it (government institute article; same column order).
  QUOTE [Y-07-gefahrstoffe-2020-feuerverzinken-expositionen p.4]: "Vorbehandlung offen, an der Person, Salzsäure 18 18  89 2 0,24 0,56 2,94 4,95 6,15"
- CLAIM: At a United States tower galvanizer with kettles at 820 to 840 °F, personal zinc ran 0.10 to 0.49 mg/m3 (government health hazard evaluation).
  QUOTE [S-23-niosh-heta-93-1092-2461-unr-rohn-galvanizing p.14]: "The PBZ air sampling results for Zn ranged from 0.10 to 0.49 mg/m3, all well below the"
- CLAIM: At a structural galvanizer with no local exhaust on the kettles, the potman's zinc chloride fume exposure averaged 0.07 mg/m3 (government health hazard evaluation).
  QUOTE [S-24-niosh-heta-81-123-856-american-bridge-galvanizing p.6]: "for three samples is 0.07 mg/M3 (range 0.05 to 0. 10,"
- CLAIM: At a galvanized-tube mill with zinc-wire metallizing, 8-hour personal zinc oxide fume ranged from 0.27 to 2.8 mg/m3 and an area sample above the welder gave 1.8 mg/m3 (government health hazard evaluation).
  QUOTE [S-25-niosh-heta-92-140-2264-tl-irrigation-galvanizing p.12]: "Eight-hour TWA concentrations of zinc oxide fume ranged from 0.27 to 2.8 mg/m3 • Eight-hour TWA iron concentrations ranged from 0.003 to 0.02 mg/m3 • The GA sample above the welder had eight-hour TWA concentrations of 1.8 mg/m3 for zinc oxide fume"
- CLAIM: WHO's compilation gives typical airborne zinc of 0.19 to 0.29 mg/m3 when smelting zinc-bearing iron scrap, 0.90 to 6.2 mg/m3 at non-ferrous foundries and 0.076 to 0.101 mg/m3 in hot-dip galvanizing (intergovernmental criteria document; the saved text mis-decodes the en dashes).
  QUOTE [X-05-who-ehc221-zinc-2001 sec. 10 Conclusions]: "Typical airborne exposures observed include 0.19 [...] 0.29 mg/m3 during the smelting of zinc-containing iron scrap, 0.90 [...] 6.2 mg/m3 at non-ferrous foundries and 0.076 [...] 0.101 mg/m3 in hot-dip galvanizing facilities."
- CLAIM: WHO also records a brass foundry where personal zinc ranged from 4 µg/m3 to 0.732 mg/m3 depending on the work area, and a non-ferrous foundry whose respirable personal samples averaged 0.896 to 1.4 mg/m3 with maxima to 6.23 mg/m3, only 35 percent of collected zinc oxide being respirable and total zinc oxide reaching 20.2 mg/m3 at caster positions (intergovernmental criteria document).
  QUOTE [X-05-who-ehc221-zinc-2001 sec. 5.3 Occupational levels]: "The respirable fraction of personal air samples showed levels of 1.4 mg/m3 for assistant caster-top, 1.34 mg/m3 for assistant caster-pit, 0.896 mg/m3 for caster, and 1.240 mg/m3 for all casting positions; maximum values were 3.830 mg/m3, 6.230 mg/m3, 5.590 mg/m3 and 6.230 mg/m3, respectively. However, only 35% of the total collected zinc oxide was respirable. Total zinc oxide concentrations of up to 20.2 mg/m3 were measured for caster positions (Cohen & Powers, 1994)."
- CLAIM: German condensation-aerosol measurements put the main particle size of zinc fume from induction melting of scrap at 0.3 to 0.4 micrometres, at 0.190 to 0.287 mg/m3 of zinc (intergovernmental criteria document; the saved text mis-decodes the dashes and the micro sign, so they are elided).
  QUOTE [X-05-who-ehc221-zinc-2001 sec. 5.3 Occupational levels]: "Zinc concentrations detected during smelting of iron from scrap in induction furnaces averaged 0.190 [...] 0.287 mg/m3 (main particle size 0.3 [...] 0.4"
- CLAIM: In a brass foundry using induction furnaces poured at 2200 to 2280 °F, melters' breathing-zone zinc oxide was 5.909 and 0.830 mg/m3 on two samples (government health hazard evaluation; flattened table, the ninth and tenth values being zinc oxide in mg and mg/m3).
  QUOTE [S-12-niosh-hhe-75-182-334-new-england-foundry-1976 p.21]: "Melt N 5.95 . 71 .081 .114 .232 .327 4. 196 5.909 7.2 10. 14"
- CLAIM: At an art school melting 85 pounds of bronze containing 5 percent zinc in a crucible inside a kiln, no metals were detected on the filters, the detection limit for zinc being 0.002 mg per sample (government health hazard evaluation).
  QUOTE [S-43-niosh-hhe-75-12-321-cooper-union-school-of-art-1976 p.12]: "No metals were detected on any of the filters~ The lower limits of detection were 0.003 mg per sample for lead, 0.001 mg for copper, 0.020 mg for tin, and 0.002 mg for zinc."
- CLAIM: In a potter's shop NIOSH's surface wipes found 8,100 µg of zinc per 100 cm2 at the kiln hood corner against 310 on the raw-materials mixing table and 44 on the electric kiln lid (government health hazard evaluation; wipe locations in the quoted header order).
  QUOTE [F-13-niosh-hhe-pottery-shop-2008 p.38]: "Zinc 310 8100 trace 40 trace trace 44 trace trace 0.3 20"
- CLAIM: Spraying a zinc oxide nanoparticle wood sealant gave total aerosol of 96 mg/m3 as area samples and 84 mg/m3 personal, of which 2.4 percent was zinc, giving a 95 percent confidence interval for personal respirable zinc of 0.39 to 0.59 mg/m3 (peer-reviewed chamber study).
  QUOTE [Y-21-cooper2017-zno-nanoparticle-sealant-spray-sanding p.8]: "Spray application of the sealant generated total aerosol concentrations of 96 mg/m3 for area samples and 84 mg/m3 for personal samples (Table 1). Approximately 2.4% of the total aerosol mass concentration was zinc. The 95% confidence interval for personal exposure to respirable zinc was 0.39–0.59 mg/m3."
- CLAIM: German MAG welding, mostly on galvanized sheet, gave a personal respirable-zinc median of 0.0606 mg/m3 and a 90th percentile of 1.03 mg/m3, with only 53.9 percent at or below 0.1 mg/m3 (government institute report; personal sampling row).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.33]: "an der Person 167 79 11/6,6 0,01 53,9 0,0606 1,0325 1,578"
- CLAIM: Without capture at the source, personal respirable zinc in vehicle building had a median of 0.12 mg/m3 and a 90th percentile of 2.96 mg/m3; with capture the median fell to 0.0116 and the 90th percentile to 0.402 mg/m3 (government institute report; rows "without capture" and "with capture").
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.28]: "ohne Erfassung 12 9 2/16,7 0,001 41,7 0,12 2,956 3,807"
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.28]: "mit Erfassung 55 23 10/18,2 0,009 78,2 0,0116 0,402 0,624"
- CLAIM: Zinc electroplating baths, by contrast, kept all measurements below both MAK values, with a personal inhalable median of 0.0034 mg/m3 for acid zinc plating (government institute report).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.31]: "Verzinken, sauer 26 19 7/26,9 0,0019 100 0,0034 0,0364 0,0512"
- CLAIM: Soft soldering kept respirable zinc at or below about 0.05 mg/m3 at the 90th percentile (government institute report; personal sampling row).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.38]: "an der Person 11 10 5/45,5 0,0051 90,9 0,00217 * 0,0464 0,117"
- CLAIM: The German analytical limits of quantification for zinc run from 0.07 to 4.2 µg/m3 depending on sampler and method, so a room-air target of 0.1 mg/m3 is measurable with a wide margin (government institute report; columns: sampling system, sample volume, flow, filter diameter, then limits by method).
  QUOTE [Y-05-ifa-report-6-2013-zinkexpositionen-metallbranche p.22]: "Analysenmethode relative Bestimmungsgrenze in µg/m3 Zn F-AAS 0,07 0,20 0,67 1,9 3,4"

### Inferences

- Local exhaust is worth a factor of ten on breathing-zone zinc (0.12 to 0.0116 mg/m3 median in the
  vehicle-building data), which is the strongest argument in this thread for capturing kiln exhaust
  at the kiln rather than diluting a studio.
- The pottery-shop figures (12 to 18 µg/m3) sit a factor of five below even the German respirable
  value, so an electric kiln firing an ordinary glaze in a ventilated shop is not the hazard case;
  reduction firing, a leaking door, or deliberate fuming would be.

### Gaps

- No measurement of zinc in air was found for glaze spraying, tile or sanitaryware plants, enamellers
  or rubber compounding as such. The sanitary-pottery NIOSH study retrieved (silica follow-up at
  Woodbridge) contains no zinc data at all; the zinc oxide plant study Y-19 is a pigment blender,
  not a rubber works, although its product goes to rubber compounding.
- No size-resolved measurement of zinc fume around a kiln.

## Measured zinc in stack gas and at fence lines

### Takeaway

The only measurements close to ceramics are the Spanish cluster's: ZnO is a major constituent of the
particulate leaving both tile kilns and frit furnaces, and zinc is one of the ambient tracers of the
industry at about 50 ng/m3. Absolute zinc mass concentrations in a ceramic stack were not found in
any source; the nearest hard numbers are a foundry rotary furnace at 1.768 mg/Nm3 and a galvanizing
kettle at 6.2 mg/m3 raw and 0.017 cleaned.

### Cited findings

- CLAIM: ZnO is listed among the major elements, above 1 percent of the particulate, in the measured emissions of the tile firing stage and the frit melting stage, with PbO and arsenic in the firing stage traced to body and glaze raw materials (peer-reviewed measurement campaign).
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.10]: "The major elements (expressed as oxides) are those whose percentage in composition is higher than 1%, and the trace elements are those where the concentration is higher than 100 mg/kg."
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.15]: "Regarding the firing stage (emissions before the abatement system), the presence of PbO, As, and Zn compounds was associated with the raw materials used in body and glaze composition."
- CLAIM: The particulate leaving an uncontrolled tile kiln was almost entirely fine: 99.4 percent under 10 µm, 93.9 percent under 2.5 µm and 75.9 percent under 1 µm, at 160 to 210 °C (peer-reviewed measurement campaign).
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.9]: "Firing None 2 160–210 11 ± 5 99.4 93.9 75.9"
- CLAIM: A fabric filter with reagent injection on a kiln took total particulate below 5 mg/Nm3 at 140 to 160 °C (peer-reviewed measurement campaign).
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.9]: "Fabric filter + reagent 2 140–160 <5 81.6 59.2 41.7"
- CLAIM: Frit melting stacks carried 415 ± 318 mg/Nm3 uncontrolled and below 5 mg/Nm3 behind either a fabric filter or an electrostatic precipitator (peer-reviewed measurement campaign).
  QUOTE [Y-26-monfort2022-channeled-pm-emission-factors-ceramic p.9]: "Fabric filter 1 110–210 <5 83.1 61.1 43.5 Electrostatic precipitator 1 <5 88.0 67.5 49.2"
- CLAIM: Ambient zinc around the two European ceramic tile clusters was about 50 ng/m3 in Castelló and 53 to 76 ng/m3 in Modena as annual means, zinc being a tracer of ceramic emissions (peer-reviewed measurement study).
  QUOTE [Y-22-minguillon2013-air-quality-two-ceramic-tile-clusters p.11]: "Concentrations of Zn, identified as a tracer of ceramic emissions (Querol et al., 2007a), were relatively higher in Modena (50 ng/m3 of Zn in Castelló and 53-76 ng/m3 in Modena, as annual means)"
- CLAIM: Frit kilns in that cluster were all fitted with fabric filters or electrostatic precipitators by 2008, and lead and thallium in ambient air were still attributed partly to frit manufacture (peer-reviewed measurement study).
  QUOTE [Y-22-minguillon2013-air-quality-two-ceramic-tile-clusters p.11]: "The emissions from frit kilns include these elements (Celades, 2012) even though all the frit kilns were equipped with abatement systems (fabric filters or electrostatic precipitators) in 2008."
- CLAIM: A 1.4 tonne/h rotary furnace melting cast iron without flue-gas cleaning, at 9,000 Nm3/h, emitted 1.768 mg/Nm3 of zinc beside 220 mg/Nm3 of dust (European reference document).
  QUOTE [S-20-eu-sf-bref-2005 p.144]: "Zinc (mg/Nm³) 1.768 Iron (mg/Nm³) 64.63"
- CLAIM: Above an unextracted zinc bath surface a German study measured 44.5 mg/m3 of zinc and 384.6 mg/m3 of dust (European reference document; columns As, Cd, Pb, Zn, NH4+, Cl-, dust).
  QUOTE [S-27-eu-fmp-bref-2001 p.420]: "surface without air extraction 106.9 117.2 125.3 44.5 197.9 14.3 384.6"
- CLAIM: European batch galvanizing emits 40 to 600 g of dust per tonne from the zinc pot, with an extracted gas volume of 1,500 to 12,000 m3 per tonne (European reference document; the extracted-gas range is printed with a doubled dash).
  QUOTE [S-27-eu-fmp-bref-2001 p.390]: "Emissions to air from zinc pot: a Dust Zinc Hydrogen chloride Lead 40 –600 negligible g/t 10–100(4)"
  QUOTE [S-27-eu-fmp-bref-2001 p.390]: "(suction hoods, encapsulation etc.) 1500 - -12000  (3) m3/t"
- CLAIM: The United States emission-factor compilation gives 2.5 kg of uncontrolled particulate per Mg of zinc used in galvanizing (government compilation).
  QUOTE [S-01-ap42-12-14-secondary-zinc-1995 p.5]: "Galvanizingd (SCC 3-04-008-05) 2.5 C a Factors are for kg/Mg of zinc used, except as noted."
- CLAIM: Behind a fabric filter, a frit smelting furnace still emits 1.2 x 10-4 lb of zinc per ton of feed, an order of magnitude above its lead factor (government compilation).
  QUOTE [D-07-ap42-11-14-frit p.4]: "Smelting furnace with fabric filter fluorides 0.88 [...] lead 9.6 x 10-6 [...] zinc 1.2 x 10-4"
- CLAIM: Around a lead and zinc smelter in Germany, zinc deposition at the nearest assessment points reached 1,579 and 452 µg/m2/day in 2021 against a five-year area mean of 1,396 and 611, exceeding the borrowed 329 µg/m2/day threshold (state government report; columns: assessment point, then 2021, 2020, 2019, 2018, 2017, 2016 and the 2016-2020 mean).
  QUOTE [Y-15-niedersachsen-nordenham-2021-immission p.27]: "NM4.4 1579 1868  1447 1463 996 1206 1396"
  QUOTE [Y-15-niedersachsen-nordenham-2021-immission p.27]: "NM4.5 452 651  499 370 724 810 611"
- CLAIM: Most of that monitoring network stayed below the threshold, with residential points at 40 to 300 µg/m2/day (state government report).
  QUOTE [Y-15-niedersachsen-nordenham-2021-immission p.17]: "Wie aus den Tabellen 8 und 9 erkennbar, wird dieser Wert vor allem an den hüttennahen Messpunkten NM4.4 und NM4.5 überschritten. An allen anderen Messpunkten liegt die Zink-Deposition unterhalb dieses Schwellenwertes."
- CLAIM: Ambient zinc 1.5 miles from a smelter averaged 5 µg/m3 over a year with 24-hour values from 0.27 to 15.7 µg/m3, while general United States air is below 1 µg/m3 (government toxicological profile).
  QUOTE [X-04-atsdr-2005-tox-profile-zinc p.183]: "Ragaini et al. (1977) detected high annual mean concentrations of zinc in ambient air of 5 µg/m3. The 24-hour values for zinc ranged from 0.27 to 15.7 µg/m3; the average lead and cadmium concentrations at this smelter site were 11 and 0.8 µg/m3"
- CLAIM: The ceramics reference document identifies zinc among the elements characterising glazing dust and gives an uncleaned emission factor of about 0.5 g of dust per kg of glaze processed at about 30 °C (European reference document).
  QUOTE [B-01-bref-ceramics-2007 p.145]: "The dust arising in glazing and glaze preparation is characterised by the presence of silicon, boron, zirconium, sodium, lead, lithium, potassium, barium, calcium, magnesium, zinc and aluminium. The emission flowrate is about 5 Nm3 air/kg processed glaze and the emission factor is about 0.5 g dust/kg processed glaze, referring to uncleaned off-gas."
- CLAIM: Sludge from tile-plant waste water treatment, which is largely glaze washings, holds 1 to 8 percent ZnO, bounding the zinc inventory that passes through a glazing line (European reference document; ranges in weight percent).
  QUOTE [B-01-bref-ceramics-2007 p.147]: "SiO2 40 – 60 K2O 0.5 – 3.0 Al2O3 5 – 15 TiO2 0 – 7 B2O3 0 – 10 ZnO 1 – 8"

### Inferences

- Because ZnO is a major element of the measured kiln-firing particulate and that particulate is 76
  percent below 1 µm, a zinc capture stage on a kiln is a submicrometre particulate problem, the same
  duty as the tin work of rounds 2 and 3.
- Taking 1 mg/m3 (German zinc-plant limit, Swiss cement-kiln lead-plus-zinc limit) as the outlet
  target and the 5 mg/Nm3 dust levels of zinc melting and galvanizing as the practical benchmark
  gives a design window; a studio kiln's uncontrolled firing-stage particulate of about 11 mg/Nm3
  would need roughly a tenfold reduction to reach it if its zinc fraction were high.

### Gaps

- No source gives a zinc mass concentration in mg/Nm3 measured in a ceramic kiln stack, nor any
  measurement at a pottery fence line. Y-26 gives composition qualitatively and total particulate
  quantitatively, but no elemental concentrations.
- No study quantifies zinc in soil, dust or vegetation around a ceramic works. The Castelló soil work
  located through searching addresses Cd, Ni, Pb and Sb, and its full text was not retrieved for zinc.

## Does any rule treat zinc from ceramic kilns or studio pottery?

### Takeaway

No. Four primary texts were checked directly and none imposes a zinc requirement on a ceramic kiln:
the United States area-source rule (metals limited to Cr, Pb, Mn, Ni, studios excluded), China's
ceramics standard (Pb, Cd, Ni, F, Cl), the Swiss ordinance (ceramic kilns: F, NOx, organics only) and
the German air rule (no zinc in the dust-metal classes, no zinc in the deposition table).

### Cited findings

- CLAIM: EPA's area-source rule for clay ceramics names only chromium, lead, manganese and nickel as the metals of concern and excludes artisan potters and art studios from the category (United States regulation; quoted above in full under emission limits).
  QUOTE [F-08-40cfr63-RRRRRR sec. 63.11454 definitions]: "Clay ceramics metal HAP means an oxide or other compound of chromium, lead, manganese, or nickel"
- CLAIM: EPA's final rule records that acid gases are the predominant hazardous air pollutant from brick and clay ceramics kilns, at 99.3 percent of the total, which is consistent with metals carrying no kiln limit (United States rulemaking).
  QUOTE [C-25-fr-2015-bscp-neshap-final sec. I.C health effects]: "represent the predominant HAP emitted by BSCP and clay ceramics kilns, accounting for 99.3 percent of the total HAP"
- CLAIM: The Swiss ordinance's ceramic-kiln section sets only an oxygen reference, a fluorine mass flow of 250 g/h, a nitrogen oxide limit and an organics limit (national regulation).
  QUOTE [Y-14-swiss-lrv-814-318-142-1 p.37]: "Die Emissionen von Fluorverbindungen, angegeben als Fluorwasserstoff, dürfen 250 g/h nicht überschreiten."

### Inferences

- A zinc capture stage on a studio kiln is a voluntary health measure, not a compliance measure, and
  should therefore be sized against the occupational numbers (0.1 to 5 mg/m3 in room air) rather than
  against any stack limit.

### Gaps

- No permit for a pottery, school or art studio was retrieved that names zinc.

## What this changes for the kiln design (my reasoning, not sourced fact)

- **Room-air target.** Design to keep studio air below 0.1 mg/m3 of respirable zinc, the German MAK
  value [Y-05 p.4], not the 5 mg/m3 United States limit [Y-08]. The justification is first-hand: the
  controlled human study shows airway inflammation at 0.5 mg/m3 and systemic effects plus fever from
  1.0 mg/m3 over 4 hours [Y-02; Y-01], and about 78 percent of inhaled 48-nm ZnO deposits [Y-01
  Table 4]. These numbers transfer well, because the chamber aerosol (48 to 86 nm flame-generated
  ZnO) is close to what a kiln would make; what does not transfer is the exposure pattern, since a
  potter fires a few times a month rather than for a shift at a time.
- **Outlet target.** 1 mg/m3 of zinc is the only stack number written for zinc in any rule reachable
  here [R-07 5.4.3.3a; Y-14 p.36], and 5 mg/Nm3 of dust is the practical benchmark for zinc melting
  and galvanizing kettles [R-06 Table 37; R-07 5.4.3.9.1; Y-14 p.44]. Both were written for plants
  running continuously at high mass flow; for a studio they are benchmarks, not obligations.
- **The duty is submicrometre.** ZnO is a major element of measured tile-kiln firing particulate and
  that particulate is 93.9 percent under 2.5 µm and 75.9 percent under 1 µm [Y-26 p.9, p.10], and
  zinc oxide fume is given as 0.01 to 0.4 µm [S-22 p.22]. This is the same collector class the tin
  rounds settled on; nothing here argues for a different device.
- **Capture beats dilution by about tenfold.** Personal respirable zinc fell from a median of 0.12 to
  0.0116 mg/m3 when source capture was present in German vehicle building [Y-05 p.28], and a bag
  filter on a galvanizing kettle took zinc from 6.2 to 0.017 mg/m3 while chloride went only from 7.4
  to 2.7 [S-27 p.420]. The second number is the warning for salt and soda firing: a dry filter takes
  the zinc and passes the chloride, so the wet stage still has to be there.
- **Fuming and chloride work carry a five-times tighter limit.** Zinc chloride fume is limited at
  1 mg/m3 with a 2 mg/m3 short-term value [Y-09; F-01; F-63 p.21] and produces respiratory distress
  at 4.8 mg/m3 in 30 minutes [Y-11]. Any deliberate chloride work with zinc in the kiln should be
  treated like the stannous-chloride duty case of round 3, not like an oxidizing firing.
- **What the existing studio evidence does and does not say.** The only kiln-side measurement is 12 to
  18 µg/m3 of zinc in a potter's shop [F-13 p.15], which is reassuring, but the same evaluation found
  8,100 µg of zinc per 100 cm2 wiped from the kiln hood corner against 44 on the kiln lid [F-13 p.38],
  which says the zinc was leaving the kiln and depositing nearby. Area air at a desk is the wrong
  measurement for this question; a personal sample on the potter during a reduction firing is the
  right one.
- **No regulatory driver.** Nothing requires zinc control on a studio kiln [F-08; Y-25 p.12; Y-14
  p.37; R-07 4.5.1]. The design case is the operator's own lungs during unloading and during
  reduction, where the room, not the stack, is where the number matters.

## Sources table (new, this thread)

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence statement found | Type |
|---|---|---|---|---|---|---|---|
| Y-01 | Monsé C. et al. Concentration-dependent systemic response after inhalation of nano-sized zinc oxide particles in human volunteers. Part Fibre Toxicol 15:8. PMC5808398 | 2018 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC5808398/fullTextXML | curl | 6,946 | Creative Commons Attribution 4.0 International License | peer-reviewed |
| Y-02 | Monsé C. et al. Airway inflammation after inhalation of nano-sized zinc oxide particles in human volunteers. BMC Pulm Med 19:266. PMC6937648 | 2019 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC6937648/fullTextXML | curl | 6,240 | Creative Commons Attribution 4.0 International License | peer-reviewed |
| Y-03 | Monsé C. et al. Health effects after inhalation of micro- and nano-sized zinc oxide particles in human volunteers. Arch Toxicol 95:53-65. PMC7811523 | 2021 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC7811523/fullTextXML | curl | 8,001 | Creative Commons Attribution 4.0 International License | peer-reviewed |
| Y-05 | Bagschik U. et al. IFA Report 6/2013, Zinkexpositionen in der Metallbranche. DGUV, Berlin | 2013 | https://publikationen.dguv.de/widgets/pdf/download/article/2798 | curl | 14,493 | not determined | government |
| Y-06 | Bagschik U. et al. Zinkexpositionen in der Metallbranche. Gefahrstoffe - Reinhaltung der Luft 73(9):351-356 | 2013 | https://presse.dguv.de/medien/ifa/de/pub/grl/pdf/2013_164.pdf | curl | 4,087 | not determined | government institute article |
| Y-07 | Poppe M., Heinl D., Voßberg A., Monsé C., Gabriel S. Feuerverzinken - Ermittlung und Beurteilung von Gefahrstoffexpositionen. Gefahrstoffe 80(1-2):47-52 | 2020 | https://presse.dguv.de/medien/ifa/de/pub/grl/pdf/grl_2020_001.pdf | curl | 3,704 | not determined | government institute article |
| Y-08 | OSHA 1989 Final Rule on Air Contaminants Project documentation, zinc oxide (54 FR 2332), as archived by CDC | 1989 | https://archive.cdc.gov/www_cdc_gov/niosh/pel88/1314-13.html | curl | 628 | not determined | government (complete short document) |
| Y-09 | Same, zinc chloride fume (CAS 7646-85-7) | 1989 | https://archive.cdc.gov/www_cdc_gov/niosh/pel88/7646-85.html | curl | 445 | not determined | government (complete short document) |
| Y-10 | NIOSH, Documentation for Immediately Dangerous to Life or Health Concentrations: zinc oxide | n.d. (references to 1989) | https://www.cdc.gov/niosh/idlh/1314132.html | curl | 860 | not determined | government (complete short document) |
| Y-11 | NIOSH, same series: zinc chloride fume | n.d. (references to 1989) | https://www.cdc.gov/niosh/idlh/7646857.html | curl | 866 | not determined | government (complete short document) |
| Y-12 | Verordnung zur Einführung einer Bundes-Bodenschutz- und Altlastenverordnung (BBodSchV), 9 July 2021 | 2021 | https://www.gesetze-im-internet.de/bbodschv_2023/BJNR271600021.html | curl | 14,667 | not determined | government (regulation) |
| Y-13 | Ontario Ministry of the Environment, Conservation and Parks. Ontario's Ambient Air Quality Criteria, sorted by contaminant name, 1 May 2020 | 2020 | https://files.ontario.ca/mecp-ambient-air-quality-criteria-list-en-2020-05-01.pdf | curl | 6,587 | not determined | government (criteria list) |
| Y-14 | Luftreinhalte-Verordnung (LRV), SR 814.318.142.1, consolidated 1 January 2024 | 1985, consolidated 2024 | https://www.fedlex.admin.ch/filestore/fedlex.data.admin.ch/eli/cc/1986/208_208_208/20240101/de/pdf-a/fedlex-data-admin-ch-eli-cc-1986-208_208_208-20240101-de-pdf-a.pdf | curl | 23,066 | not determined | government (regulation) |
| Y-15 | Niedersächsisches Landesamt, ZUS LLGS. Immissionsmessprogramm Nordenham 2021, Bericht 43-22-BI-004 | 2022 | https://www.umwelt.niedersachsen.de/download/193310/Bericht_Nordenham_2021.pdf | curl | 7,193 | not determined | government |
| Y-16 | Texas Commission on Environmental Quality, Effects Screening Levels list (copy of March 2014), as hosted in the EPA January 2021 snapshot | 2014 | https://19january2021snapshot.epa.gov/sites/static/files/2015-02/documents/tceq_effects_screening_levels_copy_of_mar2014.pdf | curl | 75,396 | not determined | government (screening list) |
| Y-17 | GB 25466-2010, Emission standard of pollutants for lead and zinc industry (Chinese) | 2010 | https://www.mee.gov.cn/ywgz/fgbz/bz/bzwb/shjbh/swrwpfbz/201010/W020130129575860395628.pdf | curl | 1,332 | not determined | standard |
| Y-18 | Martin C.J., Le X.C., Guidotti T.L. et al. Zinc exposure in Chinese foundry workers. Am J Ind Med 35:574-580 | 1999 | https://stacks.cdc.gov/view/cdc/190584/cdc_190584_DS1.pdf | curl | 4,364 | not determined | peer-reviewed |
| Y-19 | NIOSH Health Hazard Evaluation Report HETA 81-356-1183, Sherwin-Williams Company, Coffeyville, Kansas | 1982 | https://www.cdc.gov/niosh/hhe/reports/pdfs/81-356-1183.pdf | curl | 8,133 | not determined | government |
| Y-20 | NIOSH Health Hazard Evaluation Report HETA 82-061-1152, Neoplan USA Corporation, Lamar, Colorado | 1982 | https://www.cdc.gov/niosh/hhe/reports/pdfs/82-61-1152.pdf | curl | 3,077 | not determined | government |
| Y-21 | Cooper M.R. et al. Inhalation exposure during spray application and subsequent sanding of a wood sealant containing zinc oxide nanoparticles. J Occup Environ Hyg 14(7):510-522 | 2017 | https://stacks.cdc.gov/view/cdc/210328/cdc_210328_DS1.pdf | curl | 5,738 | not determined | peer-reviewed |
| Y-22 | Minguillón M.C. et al. Air quality comparison between two European ceramic tile clusters. Atmos Environ (author copy in the Universitat Jaume I repository) | 2013 | https://repositori.uji.es/server/api/core/bitstreams/1f6a5b4e-d14b-404d-b0e2-05f12e9b37dd/content | curl via repository API | 8,066 | not determined | peer-reviewed |
| Y-24 | Defra, Process Guidance Note 2/07(13): Statutory guidance for zinc and zinc alloy processes, revised July 2013 | 2013 | https://assets.publishing.service.gov.uk/media/5a7fff9fed915d74e622bdff/zinc-and-zinc-alloy-processess-process-guidance-note-2-07_13_.pdf | curl | 7,114 | Open Government Licence | government |
| Y-25 | GB 25464-2010, Emission standard of pollutants for ceramics industry (Chinese) | 2010 | https://www.mee.gov.cn/ywgz/fgbz/bz/bzwb/shjbh/swrwpfbz/201010/W020130128405783043250.pdf | curl | 1,637 | not determined | standard |
| Y-26 | Monfort E., Gimeno E. et al. Channeled PM10, PM2.5 and PM1 emission factors associated with the ceramic process and abatement technologies. Int J Environ Res Public Health 19:9652 | 2022 | https://repositori.uji.es/server/api/core/bitstreams/f91e5db8-2332-486c-9e1c-59fcb4c642dd/content | curl via repository API | 11,905 | not determined | peer-reviewed |

Y-04 (Beckett 2005) was allocated an ID before the fetch failed; no such file exists and nothing is
cited from it. Y-23 (Vicente 2011, PM10 and heavy metals in a ceramic cluster) was downloaded,
extracted, found to contain no zinc data, and deleted.

## Excluded - full text not retrieved

- European Union Risk Assessment Report, zinc oxide, Part II Human Health, final report May 2008
  (rapporteur the Netherlands). ECHA document URLs returned HTML stubs to curl and HTTP 403 to
  WebFetch; no JRC repository copy was found. UNVERIFIED LEAD: secondary sources say its worker
  conclusion was "risk concern limited" and that it was used by the Danish group in 2021.
- NFA (Denmark) 2021, "Zinc oxide: Scientific basis for setting a health-based occupational exposure
  limit" (Hadrup et al.), and the Danish Working Environment Authority's committee response.
  nfa.dk and at.dk did not answer curl or WebFetch on three attempts over two sessions.
  UNVERIFIED LEAD: search results say it proposes 0.05 mg/m3 ZnO from the 0.5 mg/m3 no-effect
  concentration with an assessment factor of five; the factor of five itself is confirmed first-hand
  in S-34 and is quoted above.
- Beckett W.S. et al., Comparing inhaled ultrafine versus fine zinc oxide particles in healthy
  adults. Am J Respir Crit Care Med 171:1129-1135 (2005). Europe PMC returns HTTP 500 for
  PMC2718443 full text on both attempts; the record is marked not open access.
- DFG MAK documentation for zinc and its inorganic compounds (2009/2012). Wiley's MAK Collection PDF
  returned HTTP 403 to curl; no open publisher copy was located.
- Safe Work Australia evaluation report for zinc oxide (dust and fume) and the December 2026
  Workplace Exposure Limits list. safeworkaustralia.gov.au did not answer curl.
- GB 25466.1-2025, the replacement air standard for the lead and zinc industry: only notices, not the
  standard text, were found on the ministry site.

## Looked for, not found

- A measured zinc concentration (mg/Nm3) in any ceramic kiln or frit furnace stack. Routes tried:
  web search for Castellón and Sassuolo frit and kiln stack metals; the Universitat Jaume I
  repository's discovery API with three different query sets; the ceramics reference document
  (B-01, grep for zinc and Zn); AP-42 ceramics chapters (B-07, B-72). Found composition
  (ZnO a major element) and total particulate, never an elemental concentration.
- Zinc in air at glaze spraying, tile, sanitaryware or enamelling plants. Routes tried: web search
  with and without "personal sampling"; stacks.cdc.gov results followed (the sanitary-pottery study
  retrieved contains no zinc); the German MEGA sector tables (Y-05) cover only metal industries.
- An official SCOEL recommendation for zinc oxide. Routes tried: direct web search; the ECHA
  document hits that search returned, all of which refused plain curl.
- Japanese air emission or ambient standards naming zinc. One search; no open primary text surfaced.
- Soil, dust or vegetation zinc around a ceramic works. Routes tried: web search for Castellón and
  Sassuolo soil heavy metals; Y-23 was downloaded and discarded as containing no zinc data.
- A rubber-compounding workplace zinc measurement. Y-19 is a pigment blender whose product goes to
  rubber compounding, which is the nearest thing found.
- Zinc in the NIOSH school-ceramics evaluation (F-14): zinc appears only as a detection flag with no
  concentration.

## Refusals and denials

No web search was refused on policy grounds and no permission prompt was denied in this thread.
Military smoke literature was not searched, per the protocol. Host-level refusals (403 or no
response) are listed under "Excluded" above.

## Quote checker

Run with the round-3 text directory appended, because 40 of the quotes cite round-3 IDs (N- to T-),
which protocol rule 3 permits but whose folder the rule-8 command line omits:

`checkquotes.py "<notes>" "Zinc loss and capture in kilns/sources/text" "Tin loss rates and fume capture/sources/text" "Kiln volatile metal capture/sources/text" "Tin fume in hot metal processes/sources/text"`

```
Zinc loss and capture in kilns/zinc_exposure_limits_and_measurements.md: 154 quotes, 154 verified, 0 failed
```

Run exactly as rule 8 writes it, without that fourth directory, it reports
`154 quotes, 114 verified, 40 failed`, every failure being "NO SOURCE TEXT FILE" for a round-3 ID
(P-29, S-12, S-18, S-20, S-21, S-22, S-23, S-24, S-25, S-26, S-27, S-34, S-43, R-06, R-07).
Adding the fourth path resolves all of them; no quote was edited to make that happen.

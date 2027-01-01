# Metal-fume collectors from welding, cutting, thermal spray and metal additive manufacturing (thread Q)

Scope: hardware that captures and filters metal fume, tested efficiency, sizing, limits, hazards, cost, with attention to units of roughly 100 to 3000 m3/h. Source IDs are the full file stems in `sources/text/`. Page numbers are the `===== PAGE n =====` index of the saved text, not printed page numbers. Several sources are scanned reports whose text layer contains optical-character-recognition errors; quotations reproduce those errors exactly. "CALC" lines are unit conversions or simple ratios of the quoted numbers directly above. Sections headed "Inferences" and "What this changes for the kiln design" are my reasoning, not sourced findings.

Abbreviations: ESP = electrostatic precipitator; HEPA = high-efficiency particulate air filter; LEV = local exhaust ventilation; MAG/MIG/GMAW = gas-shielded metal arc welding with wire; SMAW = stick (shielded metal arc) welding; DF = decontamination factor (inlet divided by outlet); cfm = cubic feet per minute (1 cfm = 1.699 m3/h); wg = water gauge.

## Decision numbers

- CLAIM: The German certification test for welding-fume separators draws real fume from a MAG welding process through the unit, measures fume concentration in raw and clean air, and requires a separation efficiency of at least 99 % for units meant for carcinogenic (chromium(VI), nickel) fume.
  QUOTE [Q-09-ifa-gs-ifa-m03-pruefgrundsatz p.5]: "Dabei wird mit dem zu prüfenden Baumuster Schweißrauch abgesaugt, der durch einen MAG-Schweißprozess generiert wird. In der Rohluft und in der Reinluft des Baumusters werden die Schweißrauchkonzentrationen bestimmt. Der Abscheidegrad wird aus den gemessenen Konzentrationen berechnet. Unter den Prüfbedingungen muss das Baumuster einen Abscheidegrad von wenigstens 99 % aufweisen."
- CLAIM: A pulse-cleaned pleated-cartridge collector tested by NIOSH on stick and flux-cored welding fume averaged 0.193 percent penetration with precoated elements at low filter velocity and 0.545 percent without precoat (pilot test at a welding training centre; media area is quoted in section 3).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.34]: "Low filter velocity, not precoated - 0 .545 percent. precoated - 0. 193 percent. High filter velocity, not precoated - 0.432 per cent. precoated - 0.399 percent"
- CLAIM: The low and high filter velocities in that cartridge test were 0.25 and 0.38 m/min.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.88]: "changing the filter velocity from 0.25 m/min (0.82 ft/min) to 0.38 m/min (1 .25 ft/min) did not significantly change the average penetration, although the average differential pressure doubled."
- CALC: flow through the tested cartridge collector = 0.25 m/min x 111.6 m2 x 60 = 1,674 m3/h at low velocity and 0.38 m/min x 111.6 m2 x 60 = 2,544 m3/h at high velocity; 0.25 m/min = 0.42 cm/s, 0.38 m/min = 0.63 cm/s ; inputs from the QUOTE lines directly above (area from Q-14 p.87, quoted in section 3).
- CLAIM: A new cartridge element without precoat let almost 5 percent of the welding fume through at first and needed about 16 days of operation to settle at 0.50 percent.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.88]: "for filter elements without precoat, the initial penetration was almost 5 percent and it took approximately 16 days of operation before equilibrium penetration was reached at 0.50 (Figure 27)."
- CLAIM: Precoated cartridge elements started at about 0.40 percent penetration, close to their equilibrium of 0.20 percent at low filter velocity.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.88]: "For precoated filters, the initial penetration was approximately 0.40 percent, close to the equilibrium penetration of 0.20 percent for the low filter vel ocity."
- CLAIM: A commercial two-stage (low-voltage) ESP let through 19.71 percent of welding fume in one pass and 8.85 percent with two passes in series (same NIOSH pilot test; unit rating quoted in section 3).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.32]: "The average two pass penetration was 8.85 percent and the average one pass penetration was 19.71 percent unde r normal operation."
- CLAIM: In a plant recirculation system an ESP measured 96 percent on stick-welding fume just after the manufacturer serviced it and a mean of 76 percent two weeks later (field evaluation relayed by NIOSH).
  QUOTE [Q-38-niosh-79-143a-recirculation-validation-v1 p.196]: "indicated a cleaning efficiency of 96 percent. Two weeks later, however, a series of 8 efficiency measurements indicated that the mean efficiency had dropped to 76 percent."
- CLAIM: A single pulse-cleaned cartridge filter on stainless-steel flame-cutting fume held a decontamination factor of 3000-4000, and the HEPA filter behind it showed no pressure-drop rise in 600 minutes of cutting (UK decommissioning rig; cartridge area and flow are quoted in section 3).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.19]: "No change in the pressure drop of the HEPA unit downstream of the cartridge filter was observed at 600 minutes cutting. The overall DF (decontamination factor) of the cartridge filter was measured to be 3000-4000 during this period - an efficiency of greater than 99%."
- CALC: filter face velocity of that cartridge = 1250 m3/h / 20 m2 = 62.5 m/h = 1.04 m/min = 1.74 cm/s ; inputs from Q-24 p.18 quoted in section 3.
- CLAIM: A small bag filter on stainless-steel cutting fume (oxypropane torch with iron/aluminium powder injection) rose from 20 to 410 mm of water pressure drop after collecting only about 52 g of fume (its flow and its inlet and outlet concentrations are quoted in sections 2 and 3).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.40]: "The pressure drop increased from 20 to 410 mm of water; the declogging of pre-filter resulted in a collection of dust mass of 52 g"
- CLAIM: A small two-stage ESP clogged after receiving about 86 g of the same cutting fume (its efficiency in that run is quoted in section 2).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.37]: "calculated total mass of dust received by the pre-filter was about 86 g"
- CLAIM: The main HEPA filters of the cutting enclosure, without an effective prefilter, had to be replaced three times in nine cutting experiments.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.23]: "The main bank of HEPA filters in HERO had to be replaced three times during the series of nine experiments."
- CLAIM: INRS advises lowering filtration velocity for welding and metal-spraying fume by enlarging the filter area, by a factor of 10 in some cases.
  QUOTE [Q-35-inrs-ed6181 p.20]: "il est préconisé, aux concentrations élevées, de diminuer les vitesses de filtration (filtration sur les procédés de soudage, de métallisation, etc.). Ceci est obtenu en augmentant la surface de filtration, d’un facteur 10 dans certains cas."
- CLAIM: Standard paper-media cartridges accept gas up to about 95°C (EPA fact sheet).
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.2]: "Standard cartridges utilizing paper filter media can accommodate gas temperatures up to about 95°C (200°F) (EPA, 1998b)."
- CLAIM: EPA's capital cost for a pulse-jet cartridge collector, without fan or ductwork, is $7 to $13 per scfm (dollar year and unit sizes are quoted in section 6).
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.3]: "a. Capital Cost:  $15,000 to $28,000 per sm3/s ($7 to $13 per scfm)"
- CLAIM: California's regulatory estimate for a complete thermal-spray dry cartridge system with 6,000 square feet of media (collector, 20 hp blower, ducting, hood, booth, installation, permit) was $109,488, of which the dust collector itself was $24,436 and the 24 cartridges $90 each.
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.4]: "Estimated Equipment Costs for a Dry Cartridge Filter System with 6,000 Square Feet of Filter Media* Item Estimated Cost 20 hp Blower $4,654 Control Panel $3,635 Dust Collector $24,436 Other Equipment $3,248 Duct Work $21,650 Dry Cartridge Filters, 24 filters at $90 each $2,338 Hood $7,036 Booth $20,443 Installation $16,616 Freight $3,200 Permit Fee $2,232 Total  $109,488"
- CLAIM: A portable welding-fume extractor retailed for $2,875 (United States; CPWR evaluation).
  QUOTE [Q-08-cpwr-lincoln-xtractor-lev p.3]: "The Lincoln X-Tractor Portable LEV retails for $2,875."
- CLAIM: Water-curtain booths on thermal spraying are credited with 70% to 90% control efficiency (California regulator's summary, not a test).
  QUOTE [Q-05-carb-thermal-spray-isor p.53]: "Water curtain booths can have a relatively low control efficiency (70% - 90%)."
- CLAIM: In a French aluminium plant a venturi wet dust suppressor followed by a sodium-hydroxide scrubber exploded when hot aluminium/zinc dust fell into the caustic sump and generated hydrogen.
  QUOTE [Q-28-aria-50150 accident summary]: "Metal dust came off, reacted with the sodium hydroxide at the bottom of the column, and produced hydrogen. As the dust was hot, it provided the activation energy needed to ignite the hydrogen."
- CLAIM: A welding-fume extraction unit caught fire in service because blocked filters let metal particles build up, oxidize and heat (the supplier's blocked-filter reading is quoted in section 4).
  QUOTE [Q-40-imca-fire-welding-fume-extraction safety flash]: "it was found that the filters were blocked which allowed metal particles to build up, oxidize on the filter surfaces, heat up and eventually lead to a fire"
- CLAIM: OSHA's welding ventilation table (columns: welding zone, minimum air flow in cubic feet/minute, duct diameter in inches) sets 150 for a hood 4 to 6 inches from the arc and 275 at 6 to 8 inches.
  QUOTE [Q-22-ecfr-29cfr1910-252 1910.252(c)(3)(i) table]: "4 to 6 inches from arc or torch 150 3 6 to 8 inches from arc or torch 275"
- CALC: 150 cfm x 1.699 = 255 m3/h; 600 cfm x 1.699 = 1,019 m3/h ; inputs from the QUOTE line directly above and the 600 cfm row quoted in section 5.

## 1. Test standards and what they require

### Takeaway
The only efficiency standard written for metal fume itself is the welding-fume separator series (ISO 15012-1, now EN ISO 21904-1/-2): the unit is challenged with real MAG welding fume and must separate at least 99 % by concentration to carry class W3, or 95 % for non-carcinogenic fume in the German scheme. That is a modest bar compared with HEPA classes; INRS recommends H14 for nanomaterial work, and the standards say nothing about gases.

### Cited Findings
- CLAIM: Class W3 for welding-fume separation equipment means at least 99% separation efficiency (IFA/DGUV flyer).
  QUOTE [Q-04-dguv-ifa-w3-flyer p.3]: "The W3 welding fume separation class indicates that the equipment exhibits a separation efficiency of at least 99%."
- CLAIM: EN ISO 21904-1 also requires a warning signal on low air flow, low dust release during filter replacement and prescribed content of the operating instructions (IFA/DGUV flyer).
  QUOTE [Q-04-dguv-ifa-w3-flyer p.3]: "EN ISO 21904-1 describes numerous other requirements to be met by the equipment. These include activation of a warning signal when the specified minimum air volume flow rate is violated; requirements for low dust release during filter replacement; and requirements concerning the content of the operating instructions."
- CLAIM: German law prohibits returning captured air to the workroom when it contains carcinogenic, mutagenic or reprotoxic substances, with exceptions for recognized equipment (IFA/DGUV flyer).
  QUOTE [Q-04-dguv-ifa-w3-flyer p.2]: "prohibits the recirculation of captured and purified air to the work area when the captured air contains carcinogenic, mutagenic or reprotoxic (CMR) substances."
- CLAIM: In the IFA test principle, the separator under test extracts fume from a MAG welding process; fume concentration is measured in raw and clean air; at least 99 % is required for separators intended for chromium(VI) or nickel fume.
  QUOTE [Q-09-ifa-gs-ifa-m03-pruefgrundsatz p.5]: "Unter den Prüfbedingungen muss das Baumuster einen Abscheidegrad von wenigstens 99 % aufweisen."
- CLAIM: Separators for fume not classed as carcinogenic (for example from unalloyed steel) must reach at least 95 % measured to DIN EN ISO 15012-1, or alternatively meet filter requirements set in another part of the standard (IFA test principle).
  QUOTE [Q-09-ifa-gs-ifa-m03-pruefgrundsatz p.5]: "müssen einen Abscheidegrad von wenigstens 95 % aufweisen (gemessen nach DIN EN ISO 15012-1)"
- CLAIM: For hoods, funnels and flange plates the test requires at least 0.4 m/s air velocity at a defined distance at the manufacturer's stated flow (IFA test principle).
  QUOTE [Q-09-ifa-gs-ifa-m03-pruefgrundsatz p.4]: "muss die Strömungsgeschwindigkeit wenigstens 0,4 m/s betragen"
- CLAIM: INRS considers the standard's 0.4 m/s capture-velocity threshold too low against workshop draughts of typically 0.3 m/s, and France voted against it for that reason.
  QUOTE [Q-32-inrs-ed668-soudage-ventilation p.17]: "0,4 m/s proposée par la norme est trop faible pour combattre des courants d’air d’un ordre de grandeur comparable (typiquement 0,3 m/s)"
- CLAIM: Devices with at least 99% separation correspond to welding-fume separator class W3 and may be marked accordingly under Teil 1 of the standard (DGUV Fachbereich AKTUELL).
  QUOTE [Q-19-dguv-fbhm-077 p.3]: "Geräte mit einem Abscheidegrad von mindestens 99% entsprechen der Schweißrauchabscheiderklasse „W3“ und dürfen nach Teil 1 der Norm [6] entsprechend gekennzeichnet werden."
- CLAIM: Welding-fume separators do not remove gases and vapours unless they have, for example, activated-carbon filtration (DGUV Fachbereich AKTUELL).
  QUOTE [Q-19-dguv-fbhm-077 p.3]: "Das sind besonders Gase und Dämpfe, da diese in Schweißrauchabscheidern ohne, zum Beispiel, Aktivkohlefilterung nicht abgeschieden werden können."
- CLAIM: An INRS study found the gas-cleaning efficiency of optional activated-carbon stages on welding-fume purifiers very low or nil except for ozone (INRS ventilation guide).
  QUOTE [Q-32-inrs-ed668-soudage-ventilation p.23]: "Une étude de l’INRS a clairement montré que l’efficacité d’épuration de ces gaz est très faible, voire nulle, hormis pour l’ozone [23]."
- CLAIM: A DGUV small-business leaflet allowed recirculation with carcinogen-bearing welding fume only with a tested unit of class W2 or W3 or an authority permit.
  QUOTE [Q-16-dguv-209-077-schweissrauche-lueftung p.12]: "Schweißrauchabscheideklasse W2 oder W3 verwendet wird oder eine Genehmi"
- CLAIM: The overall effectiveness of an extraction-and-filter system is the product of capture efficiency and separation efficiency (DGUV information leaflet on welding-fume reduction).
  QUOTE [Q-18-dguv-209-096-schweissrauchminderung p.23]: "Der Gesamtwirkungsgrad eines Absaug- und Filtersystems ergibt sich aus der Multiplikation von Erfassungsgrad und Abscheidegrad."
- CLAIM: For workplaces, enclosures and source-capture devices handling nanomaterials INRS recommends very-high-efficiency filters of class H14 or higher to EN 1822-1.
  QUOTE [Q-35-inrs-ed6181 p.21]: "l’utilisation de filtres à air à très haute efficacité de classe H14 ou supérieure selon la norme EN 1822-1 est recommandée"
- CLAIM: Portable welding-fume extractors seen in a NIOSH shop evaluation carried MERV 15 filter media (a general ventilation-filter rating applied to a fume extractor).
  QUOTE [Q-31-niosh-hhe-2019-0215-3371 p.10]: "The duct was attached to an air handler equipped with a MERV 15 filter media"
- CLAIM: A portable high-vacuum welding-fume unit evaluated in a peer-reviewed study had a rated filter efficiency of 99.97% (rating, not a measurement in the study).
  QUOTE [Q-01-flynn-susi-2012-lev-welding-review p.4]: "The unit had a rated filter efficiency of 99.97%."

### Inferences
- A W3 badge certifies 99 % by mass on MAG welding fume at the unit's rated flow; it is a pass/fail floor, and the NIOSH and UKAEA measurements in section 2 show loaded cartridge units running one to two orders of magnitude better than that floor on similar fume.
- None of the retrieved texts gives the test aerosol, flow or loading condition of ISO 21904-2 beyond "MAG welding fume"; the normative text is not open.

### Gaps
- ISO 15012-1 / EN ISO 21904-1 and -2 full texts are paywalled; only the IFA test principle, DGUV leaflets and INRS commentary were retrievable. ISO 16890 and EN 779 as applied to fume collectors: no open text found that applies them to metal fume. ACGIH Industrial Ventilation manual: not open; only its 100–200 fpm welding capture guideline as relayed by NIOSH (section 5).

## 2. Measured efficiency of real collectors on real welding, cutting and laser fume

### Takeaway
Three independent test campaigns on real fume agree: pulse-cleaned cartridge and bag filters hold 99.5 to more than 99.98 % by mass once a cake or precoat is present, with outlet concentrations of about 0.005 to 0.07 mg/m3; two-stage ESPs sold for welding fume gave 80 to 98 % when clean and fell to 76–86 % within hours to weeks as plates loaded; cyclone-type devices gave 50–66 %.

### Cited Findings

Cartridge filter on welding fume (NIOSH 81-113, pilot rig drawing booth exhaust at a welding training centre, mostly shielded metal-arc welding):
- CLAIM: The lowest penetration, 0.193 percent, was reached with precoated elements at low filter velocity.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.34]: "The lowest penetration (0 .193 percent) was achieved wi th precoated filter elements operating at a low filter velocity."
- FIGURE-READ [Q-14-niosh-81-113-recirculation-air-cleaners p.89 Table 20]: read from the page image (text layer is garbled). Columns: mode / tests / average inlet mg/m3 / average outlet mg/m3 / average differential pressure cm wg / average penetration %. Low velocity, no precoat: 6 / 13.562 / 0.074 / 3.1 / 0.545. High velocity, no precoat: 6 / 11.763 / 0.050 / 6.2 / 0.432. Low velocity, precoated: 6 / 26.524 / 0.048 / 1.8 / 0.193. High velocity, precoated: 6 / 14.433 / 0.059 / 2.5 / 0.399. High velocity, precoated, with afterfilter: 3 / 17.717 / 0.046 / 4.3 / 0.240. Reading uncertainty: last digit of the scanned numerals.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.89]: "Table 20. Aspirated Cartridge Filter total penetration test results."
- CLAIM: Fractional penetration of the cartridge filter was 0.7 percent or less at every aerodynamic diameter from 0.22 to 7.2 micrometers.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.35]: "Fractional penetration was 0.7 percent or less for all aerodynami c particle diameters between 0.22 and 7.2 micrometers ."
- CLAIM: Penetration rose significantly during pulse cleaning, and with frequent cleaning this could dominate average penetration.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.34]: "Total penetration i ncreased significa ntly during filter cleaning. During the cleaning cycle the afterfilter helped to reduce the amount of penetration increase."
- CLAIM: A fibreglass afterfilter behind the cartridge filter did not significantly lower total penetration but doubled the pressure drop.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.88]: "The combined penetration of the ACF and SMF was not significantly lower than for the ACF al one, but the combined differential pressure was twice that of the ACF alone."

Fabric filter with electrostatic pre-charging on welding fume (same NIOSH study):
- CLAIM: A fabric (bag) filter with an electrostatic charging section passed 0.302 to 0.956 percent, averaging 0.444 percent with the charger on and 0.956 percent with it off.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.33]: "Total penetration ranged from 0.302 to 0.956 percent and averaged 0.444 perc ent with electrostatic augmentation, and 0.956 percent without."
- CLAIM: Pre-charging cut that fabric filter's pressure drop from 16.5 to 9.9 cm wg at a filter velocity of 2.1 m/min.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.33]: "Electrostatic augmentation reduced the differential pressure from 16.5 cm wg (6.5 in. wg) to 9.9 cm wg (3.9 in. wg) at a f i lter velocity of 2 .1 m/min (6.5 f t/min) while also reducing total penetration."

Two-stage ESP on welding fume:
- CLAIM: The ESP's penetration did not change significantly when inlet concentration rose fourfold from 6 to 23 mg/m3.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.33]: "A fourfold increase in inlet particulate concentration (from 6 to 23 mg/m3 ) did not cause a significant increase in particle penetration."
- CLAIM: Minimum ESP penetration lay between 0.4 and 0.8 micrometer diameter (the authors attribute higher penetration at larger sizes to fume agglomerating inside the ESP).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.58]: "The minimum penetration occurred between 0.4 and 0.8 micrometer diameter."
- CLAIM: After each vibratory cleaning the ESP released a visible puff and penetration was higher for the first 1 to 2 hours.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.33]: "Penetration was higher and more variable during the first 1 to 2 hours of operation after the precipitator was vibratory cleaned."
- CLAIM: At 23 mg/m3 the ESP ionizers and plates could need manual cleaning every few days.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.33]: "When cleaning air containing a high aerosol concentration (23 mg/m3 ) manual cleaning of the i onizers and collection plates could be required as often as every few days ."
- CLAIM: In a separate plant design case the consultant assumed less than the precipitator maker's 94 percent for a two-stage ESP on welding fume because the unit may not hold that figure over time.
  QUOTE [Q-38-niosh-79-143a-recirculation-validation-v1 p.196]: "Clearly, the consultant was attempting to account for the fact that the unit may not maintain its 94 percent efficiency over a prolonged period of time."
- CLAIM: At that time there were practically no manufacturers' guaranteed efficiencies for welding fume.
  QUOTE [Q-38-niosh-79-143a-recirculation-validation-v1 p.201]: "At the moment, there are practically no manufacturers' guarantee~ efficiencies for such common materials as various welding"

Prefilters on flame-cutting and laser-cutting fume (UKAEA Windscale with CEA Saclay, report EUR 12321; mild and stainless steel cut with an oxypropane torch, with and without iron/aluminium powder injection; the fume was sub-micron, with median diameters given per experiment in the report):
- CLAIM: Mass efficiencies over the test series were 98.3 to 79.2 % for the ESP, 66.1 to 61 % for an electrocyclone and more than 99.9 to 97.9 % for a bag filter.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.17]: "Prefilter ESP Electrocyclone Bag filter Efficiency (by mass) 98.3 - 79.2 66.1 - 61 >99.9 - 97.9"
- CLAIM: On mild-steel cutting fume at 0.59 mg/m3 the bag filter gave 0.012 mg/m3 downstream, 97.9% by mass.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.39]: "The concentration upstream of the pre-f ilter was 0.59 mg m-3 and downstream was 0.012 mg m-3, thus the efficiency of the pre-f ilter was 97.9%."
- CLAIM: On stainless-steel cutting fume with powder at 55.2 mg/m3 the bag filter outlet was below 0.005 mg/m3, more than 99.98%.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.40]: "The concentration upstream of the pre-f ilter was 55.2 mg m-3 and downstream <0.005 mg m-3 so the efficiency was greater than 99.98%."
- CLAIM: The small two-stage ESP gave 6.8 mg/m3 downstream of 32.6 mg/m3 (79.2%) in the run in which it clogged.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.37]: "The concentration upstream of the pre-f ilter was 32.6 mg m-3 and downstream was 6.8 mg m-3. The efficiency was therefore 79.2%."
- CLAIM: Within that run the ESP's efficiency by mobility particle sizer was 96.3% over a 20 minute spectrum and 86.3% over a similar period shortly after.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.37]: "20 minute run from 16 hr 16 min to 16 hr 32 min gave an efficiency of 96.3%; a spectrum made over a similar period from 16 hr 40 min to 17 hr 01 min gave an efficiency of 86.3%."
- CLAIM: An early commercial ESP removed over 90% of particles below 0.5 µm ("um" in the scan).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.17]: "found that over 90% of the particles <0.5 um were removed"
- CLAIM: With vibratory plate cleaning the ESP ran between 99% and 85% during powder-injection cutting trials.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.21]: "The ESP worked between 99% and 85% efficiency during the trials."
- CLAIM: On laser-cutting fume from stainless steel sheet the ESP's mass efficiency was 98 initially and 92 on average at a flowrate of 1 m3/s, 85 at 1.3 and 89 at 0.7 (table columns: efficiency %, flowrate m3/s, sampling rate l/min; 26, 34 and 17 are the sampling rates).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.20]: "ESP efficiency % Flowrate m3 sec-1 Sampling rate 1 min-1 (Initial) 98 ) 1 26 (Average) 92 ) 85 1.3 34 89 0.7 17"
- CLAIM: With the ESP as prefilter, the protected HEPA's pressure drop rose by a ratio of 1.85 while the unprotected main HEPA rose by 3.1 in the same 110 minutes.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.40]: "In 110 minutes, the main HEPA pressure drop increased from 58 [...] to 180 mm water, ie a 3.1 ratio; the loop HEPA pressure drop increased from 33 to 61 mm water, ie a 1.85 ratio."
- CLAIM: The cartridge filter was judged comparable with HEPA filters in efficiency on stainless cutting fume.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.19]: "The cartridge filter was shown to have efficiencies comparable with HEPA filters."

General statements by regulators (not tests on fume):
- CLAIM: EPA describes older cartridge collectors as operating at 99 to 99.9% for PM10 and PM2.5, and treats them as constant-outlet rather than constant-efficiency devices.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.1]: "Older existing cartridge collector types have a range of actual operating efficiencies of 99 to 99.9% for PM10 and PM2.5."
- CLAIM: HSE's general air-cleaner table gives wet scrubbers 96% above 5 µm and 20 to 80% for 1 to 5 µm (generic values, not fume tests).
  QUOTE [Q-02-hse-hsg258-lev p.61]: "More than 5 µm [...] 96% 1 to 5 µm – 20 to 80%"
- CLAIM: The same table gives ESPs 80 to 99% for 1 to 5 µm and 99%+ for 5 to 10 µm.
  QUOTE [Q-02-hse-hsg258-lev p.61]: "Electrostatic precipitator 1 to 5 µm – 80 to 99% 5 to 10 µm – 99%+"
- CLAIM: The same table gives cyclones zero collection of 2 µm particles, 50% at 5 µm and 100% at 8 µm.
  QUOTE [Q-02-hse-hsg258-lev p.61]: "Cyclone 2 µm particle – zero 5 µm particle –  50% 8 µm particle – 100%"
- CLAIM: The same table says fabric filter efficiency can rise to over 99.9%.
  QUOTE [Q-02-hse-hsg258-lev p.61]: "Fabric filter Can rise to over 99.9%"
- CLAIM: HSE states ESPs are unsuitable for heavy contamination.
  QUOTE [Q-02-hse-hsg258-lev p.60]: "Electrostatic precipitators are suitable for fine dusts, but unsuitable for heavy contamination."

### Inferences
- The cartridge and bag results span welding fume (10–27 mg/m3 inlet) and cutting fume (0.6–55 mg/m3 inlet) and give the same picture: outlet concentration is roughly constant at 0.005–0.07 mg/m3 whatever the inlet, consistent with EPA's "constant outlet" description. Percent efficiency therefore looks worse at dilute inlets (97.9 % at 0.59 mg/m3) without the outlet being worse.
- Small two-stage ESPs are the weak option for metal fume: every test shows efficiency tied to plate cleanliness, with tens of grams of low-density fume enough to degrade an 800 m3/h unit.

### Gaps
- No retrievable test of a PTFE-membrane or modern nanofibre cartridge on welding fume with size-resolved efficiency (the UKAEA cartridge was an early nanofibre-faced cellulose type; fractional data are not in the report).
- No measured efficiency for a wet downdraft table or wet collector on welding or cutting fume. No baghouse test on arc-wire thermal-spray fume beyond the round-2 thesis sources (J-35, J-37).
- HEPA after-filter efficiency on fume was not measured separately in any retrieved test.

## 3. Design numbers: face velocity, pressure drop, loading, cleaning, temperature

### Takeaway
Tested filter velocities on real fume are very low: 0.25–0.38 m/min for cartridges on welding fume, about 1 m/min for a nanofibre cartridge on cutting fume. Fume cake is light and highly resistive: tens of grams raised a 500 m3/h bag filter to 410 mm water. Precoat brings a cartridge to equilibrium immediately, and reverse-pulse cleaning did recover a cartridge on cutting fume, but INRS reports field difficulty and advises up to ten times more area.

### Cited Findings
- CLAIM: The NIOSH cartridge unit had 6 cartridges with 111.6 m2 (1200 ft2) of fabric in total (welding-fume pilot test).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.87]: "Numbe r of car tridges: 6 Total fabric area: 111 .6 m2 (1200 ft2 )"
- CLAIM: The low-velocity test mode was 0.25 m/min (0.83 ft/min) filter velocity.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.87]: "Low filter vel ocity [0.25 m/min (0.83 ft/min) ] wit h no precoat"
- CLAIM: The precoat supplied by the manufacturer was Arizona road dust, which NIOSH noted could contain crystalline silica so other materials may be more suitable.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.87]: "Filter elements, precoated with Arizona road dust, were supplied by the manufacturer."
- CLAIM: Precoating gave equilibrium penetration and pressure drop immediately.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.35]: "Equilibrium penetr ation and differential pressure can be achieved immediately by precoating new f i lter e l ements."
- CLAIM: The ESP tested had a maximum recommended capacity of 0.94 m3/sec (2,000 ACFM), an 8,600 - 11,000 VDC positive-corona ionizer and aluminium collector plates at 4,500 - 5,000 VDC (specification table; values follow their labels in the extracted text).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.56]: "0.94 m3/sec (2,000 ACFM) 8,600 - 11,000 VDC, positive corona 2 . 0 ma nominal Aluminum 4,500 - 5,000 VDC"
- CLAIM: Average face velocity in front of the ESP's ionizing section was about 2.79 m/sec (550 ft/min).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.57]: "with an average velocity o f app rox imately 2.79 m/sec (550 ft/min)"
- CLAIM: The ESP's power consumption was 100 watts per 0.94 m3/sec.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.56]: "Power consumpt ion: 100 watts/0.94 m3/sec"
- CLAIM: The UKAEA cartridge had 322 pleats, about 20 m2 of "Ultraweb" medium and a recommended throughput of 850 to 1700 m3/h.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.18]: "comprises 322 pleats with a total area of filtration of about 20 m2. The recommended throughput is from 850 to 1700 m3 h-1."
- CLAIM: It was run at about 1250 m3/h on cutting fume, ahead of a 1700 m3/h (1000 cfm) HEPA filter ("-1250" is the scan's rendering of an approximate sign).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.18]: "enclosure at a flow rate of -1250 m3 h-1 passed through a flow control valve to the cartridge filter unit and finally through a 1700 m3 h-1 (1000 cfm) HEPA filter"
- CLAIM: The cartridge medium was cellulose-based with poor fire resistance; the trial's purpose was to see whether cutting-fume cake could be removed by reverse pulse, and a glass-fibre cartridge was being developed for higher temperature.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.18]: "The cartridge medium is cellulose-based, and consequently has poor fire resistance"
- CLAIM: The figure of filter pressure drop against cutting time marks cleaning events of 5 reverse pulses and of 40-50 reverse pulses on the cartridge filter (legend text only; the plotted pressure values were not read).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.19]: "A - 5 reverse pulse clean [...] C - 40-50 reverse pulse clean"
- CLAIM: The bag filter on mild-steel cutting fume rose from 9 to 26 mm of water in three hours of cutting (inlet concentration quoted in section 2).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.39]: "The pressure drop across the bag filter increased from 9 to 26 mm of water after three hours of cutting."
- CLAIM: The bag filter's nominal flow in that loop was 500 m3/h (heading garbled by the scan).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.40]: "6.1.9.1 Bag filter in Saclay pre-filtration loop 500 m3hr-x flow"
- CALC: 410 mm of water x 9.807 Pa/mm = 4,021 Pa; 52 g collected at 500 m3/h nominal ; inputs from the QUOTE lines above and the Decision-numbers quote [Q-24 p.40].
- CLAIM: The authors inferred from the small clogging mass that the fume deposit density was much less than 1.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.37]: "that if the clogging of the ESP results from so little mass, then the density of the deposit was small and much less than 1."
- CLAIM: The French ESP clogged with about 80 g.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.27]: "The French ESP was clogged with a relatively small mass (approx. 80g) which means a low density of the deposit and also the necessity to clean very often."
- CLAIM: Vibratory cleaning of the Windscale ESP dislodged 1.4 kg of dust in total over the powder-injection trials, i.e. plate cleaning does recover cutting fume.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.22]: "weight of 1.4 kg of dust was dislodged."
- CLAIM: For sub-micron cutting fume a standard HEPA filter blocks quickly, hence the need for a prefilter (particle size quoted in section 7).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.13]: "aerosol a standard HEPA type filter will block long before the radiation limit is reached"
- CLAIM: In glove-box plasma-arc cutting a paper-type prefilter protected the HEPA filter but plugged at an unacceptable rate (US decommissioning report; scan text).
  QUOTE [Q-07-osti-10151409-sequoyah-plasma-arc p.43]: "the H.E.P.A. filter, but its plugging rate was unacceptably"
- CLAIM: DOE's handbook design figure of 4 pounds of dust per 1000 cfm of rated HEPA capacity may overestimate holding capacity for metal fumes (source saved in round 1).
  QUOTE [E-29-doe2003-hdbk1169-ch3 p.14]: "4 pounds per 1000 cfm of rated airflow capacity may be assumed for design purposes.  This is probably a conservative figure for granular dusts, but may overestimate the filter’s dust-holding capacity for metal fumes."
- FIGURE-READ [D-18-epa-costmanual-baghouses p.29 Table 1.5]: read from the page image (the table did not extract in column order). Factor A (base gas-to-cloth ratio, acfm per square foot, for a horizontal cartridge collector before application, temperature, fineness and loading factors): 2.5 rock dust, salt, sand; 2.1 includes "Welding fumes", fly ash, limestone, ceramic pigment; 1.9 fertilizers, talc; 1.7 includes "Metal oxides", "Metal powder", clay and brick dust, selenium; 1.3 includes "Fumes, metallurgical"; 0.7 "Silica (fume)"; "Metallizing" is listed under "Excluded dusts". No reading uncertainty (printed text).
  QUOTE [D-18-epa-costmanual-baghouses p.29]: "Table 1.5:  Manufacturer’s Factor Method for Estimating Gas-to-Cloth Ratio for Horizontal Cartridge Baghouses"
- CLAIM: INRS reports industrial experience of great difficulty in cleaning cartridges in place in dust collectors loaded with nanometric material.
  QUOTE [Q-35-inrs-ed6181 p.20]: "Des retours d’expérience industrielle font également part d’une grande difficulté à décolmater les cartouches en place dans les dépoussiéreurs."
- CLAIM: Cartridge temperature limits: synthetic non-woven felts of polyester or Nomex up to 200°C with appropriate sealant.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.2]: "can withstand temperatures  of up to 200°C (400°F) with the appropriate sealant material (IFF, 1999)"
- CLAIM: The gas must stay above the dew point of any condensable, and the collector and ducting should be insulated or heated if condensation may occur.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.2]: "Therefore, the minimum temperature of the pollutant stream must remain above the dew point of any condensable in the stream."
- CLAIM: Factory-built cartridge collectors cover from less than 0.10 to more than 5 standard m3/s.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.2]: "They may handle air flow rates from less than 0.10 to more than 5 standard cubic meters per second"
- CLAIM: HSE expects fabric filter media to be replaced at an interval the designer specifies, normally one to four years.
  QUOTE [Q-02-hse-hsg258-lev p.58]: "the replacement interval, which is normally between one and four years."
- CLAIM: HSE gives 50 to 200 Pa as the low pressure drop of an ESP.
  QUOTE [Q-02-hse-hsg258-lev p.61]: "Low pressure drop (50 to 200 Pa)"
- CLAIM: HSE's recommended minimum duct velocity for condensing vapours, fume and smoke is 10 m/s.
  QUOTE [Q-02-hse-hsg258-lev p.54]: "Condensing vapours, fume and smoke 10"
- CLAIM: California noted that a cyclone or similar may be needed ahead of dry filters to knock out larger hot metal particles in thermal spraying.
  QUOTE [Q-05-carb-thermal-spray-isor p.53]: "it is necessary to install a cyclone or other device to knock out the larger hot metal particles before they contact the dry filter media."
- CLAIM: Pulse cleaning sends pressure pulses back into a thermal-spray booth; booths are run at slight vacuum to absorb them (manufacturer article).
  QUOTE [Q-15-donaldson-thermal-spray-hood-design article body]: "During pulse cleaning of your filters, short blasts of reverse air can cause slight increases in the pressure within the thermal spray booth."

### Inferences
- The EPA/manufacturer table puts welding fume in an easy class (factor 2.1, about 0.64 m/min before the other factors) but metallurgical fume at 1.3 and silica fume at 0.7 acfm/ft2 (0.40 and 0.21 m/min). The NIOSH welding test at 0.25–0.38 m/min sits at the silica-fume end of that table, and the INRS advice (up to ten times more area) points the same way. A kiln fume that has condensed from vapour is closer to "metallurgical fume" or "silica fume" than to shop welding fume.
- Fume mass that a filter can take between cleanings is tens of grams per several hundred m3/h, not the kilogram figures used for granular dusts.

### Gaps
- Specific cake resistance of welding or cutting fume in g/m2 versus pascals: not printed in any retrieved text (the bag-filter area in the Saclay loop is not given).
- Filter life in hours for welding-fume cartridges: only cost-basis assumptions (four years, section 6) and regulatory assumptions (one to two years for thermal spray), no measured life.
- Limestone or other precoat dosing rates for fume: none found beyond the NIOSH use of a factory precoat.

## 4. Hazards and failures

### Takeaway
Documented failures cover every collector type relevant here: a blocked welding-fume filter that self-heated and burned, a cartridge collector on aluminium dust that exploded and killed a worker, a venturi-plus-caustic wet train that made hydrogen from aluminium/zinc dust and exploded, and metal-AM condensate that ignites on contact with air at filter change. Guidance for aluminium excludes ESPs and requires hydrogen venting of wet collectors.

### Cited Findings
- CLAIM: In a workshop welding-fume extraction unit the filters ignited in operation; carbon-dioxide extinguishers failed as the fire moved up through the filter banks (industry safety flash).
  QUOTE [Q-40-imca-fire-welding-fume-extraction safety flash]: "initial attempts using portable CO2 extinguishers at the base of the unit was unsuccessful, as the fire progressed upwards through the filter banks"
- CLAIM: The supplier's blocked-filter reading for that unit was 2.0 or above on the display, 2000 Pascals.
  QUOTE [Q-40-imca-fire-welding-fume-extraction safety flash]: "The supplier advised that blocked filters are indicated by a reading of 2.0 or above on the unit’s display (2000 Pascals)."
- CLAIM: The Hayes Lemmerz aluminium dust explosion destroyed the outdoor dust collection equipment (US Chemical Safety Board).
  QUOTE [Q-11-csb-hayes-lemmerz p.9]: "The explosion completely destroyed the dust collection equipment outside the building and damaged equipment inside the building."
- CLAIM: That collector used 24 pleated filter cartridges (pulse-cleaned, per the same report).
  QUOTE [Q-11-csb-hayes-lemmerz p.23]: "The dust collector used 24 pleated filter cartridges to collect fine dust from the air stream."
- CLAIM: A root cause was that the collector's design and installation did not follow the guidance in NFPA 651.
  QUOTE [Q-11-csb-hayes-lemmerz p.9]: "Hayes did not ensure that the dust collector design and installation followed the guidance in National Fire Protection Association (NFPA) 651."
- CLAIM: The Board reports that NFPA 484 does not make explosion isolation mandatory for aluminium dust (the destroyed collector did have explosion relief panels).
  QUOTE [Q-11-csb-hayes-lemmerz p.64]: "NFPA 484 (see section 5.1.3) indicates that explosion isolation is not mandatory for aluminum dust"
- CLAIM: The Aluminum Association says electrostatic collectors should not be used for aluminium fines.
  QUOTE [Q-39-aluminum-assoc-safe-handling-fine-particles p.4]: "Electrostatic collectors (precipitators) should not be used due to the high risk of static electrical charge build up."
- CLAIM: For wet collectors on aluminium fines it calls for a dust collection efficiency of at least 99.5%.
  QUOTE [Q-39-aluminum-assoc-safe-handling-fine-particles p.5]: "It should be a high efficiency type (dust collection efficiency of at least 99.5%)."
- CLAIM: The wet collector's exhaust vent should withstand an internal explosion pressure of at least 100 psi, as recommended in NFPA Standard No. 484.
  QUOTE [Q-39-aluminum-assoc-safe-handling-fine-particles p.5]: "It should be able to withstand an internal explosion pressure of at least 100 psi, as recommended in NFPA Standard No. 484."
- CLAIM: The wet collector's fan should run three to four minutes before the process starts, to purge any hydrogen.
  QUOTE [Q-39-aluminum-assoc-safe-handling-fine-particles p.5]: "The scrubber exhaust fan should run three to four minutes before the process begins, so that there will be positive ventilation in the collector area and any hydrogen present will be purged."
- CLAIM: The post-run fan period is at least two hours.
  QUOTE [Q-39-aluminum-assoc-safe-handling-fine-particles p.5]: "The scrubber exhaust fan should operate for at least two hours after the process has stopped."
- CLAIM: Sludge removal from the wet collector is at least daily.
  QUOTE [Q-39-aluminum-assoc-safe-handling-fine-particles p.6]: "Sludge should be removed from the wet collector at least once each day."
- CLAIM: California's thermal-spray assessment singles out aluminium dust because it generates hydrogen with water, and says collectors need explosion vents.
  QUOTE [Q-05-carb-thermal-spray-isor p.52]: "Aluminum dust is considered to be particularly hazardous, because it can generate explosive hydrogen gas in the presence of water."
- CLAIM: The French accident train was a venturi with two water-spray nozzles, mist eliminator, fan, sodium-hydroxide spray scrubber, second mist eliminator and ESP, on aluminium holding furnaces.
  QUOTE [Q-28-aria-50150 accident summary]: "The gas treatment system consists of a wet dust suppression system wherein a flow of gas passes through a venturi system consisting of two water-spray nozzles."
- CLAIM: The dust was aluminium and zinc as metal, oxide, hydroxide and salts, and the hydrogen-forming reaction had not been identified in the risk analysis.
  QUOTE [Q-28-aria-50150 accident summary]: "The dust consisted of aluminium and zinc in the form of metal, oxide, hydroxide, and various salts."
- CLAIM: HSE notes that wet dust collectors avoid the dust cloud formed regularly inside a reverse-jet dry filter.
  QUOTE [Q-27-hse-hsg103-combustible-dusts p.8]: "Wet dust collectors avoid the cloud that is formed regularly inside a reverse jet dry filter."
- CLAIM: In laser powder-bed machines metal vapour condenses to sub-micron powder that, for metals such as titanium, can ignite spontaneously in air (patent background statement, not a test).
  QUOTE [Q-26-us10974184-am-filter-assembly Background]: "At these diameters powders of most material types, particularly metals such as titanium, are highly reactive and liable to spontaneously combust on contact with air."
- CLAIM: The same patent says the condensate is easy to trap on an in-line filter element but filter changes risk fire, and its remedy is to seal the housing and flood it with water before opening.
  QUOTE [Q-26-us10974184-am-filter-assembly Background]: "When changing filters, extreme care must be taken to prevent fires igniting within the filters on contact with air."
- CLAIM: The patented procedure floods both sides of the element with water to trap and neutralize the condensate.
  QUOTE [Q-26-us10974184-am-filter-assembly Description]: "This flooding with water entraps condensate and particulate matter held against the filter element and within the housing and neutralizes these"
- CLAIM: In the NIOSH welding test the failure of concern with the electrostatically augmented filter was fume build-up on ionizer wires raising ozone generation.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.34]: "The failure of primary concern from a recirculation standpoint was welding fume buildup on ionizer wires resulting in increased ozone generation."
- CLAIM: California's cost basis carries an annual disposal cost line for spent thermal-spray filters: $1,284 per year for each of the three cartridge-only facilities and $6,420 - $19,260 for the HEPA case (regulatory estimate).
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.6]: "Disposal Cost $6,420 - $19,260 $1,284 $1,284 $1,284"

### Inferences
- A kiln train that already has a water quench, venturi and packed bed with alkaline liquor is the same arrangement as the French accident train. Kiln fume is oxide rather than metal, so the hydrogen route needs metallic aluminium, zinc or magnesium to be present; glaze and clay volatiles are not metallic, but any reduced metal fume (zinc from reduction firing, tin or lead metal condensed under strong reduction) would deserve a check.
- Fully oxidized fume (the normal kiln case) removes the combustible-metal explosion hazard that drives NFPA 484, but the self-heating fire in the blocked welding-fume filter shows that partly oxidized metal fume on a cellulose medium is still a fire load.

### Gaps
- NFPA 484 and NFPA 652 texts are not open; only descriptions in the CSB report and the Aluminum Association guide were retrievable.
- Hexavalent-chromium exposure during filter change-out: no measurement retrieved. Disposal classification of collected fume: only the California cost line.
- No incident report on a metal-AM filter fire with investigation detail was retrieved; only the patent's background statement.

## 5. Capture at source: velocities and flows per source

### Takeaway
Per-source extraction flows in welding are of the same order as a kiln vent: about 100 m3/h for an on-torch extractor, 250–1,000 m3/h for a movable hood within 10–30 cm, 800–1,400 m3/h per extraction arm, and 3,000–5,000 m3/h for an enclosed laser cutter. Capture is the weaker link: field exposure reductions are 40–50 % and torch capture ranges from 27 to over 90 % with geometry.

### Cited Findings
- CLAIM: OSHA requires 100 linear feet per minute toward a freely movable hood in the welding zone.
  QUOTE [Q-22-ecfr-29cfr1910-252 1910.252(c)(3)(i)]: "maintain a velocity in the direction of the hood of 100 linear feet (30 m) per minute in the zone of welding when the hood is at its most remote distance from the point of welding"
- CLAIM: The OSHA table's largest row is 600 cubic feet per minute at 10 to 12 inches.
  QUOTE [Q-22-ecfr-29cfr1910-252 1910.252(c)(3)(i) table]: "10 to 12 inches from arc or torch 600"
- CLAIM: ACGIH's guideline, as relayed by NIOSH, is 100–200 fpm at the point of welding smoke generation.
  QUOTE [Q-31-niosh-hhe-2019-0215-3371 p.10]: "guideline of 100–200 fpm at the point of welding smoke generation [ACGIH 2019a]"
- CLAIM: Two portable extractors gave 100–135 fpm at the working distance of 12 inches.
  QUOTE [Q-31-niosh-hhe-2019-0215-3371 p.10]: "velocities ranging 100–135 fpm at the working distance of 12 inches"
- CLAIM: The under-performing portable unit gave 70 fpm.
  QUOTE [Q-31-niosh-hhe-2019-0215-3371 p.10]: "However, the Miller FiltAir Model MWX-D only provided a capture air velocity of 70 fpm"
- CLAIM: HSE's capture-velocity range for welding and soldering is 0.5 to 1.0 m/s.
  QUOTE [Q-02-hse-hsg258-lev p.45]: "Welding, soldering, liquid transfer 0.5 to 1.0"
- CLAIM: German guidance gives 0.25 to 0.5 m/s capture velocity at the weld for nozzle plates and hoods.
  QUOTE [Q-19-dguv-fbhm-077 p.2]: "soll die Erfassungsgeschwindigkeit an der Schweißstelle 0,25 bis 0,5 m/s betragen"
- CLAIM: For low-vacuum point extraction with a 160 mm arm, 800 to 1000 m3/h has proved itself (DGUV).
  QUOTE [Q-18-dguv-209-096-schweissrauchminderung p.24]: "Nenndurchmesser von 160 mm hat sich ein Volumenstrom im Bereich von 800 bis 1000 m³/h bewährt"
- CLAIM: INRS: at 1000 m3/h the capture efficiency of a local extraction opening generally collapses beyond 20 cm.
  QUOTE [Q-32-inrs-ed668-soudage-ventilation p.17]: "(pour un débit de 1000 m3/h, l’efficacité de l’aspiration chute en général au-delà de 20 cm)"
- CLAIM: A French specification example set 1 400 m3/h per extraction arm for manual welding.
  QUOTE [Q-32-inrs-ed668-soudage-ventilation p.31]: "débit d’aspiration 1 400 m3/h pour"
- CLAIM: INRS requires more than 100 m3/h for a fume-extraction torch at a pressure loss of 15000 Pa.
  QUOTE [Q-32-inrs-ed668-soudage-ventilation p.13]: "des torches aspirantes doit être supérieur à 100 m3/h pour une perte de charge de 15000 Pa"
- CLAIM: Laboratory measurements on fume-extraction torches: 90% capture needed induced velocities of 0.33, 0.50 and 0.65 m/s at 15°, 30° and 45° torch inclination (peer-reviewed, MAG welding of unalloyed steel).
  QUOTE [Q-17-bonthoux-2016-fume-extraction-torch Results]: "To reach an efficiency of 90%, we needed 0.33, 0.50, and 0.65 m s−1 induced velocities at 15°, 30°, and 45° inclination angles, respectively."
- CLAIM: Among torches checked in companies, the median induced velocity was 0.26 m/s; only 17% exceeded 0.33 m/s and 8% exceeded 0.50 m/s.
  QUOTE [Q-17-bonthoux-2016-fume-extraction-torch Results]: "The median was 0.26 m s−1, only 17% of the values exceed 0.33 m s−1 and 8% exceed 0.50 m s−1."
- CLAIM: Extraction-gun efficiencies were 27–37% in the worst weld configurations against 54 to 91% for flat, bead-on-plate and horizontal fillet welds (literature review).
  QUOTE [Q-01-flynn-susi-2012-lev-welding-review p.6]: "efficiencies of 27–37%, while flat, bead-on-plate, and horizontal fillet welds had extraction efficiencies that ranged from 54 to 91%"
- CLAIM: Field studies suggest 40–50% or more exposure reduction with portable or fixed LEV relative to natural ventilation.
  QUOTE [Q-01-flynn-susi-2012-lev-welding-review p.1]: "Field studies suggest that 40–50% or more reduction in exposure is possible with portable or fixed LEV systems relative to natural ventilation"
- CLAIM: A portable unit advertised at 115 cfm measured an estimated 229 cfm out of the box.
  QUOTE [Q-08-cpwr-lincoln-xtractor-lev p.9]: "Although the LEV system was advertised to provide 115 cfm of airflow on its “high” setting, we estimated a flow rate of 229 cfm out of the box."
- CLAIM: HSE calls on-torch extraction the most effective fume control for MIG welding when set up correctly, and wants a blocked-filter indicator on any filtered unit.
  QUOTE [Q-03-hse-wl3-welding-lev p.4]: "Use on-torch extraction as this is the most effective fume control for MIG welding when it is set up and used correctly."
- CLAIM: HSE's filter indicator requirement.
  QUOTE [Q-03-hse-wl3-welding-lev p.2]: "Fit an indicator or alarm to show if filters have blocked or failed."
- CLAIM: INRS says mobile filtration units that permanently recirculate into the workshop must be ruled out.
  QUOTE [Q-32-inrs-ed668-soudage-ventilation p.17]: "configuration de recyclage permanent de l’air dans l’atelier doivent être proscrites"
- CLAIM: A CO2 laser cutting machine had its LEV set to 3000 m3/h (workplace study).
  QUOTE [Q-21-mdpi-processes-13-1942-laser-cut-np p.4]: "ventilation (LEV) system set to an air change rate of 3000 m3/h"
- CLAIM: An enclosed fibre laser cutter in the same study had a constant exhaust of 5000 m3/h.
  QUOTE [Q-21-mdpi-processes-13-1942-laser-cut-np p.4]: "fully enclosed chamber with a local exhaust aspiration delivering a constant airflow of 5000 m3/h"
- CLAIM: The decommissioning cutting vault was ventilated downward at 1500 m3/h.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.23]: "The HERO facility has a downward ventilation flow of 1500 m3 hr-1"
- CLAIM: For mechanised plasma cutting HSE's control sheet puts the cut under water in a water bath, with LEV possibly still needed above the water.
  QUOTE [Q-33-hse-wl15-plasma-cutting p.1]: "cutter within a water bath to enable the cutting to take place submerged under water."

### Inferences
- A studio kiln's exhaust after cooling (roughly 100–3000 m3/h in the task statement) is squarely inside the flow range of single-arm and portable welding-fume units, so the collector hardware built for this market is the right size class; a kiln has the advantage that its source is enclosed, so the 40–90 % capture losses of open welding do not apply.

### Gaps
- HSE research reports RR683 and RR1010 on hood and on-gun capture efficiency could not be retrieved (HSE site returns 404 for the research-report PDFs).

## 6. Cost and size

### Takeaway
Printed prices: a portable filtered welding-fume unit $2,875 (2013); a 2,000 cfm two-stage ESP cell $3,356 (1980); a 20,000 cfm cartridge collector $25,800 or $1.29 per cfm (1980); EPA's 2002 range for cartridge collectors $7–13 per scfm capital with operating cost higher than capital each year at heavy dust loads; a complete California thermal-spray cartridge system about $109,000 (2004), where the collector is under a quarter of the total.

### Cited Findings
- CLAIM: The NIOSH cost figures are FOB prices of January 1980 ("Januar~" in the scan).
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.193]: "All capital costs are based on the FOB cost (Januar~ 1980). Operating costs include both utilities (electricity) and maintenance (materials and labor)."
- CLAIM: NIOSH's capital cost for the cartridge collector type it tested was $25,800 for a 20,000 ft3/min, 80 cartridge unit, $1.29 per ft3/min.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.196]: "20,000 ft3/min (80 cartridge) unit - $25,800 Capital cost per ft3/min - $1 . 29"
- CALC: $1.29 per cfm / 1.699 m3/h per cfm = $0.76 per m3/h (dollars of the cost basis quoted above, 20,000 cfm scale) ; input from the QUOTE line directly above.
- CLAIM: The cost basis assumed cartridge replacement every four years at 240 8-hr shifts per year.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.197]: "Maintenance, based on cartridge replacement every four years, operating for 240 8-hr shifts per year."
- CLAIM: The two-stage ESP's list price was $3,356 per unit; banks of units were costed at $1.72 per ft3/min single pass and $3.45 double pass, including $100.00 per joint between units.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.195]: "$3,356 $3,356 No. of Cost per Total Cost per marriages marriage cost ft3/min 9 $100.00 34,460 1. 72 19 $100.00 69,020 3.45"
- CLAIM: ESP washing labour was costed at every 3 eight-hour shifts at high loading against every 20 at low loading.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.196]: "High loading - washed cleaned every 3 eight-hour shifts: [...] Low loading - washed cleaned every 20 eight-hour shifts:"
- CLAIM: NIOSH concluded the three cleaner types cost about the same, except that a two-pass ESP doubled capital and operating cost tripled above 20 mg/m3.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.35]: "cost doubled f or a two pass system and the operating costs tripled i f the aerosol concentration was above 20 mg/m3 due to the increased number of manual cleanings needed ."
- CLAIM: In a plant design case a fabric (cartridge) collector was rejected for about $2,000 per year more fan power and at least $600 per year cartridge replacement compared with an ESP.
  QUOTE [Q-38-niosh-79-143a-recirculation-validation-v1 p.201]: "$2,000 per year more in fan power costs in this plant because of the greater [...] annual filter cartridge replacement cost of $600"
- CLAIM: EPA's cartridge-collector cost estimates are in 2002 dollars.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.3]: "Cost estimates, expressed in 2002 dollars, are presented below for cartridge collectors with pulse-jet cleaning."
- CLAIM: They are quoted for 5 m3/s (10,000 scfm) and 1.0 m3/s (2,000 scfm) units respectively at a loading of 9 g/m3.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.3]: "The costs presented are for flow rates of 5 m3/s (10,000 scfm) and 1.0 m3/s (2,000 scfm), respectively, and a pollutant loading of 9 g/m3 (4.0 gr/ft3)."
- CLAIM: EPA's operating and maintenance cost for cartridge collectors is $9 to $25 per scfm annually.
  QUOTE [Q-10-epa-catc-fabric-filter-cartridge p.3]: "b. O & M Cost:  $20,000 to $52,000 per sm3/s ($9 to $25 per scfm), annually"
- CALC: 2,000 scfm x $13 per scfm = $26,000 capital for the 1.0 m3/s unit (1.0 m3/s x 3,600 = 3,600 m3/h) ; inputs from the Decision-numbers quote [Q-10 p.3] and the QUOTE two lines above, reading "respectively" as the higher unit cost for the smaller unit.
- CLAIM: California's larger thermal-spray case, a cartridge system with 15,000 square feet of media and a HEPA unit, priced the dust collector at $62,714, the HEPA filter unit at $6,868 and a cyclone at $12,990.
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.5]: "15,000 Square Feet of Filter Media and a HEPA Filter Unit* Item Estimated Cost 50 hp Blower  $6,291 Control Panel  $4,092 Dust Collector  $62,714 HEPA Filter Unit  $6,868 Cyclone $12,990"
- CLAIM: The same estimate has 15 HEPA filters at $300 each and a total of $264,040 including 3 hoods and 3 booths.
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.5]: "HEPA Filters, 15 filters at $300 each  $4,871 Hood X 3 $21,109 Booth X 3 $61,329 Installation $45,436 Freight $3,200 Permit Fee $2,232 Total  $264,040"
- CLAIM: Annual recurring cost for each cartridge-only facility (last three columns): $1,284 disposal, $1,169 replacement filters, $516 electricity, total $3,815 with fees and recordkeeping.
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.6]: "Disposal Cost $6,420 - $19,260 $1,284 $1,284 $1,284 Replacement Filters $5,846 - $17,537 $1,169 $1,169 $1,169 Replacement HEPA Filters $4,871 - $14,614 $0 $0 $0 Electrical Cost $2,062 - $6,186 $516 $516 $516 [...] Total $19,799 - $58,197 $3,815 $3,815 $3,815"
- CLAIM: A water-wash spray booth was costed at $17,320 plus $11,232 installation, freight and permit fees per facility (third figure in each row is the two-facility total).
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.3]: "Water Wash Spray Booth $17,320 $17,320 $34,640 Installation, Freight and Permit Fees $11,232 $11,232 $22,464"
- CLAIM: Installation was assumed at 50% of the blower, collector, control panel, miscellaneous equipment and HEPA unit cost.
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.4]: "assumed the installation costs to be 50% of the total cost of the blower, dust collector, control panel, other miscellaneous equipment and the HEPA filter unit, if applicable."
- CLAIM: A portable extraction unit used in a NIOSH boiler-rehabilitation study had a one-half horsepower (370 watt) fan motor and weighed about 35 kg (77 lbs) (run without filters in that study).
  QUOTE [Q-25-lev-boiler-rehab-welding p.3]: "A one-half horsepower (HP) (370 watt) motor powers the fan. Unit 1 weighed approximately 35 kg (77 lbs)"
- CLAIM: That unit's expected flow at the hood was 1,000 m3/hr (588 cfm).
  QUOTE [Q-25-lev-boiler-rehab-welding p.3]: "is expected to be 1,000 m3/hr (588 cfm)."
- CLAIM: The NIOSH pilot cartridge unit's weight is printed as 3175 kg (1,440 lb); the two figures do not agree, so one is a misprint in the source.
  QUOTE [Q-14-niosh-81-113-recirculation-air-cleaners p.87]: "Weight: 3175 kg (1,440 lb) Electrical: 110 v, 60 Hz, 1 amp"

### Inferences
- Across four decades the collector box itself is the small part of the bill: at kiln scale (1,000–3,000 m3/h) the printed numbers bracket roughly $3,000 (portable unit) to $26,000 (EPA's 2,000 scfm industrial unit), while ducting, hood/booth, installation and permitting multiplied the California system cost by more than four.

### Gaps
- No European price list or procurement document for W3 units was retrieved. CPWR's reports on two other portable units (said in search results to print retail prices of $1,575 and $1,200) are on a host that refused the request; see Excluded.
- No printed replacement price for a W3 or PTFE cartridge beyond California's $90 per 250 square foot cartridge and $300 per HEPA filter (2004).

## 7. Thermal spray, laser cutting, plasma tables and metal 3D printing

### Takeaway
Thermal-spray shops in California had mostly moved to dry cartridge or HEPA filtration by 2004; cutting fume of 0.2–0.65 µm blocks HEPA filters within hours unless a cleanable prefilter is used; water tables are the HSE default for mechanised plasma cutting but no measured efficiency was found; metal-AM machines trap condensate on in-line filters and the open literature retrieved gives hazards, not efficiencies.

### Cited Findings
- CLAIM: Of California thermal-spray facilities using chromium, the best control device was a HEPA filter at 15, a dry filter at 9, a water curtain at 2, and 4 were uncontrolled (regulator's facility survey; second figure in each pair is facilities using nickel).
  QUOTE [Q-05-carb-thermal-spray-isor p.62]: "HEPA Filter 15 17 Dry Filter 9 10 Water Curtain 2 3 Uncontrolled 4 5"
- CLAIM: The regulator's emission-factor table pairs 90% with a water curtain, 99% with a dry filter and 99.97% with a HEPA filter as example devices (assigned control efficiencies, not tests).
  QUOTE [Q-05-carb-thermal-spray-isor p.64]: "90% Ctl. Eff. 1 (e.g. Water Curtain) 99% Ctl. Eff. (e.g. Dry Filter) 99.97% Ctl. Eff. (e.g., HEPA Filter)"
- CLAIM: The regulator states HEPA filters can achieve greater than 99.9% control efficiency, citing SDAPCD, 1998.
  QUOTE [Q-05-carb-thermal-spray-isor p.53]: "HEPA filters can achieve greater than 99.9% control efficiency (SDAPCD, 1998), but they can cost significantly more than a water curtain booth."
- CLAIM: Thermal-spray filter change-out was assumed every year at 1000 operating hours per year for the HEPA case and every 2 years at 250 hours for cartridge-only cases.
  QUOTE [Q-06-carb-thermal-spray-appg-cost p.6]: "Operating Hours/Year 1000 250 250 250 Filter Change out Frequency Every Year Every 2 Years Every 2 Years Every 2 Years"
- CLAIM: Cutting-fume particles from plasma and oxyacetylene cutting of stainless steel were reported at 0.2 to 0.3 µm ("um" in the scan), which is why HEPA filters block (literature summary in the EU report).
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.13]: "distributions were found to be in the range 0.2 um to 0.3 um for cutting stainless steel by plasma and oxyacetylene torch."
- CLAIM: The EU programme concluded that the ESP and the pulse-cleaned cartridge filter were the two prefilters suitable for further development, and the ESP was specified for the reactor decommissioning project.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.25]: "Several forms of prefilters have been tested. Two - the ESP and cartridge filters - have proved suitable for further development."
- CLAIM: A high-gradient magnetic separator (HGMS) tested as prefilter on cutting fume performed poorly and the work was terminated.
  QUOTE [Q-24-eu-thermal-cutting-aerosols-filtration p.20]: "The work was terminated shortly after this following a decision not to use the HGMS as a prefilter."
- CLAIM: In a plasma-arc glove-box job with a loosely packed fibreglass prefilter, only two HEPA filter changes were required during the whole column-cutting operation (US decommissioning report; scan text).
  QUOTE [Q-07-osti-10151409-sequoyah-plasma-arc p.43]: "the fact that only two H.E.P.A. filter changes were requiredat a cost of approximately $I,000 during the entire SX"
- CLAIM: A NIOSH-evaluated fabrication shop cut on a computer-controlled plasma table with a particle-capturing water bath.
  QUOTE [Q-31-niosh-hhe-2019-0215-3371 p.9]: "A computer-controlled plasma cutting table equipped with a particle-capturing water bath was used to cut out custom pieces prior to fabrication."
- CLAIM: Metal-AM condensate is trapped on an in-line filter element where it resembles soot (patent background statement).
  QUOTE [Q-26-us10974184-am-filter-assembly Background]: "Although it is relatively easy to trap such fine condensates within a filter element arranged in-line with the gas flow (where the collected residue resembles soot)"

### Inferences
- Arc-wire spray of zinc, tin or babbitt was not separately characterised in any retrieved regulatory or test text; the thermal-spray evidence is about chromium and nickel materials and treats the collector generically.

### Gaps
- Arc-wire spray of zinc, tin or babbitt with measured collector performance: nothing beyond round-2 sources J-35 and J-37.
- Dry table versus water table plasma cutting with measured emissions: only vendor claims surfaced in search; nothing retrievable with data.
- Measured filtration efficiency in a metal 3D printer's gas loop: not found.

## Sources (new in this thread)

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence statement | Type |
|---|---|---|---|---|---|---|---|
| Q-01-flynn-susi-2012-lev-welding-review | Flynn MR, Susi P. Local exhaust ventilation for the control of welding fumes in the construction industry: a literature review. Ann Occup Hyg 56 (author copy on CDC Stacks) | 2012 | https://stacks.cdc.gov/view/cdc/193574/cdc_193574_DS1.pdf | curl | 9944 | not determined | peer-reviewed |
| Q-02-hse-hsg258-lev | HSE. Controlling airborne contaminants at work: a guide to local exhaust ventilation (HSG258) | 2017 (third edition) | https://www.hse.gov.uk/pubns/priced/hsg258.pdf | curl | 36171 | Open Government Licence stated | government |
| Q-03-hse-wl3-welding-lev | HSE. WL3 COSHH essentials for welding, hot work and allied processes: welding fume control with LEV | n.d. | https://www.hse.gov.uk/pubns/guidance/wl3.pdf | curl | 3105 | not determined | government |
| Q-04-dguv-ifa-w3-flyer | IFA/DGUV. Welding Fume Separation Equipment: Testing and certification (flyer 08/2025). Complete short document | 2025 | https://publikationen.dguv.de/widgets/pdf/download/article/5178 | curl | 712 | not determined | government |
| Q-05-carb-thermal-spray-isor | California Air Resources Board. Initial Statement of Reasons, Airborne Toxic Control Measure for thermal spraying | 2004 | https://arb.ca.gov/regact/thermspr/isor.pdf | curl | 37210 | not determined | government |
| Q-06-carb-thermal-spray-appg-cost | California Air Resources Board. Thermal Spraying ATCM ISOR, Appendix G: Summary of cost analysis methodology | 2004 | https://ww2.arb.ca.gov/sites/default/files/barcu/regact/thermspr/appg.pdf | curl | 2031 | not determined | government |
| Q-07-osti-10151409-sequoyah-plasma-arc | Sequoyah Fuels Corp. Design and use of plasma arc cutting equipment (DOE contract DE-AC06-83RL10382), OSTI 10151409. Scanned; text layer has OCR errors | undated in the text read (1980s DOE contract report) | https://www.osti.gov/servlets/purl/10151409 | curl | 7353 | US government-sponsored report disclaimer | government |
| Q-08-cpwr-lincoln-xtractor-lev | Meeker J (ed. Susi P). Welding fume LEV evaluation: the Lincoln Electric X-Tractor portable LEV system. CPWR | 2014 | https://stacks.cdc.gov/view/cdc/221379/cdc_221379_DS1.pdf | curl | 3149 | © 2014 CPWR | other (research centre report) |
| Q-09-ifa-gs-ifa-m03-pruefgrundsatz | IFA. Prüfgrundsatz GS-IFA-M03: Einrichtungen zum Erfassen und Abscheiden von Schweißrauch, Ausgabe 01/2017 | 2017 | https://presse.dguv.de/medien/dguv-test-medien/_pdf_zip_doc_ppt/pruefgrundsaetze/ifa/gs-ifa-m03.pdf | curl | 1555 | not determined | standard (test principle) |
| Q-10-epa-catc-fabric-filter-cartridge | US EPA. Air Pollution Control Technology Fact Sheet: Fabric filter, cartridge collector type with pulse-jet cleaning, EPA-452/F-03-004 | 2003 (from document number EPA-452/F-03-004) | https://19january2021snapshot.epa.gov/sites/static/files/2020-08/documents/ff-cartr.pdf | curl (EPA's own snapshot host) | 3168 | not determined | government |
| Q-11-csb-hayes-lemmerz | US Chemical Safety and Hazard Investigation Board. Investigation report: aluminum dust explosion, Hayes Lemmerz International, Huntington, Indiana | 2005 | https://www.csb.gov/assets/1/20/Hayes_Report.pdf | curl | 22811 | not determined | government |
| Q-14-niosh-81-113-recirculation-air-cleaners | Holcomb ML, Scholz RC. Evaluation of air cleaning and monitoring equipment used in recirculation systems. DHHS (NIOSH) Publication 81-113. Scanned; OCR errors | 1981 | https://stacks.cdc.gov/view/cdc/209408/cdc_209408_DS1.pdf | curl | 48798 | not determined | government |
| Q-15-donaldson-thermal-spray-hood-design | Donaldson Company. Thermal spray dust collection hood design (technical article) | n.d. | https://www.donaldson.com/en/resources/technical-articles/thermal-spray-dust-collection-hood-design/ | curl | 1515 | not determined | manufacturer |
| Q-16-dguv-209-077-schweissrauche-lueftung | DGUV Information 209-077. Schweißrauche – geeignete Lüftungsmaßnahmen | 2018 | https://publikationen.dguv.de/widgets/pdf/download/article/797 | curl | 1499 | not determined | government |
| Q-17-bonthoux-2016-fume-extraction-torch | Bonthoux F. Factors affecting the capture efficiency of a fume extraction torch for gas metal arc welding. Ann Occup Hyg 60(6):761 (PMC4915519) | 2016 | https://www.ebi.ac.uk/europepmc/webservices/rest/PMC4915519/fullTextXML | curl | 4771 | CC BY-NC-ND 3.0 | peer-reviewed |
| Q-18-dguv-209-096-schweissrauchminderung | DGUV Information 209-096. Schweißrauchminderung im Betrieb | 2023 | https://publikationen.dguv.de/widgets/pdf/download/article/4732 | curl | 11519 | not determined | government |
| Q-19-dguv-fbhm-077 | DGUV Fachbereich AKTUELL FBHM-077. Schweißrauche: wirksam erfassen und abscheiden | 2021 | https://publikationen.dguv.de/widgets/pdf/download/article/4398 | curl | 1382 | not determined | government |
| Q-21-mdpi-processes-13-1942-laser-cut-np | Paulin N et al. Evaluation of particle and nanoparticle emissions in fiber and CO2 laser cutting processes. Processes 13:1942 | 2025 | https://mdpi-res.com/d_attachment/processes/processes-13-01942/article_deploy/processes-13-01942.pdf | curl | 6866 | CC BY | peer-reviewed |
| Q-22-ecfr-29cfr1910-252 | 29 CFR 1910.252 Welding, cutting and brazing: general requirements (eCFR versioner, 2026-12-11) | 2026 | https://www.ecfr.gov/api/versioner/v1/full/2026-12-11/title-29.xml?part=1910&section=1910.252 | curl --compressed (the API requires response compression) | 5000 | not determined | government (regulation) |
| Q-24-eu-thermal-cutting-aerosols-filtration | Bishop A. Ventilation and filtration techniques for handling aerosols produced by thermal cutting operations. EUR 12321 EN, Commission of the European Communities. Scanned; OCR errors | 1989 | https://op.europa.eu/o/opportal-service/download-handler?identifier=c2a63aa3-1cce-42d7-8048-633190cc1399&format=pdf&language=en&productionSystem=cellar | curl (21.5 MB) | 15079 | © ECSC-EEC-EAEC 1989 | government |
| Q-25-lev-boiler-rehab-welding | Wallace M, Fischbach T. Effectiveness of local exhaust for reducing welding fume exposure during boiler rehabilitation. Appl Occup Environ Hyg 17(3) (copy on CDC Stacks). Some glyphs garbled in text layer | 2002 | https://stacks.cdc.gov/view/cdc/199102/cdc_199102_DS1.pdf | curl | 5072 | not determined | peer-reviewed |
| Q-26-us10974184-am-filter-assembly | US 10,974,184 B2. Filter assembly (additive manufacturing apparatus; Renishaw) | 2021 | https://patents.google.com/patent/US10974184B2/en | curl | 16059 | not determined | patent |
| Q-27-hse-hsg103-combustible-dusts | HSE. Safe handling of combustible dusts: precautions against explosions (HSG103) | 2003 | https://www.hse.gov.uk/pubns/priced/hsg103.pdf | curl | 12518 | not determined | government |
| Q-28-aria-50150 | BARPI ARIA database, accident no. 50150, explosion at a metallurgical plant, Issoire, 06/05/2017. Complete short document (page text 834 words including site navigation) | 2017 | https://www.aria.developpement-durable.gouv.fr/accident/50150_en/?lang=en | curl | 834 | not determined | government |
| Q-31-niosh-hhe-2019-0215-3371 | Methner MM. Evaluation of metals exposure in an architectural metal fabrication shop. NIOSH HHE Report 2019-0215-3371 | 2020 | https://stacks.cdc.gov/view/cdc/172328/cdc_172328_DS1.pdf | curl | 3734 | not determined | government |
| Q-32-inrs-ed668-soudage-ventilation | INRS. Opérations de soudage à l'arc et de coupage. Guide pratique de ventilation no. 7, ED 668 | 2014 (per INRS catalogue listing; not checked in text) | https://www.inrs.fr/dam/inrs/CataloguePapier/ED/TI-ED-668.pdf | curl | 20046 | © INRS | government |
| Q-33-hse-wl15-plasma-cutting | HSE. WL15 Plasma arc cutting: COSHH essentials for fixed equipment | n.d. | https://www.hse.gov.uk/pubns/guidance/wl15.pdf | curl | 1416 | not determined | government |
| Q-35-inrs-ed6181 | INRS. Nanomatériaux: ventilation et filtration de l'air des lieux de travail, ED 6181 | 2014 | https://www.inrs.fr/dam/inrs/CataloguePapier/ED/TI-ED-6181.pdf | curl | 7731 | © INRS, 2014 | government |
| Q-38-niosh-79-143a-recirculation-validation-v1 | NIOSH. Validation of a recommended approach to recirculation of industrial exhaust air, volume I. DHEW (NIOSH) Publication 79-143A | 1979 | https://stacks.cdc.gov/view/cdc/209354/cdc_209354_DS1.pdf | curl | 66064 | not determined | government |
| Q-39-aluminum-assoc-safe-handling-fine-particles | The Aluminum Association. Guidelines for handling aluminum fines generated during various aluminum fabricating operations (F-1) | undated in text (file path dated 2021-11) | https://www.aluminum.org/sites/default/files/2021-11/Safe_Handling-Aluminum_Fine_Particles.pdf | curl | 2439 | not determined | other (trade association guidance) |
| Q-40-imca-fire-welding-fume-extraction | International Marine Contractors Association. Safety flash: fire in welding fumes extraction system | 2020 (page states published 25 August 2020) | https://www.imca-int.com/resources/safety/safety-flashes/2520-fire-in-welding-fumes-extraction-system/ | curl | 1033 | not determined | practitioner |

Earlier-round sources cited here by their existing IDs: D-18-epa-costmanual-baghouses (EPA Air Pollution Control Cost Manual, baghouse chapter; page image of Table 1.5 read), E-29-doe2003-hdbk1169-ch3 (DOE Nuclear Air Cleaning Handbook chapter 3).

## Excluded - full text not retrieved

- HSE Research Report RR683, Effective control of gas shielded arc welding fume; RR1010, Standardisation of the measurement of capture efficiency of on-gun extraction. URLs tried: https://www.hse.gov.uk/research/rrpdf/rr683.pdf (and upper-case path variants, /research/assets/docs/), rr1010.pdf likewise: HTTP 404 on all. UNVERIFIED LEAD: capture efficiencies by hood position and for on-gun extraction.
- HSE Operational Circulars OC 668/22 (plasma cutting) and OC 668/30 (oxy-fuel cutting): HTTP 404. UNVERIFIED LEAD: fume control guidance for cutting.
- National Shipbuilding Research Program reports NSRP 7-96-9 Welding Fume Study (1999) and NSRP 0457 (1995), https://apps.dtic.mil/sti/pdfs/ADA446586.pdf and ADA455525.pdf: HTTP 403 from the host; no other copy sought through an archive of the blocked URL. UNVERIFIED LEAD: field evaluations and cost estimates of six welding-fume controls in shipyards.
- CPWR evaluations of the Eurovac II and Trion AirBoss One-Man portable units, https://elcosh.org/record/document/3912/d001349.pdf, /3909/d001346.pdf, /3910/d001347.pdf: HTTP 406. UNVERIFIED LEAD: retail prices and exposure reductions for two more portable filtered units.
- Meeker, Susi, Flynn 2007, Manganese and welding fume exposure and control in construction, goiam.org copy: connection failed. UNVERIFIED LEAD: 75% manganese reduction with a portable unit.
- Ku et al. / KAIST, HEPA filter performance with plasma-arc cutting aerosol, https://dspace.kaist.ac.kr/bitstream/10203/274104/1/000526899400021.pdf and koasas mirror: connection timed out / returned an HTML stub. UNVERIFIED LEAD: HEPA pressure-drop growth and lifetime under plasma cutting aerosol.
- Lorraine/INRS theses and papers on filtration of metallization fume on HAL (tel-04249617, tel-01751433, hal-01278700): connection failed or HTTP 503. UNVERIFIED LEAD: granular-bed and cartridge filtration of zinc/aluminium arc-spray fume. (Round 2 already holds J-35 and J-37 from the same group.)
- Bémer et al. 2013, Powder Technology, clogging and cleaning cycles of a pleated cartridge on thermal-spray ultrafine particles; Lee et al. 2023, Aerosol Science and Technology, woven metal-fibre prefilters for plasma-torch aerosol: publisher pages only, no open copy located. UNVERIFIED LEAD: cartridge cycle data; prefilter 60–70 % at 0.3 µm.
- INRS note ND 2241 (URL from search): HTTP 404.
- NIOSH HHE HETA 88-136-1945 (Miller Thermal, arc spray): PDF retrieved but it is a scan with no usable text layer (469 words in 48 pages); deleted.
- NIOSH 78-124, A recommended approach to recirculation of exhaust air (stacks.cdc.gov 21552): 70 MB, over the 25 MB limit; deleted.
- The Fabricator articles on thermal-spray dust collection (air-to-cloth ratios for arc spray): HTTP 403. UNVERIFIED LEAD: a cartridge air-to-cloth ratio of 0.6 for twin-wire arc spray and 1.3 for flame spray.
- ISO 15012-1, ISO 21904-1/-2, NFPA 484, NFPA 652, ACGIH Industrial Ventilation manual: not open; not fetched.

## Looked for, not found

- Size-resolved efficiency of modern nanofibre or PTFE-membrane cartridges on welding fume: web searches ("welding fume" cartridge nanofiber PTFE fractional efficiency), Europe PMC open-access queries (title "welding fume" with filter/filtration/collector; "metal fume" with pressure drop). Only vendor claims.
- Any measured efficiency of wet downdraft tables, water tables or wet collectors on welding/plasma fume: searches on water table versus downdraft, HSE and NIOSH documents. Only assigned values (70–90 % for water curtains) and vendor statements.
- US Navy/Army design criteria for welding or thermal-spray ventilation: UFC 3-410-04 (2017) and UFC 3-410-04N (2004) were fetched and contain no welding or thermal-spray chapter; both deleted.
- OSHA hexavalent-chromium final rule preamble (2006) was fetched and searched for unit costs of portable LEV; none in the preamble text (the full economic analysis is a separate docket document not retrieved); deleted.
- EPA area-source rule for nine metal fabrication categories (40 CFR 63 subpart XXXXXX final rule, 2008) fetched and searched for control costs; none found; deleted.
- Metal additive manufacturing: NIOSH HHE 2023-0034-3409, the Stefaniak 2021 review, a Finnish control-approach sheet, two open-access papers on gas-loop filtration and filter moisture were fetched; none prints filter efficiency, loading or a filter-fire investigation; all deleted. Only the patent background (Q-26) is used.
- HEPA loading curves in g/m2 for welding or cutting fume: OSTI and web searches; only the EU report's pressure-drop ratios and the DOE handbook caveat.
- Test aerosol and loading protocol of ISO 21904-2 beyond "MAG welding fume": IFA and DGUV documents only.
- Limestone or other precoat dosing for metal fume collectors: nothing beyond the NIOSH factory-precoated cartridges.
- IFA positive list of certified W3 units with flows and filter areas: referred to in Q-04 as part of the IFA handbook; not located as an open file.
- Permission system: no action was denied by the permission system in this thread. Host-level refusals (403, 404, 406, timeouts) are listed under Excluded and were not worked around.

## What this changes for the kiln design (my reasoning)

1. A cleanable cartridge or bag filter is the tested answer for sub-micron metal fume at kiln-vent flows. Three campaigns on real fume (welding at 1,700–2,500 m3/h, cutting at 500 and 1,250 m3/h) put outlet concentration at about 0.005–0.07 mg/m3 [Q-14 p.89 table read; Q-24 p.39, p.40, p.19]. Transfer: good for particle size (0.2–0.7 µm fume in both) and for flow scale; the kiln differs in being far more dilute in metal, hotter upstream and wet after a quench. Dilute inlet lowers percent efficiency but not outlet concentration (Q-10 p.1 "constant outlet").
2. Size the filter generously. The measured filter velocities were 0.25–0.38 m/min on welding fume and about 1 m/min on a nanofibre cartridge [Q-14 p.88; Q-24 p.18 with CALC]; INRS asks for up to ten times the usual area for welding and spraying fume [Q-35 p.20]; EPA's manufacturer table rates metallurgical fume at 1.3 and silica fume at 0.7 acfm/ft2 before derating [D-18 p.29 table read]. For 1,000 m3/h that means of the order of 44–67 m2 of pleated media at the two NIOSH test velocities (1,000/60 = 16.7 m3/min; 16.7/0.38 = 44 m2 and 16.7/0.25 = 67 m2), against about 26 m2 at the table's unadjusted welding-fume factor (2.1 ft/min x 0.3048 = 0.64 m/min; 16.7/0.64 = 26 m2). Transfer: the kiln's fume mass is far lower than a welding shop's, which helps life, but freshly condensed oxide fume is at the difficult end of the table.
3. Precoat new elements. Without precoat a new cartridge passed almost 5 percent and took about 16 days to settle; with precoat it started at 0.4 percent [Q-14 p.88]. A kiln fired a few times a month would otherwise spend most of its life in the break-in state. Transfer: direct; the mechanism (cake formation) does not depend on the metal.
4. Do not rely on a small two-stage ESP as the only particulate stage. Tested units ran from 98 % clean down to 76–86 % as tens of grams collected, with one-pass penetration near 20 percent on welding fume [Q-14 p.32; Q-38 p.196; Q-24 p.37, p.27]. An ESP remains a low-pressure-drop prefilter option (it halved HEPA loading rate in Q-24 p.40), but it adds ozone and cleaning duty [Q-14 p.34]. Transfer: these are dry two-stage units; the wet ESP evidence from earlier rounds is a different device.
5. A HEPA stage needs a cleanable prefilter, or it becomes a consumable: unprotected HEPAs were changed three times in nine cutting runs at 1,500 m3/h [Q-24 p.23], and DOE warns its loading allowance may be optimistic for metal fume [E-29 p.14]. Behind a cartridge filter a HEPA showed no pressure rise in 600 minutes [Q-24 p.19], while a fibreglass afterfilter added nothing measurable behind a caked cartridge [Q-14 p.88]. Transfer: kiln fume loads are lower than cutting fume by orders of magnitude, so HEPA-only may be tolerable for an electric kiln vent, but not for a reduction or salt firing with a real fume load.
6. Temperature and moisture decide the media, not efficiency. Paper cartridges stop at about 95°C, polyester/aramid felts at 200°C, and the gas must stay above the dew point [Q-10 p.2]. A filter placed after a water quench, venturi and packed bed receives saturated gas, which contradicts that rule unless the gas is reheated or diluted; a filter placed before the wet stages must take hot gas and any sticky condensables. This ordering question is the main thing the hot-metal industries' practice raises for the kiln train. Transfer: direct.
7. Check the wet stages for hydrogen. A venturi plus caustic scrubber on aluminium/zinc furnace fume exploded when metal-bearing dust reached the caustic sump [Q-28]; aluminium guidance requires purge-before-start and two hours of post-run ventilation on wet collectors [Q-39 p.5]. Transfer: limited, because kiln fume is normally oxide and not metal; relevant if strongly reduced metal fume (zinc, tin, lead condensed as metal) or aluminium-bearing dust can reach an alkaline sump.
8. Treat a loaded fume filter as a fire load and change it by pressure drop, with an alarm. A blocked welding-fume filter self-heated and burned; the supplier's limit was 2000 Pa [Q-40]; HSE and EN ISO 21904-1 both ask for a blocked-filter or low-flow warning [Q-03 p.2; Q-04 p.3]. Transfer: direct for the alarm; the self-heating needs partly unoxidized metal, less likely with kiln oxide fume, but cellulose media has poor fire resistance in any case [Q-24 p.18].
9. Budget: the collector box at 1,000–3,000 m3/h is a few thousand to about $26,000 in the printed sources [Q-08 p.3; Q-10 p.3 with CALC], and in the one fully itemised small system the collector was under a quarter of installed cost [Q-06 p.4]. Transfer: US prices from 1980, 2002, 2004 and 2013, not adjusted; no current or European price was retrieved.

## Checker

Summary line pasted after the final run:

reference/fume-capture/notes/3-tin-fume-in-hot-metal-processes/metal_fume_collectors.md: 165 quotes, 165 verified, 0 failed

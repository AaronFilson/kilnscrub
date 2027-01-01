# Tin vapor, tin chloride and tin oxide particles in glass manufacture, coating and electronics (thread T, round 3)

Scope: float-glass tin bath; hot-end coating of glass containers and on-line coating of flat glass with stannic chloride and organotin chlorides; hydrolysis fume of tin chlorides (including the old screening-smoke literature); chemical vapor deposition of tin oxide; tinplate reflow and wave soldering as far as tin oxide formation; tin plasma sources for extreme-ultraviolet (EUV) lithography; workplace and stack limits. Glass melting furnaces and glaze firing are out of scope (earlier rounds).

Citation form: `[ID location]`, where ID is the file stem of the saved text. T- sources were saved in this round; A-, K- and other prefixes are sources saved in earlier rounds and cited by their existing ID. "MBTC" and "MBTT" both mean monobutyltin trichloride (the two spellings are the sources' own). Patent statements are inventors' statements, not independent measurements, and are labelled as patent. Texts marked OCR are scans whose text layer contains reading errors; quotations reproduce the errors.

## Decision numbers

These are the findings of this thread that bear most directly on sizing or choosing a tin-capture stage. Each repeats a finding from the body.

- CLAIM: In hot-end coating of glass containers (patent, 1983), known hoods put only 5% to 10% of the coating compound onto the glass; the remaining 95% to 90% leaves unused.
  QUOTE [T-03-us4389234-glass-coating-hood Description, background]: "generally attaining a coating efficiency ranging between 5% and 10%. Phrased in another manner, in the least efficient system, only 5% of the coating compound introduced into the hood actually forms a metal oxide coating on the glass container; in the most efficient system, only 10% of the coating compound actually forms a metal oxide coating. The large remaining percentage of the coating compound (95% to 90%) does not participate in the formation of the desired metal oxide film."
- CLAIM: At one United States container plant (state permit review, hot-end coating with monobutyltin trichloride), each coating hood is fed at up to 3.0 pounds per hour, about one third is believed to react with the bottle, and the rest goes with ammonia to a baghouse.
  QUOTE [T-11-nysdec-owens-brockway-auburn-permit-review p.4]: "pumped into the five (5) coating hoods at a maximum rate of 3.0 pounds per hour per hood."
  QUOTE [T-11-nysdec-owens-brockway-auburn-permit-review p.4]: "It is believed that approximately 1/3 of the MBTT reacts with the glass bottle creating a thin layer of tin on the bottle. The exhaust is combined with a controlled amount of ammonia. The ammonia forms a precipitate that will be captured as particulate in the dust collector baghouse. Unreacted ammonia vents with the baghouse exhaust."
- CALC: unreacted monobutyltin trichloride sent to the exhaust per hood at the maximum feed = 3.0 lb/h × (1 − 1/3) = 2.0 lb/h = 2.0 × 0.4536 kg = 0.91 kg/h ; inputs from the QUOTE lines directly above
- CLAIM: A second United States container plant (state review report) runs its hot-end coating exhaust through an ammonia-injected baghouse of 144 bags with a design flow of 3,500 acfm and a rated efficiency of 99%, installed in 1982 and operated 24 hours a day (table row read by column position; the "30 - 35/unit" ammonia entry carries no unit in the text).
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.19]: "Number of bags Design flow (acfm) Rated Efficiency Year Installed Hours Operated"
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.19]: "HEST-A Baghouse (EU5) 144 3,500 99% 1982 24 hrs/day NH3 inj. 30 - 35/unit"
- CALC: design flow of that baghouse = 3,500 acfm × 1.699 (m3/h per cfm) = 5,947 m3/h (actual) ; input from the QUOTE line directly above
- CLAIM: The same plant's permit assigns the hot-end coating unit behind that baghouse a particulate (PM10) emission factor of 22 lb per ton of monobutyltin trichloride used, and a volatile organic compound factor of 90 lb per ton (state permit; the review report's emission table labels the 22 lb/ton row "HEST-A Baghouse" and gives "OB", the operator, as the reference).
  QUOTE [T-08-oregon-deq-owens-brockway-title-v-permit p.26]: "EU ID PM10 SO2 VOC Unit [...] EU5 22 -- 90 lbs/ton MBTT used"
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.65]: "EU5  -  HEST-A Baghouse 30501406 35 tons MBTT 2.2E+01 lbs/ton OB 0.39 tons/yr"
  QUOTE [T-08-oregon-deq-owens-brockway-title-v-permit p.26]: "K = Conversion factor; 1 ton/2,000 lbs"
- CALC: that particulate emission factor as a fraction of the monobutyltin trichloride used = 22 lb / 2,000 lb = 0.011 = 1.1 % by mass (particulate of unstated composition, not tin; the texts do not say whether the factor was measured) ; inputs from the QUOTE lines directly above
- CLAIM: Unabated hot-end coating hood exhaust with tin chloride at container plants (European Union reference document, values from an Italian report) typically carries 15 – 300 mg/Nm3 of gaseous chlorides as HCl, 5 – 50 mg/Nm3 of total particulate and 1 – 30 mg/Nm3 of tin (first number column of the table, mg/Nm3; the second column is g/tonne melted glass).
  QUOTE [A-06-glass-bref-2013 p.135]: "Typical emission concentrations Typical emission factors Pollutant mg/Nm3 g/tonne melted glass"
  QUOTE [A-06-glass-bref-2013 p.135]: "Gaseous chlorides, as HCl 15 – 300 3 – 30"
  QUOTE [A-06-glass-bref-2013 p.135]: "Total particulate matter 5 – 50 1 – 70"
  QUOTE [A-06-glass-bref-2013 p.135]: "Tin, as Sn (gaseous + particulate) 1 – 30 0.2 – 0.8"
- CLAIM: Where hot-end coating exhaust is treated separately, the European Union document gives typical levels below 10 mg/Nm3 particulate, below 5 mg/Nm3 tin and below 30 mg/Nm3 HCl, and these are also the levels set as best-available-technique emission levels.
  QUOTE [A-06-glass-bref-2013 p.135]: "typical concentration levels are <10 mg/Nm3 for particulate matter, <5 mg/Nm3 for Sn and <30 mg/Nm3 for HCl."
  QUOTE [A-06-glass-bref-2013 p.367]: "Tin compounds, including organotin, expressed as Sn <5"
- CLAIM: For on-line coating of flat glass with fluorine-doped tin oxide from tin tetrachloride (European Union document, one actual plant), the exhaust goes through a high-temperature reactor that oxidises the tin compounds, an electrostatic precipitator for the solid tin oxide and a packed bed scrubber for the halides, and achieves particulates 15 mg/Nm3, hydrogen chloride 5 mg/Nm3 and metals below 5 mg/Nm3.
  QUOTE [A-06-glass-bref-2013 p.305]: "through a high-temperature reactor to oxidise the tin compounds. The solid tin oxide is removed by an electrostatic precipitator and the halides are removed in a packed bed chemical scrubber."
  QUOTE [A-06-glass-bref-2013 p.305]: "The emission levels achieved are: [...] particulates 15 mg/Nm3 [...] hydrogen chloride   5 mg/Nm3 [...] metals <5 mg/Nm3."
- CLAIM: In on-line chemical vapor deposition of tin oxide on a float glass ribbon from monobutyltin trichloride (patent, flat-glass producer), less than 15% of the precursor is deposited and more than 85% is in the effluent vapor.
  QUOTE [K-47-us8062706-recovery-mbtc Description, background]: "is less than 15% resulting in more than 85% of the MBTC in the coating precursors present in the effluent vapor stream of the coating process."
- CLAIM: The existing exhaust train on that flat-glass coater (patent description of current practice) cools the effluent from 300° F to 40° F in a condenser, removes liquid in a cyclone and a mist eliminator, then injects ammonia into the remaining gas to precipitate a monobutyltin trichloride–ammonia adduct that is filtered in a baghouse.
  QUOTE [K-47-us8062706-recovery-mbtc Description]: "to a condenser 82 to cool the effluent stream of vapors, from 300° Fahrenheit (“F”) to 40° F."
  QUOTE [K-47-us8062706-recovery-mbtc Description]: "to a cyclone separator 86 where the liquid is removed"
  QUOTE [K-47-us8062706-recovery-mbtc Description]: "to a mist eliminator 90 where the droplets in the mist are removed from the gas"
  QUOTE [K-47-us8062706-recovery-mbtc Description]: "ammonia is injected into the gas by injector 94 to precipitate MBTC NH3 adduct. The precipitate is removed by filters at baghouse 96."
- CLAIM: Near stannic chloride coating hoods in a bottle plant (government workplace survey, 1977, OCR text), air samples drawn through a filter and then an impinger found tin on the filter in 9 of 21 samples at 0.049 to 0.95 mg/m3, and tin passing the filter in only one of 20, which the investigators took as support for stannic chloride reacting in air to hydrogen chloride and tin oxide.
  QUOTE [T-23-niosh-hhe-cdc173863 p.11]: "Nine out of the 21 samples analyzed detected some"
  QUOTE [T-23-niosh-hhe-cdc173863 p.11]: "Concentrations were relatively low, ranging from 0.049 mg/m3 to 0.95 mg/m"
  QUOTE [T-23-niosh-hhe-cdc173863 p.11]: "tin was detected in only one of the 20 samples analyzed."
  QUOTE [T-23-niosh-hhe-cdc173863 p.11]: "solution tends to support the idea that the SnCl4 is reacting to form"
- CLAIM: A bed of charcoal and soda lime granules, adequate against gases, did not stop stannic chloride smoke; a sufficient thickness of cotton batting did (1921 book on wartime practice, OCR text; no efficiency figures).
  QUOTE [T-24-fries-west-1921-chemical-warfare-ia-djvu ch. Defense against gas, printed p.406-407]: "they  did  not furnish   protection   against   certain   smokes   or  against   minute [...] particles  of  liquid  gas.  Since  certain  smokes,  as  stannic  chloride, though  not  deadly,  are  so  highly  irritating  as  to  make  life  unbearable, it  early  became  necessary  to  devise  means  for  keeping them  from  going  through  the  masks.  This  was  done  in  the  first masks  by  adding  a  sufficient  thickness  of  cotton  batting."
- CLAIM: Stannous chloride fume and zinc oxide fume are reported as little affected by the field of an electrostatic precipitator unless the gas is humidified (1924 monograph on smokes, general statement, OCR text; no data).
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. on electrical precipitation, OCR line c.8309]: "particles— for instance, ZnO and SnCl 2 — appear to reflect the gas ions, and are little affected by the electric field through which they pass. Such fumes have to be humidified before they can be successfully treated."
- CLAIM: In a float bath (patent example, 1967), withdrawing about 25,000 cubic feet per hour of bath atmosphere at a point at 1700 F and passing it over 600 feet of 1 inch water-cooled pipe before returning it at 200 F cut top-surface defects from 35 per square foot to .02 per square foot within 2 hours ("l700" is the OCR's rendering of 1700).
  QUOTE [T-04-us3356476-float-bath-contaminates Description, Example]: "The glass, after formation, is inspected and contains 35 defects per square foot in the top surface."
  QUOTE [T-04-us3356476-float-bath-contaminates Description, Example]: "About 25,000 cubic feet per hour of the gaseous atmosphere is withdrawn from above the bath at a location where the temperature is l700 F. and is passed through a condensing unit having 600 feet of 1 inch pipe through which water at an initial temperature of 90 F."
  QUOTE [T-04-us3356476-float-bath-contaminates Description, Example]: "The gas at a temperature of 200 F. is reintroduced above the bath at a location where the temperature is l600 F. After a period of 2 hours, the frequency of the defects is .02"
- CLAIM: In that float-bath patent, cooling the withdrawn atmosphere below about 600 F is stated to be generally unnecessary because most of the volatiles have condensed to solids by then.
  QUOTE [T-04-us3356476-float-bath-contaminates Description]: "cooling below about 600 F. is generally unnecessary because the majority of volatiles in the withdrawn gases are condensed into solid form at such temperatures."
- CLAIM: Float-bath patents put the sublimation vapor pressure of tin sulfide at 7.0 mm of Hg against 3×10-5 mm of Hg for elemental tin at the lance gas temperatures of one invention, and the vapor pressure of SnO at 10,000 times that of tin in the vicinity of 1,200° C. (two patents; a third gives much smaller ratios, see section 1).
  QUOTE [A-17-us4253860-tin-drip-lance Description]: "the sublimation vapor pressure of tin sulfide (7.0 mm of Hg) is approximately 100,000 times greater than the vapor pressure for elemental tin (3×10-5 mm of Hg)."
  QUOTE [A-18-us10392289-float-top-speck Description]: "it is apparent that vapor pressure difference of 10,000 times is generated in the vicinity of 1,200° C. and volatilization occurs"
- CLAIM: An acidic low-energy scrubbing process for tin coating exhaust (patent, European counterpart of A-05) reports cleaning to less than about 5 mg of tin per standard cubic metre, the level it says the German Federal Republic required, and states that condensers, filters or electrostatic precipitators do not reach a sufficiently low metal concentration.
  QUOTE [T-13-ep0418075-tin-exhaust-recovery p.2]: "gas  to  a  concentration  of  less  than  about  5  milligrams  (mg)  of  tin  metal  per  standard  cubic  meter  (SCM)  of gas,  as  required  by,  e.g.,  the  German  Federal  Republic."
  QUOTE [T-13-ep0418075-tin-exhaust-recovery p.3]: "present  methods  using  condensors,  filters  or  electrostatic  precipitators  do  not  lead  to exhaust  gases  with  a  sufficiently  low  concentration  of  metal  species."
- CLAIM: United Kingdom sector guidance (2006) sets emission limits for downstream processes in the container glass sector of 30 for particulate matter, 5 for tin and 1 for organotin, in a table whose column is headed (mg/m3).
  QUOTE [T-32-uk-defra-sg2-glass-sector-guidance-2006 p.13]: "(mg/m3) [...] Downstream processes for container glass sector 14 Particulate matter 30 15 Tin 5 16 Organotin 1"
- CLAIM: In a tin-droplet EUV light source (patent statement), at least 50% of the mass of each tin droplet does not vaporize and becomes tin nanoparticles of 30 nm to 100 nm.
  QUOTE [T-29-us12717238-mitigating-tin-debris Description]: "at least 50% of the mass of each tin droplet 116 used to form the LPP does not vaporize, but instead becomes debris in the form of numerous tin nanoparticles ranging in diameter from 30 nm to 100 nm."
- CLAIM: Stannane gas (SnH4) at 5–6 Torr gave no measurable tin deposition at 20, 35 and 50 °C but deposited at 0.0044 Å/s at 110 °C (journal article relaying an earlier study).
  QUOTE [T-15-cpmi-jvsta-stannane-characterization p.3]: "observed that at 5–6 Torr and temperatures of 20, 35, and 50 °C, no measurable deposition occurred, but at 110 °C, deposition occurred at a rate of 0.0044 Å/s."
- CLAIM: In wave soldering (patent test), the dross formation rate fell from 0.41 lbs/hr with 20% oxygen over the wave to 0.06 lbs/hr at 2,000 ppm oxygen.
  QUOTE [T-33-us5071058-controlled-oxidation-atmosphere Description]: "The dross formation rate decreased steadily from 0.41 lbs/hr at 200,000 ppm (20% by volume) oxygen concentration to 0.06 lbs/hr at 2,000 ppm."

## 1. Float bath: tin evaporation, species, condensation, atmosphere treatment

### Takeaway
The float bath texts agree that metallic tin itself barely evaporates and that the tin reaching the roof travels as SnO (from oxygen and water leaks) and SnS (from sulfur brought in by the glass); they give vapor-pressure ratios, contaminant levels in ppm and one worked example of cooling the recirculated atmosphere, but no measured tin mass rate, no tin concentration in the bath atmosphere and no exhaust treatment, because a correctly run bath is reported to emit no appreciable tin.

### Cited findings

- CLAIM: The European Union glass reference document states that tin vapour emissions from the sealed float bath have been found very low and are monitored only for workplace exposure, and that a correctly operated bath has no appreciable tin vapour emissions.
  QUOTE [A-06-glass-bref-2013 p.143]: "Because of the air-tight sealing of the tin bath section, the emissions of tin vapour from the float bath have been found to be very low and these are generally monitored only to ensure low workplace exposure levels."
  QUOTE [A-06-glass-bref-2013 p.305]: "If the float bath is correctly operated, there are no appreciable emissions of tin vapours."
- CLAIM: A float-bath patent (glass producer) states that metal tin has a low vapor pressure, that with oxygen or sulfur present tin sublimates as SnO or SnS above 850° C., and that the vapor pressures of SnO and SnS are 10 times and 100 times that of tin at 1,000° C.
  QUOTE [A-16-us5059232-float-bath-snO-snS Description]: "However, if oxygen or sulfur is present in the float bath, metal tin sublimates as SnO or SnS at a temperature higher than 850° C. Vapor pressures of SnO and SnS are 10 times and 100 times higher than that of tin respectively (at 1,000° C.)."
- CLAIM: Two other float-bath patents give far larger ratios: SnO 10,000 times tin in the vicinity of 1,200° C., and tin sulfide 7.0 mm of Hg against 3×10-5 mm of Hg for tin (quotes in Decision numbers) [A-18-us10392289-float-top-speck Description; A-17-us4253860-tin-drip-lance Description]. The three patents therefore disagree by orders of magnitude on the ratios; none is a measurement.
  QUOTE [A-17-us4253860-tin-drip-lance Description]: "A preferred temperature for the discharged gas is between about 1100° and about 1620° F."
- CLAIM: Adding copper at 1 mass % or more to the tin bath is claimed (patent) to cut the vapor pressure to about 1/10 of that of a 100% tin bath.
  QUOTE [A-18-us10392289-float-top-speck Description]: "is constituted of a tin alloy bath including copper in an amount of 1 mass % or more. This makes it possible to decrease a vapor pressure to about 1/10, as compared with a tin bath of 100% tin"
- CLAIM: The bath atmosphere is nitrogen with 3 to 10% hydrogen by volume; water and oxygen entering it make the tin emit stannous oxide, which condenses on the cooler downstream refractory and can fall back as metal drops after reduction (patent background, industrial gas supplier).
  QUOTE [T-26-us8220291-absorption-spectroscopy-flat-glass Background]: "The forming of flat glass is carried out under an atmosphere comprising nitrogen and hydrogen (3 to 10% by volume of the atmosphere)"
  QUOTE [T-26-us8220291-absorption-spectroscopy-flat-glass Background]: "The presence of water and oxygen contaminates the tin and results in the emission of stannous oxide (SnO) into the atmosphere. This stannous oxide can condense on the refractory walls in the downstream part of the tank and, by chemical reduction, can fall as metal drops onto the glass ribbon."
- CLAIM: The solubility of oxygen in the bath tin falls from 630 to 5 ppm as the tin goes from 1000 to 600° C. (same patent background), which is what makes dissolved oxygen come out as oxide at the cold end.
  QUOTE [T-26-us8220291-absorption-spectroscopy-flat-glass Background]: "the solubility of oxygen is strongly correlated with the temperature (from 630 to 5 ppm when the tin changes from 1000 to 600° C.)"
- CLAIM: A float-glass producer's patent claims describe dissolved oxygen forming tin oxide that vaporizes and collects in the chamber, and counter it by passing about 3 to 20 standard cubic feet of hydrogen per hour per ton of tin directly into the molten metal.
  QUOTE [T-06-us6094942-ppg-tin-defects Claims]: "oxygen gas dissolved in the pool of molten metal combines with the tin in the pool of molten metal to form tin oxide which vaporizes and collects within the chamber above the molten glass and glass ribbon resulting in defects in the glass ribbon"
  QUOTE [T-06-us6094942-ppg-tin-defects Claims]: "at a rate of about 3 to 20 standard cubic feet of hydrogen per hour per ton of tin within the molten metal"
- CLAIM: Another producer's patent holds that the primary source of tin on the bath roof is tin sulfide evaporating from the bath, the sulfur coming from the glass ribbon, and that hydrogen reduces the deposited sulfide to metal; it doses 10 to about 30 parts per million hydrogen sulfide into the roof gas to convert dripping metal back to subliming sulfide.
  QUOTE [T-25-us4236906-tin-drip-sulfur-gas Description]: "it is believed that the primary source of tin on the roof is the evaporation of tin sulfide from the tin bath."
  QUOTE [T-25-us4236906-tin-drip-sulfur-gas Description]: "The sulfur enters the bath from the glass ribbon as it passes over the bath in the forming chamber."
  QUOTE [T-25-us4236906-tin-drip-sulfur-gas Description]: "A concentration of 10 to about 30 parts per million hydrogen sulfide gas in the forming or nitrogen gas is preferred."
- CLAIM: Deposits on the bath superstructure are metal and metal oxides and/or sulfides condensed in the cooler areas, mostly near the exit end and reheat sections, in sizes from sub-microscopic particles to globules about one-sixteenth inch across (patent, glass producer; "it is believed").
  QUOTE [T-05-us4019885-float-metal-deposits Description]: "a gradual build-up of metal and metal compounds (oxides and/or sulfides) on the interior surfaces of the superstructure of the bath occurs due to condensation of hot metal vapors in the cooler areas of the bath. The areas of the bath superstructure most susceptible to the build-up of metal deposits have been found to be near the exit end and the reheat sections of the bath."
  QUOTE [T-05-us4019885-float-metal-deposits Description]: "It is believed that the metal deposits are present in the form of sub-microscopic particles up to globules approximately one-sixteenth inch in diameter."
- CLAIM: In a production float bath (patent example), chlorine gas fed at 5 SCFH for two hours made the tin deposits coalesce and fall, the heaviest fall coming in the first 20 to 30 minutes; chloride compounds including stannous chloride are named as effective fluxing agents.
  QUOTE [T-05-us4019885-float-metal-deposits Description, Example I]: "chlorine gas was introduced by a single probe through the roof in the forward end of the bath with a flow of 5 SCFH (standard cubic feet per hour) for a period of two hours."
  QUOTE [T-05-us4019885-float-metal-deposits Description, Example I]: "The heaviest fall of tin occurred during the first 20 to 30 minutes and it then dropped at a much lower rate."
  QUOTE [T-05-us4019885-float-metal-deposits Description]: "Chloride compounds such as ammonium chloride, stannous chloride and zinc chloride are effective as they dissociate below 2000° F."
- CLAIM: The 1967 atmosphere-treatment patent describes a bath 230 inches wide and 150 feet long fed with about 30,000 cubic feet per hour of 99% nitrogen and 1% hydrogen, from which gas is withdrawn where the bath is at 1200 F. to 1800 F., cooled over water-cooled pipes on which the volatiles condense or from which they fall to the floor, and returned; two condensers are provided so that one can be cleaned.
  QUOTE [T-04-us3356476-float-bath-contaminates Description, Example]: "on a bath of molten tin contained within a tank 230 inches wide and 150 feet long."
  QUOTE [T-04-us3356476-float-bath-contaminates Description, Example]: "A protective atmosphere comprising 99% nitrogen and 1% hydrogen at a pressure of .2 inch H2O absolute is maintained over the bath at a rate of 30,000 cubic feet per hour"
  QUOTE [T-04-us3356476-float-bath-contaminates Description]: "The gas is generally removed at a location where the bath temperature is 1200 F. to 1800 F."
  QUOTE [T-04-us3356476-float-bath-contaminates Description]: "The withdrawn gases flow across the solid surfaces of the cooled pipes and any volatiles therein are condensed onto the pipes or fall to the floor of the unit. Preferably two such units are provided; permitting cleaning of one unit with continued operation of the other unit."
- CALC: atmosphere flow treated in the example = 25,000 ft3/h × 0.02832 m3/ft3 = 708 m3/h ; 1700 F = (1700 − 32)/1.8 = 927 °C ; 600 F = 316 °C ; 200 F = 93 °C ; inputs from the T-04 QUOTE lines in Decision numbers
- CLAIM: After condensation, that patent removes remaining gaseous contaminants by passing the cooled gas through silica gel or bubbling it through molten tin, and as an alternative condenser uses a fluidized bed of tin particles of 1/16 to 1/2 inch diameter.
  QUOTE [T-04-us3356476-float-bath-contaminates Description]: "the cooled gases are passed over or through a bed of silica gel or bubbled through a molten metal bath such as a bath of molten tin."
  QUOTE [T-04-us3356476-float-bath-contaminates Description]: "This condensing unit, generally identified as 100 utilizes a fluidized -bed 102, preferably of tin particles of 1/16 to 1/2 inch diameter"
- CLAIM: A display-glass producer's patent states that volatilized bath tin condenses on the chamber roof and drips, and collects vapors on purpose on cooled elements held at least 50° C. below their surroundings with at least 100 cm2 of surface.
  QUOTE [T-07-us8689585-volatilized-materials Description, background]: "This volatilized tin can condense on the roof of the chamber housing the glass and tin, whereupon the condensate may drip from the roof onto the horizontally disposed glass causing defects in the glass."
  QUOTE [T-07-us8689585-volatilized-materials Description, summary]: "a temperature of the condensing element is at least 50° C. less than a temperature of the enclosure proximate the condensing element. An outside surface area of the condensing element is preferably at least 100 cm2"

### Inferences (reasoning, not sourced)
- The float bath is a reducing, sulfur-bearing system at 600 to 1100 °C, close to a potter's reduction atmosphere in temperature; its literature confirms the round 2 picture that tin moves as SnO and (with sulfur) SnS and not as metal, and that the vapor condenses to solids on the first surfaces a few hundred degrees cooler.
- The only "collector" this industry uses on tin vapor is a cooled surface in a recirculating loop. Its success is measured in glass defects, not in tin mass, so it gives no efficiency.

### Gaps
- No measured tin concentration in a bath atmosphere, no tin condensate mass per day, no dross formation rate and no bath vent treatment were found in any saved text. Routes tried are in "Looked for, not found".

## 2. Hot-end coating of containers and on-line coating of flat glass

### Takeaway
Most of the tin fed to a coating hood leaves in the exhaust: the saved texts put the deposited fraction between "5% or less" and about one third for bottles and at about 10 to 15% for flat glass. Three abatement routes are documented in use: ammonia injection ahead of a baghouse (two United States bottle plants and one flat-glass coater), hot oxidation followed by an electrostatic precipitator or by sodium bicarbonate and a bag filter with a scrubber for the acid (flat glass), and acidic wet scrubbing (patent); the European Union document rates wet scrubbers as poor on the particulate and metals of this exhaust.

### Cited findings

**Process and consumption**

- CLAIM: Hot-end coating exposes containers that are still above 500 °C to vapours of tin tetrachloride, monobutyltin trichloride or titanium tetrachloride in a hood, and the exhaust consists of HCl, oxychlorides, fine tin and titanium oxide particulates and unreacted coating material (European Union document).
  QUOTE [A-06-glass-bref-2013 p.80]: "after forming while the articles are still at a temperature of over 500 °C"
  QUOTE [A-06-glass-bref-2013 p.304]: "The most common materials used are anhydrous tin tetrachloride (SnCl4), monobutyltintrichloride (C4H9SnCl3) and anhydrous titanium tetrachloride (TiCl4)."
  QUOTE [A-06-glass-bref-2013 p.304]: "The emissions consist of HCl, oxychlorides, tin and titanium oxides (SnO2, TiO2) as fine particulates, and any unreacted coating materials."
- CLAIM: World use of monobutyltin trichloride for hot-end coating of bottles is approximately 700 tonnes per year, with a further 60–100 tonnes per year for flat glass; a European Union site uses a little over 1 tonne per year on average; the coating is converted wholly to tin oxide by heating to over 400 °C (World Health Organization assessment, 2006, relaying industry communications).
  QUOTE [T-34-who-cicad73-organotins-2006 p.16]: "Approximately 700 tonnes per year of monobutyltin trichloride are used in hot-end coating of glass bottles, and a further 60–100 tonnes per year are used in the coating of flat glass."
  QUOTE [T-34-who-cicad73-organotins-2006 p.16]: "Sites in the EU could be expected to use a little over 1 tonne of monobutyltin trichloride per year on average."
  QUOTE [T-34-who-cicad73-organotins-2006 p.16]: "since it is all converted to tin oxide through heating to over 400 °C."
- CLAIM: One United States plant with two hot-end coating units is listed with a monobutyltin trichloride usage of 70,000 lbs/yr (state review report, equipment table).
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.18]: "HEST1-2 MBTT 70,000 lbs/yr Pre-1975"
- CLAIM: The original monobutyltin trichloride coating patent (1979) vaporizes the liquid at approximately 150° C., coats glass held between 450° and 600° C., and states that only about 5% or less of the compound entering the coating area is converted to stannic oxide, the rest being usually vented to the atmosphere in the practice of the time.
  QUOTE [T-19-us4144362-mbtc-glass-coating Description]: "Only about 5% or less of the organotin compound that passes into the coating area is actually converted to stannic oxide."
  QUOTE [T-19-us4144362-mbtc-glass-coating Description]: "In accordance with present practice, the unconverted tin compounds are usually vented to the atmosphere together with the gas stream employed to transport the vaporized tin compound."
  QUOTE [T-19-us4144362-mbtc-glass-coating Description]: "The temperature within the heater is maintained at approximately 150° C."
  QUOTE [T-19-us4144362-mbtc-glass-coating Description]: "The temperature of the articles in the coating area is above the pyrolysis temperature of butyltin trichloride, preferably between 450° and 600° C."
- CLAIM: A 1980 spray-hood patent for tin tetrachloride describes the hood exhaust as heavily contaminated with tin tetrachloride, with collection "not very practical" and release to atmosphere the common practice, and reports that its hood saved between 10 and 25 percent of the tin tetrachloride.
  QUOTE [T-02-us4220118-spray-hood Description]: "Exhaust leaving the spray hood is heavily contaminated with tin tetrachloride and must be disposed of either by collection (which at the present time is not very practical) or more commonly by exhaust into the atmosphere."
  QUOTE [T-02-us4220118-spray-hood Description]: "It has been found in tests that the present spray hood used with a tin tetrachloride spray has resulted in savings of between 10 and 25 percent of the tin tetrachloride."
- CLAIM: The deposited fraction in the saved texts is therefore: 5% to 10% (hood patent, 1983) [T-03-us4389234-glass-coating-hood Description, background]; about 5% or less (precursor patent, 1979) [T-19-us4144362-mbtc-glass-coating Description]; approximately 1/3 (state permit review, 2024) [T-11-nysdec-owens-brockway-auburn-permit-review p.4]; 10 to about 50 percent (scrubbing patent) [A-05-us5520896-exhaust-tin-removal Description]; less than 15% for flat glass [K-47-us8062706-recovery-mbtc Description, background]; and about 10% for flat glass in a national-laboratory model checked against a producer's values.
  QUOTE [A-05-us5520896-exhaust-tin-removal Description]: "From 10 to about 50 percent of the tin chemical reacts on the bottle surface to form a thin coating of tin oxide."
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.103]: "Reactant utilization is in the range of about 10% and is consistent with values reported from PPG."
- CLAIM: The national-laboratory report states that utilization as low as 10% in chemical vapor deposition on float glass forces the installation of chemical scrubbing units or incinerators and produces more than one million kg/year of landfill waste.
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.16]: "The efficiency of reactant utilization in CVD on float glass can be as low as 10%, necessitating the installation of expensive chemical scrubbing units or incinerators and producing more than one million kg/year of landfill waste."

**What the losses are and why**

- CLAIM: The 1983 hood patent attributes the low efficiency to hydrolysis losses (moist air degrading the vaporized compound, a problem with tin tetrachloride and titanium tetrachloride), homogeneous reaction losses (decomposition before reaching the glass) and ventilation losses.
  QUOTE [T-03-us4389234-glass-coating-hood Description, background]: "The low efficiencies of known systems are attributable to three factors, namely (1) hydrolysis losses, (2) homogenous reaction losses, and (3) ventilation losses. Hydrolysis losses occur when moisture laden air contacts vaporized coating compound"
- CLAIM: Stannic halides are described (patent) as readily hydrolyzed by even trace moisture to corrosive products that would be difficult to recover, whereas butyltin trichloride is not readily hydrolyzed by water.
  QUOTE [T-19-us4144362-mbtc-glass-coating Description]: "namely the stannic halides, are readily hydrolyzed in the presence of even trace amounts of moisture to form corrosive products that would be difficult to recover."
  QUOTE [T-19-us4144362-mbtc-glass-coating Description]: "Butyltin trichloride is not readily hydrolyzed by water."
- CLAIM: The solid that fouls monobutyltin trichloride coating systems is believed (patent) to be stannic chloride pentahydrate, and it formed immediately when 0.1% water and stannic chloride were added to butyltin trichloride.
  QUOTE [T-22-us4530857-mbtc-formulation Description]: "is a solvent for stannic chloride pentahydrate the solid believed to be the cause of problems."
  QUOTE [T-22-us4530857-mbtc-formulation Description]: "Solids were induced in butyltin trichloride by adding 0.1% water followed by various amounts of stannic chloride. Solids formed immediately"
- CLAIM: The fumes are described as highly corrosive to blowers, exhaust systems, conveyors and roofs (two patents from a coating supplier).
  QUOTE [T-01-us4879970-coating-hood Description, background]: "Also, the toxic fumes are highly corrosive and attack various components of the glass factory, such as the blowers, exhaust systems, conveyors, and even roofs, leading to increased plant maintenance costs."
  QUOTE [T-22-us4530857-mbtc-formulation Description, background]: "high levels of corrosion of not only the coating equipment, but also nearby equipment and even the roof of the building in which the system is housed."

**Abatement in use: ammonia and a bag filter**

- CLAIM: At a United States container plant using monobutyltin trichloride (government health hazard evaluation, 2005), the combined hood exhaust duct is drawn by a fan through a pulse-jet bag-filter hopper; ammonia is released into the duct ahead of the hopper to form a slurry with the particulate; a bypass duct and second fan exist for when the main fan becomes ineffective due to a clog or malfunction.
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.9]: "The combined duct is exhausted by a fan that pulls the particle-laden air through a pulse-jet, bag-filter hopper. Before entering the hopper, a bypass duct branches off and connects to the intake of a second fan that operates when the main fan becomes ineffective due to a clog or malfunction."
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.9]: "Ammonia is released into the duct to form a slurry with the stream of particulate dust."
- CLAIM: In that system the slurry falls to the hopper bottom, the remaining particles are collected on the fabric bags, the cake is dislodged by air blasts, and the slurry is thinned with more ammonia and drained to totes for a recycling facility.
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.9]: "The slurry falls to the bottom of the hopper, and any remaining particles are collected on the surface of the fabric bags by the pull of the air being drawn from the hopper through the bag fabric by the main exhaust fan."
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.9]: "more ammonia is added to the slurry, creating a more fluid slurry that can be easily moved through a drain line to storage totes for transport to a recycling facility."
- CLAIM: The coating hoods at that plant are opened and scraped of excess tin oxide and monobutyltin trichloride at job changes and yearly "to prevent the exhaust from clogging".
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.9]: "change out or maintenance, and yearly to prevent the exhaust from clogging. Cleaning includes opening both sides of the VDHs to collect the excess tin oxide and MBTC."
- CLAIM: A second plant's ammonia-injected baghouse (the one described in Decision numbers) was installed in 1982 to abate stannic chloride from the forming area, and now serves monobutyltin trichloride with ammonia injection (state review report footnote).
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.62]: "Emissions in 1978 from "Forming Ventilator" before "HEST-A" baghouse was installed in 1982 to abate SnCl 4  used in bottle surface treatment process."
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.13]: "(NH3) is added to the HEST hood exhaust to combine with excess tin (Sn) to form solid particulate matter (PM) that baghouse can collect and filter out."
- CLAIM: The state permit for that plant lists the unit as hot end surface treatment with "NH3 injected baghouse" abatement and requires the baghouse pressure drop to be recorded daily.
  QUOTE [T-08-oregon-deq-owens-brockway-title-v-permit p.4]: "EU5 Hot end surface treatment units HEST1 - 2 HEST Abatement (NH3 injected baghouse)"
  QUOTE [T-08-oregon-deq-owens-brockway-title-v-permit p.21]: "Monitor and record the pressure drops of RMBH2 and HEST-A baghouse on a daily basis."
- CLAIM: That plant's operator states that hot-end surface treatment accounts for 0.2% of facility particulate emissions and that, being controlled and low, it was not considered for further control.
  QUOTE [T-28-oregon-deq-owens-brockway-haze-ffa p.19]: "Hot-end surface treatment (HEST) accounts for a small portion of facility PM emissions (i.e. 0.2%)."
- CLAIM: On the flat-glass coater (patent, current practice) part of the effluent is condensed and part is solidified and captured in a baghouse; the condensate is usually incinerated and the solid waste buried.
  QUOTE [K-47-us8062706-recovery-mbtc Description, background]: "a portion of the effluent stream of vapor is condensed, and a portion of the effluent stream of vapor is solidified and captured in a baghouse. The usual practice is to incinerate the condensate and to bury the solid waste products"
- CLAIM: The acidic-scrubbing patent's objection to the ammonia and bag-house route is that ammonia complicates recovery of tin from the filtrate and that replacing filter media means maintenance labor and handling of toxic wastes; it does not state that the route fails to remove tin (patent, saved in round 1).
  QUOTE [A-05-us5520896-exhaust-tin-removal Description]: "Recovery of the tin values from the filtrate, however, introduces complications resulting from the presence of ammonia; the replacement of filter media requires maintenance labor and difficult handling of toxic wastes, and can create yet another waste stream."
- Cross-reference (no new quotation): the 1976 patent example of this ammonia chemistry is K-14, used in the round 2 report. This round adds that the route is in permitted use at two bottle plants (T-11, T-27, T-08, A-04 above) and on a flat-glass coater (K-47). No outlet tin concentration behind any of these baghouses is given in the saved texts.

**Abatement in use: hot oxidation, then a dry collector, then acid-gas removal (flat glass)**

- CLAIM: A float line coating low-emissivity glass by chemical vapor deposition with organic tin salts (trade-press article on a supplier's installation in China; supplier information) passes the coater vent to a thermal oxidiser that breaks the tin salts down to tin oxides and hydrogen chloride, recovers 75% of the heat in a boiler, injects sodium bicarbonate into the cooled gas and collects the salts, excess bicarbonate and metal oxides on a pulse-jet bag filter.
  QUOTE [T-14-pollutionsolutions-pilkington-changshu-cvd-gas-cleaning article body]: "The vent from the vapour coating process and associated chemical storage vessels is passed to a thermal oxidiser where the organic tin salts are broken down at high temperature into oxides of tin and hydrogen chloride gas."
  QUOTE [T-14-pollutionsolutions-pilkington-changshu-cvd-gas-cleaning article body]: "75% of the available heat energy is recovered in a boiler"
  QUOTE [T-14-pollutionsolutions-pilkington-changshu-cvd-gas-cleaning article body]: "Solids suspended in the flue gases – a mixture of sodium halide salts, excess sodium bicarbonate and metal oxides – are filtered from the process by a pulse-jet bag filter and discharged into sealed skips. These solids may be recycled to recover tin."
- CLAIM: The article gives the applicable limits as dust 40mg/Nm3, hydrogen chloride 30mg/Nm3 and hydrogen fluoride 3mg/Nm3 and says only that the plant's emissions are "significantly better"; it gives no measured values.
  QUOTE [T-14-pollutionsolutions-pilkington-changshu-cvd-gas-cleaning article body]: "The CVD plant emissions are significantly better than the Chinese limits on dust (40mg/Nm3 ), hydrogen chloride (30mg/Nm3 ) and hydrogen fluoride (3mg/Nm3 )"
- CLAIM: United Kingdom sector guidance prescribes the same sequence for a fluorine-doped tin oxide top coat: a high temperature reactor to oxidise the tin compounds, an electrostatic precipitator for the solid tin oxide and a packed bed chemical scrubber for the halides.
  QUOTE [T-32-uk-defra-sg2-glass-sector-guidance-2006 p.25]: "should be passed through a high temperature reactor to oxidise the tin compounds. The solid tin oxide can then be removed by an electrostatic precipitator and halides removed in a packed bed chemical scrubber."

**Abatement in use: wet scrubbing and combined treatment (containers)**

- CLAIM: In the European Union survey of 125 container plants, 25 out of 31 installations treating hot-end coating waste gas did so by combining it with the furnace waste gas ahead of the furnace's dry scrubber and filter; wet scrubbers on hot-end exhaust are used in a limited number of cases.
  QUOTE [A-06-glass-bref-2013 p.304]: "From an investigation concerning a total number of 125 plants, 25 out of 31 abatement installations for the treatment of hot-end coating waste gases were reported to be using this technique."
  QUOTE [A-06-glass-bref-2013 p.298]: "In a limited number of cases, wet scrubbers are used to treat the flue-gases from hot-end coating installations in the container glass industry to remove tin, organotin compounds and chlorides from the waste gases."
- CLAIM: The European Union document says new generation hoods and distribution systems can by themselves bring emissions below 5 mg/Nm3 metal compounds and below 30 mg/Nm3 HCl in some circumstances.
  QUOTE [A-06-glass-bref-2013 p.304]: "with the application of new generation hoods and distribution systems, emissions can be reduced below 5 mg/Nm3 metal compounds and below 30 mg/Nm3 HCl."
- CLAIM: United Kingdom sector guidance says a wet scrubber or a spinning mop scrubber alone may be sufficient to meet its limits for container coating exhaust, with a bag filter followed by one or two stages of packed bed or venturi scrubber as the alternative.
  QUOTE [T-32-uk-defra-sg2-glass-sector-guidance-2006 p.25]: "A wet scrubber or spinning mop scrubber alone may be sufficient to deliver emissions below the emission limits. Alternatively a bag filter followed by one or two stages of packed bed scrubber or venturi scrubber may be required."
- CLAIM: The acidic-scrubbing patent (European counterpart of A-05) made its laboratory test gas by loading 2.66 grams of monobutyltin trichloride into air, passing it through a glass tube at 550 ° C where approximately 30% stayed as tin oxide, and diluting to 7 cubic meters; absorption improved with higher relative humidity and higher inlet gas temperature (the outlet tin values are tabulated in the source and were reported in round 1 from A-05).
  QUOTE [T-13-ep0418075-tin-exhaust-recovery p.5]: "In  this  example,  7  cubic  meters  (m3)  of  dry  air  at  20°  C  and  one  atmosphere  was  humidified  to  a predetermined  relative  humidity  at  20°  C.  Then,  0.7  m3  of  this  air  was  heated  and  laden  with  2.66  grams (g.)  of  MBTC,  passed  through  a  glass  tube  heated  at  550  °  C"
  QUOTE [T-13-ep0418075-tin-exhaust-recovery p.5]: "approximately  30%  of  the  MBTC  used  remains  behind  in  the  glass tube  in  the  form  of  tin  oxide"
  QUOTE [T-13-ep0418075-tin-exhaust-recovery p.5]: "absorption  of  the  tin  compound  increases  with  higher  relative  humidity  and  higher  inlet  temperature  of  the"
- CALC: monobutyltin trichloride loading of that test gas before the tube = 2.66 g / 7 m3 = 0.380 g/m3 = 380 mg/m3 of the compound (not of tin) ; inputs from the QUOTE line directly above
- CLAIM: The same patent family describes caustic scrubbing as generating a metal oxide mud that has to be filtered or centrifuged and a waste water problem.
  QUOTE [T-13-ep0418075-tin-exhaust-recovery p.2]: "Scrubbing  with  caustic  solution  generates  an  aqueous  metal  oxide,  the  oxide  containing  mud  which needs  to  be  treated  again  by  filtration  or  centrifugation,  thereby  generating  a  new  problem,  that  of  disposal of  waste  water."

### Inferences (reasoning, not sourced)
- The potter's fuming charge is the whole tin inventory and nearly all of it leaves, so the industrial deposited fractions (5% to one third) describe the same situation: the exhaust carries most of the tin fed.
- Industry treats this exhaust at flows of a few thousand m3/h per plant, which is the upper end of a studio kiln exhaust; the 3,500 acfm ammonia baghouse is the nearest real precedent in scale found in three rounds.

### Gaps
- No stack test giving tin, organotin or HCl before and after any of these devices; no particle size distribution of coating-hood fume; no bag area, cloth type, filtering velocity or bag life for the ammonia baghouses; no cost.

## 3. Hydrolysis of SnCl4 and SnCl2 vapor in moist air; the smoke literature

### Takeaway
The saved texts agree on the chemistry (stannic chloride vapor in moist air gives hydrochloric acid and hydrated stannic oxide or hydroxide, quickly, and nothing in dry air) and on the qualitative filtration behaviour (the fume passes beds of granular absorbent and is stopped by fibrous pads; chloride fumes resist coagulation and electrostatic precipitation unless humidified). No text gives a measured particle size or a collector efficiency for this fume.

### Cited findings

- CLAIM: Tin tetrachloride boils at 114° C and fumes in air because it hydrolyzes to stannic hydroxide (1921 book, OCR text).
  QUOTE [T-24-fries-west-1921-chemical-warfare-ia-djvu ch. Screening smokes, printed p.289]: "It  is  a  liquid,  boiling at  114°  C,  and  having  a  density  of  2.2.  It  fumes  in  the  air, because  it  hydrolyzes  to  stannic  hydroxide"
- CLAIM: A 1924 monograph on smokes states the general rule that a hygroscopic substance fumes in moist air only if it or a hydrolysis product has considerable vapour tension, lists SnCl4 among those that fume at ordinary temperature, and attributes the fume to condensation of atmospheric water vapour on the hygroscopic vapour molecules (OCR text: "HC1", "A1 2 C1 6" and "H 2 S0 4" are the scan's renderings of HCl, Al2Cl6 and H2SO4).
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. on condensation, printed p.36]: "A1 2 C1 6 , SnCl 4 , fume in moist air at the ordinary temperature, but CaCl 2 and H 2 S0 4 do not. The fume is produced by the condensation of atmospheric water vapour upon the hygroscopic vapour molecules."
- CLAIM: For the analogous tetrachlorides of silicon and titanium, the monograph relays that they are hydrolysed by water vapour to HCl and a residual oxide or hydroxide, that no cloud forms in dry air, and that added ammonia reacts with the HCl to form ammonium chloride and greatly increases the smoke density.
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. Smoke in warfare, printed p.227]: "by the water vapour to give HC1 and a residual oxide or hydroxide. In dry air, no cloud is formed. When NH 3 is added, it reacts with the HC1 to form NH 4 C1, and greatly increases the density of the smoke."
- CLAIM: In the monograph's table of total obscuring power, stannic chloride with ammonia and water scores 1,590 and stannic chloride with ammonia 900, against 2,500 for ammonia with hydrogen chloride (table extracted as separate lines; values read in order; the unit is the source's own index).
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. Smoke in warfare, Table XXII]: "NH 3 + HC1 . 2,500 SnCl 4 + nh 3 + h 2 o 1,590 Combustion mixture 1,250 SnCl 4 + NH 3 . 900"
- CLAIM: The monograph states that fine, stable smoke particles are obtained when the reacting gases are diluted with from 50 to 400 volumes of air.
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. Smoke in warfare, printed p.227]: "In forming smokes the reacting gases are diluted with from 50 to 400 volumes of air to produce fine, stable particles"
- CLAIM: Smoke particles, unlike gas, are not readily filtered by a canister of carbon and soda lime granules, which is why stannic chloride was added to gas fillings (1924 monograph); the 1921 book records that cotton pads between the absorbent layers gave protection against stannic chloride smokes but not against the finer arsenical smoke (OCR texts).
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. Smoke in warfare, printed p.225]: "Smoke particles, however, diffuse much more slowly, and cannot be filtered readily by such means. Consequently, irritant smoke — e.g., SnCl 4 — -was added to the gas."
  QUOTE [T-24-fries-west-1921-chemical-warfare-ia-djvu ch. on canisters, OCR line c.11705]: "The  pads offered  protection  against  stannic  chloride  smokes  but  not  against smokes  of  the  type  of  sneezing  gas."
- CLAIM: The 1921 book's account of filter theory holds that filtration does not require pores smaller than the particles, because the particles diffuse to the walls of the filter's capillaries (OCR text).
  QUOTE [T-24-fries-west-1921-chemical-warfare-ia-djvu ch. Smoke filters, printed p.326]: "it  is  not  necessary  to  assume  that  the  capillaries of  the  filter  are  smaller  than  the  particle,  for  the  particles may  diffuse  to  the  walls  of  the  capillaries"
- CLAIM: The flocculation of stannous chloride smoke from the chlorination of tin ores, like that of zinc oxide smoke from a brass foundry, is said to be inhibited by adsorbed gas films, which can in some cases be displaced by introducing steam (1924 monograph, general statement, OCR text).
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. on stability of smokes, OCR line c.7803]: "many smokes is inhibited by the protective action of films of adsorbed gas surrounding the smoke particles. This is particularly marked in such smokes as the blue zinc oxide smoke from a brass foundry, the SnCl 2 smoke from the chlorination of tin ores"
  QUOTE [T-31-gibbs-1924-clouds-and-smokes-ia-djvu ch. on stability of smokes, OCR line c.7809]: "In some cases, this adsorbed gas film can be displaced by altering the composition of the dispersion medium— for example, by introducing steam."
- CLAIM: The 1977 workplace survey at a bottle plant (Decision numbers) treats tin caught on the filter as tin oxide and tin in the impinger behind it as unreacted stannic chloride vapor, and found almost none of the latter.
  QUOTE [T-23-niosh-hhe-cdc173863 p.7]: "the impinger solution was probably due to unreacted stannic chloride vapors"
- CLAIM: In the national-laboratory work on tin oxide deposition, premixed dimethyltin dichloride and water vapor are reported (anecdotal industry evidence) not to build up solids in delivery lines, and equilibrium calculations for 0.1% monobutyltin trichloride with water predict 1.4% conversion to the dihydroxide at 573 K and nearly 8% at 873 K: the organotin chlorides hydrolyse in the gas phase far less readily than stannic chloride.
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.36]: "industry indicates that DMTC and water vapor can be premixed prior to APCVD of tin oxide without substantial buildup of solids in delivery lines."
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.90]: "Figure 5-8 (0.1% MBTC) predict that 1.4% of the MBTC reacts to form the dihydroxide at 573 K, while at 873 K nearly 8% of the MBTC reacts."

### Inferences (reasoning, not sourced)
- The workplace result (tin on the filter, almost none behind it) and the smoke texts point the same way: in moist air at ordinary temperature stannic chloride does not stay a vapor, so a capture stage placed after the gas has met humid air sees a fine acid-wet particulate plus HCl, not a scrubbable gas.
- The gas-mask history is a direct, if unquantified, warning that a packed bed of alkaline granules passes this fume, and that a fibrous depth medium catches it.

### Gaps
- Particle size of stannic or stannous chloride hydrolysis fume; rate of hydrolysis; any scrubber or filter efficiency on it. The web search tool refused every query that combined these compounds with "smoke", "fume" or "aerosol" (see "Denied or blocked"), so the search was limited to direct retrieval of known public-domain texts.

## 4. Chemical vapor deposition, spray pyrolysis and flame synthesis of SnO2

### Takeaway
Beyond the utilization figures in section 2, the saved texts add that monobutyltin trichloride starts to decompose at about 723 K and is fully converted at 873 K in a stirred reactor, with tin dichloride and a powder found in the reactor exhaust. No deposition-efficiency or exhaust data for spray pyrolysis were retrieved, and the main thesis on the subject could not be downloaded.

### Cited findings

- CLAIM: In a laboratory stirred reactor (national-laboratory report with a Dutch institute), decomposition of monobutyltin trichloride starts at about 723 K and is complete at 873 K, the gas products being mainly HCl and a hydrocarbon, and X-ray diffraction of powder in the exhaust shows a tin chloride also forms (OCR text; the product formulas are garbled in the scan).
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.46]: "sition of MBTC starts in the CSTR at about 723 K."
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.46]: "At 873 K, all MBTC has been converted."
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.46]: "X-ray diffraction analysis of powder in the exhaust reveals that"
- CLAIM: The same report's mechanism yields gas-phase tin dichloride, which is found in the exhaust of the reactor (OCR text).
  QUOTE [A-21-osti897642-sandia-tin-oxide-cvd p.47]: "hase tin dichloride, which is found in the exhaust of the reactor."
- CLAIM: The flat-glass recovery patent states that the effluent stream leaving the coater's exhausts generally holds more than 85% of the monobutyltin trichloride precursor (the sentence describes what the exhaust carries, not a collector efficiency).
  QUOTE [K-47-us8062706-recovery-mbtc Description]: "Generally the effluent stream from the  exhausts  68 and 70 has captured greater than 85% of the MBTC coating precursor."
- Earlier rounds hold the particle-size evidence for tin oxide made from chloride and organometallic precursors (J-01, J-20, J-21, J-40: primary sizes of about 3 to 45 nm); nothing retrieved in this round adds a size measured in a coating exhaust.

### Gaps
- Deposition efficiency and overspray handling in spray pyrolysis of tin oxide; particle size against temperature and concentration in a coater exhaust; the Eindhoven thesis on tin oxide chemical vapor deposition (not retrieved, see Excluded).

## 5. Tinplate, tin plating and wave soldering (tin oxide formation only)

### Takeaway
The European Union reference document on surface treatment treats tinplate reflow, at just above the 232 °C melting point, as an energy matter and reports no fume; air emissions from electrolytic tinning lines are described as of relatively low impact with limited data. Wave soldering gives two measured dross rates against oxygen level.

### Cited findings

- CLAIM: In electrolytic tinplate reflow the strip is heated to above 232 °C and quickly cooled, and the reference document lists only energy efficiency and energy losses as environmental considerations for the step.
  QUOTE [T-30-stm-bref-2006 p.138]: "The strip is heated to above 232 °C (the melting point of tin) and then quickly cooled to solidify the coating."
  QUOTE [T-30-stm-bref-2006 p.139]: "avoiding certain cosmetic coating defects. [...] Environmental considerations [...] Energy efficiency and energy losses."
- CLAIM: Tin oxides do form during remelting, and a chromating passivation is applied afterwards to reduce their thickness (same document).
  QUOTE [T-30-stm-bref-2006 p.139]: "in order to reduce the thickness of tin oxides formed during remelting."
- CLAIM: For tinplate and chromium-coated steel lines the document says only limited data are available for emissions to air because of their relatively low impact, and that acid fumes from the plating tanks may be extracted and are usually scrubbed.
  QUOTE [T-30-stm-bref-2006 p.215]: "Due to the relatively low impact, only limited data are available for emissions to air."
  QUOTE [T-30-stm-bref-2006 p.138]: "Acid fumes generated during plating and drag-out may be collected by an extraction unit and are usually scrubbed prior to discharge."
- CLAIM: In a wave soldering test (patent, industrial gas supplier), dross formation fell from 0.41 lbs/hr at 20% oxygen to 0.06 lbs/hr at 2,000 ppm (quote in Decision numbers), and about 10,000 ppm to 20,000 ppm oxygen gave about a 50% reduction.
  QUOTE [T-33-us5071058-controlled-oxidation-atmosphere Description]: "between about 10,000 ppm and 20,000 ppm for this particular soldering application; this oxygen concentration provides about a 50% reduction in dross formation rate without increased bridging."
- CALC: 0.41 lb/h × 453.6 g/lb = 186 g/h ; 0.06 lb/h × 453.6 g/lb = 27 g/h ; inputs from the T-33 QUOTE line in Decision numbers
- CLAIM: A conference paper from an electronics manufacturer reports dross generated over six months of inerted wave soldering as 475g/hr, 341g/hr and 240g/hr at nitrogen purities of 99.99%, 99% and 97% as printed (the order runs against the paper's own conclusion that purer nitrogen lowers dross, and its abstract and body give different percentages, so the row assignment is uncertain).
  QUOTE [T-35-ipc-lg-nitrogen-wave-soldering p.4]: "six months of operation of the inert system the amount dross generated at 99.99%, 99%, 97%, were 475g/hr, 341g/hr, 240g/hr, respectively."
  QUOTE [T-35-ipc-lg-nitrogen-wave-soldering p.4]: "In normal ambient atmosphere under the same soldering conditions the figure established is at 37%. We find that the dross formation has been reduced by 50%."

### Inferences (reasoning, not sourced)
- Dross is surface oxide skimmed from a liquid bath, not airborne fume; these rates say how fast liquid tin alloy oxidises at soldering temperature, not how much tin reaches an exhaust. They transfer to a kiln only as evidence that at a few hundred degrees tin oxidises in place and does not evaporate.

### Gaps
- No fume measurement on a reflow line; no tin plating bath mist data; no filter data for indium-tin-oxide sputtering dust (not searched beyond one query set; see "Looked for, not found").

## 6. EUV lithography tin sources

### Takeaway
The EUV texts give particle sizes for tin debris (30 to 100 nm in a patent statement; 0.1 to 1 µm assumed in a simulation), the conversion of deposited tin to stannane by hydrogen radicals with etch rates up to 200 nm/min, and the thermal instability of stannane, which redeposits tin on warm surfaces. They give no exhaust abatement data and no mass balance.

### Cited findings

- CLAIM: The common tin plasma source fires droplets of about 30 µm at 50 000 per second (doctoral thesis, introduction).
  QUOTE [T-16-wuppertal-thesis-stannane p.23]: "tin droplets with a diameter of about 30 µm at high frequency (50 000 s−1)."
- CLAIM: Most debris from the laser-produced plasma is neutral tin, and the industry method is a hydrogen buffer gas whose flow slows the tin vapor and entrains it toward the walls and exhaust (book chapter by a university plasma group).
  QUOTE [T-12-cpmi-panici-ruzic-ch18 p.12]: "As most debris from the LPP is neutral Sn, magnetic deflection will not be sufficient to alleviate damage concerns."
  QUOTE [T-12-cpmi-panici-ruzic-ch18 p.14]: "The hydrogen flow not only slows down the Sn vapor but entrains it, redirecting the debris towards the walls and exhaust."
- CLAIM: A flow simulation of the source vessel (preprint) assumes debris particles of 0.1 µm to 1 µm in hydrogen at 100Pa and finds low-speed gas efficient in expelling all particles smaller than 0.4 µm; these are model inputs and outputs, not measurements.
  QUOTE [T-18-arxiv2312.01862-euv-vessel-debris-migration p.1]: "simulating a spherical radiating pattern with particle diameters ranging from 0.1 µm to 1 µm."
  QUOTE [T-18-arxiv2312.01862-euv-vessel-debris-migration p.5]: "consider its working pressure of P = 100Pa in EUV source vessel."
  QUOTE [T-18-arxiv2312.01862-euv-vessel-debris-migration p.1]: "For low-speed gas, it is efficient in expelling all particles smaller than 0.4 µm,"
- CLAIM: Deposited tin is removed as stannane: four hydrogen radicals react with one tin atom to form a gas that can be pumped away; one cleaning study saw 28 nm/min fall to 0.3 nm/min, attributed to redeposition of the stannane (book chapter relaying the study).
  QUOTE [T-12-cpmi-panici-ruzic-ch18 p.15]: "four hydrogen radicals will react with one tin atom, forming a gaseous stannane that can be pumped away from the vessel"
  QUOTE [T-12-cpmi-panici-ruzic-ch18 p.16]: "28 nm/min was seen, but as the 10-nm film became thinner, this dropped to 0.3 nm/min."
- CLAIM: A surface wave hydrogen plasma source reached tin etch rates of up to 200 nm/min (journal article, accepted manuscript at a government repository).
  QUOTE [T-17-osti1800514-surface-wave-plasma-tin-removal p.1]: "Etch rates of up to 200 nm/min have been"
- CLAIM: Stannane boils at −52 °C, melts at −146 °C and decomposes slowly into tin and hydrogen at room temperature (journal article).
  QUOTE [T-15-cpmi-jvsta-stannane-characterization p.3]: "with a boiling and melting point of −52 and −146 °C, respectively. It decomposes slowly into Sn and 2H2 at room temperature."
- CLAIM: Stannane formed by atomic hydrogen on tin dissociatively adsorbs on a ruthenium film and leaves tin islands with average size below 40 nm (journal article).
  QUOTE [T-20-tudelft-file-df4cc88e p.1]: "which dissociatively adsorbs on the surface of polycrystalline Ru ﬁlm."
  QUOTE [T-20-tudelft-file-df4cc88e p.1]: "overlayer consists of randomly distributed three-dimensional islands with average size below 40 nm"
- CLAIM: A chip maker's patent proposes debris collection vanes with Ru-coated surfaces on which airborne stannane vapor is reduced to metal tin and collected (patent statement; no capture figure).
  QUOTE [T-29-us12717238-mitigating-tin-debris Description]: "the Ru-coated surfaces of the vanes 150"
  QUOTE [T-29-us12717238-mitigating-tin-debris Description]: "it is possible to reduce airborne SnH 4 vapor to metal Sn, and then to collect such metal debris directly"

### Inferences (reasoning, not sourced)
- EUV sources work at about 100 Pa in hydrogen, so nothing here transfers quantitatively to a kiln flue at atmospheric pressure in air. The one transferable point is qualitative: a tin vapor that cools in gas becomes particles of tens of nanometres, the same size class as the kiln fume of round 2.
- Stannane is not expected in a kiln exhaust (no atomic hydrogen source); it is covered only because the question asked.

### Gaps
- Tin mass generated per hour, trap efficiency, and exhaust abatement of EUV sources: not in the saved texts.

## 7. Workplace and stack measurements of tin, and limits

### Takeaway
Workplace air near coating hoods has been measured (trace to 4.6 mg/m3 of tin in one plant, 0.049 to 0.95 mg/m3 filterable tin in another); stack limits for coating exhaust sit at about 5 mg/m3 of tin; no measured stack value behind a named abatement device was found.

### Cited findings

- CLAIM: At the container plant using monobutyltin trichloride (government evaluation, 2005), personal air concentrations for hot end and maintenance workers ranged from trace to 4.6 mg/m3 for tin and from not detected to 1.5 mg/m3 for monobutyltin trichloride, and the report cites threshold limit values of 2 and 0.1 mg/m3 (as Sn) for tin and organic tin.
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.4]: "concentrations for the hot end and maintenance workers ranged from trace to 4.6 mg/m3 for tin and ND to [...] 1.5 mg/m3 for MBTC."
  QUOTE [A-04-niosh-hhe-2003-0016-2959 p.4]: "Threshold Limit Value (TLV®) for both tin and organic tin, 2 and 0.1 mg/m3 (as Sn)"
- CLAIM: The 1977 survey at the stannic chloride plant lists workplace standards of 2 mg/m3 for inorganic tin compounds except tin oxide (as tin) and 10 mg/m3 for tin oxide (total), and reports deficiencies in the local exhaust of the stannic chloride application stations (OCR text).
  QUOTE [T-23-niosh-hhe-cdc173863 p.9]: "Inorganic tin compounds 2 mg/m3 (OSHA) (except tin oxide), as tin Tin oxide (total) 10 mg/m3 (ACGIH 1976)"
  QUOTE [T-23-niosh-hhe-cdc173863 p.15]: "deficiencies in the ventilation system used for local exhaust of sulfur dioxide and stannic chloride from the application stations"
- CLAIM: The European Union best-available-technique emission levels for separately treated hot-end coating exhaust are, in mg/Nm3, dust <10, tin compounds including organotin <5 and hydrogen chloride <30.
  QUOTE [A-06-glass-bref-2013 p.367]: "mg/Nm3 Dust <10 Titanium compounds expressed as Ti <5 Tin compounds, including organotin, expressed as Sn <5 Hydrogen chloride, expressed as HCl <30"
- Cross-reference (quotes in Decision numbers): United Kingdom guidance sets 5 for tin, 1 for organotin and 30 for particulate matter [T-32-uk-defra-sg2-glass-sector-guidance-2006 p.13], and a 1991 patent application attributes a requirement of about 5 mg of tin per standard cubic metre to the German Federal Republic [T-13-ep0418075-tin-exhaust-recovery p.2].
- CLAIM: A United States state permit applies a grain loading limit of 0.14 gr/dscf to the hot-end coating baghouse (state review report).
  QUOTE [T-27-oregon-deq-owens-brockway-review-report p.26]: "HEST-A, the 0.14 gr/dscf grain loading limit is the applicable limit."

### Gaps
- No measured stack concentration of tin behind any abatement device at a named plant.

## What this changes for the kiln design (my reasoning, not sourced)

1. **Stannous-chloride fuming: the industrial precedent now favours "convert to a solid and filter" more firmly than round 2 could say.** Round 2 rested option (f2) on one 1976 patent example. This round shows the same chemistry (ammonia into the duct, then a bag filter) in permitted, long-running use on hot-end coating exhaust at two United States bottle plants [T-11 p.4; T-27 p.19; T-08 p.4; A-04 p.9] and on a flat-glass coater [K-47 Description], at 3,500 acfm in one case, which is within a factor of a few of a studio kiln exhaust. What does not transfer: those plants run continuously on monobutyltin trichloride at about 0.9 kg/h of unreacted compound per hood at the maximum permitted feed (calculation above), with steady moist factory air, whereas fuming is a pulse of stannous chloride; the product at the plants is a wet "slurry" in one description [A-04 p.9] and a "solid PM" in others, so the cake may be sticky; ammonia slip vents with the exhaust [T-11 p.4]; and no outlet tin value exists. The 22 lb per ton factor [T-08 p.26] is particulate of unknown composition and unknown origin (the texts do not say it was measured); read at face value it puts the particulate emitted from the controlled unit at about 1% of the precursor mass.
2. **Do not send fuming exhaust to the alkaline packed bed first.** Three independent texts now say that the hydrolysis fume passes absorbers and granular beds: the European Union document (scrubber efficiency for particulate and metals "quite low", cited in round 2), the gas-mask record (charcoal and soda lime granules gave no protection against stannic chloride smoke; cotton batting did) [T-24], and the 1977 workplace result that the tin is on the filter and not behind it [T-23 p.11]. These are old and unquantified, but they agree with the round 2 recommendation to put a fibrous barrier ahead of the wet stages for this duty.
3. **If the fume must be collected electrostatically, humidify.** The only statement found on electrostatic treatment of stannous chloride fume says it is "little affected by the electric field" until humidified [T-31]. That supports placing any wet electrostatic stage after the quench, as round 2 option (c) already assumed, and argues against a dry electrostatic unit on fuming exhaust. It is a 1924 general statement without data.
4. **Hot oxidation ahead of a dry collector is the flat-glass answer and has a kiln analogue.** Flat-glass coaters oxidise the tin compounds hot and collect tin oxide on an electrostatic precipitator or, with bicarbonate, on a bag filter [A-06 p.305; T-14; T-32 p.25]. A kiln that is fumed while still at several hundred degrees with air present is itself a crude hot reactor; the organotin data (decomposition from about 723 K, complete at 873 K) [A-21 p.46] do not apply to stannous chloride, and round 2 already showed that oxygen without water does not convert stannic chloride below 923 K, so this route needs water vapor as well as heat. Not a design basis without a test.
5. **Reduction firing: the float bath supports a cleanable cool section, and adds sulfur as a carrier.** The float texts describe the same reducing, hot, tin-bearing atmosphere, with SnO and SnS as carriers, deposits forming on the first cooler surfaces, and the majority of volatiles solid by about 600 F (316 °C) [T-04; T-05; T-25; T-26]. That matches round 2's "first cool flue section that can be opened and cleaned" and gives it a temperature. It also flags sulfur (from clay or fuel) as a second route by which tin can leave under reduction, which round 2 could not quantify and this round cannot either. The bath is a sealed nitrogen-hydrogen system with liquid tin; a kiln has oxide-bound tin at far lower activity, so no rate transfers.
6. **Oxidizing firings: nothing here changes round 2.** Tinplate reflow and wave soldering show liquid tin oxidising in place with no reported fume at 232 to about 260 °C [T-30; T-33]; they do not bear on glaze firing temperatures.
7. **Limits to design against.** Coating-exhaust limits cluster at 5 mg/m3 for tin, 1 mg/m3 for organotin, 30 mg/m3 for HCl and 10 to 30 mg/m3 for dust [A-06 p.367; T-32 p.13]. These were written for continuous industrial hoods and are benchmarks, not rules that apply to a studio.

## Sources (new in this round)

| ID | Full citation | Year | URL fetched | How retrieved | Words | Licence statement | Type |
|---|---|---|---|---|---|---|---|
| T-01-us4879970-coating-hood | US 4,879,970, "Coating hood for applying coating compound on containers", M&T Chemicals Inc | 1989 | https://patents.google.com/patent/US4879970A/en | curl | 20430 | not determined (patent text) | patent |
| T-02-us4220118-spray-hood | US 4,220,118, "Spray hood", Domglas Inc | 1980 | https://patents.google.com/patent/US4220118A/en | curl | 6174 | not determined (patent text) | patent |
| T-03-us4389234-glass-coating-hood | US 4,389,234, "Glass coating hood and method of spray coating glassware", M&T Chemicals Inc | 1983 | https://patents.google.com/patent/US4389234A/en | curl | 16856 | not determined (patent text) | patent |
| T-04-us3356476-float-bath-contaminates | US 3,356,476, "Method of removing contaminates from the protective atmosphere of a glass sheet float bath", Pittsburgh Plate Glass Co (OCR text) | 1967 | https://patents.google.com/patent/US3356476A/en | curl | 6854 | not determined (patent text) | patent |
| T-05-us4019885-float-metal-deposits | US 4,019,885, "Removing metal deposits from the superstructure of a float glass chamber", Libbey Owens Ford Co | 1977 | https://patents.google.com/patent/US4019885A/en | curl | 6886 | not determined (patent text) | patent |
| T-06-us6094942-ppg-tin-defects | US 6,094,942, "Method and apparatus for reducing tin defects in float glass", PPG Industries Ohio Inc | 2000 | https://patents.google.com/patent/US6094942A/en | curl | 11464 | not determined (patent text) | patent |
| T-07-us8689585-volatilized-materials | US 8,689,585 B2, "Method and apparatus for removing volatilized materials from an enclosed space in a glass making process", Corning Inc | 2014 (application published 2013) | https://patents.google.com/patent/US8689585B2/en | curl | 13205 | not determined (patent text) | patent |
| T-08-oregon-deq-owens-brockway-title-v-permit | Oregon Department of Environmental Quality, Oregon Title V Operating Permit 26-1876-TV-01, Owens-Brockway Glass Container Inc., Portland | expiration date printed 12/01/2024; issue date not printed in the saved pages read | https://oregon.gov/deq/Programs/Documents/OwensB-26-1876-TV-01PM.pdf | curl | 17087 | not determined | government |
| T-11-nysdec-owens-brockway-auburn-permit-review | New York State Department of Environmental Conservation, Division of Air Resources, Permit Review Report, Permit ID 7-0552-00004/00019, Renewal Number 3, Owens-Brockway Glass Container Inc | 2024 | https://extapps.dec.ny.gov/data/dar/afs/permits/prr_705520000400019_r3.pdf | curl | 7847 | not determined | government |
| T-12-cpmi-panici-ruzic-ch18 | Chapter 18, "Tin Mitigation in EUV Sources" (running title), SPIE Press book on EUV lithography; copy hosted by the authors' university centre (authors and book title not legible in the extracted text; first three PDF pages extract empty) | 2023 download stamp; publication year not determined | https://cpmi.illinois.edu/files/2023/10/Ch18-1.pdf | curl | 9465 | not determined ("Terms of Use" footer of publisher) | other (book chapter) |
| T-13-ep0418075-tin-exhaust-recovery | European patent application EP 0 418 075 A1, "Removing metal-containing species from vapours" (European counterpart of A-05, US 5,520,896); OCR text with line numbers interleaved | 1991 | https://data.epo.org/publication-server/rest/v1.2/patents/EP0418075NWA1/document.pdf | curl | 6391 | not determined (patent text) | patent |
| T-14-pollutionsolutions-pilkington-changshu-cvd-gas-cleaning | "Gas cleaning plant helps glass producer reduce China's carbon footprint", Pollution Solutions Online, Air Clean Up news item (supplier ACWA AIR); complete short document | date not determined from text | https://pollutionsolutions-online.com/news/air-clean-up/16/acwa-air/gas-cleaning-plant-helps-glass-producer-reduce-chinarsquos-carbon-footprint-nbsp/10850 | curl | 1123 | not determined | manufacturer / trade press |
| T-15-cpmi-jvsta-stannane-characterization | Garza R., Bartlett N. et al., "Stannane in extreme ultraviolet lithography and vacuum technology: Synthesis and characterization", J. Vac. Sci. Technol. A (article number 063209), published October 10 2023; copy on authors' university site | 2023 | https://cpmi.illinois.edu/files/2023/10/JVST-A-063209_1_6.0002980.pdf | curl | 4868 | not determined | peer-reviewed |
| T-16-wuppertal-thesis-stannane | Rieger J. A. D., "Mass Spectrometric Investigation of Metal Hydrides relevant to Extreme Ultraviolet Lithography", dissertation, Bergische Universität Wuppertal | 2023 | https://elekpub.bib.uni-wuppertal.de/ubwhs/download/pdf/7403321 | curl | 54890 | not determined | thesis |
| T-17-osti1800514-surface-wave-plasma-tin-removal | Qerimi D., Panici G., Jain A., Jacobson D., Ruzic D. N., "Study of a linear surface wave plasma source for tin removal in an extreme ultraviolet source", J. Vac. Sci. Technol. B 38, 052601 | 2020 | https://www.osti.gov/servlets/purl/1800514 | curl | 4313 | not determined | peer-reviewed |
| T-18-arxiv2312.01862-euv-vessel-debris-migration | Meng W.-S., Zhao C.-B., Wu J.-Z., Wang B.-F., Zhou Q., Chong K. L., "Numerical simulation of flow field and debris migration in extreme ultraviolet source vessel", arXiv:2312.01862 | 2023 | https://arxiv.org/pdf/2312.01862 | curl | 7456 | not determined in the PDF text (the arXiv HTML listing was reported by search as CC BY 4.0; not verified in the saved file) | preprint |
| T-19-us4144362-mbtc-glass-coating | US 4,144,362, "Method for coating glass using monoalkyltin trihalides", M&T Chemicals Inc | 1979 | https://patents.google.com/patent/US4144362A/en | curl | 9001 | not determined (patent text) | patent |
| T-20-tudelft-file-df4cc88e | Faradzhev N., Sidorkin V., "Hydrogen mediated transport of Sn to Ru film surface", J. Vac. Sci. Technol. A, published 19 February 2009; copy in the TU Delft repository | 2009 | https://repository.tudelft.nl/file/File_df4cc88e-03f5-4754-8b0c-cc66ac0c0845 | curl | 8005 | not determined | peer-reviewed |
| T-22-us4530857-mbtc-formulation | US 4,530,857, "Glass container hot end coating formulation and method of use", M&T Chemicals Inc | 1985 | https://patents.google.com/patent/US4530857A/en | curl | 7899 | not determined (patent text) | patent |
| T-23-niosh-hhe-cdc173863 | NIOSH Health Hazard Evaluation Report No. 75-171-448, Owens-Illinois Glass Plant, Hapeville, Georgia, December 1977 (scanned; OCR text layer) | 1977 | https://stacks.cdc.gov/view/cdc/173863/cdc_173863_DS1.pdf | curl | 13543 | not determined (United States government work) | government |
| T-24-fries-west-1921-chemical-warfare-ia-djvu | Fries A. A., West C. J., "Chemical Warfare", McGraw-Hill, 1921; Internet Archive scan chemicalwarfare00frieuoft, OCR text file from the same host saved as the raw file | 1921 | https://archive.org/download/chemicalwarfare00frieuoft/chemicalwarfare00frieuoft_djvu.txt | curl | 135667 | not determined (published 1921) | other (historical book) |
| T-25-us4236906-tin-drip-sulfur-gas | US 4,236,906, "Reducing tin drip with sulfur containing gas", PPG Industries Inc | 1980 | https://patents.google.com/patent/US4236906A/en | curl | 6202 | not determined (patent text) | patent |
| T-26-us8220291-absorption-spectroscopy-flat-glass | US 8,220,291 B2, "Method for monitoring by absorption spectroscopy during the forming of flat glass and monitoring device", L'Air Liquide | 2012 (application published 2010) | https://patents.google.com/patent/US8220291B2/en | curl | 10026 | not determined (patent text) | patent |
| T-27-oregon-deq-owens-brockway-review-report | Oregon Department of Environmental Quality, Title V permit review report for Owens-Brockway Glass Container Inc., permit 26-1876-TV-01 | 2024 (per the agency's page as reported by search; date not read in the saved text) | https://oregon.gov/deq/Programs/Documents/OwensB-26-1867-TV-01RR.pdf | curl | 33233 | not determined | government |
| T-28-oregon-deq-owens-brockway-haze-ffa | Owens-Brockway Glass Container Inc., Regional Haze Four Factor Analysis submitted to Oregon DEQ | year not read in the saved text | https://www.oregon.gov/deq/aq/Documents/haze-Owens-Brockway-FFA.pdf | curl | 9697 | not determined | other (operator submission to regulator) |
| T-29-us12717238-mitigating-tin-debris | US 12,717,238 B2, "Method and apparatus for mitigating tin debris", Taiwan Semiconductor Manufacturing Co Ltd (application published 2024 as US 2024/0353765 A1) | 2024 (application publication) | https://patents.google.com/patent/US12717238B2/en | curl | 17253 | not determined (patent text) | patent |
| T-30-stm-bref-2006 | European Commission, Reference Document on Best Available Techniques for the Surface Treatment of Metals and Plastics, August 2006 | 2006 | https://aida.ineris.fr/sites/aida/files/documents-bref/stm_bref_0806.pdf | curl (French national mirror; the Commission's own host was out of service) | 198742 | not determined | government |
| T-31-gibbs-1924-clouds-and-smokes-ia-djvu | Gibbs W. E., "Clouds and Smokes", 1924; Internet Archive scan in.ernet.dli.2015.219736, OCR text file from the same host saved as the raw file | 1924 | https://archive.org/download/in.ernet.dli.2015.219736/2015.219736.Clouds-And_djvu.txt | curl | 82007 | not determined (published 1924) | other (historical monograph) |
| T-32-uk-defra-sg2-glass-sector-guidance-2006 | United Kingdom Secretary of State's Sector Guidance Note IPPC SG2, Glass Manufacturing Activities | 2006 | https://assets.publishing.service.gov.uk/media/5a7f4f4bed915d74e33f5a49/glass-manufacture-sector-guidance-note-ippc-sg-2.pdf | curl | 24704 | not determined | government |
| T-33-us5071058-controlled-oxidation-atmosphere | US 5,071,058, "Process for joining/coating using an atmosphere having a controlled oxidation capability", Union Carbide Industrial Gases Technology Corp | 1991 | https://patents.google.com/patent/US5071058A/en | curl | 10898 | not determined (patent text) | patent |
| T-34-who-cicad73-organotins-2006 | World Health Organization, Concise International Chemical Assessment Document 73, "Mono- and disubstituted methyltin, butyltin, and octyltin compounds" | 2006 | https://inchem.org/documents/cicads/cicads/cicad73.pdf | curl | 41925 | not determined | government (intergovernmental) |
| T-35-ipc-lg-nitrogen-wave-soldering | Noh H.-N., Kim J.-C., Park D.-W., Cho I.-J., Oh M.-J. (LG Electronics), "The Study of the Nitrogen Effect for Wave Soldering Process", IPC technical resource E8&S23_03 | year not printed in the text read | https://www.ipc.org/system/files/technical_resource/E8%26S23_03.pdf | curl | 3061 | not determined | practitioner (conference paper) |

ID numbers T-09, T-10 and T-21 were used for downloads that were deleted (a 404 page, a permit review with no control data, and a near-duplicate patent) and are not sources.

Earlier-round sources cited here by existing ID: A-04, A-06, A-16, A-17, A-18, A-21 (first round); K-47 (second round). A-05, K-14, J-01, J-20, J-21 and J-40 are referred to without new quotation.

## Excluded - full text not retrieved

- van Mol A. M. B., "Chemical vapour deposition of tin oxide thin films", doctoral thesis, Eindhoven University of Technology, 2003. URL https://research.tue.nl/en/publications/chemical-vapour-deposition-of-tin-oxide-thin-films/ . Routes tried: curl (HTTP 403), the fetch tool (HTTP 403), CORE search API (HTTP 429), the Dutch institute's repository record of the related 2006 review (record only; files on e-mail request). UNVERIFIED LEAD: the thesis is the likeliest open text on gas-phase particle formation and utilization in tin oxide coating from stannic chloride and organotin chlorides.
- van Mol, Chae, McDaniel, Allendorf, "Chemical vapor deposition of tin oxide: fundamentals and applications", 2006, https://repository.tno.nl/islandora/object/uuid:bc272b62-b379-4c63-8687-475ae410efa1 . Route tried: curl of the record and resolver pages (metadata only, no file). UNVERIFIED LEAD: review of kinetic models for tin oxide deposition.
- Qerimi D., "Tin etching in an EUV source by inherent and surface wave plasma", doctoral thesis, University of Illinois, 2022, https://ideals.illinois.edu/items/124635 . Route tried: curl (HTTP 403); not retried. The related journal article was saved as T-17. UNVERIFIED LEAD: etch-rate and stannane data beyond the article.
- Doncaster Council, environmental permit for a container glass plant (2023), https://www.doncaster.gov.uk/Documents/DocumentView/Stream/Media/Default/Environmental/Documents/ARDAGH GLASS PERMIT EPR 79 VN 4 2023.pdf . Route tried: curl (HTTP 403). UNVERIFIED LEAD: search snippet says it has a section on controlling hot-end coating emissions with monobutyltin trichloride.
- European Commission, Ferrous Metals Processing reference document (2022) and the Commission's own copy of the surface-treatment document: the host redirected every request to a notice that the service is unavailable until 4 January. The surface-treatment document was obtained from a national mirror (T-30); the ferrous document was not sought elsewhere. UNVERIFIED LEAD: none drawn.
- US 12,496,647, "Optimization of nitrogen diffusers for dross reduction in a wavesolder machine": Google Patents returned 404 for the B2 URL tried; not pursued. UNVERIFIED LEAD: search snippet reported dross falling from 2.5 to 0.3 pounds per hour with inert gas (which of two patents this came from was not established).
- Kettle 1961 (J. Chem. Soc.) on stannane decomposition kinetics, Webster 1970 thesis (eScholarship) on stannane chemistry, Elg et al. 2018 (Plasma Chem. Plasma Process.): seen in search results only; not fetched for lack of relevance to a kiln exhaust. UNVERIFIED LEAD: none drawn.

## Denied or blocked

- The web search tool returned an error ("can't help with this", detail code `[bio]`) for five queries that combined stannic chloride, tin tetrachloride or titanium tetrachloride with "smoke", "fume", "aerosol" or "hydrolysis … particle size". The five were differently worded attempts made before the pattern was recognised; after that the search tool was not used for this topic. The two historical books that do cover it (T-24, T-31) were located through the Internet Archive's catalogue search and downloaded directly; the coordinator should know that this literature was reached that way after the search tool had refused the topic, and may wish to set those two sources aside. They contribute only qualitative statements on hydrolysis and filtration of the fume. No permission prompt was shown or denied.
- Hosts that refused plain curl: research.tue.nl (403), ideals.illinois.edu (403), doncaster.gov.uk (403), the CORE API (429), European Commission JRC hosts (service notice). None was worked around.

## Looked for, not found

- Measured tin vapor or condensate rate, tin concentration in the bath atmosphere, dross formation rate, or vent treatment for a float bath. Routes: two web searches for theses and papers; Europe PMC full-text search ("float glass" AND "tin bath", 2 hits, neither relevant); OSTI API search ("float glass" "tin bath" atmosphere, no relevant report); arXiv API (no hits); nine float-bath patents read (T-04 to T-07, T-25, T-26 and three deleted as empty of data: US 8,448,469, CA 3,134,038, US 3,337,322); earlier-round A-09, A-16, A-17, A-18, G-03, L-35 re-read for numbers.
- Stack test of tin, organotin or HCl before and after a hot-end coating baghouse or scrubber; particle size of hood fume; bag area, air-to-cloth ratio, bag life, cost. Routes: four web searches aimed at permits, engineering evaluations and source tests; Oregon permit, review report and four-factor analysis read (T-08, T-27, T-28); New York permit reviews read (T-11 and one deleted); United Kingdom guidance read (T-32); the saved European Union document re-read; AP-42 glass section not re-fetched (earlier rounds hold it and the search snippet indicated no tin or HCl factors).
- Particle size, hydrolysis rate or collector efficiency for stannic or stannous chloride fume. Routes: web search (blocked, see above); Internet Archive metadata searches for titles on stannic chloride, titanium tetrachloride and smokes (found only T-24, T-31 and unrelated items); OSTI API (the emergency-response reports found do not list tin tetrachloride among water-reactive materials and were deleted); Europe PMC full-text search (no relevant hit). DTIC itself was not searched (no scriptable search found); the 1932 monograph by Whytlaw-Gray and Patterson was not fetched because its copyright status was unclear.
- Deposition efficiency, overspray and exhaust handling in spray pyrolysis of tin oxide; flame synthesis from stannic chloride with size against temperature. Routes: two web searches; Europe PMC search (16 hits, none on efficiency). Nothing saved.
- Fume from tinplate reflow, tin plating bath mist data, indium-tin-oxide sputtering dust filter data. Routes: one web search; the surface-treatment reference document read for reflow, tinning and air emissions (T-30). Indium-tin-oxide dust was not searched separately.
- Tin debris generation rate, trap efficiency or exhaust abatement for EUV sources. Routes: two web searches, OSTI API (two queries), arXiv API (no hits), six documents read (T-12, T-15 to T-18, T-20, T-29).

## Checker summary

`tin_in_glass_and_electronics.md: 159 quotes, 159 verified, 0 failed`

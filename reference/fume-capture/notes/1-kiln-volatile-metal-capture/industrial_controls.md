# Industrial and regulatory practice for capturing volatilized metals, fluorides, chlorides and fine fume from ceramic kilns, frit smelters, glass furnaces and enamelling furnaces

Researcher D (industrial controls). Retrieved 2026-12-27. Scope: control equipment only (what is emitted is covered by other researchers, except where a control document itself states inlet values).

**How to read this file.** Every finding is a two-line CLAIM / QUOTE pair. The QUOTE is verbatim from the saved text file `sources/text/<ID>.txt` and was machine-checked (checker summary at the end). Page numbers are the `===== PAGE n =====` PDF index of the extracted text, not the printed page number. Findings are organised technology by technology (Part 1), then regulatory requirements (Part 2: EU, US major source, US area source), then residues (Part 3), as the evidence protocol for this task requires; that protocol replaces the three-section template of researcher.md. Within each technology the ceramic-sector and general design sources come first, then the glass sector, then US EPA rule records.

**Conventions and extraction artefacts.**
- Glass BREF (D-02): the micro sign is sometimes rendered as "]" in the extracted text (e.g. "2 ]m" = 2 µm) and list bullets are a control character; quotes elide bullets with [...]. In D-03 decimal commas are used ("0,05").
- Ceramic BREF 2007 (D-01): "≤" is rendered as "J" in some tables; degree signs appear as "º".
- eCFR sources (D-04 to D-06) are cited by CFR section or table (confirmed against the HEAD elements of the saved raw XML); Federal Register sources (D-22 to D-27) are cited by FR page ("FR p.N" = the "[[Page N]]" marker preceding the passage).
- D-26 and D-27 (2003 final and 2002 proposed brick/clay ceramics NESHAP) are quoted for the control-equipment descriptions and test data EPA published. The 2003 rule itself was vacated:
- CLAIM: The 2003 Brick and Clay Ceramics NESHAP were vacated and remanded by the D.C. Circuit on March 13, 2007, and the 2015 rule was issued to address that vacatur.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65471]: "The two NESHAP were vacated and remanded by the United States Court of Appeals for the District of Columbia Circuit on March 13, 2007. To address the vacatur and remand of the original NESHAP, we are issuing standards for BSCP manufacturing facilities and clay ceramics manufacturing facilities located at major sources."
- D-37 (CER BREF Final Draft, April 2026) is a draft that had not been adopted when retrieved; it is quoted as the most recent statement of where EU BAT for ceramics is heading, and is always labelled as a draft.
- Three glass-sector claims rest on column position in flattened tables and say so in the claim text (Glass BREF Tables 4.27, 3.5 and 4.30).

## Reading guide (pointers into the findings; not evidence in itself)

Each line below only restates findings quoted in the section named; use the quoted finding, not this guide, as the citation.

1. **What regulators designate for kiln acid gases.** The 2007 Ceramic BREF names two secondary techniques as BAT: cascade-type packed-bed limestone adsorbers, or dry flue-gas cleaning with a filter; for tableware, sanitaryware and technical ceramics it names module (honeycomb) adsorbers for low flows (sections 1.3 to 1.5, 2.1). The 2026 final draft keeps these and adds wet scrubbing to the list (2.1). US EPA evaluated the same families under the names DLA, DIFF, DLS/FF and wet scrubber (1.3, 1.4, 1.6).
2. **What regulators designate for metals.** Metals are handled as particulate: filter-based dust abatement (fabric filter or ESP), with dry or semi-dry scrubbing added where part of the metal is gaseous (1.1, 1.2, 1.3, 2.1). The 2007 Ceramic BREF sets no metal BAT-AEL for kiln gas; the 2026 draft proposes limits for cadmium, chromium and nickel only, applicable when "relevant" glazes are used (2.1). US rules use PM as the surrogate for non-mercury metals (2.2).
3. **Condensation before filtration.** The Glass BREF states that volatile species must have condensed, and the gas must be below the particle-formation temperature, before abatement; boric acid species, selenium, arsenic, some lead and tin chloride can remain partly gaseous (1.1). AP-42 notes a fabric filter is not expected to control condensible PM (1.1).
4. **Temperature windows.** Bag fabrics limit filtration to roughly 150 to 280 ºC depending on fabric, and the gas must stay above the acid/water dew point; the 2026 draft gives sorbent windows for Ca(OH)2 and NaHCO3 (1.2, 1.3). Cascade limestone adsorbers and dry ESPs accept much hotter gas (1.4, 1.7). Ceramic candle filters are rated far higher than they are operated (1.8). Wet ESPs and gas-absorption packed beds need cooled, saturated gas (1.6, 1.7).
5. **Wet scrubbers on fume.** Packed beds with alkali reach the high nineties for HF and HCl but are poor particulate collectors and clog at modest dust loadings; venturi efficiency on submicron particles depends on pressure drop; the Glass BREF reports low particulate and metal removal for venturi or bag filter plus packed bed on fine tin oxide fume from hot-end coating (1.6, 1.11).
6. **Small and intermittent kilns.** No retrieved source documents an add-on control train on a studio-scale kiln. US rules impose work practices only on periodic kilns and nothing on area-source kiln exhaust; UK guidance lists only a no-visible-emissions particulate provision for whiteware kilns under 2 MW; the EU documents point to module adsorbers for low flows and give raw-gas data for shuttle and decoration kilns (1.5, 1.13, 2.2, 2.3).
7. **Residues.** Spent sorbent and filter dust are waste streams whose reuse is limited; the Glass BREF says non-recyclable dry-scrubbing residue is in most cases considered hazardous; wet systems add a liquor/sludge stream (Part 3).

## Inferences for the design question (mine; not statements from any source)

- The existing train (quench, venturi, packed bed with alkali, mist eliminator) corresponds to what the sources document for acid gases (1.6). The stage the sources flag as weak for metal capture is fine-fume collection: a low- or medium-energy venturi and a packed bed are both described as limited on submicron particulate (1.6), and the glass hot-end coating record shows that outcome for tin oxide fume specifically (1.11).
- The sources document three kinds of stage that address that gap: (a) a dry filter stage (fabric, cartridge or ceramic elements) with or without lime injection, operated hot enough to stay dry and cool enough for the species to have condensed, placed ahead of any wet stage (1.2, 1.3, 1.8); (b) a wet ESP as a polishing stage after the scrubber (1.7); (c) a HEPA-class final filter, which the EPA fact sheet restricts to dry gas above the dew point with pre-filtration, so it does not sit naturally after a saturated scrubber without reheat (1.8).
- Kiln exit gas at up to about 1300 °C is far above every filter window in the record, so any filter option implies a cooling step (dilution air, quench or heat exchange) designed around the dew point (1.2, 1.8). None of the sources gives the condensation temperature of tin, lead or cadmium species, so the filter temperature needed for those metals is not established by this file (see "Looked for, not found").
- Nothing in the record gives a measured tin removal efficiency for any device on a ceramic kiln; design claims about tin capture would have to rest on the particulate-capture figures and on the glass hot-end coating experience.

## Sources table

All files were retrieved with plain `curl` (default user agent) in this session and saved under `sources/raw/`; text under `sources/text/`. "IA" = the copy was taken from an Internet Archive Wayback Machine snapshot of the official URL because the official host was unavailable to this client (eippcb.jrc.ec.europa.eu and bureau-industrial-transformation.jrc.ec.europa.eu returned a "temporary unavailability of services" page on 2026-12-27; www3.epa.gov and www.epa.gov return 403 to curl).

| ID | Full citation | Year | URL fetched | How retrieved | Words | License statement in source | Type |
|---|---|---|---|---|---|---|---|
| D-01-ceramic-bref-2007 | European Commission, Reference Document on Best Available Techniques in the Ceramic Manufacturing Industry (BREF), August 2007 | 2007 | https://web.archive.org/web/20230111042216id_/https://eippcb.jrc.ec.europa.eu/sites/default/files/2019-11/cer_bref_0807.pdf | curl (IA) | 96,160 | not determined | government |
| D-02-glass-bref-2013 | Scalet B.M. et al., Best Available Techniques (BAT) Reference Document for the Manufacture of Glass, JRC/EIPPCB, 2013 | 2013 | https://web.archive.org/web/20230111042739id_/https://eippcb.jrc.ec.europa.eu/sites/default/files/2019-11/GLS_Adopted_03_2012_0.pdf | curl (IA) | 223,736 | "© European Union, 2013 Reproduction is authorised provided the source is acknowledged." | government |
| D-03-glass-bat-conclusions-2012-134-EU | Commission Implementing Decision 2012/134/EU of 28 February 2012 establishing the BAT conclusions for the manufacture of glass | 2012 | https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32012D0134 | curl | 23,766 | not determined | government |
| D-04-ecfr-63-KKKKK | 40 CFR Part 63 Subpart KKKKK, NESHAP for Clay Ceramics Manufacturing (eCFR version date 2026-12-01) | version 2026-12-01 | https://www.ecfr.gov/api/versioner/v1/full/2026-12-01/title-40.xml?part=63&subpart=KKKKK | curl (--compressed; the API requires it) | 24,354 | not determined (US federal regulation) | government |
| D-05-ecfr-63-JJJJJ | 40 CFR Part 63 Subpart JJJJJ, NESHAP for Brick and Structural Clay Products Manufacturing (eCFR version date 2026-12-01) | version 2026-12-01 | https://www.ecfr.gov/api/versioner/v1/full/2026-12-01/title-40.xml?part=63&subpart=JJJJJ | curl (--compressed) | 17,367 | not determined (US federal regulation) | government |
| D-06-ecfr-63-RRRRRR | 40 CFR Part 63 Subpart RRRRRR, NESHAP for Clay Ceramics Manufacturing Area Sources (eCFR version date 2026-12-01) | version 2026-12-01 | https://www.ecfr.gov/api/versioner/v1/full/2026-12-01/title-40.xml?part=63&subpart=RRRRRR | curl (--compressed) | 2,862 | not determined (US federal regulation) | government |
| D-07-ap42-11-14-frit | US EPA, AP-42 Fifth Edition, Section 11.14 Frit Manufacturing (6/97) | 1997 | https://web.archive.org/web/2023id_/https://www3.epa.gov/ttn/chief/ap42/ch11/final/c11s14.pdf | curl (IA) | 1,313 | not determined | government |
| D-08-ap42-11-07-ceramic-products | US EPA, AP-42, Section 11.7 Ceramic Products Manufacturing (7/96) | 1996 | https://web.archive.org/web/20201016163707id_/https://www3.epa.gov/ttn/chief/ap42/ch11/final/c11s07.pdf | curl (IA) | 4,847 | not determined | government |
| D-09-ap42-11-03-brick | US EPA, AP-42, Section 11.3 Brick and Structural Clay Product Manufacturing (8/97) | 1997 | https://web.archive.org/web/2023id_/https://www3.epa.gov/ttn/chief/ap42/ch11/final/c11s03.pdf | curl (IA) | 6,923 | not determined | government |
| D-10-ap42-11-15-glass | US EPA, AP-42, Section 11.15 Glass Manufacturing (10/86, reformatted 1/95) | 1986 | https://web.archive.org/web/2023id_/https://www3.epa.gov/ttn/chief/ap42/ch11/final/c11s15.pdf | curl (IA) | 2,473 | not determined | government |
| D-11-ap42-12-11-secondary-lead | US EPA, AP-42, Section 12.11 Secondary Lead Processing (10/86, reformatted 1/95) | 1986 | https://web.archive.org/web/20090510060946id_/http://www.epa.gov/ttn/chief/ap42/ch12/final/c12s11.pdf | curl (IA) | 3,003 | not determined | government |
| D-12-epa-catc-venturi-scrubber | US EPA, Air Pollution Control Technology Fact Sheet: Venturi Scrubber, EPA-452/F-03-017 | 2003 (report number; costs in 2002 dollars) | https://web.archive.org/web/2023id_/https://www3.epa.gov/ttncatc1/dir1/fventuri.pdf | curl (IA) | 1,531 | not determined | government |
| D-13-epa-catc-fabric-filter-pulsejet | US EPA, Fact Sheet: Fabric Filter, Pulse-Jet Cleaned Type, EPA-452/F-03-025 | 2003 | https://web.archive.org/web/2023id_/https://www3.epa.gov/ttncatc1/dir1/ff-pulse.pdf | curl (IA) | 2,758 | not determined | government |
| D-14-epa-catc-wet-esp-wire-pipe | US EPA, Fact Sheet: Wet Electrostatic Precipitator (ESP), Wire-Pipe Type, EPA-452/F-03-029 | 2003 | https://web.archive.org/web/20220331103945id_/https://www3.epa.gov/ttncatc1/dir1/fwespwpi.pdf | curl (IA) | 2,207 | not determined | government |
| D-15-epa-catc-wet-esp-wire-plate | US EPA, Fact Sheet: Wet ESP, Wire-Plate Type, EPA-452/F-03-030 (retrieved; no findings drawn, overlaps D-14) | 2003 | https://web.archive.org/web/20201016155722id_/https://www3.epa.gov/ttncatc1/dir1/fwespwpl.pdf | curl (IA) | 2,347 | not determined | government |
| D-16-epa-catc-packed-tower | US EPA, Fact Sheet: Packed-Bed/Packed-Tower Wet Scrubber, EPA-452/F-03-015 | 2003 | https://web.archive.org/web/2023id_/https://www3.epa.gov/ttncatc1/dir1/fpack.pdf | curl (IA) | 2,624 | not determined | government |
| D-17-epa-catc-hepa | US EPA, Fact Sheet: Paper/Nonwoven Filter, HEPA and ULPA Type, EPA-452/F-03-023 | 2003 | https://web.archive.org/web/20200813042143id_/https://www3.epa.gov/ttncatc1/dir1/ff-hepa.pdf | curl (IA) | 3,632 | not determined | government |
| D-18-epa-costmanual-baghouses | US EPA, Air Pollution Control Cost Manual (EPA/452/B-02-001), Section 6 Chapter 1, Baghouses and Filters, December 1998 | 1998 | https://web.archive.org/web/20220119055238id_/https://www.epa.gov/sites/default/files/2020-07/documents/cs6ch1.pdf | curl (IA) | 17,938 | not determined | government |
| D-19-epa-costmanual-wet-scrubbers-pm | US EPA, Air Pollution Control Cost Manual, Section 6 Chapter 2, Wet Scrubbers for Particulate Matter, July 2002 | 2002 | https://web.archive.org/web/20231130150231id_/https://www.epa.gov/sites/default/files/2020-07/documents/cs6ch2.pdf | curl (IA) | 17,062 | not determined | government |
| D-20-epa-costmanual-esp | US EPA, Air Pollution Control Cost Manual, Section 6 Chapter 3, Electrostatic Precipitators, September 1999 | 1999 | https://web.archive.org/web/20230510181714id_/https://www.epa.gov/sites/default/files/2020-07/documents/cs6ch3.pdf | curl (IA) | 18,049 | not determined | government |
| D-21-epa-costmanual-wet-dry-scrubbers-acid-gas | US EPA, Air Pollution Control Cost Manual, Section 5 SO2 and Acid Gas Controls, Chapter 1 Wet and Dry Scrubbers for Acid Gas Control, April 2021 | 2021 | https://web.archive.org/web/20221006064458id_/http://www.epa.gov/sites/default/files/2021-05/documents/wet_and_dry_scrubbers_section_5_chapter_1_control_cost_manual_7th_edition.pdf | curl (IA) | 38,857 | not determined | government |
| D-22-fr-2015-brick-clay-neshap-final | US EPA, NESHAP for Brick and Structural Clay Products Manufacturing; and NESHAP for Clay Ceramics Manufacturing; Final Rule, 80 FR 65470, October 26, 2015 (FR Doc 2015-25724) | 2015 | https://www.govinfo.gov/content/pkg/FR-2015-10-26/html/2015-25724.htm | curl | 98,382 | not determined (US Federal Register) | government |
| D-23-fr-2014-brick-clay-neshap-proposed | US EPA, same title, Proposed Rule, 79 FR 75622, December 18, 2014 (FR Doc 2014-28125) | 2014 | https://www.govinfo.gov/content/pkg/FR-2014-12-18/html/2014-28125.htm | curl | 95,170 | not determined (US Federal Register) | government |
| D-24-fr-2007-area-source-final | US EPA, NESHAP for Area Sources: Clay Ceramics Manufacturing, Glass Manufacturing, and Secondary Nonferrous Metals Processing; Final Rule, 72 FR 73180, December 26, 2007 (FR Doc E7-24720) | 2007 | https://www.govinfo.gov/content/pkg/FR-2007-12-26/html/E7-24720.htm | curl | 34,060 | not determined (US Federal Register) | government |
| D-25-fr-2007-area-source-proposed | US EPA, same title, Proposed Rule, 72 FR 53838, September 20, 2007 (FR Doc E7-18344) | 2007 | https://www.govinfo.gov/content/pkg/FR-2007-09-20/html/E7-18344.htm | curl | 34,621 | not determined (US Federal Register) | government |
| D-26-fr-2003-brick-clay-neshap-final | US EPA, NESHAP for Brick and Structural Clay Products Manufacturing; and NESHAP for Clay Ceramics Manufacturing; Final Rule, 68 FR 26690, May 16, 2003 (FR Doc 03-5739) — rule later vacated | 2003 | https://www.govinfo.gov/content/pkg/FR-2003-05-16/html/03-5739.htm | curl | 65,398 | not determined (US Federal Register) | government |
| D-27-fr-2002-brick-clay-neshap-proposed | US EPA, same title, Proposed Rule, 67 FR 47894, July 22, 2002 (FR Doc 02-15869) | 2002 | https://www.govinfo.gov/content/pkg/FR-2002-07-22/html/02-15869.htm | curl | 53,936 | not determined (US Federal Register) | government |
| D-28-uk-pg3-4-lead-glass-frit-2004 | Defra (UK), Secretary of State's Guidance for Lead Glass, Glass Frit and Enamel Frit Manufacturing Processes, Process Guidance Note 3/4(04), Issue 1.0, June 2004 | 2004 | https://assets.publishing.service.gov.uk/media/5a806b8fe5274a2e8ab500af/lead-glass-glass-frit-and-enamel-frit-manufacturing-processes-process-guidance-note-3-4-_04_.pdf | curl | 10,078 | "© Crown copyright 2004 ... may be reproduced free of charge in any format or medium provided that it is reproduced accurately and not used in a misleading context" | government |
| D-29-uk-sg7-ceramics-2007 | Defra (UK), Sector Guidance Note IPPC SG7, Secretary of State's Guidance for the A2 Ceramics Sector including Heavy Clay, Refractories, Calcining Clay and Whiteware, Issue 2.0, September 2007 | 2007 | https://assets.publishing.service.gov.uk/media/5a8175abed915d74e623261d/ceramics-manufacture-sector-guidance-note-ippc-sg-7.pdf | curl | 30,984 | "© Crown copyright 2007" | government |
| D-30-ifc-ehs-ceramic-tile-sanitaryware-2007 | IFC / World Bank Group, Environmental, Health, and Safety Guidelines for Ceramic Tile and Sanitary Ware Manufacturing, April 30, 2007 | 2007 | https://www.ifc.org/content/dam/ifc/doc/2000/2007-ceramic-tile-sanitary-ware-ehs-guidelines-en.pdf | curl | 5,760 | not determined | standard (lender guideline) |
| D-31-ifc-ehs-glass-2007 | IFC / World Bank Group, Environmental, Health, and Safety Guidelines for Glass Manufacturing, April 30, 2007 | 2007 | https://www.ifc.org/content/dam/ifc/doc/2000/2007-glass-manufacturing-ehs-guidelines-en.pdf | curl | 7,531 | not determined | standard (lender guideline) |
| D-32-epa-lead-racm-guide-2012 | US EPA, Implementation of the 2008 Lead NAAQS: Guide to Developing Reasonably Available Control Measures (RACM) for Controlling Lead Emissions, EPA-457/R-12-001, March 2012 | 2012 | https://4cleanair.org/wp-content/uploads/2021/01/LeadGuidanceforDevRACM032112.pdf | curl (copy hosted by NACAA) | 31,043 | not determined | government |
| D-33-clearedge-cerafil-2008 | Startin A. (Clear Edge UK Ltd, Cerafil Division), Ceramic Filter Elements for Emission Control and NOx Reduction at High Temperatures, Deutsche Glastechnische Gesellschaft meeting, Jena, 24 September 2008 | 2008 | https://epd.georgia.gov/air/sites/epd.georgia.gov.air/files/related_files/document/082408clearedgepaper.pdf | curl (copy hosted by Georgia EPD) | 2,026 | not determined | manufacturer |
| D-34-gregorovicova-ceramic-filters-review-2024 | Gregorovičová E., Pospíšil J., Ceramic filters for high-temperature flue gas filtration and their regeneration: A review of the current state of knowledge, Process Safety and Environmental Protection 190 (2024) 688–703, doi:10.1016/j.psep.2024.07.088 | 2024 | https://dspace.vut.cz/server/api/core/bitstreams/ae311b45-ec43-4842-943a-8e2297bb198e/content | curl (institutional repository) | 16,439 | "open access article under the CC BY-NC-ND license (http://creativecommons.org/licenses/by-nc-nd/4.0/)" | peer-reviewed |
| D-35-zi-hf-absorb-2012 | "HF-Absorb dry sorption process", ZI Ziegelindustrie International 09/2012, Company News (article body is short, about 300 words; the rest of the 859 words is page furniture) | 2012 | https://www.zi-online.info/en/artikel/zi_2012-09_HF-Absorb_dry_sorption_process_1478348.html | curl | 859 | not determined | manufacturer (trade-press company news) |
| D-36-zi-hellmich-roeben-2024 | "Ready for the future - On the installation of two new flue gas filter systems from Hellmich GmbH & Co. KG at a Röben Tonbaustoffe GmbH site", ZI Ziegelindustrie International 02/2024, Report | 2024 | https://www.zi-online.info/en/artikel/ready-for-the-future-on-the-installation-of-two-new-flue-gas-filter-systems-from-hellmich-gmbh-und-co-kg-at-a-roeben-tonbaustoffe-gmbh-site-4082095.html | curl | 2,498 | not determined | other (trade press report quoting operator and supplier) |
| D-37-cer-bref-final-draft-2026 | Cruz Gomez M.J., Roudier S., Speitmann S., Ruiz Anderer J., Final Draft of the Best Available Techniques (BAT) Reference Document for the Ceramic Manufacturing Industry (CER BREF), JRC EU-BRITE, Final Draft (April 2026), JRC146821 — working draft, not adopted | 2026 | https://web.archive.org/web/20261001073249id_/https://bureau-industrial-transformation.jrc.ec.europa.eu/sites/default/files/2026-04/FD-CER_BW_opt4-bref.pdf | curl (IA); raw PDF is 102 MB | 162,744 | "© European Union, 2026"; reuse under Commission Decision 2011/833/EU | government (draft) |

# PART 1 — CONTROL TECHNOLOGIES

#### US EPA: which devices are on kilns at all (D-27)

- CLAIM: EPA's 2002 list of air pollution control devices used on brick/structural clay kilns is DIFF, DLS/FF, DLA, wet scrubbers and fabric filters.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "control emissions from kilns include dry lime injection fabric filters (DIFF), dry lime scrubber/fabric filters (DLS/FF), dry limestone adsorbers (DLA), wet scrubbers (WS), and fabric filters."

## 1.1 How volatilized species reach the control device (condensation, particle size, gaseous fractions)

#### Frit, glass, lead-fume and ceramic kiln statements (AP-42, Ceramic BREF 2007)

- CLAIM: AP-42 says frit-smelter particulate is mainly condensed metal-oxide fume that volatilized from the melt, sometimes with hydrogen fluoride.
  QUOTE [D-07-ap42-11-14-frit p.1]: "These emissions consist primarily of condensed metallic oxide fumes that have volatilized from the molten charge.  The emissions also contain mineral dust and sometimes hydrogen fluoride."
- CLAIM: AP-42 says glass-furnace particulate results from melt volatilization followed by condensation.
  QUOTE [D-10-ap42-11-15-glass p.4]: "Particulates result from volatilization of materials in the melt that combine with gases and form condensates."
- CLAIM: AP-42's size data for uncontrolled glass melting furnace exhaust put 91 cumulative weight % of particles below 2.5 µm, 93 below 6.0 µm and 95 below 10 µm (each row: diameter, uncontrolled %, ESP-controlled %, emission factor).
  QUOTE [D-10-ap42-11-15-glass p.9]: "2.5 91 53 0.64 6.0 93 66 0.65 10 95 75 0.66"
- CLAIM: For secondary lead sweating furnaces AP-42 gives unagglomerated lead fume sizes of 0.07 to 0.4 µm (average 0.3 µm) alongside 5 to 20 µm dust.
  QUOTE [D-11-ap42-12-11-secondary-lead p.9]: "Dust particles range in size from 5 to 20 micrometers (µm) and unagglomerated lead fumes range in size from 0.07 to 0.4 µm, with an average diameter of 0.3 µm."
- CLAIM: AP-42 reports that reverberatory lead-smelter particulate includes tin compounds, and two analyses found 20 to 30 percent tin in it.
  QUOTE [D-11-ap42-12-11-secondary-lead p.9]: "Two chemical analyses by electron spectroscopy have shown the particulate to consist of 38 to 42 percent lead, 20 to 30 percent tin, and about 1 percent zinc."
- CLAIM: Lead oxide from oxidizing furnaces is 0.2 to 0.5 µm and AP-42 bases its controlled factor on a 99 percent efficient baghouse.
  QUOTE [D-11-ap42-12-11-secondary-lead p.10]: "Emissions from oxidizing furnaces are economically recovered with baghouses. The particulates are mostly lead oxide, but they also contain amounts of lead and other metals. The oxides range in size from 0.2 to 0.5 µm. Controlled emissions have been estimated to be 0.1 kilograms per megagram (0.2 pounds per ton) of lead product, based on a 99 percent efficient baghouse."
- CLAIM: The Ceramic BREF states that most ceramic raw materials are very low in heavy metals, the exceptions being pigments and glaze materials.
  QUOTE [D-01-ceramic-bref-2007 p.118]: "The heavy metal content of most ceramic raw materials is very low, and causes no emission problems. Exceptions occur in the case of ceramic pigments and glaze materials"
- CLAIM: The Ceramic BREF attributes lead in tile-kiln emissions to vaporisation from a minor group of lead-containing glazes.
  QUOTE [D-01-ceramic-bref-2007 p.146]: "The lead concentration is quite small and basically comes from the vaporisation of a minor group of glazes containing this element"
- CLAIM: The Ceramic BREF raw-gas table for tile roller hearth kilns gives flue-gas temperatures of 130 – 300 ºC.
  QUOTE [D-01-ceramic-bref-2007 p.145]: "Flue-gas temperature (ºC) 130 – 300"
- CLAIM: (same table) boron <0.5 and lead <0.15 mg/m3 in tile-kiln raw gas, with HCl at 20 – 150 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.145]: "Chlorine compounds stated as HCl 20 – 150 Boron <0.5 Lead <0.15"
- CLAIM: Raw gas of household-ceramics decoration firing kilns is listed at 1000 – 3000 m3/h and about 100 ºC, with lead 0.002 – 2.750 mg/m3 and cadmium 0.003 – 0.070 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.151]: "Flue-gas volume flow (m3/h) 1000 – 3000 [...] Flue-gas temperature (ºC) ~100 [...] Lead 0.002 – 2.750 [...] Cadmium 0.003 – 0.070"
- CLAIM: AP-42 states that condensible PM is expected from ceramic dryers and kilns but no data were available to estimate it.
  QUOTE [D-08-ap42-11-07-ceramic-products p.9]: "Although condensible organic and inorganic PM emissions are expected from dryers and kilns, no data are available to estimate these emissions."
- CLAIM: AP-42's brick chapter notes that a fabric filter is not expected to control condensible PM.
  QUOTE [D-09-ap42-11-03-brick p.7]: "Fabric filter is not expected to control condensible PM emissions.  Therefore, the uncontrolled condensible PM emission factors are used."

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: In the 2026 CER BREF final-draft data collection, lead emissions to air were reported mainly from the wall and floor tiles industry.
  QUOTE [D-37-cer-bref-final-draft-2026 p.191]: "plants reported emissions of Pb mainly from the wall and floor tiles industry"
- CLAIM: Table 3-109 of the final draft counts 41 plants and 99 emission points (EPs Air) reporting lead.
  QUOTE [D-37-cer-bref-final-draft-2026 p.191]: "Table 3-109: Summary of data for Pb emissions to air Pb emissions Number of plants 41 Number of EPs Air 99"
- CLAIM: Only one plant reported boron emission data in the 2026 final-draft data collection.
  QUOTE [D-37-cer-bref-final-draft-2026 p.190]: "Only one plant in the data collection reported emission data for boron emissions."
- CLAIM: For boron only the limit of detection was reported, as 1 mg/Nm3.
  QUOTE [D-37-cer-bref-final-draft-2026 p.191]: "Please note that there are only reported data for the limit of detection, which is reported as 1 mg/Nm3."
- CLAIM: The final draft lists Sn among metals commonly reported when various fuels are used.
  QUOTE [D-37-cer-bref-final-draft-2026 p.193]: "As, Cd, Cr, Co, Cu, Hg, Mn, Ni, Pb, Sb, Se, Sn, Tl, Te, V and Zn are commonly reported pollutants when various types of fuel are used"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): How metals and condensables reach the filter (general statements that govern equipment choice)

- CLAIM: In fossil-fuelled glass furnaces 80 to 95 % of dust is formed by volatilisation followed by reaction/condensation, and the BREF therefore says volatile species must have condensed before the waste gas is treated.
  QUOTE [D-02-glass-bref-2013 p.205]: "In general, 80 to 95 % of the dust emissions will be produced in this way. It is therefore important to ensure that any volatile species have been condensed before the waste gas is treated or measured."
- CLAIM: The BREF says the gas stream must be below the particulate formation temperature before abatement, and that this temperature depends on the species.
  QUOTE [D-02-glass-bref-2013 p.217]: "It is therefore important to ensure that the gas stream is below the particulate formation temperature, which depends on the species present."
- CLAIM: The particle diameter of soda-lime furnace dust is generally 0.02 to 1 µm, and a flat glass furnace study found 0.02 to 2 µm with a median of 1.3 µm in both untreated and cleaned gas (µ is rendered "]" in the extracted text).
  QUOTE [D-02-glass-bref-2013 p.206]: "diameter is generally in the range of 0.02 to 1 ]m, but the small particulates readily agglomerate into larger particles. Recent studies showed that particulate matter in the emissions from a flat glass furnace is composed of particles with a diameter in the range of 0.02 to 2 ]m with a median diameter of 1.3 ]m in both untreated and cleaned waste gas"
- CLAIM: Metal emissions from glass processes are largely contained in the particulate matter, but significant gaseous metal emissions can occur, for example selenium, and lead from some lead crystal or special glass processes.
  QUOTE [D-02-glass-bref-2013 p.207]: "The emissions to air of metals from glass processes are largely contained in the particulate matter. [...] However, in some circumstances there can be significant gaseous metal emissions, for example, selenium from bronze or decolourised glasses, lead from some lead crystal or special glass processes, or from impurities in the external cullet (particularly lead, see below)."
- CLAIM: In lead glass, volatilised lead condenses as lead oxide or sometimes lead sulphate.
  QUOTE [D-02-glass-bref-2013 p.207]: "In lead glass (TV and crystal glass), lead volatilisation will produce lead oxide or sometimes lead sulphate condensations."
- CLAIM: Where metals make up as much as 70 – 80 % of total dust (lead crystal), high-efficiency dust abatement (bag filters, ESPs) is stated to reduce both dust and metal emissions.
  QUOTE [D-02-glass-bref-2013 p.207]: "Dust abatement techniques, particularly bag filter systems and electrostatic precipitators. Where emissions contain significant metal concentration, up to 70 – 80 % of total dust (i.e. lead crystal glass production), high efficiency dust abatement systems can generally reduce both dust and metal emissions."
- CLAIM: Gaseous metal emissions such as selenium are said to be substantially reduced by dry or semi-dry scrubbing combined with dust abatement.
  QUOTE [D-02-glass-bref-2013 p.207]: "Gaseous metal emissions (e.g. selenium) can be substantially reduced by the use of dry or semi-dry scrubbing techniques in combination with dust abatement (see Section 4.4.3.3)."
- CLAIM: Particularly in Germany, reducing metal emissions has been a major driver for installing dust abatement combined with dry or semi-dry scrubbing.
  QUOTE [D-02-glass-bref-2013 p.207]: "In some instances, and particularly in Germany, a major factor in the driving force for the installation of dust abatement combined with dry or semi-dry scrubbing has been the reduction of metal emissions."
- CLAIM: The BREF lists boron compounds (particularly boric acid), selenium, arsenic, mercury and tin chloride from hot-end coating as pollutants that can be released in both particulate and gaseous form.
  QUOTE [D-02-glass-bref-2013 p.465]: "This is the case for some substances from the melting process, e.g. certain boron compounds (particularly, boric acid), selenium, arsenic, mercury (if cullet from lighting is used), but also tin chloride from the hot-end coating activities for container glass."
- CLAIM: The BREF's table of potential heavy metal emissions without abatement lists lead up to 4 mg/Nm3 (container glass), up to 1 mg/Nm3 (flat glass) and up to 700 mg/Nm3 (lead crystal glass), plus antimony up to 10 mg/Nm3 and arsenic up to 20 mg/Nm3 (single values which, by their position in the extracted row, sit in the lead crystal column).
  QUOTE [D-02-glass-bref-2013 p.112]: "Table 3.5: Potential heavy metal emissions from glass processes without abatement Metal Container glass Flat glass Lead crystal glass [...] Lead Up to 4 mg/Nm3 Up to 1 mg/Nm3 Up to 700 mg/Nm3 Cadmium Up to 0.3 mg/Nm3 Up to 0.1 mg/Nm3 Antimony   Up to 10 mg/Nm3 Arsenic   Up to 20 mg/Nm3"
- CLAIM: In domestic glass, heavy metals are generally emitted as particulate matter, and metals can be emitted as fumes or, more commonly, are contained in the particulate matter.
  QUOTE [D-02-glass-bref-2013 p.158]: "In general, heavy metals are emitted as particulate matter and are associated with glass products with a high metals contents (e.g. lead crystal glass) [...] Fluorine is usually emitted as HF, and metals can be emitted as fumes or more commonly are contained in the particulate matter."

##### Boron: gaseous boric acid passing the filter, and the filter-temperature effect

- CLAIM: Boric and metaboric acid have low condensation temperatures and may still be gaseous at filtration temperatures; most boric acid species are gaseous below 200 °C and even as low as 60 °C.
  QUOTE [D-02-glass-bref-2013 p.206]: "Boric and metaboric acid show low condensation temperatures and they may still be present (in particular, boric acid) in a gaseous form in the flue-gases at filtration temperatures. In this case, most boric acid species will be present in the flue-gas as gaseous compounds at temperatures below of 200 °C, but also as low as 60 °C."
- CLAIM: Capture of gaseous boron compounds is stated to depend strongly on waste-gas composition, filter operating temperature, type of absorbing agent and the injection point upstream of the filter.
  QUOTE [D-02-glass-bref-2013 p.207]: "The composition of the waste gas, the operating temperature of the filter system, the type of absorbing agent and the point of injection upstream of the filter system are extremely important for capturing gaseous boron compounds."
- CLAIM: A portion of gaseous boron compounds may pass through the dust abatement equipment and condense after the stack.
  QUOTE [D-02-glass-bref-2013 p.208]: "A final point of consideration is the potential condensation of gaseous components after the stack, which can occur especially in glasses which contain boron, where a portion of the gaseous boron compounds may pass through the dust abatement equipment and condense after being emitted to the atmosphere."
- CLAIM: For low-alkali borosilicate glass, boric acid is mainly released in gaseous form because its condensation temperature is below 160 °C.
  QUOTE [D-02-glass-bref-2013 p.465]: "In particular, in the production of borosilicate glasses with a low alkali content, boric acid is mainly released into the atmosphere in its gaseous form, due to its high vapour pressure and low condensation temperature (below 160 °C)."
- CLAIM: Sodium sulphate dust forms at about 800 °C whereas complete condensation of boron species in borosilicate glass flue gas may occur well below 200 °C.
  QUOTE [D-02-glass-bref-2013 p.217]: "The major constituent of dust from soda-lime silica glass production is sodium sulphate with a formation temperature at [...] 800 °C; while for borosilicate glasses, the complete condensation of boron species may occur well below 200 °C."
- CLAIM: For boron-containing glasses it may be necessary to cool the gas to below 200 °C before abatement while minimising condensation and corrosion.
  QUOTE [D-02-glass-bref-2013 p.217]: "for glasses which contain boron (e.g. glass wool, continuous filament glass fibre), it may be necessary to reduce the gas temperature to below 200 °C prior to abatement, whilst ensuring that condensation and the associated risk of corrosion are minimised in the system."
- CLAIM: BAT 11 for boron lists operating the filtration system at a suitable temperature to separate boron compounds in the solid state, noting that some boric acid species may be gaseous below 200 °C and as low as 60 °C.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.1.4 BAT 11]: "Operation of a filtration system at a suitable temperature for enhancing the separation of boron compounds in the solid state, taking into account that some boric acid species may be present in the flue-gas as gaseous compounds at temperatures below 200 °C, but also as low as 60 °C"
- CLAIM: BAT 11 notes that dry or semi-dry scrubbing for boron may be limited because boron compounds deposit on the dry alkaline reagent and lower the removal of SOX, HCl and HF.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.1.4 BAT 11]: "The applicability may be limited by a decreased removal efficiency of other gaseous pollutants (SOX, HCl, HF) caused by the deposition of boron compounds on the surface of the dry alkaline reagent"

- CLAIM: BAT 11 also lists wet scrubbing for boron, with applicability to existing plants possibly limited by the need for specific waste water treatment.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.1.4 BAT 11]: "Use of wet scrubbing The applicability to existing plants may be limited by the need of a specific waste water treatment"

## 1.2 Fabric (bag) filters and cartridge filters

#### Ceramic sector and general design sources

- CLAIM: The Ceramic BREF gives typical bag-filter particulate retention of over 98 and up to 99 %, depending on particle size.
  QUOTE [D-01-ceramic-bref-2007 p.176]: "Bag filter plants achieve high particulate retention, typically over 98 and up to 99 % depending on the particle size."
- CLAIM: BREF Table 4.2 lists bag-fabric temperature resistance of 150 ºC for polyester, 220 ºC for Nomex and 280 ºC for PTFE (second number in each row is price in EUR/m2).
  QUOTE [D-01-ceramic-bref-2007 p.178]: "Polyester 150 10 – 12 [...] Nomex (m-Aramid) 220 25 [...] PTFE (Teflon) 280 100 – 120"
- CLAIM: BREF Table 4.3 gives fabric-filter clean-gas dust loading of 1 – 20 mg/m3 and operating temperature up to 250 ºC.
  QUOTE [D-01-ceramic-bref-2007 p.178]: "Clean gas dust loading 1 – 20 mg/m3 [...] Operating temperature Up to 250 ºC"
- CLAIM: The BREF says self-cleaning bag filters should be sized below 2 Nm3/(m2 x minute) filtering surface load to report 1 – 20 mg/m3 clean gas.
  QUOTE [D-01-ceramic-bref-2007 p.178]: "Self-cleaning bag filters should be large enough to run at a specific filtering surface load of less than 2 Nm3/(m2 x minute), so that clean gas concentrations in the range of 1 – 20 mg/m3 can be reported"
- CLAIM: The BREF warns bag filters cannot run too hot nor, with humid off-gas, close to the dew point, because water and CaO form a hard crust that clogs the filter.
  QUOTE [D-01-ceramic-bref-2007 p.178]: "This is because the filter can clog and will be difficult to dry out and clean again, due to reactions between water and CaO forming a hard crust."
- CLAIM: The BREF requires corrosion-resistant filter and bag holders when a bag filter is part of dry flue-gas cleaning of kiln gas, in case of condensation.
  QUOTE [D-01-ceramic-bref-2007 p.177]: "if a bag filter is applied as part of a dry flue-gas cleaning device for the cleaning of kiln flue-gases (see Section 4.3.4.3), the filter and bag holders need to be corrosion-resistant, in case of condensation"
- CLAIM: The BREF ties bag-filter running cost mainly to electricity for the pressure drop.
  QUOTE [D-01-ceramic-bref-2007 p.178]: "running costs of bag filters are strongly related to the amount of electricity needed to overcome the pressure drop"
- CLAIM: EPA's fact sheet lists particulate-form metal HAP among pollutants a pulse-jet fabric filter controls, with mercury the exception because much of it is elemental vapour.
  QUOTE [D-13-epa-catc-fabric-filter-pulsejet p.1]: "hazardous air pollutants (HAPs) that are in particulate form, such as most metals (mercury is the notable exception, as a significant portion of emissions are in the form of elemental vapor)"
- CLAIM: EPA gives typical new fabric-filter design efficiencies of 99 to 99.9% and older units 95 to 99.9%.
  QUOTE [D-13-epa-catc-fabric-filter-pulsejet p.1]: "Typical new equipment design efficiencies are between 99 and 99.9%.  Older existing equipment have a range of actual operating efficiencies of 95 to 99.9%."
- CLAIM: EPA characterises fabric filters as constant-outlet rather than constant-efficiency devices.
  QUOTE [D-13-epa-catc-fabric-filter-pulsejet p.1]: "fabric filters can be considered to be constant outlet devices rather than constant efficiency devices"
- CLAIM: EPA says standard baghouses may handle from less than 0.10 to more than 50 standard cubic meters per second.
  QUOTE [D-13-epa-catc-fabric-filter-pulsejet p.2]: "They may handle from less than 0.10 to more than 50 standard cubic meters per second"
- CLAIM: EPA puts routine fabric-filter gas temperature at up to about 260°C with surges to about 290°C, and says spray coolers or dilution air can be used to stay within fabric limits.
  QUOTE [D-13-epa-catc-fabric-filter-pulsejet p.2]: "Typically, gas temperatures up to about 260°C (500°F), with surges to about 290°C (550°F) can be accommodated routinely, with the appropriate fabric material.  Spray coolers or dilution air can be used to lower the temperature of the pollutant stream."
- CLAIM: EPA states the gas must stay above the dew point of any condensable and that baghouse and ductwork should be insulated and possibly heated.
  QUOTE [D-13-epa-catc-fabric-filter-pulsejet p.2]: "Therefore, the minimum temperature of the pollutant stream must remain above the dew point of any condensable in the stream.  The baghouse and associated ductwork should be insulated and possibly heated if condensation may occur."
- CLAIM: The EPA Cost Manual says fabric filters collect submicron to several-hundred-micron particles at efficiencies generally above 99 or 99.9 percent, and credits the dust cake.
  QUOTE [D-18-epa-costmanual-baghouses p.5]: "Fabric filters collect particles with sizes ranging from submicron to several hundred microns in diameter at efficiencies generally in excess of 99 or 99.9 percent.  The layer of dust, or dust cake, collected on the fabric is primarily responsible for such high efficiency."
- CLAIM: The Cost Manual cites utility-boiler baghouse tests showing 99.8 percent at 10 µm and 99.6 to 99.9 percent at 2.5 µm.
  QUOTE [D-18-epa-costmanual-baghouses p.14]: "showed efficiencies of 99.8 percent for particles 10 µm in diameter and 99.6 percent to 99.9 percent for particles 2.5 µm in diameter"
- CLAIM: The Cost Manual says paper-media cartridge filters can be particularly effective in the submicron range.
  QUOTE [D-18-epa-costmanual-baghouses p.35]: "For applications able to use paper media, cartridge filters can be particularly effective for particles in the submicron range."
- CLAIM: Cost Manual Table 1.1 gives generally safe gas-to-cloth ratios (shaker or reverse-air woven / pulse-jet felt, in acfm per ft2) of 2.5 and 9 for enamel frit and 2.0 and 6 for lead oxide; zinc oxide is listed at 2.0.
  QUOTE [D-18-epa-costmanual-baghouses p.23]: "Enamel Frit 2.5 9 [...] Lead Oxide 2.0 6 [...] Zinc Oxide 2.0"
- CLAIM: The Cost Manual warns that if condensibles are present the gas must be well above the dew point because liquid particles plug fabric pores within minutes or hours.
  QUOTE [D-18-epa-costmanual-baghouses p.36]: "its temperature must be well above the dew point because liquid particles will usually plug the fabric pores within minutes or hours"
- CLAIM: The Cost Manual notes 300-series stainless steel is unsuitable where chlorides are present.
  QUOTE [D-18-epa-costmanual-baghouses p.32]: "stainless steel substitution for mild steel may be required, provided that chlorides are not present when using 300 series stainless"
- CLAIM: AP-42's frit chapter names venturi scrubbers and fabric filters as the devices most commonly used on frit smelting furnaces.
  QUOTE [D-07-ap42-11-14-frit p.3]: "Venturi scrubbers and fabric filters are the devices most commonly used to control emissions from frit smelting furnaces"
- CLAIM: AP-42's filterable PM factors for frit smelting are 16 lb/ton uncontrolled, 1.8 lb/ton with a venturi scrubber and 0.020 lb/ton with a fabric filter (rating E; scrubber factor rated D).
  QUOTE [D-07-ap42-11-14-frit p.3]: "Smelting furnace 16 4.8 16 1,300 [...] Smelting furnace with venturi scrubber 1.8 [...] Smelting furnace with fabric filter 0.020"
- CLAIM: Downstream of a fabric filter, AP-42 still lists 0.88 lb/ton fluorides from a frit smelting furnace, while lead is 9.6 x 10-6 and zinc 1.2 x 10-4 lb/ton.
  QUOTE [D-07-ap42-11-14-frit p.4]: "Smelting furnace with fabric filter fluorides 0.88 [...] lead 9.6 x 10-6 [...] zinc 1.2 x 10-4"
- CLAIM: AP-42 says baghouses reach up to 99 percent on small regenerative glass furnaces but fabric corrosion requires careful temperature control.
  QUOTE [D-10-ap42-11-15-glass p.4]: "Baghouses, with up to 99 percent particulate collection efficiency, have been used on small regenerative furnaces, but fabric corrosion requires careful temperature control."
- CLAIM: AP-42 says reverberatory lead smelting emissions are generally controlled with settling and cooling chambers followed by a baghouse, at efficiencies generally above 99 percent.
  QUOTE [D-11-ap42-12-11-secondary-lead p.9]: "Emissions are generally controlled with settling and cooling chambers, followed by a baghouse. Control efficiencies generally exceed 99 percent."
- CLAIM: AP-42 says that because reverberatory-furnace particles are small, baghouses are used more often than scrubbers for particulate control.
  QUOTE [D-11-ap42-12-11-secondary-lead p.9]: "because of the small particles emitted from reverberatory furnaces, baghouses are more often used than scrubbers for particulate control"
- CLAIM: AP-42 Table 12.11-5 lists 99.8 % for settling chamber plus dry cyclone plus fabric filter on a reverberatory furnace and 99.3 % for a venturi scrubber plus demister on a blast furnace.
  QUOTE [D-11-ap42-12-11-secondary-lead p.10]: "cyclone plus fabric filterc Reverberatory 99.8 Venturi scrubber plus demisterd Blast 99.3"
- CLAIM: EPA's 2012 lead RACM guide reports that almost all secondary lead smelters use fabric filters on stack PM including lead.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.24]: "almost all (if not all) secondary lead smelters use fabric filters to control uncontrolled PM (including lead) emissions from stacks"
- CLAIM: The RACM guide's cost table gives low/high control efficiencies of 99/99.5 for fabric filters and for a wire-plate WESP and 95/98 for a dry wire-plate ESP.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.25]: "Dry Electrostatic Precipitator – Wire Plate Type 400 95/98 Fabric Filter – Reverse-Air Cleaned Type 500 99/99.5 Fabric Filter (Mech. Shaker Type) 450 99/99.5 WESP – Wire Plate Type 800 99/99.5"
- CLAIM: The RACM guide cites the 1997 secondary lead NESHAP limit of 2.0 mg/dscm for lead compounds from each furnace configuration.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.25]: "The 1997 NESHAP provides an emissions limit for lead compounds of 2.0 milligrams per dry standard cubic meter (mg/dscm) from each such furnace configuration."
- CLAIM: The IFC ceramic guideline calls baghouse filters especially important where dust contains significant levels of metals.
  QUOTE [D-30-ifc-ehs-ceramic-tile-sanitaryware-2007 p.2]: "especially important if dust contains significant levels of metals"
- CLAIM: The same IFC footnote says corrosion control requires maintaining appropriate temperatures and cites collection efficiencies of up to 95 percent.
  QUOTE [D-30-ifc-ehs-ceramic-tile-sanitaryware-2007 p.2]: "Corrosion control necessitates the maintenance of appropriate temperatures. These filters enable collection efficiencies of up to 95 percent."
- CLAIM: The IFC glass guideline says baghouses suit lower waste-gas volumes, typically up to 20,000 - 30,000 Nm3/h.
  QUOTE [D-31-ifc-ehs-glass-2007 p.3]: "Baghouses are used for lower waste gas volume, typically up to 20,000 - 30,000 Nm3/h of flue gases"
- CLAIM: The IFC glass guideline gives bag filter collection efficiency of 95 to 99 percent.
  QUOTE [D-31-ifc-ehs-glass-2007 p.3]: "systems are also highly efficient with a collection efficiency of 95 to 99 percent"
- CLAIM: The IFC glass guideline says bag-filter temperature must be controlled to avoid acid-condensation corrosion at low temperature and thermal destruction at high temperature.
  QUOTE [D-31-ifc-ehs-glass-2007 p.3]: "This control is needed to prevent corrosion due to acid condensation generated by low temperature and to ensure that the filter integrity is not compromised through thermal destruction caused by excessively high temperature."

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: The 2026 CER BREF final draft lists removal of particulate-bound metals as an achieved benefit of fabric filters.
  QUOTE [D-37-cer-bref-final-draft-2026 p.588]: "Removal of particulate-bound metals."
- CLAIM: The final draft notes that Nomex and PTFE bag fabrics are PFAS-based and under REACH review, which may limit future availability.
  QUOTE [D-37-cer-bref-final-draft-2026 p.589]: "These PFAS-based fabrics are currently under review in the REACH framework, possibly limiting their future availability."
- CLAIM: The final draft says cartridge filters generally run at lower filtering velocities and inlet dust concentrations than bag filters to avoid pleat clogging.
  QUOTE [D-37-cer-bref-final-draft-2026 p.590]: "Cartridge filters are generally operated with lower filtering velocities and lower inlet dust concentrations than bag filters to avoid pleat clogging"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Bag (fabric) filters

- CLAIM: Bag filters are expected to reach 95 – 99 % collection efficiency, with particulate emissions of 0.5 to 5 mg/Nm3 achievable.
  QUOTE [D-02-glass-bref-2013 p.227]: "Bag filters are highly efficient dust collection devices and a collection efficiency of 95 – 99 % would be expected. [...] Particulate emissions of between 0.5 and 5 mg/Nm3 can be achieved and levels below 5 mg/Nm3 could be expected in many applications."
- CLAIM: Filtration velocities generally lie in the range 0.01 to 0.06 m/s.
  QUOTE [D-02-glass-bref-2013 p.226]: "Filtration velocities generally lie in the range of 0.01 to 0.06 m/s according to the application, the filter type and the cloth."
- CLAIM: Conventional filter fabrics have a maximum operating temperature between 130 and 220 °C, so glass waste gas at 450 to 800 °C must be cooled by dilution, quenching or a heat exchanger before the filter.
  QUOTE [D-02-glass-bref-2013 p.228]: "Conventional filter fabrics usually have a maximum operating temperature of between 130 and 220 °C and in general, the higher the operating temperature, the higher the cost. In most glass processes, the waste gas temperature is between 450 and 800 °C. Therefore, the gas must be cooled before the filter by dilution, quenching or by a heat exchanger."
- CLAIM: The gas at a bag filter must stay above the dew point of condensables (e.g. H2SO4 or water) and below the fabric limit; condensation causes bag blinding and/or chemical attack.
  QUOTE [D-02-glass-bref-2013 p.228]: "The gas must be maintained above the dew point of any condensable species present (e.g. H2SO4 or water) and below the upper temperature limit of the filter medium. If the temperature is too low condensation occurs, which can cause bag blinding and/or chemical attack of the fabric material."
- CLAIM: Very low dust levels are said to matter when the dust contains a significant amount of metals.
  QUOTE [D-02-glass-bref-2013 p.227]: "The necessity of achieving such low levels can be important if dust released from the process contains a significant amount of metals (approaching or exceeding typical emission limit values)."
- CLAIM: Boron removal may be more efficient with a bag filter because it can be operated at relatively low temperatures.
  QUOTE [D-02-glass-bref-2013 p.227]: "The removal of boron compounds from the waste gases may be more efficient with the use of a bag filter which can be operated at relatively low temperatures (see Section 4.4.1)."
- CLAIM: For volatile metals such as selenium and arsenic, the lower operating temperatures of bag filters are stated to promote good capture.
  QUOTE [D-02-glass-bref-2013 p.233]: "When metals are associated with the dust emissions, bag filters can be a good solution. For volatile metals such as selenium and arsenic, the lower operating temperatures of bag filters promote good capture of the metals."
- CLAIM: Dry scrubbing can be more efficient with bag filters than ESPs because further absorption takes place on the filter cake.
  QUOTE [D-02-glass-bref-2013 p.227]: "the efficiency of dry scrubbing can be higher with bag filters than ESPs, because further absorption can take place on the filter cake, which is on the bags"
- CLAIM: A scrubbing stage upstream of the bag filter is considered necessary for acidic flue gases to prevent acid condensation damage, and for boron-containing gases it helps precipitate volatile boron species.
  QUOTE [D-02-glass-bref-2013 p.228]: "If the flue-gases are likely to contain acidic species (in particular oil-fired furnaces), then it is considered necessary to install a scrubbing stage upstream of the filter, to prevent acid condensation which would damage certain bag materials and the filter housing. For flue-gases containing boron, the scrubbing stage helps precipitate volatile boron species and may make the dust easier to collect without blockages."
- CLAIM: A scrubbing stage is said to favour absorption and condensation of volatile species such as boron and selenium compounds.
  QUOTE [D-02-glass-bref-2013 p.230]: "the use of a scrubbing stage favours the absorption and condensation of volatile species, e.g. boron and selenium compounds."
- CLAIM: The BREF's list of bag filter advantages includes effective capture of metals and improved removal of acid gaseous species, e.g. hydrogen fluoride, selenium and boron compounds.
  QUOTE [D-02-glass-bref-2013 p.229]: "Effective capture of metals [...] In general, improved removal efficiency of acid gaseous species, e.g. hydrogen fluoride, selenium and boron compounds"
- CLAIM: Listed bag filter disadvantages include that gas cooling is often required and dew point problems that blind the fabric.
  QUOTE [D-02-glass-bref-2013 p.229]: "Gas cooling often required [...] Dew point problems leading to the blinding of fabric filters and filter housing"
- CLAIM: The high pressure drop of a fabric filter can make the sensitive furnace pressure control of fossil-fuel-fired furnaces more difficult.
  QUOTE [D-02-glass-bref-2013 p.229]: "most fossil fuel-fired furnaces require sensitive pressure control, and the presence of a fabric filter with a high pressure drop could make this more difficult."
- CLAIM: Bag filters are widely used with electric furnaces, stone wool cupolas, frit furnaces and HTIW furnaces, and have been chosen for many smaller fossil-fuel-fired furnaces together with scrubbing systems.
  QUOTE [D-02-glass-bref-2013 p.230]: "The technique is widely used in conjunction with electric furnaces, stone wool cupolas, frit furnaces and furnaces for high temperature insulation wools (HTIW) and to a lesser extent for container glass furnaces. In many smaller fossil fuel-fired furnaces, bag filters have been chosen as the technique to operate with scrubbing systems which are installed to reduce acid gas emissions."
- CLAIM: Two special (borosilicate) glass installations with bag filters and Ca(OH)2 sorbent (3 kg/h and 15 kg/h) had furnace capacities of 86 t/day and 50 t/day and gas temperatures before the filter of 80 °C and 105 °C.
  QUOTE [D-02-glass-bref-2013 p.233]: "Table 4.10: Examples of actual costs of bag filters applied to the special glass sector in two installations [...] Furnace capacity 86 t/day 50 t/day [...] Type of glass Borosilicate, white Borosilicate [...] Temperature before filter 80 °C 105 °C Type of sorbent Ca(OH)2 Ca(OH)2 Amount of sorbent 3 kg/h 15 kg/h"
- CLAIM: For those two special glass bag-filter installations the investment costs were EUR 440 000 and EUR 1.5 million, and one listed set of clean-gas values was dust 1.2, SOX 0.7, HCl 5.1 and HF 0.3 mg/Nm3.
  QUOTE [D-02-glass-bref-2013 p.233]: "Investment costs (3) EUR 440 000 EUR 1.5 million [...] mg/Nm3, dry gas Dust: 1.2 (4) SOX: 0.7 HCl: 5.1 HF: 0.3"
- CLAIM: An example of cold-top electric furnaces for crystal and lead crystal glass (one of 27 t/d) with a bag filter for each furnace reported particulate matter of 2.8 mg/Nm3 and lead of <0.01 mg/Nm3 gaseous and 0.04 mg/Nm3 particulate.
  QUOTE [D-02-glass-bref-2013 p.198]: "Type of furnace Cold top electric furnace Cold top electric furnace [...] Capacity 27 t/d [...] Particulate matter (4) 2.8 mg/Nm3 [...] Pb (5) Gaseous <0.01 mg/Nm3 (below detection limit) Particulate 0.04 mg/Nm3 [...] (3) Abatement measures/techniques applied: bag filter for each furnace; the fumes from hot-end glass processing (volatilisation of lead) are extracted."
- CLAIM: With electric furnaces for lead crystal or opal glass, the doghouse (batch charging) area is often extracted to a bag filter or, in fewer cases, to a wet scrubbing system.
  QUOTE [D-02-glass-bref-2013 p.159]: "When electric furnaces are used, for instance for the production of lead crystal glass or opal glass, the doghouse area is often equipped with an extraction system to convey the emissions to a bag filter or, in fewer cases, to a wet scrubbing system."
- CLAIM: Dry cutting and grinding of lead crystal extracted to a bag filter is expected to give dust of 1 – 5 mg/Nm3 and Pb below 1 – 1.5 mg/Nm3.
  QUOTE [D-02-glass-bref-2013 p.307]: "the dust can be extracted and passed through an efficient bag filter system to give dust emissions in the range of 1 – 5 mg/Nm3. In the case of cutting and grinding operations carried out on lead crystal glass, emissions of Pb, after treatment (e.g. bag filter), are expected to be below 1 – 1.5 mg/Nm3."

#### US EPA rule record (D-04 to D-06, D-22 to D-27): ESP and fabric filters on glass furnaces charging metal HAP, and baghouses on metal-fume furnaces (2007 area-source notices)

- CLAIM: EPA found ESPs to be by far the most common device for PM or metal HAP control on glass furnaces.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53845]: "Electrostatic precipitators are by far the most commonly used device for controlling emissions of PM or metal HAP from glass furnaces."
- CLAIM: Among pressed-and-blown glass furnaces using metal HAP, about 38 percent had ESPs and 24 percent had fabric filters.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53845]: "furnaces in the pressed and blown glass sector that produce glass using metal HAP, approximately 38 percent are controlled with ESPs and 24 percent are controlled with fabric filters."
- CLAIM: Nineteen PM tests on ESP-controlled glass furnaces gave 0.032 to 0.25 lb PM per ton of glass, averaging 0.11 lb/ton.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53845]: "The resulting data set includes the results from 19 tests of PM emissions on ESP-controlled furnaces. The emission factors developed from the data ranged from 0.032 to 0.25 lb PM/ton of glass produced, and the average emission factor was determined to be 0.11 lb PM/ton of glass produced."
- CLAIM: Fifteen tests on controlled furnaces charged with metal HAP gave 0.0001 to 0.023 lb metal HAP per ton, averaging 0.008 lb/ton.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53845]: "The resulting data set included the results from 15 emission tests. The emission factors developed from the data ranged from 0.0001 to 0.023 lb metal HAP/ton and averaged 0.008 lb metal HAP/ton."
- CLAIM: The final glass area-source limit is 0.1 g/kg PM or 0.01 g/kg metal HAP per unit of glass produced.
  QUOTE [D-24-fr-2007-area-source-final FR p.73184]: "emission limit of 0.1 gram per kilogram (g/kg) (0.2 pound per ton (lb/ton)) of glass produced or an equivalent metal HAP emission limit of 0.01 g/kg (0.02 lb/ton) of glass produced."
- CLAIM: EPA determined GACT for glass furnaces to be the level of control achieved by an ESP.
  QUOTE [D-24-fr-2007-area-source-final FR p.73189]: "we determined GACT to be the level of control achieved by an ESP"
- CLAIM: EPA's stated basis for using PM as the surrogate is that the glass metal HAP are in particulate rather than gaseous form.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53845]: "the metals are contained within the PM--they are in the particulate form as opposed to the gaseous form"
- CLAIM: Fabric filter inlet temperature must be monitored on glass furnaces so the gas does not exceed the bags' maximum allowable temperature.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53846]: "it is important to ensure that the exhaust gas temperature does not exceed the maximum allowable temperature for the filter bags"
- CLAIM: EPA estimated $800,000 capital to install a control device on a typical container glass furnace.
  QUOTE [D-24-fr-2007-area-source-final FR p.73189]: "the capital costs for installing a control device on a typical container furnace to be $800,000"
- CLAIM: A commenter with a small fabric-filter-equipped glass furnace said 99.91 percent control would be needed to meet the proposed limit.
  QUOTE [D-24-fr-2007-area-source-final FR p.73190]: "The commenter stated that a control efficiency of 99.91 percent would be needed for the furnace to meet the proposed limit."
- CLAIM: Periodic (pot) glass furnaces were excluded from the glass area-source rule.
  QUOTE [D-24-fr-2007-area-source-final FR p.73186]: "periodic or pot furnaces are not subject to the final Glass Manufacturing Area Source NESHAP"
- CLAIM: Baghouses on secondary nonferrous furnace and zinc operations were all reported to exceed 99 percent collection efficiency in normal operation.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53847]: "controlled by fabric filters or baghouses, and the collection efficiency of these fabric filters or baghouses during normal operations all exceed 99 percent."
- CLAIM: The best-performing secondary nonferrous facilities reported baghouse PM collection efficiency of at least 99.5 percent.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53848]: "performed at a PM collection efficiency of at least 99.5 percent"
- CLAIM: In some brass and bronze ingot processes, exhaust is cooled in a quench chamber ahead of the baghouse to protect the bags.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53847]: "exhaust gases are drawn through a quench chamber to cool the gases prior to entering the baghouses to prevent the gases from damaging or destroying the bag filters"
- CLAIM: In zinc oxide production, zinc vaporized at 982 to 1249 °C is oxidized and cooled with excess air and the resulting oxide dust is collected in a fabric filter as product.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53847]: "Distillation involves vaporization of zinc at temperatures from 982 to 1249 [deg]C (1800 to 2280 [deg]F). The zinc vapor discharges directly into an air stream leading to a refractory-lined combustion chamber. Excess air completes the oxidation and cools the zinc oxide dust which is then collected in a fabric filter as the final product."

## 1.3 Dry sorbent injection with a filter ("dry flue-gas cleaning", DIFF, DLS/FF, semi-dry / conditioned dry sorption)

#### Ceramic sector and general design sources

- CLAIM: In dry flue-gas cleaning the BREF describes blowing dry adsorbent into the flue gas, with the duct between kiln and filter serving as reactor zone if it has a certain minimum length for contact time.
  QUOTE [D-01-ceramic-bref-2007 p.196]: "which can be the flue-gas duct between the kiln and the filter with a certain minimum length, to ensure the necessary contact time"
- CLAIM: The BREF says a bag filter is mainly used behind the reactor because it gives good contact between adsorbent and gaseous contaminants.
  QUOTE [D-01-ceramic-bref-2007 p.196]: "A bag filter is mainly used for this purpose because it generates good contact between the adsorbent and the gaseous contaminants."
- CLAIM: The BREF says ESPs used in place of bag filters can operate at well over 400 ºC, so no cooling of the flue-gases is necessary.
  QUOTE [D-01-ceramic-bref-2007 p.197]: "They offer the advantage of operating at higher gas temperatures (well over 400 ºC) so no cooling of the flue-gases is necessary"
- CLAIM: The BREF adds that adsorbent/pollutant contact is not as good with an ESP as with a bag filter.
  QUOTE [D-01-ceramic-bref-2007 p.197]: "On the other hand, the contact between adsorbent and pollutant is not as good as if a bag filter is used."
- CLAIM: The BREF describes semi-dry (conditioned dry) cleaning, where slightly wetting the adsorbent raises reactivity and cuts adsorbent use and residue, with the disadvantages of likely corrosion problems and more complex operating controls.
  QUOTE [D-01-ceramic-bref-2007 p.197]: "The adsorbent is ‘conditioned’ by wetting it slightly with water, which increases the reactivity and so the cleaning efficiency is higher. Also, the consumption of adsorbents is lower and the amount of residues is smaller. The disadvantages of this technique are the likelihood of corrosion problems due to higher humidity of the flue-gases and more complex operating controls"
- CLAIM: The BREF lists Ca(OH)2, CaO and NaHCO3 as usable adsorbents, with NaHCO3 most suitable for SO2.
  QUOTE [D-01-ceramic-bref-2007 p.197]: "Calcium hydroxide (Ca(OH)2), calcium oxide (CaO) or, more recently, sodium bicarbonate (NaHCO3), which is most suitable for the removal of SO2, are among the adsorbents which can be used."
- CLAIM: The BREF warns sodium bicarbonate reaction products are water-soluble salts (sodium sulphate and sodium fluoride) that cannot easily be landfilled.
  QUOTE [D-01-ceramic-bref-2007 p.197]: "sodium bicarbonate consist of water-soluble salts (sodium sulphate and sodium fluoride) and as a result cannot easily be disposed of by landfill"
- CLAIM: With Ca(OH)2 and a bag filter the BREF reports fluoride below 5 mg/m3 and dust of 2 – 20 mg/m3 in treated gas, with efficiencies of 90 up to 99 % for particulates, 92 up to 95 % for fluoride, 10 up to 80 % for SO2, up to 90 % for SO3 and up to 85 % for HCl.
  QUOTE [D-01-ceramic-bref-2007 p.198]: "A dry flue-gas cleaning system with a bag filter allows the achievement of fluoride concentrations in the treated flue-gas of less than 5 mg/m3 and suspended dust concentrations in the range of 2 – 20 mg/m3. The cleaning efficiency of these systems varies from 90 up to 99 % for the retention of suspended particulates, 92 up to 95 % for fluoride retention, 10 up to 80 % for SO2, up to 90 % for SO3 as well as up to 85 % for HCl, if calcium hydroxide is used as the adsorbent"
- CLAIM: With sodium bicarbonate and a bag filter the BREF reports about 99 % for particulates, more than 95 % for fluoride, 98 to 99 % for SO2 and SO3 and 89 % for HCl.
  QUOTE [D-01-ceramic-bref-2007 p.198]: "Additionally to an approximate cleaning efficiency of 99 % for suspended particulates, more than 95 % for fluoride retention, 98 to 99 % for SO2 and SO3 as well as 89 % for HCl, can be achieved, if sodium bicarbonate is used as the adsorbent in a dry flue-gas cleaning system with a bag filter"
- CLAIM: The BREF says bag-filter systems have problems at very high temperatures (filter may burn) and near the dew point (filter clogs).
  QUOTE [D-01-ceramic-bref-2007 p.198]: "problems can occur at very high temperatures, where the filter could start burning, and at very low temperatures close to the dew point, the filter is easily clogged"
- CLAIM: The BREF says dry cleaning with a filter can in principle be applied to kiln flue-gases in all ceramic sectors.
  QUOTE [D-01-ceramic-bref-2007 p.198]: "Dry flue-gas cleaning systems with a filter can, in principle, be applied to clean kiln flue-gases in all ceramic sectors"
- CLAIM: The BREF notes the greater need for maintenance and problems with filter-bag durability as disadvantages of the bag-filter system.
  QUOTE [D-01-ceramic-bref-2007 p.198]: "regarding the greater need for maintenance and problems with the durability of the filter bags (in the case of a system with a bag filter) have to be taken into account"
- CLAIM: The BREF lists as cross-media effects large amounts of waste from adsorbent consumption and difficult recycling because calcium harms the rheology of ceramic slips.
  QUOTE [D-01-ceramic-bref-2007 p.197]: "the consumption of adsorbents causes large amounts of waste [...] the recycling of waste can be problematic, due to the negative effects of calcium on the rheology of ceramic slips"
- CLAIM: BREF Table 4.5 lists excess adsorbent dosing (actual/stoichiometric) of 2.5 for the three cascade-adsorber columns, then 1.35 – 2.00 and 1.01 – 2.00; attributing these two to dry cleaning with a filter (Ca(OH)2) and to wet cleaning respectively is inferred from position in the flattened table.
  QUOTE [D-01-ceramic-bref-2007 p.206]: "adsorbent A 2.5 2.5 2.5 1.35 –  2.00  1.01 – 2.00"
- CLAIM: BREF Table 4.5 lists HCl efficiencies across its seven technique columns (three cascade adsorbers, Ca(OH)2 filter, NaHCO3 filter, wet lime, wet caustic) as 50 %, > 50 %, 50 %, 10 up to 85 %, 89 %, 50 up to 95 % and 90 – 98 %.
  QUOTE [D-01-ceramic-bref-2007 p.206]: "HCl 50 % > 50 % 50 % 10 up to 85 % 89 % 50 up to 95 % 90 – 98 %"
- CLAIM: BREF Table 4.6 example 1 (dry flue-gas cleaning with filter, Ca(OH)2) shows HF reduction up to 96 % but HCl 0 % and SOx only up to 7 %; examples 2 to 4 are cascade-type bed adsorbers with CaCO3.
  QUOTE [D-01-ceramic-bref-2007 p.207]: "Example 1 2 3 4 Technique Dry flue-gas cleaning with filter Cascade-type bed adsorber Cascade-type bed adsorber Cascade-type bed adsorber [...] Adsorbent Ca(OH)2 CaCO3 CaCO3 CaCO3 HF up to 96 % up to 96 % up to 92 % up to 83 % SOx up to 7 % up to 8 % up to 20 % up to 24 % HCl 0 % up to 18 % up to 57 % up to 22 %"
- CLAIM: The BREF states end-of-pipe techniques mainly affect HF reduction.
  QUOTE [D-01-ceramic-bref-2007 p.206]: "End-of pipe techniques mainly have an effect on the HF reduction."
- CLAIM: BREF Table 4.7 gives a rough investment guideline of EUR 80000 – 1000000 and maintenance of about EUR 4000/yr for dry sorption with bag filter (fly stream system) on flowrates of 2500 to 140000 Am3/h.
  QUOTE [D-01-ceramic-bref-2007 p.209]: "2500 to 140000 (no lower or upper limit) 80000 – 1000000 ~4000"
- CLAIM: The BREF notes for Table 4.7 that investment per Am3 falls as flow increases, non-linearly.
  QUOTE [D-01-ceramic-bref-2007 p.209]: "In between the increase is not linear, normally the more Am3/h are treated, and the cheaper the investment per Am3 is."
- CLAIM: The IFC glass guideline says that with dry absorption using NaHCO3 or Ca(OH)2, bag filters are generally more effective than ESPs because of large contact surface and long solid-gas contact time.
  QUOTE [D-31-ifc-ehs-glass-2007 p.4]: "bag filters are generally more effective than ESP, because they have a large contact surface and long solid-gas contact time"
- CLAIM: The IFC glass guideline says gaseous metal emissions (selenium is its example) are contained by dry and semi-dry scrubbers combined with dust abatement.
  QUOTE [D-31-ifc-ehs-glass-2007 p.5]: "Gaseous metal emissions (e.g. if selenium is used) are contained through the installation of dry and semidry scrubbers in combination with dust abatement techniques."
- CLAIM: A 2024 trade-press report on a German clinker brick plant describes an entrained-flow Ca(OH)2 bag-filter ("hose filter") system where dry lime hydrate alone captures sulphur up to 1200 mg/m³.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Performance and description of the new system"]: "only lime hydrate (Ca(OH)2) is dosed in a dry state using a frequency-controlled dosing screw. This allows sulphur emissions of up to 1200 mg/m³ to be captured."
- CLAIM: At that plant up to 80 per cent of the sorbent is recirculated and the recirculated material is conditioned with injected water in a mixing drum to raise reactivity.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Performance and description of the new system"]: "up to 80 per cent of the sorbent is saturated by recycling the treated material in a circuit. Secondly, the reactivity of the sorbent is increased by conditioning."
- CLAIM: The supplier states that a minimum speed of more than 20 m/s is needed for stable operation so that the sorbent is carried along in the airflow.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Performance and description of the new system"]: "A minimum speed of more than 20 m/s must be achieved for stable operation so that the material is carried along in the airflow."
- CLAIM: Each kiln at that plant consumes approx. 2.5 tonnes of sorbent per day (910 tonnes per year).
  QUOTE [D-36-zi-hellmich-roeben-2024 "Performance and description of the new system"]: "Each oven now consumes approx. 2.5 tonnes of sorbent per day or 910 tonnes per year"
- CLAIM: The two systems cost approx. €5 million in total.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Costs"]: "The costs for both systems totalled approx. €5 million."
- CLAIM: The supplier said the previously used fluorine cascade technology cost only around a third as much.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Costs"]: "the costs of the previously used fluorine cascade technology were only around a third"
- CLAIM: The plant's managing director said the bag-filter system needs more effort, electricity and water than the earlier fluorine cascades.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Performance and description of the new system"]: "It was easier with the earlier fluorine cascades. The sorbent simply trickled through, we just had to make sure that the storage tanks were full."

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: For dry scrubbing with a filter the 2026 final draft gives Ca(OH)2 for temperatures up to 180 °C.
  QUOTE [D-37-cer-bref-final-draft-2026 p.616]: "water to form Ca(OH)2 prior to its use) for temperatures up to 180 °C"
- CLAIM: The final draft gives NaHCO3 for temperatures up to 250 °C.
  QUOTE [D-37-cer-bref-final-draft-2026 p.616]: "Sodium bicarbonate (NaHCO3) for temperatures up to 250 °C and as a more suitable option for the removal of SO2 with a lower dosing close to stoichiometry"
- CLAIM: At stoichiometry 1 the final draft gives 1.85 kg Ca(OH)2 per kg HF and 1.01 kg per kg HCl (the doubled "kg" is in the source).
  QUOTE [D-37-cer-bref-final-draft-2026 p.616]: "1.01 kg Ca(OH)2 would be necessary to neutralise 1kg HCl; • 1.85 kg kg Ca(OH)2 would be necessary to neutralise 1kg HF."
- CLAIM: At stoichiometry 1 the final draft gives 4.2 kg NaHCO3 per kg HF.
  QUOTE [D-37-cer-bref-final-draft-2026 p.616]: "4.2 kg NaHCO3 would be necessary to neutralise 1kg HF"
- CLAIM: The final draft says recent data show sodium bicarbonate might not be sufficient where high HF removal is required.
  QUOTE [D-37-cer-bref-final-draft-2026 p.616]: "However, recent data show that Sodium bicarbonate might not be sufficient in cases of high HF-removal requirment"
- CLAIM: The final draft adds that HF removal with bicarbonate is limited when SO2 or HCl concentrations are high.
  QUOTE [D-37-cer-bref-final-draft-2026 p.617]: "However, HF removal is limited in cases with high SO2 or HCl"
- CLAIM: Plant-reported removal efficiencies for dry scrubbing with hydrated lime in the final draft are 93 % for HF and 84 % for SOX at one plant, and 98 % (ESP) and 97 % (fabric filter) for dust at two others.
  QUOTE [D-37-cer-bref-final-draft-2026 p.617]: "FR_222 93 % Hydrated lime Ca(OH)2 Not reported SOX FR_222 84 % Hydrated lime Ca(OH)2 Not reported Dust DK_114 98 % Hydrated lime Ca(OH)2 ESP IT_270 97 % Hydrated lime Ca(OH)2 Fabric filter"
- CLAIM: Final-draft Table 4-11 gives excess sorbent dosing of 1.35 – 3 for Ca(OH)2 and 1.1 for NaHCO3 and a pressure drop of 15 – 20 mbar.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "1.35 – 3 1.1 Pressure drop (mbar) 15 – 20"
- CLAIM: The same table gives electricity consumption of 54 – 72 kWh per 1 000 Nm3/h.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "Electricity consumptionb (2) (kWh per 1 000 Nm3/h) 54 – 72"
- CLAIM: The final draft describes conditioned dry sorption as allowing part of the residue to be re-injected.
  QUOTE [D-37-cer-bref-final-draft-2026 p.616]: "This methods also enables to re-inject a part of the residue to boost the stoichiometrical ratio of the used reagent."
- CLAIM: The final draft gives investment of EUR 12 000-30 000 per 1 000 Nm³/h for dry scrubbing with Ca(OH)2.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "with Ca(OH)2 as sorbent: EUR 12 000-30 000 per 1 000 Nm³/h"
- CLAIM: With NaHCO3 the investment range is EUR 25 000-35 000 per 1 000 Nm³/h.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "with NaHCO3 as sorbent: EUR 25 000-35 000 per 1 000 Nm³/h"
- CLAIM: Supplier capital-cost examples for a dry scrubber with fabric filter are EUR 724 000 (average of lowest, at 20 000 Nm3/h) and EUR 2 166 813 (average of maximum, at 100 000 Nm3/h).
  QUOTE [D-37-cer-bref-final-draft-2026 p.619]: "Flow rate (Nm3/h) 20 000 100 000 Dry scrubber with fabric filter (EUR) 724 000 2 166 813"
- CLAIM: The final draft says filter bags need replacing about every 3 years.
  QUOTE [D-37-cer-bref-final-draft-2026 p.619]: "Filter bags need to be replaced regularly (about every 3 years)."
- CLAIM: The final draft says spent-sorbent disposal from dry scrubbing may cost up to EUR 100-200/tonne.
  QUOTE [D-37-cer-bref-final-draft-2026 p.619]: "Depending on the type of sorbent used, the cost of disposal may be up to EUR 100-200/tonne."
- CLAIM: In the final-draft data collection 28 plants reported 55 emission points using dry scrubbing with a filter.
  QUOTE [D-37-cer-bref-final-draft-2026 p.619]: "A total of 28 plants in the data collection reported 55 emission points using dry scrubbing with a filter."
- CLAIM: A fabric filter was reported at 37 of those emission points.
  QUOTE [D-37-cer-bref-final-draft-2026 p.619]: "fabric filter in 37 emission points"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Dry and semi-dry scrubbing (sorbent injection ahead of a filter)

- CLAIM: In dry/semi-dry scrubbing an absorbent is dispersed in the waste gas and the solid product is removed by an ESP or bag filter; the absorbents also remove HCl, HF and other volatile compounds such as selenium and boric acid.
  QUOTE [D-02-glass-bref-2013 p.286]: "This material reacts with the SOX species to form a solid, which has to be removed from the waste gas stream by an electrostatic precipitator or bag filter system. The absorbents chosen to remove SOX are also effective in removing other acidic gases, particularly halides (HCl and HF), but also other volatile compounds such as selenium, boric acid, etc."
- CLAIM: The dry process uses a dry powder, usually Ca(OH)2, NaHCO3 or sodium carbonate; the semi-dry process adds Na2CO3, CaO or Ca(OH)2 as suspension or solution, and the water evaporation cools the gas.
  QUOTE [D-02-glass-bref-2013 p.286]: "In the dry process, the absorbent is a dry powder (usually Ca(OH)2, NaHCO3,or Na2(CO)3) to which air can be added to assist dispersion. In the semi-dry process, the absorbent (usually Na2CO3, CaO or Ca(OH)2) is added as a suspension or solution and water evaporation cools the gas stream."
- CLAIM: The techniques are stated to be substantially more efficient when a reaction tower or reaction chamber is used rather than direct duct injection.
  QUOTE [D-02-glass-bref-2013 p.286]: "In some applications, the absorbent is injected directly into the waste gas ducting, but the techniques are substantially more efficient if a reaction tower (dry process) or reaction chamber (semi-dry process) are used."
- CLAIM: For dry absorption with hydrated lime the ideal temperature is close to the dew point (below 180 °C) or around 400 °C; 180 – 350 °C is not suitable for dry SO2 absorption.
  QUOTE [D-02-glass-bref-2013 p.286]: "The ideal temperature should be as close as possible to the dew point of the flue-gas (below 180 °C) or much higher (around 400 °C). The temperature range of 180 – 350 °C is not suitable for dry SO2 absorption by hydrated lime."
- CLAIM: With bag filters the gas temperature has to be reduced to below 200 °C, by heat exchanger, cooling air, or (semi-dry) water evaporation.
  QUOTE [D-02-glass-bref-2013 p.287]: "Where bag filter systems are used, the temperature has to be reduced to below 200 °C. Cooling can be achieved by a heat exchanger, or cooling air, and is also assisted in the semi-dry process by the evaporation of water."
- CLAIM: Reagents are normally injected as fine powder with specific surface area up to 40 m2/g.
  QUOTE [D-02-glass-bref-2013 p.287]: "Reagents are normally injected as fine powder with a specific surface area of up to 40 m2/g."
- CLAIM: Indicative dry absorption efficiencies with Ca(OH)2, in temperature columns ~ 400 °C, 200 – 280 °C and 130 – 240 °C (headed "ESP" and "Bag filter"; the extracted text does not show which heading the middle column belongs to), are: HF 95 % in all three; HCl 70 %, 35 %, 80 %; SeO2 90 %, 70 %, 90 %; SO2 50 %, 10 %, 10 %.
  QUOTE [D-02-glass-bref-2013 p.290]: "Table 4.27: Indicative dry absorption efficiencies with Ca(OH)2 ESP Bag filter Pollutant ~ 400 °C 200 – 280 °C 130 – 240 °C SO2 50 % 10 % 10 % SO3 80 % 90 % 95 % HCl 70 % 35 % 80 % HF 95 % 95 % 95 % SeO2 90 % 70 % 90 %"
- CLAIM: Dry scrubbing with Na2CO3 at 300 °C to 400 °C is indicatively much weaker on HF (10 – 40 %) than on HCl (50 – 75 %), with SeO2 at 30 – 60 %.
  QUOTE [D-02-glass-bref-2013 p.290]: "Experiences of the dry process with Na2CO3 as the absorbent are summarised in Table 4.29 for the temperature range 300 °C to 400 °C. [...] SO2 <50 % SO3 90 % HCl 50 – 75 % HF 10 – 40 % SeO2 30 – 60 %"
- CLAIM: Field measurement: Ca(OH)2 of 34 m2/g specific surface injected ahead of an ESP at 335 °C at a reagent/SO2 ratio of 1.7 removed 43 % SOX, 95 % HCl and 97 % HF.
  QUOTE [D-02-glass-bref-2013 p.291]: "Reagent Type of depollution system °C Reagent/SO2 SOX (%) HCl (%) HF (%) [...] Ca(OH)2 specific surface 34 m2/g ESP + dry scrubbing (2) 335 1.7 43 95 97"
- CLAIM: Field measurement: with hydrated lime at a reagent/SO2 ratio of 0.5 removal was 17 % SOX, <5 % HCl and 62 % HF (first row of the hydrated lime block, which by layout belongs to the 14 m2/g Ca(OH)2 with ESP + dry scrubbing at 335 °C); at a ratio of 2 it was 37 %, 95 % and 97 %.
  QUOTE [D-02-glass-bref-2013 p.291]: "Reagent Type of depollution system °C Reagent/SO2 SOX (%) HCl (%) HF (%) Hydrated lime 0.5 17 <5 62 0.65 22 56 70 Ca(OH)2 specific surface 14 m2/g ESP + dry scrubbing (2) 335 2 37 95 97"
- CLAIM: Field measurement: NaHCO3 ahead of a bag filter at 200 °C at a reagent/SO2 ratio of 0.5 removed 45 % SOX, 93 % HCl and 63 % HF.
  QUOTE [D-02-glass-bref-2013 p.291]: "Reagent Type of depollution system °C Reagent/SO2 SOX (%) HCl (%) HF (%) [...] NaHCO3 Bag filter + dry scrubbing (3) 200 0.5 45 93 63"
- CLAIM: Field measurement: NaHCO3 ahead of an ESP at 342 °C at a ratio of 2 removed 56 % SOX and 51 % HCl but only 17 % HF.
  QUOTE [D-02-glass-bref-2013 p.291]: "Reagent Type of depollution system °C Reagent/SO2 SOX (%) HCl (%) HF (%) [...] NaHCO3 ESP + dry scrubbing (2) 342 2 56 51 17"
- CLAIM: Semi-dry scrubbing with Na2CO3 solution and a bag filter is indicatively credited with SO2 90 – 95 %, HCl >90 %, HF >85 % and SeO2 >90 % abatement.
  QUOTE [D-02-glass-bref-2013 p.291]: "Table 4.31: Indicative SOX abatement rates for semi-dry scrubbing with Na2CO3 solution Pollutant SOX abatement rate SO2 90 – 95 % HCl >90 % HF >85 % SeO2 >90 %"
- CLAIM: The BREF says dry/semi-dry scrubbing removes selenium compounds and boric acid species (HBO2, H3BO3) but that very limited information exists on reduction levels.
  QUOTE [D-02-glass-bref-2013 p.287]: "These techniques are effective in removing certain other pollutants, e.g. selenium compounds and boron acidic species such as HBO2 and H3BO3, but very limited information is available on the reduction levels."
- CLAIM: One bronze flat glass furnace with NaHCO3 dry scrubbing achieved about 90 % selenium removal, from 30 mg/Nm3 inlet to 3 mg/Nm3 outlet (solid + gaseous); reaching 1 mg/Nm3 would need the reagent raised from 55 kg/h to 120 kg/h.
  QUOTE [D-02-glass-bref-2013 p.287]: "for a flat glass furnace producing bronze glass, equipped with a dry-scrubbing system operating with NaHCO3, the achieved removal efficiency is about 90 %, from the inlet value of 30 mg/Nm3 of selenium compounds to an outlet emission concentration of 3 mg/Nm3 (solid + gaseous). In order to achieve a lower level of selenium emissions (1 mg/Nm3) the quantity of alkaline reagent should be increased from 55 kg/h to [...] 120 kg/h with the consequent cross-media effect of waste generation"
- CLAIM: In boron-containing batches, boron compounds deposit on the dry alkaline reagent and deactivate it, so scrubbing efficiency may decrease considerably.
  QUOTE [D-02-glass-bref-2013 p.292]: "for batch formulations containing boron, the abatement rates reported above are particularly difficult to achieve due to the deposition of boron compounds that evaporate from the glass melt on the surface of the dry alkaline reagent, with consequent deactivation."
- CLAIM: Scrubbing systems consume around 12 – 20 kWh/tonne melted glass with bag filters and 8 – 11 kWh/tonne with ESPs.
  QUOTE [D-02-glass-bref-2013 p.288]: "The specific energy consumption is typically around 12 – 20 kWh/tonne melted glass with bag filters and 8 – 11 kWh/tonne melted glass for electrostatic precipitators."
- CLAIM: In continuous filament and frits production, removal of fluoride emissions has been an important motivation for installing dry/semi-dry scrubbing.
  QUOTE [D-02-glass-bref-2013 p.288]: "an important motivation for the installation of the techniques has been for the protection of dust abatement equipment or, in some cases (e.g. continuous filament, frits), for the removal of fluoride emissions."
- CLAIM: There are glass plants where net desulphurisation is near zero because dust is fully recycled, the real goal being removal of HCl, HF, metals and dust.
  QUOTE [D-02-glass-bref-2013 p.293]: "However, in these situations the main goal was not desulphurisation, but the removal of HCl, HF, metals and dust."
- CLAIM: Reducing metals (e.g. selenium) present mainly as gaseous compounds can itself be the driving force for dry/semi-dry scrubbing.
  QUOTE [D-02-glass-bref-2013 p.296]: "The need to reduce emissions of metals (e.g. selenium from flint glass or bronze flat glass) might be the driving force of some applications, when their prevailing presence in the flue-gas is in the form of gaseous compounds."
- CLAIM: With sodium carbonate there is a competing reaction between HCl/HF and SO2, so absorbent choice is a trade-off.
  QUOTE [D-02-glass-bref-2013 p.302]: "In particular, there is a competing reaction between HCl/HF and SO2 with sodium carbonate."
- CLAIM: The majority of opaque (fluoride-opacified) glass installations use dry scrubbing to treat HF emissions.
  QUOTE [D-02-glass-bref-2013 p.302]: "The addition of fluoride causes crystallisation in the glass giving the characteristic cloudy and opaque appearance. The majority of installations producing these products use dry scrubbing techniques to treat the HF emissions."
- CLAIM: The principles are the same regardless of installation size, but cost-effectiveness varies with scale and there is limited experience with semi-dry scrubbing for smaller processes.
  QUOTE [D-02-glass-bref-2013 p.295]: "The principles of these techniques are common regardless of the size of the installation. However, it should be recalled that the scale and therefore the actual cost, and possibly the cost effectiveness would vary significantly from application to application. In particular, there is limited experience with semi-dry scrubbing for smaller processes."
- CLAIM: The BAT conclusions describe the filtration technique for metals with the caveat that for extremely volatile metal compounds (e.g. selenium) removal efficiency may vary significantly with filtration temperature.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.10.5]: "Dust abatement systems (bag filter and electrostatic precipitator) can reduce both dust and metal emissions since the emissions to air of metals from glass melting processes are largely contained in particulate form. However, for some metals presenting extremely volatile compounds (e.g. selenium) the removal efficiency may vary significantly with the filtration temperature"
- CLAIM: The BAT conclusions state that gaseous metals can be substantially reduced by dry or semi-dry scrubbing with an alkaline reagent, the solid product being removed by a bag filter or ESP.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.10.5]: "Gaseous metals can be substantially reduced by the use of a dry or semi-dry scrubbing technique with an alkaline reagent. The alkaline reagent reacts with the gaseous species to form a solid which has to be removed by filtration (bag filter or electrostatic precipitator)"

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Dry lime injection fabric filter (DIFF)

- CLAIM: The rule defines a DIFF as continuous injection of hydrated lime or other sorbent into a duct or reaction chamber followed by a fabric filter.
  QUOTE [D-04-ecfr-63-KKKKK §63.8665 definitions]: "Dry lime injection fabric filter (DIFF) means an APCD that includes continuous injection of hydrated lime or other sorbent into a duct or reaction chamber followed by a fabric filter."
- CLAIM: EPA describes DIFF as used on tunnel kilns for HF, HCl, SO2 and PM; hydrated lime powder is injected into the kiln exhaust, mixed in a reaction chamber or duct, and ducted to a fabric filter.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "Dry lime injection fabric filters are used to control HF, HCl, SO2, and PM emissions from tunnel kilns. These systems inject hydrated lime (a dry lime powder) into the kiln exhaust. The lime and kiln exhaust mix in a reaction chamber or an exhaust duct and are ducted to a fabric filter."
- CLAIM: In a DIFF, acid gas removal occurs in the duct/reaction chamber and across the lime-caked filter bags, and the fabric filter then removes the lime and other PM.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "Acid gas removal takes place in the exhaust duct or reaction chamber and subsequent ductwork, and across the lime-caked fabric filter bags. The fabric filter then removes the lime and other PM from the exhaust stream prior to release to the atmosphere."
- CLAIM: The one available DIFF test on a brick kiln showed a total-fluoride control efficiency of 99.8 percent.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "For DIFF systems, one available test shows a TF control efficiency of 99.8 percent."
- CLAIM: Across DIFF-, DLS/FF- and WS-controlled brick kilns, individual tests showed HF or total fluoride control efficiencies from 95.9 to 99.9 percent.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "The individual emission tests show HF or total fluoride (TF) control efficiencies ranging from 95.9 percent to 99.9 percent."
- CLAIM: 95 percent HF control was the highest level DIFF and DLS/FF manufacturers had guaranteed for brick kilns (as of 2002).
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "95 percent is the highest control level that DIFF and DLS/FF manufacturers have guaranteed for BSCP kilns."
- CLAIM: EPA had no brick-industry HCl data for DIFF; DIFF data from the secondary aluminum industry indicated 90 percent HCl control.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "Data from DIFF that are used to control emissions from sources within the secondary aluminum industry indicate that the systems provide 90 percent control of HCl"
- CLAIM: Outlet PM from DIFF-, DLS/FF- and WS-controlled brick kilns ranged from 0.0017 to 0.060 kg/Mg of fired product in the 2002 data.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "indicate that production-based outlet PM emissions range from 0.0017 kg/Mg (0.0034 lb/ton) to 0.060 kg/Mg (0.12 lb/ton)"
- CLAIM: Lime stoichiometric ratios of 1.0 to 2.0 were reported for DIFF and DLS/FF on brick kilns.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26710]: "Stoichiometric ratios of 1.0 to 2.0 have been reported for the DIFF and DLS/FF in use in the brick manufacturing industry."
- CLAIM: EPA used an average stoichiometric ratio of 1.35 in its DIFF solid-waste analysis.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26710-26711]: "The average [...] stoichiometric ratio of 1.35 was used in this analysis."
- CLAIM: EPA's 2014 analysis found that the worst-performing kiln with a fabric-filter-based control still had lower PM than the average kiln without one.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75635]: "The worst performing kiln with a FF-based APCD performs better than the average kiln in the group without a FF-based APCD."
- CLAIM: By the 2015 final rule EPA had not received information explaining why some kilns without fabric-filter controls emitted PM as low as or lower than some with them.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65485]: "information was not received during the comment period sufficient to explain why some kilns without FF-based APCD emitted at levels as low as or lower than some kilns with FF-based APCD."
- CLAIM: EPA stated that DIFF and DLS/FF are proven for kilns with a given minimum airflow, but that retrofitting them to existing kilns is infeasible in many cases.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "The DIFF and DLS/FF systems are a proven control technology for kilns with a given minimum airflow rate. We do, however, believe that retrofitting existing kilns with DIFF or DLS/FF systems is not feasible in many cases."
- CLAIM: EPA agreed that DIFF, DLS/FF and WS had not been demonstrated on small kilns.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26701]: "We agree with the commenters that DIFF, DLS/FF, and WS control technologies have not been demonstrated on small kilns."
- CLAIM: EPA stated that airflow fluctuations in smaller kilns can significantly impair DIFF, DLS/FF or WS operation.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26701]: "Smaller kilns have smaller airflow rates than larger kilns and any fluctuations in airflow rates can have a significant impact on the ability of DIFF, DLS/FF, or WS to operate correctly."
- CLAIM: One reported DIFF retrofit of two kilns reduced kiln capacity from 13.5 to 12.2 cars per day because of the change in kiln airflow.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "At one facility that retrofitted two kilns with DIFF, the capacities of the two kilns decreased from 13.5 cars per day to 12.2 cars per day because of changes in the kiln airflow that resulted from the retrofit."
- CLAIM: Another reported retrofit DIFF rose from an estimated $1 million to over $2 million and was still not operating correctly more than 2 years later.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "the cost of the APCD, which was originally estimated at $1 million, is now over $2 million and the system is still not operating correctly more than 2 years later"
- CLAIM: Venting kiln exhaust through the control device at low temperature can put moisture in baghouse bags or solidify the lime in a DIFF.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75647]: "venting the kiln exhaust through the APCD at low temperatures can cause operational problems, including moisture in the bags of a baghouse or solidification of the lime in a DIFF."
- CLAIM: Surveyed brick plants bypass the control device below a low-temperature set point of 284 to 400 °F on startup and 150 to 300 °F on shutdown.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75647]: "this kiln exhaust temperature ranges from 284 to 400 [deg]F for startup and from 150 to 300 [deg]F for shutdown"
- CLAIM: In 2002 EPA estimated a DIFF's capital cost at about 6 percent of the cost of a typical new brick plant.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47904]: "The capital cost of a DIFF corresponds to about 6 percent of the cost of a typical new plant, including a new mill room and kiln"
- CLAIM: EPA's 2002 estimate for fitting DIFF and monitoring to 81 existing large tunnel kilns was $85 million capital and $36 million annualized.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47904]: "nationwide total capital costs to implement the rule as proposed are estimated at $85 million, with total annualized costs of $36 million. The capital costs include the purchase and installation of DIFF and monitoring equipment on 81 existing tunnel kilns"
- CLAIM: EPA stated in 2014 that a new brick tunnel kiln would likely need both a fabric filter and activated carbon injection to meet the new-source metals and mercury floors.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75638]: "A new kiln would likely need both a FF and ACI system for control of non-Hg HAP metals and Hg to meet the new source MACT floors."

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Dry lime scrubber / fabric filter (DLS/FF)

- CLAIM: The rule defines a DLS/FF as continuous injection of humidified hydrated lime or other sorbent into a reaction chamber followed by a fabric filter, typically with sorbent recirculation.
  QUOTE [D-04-ecfr-63-KKKKK §63.8665 definitions]: "Dry lime scrubber/fabric filter (DLS/FF) means an APCD that includes continuous injection of humidified hydrated lime or other sorbent into a reaction chamber followed by a fabric filter. These systems typically include recirculation of some of the sorbent."
- CLAIM: In a DLS/FF, fresh and recirculated hydrated lime are mixed with a small amount of water in a conditioning drum before injection into a reaction chamber.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "These systems mix fresh hydrated lime, re-circulated hydrated lime, and a small amount of water in a conditioning drum. The lime/water mixture then is injected into a reaction chamber where it mixes with the kiln exhaust."
- CLAIM: In a DLS/FF the hot kiln gas evaporates the water in the lime mixture, which cools the gas before the fabric filter.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "the hot exhaust gases from the kiln evaporate the water in the lime/water mixture, thereby cooling the exhaust gases before entering the fabric filter."
- CLAIM: A portion of the DLS/FF filter catch is returned to the conditioning drum with fresh lime and water.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "a percentage of the fabric filter catch is reintroduced into the conditioning drum along with fresh lime and water."
- CLAIM: Five HF tests on four DLS/FF-controlled brick kilns showed control efficiencies of 95.9, 96.9, 98.5, 99.7 and 99.9 percent.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "Five HF emission tests conducted on four DLS/FF-controlled kilns show control efficiencies of 95.9 percent, 96.9 percent, 98.5 percent, 99.7 percent, and 99.9 percent."
- CLAIM: Tests on two DLS/FF-controlled brick kilns showed HCl control efficiencies of 98.2 and 99.8 percent.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "Emission tests conducted on two DLS/FF-controlled kilns showed HCl control efficiencies of 98.2 percent and 99.8 percent."
- CLAIM: The only retrofit DLS/FF attempted in the U.S. as of 2003 was reported as problematic.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "A retrofit DLS/FF system, the only one that has been attempted in the U.S. to date, also was problematic."

## 1.4 Cascade-type packed-bed limestone adsorbers (US: dry limestone adsorber, DLA)

#### Ceramic sector and general design sources

- CLAIM: The BREF says baffles in the cascade adsorber chamber retard the downward velocity of the adsorbent and distribute the flue-gases, to give sufficient reaction time and contact area.
  QUOTE [D-01-ceramic-bref-2007 p.191]: "In order to achieve sufficient reaction time and contact area, baffles are provided in this chamber. These baffles retard the downward velocity of the adsorbent and ensure effective circulation and distribution of flue-gases in the unit."
- CLAIM: The BREF says these adsorbers take gas up to 500 ºC without prior cooling.
  QUOTE [D-01-ceramic-bref-2007 p.191]: "These adsorbers can deal with gases at temperatures of up to 500 ºC without prior cooling"
- CLAIM: The limestone is used as granules with a usual grain size of 4 – 6 mm.
  QUOTE [D-01-ceramic-bref-2007 p.192]: "Calcium carbonate is used in the form of granules with a usual grain size of 4 – 6 mm"
- CLAIM: Modified CaCO3/Ca(OH)2 granules are said to have a greater affinity for acid gases because of higher porosity and calcium hydroxide content.
  QUOTE [D-01-ceramic-bref-2007 p.192]: "Due to their increased porosity and higher calcium hydroxide content, these have a greater affinity for acid gases."
- CLAIM: The BREF says adsorption takes place mainly on the outside of the granules, so the adsorption efficiency of the granules is quite low.
  QUOTE [D-01-ceramic-bref-2007 p.192]: "Because the adsorption of HF, SOX and HCl mainly takes place on the outside of the calcium carbonate granules, the adsorption efficiency of the granules is quite low."
- CLAIM: With a peeling drum that returns the peeled sorption agent to the silo, the quantity of waste is reported to fall by up to 50 per cent.
  QUOTE [D-01-ceramic-bref-2007 p.192]: "The peeled sorption agent is fed back to the storage silo automatically. The quantity of waste is reduced by up to 50 per cent by this measure"
- CLAIM: With unmodified limestone the BREF gives HF efficiencies in excess of 90 % (up to 99 %), 80 % for SO3, about 20 % for SO2 and approximately 50 % for HCl.
  QUOTE [D-01-ceramic-bref-2007 p.193]: "purification efficiencies in excess of 90 % (up to 99 %) and 80 %, respectively. Ordinary calcium carbonate is, however, not very suitable for the removal of SO2 as SO2 is less reactive compared to HF and SO3; the purification efficiency is in the order of magnitude of 20 %. For HCl, the purification efficiency of unmodified calcium carbonate is approximately 50 %"
- CLAIM: With modified calcium carbonate the BREF gives up to 99 % for HF, up to 85 % for SO3, 30 up to 85 % for SO2 and more than 50 % for HCl, and says particulate retention is up to 100 %.
  QUOTE [D-01-ceramic-bref-2007 p.194]: "of up to 99 % for HF, up to 85 % for SO3, 30 up to 85 % for SO2 for a raw gas concentration of up to 1500 mg SO2/m3 and an efficiency of more than 50 % for HCl are achievable. The cleaning efficiency of these systems is up to 100 % for the retention of suspended particulates"
- CLAIM: The BREF nevertheless lists increased dust emissions from the limestone granules themselves as a possible cross-media effect, especially with peeling drums.
  QUOTE [D-01-ceramic-bref-2007 p.193]: "increased dust emissions as result of the increase in the dust load arising from the calcium carbonate granules are possible, especially if peeling drums are used"
- CLAIM: BREF Table 4.6 dust reductions are up to 92 % in its first example column and only up to 39 %, up to 80 % and up to 58 % in the following three (the table header quoted under dry sorbent injection identifies the first as the dry filter system and the others as cascade adsorbers).
  QUOTE [D-01-ceramic-bref-2007 p.207]: "Dust up to 92 % up to 39 % up to 80 % up to 58 %"
- CLAIM: The BREF lists a large amount of waste, due to the relatively high excess dosage of adsorbent, as a cross-media effect of cascade adsorbers.
  QUOTE [D-01-ceramic-bref-2007 p.193]: "large amount of waste (due to the relatively high excess dosage of adsorbent)"
- CLAIM: The BREF notes the space requirement and inflexibility of cascade adsorbers regarding controls and other adsorbents.
  QUOTE [D-01-ceramic-bref-2007 p.194]: "the amount of space taken up by the system and a lack of flexibility with regard to controls and to the use of other adsorbents should be noted"
- CLAIM: BREF Table 4.7 gives cascade packed-bed absorbers (CaCO3, mainly HF) for 2500 to 140000 Am3/h at a rough investment of EUR 40000 – 500000, maintenance about EUR 2000/yr and sorbent at 30 – 55 EUR/tonne delivered.
  QUOTE [D-01-ceramic-bref-2007 p.208]: "2500 to 140000 (no lower or upper limit) 40000 – 500000 ~2000 30 – 55 EUR/tonne (delivered)"
- CLAIM: BREF Table 4.5 lists electricity consumption (kWh/day, four typical companies) of 641 - 864 in its first column and 864 in the next two, then 1200 – 2880 and 2352 – 4824; attributing the first three to cascade adsorbers, the fourth to dry cleaning with a filter and the last to wet cleaning is inferred from position in the flattened table.
  QUOTE [D-01-ceramic-bref-2007 p.206]: "641 - 864 864 864 1200 –  2880  2352 – 4824"
- CLAIM: Clean-gas values after lime packed bed adsorbers on two sanitaryware tunnel kilns include dust 3.2 and 5.0 mg/m3 and, at plant 1, tin below 0.1 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.156]: "Dust 3.2 5.0 Cobalt <0.1 [...] Tin <0.1"
- CLAIM: AP-42 reports control efficiencies of 95 to 99 percent for limestone dry sorption scrubbers used on brick and ceramic kilns, with the CaF2 removed by rotating screen, drum or fabric filter.
  QUOTE [D-08-ap42-11-07-ceramic-products p.8]: "These devices use limestone as a sorption medium to produce CaF2, which is removed by means of a rotating screen, drum, or fabric filter. Control efficiencies of 95 to 99 percent have been reported for this type of scrubber."
- CLAIM: AP-42's brick chapter reports 95 percent or higher HF control at one plant using a limestone dry scrubber.
  QUOTE [D-09-ap42-11-03-brick p.4]: "control efficiencies of 95 percent or higher have been reported at one plant operating this type of scrubber"

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: Plant-reported HF removal for cascade-type packed bed systems in the 2026 final draft ranges from 82.1 – 92.3 % to 95 % with limestone, and 80 – 99 % at a plant using standard hydrated lime.
  QUOTE [D-37-cer-bref-final-draft-2026 p.611]: "FR_222 80 – 99 % Standard hydrated lime (Ca(OH)2) CZ_388 95 % Limestone (CaCO3) CZ_393 95 % Limestone (CaCO3) NL_333 82.1 – 92.3 % Limestone (CaCO3) NL_335 93.7 % Limestone (CaCO3)"
- CLAIM: Final-draft Table 4-8 gives excess sorbent dosing of 4 – 8 without a peeling drum and 2.5 – 4 with one, and a pressure drop of 3 – 5 mbar.
  QUOTE [D-37-cer-bref-final-draft-2026 p.611]: "Excess dosing of sorbent (1) 4 – 8  2.5 – 4  Pressure drop (mbar) 3 – 5 3 – 5"
- CLAIM: The same table gives cascade-system electricity consumption of 12 – 18 kWh per 1 000 Nm3/h.
  QUOTE [D-37-cer-bref-final-draft-2026 p.611]: "(kWh per 1 000 Nm3/h) 12 – 18 12 – 18 + energy for peeling drum"
- CLAIM: The final draft gives cascade-system investment of EUR 5 000-16 000 per 1 000 Nm³/h without a peeling drum.
  QUOTE [D-37-cer-bref-final-draft-2026 p.612]: "without a peeling drum: EUR 5 000-16 000 per 1 000 Nm³/h"
- CLAIM: Supplier capital-cost examples for a cascade system are EUR 442 000 (average of lowest, at 20 000 Nm3/h) and EUR 930 000 (average of maximum, at 100 000 Nm3/h).
  QUOTE [D-37-cer-bref-final-draft-2026 p.612]: "Flow rate (Nm3/h) 20 000 100 000 Fluor cascade-type bed sorption system (EUR) 442 000 930 000"
- CLAIM: The final draft prices crushed limestone at approximately EUR 50-70/tonne.
  QUOTE [D-37-cer-bref-final-draft-2026 p.612]: "Crushed limestone is approximately EUR 50-70/tonne"
- CLAIM: The final draft puts disposal of spent cascade sorbent at approximately EUR 50-90/tonne.
  QUOTE [D-37-cer-bref-final-draft-2026 p.612]: "Disposal of the spent sorbent approximately EUR 50-90/tonne."
- CLAIM: 56 plants in the data collection reported 89 emission points using cascade-type packed bed sorption.
  QUOTE [D-37-cer-bref-final-draft-2026 p.612]: "A total of 56 plants in the data collection reported 89 emission points using"
- CLAIM: The final draft lists emissions of calcium salts dust as a cross-media effect of cascade systems.
  QUOTE [D-37-cer-bref-final-draft-2026 p.611]: "Emissions of calcium salts dust."

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Dry limestone adsorber (DLA) — cascade/packed limestone bed

- CLAIM: The rule defines a DLA as a limestone storage bin plus a reaction chamber that is essentially a packed tower of limestone, with or without a peeling drum that scrapes reacted limestone for reuse.
  QUOTE [D-05-ecfr-63-JJJJJ §63.8515 definitions]: "Dry limestone adsorber (DLA) means an APCD that includes a limestone storage bin, a reaction chamber that is essentially a packed tower filled with limestone, and may or may not include a peeling drum that mechanically scrapes reacted limestone to regenerate the stone for reuse."
- CLAIM: In a DLA limestone is fed into the top of a reaction chamber countercurrent to the kiln gas and cascades over baffles, removing HF and, to a lesser degree, HCl and SO2.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "These systems feed limestone into the top of a reaction chamber countercurrent to the kiln exhaust gases. The limestone cascades through multiple baffles within the chamber and reacts with and removes HF, and, to a lesser degree, HCl and SO2 from the kiln exhaust."
- CLAIM: EPA stated that a DLA provides no mechanism for controlling PM and may create PM emissions in some instances.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "The system does not provide a mechanism for controlling PM and may actually create PM emissions in some instances."
- CLAIM: EPA tied the lack of PM removal in a DLA directly to lack of metal HAP removal.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47908]: "DLA do not provide a mechanism for PM (and, therefore, metal HAP) removal and may actually create PM in some instances."
- CLAIM: DLA limestone is either conveyed straight back to the top or first mechanically scraped to remove the reacted surface, with new limestone added periodically.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "mechanically processed (scraped) to remove reacted material from the surface and then pneumatically conveyed back to the top of the reaction chamber. New limestone is periodically added to the system as needed."
- CLAIM: EPA expected DLA performance to fall as the limestone is re-used, because the sorbent is not continuously replaced.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47908]: "the sorbent (limestone) is not continuously replaced with new sorbent, and we expect the performance of the systems to decrease as the sorbent is re-used"
- CLAIM: DLA makers and operators told EPA that not all limestone works as a DLA sorbent.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47908]: "not all limestone can effectively be used as a sorbent in a DLA"
- CLAIM: Two HF tests (on the same source) and two total-fluoride tests on DLA-controlled kilns showed control efficiencies of 92.3, 96.4, 93.3 and 93.5 percent.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26702]: "Two HF emission tests (both conducted on the same source) and two total fluorides emission test are available for DLA-controlled kilns, and the tests showed HF or TF control efficiencies of 92.3 percent (HF), 96.4 percent (HF), 93.3 percent (TF), and 93.5 percent (TF)"
- CLAIM: Individual test runs on one DLA-controlled kiln showed HF control from 91.6 to 96.4 percent.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26700]: "showed HF control efficiencies that ranged from 91.6 percent to 96.4 percent"
- CLAIM: DLA vendors typically guaranteed 90 percent HF reduction.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26702]: "vendors will guarantee 90 percent HF reduction unless a lesser percentage meets the customer's need"
- CLAIM: HCl control across a DLA averaged only 30.7 percent in two tests on one kiln.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26702]: "Control efficiency data for HCl are available from two tests on a single DLA-controlled kiln. The tests averaged 30.7 percent control"
- CLAIM: The two DLA designs then on the U.S. market showed HF removal efficiencies within 1 percent of one another.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26700]: "there currently are two types of DLA in the industry (supplied by two manufacturers), and we have test data for both designs that show HF removal efficiencies that are within 1 percent of one another"
- CLAIM: The 2003 DLA-based PM limit was 0.21 kg/Mg of fired product, set from the highest of four DLA outlet tests.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26703]: "Data from four tests conducted at the outlets of DLA were available for establishing a production-based emission limit, and we selected the highest PM data point as the emission limit in order to account for variability. Today's final rule contains a PM emission limit of 0.21 kg/Mg (0.42 lb/ton) of fired product for existing large tunnel kilns"
- CLAIM: The 2003 PM limit based on DIFF, DLS/FF and WS for new large tunnel kilns was 0.060 kg/Mg of fired product.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26703]: "The PM emission limit for new and reconstructed large tunnel kilns is unchanged from proposal (0.060 kg/Mg (0.12 lb/ton) of fired product)."
- CLAIM: In 2003 EPA concluded DLA were the only available technology that could be retrofitted to existing kilns without potentially significant production impacts.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "We now believe that DLA are the only currently available technology that can be used to retrofit existing kilns without potentially significant impacts on the production process"
- CLAIM: EPA stated DLA were the only control devices demonstrated on small tunnel kilns.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26696]: "DLA are the only APCD that have been demonstrated on small tunnel kilns (which have smaller airflows than large tunnel kilns)"
- CLAIM: EPA stated DLA are less sensitive to airflow changes than DIFF, DLS/FF or WS.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26701]: "DLA control systems are not as sensitive to airflow changes as DIFF, DLS/FF, or WS control systems."
- CLAIM: Commenters reported that below design airflow a DLA simply gets more gas–limestone contact time.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "once a DLA is designed for maximum airflow, any fluctuations below this maximum only create more contact time between the kiln exhaust gases and the limestone"
- CLAIM: A DLA needs gas hot enough to avoid condensation, because water would cement the limestone together.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26705]: "DLA are not sensitive to airflow and only require that the kiln gases are hot enough to avoid condensation in the DLA. Avoiding condensation is necessary because water and calcium carbonate (limestone) combine to make cement, and any introduction of water in the DLA reaction chamber could cause the limestone to be cemented together."
- CLAIM: The rule's start-up definition for a DLA-controlled kiln is tied to the kiln first reaching 260 °C (500 °F) with product.
  QUOTE [D-05-ecfr-63-JJJJJ §63.8515 definitions]: "For a new or reconstructed tunnel kiln controlled with a DLA, the time at which the temperature in the kiln first reaches 260 °C (500 °F) and the kiln contains product"
- CLAIM: A concern was raised that high sulfur in the kiln gas may compromise DLA removal of HF and HCl; EPA said its data did not support the concern.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26700]: "if high concentrations of sulfur exist in the kiln exhaust gas stream, the ability of a well-operated DLA to reduce the target acid gas HAP emissions (i.e., HF and HCl) may be compromised. The data we have does not suggest that these concerns are justified."
- CLAIM: EPA described the DLA as considerably less expensive than the other MACT controls.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26701]: "based on the use of a DLA, which is considerably less expensive than the other MACT controls"
- CLAIM: EPA's 2003 estimate for DLA plus monitoring on 89 existing large tunnel kilns was $63 million capital and $24 million annualized.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26711]: "estimated at $63 million, with total annualized costs of $24 million. The capital costs include the purchase and installation of DLA and monitoring equipment on 89 existing large tunnel kilns."
- CLAIM: An attempt to control a periodic (batch) brick kiln with a DLA had not succeeded in controlling HF as of 2002.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "Attempts are currently under way to control a periodic kiln with a DLA, but based on available test data and discussions with the facility manager, the system has not been successful in controlling HF emissions from the kiln."
- CLAIM: In 2014 EPA said it lacked repeated tests that would show consistently low PM from DLA-controlled or uncontrolled kilns.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75635]: "we do not have multiple tests over time that would enable us to say the same for kilns that have a different type of APCD (e.g., DLA) or are uncontrolled"

## 1.5 Module (honeycomb Ca(OH)2) adsorbers

#### Ceramic sector and general design sources

- CLAIM: The BREF describes module adsorbers as a steel reactor with no moving parts holding layers of honeycomb modules filled with slaked lime that convert HF to CaF2.
  QUOTE [D-01-ceramic-bref-2007 p.195]: "The reactor houses several layers of honeycomb adsorber modules filled with slaked lime (calcium hydroxide) that chemically converts the HF content of the flue-gases to calcium fluoride (CaF2) as it passes through the modules."
- CLAIM: Module lifetime depends on operating time, flue-gas volume flow and raw-gas fluorine concentration.
  QUOTE [D-01-ceramic-bref-2007 p.195]: "The lifetime of the modules is influenced by the operation time of the plant, the flue-gas volume flow and the fluorine concentration in the raw gas."
- CLAIM: The BREF says the module system has no moving parts and a low pressure drop, is particularly efficient for lower flowrates (<18000 m3/h) when SO2, SO3 and HCl are low, and is therefore applied mainly in sectors beginning with wall and floor tiles (the sector BAT statements quoted in section 2.1 extend this to tableware, sanitaryware and technical ceramics).
  QUOTE [D-01-ceramic-bref-2007 p.195]: "This system is technically simple and robust, because it is built without moving parts and it has a low pressure drop. It is particularly efficient for cleaning lower flue-gas flowrates (<18000 m3/h) and when concentrations of inorganic compounds other than HF (SO2, SO3, HCl) are low. For this reason, this type of system is applied mainly in the wall and floor tiles"
- CLAIM: The BREF says the honeycomb capillaries clog at higher dust concentrations, so the system is not really suitable for dedusting.
  QUOTE [D-01-ceramic-bref-2007 p.195]: "capillaries tend to clog if there are higher dust concentrations and, therefore, the system is not really suitable for dedusting purposes"
- CLAIM: Saturated modules cannot be re-used and must be disposed of.
  QUOTE [D-01-ceramic-bref-2007 p.196]: "for disposal of the saturated modules has to taken into account, because re-use is not possible"
- CLAIM: The BREF's worked example of a honeycomb module adsorber is a sanitaryware tunnel kiln at 9100 m3/h and 140 – 180 ºC.
  QUOTE [D-01-ceramic-bref-2007 p.155]: "Flue-gas volume flow (m3/h) 9100 Flue-gas temperature (ºC) 140 – 180"
- CLAIM: In that example (columns: raw gas, clean gas, mg/m3) dust went from 10 to 3 and HF from 1.3 – 3.6 to 0.4 – 1.5.
  QUOTE [D-01-ceramic-bref-2007 p.155]: "Dust 10 3 [...] compounds stated as HF 1.3 – 3.6 0.4 – 1.5"
- CLAIM: BREF Table 4.7 lists the module system for very low flowrates at a rough investment of EUR 45000 – 100000, maintenance about EUR 500/yr and sorbent about 46000 EUR/yr.
  QUOTE [D-01-ceramic-bref-2007 p.208]: "Module system Mainly HF reduction Ca(OH)2 Honeycomb Very low flowrates 45000 – 100000 ~500 ~46000 EUR/yr"
- CLAIM: A 2012 trade-press company item on a modular Ca(OH)2 "HF-Absorb" system says absorber sets are assigned to individual kilns and can be matched to continuous or intermittent operation.
  QUOTE [D-35-zi-hf-absorb-2012 article body]: "the extraction systems can be designed to match the specific requirements of each kiln plant: continuous or intermittent operation, for example"
- CLAIM: The item claims efficiency up to 95% with Ca(OH)2 modules and an end product mainly of fluorspar plus unreacted lime hydrate.
  QUOTE [D-35-zi-hf-absorb-2012 article body]: "yields high levels of efficiency (up to 95%), the relatively high cost of the reagent remains acceptable and economical. The resultant end product consists primarily of fluorspar and fractions of unreacted lime hydrate."
- CLAIM: The item says a central absorption plant exposed to varying load or shutdown (e.g. intermittent kilns) suffers condensation and caking of granulated lime.
  QUOTE [D-35-zi-hf-absorb-2012 article body]: "This exposes a central absorption plant to different load levels or even temporary shutdown with resultant condensation problems and attendant conglutination of the granulated lime."
- CLAIM: The item says no dust filter is needed provided the flue gas stays above the dew point, and gives maximum temperatures of 350° C, or 300° C for continuous operation.
  QUOTE [D-35-zi-hf-absorb-2012 article body]: "No dust filters are required for an HF-Absorb system as long as the flue gas temperature remains above the dew point (max. 350° C, or 300° C for continuous operation)."

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: The 2026 final-draft BAT table says applicability of module sorption systems may be restricted at high flow rates (e.g. > 18 000 m3/h).
  QUOTE [D-37-cer-bref-final-draft-2026 p.694]: "Applicability may be restricted for high flow rates (e.g. > 18 000 m3/h)."

## 1.6 Wet flue-gas cleaning: packed beds, venturi scrubbers, wet dust separators

#### Ceramic sector and general design sources

- CLAIM: The BREF describes wet flue-gas cleaning as transfer of acid components into water, with a base (CaCO3, Ca(OH)2, Na2CO3, NaOH or NH3) added to increase solubility.
  QUOTE [D-01-ceramic-bref-2007 p.199]: "In order to increase solubility, a base such as calcium carbonate (CaCO3), calcium hydroxide (Ca(OH)2), sodium carbonate (Na2CO3), sodium hydroxide (NaOH) or ammonia (NH3) can be added to the water."
- CLAIM: The BREF names column, jet, venturi and rotating scrubbers as wet flue-gas cleaning devices.
  QUOTE [D-01-ceramic-bref-2007 p.199]: "In addition to column scrubbers, there are also jet scrubbers, venturi scrubbers and rotating scrubbers."
- CLAIM: The BREF says that in wet systems the flue-gas is cooled first and that neutralisation and solid separation units are necessary.
  QUOTE [D-01-ceramic-bref-2007 p.199]: "In wet scrubbing systems, the flue-gas is cooled down first and then cleaned. Additionally, a neutralisation unit and a solid separation unit are necessary in the wet process."
- CLAIM: With lime (milk of lime or limestone suspension in a spray column) the BREF gives 99 % for HF, up to 98 % for SO2, 95 % for SO3 and up to 95 % for HCl, the waste being a slightly impure plaster.
  QUOTE [D-01-ceramic-bref-2007 p.200]: "As a waste product, usually a slightly impure plaster is formed. Purification efficiencies of 99 % for HF, up to 98 % for SO2, 95 % for SO3 and up to 95 % for HCl are achievable"
- CLAIM: With soda lye in a packed-bed column the BREF gives 98 % for HF, up to 98 % for SO2, 96 % for SO3 and up to 98 % for HCl; NaF, Na2SO3 and NaCl form and the waste is disposed of after evaporation.
  QUOTE [D-01-ceramic-bref-2007 p.200]: "Sodium fluoride (NaF), sodium sulphite (Na2SO3) and sodium chloride (NaCl) are formed if soda lye (caustic) is applied as a sorption agent in a packed-bed column. The waste occurring in the washing agent has to be disposed of after evaporation. The achievable purification efficiencies, using soda lye as the washing agent, are 98 % for HF, up to 98 % for SO2, 96 % for SO3 and up to 98 % for HCl"
- CLAIM: The BREF flags corrosion from saturated gas cooling below dew point, and a moisture plume that sometimes makes reheating advisable.
  QUOTE [D-01-ceramic-bref-2007 p.200]: "Gases leaving the scrubbing towers are saturated with water and can cause corrosion on cooling down to below the dew point. Furthermore, these cold gases diffuse less readily in the atmosphere and give rise to a moisture plume, and as a result it is sometimes advisable to reheat the flue-gases."
- CLAIM: The BREF says wet processes are in practice strongly limited by high investment and maintenance costs.
  QUOTE [D-01-ceramic-bref-2007 p.200]: "In practice however, the application of wet processes is strongly limited by their high investment and maintenance costs."
- CLAIM: The BREF lists generation of process waste water, and the resulting need for waste water treatment, as a cross-media effect of wet flue-gas cleaning.
  QUOTE [D-01-ceramic-bref-2007 p.200]: "generation of process waste water (not to the same extent for semi-wet systems) results in the need for process waste water treatment"
- CLAIM: BREF Table 4.7 lists the wet scrubber (alkali water) for 2500 to 140000 Am3/h at a rough investment of EUR 400000 – 2000000 with maintenance up to EUR 8000/yr.
  QUOTE [D-01-ceramic-bref-2007 p.209]: "Alkali water 2500 to 140000 (no lower or upper limit) 400000 – 2000000 up to 8000"
- CLAIM: For wet dust separators the BREF reports achievable clean gas concentrations of 20 – 50 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.181]: "Achievable clean gas concentrations in the range of 20 – 50 mg/m3 are reported"
- CLAIM: The BREF stresses that wet dust removal transfers pollutants from air to water, so a second installation to clean the wet suspension is essential.
  QUOTE [D-01-ceramic-bref-2007 p.180]: "pollutants are transferred from air to water so a second installation for cleaning the wet waste product (suspension) is essential"
- CLAIM: EPA's fact sheet gives venturi PM collection of 70 to greater than 99 percent, generally higher for particles of approximately 0.5 to 5 µm.
  QUOTE [D-12-epa-catc-venturi-scrubber p.1]: "Venturi scrubbers PM collection efficiencies range from 70 to greater than 99 percent, depending upon the application.  Collection efficiencies are generally higher for PM with aerodynamic diameters of approximately 0.5 to 5 µm."
- CLAIM: EPA says single-throat venturis handle 0.2 to 478 standard m3/s (500 to 100,000 scfm).
  QUOTE [D-12-epa-catc-venturi-scrubber p.1]: "Typical gas flow rates for a single-throat venturi scrubber unit are 0.2 to 478 standard cubic meters per second (sm3/sec) (500 to 100,000 standard cubic feet per minute (scfm))."
- CLAIM: EPA gives venturi inlet gas temperatures of usually 4 to 400°C.
  QUOTE [D-12-epa-catc-venturi-scrubber p.1]: "Inlet gas temperatures are usually in the range of 4 to 400°C (40 to 750°F)"
- CLAIM: EPA notes venturis are sometimes used as pretreatment ahead of a packed bed to prevent clogging.
  QUOTE [D-12-epa-catc-venturi-scrubber p.2]: "venturi scrubbers are sometimes used as a pretreatment device, removing PM to prevent clogging of a downstream device, such as a packed bed scrubber"
- CLAIM: EPA lists among venturi disadvantages that collected PM may be contaminated and not recyclable, and that waste sludge disposal may be very expensive.
  QUOTE [D-12-epa-catc-venturi-scrubber p.3]: "Collected PM may be contaminated, and may not be recyclable; and 7. Disposal of waste sludge may be very expensive."
- CLAIM: The EPA Cost Manual gives venturi efficiencies of 70% to 99% above 1 µm and greater than 50% for submicron particles.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.10]: "ranging from 70% to 99% for particles larger than 1 µm in diameter and greater than 50% for submicron particles"
- CLAIM: The Cost Manual says a high-energy venturi uses a gas-side pressure drop of 30 inches of water column or greater.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.13]: "A  high energy system utilizes a large ID fan to create a high gas side pressure drop, 30 inches of water column or greater."
- CLAIM: The Cost Manual says a jet venturi collects fine PM less efficiently than a conventional venturi.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.13]: "A jet venturi has a lower collection efficiency for fine PM than a conventional venturi."
- CLAIM: The Cost Manual gives venturi pressure loss of 10 to 80 in w.c. at throat velocities of 45 to 150 m/s and says going above 45 in w.c. adds little for conventional designs.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.20]: "generally ranging from 45 to 150 meters per second (m/s) (150 to 500 feet per second (ft/s)). The resulting pressure loss of the gas stream across the venturi is in the range of 10 to 80 in w.c.  In general, increasing the pressure drop above 45 in w.c. does not significantly increase the removal efficiency for conventional venturi designs"
- CLAIM: The Cost Manual says liquid rates between 7 and 10 gal/1000 ft3 give optimum venturi performance.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.19]: "Liquid flow rates between 7 and 10 gal/1000"
- CLAIM: Cost Manual Table 2.1 lists venturi operating parameters of 10-150 in. H2O pressure drop, 2-20 gal/1000 acf and a cut diameter of 0.2 µm, against 2-8 µm for a spray tower.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.34]: "(in. H2O)  (gal/1000 acf) Pressure (psig) (ft/sec) (µm) Spray Tower 0.5-3 0.5-20 10-400 10 2-8 Cyclonic 2-10 2-10 10-400 105-140b 2-3 Venturi 10-150 2-20 0.5-2 90-400c 0.2"
- CLAIM: The Cost Manual says condensation scrubbers can remove fine PM with collection efficiencies of greater than 99%.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.12]: "Condensation scrubbers can effectively remove fine PM and have collection efficiencies of greater than 99%."
- CLAIM: The Cost Manual says condensation scrubbers are generally intended for use downstream of another scrubber that has already removed particles larger than 1 µm.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.12]: "scrubbers are generally intended to be used downstream of another scrubber that has already removed particles larger than 1 µm in diameter"
- CLAIM: The Cost Manual gives mist-eliminator pressure drop of 0.5 to 1.0 inches of water column.
  QUOTE [D-19-epa-costmanual-wet-scrubbers-pm p.18]: "low, 0.5 to 1.0 inches of water column (in w.c.)"
- CLAIM: EPA's packed-tower fact sheet gives vendor-estimated inorganic-gas removal of 95 to 99 percent.
  QUOTE [D-16-epa-catc-packed-tower p.1]: "Inorganic Gases:  Control device vendors estimate that removal efficiencies range from 95 to 99 percent"
- CLAIM: The same sheet limits packed beds to low dust loading, with PM collection of 50 to 95 percent.
  QUOTE [D-16-epa-catc-packed-tower p.1]: "Packed-bed wet scrubbers are limited to applications in which dust loading is low, and collection efficiencies range from 50 to 95 percent, depending upon the application"
- CLAIM: EPA says packed beds are generally limited to PM below 0.45 g/sm3 (0.20 gr/scf) to avoid clogging.
  QUOTE [D-16-epa-catc-packed-tower p.2]: "PM concentrations are less than 0.45 grams per standard cubic meter (g/sm3) (0.20 grains per standard cubic foot (gr/scf)) to avoid clogging"
- CLAIM: EPA gives gas-absorption inlet temperatures of 4 to 38°C and says higher gas temperature lowers the absorption rate.
  QUOTE [D-16-epa-catc-packed-tower p.2]: "for gas absorption applications, 4 to 38°C (40 to 100°F).  In general, the higher the gas temperature, the lower the absorption rate"
- CLAIM: EPA names caustic (NaOH) as the most common acid-gas scrubbing liquid, with Na2CO3 and Ca(OH)2 also used.
  QUOTE [D-16-epa-catc-packed-tower p.3]: "solution (sodium hydroxide, NaOH) is the most common scrubbing liquid used for acid-gas control (e.g., HCl, SO2, or both), though sodium carbonate (Na2CO3) and calcium hydroxide (slaked lime, Ca[OH]2) are also used"
- CLAIM: The Cost Manual acid-gas chapter says packed bed and tray towers control HF and HCl and that wet scrubbers typically achieve 95 to 99% in most industrial applications.
  QUOTE [D-21-epa-costmanual-wet-dry-scrubbers-acid-gas p.13]: "Packed bed and tray towers are used to control HF, HCl, HBr, fluorine (F2), chlorine (Cl2), and SO2 from incinerators, chemical processes, plating, and steel pickling. Wet scrubbers typically achieve removal efficiencies of between 95 and 99% for most industrial applications."
- CLAIM: The same chapter says venturi scrubbers are designed for high removal of particles between 0.5 and 5.0 (µm) and that the high pressure drop means high energy use.
  QUOTE [D-21-epa-costmanual-wet-dry-scrubbers-acid-gas p.12]: "The high pressure drop through these systems results in high energy use. They are designed for applications requiring high removal efficiencies of submicron particles, between 0.5 and 5.0"
- CLAIM: AP-42 says the only high-efficiency packed tower wet scrubber at US brick plants achieves control efficiencies greater than 99 percent (for SO2 and total fluorides, per the continuation of the sentence).
  QUOTE [D-09-ap42-11-03-brick p.4]: "only high-efficiency packed tower wet scrubber operating in the U.S. (at brick plants) achieves control efficiencies greater than 99 percent for SO"
- CLAIM: AP-42 Table 11.3-4 (columns HF, total fluorides, HCl, in lb/ton) lists for sawdust- or gas-fired brick tunnel kilns: uncontrolled HF 0.37 and total fluorides 0.59; total fluorides 0.028 with a dry scrubber, 0.18 with a medium-efficiency wet scrubber and 0.0013 with the high-efficiency packed-bed scrubber (HF itself is ND in the controlled rows).
  QUOTE [D-09-ap42-11-03-brick p.11]: "uncontrolled 0.37 C 0.59 E 0.17 De f g with dry scrubber ND NA 0.028 C ND NAh with medium-efficiency wet scrubber ND NA 0.18 C ND NAj with high-efficiency packed-bed ND NA 0.0013 C ND NA"
- CLAIM: The high-efficiency packed-bed scrubber factor comes from a kiln firing high-fluorine material whose uncontrolled factor was 2.1 lb/ton.
  QUOTE [D-09-ap42-11-03-brick p.11]: "Kiln firing material with a high fluorine content (uncontrolled emission factor of 2.1 lb/ton)."
- CLAIM: AP-42 says low-pressure wet centrifugal scrubbers on glass furnaces are only about 50 percent efficient, showing they cannot collect submicrometer particles, while high-energy venturis are approximately 95 percent effective.
  QUOTE [D-10-ap42-11-15-glass p.4]: "but their inefficiency (approximately 50 percent) indicates their inability to collect particulates of submicrometer size. High-energy venturi scrubbers are approximately 95 percent effective in reducing particulate and sulfur oxide emissions."
- CLAIM: The IFC ceramic guideline recommends wet scrubbers with dissolved calcium- or sodium-based chemicals where dry sorption cannot reach a sufficient clean-gas concentration.
  QUOTE [D-30-ifc-ehs-ceramic-tile-sanitaryware-2007 p.3]: "If dry sorption cannot produce a sufficient clean-gas concentration, implement the use of wet scrubbers (e.g. reactive scrubbers or quench reactors)"
- CLAIM: The 2024 ceramic-filter review cites wet scrubbers at about 90 % for particulates larger than 5 μm, with high pressure drop.
  QUOTE [D-34-gregorovicova-ceramic-filters-review-2024 p.2]: "Wet scrubber flue gas cleaning has a relatively high efficiency (90 %) for particulates larger than 5 μm"

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: Final-draft Table 4-13 gives wet scrubbing pressure drops of 10 – 20 mbar and 15 – 30 mbar for its two sorbent columns.
  QUOTE [D-37-cer-bref-final-draft-2026 p.621]: "Pressure drop (mbar) 10 – 20 15 – 30"
- CLAIM: The final draft adds that extra droplet separators may be needed after wet scrubbing to collect SO3 droplets.
  QUOTE [D-37-cer-bref-final-draft-2026 p.621]: "Additional droplet separators may be needed to collect SO3 droplets."

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Wet scrubbers (packed bed, venturi) and wet ESP

- CLAIM: Wet scrubbing often uses sodium hydroxide or sodium carbonate solutions, sometimes suspensions or slurries of limestone/lime.
  QUOTE [D-02-glass-bref-2013 p.297]: "Sodium hydroxide or sodium carbonate solutions are often used for wet scrubbing, although sometimes suspensions or slurries of limestone/lime are applied."
- CLAIM: Wet scrubbers are stated to achieve removal efficiencies of more than 90 %, and can remove SO2, SO3, HF, HCl, H3BO3, HBO2 and SeO2.
  QUOTE [D-02-glass-bref-2013 p.298]: "Removal efficiencies of more than 90 % are achievable with wet scrubbers depending on the amount of absorption agent used. Gaseous pollutants such as SO2, SO3, HF, HCl, H3BO3, HBO2 and SeO2 might be removed by wet scrubbers from the flue-gases of glass melting furnaces."
- CLAIM: The typical wet scrubber operating temperature in the glass industry is between 50 and 80 °C.
  QUOTE [D-02-glass-bref-2013 p.298]: "The typical operating temperature used in the glass industry is between 50 and 80 °C."
- CLAIM: Downstream of a wet scrubber the gas is water-saturated and droplet separation is required before discharge.
  QUOTE [D-02-glass-bref-2013 p.297]: "Downstream of the wet scrubber, the flue-gases are saturated with water and a separation of the droplets (containing absorbed gases) is required before discharging the flue-gases."
- CLAIM: The higher gas removal of wet scrubbing may be offset by significantly lower particulate abatement than dry/semi-dry scrubbers with filters.
  QUOTE [D-02-glass-bref-2013 p.298]: "the higher removal efficiency of gaseous pollutants achieved by wet scrubbing systems may be offset by a significant reduction of the abatement rate for particulate emissions compared to dry and semi-dry scrubbers in combination with filters."
- CLAIM: Wet scrubbing for both particulate and gases is described as a design compromise that may be BAT where separate control systems are prohibitively expensive; it is prone to blockage and generates slurry.
  QUOTE [D-02-glass-bref-2013 p.236]: "The design is inevitably a compromise, but may represent BAT where separate control systems are prohibitively expensive. Wet scrubbing systems can also be prone to blockage by insoluble particles, and waste slurry is generated."
- CLAIM: Venturi scrubbers are noted to have high pressure drop, power consumption and operating cost, and are considered technically and economically impracticable in most cases due to the size of glass processes.
  QUOTE [D-02-glass-bref-2013 p.236]: "These systems have a high-pressure drop and consequently they have high power consumption and operating costs. Although good removal efficiencies can be achieved with venturi scrubbers, this technique is considered both technically and economically impracticable in most cases, due to the size of the glass processes."
- CLAIM: The BREF lists as wet scrubber disadvantages a waste water stream, and that high efficiencies come only with high pressure drops and high energy consumption.
  QUOTE [D-02-glass-bref-2013 p.237]: "Generation of a waste water stream to be treated [...] High efficiencies only with high-pressure drops and high energy consumption"
- CLAIM: No performance data were available for wet scrubbing on conventional glass melting furnaces.
  QUOTE [D-02-glass-bref-2013 p.236]: "Performance data concerning the application of wet scrubbing systems on conventional glass melting furnaces are not available."
- CLAIM: A 40 t/d electric special-glass furnace with a wet scrubber reported particulate matter 1.8 mg/Nm3, SOx 2.3 mg/Nm3 and HCl <0.2 mg/Nm3.
  QUOTE [D-02-glass-bref-2013 p.300]: "wet scrubbing to an electric furnace producing special glass in an example installation [...] Furnace capacity 40 t/d [...] Waste gas treatment system Wet scrubber Emission levels (1) mg/Nm3, dry gas kg/tonne melted glass Particulate matter 1.8 0.017 NOX (2) 159 1.54 SOx 2.3 0.022 HCl <0.2 <0.002"
- CLAIM: Wet scrubbing with a packed bed scrubber circulating water or alkali solution is said to be potentially viable for very small scale processes such as some frit furnaces, its main drawback being an aqueous waste stream.
  QUOTE [D-02-glass-bref-2013 p.302]: "Another technique that could be technically and economically viable for very small scale processes (e.g. some frit furnaces) is wet scrubbing, using a packed bed scrubber circulating water or, more effectively, an alkali solution. The main drawback with this approach is that an aqueous waste stream is generated."
- CLAIM: Wet scrubbing systems are applied on cold-top electric furnaces, including a relatively small Italian domestic glass installation with six electric furnaces.
  QUOTE [D-02-glass-bref-2013 p.298-299]: "There are applications of wet scrubbing systems to treat the flue-gases of cold-top electric furnaces. [...] The technique is applied to a relatively small installation in Italy, in the domestic glass sector, for treating the flue-gases of six electric furnaces."
- CLAIM: Wet scrubbing investment is about EUR 2 – 3 million for 10000 – 15000 Nm3/h, including a filter considered necessary for particulate, making it considerably costlier than dry scrubbing plus a filter.
  QUOTE [D-02-glass-bref-2013 p.299]: "Investment costs for the application of wet scrubbing systems are about EUR 2 – 3 million for a flue-gas volume of 10000 – 15000 Nm3/h. [...] These costs include the operation of a filter which is considered necessary for the reduction of particulate emissions. In this case, the total costs for wet scrubbing are considerably higher than those for dry scrubbing plus a filter."
- CLAIM: Typical energy consumption for wet scrubbing systems is about 20 – 25 kWh/tonne glass.
  QUOTE [D-02-glass-bref-2013 p.298]: "Typical energy consumption for wet scrubbing systems is about 20 – 25 kWh/tonne glass."
- CLAIM: A driver for wet scrubbing can be gaseous emissions that are particularly difficult to control otherwise, such as boric acids, but its cross-media effects jeopardise its application.
  QUOTE [D-02-glass-bref-2013 p.299]: "A driving force for implementing a wet scrubbing system could be the need to minimise gaseous emissions that are particularly difficult to control with other techniques, such as boric acids. However, the significant cross-media effects associated with this technique jeopardise the application of wet scrubbing."
- CLAIM: On stone wool cupolas a venturi scrubber gives 90 – 95 % SOX removal but is less effective than a bag filter for dust.
  QUOTE [D-02-glass-bref-2013 p.289]: "In stone wool production, an alternative to dry or semi-dry scrubbing could be the use of a venturi scrubber system. Good SOX removal efficiencies (90 – 95 %) can be obtained but the technique is less effective than a bag filter for dust abatement."
- CLAIM: Acid polishing bath fumes (HF, SiF4) are most effectively treated by wet scrubbing with water or a chemical solution, normally achieving <5 mg/Nm3 HF.
  QUOTE [D-02-glass-bref-2013 p.307]: "Fumes of HF and SiF4 are released from the surface of the polishing bath. The most effective way of treating these emissions is usually wet scrubbing either with water or a chemical solution. [...] values of <5 mg/Nm3 HF are normally achieved."
- CLAIM: The BAT conclusions describe wet scrubbing for combined solid + gaseous emissions as a compromise design, and name packed bed scrubbers with impact jets upstream and venturi scrubbers as the most common systems in mineral wool and filament fibre.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.10.7]: "The design criteria for particulate or gas removal are different; therefore, the design is often a compromise between the two options. [...] In the mineral wool and continuous filament glass fibre sector, the most common systems applied are: [...] packed bed scrubbers with impact jets upstream [...] venturi scrubbers"
- CLAIM: The BAT conclusions define a wet ESP as an ESP whose collectors are flushed with liquid, usually water, followed by a demister or a last dry field.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.10.7]: "The technique consists of an electrostatic precipitator in which the collected material is removed from the plates of the collectors by flushing with a suitable liquid, usually water. Some mechanism is usually installed to remove water droplets before discharge of the waste gas (demister or a last dry field)"
- CLAIM: (Emerging) Pilot tests of a charged cloud scrubber on an oxy-fuel glass furnace claimed particulate reduction from 410 mg/Nm3 to 23 mg/Nm3 and SOX from 770 mg/Nm3 to 1 mg/Nm3.
  QUOTE [D-02-glass-bref-2013 p.429]: "claim high abatement efficiencies for both particulates and SOX (respectively from 410 mg/Nm3 to 23 mg/Nm3 and from 770 mg/Nm3 to 1 mg/Nm3; data are reported as measured)"

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Wet scrubbers (WS) on kilns

- CLAIM: The rule defines a wet scrubber as a device using water, possibly with caustic or other chemical additives, as the sorbent.
  QUOTE [D-04-ecfr-63-KKKKK §63.8665 definitions]: "Wet scrubber (WS) means an APCD that uses water, which may include caustic additives or other chemicals, as the sorbent. Wet scrubbers may use any of various design mechanisms to increase the contact between exhaust gases and the sorbent."
- CLAIM: One brick-kiln wet scrubber in use in 2002 was a vertical packed tower that quenched the gas with soda-ash solution, then passed it through 5 feet of random dump packing and a demister.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "This system first quenches the exhaust gases with a soda-ash and water solution. The exhaust gases then pass through 5 feet of random dump packing followed by a demister."
- CLAIM: In that packed tower the soda-ash solution is also fed to the top of the packing, countercurrent to the gas.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "The soda-ash and water solution is also added to the top of the packing material, countercurrent to the gas flow."
- CLAIM: The other brick-kiln wet scrubber in use was a fluidized bed scrubber with water and sodium hydroxide; no test data were yet available.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "is a fluidized bed scrubber that uses water and sodium hydroxide as the scrubbing solution."
- CLAIM: Two total-fluoride tests on a WS-controlled brick kiln showed 98.8 and 99.9 percent control.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "Two TF emission tests conducted on a WS-controlled kiln show control efficiencies of 98.8 percent and 99.9 percent."
- CLAIM: A cross-flow scrubber developed for the brick industry adds magnesium hydroxide to the scrubber water.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47900]: "The system is a cross-flow scrubber that includes the addition of magnesium hydroxide (Mg(OH)2) to the scrubber water."
- CLAIM: A pilot test of the magnesium hydroxide scrubber reportedly showed HF control above 99 percent, SO2 control above 95 percent and outlet PM below 0.023 g/dscm; HCl was not measured.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47900]: "test of the system reportedly showed HF control efficiencies greater than 99 percent, SO2 control efficiencies greater than 95 percent, and PM concentrations lower than 0.023 grams per dry standard cubic meter (g/dscm) (0.1 grains per dry standard cubic foot (gr/dscf)). The testing did not include measurements of HCl emissions."
- CLAIM: EPA cited wet scrubbers on medical waste incinerators achieving 99 percent HCl reduction, at much higher inlet loadings than brick kilns.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "data from WS used on medical waste incinerators show HCl reductions of 99 percent, although these control efficiencies were achieved on much higher inlet HCl loadings"
- CLAIM: EPA expected wet scrubbers to be less costly for some facilities than DIFF or DLS/FF and to reach high HF and HCl removal more readily, and for that reason set the 2002 PM limit at the high end of the range, 0.060 kg/Mg.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47913]: "We selected the high end of the range from the best-controlled kilns, 0.060 kg/Mg (0.12 lb/ton) of fired product, as the PM emission limit for tunnel kilns in order to include WS, which would be less costly for some facilities than DIFF and DLS/FF and which would more readily achieve high HF and HCl removal, as a viable control option"
- CLAIM: EPA acknowledged wet scrubbers may not be practical or low-cost for most brick facilities but could suit those with sewer access.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "We recognize that WS may not be practical or low-cost for most facilities, but believe they could be a legitimate option for some facilities (e.g., facilities with sewer access)."
- CLAIM: Commenters noted that, with one exception, full-scale wet scrubbers had never been used on brick kilns.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26694-26695]: "with the exception of one facility, full-scale WS have never been used on [...] BSCP kilns, although some short-term pilot tests of WS have been conducted."
- CLAIM: According to a commenter, a wet scrubber was installed on a new sanitaryware tunnel kiln in 2005 to meet the HF and HCl limits of the 2003 clay ceramics rule.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65510]: "Kohler installed a new tunnel kiln at the South Carolina facility in 2005 under the Clay Ceramics Manufacturing NESHAP promulgated in 2003, which, according to the commenter, required the installation of APCD on any new first-fire tunnel kilns to meet the HF and HCl emission limitations. The APCD that Kohler installed, a wet scrubber, was written into the facility's air permit at the time"
- CLAIM: That sanitaryware kiln scrubber was permanently shut down in March 2009 after the permit requirement was removed.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65510]: "Kohler then permanently shut down the scrubber in March 2009, though they continued to operate the tunnel kiln per permit requirements."
- CLAIM: The commenter stated the scrubber had run a total of 1 week in the past 6 years, only for EPA's information-request testing.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65510]: "This scrubber has operated for a total of 1 week in the past 6 years, and that short period of operation was only to comply with the EPA's ICR testing demand."

## 1.7 Electrostatic precipitators and wet ESPs

#### Ceramic sector and general design sources

- CLAIM: BREF Table 4.4 gives dry ESP operating temperature up to 450 ºC and clean gas of 5 – 50 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.182]: "Clean gas dust loading 5 – 50 mg/m3 Operating temperature Up to 450 ºC"
- CLAIM: The same table gives ESP investment cost of EUR 1 – 3 million.
  QUOTE [D-01-ceramic-bref-2007 p.182]: "Investment cost EUR 1 – 3 million"
- CLAIM: The BREF says ESPs are used in ceramics primarily behind rotary kilns for expanded clay aggregates and dry grinding units.
  QUOTE [D-01-ceramic-bref-2007 p.182]: "Electrostatic precipitators are used in the ceramic industry primarily in the manufacture of expanded clay aggregates behind rotary kilns and dry grinding units"
- CLAIM: AP-42 gives ESPs up to 99 percent particulate collection on glass furnaces.
  QUOTE [D-10-ap42-11-15-glass p.4]: "Electrostatic precipitators have an efficiency of up to 99 percent in the collection of particulates."
- CLAIM: EPA gives typical new wet wire-pipe ESP design efficiencies of between 99 and 99.9%.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.1]: "Typical new equipment design efficiencies are between 99 and 99.9%."
- CLAIM: EPA says wet wire-pipe ESPs are limited to temperatures lower than approximately 80 to 90°C.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.1]: "Wet wire-pipe ESPs are limited to operating at temperatures lower than approximately 80 to 90°C (170 to 190°F)"
- CLAIM: EPA says it is common to pretreat the stream, usually with a wet spray or scrubber, to bring temperature and loading into range for a wet ESP.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.1]: "It is common to pretreat a waste stream, usually with a wet spray or scrubber, to bring the stream temperature and pollutant loading into a"
- CLAIM: EPA says particle size matters much less for wet ESPs than dry ones and much smaller particles are collected efficiently, owing to no resistivity concerns and reduced reentrainment.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.2]: "Much smaller particles can be efficiently collected by wet ESPs due to the lack of resistivity concerns and the reduced reentrainment"
- CLAIM: EPA gives wet wire-pipe ESP pressure drop as typically less than 13 mm (0.5 in.) water column.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.3]: "have very low pressure drops (typically less than 13 millimeters (mm) (0.5 in.) water column)"
- CLAIM: EPA says typical wet wire-pipe ESP flows are 0.5 to 50 standard m3/s (1,000 to 100,000 scfm).
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.1]: "Typical gas flow rates for wet wire-pipe ESPs are 0.5 to 50 standard cubic meters per second (sm3/sec) (1,000 to 100,000 standard cubic feet per minute (scfm))"
- CLAIM: EPA gives wet wire-pipe ESP capital cost of $40 to $200 per scfm ($85,000 to $424,000 per sm3/sec).
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.2]: "Capital Cost:  $85,000 to $424,000 per sm3/sec ($40 to $200 per scfm)"
- CLAIM: EPA says wet ESP pipes are generally 7 to 30 cm in diameter and 1 to 4 m in length.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.2]: "Pipes are generally 7 to 30 cm (3 to 12 inches (in.)) in diameter and 1 to 4 m (3 to 12 feet) in length."
- CLAIM: The Cost Manual says wet-wall precipitators have no rapping reentrainment or back corona, but the slurry needs more careful handling.
  QUOTE [D-20-epa-costmanual-esp p.10]: "The advantage of the wet wall precipitator is that it has no problems with rapping reentrainment or with back coronas. The disadvantage is the increased complexity of the wash and the fact that the collected slurry must be handled more carefully than a dry product, adding to the expense of disposal."
- CLAIM: The Cost Manual says two-stage precipitators are generally used for 50,000 acfm and less on submicrometer sources emitting oil mists, smokes, fumes or other sticky particulates.
  QUOTE [D-20-epa-costmanual-esp p.10]: "used for gas flow volumes of 50,000 acfm and less and is applied to submicrometer sources emitting oil mists, smokes, fumes, or other sticky particulates"
- CLAIM: The Cost Manual links increased demand for wet ESPs to lower limits for condensible stack emissions.
  QUOTE [D-20-epa-costmanual-esp p.40]: "Lower limits for condensible stack emissions (MACT and Risk Assessment), have resulted"
- CLAIM: The RACM guide reports several secondary lead smelters using HEPA filters as add-on controls downstream of fabric filters.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.26]: "Several facilities also reported using HEPA filters as add-on controls downstream of their fabric filters."
- CLAIM: The RACM guide says a California district rule practically requires such an add-on by demanding 99.97% capture efficiency for 0.3 micron particles.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.26]: "adopted a rule that practically requires such a control measure by requiring 99.97% capture efficiency for 0.3 micron particles"
- CLAIM: The RACM guide gives an estimate of $295,900/ton PM ($2,279,500/ton of lead) for a WESP added after a fabric filter at one smelter.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.26]: "revealed that the cost effectiveness of the add-on WESP would be $295,900/ton PM (and $2,279,500/ton of lead)"
- CLAIM: The guide explains that because fabric filters exceed 99%, an add-on device captures relatively little further lead.
  QUOTE [D-32-epa-lead-racm-guide-2012 p.26]: "because fabric filters can achieve efficiencies of greater than 99%, the amount of further lead emissions captured is relatively low"

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: The 2026 final-draft BAT table says wet ESPs are typically used as a polishing stage after wet scrubbing to remove residual dust and droplets.
  QUOTE [D-37-cer-bref-final-draft-2026 p.693]: "used at the polishing stage to remove residual dust and droplets after wet scrubbing"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Electrostatic precipitators (ESP)

- CLAIM: A glass-furnace ESP applies a small direct current at up to 80 kV and is divided into up to five fields.
  QUOTE [D-02-glass-bref-2013 p.214]: "The electrical field is applied across the electrodes by a small direct current at a high voltage (up to 80 kV). In practice, an ESP is divided into a number of discrete zones (up to five fields can be used) as shown in Figure 4.1."
- CLAIM: ESPs are described as very effective for dust of 0.1 to 10 µm with overall collection efficiency of 95 – 99 %, and emission concentrations of 5 to 10 mg/Nm3 can be achieved.
  QUOTE [D-02-glass-bref-2013 p.216]: "ESPs are very effective in collecting dust in the range of 0.1 to 10 µm, and overall collection efficiency can be 95 – 99 % (depending on inlet concentration and ESP size). Actual performance varies depending mainly on waste gas characteristics, ESP design and age, but emission concentrations in the range of 5 to 10 mg/Nm3 can be achieved."
- CLAIM: A well designed two or three stage ESP is expected to achieve less than 10 mg/Nm3 and less than 0.03 kg dust per tonne of glass.
  QUOTE [D-02-glass-bref-2013 p.218]: "In most applications, a well designed two or three stage ESP could be expected to achieve less than 10 mg/Nm3 and less than 0.03 kg dust per tonne of glass melted."
- CLAIM: ESP operating temperature must generally be kept below 430 °C.
  QUOTE [D-02-glass-bref-2013 p.219]: "In general, the operating temperature must be kept below 430 °C."
- CLAIM: Recuperative-furnace waste gas at around 800 °C must be cooled both to condense particulate and to meet ESP limits, and oxy-fuel furnace gas at >1000 °C needs substantial cooling.
  QUOTE [D-02-glass-bref-2013 p.217]: "In recuperative furnaces, the waste gas temperature is usually around 800 °C and cooling is required, both to condense the particulate matter and to cool the gas to the limits of the ESP. [...] The waste gas temperature from oxy-fuel furnaces is usually >1000 °C and substantial cooling is required."
- CLAIM: Where acid gases are significant, acid gas scrubbing ahead of the ESP is considered necessary, usually dry or semi-dry with calcium hydroxide, sodium carbonate or sodium bicarbonate.
  QUOTE [D-02-glass-bref-2013 p.219]: "In applications where the gas stream may contain significant concentrations of acid gases (particularly SOX, HCl and HF), it is generally considered necessary to use some form of acid gas scrubbing prior to the ESP. This usually consists of dry or semi-dry scrubbing using calcium hydroxide, sodium carbonate or sodium bicarbonate."
- CLAIM: Adding a dry scrubber ahead of the filter can raise the dust concentration up to 10 times, making the scrubber the main dust source.
  QUOTE [D-02-glass-bref-2013 p.216]: "The concentration of dust in the flue-gas could increase up to 10 times from the original value. In this case, the dry scrubber represents the main source of dust."
- CLAIM: A high-performance filter can considerably reduce metal emissions including boron, but whether boric acid condenses before or after the filter may significantly affect ESP efficiency.
  QUOTE [D-02-glass-bref-2013 p.216]: "A high performance filter can considerably reduce metal emissions, including boron. [...] which contain boron compounds, the positioning of the filter and, consequently, whether or not condensation of boric acid takes place before or after the filter may have a significant effect on the efficiency of ESPs in collecting the dust generated by the melting furnace"
- CLAIM: The BREF lists low pressure drop relative to bag filters as an ESP advantage and higher capital cost than bag filters as a disadvantage.
  QUOTE [D-02-glass-bref-2013 p.218]: "Low pressure drop relative to bag filters, and so operating costs are relatively low [...] ESPs can involve higher capital costs than other systems such as bag filters"
- CLAIM: For electric furnaces and smaller conventional furnaces (<200 tonnes per day) the high capital cost of ESPs may lead operators to choose bag filters.
  QUOTE [D-02-glass-bref-2013 p.221]: "For electric furnaces and smaller conventional furnaces (<200 tonnes per day) the high capital costs may lead operators to choose alternative techniques, particularly bag filters."
- CLAIM: The NASU ESP (described in the emerging-techniques chapter) is reported at 80 – 90 % removal of total particle mass load for one modular filter and was tested in January 2009 on two traditional pot furnaces producing domestic glass.
  QUOTE [D-02-glass-bref-2013 p.428]: "The typical removal efficiency for the NASU ESP, consisting of one modular filter, is between 80 – 90 % of the total particle mass load. [...] The system was tested in January 2009 at Littala Nuutajärvi glass factory on two traditional pot furnaces producing domestic glass fired with liquefied petroleum gas burners."

## 1.8 High-temperature ceramic (candle) filters, sintered lamellar filters and HEPA filters

#### Ceramic sector and general design sources

- CLAIM: The BREF reports cleaning efficiencies of up to 99.99 per cent and clean gas below 1 mg/m3 for sintered lamellar filter elements.
  QUOTE [D-01-ceramic-bref-2007 p.180]: "With these filter elements, cleaning efficiencies of up to 99.99 per cent with clean gas concentrations of <1 mg/m3 are achievable"
- CLAIM: The BREF says sintered lamellar filters permit separation of wet dust such as that from spray glazing.
  QUOTE [D-01-ceramic-bref-2007 p.180]: "The utilisation of sintered lamellar filters permits the separation of wet dust arising, for example, in spray glazing."
- CLAIM: The BREF says sintered lamellar filters usually cost considerably more than bag filters to buy and run.
  QUOTE [D-01-ceramic-bref-2007 p.180]: "Usually the investment and operational costs of sintered lamellar filters are considerably higher than the costs for bag filters"
- CLAIM: EPA defines HEPA as 99.97% on 0.3 µm or larger and ULPA as 99.9995% on 0.12 µm or larger.
  QUOTE [D-17-epa-catc-hepa p.1]: "HEPA: 99.97% efficiency for the removal of 0.3 µm diameter or larger PM, ULPA: 99.9995% efficiency for the removal of 0.12 µm diameter or larger PM."
- CLAIM: EPA says HEPA/ULPA filters are installed as the final component downstream of other PM collectors such as ESPs or baghouses.
  QUOTE [D-17-epa-catc-hepa p.2]: "HEPA and ULPA filters are installed as the final component in a PM collection system, downstream from other PM collection devices such as electrostatic precipitators or baghouses."
- CLAIM: EPA says standard HEPA packs handle less than 0.10 up to 1.0 standard m3/s ("hundreds" to 2,000 scfm).
  QUOTE [D-17-epa-catc-hepa p.2]: "They may handle from less than 0.10 up to 1.0 standard cubic meters per second (sm3/sec) ((“hundreds” to 2,000 standard cubic feet per minute (scfm))"
- CLAIM: EPA gives HEPA temperature limits of about 93°C for standard cartridges, up to 200°C with appropriate media and sealant, and up to 537°C with ceramic or glass packing mechanical seals.
  QUOTE [D-17-epa-catc-hepa p.2]: "Standard cartridges can accommodate gas temperatures up to about 93°C (200°F).  With the appropriate filter media and sealant material, commercial HEPA filters can accept temperatures of up to 200°C (400°F).  HEPA filters with ceramic or glass packing mechanical seals can accept temperatures up to 537°C (1000°F)."
- CLAIM: EPA says humidity higher than 95% can cause HEPA filter media to plug and fail.
  QUOTE [D-17-epa-catc-hepa p.2]: "Humidity higher than 95%, however, can cause the filter media to plug, resulting in failure"
- CLAIM: EPA says the stream entering a HEPA filter must remain above the dew point of any condensable.
  QUOTE [D-17-epa-catc-hepa p.2]: "Therefore, the minimum temperature of the pollutant stream must remain above the dew point of any condensable in the stream."
- CLAIM: EPA gives a typical clean HEPA pressure drop of 25 mm water column, with a rise of 51 to 102 mm indicating the end of service life.
  QUOTE [D-17-epa-catc-hepa p.3]: "for a clean filter is 25 millimeters (mm) of water column (1 inches (in.) of water column).  An increase of the pressure drop in the range of 51 to 102 mm of water column (2 to 4 in. of water column) indicates the end of the service life of the filter"
- CLAIM: EPA says HEPA filters need pre-filtering, with a standard baghouse or cartridge filter required to take out PM above 2.5 µm.
  QUOTE [D-17-epa-catc-hepa p.3]: "Standard baghouse or cartridge filters are required to filter out PM greater than 2.5 µm in diameter."
- CLAIM: EPA says HEPA capital cost is significantly lower than a baghouse but O&M tends to be much higher.
  QUOTE [D-17-epa-catc-hepa p.3]: "significantly lower than for a baghouse, however, the O&M  cost tends to be much higher"
- CLAIM: A manufacturer paper (2008) gives low-density ceramic filter element sizes from 60mm outside diameter by 1 metre long up to 150mm by 3 metres.
  QUOTE [D-33-clearedge-cerafil-2008 p.2]: "produced in a variety of sizes from 60mm outside diameter and 1 metre long up to 150mm outside diameter and 3 metres long"
- CLAIM: The manufacturer lists as benefits of elevated-temperature filtration less gas dilution (smaller plant) and avoiding acid and water dew points.
  QUOTE [D-33-clearedge-cerafil-2008 p.2]: "Reduced requirement for gas dilution results in smaller plant - Acid and water dew points can be avoided thus minimising plant corrosion"
- CLAIM: The manufacturer attributes high efficiency to a protective dust layer that forms on the rigid element and is not disturbed by cleaning.
  QUOTE [D-33-clearedge-cerafil-2008 p.3]: "The rigidity of ceramic elements further promotes cake filtration since the protective dust layer is not compromised during cleaning."
- CLAIM: The manufacturer's float-glass trial table lists a face velocity of 0.02 m/s and pressure drop of about 1.75 kPa.
  QUOTE [D-33-clearedge-cerafil-2008 p.5]: "Face velocity m/s 0.02 Pressure drop KPa ~1.75"
- CLAIM: A 2024 open-access review says fabric filters are limited to 250◦C and ceramic filters are preferred for high-temperature filtration.
  QUOTE [D-34-gregorovicova-ceramic-filters-review-2024 p.2]: "Fabric filters have a temperature limitation of up to 250◦C (Li et al., 2021). For high-temperature filtration, ceramic filters are preferred"
- CLAIM: The review reports a SiC candle test on coal flue gas at 300–450◦C with face velocity 0.013 m/s, pressure drop 2420–2700 Pa, 99.98 % efficiency and outlet below 5 mg/m3.
  QUOTE [D-34-gregorovicova-ceramic-filters-review-2024 p.5]: "Coal-fired flue gas at 300–450◦C passed through the SiC membrane (SiC candle). [...] of flue gas of 0.8 m/min (0.013 m/s) [...] drop was relatively stable 2420–2700 Pa. Maximum allowable pressure drop was 4000 Pa. The filtration (retention) efficiency was 99.98 % and the concentration at the outlet was less than 5 mg/m3."
- CLAIM: The review relays supplier data that commercial ceramic candles resist up to 900◦C, generally operate up to 700◦C, and leave less than 2 mg/m3.
  QUOTE [D-34-gregorovicova-ceramic-filters-review-2024 p.13]: "tion at the outlet is less than 2 mg/m3. The temperature resistance of ceramic candles is up to 900◦C, and their operating flue gas temperature is generally up to 700◦C."
- CLAIM: The review says ceramic-candle filter units are in practice used on boilers of 150–3000 kW at flue gas temperatures of 400–700◦C.
  QUOTE [D-34-gregorovicova-ceramic-filters-review-2024 p.13]: "bustion of fuels in boilers with an output of 150–3000 kW and operate at an operating flue gas temperature of 400–700◦C"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): High-temperature (ceramic / candle) filters

- CLAIM: Conventional filter materials are limited to 120 – 180 °C, with some up to 250 °C (glass fibre).
  QUOTE [D-02-glass-bref-2013 p.235]: "Conventional filter materials have a temperature limit of 120 – 180 °C, with some materials up to 250 °C (glass fibre)."
- CLAIM: Ceramic or high-temperature wool candle filters made of aluminium-silicate materials can be applied up to 1000 °C.
  QUOTE [D-02-glass-bref-2013 p.235]: "The most common high-temperature filters used in other industries are ceramic or high-temperature wool candles for the removal of dust. These filters are made of aluminium-silicate materials and can be applied to temperatures up to 1000 °C."
- CLAIM: High-temperature filters were used successfully on some stone wool cupolas but are no longer used because of high costs or plant closure.
  QUOTE [D-02-glass-bref-2013 p.235]: "High-temperature filters have been used successfully for abating emissions from some stone wool cupolas but are no longer used due to either high costs or the plant having shut down."
- CLAIM: Dust concentrations of <10 mg/Nm3 have been reported with high-temperature ceramic filters.
  QUOTE [D-02-glass-bref-2013 p.235]: "Dust concentrations of <10 mg/Nm3 have been reported with the application of high temperature ceramic filters."
- CLAIM: The BREF lists filtration efficiency up to 99.9 % as an advantage of high-temperature filters, and high maintenance/repair costs and low chemical resistance to HF at high humidity and low temperatures as disadvantages.
  QUOTE [D-02-glass-bref-2013 p.236]: "High filtration efficiency; up to 99.9 % [...] High costs for maintenance and damage repairs [...] Low chemical resistance to HF at high humidity and low temperatures"
- CLAIM: (Emerging technique) Ceramic filters are warranted to <10 mg/Nm3 particulate and in practice reach <2 mg/Nm3; removal efficiencies of >90 % for HCl and >80 % for SOX have been reported with them.
  QUOTE [D-02-glass-bref-2013 p.426]: "Ceramic filters are warranted to reduce particulate emissions to <10 mg/Nm3. In practice, plants utilising ceramic filters reach concentrations of <2 mg/Nm3 when operating correctly. [...] Removal efficiencies of >90 % for HCl, >80 % for SOX and about 80 % for NOX have been reported"
- CLAIM: Ceramic filter elements are rated up to 900 °C, but most systems are operated at up to around 450 °C, the maximum for carbon steel plant construction.
  QUOTE [D-02-glass-bref-2013 p.426]: "Ceramic filter elements are rated for operations of up to 900 °C while catalytic ceramic filters are rated for operations of up to 400 °C, above which the effectiveness of the catalyst can be reduced. In practice, most systems based on ceramic filter elements are operated at temperatures of up to a maximum of around 450 °C, which is the maximum temperature for carbon steel construction of the plant."
- CLAIM: Sodium bicarbonate is the preferred sorbent with ceramic filter elements, with lime-based absorbents usable where superior, for instance for HF scrubbing.
  QUOTE [D-02-glass-bref-2013 p.426]: "Sodium bicarbonate is the preferred sorbent for use with ceramic filter elements. Lime-based absorbents can also be employed where the conditions are considered superior to sodium bicarbonate, for instance for HF scrubbing."
- CLAIM: A ceramic filter was applied on a conventional borosilicate glass furnace in the UK, but that installation is no longer in operation.
  QUOTE [D-02-glass-bref-2013 p.426]: "An application of ceramic filters was done a few years ago on a conventional borosilicate glass furnace in the UK; the installation is no longer in operation."

## 1.9 Activated carbon

#### Ceramic sector and general design sources

- CLAIM: The Ceramic BREF treats activated carbon filters only as a VOC technique for low off-gas volumes, requiring particulate and droplets to be removed first.
  QUOTE [D-01-ceramic-bref-2007 p.201]: "Activated carbon filters are only suited for cleaning low off-gas volumes of volatile organic compounds (VOC)"
- CLAIM: (same section) pre-cleaning requirement.
  QUOTE [D-01-ceramic-bref-2007 p.201]: "Particulate matter and droplets have to be eliminated from the gas stream prior to the carbon filter."

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Activated carbon injection (ACI) — mercury / dioxins

- CLAIM: The clay ceramics rule's operating limit for a kiln with ACI is a 3-hour block average carbon flow rate at or above that set in the Hg and dioxin/furan tests.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "3. Tunnel or roller kiln equipped with an ACI system. Maintain the 3-hour block average carbon flow rate at or above the highest average carbon flow rate established during the Hg and dioxin/furan performance tests in which compliance was demonstrated."
- CLAIM: EPA rejected beyond-the-floor mercury control for existing brick kilns at an estimated $74,000 per pound of additional Hg removed.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75638]: "cost an additional $9.25 million per year (2011 dollars), for a cost effectiveness of $148,000,000 per ton of total additional Hg removed ($74,000 per pound of additional Hg removed)"
- CLAIM: EPA rejected beyond-the-floor non-mercury metals control for existing brick kilns at an estimated $7,960,000 per ton of additional metals removed.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75638]: "cost an additional $22.8 million per year (2011 dollars), for a cost effectiveness of $7,960,000 per ton of total additional non-Hg HAP metals removed"

## 1.10 Glaze spray booth controls

#### Ceramic sector and general design sources

- CLAIM: The BREF gives a glazing emission factor of about 0.5 g dust/kg processed glaze (uncleaned), an emission flowrate of about 5 Nm3 air/kg glaze, and an off-gas flow up to 7000 m3/h at approx. 30 ºC.
  QUOTE [D-01-ceramic-bref-2007 p.145]: "The emission flowrate is about 5 Nm3 air/kg processed glaze and the emission factor is about 0.5 g dust/kg processed glaze, referring to uncleaned off-gas. The off-gas flow is up to 7000 m3/h at a temperature of approx. 30 ºC."
- CLAIM: AP-42 lists ceramic glaze spray booth filterable PM at 19 lb/ton of glaze uncontrolled and 1.8 with a wet scrubber, and lead at 3.0 lb/ton uncontrolled (ND with the scrubber).
  QUOTE [D-08-ap42-11-07-ceramic-products p.9]: "uncontrolledj with wet scrubberk 19 1.8 E D 3.0 ND E NA"
- CLAIM: The uncontrolled spray-booth test used a glaze containing about 24 percent lead oxide.
  QUOTE [D-08-ap42-11-07-ceramic-products p.9]: "Emission factor units are lb of pollutant per ton of glazed used. Glaze contains about 24 percent lead oxide."
- CLAIM: AP-42 says venturi scrubbers and fabric filters are used to control emissions from granulation (spray dryers) and from glaze preparation and application.
  QUOTE [D-08-ap42-11-07-ceramic-products p.7]: "scrubbers and fabric filters are used to control emissions from granulation (spray dryers) and from [...] glaze preparation and application."
- CLAIM: AP-42 states that emissions from ceramic kilns generally are uncontrolled.
  QUOTE [D-08-ap42-11-07-ceramic-products p.8]: "Emissions from kilns generally are uncontrolled."

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Glaze spray booth controls (overspray PM / metals)

- CLAIM: The area-source rule lists wet scrubbers, fabric filters, water curtains and water-wash systems as the control devices in use on glaze spray booths.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "Examples of APCD currently used on glaze spray booths include, but are not limited to, wet scrubbers, fabric filters, water curtains, and water-wash systems."
- CLAIM: A water curtain draws the exhaust through a continuous curtain of moving water to remove suspended particulate.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "Water curtain means an APCD that draws the exhaust stream through a continuous curtain of moving water to remove suspended particulate. A water curtain may also be called a drip curtain or waterfall."
- CLAIM: A water-wash system uses baffles to turn the upward exhaust through a chamber with downward water flow.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "Water-wash system means an APCD that uses a series of baffles to redirect the upward exhaust stream through a water wash chamber with downward water flow to remove suspended particulate."
- CLAIM: HVLP spray equipment is defined as operating at 0.1 to 10 psi atomizing pressure and 15 to 30 cfm of air to minimize overspray and bounce back.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "operates at low atomizing air pressure (0.1 to 10 pounds per square inch (psi) at the air nozzle) and uses 15 to 30 cubic feet per minute (cfm) of air to minimize the amount of overspray and bounce back"
- CLAIM: For a glaze spray operation with a wet scrubber, the major-source rule sets 3-hour-block minimums for scrubber pressure drop and liquid flow rate based on the PM test.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "7. Glaze spray operation equipped with a WS. a. Maintain the average scrubber pressure drop for each 3-hour block period at or above the average pressure drop established during the PM performance test in which compliance was demonstrated; and b. Maintain the average scrubber liquid flow rate for each 3-hour block period at or above the average scrubber liquid flow rate established during the PM performance test in which compliance was demonstrated."
- CLAIM: For a glaze spray operation with a water curtain, the major-source rule requires daily verification of water flow and an annual interior inspection.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "8. Glaze spray operation equipped with a water curtain. a. Conduct daily inspections to verify the presence of water flow to the wet control system; and b. Conduct annual inspections of the interior of the control equipment (if applicable) to determine the structural integrity and condition of the control equipment."
- CLAIM: For a glaze spray operation with baffles, the major-source rule requires only an annual visual check that the baffles are in place.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "9. Glaze spray operation equipped with baffles Conduct an annual visual inspection of the baffles to confirm the baffles are in place."
- CLAIM: EPA stated that glaze applied by flow (curtain) coating or waterfall rather than spraying has little to no air emissions of non-mercury metals.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75656]: "Glaze applied using a flow (curtain) coating or waterfall method rather than using an aerosol spraying method would have little to no air emissions of non-Hg HAP metals."

## 1.11 Hot-end tin (and titanium) coating hood exhaust on container glass lines

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Hot-end coating (tin tetrachloride / organotin / titanium) hood exhaust

- CLAIM: Hot-end coating uses tin tetrachloride, monobutyltin trichloride or titanium tetrachloride; emissions are HCl, oxychlorides, tin and titanium oxides as fine particulates, and unreacted coating material.
  QUOTE [D-02-glass-bref-2013 p.304]: "The most common materials used are anhydrous tin tetrachloride (SnCl4), monobutyltintrichloride (C4H9SnCl3) and anhydrous titanium tetrachloride (TiCl4). The emissions consist of HCl, oxychlorides, tin and titanium oxides (SnO2, TiO2) as fine particulates, and any unreacted coating materials."
- CLAIM: Typical unabated hood exhaust from tin chloride coating contains gaseous chlorides of 15 – 300 mg/Nm3 as HCl, total particulate matter of 5 – 50 mg/Nm3 and tin of 1 – 30 mg/Nm3 as Sn (gaseous + particulate).
  QUOTE [D-02-glass-bref-2013 p.135]: "Table 3.19: Typical unabated emission values from surface coating activities with tin chloride for container glass Typical emission concentrations Typical emission factors Pollutant mg/Nm3 g/tonne melted glass Gaseous chlorides, as HCl 15 – 300 3 – 30 Total particulate matter 5 – 50 1 – 70 Tin, as Sn (gaseous + particulate) 1 – 30 0.2 – 0.8"
- CLAIM: Where hot-end coating emissions are treated separately, typical levels are <10 mg/Nm3 particulate, <5 mg/Nm3 Sn and <30 mg/Nm3 HCl.
  QUOTE [D-02-glass-bref-2013 p.135]: "where the emissions from hot-end surface coating are treated separately, the typical concentration levels are <10 mg/Nm3 for particulate matter, <5 mg/Nm3 for Sn and <30 mg/Nm3 for HCl."
- CLAIM: Hot-end coating waste gases are handled in four ways, including separate secondary treatment (wet scrubbing or dry scrubbing and filtration) and combining with furnace waste gas upstream of the scrubber and filter.
  QUOTE [D-02-glass-bref-2013 p.304]: "extracted and treated by secondary techniques, e.g. wet scrubbing or dry scrubbing and filtration [...] combined with the waste gas from the furnace upstream of the scrubber and filter system"
- CLAIM: Combining with furnace waste gas upstream of the air pollution control system is the most frequent practice: 25 out of 31 abatement installations in a survey of 125 plants.
  QUOTE [D-02-glass-bref-2013 p.304]: "From an investigation concerning a total number of 125 plants, 25 out of 31 abatement installations for the treatment of hot-end coating waste gases were reported to be using this technique."
- CLAIM: With new-generation hoods, untreated hot-end emissions can be below 5 mg/Nm3 metal compounds and below 30 mg/Nm3 HCl.
  QUOTE [D-02-glass-bref-2013 p.304]: "with the application of new generation hoods and distribution systems, emissions can be reduced below 5 mg/Nm3 metal compounds and below 30 mg/Nm3 HCl."
- CLAIM: For hot-end exhaust, wet scrubbers reduce gaseous emissions but their effectiveness on fine dusts is limited by pressure drop.
  QUOTE [D-02-glass-bref-2013 p.304]: "wet scrubbers can be effective in reducing gaseous emissions but their effectiveness in treating fine dusts is limited by the pressure drop across the system."
- CLAIM: A bag filter followed by a packed bed scrubber, or a venturi followed by a packed bed scrubber, is expected to reduce HCl to <10 mg/Nm3, but removal of particulate matter and total metals is described as quite low because of the fine particles and the chemistry of tin/titanium chloride reaction products.
  QUOTE [D-02-glass-bref-2013 p.304]: "If further reductions are necessary, then either a bag filter followed by a packed bed scrubber, or a venturi scrubber followed by packed bed scrubber could be used. These techniques could be expected to reduce [...] HCl to <10 mg/Nm3, but the efficiency for the removal of particulate matter and total metals is quite low due to the fine particles and the peculiar chemical properties of the reaction products generated by the application of tin or titanium chlorides."
- CLAIM: In a limited number of cases wet scrubbers are used on hot-end coating exhaust to remove tin, organotin compounds and chlorides, in addition to or instead of combining with furnace flue gas.
  QUOTE [D-02-glass-bref-2013 p.298]: "In a limited number of cases, wet scrubbers are used to treat the flue-gases from hot-end coating installations in the container glass industry to remove tin, organotin compounds and chlorides from the waste gases."
- CLAIM: Where dust collected from combined hot-end/furnace treatment is recycled, build-up of chloride and metals may limit recycling.
  QUOTE [D-02-glass-bref-2013 p.304]: "Where the collected material is recycled, consideration may have to be given to the effects of metals on the glass and to the build-up of chloride and metals and their effect on the system. These considerations may limit the recycling of the dust in some cases."
- CLAIM: In an on-line flat glass tin oxide coating example, waste gas passes a high-temperature reactor to oxidise tin compounds, an ESP removes the solid tin oxide and a packed bed chemical scrubber removes halides.
  QUOTE [D-02-glass-bref-2013 p.305]: "the waste gases, which contain halides and tin compounds, are passed through a high-temperature reactor to oxidise the tin compounds. The solid tin oxide is removed by an electrostatic precipitator and the halides are removed in a packed bed chemical scrubber."
- CLAIM: That reactor + ESP + packed bed system achieved particulates 15 mg/Nm3, hydrogen chloride 5 mg/Nm3, HF <1 mg/Nm3 and metals <5 mg/Nm3.
  QUOTE [D-02-glass-bref-2013 p.305]: "particulates 15 mg/Nm3 [...] hydrogen chloride   5 mg/Nm3 [...] fluorine and its gaseous compounds as HF  <1 mg/Nm3 [...] metals <5 mg/Nm3."
- CLAIM: For such coating exhaust the BREF says a bag filter is likely to give lower emissions (1 – 5 mg/Nm3) than an ESP.
  QUOTE [D-02-glass-bref-2013 p.305]: "dust abatement equipment consisting of a bag filter or ESP, although a bag filter is likely to give lower emissions (1 – 5 mg/Nm3)"
- CLAIM: BAT 22 for tin, organotin or titanium hot-end coating includes combining the coating exhaust with furnace flue gas upstream of dry or semi-dry scrubbing plus filtration, or applying a secondary technique such as wet scrubbing or dry scrubbing plus filtration.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.2.6 BAT 22]: "When tin, organotin or titanium compounds are used for hot-end coating operations, BAT is to reduce emissions by using one or a combination of the following techniques: [...] combination with the flue gases from the melting furnace, upstream of a secondary abatement system (dry or semi-dry scrubbing plus filtration system) [...] Applying a secondary technique, e.g. wet scrubbing, dry scrubbing plus filtration"
- CLAIM: BAT-AELs for separately treated hot-end coating exhaust are dust < 10, titanium compounds < 5 as Ti, tin compounds including organotin < 5 as Sn, and HCl < 30 mg/Nm3.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.2.6 Table 12]: "Dust < 10 Titanium compounds expressed as Ti < 5 Tin compounds, including organotin, expressed as Sn < 5 Hydrogen chloride, expressed as HCl < 30"

## 1.12 Frit and lead-glass furnaces

#### AP-42 and UK guidance

- CLAIM: AP-42 says frit-furnace emissions can be minimised by controlling the rate and duration of heating to prevent volatilization of the more fusible charge materials.
  QUOTE [D-07-ap42-11-14-frit p.3]: "Emissions from the furnace can be minimized by careful control of the rate and duration of raw material heating, to prevent volatilization of the more fusible charge materials."
- CLAIM: UK guidance PG3/4(04) names a wet scrubber as the abatement for particulate matter and metals in glass and enamel frit furnace flue gas.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.19]: "Glass and enamel frit furnace flue gas. Particulate matter and metals. Abatement • wet scrubber"
- CLAIM: PG3/4's change table says scrubber plant for frit furnaces is needed to meet BAT.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.24]: "Scrubber plant for frit furnaces. Needed to meet BAT."
- CLAIM: For batch lead glass furnaces PG3/4 gives closed pots with mouth stoppers and fill procedures, or open pots abated by bag filters or scrubbers.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.19]: "For batch lead glass furnaces: Closed pot design. Use of furnace mouth stoppers. Procedures to control batch fill operation. Or: Open pot with abatement: • bag filters or scrubbers"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Frit furnaces

- CLAIM: Frit furnaces are very small compared with other glass furnaces; only a few exceed 20 tonnes per day, and all are natural gas-fired.
  QUOTE [D-02-glass-bref-2013 p.188]: "Frits furnaces are normally very small compared to other furnaces used in the glass industry. Only a few individual furnaces have a capacity exceeding 20 tonnes per day. All existing furnaces are natural gas-fired, and there are no known examples of electrical melting on a commercial scale."
- CLAIM: Continuous furnaces dominate the ceramic frits industry and discontinuous furnaces are rarely used.
  QUOTE [D-02-glass-bref-2013 p.102]: "Continuous melting furnaces are mostly used in the ceramic frits industry, while discontinuous furnaces are rarely used."
- CLAIM: Frit furnace flue gas, after the heat exchanger, is still too hot for the abatement unit (normally a bag filter), so fresh air is added for cooling.
  QUOTE [D-02-glass-bref-2013 p.102]: "After the heat exchanger, the temperature of the flue-gases is still too high for entering a depollution unit (normally a bag filter), therefore an addition of fresh air is necessary for cooling."
- CLAIM: Flue gases from several frit furnaces are usually collected to a single abatement system or grouped by batch formulation.
  QUOTE [D-02-glass-bref-2013 p.102]: "In most cases, the flue-gases released by the melting furnaces are collected to a single depollution system or they are grouped, on the basis of the characteristics of the batch formulations, to a number of depollution units present at the installation."
- CLAIM: Frit plants are normally fitted with filtration systems, so dust emissions depend on the abatement efficiency.
  QUOTE [D-02-glass-bref-2013 p.185]: "Dust emissions depend on the efficiency of the abatement system applied, since production plants are normally fitted with filtration systems."
- CLAIM: Typical frit furnace emission levels (at 15 % O2, for 20 tonnes/day capacities) are dust <40, HCl <10, HF <5, metals Group 1+2 <5 and Group 1 <1 mg/Nm3.
  QUOTE [D-02-glass-bref-2013 p.185]: "Dust  <40 <0.2 Nitrogen oxides (as NO2) 1600 (3) 12 (3) Sulphur oxides (as SO2) <200 <1 Chlorides (HCl) <10 <0.050 Fluorides (HF) <5 <0.025 Metals (Group 1+2) <5 <0.025 Metals (Group 1) <1 <0.01 (1) Data refer to production capacities of [...] 20 tonnes/day. (2) Emission concentrations refer to an oxygen concentration of 15 %."
- CLAIM: Some frit processes, particularly enamel frits, use raw materials containing lead or other heavy metals.
  QUOTE [D-02-glass-bref-2013 p.185]: "some frit processes involve the use of raw materials which contain lead or other heavy metals, particularly for enamel frits."
- CLAIM: For enamel frits, fluoride in the batch cannot generally be reduced enough to match the emission levels achieved by scrubbing.
  QUOTE [D-02-glass-bref-2013 p.302]: "The fluoride in the batch cannot, generally, be reduced sufficiently to achieve emission levels comparable with scrubbing techniques or other types of frits."
- CLAIM: For frits dry milling and dry packaging areas, the BREF says the most effective dust control is likely extraction followed by a bag filter.
  QUOTE [D-02-glass-bref-2013 p.329]: "dust control measures may be necessary if dry milling is carried out and potentially in dry product packaging areas. The most effective technique is likely to be extraction followed by a bag filter system."
- CLAIM: BAT 71 for frits is an ESP or bag filter, with BAT-AEL dust < 10 – 20 mg/Nm3 (< 0,05 – 0,15 kg/tonne).
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.9.1 Table 61]: "BAT is to reduce dust emissions from the waste gases of the melting furnace by means of an electrostatic precipitator or a bag filter system. [...] Dust < 10 – 20 < 0,05 – 0,15"
- CLAIM: BAT 74 for frits includes dry or semi-dry scrubbing in combination with a filtration system; BAT-AELs are HCl < 10 and HF < 5 mg/Nm3.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.9.4 Table 64]: "Dry or semi-dry scrubbing, in combination with a filtration system The technique is generally applicable [...] Hydrogen chloride, expressed as HCl < 10 < 0,05 Hydrogen fluoride, expressed as HF < 5 < 0,03"
- CLAIM: BAT-AELs for metals from frit furnaces are < 1 mg/Nm3 for Σ(As, Co, Ni, Cd, Se, CrVI) and < 5 mg/Nm3 for the wider sum that adds Sb, Pb, CrIII, Cu, Mn, V, Sn.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.9.5 Table 65]: "Σ (As, Co, Ni, Cd, Se, CrVI) < 1 < 7,5 × 10–3 Σ (As, Co, Ni, Cd, Se, CrVI, Sb, Pb, CrIII, Cu, Mn, V, Sn) < 5 < 37 × 10–3"
- CLAIM: The footnote to the frits metals BAT-AEL states the levels are the sum of metals in both solid and gaseous phases.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU footnote 184]: "(184)  The levels refer to the sum of metals present in the flue-gases in both solid and gaseous phases."
- CLAIM: BAT-AELs for frit furnaces are referenced to 15 % oxygen by volume.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU Table 1]: "Frit melting furnaces mg/Nm3 or kg/tonne melted frit Concentrations refer to 15 % oxygen by volume."
- CLAIM: BAT-AELs for separately treated frit downstream (milling/packaging) exhaust are dust 5 – 10 mg/Nm3 with metals < 1 and < 5 mg/Nm3 for the two metal sums.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.9.6 Table 66]: "Dust 5 – 10 Σ (As, Co, Ni, Cd, Se, CrVI) < 1 (187) Σ (As, Co, Ni, Cd, Se, CrVI, Sb, Pb, CrIII, Cu, Mn, V, Sn) < 5 (187)"

## 1.13 Small, intermittent and batch kilns and furnaces: what is documented

See also section 2.2 (US rule treatment of periodic kilns) and section 2.3 (US area sources).

#### Ceramic sector and general design sources

- CLAIM: The Ceramic BREF says intermittent kilns are mainly used for smaller-scale manufacture of specialised products.
  QUOTE [D-01-ceramic-bref-2007 p.53]: "Intermittent kilns are mainly used for smaller scale manufacture of specialised products"
- CLAIM: The BREF says shuttle kilns for household ceramics emit higher quantities of gaseous fluorine compounds between 800 and 1150 ºC and have flue-gas flows of 5000 to 20000 m3/h.
  QUOTE [D-01-ceramic-bref-2007 p.150]: "fluorine compounds are emitted at temperatures of between 800 and 1150 ºC and their flue-gas volume flows amount from 5000 to 20000 m3/h"
- CLAIM: BREF Table 3.42 lists sanitaryware shuttle-kiln raw gas with values of 40 for dust, 80 for HCl and 90 for HF in mg/m3 (the comparison symbol before each value is garbled as "J" in the extracted text), against 1 – 20, 1 – 25 and 1 – 30 for tunnel kilns.
  QUOTE [D-01-ceramic-bref-2007 p.155]: "Dust 1 – 20 J 40 [...] stated as HCl 1 – 25 J 80 [...] stated as HF 1 – 30 J 90"
- CLAIM: The BREF's example of a shuttle kiln firing electrical insulators had no flue-gas cleaning system.
  QUOTE [D-01-ceramic-bref-2007 p.159]: "The kiln (see also Section 2.3.8) is not equipped with a flue-gas cleaning system"
- CLAIM: That uncontrolled shuttle kiln emitted HF at 11.3 mg/m3 (82 g/h).
  QUOTE [D-01-ceramic-bref-2007 p.159]: "Inorganic gaseous fluorine compounds stated as HF 11.3 82"
- CLAIM: Shuttle kilns firing electrical insulators are listed with raw-gas HF up to 120 mg/m3 and dust of 20 – 30 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.159]: "Dust 20 – 30 up to 600 [...] stated as HF up to 120 up to 2400"
- CLAIM: For whiteware kilns with a net rated thermal input of less than 2 MW, SG7's emission table lists a particulate provision of "No visible emissions", checked by operator observations at least daily.
  QUOTE [D-29-uk-sg7-ceramics-2007 p.15]: "Kilns with a net rated thermal input of less than 2 MW No visible emissions Operator observations At least daily"
- CLAIM: SG7 says fluoride from whiteware kilns is controlled by in-furnace process optimisation or by scrubbers.
  QUOTE [D-29-uk-sg7-ceramics-2007 p.24]: "Fluoride emissions are controlled by in furnace process optimisation or by the use of scrubbers."
- CLAIM: SG7 says kilns at 10-30 mg/m³ fluoride before optimisation are reasonably likely to get below 10 mg/m³ with primary measures.
  QUOTE [D-29-uk-sg7-ceramics-2007 p.25]: "Kilns which have emissions in the range 10-30 mg/m³ before any process optimisation measures have been taken are reasonably likely to achieve an emission limit value of below 10 mg/m³ when such measures are applied, but this is not guaranteed."
- CLAIM: SG7 does not expect any plant to reach 10 mg/m³ by primary measures from a starting point over 50 mg/m³.
  QUOTE [D-29-uk-sg7-ceramics-2007 p.25]: "It is not envisaged that any plant would achieve 10 mg/m³ or below from a starting point over 50 mg/m³"
- CLAIM: EPA's venturi fact sheet states the general rule that small units on low-concentration streams cost much more per unit flow than large units on heavily loaded streams.
  QUOTE [D-12-epa-catc-venturi-scrubber p.2]: "smaller units controlling a low concentration waste stream will be much more expensive (per unit volumetric flow rate) than a large unit cleaning a high pollutant load flow"
- CLAIM: The Ceramic BREF makes the same statement for wet dust separators.
  QUOTE [D-01-ceramic-bref-2007 p.181]: "As a rule, smaller units controlling a low concentration off-gas stream will be much more expensive (per unit flowrate) than a large unit cleaning high pollutant load flow."

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Small furnaces, discontinuous/pot furnaces, electric melting: scale and cost

- CLAIM: The BREF says relative abatement costs are generally higher for small tableware furnaces below 80 tonnes/day than for large furnaces.
  QUOTE [D-02-glass-bref-2013 p.209]: "for small furnaces, in particular for small or very small tableware (domestic glass) furnaces below 80 tonnes/day producing high quality soda-lime glassware where the metal content of the emissions is very low, relative costs (costs per Nm3 of flue-gas treated or per tonne of melted glass) are generally higher than for large furnaces"
- CLAIM: For domestic glass, a bag filter plus dry scrubbing stage costs EUR 0.77 to 1.15 million for furnaces of 30 – 200 tonnes/day.
  QUOTE [D-02-glass-bref-2013 p.231]: "The total investment costs for an air pollution control system (bag filter + dry scrubbing stage) may vary between EUR 0.77 and 1.15 million, depending on the size of the furnace (30 – 200 tonnes/day)."
- CLAIM: Specific costs of bag filter + dry scrubbing for domestic glass run from EUR 3.8 to 13.8 per tonne of glass, the higher value for a 30 t/d furnace.
  QUOTE [D-02-glass-bref-2013 p.231]: "The specific costs per tonne of melted glass may vary between EUR 3.8 and 13.8, depending mainly on the size of the furnace: the lower value being associated with larger furnaces and the higher value with a 30 t/d furnace."
- CLAIM: The cost table lists a 30 TPD tableware furnace bag filter plus dry scrubber at EUR 771 000 investment and EUR 12.85 per molten tonne with filter dust recycling.
  QUOTE [D-02-glass-bref-2013 p.447]: "Tableware furnace – 30 TPD with filter dust recycling 771 000 99 600 64 500 12.85"
- CLAIM: For small furnaces of <40 tonnes/day, specific costs are estimated at EUR 10 – 14 per tonne with bag filters and EUR 15 to 17 with ESPs.
  QUOTE [D-02-glass-bref-2013 p.295]: "For small furnaces, with capacity <40 tonnes/day, the estimated specific costs are expected to be in the range of EUR 10 – 14 per tonne melted glass with the use of bag filters and between EUR 15 and 17 per tonne melted glass with the use of electrostatic precipitators."
- CLAIM: In cold-top electric melters dust is much lower and arises almost exclusively from batch carryover, since there is no high-temperature combustion atmosphere to drive reactive volatilisation.
  QUOTE [D-02-glass-bref-2013 p.207]: "In cold top electric melters, the emissions of dust are much lower and arise almost exclusively from batch material carryover. The absence of the high temperature combustion atmosphere precludes the formation of particulate matter by reactive volatilisation."
- CLAIM: With electric melting the low waste gas volume greatly reduces the cost of downstream abatement and the small amount of collected dust can be readily recycled.
  QUOTE [D-02-glass-bref-2013 p.196]: "Due to the low waste gas volumes associated with the technique, the cost of any downstream abatement equipment is greatly reduced and the low volumes of collected dust can be readily recycled."
- CLAIM: Electric melting is commonly used for potentially highly volatile, polluting glasses such as lead crystal and opal glass.
  QUOTE [D-02-glass-bref-2013 p.198]: "The technique is commonly used for the production of potentially highly volatile, polluting glasses (e.g. lead crystal and opal glass) and for high value added products."

# PART 2 — REGULATORY REQUIREMENTS

## 2.1 European Union (and UK statutory guidance; IFC/World Bank guideline values)

#### Ceramic Manufacturing BREF, August 2007 (D-01) — adopted reference document

- CLAIM: The Ceramic BREF's generic BAT lists heavy metals among the gaseous compounds from kiln flue-gases to be reduced by primary measures/techniques.
  QUOTE [D-01-ceramic-bref-2007 p.234]: "BAT is to reduce the emissions of gaseous compounds (i.e. HF, HCl, SOX, VOC, heavy metals) from flue-gases of kiln firing processes by applying one or a combination of the following primary measures/techniques"
- CLAIM: The BREF's secondary BAT for gaseous inorganic compounds from kilns is one of cascade-type packed bed adsorbers or dry flue-gas cleaning with a filter (bag filter or ESP).
  QUOTE [D-01-ceramic-bref-2007 p.234]: "a) cascade-type packed bed adsorbers (see Section 4.3.4.1) b) dry flue-gas cleaning with a filter (bag filter or electrostatic precipitator, see Section 4.3.4.3)"
- CLAIM: BAT-AELs for kiln flue-gas (daily average) are fluoride as HF 1 – 10 mg/m3 and chloride as HCl 1 – 30 mg/m3 (the trailing "2)" and "3)" in the quote are footnote markers).
  QUOTE [D-01-ceramic-bref-2007 p.235]: "Fluoride stated as HF mg/m3 1 – 102) Chloride stated as HCl mg/m3 1 – 303)"
- CLAIM: The dust BAT-AEL with dry flue-gas cleaning with a filter is less than 20 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.233]: "By applying dry flue-gas cleaning with a filter (see Section 4.3.4.3), a dust emission level of less than 20 mg/m3 in the cleaned flue-gas is BAT (BAT AEL)."
- CLAIM: The dust BAT-AEL with cascade-type packed bed adsorbers is less than 50 mg/m3.
  QUOTE [D-01-ceramic-bref-2007 p.234]: "By applying cascade-type packed bed adsorbers (see Section 4.3.4.1), a dust emission level of less than 50 mg/m3 in the cleaned flue-gas is BAT (BAT AEL)."
- CLAIM: The generic BAT for kiln dust is 1 – 20 mg/m3 as the daily average value, by a combination of primary measures/techniques.
  QUOTE [D-01-ceramic-bref-2007 p.233]: "processes to 1 – 20 mg/m3 as the daily average value by applying a combination of the following primary measures/techniques"
- CLAIM: For wall and floor tiles, BAT is kiln dust of 1 – 5 mg/m3 (daily average) using dry flue-gas cleaning with a bag filter, which is also used to remove fluoride.
  QUOTE [D-01-ceramic-bref-2007 p.238]: "processes to 1 – 5 mg/m3, as the daily average value, by applying dry flue-gas cleaning with a bag filter (see Section 4.3.4.3), also used for the removal of fluoride"
- CLAIM: For wall and floor tiles, BAT for HF from kiln flue-gases is 1 to 5 mg/m3 as the daily average, e.g. by dry flue-gas cleaning with a bag filter (the en dash between "1" and "5" falls at a line break in the extracted text and is elided in the quote).
  QUOTE [D-01-ceramic-bref-2007 p.239]: "BAT is to reduce the emissions of HF from the flue-gases of kiln firing processes to 1 [...] 5 mg/m3, as the daily average value, by applying, e.g. dry flue-gas cleaning with a bag filter"
- CLAIM: For table- and ornamentalware, sanitaryware and technical ceramics, the sector BAT for kiln gaseous inorganic compounds is module adsorbers, especially below 18000 m3/h when other inorganic compounds and dust are low.
  QUOTE [D-01-ceramic-bref-2007 p.239]: "firing processes by applying module adsorbers (see Section 4.3.4.2), especially for lower flue-gas flowrates (below 18000 m3/h) and when raw gas concentrations of inorganic compounds other than HF (SO2, SO3, HCl) and of dust are low"
- CLAIM: The sector BAT for channelled dust from spray glazing is bag filters or sintered lamellar filters (quoted from one sector section; the same wording recurs in the tile, household ceramics, sanitaryware and technical ceramics sections).
  QUOTE [D-01-ceramic-bref-2007 p.240]: "as the half hourly average value, by applying bag filters (see Section 4.2.3.2) or sintered lamellar filters (see Section 4.2.3.3)"
- CLAIM: BAT-AELs for waste water discharges include lead 0.3 mg/l, zinc 2.0 mg/l and cadmium 0.07 mg/l (2 hours composite sample).
  QUOTE [D-01-ceramic-bref-2007 p.235]: "Lead (Pb) mg/l 0.3 Zinc (Zn) mg/l 2.0 Cadmium (Cd) mg/l 0.07"
- CLAIM: Italian emission factors in the BREF for tile firing show lead compounds of 0 – 0.1 g/kg uncontrolled against 0.001 – 0.01 g/kg controlled (row order: flowrate, dust UC, dust C, lead UC, lead C, HF UC, HF C).
  QUOTE [D-01-ceramic-bref-2007 p.146]: "Firing 3 – 6 0.1 – 0.5 0.01 – 0.02 0 – 0.1 0.001 – 0.01 0.1 –  0.5 0.01 –  0.05"
- CLAIM: The BREF's emerging-techniques chapter reports lead-free glaze formulations based on alkali boron silicates developed in the tableware sector.
  QUOTE [D-01-ceramic-bref-2007 p.247]: "Lead-free glaze formulations based on alkali boron silicates have been developed by a tableware"

#### CER BREF Final Draft, April 2026 (D-37) — a draft, not adopted

- CLAIM: The April 2026 document describes itself as a working draft that is not an official publication of the European Union.
  QUOTE [D-37-cer-bref-final-draft-2026 p.5]: "This document is a working draft of the Bureau for Research on Industrial Transformation and Emissions (EU-BRITE) (of the Commission’s Joint Research Centre). It is not an official publication of the European Union"
- CLAIM: Its scope is ceramic manufacture above 75 tonnes per day and/or with kiln capacity exceeding 4 m3 and setting density exceeding 300 kg/m3.
  QUOTE [D-37-cer-bref-final-draft-2026 p.31]: "(a) a production capacity exceeding 75 tonnes per day; and/or (b) a kiln capacity exceeding 4 m3 and a setting density per kiln exceeding 300 kg/m3."
- CLAIM: Draft BAT 18.1 (dust and metals from firing) lists fabric filter, electrostatic precipitator and dry scrubbing with a filter as the secondary techniques.
  QUOTE [D-37-cer-bref-final-draft-2026 p.692]: "Secondary techniques e. Fabric filter See Section 5.1.11.2. Generally applicable. [...] f. Electrostatic precipitator [...] g. Dry scrubbing with a filter"
- CLAIM: The draft BAT 18.1 table says dry scrubbing with a filter primarily targets acidic gases and that its final filtration stage reduces dust.
  QUOTE [D-37-cer-bref-final-draft-2026 p.693]: "This technique primarily targets acidic gaseous emissions. The final filtration stage reduces dust emissions."
- CLAIM: Draft dust BAT-AELs for firing are 3 – 4 mg/Nm3 for new plants and 4 – 10 for existing plants.
  QUOTE [D-37-cer-bref-final-draft-2026 p.693]: "plants) 3 – 4 mg/Nm3 Dust (existing plants) 4 – 10 (2)"
- CLAIM: A footnote allows the upper end to be up to 25 mg/Nm3 for an existing cascade-type packed bed system abating acidic emissions, or with solid biomass fuel.
  QUOTE [D-37-cer-bref-final-draft-2026 p.693]: "acidic emissions such as SOX, HCI and HF or in the case of use of solid biomass as fuel, the upper end of the BAT-AEL range may be higher and up to 25 mg/Nm3."
- CLAIM: Draft Table 5-10 sets metal BAT-AELs for firing of only cadmium 0.02 – 0.05, chromium 0.1 – 0.5 and nickel 0.1 – 0.2 mg/Nm3.
  QUOTE [D-37-cer-bref-final-draft-2026 p.693]: "Cd 0.02 – 0.05 (2) mg/Nm3 Chromium and its compounds, expressed as Cr 0.1 – 0.5 (2) Nickel and its compounds, expressed as Ni 0.1 – 0.2 (2)"
- CLAIM: Those metal BAT-AELs apply only when the substance is identified as relevant in the waste gas, for example when using relevant glazes.
  QUOTE [D-37-cer-bref-final-draft-2026 p.693]: "(2) The BAT-AEL only applies when the substance concerned is identified as relevant in the waste gas stream based on the inventory of inputs and outputs mentioned in Section BAT 2 (e.g. when using relevant glazes)."
- CLAIM: The draft BAT-AEL for firing is 3 – 15 mg/Nm3 for gaseous chlorides as HCl.
  QUOTE [D-37-cer-bref-final-draft-2026 p.695]: "expressed as HCl 3 – 15 (3) (4) mg/Nm3"
- CLAIM: The draft BAT-AEL for firing is 2 – 5 mg/Nm3 for gaseous fluorides as HF.
  QUOTE [D-37-cer-bref-final-draft-2026 p.696]: "Gaseous fluorides, expressed as HF  2 – 5 (5)"
- CLAIM: For existing plants using raw materials above 1 000 ppm fluorine the HF upper end may be up to 10 mg/Nm3.
  QUOTE [D-37-cer-bref-final-draft-2026 p.696]: "(5) For existing plants, the upper end of the BAT-AEL range may be higher and up to 10 mg/Nm3 when using raw materials with a high fluorine content (e.g. > 1 000 ppm)."
- CLAIM: The draft expects HF at or below 3 mg/Nm3 with low-fluoride raw material (< 500 ppm), optimised heating and a dedicated abatement technique.
  QUOTE [D-37-cer-bref-final-draft-2026 p.696]: "(e.g. ≤ 3 mg/Nm3) are expected with the use of raw material with a low fluoride content (i.e. < 500 ppm), optimised heating in the kiln and a dedicated abatement technique (e.g. cascade-type packed bed sorption system, wet or dry scrubbing)."
- CLAIM: The draft notes a dry scrubber with a filter may achieve lower dust emission levels than a cascade-type packed bed sorption system.
  QUOTE [D-37-cer-bref-final-draft-2026 p.696]: "The use of a dry scrubber with a filter may achieve lower emission levels than a cascade-type packed bed sorption system for dust."
- CLAIM: The draft notes a cascade system with a peeling drum may give higher dust emissions associated with the adsorbent.
  QUOTE [D-37-cer-bref-final-draft-2026 p.696]: "The use of a cascade-type packed bed sorption system equipped with a peeling drum may result in higher dust emissions associated with the adsorbent used."

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): BAT-AELs and BAT technique lists in 2012/134/EU (other sectors)

- CLAIM: The BREF classifies metals into Group 1 (first column of the two-column table: arsenic, cobalt, nickel, selenium, chromium VI, cadmium) and Group 2 (second column: antimony, lead, chromium III, copper, manganese, vanadium, tin).
  QUOTE [D-02-glass-bref-2013 p.111]: "Table 3.4: Classification of metals and their compounds Group 1 metals and their compounds Group 2 metals and their compounds Arsenic Antimony Cobalt Lead Nickel Chromium III Selenium Copper Chromium VI Manganese Cadmium Vanadium Tin"
- CLAIM: BAT 8 is to operate waste gas treatment systems at optimal capacity and availability during normal operation.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.1.4 BAT 8]: "BAT is to operate the waste gas treatment systems during normal operating conditions at optimal capacity and availability in order to prevent or reduce emissions"
- CLAIM: Reference oxygen is 8 % for continuous conventional melters and 13 % for discontinuous melters.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU Table 1]: "Conventional melting furnace in continuous melters mg/Nm3 8 % oxygen by volume Conventional melting furnace in discontinuous melters mg/Nm3 13 % oxygen by volume"
- CLAIM: Container glass: BAT for dust is an ESP or bag filter with BAT-AEL < 10 – 20 mg/Nm3.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.2.1 Table 6]: "BAT is to reduce dust emissions from the waste gases of the melting furnace by applying a flue-gas cleaning system such as an electrostatic precipitator or a bag filter. [...] Dust < 10 – 20 < 0,015 – 0,06"
- CLAIM: Container glass: BAT-AELs are HCl < 10 – 20 mg/Nm3 and HF < 1 – 5 mg/Nm3.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.2.4 Table 10]: "Hydrogen chloride, expressed as HCl (28) < 10 – 20 < 0,02 – 0,03 Hydrogen fluoride, expressed as HF < 1 – 5 < 0,001 – 0,008"
- CLAIM: Container glass: BAT for metals includes a filtration system (bag filter or ESP) and dry or semi-dry scrubbing with filtration; BAT-AELs are < 0,2 – 1 mg/Nm3 and < 1 – 5 mg/Nm3 for the two metal sums.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.2.5 Table 11]: "Applying a filtration system (bag filter or electrostatic precipitator) The techniques are generally applicable (iv) Applying a dry or semi-dry scrubbing, in combination with a filtration system [...] Σ (As, Co, Ni, Cd, Se, CrVI) < 0,2 – 1 (34) < 0,3 – 1,5 × 10–3 Σ (As, Co, Ni, Cd, Se, CrVI, Sb, Pb, CrIII, Cu, Mn, V, Sn) < 1 – 5 < 1,5 – 7,5 × 10–3"
- CLAIM: The upper container-glass metal levels are associated with metals used for colouring/decolourising or with hot-end coating gases being treated together with the furnace emissions.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU footnote 32]: "The upper levels are associated with the use of metals for colouring or decolourising the glass, or when the flue-gases from the hot-end coating operations are treated together with the melting furnace emissions."
- CLAIM: Domestic glass: dust BAT-AEL is < 10 – 20 mg/Nm3, or < 1 – 10 mg/Nm3 where the batch contains significant amounts of dangerous substances; economic viability is flagged for furnaces < 80 t/d making soda-lime glass.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.1 Table 28 and footnotes 84-85]: "Dust < 10 – 20 (84) < 0,03 – 0,06 < 1 – 10 (85) [...] (84)  Considerations concerning the economic viability for achieving the BAT-AELs in the case of furnaces with a capacity of < 80 t/d, producing soda-lime glass, are reported. [...] (85)  This BAT-AEL applies to batch formulations containing significant amounts of constituents meeting the criteria as dangerous substances"
- CLAIM: Domestic glass: a wet scrubbing system is listed for dust but limited to specific cases, in particular electric melting furnaces with low flue-gas volumes.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.1 BAT 38]: "Wet scrubbing system The applicability is limited to specific cases, in particular to electric melting furnaces, where flue-gas volumes and dust emissions are generally low and related to carryover of the batch formulation"
- CLAIM: Domestic glass: BAT-AELs are HCl < 10 – 20 mg/Nm3 and HF < 1 – 5 mg/Nm3.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.4 Table 32]: "Hydrogen chloride, expressed as HCl (96) (97) < 10 – 20 < 0,03 – 0,06 Hydrogen fluoride, expressed as HF (98) < 1 – 5 < 0,003 – 0,015"
- CLAIM: Domestic glass (except selenium-decolourised glass): metals BAT-AELs are < 0,2 – 1 mg/Nm3 and < 1 – 5 mg/Nm3 for the two sums.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.5 Table 33]: "Σ (As, Co, Ni, Cd, Se, CrVI) < 0,2 – 1 < 0,6 – 3 × 10–3 Σ (As, Co, Ni, Cd, Se, CrVI, Sb, Pb, CrIII, Cu, Mn, V, Sn) < 1 – 5 < 3 – 15 × 10–3"
- CLAIM: Lead crystal: BAT 45 lists electric melting, bag filter, electrostatic precipitator, and dry or semi-dry scrubbing in combination with a filtration system.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.5 BAT 45]: "When lead compounds are used for the manufacturing of lead crystal glass, BAT is to reduce lead emissions from the melting furnace by using one or a combination of the following techniques: [...] Electric melting [...] Bag filter The technique is generally applicable (iii) Electrostatic precipitator (iv) Dry or semi-dry scrubbing, in combination with a filtration system"
- CLAIM: Lead crystal: the BAT-AEL for lead from the melting furnace is < 0,5 – 1 mg/Nm3 as Pb.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.5 Table 35]: "Lead compounds, expressed as Pb < 0,5 – 1 < 1 – 3 × 10–3"
- CLAIM: The lead BAT-AEL footnote states the values are the sum of lead in solid and gaseous phases.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU footnote 106]: "(106)  The values refer to the sum of lead present in the flue-gases in both solid and gaseous phases."
- CLAIM: Domestic glass with selenium decolourising: BAT-AEL for selenium compounds is < 1 mg/Nm3 as Se.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.5 Table 34]: "Selenium compounds, as Se < 1 < 3 × 10–3"
- CLAIM: Domestic glass downstream dusty processes: BAT-AELs are dust < 1 – 10 mg/Nm3, metal sums < 1 and < 1 – 5 mg/Nm3, and lead < 1 – 1,5 mg/Nm3 as Pb.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.6 Table 36]: "Dust < 1 – 10 Σ (As, Co, Ni, Cd, Se, CrVI) (109) < 1 Σ (As, Co, Ni, Cd, Se, CrVI, Sb, Pb, CrIII, Cu, Mn, V, Sn) (109) < 1 – 5 Lead compounds, expressed as Pb (110) < 1 – 1,5"
- CLAIM: Acid polishing processes in domestic glass, when treated separately, have a BAT-AEL of HF < 5 mg/Nm3.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.5.6 Table 37]: "BAT-AELs for HF emissions from acid polishing processes in the domestic glass sector, when treated separately Parameter BAT-AEL mg/Nm3 Hydrogen fluoride, expressed as HF < 5"
- CLAIM: Special glass: metals BAT-AELs are < 0,1 – 1 mg/Nm3 and < 1 – 5 mg/Nm3 for the two sums.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.6.5 Table 43]: "Σ (As, Co, Ni, Cd, Se, CrVI) < 0,1 – 1 < 0,3 – 3 × 10–3 Σ (As, Co, Ni, Cd, Se, CrVI, Sb, Pb, CrIII, Cu, Mn, V, Sn) < 1 – 5 < 3 – 15 × 10–3"
- CLAIM: The BAT conclusions describe cold-top electric melting as significantly reducing volatilisation of batch components such as lead compounds because the batch blanket covers the melt.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.10.1]: "In the cold-top furnaces (where the electrodes are generally inserted at the bottom of the furnace) the batch blanket covers the surface of the melt with a consequent, significant reduction of the volatilisation of batch components (i.e. lead compounds)"

#### UK statutory guidance (PG3/4(04), SG7) and IFC/World Bank EHS guideline values

- CLAIM: UK PG3/4(04) (lead glass, glass frit and enamel frit) sets 5 mg/m3 lead, averaged over the production cycle, for furnaces whose mass emission of lead exceeds 25g in any one hour.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.14]: "lead exceeds 25g in any one hour*. 5 mg/m3 as averaged over the production cycle."
- CLAIM: PG3/4 sets fluoride (as hydrogen fluoride) at 5 mg/m3 where furnace mass emission exceeds 50g in any one hour.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.14]: "furnace exceeds 50g in any one hour period. 5 mg/m3 Manual extractive testing."
- CLAIM: PG3/4 sets chloride (as hydrogen chloride) at 10 mg/m3 for all furnaces.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.14]: "For all furnaces. Emission concentration limit of 10 mg/m3"
- CLAIM: For frit manufacturing PG3/4 sets cadmium at 0.2 mg/m3 where emission exceeds 1g in any one hour.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.14]: "stance exceeds 1g in any one hour. Emission concentration limit of 0.2 mg/m3 (as the metal)."
- CLAIM: For frit manufacturing PG3/4 groups manganese, vanadium and tin and their salts under a total limit of 5 mg/m3 where the aggregated emission exceeds 25g in any one hour.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.14]: "Total manganese, vanadium and tin and their salts. For all frit manufacturing processes where the aggregated emission of the substance exceeds 25g in any one hour. Emission concentration limit of 5 mg/m3 (total of all metals)."
- CLAIM: PG3/4 groups arsenic, nickel, selenium, antimony, chromium and copper for frit processes under a total limit of 1 mg/m3 where the aggregated emission exceeds 5g in any one hour.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.14]: "the substance exceeds 5g in any one hour Emission concentration limit of 1 mg/m3 (total of all metals)."
- CLAIM: PG3/4's change table says the furnace particulate limit of 20 mg/m3 (above 0.5kg in any one hour) is achieved by closed pots, or open pots with abatement; the previous limit was 100 mg/m3.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.24]: "Particulate limit of 20 mg/m3 for all furnaces where the mass emission of particulate from any furnace exceeds 0.5kg in any one hour period. Limit achieved by the use of closed pots, or open pots with abatement. Previous limit was 100 mg/m3."
- CLAIM: PG3/4 requires all furnaces to have a temperature recorder and an audible high-temperature alarm.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.20]: "should be equipped with a temperature recorder and an audible high-temperature alarm"
- CLAIM: PG3/4 references pot and batch furnace concentrations to 13% oxygen, dry.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.13]: "to 13% oxygen content measured dry for pot furnaces and other batch production furnaces"
- CLAIM: The IFC ceramic tile guideline values include HCl 30, HF 5, lead 0.5 and cadmium 0.2 mg/Nm3.
  QUOTE [D-30-ifc-ehs-ceramic-tile-sanitaryware-2007 p.8]: "HCl mg/Nm3 30 HF  mg/Nm3 5 Lead mg/Nm3 0.5 Cadmium mg/Nm3 0.2"
- CLAIM: For metals the IFC ceramic guideline recommends high-efficiency dust-abatement techniques, e.g. fabric filters.
  QUOTE [D-30-ifc-ehs-ceramic-tile-sanitaryware-2007 p.4]: "Use high-efficiency dust-abatement techniques (e.g. fabric filters)."
- CLAIM: The IFC glass guideline values include lead 5 mg/Nm3, cadmium 0.2, arsenic 1, other heavy metals (total) 5, and particulate not to exceed 20 mg/Nm3 where toxic metals are present.
  QUOTE [D-31-ifc-ehs-glass-2007 p.9]: "Lead  mg/Nm3 5 Cadmium mg/Nm3 0.2 Arsenic mg/Nm3 1 Other heavy metals (total) mg/Nm3 5c a Where toxic metals are present, not to exceed 20 mg/Nm3."

## 2.2 United States, major sources (40 CFR 63 Subparts KKKKK and JJJJJ)

#### US EPA major-source rule (D-04 to D-06, D-22 to D-27): Subpart KKKKK — Clay Ceramics Manufacturing (pressed tile, sanitaryware)

- CLAIM: Subpart KKKKK applies to facilities making pressed tile or sanitaryware that are major HAP sources (10 tons/yr of any single HAP or 25 tons/yr combined).
  QUOTE [D-04-ecfr-63-KKKKK §63.8535]: "emits or has the potential to emit any single HAP at a rate of 9.07 megagrams (10 tons) or more per year or any combination of HAP at a rate of 22.68 megagrams (25 tons) or more per year"
- CLAIM: The affected sources are tile roller kilns, sanitaryware tunnel and shuttle kilns, tile glaze lines with spraying, sanitaryware glaze spray booths, tile spray dryers and floor tile press dryers.
  QUOTE [D-04-ecfr-63-KKKKK §63.8540(b)]: "Each existing, new, or reconstructed ceramic tile roller kiln, sanitaryware tunnel kiln, sanitaryware shuttle kiln, ceramic tile glaze line using glaze spraying, sanitaryware glaze spray booth, ceramic tile spray dryer, and floor tile press dryer is an affected source."
- CLAIM: Kilns used only for refiring or only for setting glazes on previously fired ware are not subject to Subpart KKKKK.
  QUOTE [D-04-ecfr-63-KKKKK §63.8540(c)]: "(2) Tunnel, roller or shuttle kilns that are used exclusively for setting glazes on previously fired products."
- CLAIM: Glaze spray operations averaging less than 0.1 weight percent metal HAP in the wet glaze are not subject to Subpart KKKKK.
  QUOTE [D-04-ecfr-63-KKKKK §63.8540(c)]: "Glaze spray operations that on average use wet glazes containing less than 0.1 (weight) percent metal HAP (dry weight basis) per spray booth over an entire calendar year."
- CLAIM: EPA's reason for excluding refire and glaze-setting kilns is that nearly all fluoride and chloride is released in the first firing.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75656]: "Kilns that are used exclusively for setting glazes on previously fired products also emit little to no HF or HCl for similar reasons."
- CLAIM: In Subpart KKKKK, PM (filterable, Method 5 or 29) is the surrogate for non-mercury metal HAP including antimony, arsenic, beryllium, cadmium, chromium, cobalt, lead, manganese, nickel and selenium.
  QUOTE [D-04-ecfr-63-KKKKK §63.8665 definitions]: "emissions of filterable PM that serve as a measure of total particulate emissions, as measured by Method 5 (40 CFR part 60, appendix A-3) or Method 29 (40 CFR part 60, appendix A-8), and as a surrogate for non-mercury metal HAP contained in the particulates including, but not limited to, antimony, arsenic, beryllium, cadmium, chromium, cobalt, lead, manganese, nickel, and selenium"
- CLAIM: EPA's rationale for the PM surrogate is that the control mechanisms that remove PM also remove nonvolatile and semi-volatile metals.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47907]: "the same control mechanisms that remove PM from the exhaust stream will also remove nonvolatile and semi-volatile HAP metals"
- CLAIM: Metal HAP made up between 0.16 and 4.5 percent of PM from brick kilns in the available data.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47907]: "Available data show that HAP metals constitute between 0.16 percent and 4.5 percent of PM emissions from BSCP kilns."
- CLAIM: The acid-gas limit for all tunnel/roller kilns at a clay ceramics facility is a health-based 62 kg/hr (140 lb/hr) HCl-equivalent.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "1. Collection of all tunnel or roller kilns at facility HF and HCl emissions must not exceed 62 kilograms per hour (kg/hr) (140 pounds per hour (lb/hr)) HCl equivalent, under the health-based standard, as determined using Equations 4 and 5 of this subpart."
- CLAIM: Existing floor tile roller kiln: PM limit 0.063 kg/Mg (0.13 lb/ton) of fired product.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "2. Existing floor tile roller kiln a. PM emissions must not exceed 0.063 kilogram per megagram (kg/Mg) (0.13 pound per ton (lb/ton)) of fired product."
- CLAIM: Existing first-fire sanitaryware tunnel kiln: PM limit 0.17 kg/Mg (0.34 lb/ton), Hg limit 1.3 E-04 kg/Mg and dioxin/furan limit 3.3 ng/kg, all per unit of greenware fired.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "4. Existing first-fire sanitaryware tunnel kiln a. PM emissions must not exceed 0.17 kg/Mg (0.34 lb/ton) of greenware fired. b. Hg emissions must not exceed 1.3 E-04 kg/Mg (2.6 E-04 lb/ton) of greenware fired. c. Dioxin/furan emissions must not exceed 3.3 ng/kg of greenware fired."
- CLAIM: New or reconstructed first-fire sanitaryware tunnel kiln: PM limit 0.048 kg/Mg (0.095 lb/ton) of greenware fired.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "14. New or reconstructed first-fire sanitaryware tunnel kiln a. PM emissions must not exceed 0.048 kg/Mg (0.095 lb/ton) of greenware fired."
- CLAIM: New or reconstructed floor tile roller kiln: PM limit 0.019 kg/Mg (0.037 lb/ton) of fired product.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "12. New or reconstructed floor tile roller kiln a. PM emissions must not exceed 0.019 kg/Mg (0.037 lb/ton) of fired product."
- CLAIM: Existing tile glaze line with spraying: PM limit 0.93 kg/Mg (1.9 lb/ton) of first-fire glaze sprayed, dry basis.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "5. Existing tile glaze line with glaze spraying a. PM emissions must not exceed 0.93 kg/Mg (1.9 lb/ton) of first-fire glaze sprayed (dry weight basis)."
- CLAIM: Existing sanitaryware manual glaze application: PM limit 18 kg/Mg (35 lb/ton) of first-fire glaze sprayed.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "6. Existing sanitaryware manual glaze application PM emissions must not exceed 18 kg/Mg (35 lb/ton) of first-fire glaze sprayed (dry weight basis)."
- CLAIM: New sanitaryware manual glaze application: PM limit 2.0 kg/Mg (3.9 lb/ton) of first-fire glaze sprayed.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "16. New or reconstructed sanitaryware manual glaze application PM emissions must not exceed 2.0 kg/Mg (3.9 lb/ton) of first-fire glaze sprayed (dry weight basis)."
- CLAIM: New sanitaryware robot glaze application: PM limit 1.2 kg/Mg (2.3 lb/ton) of first-fire glaze sprayed.
  QUOTE [D-04-ecfr-63-KKKKK Table 1]: "18. New or reconstructed sanitaryware robot glaze application PM emissions must not exceed 1.2 kg/Mg (2.3 lb/ton) of first-fire glaze sprayed (dry weight basis)."
- CLAIM: Compliance may be by capture plus a control device, or by low-HAP raw materials / process changes.
  QUOTE [D-04-ecfr-63-KKKKK §63.8560(a)(2)]: "Process changes. Use low-HAP raw materials or implement manufacturing process changes and demonstrate that the resulting emissions or emissions reductions meet the emission limits in Table 1 to this subpart."
- CLAIM: Operating limit for a kiln with DIFF or DLS/FF: bag leak detection alarm no more than 5 percent of operating time per 6-month period, with corrective action started within 1 hour.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "1. Tunnel or roller kiln equipped with a DIFF or DLS/FF. a. If you use a bag leak detection system, initiate corrective action within 1 hour of a bag leak detection system alarm and complete corrective actions in accordance with your OM&M plan; operate and maintain the fabric filter such that the alarm is not engaged for more than 5 percent of the total operating time in a 6-month block reporting period"
- CLAIM: Operating limit for DIFF or DLS/FF: free-flowing lime at all times and a feeder setting per ton of throughput at or above the performance-test level.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "Maintain free-flowing lime in the feed hopper or silo and to the APCD at all times for continuous injection systems; maintain the feeder setting (on a per ton of throughput basis) at or above the level established during the performance test for continuous injection systems in which compliance was demonstrated."
- CLAIM: Operating limits for a kiln wet scrubber: 3-hour block average liquid pH and liquid flow rate at or above the values set in the performance tests.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "2. Tunnel or roller kiln equipped with a WS. a. Maintain the average scrubber liquid pH for each 3-hour block period at or above the average scrubber liquid pH established during the HF/HCl performance test in which compliance was demonstrated; and b. Maintain the average scrubber liquid flow rate for each 3-hour block period at or above the highest average scrubber liquid flow rate established during the HF/HCl and PM performance tests in which compliance was demonstrated."
- CLAIM: Operating limits for a kiln with no add-on control include no visible emissions from the stack.
  QUOTE [D-04-ecfr-63-KKKKK Table 2]: "5. Tunnel or roller kiln with no add-on control a. Maintain no VE from the stack; and"
- CLAIM: The rule defines a minimum control-device inlet temperature as the lowest kiln exhaust temperature that preserves the device's long-term integrity.
  QUOTE [D-04-ecfr-63-KKKKK §63.8665 definitions]: "Minimum APCD inlet temperature means the minimum temperature that kiln exhaust can be vented to the APCD that ensures the long-term integrity of the APCD."
- CLAIM: At startup, exhaust must be routed through the control device by the time it reaches that minimum inlet temperature.
  QUOTE [D-04-ecfr-63-KKKKK Table 3]: "begin venting the exhaust from the kiln or dryer through the APCD by the time the kiln or dryer exhaust temperature reaches the minimum APCD inlet temperature"
- CLAIM: Control-device bypass for routine maintenance is capped at 4 percent of annual operating uptime.
  QUOTE [D-04-ecfr-63-KKKKK §63.8570(d)]: "The routine control device maintenance must not exceed 4 percent of the annual operating uptime for each affected source."
- CLAIM: EPA expected all sanitaryware emission points to meet the limits without new emission-control costs.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65512]: "It is anticipated that all sanitaryware emission points will meet the MACT floor emission limits in the final Clay Ceramics Manufacturing NESHAP, so no emission control costs or emissions reductions are expected for these sources."
- CLAIM: EPA stated there were no major sources producing ceramic floor or wall tile at the time of the 2015 rule.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65512]: "There are no major sources producing ceramic floor tile or ceramic wall tile."
- CLAIM: In 2002 EPA reported that no existing clay ceramics tunnel or roller kilns had control devices.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47916]: "No existing clay ceramics tunnel kilns or roller kilns are equipped with APCD."
- CLAIM: Commenters in 2003 argued that lower pollutant concentrations in clay ceramics kiln exhaust would prevent high removal efficiencies.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26712]: "Commenters stated that the lower pollutant concentrations in clay ceramics kiln exhaust would result in the inability to achieve high removal efficiencies."

#### US EPA major-source rule (D-04 to D-06, D-22 to D-27): Subpart JJJJJ — Brick and Structural Clay Products

- CLAIM: Large and small tunnel kilns are divided at a design capacity of 9.07 Mg/hr (10 tph) of fired product.
  QUOTE [D-05-ecfr-63-JJJJJ §63.8515 definitions]: "Small tunnel kiln means a tunnel kiln (existing, new, or reconstructed) with a design capacity less than 9.07 Mg/hr (10 tph) of fired product."
- CLAIM: The acid-gas limit for all tunnel kilns at a brick facility is a health-based 26 kg/hr (57 lb/hr) HCl-equivalent covering HF, HCl and Cl2.
  QUOTE [D-05-ecfr-63-JJJJJ Table 1]: "1. Collection of all tunnel kilns at facility, including all process streams HF, HCl, and Cl2 emissions must not exceed 26 kg/hr (57 lb/hr) HCl equivalent, under the health-based standard, as determined using Equations 2 and 3"
- CLAIM: Existing large tunnel kiln: PM 0.018 kg/Mg of fired product, or 6.6 mg/dscm at 17% O2, or non-Hg HAP metals 0.0026 kg/hr.
  QUOTE [D-05-ecfr-63-JJJJJ Table 1]: "2. Existing large tunnel kiln (design capacity ≥10 tons per hour (tph) of fired product), including all process streams a. PM emissions must not exceed 0.018 kg/Mg (0.036 lb/ton) of fired product i. PM emissions must not exceed 6.6 mg/dscm (0.0029 gr/dscf) at 17% O2; or ii. Non-Hg HAP metals emissions must not exceed 0.0026 kg/hr (0.0057 lb/hr)."
- CLAIM: Existing small tunnel kiln: PM 0.19 kg/Mg of fired product, or 4.8 mg/dscm at 17% O2, or non-Hg HAP metals 0.047 kg/hr.
  QUOTE [D-05-ecfr-63-JJJJJ Table 1]: "3. Existing small tunnel kiln (design capacity <10 tph of fired product), including all process streams a. PM emissions must not exceed 0.19 kg/Mg (0.37 lb/ton) of fired product i. PM emissions must not exceed 4.8 mg/dscm (0.0021 gr/dscf) at 17% O2; or ii. Non-Hg HAP metals emissions must not exceed 0.047 kg/hr (0.11 lb/hr)."
- CLAIM: New or reconstructed large tunnel kiln: PM 0.0089 kg/Mg of fired product or 3.2 mg/dscm at 17% O2.
  QUOTE [D-05-ecfr-63-JJJJJ Table 1]: "4. New or reconstructed large tunnel kiln (design capacity ≥10 tph of fired product), including all process streams a. PM emissions must not exceed 0.0089 kg/Mg (0.018 lb/ton) of fired product. i. PM emissions must not exceed 3.2 mg/dscm (0.0014 gr/dscf) at 17% O2; or"
- CLAIM: Existing large tunnel kiln mercury limit: 2.1 E-05 kg/Mg of fired product, or 7.7 µg/dscm at 17% O2.
  QUOTE [D-05-ecfr-63-JJJJJ Table 1]: "b. Hg emissions must not exceed 2.1 E-05 kilogram per megagram (kg/Mg) (4.1 E-05 pound per ton (lb/ton)) of fired product i. Hg emissions must not exceed 7.7 micrograms per dry standard cubic meter (µg/dscm) at 17% O2; or"
- CLAIM: Existing small tunnel kiln mercury limit: 1.7 E-04 kg/Mg of fired product, or 91 µg/dscm at 17% O2.
  QUOTE [D-05-ecfr-63-JJJJJ Table 1]: "b. Hg emissions must not exceed 1.7 E-04 kg/Mg (3.3 E-04 lb/ton) of fired product i. Hg emissions must not exceed 91 µg/dscm at 17% O2; or"
- CLAIM: DLA operating limit: 3-hour block average pressure drop at or above the test value (or bypass damper monitoring with corrective action within 1 hour).
  QUOTE [D-05-ecfr-63-JJJJJ Table 2]: "1. Tunnel kiln equipped with a DLA a. Maintain the average pressure drop across the DLA for each 3-hour block period at or above the average pressure drop established during the HF/HCl/Cl2 performance test; or, if you are monitoring the bypass stack damper position, initiate corrective action within 1 hour after the bypass damper is opened"
- CLAIM: DLA operating limit: adequate limestone in hopper, bin and adsorber at all times, with the feeder setting per ton of fired product at or above the test level.
  QUOTE [D-05-ecfr-63-JJJJJ Table 2]: "b. Maintain an adequate amount of limestone in the limestone hopper, storage bin (located at the top of the DLA), and DLA at all times; maintain the limestone feeder setting (on a per ton of fired product basis) at or above the level established during the HF/HCl/Cl2 performance test in which compliance was demonstrated; and"
- CLAIM: DLA operating limit: the same grade and source of limestone as used in the performance test, and no visible emissions from the DLA stack.
  QUOTE [D-05-ecfr-63-JJJJJ Table 2]: "c. Use the same grade of limestone from the same source as was used during the HF/HCl/Cl2 performance test in which compliance was demonstrated; maintain records of the source and grade of limestone; and d. Maintain no VE from the DLA stack."
- CLAIM: The limestone feed system must be confirmed monthly to replace limestone at least as often as during the performance test.
  QUOTE [D-05-ecfr-63-JJJJJ §63.8450(g)]: "must ensure on a monthly basis that the feed system replaces limestone at least as frequently as the schedule set during the performance test"
- CLAIM: Wet scrubber operating limits on brick kilns: 3-hour block average liquid pH and liquid flow at or above performance-test values.
  QUOTE [D-05-ecfr-63-JJJJJ Table 2]: "3. Tunnel kiln equipped with a WS a. Maintain the average scrubber liquid pH for each 3-hour block period at or above the average scrubber liquid pH established during the HF/HCl/Cl2 performance test in which compliance was demonstrated; and b. Maintain the average scrubber liquid flow rate for each 3-hour block period at or above the highest average scrubber liquid flow rate established during the HF/HCl/Cl2 and PM/non-Hg HAP metals performance tests in which compliance was demonstrated."
- CLAIM: ACI operating limit on brick kilns: 3-hour block average carbon flow rate at or above the Hg performance-test value.
  QUOTE [D-05-ecfr-63-JJJJJ Table 2]: "4. Tunnel kiln equipped with an ACI system Maintain the average carbon flow rate for each 3-hour block period at or above the average carbon flow rate established during the Hg performance test in which compliance was demonstrated."
- CLAIM: Dioxin/furan from brick tunnel kilns is handled by a burner maintenance and tuning work practice, not a numeric limit.
  QUOTE [D-05-ecfr-63-JJJJJ Table 3]: "2. Existing, new or reconstructed tunnel kiln a. Minimize dioxin/furan emissions i. Maintain and inspect the burners and associated combustion controls (as applicable); and ii. Tune the specific burner type to optimize combustion."
- CLAIM: EPA estimated the 2015 brick rule's control, testing and monitoring costs at $64.6 million capital and $24.6 million per year (2011 dollars).
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65512]: "are expected to total $64.6 million and $24.6 million, respectively (2011 dollars)"

#### US EPA major-source rule (D-04 to D-06, D-22 to D-27): Periodic (batch / shuttle) kilns under the major-source rules

- CLAIM: Subpart JJJJJ defines a periodic kiln simply as a batch firing kiln.
  QUOTE [D-05-ecfr-63-JJJJJ §63.8515 definitions]: "Periodic kiln means a batch firing kiln."
- CLAIM: Subpart KKKKK defines a shuttle kiln as a batch firing kiln with a removable superstructure that is tilted or raised to allow entrance and egress.
  QUOTE [D-04-ecfr-63-KKKKK §63.8665 definitions]: "Shuttle kiln means a batch firing kiln that is designed with a removable superstructure that is tilted or raised using hydraulic struts to allow entrance and egress."
- CLAIM: Brick periodic kilns are subject only to a work practice: a designed firing time/temperature cycle that is programmed into the kiln or tracked on a log sheet.
  QUOTE [D-05-ecfr-63-JJJJJ Table 3]: "1. Existing, new or reconstructed periodic kiln a. Minimize HAP emissions i. Develop and use a designed firing time and temperature cycle for each periodic kiln. You must either program the time and temperature cycle into your kiln or track each step on a log sheet; and"
- CLAIM: Each periodic kiln must be labelled with its maximum load in tons per firing cycle.
  QUOTE [D-05-ecfr-63-JJJJJ Table 3]: "ii. Label each periodic kiln with the maximum load (in tons) of product that can be fired in the kiln during a single firing cycle; and"
- CLAIM: Periodic kiln maintenance procedures must cover temperature monitoring devices, air-to-fuel ratio controls and firing-cycle controls.
  QUOTE [D-05-ecfr-63-JJJJJ Table 3]: "iv. Develop and follow maintenance procedures for each kiln that, at a minimum, specify the frequency of inspection and maintenance of temperature monitoring devices, controls that regulate air-to-fuel ratios, and controls that regulate firing cycles; and"
- CLAIM: Sanitaryware shuttle kilns are subject to the same kind of work practice plus a requirement to burn natural gas or equivalent.
  QUOTE [D-04-ecfr-63-KKKKK Table 3]: "1. Existing, new, or reconstructed sanitaryware shuttle kiln a. Minimize HAP emissions i. Use natural gas, or equivalent, as the kiln fuel, except during periods of natural gas curtailment or supply interruption, as defined in § 63.8665; and"
- CLAIM: For shuttle kilns the designed firing cycle must likewise be programmed or logged.
  QUOTE [D-04-ecfr-63-KKKKK Table 3]: "ii. Develop and use a designed firing time and temperature cycle for each sanitaryware shuttle kiln. You must either program the time and temperature cycle into your kiln or track each step on a log sheet; and"
- CLAIM: The shuttle-kiln work practice replaces emission limits for acid gases, mercury and non-mercury metals.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65478]: "We are issuing work practice standards in lieu of emission limits for acid gases (HF and HCl), Hg and non-Hg HAP metals for sanitaryware shuttle kilns."
- CLAIM: EPA's stated legal ground is that emission measurement on periodic kilns is not practicable for technological and economic reasons.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75645]: "we conclude that it is not practicable to establish numerical emission limits for BSCP periodic kilns. Demonstrating compliance with a numerical emissions limit for periodic kilns is technologically limited to testing procedures that are economically infeasible for the BSCP industry."
- CLAIM: EPA acknowledged that the periodic and shuttle kiln work practices do not reflect the use of any control technology.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65504]: "standards for periodic and shuttle kilns do not reflect the use of any control technology, they are not anticipated to reduce emissions."
- CLAIM: EPA's position is that controlling fuel, operating temperature, combustion conditions and throughput also limits emissions.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65504]: "Control of parameters such as fuel, operating temperature, combustion conditions, and throughput are also effective means of limiting emissions"
- CLAIM: EPA characterised periodic and first-fire shuttle kilns as fewer and lower-emitting than tunnel kilns.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65504]: "they tend to be low-emitting sources compared to tunnel kilns"
- CLAIM: Model brick periodic kilns average only 5 percent of the annual capacity of tunnel kilns.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65504]: "annual capacities for periodic kilns are on average only 5 percent of annual capacities for tunnel kilns"
- CLAIM: In 2015 there were 120 periodic kilns at 15 brick facilities, and five first-fire shuttle kilns in sanitaryware.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65504]: "there are currently 120 periodic kilns located at 15 facilities, compared to 168 tunnel kilns at 84 facilities. In the sanitaryware industry sector, there are currently five first-fire shuttle kilns, compared to 11 first-fire tunnel kilns."
- CLAIM: In 2002 EPA reported that no existing brick periodic kiln had a control device demonstrated to control HAP.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47909]: "No existing periodic kiln is equipped with an APCD that has been demonstrated to control HAP emissions."
- CLAIM: In 2002 EPA reported that no existing clay ceramics periodic kilns had control devices.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47916]: "No existing periodic kilns are equipped with APCD."
- CLAIM: EPA stated that, to its knowledge, periodic kilns had not been successfully controlled by any available control device, low-HAP fuel, or raw material/process change.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47907]: "periodic kilns have not successfully been controlled using any of the currently available APCD, as have tunnel kilns, or through the use of low-HAP fuels or changes in raw materials or processes"
- CLAIM: In 2003 EPA maintained that MACT for new periodic kilns does not require add-on controls because the best-controlled similar source is uncontrolled.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26713]: "maintain that MACT for new and reconstructed periodic kilns does not require use of add-on APCD because the best-controlled similar source is uncontrolled"
- CLAIM: Brick-industry periodic kilns average under 0.5 tph on a continuous basis.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "The average production rate for periodic kilns in the industry is less than 0.5 tph (on a continuous basis)."
- CLAIM: Groups of periodic kilns are often ducted to a single stack.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "groups or banks of periodic kilns often are ducted to a single stack"
- CLAIM: Sanitaryware shuttle kilns run batch cycles of 18 to 38 hours, most commonly 22 to 30 hours.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75662]: "The sanitaryware industry operates shuttle kilns on batch cycle times of 18 to 38 hours, with the most common cycle times between 22 and 30 hours."
- CLAIM: Emission rates vary over a shuttle kiln's batch cycle, so the whole cycle would have to be tested to determine total emissions.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75662]: "Emission rates can vary over the batch cycle due to the temperature cycle of the kiln. In order to accurately determine the total emissions from a shuttle kiln cycle, emissions from the entire cycle period would need to be tested."
- CLAIM: Testing one shuttle kiln firing cycle was estimated at $20,000 or more (2009 dollars).
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75662]: "the test of a single shuttle kiln firing cycle with analysis would cost $20,000 or more (2009 dollars)"
- CLAIM: Periodic kiln emissions appear to have large spikes that can cause HCl breakthrough in Method 26/26A sampling trains.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75645]: "if emissions are variable and experience large spikes, as appears to be the case for BSCP periodic kilns, breakthrough of HCl can occur"
- CLAIM: EPA lists draft control on exhaust fans and kiln pressure control via the exhaust among the parameters for proper periodic kiln firing.
  QUOTE [D-23-fr-2014-brick-clay-neshap-proposed FR p.75646]: "Employment of draft controls on exhaust fans to adjust exhaust volume flow. Measurement, monitoring and control of kiln pressure by adjustment of kiln exhaust."
- CLAIM: In clay ceramics, periodic kilns are usually used at smaller facilities or for second-firing after glazing.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26715]: "Periodic kilns are usually used at smaller facilities or are used primarily for second-firing a product after a glaze has been applied."

## 2.3 United States, area sources (40 CFR 63 Subpart RRRRRR and the 2007 preambles)

#### US EPA area-source rule (D-04 to D-06, D-22 to D-27): Applicability and exclusions

- CLAIM: Subpart RRRRRR applies to area-source clay ceramics facilities with an atomized glaze spray booth or a kiln firing glazed ware that process more than 45 Mg/yr (50 tpy) of wet clay.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11435(a)]: "with an atomized glaze spray booth or kiln that fires glazed ceramic ware, that processes more than 45 megagrams per year (Mg/yr) (50 tons per year (tpy)) of wet clay and is an area source of hazardous air pollutant (HAP) emissions"
- CLAIM: The affected source is all atomized glaze spray booths and all kilns that fire glazed ware at the facility.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11436(b)]: "The affected source includes all atomized glaze spray booths and kilns that fire glazed ceramic ware located at a clay ceramics manufacturing facility."
- CLAIM: Artisan potters, art studios, school and university ceramic programs, and any facility using less than 45 Mg/yr (50 tpy) of wet clay are outside the regulated category.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "the following types of facilities are not part of the regulated category: artisan potters, art studios, school and university ceramic arts programs, and any facility that uses less than 45 Mg/yr (50 tpy) of wet clay"
- CLAIM: EPA's stated reason is that such facilities' emissions were not in the 1990 baseline inventory used to list the category.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53841]: "Urban HAP emissions from these facilities were not included in the 1990 baseline emissions inventory that was used as the basis for the area source category listing."
- CLAIM: The target pollutants ("clay ceramics metal HAP") are compounds of chromium, lead, manganese and nickel.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "Clay ceramics metal HAP means an oxide or other compound of chromium, lead, manganese, or nickel"
- CLAIM: A kiln under this subpart is equipment for curing or firing glaze on ware, continuous or batch.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "Kiln means equipment used for the initial curing or firing of glaze on ceramic ware. A kiln may operate continuously or by batch process."
- CLAIM: EPA identified 51 area-source facilities that would be subject to the rule.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53840]: "51 area source facilities with spray glaze operations or kilns that fire glazed ceramic ware that would be subject to the final clay ceramics manufacturing area source NESHAP"

#### US EPA area-source rule (D-04 to D-06, D-22 to D-27): Kiln requirements

- CLAIM: Each kiln firing glazed ware must keep peak temperature below 1540 °C (2800 °F) and either burn natural gas or an equivalent clean fuel, or be electric.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11438(a)]: "you must maintain the peak temperature below 1540 °C (2800 °F) and comply with one of the management practices in paragraphs (a)(1) and (2) of this section: (1) Use natural gas, or equivalent clean-burning fuel, as the kiln fuel; or (2) Use an electric-powered kiln."
- CLAIM: The only kiln monitoring is a daily check of peak firing temperature, with corrective action if 1540 °C is exceeded.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11440(a)]: "you must conduct a daily check of the peak firing temperature. If the peak temperature exceeds 1540 °C (2800 °F), you must take corrective action according to your standard operating procedures."
- CLAIM: EPA found no control devices in use on kilns at clay ceramics area sources.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53841]: "No APCD are used by area sources in the clay ceramics manufacturing industry to control emissions from kilns."
- CLAIM: EPA was not aware of any add-on technique being used to reduce PM from kilns of any type or size in this industry, and so set GACT for kilns as natural gas or equivalent fuel.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "we are not aware of any add-on control techniques being used to reduce PM emissions from kilns. Consequently, we determined GACT for kilns to be using natural gas, or an equivalent fuel, for all firing of glazed ceramic ware."
- CLAIM: EPA attributed kiln emissions from glazed ware primarily to materials volatilized from the glaze.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53841]: "Emissions from kilns firing glazed ceramic ware consist primarily of volatilized materials from the glaze."
- CLAIM: EPA estimated that about 80 to 90 percent of PM and metal HAP came from spray glazing and 10 to 20 percent from kilns.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53841]: "(about 80 to 90 percent from spray glaze operations and 10 to 20 percent from kilns)"
- CLAIM: As the basis for the kiln peak-temperature limit, EPA stated that the lowest volatilization temperature among the target metals is approximately 1740 °C (for lead) and the highest industry peak firing temperature is approximately 1370 °C.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "the lowest volatilization temperature is approximately 1740[deg]C (3160[deg]F) for lead. Based on available information, the highest peak firing temperature used in the clay ceramics manufacturing industry is approximately 1370[deg]C (2500[deg]F)."
- CLAIM: In the final rule EPA described the temperature limit as preventing volatilization of the glaze metals.
  QUOTE [D-24-fr-2007-area-source-final FR p.73185]: "Keeping kiln peak firing temperatures below the volatilization temperatures of the clay ceramics metal HAP in the spray glazes would also be effective in preventing volatilization of the clay ceramics metal HAP."
- CLAIM: EPA estimated lead emissions at about 4.1 Mg/yr (4.5 tpy), mostly from the two dinnerware facilities still using leaded glazes.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53841]: "Lead emissions are estimated at about 4.1 Mg/yr (4.5 tpy), and most of those emissions come from the two dinnerware facilities still using leaded glazes."

#### US EPA area-source rule (D-04 to D-06, D-22 to D-27): Atomized glaze spray booth requirements

- CLAIM: Facilities using more than 227 Mg/yr (250 tpy) of wet glaze must control each atomized spray booth with a control device, or use the low-HAP glaze management practice.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11438(c)]: "that uses more than 227 Mg/yr (250 tpy) of wet glaze(s), you must comply with the equipment standard requirements in paragraph (c)(1) of this section or the management practice in paragraph (c)(2) of this section. (1) Control the emissions from the atomized glaze spray booth with an air pollution control device (APCD), as defined in § 63.11444."
- CLAIM: The low-HAP alternative is wet glaze containing less than 0.1 weight percent clay ceramics metal HAP.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11438(c)]: "(2) Alternatively, use wet glazes containing less than 0.1 (weight) percent clay ceramics metal HAP."
- CLAIM: Facilities using 227 Mg/yr (250 tpy) or less of wet glaze may instead simply employ waste minimization practices.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11438(d)]: "that uses 227 Mg/yr (250 tpy) or less of wet glaze(s), you must comply with one of the management practices or equipment standards in paragraphs (d)(1) and (2) of this section. (1) Employ waste minimization practices, as defined in § 63.11444; or"
- CLAIM: Waste minimization practices include HVLP spraying, careful cleanup, operating spray equipment per the manufacturer and avoiding spills.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11444 definitions]: "minimizing glaze overspray emissions using HVLP spray equipment (defined in this section) or similar spray equipment; minimizing HAP emissions during cleanup of spray glazing equipment"
- CLAIM: The control device must be operated per the manufacturer's specifications; no numeric emission limit or efficiency is set.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11438(c)]: "(i) Operate and maintain the APCD in accordance with the equipment manufacturer's specifications; and"
- CLAIM: Wet control systems on spray booths require a daily check of water flow, weekly leak inspection and a 12-month interior inspection.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11440(b)]: "(A) You must conduct a daily inspection to verify the presence of water flow to the wet control system. (B) You must conduct weekly visual inspections of the system ductwork and control equipment for leaks. (C) You must conduct inspections of the interior of the wet control system (if applicable) to determine the structural integrity and condition of the control equipment every 12 months."
- CLAIM: Baghouses on spray booths require weekly ductwork leak inspection and a 12-month interior/filter inspection.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11440(b)]: "(A) You must conduct weekly visual inspections of the system ductwork for leaks. (B) You must conduct inspections of the interior of the baghouse for structural integrity and to determine the condition of the fabric filter every 12 months."
- CLAIM: A daily 30-minute Method 22 no-visible-emissions test is an accepted alternative to the periodic inspections.
  QUOTE [D-06-ecfr-63-RRRRRR §63.11440(b)]: "Conducting a daily 30-minute visible emissions (VE) test (i.e., no visible emissions) using EPA Method 22 (40 CFR part 60, appendix A-7); or"
- CLAIM: All known area sources above the 250 tpy glaze threshold already had PM controls such as a water-wash system or wet scrubber on spray glazing.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "All of the known area source facilities above the threshold of 227 Mg/yr (250 tpy) with atomized spray glaze operations are controlled for PM emissions (e.g., water-wash system or wet scrubber)"
- CLAIM: EPA lacked performance test or actual emission data for most spray booths in that subcategory.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "We lack empirical data for a majority of the facilities in this subcategory for performance testing or actual emission rates associated with spray glaze booths."
- CLAIM: EPA therefore set GACT for larger glaze users as an equipment requirement: wet control systems for PM.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "be an equipment requirement: wet control systems for PM emissions"
- CLAIM: For smaller glaze users EPA found add-on controls not cost-effective: about $71,000/Mg of PM and $10 million/Mg of metal HAP.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "average cost of approximately $71,000/Mg ($64,000/ton) of PM and $10 million/Mg ($9 million/ton) of metal HAP"
- CLAIM: EPA's analysis put about 88 percent of wet glaze use and 75 percent of metal HAP emissions at 11 facilities above the threshold.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53842]: "approximately 88 percent of wet glaze usage and 75 percent of clay ceramics metal HAP emissions are associated with 11 clay ceramic manufacturing area source facilities"
- CLAIM: EPA treated PM as the surrogate on the ground that each target metal compound behaves as PM when released and PM controls perform comparably on them.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53841]: "When released, each of the clay ceramics metal HAP compounds behaves as PM. The control technologies used for the control of PM emissions achieve comparable levels of performance on the individual clay ceramics metal HAP emissions."
- CLAIM: EPA stated that the final area-source standard codifies the control approach already in use in the category.
  QUOTE [D-24-fr-2007-area-source-final FR p.73186]: "the GACT standard being finalized today codifies the existing effective HAP control approach being used by sources in the category"
- CLAIM: EPA estimated the only cost to affected clay ceramics area sources as recordkeeping and one-time reporting, $974 per facility.
  QUOTE [D-25-fr-2007-area-source-proposed FR p.53854]: "The cost associated with recordkeeping and the one-time reporting requirements is estimated to be $974 per facility."

# PART 3 — RESIDUES (captured dust, spent sorbent, scrubber liquor)

#### Ceramic sector and general design sources

- CLAIM: The Ceramic BREF lists used sorption agents (granular limestone, limestone dust) as a process loss arising from flue-gas cleaning systems.
  QUOTE [D-01-ceramic-bref-2007 p.120]: "used sorption agents (granular limestone, limestone dust) arise from flue-gas cleaning"
- CLAIM: The BREF says smaller quantities of peeled-off saturated limestone can be added to clay block and facing brick manufacture, with a risk of efflorescence from its calcium sulphate content.
  QUOTE [D-01-ceramic-bref-2007 p.194]: "Smaller quantities of peeled off saturated limestone can be added to the manufacture of clay blocks and facing bricks, but it must be taken into account, that the calcium sulphate content of the saturated limestone may lead to efflorescence on the bricks."
- CLAIM: The BREF says saturated limestone can also be used in the cement, concrete and asphalt industry, and that disposal costs arise if no re-use is possible.
  QUOTE [D-01-ceramic-bref-2007 p.194]: "limestone in the cement, concrete and asphalt industry is also possible. If no re-use is possible, additional disposal costs also have to be considered."
- CLAIM: The BREF says dust from a lime-based flue-gas cleaning system can contain adsorbent particles that affect product properties, so separate handling of off-gas streams helps reuse.
  QUOTE [D-01-ceramic-bref-2007 p.217]: "during the firing process. Also dust from a flue-gas cleaning system can contain adsorbent particles like lime"
- CLAIM: The BREF says gypsum from flue-gas cleaning cannot be re-used in the ceramic process but is used in the cement industry as a hardening regulator.
  QUOTE [D-01-ceramic-bref-2007 p.217]: "cannot be re-used in the process, but is used in the cement industry as a hardening regulator"
- CLAIM: EPA says wet scrubbers used for PM generate slurry or sludge requiring both wastewater treatment and solid waste disposal, with hazardous wastes subject to more stringent disposal.
  QUOTE [D-12-epa-catc-venturi-scrubber p.3]: "For PM applications, wet scrubbers generate waste in the form of a slurry or wet sludge.  This creates the need for both wastewater treatment and solid waste disposal. [...] If the solid waste is inert and nontoxic, it can generally be landfilled.  Hazardous wastes will have more stringent procedures for disposal."
- CLAIM: The Cost Manual describes typical wet-FGD wastewater treatment as raising pH to precipitate metals as hydroxides.
  QUOTE [D-21-epa-costmanual-wet-dry-scrubbers-acid-gas p.26]: "The typical wastewater treatment consists of increasing the pH to precipitate metals as metal hydroxides."
- CLAIM: EPA says wet ESP wash water is partly recycled and the remainder goes to a settling pond or dewatering stage, with disposal of the sludge.
  QUOTE [D-14-epa-catc-wet-esp-wire-pipe p.3]: "A portion of the fluid may be recycled to reduce the total amount of water required.  The remainder is pumped into a settling pond or passed through a dewatering stage, with subsequent disposal of the sludge"
- CLAIM: UK PG3/4 says collected fine dust from dry arrestment plant should be recycled within the process or discharged directly into bags or drums in an enclosed, extracted filling booth.
  QUOTE [D-28-uk-pg3-4-lead-glass-frit-2004 p.20]: "Suitable practices include: (i) recycling within the process or (ii) discharging from the arrestment equipment directly into bags or drums in an enclosed filling booth extracted to a dust collector"
- CLAIM: UK SG7's waste table routes scrubber liquors and sludges to licensed waste disposal after minimisation.
  QUOTE [D-29-uk-sg7-ceramics-2007 p.57]: "Scrubber liquors and sludges Minimised, then to licensed waste disposal"
- CLAIM: At the German brick plant in the 2024 report, the separated reaction lime from the Ca(OH)2 bag filter is used as a fertiliser after regular testing.
  QUOTE [D-36-zi-hellmich-roeben-2024 "Performance and description of the new system"]: "This can be used as a fertiliser and is recognised and regularly tested as a fertiliser by the Chamber of Agriculture and the Trade Inspectorate."
- CLAIM: The IFC glass guideline says the cost of by-product disposal is very high and can double the abatement operating costs.
  QUOTE [D-31-ifc-ehs-glass-2007 p.3]: "The cost of by product disposal is very high and can double these operating costs."

#### Ceramic sector, 2026 revision (CER BREF Final Draft April 2026, D-37 — a draft, not adopted)

- CLAIM: The 2026 CER BREF final draft lists hazardous and non-hazardous waste from spent sorbent and replaced filter bags as a cross-media effect of dry scrubbing with a filter.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "Hazardous and non-hazardous waste/residues due to the spent sorbent and to the replacement of filter bags."
- CLAIM: The final draft says dry scrubbing doses closer to stoichiometric than cascade systems and so produces less waste.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "In dry scrubbing, the dosing of sorbent/reagent is closer to stoichiometric ratio than in other techniques (e.g. cascade-type packed bed sorber system) and therefore the amount of waste/residues is lower."
- CLAIM: The final draft warns that reusing saturated reagent in the clay mix may cause efflorescence.
  QUOTE [D-37-cer-bref-final-draft-2026 p.618]: "The reuse of saturated reagent in the clay mix may lead to efflorescence in the ceramic products."
- CLAIM: The draft BAT conclusions note that reaching lower emission levels may increase hazardous and non-hazardous waste from off-gas cleaning.
  QUOTE [D-37-cer-bref-final-draft-2026 p.695]: "The achievement of lower emission levels within the BAT-AEL range may increase the amount of hazardous and non-hazardous waste arising from off-gas cleaning"

#### Glass sector (Glass BREF 2013, D-02; BAT conclusions 2012/134/EU, D-03): Residues: filter dust, spent sorbent, scrubber liquor and sludge

- CLAIM: Dry or semi-dry scrubbing creates a solid stream up to ten times greater than the dust abated; if it cannot be recycled to the furnace it becomes a waste stream.
  QUOTE [D-02-glass-bref-2013 p.216]: "dry or semi-dry scrubbing which creates a solid material stream up to ten times greater than the dust abated. If this can be recycled to the furnace there will be an overall reduction in the consumption of raw materials; if not, there will be a waste stream to dispose of."
- CLAIM: Collected dust can be recycled to the furnace in most cases, replacing part of the raw materials, including where appropriate materials containing fluoride and lead.
  QUOTE [D-02-glass-bref-2013 p.216]: "In practice, the collected dust can be recycled in most cases and, depending on the sorbent chosen, the material can replace a portion of the other raw materials particularly sodium sulphate (and where appropriate materials containing fluoride and lead)."
- CLAIM: In most cases the dry-scrubbing residue that cannot be recycled is considered hazardous waste (depending on composition) and may need long-distance transport, e.g. to salt mines in Germany.
  QUOTE [D-02-glass-bref-2013 p.294]: "In most cases this waste is considered hazardous (depending on chemical composition), and from locations where landfill areas do not exist, the waste has to be transported over long distances to other countries (e.g. to salt mines in Germany)"
- CLAIM: Sodium-based sorbents enrich the filter dust in NaCl, which causes refractory attack if the dust is returned to the furnace.
  QUOTE [D-02-glass-bref-2013 p.288]: "the high reduction rate of sodium carbonate and sodium bicarbonate towards HCl causes a significant enrichment in NaCl of the filter dust, which can generate problems when reintroduced into the furnace in the batch composition."
- CLAIM: Closed-loop dust recycling can build up metals, fluorides and chlorides; lead in filter dust can accumulate progressively in the glass.
  QUOTE [D-02-glass-bref-2013 p.289]: "This can be a problem for metals, fluorides and chlorides as well as sulphur. The presence of metals in the filter dust, particularly lead, can contribute to a progressive accumulation in the glass mass."
- CLAIM: Recycled abatement dusts contain fluoride and chloride salts that can build up in the system.
  QUOTE [D-02-glass-bref-2013 p.300]: "recycled dusts from abatement equipment contain fluoride and chloride salts, which can build up in the system"
- CLAIM: In most cases there is no economically viable external reuse for the collected material, and its legal definition as waste is a further barrier.
  QUOTE [D-02-glass-bref-2013 p.292]: "However, in most cases there is no economically viable external reuse option for the material. Existing legislative requirements defining such materials as waste may act as additional barriers to external recycling."
- CLAIM: Landfilling of flue-gas desulphurisation waste is described as increasingly difficult and may need pretreatment to avoid leaching.
  QUOTE [D-02-glass-bref-2013 p.289]: "The landfilling of the waste generated by the flue-gas desulphurisation system is becoming increasingly difficult and may require pretreatment to avoid leaching."
- CLAIM: The BREF cost tables assume a filter dust disposal cost of EUR 400/tonne.
  QUOTE [D-02-glass-bref-2013 p.448]: "(1) The costs for filter dust disposal are assumed to be EUR 400/tonne."
- CLAIM: Both example borosilicate special-glass bag filter installations using Ca(OH)2 reused 0 % of their filter dust in the batch.
  QUOTE [D-02-glass-bref-2013 p.233]: "Table 4.10: Examples of actual costs of bag filters applied to the special glass sector in two installations [...] Type of glass Borosilicate, white Borosilicate [...] Type of sorbent Ca(OH)2 Ca(OH)2 [...] Reuse of filter dust in the batch formulation 0 % 0 %"
- CLAIM: Frit plants generally recycle the dust collected in abatement systems, which the BREF says has no significant impact on the product.
  QUOTE [D-02-glass-bref-2013 p.184]: "the only material to be recycled is generally the dust collected in the abatement systems, which has no significant impact upon the product, although it implies planning and frequent recycling."
- CLAIM: Wet scrubber liquor must go to waste water treatment and the insoluble matter is collected as sludge by sedimentation or filtration; in most cases the sludge is very difficult to reuse in the glass batch.
  QUOTE [D-02-glass-bref-2013 p.297]: "The resulting liquid has to be treated by a waste water process and the insoluble matter is collected by sedimentation or by filtration to extract the solid material or sludge in a concentrated form. The concentrated sludge is often dried or part of the water is removed before disposal. In most cases it is very difficult to reuse the sludge as a raw material in a batch composition for glass."
- CLAIM: Waste separated from process water systems is in general not recycled and is landfilled.
  QUOTE [D-02-glass-bref-2013 p.333]: "In general, waste separated from the process water systems is not recycled and is disposed of to landfill."
- CLAIM: Acidic waste from HF wet scrubbers needs neutralisation before discharge (or H2SiF6 recovery), and soluble lead sulphate in lead-crystal polishing effluent can be precipitated and separated to <0.5 mg/l lead.
  QUOTE [D-02-glass-bref-2013 p.331]: "Using these techniques it should be possible to reduce lead levels to <0.5 mg/l. [...] The acidic waste from the wet scrubbers will require neutralisation before discharge."
- CLAIM: Lime treatment of acid polishing water gives a sludge of CaSO4 with low amounts of CaF2 that is treated externally for possible reuse, e.g. in the cement industry.
  QUOTE [D-02-glass-bref-2013 p.307]: "The sludge generated from water treatment consists of CaSO4 and low amounts of CaF2 and is treated externally for possible reuse (e.g. cement industry)."
- CLAIM: BAT 14 includes recycling of dust in the batch formulation where quality requirements allow.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU s.1.1.6 BAT 14]: "Recycling of dust in the batch formulation where quality requirements allow for it"
- CLAIM: The selenium BAT-AEL footnote notes that the lowest levels require a high stoichiometric reagent ratio and generate a significant solid waste stream.
  QUOTE [D-03-glass-bat-conclusions-2012-134-EU footnote 60]: "In this case, a high stoichiometric ratio (reagent/pollutant) is applied and a significant solid waste stream is generated."

#### US EPA rule record (D-04 to D-06, D-22 to D-27): Residues and wastes

- CLAIM: Spent lime and PM collected by a DIFF fabric filter are disposed of as solid waste.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "The spent lime and PM collected by the fabric filter are then disposed of as solid waste."
- CLAIM: One brick facility shipped its spent lime to a landfill that used it to solidify liquid hazardous waste, paying only shipping.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47899]: "One facility ships the lime to a landfill where it is used to solidify liquid hazardous waste. The facility does not have to pay for spent lime disposal (other than shipping costs) because the lime is useful to the landfill."
- CLAIM: Commenters said DIFF and DLS/FF produce large amounts of solid waste that is difficult and expensive to dispose of.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "Commenters stated that DIFF and DLS/FF systems produce large amounts of solid waste that is difficult and expensive to dispose of."
- CLAIM: EPA computed DIFF solid waste as unreacted lime plus reaction products plus captured PM.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26710]: "We calculated the solid waste by taking the difference between the amount of lime injected into the system and the amount of reacted lime, and then adding the amount of reaction products and PM captured."
- CLAIM: DLA use produces spent limestone that is discharged from the adsorber and must be disposed of.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26710]: "The solid waste disposal impacts that result from the use of DLA include the disposal of the spent limestone that is discharged from the DLA."
- CLAIM: The 2003 estimate of added solid waste from existing sources was 65,200 Mg/yr (71,900 tpy).
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26710]: "Implementation of today's final rule is estimated to increase solid waste from existing sources by 65,200 Mg/yr (71,900 tpy)."
- CLAIM: In the 2015 rule EPA defined the solid waste impact as particulate captured by the control device and disposed of rather than reused or recycled.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65512]: "solid waste impacts consist of the particulate captured by the APCD that is disposed of as waste (not reused or recycled)"
- CLAIM: The 2015 nationwide solid waste estimate for the brick rule was 5,210 tpy.
  QUOTE [D-22-fr-2015-brick-clay-neshap-final FR p.65512]: "with energy impacts of 461,000 MMBtu/yr and solid waste impacts of 5,210 tpy"
- CLAIM: A scrubber-controlled brick kiln could generate about 5 million gallons per year of wastewater, based on a 10 gallon per minute blowdown.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26710]: "could generate as much as about 5 million gallons per year of waste water (based on a 10 gallon per minute scrubber blowdown, which is the maximum permitted amount in the industry)"
- CLAIM: The brick facility operating wet scrubbers in 2002 discharged scrubber wastewater directly to the sewer, an option EPA noted is not available to all facilities.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47900]: "The facility that is currently operating wet scrubbers discharges the scrubber wastewater directly to the sewer. This water disposal option is not available to all facilities"
- CLAIM: The magnesium hydroxide scrubber's reaction products are salts including magnesium fluoride, magnesium chloride and magnesium sulfate.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47900]: "reacts with HF, HCl, and SO2 to form several salts, including magnesium fluoride (MgF2), magnesium chloride (MgCl2), and magnesium sulfate (MgSO4)."
- CLAIM: The magnesium hydroxide scrubber can discharge to sewer or use a spray dryer (evaporator) to eliminate liquid waste.
  QUOTE [D-27-fr-2002-brick-clay-neshap-proposed FR p.47900]: "The system can be designed to discharge directly to a sewer if available or can include a spray dryer (i.e., evaporator) to eliminate the liquid waste."
- CLAIM: Commenters said scrubber wastewater cannot be recycled into the brick body because its soluble salts cause scumming and efflorescence.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26695]: "wastewater back into the brick body is not an option because of problems created by the soluble salts in the water (e.g., scumming and efflorescence)"
- CLAIM: EPA excluded wet scrubbers from its 2003 ranking of controls for existing kilns because many facilities lack proven wastewater disposal options.
  QUOTE [D-26-fr-2003-brick-clay-neshap-final FR p.26700]: "We excluded WS from our ranking of controls for existing sources because many facilities do not have proven wastewater disposal options."
- CLAIM: ESPs and fabric filters on glass furnaces generate no wastewater, and glass makers usually recycle captured baghouse and ESP fines into the furnace batch.
  QUOTE [D-24-fr-2007-area-source-final FR p.73194]: "they usually recycle internal captured baghouse and ESP fines into the raw material to be fed back into the furnace"
- CLAIM: EPA stated that pre-vitrified materials do not re-emit metal HAP when remelted.
  QUOTE [D-24-fr-2007-area-source-final FR p.73192]: "pre-vitrified materials do not re-emit metal HAP when remelted"

# EXCLUDED — full text not retrieved (no findings drawn from these)

- Sindram M. et al., paper on dry and semi-dry sorption for tile-kiln flue gas, Qualicer 2008 — https://www.qualicer.org/recopilatorio/ponencias/pdfs/0823013e.pdf — host did not resolve (DNS failure from both curl and WebFetch); no Wayback copy (404). UNVERIFIED LEAD: a search snippet says it covers fabric-filter sorbent injection at roughly 120–240 °C.
- Celades I. et al. (Universitat Jaume I / ITC), paper on acid-compound emissions in ceramic tile manufacture — https://core.ac.uk/download/362653019.pdf — CORE returned 403 to curl. UNVERIFIED LEAD: a search snippet says spray drying and tile firing are the main sources of acid compounds.
- Monfort E. et al. (ITC Castellón) papers on tile-kiln flue-gas cleaning in Boletín de la Sociedad Española de Cerámica y Vidrio — no open full text was located by search in this session. UNVERIFIED LEAD: none recorded.
- "HF Absorb – the decentralized modular fluorine absorption system", ZI 7-8/2012 — https://www.zi-online.info/en/artikel/artikel_en_1460075.html — only a teaser (530 words including page furniture; extract.py flagged it as under 800 words); the full technical paper is behind the print issue. UNVERIFIED LEAD: the teaser describes decentralized modular HF absorbers placed beside the kiln.
- US EPA, Control Techniques for Lead Air Emissions, EPA-450/2-77-012 (1977) — no NEPIS or other full-text copy located by search. UNVERIFIED LEAD: cited by AP-42 Section 12.11 as a reference.
- CER BREF Updated Draft 1 (November 2024) — https://web.archive.org/web/2025id_/https://eippcb.jrc.ec.europa.eu/sites/default/files/2025-01/CER_D1_Updated_BW_web-bref.pdf — download stopped at exactly 5 MiB (truncated PDF); not used. Superseded by the April 2026 final draft (D-37), which was retrieved in full.
- Official hosts eippcb.jrc.ec.europa.eu / bureau-industrial-transformation.jrc.ec.europa.eu (redirected to a "temporary unavailability of services" page) and www3.epa.gov / www.epa.gov (403 to curl and to WebFetch): the same documents were taken from Internet Archive snapshots instead, as listed in the Sources table.
- US EPA docket technical memoranda for Subparts KKKKK/JJJJJ (regulations.gov), German TA Luft and VDI guidelines: not attempted in this session; nothing is drawn from them.

**Retrieved in full but not registered as sources (no findings drawn; copies remain only in the session scratchpad):** AP-42 background document for Section 11.7 (b11s07_1996.pdf, gaftp.epa.gov; repeats the AP-42 control text); UK PG3/17(12) china and ball clay processes; UK Sector Guidance Note SG2 glass manufacture; Irish EPA BAT Guidance Note for the ceramic sector (largely restates the 2007 BREF).

# LOOKED FOR, NOT FOUND IN ANY RETRIEVABLE FULL TEXT

Across the ceramic-sector, AP-42, EPA design and UK/IFC sources (D-01, D-07 to D-21, D-28 to D-37):

- No measured removal efficiency for tin (or for lead, cadmium, zinc or boron individually) across any control device on a ceramic kiln. Tin appears only as a clean-gas value below 0.1 mg/m3 after a lime packed-bed adsorber at one sanitaryware plant (D-01), in the UK frit metal grouping (D-28), as a component of lead-smelter particulate (D-11) and in the list of metals reported in the 2026 data collection (D-37).
- No BAT-AEL for metals in kiln flue-gas in the 2007 Ceramic BREF; the 2026 final draft proposes values only for cadmium, chromium and nickel, and none for lead, tin, zinc or boron.
- No documented add-on control system sized for a studio or art-pottery kiln (roughly 10 to 100 cubic feet), with size, cost or performance. The smallest duties documented are: module adsorbers for "very low flowrates" (D-01 Table 4.7, no flow figure), a decoration-firing kiln raw gas of 1000 – 3000 m3/h with no control described (D-01 Table 3.37), HEPA packs from "hundreds" of scfm (D-17) and factory-built baghouses below 0.10 standard m3/s (D-13).
- No statement of the gas temperature at which tin, lead, cadmium or zinc species have condensed ahead of a filter. The only species-specific condensation statements are in the Glass BREF (boric acid species, sodium sulphate).
- No size-resolved (fractional) efficiency data for a fabric filter, venturi or wet ESP measured on ceramic-kiln or frit-smelter fume; the frit data are whole-stream emission factors (D-07) and the venturi figures are generic (D-12, D-19).
- No pressure drop or liquid-to-gas ratio for the venturi scrubbers behind the AP-42 frit-smelter factor (D-07).
- No ceramic-kiln application of a wet ESP, HEPA filter or ceramic candle filter in the 2007 Ceramic BREF or in AP-42; the 2026 final draft mentions wet ESPs only generically as a polishing stage after wet scrubbing.
- No hazardous-waste classification code, leach test or metal content for spent kiln sorbent, filter dust or scrubber sludge in the ceramic-sector sources; the documents speak only of "hazardous and non-hazardous waste" (D-37), reuse limits (D-01) and "licensed waste disposal" (D-29).
- No open full text of the peer-reviewed tile-kiln flue-gas cleaning studies (Monfort, Celades, Gomar et al.) or of peer-reviewed work on bag-filter capture of boron in glass furnaces could be retrieved; boron capture rests on the Glass BREF alone.

From the Glass BREF 2013 and 2012/134/EU (D-02, D-03):

- No removal efficiency (per cent) is given for tin, lead, cadmium, antimony, arsenic or zinc individually across a bag filter, ESP, dry scrubber or wet scrubber; only selenium (SeO2) has tabulated efficiencies. Metals are otherwise covered only by outlet concentrations / BAT-AEL sums.
- No particle-size-resolved (fractional) efficiency curve for any device, and no venturi pressure-drop-versus-efficiency data; venturi scrubbers are dismissed qualitatively.
- No pressure drop figures (Pa / mbar) for bag filters, ESPs, ceramic filters or wet scrubbers; only qualitative "high"/"low" statements.
- No quantified boron (boric acid) removal efficiency for any device; the BREF states that "very limited information is available on the reduction levels".
- No statement of the temperature at which lead, tin, cadmium, antimony or arsenic species have condensed; condensation temperatures are given only for sodium sulphate (about 800 °C) and boron species (below 200 °C / 160 °C / as low as 60 °C).
- No use of HEPA filters, activated carbon or wet ESP on melting furnace flue gas is described (wet ESP appears only for mineral wool forming/curing off-gas, which was not extracted here).
- No abatement design, cost or performance data specifically for pot furnaces, day tanks or other discontinuous melters, other than the 13 % O2 reference condition and the NASU ESP trial on two pot furnaces.
- No BAT-AEL specific to tin from melting furnaces; Sn appears only inside the wider metal sum and in the hot-end coating BAT-AEL (< 5 mg/Nm3 as Sn).
- No waste classification code or leaching test data for filter dust; only the statement that it is "in most cases" considered hazardous depending on composition.
- Frits: no separate description of a frit-furnace scrubber installation (sorbent rate, filter temperature, measured HF or metal removal); only typical outlet levels and BAT-AELs.

From the US EPA rule texts (D-04 to D-06, D-22 to D-27):

- No measured removal efficiency for any individual metal (lead, cadmium, tin, zinc, boron, chromium, etc.) across any kiln control device; metals are handled only through the PM surrogate. Tin, zinc and boron are not regulated pollutants in any of the three subparts.
- No particle-size data for kiln fume and no statement of fabric filter, scrubber or ESP efficiency versus particle size.
- No statement of the gas temperature needed at a fabric filter for metals to have condensed; the only temperature provisions are the minimum control-device inlet temperature (to protect the device) and, for glass furnaces, a maximum bag temperature.
- No pressure-drop values, air-to-cloth ratios, liquid-to-gas ratios, limestone bed depths or residence times for DIFF, DLS/FF, DLA or wet scrubbers (the rules require site-specific values set during performance tests).
- No add-on control device documented on any periodic/batch/shuttle kiln other than the single unsuccessful DLA trial on a brick periodic kiln; no size or cost for such a system.
- No measured efficiency or outlet concentration for glaze spray booth water curtains, water-wash systems or wet scrubbers.
- No waste classification (hazardous vs non-hazardous) for spent lime, spent limestone, scrubber liquor or glaze booth wash water; no fluoride or metal content of those residues.
- No wet ESP, HEPA, ceramic candle filter or venturi scrubber is discussed for kilns in these documents.
- Subpart RRRRRR sets no requirement for kiln exhaust capture or treatment and no numeric emission limit for any pollutant.

# QUOTE CHECK

Checker command: `checkquotes.py industrial_controls.md sources/text`. Final summary line:

`reference/fume-capture/notes/1-kiln-volatile-metal-capture/industrial_controls.md: 689 quotes, 689 verified, 0 failed`

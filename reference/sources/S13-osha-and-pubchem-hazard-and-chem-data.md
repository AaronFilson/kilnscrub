# S13 — U.S. OSHA Chemical Sampling Data & NIH/NLM PubChem Public-Domain Chemical Records

- **Citations:**
  1. U.S. Department of Labor, Occupational Safety and Health Administration (OSHA). *OSHA Occupational Chemical Database — Carbon Monoxide (CAS 630-08-0)* (`chemicaldata/462`).
  2. U.S. National Library of Medicine (NIH/NLM), *PubChem Compound Database* (incorporating U.S. federal agency records from NIOSH 2024, U.S. EPA 1998, USCG 1999, NTP 1992, and NLM HSDB).
- **Canonical URLs:**
  - OSHA CO: <https://www.osha.gov/chemicaldata/462>
  - PubChem REST/PUG-View: <https://pubchem.ncbi.nlm.nih.gov/compound/281> (CO), `/5234` (NaCl), `/313` (HCl), `/1119` (SO₂), `/516892` (NaHCO₃), `/10340` (Na₂CO₃), `/24437` (Na₂SO₃), `/6093208` (Ca(OH)₂), `/11430` (K₂CO₃), `/5362487` (S).
  - NCBI Public Domain Policy: <https://www.ncbi.nlm.nih.gov/home/about/policies/>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government works in the public domain under 17 U.S.C. § 105.
  - Verbatim NCBI policy notice (`ncbi.nlm.nih.gov/home/about/policies/`): *"Copyright Status of Webpages: Information that is created by or for the US government on this site is within the public domain."* Only U.S. federal agency records (OSHA, NIOSH, EPA, USCG, NTP, NLM HSDB, PubChem computed properties) are extracted below.
- **Inventory Items Covered:** `U0071` (IDLH 1,200 ppm part), `U0031` (HCl & SO₂ boiling points), `U0119` (NaCl density), `U1122` (NaHCO₃ solubility ceiling context), plus cross-check of molar masses (`U0058`, `U0340`–`U0343`, `U1114`–`U1116`, `U1119`, `U1123`).

## Verbatim OSHA Exposure Limits — Carbon Monoxide (`osha.gov/chemicaldata/462`)

- **OSHA PEL-TWA:** `50 ppm (55 mg/m³)`
- **NIOSH REL-TWA:** `35 ppm (40 mg/m³)`
- **NIOSH REL-Ceiling (REL-C):** `200 ppm (229 mg/m³)`
- **NIOSH IDLH:** **`1200 ppm`**

*(Resolves the NIOSH HTTP 403 block from Part 5 for the 1,200 ppm CO IDLH in `U0071` `pkg/scrubber/scrubber.go:374`. Note: the reduction-firing exhaust claim `10,000-50,000 ppm CO` in the same warning string remains unsourced -> `U0071` is **PARTIAL**.)*

## Verbatim PubChem Federal-Agency Property Records (PUG-View JSON)

*(Every quotation below is audited to originate exclusively from U.S. federal agency datasets — NOAA/EPA CAMEO Chemicals, U.S. DOE PAC Chemical Database, NIH/NLM HSDB, NIOSH, OSHA, USCG, or NTP — excluding all non-federal third-party entries.)*

- **Sulfur Dioxide (CID 1119) IDLH & Boiling Point:**
  - IDLH (CAMEO Chemicals / NIOSH / OSHA / NLM HSDB): `"100 ppm (NIOSH, 2024)"`
  - Boiling Point: `"14 °F at 760 mmHg (EPA, 1998)"` (CAMEO Chemicals); `"-10.05 °C @760 [mm Hg]"` (U.S. DOE PAC Chemical Database); `"-10.05 °C"` (NLM HSDB) — i.e., `263.10 K` vs. coded `263.13 K` (`0.01%`, `packedbed.go:281`, `U0031`).
- **Hydrogen Chloride (CID 313) Boiling Point:**
  - `"-121 °F at 760 mmHg (NIOSH, 2024)"` (CAMEO Chemicals / NIOSH / OSHA); `"-123 °F at 760 mmHg (USCG, 1999)"` (CAMEO Chemicals); `"-85.05 °C at 760 mm Hg"` (NLM HSDB) — i.e., `188.10 K` vs. coded `188.15 K` (`0.03%`, `packedbed.go:275`, `U0031`).
- **Sodium Chloride (CID 5234) Density (NLM HSDB):**
  - `"2.17 at 25 °C/4 °C"` (`2,170 kg/m³` vs. coded `NaClParticleDensity = 2160.0` in `pkg/model/units.go:69`, `U0119`, `0.5%` lower -> **DIFFERS**).
- **Sodium Bicarbonate (CID 516892) Aqueous Solubility (CAMEO/NTP & NLM HSDB):**
  - `"1 in 10 % at 77 °F (NTP, 1992)"` (CAMEO Chemicals); `"In water, 10.3 g/100 g water at 25 °C"` (NLM HSDB); `"Solubility in water = 6.4, 7.6, 8.7, 10.0, 11.3, 12.7, 14.2, 16.5, and 19.1 g/100g solution at 0, 10, 20, 30, 40, 50, 60..."` (NLM HSDB; `8.7 wt%` at 20 °C = `9.53 g/100 g water ≈ 0.79 lb/gal`, whereas coded cap `0.12 lb/gal = 14.4 g/L` in `recirc.go:141`, `U1122`, is ~15% of 20 °C saturation — a conservative design margin -> **PARTIAL**).

## Verbatim PubChem Computed Molecular Weights (PUG REST JSON)

| Compound | Formula | PubChem CID | Molecular Weight (g/mol) |
|---|---|---|---|
| Sodium Chloride | `ClNa` | 5234 | `58.44` |
| Hydrochloric Acid | `ClH` | 313 | `36.46` |
| Sulfur Dioxide | `O2S` | 1119 | `64.07` |
| Sodium Bicarbonate | `CHNaO3` | 516892 | `84.007` |
| Sodium Carbonate | `CNa2O3` | 10340 | `105.988` |
| Sodium Sulfite | `Na2O3S` | 24437 | `126.05` |
| Calcium Hydroxide | `CaH2O2` | 6093208 | `74.09` |
| Potassium Carbonate | `CK2O3` | 11430 | `138.205` |
| Sulfur | `S` | 5362487 | `32.07` |
| Water | `H2O` | 962 | `18.015` |
| Nitrogen | `N2` | 947 | `28.014` |
| Carbon Dioxide | `CO2` | 280 | `44.009` |
| Oxygen | `O2` | 977 | `31.999` |
| Methane | `CH4` | 297 | `16.043` |
| Carbon Monoxide | `CO` | 281 | `28.010` |

# S07 — U.S. EPA AP-42 Sections 1.1 (Bituminous Coal) and 1.6 (Wood Residue Combustion)

- **Citations:**
  1. U.S. EPA (Sept. 1998). *AP-42, Compilation of Air Pollutant Emission Factors*, Vol. I, 5th Ed., Chapter 1, Section 1.1: *"Bituminous and Subbituminous Coal Combustion"*.
  2. U.S. EPA (Sept. 2003). *AP-42, Compilation of Air Pollutant Emission Factors*, Vol. I, 5th Ed., Chapter 1, Section 1.6: *"Wood Residue Combustion in Boilers"*.
- **Canonical URLs:**
  - Sec. 1.1 PDF: <https://www.epa.gov/sites/default/files/2020-09/documents/1.1_bituminous_and_subbituminous_coal_combustion.pdf>
  - Sec. 1.6 PDF: <https://www.epa.gov/sites/default/files/2020-09/documents/1.6_wood_residue_combustion_in_boilers.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105.
- **Inventory Items Covered:** `U0055` (bituminous coal heating value part), `U0057` (wood/biomass heating value & moisture context).

## Verbatim Excerpts — Section 1.1 (Bituminous Coal, 52 pages)

- **Bituminous coal heating value (PDF p. 1, Sec. 1.1.1):**
  > "Generally, bituminous coals have heating values of 10,500 to 14,000 British thermal units per pound (Btu/lb) on a wet, mineral-matter-free basis.2 As mined, the heating values of typical U.S. bituminous coals range from 10,720 to 14,730 Btu/lb.3"
  *(Unit conversion: `10,500–14,000 Btu/lb = 24.42–32.56 MJ/kg`; coded bituminous coal LHV `25.5 MJ/kg` in `U0055` sits inside this range -> **PARTIAL**, as proximate ash/moisture/stoichiometry `15% ash, 6% moisture, C1H0.78O0.09` are representative studio assumptions not individually specified here.)*
- **Coal sulfur oxidation to SO₂ / SO₃ (PDF p. 5, Sec. 1.1.3.2):**
  > "On average, about 95 percent of the sulfur present in bituminous coal will be emitted as gaseous SOx, whereas somewhat less will be emitted when subbituminous coal is fired. ... [predominantly SO2, with a small] quantity of sulfur trioxide (SO3) and gaseous sulfates."

## Verbatim Excerpts — Section 1.6 (Wood Residue, 20 pages)

- **Wood / biomass heating value and moisture (PDF p. 1, Sec. 1.6.1):**
  > "Heating values for this residue range from about 4,500 British thermal units/pound (Btu/lb) of fuel on a wet, as-fired basis, to about 8,000 Btu/lb for dry wood. The moisture content of as-fired wood is typically near 50 weight percent for the pulp, paper and lumber industries and is typically 10 to 15 percent for the furniture industry. However, moisture contents may vary from 5 to 75 weight percent depending on the residue type and storage operations."
  *(Unit conversion: `8,000 Btu/lb = 18.61 MJ/kg` dry; at 12% moisture, `~16.4 MJ/kg` — consistent with `U0057` ag-biomass `12% moisture, LHV 16.5 MJ/kg` -> **PARTIAL**, since `8% ash` and stoichiometry are not specified in AP-42 1.6.)*
- **Table 1.6-5 (PDF p. 13, *Cumulative Particle Size Distribution for Wood/Bark-Fired Boilers*):**
  Uncontrolled wood-fired boilers exhibit fine fly-ash fractions with `67% <= 1.0 µm` to `24% <= 1.0 µm` and `76% <= 2.5 µm` to `54% <= 2.5 µm` (depending on stoker/reinjection configuration), confirming substantial sub-2.5 µm fly-ash loading in wood/solid-fuel flue gases.

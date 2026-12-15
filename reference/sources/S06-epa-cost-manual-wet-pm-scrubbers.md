# S06 — U.S. EPA Air Pollution Control Cost Manual: Wet Scrubbers for Particulate Matter (6th Ed.)

- **Citation:** Mussatti, D., & Hemmer, P. (U.S. EPA, 2002). *EPA Air Pollution Control Cost Manual*, 6th Edition, **EPA/452/B-02-001**, Section 6 (Particulate Matter Controls), Chapter 2: *"Wet Scrubbers for Particulate Matter"*.
- **Canonical URL:** <https://www.epa.gov/sites/default/files/2020-07/documents/cs6ch2.pdf>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105.
- **Inventory Items Covered:** `U0030`, `U0065`, `U0077`, `U0078`, `U0082`, `U0104`, `U0289`, `U0767`, `U0781`, `U0817`, `U0819`, `U1363`.

## Verbatim Excerpts (PDF Text Layer, 62 pages)

- **Mist eliminators — capture efficiency & pressure drop (PDF p. 18):**
  > "Mist eliminators remove between 90% and 99% of the liquid droplets from the waste gas stream [1]. There are two basic designs, chevron and mesh pad mist eliminators. ... Pressure drop across a mist eliminator is low, 0.5 to 1.0 inches of water column (in w.c.) All mist eliminators require periodic washing to remove buildup of PM [1]."
  *(Bears on `U0289` `cots.go:1079` claiming `>99%` and `U0030` `packedbed.go:128` flooring demister dP at `35 Pa = 0.14 inWC` -> **DIFFERS** on both.)*
- **Venturi L/G ratio (PDF p. 19):**
  > "Liquid flow rates between 7 and 10 gal/1000 ft3 give optimum performance. L/G ratios in this range produce fairly constant collection efficiencies given a constant pressure drop [13]."
  *(Conversion: `1 gal/1000 ft³ = 1.3368 × 10⁻⁴ m³/m³`; `7–10 gal/1000 ft³ = 0.000936–0.001337 m³/m³`. Matches `U0104` `0.0012 = 9.0 gal/1000 ft³`, `U0767` `0.0012`, `U0817` `0.001 = 7.5 gal/1000 ft³` -> **MATCH**.)*
- **Venturi throat velocity and pressure loss (PDF p. 20):**
  > "The highest gas velocity occurs at the center point of the narrowest cross-section, generally ranging from 45 to 150 meters per second (m/s) (150 to 500 feet per second (ft/s)). The resulting pressure loss of the gas stream across the venturi is in the range of 10 to 80 in w.c."
  *(Bears on `U0065` `50–90 m/s` studio band -> **PARTIAL**, sits inside 45–150 m/s.)*
- **Venturi throat length-to-diameter ratio (PDF p. 22):**
  > "For a cylindrical throat, a throat length to throat diameter ratio of 3:1 is the minimum recommended [13]."
  *(Bears on `U0082` `venturi.go:560` `1.5*throatDiam` -> **DIFFERS**.)*
- **Calvert venturi droplet-acceleration pressure drop (PDF pp. 31–32, Eq. 2.18):**
  > "One of the more widely accepted equations for estimating pressure drop across a venturi scrubber was published by Calvert [24]. The pressure drop is given as: `ΔP = 5.4 × 10⁻⁴ v² ρ_g (L/G)` (2.18), where ΔP = pressure drop across venturi in inches of water (in H2O), v = throat velocity in feet per second (ft/s), ρ_g = saturated gas stream density in pounds per cubic feet (lb/ft3), and L/G = liquid to gas ratio in gallons per 1000 cubic feet (gal/1000 ft3)."
  *(Note: Calvert's simplified Eq. 2.18 uses gas-density scaling while Yung–Calvert's SI momentum form `ΔP = β ρ_L v_t² (L/G)` in `U0819` `options.go:1130` scales with `ρ_L v_t² (L/G)` — **PARTIAL** for `U0819`.)*
- **Venturi converging / diverging section angles (PDF p. 40):**
  > "A relationship between C and L/G was developed for venturis with a 30° converging section, a 10° to 12° diverging section, and a gas density of 0.06 lb/ft3 [12]"
  *(Bears on `U0077` `25°` and `U0078` `7°` included angles -> **DIFFERS**.)*
- **Fan brake horsepower equation (PDF p. 46, Eq. 2.40):**
  > "the required fan brake horsepower can be calculated using the following equation from Section 1: `HP_fan = (ΔP Q_i) / (6356 η_fan)` (2.40), where HP_fan = fan brake horsepower, hp, η_fan = efficiency of the fan, and ΔP = pressure of the fan, in w.c."
  *(Exact match to `U0781` `options.go:674` `dryFanShaftHP = (motiveCFM * dryFanStaticInWC) / (6356.0 * dryFanEff)` -> **MATCH**.)*
- **Standard air density reference (PDF p. 40, Sec. 2.5.4.2):**
  > "Increasing the gas density above 0.075 causes the value of C, and hence v_t, to increase rapidly..." (`0.075 lb/ft³` standard air density, supporting `U1363` alongside `S09`).

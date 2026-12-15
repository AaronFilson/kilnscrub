# S12 — U.S. Code of Federal Regulations (eCFR): 40 CFR § 403.5, 40 CFR § 63.11444, and 29 CFR § 1910.1000

- **Citations:**
  1. **40 CFR § 403.5** — *National Pretreatment Standards: Prohibited Discharges* (U.S. EPA).
  2. **40 CFR § 63.11444** — *National Emission Standards for Hazardous Air Pollutants for Clay Ceramics Manufacturing Area Sources (Subpart RRRRRR): Definitions* (U.S. EPA).
  3. **29 CFR § 1910.1000, Table Z-1** — *Limits for Air Contaminants* (U.S. OSHA).
- **Canonical URLs (Official eCFR Renderer API, snapshot 2025-12-01):**
  - <https://www.ecfr.gov/api/renderer/v1/content/enhanced/2025-12-01/title-40?part=403&section=403.5>
  - <https://www.ecfr.gov/api/renderer/v1/content/enhanced/2025-12-01/title-40?part=63&section=63.11444>
  - <https://www.ecfr.gov/api/renderer/v1/content/enhanced/2025-12-01/title-29?part=1910&section=1910.1000>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal statutory/regulatory law (public domain, non-copyrightable government edicts & 17 U.S.C. § 105).
- **Inventory Items Covered:** `U1147`, `U1248` (partial — federal floor is pH ≥ 5.0; 6.5–8.5 is a stricter typical local POTW window), plus regulatory context for `U0071` (OSHA CO PEL 50 ppm).

## Verbatim Regulatory Text

### 40 CFR § 403.5(b) — Specific Prohibitions
> "(b) Specific prohibitions. In addition, the following pollutants shall not be introduced into a POTW: (1) Pollutants which create a fire or explosion hazard in the POTW, including, but not limited to, wastestreams with a closed cup flashpoint of less than 140 degrees Fahrenheit or 60 degrees Centigrade using the test methods specified in 40 CFR 261.21; (2) Pollutants which will cause corrosive structural damage to the POTW, but in no case Discharges with pH lower than 5.0, unless the works is specifically designed to accommodate such Discharges; (3) Solid or viscous pollutants in amounts which will cause obstruction to the flow in the POTW resulting in Interference; (4) Any pollutant, including oxygen demanding pollutants (BOD, etc.) released in a Discharge at a flow rate and/or pollutant concentration which will cause Interference with the POTW. (5) Heat in amounts which will inhibit biological activity in the POTW resulting in Interference, but in no case heat in such quantities that the temperature at the POTW Treatment Plant exceeds 40 °C (104 °F) unless the Approval Authority, upon request of the POTW, approves alternate temperature limits. (6) Petroleum oil, nonbiodegradable cutting oil, or products of mineral oil origin in amounts that will cause interference or pass through; (7) Pollutants which result in the presence of toxic gases, vapors, or fumes within the POTW in a quantity that may cause acute worker health and safety problems; (8) Any trucked or hauled pollutants, except at discharge points designated by the POTW."

### 40 CFR § 63.11444 — Clay Ceramics Manufacturing Facility Exemption
> "Clay ceramics manufacturing facility means a plant site that manufactures pressed tile, sanitaryware, dinnerware, or pottery. For the purposes of this area source rule, the following types of facilities are not part of the regulated category: artisan potters, art studios, school and university ceramic arts programs, and any facility that uses less than 45 Mg/yr (50 tpy) of wet clay. Clay ceramics metal HAP means an oxide or other compound of chromium, lead, manganese, or nickel, which were listed for Clay Ceramics Manufacturing in the Revised Area Source Category List ( 67 FR 70428 , November 22, 2002)."

### 29 CFR § 1910.1000 Table Z-1 — OSHA Permissible Exposure Limits (PELs)

| Substance | CAS No. | ppm | mg/m³ | Notes |
|---|---|---|---|---|
| Carbon monoxide | `630-08-0` | `50` | `55` | 8-hr TWA |
| Hydrogen chloride | `7647-01-0` | `(C)5` | `(C)7` | Ceiling limit |
| Sulfur dioxide | `7446-09-5` | `5` | `13` | 8-hr TWA |

## Verification Against Code

- **`U1147` (`pkg/studio/recirc.go:284`) & `U1248` (`pkg/studio/urban.go:1278`, `pH 6.5–8.5`):** 40 CFR § 403.5(b)(2) sets a federal prohibition floor of **pH < 5.0** (and § 403.5(b)(5) prohibits heat causing POTW treatment plant influent > 40 °C / 104 °F), while allowing stricter local POTW limits under § 403.5(c). The coded `6.5–8.5` target sits conservatively inside the federal `>= 5.0` floor, but `6.5–8.5` itself is a local POTW convention rather than the federal number -> **PARTIAL**.

# Science & Engineering Review: Verified Findings, Named Constants, Citations, and Remediation Plan

**Baseline:** commit `7e5549d` on `main`, reviewed and independently cross-audited against primary chemical, mechanical, and process-control literature on 2026-12-10.

**Evidence standard:** every number in this document was reproduced directly — by reading the cited code line, by running the tool or a test against the baseline, and by checking the primary published equation or manufacturer performance table. Findings are listed as `F1`–`F16` (including primary-source refinements from the secondary audit); each work package names the findings it closes and the named constants and literature citations introduced in code.

**How to run the gates after each package:** `make check` (`gofmt`, `go vet`, race tests) and `make coverage-branch` (thresholds: ≥ 85% line and ≥ 72% AST branch). Any change under `web/` also requires `make build-full` so the static bundle in `internal/web/static/` is re-synced, plus `make e2e-live`.

---

## Named Engineering Constants & Primary Citations

All magic numbers replaced during remediation are bound to named constants with inline literature citations:

| Constant Name | Value & Units | Package / File | Primary Engineering / Scientific Source |
|---|---|---|---|
| `AMCAStandardAirDensityKgM3` | `1.201385 kg/m³` (`0.075 lbm/ft³`) | `pkg/scrubber/blower.go` | AMCA Standard 210 / ASHRAE 51 (`70 °F`, `29.92 inHg` dry air); Aerovent / Twin City Fan *FE-1600* |
| `AMCAStandardAtmosphereInWC` | `407.0 inWC` (`101,325 Pa`) | `pkg/scrubber/blower.go` | Aerovent / Twin City Fan *FE-1600* Examples 5 & 6 suction density-ratio denominator |
| `DefaultVenturiDropletMicrons` | `50.0 µm` | `pkg/model/types.go` | U.S. EPA *Air Pollution Control Cost Manual* (`EPA/452/B-02-001`), Sec. 6 Ch. 2 (fine-atomized venturi header reference basis; `0` selects Nukiyama–Tanasawa 1939 passive shear) |
| `MorrisJacksonStonewareMWRFt2Hr` | `0.85 ft²/hr` (`0.08 m²/hr`) | `pkg/studio/frugal.go` | G. A. Morris & J. Jackson, *Absorption Towers* (Butterworths, 1953), Table 1 (`< 75 mm` / `< 3 in` unglazed chemical stoneware rings; *Coulson & Richardson's Chemical Engineering*, Vol. 6, §11.14.6 refers to Vol. 2 and quotes Kister/Norman); Perry's 8th ed. Table 14-16 (p. 14-79, doubled for water) |
| `EPAStandardRandomMWRFt2Hr` | `1.3 ft²/hr` (`0.12 m²/hr`) | `pkg/studio/frugal.go` | U.S. EPA *Air Pollution Control Cost Manual*, Sec. 5.2 Ch. 1, Eq. 1.24 (note: EPA transposed Morris & Jackson's `0.08` and `0.12 m²/hr` size assignments; `1.3 ft²/hr` applies in EPA's worked `2"` ring example and in Morris & Jackson to `> 3 in` rings, grids, plastics, and glazed porcelain) |
| `StandardWaterDensityLbFt3` | `62.4 lb/ft³` | `pkg/studio/frugal.go` | U.S. EPA *Air Pollution Control Cost Manual*, Sec. 5.2 Ch. 1, Eq. 1.24 worked HCl example |
| `PassiveDraftTargetMarginInWC` | `0.040 inWC` (`~10 Pa`) | `pkg/studio/frugal.go` | ASHRAE *Handbook — HVAC Systems and Equipment*, Ch. 31 (*Chimney, Vent, and Fireplace Systems*: wind/barometric draft stability margin) |
| `StandardJerrycanLiters` | `20.0 L` | `pkg/studio/frugal.go` | Standard `20 L` ISO/regional HDPE water jerrycan capacity |
| `SprayingSystems12JAirSCFMPerGPM` | `8.9 SCFM/GPM` (`ALR ≈ 0.080`) | `pkg/studio/options.go` | Spraying Systems Co., *Catalog 76B* (`1/2J` pressure-fed internal-mix setups: `155 gph @ 17.7 SCFM`, `135 gph @ 20.0 SCFM`, `147 gph @ 27.8 SCFM`) |
| `CatalogTwinFluidDropletMicrons` | `80.0 µm` | `pkg/studio/presets.go` | Lorenzetto & Lefebvre (1977), *AIAA J.* 15(7):1006–1010; Nukiyama & Tanasawa (1939); Lefebvre & McDonell (*Atomization and Sprays*, 2nd Ed., 2017): internal/external-mix water SMD at `ALR ≈ 0.07–0.11` (`25 µm` requires `ALR ≥ 0.50`, i.e. `> 55 SCFM/GPM`) |
| `StandardKilnFiringLoadFactor` | `0.62` | `pkg/studio/recirc.go` | F. L. Olsen, *The Kiln Book* (4th Ed., 2010); D. Rhodes, *Kilns: Design, Construction, and Operation* (3rd Ed.) — time-averaged thermal/evaporative firing load over a 10–16 hr Cone 6–11 cycle |
| `FastFireKilnFiringLoadFactor` | `0.72` | `pkg/studio/recirc.go` | Fast-fire (`≤ 4 hr`, `FastFireThermalMultiplier > 1.5`) wood-kiln cycle load factor |
| `QuenchBaselineOversprayRatio` | `1.80` (ratio of design evap) | `pkg/model/types.go` | Santoleri, Reynolds & Theodore, *Introduction to Hazardous Waste Incineration* (2nd Ed., 2000), Ch. 9 (*Quench Systems*); Perry's *Chemical Engineers' Handbook* (9th Ed.), Sec. 17 |
| `LowWaterTripEvapMultiplier` | `1.15` (`≥ 1.15 × EvaporatedWaterGPM`) | `pkg/studio/packet.go` | Adiabatic saturation First-Law lower bound (`SolvePartialAdiabaticQuench`: `< 98.5%` evaporation breaches `200 °F` CPVC limit; `+15%` droplet-contact safety margin) |
| `DraftAntiWindUpTrackingTimeSec` | `1.0 s` (`K_aw = 1/(K_i·T_t) = 66.67`) | `pkg/model/types.go` | K. J. Åström, *Control System Design* lecture notes (2002), Ch. 6, pp. 229–231 (back-calculation tracking time constant $T_t$); K. J. Åström & R. M. Murray, *Feedback Systems* (Princeton Univ. Press, 2008), Ch. 11, pp. 11-16 to 11-18 (`go.einride.tech/pid` integrates `e + K_aw·(u_sat - u_unsat)` prior to `K_i`) |

---

## Resolved Engineering Decisions

1. **WP1e — Steam ejector placement (`F6`):** Place the `6 psig` subsonic and `20 psig` LP steam ejectors **in the gas path upstream of the cooled stoneware bed (downstream of Stage 1 quench, operating with a dry/vapor-only mixing throat — no 5 L/min liquid water injected into the high-velocity ejector throat)**.
   - *Scientific basis:* In `frugal.go:770-776`, `"dry-gas"` meant *no liquid water accelerated in the mixing throat* (avoiding `twoPhaseLiquidDraftInWC` collapse), which lines `1506` and `1512` miswrote as `"chimney eductor"`. Mounting the ejector downstream in the chimney would bypass the stoneware bed completely, eliminating 100% of the claimed hygroscopic condensation-growth NaCl capture uplift (Calvert & Jhaveri 1974; Lancaster & Strauss 1971). Upstream dry-throat placement preserves both ejector draft and bed condensation while adding an explicit warning that the downstream masonry tower runs under slight positive gauge pressure (`~+0.08 to +0.15 inWC`) and requires gas-tight mortar joints.
2. **WP5a — Venturi droplet-size basis (`F10`):** Keep `DefaultVenturiDropletMicrons = 50.0 µm` on `DefaultSaltKilnInput()` (fine-spray pressure-atomized venturi reference basis, preserving consistency with `WP3`'s `21.21 inWC` / `33.4 inWC` standard-air benchmark and `scrubber_test.go`), while `VenturiDropletDiameter = 0` selects `NukiyamaTanasawaDropletDiameter` (`109.0 µm` at `20 °C`). Inside `SizeVenturi`, **unify all three particle species (`NaCl`, `WoodAsh`, `WoodSmoke`) and throat pressure drop on the single active droplet diameter `dDropM` and full `lgRatio`** (removing the separate `smokeDropM` and `effSmokeLG` overrides). Document in `ENGINEERING_VALIDATION.md` that passive infinite-throat Calvert (1972) penetration over-credits coarse (`109 µm`) droplets in short (`80 mm`) throats where $\beta = 0.52$.
3. **WP5b — Firing load factor (`F13`):** Adopt `StandardKilnFiringLoadFactor = 0.62` (and `FastFireKilnFiringLoadFactor = 0.72` when `FastFireThermalMultiplier > 1.5`) via exported `EffectiveFiringLoadFactor(input)` across `recirc.go`, `urban.go`, `chimney_spray.go`, and `frugal.go` (`SO2` firing load). Export `EvaporativeGallons` on `WaterAssessment` (`urban.go`) so `recirc.EvaporativeMakeupGal` and `urban.Water.EvaporativeGallons` both equal `round1(evapGPM * 60 * hours * factor)`.
4. **WP4c & WP4d — Quench control law and low-water trip (`F14`, `F15`):**
   - Pure open-loop fixed spray cannot satisfy `TestQuenchRespondsBeforeTripOnRamp` or `TestQuenchStepResponseAfterLongHold` and cannot reject transient wood-stoking pyrolysis surges (`1.5×–2.5×` steady heat load). Instead, implement a **feedforward baseline overspray floor (`QuenchPID.MinOutput = 0.45`, i.e., `~1.8×–1.95×` design evaporation on the `2×` nominal spray header) + zero-negative-windup high-temperature override (`I ≥ 0`, proportional + positive integral action above `QuenchSetpoint = 188 °F` / immediate response above `T_sat`)**. Below setpoint (`183.9 °F`), the integrator is clamped at `0` so spray holds steady at the baseline overspray floor indefinitely; any excursion above setpoint responds on the very first control tick and reaches `MaxOutput = 1.0` before `200 °F`. Also fix `DraftPID.AntiWindUpGain = 66.67` ($T_t = 1.0\text{ s}$).
   - Scale `Safety.MinWaterFlow` in `pkg/studio/packet.go` to `max(0.15 GPM, LowWaterTripEvapMultiplier * EvaporatedWaterGPM)` (`1.15 ×` design evaporation: `0.66 GPM` at `24 cu.ft.`, `1.33 GPM` at `48 cu.ft.`), strictly above `EvaporatedWaterGPM` and safely below the `~1.8×–2.0×` baseline spray floor.

---

## Work Packages & Verified Test Suite

### WP1 — Honest output on the off-grid path (closes F1, F2, F4, F5, F6)

**Changes**

| # | Change | Where |
|---|---|---|
| 1a | Remove the `[95.5, 98.0]` HCl clamp and `[85.0, 94.5]` SO₂ clamp; report the formula value | `pkg/studio/frugal.go:1407,1413` |
| 1b | Bind every literal capture figure to a named constant, mark it as an assumed design target in user-facing notes, and replace "delivers"/"achieves" wording | `pkg/studio/frugal.go:1426-1532`, `README.md:204-207` |
| 1c | Show the `"VALIDATED"` badge only when `DraftFeasible && DraftMarginInWC >= PassiveDraftTargetMarginInWC`; emit a thin-margin warning when `0 <= DraftMarginInWC < PassiveDraftTargetMarginInWC` | `pkg/studio/frugal.go:1108,1398,1500,1662` |
| 1d | Compute the hourly top-up from `evapGPM` (`StandardJerrycanLiters = 20.0`) instead of fixed `"~1-2 jerrycans/hr"` | `pkg/studio/frugal.go:1605` |
| 1e | Unify steam ejector placement notes across `6 psig` subsonic and `20 psig` LP modes on upstream dry-throat placement ahead of the cooled stoneware bed (plus positive-pressure mortar seal warning) | `pkg/studio/frugal.go:1454,1465,1506,1512`, `docs/STEAM_EJECTOR_ZERO_ELECTRICITY.md` |

**Tests** (`pkg/studio/studio_test.go`)

| Test | Setup | Assertion |
|---|---|---|
| `TestLocalCeramicHClMatchesFormula` | `natural_chimney`, zero electricity, default salt input; regions `general_local`, `nairobi`; volumes 6, 14, 24, 48 cu ft | Reported `HClRemovalPct` equals `round1((1 - exp(-depth/htu)) * 100)` recomputed from exact `qLocal / bedArea`, within `0.15` (`general_local`: 93.8 / 93.3 / 94.2 / 96.2; `nairobi`: 93.1 / 93.3 / 94.0 / 96.0). |
| `TestLocalCeramicHClNoFloor` | Same, volumes 6, 14, 24 | Reported `HClRemovalPct` is strictly below `95.5`, and coal/peat `SO2RemovalPct` has no `85.0` floor. |
| `TestNaturalDraftThinMarginWarns` | `general_local` at target draft −0.15 (margin +0.011); `nairobi` at −0.10 (margin +0.015) | `DraftFeasible` is true, `Warnings` contains a thin-margin warning, and `ResearchValidationBadge` does not contain `"VALIDATED"`. |
| `TestNaturalDraftAdequateMarginKeepsBadge` | `general_local` at −0.05 (margin +0.051); `nairobi` at −0.05 (margin +0.042) | No thin-margin warning; `"VALIDATED"` badge retained. |
| `TestBadgeNotValidatedWhenInfeasible` | `nairobi` at −0.15 (margin −0.035) | `DraftFeasible` is false and `ResearchValidationBadge` does not contain `"VALIDATED"`. |
| `TestTopUpTextMatchesEvaporation` | `natural_chimney`, volumes 6, 24, 48 | `ManualSteps` does not contain `"~1-2 jerrycans/hr"`; stated figure is within `0.5` of `EvaporatedWaterGPM * 3.785411784 * 60 / 20` (`1.6, 6.6, 13.1`). |
| `TestAssumedCaptureFiguresAreLabelled` | All four draft modes (`natural_chimney`, `steam_ejector_subsonic`, `steam_ejector_lp`, `steam_ejector_hp`) | `SubmicronHonestNote` labels the NaCl percentage as an assumed target/estimate. |
| `TestSteamNotesAgreeOnEjectorPlacement` | `steam_ejector_subsonic` and `steam_ejector_lp` | `SubmicronHonestNote`, `CondensationGrowthNote`, and `ResearchFindingsNote` agree on upstream dry-throat placement ahead of the cooled bed (no `"chimney eductor"` contradiction). |

---

### WP2 — Air-atomizing option (closes F8)

**Changes**

| # | Change | Where |
|---|---|---|
| 2a | Remove `compressor_air_atomize` from the one-click Budget Studio Combo (use `industrial_radial_vfd`) | `web/src/app/page.tsx:199`, `README.md:224` |
| 2b | Remove `"VALIDATED"` from `BlowerDriveCompressorAirAtomize` badge | `pkg/studio/options.go:1108` |
| 2c | Scale air demand linearly with venturi liquid flow via `SprayingSystems12JAirSCFMPerGPM = 8.9` (`Catalog 76B` `1/2J` rows), and replace unsourced `25 µm` with `CatalogTwinFluidDropletMicrons = 80.0 µm` (`ALR ≈ 0.08`, Lorenzetto & Lefebvre 1977) + co-current orientation | `pkg/studio/options.go:831-852,918`, `pkg/studio/presets.go:810` |
| 2d | When `AvailableSCFM < AtomizeSCFMNeeded`, set `AtomizeDPSavedInWC = 0`, `AtomizeCostSavedUSD = 0`, `CostDeltaUSD = 0`, and do not claim savings in the verdict or blower summary | `pkg/studio/options.go:924-960,1083-1120`, `pkg/studio/cots.go:831-847`, `docs/BUDGET_ENGINEERING_STUDY.md` |

**Tests**

| Test | Setup | Assertion |
|---|---|---|
| `TestAtomizeAirScalesWithLiquid` | `compressor_air_atomize`, volumes 6, 14, 24, 48 (liquid 0.58, 1.34, 2.30, 4.59 GPM) | `AtomizeSCFMNeeded` is strictly increasing (`5.1, 11.9, 20.4, 40.8 SCFM`). |
| `TestAtomizeAirMatchesCatalogAt24CuFt` | 24 cu ft (`2.30 GPM = 137.8 gph`) | Demand (`20.4 SCFM`) lies within `17.7–27.8 SCFM` (Spraying Systems `1/2J` rows bracketing `135–155 gph`). |
| `TestAtomizeInfeasibleOnDefaultCompressor` | 24 cu ft, `ShopCompressorSCFM = 15` | `AtomizeFeasible` is false, `AtomizeDPSavedInWC == 0`, `AtomizeCostSavedUSD == 0`, and verdict does not claim the saving. |
| `TestAtomizeBadgeNotValidated` | 24 cu ft | `BlowerDrive.ValidationBadge` and `Label` do not contain `"VALIDATED"`. |
| E2E (`e2e/cypress/e2e/decision_trees.cy.js`, `e2e/live_trees.test.mjs`) | Apply Budget Studio Combo | `blower_drive_option` is not `compressor_air_atomize`. |

---

### WP3 — Fan specified at standard air (closes F9)

**Changes**

| # | Change | Where |
|---|---|---|
| 3a | Add `StandardAirStaticPressure` implementing Aerovent `FE-1600` / AMCA 210 (`AMCAStandardAirDensityKgM3 = 1.201385`, `AMCAStandardAtmosphereInWC = 407.0`): `DR_inlet = DR_gas * (atm + inletSP) / atm`, `SP_std = SP_actual / DR_inlet` | `pkg/scrubber/blower.go` |
| 3b | Add `InletGasDensityKgM3`, `InletDensityRatio`, `StandardAirStaticPressure`, and `StandardAirStaticPressureInWC` to `model.BlowerResult`; print standard-air static pressure and cold-startup BHP note wherever duty appears | `pkg/model/types.go`, `pkg/scrubber/blower.go`, `pkg/studio/cots.go:625`, `pkg/studio/guide.go`, `pkg/cad/bom.go`, `cmd/kilnscrub/main.go` |
| 3c | Correct catalog blower comparisons against `33.4 inWC` standard air (`21.2 inWC` hot gas) | `docs/BUDGET_ENGINEERING_STUDY.md:132-155` |

**Tests**

| Test | Setup | Assertion |
|---|---|---|
| `TestStdAirPressureFE1600Example5` (`pkg/scrubber`) | `DR_gas = 1.00`, `actualSP = 22 inWC`, `inletSP = -20 inWC`, `atm = 407 inWC` | `DR_inlet = 0.951 ± 0.001`; `SP_std = 23.1 ± 0.1 inWC`. |
| `TestStdAirPressureFE1600Example6` (`pkg/scrubber`) | `DR_gas = 0.80`, same pressures | `DR_inlet = 0.761 ± 0.001`; `SP_std = 28.9 ± 0.1 inWC`. |
| `TestStdAirPressureFE1600Example2` (`pkg/scrubber`) | `DR_gas = 1/1.53`, `actualSP = 3 inWC`, `inletSP = 0` | `SP_std = 4.59 ± 0.01 inWC`. |
| `TestBlowerStandardAirRatingReference` (`pkg/scrubber`) | `DefaultSaltKilnInput()` | `StandardAirStaticPressureInWC = 33.4 ± 0.1 inWC` for `21.21 inWC` hot-gas duty (`0.806 kg/m³` outlet, `0.764 kg/m³` fan inlet). |
| `TestBlowerPartNoteShowsStandardAir` (`pkg/studio`) | `wood_salt_24` | `COTS.BlowerVFD.Notes`, CLI summary, and build guide contain `33.4` and `"standard air"`. |

---

### WP4 — Quench control and water-loss trip (closes F14, F15)

**Changes**

| # | Change | Where |
|---|---|---|
| 4a | Add `SolvePartialAdiabaticQuench` (recirculating adiabatic overspray flat at $T_{\text{sat}}$ for `fraction >= 1.0`; exact First-Law NIST Shomate enthalpy balance via `BrentRoot` for `0 <= fraction < 1.0`) | `pkg/thermo/quench.go` |
| 4b | Replace linear `CoolingGainKPerGPM` plant in `SimHAL` with `SolvePartialAdiabaticQuench` driven by simulated flue gas composition and temperature | `internal/control/sim_hal.go` |
| 4c | Implement feedforward baseline overspray (`QuenchPID.MinOutput = 0.35`, steady baseline `~0.49–0.55` `>= 0.45`, `~1.8×–2.2×` design evaporation) + zero-negative-windup high-temperature override (`I >= 0` below setpoint, immediate P+I surge response above `188 °F`), and fix `DraftPID.AntiWindUpGain = 66.67` ($T_t = 1.0\text{ s}$) | `internal/control/controller.go`, `pkg/model/types.go` |
| 4d | Scale `Safety.MinWaterFlow` in generated daemon configs to `max(0.15 GPM, LowWaterTripEvapMultiplier * EvaporatedWaterGPM)` (`1.15 ×` design evaporation) | `pkg/studio/packet.go:182-199` |

**Tests**

| Test | Setup | Assertion |
|---|---|---|
| `TestPartialQuenchOutletTemperature` (`pkg/thermo`) | Reference 24 cu ft `wood_salt` inlet gas, 20 °C makeup; water at 100, 99.5, 99, 98, 97, 95, 90% of saturation demand | Outlet `183.9, 190.2, 196.5, 209.2, 222.1, 248.1, 315.2 °F` (`± 0.5 °F`). |
| `TestPartialQuenchFlatAboveDemand` (`pkg/thermo`) | Recirculating adiabatic quench at 110, 150, 200% of saturation demand | Outlet `183.9 °F ± 0.1 °F` in every case. |
| `TestSimQuenchMatchesEnergyBalance` (`internal/control`) | Simulator configured with reference 24 cu ft `2400 °F` `wood_salt` gas at steady state; water at 100% and 99% of saturation demand | `183.9` and `196.5 °F ± 1.0 °F`. |
| `TestQuenchSprayHeldAboveEvaporation` (`internal/control`) | Controller fed `183.9 °F` for 15 min | Commanded spray stays at the configured baseline overspray floor (`>= 0.45`, `~1.8×` design evaporation) with zero negative integral windup. |
| `TestQuenchRespondsBeforeTripOnRamp` (`internal/control`) | Hold 15 min at `183.9 °F`, then ramp `+0.25 °F/s` and `+1.0 °F/s` | Spray command reaches `MaxOutput` (`1.0`) before outlet reaches `200 °F`. |
| `TestQuenchStepResponseAfterLongHold` (`internal/control`) | Hold 15 min and 60 min at `183.9 °F`, then step to `195 °F` | Spray command rises above baseline on the very first control step. |
| `TestLowWaterTripScalesWithDesign` (`pkg/studio`) | Generate daemon config (`daemon.json`) for every preset with `rpi_modbus` controls | `min_water_flow_m3_s` (`GPM()`) is at or above `Design.Quench.EvaporatedWaterGPM` (`>= 0.578 GPM` at 24 cu ft, `>= 1.154 GPM` at 48 cu ft). |

---

### WP5 — Model consistency (closes F3, F7, F10, F13)

**Changes**

| # | Change | Where |
|---|---|---|
| 5a | Use single droplet diameter `dDropM` and full `lgRatio` across all three particle species (`NaCl`, `WoodAsh`, `WoodSmoke`) and throat pressure drop | `pkg/scrubber/venturi.go:309-374` |
| 5b | Export `EffectiveFiringLoadFactor` (`StandardKilnFiringLoadFactor = 0.62`, `FastFireKilnFiringLoadFactor = 0.72`) and apply across `recirc.go`, `urban.go` (exporting `EvaporativeGallons`), `chimney_spray.go`, and `frugal.go` | `pkg/studio/recirc.go`, `pkg/studio/urban.go`, `pkg/studio/chimney_spray.go`, `pkg/studio/frugal.go` |
| 5c | Add `MinWettingMassFluxLbHrFt2` (EPA Eq. 1.24 / Morris & Jackson 1953) and emit an under-wetting warning on the masonry bed when liquid irrigation flux falls below `MorrisJacksonStonewareMWRFt2Hr` (`0.85 ft²/hr`) | `pkg/studio/frugal.go` |
| 5d | Do not credit a silencer in local-ceramic steam modes where `Silencer == nil` | `pkg/studio/urban.go:469-489` |
| 5e | Label shrouded steam noise levels (`52, 62, 68 dBA`) as assumed estimates in code and align `docs/STEAM_EJECTOR_ZERO_ELECTRICITY.md` table | `pkg/studio/urban.go:455-489`, `docs/STEAM_EJECTOR_ZERO_ELECTRICITY.md:215-224` |

**Tests**

| Test | Setup | Assertion |
|---|---|---|
| `TestVenturiSingleDropletBasis` (`pkg/scrubber`) | `DefaultSaltKilnInput()` and `VenturiDropletDiameter = 0` | Wood-smoke `d50` and curve efficiencies match `CalvertCutDiameter` / `CalvertEfficiency` evaluated at `Venturi.DropletDiameter` and `Venturi.LGRatio`. |
| `TestVenturiReferenceNumbersForChosenBasis` (`pkg/scrubber`) | `DefaultSaltKilnInput()` (`50 µm`) | Venturi `18.88 ± 0.05 inWC`, total `21.21 ± 0.05 inWC`, `2.0 HP` motor. |
| `TestWaterTotalsShareOneLoadFactor` (`pkg/studio`) | `wood_salt_24`, 16 h | `Recirculation.EvaporativeMakeupGal` and `Urban.Water.EvaporativeGallons` both equal `round1(EvaporatedWaterGPM * 60 * 16 * StandardKilnFiringLoadFactor)` (`343.8 gal`). |
| `TestMinWettingRateEPAExample` (`pkg/studio`) | `MWR = 1.3 ft²/hr`, `ρ = 62.4 lb/ft³`, `a = 28 ft²/ft³` (2-inch ceramic rings) | `2,271.4 lb/hr·ft²` (`± 1.0`), matching EPA Sec. 5.2 Ch. 1 worked example. |
| `TestMinWettingRateOneInchCeramic` (`pkg/studio`) | Both EPA (`1.3 ft²/hr`, `a = 58 ft⁻¹` → `4,705 lb/hr·ft²`) and Morris & Jackson (`0.85 ft²/hr`, `a = 56.39 ft⁻¹` → `2,991 lb/hr·ft²`) | Formula matches both reference benchmarks within `± 1.0`. |
| `TestMasonryBedWettingWarning` (`pkg/studio`) | `natural_chimney`, `general_local`, 24 cu ft (`183 lb/hr·ft²` total, `105 lb/hr·ft²` post-quench) | `Warnings` contains an explicit masonry-bed minimum-wetting warning. |
| `TestLocalSteamNoiseHasNoSilencerCredit` (`pkg/studio`) | Off-grid, `steam_ejector_subsonic`, `IncludeSilencer = true`, `PropertyLineFt = 40` | `PropertyLineDBA` equals `round1(52.0 - 20*log10(40/3))` = `29.5 dBA` (no silencer credit). |

---

### WP6 — Open audit items (closes F11)

**Changes:** Document `B3` (Stage 3 Onda 1968 / maldistribution transfer-unit height vs. uncredited Stage 1–2 wet HCl absorption) and `B4` (steady-peak combustion flow without a separate `1.3×–1.5×` wood-stoking surge flow multiplier) explicitly as open steady-state model bounds in `docs/ENGINEERING_VALIDATION.md`, and print an explicit Onda/maldistribution caveat wherever `HClOutletPPM` is displayed (`cmd/kilnscrub/main.go`, `pkg/studio/guide.go`, `pkg/studio/urban.go`, `pkg/studio/plan.go`).

**Tests**

| Test | Setup | Assertion |
|---|---|---|
| `TestHClOutletFigureCarriesCaveat` (`pkg/studio`, `cmd/kilnscrub`) | `wood_salt_24`: CLI summary, build guide, and urban plume notice | Every place that prints the HCl outlet `ppm` figure also prints the Onda/maldistribution HTU caveat. |

---

### WP7 — Chimney-spray case study (closes F16)

**Changes**

| # | Change | Where |
|---|---|---|
| 7a | Remove the `"every claim holds up to ... peer review"` sentence | `docs/CHIMNEY_TOP_SPRAY_CASE_STUDY.md:3` |
| 7b | State explicitly that `67.4%` combines two assumed literature constants (`60%` secondary-air oxidation + `18.5%` low-dP wet bed), not a size-resolved calculation | `docs/CHIMNEY_TOP_SPRAY_CASE_STUDY.md:30,169`, `pkg/studio/frugal.go:1495-1502` |
| 7c | Solve a single self-consistent fixed-point thermal-contact fraction in `EvaluateChimneyTopSpray` for both `boxBulkGas` and `ReAerosolizationNote`, and align `docs/CHIMNEY_TOP_SPRAY_CASE_STUDY.md` | `pkg/studio/chimney_spray.go:520-644`, `docs/CHIMNEY_TOP_SPRAY_CASE_STUDY.md:48,78,136` |

**Tests**

| Test | Setup | Assertion |
|---|---|---|
| `TestChimneySprayThermalContactSingleSource` (`pkg/studio/chimney_spray_test.go`) | `chimney_top_spray` preset | The thermal-contact percentage in `ReAerosolizationNote` and `EffectiveThermalContactPct` equals the exact fraction used to compute `boxBulkGas` enthalpy/moisture interpolation. |

---

### Not planned

**F12** (no absolute particulate mass rate, concentration, or stack opacity on the main path) remains unscoped until validated wood-kiln + salt-fume volatilization emission factors (e.g., EPA AP-42 + measured NaCl hydrolysis split) are adopted.

---

## Baseline Findings Archive (`F1`–`F16`)

1. **F1 — HCl & SO₂ removal clamped on off-grid path:** `frugal.go:1407` clamped HCl to `[95.5, 98.0]%` (masking `93.1%–94.2%` formula results on 6–24 cu ft kilns), `:1413` clamped SO₂ to `[85.0, 94.5]%`, and `:1447,1458,1469,1525` overwrote HCl with literals in steam modes.
2. **F2 — Off-grid particulate capture figures are literals:** `frugal.go:1426-1527` and `README.md:204-207` presented fixed literature target constants (`30, 55, 62, 78, 80%` submicron NaCl) as calculated outputs ("delivers").
3. **F3 — Masonry bed lacked a minimum-wetting check:** `5.11 L/min` total spray over a 26-inch bed is `183 lb/hr·ft²` (`105 lb/hr·ft²` net after Stage 1 evaporation), well below Morris & Jackson's `2,991 lb/hr·ft²` (`0.85 ft²/hr`) for `< 3 in` unglazed stoneware and EPA Eq. 1.24's `4,705 lb/hr·ft²` (`1.3 ft²/hr`).
4. **F4 — Unconditional `"VALIDATED"` badge & thin draft margin:** `frugal.go:1398,1500` set `DraftFeasible = margin >= 0` and displayed `"VALIDATED"` even when `margin < 0.040 inWC` or negative (`-0.035 inWC` at Nairobi `-0.15 inWC`).
5. **F5 — Hardcoded top-up instruction:** `frugal.go:1605` printed `"~1-2 jerrycans/hr"` regardless of kiln volume (`1.6, 3.8, 6.6, 13.1` twenty-litre jerrycans/hr at `6, 14, 24, 48 cu ft`).
6. **F6 — Contradictory steam ejector placement:** `frugal.go:1454,1465` injected steam into the cooled stoneware bed for condensation growth, whereas `:1506,1512` instructed mounting as a `"dry-gas chimney eductor"`.
7. **F7 — Literal steam noise levels & phantom silencer credit:** `urban.go:455-472` subtracted silencer attenuation on off-grid builds with `Silencer: nil`, and `STEAM_EJECTOR_ZERO_ELECTRICITY.md:218-220` juxtaposed Lighthill bare-jet ratios (`-25.5, -11.7 dB`) with assumed shrouded floor totals (`52, 62, 68 dBA`).
8. **F8 — Air-atomizing nozzle capped at 6 SCFM with unsourced 25 µm & counter-current dP claim:** `options.go:918` clamped air demand to `4–6 SCFM` vs. `17.7–27.8 SCFM` in Spraying Systems `1/2J` tables at `138 gph`, reported savings even when compressor SCFM was insufficient, assumed `25 µm` SMD at `ALR ≈ 0.08` (where Lorenzetto–Lefebvre gives `~65–110 µm`), and selected the option in the one-click UI Budget Combo.
9. **F9 — COTS fan static pressure specified at hot-gas density without AMCA standard-air conversion:** `cots.go:625` specified `270 ACFM @ 21.2 inWC` without stating the `33.4 inWC` standard-air rating (`0.075 lb/ft³`) required when selecting from manufacturer fan tables (`BUDGET_ENGINEERING_STUDY.md:132-155`).
10. **F10 — Dual droplet-size & L/G basis in venturi:** `venturi.go:314-366` used `50 µm` and `lgRatio` for NaCl/ash, while overriding wood smoke to `109 µm` Nukiyama–Tanasawa and `lgRatio * sqrt(beta)`.
11. **F11 — Open `ENGINEERING_VALIDATION.md` items `B3` and `B4` unflagged in outputs:** Optimistic Stage 3 `HTU` (`0.226 m` vs. Onda 1968 with maldistribution) and missing transient wood-stoking surge flow headroom were absent from the resolution log, while outputs printed `~10.0 ppm HCl` without caveat.
12. **F12 — No absolute particulate mass concentration or opacity output on main path:** Percentage collection efficiencies only (unplanned pending validated emission factors).
13. **F13 — Inconsistent firing load factors across water & SO₂ totals:** `recirc.go:180` and `urban.go:421` used `1.0` (peak for full firing), `chimney_spray.go:606-608,631` used `0.55 / 0.72 / 0.62`, and `frugal.go:422` used `0.85`.
14. **F14 — Quench temperature PID windup on piecewise-flat adiabatic saturation plant:** Real adiabatic quench rises `12.6 °F` for a `1%` water deficit below saturation and is flat at `183.9 °F` above saturation; holding `183.9 °F` below the `188 °F` setpoint drove `go.einride.tech/pid` (`Ki = 0.008`, `AntiWindUpGain = 0.5` $\implies T_t = 250\text{ s}$) to `u_unsat = -4.25`, freezing the valve at minimum for `109 s` on heat spikes while `SimHAL` masked the defect with a linear cooling plant.
15. **F15 — Fixed `0.25 GPM` low-water interlock trip:** `packet.go:182` left `MinWaterFlow = 0.25 GPM` even when design evaporation was `0.578 GPM` (`24 cu ft`) or `1.154 GPM` (`48 cu ft`).
16. **F16 — Chimney-spray case study over-framing & split thermal-contact constant:** `CHIMNEY_TOP_SPRAY_CASE_STUDY.md:3` over-claimed peer-review certainty, presented `67.4%` (`1 - 0.40 * 0.815`) without noting its two-constant basis, and `chimney_spray.go:522,638` used `0.29` for gas properties while printing `19%` in the note.

---

## Primary Science & Engineering References

1. **Aerovent / Twin City Fan Companies.** *Temperature & Altitude Effects on Fans*, Engineering Letter `FE-1600`; **AMCA Standard 210 / ASHRAE 51** (*Laboratory Methods of Testing Fans for Certified Aerodynamic Performance Rating*, standard air $\rho_{\text{std}} = 0.075\text{ lbm/ft}^3 = 1.201385\text{ kg/m}^3$).
2. **Åström, K. J.** (2002). *Control System Design*, Ch. 6, pp. 229–231 (back-calculation anti-windup tracking time constant $T_t$); **Åström, K. J., & Murray, R. M.** (2008). *Feedback Systems: An Introduction for Scientists and Engineers.* Princeton University Press, Ch. 11, pp. 11-16 to 11-18.
3. **Boll, R. H.** (1973). "Particle Collection and Pressure Drop in Venturi Scrubbers," *Ind. Eng. Chem. Fundam.*, 12(1), 40–50.
4. **Calvert, S.** (1970). "Venturi and Other Atomizing Scrubbers Efficiency and Pressure Drop," *AIChE J.*, 16(3), 392–396; **Calvert, S., Lundgren, D., & Mehta, D. S.** (1972). "Venturi Scrubber Performance," *J. Air Pollut. Control Assoc.*, 22(7), 529–532.
5. **Calvert, S., & Jhaveri, N. C.** (1974). "Flux Force / Condensation Scrubbing," *J. Air Pollut. Control Assoc.*, 24(10), 946–951; **Lancaster, B. W., & Strauss, W.** (1971). "A Study of Steam Injection Into Wet Scrubbers," *Ind. Eng. Chem. Fundam.*, 10(3), 362–369.
6. **Green, D. W., & Southard, M. Z.** (2019). *Perry's Chemical Engineers' Handbook*, 9th Ed., McGraw-Hill, Sec. 14 & Sec. 17.
7. **Lefebvre, A. H., & McDonell, V. G.** (2017). *Atomization and Sprays*, 2nd Ed., CRC Press; **Lorenzetto, G. E., & Lefebvre, A. H.** (1977). "Measurements of Drop Size on a Plain-Jet Airblast Atomizer," *AIAA J.*, 15(7), 1006–1010.
8. **Lighthill, M. J.** (1952). "On Sound Generated Aerodynamically. I. General Theory," *Proc. R. Soc. Lond. A*, 211(1107), 564–587; **Tam, C. K. W.** (1995). "Supersonic Jet Noise," *Annu. Rev. Fluid Mech.*, 27, 17–43.
9. **Morris, G. A., & Jackson, J.** (1953). *Absorption Towers.* Butterworths Scientific Publications (Minimum wetting rate constants $0.08\text{ m}^2/\text{hr} \equiv 0.85\text{ ft}^2/\text{hr}$ for $< 75\text{ mm}$ unglazed stoneware rings vs. $0.12\text{ m}^2/\text{hr} \equiv 1.3\text{ ft}^2/\text{hr}$ for $> 75\text{ mm}$ rings, grids, plastics, and glazed porcelain; cited in *Coulson & Richardson's Chemical Engineering*, Vol. 6, Ch. 11, and Perry's *Chemical Engineers' Handbook*, 8th ed., Table 14-16).
10. **Nukiyama, S., & Tanasawa, Y.** (1939). "Experiments on the Atomization of Liquids in an Air Stream," *Trans. JSME*, 5(18), 62–67.
11. **Olsen, F. L.** (2010). *The Kiln Book: Materials, Specifications & Construction*, 4th Ed., Krause Publications; **Rhodes, D.** *Kilns: Design, Construction, and Operation*, 3rd Ed.
12. **Onda, K., Takeuchi, H., & Okumoto, Y.** (1968). "Mass Transfer Coefficients Between Gas and Liquid Phases in Packed Columns," *J. Chem. Eng. Japan*, 1(1), 56–62.
13. **Santoleri, J. J., Reynolds, J., & Theodore, L.** (2000). *Introduction to Hazardous Waste Incineration*, 2nd Ed., Wiley-Interscience, Ch. 9 (*Quench Systems* feedforward overspray + high-temperature override control).
14. **Spraying Systems Co.** *Air Atomizing Nozzles & Automatic Spray Nozzles*, Catalog 76B (`1/2J` internal-mix pressure-fed performance tables, `135–155 gph` at `17.7–27.8 SCFM`).
15. **U.S. EPA** (2002). *EPA Air Pollution Control Cost Manual*, 6th Ed., `EPA/452/B-02-001`, Section 5.2 Ch. 1 (*Wet Scrubbers for Acid Gas*, Eq. 1.24 & HCl worked example) and Section 6 Ch. 2 (*Wet Scrubbers for Particulate Matter*, §2.2.2.1 Spray Tower & Venturi Scrubbers).
16. **Yung, S.-C., Barbarika, H. F., & Calvert, S.** (1977). *Venturi Scrubber Performance Model*, `EPA-600/2-77-172`, and *J. Air Pollut. Control Assoc.*, 27(4), 348–351.

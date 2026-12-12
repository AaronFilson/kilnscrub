# Science & Engineering Review, Part 2: Remediation Plan

**Baseline:** commit `dab76cb`. **Findings and references:** [`SCIENCE_REVIEW_PART2.md`](SCIENCE_REVIEW_PART2.md) (`F17`–`F40`, sources `[R1]`–`[R54]`).

**Ground rules & locked architecture**

- Every work item closes a finding that survived both adversarial passes, incorporating all owner decisions (`D1`–`D7`) locked prior to execution.
- Where multiple valid hardware or physics configurations exist (`D1` Stage 1 spray architecture, `D4` Stage 3 absorber/flooding basis, `D5` Stage 2 atomization mode, `D7` kiln wall construction), the engine models **all** modes explicitly with validated defaults rather than forcing a single opaque assumption.
- Gates after every package: `make check`, `make coverage-branch` (`>= 85%` line, `>= 72%` AST branch), and for any UI/schema change, `make build-full` plus `make e2e-live`.

---

## Resolved Owner Decisions (`D1`–`D7`)

1. **`D1` (`WP1` — Stage 1 Quench Spray Architecture):** Model **all three** Stage 1 spray hardware architectures explicitly (`QuenchSprayMode`):
   - `primary_plus_trim` *(default on `rpi_modbus`)*: unvalved primary nozzle(s) at constant `>= 60 PSI` (`PrimaryUnvalvedGPM = max(0.30, 1.45 × evap)`) + spring-return fail-OPEN `4–20 mA` valved trim branch (`TrimMaxGPM = max(0.25, 1.05 × evap)`, total `HeaderCapacityGPM >= 0.55 GPM` / `2.50×` evap). Preserves fine primary atomization across turndown and guarantees `FloorSprayGPM > SoftwareTripGPM > EvaporatedWaterGPM` on all kiln sizes (including `electric_raku_6`).
   - `fully_modulated`: single spring-return fail-OPEN `4–20 mA` valved `2.50×` header (`HeaderCapacityGPM = max(0.55, 2.50 × evap)`) with `MinOutput >= 0.55` (`>= 1.375×` evap) so hydraulic nozzle pressure drop never collapses below `~18 PSI`.
   - `fixed_open_loop` *(default on `electromechanical_only` and `local_ceramic_masonry`)*: constant unvalved `2.00×` header (`max(0.35, 2.00 × evap)`).
2. **`D2` (`WP1` — Quench Control Law):** Keep `P+I` high-temperature override (`Kd = 0` by default to eliminate derivative kick/noise on `15–60 s` electric valve actuators) above `QuenchSetpoint = T_sat + 4 °F` (removing the `186 °F` clamp), plus tick-1 feedforward flow-margin action on `(WaterFlow, QuenchInletTemp)`, backed by `15–60 s` actuator surge tests that fail `P`-only mutants.
3. **`D3` (`WP2` — Loss-of-Draft & Damper Transit Policy):** Loss-of-draft (`filteredDraft >= 0 Pa` with `BlowerVFD >= 0.99`) raises **`StateWarning` (`LOSS_OF_DRAFT` alarm) while keeping `BlowerVFD = 1.0` and quench active** after `15 s` (`60 s` during `StokeHold`) — never stopping the ID fan on a live wood kiln. Optional bypass-damper blade feedback (`Belimo NFB24-SR-S`: `< 20 s @ >= -20 °C`, `< 60 s @ -30 °C` spring fail-safe / `95 s` motor) uses `65 s` open / `180 s` close transit grace timers.
4. **`D4` (`WP3` — Stage 3 Absorber & Flooding Basis):** Model selectable `AbsorberHTUBasis` (`onda_central` default at `84.4 °C` hot sump with virgin iPP `0.0308 N/m` & polar Brokaw + Blanc steam-mixture diffusivity `0.233 cm²/s` `[R51]`, `onda_plus30` conservative `+30%` bound, `billet_schultes_1999` `25 mm` PP Pall ring rate-based `HTU_G`, and optional `CreditUpstreamHClPreScrub` for unvalidated Stage 2 alkaline pre-scrubbing) and selectable `FloodingCorrelation` (`leva_1992` default via Seider Eq. 19.15–19.18 `[R50]`, keeping `turton_leva` alias, vs `epa_eq_1_19` `[R6]`), printing both central and `+30%` HCl bands.
5. **`D5` (`WP4` — Stage 2 Venturi Atomization Modes):** Model **all** Stage 2 atomization modes (`VenturiAtomizationMode`: `fine_hydraulic_fog` `50 µm` with `>= 80 PSI` booster/fine-nozzle BOM, `passive_throat_shear` evaluating `84.4 °C` hot-sump Nukiyama–Tanasawa `90.9 µm`, and `twin_fluid_air` `80 µm` `1/2J`), keeping `50 µm` conservative fan/venturi sizing when fine-spray hardware is selected and sizing Stage 2 BOM nozzles on Stage 2's actual `LiquidFlowGPM`.
6. **`D6` (`WP5` — Deluxe `150 °F` Condensing Reclaimer):** Implement full thermal-hydraulic and electrical engineering sizing: LMTD heat-exchanger area (`U·A`), `~24.5 GPM` glycol coolant loop (`P9`), outdoor dry-cooler airflow (`CFM`), `+1.2–1.8 kW` electrical fan/pump amps in `urban.go` & `plan.go`, and `0.62` firing-load-factor correction (`233.8 gal` saved out of `343.8 gal` evaporated).
7. **`D7` (`WP6` — Kiln Construction Firing Rates):** Add selectable `KilnConstruction` (`hard_brick` `5400 W/ft³`, `soft_brick` `4100 W/ft³`, `ceramic_fiber` `2930 W/ft³` [R43], plus optional `CustomHeatLoadWattsPerCuFt`), assigning realistic wall defaults per preset (`ceramic_fiber` on `electric_raku_6`, `soft_brick` on `gas_soda_14`, `hard_brick` on wood/salt/foundry presets) and sharing the helper across `scrubber.go` and `chimney_spray.go`.

---

## WP1 — Quench Spray Hardware Modes, Protective Floor & Scaled Flow Interlocks (closes `F17`, `F18`, `F20`, `F21`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 1a | Model `QuenchSprayMode` (`primary_plus_trim`, `fully_modulated`, `fixed_open_loop`) on `DesignInput`/`QuenchResult`/`StudioProject`, computing `HeaderCapacityGPM`, `PrimaryUnvalvedGPM`, `TrimMaxGPM`, `FloorSprayGPM`, `SteadySprayGPM`, `SoftwareTripGPM`, and snapped discrete COTS `HardwareSwitchGPM` (`Gems FS-380` brass/316SS ratings `{0.15, 0.25, 0.50, 1.00, 1.50, 2.00}` below `FloorSprayGPM − deadband`). Add the fail-OPEN `4–20 mA` proportional valve and inline Hall/vortex flowmeter to `rpi_modbus` BOMs, and print hardware specs in guide/plan/BOM. | `pkg/model/types.go`, `pkg/thermo/quench.go`, `pkg/studio/cots.go`, `pkg/cad/bom.go`, `plan.go`, `guide.go`, `docs/CONTROL_ALTERNATIVES_AND_RPI_BOM.md` | `D1`, `F17`, `F18`; [R13], [R14]. |
| 1b | Update `SimHAL` to `Q = PrimaryUnvalvedGPM + valvePos * TrimMaxGPM` (supporting both `primary_plus_trim` and `fully_modulated`), carry `DesignEvaporation`, `PrimarySpray`, and `HeaderCapacity` into `ControlConfig`, remove `math.Max(186.0, ...)` setpoint clamp in `packet.go:199`, zero default `QuenchPID.Kd` for slow electric actuators (`D2`), update `DefaultSafetyLimits().MinWaterFlow` to `0.66 GPM` (`24 cu ft` `1.15×` evap), and reject configs where `DesignEvaporation > 0` and `(MinWaterFlow <= DesignEvaporation || FloorFlow <= MinWaterFlow)`. | `pkg/model/types.go`, `internal/control/sim_hal.go`, `controller.go`, `config.go`, `pkg/studio/packet.go` | `D1`, `D2`, `F17`. |
| 1c | Replace all fixed `"0.25 GPM"` strings across Go, `web/src`, `README.md`, `docs/`, and `scripts/generate_gifs.py` with the shared continuous software trip + snapped discrete COTS switch helper. | All `F18` sites incl. `web/src/components/ControlTab.tsx`, `IndustrialDetail2D.tsx`, `README.md`, `docs/`, `studio_test.go` | `F18`, [R14]. |
| 1d | Serialize `&eval.Design.Input` as `kiln_input` in generated `daemon.json` and validate `Sim.KilnInput` in `SimHALConfig.Validate()`. | `pkg/studio/packet.go`, `internal/control/config.go` | `F20` (preserves `48 cu ft` load & `portable_wood_6` `3.33×` fast-fire). |
| 1e | Add feedforward flow-margin protection in `Controller.Step` using `WaterFlow` and `QuenchInletTemp`: compute `Q_req = Q_evap,design * max(1.0, (T_in − T_sat)/(T_in,design − T_sat))`, open trim valve immediately and raise `StateWarning` (`LOW_SPRAY_MARGIN`) on tick 1 when `WaterFlow < 1.25 * Q_req` or `T_in > T_in,design`. | `internal/control/controller.go` | `F21`, [R20], [R21]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestQuenchSprayModesAndFloorHierarchy` | All 3 spray modes × every preset + `2, 6, 14, 24, 48 cu ft` + `3.5 h` fast-fire | `HeaderCapacity >= FloorFlow > SoftwareTrip > DesignEvaporation`, and `HardwareSwitch + deadband <= FloorFlow`. |
| `TestGeneratedConfigClosedLoop` | Every preset (`rpi_modbus` & cloned overrides) with `15 s` actuator lag + `+400 °F` stoke surge | 600 s closed-loop: no trip, outlet at saturation, steady flow > trip. |
| `TestHardwiredFlowSwitchScales` | Guide, plan, BOM, packet README for `6, 24, 48 cu ft` | Software trip & snapped COTS switch match shared helper; no stale `"0.25 GPM"` mismatch. |
| `TestSimUsesDesignKiln` | Generated `coop_wood_48` and `portable_wood_6` configs | `Sim.KilnInput` equals `eval.Design.Input` (including fast-fire duration). |
| `TestQuenchLawMutantsFail` | Constant-output, P-only (under `30 s` valve + sustained surge), inverted-sign, and floor-removed mutants | Each mutant fails at least one closed-loop assertion. |
| `TestFlowDeficitDetectedBeforeTemperature` | Nozzle supply drop above trip or `QuenchInletTemp` surge | Trim command rises and `LOW_SPRAY_MARGIN` triggers on tick 1 while `T_out == T_sat`. |

---

## WP2 — Interlock Persistence, Optional Heartbeat, Safe Loss-of-Draft Alarm & Bounds (closes `F19`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 2a | Persist trip latch atomically (`write-fsync-rename`) via configurable `LatchStatePath` (`/var/lib/kilnscrub/interlock_latch.json` in systemd & `modbus` configs). Boot into `StateTripped` (`LATCH_RESTORED` / `LATCH_CORRUPT`) if tripped or corrupt; add `kilnscrub daemon --reset --config ...` CLI reset path; document persistent `/var/lib/kilnscrub` mount outside RPi Read-Only `OverlayFS`. | `internal/control/interlock.go`, `daemon.go`, `config.go`, `cmd/kilnscrub/main.go`, `packaging/systemd/kilnscrub-daemon.service`, `docs/CONTROL_ALTERNATIVES_AND_RPI_BOM.md` | [R15], [R16], [R17], [R48]. |
| 2b | Add optional `Heartbeat *ModbusRegisterSpec` (`uint16` wrap-safe `val != lastVal` within `SensorFaultTimeout`) for programmable PLC slaves; leave `nil` for non-programmable Waveshare RS-485 ADC modules and reconcile Sections 1 vs 2–3 in `CONTROL_ALTERNATIVES_AND_RPI_BOM.md`. | `internal/control/modbus_hal.go`, `config.go`, `docs/CONTROL_ALTERNATIVES_AND_RPI_BOM.md` | [R18], [R19]. |
| 2c | Add `LOSS_OF_DRAFT` `StateWarning` alarm (`filteredDraft >= 0 Pa` and `BlowerVFD >= 0.99` for `15 s` normal / `60 s` in `StokeHold`), keeping `BlowerVFD = 1.0` and quench active. | `internal/control/interlock.go`, `controller.go`, `pkg/model/types.go`, `web/src/components/ControlTab.tsx` | `D3`, [R14] adapted for live solid-fuel kilns. |
| 2d | Add optional `BypassDamperOpen *bool` feedback (`Belimo NFB24-SR-S`) with `30 s` open / `180 s` close transit grace timers (`DAMPER_FAULT` on persistent mismatch). | `pkg/model/types.go`, `internal/control/modbus_hal.go`, `interlock.go`, `docs/CONTROL_ALTERNATIVES_AND_RPI_BOM.md` | `D3`, [R18]. |
| 2e | Tighten `SafetyLimits.Validate()` (`MaxQuenchOutletTemp <= FahrenheitToKelvin(200.0) + 1e-5` avoiding `1-ULP` JSON rejection, `MinWaterFlow >= 0.05 GPM`, `MaxDraftMagnitudePa <= 5.0 inWC`), and upgrade `eductor_dry_fan` + `parallel_manifold` (`options.go:499-565`) from `140 °F` Sch 40 PVC to `200 °F` Sch 80 CPVC. | `pkg/model/types.go`, `pkg/studio/options.go` | `F19`, [R12]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestLatchSurvivesRestartAndCorruptFailsSafe` | High-temp trip -> restart daemon on same state file -> corrupt file -> CLI `--reset` | Stays `TRIPPED` across restart and on corrupt JSON; clears only on `--reset` after fault clears. |
| `TestModbusFrozenDeviceTrips` | Mock PLC with frozen heartbeat vs advancing/wrapping `65535 -> 0` heartbeat | Frozen trips `SENSOR_FAULT`; `65535 -> 0` stays `NORMAL`. |
| `TestLossOfDraftAlarmsKeepingBlowerFull` | `+45 Pa` surge (`filteredDraft = +15 Pa`, `VFD = 1.0`) for `> 15 s` (`> 60 s` in `StokeHold`) | Enters `WARNING` (`LOSS_OF_DRAFT`) with `BlowerVFD == 1.0` and `BypassDamperOpen == false`. |
| `TestDamperFeedbackMismatch` | Command open, feedback closed past `30 s` grace (no fault during `< 30 s` travel) | Fault raised only after transit grace expires. |
| `TestSafetyLimitsBounded` | `500 K` temp, `0.0001 GPM` flow, and `configs/kilnscrub.example.json` | Invalid bounds rejected; example config passes without `1-ULP` failure. |

---

## WP3 — Stage 3 Mechanistic Onda Absorber & Flooding/Wetting Options (closes `F22`/`B3`, `F38`, `F39`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 3a | Implement Onda (1968) wetted-area and gas-film `HTU_G` with `84.4 °C` temperature-dependent water `ρ_L(T), μ_L(T), σ_L(T)`, stagnant-steam `y_BM = 1 − y_HCl,LM`, polar Brokaw (1969) + Blanc mixture diffusivity `D_HCl,mix` (`0.233 cm²/s`, plus EPA air-scaled `0.257 cm²/s` option), packing `SpecificArea` & `CriticalSurfaceTension` (wired into `sauterDp`), and selectable `AbsorberHTUBasis` (`onda_central` default, `onda_plus30`, `empirical_cornell`) + optional `CreditUpstreamHClPreScrub` (Stage 2 Ranz–Marshall alkaline throat pre-scrubbing). | `pkg/scrubber/packedbed.go`, `scrubber.go`, `pkg/model/types.go`, `pkg/studio/presets.go` | `D4`, [R23]–[R26], [R51]. |
| 3b | Report Onda central and `±30%` HCl outlet band (plus upstream Stage 1–2 pre-scrubbing note) across CLI, guide, urban, plan, and UI. | `packedbed.go`, `cmd/kilnscrub/main.go`, `guide.go`, `urban.go`, `plan.go` | `D4`, [R23]. |
| 3c | Emit a maldistribution warning when `ColumnDiameter / PackingDiameter < 15.0`. | `packedbed.go` | [R6], [R7]. |
| 3d | Support selectable `FloodingCorrelation` (`leva_1992` default citing Seider, Seader & Lewin 3rd ed. Eq. 19.15–19.18 & Haque & Palanki 2025 Table 2 `[R50]`, keeping `turton_leva` alias, and `epa_eq_1_19` `[R6]`), and clarify the `1.70` nominal irrigated pressure-drop comment at `packedbed.go:28`. | `packedbed.go`, `pkg/model/types.go` | `D4`, `F39`, [R6], [R50]. |
| 3e | Cite Morris & Jackson (1953) & `[R45]` (`0.85 ft²/hr` `< 3 in`) vs EPA's (2021, PDF p. 79) reverse assignment `[R6]` (noting *Coulson & Richardson* Vol. 6 §11.14.6 `[R49]` refers to Vol. 2), and report Perry's Table 14-16 (p. 14-79 `[R7]`, doubled for water) superficial criterion beside it. | `pkg/studio/frugal.go`, `pkg/scrubber/packedbed.go`, `docs/SCIENCE_REVIEW_PLAN.md` | `F38`, [R6], [R7], [R45], [R49]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestOndaWettedAreaAndHTUReference` | `84.37 °C` `wood_salt_24` loadings, 1" PP Pall rings | `a_w/a_t = 0.432 ± 0.005` / `HTU_G = 0.321 ± 0.006 m` (`σ_c = 0.033`), `0.398 ± 0.005` / `0.349 ± 0.006 m` (`σ_c = 0.0285`), and `0.416 ± 0.005` / `0.334 ± 0.006 m` (`σ_c = 0.0308` virgin iPP default). |
| `TestEPAAcidGasWorkedExample` | Direct flooding/diameter kernel on EPA Sec. 5.2 Ch. 1 worked HCl inputs (`3,263 lb-mol/h × 29 lb/lb-mol = 22,288 acfm`, `100 °F`, `2"` ceramic Raschig `F_p = 65 ft⁻¹`, abscissa `0.0485`, `70%` of flood) | `Ordinate = 0.1757 ± 0.002`, `A = 60 ft²`, `D = 8.74 ± 0.05 ft`. |
| `TestFloodingCurvesTurtonLevaAndEPA` | `X` from `0.01` to `5.0` | Both selectable curves match their published equations. |
| `TestColumnToPackingRatioWarning` & `TestHClOutletPrintsBand` | `wood_salt_24` CLI, guide, urban, plan | `D/d_p < 15` warning emitted; central and `+30%` HCl band printed everywhere. |

---

## WP4 — Stage 2 Atomization Modes, Finite-Throat Penetration & Off-Grid PM (closes `F23`, `F24`, `F26`, `F37`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 4a | Add configurable aerosol PSD inputs (`NaCl`, `WoodSmoke` median diameter, `σ_g`, density, and MOUDI aerodynamic-to-physical conversion for Kleeman 1999 [R44]), printing capture ranges across dry `0.30–0.55 µm` to `2.3×` RH-90% growth [R29]. | `pkg/model/types.go`, `pkg/scrubber/venturi.go`, `cmd/kilnscrub/main.go`, `guide.go` | `F23`, `F37`, [R27]–[R29], [R44]. |
| 4b | Implement Calvert packed-bed impaction (`[R30]`, `[R31]`) + sub-`0.20 µm` Brownian diffusion on passive/hybrid `natural_chimney` stoneware beds (`frugal.go`), while keeping steam-condensation, `60 psig` supersonic Hydro-Sonic, and `sump_pool_no_pump` sieve-tray figures explicitly labelled as assumed targets. | `pkg/studio/frugal.go` | `F24`, [R30], [R31]. |
| 4c | Implement exact Yung, Calvert & Barbarika (1977) `[R4]` `EPA-600/2-77-172` Eq. 5-45 finite-throat penetration (integrating Eq. 5-44 with Eq. 5-8 drag and no empirical $f$, plus configurable annular wall-film bypass `f_film`), preserving `CalvertPenetration`/`CalvertCutDiameter` (Eq. 3-29/3-30) as a separate infinite-throat comparison. | `pkg/scrubber/venturi.go` | `F26`, [R4]. |
| 4d | Model `VenturiAtomizationMode` (`fine_hydraulic_fog` `50 µm` with `>= 80 PSI` fine-spray BOM, `passive_throat_shear` at `84.4 °C` hot-sump Nukiyama–Tanasawa `90.9 µm`, `twin_fluid_air` `80 µm`), and fix `selectSprayNozzle` (`cots.go:493`) to size Stage 2's 2 nozzles on Stage 2's `LiquidFlowGPM`. | `pkg/model/types.go`, `venturi.go`, `presets.go`, `cots.go`, `cad/bom.go`, `guide.go` | `D5`, `F26`, [R4]. |
| 4e | Label `venturiDiffuserLossK = 0.25` (`venturi.go:21,361`) as a project two-phase wall-friction + diffuser allowance (citing Idelchik Diagram 5-2 `[R53]` only for the `0.07–0.11` dry expansion term; never remove, so `L/G = 0` retains physical dry loss). | `pkg/scrubber/venturi.go` | `F26`, [R52], [R53]. |
| 4f | Add independent tabulated/analytical venturi benchmarks from `[R4]` to `scripts/generate_oracle.py`, `testdata/oracle_fixtures.json`, and `pkg/scrubber/scrubber_test.go`. | `scripts/generate_oracle.py`, `testdata/oracle_fixtures.json`, `scrubber_test.go` | `F35`, [R4]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestPackedBedImpactionAndDiffusionReference` | Off-grid bed (`0.30 µm` soot, `0.55 µm` NaCl, `5 µm` ash, monodisperse & log-normal) + `1.27 cm` `C₁ = 21.4` [R31] | Reproduces `1.36%`, `4.81%` (log-normal), `87.7%` (monodisperse `5 µm`), `C₁ = 21.4`, and diffusion dominance `< 0.20 µm`. |
| `TestFiniteThroatConvergesAndOrdersDroplets` | `L -> ∞` (`Eq. 5-45`) and `80 mm` throat at `50, 90.9, 109 µm` | Matches `[R4]` Eq. 5-44/5-45 (`87.8% > 81.9% > 78.8%` NaCl) with zero jump at `L = 2`. |
| `TestCaptureFiguresLabelled` & `TestVenturiAtomizationModesMatchBOM` | All 4 off-grid draft modes + `sump_pool_no_pump`; all 3 Stage 2 atomization modes | Every figure is computed or carries assumed label; Stage 2 BOM nozzle GPM & pressure match active atomization mode. |

---

## WP5 — Stage Options: Hanna Plume, Two-Diameter Eductor, Manifold Hydraulics, Full Reclaimer & UFC Acoustics (closes `F25`, `F28`–`F32`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 5a | Fix `urban.go` moist-enthalpy psychrometrics (remove `0.85` factor & `0.6245` error), implement Hanna, Briggs & Hosker (1982) `[R33]` §11-2 Eq. 11.7–11.8 visible-plume length using explicit bare vs diluter exit radius $R_0$, exit velocity $w_0$, and `5 mph` reference wind $u$, keep `ColdDilutionWorks = false` when stack exit condenses, and set `Plume.Status` from whether Hanna visible-plume length clears `0.75 × PropertyLineFt` + IMC 501.3.1 setbacks. | `pkg/studio/urban.go` | `F25`, [R32], [R33]. |
| 5b | Size both motive nozzle diameter $D_n$ and mixing throat diameter $D_t$ for `eductor_dry_fan` via 1D variable-density gas-jet momentum balance including the `2.30 GPM` throat spray momentum sink; mark infeasible if fan static `< required motive head`; propagate Stage 2 capture at $v_t$, diluted Stage 3 HCl, and `13.6 GPM` recirculation pump sizing across `options.go`, `guide.go`, `plan.go:542,1264`, `cots.go:993`, and `urban.go`. | `pkg/studio/options.go`, `guide.go`, `plan.go`, `cots.go`, `urban.go` | `F28`, [R35], [R54]. |
| 5c & 5d | Restrict plastic manifold packing to commercial `>= 15–16 mm` (`5/8"`) PP Pall rings (`320 m⁻¹` [R36], [R37], using sourced *Perry's* Table 14-13 factors for small ceramic media), size `analyzeParallelBed` pipe count using the **active `PackingMediaOption`'s $F_p$ & voidage** (fixing `125–153%` flooding on Budget Studio Combo!), and recompute `eval.Design.Blower` via `SizeBlower` before COTS/Urban/Plan run. | `pkg/studio/options.go`, `packet.go`, `presets.go`, `pkg/scrubber/scrubber.go` | `F29`, [R7], [R36], [R37]. |
| 5e | Implement full engineering sizing (`D6`) for `deluxe_condensing_reclaimer`: apply `EffectiveFiringLoadFactor` (`0.62` -> `233.8 gal` saved), compute LMTD exchanger area (`m²`), `~24.5 GPM` glycol coolant loop (`P9`), outdoor dry-cooler airflow (`CFM`), and `+1.2–1.8 kW` electrical amps in `plan.go` & `urban.go`. | `pkg/studio/plan.go`, `urban.go`, `recirc.go`, `cots.go` | `D6`, `F30`. |
| 5f & 5g | Remove continuous `0.08 GPM` blowdown from `urban.go` (`368 gal` single-firing peak vs `352 gal` amortized multi-firing average) and update brine trigger metrology to `150 g/L / SG_20/20 >= 1.100 (ρ_20 = 1.098 g/cm³)` across `recirc.go`, `README.md`, and tests. | `pkg/studio/urban.go`, `recirc.go`, `README.md`, `studio_test.go` | `F31`, `F32`, [R39]. |
| 5h | Replace `urban.go:558` noise fit with UFC 3-450-01 `[R38]` Eq. B-5 & Table B-13 octave-band fan Sound Power $L_w(f)$ + octave A-weighting + duct/casing transmission + hemispherical radiation ($-10\log_{10}(2\pi r^2)$) to 3-ft exterior `dBA`. | `pkg/studio/urban.go` | `F32`, [R38]. |
| 5i & 5j | Sync `README.md:111` (`59.2%`, `τ ≈ 53.6`), `portable_wood_6` `218 L` across presets/README/docs, variable-throat assumed labels, static-pressure wheel-class term in blower pricing, and flow-responsive thermal contact (`sprayFlowGPM * evapFracPass / evapGPMTop`) in `chimney_spray.go`. | `README.md`, `presets.go`, `plan.go`, `cots.go`, `options.go`, `chimney_spray.go`, `docs/` | `F32`. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestPlumeLengthHannaAndPropertyLineStatus` | `wood_salt_24` at `35 °F` bare vs diluter on `40 ft` and `15 ft` lots | `ColdDilutionWorks == false`, Hanna diluted plume < bare plume, `StatusOK` on `40 ft` lot and non-OK when plume reaches `0.75 × PropertyLineFt`. |
| `TestEductorTwoDiametersAndPumpConsistent` | `--alignment eductor_dry_fan` | Motive nozzle $D_n$ and mixing throat $D_t$ satisfy fan static + spray momentum balance; pump >= `13.6 GPM`; diluted HCl recomputed. |
| `TestManifoldDropInBlowerAndBudgetComboNoFlood` | `parallel_manifold` (PP and `diy_ceramic_rings` Budget Combo) | `Design.Blower` static rises by manifold bed $\Delta P$ delta; ceramic pipe count keeps flood `<= 75%`. |
| `TestCondensingReclaimerFullSizing` | `--build-path custom_fab_deluxe --deluxe-condensing-reclaimer` | Water saved `< evaporated` (`~234 < 344 gal`), exchanger `m²` > 0, coolant `~24.5 GPM`, electrical amps increase over baseline. |
| `TestWaterTotalsReconcile` & `TestUFCOctaveNoiseModel` & `TestReadmeNumbersMatchTool` | `wood_salt_24`, `portable_wood_6`, `chimney_top_spray` | Single-firing (`368 gal`) and amortized (`352 gal`) reconcile cleanly; UFC `Lw -> LpA(3ft)` verified; README/tagline match tool output. |

---

## WP6 — Kiln Construction Firing Rate, Chlorine Split & Charge Pacing (closes `F33`, `F34`, `F36`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 6a | Add `KilnConstruction` (`hard_brick` `5400 W/ft³`, `soft_brick` `4100 W/ft³`, `ceramic_fiber` `2930 W/ft³`, plus optional `CustomHeatLoadWattsPerCuFt`) via a shared helper used in `scrubber.go` and `chimney_spray.go:621`; set realistic wall defaults on presets (`ceramic_fiber` on `electric_raku_6`, `soft_brick` on `gas_soda_14`, `hard_brick` on wood/salt/foundry). | `pkg/model/types.go`, `pkg/scrubber/scrubber.go`, `pkg/studio/chimney_spray.go`, `presets.go`, `cmd/kilnscrub/main.go`, `web/src/` | `D7`, `F36`, [R43]. |
| 6b | Add chlorine split inputs (`SaltToHClFraction`, `SaltToFumeFraction`, `SaltRetainedFraction`, defaulting to `1.0 / 0.0 / 0.0` conservative absorber upper bound), add Stage 2 captured `NaCl` fume into `recirc.go:149` sump TDS, warn against `NaHCO₃` under-stocking when `SaltToHClFraction < 0.50`, and condition OSHA `5 ppm` ceiling warnings on `HClOutletPPM > 5.0`. | `pkg/model/types.go`, `pkg/scrubber/scrubber.go`, `pkg/studio/recirc.go`, `urban.go`, `guide.go` | `F33`. |
| 6c | Add optional `SaltChargeMassLbs` + `SaltChargeIntervalMin` (deriving or validating against `SaltRateLbsPerHr`) and state on every printed `HClOutletPPM` across CLI, guide, urban, plan, and UI that it is a salting-window time average. | `pkg/model/types.go`, `cmd/kilnscrub/main.go`, `guide.go`, `urban.go`, `plan.go`, `web/src/` | `F34`, [R42]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestFiringRateByConstruction` | 24 cu ft across `hard_brick`, `soft_brick`, `ceramic_fiber`, custom override, plus `chimney_spray` | Thermal input matches [R43] construction constants everywhere. |
| `TestSaltSplitConservesChlorineAndSumpBrine` | Custom splits (e.g. `0.50 / 0.35 / 0.15`, `0.04 / 0.90 / 0.06`) | Molar chlorine conserved; Stage 2 captured fume enters `recirc.go` TDS; alkali floor warning and conditional OSHA `5 ppm` text verified. |
| `TestHClFigureStatesTimeAverage` | CLI, guide, urban notice, shop plan | Every `HClOutletPPM` display states it is a time average. |

---

## WP7 — Vacuum Guards, Minor Constants, Citations & Expanded Oracles (closes `F27`, `F35`, `F40`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 7a | Remove dead `max(0.15, ...)` clamp at `frugal.go:822` (and align `etaJet` loss symmetry at `:814`), return an explicit error in `SizeBlower` (`blower.go:161-168`) when `suctionDrop >= 0.5 * pAmb`, and guard `StandardAirStaticPressure` (`blower.go:43-49`) against `atm + inletSP <= 0` singularity. | `pkg/studio/frugal.go`, `pkg/scrubber/blower.go` | `F27`, [R10]. |
| 7b | Document library vs formula oracle provenance in `README.md:134-144`; expand `scripts/generate_oracle.py` + `testdata/oracle_fixtures.json` and add Go assertions in `thermo_test.go` & `scrubber_test.go` for `SO₂` Shomate/viscosity, Verhoff–Banchero dew point, AMCA `FE-1600` fan density, Onda HTU, and Yung–Calvert `[R4]` penetration. | `README.md`, `scripts/generate_oracle.py`, `testdata/oracle_fixtures.json`, `pkg/thermo/thermo_test.go`, `pkg/scrubber/scrubber_test.go` | `F35`. |
| 7c–7g | Note `H₂O(g)` Shomate `298–500 K` extension (`+0.53 J/mol`) & `WaterPsat` residual fit (`shomate.go:125,291`); fix Davies (1945) comment (`venturi.go:26`); cite resinous vs VTT hardwood LHV (`scrubber.go:29`); update `0.0294 -> 0.02943` (`packedbed.go:319`); update tracking-time citation to Åström (2002) `[R47]` (`types.go:635`, `SCIENCE_REVIEW_PLAN.md`); keep `SCIENCE_REVIEW_PART2_FINDINGS_AND_PLAN.md` synchronized. | `shomate.go`, `venturi.go`, `scrubber.go`, `packedbed.go`, `types.go`, `docs/` | `F40`, [R1], [R5], [R9], [R46], [R47]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestBlowerVacuumGuardAndEjectorNoDeadClamp` | Extreme `v_throat` / `L/G` (`suctionDrop >= 0.5 * pAmb` and `inletSP <= -407 inWC`) | `SizeBlower` returns descriptive error; `StandardAirStaticPressure` never returns `0 Pa` silently on total vacuum. |
| `TestExpandedOracleFixtures` | Regenerated `testdata/oracle_fixtures.json` | `SO₂`, dew point, fan density, Onda, and finite-throat venturi fixtures pass within `<= 1e-5`. |

---

## Execution Status (`WP1`–`WP7` & Part 3 `P1`–`P7` Verified)

All seven Part 2 work packages (`WP1`–`WP7`, `D1`–`D7`) and all seven Part 3 follow-up packages (`P1`–`P7`, `D8`–`D13`; see [`SCIENCE_REVIEW_PART3_PLAN.md`](SCIENCE_REVIEW_PART3_PLAN.md) and [`part-3-working-notes.md`](part-3-working-notes.md)) are implemented and verified:

1. **`WP1` + `P2` (`D1`, `D2`, `D10`):** Selectable `QuenchSprayMode` (`primary_plus_trim` `1.45×/1.05×`, `fully_modulated`, `fixed_open_loop`), datasheet-backed `Gems FS-10798` / `FS-925` / `FS-380` / `FS-480` flow-switch tolerance model (`"no catalog part fits"` fallback when factory bands overlap), verified `>` inequality strings, kiln-aware `SimHAL`, and `P+I` high-temp override + tick-1 flow-margin feedforward.
2. **`WP2` + `P1` + `P7b` (`D3`):** Bounded `SafetyLimits.Validate()`, `uid/gid`-preserving atomic `write-fsync-rename` latch persistence (`daemon --reset` non-zero empty-path guard + surfaced persist errors + regenerated `configs/kilnscrub.example.json`), Modbus `uint16` heartbeat freeze detection, Belimo `NFB24-SR-S` `65 s` cold-winter open / `180 s` close damper proof-switch grace timers, alarm-only `LOSS_OF_DRAFT` keeping `BlowerVFD = 1.0`, `200 °F` Sch 80 CPVC retained on `eductor_dry_fan` + `parallel_manifold`, and mutant-killing closed-loop surge/floor tests.
3. **`WP3` + `P3` (`D4`, `D9`):** Hot-sump (`84.4 °C`) Onda (1968) mass transfer (`σ_c = 0.0308 N/m` virgin iPP default -> `a_w/a_t = 41.6%`, `HTU = 0.334 m`), selectable `billet_schultes_1999` (`25 mm` PP Pall ring `C_V = 0.446`, `HTU = 0.234 m`), Brokaw–Tang (2014) diffusivity table & test, selectable `leva_1992` (Seider Eq. 19.15–19.18 ordinate, no `1.0 cP` floor) & `epa_eq_1_19` (`70%`-flood worked example), Perry's Table 14-16 MWR, and unvalidated Stage 2 HCl pre-scrub relabelling.
4. **`WP4` + `P4` + `P5` (`D5`, `D8`):** Selectable `VenturiAtomizationMode` (`fine_hydraulic_fog` `50 µm`, `84.4 °C` `passive_throat_shear` `90.8 µm`, `twin_fluid_air` `80 µm`), exact `EPA-600/2-77-172` Eq. 5-45 finite-throat capture (Eq. 5-8 drag, no empirical `f`, 20,000-panel Eq. 5-44 numerical quadrature oracle) + `30%` annular wall-film bypass (`78.5%` realistic / `88.1%` zero-film NaCl on `wood_salt_24`, Parker 1982 ~20% cut-diameter disclosure), and corrected Calvert (`EPA-650/2-74-119-b` Table 6-2) packed-bed impaction (`C_1 = 9.39`).
5. **`WP5` + `P6a`–`P6d` (`D6`, `D11`, `D12`):** `0.621945` humidity ratio + Hanna, Briggs & Hosker (1982) Eq. 11.4/11.7/11.8 buoyant bare plume (`52.3 m / 172 ft @ 35 °F`, `< 100 m` height limit) + Lee–Chu/Schatzmann impulse-conserving condensing momentum-jet diluter, unified two-diameter coaxial eductor Stage 3 recirculation/HCl/cut-sheet propagation (Flügel 1941 / Manganiello & Bogatsky 1945 / Keenan et al. 1950), EPA Table B-1 (`5/8"` PP Pall `318 m⁻¹`) & Perry's Table 14-13 (`1"` `587 m⁻¹` / `1/2"` `1900 m⁻¹` ceramic Raschig) packing constants (`<= 75%` flood on Budget Combo), unique `P1..P10` reclaimer plumbing IDs, and UFC 3-450-01 octave-band acoustics.
6. **`WP6` + `P6e`–`P6f` (`D7`, `D13`):** Selectable `KilnConstruction` (`5400 / 4100 / 2930 W/ft³`), `90/10` empirical default & `96/4` high-fume salt/HCl partition with `g/hr` & `mg/dscm` stack mass emissions (no opacity), configurable partition/mass/timing CLI & UI inputs (standalone `--chlorine-hcl-fraction` auto-deriving remainder), studio salt-kiln stack-testing research note, and conditional OSHA `5 ppm` HCl PEL wording.
7. **`WP7` + `P7`:** Explicit error on `StandardAirStaticPressure` total vacuum (`atm + inletSP <= 0`), all 12 plan-named tests + `TestReadmeNumbersMatchTool`, `C1`–`C14` citation updates, and regenerated `testdata/oracle_fixtures.json`, `configs/kilnscrub.example.json`, `README.md`, and `docs/TEST_COVERAGE.md`.

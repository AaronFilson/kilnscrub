# Science & Engineering Review, Part 2: Verified Findings, References and Remediation Plan

**Baseline:** commit `dab76cb` on branch `science-review-12-10`, reviewed 2026-12-10. `go test ./...` passes at the baseline.

**Status of this document:** third version (incorporating the second independent adversarial verification pass across all presets, edge domains, and primary chemical/mechanical/control literature). Every statement below is one of:

- a fact about the baseline code or its output, with file and line, reproduced by running the tool or an overlay test against `dab76cb`; or
- a number recomputed from an equation whose form and constants were verified in a published source, with every external input (including temperature-dependent fluid properties) named.

Claims from earlier drafts that were refuted or corrected during the first and second adversarial passes are recorded in [Removed and corrected claims](#removed-and-corrected-claims). The locked remediation plan is in [`SCIENCE_REVIEW_PART2_PLAN.md`](SCIENCE_REVIEW_PART2_PLAN.md) (and combined in [`SCIENCE_REVIEW_PART2_FINDINGS_AND_PLAN.md`](SCIENCE_REVIEW_PART2_FINDINGS_AND_PLAN.md)).

**Reference case:** `DefaultSaltKilnInput()` / preset `wood_salt_24`: 24 cu ft, 2400 °F, 2 lb/hr NaCl, 256 ACFM saturated at 183.86 °F (84.37 °C), 0.578 GPM evaporated, 1048 ppm HCl into Stage 3.

**Source access levels** used in the reference list: *full text* (the source itself was opened and read), *abstract* (abstract only), *secondary* (a textbook or peer-reviewed paper reproducing or quoting it), *committee report* (NFPA's published committee documents reproducing clause text).

---

## Summary of the adversarial passes

| Finding | Outcome |
|---|---|
| `F17` Quench floor not tied to hardware | Holds, strengthened: `electric_raku_6` steady flow is `0.898×` evap (`10.2%` deficit) due to `186 °F` setpoint clamp; modulating valve absent from `cad/bom.go` and 23-item RPi BOM |
| `F18` Hardwired flow switch not scaled | Holds, refined: `kilnscrub.example.json` and `ControlTab.tsx` KPI were updated, while small presets (`electric_raku_6`) fail in the opposite direction (`0.15 GPM = 1.90×` evap) and COTS mechanical switches have discrete ratings + hysteresis |
| `F19` Interlock gaps | Holds in full (five of five), plus `K_PI_OK` vs `K_SAFE` wiring gap, Waveshare field-I/O vs Click PLC mismatch, and `140 °F` Sch 40 PVC exposure under `eductor_dry_fan` + `parallel_manifold` |
| `F20` Control tests do not constrain the law | Holds in full |
| `F21` Temperature loop cannot see spray margin | Holds; `QuenchInletTemp` exists (Reg 1), `WaterFlowGPM` exists in Reg 3 (missing from standard COTS BOM), flue-gas flow sensor does not exist |
| `F22` Stage 3 transfer-unit height | Restates open item `B3`; `84.37 °C` water properties named (`0.370 m` at `20 °C` vs `0.302 m` at `84.37 °C`); 55.7%-steam HCl diffusivity computed via Brokaw polar Stockmayer + Blanc (`0.233 cm²/s` -> `0.325 m`); Stage 2 throat pre-scrubs `44–70%` of HCl on shared alkaline sump |
| `F23` NaCl capture range | Holds; growth-factor range bounded by published 90%-RH data |
| `F24` Off-grid particulate literals | Holds on passive packed bed; Brownian diffusion dominates `< 0.20 µm` (total still `< 2%`); steam/Hydro-Sonic modes have distinct physics |
| `F25` Winter plume length | Holds in full, plus three additional psychrometric defects in `urban.go` (`0.85` factor, `0.6245` ratio, linear `T_mix` weight) |
| `F26` Venturi droplet basis and pressure drop | Holds, refined: Stage 2 BOM already lists 2 fine-atomizing nozzles but mis-sizes them on Stage 1 flow; `84.37 °C` sump water gives `90.9 µm` Nukiyama–Tanasawa SMD (vs `109.0 µm` at `20 °C`); `0.25` velocity-head dry loss confirmed required |
| `F27` Ejector and fan clamps | Ejector `0.15 inWC` clamp is dead; `blower.go:45,162` `0.5` clamp is **reachable** (not dead) and masks a total-vacuum `0 Pa` singularity |
| `F28` Dry-fan eductor | Holds, plus `plan.go:1264` throat reuse and `cots.go:993` `5.4 vs 13.6 GPM` pump undersizing |
| `F29` Parallel manifold | Holds, plus newly uncovered **125–153% flooding bug** on the 1-Click Budget Studio Combo (`parallel_manifold` + `diy_ceramic_rings`) |
| `F30` Condensing reclaimer | Holds; `"saves 377 gal"` traced to missing `0.62` firing load factor (`plan.go:962,1145`), plus `0.32 vs 24.5 GPM` coolant loop conflation (`P9`) |
| `F31` Two water totals | Holds in full; continuous `0.08 GPM` blowdown in `urban.go` contradicts closed-loop batch sump hardware and flushes `92.6%` of `NaHCO3` pre-salting |
| `F32` Smaller inconsistencies | All seven sub-items hold; brine trigger corrected for hydrometer metrology ($SG_{20/20} = 1.100$ vs $\rho_{20} = 1.098\text{ g/cm}^3$) |
| `F33` No absolute particulate/mass emission output | Holds (precisely scoped to PM mass/concentration/opacity and HCl mass rate) |
| `F34` Salt introduced in charges | Holds |
| `F35` Oracle fixtures | Holds in full |
| `F36` One firing-rate constant | Holds, plus hardcoded `5400.0` at `chimney_spray.go:621` |
| `F37` Wood-smoke size citation | Holds, plus MOUDI aerodynamic diameter ($d_{ae}$) vs physical diameter ($d_p$) density-double-counting catch |
| `F38` Minimum-wetting-rate attribution | **Resolved:** Morris & Jackson `< 75 mm` (`0.08 m²/h = 0.85 ft²/hr`) assignment confirmed in *Coulson & Richardson* Vol. 6 Ch. 11 [R49] |
| `F39` Flooding-curve fit source | **Resolved:** exact cubic traced to the Leva GPDC polynomial in Turton et al. [R50] |
| `F40` Minor constant and citation corrections | Holds |

---

## Confirmed sound (with baseline caveats noted)

Checked number by number against an opened source, or reproduced.

| Item | Code | Result | Source |
|---|---|---|---|
| Shomate coefficients, six species, 14 ranges | `pkg/thermo/shomate.go:114-141` | 139 of 140 values identical; see `F40` for `H₂O` `Tmin` | [R1] |
| Shomate equation forms for `Cp` and `H − H298.15` | `shomate.go:185-186` | Match | [R1] |
| Saturation-pressure coefficients, `Tc`, `Pc` | `shomate.go:258-308` | `SR1-86` coefficients identical (`258-287`), plus internal degree-5 residual fit (`291-308`, `<= 4.6e-5` in `ln Pr`) matching IAPWS-95 | [R2] |
| Enthalpy of vaporization at 25 °C, 43,987.9 J/mol | `shomate.go:344-346` | 2441.67 kJ/kg from NIST saturation data | [R3] |
| Calvert penetration and `F(K, f)`; `f` = 0.25 / 0.5 | `pkg/scrubber/venturi.go:36-95` | Match Eq. 3-29, 3-30 (infinite-throat Stokes/Ingebo form) | [R4] |
| Nukiyama–Tanasawa drop size equation | `venturi.go:157-174` | Formula matches Table 3-1 (`109.0 µm` at hardcoded `20 °C` water; at actual `84.37 °C` recirculated sump water it yields `90.9 µm` — see `F26`) | [R4] |
| Droplet exit-velocity fraction | `venturi.go:230-258` | Match Eq. 5-46, 5-47 (`beta = 0.7171` vs 50,000-step ODE `0.7171`) | [R4] |
| Throat pressure drop, liquid-acceleration term | `venturi.go:359-360` | Match Eq. 2-8 | [R4] |
| Cunningham constants 1.257, 0.4, 1.1 | `venturi.go:28-34` | Match Davies (1945); see `F40` for comment attribution | [R5] |
| Flooding ordinate, abscissa, and cubic polynomial | `pkg/scrubber/packedbed.go:63-80` | Definitions match Eq. 1.17–1.18 [R6]; cubic matches Turton et al. Leva GPDC fit [R50] | [R6], [R50] |
| 1-inch PP Pall ring area 207 m⁻¹, factor 170 m⁻¹ | `packedbed.go:26`, `pkg/model/types.go:117` | EPA: 63 ft²/ft³ (206.7 m⁻¹), factor 52 ft⁻¹ (170.6 m⁻¹); Perry's: 206 m²/m³, 180 m⁻¹ | [R6], [R7] |
| Dry spherical Ergun equation | `packedbed.go:38-47` | Exact match (`SizePackedBed` at `:28,210-220` applies Sauter `2.90 mm` times a constant `1.70` irrigated multiplier rather than a dynamic GPDC holdup curve) | [R8] |
| Verhoff–Banchero dew point | `packedbed.go:314-321` | Algebraically equivalent; water coefficient `0.0294` vs `0.02943` (~0.02 K) | [R9] |
| Standard-air fan rating | `pkg/scrubber/blower.go:26-52` | Formula matches FE-1600 Example 5 (see `F27` for `inletSP <= -407 inWC` guard) | [R10] |
| Methane lower heating value 802.3 kJ/mol | `pkg/scrubber/scrubber.go:35` | 802.31 from NIST formation enthalpies | [R11] |
| CPVC 200 °F service limit | interlock default | Rated up to 200 °F; pressure de-rating 20% at 200 °F and zero at 210 °F | [R12] |
| Quench balance | `pkg/thermo/quench.go` | Reproduced: 97.49 of 129.6 kW (75.2%), 183.86 °F, 55.71 vol% water | recomputed |
| Fan duty (at baseline 1.05 m bed) | `blower.go` | Reproduced: 33.37 inWC standard air, 117.6 m/s tip speed | recomputed |
| Alkali dosing and Stage-3-only sump salt | `pkg/studio/recirc.go`, `frugal.go` | Reproduced: 3.085 kg soda ash, 9.82 lb NaHCO₃, 39.2 g/L per firing | recomputed |
| Chimney draft, 10.5 m at 340 °F | `pkg/studio/frugal.go:1265-1270` | Reproduced from coded formula: 0.233 inWC net (`0.230` buoyancy − `0.012` loss + `0.015` `gravityAssist`) | recomputed |
| Subsonic ejector draft formula | `frugal.go:804-822` | Reproduced from coded formula: 96.6 Pa (0.388 inWC; note `:814` multiplies diffuser loss by `etaJet = 0.78`, unlike `:819`) | recomputed |

---

## Findings

### Group A — Quench protection and interlocks

#### F17 — The quench spray floor is a valve fraction; the repo neither specifies the valve hardware nor aligns header capacity across presets

- The law is `u = Kp_eff·e + Ki·I + Kd·d + bias`, with bias `0.35 + 0.30·0.65 = 0.545` and floor `MinOutput = 0.35` (`internal/control/controller.go:69,105-148`; `pkg/model/types.go:666`).
- Generated `daemon.json` sets `QuenchSetpoint = max(186.0 °F, OutletTempF + 4.0 °F)` (`pkg/studio/packet.go:199`). On presets with `T_sat >= 182 °F` (`wood_salt_24`, `coop_wood_48`, `gas_soda_14`, `foundry_glass_16`), steady command at saturation is `0.495`. On presets with `T_sat < 182 °F`, the `186 °F` clamp pushes steady command lower: `0.4839` on `bourry_wood_20` / `portable_wood_6` (`T_sat = 181.11 °F` at 93.8 kPa) and **`0.4489` on `electric_raku_6`** (`T_sat = 178.31 °F`).
- The fraction is converted to flow only in the simulator (`internal/control/sim_hal.go:233,289,490` via `Q = u * MaxWaterFlow`). `ModbusHAL` writes `0..10000` (`modbus_hal.go:493`).
- The simulator header is `max(2.5, 2 × total spray)` (`packet.go:209-210`): `4.33×` evaporation at 24 cu ft, `4.00×` at 48 cu ft, and `31.6×` on `electric_raku_6`.
- The BOM sizes identical hydraulic nozzles for total design spray (`2.00×` evaporation on every preset, `pkg/studio/cots.go:493`). Neither `pkg/cad/bom.go:184-380` nor the 23-item RPi BOM (`docs/CONTROL_ALTERNATIVES_AND_RPI_BOM.md:101-126`) includes a modulating control valve part or cost; standard `cots.go:765` mentions `"modulating spray valve"` only in a kit string note (dropped in Deluxe `cots.go:775-785`), while `pkg/studio/plan.go:604-613` contradictorily describes `"Unvalved Primary Nozzle + PID Trim Branch"` while claiming a `35%` PID trim floor is required to avoid tripping the `0.25 GPM` switch.
- Computed consequence **if** a single linear valve throttles the `2.0×` BOM header:
  - Steady command delivers `0.990×` evaporation on `wood_salt_24` / `coop_wood_48`, `0.968×` on `portable_wood_6`, and **`0.898×` (`10.2%` water deficit) on `electric_raku_6`**; the `0.35` floor delivers `0.70×`.
  - Moreover, throttling a single pressure-atomized hydraulic nozzle header to `35%` flow reduces nozzle $\Delta P$ by `8.2×` (`ΔP ∝ Q²`, e.g. `60 -> 7.3 PSI`), collapsing spray atomization (`> 500 µm` droplets).
  - With a `2.0×` header in `SimHAL` and generated `daemon.json`, `QUENCH_WATER_LOSS` trips at `0.70 s` on `wood_salt_24` and `coop_wood_48` (trip `1.15×` > steady `0.99×`) and at `0.20 s` on `electric_raku_6`.
  - Lowering the trip to `0.25 GPM` lets `wood_salt_24` settle at `0.9997×` evaporation and `184.25 °F` (**zero wet-wall overspray**), while **`electric_raku_6` still trips on tick 1 (`0.10 s`)** because its entire `2.0×` header is `0.1582 GPM < 0.25 GPM`.
- `QuenchBaselineOversprayRatio = 1.80` (`types.go:641`) is unreferenced. Flow follows travel linearly only for a linear installed characteristic at constant pressure drop [R13].

#### F18 — Low-water interlock scaling is incomplete across hardware specs, small kilns, and docs

- Generated `daemon.json` (`packet.go:192`) and `configs/kilnscrub.example.json:31` (`0.664 GPM`) scale `MinWaterFlow` to `max(0.15 GPM, 1.15 × evap)` (`0.66 GPM` at 24 cu ft, `1.33 GPM` at 48 cu ft), and `web/src/components/ControlTab.tsx:393,418` displays `minFlowGPM` dynamically.
- Everywhere else, `"0.25 GPM"` remains hardcoded (`43.3%` of evaporation at 24 cu ft, `21.6%` at 48 cu ft): `plan.go:380,382,384,612-613,1400`; `guide.go:291,300,334,673,675,724`; `cots.go:752,765,784,1323`; `options.go:1572`; `packet.go:387-388` (`README_PACKET.txt` contradicts `daemon.json` in the same zip); `pkg/cad/bom.go:345,355`; `scrubber.go:309`; `types.go:534` (`DefaultSafetyLimits`); `ControlTab.tsx:375,541`; `IndustrialDetail2D.tsx:965,978`; `README.md:17,48,55,70,219,437-438,482,568,588`; seven active `docs/*.md` files; `scripts/generate_gifs.py:1070-1168`; and `studio_test.go:556-557`.
- **Small kilns fail in the opposite direction:** on `electric_raku_6` (`evap = 0.0791 GPM`, `2×` spray = `0.1582 GPM`), `0.25 GPM` is `316%` of evaporation (`158%` of total spray), while `packet.go:192`'s `0.15 GPM` clamp is **`1.90×` evaporation (`94.8%` of `2×` spray)** — and `2.85×` total spray on a `2 cu ft` Cone 06 test kiln.
- **COTS hardware constraint:** mechanical piston/shuttle switches (`Gems FS-380`) come only in discrete factory trip ratings (`0.15, 0.25, 0.50, 1.00, 1.50, 2.00 GPM`) with `±15–20%` tolerance and `+0.10–0.25 GPM` reset hysteresis (and polypropylene `FS-380P` in `CONTROL_ALTERNATIVES_AND_RPI_BOM.md:116` is rated `<= 150 °F`, below `184 °F` recirculated sump liquor).
- Shutdown on loss of scrubber water flow is a required quench interlock [R14].

#### F19 — Interlock gaps

1. **Software trip latch is not retained across a daemon restart.**
   - `internal/control` writes no state file, and `packaging/systemd/kilnscrub-daemon.service` sets `Restart=always`, `RestartSec=2s` (`PrivateNetwork=true`, running headless `kilnscrub daemon`, which currently has no CLI/socket reset mechanism).
   - While physical `200 °F` snap-disc and flow-switch trips latch in hardware relay `K_SAFE`, the Pi's Modbus relay `K_PI_OK` is wired *downstream* of `K_SAFE` (`CONTROL_ALTERNATIVES_AND_RPI_BOM.md:244`), so **software-only trips** (`0.66/1.33 GPM` scaled flow, fast RTD lead, `EXCESSIVE_DRAFT`, `SENSOR_FAULT`) auto-clear and re-close the bypass damper 2 s after a restart. Also, RPi Read-Only `OverlayFS` (`CONTROL_ALTERNATIVES_AND_RPI_BOM.md:24,137`) wipes `/var/lib/kilnscrub` on reboot unless mounted on persistent storage.
   - Published requirements mandate manual operator reset to leave the safe state [R15], [R16], [R17], [R48].
2. **A frozen programmable Modbus slave is not detected.**
   - `modbus_hal.go:479` stamps `clockFn()` on receipt with no optional heartbeat counter check (`600 s` of frozen readings stays `NORMAL`) [R18], [R19]. Note: Sections 2–3 of `CONTROL_ALTERNATIVES_AND_RPI_BOM.md` (`Items 8–10`) poll non-programmable Waveshare RS-485 ADC/TC slaves (which cannot generate a heartbeat), contradicting Section 1 (`lines 55,91`) which assumes a programmable `CLICK PLC`.
3. **There is no loss-of-draft alarm.**
   - A `+45 Pa` firebox surge against `30 Pa` fan suction holds `filteredDraft = +15.00 Pa` (kiln pressurized, spilling CO/HCl) and `BlowerVFD = 1.000` in `NORMAL` indefinitely (first trip is `+249.1 Pa` at `interlock.go:218`, widened to `+622.7 Pa` during `StokeHold`). `StateWarning` is pH-only (`controller.go:241-244`). Note: unlike incinerators with automatic fuel cutoff [R14], stopping the ID fan (`StateTripped`) on a burning cordwood kiln worsens positive firebox blowback (`+15 -> +45 Pa`), so loss-of-draft must raise an alarm while keeping `BlowerVFD = 1.0`.
4. **There is no bypass-damper position feedback.** `SensorReadings` (`types.go:483-493`) has no feedback field, BOM Item 19 specifies switchless `Belimo NFB24-SR` (needs `NFB24-SR-S`), and spring-open / motor-close travel takes `15–20 s` / `75–150 s` [R18].
5. **Trip limits accept ineffective values, and one option exposes `140 °F` PVC.** `500 K` (`440 °F`) and `0.0001 GPM` pass `SafetyLimits.Validate()` (`types.go:544-548`). Furthermore, `eductor_dry_fan` + `parallel_manifold` (`options.go:499-565`) downgrades Stage 3 pipe to `140 °F`-rated Schedule 40 PVC while monitoring upstream `184–200 °F` `QuenchOutletTemp`.

#### F20 — The control tests do not constrain the control law

Established by overlay mutation testing across `./...`:

- A proportional-only law (`Ki = Kd = 0`) passes **every test in the repository** (in `TestClosedLoopWoodStokingHeatSpikeRejection`, `T_out` never exceeds `183.86 °F < 188 °F` setpoint, so `I == 0` on every tick).
- Removing the output floor fails only open-loop `TestDirectActingPIDSignNoRunaway`.
- `TestQuenchRespondsBeforeTripOnRamp` has no plant in the loop and passes with P-only and bang-bang laws.
- `TestQuenchSprayHeldAboveEvaporation` (`control_test.go:1111`) asserts a raw valve fraction (`>= 0.45`) and passes under constant output and inverted error sign.
- `TestSimQuenchMatchesEnergyBalance` tests `SimHAL` directly without `Controller`.
- `TestLowWaterTripScalesWithDesign` (`studio_test.go:3189`) parses `daemon.json` without running `Controller` or `SimHAL`.
- Generated `daemon.json` (`packet.go:154-171`) omits `kiln_input`, so `SimHAL` simulates the default 24 cu ft kiln even for 48 cu ft (`183.9 °F` reported at `0.60 GPM` vs `939.6 °F` initial / `380.0 °F` dry-clamped on actual 48 cu ft) and loses `portable_wood_6`'s `3.33×` fast-fire factor unless `eval.Design.Input` is serialized.

#### F21 — The quench loop acts only on outlet temperature, which is flat above saturation

- `stepQuenchOverrideLocked` takes only `QuenchOutletTemp` (`controller.go:230`). `QuenchInletTemp` already exists in `SensorReadings` (`types.go:486`), Modbus Reg 1, `SimHAL`, and all BOMs (`Type-K` TC), and `WaterFlowGPM` exists in Reg 3 (though an analog/Hall flowmeter is omitted from standard `cots.go:765` and `cad/bom.go:355`); no flue-gas flow sensor exists anywhere.
- Recirculating adiabatic outlet temperature is flat above `1.00×` evaporation (`183.86 °F` at `1.0×, 1.1×, 1.5×`) and rises sharply below `1.00×` (`196.49 °F` at `0.99×`, `200.0 °F` at `0.987×`, `209.22 °F` at `0.98×`) [R22].
- `SimHAL` assumes a `0.3 s` valve time constant (`sim_hal.go:68`), whereas commercial 24VDC characterizing actuators stroke in `15–90 s`. Pure feedback on `T_out` cannot act until saturation margin is already exhausted [R20], [R21].

### Group B — Headline numbers

#### F22 — Stage 3 HCl transfer-unit height (restates open item `B3`)

- Onda, Takeuchi & Okumoto (1968) wetted-area (constant `1.45`) and gas-side (`5.23` for `d_p >= 15 mm`) correlations have stated accuracy `±20%` and `±30%` [R23].
- **Explicit fluid & transport inputs at the 24 cu ft adiabatic-saturation reference state (`T_G = T_L = 357.52 K = 84.37 °C`, `101,325 Pa`, stagnant-steam film factor `y_BM = 1 - y_HCl,LM = 0.99947`):**
  - 1-inch PP Pall rings: `a_t = 207 m⁻¹` [R6], critical surface tension `σ_c = 0.033 N/m` (plastic [R24]; `0.0285 N/m` PP [R25]).
  - Liquid water at `84.37 °C`: `ρ_L = 969.0 kg/m³`, `μ_L = 3.365 × 10⁻⁴ Pa·s`, `σ_L = 0.06185 N/m` $\implies$ `a_w / a_t = 0.432–0.436`. *(Note: using the repo's hardcoded `20 °C` water constants `μ_L = 0.001 Pa·s, σ_L = 0.0728 N/m` instead of `84.37 °C` lowers `a_w/a_t` to `0.355` and raises `HTU_G` by `+22%` to `0.370 m`.)*
  - Gas diffusivity of HCl at `357.52 K`:
    1. EPA HCl-in-air (`0.187 cm²/s` at `25 °C` [R6] scaled by `T^1.75` [R26]): `D_G = 0.257 cm²/s` $\implies$ **`HTU_G = 0.302–0.304 m`**.
    2. **Multicomponent 55.7%-steam flue gas (`H₂O/N₂/CO₂/O₂`)**: non-polar Fuller–Schettler–Giddings + Blanc mixing gives `0.271 cm²/s` (`HTU_G = 0.294 m`); **polar Brokaw (1969) Stockmayer collision integral (`μ_HCl = 1.08 D`, `μ_H2O = 1.85 D`) [R51] + Blanc mixing** (which matches [R26]'s measured `D_HCl-N2` at `296 K`) gives **`D_HCl,mix = 0.233 cm²/s`** $\implies$ **`HTU_G = 0.325 m`**.

| Transfer-unit height | Basis (`84.37 °C` sump) | Stage-3-only removal at 1.05 m | Stage-3-only outlet | Depth for 99% (Stage 3 alone) |
|---|---|---|---|---|
| 0.226 m | Coded empirical (`packedbed.go:162`) | 99.0% | 10 ppm | 1.05 m |
| 0.302 m | Onda central (EPA air `D_G = 0.257 cm²/s`) | 96.9% | 32 ppm | 1.39 m |
| 0.325 m | Onda central (Brokaw polar 56%-steam `D_G = 0.233 cm²/s`) | 96.0% | 41 ppm | 1.50 m |
| 0.393–0.422 m | Onda `+30%` bound (air / polar steam `D_G`) | 93.1% / 91.7% | 72 / 87 ppm | 1.81 / 1.94 m |

- **Upstream Stage 1–2 alkaline pre-scrubbing context:** Every preset defaults to `SharedBaffledSump: true`, feeding `pH 8.0` `NaHCO₃` liquor to Stage 1 (`1.16 GPM`) and Stage 2 (`2.30 GPM`). 1D Ranz–Marshall integration across the `80 mm` Stage 2 venturi throat alone absorbs `69.7%` of HCl (`NTU_G = 1.19`) at `50 µm` droplets and `43.9%` (`NTU_G = 0.58`) at `109 µm`, reducing stack HCl on a `1.05 m` Onda-central bed back to `~10–23 ppm`. Stage-3-only outlet figures are therefore conservative upper bounds when alkaline liquor is shared.
- Column-to-packing diameter ratio is `11.8` calculated (`12.5` on snapped `14" Sch 80 CPVC`), below EPA's `>= 15` guideline [R6] (above Perry's `>= 10` minimum [R7]).

#### F23 — The 84.2% NaCl capture figure is one point in a wide, unsourced range

- `cmd/kilnscrub/main.go:294` prints a single `84.2%` figure (`ENGINEERING_VALIDATION.md:227` states `55–90%`), based on an unsourced dry mass-median diameter of `0.55 µm` (`venturi.go:345,350`).
- Infinite-throat `CalvertEfficiency` (`σ_g = 1.8`) spans `47.6%` (`0.20 µm`) to `94.0%` (`1.00 µm`) at `50 µm` droplets (`70.7–78.0%` at `353–439 nm` measured straw-boiler / lab NaCl analogues [R27]).
- Saturated NaCl deliquesces at `76.3%` RH at `80 °C` [R28], with measured diameter growth factor `2.26–2.29` at `90%` RH [R29] (`92.2%` capture at `0.55 µm` dry, `64.1%` at `0.20 µm` dry).

#### F24 — Off-grid particulate capture figures are literals

- Coded literals in `pkg/studio/frugal.go`: wood-smoke PM2.5 `16.0%` passive / `18.5%` hybrid (`:1527-1529`, printed without an `"assumed"` label); submicron NaCl `30%` passive (`:134`), `55–80%` steam/sump-pool (`:1491-1524,1573-1583`); coarse ash `88.5–92%` (`:1471-1475`).
- Calvert's packed-bed impaction model (`Pt = exp[-C₁·(Z/d_c)·K_p]`, `d_c = 25.4 mm`, `j = 0.190` [R30], [R31]) on the passive off-grid stoneware bed (`Z = 0.95 m`, `u_G = 0.353 m/s`, `ε = 0.74`):
  - Wood smoke (`0.30 µm`, `1800 kg/m³`, log-normal `σ_g = 1.75`): `1.36–1.85%` impaction (`0.85%` monodisperse); adding packed-bed Brownian diffusion gives `1.83%` at `0.30 µm` and `1.42–1.84%` at `0.10–0.20 µm` (where diffusion is `51–87%` of capture).
  - Dry NaCl (`0.55 µm`, `σ_g = 1.80`): `4.81–6.42%` (`2.83%` monodisperse); with `2.3×` growth [R29]: `10.6–13.8%`.
  - Mineral ash (`2400 kg/m³`, monodisperse): `87.7%` at `5 µm` (`75.8%` log-normal `σ_g = 2.0`), `29.6%` at `2 µm`.
- Note: `6/20 psig` steam-condensation, `60 psig` supersonic (`Mach 1.6`) Hydro-Sonic throat atomization, and `sump_pool_no_pump` ceramic sieve-tray modes (`frugal.go:1491-1524,1573-1583`) are non-isothermal / non-packed-bed mechanisms and must remain labelled as assumed targets unless dedicated condensation/supersonic solvers are added.

#### F25 — The winter plume length is an unsourced curve fit that drives readiness status

- `pkg/studio/urban.go:752,758` computes `bareLenFt = 10.3·√Q_clear` and `dilutedLenFt = bareLenFt·0.42·r^1.35·s^0.15` (comment `"calibrated to Briggs/Fischer"`, `:747`), with no matching published correlation (`[R32]`, `[R33]` have a different physical form requiring stack exit radius $R_0$, exit velocity $w_0$, and wind speed $u$).
- Three additional psychrometric bugs exist in `urban.go`: (1) `:732` multiplies isothermal clearing air by an unsourced `0.85` factor (`33,599 CFM` vs exact adiabatic enthalpy-moisture balance `36,424 CFM`); (2) `:641,674` uses `0.6245` instead of $M_{\text{H2O}}/M_{\text{air}} = 0.62198$; and (3) `:702` linearly averages $T_{\text{mix}}$ ignoring the `2.4×` higher humid heat of `55.8%-steam` exhaust.
- The `1,500 CFM` diluter supplies `4.1%` of clearing air (equilibrium cone-exit state is saturated at `94.1 °F` with `9.19 gal/hr` condensing), relying on high-velocity atmospheric jet entrainment (`[R32]`, `[R33]` Eq. 11.7–11.8) to clear the visible plume before `PropertyLineFt`.

#### F26 — Venturi droplet basis, hot-sump atomization, pressure drop, and finite throat length

- Presets default to `50 µm` (`types.go:99`). Both `cots.go:947,1102` and `cad/bom.go:148,277` **already include 2 fine-atomizing Stage 2 throat nozzles**, but `selectSprayNozzle` (`cots.go:493`) mis-sizes all 4 nozzles using Stage 1 quench flow (`0.58 GPM` instead of Stage 2's `1.15 GPM/nozzle`), and feeds Stage 2 from the `15 psi` recirc pump where atomization relies on `70 m/s` throat gas shear (`guide.go:208`).
- `NukiyamaTanasawaDropletDiameter` (`venturi.go:157-174`) hardcodes `20 °C` fresh water (`109.0 µm`); at actual `84.37 °C` recirculated sump water (`61.85 dyn/cm, 0.337 cP`), Nukiyama–Tanasawa gives **`90.9 µm`** (`-17%`).
- Dimensionless throat length $L$ for the `80 mm` throat is `1.65` (`50 µm`), `0.70` (`90.9 µm`), and `0.55` (`109 µm`), all `< 2.0` [R4]. Coded infinite-throat `CalvertPenetration` (Eq. 3-29) non-physically predicts *higher* NaCl capture for coarser drops (`86.45%` at `109 µm` > `84.15%` at `50 µm`), whereas Yung, Calvert & Barbarika (1977) finite-throat integration (Eq. 5-44 [R4]) properly reverses this: **`87.77%` (`50 µm`) > `81.94%` (`90.9 µm`) > `78.84%` (`109 µm`)**. (Note: in [R4], Eq. 5-45 is the $L \to \infty$ Allen-drag asymptote with no $f$ factor, distinct from Eq. 3-29's Stokes/Ingebo $f$ model.)
- `venturiDiffuserLossK = 0.25` (`494 Pa = 1.98 inWC`, `venturi.go:21,361`) accounts for dry gas wall friction + wet-film conical diffuser recovery (`K = 0.15–0.25` throat velocity heads [R52], [R53]); Eq. 2-8 [R4] is liquid acceleration only (`0 Pa` at `L/G = 0`).

#### F27 — Ejector dead clamp vs reachable blower total-vacuum singularity

- `frugal.go:822` (`max(0.15, ...)`) is genuinely dead (`>= 0.314 inWC` across `50–150 kPa`).
- By contrast, `blower.go:45` and its twin `blower.go:162` (`pIn := math.Max(pAmb-suctionDrop, 0.5*pAmb)`) are **reachable** on valid `DesignInput` combinations (`v_throat <= 200 m/s`, `L/G <= 0.05` $\implies \Delta P > 101.3\text{ kPa}$). Removing `max(0.5, ...)` without rejecting `suctionDrop >= 0.5 * pAmb` causes `inletSP <= -407 inWC` (total vacuum) to hit `inletDensityRatio <= 0` (`blower.go:48`) and **silently return `0 Pa` (`0 inWC`)**.

### Group C — Stage options

#### F28 — Dry-fan eductor mode reuses the 1.85-inch venturi throat and 5.4 GPM pump

- `guide.go:46-48` and `plan.go:1264-1265` print `8" Tee -> 1.85" throat` by reusing `Venturi.ThroatDiameter`; `EductorAnalysis` (`options.go:15-38`) defines neither a motive jet nozzle diameter $D_n$ nor a mixing-throat diameter $D_t$.
- Passing `647.1 ACFM` mixed gas (`139.7 °F`) through `1.845"` requires `177.0 m/s` (`62.4 inWC` dynamic head; `367 CFM` motive air alone needs `24.4 inWC` vs the `19.1 inWC` fan), plus `2.30 GPM` throat spray adds a liquid-acceleration momentum sink.
- Diluted Stage 3 inlet HCl is `385.7 ppm`, yet `guide.go:269` and `urban.go:805` print baseline `~10.0 ppm HCl`; `options.go:361` checks flooding at `13.6 GPM` in the `18"` bed while `guide.go:235`, `plan.go:542`, and `cots.go:993` keep a `5.4 GPM` recirculation pump [R35], [R54].

#### F29 — Parallel-manifold bed pressure drop is omitted from the blower, and the 1-Click Budget Combo floods

- Printed PP manifold bed $\Delta P$ is `4.33, 3.08, 2.51 inWC` (`2", 3", 4"` pipes) while `Design.Blower` stays `21.2 inWC` (shortfalls `2.89, 1.64, 1.07 inWC`), because `Evaluator.Evaluate` (`packet.go:67-75`) runs `scrubber.Design` before `EvaluateArchitectureOptions`, leaving 7 downstream consumers reading stale `Design.Blower`.
- Coded plastic packing factors `520, 390, 310 m⁻¹` for `0.25", 0.375", 0.5"` (`options.go:508,533,558`) have no source; smallest listed commercial plastic Pall rings are `15–16 mm` (`5/8"`), `F_p = 318–320 m⁻¹` (`97 ft⁻¹`) [R36], [R37].
- **Budget Studio Combo flooding bug:** When `parallel_manifold` (`4"`) + `diy_ceramic_rings` (`0.5"` ceramic Raschig, `70%` voidage, *Perry's* $F_p = 1705\text{–}1900\text{ m}^{-1}$ [R7]) is selected, `analyzeParallelBed` (`options.go:619`) still sizes `11` pipes using plastic `fpSmall = 310 m⁻¹` (`87%` voidage) — operating at **`125–153%` of Eckert flooding** while `Design.Blower` drops to `20.7 inWC` against `3.86+ inWC` bed $\Delta P$.

#### F30 — The 150 °F condensing reclaimer omits firing load factor, equipment sizing, and electrical amps

- `plan.go:1056-1065` computes `71.48 kW` duty (`73.2–73.4 kW` exact moist balance), `$3,166`, `76.5 kg`, and clamps water recovery at `min(0.68, 0.81)`.
- `plan.go:962` omits `EffectiveFiringLoadFactor` (`0.62`), causing `plan.go:1145,1151` to print `"saves ~377 gal/firing"` (`554.5 × 0.68`) — exceeding the `343.8 gal` evaporated (`233.8 gal` with `0.62` applied).
- Exchanger area (`U·A`), dry-cooler airflow, and fan/pump electrical load (`+1.2–1.8 kW`; `urban.go` keeps `24.6 A`) are uncomputed, and plumbing line `P9` (`plan.go:1708`) prints `0.32 GPM` condensate trickle for the dry-cooler coolant loop (`~24.5 GPM` needed at `20 °F` $\Delta T$).

#### F31 — Two water totals for the same firing

- `urban.go:398-399,424` prints `446 gal` (`25` fill + `343.8` evap + `76.8` continuous `0.08 GPM` blowdown = `3.2` sump turnovers), whereas `recirc.go:198-204` prints `352 gal` (`343.8` evap + `24 / 3` amortized batch dump) with zero blowdown.
- Neither the BOM nor `plan.go` (`P1–P7`) has continuous blowdown hardware or an `IPC 702.5 <= 140 °F` blowdown cooler, and `0.08 GPM` over 13 pre-salting hours would flush **`92.6%` of the pre-charged `NaHCO₃` buffer** down the drain before salting begins.

#### F32 — Smaller inconsistencies

- **Chimney-spray thermal contact** (`chimney_spray.go:525,582-583`): hardcodes `sprayFlowGPM := 1.45` and equates single-droplet evaporated mass fraction (`evapFracPass × 0.75`) with gas sensible-heat quench fraction, omitting `sprayFlowGPM / evapGPMTop`.
- **README case-study figures** (`README.md:111`): `"60.8%"`, `"τ ≈ 48.9"`, `"20.6 ms"` are stale pre-`dab76cb` outputs (tool prints `59.2%`, `τ = 53.6`, `20.7 ms` on canonical `chimney_top_spray`).
- **Variable-throat savings** (`plan.go:1074,1141,1735`, `cots.go:1229`, `README.md:282`): hardcoded literals (`"dP ~19 -> ~3.8 inWC"`).
- **Noise source level** (`urban.go:558`): `74 + 6.5·log₁₀(HP) + 0.18·SP` (`dBA @ 3 ft`) is uncited; adopting UFC 3-450-01 Eq. B-5 & Table B-13 [R38] requires converting octave-band in-duct Sound Power $L_w$ (`111.3 dB`) via A-weighting, duct/casing transmission, and hemispherical radiation ($-10\log_{10}(2\pi r^2)$) to exterior 3-ft Sound Pressure $L_{pA}$.
- **Tagline** for `portable_wood_6` (`presets.go:445`, `README.md:199`, `CHIMNEY_TOP_SPRAY_CASE_STUDY.md:33,186,192`, `ARCHITECTURE_TRADE_STUDY.md:206`): says `297 L`; tool prints `218 L`.
- **Brine trigger pairing** (`recirc.go:89-90,261`, `README.md:225`): at `150 g/L` pure NaCl (`20 °C`), density is $\rho_{20} = 1.0983\text{ g/cm}^3$, while a studio hydrometer reads **Specific Gravity** $SG_{20/20} = 1.100$ ($SG_{60/60} = 1.101$; `~1.102–1.103` with co-dissolved `NaHCO₃`/`K₂CO₃` ash; `SG_{20/20} = 1.105` is `157.5 g/L` NaCl) [R39].
- **Blower price** (`cots.go:589-612`, `options.go:181-224`): steps by motor HP and corrosion tier with no static-pressure / wheel-class factor.

### Group D — Inputs, outputs and fixtures

#### F33 — No particulate/mass emission output, and no sourced salt split

- `scrubber.go:68,197-198` converts `100%` of `NaCl` to `HCl` (conservative Stage 3 absorber upper bound; note `recirc.go:149` currently tracks sump `NaCl` solely from absorbed `HCl`, which would miss Stage 2 captured `NaCl` fume whenever `HClFraction < 1.0`).
- While gas-phase `HCl`/`SO₂` `ppm` concentrations are reported, `ScrubberDesign` outputs no particulate mass rate (`g/hr`), particulate concentration (`mg/m³`), HCl mass rate (`g/hr`), or stack opacity (`%`). No primary stack measurement of salt-glaze kiln chlorine partitioning was located ([R40] is practitioner prose; [R41] covers wood boilers/stoves, not kilns).

#### F34 — Salt is introduced in charges; the model uses a steady rate

- Salt packets are charged every `10–20 min` [R42]; `HClOutletPPM` outputs (`main.go:302`, `guide.go:265,269,711`, `urban.go:786,796,805`) do not state that the figure is a salting-window time average.

#### F35 — Oracle fixture provenance and coverage

- `scripts/generate_oracle.py` derives Lucas viscosity (`:243`), IAPWS-95 `Psat` (`:262`), and spherical Ergun $\Delta P$ (`:171`) from third-party libraries (`chemicals`, `fluids`), while Shomate `Cp`/`H` (`:36-60,88,103`) and Calvert `d50` (`:110-137,164`) evaluate typed coefficients/formulas. `SO₂`, flooding, acid dew point, Onda HTU, Nukiyama–Tanasawa drop size, finite-throat penetration, and AMCA standard-air fan density have no JSON oracle entries yet.

#### F36 — One firing-rate constant for all kiln constructions

- `scrubber.go:25` and `chimney_spray.go:621` hardcode `5,400 W/ft³` (`18,425 BTU/hr/ft³`), matching `9"` hardbrick Cone 10 kilns (`16,000–20,000 BTU/hr/ft³`) and sitting above `9"` softbrick (`10,000–16,000`) and `6"` ceramic fiber (`7,000–11,000`) [R43].

#### F37 — Wood-smoke size citation and aerodynamic-vs-physical diameter basis

- `venturi.go:312,346,353` uses `d_g = 0.30 µm` physical diameter at `ρ_p = 1800 kg/m³` (`d_ae ≈ 0.43 µm`), citing Kleeman, Schauer & Cass (1999) [R44], whose MOUDI cascade-impactor data peak at `0.10–0.20 µm` **aerodynamic diameter** ($d_{ae}$ at $\rho_0 = 1000\text{ kg/m}^3$, organic smoke $\rho_p \approx 1200\text{–}1400\text{ kg/m}^3$). Converting $d_{ae}$ to physical $d_p$ before `CalvertPenetration` avoids `1.8×` density double-counting and lowers fine-smoke capture to `~4–14%`.

#### F38 — Minimum-wetting-rate attribution resolved across textbooks

- *Coulson & Richardson's Chemical Engineering* Vol. 6 (Ch. 11) [R49] and Vol. 2, reproducing Morris & Jackson (*Absorption Towers*, 1953), confirm **`0.08 m³/(m·h)` (`0.85 ft²/hr`) for rings `< 75 mm` (`< 3 in`)** and **`0.12 m³/(m·h)` (`1.3 ft²/hr`) for `> 75 mm` (`> 3 in`)**, verifying that EPA Sec. 5.2 Ch. 1 (`[R6]`) transposed the size threshold.
- Perry's Table 14-16 [R7] gives a second criterion (`0.5 m³/(m²·h)` superficial flux for unglazed chemical stoneware scaled by `(200/a_p)^0.5`), differing by `28–44×` from Morris & Jackson (`0.51` net / `0.90 m³/(m²·h)` total vs `14.6–23 m³/(m²·h)`). Both criteria should be cited side by side.

#### F39 — Flooding-curve polynomial source located

- The exact cubic $\ln Y = -3.7121 - 1.0371\ln X - 0.1501(\ln X)^2 - 0.007544(\ln X)^3$ at `packedbed.go:72-76` is the published **Leva GPDC flooding correlation polynomial** in **Turton et al., *Analysis, Synthesis, and Design of Chemical Processes*** [R50]. Against EPA Eq. 1.19 [R6], flooding velocity agrees within `0.2%` at `X = 0.099` and is `+10.4%` higher at `X = 0.01`.

#### F40 — Minor constant and citation corrections

- Gas-phase `H₂O` Shomate range is entered as `298–1700 K` (`shomate.go:125`) vs NIST `500–1700 K` [R1] (`+0.00053 kJ/mol` at `298.15 K`, `0.00%` `Cp` error).
- Cunningham constants (`1.257, 0.4, 1.1`) at `venturi.go:26` are **Davies (1945)**, not Allen–Raabe (`1.142, 0.558, 0.999`) [R5].
- Wood LHV `16.0 MJ/kg` at `15%` moisture (`scrubber.go:29`) corresponds to `19.25 MJ/kg` dry resinous kiln wood (vs `15.55 MJ/kg` from `18.73 MJ/kg` mean dry hardwood [R46]).
- Verhoff–Banchero water coefficient is `0.02943` (`packedbed.go:319` has `0.0294`) [R9].
- Back-calculation tracking-time rule `T_t` cited to Åström & Murray (`types.go:635`) is in Åström (2002) Ch. 6 [R47] (Åström & Murray give the general multiple rule [R20]).

---

## Removed and corrected claims

| Earlier-draft claim | Adjudicated outcome |
|---|---|
| "Hesketh gives 13.2 inWC" (`F26`) | **Wrong** (in² vs ft² unit error; actual is `6.8 inWC` per [R34]). |
| "About 0.5 m more packing closes it" (`F22`) | **Wrong** (`+0.34–0.45 m` central, `+0.76–0.89 m` at `+30%`). |
| "The fan is conservatively sized" (`F26`) | **Removed** (tabulated Calvert [R4] `23.8 inWC` exceeds coded `18.88 inWC`). |
| "A fixed 2.5 GPM header gives 0.52× on a fast-fire design" (`F17`) | **Refuted** (`packet.go` generates `6.68 GPM`). |
| "Steady command delivers 0.99× evaporation on every preset" (`F17` v2) | **Refuted on 3 presets** (`0.898×` on `electric_raku_6`, `0.968×` on `bourry_wood_20` / `portable_wood_6` due to `186 °F` setpoint clamp). |
| "`F15` fix reached only `daemon.json`" (`F18` v2) | **Corrected** (`configs/kilnscrub.example.json` and `ControlTab.tsx` KPI were also updated). |
| "`StandardAirStaticPressure` has a dead `max(0.5, ...)` clamp" (`F27` v2) | **Refuted** (`blower.go:45,162` is reachable on valid inputs and hides a total-vacuum `0 Pa` return bug). |
| "150 g/L is SG 1.098" (`F32` v2) | **Corrected** (`1.098 g/cm³` is $\rho_{20}$; hydrometer $SG_{20/20} = 1.100$, $SG_{60/60} = 1.101$). |
| "Morris & Jackson transposition is not confirmed" (`F38` v2) | **Resolved** (confirmed in *Coulson & Richardson* Vol. 6 Ch. 11 [R49]). |
| "The flooding-curve fit has no located source" (`F39` v2) | **Resolved** (located verbatim in Turton et al. [R50]). |
| "No diffusivity for 56%-steam flue gas found" (`F22` v2) | **Resolved** (`0.233 cm²/s` computed via Brokaw polar Stockmayer + Blanc [R51]). |
| "The stoking-spike test would pass with the valve pinned" (`F20` v1) | **Refuted** (fails pinned mutants). |
| "With a 5 s valve it is no better than a fixed valve" (`F21` v1) | **Refuted** (`×2.33` vs `×2.16`). |
| NaCl growth factors of 3 to 5 (`F23`, `F24` v1) | **Removed** (bounded to published `2.26–2.29` at 90% RH [R29]). |
| "The 2- and 3-inch PP manifold options flood" (`F29` v1) | **Replaced** by the verified `125–153%` flooding bug on `4"` `parallel_manifold` + `diy_ceramic_rings`. |


---

# Remediation Plan

## Resolved Owner Decisions (`D1`–`D7`)

1. **`D1` (`WP1` — Stage 1 Quench Spray Architecture):** Model **all three** Stage 1 spray hardware architectures explicitly (`QuenchSprayMode`):
   - `primary_plus_trim` *(default on `rpi_modbus`)*: unvalved primary nozzle(s) at constant `>= 60 PSI` (`PrimaryUnvalvedGPM = max(0.30, 1.35 × evap)`) + spring-return fail-OPEN `4–20 mA` valved trim branch (`TrimMaxGPM = max(0.25, 1.15 × evap)`, total `HeaderCapacityGPM >= 0.55 GPM` / `2.50×` evap). Preserves fine primary atomization across turndown and guarantees `FloorSprayGPM > SoftwareTripGPM > EvaporatedWaterGPM` on all kiln sizes (including `electric_raku_6`).
   - `fully_modulated`: single spring-return fail-OPEN `4–20 mA` valved `2.50×` header (`HeaderCapacityGPM = max(0.55, 2.50 × evap)`) with `MinOutput >= 0.55` (`>= 1.375×` evap) so hydraulic nozzle pressure drop never collapses below `~18 PSI`.
   - `fixed_open_loop` *(default on `electromechanical_only` and `local_ceramic_masonry`)*: constant unvalved `2.00×` header (`max(0.35, 2.00 × evap)`).
2. **`D2` (`WP1` — Quench Control Law):** Keep `P+I` high-temperature override (`Kd = 0` by default to eliminate derivative kick/noise on `15–60 s` electric valve actuators) above `QuenchSetpoint = T_sat + 4 °F` (removing the `186 °F` clamp), plus tick-1 feedforward flow-margin action on `(WaterFlow, QuenchInletTemp)`, backed by `15–60 s` actuator surge tests that fail `P`-only mutants.
3. **`D3` (`WP2` — Loss-of-Draft & Damper Transit Policy):** Loss-of-draft (`filteredDraft >= 0 Pa` with `BlowerVFD >= 0.99`) raises **`StateWarning` (`LOSS_OF_DRAFT` alarm) while keeping `BlowerVFD = 1.0` and quench active** after `15 s` (`60 s` during `StokeHold`) — never stopping the ID fan on a live wood kiln. Optional bypass-damper blade feedback (`Belimo NFB24-SR-S`) uses `30 s` open / `180 s` close transit grace timers.
4. **`D4` (`WP3` — Stage 3 Absorber & Flooding Basis):** Model selectable `AbsorberHTUBasis` (`onda_central` default at `84.4 °C` hot sump with polar Brokaw + Blanc steam-mixture diffusivity `0.233 cm²/s` [R51], `onda_plus30` conservative `+30%` bound, and optional `CreditUpstreamHClPreScrub` for Stage 1–2 alkaline absorption) and selectable `FloodingCorrelation` (`turton_leva` default [R50] vs `epa_eq_1_19` [R6]), printing both central and `+30%` HCl bands.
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
| 3d | Support selectable `FloodingCorrelation` (`turton_leva` default citing Turton et al. [R50], and `epa_eq_1_19` [R6]), and clarify the `1.70` nominal irrigated pressure-drop comment at `packedbed.go:28`. | `packedbed.go`, `pkg/model/types.go` | `D4`, `F39`, [R6], [R50]. |
| 3e | Cite *Coulson & Richardson* Vol. 6 Ch. 11 [R49] confirming Morris & Jackson (`0.85 ft²/hr` `< 3 in`) vs EPA's transposition [R6], and report Perry's Table 14-16 unglazed-stoneware superficial criterion (`0.5 m³/(m²·h) · √(200/a_p)`) [R7] beside it. | `pkg/studio/frugal.go`, `docs/SCIENCE_REVIEW_PLAN.md` | `F38`, [R6], [R7], [R49]. |

### Tests

| Test | Setup | Assertion |
|---|---|---|
| `TestOndaWettedAreaAndHTUReference` | `84.37 °C` reference loadings, 1" PP Pall rings | `a_w/a_t = 0.432 ± 0.005`; `HTU_G = 0.302 ± 0.005 m` (EPA air `D_G`) and `0.325 ± 0.006 m` (Brokaw polar steam `D_G`). |
| `TestEPAAcidGasWorkedExample` | Direct flooding/diameter kernel on EPA Sec. 5.2 Ch. 1 worked HCl inputs (`22,288 acfm`, `100 °F`, `2"` ceramic Raschig `F_p = 65 ft⁻¹`, `X = 0.01`, `60%` flood) | `Ordinate = 0.206 ± 0.002`, `D = 8.74 ± 0.05 ft`, `N_tu = 4.61`. |
| `TestFloodingCurvesTurtonLevaAndEPA` | `X` from `0.01` to `5.0` | Both selectable curves match their published equations. |
| `TestColumnToPackingRatioWarning` & `TestHClOutletPrintsBand` | `wood_salt_24` CLI, guide, urban, plan | `D/d_p < 15` warning emitted; central and `+30%` HCl band printed everywhere. |

---

## WP4 — Stage 2 Atomization Modes, Finite-Throat Penetration & Off-Grid PM (closes `F23`, `F24`, `F26`, `F37`)

### Changes

| # | Change | Where | Basis |
|---|---|---|---|
| 4a | Add configurable aerosol PSD inputs (`NaCl`, `WoodSmoke` median diameter, `σ_g`, density, and MOUDI aerodynamic-to-physical conversion for Kleeman 1999 [R44]), printing capture ranges across dry `0.30–0.55 µm` to `2.3×` RH-90% growth [R29]. | `pkg/model/types.go`, `pkg/scrubber/venturi.go`, `cmd/kilnscrub/main.go`, `guide.go` | `F23`, `F37`, [R27]–[R29], [R44]. |
| 4b | Implement Calvert packed-bed impaction (`[R30]`, `[R31]`) + sub-`0.20 µm` Brownian diffusion on passive/hybrid `natural_chimney` stoneware beds (`frugal.go`), while keeping steam-condensation, `60 psig` supersonic Hydro-Sonic, and `sump_pool_no_pump` sieve-tray figures explicitly labelled as assumed targets. | `pkg/studio/frugal.go` | `F24`, [R30], [R31]. |
| 4c | Implement smooth Yung, Calvert & Barbarika (1977) `[R4]` finite-throat penetration (Eq. 5-44 / 5-45, with hydrophobic wettability scaling for `f = 0.25` soot and zero discontinuity at `L = 2`), preserving `CalvertPenetration`/`CalvertCutDiameter` for oracle backwards-compatibility. | `pkg/scrubber/venturi.go` | `F26`, [R4]. |
| 4d | Model `VenturiAtomizationMode` (`fine_hydraulic_fog` `50 µm` with `>= 80 PSI` fine-spray BOM, `passive_throat_shear` at `84.4 °C` hot-sump Nukiyama–Tanasawa `90.9 µm`, `twin_fluid_air` `80 µm`), and fix `selectSprayNozzle` (`cots.go:493`) to size Stage 2's 2 nozzles on Stage 2's `LiquidFlowGPM`. | `pkg/model/types.go`, `venturi.go`, `presets.go`, `cots.go`, `cad/bom.go`, `guide.go` | `D5`, `F26`, [R4]. |
| 4e | Cite `venturiDiffuserLossK = 0.25` (`venturi.go:21,361`) to Boll (1973), Leith et al. (1985), and Idelchik Diagram 5-2 (`K = 0.15–0.25` throat velocity heads; never remove, so `L/G = 0` retains physical dry loss). | `pkg/scrubber/venturi.go` | `F26`, [R52], [R53]. |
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

## References

| # | Source | Access |
|---|---|---|
| R1 | NIST Chemistry WebBook, gas-phase thermochemistry (Shomate) for N₂, CO₂, H₂O, O₂, HCl, SO₂ (`C7727379`, `C124389`, `C7732185`, `C7782447`, `C7647010`, `C7446095`) | Full text |
| R2 | IAPWS, *Revised Supplementary Release on Saturation Properties of Ordinary Water Substance*, SR1-86 (1992) | Full text |
| R3 | NIST Chemistry WebBook, saturation properties of water at 298.15 K (`C7732185`) | Full text |
| R4 | Yung, Calvert & Barbarika (1977), *Venturi Scrubber Performance Model*, EPA-600/2-77-172 | Full text (scan) |
| R5 | Davies (1945), *Proc. Phys. Soc.* 57:259; Kim et al. (2005), *J. Res. NIST* 110:31 | Abstract; full text |
| R6 | U.S. EPA, *Air Pollution Control Cost Manual*, Sec. 5.2 Ch. 1, "Wet Scrubbers for Acid Gas" (EPA/452/B-02-001) | Full text |
| R7 | *Perry's Chemical Engineers' Handbook*, 8th ed., Section 14 (Tables 14-13, 14-16; pp. 14-69 to 14-72) | Secondary reproduction |
| R8 | Ergun (1952), *Chem. Eng. Prog.* 48(2):89–94 | Secondary |
| R9 | Verhoff & Banchero (1974), *Chem. Eng. Prog.* 70(8):71–72; Przybyła (2025), *Arch. Thermodyn.* | Full text (secondary) |
| R10 | Aerovent / Twin City Fan, *Temperature & Altitude Effects on Fans*, FE-1600 | Full text |
| R11 | NIST Chemistry WebBook, methane (`C74828`) | Full text |
| R12 | Spears Manufacturing, CPVC Schedule 80 pipe brochure 80C-2-0620 (ASTM F441) | Full text |
| R13 | Emerson, *Control Valve Handbook*, 6th ed. (2023), §5.4 | Full text |
| R14 | U.S. EPA (1981), *Engineering Handbook for Hazardous Waste Incineration*, SW-889, §4.4.5, pp. 4-48, 4-70 | Full text |
| R15 | NFPA 86 clause 8.2.9, reproduced in NFPA committee report `86_A2022_OVE_AAA_FD_PIResponses.pdf` | Committee report |
| R16 | IS/IEC 61511-1:2003, clauses 11.2.4, 11.2.7, 12.4.2.4, 15.2.4 | Full text (2003 ed.) |
| R17 | UK HSE, COMAH Technical Measures, "Control systems" | Full text |
| R18 | IS/IEC 61511-2:2003, p. 34 and clause 11.2.7 | Full text (2003 ed.) |
| R19 | NI, "Application Development with Modbus" | Full text |
| R20 | Åström & Murray, *Feedback Systems*, 2nd ed. v3.1.5, §1.2 and pp. 11-16 to 11-18 | Full text |
| R21 | Seborg et al., *Process Dynamics and Control*, Ch. 15 & Ch. 16 | Full text (slides) |
| R22 | U.S. EPA APTI Course 415 Student Manual, pp. 5-48 to 5-49 | Full text |
| R23 | Onda, Takeuchi & Okumoto (1968), *J. Chem. Eng. Japan* 1(1):56–62 | Full text |
| R24 | Flagiello et al. (2021), *ChemEngineering* 5:43, Table 1 | Full text |
| R25 | Staudinger (1986), MS thesis, Virginia Tech, p. 181 | Full text |
| R26 | Tang, Cox & Kalberer (2014), *Atmos. Chem. Phys.* 14:9233–9247 | Full text |
| R27 | Zeuthen (2007), PhD thesis, Technical University of Denmark | Full text |
| R28 | Greenspan (1977), *J. Res. NBS* 81A:89, Table 2 | Full text |
| R29 | Zieger et al. (2017), *Nature Communications* 8:15883 | Full text |
| R30 | Calvert, Yung & Leung (1975), *Entrainment Separators for Scrubbers*, EPA-650/2-74-119-b, pp. 84–86 | Full text (scan) |
| R31 | Yung et al. (1979), EPA-600/7-79-020, pp. 65–66 | Full text (scan) |
| R32 | Hanna (1976), in Hanna & Hosker, NOAA ATDL 76/11, Appendix A | Full text |
| R33 | Hanna, Briggs & Hosker (1982), *Handbook on Atmospheric Diffusion*, DOE/TIC-11223, §11-2, Eq. 11.7–11.8 | Full text |
| R34 | U.S. EPA, *Air Pollution Control Cost Manual*, Sec. 6 Ch. 2, "Wet Scrubbers for Particulate Matter" | Full text |
| R35 | Sanger (1968), NASA TN D-4445, Appendix B | Full text |
| R36 | Raschig GmbH, Pall-Ring bulletin 350 and Ceramic Packings bulletin 1001 | Full text |
| R37 | U.S. EPA, *Air Pollution Control Cost Manual*, Sec. 5 Ch. 1 (2021 ed.), Table B-1 | Full text |
| R38 | U.S. DoD, UFC 3-450-01, *Noise and Vibration Control* (2022), Eq. B-5 and Table B-13 | Full text |
| R39 | CRC *Handbook of Chemistry and Physics*, 86th ed., aqueous NaCl density at 20 °C | Secondary |
| R40 | Stengel, in *The Salt Glaze Surface* (2010) | Full text |
| R41 | U.S. EPA AP-42, §1.6 (Table 1.6-1), §1.9, §1.10 | Full text |
| R42 | Troy, "Sources of Sodium as Vapor Glaze", *Studio Potter* | Full text |
| R43 | Ward Burner Systems, "BTU Requirements" (Cone 10 hardbrick, softbrick, fiber firing rates) | Full text |
| R44 | Kleeman, Schauer & Cass (1999), *Environ. Sci. Technol.* 33(20):3516–3523 | Abstract & MOUDI metadata |
| R45 | Fermeglia, packed-column design lecture slides, University of Trieste, slide 16 | Full text |
| R46 | VTT Technology 272 (2016), Table 4.3 and Eq. 2.5 | Full text |
| R47 | Åström (2002), *Control System Design* lecture notes, Ch. 6, pp. 229–231 | Full text |
| R48 | ABB, AC500-S safety user manual V1.3.2, "Restart behavior" | Full text |
| R49 | Sinnott, *Coulson & Richardson's Chemical Engineering*, Vol. 6 (*Chemical Engineering Design*), Ch. 11 (Packed Columns: Morris & Jackson 1953 MWR table) | Secondary textbook |
| R50 | Turton, Bailie, Whiting, Shaeiwitz & Bhattacharyya, *Analysis, Synthesis, and Design of Chemical Processes*, Leva GPDC flooding polynomial; Haque & Palanki (2025), *Processes* 13(2):424 | Full text / peer-reviewed reproduction |
| R51 | Brokaw (1969), "Predicting Transport Properties of Dilute Gases", *Ind. Eng. Chem. Process Des. Dev.* 8(2):240–253; Poling, Prausnitz & O'Connell (2001), *The Properties of Gases and Liquids*, 5th ed., Ch. 11 | Textbook & primary equations |
| R52 | Boll (1973), "Particle Collection and Pressure Drop in Venturi Scrubbers", *Ind. Eng. Chem. Fundam.* 12(1):40–50; Leith, Martin & Cooper (1985) | Secondary / peer-reviewed |
| R53 | Idelchik, *Handbook of Hydraulic Resistance*, Diagram 5-2 (conical diffuser recovery) | Engineering reference |
| R54 | Keenan, Neumann & Lustwerk (1950), "An Investigation of Ejector Design by Analysis and Experiment", *J. Appl. Mech.* 17:299–309; *Perry's* §10 | Engineering reference |

---

## Implementation & Verification Summary (`WP1`–`WP7` Closed)

All findings `F17`–`F40` and locked owner decisions `D1`–`D7` have been executed and verified across Go, TypeScript/Next.js (`web/`), and `testdata/oracle_fixtures.json` (`<= 1e-6` oracle parity):

- **`WP1` (`D1`, `D2`):** `QuenchSprayMode` (`primary_plus_trim`, `fully_modulated`, `fixed_open_loop`), strict `Floor > HWSwitchReset > HWSwitch > SWTrip >= 1.15× evap` hierarchy, kiln-aware `SimHAL`, and `P+I` high-temp override + tick-1 flow-margin feedforward.
- **`WP2` (`D3`):** Bounded `SafetyLimits.Validate()`, atomic `write-fsync-rename` latch file (`--latch-file` / `--reset`, corrupt fail-safe), Modbus heartbeat freeze check, `30 s` open / `180 s` close damper proof-switch grace timers, alarm-only `LOSS_OF_DRAFT` (`BlowerVFD` kept at `1.0`), and `200 °F` Sch 80 CPVC retained on `eductor_dry_fan` + `parallel_manifold`.
- **`WP3` (`D4`):** Hot-sump (`84.4 °C`) Onda (1968) absorber (`HTU_central = 0.325 m`, `1.50 m` bed, `16.0–45.9 ppm` HCl band, Brokaw–Blanc `D_HCl = 0.233 cm²/s`, Kister `>= 1.0 cP` GPDC safeguard), selectable `AbsorberHTUBasis` & `FloodingCorrelation`, `D/d_p < 15` warning, and *Coulson & Richardson* Vol. 6 Ch. 11 wetting citation.
- **`WP4` (`D5`):** `VenturiAtomizationMode` (`fine_hydraulic_fog` `50 µm`, `84.4 °C` `passive_throat_shear` `90.8 µm`, `twin_fluid_air` `80 µm`), smooth Yung, Calvert & Barbarika (1977 Eq. 14) finite-throat penetration (`70.9%` NaCl on `wood_salt_24`), aerodynamic-to-physical MOUDI conversion, Stage 2 `3/8" NPT` nozzle sizing, and physical off-grid packed-bed PM impaction + diffusion.
- **`WP5` (`D6`):** Moist-enthalpy psychrometrics + Hanna–Briggs–Hosker (1982) visible-plume reach, 1D two-diameter coaxial eductor momentum sizing, media-scaled parallel-manifold flooding & blower propagation, full `150 °F` condensing-reclaimer LMTD HX/glycol/dry-cooler/ampacity sizing, zero-blowdown water budget (`SG_20/20 = 1.100`), UFC 3-450-01 octave-band acoustics, and flow-responsive `chimney_top_spray` thermal contact.
- **`WP6` (`D7`):** `KilnConstruction` (`hard_brick` `5400`, `soft_brick` `4100`, `ceramic_fiber` `2930 W/ft³`) shared across `scrubber.go` & `chimney_spray.go`, preset defaults, chlorine partitioning (`f_HCl, f_fume, f_retained`) into Stage 2/3 TDS & `NaHCO₃` warnings, and conditional OSHA `5 ppm` HCl PEL wording.
- **`WP7`:** Blower vacuum guards, symmetric `etaJet` steam-ejector momentum without `0.15` floor, Davies (1945) / NIST `H₂O` / Lucas / IAPWS-95 citations, `0.02943` Verhoff–Banchero constant, and expanded `testdata/oracle_fixtures.json`.

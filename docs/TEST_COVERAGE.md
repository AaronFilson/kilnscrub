# Test Coverage Report (Statement, Line & AST Branch Coverage)

Generated automatically by [`scripts/branch_coverage.go`](../scripts/branch_coverage.go) from `go test -race -covermode=atomic -coverprofile=coverage.out ./...`.

## Executive Summary

| Metric | Covered | Total | Coverage |
| :--- | ---: | ---: | ---: |
| **Statements** (matches `go tool cover -func`) | 15726 | 16716 | **94.1%** |
| **Executable Lines** (token-mapped) | 15443 | 16432 | **94.0%** |
| **AST Control-Flow Branches** (C1 decision) | 4310 | 5274 | **81.7%** |

## Per-Package Coverage Summary

| Package | Statements | Statement % | Exec Lines | Line % | AST Branches | Branch % | Status (≥85% Line / ≥72% Branch CI Gate) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `cmd/kilnscrub` | 876 / 954 | 91.8% | 818 / 896 | 91.3% | 332 / 421 | 78.9% | PASS |
| `internal/control` | 1630 / 1858 | 87.7% | 1545 / 1777 | 86.9% | 621 / 819 | 75.8% | PASS |
| `internal/web` | 540 / 649 | 83.2% | 490 / 599 | 81.8% | 207 / 288 | 71.9% | Below Line & Branch |
| `pkg/cad` | 2416 / 2452 | 98.5% | 1208 / 1244 | 97.1% | 288 / 328 | 87.8% | PASS |
| `pkg/model` | 480 / 517 | 92.8% | 522 / 565 | 92.4% | 248 / 290 | 85.5% | PASS |
| `pkg/scrubber` | 1360 / 1496 | 90.9% | 1253 / 1394 | 89.9% | 351 / 487 | 72.1% | PASS |
| `pkg/studio` | 7849 / 8150 | 96.3% | 9175 / 9483 | 96.8% | 2102 / 2445 | 86.0% | PASS |
| `pkg/thermo` | 575 / 640 | 89.8% | 432 / 474 | 91.1% | 161 / 196 | 82.1% | PASS |
| **TOTAL** | **15726 / 16716** | **94.1%** | **15443 / 16432** | **94.0%** | **4310 / 5274** | **81.7%** | — |

## Per-File Breakdown

| File | Statements | Exec Lines | AST Branches |
| :--- | ---: | ---: | ---: |
| `cmd/kilnscrub/main.go` | 876/954 (91.8%) | 818/896 (91.3%) | 332/421 (78.9%) |
| `internal/control/config.go` | 55/58 (94.8%) | 59/62 (95.2%) | 45/48 (93.8%) |
| `internal/control/controller.go` | 362/383 (94.5%) | 338/359 (94.2%) | 97/120 (80.8%) |
| `internal/control/daemon.go` | 128/137 (93.4%) | 95/104 (91.3%) | 35/44 (79.5%) |
| `internal/control/filter.go` | 47/50 (94.0%) | 41/44 (93.2%) | 10/10 (100.0%) |
| `internal/control/hub.go` | 57/58 (98.3%) | 45/46 (97.8%) | 18/20 (90.0%) |
| `internal/control/interlock.go` | 208/231 (90.0%) | 207/230 (90.0%) | 86/105 (81.9%) |
| `internal/control/latch_chown_unix.go` | 2/11 (18.2%) | 2/11 (18.2%) | 1/8 (12.5%) |
| `internal/control/modbus_hal.go` | 262/304 (86.2%) | 291/334 (87.1%) | 139/178 (78.1%) |
| `internal/control/modbus_rtu.go` | 252/303 (83.2%) | 226/280 (80.7%) | 112/161 (69.6%) |
| `internal/control/serial_other.go` | 0/16 (0.0%) | 0/16 (0.0%) | 0/8 (0.0%) |
| `internal/control/sim_hal.go` | 257/307 (83.7%) | 241/291 (82.8%) | 78/117 (66.7%) |
| `internal/web/server.go` | 278/323 (86.1%) | 246/291 (84.5%) | 90/128 (70.3%) |
| `internal/web/studio.go` | 89/98 (90.8%) | 85/94 (90.4%) | 39/46 (84.8%) |
| `internal/web/telemetry.go` | 173/228 (75.9%) | 159/214 (74.3%) | 78/114 (68.4%) |
| `pkg/cad/bom.go` | 414/423 (97.9%) | 340/349 (97.4%) | 49/60 (81.7%) |
| `pkg/cad/dxf.go` | 614/630 (97.5%) | 347/363 (95.6%) | 76/92 (82.6%) |
| `pkg/cad/exporter.go` | 152/154 (98.7%) | 182/184 (98.9%) | 91/92 (98.9%) |
| `pkg/cad/stl.go` | 1236/1245 (99.3%) | 339/348 (97.4%) | 72/84 (85.7%) |
| `pkg/model/types.go` | 440/475 (92.6%) | 482/523 (92.2%) | 248/290 (85.5%) |
| `pkg/model/units.go` | 40/42 (95.2%) | 40/42 (95.2%) | 0/0 (100.0%) |
| `pkg/scrubber/blower.go` | 166/172 (96.5%) | 141/147 (95.9%) | 35/42 (83.3%) |
| `pkg/scrubber/packedbed.go` | 626/675 (92.7%) | 515/564 (91.3%) | 146/195 (74.9%) |
| `pkg/scrubber/scrubber.go` | 225/260 (86.5%) | 289/326 (88.7%) | 72/108 (66.7%) |
| `pkg/scrubber/venturi.go` | 343/389 (88.2%) | 308/357 (86.3%) | 98/142 (69.0%) |
| `pkg/studio/chimney_spray.go` | 666/688 (96.8%) | 499/522 (95.6%) | 109/124 (87.9%) |
| `pkg/studio/cots.go` | 563/577 (97.6%) | 970/984 (98.6%) | 193/208 (92.8%) |
| `pkg/studio/frugal.go` | 1223/1247 (98.1%) | 1518/1542 (98.4%) | 345/382 (90.3%) |
| `pkg/studio/guide.go` | 763/777 (98.2%) | 637/652 (97.7%) | 209/224 (93.3%) |
| `pkg/studio/options.go` | 1142/1226 (93.1%) | 1203/1287 (93.5%) | 258/345 (74.8%) |
| `pkg/studio/packet.go` | 332/356 (93.3%) | 337/363 (92.8%) | 82/115 (71.3%) |
| `pkg/studio/plan.go` | 1116/1141 (97.8%) | 2128/2153 (98.8%) | 316/347 (91.1%) |
| `pkg/studio/presets.go` | 761/793 (96.0%) | 638/673 (94.8%) | 216/252 (85.7%) |
| `pkg/studio/recirc.go` | 232/243 (95.5%) | 234/245 (95.5%) | 68/79 (86.1%) |
| `pkg/studio/svg.go` | 159/171 (93.0%) | 125/137 (91.2%) | 35/44 (79.5%) |
| `pkg/studio/urban.go` | 892/931 (95.8%) | 886/925 (95.8%) | 271/325 (83.4%) |
| `pkg/thermo/quench.go` | 349/369 (94.6%) | 238/258 (92.2%) | 72/94 (76.6%) |
| `pkg/thermo/shomate.go` | 226/271 (83.4%) | 194/216 (89.8%) | 89/102 (87.3%) |

## Branch Coverage by Construct Type

| Construct Kind | Covered | Total | Coverage |
| :--- | ---: | ---: | ---: |
| `for-body` | 46 | 51 | 90.2% |
| `for-exit` | 46 | 49 | 93.9% |
| `if-else` | 155 | 164 | 94.5% |
| `if-else-if` | 129 | 132 | 97.7% |
| `if-implicit-else` | 1776 | 1987 | 89.4% |
| `if-then` | 1606 | 2283 | 70.3% |
| `range-body` | 86 | 86 | 100.0% |
| `range-exit` | 80 | 86 | 93.0% |
| `select-case` | 10 | 15 | 66.7% |
| `select-default` | 2 | 4 | 50.0% |
| `switch-case` | 282 | 303 | 93.1% |
| `switch-default` | 77 | 95 | 81.1% |
| `switch-implicit-default` | 12 | 16 | 75.0% |
| `type-switch-case` | 2 | 2 | 100.0% |
| `type-switch-implicit-default` | 1 | 1 | 100.0% |

## Highest-Value Uncovered Branches (Prioritized Test Targets)

Packages below the **85% executable line** or **80% AST branch** target are listed first, followed by remaining packages. Within each package, explicit `switch`/`select` arms, `else`/`else if` paths, and loop entry/exit branches are prioritized ahead of defensive error guards.

### `internal/web` (Line 81.8%, Branch 71.9%, 81 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `internal/web/server.go:180` | `select-case` | `(*Server).ListenAndServe` | `case err := <-errCh` |
| `internal/web/server.go:246` | `if-else` | `(*Server).handleIndex` | `else of (strings.HasPrefix(cleanRel, "_next/static/"))` |
| `internal/web/server.go:55` | `if-then` | `NewServer` | `err != nil` |
| `internal/web/server.go:60` | `if-then` | `NewServer` | `err != nil` |
| `internal/web/server.go:134` | `if-then` | `(*Server).SetSSEKeepaliveInterval` | `d <= 0` |
| `internal/web/server.go:146` | `if-then` | `(*Server).getSSEKeepaliveInterval` | `d <= 0` |
| `internal/web/server.go:161` | `if-then` | `(*Server).ListenAndServe` | `err != nil` |
| `internal/web/server.go:181` | `if-then` | `(*Server).ListenAndServe` | `errors.Is(err, http.ErrServerClosed)` |
| `internal/web/server.go:190` | `if-then` | `(*Server).ListenAndServe` | `shutdownErr != nil` |
| `internal/web/server.go:193` | `if-then` | `(*Server).ListenAndServe` | `serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed)` |
| `internal/web/server.go:222` | `if-then` | `(*Server).handleIndex` | `cleanRel == "" \|\| cleanRel == "." \|\| strings.HasPrefix(cleanRel, "..")` |
| `internal/web/server.go:232` | `if-then` | `(*Server).handleIndex` | `err != nil` |

*...and 69 additional uncovered branches in `internal/web` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/scrubber` (Line 89.9%, Branch 72.1%, 136 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/scrubber/packedbed.go:532` | `for-exit` | `SizePackedBed` | `exit/skip (iter < 8)` |
| `pkg/scrubber/packedbed.go:566` | `for-body` | `SizePackedBed` | `step < 200 && (qGas/(math.Pi*colDiam*colDiam/4.0))/vFlood*100.0 > pac...` |
| `pkg/scrubber/venturi.go:353` | `for-body` | `YungCalvertFiniteThroatCutDiameter` | `residual(low) < 0 && low > 1e-12` |
| `pkg/scrubber/venturi.go:356` | `for-body` | `YungCalvertFiniteThroatCutDiameter` | `residual(high) > 0 && high < 1e-2` |
| `pkg/scrubber/blower.go:53` | `if-then` | `StandardAirStaticPressure` | `inletDensityRatio <= 0` |
| `pkg/scrubber/blower.go:163` | `if-then` | `SizeBlower` | `pAmb <= 0` |
| `pkg/scrubber/blower.go:176` | `if-then` | `SizeBlower` | `err != nil` |
| `pkg/scrubber/blower.go:187` | `if-then` | `SizeBlower` | `tAmb <= 200.0` |
| `pkg/scrubber/blower.go:219` | `if-then` | `SizeBlower` | `kSys < 0` |
| `pkg/scrubber/blower.go:240` | `if-then` | `SizeBlower` | `pFanVal < 0` |
| `pkg/scrubber/packedbed.go:121` | `if-then` | `EckertFloodingVelocity` | `vFloodSq <= 0 \|\| math.IsNaN(vFloodSq) \|\| math.IsInf(vFloodSq, 0)` |
| `pkg/scrubber/packedbed.go:143` | `if-then` | `EPAFloodingVelocity` | `gasMassFlowKgS <= 0 \|\| rhoGas <= 0 \|\| rhoLiquid <= 0 \|\| packingFactor...` |

*...and 124 additional uncovered branches in `pkg/scrubber` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `internal/control` (Line 86.9%, Branch 75.8%, 198 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `internal/control/hub.go:90` | `select-default` | `(*TelemetryHub).Publish` | `default` |
| `internal/control/hub.go:94` | `select-default` | `(*TelemetryHub).Publish` | `default` |
| `internal/control/modbus_hal.go:70` | `switch-default` | `(ModbusRegisterSpec).Validate` | `default` |
| `internal/control/modbus_hal.go:214` | `switch-case` | `normalizeModbusParity` | `case ModbusParityOdd, "8O1"` |
| `internal/control/modbus_hal.go:216` | `switch-case` | `normalizeModbusParity` | `case ModbusParityNone2, "8N2"` |
| `internal/control/modbus_hal.go:218` | `switch-default` | `normalizeModbusParity` | `default` |
| `internal/control/modbus_rtu.go:363` | `select-case` | `(*ModbusRTUClient).roundTripOnceLocked` | `case <-ctx.Done()` |
| `internal/control/modbus_rtu.go:366` | `select-case` | `(*ModbusRTUClient).roundTripOnceLocked` | `case <-timer.C` |
| `internal/control/modbus_rtu.go:394` | `select-case` | `(*ModbusRTUClient).roundTripOnceLocked.func@L391` | `case <-ctx.Done()` |
| `internal/control/modbus_rtu.go:396` | `select-case` | `(*ModbusRTUClient).roundTripOnceLocked.func@L391` | `case <-doneCh` |
| `internal/control/modbus_rtu.go:483` | `switch-default` | `(*ModbusRTUClient).roundTripOnceLocked` | `default` |
| `internal/control/sim_hal.go:342` | `switch-case` | `(*SimHAL).InjectFault` | `case "clear_heat_spike"` |

*...and 186 additional uncovered branches in `internal/control` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `cmd/kilnscrub` (Line 91.3%, Branch 78.9%, 89 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `cmd/kilnscrub/main.go:229` | `if-else` | `(sizingFlags).applyExplicit` | `else of (*f.venturiWallFilm == 0)` |
| `cmd/kilnscrub/main.go:823` | `if-else-if` | `applySizingToProject` | `else of (proj.Input.EffectiveSaltRateLbsPerHr() > 0)` |
| `cmd/kilnscrub/main.go:30` | `if-then` | `main` | `err != nil` |
| `cmd/kilnscrub/main.go:213` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["kiln-construction"]` |
| `cmd/kilnscrub/main.go:216` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["heat-load-w-cuft"]` |
| `cmd/kilnscrub/main.go:219` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["quench-spray-mode"]` |
| `cmd/kilnscrub/main.go:222` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["venturi-atomization-mode"]` |
| `cmd/kilnscrub/main.go:225` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["venturi-wall-film"]` |
| `cmd/kilnscrub/main.go:226` | `if-then` | `(sizingFlags).applyExplicit` | `*f.venturiWallFilm == 0` |
| `cmd/kilnscrub/main.go:234` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["absorber-htu-basis"]` |
| `cmd/kilnscrub/main.go:237` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["flooding-correlation"]` |
| `cmd/kilnscrub/main.go:240` | `if-then` | `(sizingFlags).applyExplicit` | `setFlags["credit-upstream-hcl"]` |

*...and 77 additional uncovered branches in `cmd/kilnscrub` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/thermo` (Line 91.1%, Branch 82.1%, 35 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/thermo/shomate.go:518` | `if-else-if` | `LiquidWaterProperties` | `else of (tK < 273.15)` |
| `pkg/thermo/quench.go:154` | `if-then` | `SolveAdiabaticQuenchWithMode` | `err != nil` |
| `pkg/thermo/quench.go:183` | `if-then` | `SolveAdiabaticQuenchWithMode` | `err != nil` |
| `pkg/thermo/quench.go:188` | `if-then` | `SolveAdiabaticQuenchWithMode` | `tLow >= tHigh` |
| `pkg/thermo/quench.go:194` | `if-then` | `SolveAdiabaticQuenchWithMode.func@L192` | `e != nil` |
| `pkg/thermo/quench.go:198` | `if-then` | `SolveAdiabaticQuenchWithMode.func@L192` | `ywSat >= 0.9999` |
| `pkg/thermo/quench.go:212` | `if-then` | `SolveAdiabaticQuenchWithMode.func@L192` | `nSO2 > 0` |
| `pkg/thermo/quench.go:215` | `if-then` | `SolveAdiabaticQuenchWithMode.func@L192` | `e1 != nil \|\| e2 != nil \|\| e3 != nil \|\| e4 != nil \|\| e5 != nil \|\| e6 !...` |
| `pkg/thermo/quench.go:223` | `if-then` | `SolveAdiabaticQuenchWithMode` | `err != nil` |
| `pkg/thermo/quench.go:229` | `if-then` | `SolveAdiabaticQuenchWithMode` | `err != nil` |
| `pkg/thermo/quench.go:248` | `if-then` | `SolveAdiabaticQuenchWithMode` | `err != nil` |
| `pkg/thermo/quench.go:253` | `if-then` | `SolveAdiabaticQuenchWithMode` | `err != nil` |

*...and 23 additional uncovered branches in `pkg/thermo` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/model` (Line 92.4%, Branch 85.5%, 42 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/model/types.go:290` | `switch-default` | `(DesignInput).Validate` | `default` |
| `pkg/model/types.go:299` | `switch-default` | `(DesignInput).Validate` | `default` |
| `pkg/model/types.go:305` | `switch-default` | `(DesignInput).Validate` | `default` |
| `pkg/model/types.go:326` | `switch-default` | `(DesignInput).Validate` | `default` |
| `pkg/model/types.go:332` | `switch-default` | `(DesignInput).Validate` | `default` |
| `pkg/model/types.go:707` | `switch-default` | `ComputeQuenchSpraySpec` | `default` |
| `pkg/model/types.go:246` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.FuelSulfurPct) \|\| d.FuelSulfurPct < 0 \|\| d.FuelSulfurPct ...` |
| `pkg/model/types.go:285` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.FiringDurationHours) \|\| d.FiringDurationHours < 0 \|\| d.Fi...` |
| `pkg/model/types.go:294` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.CustomHeatLoadWattsPerCuFt) \|\| d.CustomHeatLoadWattsPerCu...` |
| `pkg/model/types.go:309` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.VenturiWallFilmFraction) \|\| d.VenturiWallFilmFraction < 0...` |
| `pkg/model/types.go:312` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.NaClDryMedianMicrons) \|\| d.NaClDryMedianMicrons < 0 \|\| d....` |
| `pkg/model/types.go:315` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.NaClGeometricStdDev) \|\| (d.NaClGeometricStdDev != 0 && (d...` |

*...and 30 additional uncovered branches in `pkg/model` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/studio` (Line 96.8%, Branch 86.0%, 343 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/studio/guide.go:117` | `switch-case` | `GenerateBuildGuide` | `case BuildPathLocalCeramic` |
| `pkg/studio/options.go:536` | `switch-case` | `analyzeEductor` | `case model.AbsorberHTUOndaPlus30` |
| `pkg/studio/options.go:538` | `switch-case` | `analyzeEductor` | `case model.AbsorberHTUBilletSchultes` |
| `pkg/studio/options.go:884` | `switch-default` | `analyzeParallelBed` | `default` |
| `pkg/studio/options.go:1175` | `switch-case` | `eductorEntrainmentRatio` | `case dpInWC <= 4.0` |
| `pkg/studio/plan.go:287` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 6.5` |
| `pkg/studio/plan.go:289` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 8.5` |
| `pkg/studio/plan.go:293` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 12.5` |
| `pkg/studio/plan.go:297` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 16.5` |
| `pkg/studio/plan.go:299` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 18.5` |
| `pkg/studio/plan.go:301` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 20.5` |
| `pkg/studio/plan.go:305` | `switch-default` | `ansi150FlangeOD` | `default` |

*...and 331 additional uncovered branches in `pkg/studio` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/cad` (Line 97.1%, Branch 87.8%, 40 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/cad/bom.go:132` | `if-then` | `(*Exporter).GenerateBOM` | `packingVolM3 < 0.001` |
| `pkg/cad/bom.go:138` | `if-then` | `(*Exporter).GenerateBOM` | `strings.Contains(packingLower, "ceramic") \|\| strings.Contains(packing...` |
| `pkg/cad/bom.go:439` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:455` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:471` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:476` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/dxf.go:44` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:47` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:50` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:108` | `if-then` | `(*dxfBuilder).trackPoint` | `!isFinite(x) \|\| !isFinite(y)` |
| `pkg/cad/dxf.go:198` | `if-then` | `(*dxfBuilder).addRolledCylinderWithPorts` | `p.radiusMM <= 0` |
| `pkg/cad/dxf.go:249` | `if-then` | `(*dxfBuilder).addFrustumPattern` | `dev.IsCylinder` |

*...and 28 additional uncovered branches in `pkg/cad` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

## Methodology & Reproducibility

### How Each Metric Is Computed

1. **Statement Coverage (`go tool cover` Exact Match):**
   Parses `coverage.out` blocks (`file:startLine.startCol,endLine.endCol numStmt count`), merges duplicate block ranges using `mode` semantics (`atomic`/`count` sum, `set` max), and computes `sum(numStmt where count > 0) / sum(numStmt)`. The total statement percentage matches `go tool cover -func=coverage.out` identically.

2. **Executable Line Coverage (`go/scanner` Token Mapping):**
   Tokenizes each profiled Go source file with stdlib `go/scanner` (ignoring comments, semicolons, and standalone `{`/`}` braces) and maps every executable token into the exact byte span `[startOffset, endOffset)` of `numStmt > 0` coverage blocks. A source line is counted as an executable line if it contains at least one executable token inside a statement block, and is covered if any covering block on that line executed at least once (`count > 0`).

3. **AST Control-Flow Branch Coverage (Deterministic C1 Decision Coverage):**
   Walks each profiled Go source file's AST (`go/parser` + `go/ast` + `go/token`) and maps Go `cmd/cover` exact basic-block boundaries (matching Go's stdlib `cmd/cover` instrumentation rules) onto real control-flow branches:
   - **`if` statements (`if-then`, `if-else`, `if-else-if`, `if-implicit-else`):** The `then` branch maps to the block starting at `Body.Lbrace`; explicit `else`/`else if` maps to the block starting right after the `else` keyword (`elseOffset + 4`); implicit `else` (no `else` clause) uses the exact atomic/count execution balance `max(0, entryCount - thenCount)`.
   - **`switch` & type-switch statements (`switch-case`, `switch-default`, `switch-implicit-default`, `type-switch-*`):** Each `case`/`default` arm maps to the `cmd/cover` block starting at `clause.Colon + 1` (including empty case arms, which `cmd/cover` emits as `numStmt=0` counter blocks). Switches without an explicit `default:` also track `switch-implicit-default` via `max(0, entryCount - (sum(caseCounts) - fallthroughHits))`.
   - **`select` statements (`select-case`, `select-default`):** Each `case` and optional `default` communication arm maps to its `clause.Colon + 1` block. (`select` without `default` blocks until ready and has no implicit default branch.)
   - **`for` & `range` loops (`for-body`, `for-exit`, `range-body`, `range-exit`):** Body entry maps to `Body.Lbrace`. Conditional `for` loops and `range` loops also track normal loop exit/skip (`for-exit` / `range-exit`) by accounting for post-loop block hits minus `break` statements targeting the loop (or `entryCount - earlyExits` when the loop is the final statement in its block). Unconditional `for { ... }` loops have no header condition to evaluate false and track `for-body` only.
   - **Compound boolean expressions (`&&`, `||`):** Go's native `go test -covermode=atomic` instruments statement basic blocks and does not emit sub-expression short-circuit counters. Compound conditions are therefore measured as a single decision at their enclosing `if`/`for` statement (strict C1 branch coverage) rather than unmeasurable synthetic MC/DC sub-conditions.
   - **Build-constrained files:** Only files compiled for the host target OS/arch appear in `coverage.out` (e.g., `internal/control/serial_other.go` with `//go:build !linux` is excluded on Linux builds).

### Reproducing Locally & CI Thresholds

```bash
# Via Makefile target (wired by repo build tooling):
make coverage-branch

# Or directly with Go:
CGO_ENABLED=1 go test -race -covermode=atomic -coverprofile=coverage.out ./...
go run ./scripts/branch_coverage.go -profile coverage.out -markdown docs/TEST_COVERAGE.md

# Enforce CI minimum thresholds (exits 1 if below threshold):
go run ./scripts/branch_coverage.go -profile coverage.out -min-line 85 -min-branch 72
```

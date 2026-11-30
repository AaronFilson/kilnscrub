# Test Coverage Report (Statement, Line & AST Branch Coverage)

Generated automatically by [`scripts/branch_coverage.go`](../scripts/branch_coverage.go) from `go test -race -covermode=atomic -coverprofile=coverage.out ./...`.

## Executive Summary

| Metric | Covered | Total | Coverage |
| :--- | ---: | ---: | ---: |
| **Statements** (matches `go tool cover -func`) | 7426 | 8015 | **92.7%** |
| **Executable Lines** (token-mapped) | 11942 | 12544 | **95.2%** |
| **AST Control-Flow Branches** (C1 decision) | 3162 | 3716 | **85.1%** |

## Per-Package Coverage Summary

| Package | Statements | Statement % | Exec Lines | Line % | AST Branches | Branch % | Status (≥85% Line / ≥72% Branch CI Gate) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `cmd/kilnscrub` | 498 / 543 | 91.7% | 629 / 674 | 93.3% | 245 / 293 | 83.6% | PASS |
| `internal/control` | 936 / 1087 | 86.1% | 1147 / 1306 | 87.8% | 423 / 548 | 77.2% | PASS |
| `internal/web` | 465 / 539 | 86.3% | 477 / 551 | 86.6% | 199 / 260 | 76.5% | PASS |
| `pkg/cad` | 750 / 777 | 96.5% | 1142 / 1169 | 97.7% | 259 / 288 | 89.9% | PASS |
| `pkg/model` | 169 / 180 | 93.9% | 225 / 236 | 95.3% | 103 / 112 | 92.0% | PASS |
| `pkg/scrubber` | 395 / 478 | 82.6% | 549 / 633 | 86.7% | 146 / 196 | 74.5% | PASS |
| `pkg/studio` | 3879 / 4058 | 95.6% | 7400 / 7583 | 97.6% | 1639 / 1849 | 88.6% | PASS |
| `pkg/thermo` | 334 / 353 | 94.6% | 373 / 392 | 95.2% | 148 / 170 | 87.1% | PASS |
| **TOTAL** | **7426 / 8015** | **92.7%** | **11942 / 12544** | **95.2%** | **3162 / 3716** | **85.1%** | — |

## Per-File Breakdown

| File | Statements | Exec Lines | AST Branches |
| :--- | ---: | ---: | ---: |
| `cmd/kilnscrub/main.go` | 498/543 (91.7%) | 629/674 (93.3%) | 245/293 (83.6%) |
| `internal/control/config.go` | 52/53 (98.1%) | 56/57 (98.2%) | 41/42 (97.6%) |
| `internal/control/controller.go` | 127/145 (87.6%) | 187/210 (89.0%) | 36/50 (72.0%) |
| `internal/control/daemon.go` | 82/89 (92.1%) | 87/94 (92.6%) | 33/40 (82.5%) |
| `internal/control/filter.go` | 37/40 (92.5%) | 41/44 (93.2%) | 10/10 (100.0%) |
| `internal/control/hub.go` | 42/43 (97.7%) | 45/46 (97.8%) | 18/20 (90.0%) |
| `internal/control/interlock.go` | 74/76 (97.4%) | 97/99 (98.0%) | 34/37 (91.9%) |
| `internal/control/modbus_hal.go` | 140/161 (87.0%) | 205/226 (90.7%) | 82/101 (81.2%) |
| `internal/control/modbus_rtu.go` | 197/242 (81.4%) | 206/254 (81.1%) | 102/147 (69.4%) |
| `internal/control/serial_other.go` | 0/13 (0.0%) | 0/13 (0.0%) | 0/6 (0.0%) |
| `internal/control/sim_hal.go` | 185/225 (82.2%) | 223/263 (84.8%) | 67/95 (70.5%) |
| `internal/web/server.go` | 237/282 (84.0%) | 245/290 (84.5%) | 90/128 (70.3%) |
| `internal/web/studio.go` | 85/94 (90.4%) | 85/94 (90.4%) | 39/46 (84.8%) |
| `internal/web/telemetry.go` | 143/163 (87.7%) | 147/167 (88.0%) | 70/86 (81.4%) |
| `pkg/cad/bom.go` | 125/130 (96.2%) | 334/339 (98.5%) | 34/40 (85.0%) |
| `pkg/cad/dxf.go` | 195/206 (94.7%) | 296/307 (96.4%) | 62/72 (86.1%) |
| `pkg/cad/exporter.go` | 131/133 (98.5%) | 173/175 (98.9%) | 91/92 (98.9%) |
| `pkg/cad/stl.go` | 299/308 (97.1%) | 339/348 (97.4%) | 72/84 (85.7%) |
| `pkg/model/types.go` | 129/138 (93.5%) | 185/194 (95.4%) | 103/112 (92.0%) |
| `pkg/model/units.go` | 40/42 (95.2%) | 40/42 (95.2%) | 0/0 (100.0%) |
| `pkg/scrubber/blower.go` | 74/77 (96.1%) | 115/118 (97.5%) | 24/28 (85.7%) |
| `pkg/scrubber/packedbed.go` | 110/139 (79.1%) | 150/179 (83.8%) | 33/48 (68.8%) |
| `pkg/scrubber/scrubber.go` | 73/109 (67.0%) | 108/145 (74.5%) | 34/50 (68.0%) |
| `pkg/scrubber/venturi.go` | 138/153 (90.2%) | 176/191 (92.1%) | 55/70 (78.6%) |
| `pkg/studio/cots.go` | 417/426 (97.9%) | 921/930 (99.0%) | 173/183 (94.5%) |
| `pkg/studio/frugal.go` | 711/731 (97.3%) | 1419/1439 (98.6%) | 305/334 (91.3%) |
| `pkg/studio/guide.go` | 419/430 (97.4%) | 526/538 (97.8%) | 151/160 (94.4%) |
| `pkg/studio/options.go` | 547/595 (91.9%) | 921/969 (95.0%) | 210/263 (79.8%) |
| `pkg/studio/packet.go` | 165/184 (89.7%) | 264/283 (93.3%) | 56/73 (76.7%) |
| `pkg/studio/plan.go` | 710/730 (97.3%) | 1986/2006 (99.0%) | 291/315 (92.4%) |
| `pkg/studio/presets.go` | 314/339 (92.6%) | 504/532 (94.7%) | 191/218 (87.6%) |
| `pkg/studio/recirc.go` | 79/85 (92.9%) | 130/136 (95.6%) | 36/43 (83.7%) |
| `pkg/studio/svg.go` | 88/97 (90.7%) | 121/130 (93.1%) | 33/40 (82.5%) |
| `pkg/studio/urban.go` | 429/441 (97.3%) | 608/620 (98.1%) | 193/220 (87.7%) |
| `pkg/thermo/quench.go` | 152/165 (92.1%) | 179/192 (93.2%) | 59/74 (79.7%) |
| `pkg/thermo/shomate.go` | 182/188 (96.8%) | 194/200 (97.0%) | 89/96 (92.7%) |

## Branch Coverage by Construct Type

| Construct Kind | Covered | Total | Coverage |
| :--- | ---: | ---: | ---: |
| `for-body` | 32 | 34 | 94.1% |
| `for-exit` | 31 | 32 | 96.9% |
| `if-else` | 125 | 131 | 95.4% |
| `if-else-if` | 82 | 82 | 100.0% |
| `if-implicit-else` | 1271 | 1367 | 93.0% |
| `if-then` | 1180 | 1580 | 74.7% |
| `range-body` | 63 | 63 | 100.0% |
| `range-exit` | 58 | 63 | 92.1% |
| `select-case` | 9 | 14 | 64.3% |
| `select-default` | 1 | 3 | 33.3% |
| `switch-case` | 233 | 257 | 90.7% |
| `switch-default` | 65 | 75 | 86.7% |
| `switch-implicit-default` | 9 | 12 | 75.0% |
| `type-switch-case` | 2 | 2 | 100.0% |
| `type-switch-implicit-default` | 1 | 1 | 100.0% |

## Highest-Value Uncovered Branches (Prioritized Test Targets)

Packages below the **85% executable line** or **80% AST branch** target are listed first, followed by remaining packages. Within each package, explicit `switch`/`select` arms, `else`/`else if` paths, and loop entry/exit branches are prioritized ahead of defensive error guards.

### `pkg/scrubber` (Line 86.7%, Branch 74.5%, 50 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/scrubber/scrubber.go:117` | `switch-case` | `computeInletFlueGas` | `case model.FuelCoalSalt, model.FuelCoal` |
| `pkg/scrubber/scrubber.go:126` | `switch-case` | `computeInletFlueGas` | `case model.FuelPeatSalt, model.FuelPeat` |
| `pkg/scrubber/scrubber.go:135` | `switch-case` | `computeInletFlueGas` | `case model.FuelBiomassAgSalt, model.FuelBiomassAg` |
| `pkg/scrubber/packedbed.go:209` | `if-else` | `SizePackedBed` | `else of (invT > 1.5 && invT < 3.5)` |
| `pkg/scrubber/packedbed.go:109` | `for-exit` | `SizePackedBed` | `exit/skip (iter < 8)` |
| `pkg/scrubber/packedbed.go:143` | `for-body` | `SizePackedBed` | `step < 200 && (qGas/(math.Pi*colDiam*colDiam/4.0))/vFlood*100.0 > pac...` |
| `pkg/scrubber/blower.go:128` | `if-then` | `SizeBlower` | `pAmb <= 0` |
| `pkg/scrubber/blower.go:167` | `if-then` | `SizeBlower` | `kSys < 0` |
| `pkg/scrubber/blower.go:188` | `if-then` | `SizeBlower` | `pFanVal < 0` |
| `pkg/scrubber/packedbed.go:81` | `if-then` | `EckertFloodingVelocity` | `vFloodSq <= 0 \|\| math.IsNaN(vFloodSq) \|\| math.IsInf(vFloodSq, 0)` |
| `pkg/scrubber/packedbed.go:112` | `if-then` | `SizePackedBed` | `err != nil` |
| `pkg/scrubber/packedbed.go:139` | `if-then` | `SizePackedBed` | `err != nil` |

*...and 38 additional uncovered branches in `pkg/scrubber` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `internal/web` (Line 86.6%, Branch 76.5%, 61 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `internal/web/server.go:179` | `select-case` | `(*Server).ListenAndServe` | `case err := <-errCh` |
| `internal/web/server.go:245` | `if-else` | `(*Server).handleIndex` | `else of (strings.HasPrefix(cleanRel, "_next/static/"))` |
| `internal/web/server.go:55` | `if-then` | `NewServer` | `err != nil` |
| `internal/web/server.go:60` | `if-then` | `NewServer` | `err != nil` |
| `internal/web/server.go:133` | `if-then` | `(*Server).SetSSEKeepaliveInterval` | `d <= 0` |
| `internal/web/server.go:145` | `if-then` | `(*Server).getSSEKeepaliveInterval` | `d <= 0` |
| `internal/web/server.go:160` | `if-then` | `(*Server).ListenAndServe` | `err != nil` |
| `internal/web/server.go:180` | `if-then` | `(*Server).ListenAndServe` | `errors.Is(err, http.ErrServerClosed)` |
| `internal/web/server.go:189` | `if-then` | `(*Server).ListenAndServe` | `shutdownErr != nil` |
| `internal/web/server.go:192` | `if-then` | `(*Server).ListenAndServe` | `serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed)` |
| `internal/web/server.go:221` | `if-then` | `(*Server).handleIndex` | `cleanRel == "" \|\| cleanRel == "." \|\| strings.HasPrefix(cleanRel, "..")` |
| `internal/web/server.go:231` | `if-then` | `(*Server).handleIndex` | `err != nil` |

*...and 49 additional uncovered branches in `internal/web` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `internal/control` (Line 87.8%, Branch 77.2%, 125 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `internal/control/hub.go:90` | `select-default` | `(*TelemetryHub).Publish` | `default` |
| `internal/control/hub.go:94` | `select-default` | `(*TelemetryHub).Publish` | `default` |
| `internal/control/modbus_rtu.go:325` | `select-case` | `(*ModbusRTUClient).roundTrip` | `case <-ctx.Done()` |
| `internal/control/modbus_rtu.go:328` | `select-case` | `(*ModbusRTUClient).roundTrip` | `case <-timer.C` |
| `internal/control/modbus_rtu.go:353` | `select-case` | `(*ModbusRTUClient).roundTrip.func@L351` | `case <-ctx.Done()` |
| `internal/control/modbus_rtu.go:355` | `select-case` | `(*ModbusRTUClient).roundTrip.func@L351` | `case <-doneCh` |
| `internal/control/modbus_rtu.go:436` | `switch-default` | `(*ModbusRTUClient).roundTrip` | `default` |
| `internal/control/sim_hal.go:316` | `switch-case` | `(*SimHAL).InjectFault` | `case "clear_heat_spike"` |
| `internal/control/sim_hal.go:322` | `switch-case` | `(*SimHAL).InjectFault` | `case "clear_water_loss"` |
| `internal/control/config.go:51` | `if-then` | `ParseDaemonConfig` | `err != io.EOF` |
| `internal/control/controller.go:53` | `if-then` | `NewController` | `err != nil` |
| `internal/control/controller.go:58` | `if-then` | `NewController` | `err != nil` |

*...and 113 additional uncovered branches in `internal/control` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `cmd/kilnscrub` (Line 93.3%, Branch 83.6%, 48 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `cmd/kilnscrub/main.go:29` | `if-then` | `main` | `err != nil` |
| `cmd/kilnscrub/main.go:227` | `if-then` | `runDesign` | `err != nil` |
| `cmd/kilnscrub/main.go:233` | `if-then` | `runDesign` | `err != nil` |
| `cmd/kilnscrub/main.go:352` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:358` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:362` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:366` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:370` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:374` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:378` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:394` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:422` | `if-then` | `runPresets` | `err != nil` |

*...and 36 additional uncovered branches in `cmd/kilnscrub` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/thermo` (Line 95.2%, Branch 87.1%, 22 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/thermo/quench.go:143` | `if-then` | `SolveAdiabaticQuench` | `err != nil` |
| `pkg/thermo/quench.go:172` | `if-then` | `SolveAdiabaticQuench` | `err != nil` |
| `pkg/thermo/quench.go:177` | `if-then` | `SolveAdiabaticQuench` | `tLow >= tHigh` |
| `pkg/thermo/quench.go:183` | `if-then` | `SolveAdiabaticQuench.func@L181` | `e != nil` |
| `pkg/thermo/quench.go:187` | `if-then` | `SolveAdiabaticQuench.func@L181` | `ywSat >= 0.9999` |
| `pkg/thermo/quench.go:201` | `if-then` | `SolveAdiabaticQuench.func@L181` | `nSO2 > 0` |
| `pkg/thermo/quench.go:204` | `if-then` | `SolveAdiabaticQuench.func@L181` | `e1 != nil \|\| e2 != nil \|\| e3 != nil \|\| e4 != nil \|\| e5 != nil \|\| e6 !...` |
| `pkg/thermo/quench.go:212` | `if-then` | `SolveAdiabaticQuench` | `err != nil` |
| `pkg/thermo/quench.go:218` | `if-then` | `SolveAdiabaticQuench` | `err != nil` |
| `pkg/thermo/quench.go:237` | `if-then` | `SolveAdiabaticQuench` | `err != nil` |
| `pkg/thermo/quench.go:242` | `if-then` | `SolveAdiabaticQuench` | `err != nil` |
| `pkg/thermo/quench.go:261` | `if-then` | `SolveAdiabaticQuench` | `towerDiam < minQuenchTowerDiameterM` |

*...and 10 additional uncovered branches in `pkg/thermo` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/studio` (Line 97.6%, Branch 88.6%, 210 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/studio/guide.go:117` | `switch-case` | `GenerateBuildGuide` | `case BuildPathLocalCeramic` |
| `pkg/studio/options.go:841` | `switch-case` | `eductorEntrainmentRatio` | `case dpInWC <= 4.0` |
| `pkg/studio/plan.go:281` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 6.5` |
| `pkg/studio/plan.go:283` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 8.5` |
| `pkg/studio/plan.go:287` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 12.5` |
| `pkg/studio/plan.go:291` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 16.5` |
| `pkg/studio/plan.go:293` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 18.5` |
| `pkg/studio/plan.go:295` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 20.5` |
| `pkg/studio/plan.go:299` | `switch-default` | `ansi150FlangeOD` | `default` |
| `pkg/studio/presets.go:531` | `switch-default` | `(StudioProject).EffectiveLocalDraftMode` | `default` |
| `pkg/studio/presets.go:555` | `switch-default` | `(StudioProject).EffectiveLocalBoilerSource` | `default` |
| `pkg/studio/presets.go:565` | `switch-default` | `(StudioProject).EffectiveLocalPumpMode` | `default` |

*...and 198 additional uncovered branches in `pkg/studio` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/cad` (Line 97.7%, Branch 89.9%, 29 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/cad/bom.go:110` | `if-then` | `(*Exporter).GenerateBOM` | `packingVolM3 < 0.001` |
| `pkg/cad/bom.go:372` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:388` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:404` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:409` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/dxf.go:44` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:47` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:50` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:108` | `if-then` | `(*dxfBuilder).trackPoint` | `!isFinite(x) \|\| !isFinite(y)` |
| `pkg/cad/dxf.go:225` | `if-then` | `(*dxfBuilder).addFrustumPattern` | `dev.IsCylinder` |
| `pkg/cad/dxf.go:303` | `if-then` | `(*dxfBuilder).build` | `!b.hasPts` |
| `pkg/cad/dxf.go:452` | `if-then` | `(*Exporter).ExportDXF` | `err != nil` |

*...and 17 additional uncovered branches in `pkg/cad` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/model` (Line 95.3%, Branch 92.0%, 9 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/model/types.go:28` | `switch-case` | `IsSolidDirtyFuel` | `case FuelCoal, FuelCoalSalt, FuelPeat, FuelPeatSalt, FuelBiomassAg, FuelBi...` |
| `pkg/model/types.go:30` | `switch-default` | `IsSolidDirtyFuel` | `default` |
| `pkg/model/types.go:39` | `switch-case` | `DefaultFuelSulfurPct` | `case FuelCoal, FuelCoalSalt` |
| `pkg/model/types.go:41` | `switch-case` | `DefaultFuelSulfurPct` | `case FuelPeat, FuelPeatSalt` |
| `pkg/model/types.go:43` | `switch-case` | `DefaultFuelSulfurPct` | `case FuelBiomassAg, FuelBiomassAgSalt` |
| `pkg/model/types.go:45` | `switch-default` | `DefaultFuelSulfurPct` | `default` |
| `pkg/model/types.go:149` | `if-then` | `(DesignInput).Validate` | `!isFinite(d.FuelSulfurPct) \|\| d.FuelSulfurPct < 0 \|\| d.FuelSulfurPct ...` |
| `pkg/model/types.go:661` | `if-implicit-else` | `(*ControlConfig).Sync` | `!(c.DraftFilterTimeConst > 0)` |
| `pkg/model/types.go:686` | `if-implicit-else` | `(ControlConfig).Validate` | `!(expectedTau > 0)` |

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

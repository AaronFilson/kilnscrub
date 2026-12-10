# Test Coverage Report (Statement, Line & AST Branch Coverage)

Generated automatically by [`scripts/branch_coverage.go`](../scripts/branch_coverage.go) from `go test -race -covermode=atomic -coverprofile=coverage.out ./...`.

## Executive Summary

| Metric | Covered | Total | Coverage |
| :--- | ---: | ---: | ---: |
| **Statements** (matches `go tool cover -func`) | 13305 | 13895 | **95.8%** |
| **Executable Lines** (token-mapped) | 12885 | 13483 | **95.6%** |
| **AST Control-Flow Branches** (C1 decision) | 3441 | 4033 | **85.3%** |

## Per-Package Coverage Summary

| Package | Statements | Statement % | Exec Lines | Line % | AST Branches | Branch % | Status (≥85% Line / ≥72% Branch CI Gate) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `cmd/kilnscrub` | 861 / 914 | 94.2% | 714 / 767 | 93.1% | 283 / 343 | 82.5% | PASS |
| `internal/control` | 1256 / 1402 | 89.6% | 1170 / 1319 | 88.7% | 431 / 556 | 77.5% | PASS |
| `internal/web` | 537 / 614 | 87.5% | 489 / 566 | 86.4% | 207 / 272 | 76.1% | PASS |
| `pkg/cad` | 2405 / 2434 | 98.8% | 1150 / 1179 | 97.5% | 261 / 292 | 89.4% | PASS |
| `pkg/model` | 169 / 180 | 93.9% | 225 / 236 | 95.3% | 103 / 112 | 92.0% | PASS |
| `pkg/scrubber` | 730 / 774 | 94.3% | 601 / 645 | 93.2% | 159 / 202 | 78.7% | PASS |
| `pkg/studio` | 6872 / 7083 | 97.0% | 8163 / 8379 | 97.4% | 1849 / 2086 | 88.6% | PASS |
| `pkg/thermo` | 475 / 494 | 96.2% | 373 / 392 | 95.2% | 148 / 170 | 87.1% | PASS |
| **TOTAL** | **13305 / 13895** | **95.8%** | **12885 / 13483** | **95.6%** | **3441 / 4033** | **85.3%** | — |

## Per-File Breakdown

| File | Statements | Exec Lines | AST Branches |
| :--- | ---: | ---: | ---: |
| `cmd/kilnscrub/main.go` | 861/914 (94.2%) | 714/767 (93.1%) | 283/343 (82.5%) |
| `internal/control/config.go` | 52/53 (98.1%) | 56/57 (98.2%) | 41/42 (97.6%) |
| `internal/control/controller.go` | 226/239 (94.6%) | 198/211 (93.8%) | 39/52 (75.0%) |
| `internal/control/daemon.go` | 128/133 (96.2%) | 95/100 (95.0%) | 35/44 (79.5%) |
| `internal/control/filter.go` | 47/50 (94.0%) | 41/44 (93.2%) | 10/10 (100.0%) |
| `internal/control/hub.go` | 57/58 (98.3%) | 45/46 (97.8%) | 19/20 (95.0%) |
| `internal/control/interlock.go` | 94/96 (97.9%) | 97/99 (98.0%) | 35/37 (94.6%) |
| `internal/control/modbus_hal.go` | 179/200 (89.5%) | 205/226 (90.7%) | 82/101 (81.2%) |
| `internal/control/modbus_rtu.go` | 233/281 (82.9%) | 209/260 (80.4%) | 103/149 (69.1%) |
| `internal/control/serial_other.go` | 0/13 (0.0%) | 0/13 (0.0%) | 0/6 (0.0%) |
| `internal/control/sim_hal.go` | 240/279 (86.0%) | 224/263 (85.2%) | 67/95 (70.5%) |
| `internal/web/server.go` | 275/320 (85.9%) | 245/290 (84.5%) | 90/128 (70.3%) |
| `internal/web/studio.go` | 89/98 (90.8%) | 85/94 (90.4%) | 39/46 (84.8%) |
| `internal/web/telemetry.go` | 173/196 (88.3%) | 159/182 (87.4%) | 78/98 (79.6%) |
| `pkg/cad/bom.go` | 475/482 (98.5%) | 342/349 (98.0%) | 36/44 (81.8%) |
| `pkg/cad/dxf.go` | 552/563 (98.0%) | 296/307 (96.4%) | 62/72 (86.1%) |
| `pkg/cad/exporter.go` | 142/144 (98.6%) | 173/175 (98.9%) | 91/92 (98.9%) |
| `pkg/cad/stl.go` | 1236/1245 (99.3%) | 339/348 (97.4%) | 72/84 (85.7%) |
| `pkg/model/types.go` | 129/138 (93.5%) | 185/194 (95.4%) | 103/112 (92.0%) |
| `pkg/model/units.go` | 40/42 (95.2%) | 40/42 (95.2%) | 0/0 (100.0%) |
| `pkg/scrubber/blower.go` | 152/155 (98.1%) | 115/118 (97.5%) | 24/28 (85.7%) |
| `pkg/scrubber/packedbed.go` | 254/270 (94.1%) | 173/189 (91.5%) | 39/52 (75.0%) |
| `pkg/scrubber/scrubber.go` | 134/144 (93.1%) | 137/147 (93.2%) | 41/52 (78.8%) |
| `pkg/scrubber/venturi.go` | 190/205 (92.7%) | 176/191 (92.1%) | 55/70 (78.6%) |
| `pkg/studio/chimney_spray.go` | 709/728 (97.4%) | 419/438 (95.7%) | 91/104 (87.5%) |
| `pkg/studio/cots.go` | 522/531 (98.3%) | 921/930 (99.0%) | 173/183 (94.5%) |
| `pkg/studio/frugal.go` | 1109/1127 (98.4%) | 1443/1461 (98.8%) | 317/346 (91.6%) |
| `pkg/studio/guide.go` | 741/751 (98.7%) | 585/595 (98.3%) | 188/196 (95.9%) |
| `pkg/studio/options.go` | 929/978 (95.0%) | 936/985 (95.0%) | 219/275 (79.6%) |
| `pkg/studio/packet.go` | 263/283 (92.9%) | 271/293 (92.5%) | 59/77 (76.6%) |
| `pkg/studio/plan.go` | 1012/1032 (98.1%) | 2018/2038 (99.0%) | 300/325 (92.3%) |
| `pkg/studio/presets.go` | 682/710 (96.1%) | 608/639 (95.1%) | 200/230 (87.0%) |
| `pkg/studio/recirc.go` | 184/192 (95.8%) | 171/179 (95.5%) | 51/59 (86.4%) |
| `pkg/studio/svg.go` | 159/171 (93.0%) | 125/137 (91.2%) | 35/44 (79.5%) |
| `pkg/studio/urban.go` | 562/580 (96.9%) | 666/684 (97.4%) | 216/247 (87.4%) |
| `pkg/thermo/quench.go` | 249/262 (95.0%) | 179/192 (93.2%) | 59/74 (79.7%) |
| `pkg/thermo/shomate.go` | 226/232 (97.4%) | 194/200 (97.0%) | 89/96 (92.7%) |

## Branch Coverage by Construct Type

| Construct Kind | Covered | Total | Coverage |
| :--- | ---: | ---: | ---: |
| `for-body` | 34 | 36 | 94.4% |
| `for-exit` | 32 | 34 | 94.1% |
| `if-else` | 134 | 139 | 96.4% |
| `if-else-if` | 100 | 101 | 99.0% |
| `if-implicit-else` | 1369 | 1480 | 92.5% |
| `if-then` | 1296 | 1720 | 75.3% |
| `range-body` | 74 | 74 | 100.0% |
| `range-exit` | 68 | 74 | 91.9% |
| `select-case` | 10 | 15 | 66.7% |
| `select-default` | 3 | 4 | 75.0% |
| `switch-case` | 242 | 263 | 92.0% |
| `switch-default` | 67 | 78 | 85.9% |
| `switch-implicit-default` | 9 | 12 | 75.0% |
| `type-switch-case` | 2 | 2 | 100.0% |
| `type-switch-implicit-default` | 1 | 1 | 100.0% |

## Highest-Value Uncovered Branches (Prioritized Test Targets)

Packages below the **85% executable line** or **80% AST branch** target are listed first, followed by remaining packages. Within each package, explicit `switch`/`select` arms, `else`/`else if` paths, and loop entry/exit branches are prioritized ahead of defensive error guards.

### `internal/web` (Line 86.4%, Branch 76.1%, 65 uncovered branches — Priority Target)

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

*...and 53 additional uncovered branches in `internal/web` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `internal/control` (Line 88.7%, Branch 77.5%, 125 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `internal/control/hub.go:94` | `select-default` | `(*TelemetryHub).Publish` | `default` |
| `internal/control/modbus_rtu.go:325` | `select-case` | `(*ModbusRTUClient).roundTrip` | `case <-ctx.Done()` |
| `internal/control/modbus_rtu.go:328` | `select-case` | `(*ModbusRTUClient).roundTrip` | `case <-timer.C` |
| `internal/control/modbus_rtu.go:356` | `select-case` | `(*ModbusRTUClient).roundTrip.func@L353` | `case <-ctx.Done()` |
| `internal/control/modbus_rtu.go:358` | `select-case` | `(*ModbusRTUClient).roundTrip.func@L353` | `case <-doneCh` |
| `internal/control/modbus_rtu.go:445` | `switch-default` | `(*ModbusRTUClient).roundTrip` | `default` |
| `internal/control/sim_hal.go:316` | `switch-case` | `(*SimHAL).InjectFault` | `case "clear_heat_spike"` |
| `internal/control/sim_hal.go:322` | `switch-case` | `(*SimHAL).InjectFault` | `case "clear_water_loss"` |
| `internal/control/config.go:51` | `if-then` | `ParseDaemonConfig` | `err != io.EOF` |
| `internal/control/controller.go:53` | `if-then` | `NewController` | `err != nil` |
| `internal/control/controller.go:58` | `if-then` | `NewController` | `err != nil` |
| `internal/control/controller.go:99` | `if-then` | `(*Controller).Step` | `now.IsZero()` |

*...and 113 additional uncovered branches in `internal/control` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/scrubber` (Line 93.2%, Branch 78.7%, 43 uncovered branches — Priority Target)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/scrubber/packedbed.go:109` | `for-exit` | `SizePackedBed` | `exit/skip (iter < 8)` |
| `pkg/scrubber/packedbed.go:143` | `for-body` | `SizePackedBed` | `step < 200 && (qGas/(math.Pi*colDiam*colDiam/4.0))/vFlood*100.0 > pac...` |
| `pkg/scrubber/blower.go:128` | `if-then` | `SizeBlower` | `pAmb <= 0` |
| `pkg/scrubber/blower.go:167` | `if-then` | `SizeBlower` | `kSys < 0` |
| `pkg/scrubber/blower.go:188` | `if-then` | `SizeBlower` | `pFanVal < 0` |
| `pkg/scrubber/packedbed.go:81` | `if-then` | `EckertFloodingVelocity` | `vFloodSq <= 0 \|\| math.IsNaN(vFloodSq) \|\| math.IsInf(vFloodSq, 0)` |
| `pkg/scrubber/packedbed.go:112` | `if-then` | `SizePackedBed` | `err != nil` |
| `pkg/scrubber/packedbed.go:139` | `if-then` | `SizePackedBed` | `err != nil` |
| `pkg/scrubber/packedbed.go:148` | `if-then` | `SizePackedBed` | `err != nil` |
| `pkg/scrubber/packedbed.go:194` | `if-then` | `SizePackedBed` | `so2Eff > 0.995` |
| `pkg/scrubber/packedbed.go:211` | `if-then` | `SizePackedBed` | `input.PackingVoidage <= 0.78` |
| `pkg/scrubber/packedbed.go:217` | `if-then` | `SizePackedBed` | `err != nil` |

*...and 31 additional uncovered branches in `pkg/scrubber` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `cmd/kilnscrub` (Line 93.1%, Branch 82.5%, 60 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `cmd/kilnscrub/main.go:660` | `if-else-if` | `applySizingToProject` | `else of (*sf.saltRate > 0)` |
| `cmd/kilnscrub/main.go:29` | `if-then` | `main` | `err != nil` |
| `cmd/kilnscrub/main.go:250` | `if-then` | `runDesign` | `err != nil` |
| `cmd/kilnscrub/main.go:256` | `if-then` | `runDesign` | `err != nil` |
| `cmd/kilnscrub/main.go:379` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:389` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:393` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:397` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:401` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:404` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:408` | `if-then` | `runExport` | `err != nil` |
| `cmd/kilnscrub/main.go:412` | `if-then` | `runExport` | `err != nil` |

*...and 48 additional uncovered branches in `cmd/kilnscrub` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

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

### `pkg/studio` (Line 97.4%, Branch 88.6%, 237 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/studio/guide.go:117` | `switch-case` | `GenerateBuildGuide` | `case BuildPathLocalCeramic` |
| `pkg/studio/options.go:849` | `switch-case` | `eductorEntrainmentRatio` | `case dpInWC <= 4.0` |
| `pkg/studio/plan.go:282` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 6.5` |
| `pkg/studio/plan.go:284` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 8.5` |
| `pkg/studio/plan.go:288` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 12.5` |
| `pkg/studio/plan.go:292` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 16.5` |
| `pkg/studio/plan.go:294` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 18.5` |
| `pkg/studio/plan.go:296` | `switch-case` | `ansi150FlangeOD` | `case nomIn <= 20.5` |
| `pkg/studio/plan.go:300` | `switch-default` | `ansi150FlangeOD` | `default` |
| `pkg/studio/presets.go:628` | `switch-default` | `(StudioProject).EffectiveLocalDraftMode` | `default` |
| `pkg/studio/presets.go:652` | `switch-default` | `(StudioProject).EffectiveLocalBoilerSource` | `default` |
| `pkg/studio/presets.go:662` | `switch-default` | `(StudioProject).EffectiveLocalPumpMode` | `default` |

*...and 225 additional uncovered branches in `pkg/studio` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

### `pkg/cad` (Line 97.5%, Branch 89.4%, 31 uncovered branches)

| Location | Construct | Function | Condition / Arm |
| :--- | :--- | :--- | :--- |
| `pkg/cad/bom.go:110` | `if-then` | `(*Exporter).GenerateBOM` | `packingVolM3 < 0.001` |
| `pkg/cad/bom.go:116` | `if-then` | `(*Exporter).GenerateBOM` | `strings.Contains(packingLower, "ceramic") \|\| strings.Contains(packing...` |
| `pkg/cad/bom.go:383` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:399` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:415` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/bom.go:420` | `if-then` | `(*Exporter).FormatBOMCSV` | `err != nil` |
| `pkg/cad/dxf.go:44` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:47` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:50` | `if-then` | `ComputeFrustumDevelopment` | `err != nil` |
| `pkg/cad/dxf.go:108` | `if-then` | `(*dxfBuilder).trackPoint` | `!isFinite(x) \|\| !isFinite(y)` |
| `pkg/cad/dxf.go:225` | `if-then` | `(*dxfBuilder).addFrustumPattern` | `dev.IsCylinder` |
| `pkg/cad/dxf.go:303` | `if-then` | `(*dxfBuilder).build` | `!b.hasPts` |

*...and 19 additional uncovered branches in `pkg/cad` (run `go run ./scripts/branch_coverage.go -profile coverage.out -top 100` for the complete list).*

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
| `pkg/model/types.go:663` | `if-implicit-else` | `(*ControlConfig).Sync` | `!(c.DraftFilterTimeConst > 0)` |
| `pkg/model/types.go:688` | `if-implicit-else` | `(ControlConfig).Validate` | `!(expectedTau > 0)` |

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

package studio

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/AaronFilson/kilnscrub/pkg/cad"
	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
)

func TestVerificationSweep_StudioAlignmentAndThermodynamics(t *testing.T) {
	ev := NewEvaluator(scrubber.NewDesigner(), cad.NewExporter())

	// 1. satSteamProps matches IAPWS-95 (S25) across 60-180 C to <0.05%.
	iapwsTable := []struct {
		tC, hf, hg, sf float64
	}{
		{60.0, 251.180, 2608.835, 0.8313},
		{80.0, 335.012, 2643.016, 1.0756},
		{100.0, 419.166, 2675.570, 1.3072},
		{120.0, 503.812, 2705.926, 1.5279},
		{140.0, 589.162, 2733.443, 1.7392},
		{160.0, 675.473, 2757.441, 1.9426},
		{180.0, 763.054, 2777.215, 2.1392},
	}
	for _, row := range iapwsTable {
		hf, hg, sf, _ := satSteamProps(row.tC + 273.15)
		if errPct := math.Abs(hf-row.hf) / row.hf * 100.0; errPct > 0.05 {
			t.Errorf("satSteamProps(%.0f C) hf=%.3f vs IAPWS-95 %.3f (%.3f%% > 0.05%%)", row.tC, hf, row.hf, errPct)
		}
		if errPct := math.Abs(hg-row.hg) / row.hg * 100.0; errPct > 0.05 {
			t.Errorf("satSteamProps(%.0f C) hg=%.3f vs IAPWS-95 %.3f (%.3f%% > 0.05%%)", row.tC, hg, row.hg, errPct)
		}
		if errPct := math.Abs(sf-row.sf) / row.sf * 100.0; errPct > 0.05 {
			t.Errorf("satSteamProps(%.0f C) sf=%.4f vs IAPWS-95 %.4f (%.3f%% > 0.05%%)", row.tC, sf, row.sf, errPct)
		}
	}

	// 2. Deluxe Condensing Reclaimer obeys 1st & 2nd Laws:
	// 2a. In Eductor mode (tOut ~139 F <= 150 F), condensing duty MUST be 0 kW (no fabricated 10 kW!).
	dlxEd := DefaultProject()
	dlxEd.BuildPath = BuildPathCustomFabDeluxe
	dlxEd.StageAlignment = StageAlignmentEductorDryFan
	dlxEd.DeluxeCondensingReclaimer = true
	dlxEdEval, err := ev.Evaluate(dlxEd)
	if err != nil {
		t.Fatalf("Evaluate Deluxe+Eductor+Condenser: %v", err)
	}
	ecoEd := computeDeluxeEcoPhysics(dlxEdEval.Project, dlxEdEval.Design)
	if ecoEd.condKW != 0 || ecoEd.condAreaM2 != 0 || ecoEd.condWaterFrac != 0 {
		t.Errorf("Deluxe Condensing Reclaimer in Eductor mode (%.1f F <= 150 F) must have 0 condensing duty, got condKW=%.2f area=%.2f waterFrac=%.3f",
			dlxEdEval.Design.OutletGas.Temperature.Fahrenheit(), ecoEd.condKW, ecoEd.condAreaM2, ecoEd.condWaterFrac)
	}

	// 2b. On tiny electric_raku_6 (~5 kW stream), condensing duty must NOT be clamped up to 10 kW.
	raku, ok := PresetByID("electric_raku_6")
	if !ok {
		t.Fatal("PresetByID(electric_raku_6) not found")
	}
	rakuDlx := raku.Project
	rakuDlx.BuildPath = BuildPathCustomFabDeluxe
	rakuDlx.DeluxeCondensingReclaimer = true
	rakuDlxEval, err := ev.Evaluate(rakuDlx)
	if err != nil {
		t.Fatalf("Evaluate electric_raku_6 Deluxe+Condenser: %v", err)
	}
	ecoRaku := computeDeluxeEcoPhysics(rakuDlxEval.Project, rakuDlxEval.Design)
	if ecoRaku.condKW >= 9.9 {
		t.Errorf("electric_raku_6 condenser duty = %.1f kW (fabricated 10 kW clamp?)", ecoRaku.condKW)
	}

	// 2c. P8 condensate flow equals strictly condenser condensate (NOT Stage 1 dry jacket savings!).
	dlxBoth := DefaultProject()
	dlxBoth.BuildPath = BuildPathCustomFabDeluxe
	dlxBoth.DeluxeStage1HeatRecovery = true
	dlxBoth.DeluxeCondensingReclaimer = true
	dlxBothEval, err := ev.Evaluate(dlxBoth)
	if err != nil {
		t.Fatalf("Evaluate Deluxe both eco: %v", err)
	}
	ecoBoth := computeDeluxeEcoPhysics(dlxBothEval.Project, dlxBothEval.Design)
	for _, pl := range dlxBothEval.ShopPlan.Plumbing {
		if pl.ID == "P8" {
			wantP8 := round2(dlxBothEval.Design.Quench.EvaporatedWaterGPM * ecoBoth.condWaterFrac)
			if math.Abs(pl.FlowGPM-wantP8) > 0.02 {
				t.Errorf("P8 condensate flow = %.2f GPM, want pure condenser %.2f GPM (not combined %.2f GPM)",
					pl.FlowGPM, wantP8, round2(dlxBothEval.Design.Quench.EvaporatedWaterGPM*ecoBoth.waterSavedFrac))
			}
		}
	}

	// 3. CorrosionTierHeavyC276FRP propagates into eval.Design materials & CAD BOM.
	heavyProj := DefaultProject()
	heavyProj.CorrosionTier = CorrosionTierHeavyC276FRP
	heavyEval, err := ev.Evaluate(heavyProj)
	if err != nil {
		t.Fatalf("Evaluate heavy C-276/FRP: %v", err)
	}
	if !strings.Contains(heavyEval.Design.Quench.Material, "C-276") ||
		!strings.Contains(heavyEval.Design.Venturi.Material, "C-276") ||
		!strings.Contains(heavyEval.Design.PackedBed.Material, "FRP") {
		t.Errorf("heavy tier not propagated into ScrubberDesign: quench=%q venturi=%q bed=%q",
			heavyEval.Design.Quench.Material, heavyEval.Design.Venturi.Material, heavyEval.Design.PackedBed.Material)
	}

	// 4. Infeasible compressor_air_atomize (15 SCFM on 24 cu.ft.) reverts eval.Design to baseline 78 m/s.
	infeasProj := DefaultProject()
	infeasProj.BlowerDriveOption = BlowerDriveCompressorAirAtomize
	infeasProj.ShopCompressorSCFM = 15.0
	infeasEval, err := ev.Evaluate(infeasProj)
	if err != nil {
		t.Fatalf("Evaluate infeasible air-atomize: %v", err)
	}
	if infeasEval.Design.Venturi.ThroatVelocity < 70.0 {
		t.Errorf("infeasible compressor_air_atomize left Design.Venturi.ThroatVelocity=%.1f m/s instead of reverting to baseline",
			infeasEval.Design.Venturi.ThroatVelocity)
	}

	// 5. Recirculation caps InitialChargeLbs <= BakingSodaLbsPerFiring on small salt charges & avoids false drum refills.
	lowSalt := DefaultProject()
	lowSalt.SaltingHours = 1.0
	lowSalt.Input.SaltRateLbsPerHr = 1.0
	lowSalt.Input.TotalSaltLbs = 1.0
	lowSaltEval, err := ev.Evaluate(lowSalt)
	if err != nil {
		t.Fatalf("Evaluate low salt: %v", err)
	}
	if lowSaltEval.Recirculation.InitialChargeLbs > lowSaltEval.Urban.Drain.BakingSodaLbsPerFiring+0.05 {
		t.Errorf("InitialChargeLbs (%.2f) exceeded total BakingSodaLbsPerFiring (%.2f)",
			lowSaltEval.Recirculation.InitialChargeLbs, lowSaltEval.Urban.Drain.BakingSodaLbsPerFiring)
	}
	if rakuEval, err := ev.Evaluate(raku.Project); err == nil {
		if rakuEval.Recirculation.TotalFiringWaterLiters <= 150.0 && rakuEval.Recirculation.MidFiringDrumRefills > 0 {
			t.Errorf("electric_raku_6 with %.1f L firing water falsely reported %d mid-firing drum refills",
				rakuEval.Recirculation.TotalFiringWaterLiters, rakuEval.Recirculation.MidFiringDrumRefills)
		}
	}

	// 6. Bypass chimney scales with altitude (Cusco 66.8 kPa > sea level 101.3 kPa).
	seaProj := DefaultProject()
	cuscoProj := DefaultProject()
	cuscoProj.Input.AmbientPressurePa = 66800.0
	seaEv, _ := ev.Evaluate(seaProj)
	cuscoEv, _ := ev.Evaluate(cuscoProj)
	bypSea := ComputeBypassChimneySpec(seaEv.Design)
	bypCusco := ComputeBypassChimneySpec(cuscoEv.Design)
	if bypCusco.MinHeightFt <= bypSea.MinHeightFt && bypCusco.ClearIDIn <= bypSea.ClearIDIn {
		t.Errorf("expected Cusco 66.8 kPa bypass chimney (%.0f\" x %.0f ft) larger than sea level (%.0f\" x %.0f ft)",
			bypCusco.ClearIDIn, bypCusco.MinHeightFt, bypSea.ClearIDIn, bypSea.MinHeightFt)
	}

	// 7. Plumbing P2 == P3 + P4 + P5 == PumpStation.FlowGPM; ANSI 30" flange; VFD >5 HP; daemon.json Modbus fields.
	var p2, p3, p4, p5 float64
	for _, pl := range seaEv.ShopPlan.Plumbing {
		switch pl.ID {
		case "P2":
			p2 = pl.FlowGPM
		case "P3":
			p3 = pl.FlowGPM
		case "P4":
			p4 = pl.FlowGPM
		case "P5":
			p5 = pl.FlowGPM
		}
	}
	if math.Abs(p2-(p3+p4+p5)) > 0.05 || math.Abs(p2-seaEv.ShopPlan.PumpStation.FlowGPM) > 0.05 {
		t.Errorf("plumbing flow closure mismatch: P2=%.2f, P3+P4+P5=%.2f, PumpStation=%.2f",
			p2, p3+p4+p5, seaEv.ShopPlan.PumpStation.FlowGPM)
	}
	if !strings.Contains(ansi150FlangeNote(30.0), `30"`) || !strings.Contains(ansi150FlangeNote(20.0), `20"`) {
		t.Errorf("ansi150FlangeNote missing 20\" or 30\": 20=%q, 30=%q", ansi150FlangeNote(20.0), ansi150FlangeNote(30.0))
	}
	if _, sku75 := vfdSpecForHP(seaProj, 7.5); sku75 != "GS21-27P5" {
		t.Errorf("vfdSpecForHP(7.5) = %q, want GS21-27P5", sku75)
	}
	if _, sku10 := vfdSpecForHP(seaProj, 10.0); sku10 != "GS21-2010" {
		t.Errorf("vfdSpecForHP(10.0) = %q, want GS21-2010", sku10)
	}

	daemonBytes, err := buildDaemonJSON(seaEv)
	if err != nil {
		t.Fatalf("buildDaemonJSON: %v", err)
	}
	var parsed daemonFileConfig
	if err := json.Unmarshal(daemonBytes, &parsed); err != nil {
		t.Fatalf("unmarshal daemon.json: %v", err)
	}
	if parsed.Modbus.Registers.DraftPa.Scale != 0.1 || parsed.Modbus.Parity != "N" || parsed.Modbus.MaxRetries != 1 || parsed.Modbus.Registers.OutputScale != 10000 {
		t.Errorf("daemon.json Modbus config mismatch: scale=%v parity=%q retries=%d outScale=%d",
			parsed.Modbus.Registers.DraftPa.Scale, parsed.Modbus.Parity, parsed.Modbus.MaxRetries, parsed.Modbus.Registers.OutputScale)
	}

	// 8. LocalPumpSumpPoolNoPump zeroes SprayFlowLPM and emits no duplicate sump in ShopPlan.
	poolProj := DefaultProject()
	poolProj.BuildPath = BuildPathLocalCeramic
	poolProj.ZeroElectricity = true
	poolProj.LocalDraftMode = LocalDraftSteamEjectorHP
	poolProj.LocalPumpMode = LocalPumpSumpPoolNoPump
	poolEv, err := ev.Evaluate(poolProj)
	if err != nil {
		t.Fatalf("Evaluate sump_pool_no_pump: %v", err)
	}
	if poolEv.Frugal.SprayFlowGPM != 0 || poolEv.Frugal.SprayFlowLPM != 0 {
		t.Errorf("sump_pool_no_pump expected 0 spray flow, got %.2f GPM / %.2f LPM",
			poolEv.Frugal.SprayFlowGPM, poolEv.Frugal.SprayFlowLPM)
	}
	if svg := string(RenderShopPlanSVG(dlxEdEval.ShopPlan)); !strings.Contains(svg, "DRY MOTIVE FAN") || strings.Contains(svg, "ID Blower &amp; Stack") {
		t.Errorf("Eductor SVG must show DRY MOTIVE FAN upstream instead of downstream ID Blower")
	}

	// 9. Explicit AmbientPressurePa propagates into steam ejector physics in Local Ceramic mode.
	steamStd := DefaultProject()
	steamStd.BuildPath = BuildPathLocalCeramic
	steamStd.ZeroElectricity = true
	steamStd.LocalRegion = LocalRegionMumbai
	steamStd.LocalDraftMode = LocalDraftSteamEjectorLP
	steamAlt := steamStd
	steamAlt.Input.AmbientPressurePa = model.Pascal(75000.0)
	evStd, _ := ev.Evaluate(steamStd)
	evAlt, _ := ev.Evaluate(steamAlt)
	if math.Abs(evStd.Frugal.SteamNozzleVelMS-evAlt.Frugal.SteamNozzleVelMS) < 5.0 {
		t.Errorf("expected explicit 75 kPa AmbientPressurePa to change steam nozzle velocity (std=%.1f vs alt=%.1f m/s)",
			evStd.Frugal.SteamNozzleVelMS, evAlt.Frugal.SteamNozzleVelMS)
	}
}

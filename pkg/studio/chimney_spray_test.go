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

func TestSpecialCasesRegistryAndLookup(t *testing.T) {
	cases := SpecialCases()
	if len(cases) != 1 {
		t.Fatalf("expected 1 special case, got %d", len(cases))
	}
	sc := cases[0]
	if sc.ID != InformativeCaseChimneyTopSpray {
		t.Fatalf("SpecialCases()[0].ID = %q, want %q", sc.ID, InformativeCaseChimneyTopSpray)
	}
	if sc.SeedProject.InformativeCase != InformativeCaseChimneyTopSpray {
		t.Fatalf("SeedProject.InformativeCase = %q, want %q", sc.SeedProject.InformativeCase, InformativeCaseChimneyTopSpray)
	}

	got, ok := SpecialCaseByID("  CHIMNEY_TOP_SPRAY ")
	if !ok || got.ID != InformativeCaseChimneyTopSpray {
		t.Fatalf("SpecialCaseByID case-insensitive lookup failed: ok=%v id=%q", ok, got.ID)
	}
	if _, ok := SpecialCaseByID("unknown_special_case"); ok {
		t.Fatalf("expected false for unknown special case ID")
	}
}

func TestEvaluateChimneyTopSprayPhysicsAndGuideIntegration(t *testing.T) {
	eval := NewEvaluator(scrubber.NewDesigner(), cad.NewExporter())
	bannedPhrases := []string{
		"Hobby " + "316L",
		"4-" + "lb",
		"gro" + "cery",
		"Switching from Salt " + "(NaCl) to Soda",
	}

	// 1. Default evaluation without informative_case leaves ChimneySprayCaseStudy omitted/nil on StudioEvaluation,
	// while direct EvaluateChimneyTopSpray returns Enabled=false.
	bourryPreset, ok := PresetByID("bourry_wood_20")
	if !ok {
		t.Fatalf("missing bourry_wood_20 preset")
	}
	baseRes, err := eval.Evaluate(bourryPreset.Project)
	if err != nil {
		t.Fatalf("Evaluate(bourry_wood_20): %v", err)
	}
	if baseRes.ChimneySprayCaseStudy == nil || baseRes.ChimneySprayCaseStudy.Enabled {
		t.Fatalf("expected disabled ChimneySprayCaseStudy when InformativeCase is empty, got %+v", baseRes.ChimneySprayCaseStudy)
	}
	if strings.Contains(baseRes.BuildGuideMD, "Special-Case Informative Audit") {
		t.Errorf("unexpected informative audit section in default bourry_wood_20 build guide")
	}
	disabledDirect := EvaluateChimneyTopSpray(bourryPreset.Project, baseRes.Design, baseRes.Frugal)
	if disabledDirect.Enabled {
		t.Errorf("expected Enabled=false when InformativeCase is empty")
	}

	// 2. Enable chimney_top_spray on the 20 cu.ft. 14-hr Bourry-Box kiln (steam-jet local ceramic path).
	sc, ok := SpecialCaseByID(InformativeCaseChimneyTopSpray)
	if !ok {
		t.Fatalf("SpecialCaseByID(%q) not found", InformativeCaseChimneyTopSpray)
	}
	res, err := eval.Evaluate(sc.SeedProject)
	if err != nil {
		t.Fatalf("Evaluate(chimney_top_spray seed): %v", err)
	}
	cs := res.ChimneySprayCaseStudy
	if cs == nil || !cs.Enabled {
		t.Fatalf("expected enabled ChimneySprayCaseStudy on evaluation")
	}
	if cs.RecommendedPresetID != "bourry_wood_20" {
		t.Errorf("RecommendedPresetID = %q, want bourry_wood_20", cs.RecommendedPresetID)
	}
	if !strings.Contains(cs.EngineeredCutOrModeLabel, "Kusakabe") || !strings.Contains(cs.EngineeredCutOrModeLabel, "Stoneware Bed") {
		t.Errorf("expected off-grid Kusakabe + Stoneware Bed mode label, got %q", cs.EngineeredCutOrModeLabel)
	}
	if res.Frugal == nil || res.Frugal.AlkaliKgPerFiring <= 0.3 {
		t.Errorf("expected bourry_wood_20 to dose >0.3 kg wood ash for pyroligneous organic acids, got %+v", res.Frugal)
	}

	// Verify self-consistent partial-quench (~1100 F bulk box viscosity) aerosol & Beer-Lambert bounds:
	// - d50 ~ 6-8 um (>> 0.30 um wood-smoke soot peak)
	// - < 0.25% capture at 0.30 um and < 1.0% integrated sub-micron wood-smoke PM2.5
	// - > 55% capture at 10 um coarse char (>90% at >=18 um) -> optical depth tau >> 5 (pitch-black 200 L tub)
	if cs.CutDiameterD50Um < 4.5 || cs.CutDiameterD50Um > 9.5 {
		t.Errorf("CutDiameterD50Um = %.2f um, expected in [4.5, 9.5] um under hot partial-quench viscosity", cs.CutDiameterD50Um)
	}
	if cs.SmokeSoot03UmCapturePct <= 0 || cs.SmokeSoot03UmCapturePct > 0.25 {
		t.Errorf("SmokeSoot03UmCapturePct = %.2f%%, expected in (0, 0.25]", cs.SmokeSoot03UmCapturePct)
	}
	if cs.OverallWoodSmokePM25Pct <= 0 || cs.OverallWoodSmokePM25Pct > 1.0 {
		t.Errorf("OverallWoodSmokePM25Pct = %.2f%%, expected in (0, 1.0]", cs.OverallWoodSmokePM25Pct)
	}
	if cs.CoarseChar10UmCapturePct < 55.0 || cs.CoarseChar10UmCapturePct > 98.0 {
		t.Errorf("CoarseChar10UmCapturePct = %.1f%%, expected in [55, 98]", cs.CoarseChar10UmCapturePct)
	}
	if cs.TubOpticalDepth1M < 30.0 {
		t.Errorf("TubOpticalDepth1M = %.1f, expected >> 5 (opaque pitch-black)", cs.TubOpticalDepth1M)
	}
	if cs.FullQuenchFiringLiters <= cs.ReservoirLiters {
		t.Errorf("expected 14-hr full adiabatic quench water (%.0f L) > 200 L tub", cs.FullQuenchFiringLiters)
	}
	// Pure droplet momentum flux in 500x500 mm box is small (<0.02 inWC); a 300 F (166.67 K) down-flue overspray
	// column chill across the 4.8 m hot brick chimney yields ~0.007-0.012 inWC buoyancy loss (exact ideal-gas delta-rho).
	if cs.CounterSprayDragInWC <= 0 || cs.CounterSprayDragInWC > 0.03 {
		t.Errorf("expected pure droplet momentum drag in (0, 0.03] inWC (no magic constant), got %.3f inWC", cs.CounterSprayDragInWC)
	}
	if cs.DownFlueBuoyancyLossInWC < 0.005 || cs.DownFlueBuoyancyLossInWC > 0.025 {
		t.Errorf("expected down-flue 300 F (166.67 K) overspray buoyancy loss in [0.005, 0.025] inWC, got %.3f inWC", cs.DownFlueBuoyancyLossInWC)
	}
	if !strings.Contains(cs.MidFiringDrumRefillNote, "refills") {
		t.Errorf("expected mid-firing drum refill check note, got %q", cs.MidFiringDrumRefillNote)
	}
	if len(cs.KeyFindings) != 5 {
		t.Errorf("expected 5 key findings, got %d", len(cs.KeyFindings))
	}

	// Verify 5-point Droplet & Pressure Sweet-Spot sweep invariants:
	if len(cs.DropletSweep) != 5 {
		t.Fatalf("expected 5 sweep points, got %d", len(cs.DropletSweep))
	}
	// Row 3 (80 PSI booster, 150 um) should bracket Greenfield Gap cleanly with d50 in [0.4, 1.0] um.
	if cs.DropletSweep[2].CutD50Um < 0.35 || cs.DropletSweep[2].CutD50Um > 1.10 {
		t.Errorf("Row 3 (80 PSI 150 um) CutD50Um = %.2f um, expected in [0.35, 1.10]", cs.DropletSweep[2].CutD50Um)
	}
	// Row 4 (40 um open-box fog) must entrain upward and flash-evaporate with 0% net retention.
	if !cs.DropletSweep[3].EntrainedUpward || !cs.DropletSweep[3].FlashEvaporates || cs.DropletSweep[3].Capture03UmSmokePct != 0 {
		t.Errorf("Row 4 (40 um fog) expected entrained+flashing with 0%% net capture, got %+v", cs.DropletSweep[3])
	}
	// Row 5 (EPA-452/F-03-017 high-energy / twin-fluid 25 um Venturi + demister on symmetric f=0.25 hydrophobic soot) breaks >55% @ 0.3 um.
	if cs.DropletSweep[4].Capture03UmSmokePct < 55.0 || cs.DropletSweep[4].EntrainedUpward {
		t.Errorf("Row 5 (high-energy twin-fluid Venturi f=0.25) unexpected performance: %+v", cs.DropletSweep[4])
	}

	// Build guide markdown must include the informative audit in local-ceramic mode.
	if !strings.Contains(res.BuildGuideMD, "Special-Case Informative Audit: As-Built Chimney-Top Two-Tier Sprinkler Scrubber") {
		t.Errorf("expected informative audit section in local-ceramic BuildGuideMD")
	}

	rawJSON, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal evaluation: %v", err)
	}
	for _, bad := range bannedPhrases {
		if strings.Contains(string(rawJSON), bad) {
			t.Errorf("chimney_top_spray evaluation contained banned phrase %q", bad)
		}
	}

	// 3. Test small kiln (portable_wood_6, <= 10 cu.ft., powered COTS Venturi) branch:
	portable, ok := PresetByID("portable_wood_6")
	if !ok {
		t.Fatalf("missing portable_wood_6 preset")
	}
	portableProj := portable.Project
	portableProj.InformativeCase = InformativeCaseChimneyTopSpray
	portableRes, err := eval.Evaluate(portableProj)
	if err != nil {
		t.Fatalf("Evaluate(portable_wood_6 + chimney_top_spray): %v", err)
	}
	if portableRes.ChimneySprayCaseStudy == nil || !portableRes.ChimneySprayCaseStudy.Enabled {
		t.Fatalf("expected enabled ChimneySprayCaseStudy on portable_wood_6")
	}
	if portableRes.ChimneySprayCaseStudy.RecommendedPresetID != "portable_wood_6" {
		t.Errorf("RecommendedPresetID = %q, want portable_wood_6", portableRes.ChimneySprayCaseStudy.RecommendedPresetID)
	}
	if portableRes.Recirculation.FitsSingle200LDrum || portableRes.Recirculation.MidFiringDrumRefills < 1 {
		t.Errorf("expected fast-fire 3-hr portable_wood_6 (~3.3x burn rate) to require mid-firing 200L drum refills, got %+v", portableRes.Recirculation)
	}
	if !strings.Contains(portableRes.ChimneySprayCaseStudy.EngineeredCutOrModeLabel, "Venturi") {
		t.Errorf("expected Venturi mode label on COTS portable_wood_6, got %q", portableRes.ChimneySprayCaseStudy.EngineeredCutOrModeLabel)
	}
	if !strings.Contains(portableRes.BuildGuideMD, "Special-Case Informative Audit: As-Built Chimney-Top Two-Tier Sprinkler Scrubber") {
		t.Errorf("expected informative audit section in standard COTS BuildGuideMD")
	}

	// 4. Test passive natural-chimney local-ceramic branch (SteamEnabled == false):
	passiveProj := OffGridCeramicProject(LocalRegionNairobi)
	passiveProj.InformativeCase = InformativeCaseChimneyTopSpray
	passiveRes, err := eval.Evaluate(passiveProj)
	if err != nil {
		t.Fatalf("Evaluate(passive + chimney_top_spray): %v", err)
	}
	if passiveRes.ChimneySprayCaseStudy == nil || !strings.Contains(passiveRes.ChimneySprayCaseStudy.EngineeredCutOrModeLabel, "Reheat Chimney") {
		t.Errorf("expected passive reheat chimney mode label, got %+v", passiveRes.ChimneySprayCaseStudy)
	}
}

func TestChimneySprayHelperEdgeCasesAndParseValidation(t *testing.T) {
	// 1. dropletTerminalVelocityMS edge cases & Re >= 1000 Newton-drag regime.
	if got := dropletTerminalVelocityMS(0, 1.0, 1.8e-5); got != 0 {
		t.Errorf("dropletTerminalVelocityMS(0) = %v, want 0", got)
	}
	if got := dropletTerminalVelocityMS(5e-3, 1.1, 1.8e-5); got < 7.0 || got > 12.0 {
		t.Errorf("5 mm raindrop Newton-regime terminal velocity = %.2f m/s, expected in [7, 12]", got)
	}

	// 2. dropletD2EvapLifetimeSec edge cases (<=0 diameter & zero-slip Nu=2 stagnant limit).
	if got := dropletD2EvapLifetimeSec(0, 1000, 350, 2.0, 0.8, 1.8e-5); got != 0 {
		t.Errorf("dropletD2EvapLifetimeSec(0) = %v, want 0", got)
	}
	tauStag := dropletD2EvapLifetimeSec(500e-6, 900, 350, 0, 0.8, 1.8e-5)
	tauConv := dropletD2EvapLifetimeSec(500e-6, 900, 350, 5.0, 0.8, 1.8e-5)
	if !(tauConv > 0 && tauStag > tauConv) {
		t.Errorf("expected convective d^2 lifetime (%.3f s) < stagnant lifetime (%.3f s)", tauConv, tauStag)
	}

	// 3. openSpraySingleDropletEff edge cases, interception cap (0.25), total cap (1.0), and Greenfield U-curve.
	if got := openSpraySingleDropletEff(0, 600e-6, 3.0, 2000, 1.8e-5, 355); got != 0 {
		t.Errorf("openSpraySingleDropletEff(0) = %v, want 0", got)
	}
	if got := openSpraySingleDropletEff(500e-6, 500e-6, 15.0, 2400, 1.8e-5, 355); got != 1.0 {
		t.Errorf("expected giant particle efficiency capped at 1.0, got %v", got)
	}
	effNano := openSpraySingleDropletEff(0.008e-6, 150e-6, 1.0, 1800, 1.8e-5, 355)
	effGap := openSpraySingleDropletEff(0.25e-6, 150e-6, 1.0, 1800, 1.8e-5, 355)
	effCoarse := openSpraySingleDropletEff(10.0e-6, 150e-6, 1.0, 2400, 1.8e-5, 355)
	if !(effNano > effGap && effCoarse > effGap) {
		t.Errorf("expected Greenfield Gap U-curve minimum at 0.25 um (nano=%.5f, gap=%.5f, coarse=%.5f)", effNano, effGap, effCoarse)
	}

	// 4. integrateDropletTrajectory invalid, entrained, decelerating, and accelerating branches.
	if steps, _, _, ent := integrateDropletTrajectory(0, 2.0, 0.3, 0.65, 0.8, 1.8e-5); !ent || len(steps) != 0 {
		t.Errorf("expected invalid droplet trajectory to return entrained=true")
	}
	if _, _, _, ent := integrateDropletTrajectory(30e-6, 2.0, 0.5, 0.65, 0.8, 1.8e-5); !ent {
		t.Errorf("expected 30 um fog against 0.5 m/s upward gas to entrain upward")
	}
	// Low initial downward velocity (0.3 m/s) accelerates toward terminal speed; high initial velocity (12 m/s) decelerates.
	stepsSlow, tSlow, uSlow, entSlow := integrateDropletTrajectory(600e-6, 0.30, 0.30, 0.65, 0.81, 1.65e-5)
	stepsFast, tFast, uFast, entFast := integrateDropletTrajectory(600e-6, 12.0, 0.30, 0.65, 0.81, 1.65e-5)
	if entSlow || entFast || len(stepsSlow) != 32 || len(stepsFast) != 32 {
		t.Fatalf("unexpected trajectory failure: slow=%v/%d fast=%v/%d", entSlow, len(stepsSlow), entFast, len(stepsFast))
	}
	if !(tFast < tSlow && uFast > uSlow && math.IsInf(uFast, 0) == false) {
		t.Errorf("expected fast nozzle entry to fall faster (tFast=%.3f < tSlow=%.3f, uFast=%.2f > uSlow=%.2f)", tFast, tSlow, uFast, uSlow)
	}

	// 5. openSprayTrajectoryEfficiency & solveOpenSprayCutD50Um edge cases.
	if got := openSprayTrajectoryEfficiency(1e-6, 600e-6, 0.001, 2400, 1.8e-5, 355, nil); got != 0 {
		t.Errorf("expected 0 efficiency on empty trajectory, got %v", got)
	}
	if got := solveOpenSprayCutD50Um(600e-6, 0.001, 2400, 1.8e-5, 355, nil); got != 0 {
		t.Errorf("expected 0 d50 on empty trajectory, got %v", got)
	}
	// Very tiny L/G where asymptotic max sweep < 50% returns d50 = 0 cleanly without root-bracketing panic.
	if got := solveOpenSprayCutD50Um(600e-6, 1e-6, 2400, 1.8e-5, 355, stepsSlow); got != 0 {
		t.Errorf("expected 0 d50 when L/G is too tiny to reach 50%% capture, got %v", got)
	}

	// 6. ParseProject normalization & invalid informative_case rejection.
	parsed, err := ParseProject([]byte(`{"preset_id":"bourry_wood_20","informative_case":"  CHIMNEY_TOP_SPRAY "}`))
	if err != nil {
		t.Fatalf("ParseProject valid informative_case failed: %v", err)
	}
	if parsed.InformativeCase != InformativeCaseChimneyTopSpray {
		t.Errorf("parsed.InformativeCase = %q, want %q", parsed.InformativeCase, InformativeCaseChimneyTopSpray)
	}
	// 7. Fallback zero-property ScrubberDesign defaults in EvaluateChimneyTopSpray.
	zeroDesign := model.ScrubberDesign{
		Input: model.DesignInput{KilnVolumeCuFt: 8.0, PeakExitTempF: 1800.0},
	}
	fallbackCS := EvaluateChimneyTopSpray(DefaultProject(), zeroDesign, nil)
	if fallbackCS == nil || fallbackCS.CutDiameterD50Um <= 0 || len(fallbackCS.DropletSweep) != 5 {
		t.Errorf("unexpected fallback EvaluateChimneyTopSpray result: %+v", fallbackCS)
	}
}

func TestResearchBackedOffGridFastFireDrumRefillAndOptionLabels(t *testing.T) {
	eval := NewEvaluator(nil, nil)

	// 1. bourry_wood_20 must be off-grid ceramic with zero pressure vessels (LocalDraftNaturalChimney + Kusakabe secondary-air oxidation)
	// and non-zero wood-ash alkali buffering for condensed pyroligneous organic acids.
	bourry, ok := PresetByID("bourry_wood_20")
	if !ok {
		t.Fatalf("missing bourry_wood_20 preset")
	}
	bRes, err := eval.Evaluate(bourry.Project)
	if err != nil {
		t.Fatalf("Evaluate(bourry_wood_20): %v", err)
	}
	if !bRes.Project.IsLocalCeramic() || bRes.Project.IsSteamEjector() || !bRes.Project.LocalAfterburner {
		t.Errorf("expected bourry_wood_20 to use zero-pressure-vessel off-grid ceramic + Kusakabe secondary-air oxidation, got %+v", bRes.Project)
	}
	if bRes.Frugal == nil || bRes.Frugal.AlkaliKgPerFiring < 0.5 || bRes.Frugal.WoodSmokePM25CapturePct < 55.0 || bRes.Frugal.ResearchValidationBadge == "" {
		t.Errorf("expected bourry_wood_20 non-zero wood-ash alkali & Kusakabe+wet wood-smoke PM2.5 >= 55%% with research badge, got %+v", bRes.Frugal)
	}

	// 2. portable_wood_6 fast-fire 3-hr Cone 10 must scale thermal burn rate (~3.3x) and alert user to mid-firing 200 L drum refills.
	port, ok := PresetByID("portable_wood_6")
	if !ok {
		t.Fatalf("missing portable_wood_6 preset")
	}
	pRes, err := eval.Evaluate(port.Project)
	if err != nil {
		t.Fatalf("Evaluate(portable_wood_6): %v", err)
	}
	if pRes.Design.Quench.EvaporatedWaterGPM < 0.38 || pRes.Recirculation.FitsSingle200LDrum || pRes.Recirculation.MidFiringDrumRefills < 1 {
		t.Errorf("expected fast-fire portable_wood_6 (~106 kW) to evaporate >=0.38 GPM (~282 L) and require >=1 mid-firing 200L drum refill, got evap=%.2f GPM recirc=%+v",
			pRes.Design.Quench.EvaporatedWaterGPM, pRes.Recirculation)
	}
	if !strings.Contains(pRes.Recirculation.DrumRefillAlert, "MID-FIRING DRUM REFILL ALERT") {
		t.Errorf("expected prominent mid-firing drum refill alert, got %q", pRes.Recirculation.DrumRefillAlert)
	}

	// 3. Verify VFD circuit E2 has BreakerAmps == 0 (no load-side breaker on VFD PWM output) and BlowerDrive carries ValidationBadge.
	if pRes.ArchitectureOptions.BlowerDrive.ValidationBadge == "" {
		t.Errorf("expected non-empty BlowerDrive.ValidationBadge")
	}
	for _, c := range pRes.ShopPlan.Electrical {
		if c.ID == "E2" && c.BreakerAmps != 0 {
			t.Errorf("expected E2 VFD PWM output circuit to have BreakerAmps == 0 per NEC 430.130, got %d", c.BreakerAmps)
		}
	}
}

func TestChimneySprayThermalContactSingleSource(t *testing.T) {
	eval := NewEvaluator(scrubber.NewDesigner(), cad.NewExporter())
	sc, ok := SpecialCaseByID(InformativeCaseChimneyTopSpray)
	if !ok {
		t.Fatalf("SpecialCaseByID(%q) not found", InformativeCaseChimneyTopSpray)
	}
	ev, err := eval.Evaluate(sc.SeedProject)
	if err != nil {
		t.Fatalf("Evaluate(chimney_top_spray): %v", err)
	}
	cs := ev.ChimneySprayCaseStudy
	if cs == nil || !cs.Enabled {
		t.Fatalf("expected enabled ChimneySprayCaseStudy")
	}
	wantToken := strings.TrimRight(strings.TrimRight(
		strings.ReplaceAll(jsonNumberString(cs.EffectiveThermalContactPct), ",", ""), "0"), ".")
	_ = wantToken
	exactPctToken := "~" + formatOneDecimal(cs.EffectiveThermalContactPct) + "% thermal contact"
	if !strings.Contains(cs.ReAerosolizationNote, exactPctToken) {
		t.Errorf("ReAerosolizationNote missing exact EffectiveThermalContactPct token %q:\n%s",
			exactPctToken, cs.ReAerosolizationNote)
	}
}

func formatOneDecimal(v float64) string {
	b, _ := json.Marshal(math.Round(v*10.0) / 10.0)
	s := string(b)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func jsonNumberString(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

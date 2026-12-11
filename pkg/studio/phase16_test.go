package studio

import (
	"math"
	"strings"
	"testing"

	"github.com/AaronFilson/kilnscrub/pkg/cad"
	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
)

func TestPhase16SolidFuelsSO2AndSulfuricDewPoint(t *testing.T) {
	designer := scrubber.NewDesigner()

	fuels := []struct {
		fuel       string
		saltRate   float64
		wantMinSO2 float64
		wantMinHCl float64
	}{
		{model.FuelCoalSalt, 2.0, 700.0, 200.0},
		{model.FuelCoal, 0.0, 700.0, 0.0},
		{model.FuelPeatSalt, 1.5, 250.0, 150.0},
		{model.FuelPeat, 0.0, 250.0, 0.0},
		{model.FuelBiomassAgSalt, 1.5, 70.0, 150.0},
		{model.FuelBiomassAg, 0.0, 70.0, 0.0},
	}

	for _, tc := range fuels {
		in := model.DefaultSaltKilnInput()
		in.FuelType = tc.fuel
		in.SaltRateLbsPerHr = tc.saltRate

		d, err := designer.Design(in)
		if err != nil {
			t.Fatalf("Design(%s) failed: %v", tc.fuel, err)
		}
		if math.Abs(d.InletGas.SumMoleFractions()-1.0) > 1e-9 {
			t.Errorf("%s inlet mole fraction sum = %.12f, want 1.0", tc.fuel, d.InletGas.SumMoleFractions())
		}
		if math.Abs(d.QuenchedGas.SumMoleFractions()-1.0) > 1e-9 {
			t.Errorf("%s quenched mole fraction sum = %.12f, want 1.0", tc.fuel, d.QuenchedGas.SumMoleFractions())
		}
		if math.Abs(d.OutletGas.SumMoleFractions()-1.0) > 1e-9 {
			t.Errorf("%s outlet mole fraction sum = %.12f, want 1.0", tc.fuel, d.OutletGas.SumMoleFractions())
		}
		if d.PackedBed.SO2InletPPM < tc.wantMinSO2 {
			t.Errorf("%s SO2InletPPM = %.1f, want >= %.1f", tc.fuel, d.PackedBed.SO2InletPPM, tc.wantMinSO2)
		}
		if d.PackedBed.SO2RemovalEfficiency < 0.90 {
			t.Errorf("%s SO2RemovalEfficiency = %.3f, want >= 0.90", tc.fuel, d.PackedBed.SO2RemovalEfficiency)
		}
		if d.PackedBed.SulfurAcidDewPointF < 240.0 || d.PackedBed.SulfurAcidDewPointF > 330.0 {
			t.Errorf("%s SulfurAcidDewPointF = %.1f F, want in [240, 330] F", tc.fuel, d.PackedBed.SulfurAcidDewPointF)
		}
		if tc.wantMinHCl > 0 && d.PackedBed.HClInletPPM < tc.wantMinHCl {
			t.Errorf("%s HClInletPPM = %.1f, want >= %.1f", tc.fuel, d.PackedBed.HClInletPPM, tc.wantMinHCl)
		}
		if d.PackedBed.NaHCO3ConsumptionKgPerHr <= 0 {
			t.Errorf("%s NaHCO3ConsumptionKgPerHr must be > 0 to neutralize SO2", tc.fuel)
		}
	}

	// Coal+Salt must demand substantially more NaHCO3 than Wood+Salt at the same salt rate due to SO2.
	woodIn := model.DefaultSaltKilnInput()
	coalIn := model.DefaultSaltKilnInput()
	coalIn.FuelType = model.FuelCoalSalt
	dWood, err := designer.Design(woodIn)
	if err != nil {
		t.Fatalf("wood_salt design: %v", err)
	}
	dCoal, err := designer.Design(coalIn)
	if err != nil {
		t.Fatalf("coal_salt design: %v", err)
	}
	if dCoal.PackedBed.NaHCO3ConsumptionKgPerHr <= dWood.PackedBed.NaHCO3ConsumptionKgPerHr*1.3 {
		t.Errorf("expected coal_salt NaHCO3 (%.2f kg/hr) to exceed wood_salt (%.2f kg/hr) by >30%% due to SO2",
			dCoal.PackedBed.NaHCO3ConsumptionKgPerHr, dWood.PackedBed.NaHCO3ConsumptionKgPerHr)
	}
}

func TestPhase16GlobalUrbanRegionsAndAltitudePhysics(t *testing.T) {
	eval := NewEvaluator(scrubber.NewDesigner(), cad.NewExporter())

	regions := []struct {
		region      string
		fuel        string
		currency    string
		wantMaxKPa  float64
		wantMinKPa  float64
		alkali      string
		draftMode   string
		afterburner bool
	}{
		{LocalRegionKathmandu, model.FuelCoal, "NPR", 87.0, 85.0, LocalAlkaliSlakedLime, LocalDraftSteamEjectorSubsonic, true},
		{LocalRegionLagosAccra, model.FuelBiomassAgSalt, "NGN", 102.0, 100.0, LocalAlkaliTronaKanwa, LocalDraftSteamEjectorLP, true},
		{LocalRegionTonalaPuebla, model.FuelWood, "MXN", 84.0, 82.0, LocalAlkaliTronaKanwa, LocalDraftNaturalChimney, true},
		{LocalRegionCuscoAndes, model.FuelPeat, "PEN", 68.0, 65.0, LocalAlkaliSlakedLime, LocalDraftSteamEjectorLP, true},
		{LocalRegionKhurjaDhaka, model.FuelCoalSalt, "INR", 102.0, 100.0, LocalAlkaliSlakedLime, LocalDraftSteamEjectorHP, true},
		{LocalRegionCairoFez, model.FuelBiomassAg, "EGP", 102.0, 100.0, LocalAlkaliTronaKanwa, LocalDraftNaturalChimney, true},
		{LocalRegionHighlandPeat, model.FuelPeatSalt, "GBP", 102.0, 100.0, LocalAlkaliWoodAshLye, LocalDraftNaturalChimney, true},
	}

	for _, tc := range regions {
		proj := GlobalUrbanSolidFuelProject(tc.region, tc.fuel, tc.draftMode)
		proj.LocalAlkali = tc.alkali
		proj.LocalAfterburner = tc.afterburner

		res, err := eval.Evaluate(proj)
		if err != nil {
			t.Fatalf("region=%s fuel=%s Evaluate failed: %v", tc.region, tc.fuel, err)
		}
		fr := res.Frugal
		if fr == nil || !fr.Enabled {
			t.Fatalf("region=%s expected enabled FrugalAssessment", tc.region)
		}
		if fr.Region != tc.region {
			t.Errorf("region=%s got %q", tc.region, fr.Region)
		}
		if !strings.Contains(fr.LocalCurrencyEstimate, tc.currency) {
			t.Errorf("region=%s currency estimate %q missing %q", tc.region, fr.LocalCurrencyEstimate, tc.currency)
		}
		if fr.AmbientPressureKPa < tc.wantMinKPa || fr.AmbientPressureKPa > tc.wantMaxKPa {
			t.Errorf("region=%s AmbientPressureKPa=%.1f want in [%.1f, %.1f]", tc.region, fr.AmbientPressureKPa, tc.wantMinKPa, tc.wantMaxKPa)
		}
		if math.Abs(fr.EstimatedLocalCostUSD-res.COTS.EstimatedTotalUSD) > 0.02 {
			t.Errorf("region=%s cost mismatch: Frugal=%.2f vs COTS=%.2f", tc.region, fr.EstimatedLocalCostUSD, res.COTS.EstimatedTotalUSD)
		}
		if fr.AfterburnerEnabled != tc.afterburner {
			t.Errorf("region=%s AfterburnerEnabled=%v want %v", tc.region, fr.AfterburnerEnabled, tc.afterburner)
		}
		if fr.RegionalMachineryNote == "" {
			t.Errorf("region=%s missing RegionalMachineryNote", tc.region)
		}
		if model.IsSolidDirtyFuel(tc.fuel) {
			if fr.SO2InletPPM <= 0 || fr.SO2RemovalPct < 80.0 {
				t.Errorf("region=%s fuel=%s SO2InletPPM=%.1f SO2RemovalPct=%.1f", tc.region, tc.fuel, fr.SO2InletPPM, fr.SO2RemovalPct)
			}
			if fr.AlkaliKgPerFiring <= 0 {
				t.Errorf("region=%s fuel=%s expected >0 alkali kg/firing for SO2 neutralization", tc.region, tc.fuel)
			}
		}
	}

	// Verify extreme altitude physics at Cusco (3,400 m / 66.8 kPa) vs sea level (Khurja 101.3 kPa):
	// Cusco thin air expands local flue gas volume by +52%, requiring a wider stoneware column than sea level!
	cuscoProj := GlobalUrbanSolidFuelProject(LocalRegionCuscoAndes, model.FuelPeat, LocalDraftNaturalChimney)
	seaProj := GlobalUrbanSolidFuelProject(LocalRegionKhurjaDhaka, model.FuelPeat, LocalDraftNaturalChimney)
	cuscoRes, err := eval.Evaluate(cuscoProj)
	if err != nil {
		t.Fatalf("cusco eval: %v", err)
	}
	seaRes, err := eval.Evaluate(seaProj)
	if err != nil {
		t.Fatalf("sea eval: %v", err)
	}
	if cuscoRes.Frugal.BedDiameterIn <= seaRes.Frugal.BedDiameterIn {
		t.Errorf("expected Cusco 3400m column diameter (%.0f in) > sea-level (%.0f in) due to +52%% lower air density",
			cuscoRes.Frugal.BedDiameterIn, seaRes.Frugal.BedDiameterIn)
	}
	if math.Abs(float64(cuscoRes.Design.Input.AmbientPressurePa)-66800.0) > 1.0 || cuscoRes.Design.Quench.OutletTemp.Fahrenheit() >= 170.0 {
		t.Errorf("expected Cusco barometric pressure 66800 Pa & T_sat < 170 F, got P=%.0f Pa T=%.1f F",
			cuscoRes.Design.Input.AmbientPressurePa, cuscoRes.Design.Quench.OutletTemp.Fahrenheit())
	}
	if cuscoRes.Recirculation.BakingSodaLbsPerFiring <= 0 || cuscoRes.Urban.Drain.BakingSodaLbsPerFiring <= 0 {
		t.Errorf("expected non-zero SO2 alkali demand for Cusco non-salt peat firing, got recirc=%.1f drain=%.1f",
			cuscoRes.Recirculation.BakingSodaLbsPerFiring, cuscoRes.Urban.Drain.BakingSodaLbsPerFiring)
	}

	// Non-salt coal in standard 316L industrial build must report >0 SO2 alkali demand and StatusCaution corrosion.
	coalProj := DefaultProject()
	coalProj.VaporGlazeMode = VaporGlazeNone
	coalProj.Input.FuelType = model.FuelCoal
	coalProj.Input.SaltRateLbsPerHr = 0
	coalRes, err := eval.Evaluate(coalProj)
	if err != nil {
		t.Fatalf("non-salt coal eval: %v", err)
	}
	if coalRes.Urban.Drain.BakingSodaLbsPerFiring <= 10.0 || coalRes.Recirculation.BakingSodaLbsPerFiring <= 10.0 {
		t.Errorf("expected substantial SO2 NaHCO3 demand for non-salt coal, got drain=%.1f recirc=%.1f",
			coalRes.Urban.Drain.BakingSodaLbsPerFiring, coalRes.Recirculation.BakingSodaLbsPerFiring)
	}
	if coalRes.Urban.Corrosion.Status != StatusCaution {
		t.Errorf("expected StatusCaution for non-salt 2%% S coal in standard 316L, got %q", coalRes.Urban.Corrosion.Status)
	}
}

func TestPhase16TronaKanwaAndAfterburnerParity(t *testing.T) {
	eval := NewEvaluator(scrubber.NewDesigner(), cad.NewExporter())

	// Verify Trona / Kanwa / Tequesquite (Na2CO3·NaHCO3·2H2O, 3 eq/mol) vs Soda Ash & Baking Soda on coal_salt.
	base := GlobalUrbanSolidFuelProject(LocalRegionLagosAccra, model.FuelCoalSalt, LocalDraftSteamEjectorLP)
	base.LocalAlkali = LocalAlkaliTronaKanwa
	resTrona, err := eval.Evaluate(base)
	if err != nil {
		t.Fatalf("trona eval: %v", err)
	}
	if resTrona.Frugal.AlkaliID != LocalAlkaliTronaKanwa || !strings.Contains(resTrona.Frugal.AlkaliFormula, "Na2CO3") {
		t.Errorf("unexpected trona alkali metadata: %+v", resTrona.Frugal)
	}
	if resTrona.Frugal.AlkaliKgPerFiring <= 5.0 {
		t.Errorf("expected substantial trona mass for coal_salt (HCl+SO2), got %.2f kg", resTrona.Frugal.AlkaliKgPerFiring)
	}

	// Verify toggling LocalAfterburner off reduces cost and triggers tar warning on coal_salt.
	noAB := base
	noAB.LocalAfterburner = false
	resNoAB, err := eval.Evaluate(noAB)
	if err != nil {
		t.Fatalf("no afterburner eval: %v", err)
	}
	if resTrona.Frugal.EstimatedLocalCostUSD <= resNoAB.Frugal.EstimatedLocalCostUSD {
		t.Errorf("expected afterburner cost (%.2f) > without afterburner (%.2f)",
			resTrona.Frugal.EstimatedLocalCostUSD, resNoAB.Frugal.EstimatedLocalCostUSD)
	}
	if math.Abs(resNoAB.Frugal.EstimatedLocalCostUSD-resNoAB.COTS.EstimatedTotalUSD) > 0.02 {
		t.Errorf("no-afterburner cost mismatch: Frugal=%.2f vs COTS=%.2f",
			resNoAB.Frugal.EstimatedLocalCostUSD, resNoAB.COTS.EstimatedTotalUSD)
	}
	if !strings.Contains(strings.ToLower(resNoAB.Frugal.TarMitigationNote), "tar") {
		t.Errorf("expected tar warning when coal_salt runs without afterburner, got %q", resNoAB.Frugal.TarMitigationNote)
	}
}

func TestPhase16SO2SetbacksRecircAndLocalPressureParity(t *testing.T) {
	eval := NewEvaluator(scrubber.NewDesigner(), cad.NewExporter())

	// 1. Non-salt coal with < 30 ft property line must trigger IMC 510 / OSHA 5 ppm SO2 setback ActionNeeded,
	// and never emit "0.0-hr salting", "0.00 lbs HCl", or "odor-free white water vapor".
	coalProj := DefaultProject()
	coalProj.VaporGlazeMode = VaporGlazeNone
	coalProj.Input.FuelType = model.FuelCoal
	coalProj.Input.SaltRateLbsPerHr = 0
	coalProj.PropertyLineFt = 20.0
	coalRes, err := eval.Evaluate(coalProj)
	if err != nil {
		t.Fatalf("non-salt coal eval: %v", err)
	}
	if coalRes.Urban.Plume.Status != StatusActionNeeded || !strings.Contains(coalRes.Urban.Plume.Summary, "SO2") {
		t.Errorf("expected StatusActionNeeded with SO2 IMC 510 notice for 20 ft property line, got status=%q summary=%q",
			coalRes.Urban.Plume.Status, coalRes.Urban.Plume.Summary)
	}
	coalGuide := GenerateBuildGuide(coalRes)
	coalChecklist := GenerateOperationsChecklist(coalRes)
	for _, bad := range []string{"0.0-hr salting", "0.00 lbs HCl", "0.0-hour active salting", "odor-free white water vapor"} {
		if strings.Contains(coalRes.Recirculation.Summary, bad) ||
			strings.Contains(strings.Join(coalRes.Recirculation.ScheduleSteps, "\n"), bad) ||
			strings.Contains(coalChecklist, bad) {
			t.Errorf("non-salt coal output contains stale salt-only string %q", bad)
		}
	}
	if !strings.Contains(coalGuide, "IMC 510 / 501.3.1 Hazardous SO2 Setbacks") {
		t.Errorf("expected IMC 510 hazardous SO2 setbacks in BuildGuide")
	}

	// 2. coal_salt must surface SO2 / H2SO4 dew-point guidance in CorrosionAssessment.MaterialSummary.
	coalSalt := DefaultProject()
	coalSalt.Input.FuelType = model.FuelCoalSalt
	coalSaltRes, err := eval.Evaluate(coalSalt)
	if err != nil {
		t.Fatalf("coal_salt eval: %v", err)
	}
	if !strings.Contains(coalSaltRes.Urban.Corrosion.MaterialSummary, "H2SO4") {
		t.Errorf("expected H2SO4 dew-point note in coal_salt corrosion summary, got %q", coalSaltRes.Urban.Corrosion.MaterialSummary)
	}

	// 3. 0 W steam sump-pool mode with ZeroElectricity=false must NOT emit 230V RCD pump check in BuildGuide.
	sumpProj := GlobalUrbanSolidFuelProject(LocalRegionKhurjaDhaka, model.FuelCoal, LocalDraftSteamEjectorHP)
	sumpProj.ZeroElectricity = false
	sumpProj.AvailableVoltage = 0
	sumpProj.LocalPumpMode = LocalPumpSumpPoolNoPump
	sumpRes, err := eval.Evaluate(sumpProj)
	if err != nil {
		t.Fatalf("sump-pool eval: %v", err)
	}
	sumpGuide := GenerateBuildGuide(sumpRes)
	if strings.Contains(sumpGuide, "Local 230V 50Hz Pump & RCD Check") {
		t.Errorf("0W steam sump-pool BuildGuide must omit 230V electric pump RCD check")
	}
	if strings.Contains(sumpGuide, "salt-firing HCl exhaust") {
		t.Errorf("non-salt coal local ceramic BuildGuide must not say salt-firing HCl exhaust")
	}

	// 4. Explicit non-default AmbientPressurePa on local_ceramic_masonry must be respected by Frugal.
	customP := GlobalUrbanSolidFuelProject(LocalRegionNairobi, model.FuelWoodSalt, LocalDraftNaturalChimney)
	customP.Input.AmbientPressurePa = 75000.0
	customRes, err := eval.Evaluate(customP)
	if err != nil {
		t.Fatalf("custom pressure local ceramic eval: %v", err)
	}
	if math.Abs(customRes.Frugal.AmbientPressureKPa-75.0) > 0.2 {
		t.Errorf("expected Frugal.AmbientPressureKPa ~75.0 for explicit 75000 Pa input, got %.1f", customRes.Frugal.AmbientPressureKPa)
	}
}

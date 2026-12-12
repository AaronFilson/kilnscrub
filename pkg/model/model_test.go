package model

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestUnitConversions(t *testing.T) {
	t.Run("Temperature", func(t *testing.T) {
		cases := []struct {
			f float64
			k Kelvin
		}{
			{32.0, 273.15},
			{212.0, 373.15},
			{210.0, 372.0388888888889},
			{2400.0, 1588.7055555555555},
			{165.0, 347.0388888888889},
			{188.0, 359.81666666666666},
		}
		for _, tc := range cases {
			gotK := FahrenheitToKelvin(tc.f)
			if !almostEqual(float64(gotK), float64(tc.k), 1e-6) {
				t.Errorf("FahrenheitToKelvin(%v) = %v, want %v", tc.f, gotK, tc.k)
			}
			gotF := KelvinToFahrenheit(gotK)
			if !almostEqual(gotF, tc.f, 1e-9) || !almostEqual(gotK.Fahrenheit(), tc.f, 1e-9) {
				t.Errorf("round-trip F->K->F for %v got %v", tc.f, gotF)
			}
		}
		if !almostEqual(float64(CelsiusToKelvin(20.0)), 293.15, 1e-9) {
			t.Fatalf("CelsiusToKelvin(20) failed")
		}
		if !almostEqual(Kelvin(293.15).Celsius(), 20.0, 1e-9) {
			t.Fatalf("Kelvin.Celsius failed")
		}
	})

	t.Run("PressureInWC", func(t *testing.T) {
		p := InWCToPascal(-0.05)
		if !almostEqual(float64(p), -12.4544455, 1e-6) {
			t.Errorf("InWCToPascal(-0.05) = %v", p)
		}
		if !almostEqual(p.InWC(), -0.05, 1e-12) {
			t.Errorf("round-trip inWC failed: %v", p.InWC())
		}
	})

	t.Run("FlowCFMAndGPM", func(t *testing.T) {
		qCFM := CFMToCubicMetersPerSec(1000.0)
		if !almostEqual(float64(qCFM), 0.4719474432, 1e-9) {
			t.Errorf("CFMToCubicMetersPerSec(1000) = %v", qCFM)
		}
		if !almostEqual(qCFM.CFM(), 1000.0, 1e-9) {
			t.Errorf("CFM round-trip failed: %v", qCFM.CFM())
		}

		qGPM := GPMToCubicMetersPerSec(10.0)
		if !almostEqual(float64(qGPM), 6.30901964e-4, 1e-12) {
			t.Errorf("GPMToCubicMetersPerSec(10) = %v", qGPM)
		}
		if !almostEqual(qGPM.GPM(), 10.0, 1e-9) {
			t.Errorf("GPM round-trip failed: %v", qGPM.GPM())
		}
	})

	t.Run("MassLengthVolumePower", func(t *testing.T) {
		m := LbsPerHrToKgPerSec(2.0)
		if !almostEqual(m.LbsPerHr(), 2.0, 1e-12) {
			t.Errorf("lbs/hr round-trip failed: %v", m.LbsPerHr())
		}
		if !almostEqual(float64(InchesToMeters(1.0)), 0.0254, 1e-12) {
			t.Errorf("InchesToMeters(1) failed")
		}
		if !almostEqual(InchesToMeters(12.0).Feet(), 1.0, 1e-12) {
			t.Errorf("12 in != 1 ft")
		}
		if !almostEqual(FeetToMeters(1.0).Inches(), 12.0, 1e-12) {
			t.Errorf("1 ft != 12 in")
		}
		if !almostEqual(MicronsToMeters(50.0).Microns(), 50.0, 1e-12) {
			t.Errorf("Microns round-trip failed")
		}
		if !almostEqual(MillimetersToMeters(25.4).Inches(), 1.0, 1e-12) {
			t.Errorf("25.4 mm != 1 in")
		}
		if !almostEqual(FeetPerSecToMetersPerSec(100.0).FeetPerSec(), 100.0, 1e-12) {
			t.Errorf("ft/s round-trip failed")
		}
		if !almostEqual(CuFtToCubicMeters(24.0).CuFt(), 24.0, 1e-12) {
			t.Errorf("cu.ft. round-trip failed")
		}
		if !almostEqual(SqFtToSquareMeters(10.0).SqFt(), 10.0, 1e-12) {
			t.Errorf("sq.ft. round-trip failed")
		}
		if !almostEqual(HPToWatts(5.0).HP(), 5.0, 1e-12) {
			t.Errorf("HP round-trip failed")
		}
	})
}

func TestDefaultsAndValidation(t *testing.T) {
	in := DefaultSaltKilnInput()
	if err := in.Validate(); err != nil {
		t.Fatalf("DefaultSaltKilnInput() failed validation: %v", err)
	}
	if in.KilnVolumeCuFt != 24.0 || in.PeakExitTempF != 2400.0 || in.SaltRateLbsPerHr != 2.0 {
		t.Fatalf("unexpected reference salt kiln defaults: %+v", in)
	}
	if in.TargetKilnDraftInWC != -0.05 {
		t.Fatalf("expected target draft -0.05 inWC, got %v", in.TargetKilnDraftInWC)
	}

	bad := in
	bad.KilnVolumeCuFt = 0
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for KilnVolumeCuFt=0")
	}

	bad = in
	bad.TargetHClRemoval = 1.0
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for TargetHClRemoval=1.0")
	}

	bad = in
	bad.TargetKilnDraftInWC = 0.05
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for positive TargetKilnDraftInWC=+0.05")
	}

	bad = in
	bad.TargetKilnDraftInWC = -2.5
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for TargetKilnDraftInWC=-2.5")
	}

	okZeroDraft := in
	okZeroDraft.TargetKilnDraftInWC = 0
	if err := okZeroDraft.Validate(); err != nil {
		t.Errorf("expected TargetKilnDraftInWC=0 to be allowed, got %v", err)
	}

	bad = in
	bad.PackingFactor = 0
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for PackingFactor=0")
	}

	bad = in
	bad.PackingFactor = -10
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for PackingFactor=-10")
	}

	for _, ft := range []string{"", FuelWoodSalt, FuelWood, FuelGasSalt, FuelGas, FuelCoalSalt, FuelCoal, FuelPeatSalt, FuelPeat, FuelBiomassAgSalt, FuelBiomassAg} {
		okFuel := in
		okFuel.FuelType = ft
		if err := okFuel.Validate(); err != nil {
			t.Errorf("expected FuelType=%q to pass validation, got %v", ft, err)
		}
	}
	bad = in
	bad.FuelType = "plutonium"
	if err := bad.Validate(); err == nil {
		t.Error("expected validation error for unknown FuelType")
	}

	limits := DefaultSafetyLimits()
	if err := limits.Validate(); err != nil {
		t.Fatalf("DefaultSafetyLimits().Validate() failed: %v", err)
	}
	if !almostEqual(limits.MaxQuenchOutletTemp.Fahrenheit(), 200.0, 1e-9) {
		t.Errorf("expected default MaxQuenchOutletTemp 200 F (366.48 K), got %.2f F (%.2f K)",
			limits.MaxQuenchOutletTemp.Fahrenheit(), limits.MaxQuenchOutletTemp)
	}
	if TripHighQuenchTemp == "" || TripWaterLoss == "" || TripSensorFault == "" {
		t.Error("trip reason constants must be non-empty")
	}

	cfg := DefaultControlConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("DefaultControlConfig().Validate() failed: %v", err)
	}
	if cfg.TargetDraftInWC != -0.05 {
		t.Errorf("expected control target draft -0.05 inWC, got %v", cfg.TargetDraftInWC)
	}
	if !almostEqual(cfg.QuenchSetpoint.Fahrenheit(), 188.0, 1e-9) {
		t.Errorf("expected default QuenchSetpoint 188.0 F (above 183.9 F adiabatic floor), got %.2f F", cfg.QuenchSetpoint.Fahrenheit())
	}
	if !almostEqual(cfg.TargetDraftPa.InWC(), -0.05, 1e-9) {
		t.Errorf("control target draft Pa/inWC mismatch: %v", cfg.TargetDraftPa.InWC())
	}
	expectedTau := 1.0 / (2.0 * math.Pi * cfg.DraftFilterCutoffHz)
	if !almostEqual(cfg.DraftFilterTimeConst.Seconds(), expectedTau, 1e-6) {
		t.Errorf("default DraftFilterTimeConst (%v) != 1/(2*pi*%.2f) (%.6fs)",
			cfg.DraftFilterTimeConst, cfg.DraftFilterCutoffHz, expectedTau)
	}
	if cfg.DraftPID.DerivativeFilterTimeConst <= 0 || cfg.QuenchPID.DerivativeFilterTimeConst <= 0 {
		t.Errorf("default PID DerivativeFilterTimeConst must be > 0")
	}
	if cfg.DraftPID.AntiWindUpGain <= 0 || cfg.QuenchPID.AntiWindUpGain <= 0 {
		t.Errorf("default PID AntiWindUpGain must be > 0")
	}
}

func TestDesignInputRejectsNaNAndInf(t *testing.T) {
	nonFinites := []struct {
		label string
		val   float64
	}{
		{"NaN", math.NaN()},
		{"+Inf", math.Inf(1)},
		{"-Inf", math.Inf(-1)},
	}
	mutators := []struct {
		name string
		set  func(d *DesignInput, v float64)
	}{
		{"KilnVolumeCuFt", func(d *DesignInput, v float64) { d.KilnVolumeCuFt = v }},
		{"PeakExitTempF", func(d *DesignInput, v float64) { d.PeakExitTempF = v }},
		{"SaltRateLbsPerHr", func(d *DesignInput, v float64) { d.SaltRateLbsPerHr = v }},
		{"ExcessAirFraction", func(d *DesignInput, v float64) { d.ExcessAirFraction = v }},
		{"VenturiThroatVelocity", func(d *DesignInput, v float64) { d.VenturiThroatVelocity = MetersPerSec(v) }},
		{"VenturiLGRatio", func(d *DesignInput, v float64) { d.VenturiLGRatio = v }},
		{"VenturiDropletDiameter", func(d *DesignInput, v float64) { d.VenturiDropletDiameter = Meters(v) }},
		{"TargetHClRemoval", func(d *DesignInput, v float64) { d.TargetHClRemoval = v }},
		{"PackingDiameter", func(d *DesignInput, v float64) { d.PackingDiameter = Meters(v) }},
		{"PackingVoidage", func(d *DesignInput, v float64) { d.PackingVoidage = v }},
		{"PackingFactor", func(d *DesignInput, v float64) { d.PackingFactor = v }},
		{"TargetKilnDraftInWC", func(d *DesignInput, v float64) { d.TargetKilnDraftInWC = v }},
		{"AmbientTempK", func(d *DesignInput, v float64) { d.AmbientTempK = Kelvin(v) }},
		{"AmbientPressurePa", func(d *DesignInput, v float64) { d.AmbientPressurePa = Pascal(v) }},
		{"SprayWaterTempK", func(d *DesignInput, v float64) { d.SprayWaterTempK = Kelvin(v) }},
		{"SumpPHTarget", func(d *DesignInput, v float64) { d.SumpPHTarget = v }},
		{"DuctLength", func(d *DesignInput, v float64) { d.DuctLength = Meters(v) }},
		{"DuctDiameter", func(d *DesignInput, v float64) { d.DuctDiameter = Meters(v) }},
	}

	for _, m := range mutators {
		for _, nf := range nonFinites {
			d := DefaultSaltKilnInput()
			m.set(&d, nf.val)
			if err := d.Validate(); err == nil {
				t.Errorf("Validate() accepted %s for %s", nf.label, m.name)
			}
		}
	}
}

func TestControlConfigSyncAndValidation(t *testing.T) {
	cfg := DefaultControlConfig()
	cfg.TargetDraftInWC = -0.10 // Mutate only InWC without syncing Pa.
	if err := cfg.Validate(); err == nil {
		t.Error("expected Validate() error on diverged TargetDraftInWC vs TargetDraftPa")
	}
	cfg.Sync()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected Validate() to pass after Sync(), got %v", err)
	}
	if !almostEqual(float64(cfg.TargetDraftPa), float64(InWCToPascal(-0.10)), 1e-9) {
		t.Errorf("Sync() did not update TargetDraftPa: got %v", cfg.TargetDraftPa)
	}

	cfg.SetTargetDraftInWC(-0.08)
	if err := cfg.Validate(); err != nil {
		t.Fatalf("SetTargetDraftInWC failed validation: %v", err)
	}

	// Diverged LPF cutoff vs time constant must fail validation until Sync().
	cfg.DraftFilterCutoffHz = 1.0
	if err := cfg.Validate(); err == nil {
		t.Error("expected Validate() error when DraftFilterCutoffHz and DraftFilterTimeConst disagree")
	}
	cfg.Sync()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected Sync() to reconcile LPF cutoff and tau, got %v", err)
	}

	// Zero DerivativeFilterTimeConst must fail validation (protects einride/pid div-by-zero).
	badPID := DefaultControlConfig()
	badPID.DraftPID.DerivativeFilterTimeConst = 0
	if err := badPID.Validate(); err == nil {
		t.Error("expected Validate() error for zero DraftPID.DerivativeFilterTimeConst")
	}

	// QuenchSetpoint >= MaxQuenchOutletTemp must fail validation.
	badQuench := DefaultControlConfig()
	badQuench.QuenchSetpoint = badQuench.Safety.MaxQuenchOutletTemp
	if err := badQuench.Validate(); err == nil {
		t.Error("expected Validate() error when QuenchSetpoint >= MaxQuenchOutletTemp")
	}

	// Cutoff/tau helper round-trip.
	tau := CutoffHzToTimeConst(0.5)
	fc := TimeConstToCutoffHz(tau)
	if !almostEqual(fc, 0.5, 1e-6) {
		t.Errorf("CutoffHzToTimeConst/TimeConstToCutoffHz round-trip got %v", fc)
	}
	if CutoffHzToTimeConst(0) != 0 || TimeConstToCutoffHz(0) != 0 {
		t.Error("expected zero for non-positive LPF parameters")
	}
	if tau < 318*time.Millisecond || tau > 319*time.Millisecond {
		t.Errorf("unexpected tau for 0.5 Hz: %v", tau)
	}
}

func TestDesignJSONRoundTripAndHelpers(t *testing.T) {
	design := ScrubberDesign{
		Input: DefaultSaltKilnInput(),
		InletGas: GasComposition{
			N2: 0.72, CO2: 0.12, H2O: 0.11, O2: 0.048, HCl: 0.002,
		},
		Blower: BlowerResult{
			Flow:     CFMToCubicMetersPerSec(350),
			FlowACFM: 350,
			Breakdown: PressureDropBreakdown{
				Duct:      50,
				Quench:    250,
				Venturi:   3500,
				PackedBed: 600,
				Demister:  150,
				KilnDraft: 12.45,
			},
		},
	}

	if !almostEqual(design.InletGas.SumMoleFractions(), 1.0, 1e-12) {
		t.Errorf("expected mole fractions sum 1.0, got %v", design.InletGas.SumMoleFractions())
	}
	if !almostEqual(float64(design.Blower.Breakdown.TotalPa()), 4562.45, 1e-9) {
		t.Errorf("unexpected pressure drop total: %v", design.Blower.Breakdown.TotalPa())
	}

	data, err := json.Marshal(design)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var decoded ScrubberDesign
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if decoded.Input.KilnVolumeCuFt != design.Input.KilnVolumeCuFt ||
		decoded.Blower.Breakdown.Venturi != design.Blower.Breakdown.Venturi ||
		decoded.Blower.FlowACFM != 350 {
		t.Fatalf("JSON round-trip mismatch: %+v", decoded)
	}

	var nilBOM *BOM
	nilBOM.RecalculateTotals() // Must not panic.

	bom := BOM{
		Title: "Test BOM",
		Items: []BOMItem{
			{Category: "Stage 1", Name: "Quench Shell", Material: "316L SS", Quantity: 2, Unit: "sheet", UnitCostUSD: 150, WeightKg: 25},
			{Category: "Stage 3", Name: "Pall Rings", Material: "PP", Quantity: 5, Unit: "cu.ft.", UnitCostUSD: 40, WeightKg: 8},
			{Category: "Hardware", Name: "Lump-sum Gaskets", Material: "PTFE", Quantity: 1, Unit: "lot", UnitCostUSD: 0, TotalCostUSD: 75, WeightKg: 1.5},
		},
	}
	bom.RecalculateTotals()
	if !almostEqual(bom.TotalCostUSD, 575.0, 1e-9) || !almostEqual(bom.TotalWeightKg, 34.5, 1e-9) {
		t.Fatalf("BOM totals mismatch: cost=%v weight=%v", bom.TotalCostUSD, bom.TotalWeightKg)
	}

	// Editing Quantity/UnitCostUSD must recompute TotalCostUSD (no stale totals), while preserving lump-sum item.
	bom.Items[0].Quantity = 3
	bom.Items[1].UnitCostUSD = 50
	bom.RecalculateTotals()
	if !almostEqual(bom.Items[0].TotalCostUSD, 450.0, 1e-9) || !almostEqual(bom.Items[1].TotalCostUSD, 250.0, 1e-9) {
		t.Fatalf("BOM item TotalCostUSD not recomputed: %+v", bom.Items)
	}
	if !almostEqual(bom.Items[2].TotalCostUSD, 75.0, 1e-9) {
		t.Fatalf("BOM lump-sum item TotalCostUSD overwritten: %v", bom.Items[2].TotalCostUSD)
	}
	if !almostEqual(bom.TotalCostUSD, 775.0, 1e-9) {
		t.Fatalf("BOM recomputed TotalCostUSD mismatch: got %v want 775", bom.TotalCostUSD)
	}
}

var hierarchyGPMRe = regexp.MustCompile(`([0-9]+\.[0-9]+)\s*GPM`)

func assertHierarchyInequalitiesTrue(t *testing.T, contextLabel, hierarchy string) {
	t.Helper()
	mainPart := hierarchy
	if idx := strings.Index(mainPart, " (no catalog part fits"); idx >= 0 {
		mainPart = mainPart[:idx]
	}
	clauses := strings.Split(mainPart, " > ")
	if len(clauses) < 3 {
		t.Fatalf("%s: expected at least 3 '>' clauses in %q", contextLabel, hierarchy)
	}
	prevVal := math.Inf(1)
	for i, clause := range clauses {
		eqParts := strings.Split(clause, " = ")
		var groupVal float64
		for j, eqPart := range eqParts {
			m := hierarchyGPMRe.FindStringSubmatch(eqPart)
			if len(m) < 2 {
				t.Fatalf("%s: failed to parse GPM from clause %q in %q", contextLabel, eqPart, hierarchy)
			}
			v, err := strconv.ParseFloat(m[1], 64)
			if err != nil {
				t.Fatalf("%s: parse float %q: %v", contextLabel, m[1], err)
			}
			if j == 0 {
				groupVal = v
			} else if math.Abs(v-groupVal) > 1e-6 {
				t.Errorf("%s: '=' clause mismatch %.3f != %.3f in %q", contextLabel, groupVal, v, hierarchy)
			}
		}
		if !(prevVal > groupVal) {
			t.Errorf("%s: false '>' inequality at clause %d: %.3f is NOT > %.3f in %q",
				contextLabel, i, prevVal, groupVal, hierarchy)
		}
		prevVal = groupVal
	}
}

func TestQuenchSprayModesAndFloorHierarchy(t *testing.T) {
	modes := []string{
		QuenchSprayPrimaryPlusTrim,
		QuenchSprayFullyModulated,
		QuenchSprayFixedOpenLoop,
	}
	evapRates := []float64{0.08, 0.25, 0.289, 0.347, 0.481, 0.578, 1.154, 1.85}
	catalog := COTSFlowSwitchCatalog()

	sawFitting := false
	sawNoCatalog := false

	for _, mode := range modes {
		for _, evap := range evapRates {
			spec := ComputeQuenchSpraySpec(evap, mode)
			if spec.SprayMode != mode {
				t.Fatalf("mode=%s evap=%.3f: got SprayMode=%q", mode, evap, spec.SprayMode)
			}
			minTrip := math.Max(0.10, 1.15*evap)
			if spec.SoftwareTripGPM+1e-9 < minTrip {
				t.Errorf("mode=%s evap=%.3f: SoftwareTripGPM=%.4f < 1.15*evap=%.4f", mode, evap, spec.SoftwareTripGPM, minTrip)
			}
			if !(spec.FloorSprayGPM > spec.SoftwareTripGPM && spec.SoftwareTripGPM > evap) {
				t.Errorf("mode=%s evap=%.3f: broken base hierarchy floor=%.4f > swTrip=%.4f > evap=%.4f",
					mode, evap, spec.FloorSprayGPM, spec.SoftwareTripGPM, evap)
			}
			if mode == QuenchSprayFullyModulated && spec.RecommendedMinOutput < 0.55-1e-9 {
				t.Errorf("fully_modulated evap=%.3f: RecommendedMinOutput=%.3f < 0.55 hydraulic atomization floor",
					evap, spec.RecommendedMinOutput)
			}

			assertHierarchyInequalitiesTrue(t, mode, spec.FormatHierarchy(evap))

			if spec.CatalogSwitchFits {
				sawFitting = true
				var matched *COTSFlowSwitchProduct
				for i := range catalog {
					if catalog[i].Model == spec.HardwareSwitchModel {
						matched = &catalog[i]
						break
					}
				}
				if matched == nil {
					t.Fatalf("mode=%s evap=%.3f: unknown switch model %q not in COTSFlowSwitchCatalog",
						mode, evap, spec.HardwareSwitchModel)
				}
				if !matched.IsAdjustable {
					foundRating := false
					for _, r := range matched.FixedSettingsGPM {
						if math.Abs(r-spec.HardwareSwitchSettingGPM) < 1e-6 {
							foundRating = true
							break
						}
					}
					if !foundRating {
						t.Errorf("mode=%s evap=%.3f: setting %.3f GPM does not exist in %s fixed ratings %v",
							mode, evap, spec.HardwareSwitchSettingGPM, matched.Model, matched.FixedSettingsGPM)
					}
				} else if spec.HardwareSwitchSettingGPM < matched.MinSettingGPM-1e-6 || spec.HardwareSwitchSettingGPM > matched.MaxSettingGPM+1e-6 {
					t.Errorf("mode=%s evap=%.3f: setting %.3f GPM outside %s adjustable range [%.2f, %.2f]",
						mode, evap, spec.HardwareSwitchSettingGPM, matched.Model, matched.MinSettingGPM, matched.MaxSettingGPM)
				}
				if spec.HardwareSwitchResetGPM <= spec.HardwareSwitchGPM {
					t.Errorf("mode=%s evap=%.3f: expected rising reset (%.3f) > falling trip (%.3f)",
						mode, evap, spec.HardwareSwitchResetGPM, spec.HardwareSwitchGPM)
				}
				if !(spec.HardwareSwitchMinReleaseGPM > evap && spec.HardwareSwitchMaxActuateGPM < spec.FloorSprayGPM) {
					t.Errorf("mode=%s evap=%.3f: switch tolerance band [%.3f, %.3f] not strictly inside (evap=%.3f, floor=%.3f)",
						mode, evap, spec.HardwareSwitchMinReleaseGPM, spec.HardwareSwitchMaxActuateGPM, evap, spec.FloorSprayGPM)
				}
			} else {
				sawNoCatalog = true
				if spec.HardwareSwitchModel != NoCatalogFlowSwitchFitsMsg || spec.FormatSwitchShort() != NoCatalogFlowSwitchFitsMsg {
					t.Errorf("mode=%s evap=%.3f: expected %q, got model=%q short=%q",
						mode, evap, NoCatalogFlowSwitchFitsMsg, spec.HardwareSwitchModel, spec.FormatSwitchShort())
				}
				if !strings.Contains(spec.FormatSwitchDevice(), NoCatalogFlowSwitchFitsMsg) || !strings.Contains(spec.FormatHierarchy(evap), NoCatalogFlowSwitchFitsMsg) {
					t.Errorf("mode=%s evap=%.3f: FormatSwitchDevice/FormatHierarchy missing %q",
						mode, evap, NoCatalogFlowSwitchFitsMsg)
				}
				if spec.HardwareSwitchGPM != 0 || spec.HardwareSwitchResetGPM != 0 {
					t.Errorf("mode=%s evap=%.3f: non-fitting preset must not emit invented GPM (got %.3f / %.3f)",
						mode, evap, spec.HardwareSwitchGPM, spec.HardwareSwitchResetGPM)
				}
			}
		}
	}
	if !sawFitting || !sawNoCatalog {
		t.Fatalf("expected test sweep to exercise both fitting (%v) and no-catalog-fit (%v) cases", sawFitting, sawNoCatalog)
	}

	// ControlConfig.Validate must reject a floor below Safety.MinWaterFlow or < 1.15x DesignEvaporationGPM.
	cfg := DefaultControlConfig()
	cfg.DesignEvaporationGPM = 0.578
	cfg.HeaderCapacityGPM = 1.445
	cfg.PrimaryUnvalvedGPM = 0.0 // fully modulated header
	cfg.QuenchPID.MinOutput = 0.35
	cfg.Safety.MinWaterFlow = GPMToCubicMetersPerSec(0.665)
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected ControlConfig.Validate to reject floor flow (0.35*1.445=0.506 GPM) < Safety.MinWaterFlow (0.665 GPM)")
	}
	cfg.QuenchPID.MinOutput = 0.58 // 0.58 * 1.445 = 0.838 GPM > 0.665 GPM
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid ControlConfig with MinOutput=0.58, got: %v", err)
	}
}

func TestSafetyLimitsBounded(t *testing.T) {
	base := DefaultSafetyLimits()
	if err := base.Validate(); err != nil {
		t.Fatalf("DefaultSafetyLimits should validate: %v", err)
	}

	// +1 ULP / +1e-6 K IEEE-754 rounding tolerance on 200.0 F must validate (matching example JSON).
	ulp := base
	ulp.MaxQuenchOutletTemp = FahrenheitToKelvin(200.0) + 1e-6
	if err := ulp.Validate(); err != nil {
		t.Fatalf("expected +1e-6 K tolerance at 200.0 F to validate: %v", err)
	}

	// Exceeding 200.0 F CPVC equipment rating must fail.
	overTemp := base
	overTemp.MaxQuenchOutletTemp = FahrenheitToKelvin(201.0)
	if err := overTemp.Validate(); err == nil {
		t.Fatal("expected MaxQuenchOutletTemp=201 F (> 200 F CPVC ceiling) to fail validation")
	}

	// MinWaterFlow < 0.05 GPM must fail.
	lowFlow := base
	lowFlow.MinWaterFlow = GPMToCubicMetersPerSec(0.02)
	if err := lowFlow.Validate(); err == nil {
		t.Fatal("expected MinWaterFlow=0.02 GPM (< 0.05 GPM) to fail validation")
	}

	// SensorFaultTimeout > 5m must fail.
	longTimeout := base
	longTimeout.SensorFaultTimeout = 6 * time.Minute
	if err := longTimeout.Validate(); err == nil {
		t.Fatal("expected SensorFaultTimeout=6m (> 5m) to fail validation")
	}

	// MaxDraftMagnitudePa > 5.0 inWC must fail.
	hugeDraft := base
	hugeDraft.MaxDraftMagnitudePa = InWCToPascal(5.5)
	if err := hugeDraft.Validate(); err == nil {
		t.Fatal("expected MaxDraftMagnitudePa=5.5 inWC (> 5.0 inWC) to fail validation")
	}

	// Negative delay/transit timers must fail.
	negDelay := base
	negDelay.LossOfDraftDelay = -time.Second
	if err := negDelay.Validate(); err == nil {
		t.Fatal("expected negative LossOfDraftDelay to fail validation")
	}
	negTransit := base
	negTransit.DamperOpenTransitTimeout = -time.Second
	if err := negTransit.Validate(); err == nil {
		t.Fatal("expected negative DamperOpenTransitTimeout to fail validation")
	}
}

func TestFuelSaltPartitionWallFilmAndValveFlowHelpers(t *testing.T) {
	// 1. IsSolidDirtyFuel and DefaultFuelSulfurPct across all fuel constants.
	dirtyFuels := []string{FuelCoal, FuelCoalSalt, FuelPeat, FuelPeatSalt, FuelBiomassAg, FuelBiomassAgSalt}
	for _, f := range dirtyFuels {
		if !IsSolidDirtyFuel(f) || DefaultFuelSulfurPct(f) <= 0 {
			t.Errorf("expected IsSolidDirtyFuel=true and sulfur > 0 for %s", f)
		}
	}
	for _, f := range []string{FuelWood, FuelWoodSalt, FuelGas, FuelGasSalt, "unknown"} {
		if IsSolidDirtyFuel(f) || DefaultFuelSulfurPct(f) != 0 {
			t.Errorf("expected IsSolidDirtyFuel=false and sulfur=0 for %s", f)
		}
	}

	// 2. EffectiveHeatLoadWattsPerCuFt and EffectiveVenturiWallFilmFraction branches.
	in := DefaultSaltKilnInput()
	if in.EffectiveHeatLoadWattsPerCuFt() != RefHardBrickWattsPerCuFt {
		t.Errorf("hard brick heat load mismatch")
	}
	in.KilnConstruction = KilnConstructionSoftBrick
	if in.EffectiveHeatLoadWattsPerCuFt() != RefSoftBrickWattsPerCuFt {
		t.Errorf("soft brick heat load mismatch")
	}
	in.KilnConstruction = KilnConstructionCeramicFiber
	if in.EffectiveHeatLoadWattsPerCuFt() != RefCeramicFiberWattsPerCuFt {
		t.Errorf("ceramic fiber heat load mismatch")
	}
	in.CustomHeatLoadWattsPerCuFt = 3600.0
	if in.EffectiveHeatLoadWattsPerCuFt() != 3600.0 {
		t.Errorf("custom heat load override mismatch")
	}

	if in.EffectiveVenturiWallFilmFraction(0.044) <= DefaultVenturiWallFilmFraction {
		t.Errorf("expected elevated McCoy-Hanratty wall film (> %.2f) for <5.33 cm throat hitting 8 cm min length, got %.4f",
			DefaultVenturiWallFilmFraction, in.EffectiveVenturiWallFilmFraction(0.044))
	}
	if !almostEqual(in.EffectiveVenturiWallFilmFraction(0.08), DefaultVenturiWallFilmFraction, 1e-4) {
		t.Errorf("expected default %.2f wall film at L_t/D_t = 1.5 (D_t >= 5.33 cm), got %.4f",
			DefaultVenturiWallFilmFraction, in.EffectiveVenturiWallFilmFraction(0.08))
	}
	in.VenturiWallFilmFraction = 0.28
	if in.EffectiveVenturiWallFilmFraction(0.044) != 0.28 {
		t.Errorf("explicit VenturiWallFilmFraction override mismatch")
	}
	in.VenturiZeroWallFilm = true
	if in.EffectiveVenturiWallFilmFraction(0.044) != 0.0 {
		t.Errorf("expected 0.0 wall film when VenturiZeroWallFilm=true")
	}

	// 3. EffectiveSaltRateLbsPerHr, EffectiveSaltingWindowHours, EffectiveTotalSaltLbs, and EffectiveChlorineSplit.
	wIn := DefaultSaltKilnInput()
	wIn.SaltRateLbsPerHr = 0
	wIn.TotalSaltLbs = 6.0
	wIn.SaltingWindowHours = 3.0
	if err := wIn.Validate(); err != nil {
		t.Fatalf("valid window salt input failed Validate: %v", err)
	}
	if !almostEqual(wIn.EffectiveSaltRateLbsPerHr(), 2.0, 1e-9) ||
		!almostEqual(wIn.EffectiveSaltingWindowHours(2.0), 3.0, 1e-9) ||
		!almostEqual(wIn.EffectiveTotalSaltLbs(2.0), 6.0, 1e-9) {
		t.Errorf("window salt derivation mismatch")
	}

	bIn := DefaultSaltKilnInput()
	bIn.SaltRateLbsPerHr = 0
	bIn.SaltChargeMassLbs = 0.5
	bIn.SaltChargeIntervalMin = 15.0
	bIn.TotalSaltLbs = 6.0
	if err := bIn.Validate(); err != nil {
		t.Fatalf("valid batch salt input failed Validate: %v", err)
	}
	if !almostEqual(bIn.EffectiveSaltRateLbsPerHr(), 2.0, 1e-9) ||
		!almostEqual(bIn.EffectiveSaltingWindowHours(0), 3.0, 1e-9) {
		t.Errorf("batch salt derivation mismatch")
	}

	zIn := DefaultSaltKilnInput()
	zIn.SaltRateLbsPerHr = 0
	if zIn.EffectiveSaltRateLbsPerHr() != 0 || zIn.EffectiveTotalSaltLbs(3.0) != 0 ||
		zIn.EffectiveSaltingWindowHours(0) != DefaultSaltingWindowHours {
		t.Errorf("zero salt fallback mismatch")
	}

	// Chlorine split auto-derivation & validation errors.
	onlyHCl := DefaultSaltKilnInput()
	onlyHCl.SaltToHClFraction = 0.40
	onlyHCl.SaltRetainedFraction = 0.10
	if err := onlyHCl.Validate(); err != nil {
		t.Fatalf("onlyHCl Validate: %v", err)
	}
	fH, fF, fR := onlyHCl.EffectiveChlorineSplit()
	if !almostEqual(fH, 0.40, 1e-9) || !almostEqual(fF, 0.50, 1e-9) || !almostEqual(fR, 0.10, 1e-9) {
		t.Errorf("onlyHCl split = (%.3f, %.3f, %.3f)", fH, fF, fR)
	}

	onlyFume := DefaultSaltKilnInput()
	onlyFume.SaltToFumeFraction = 0.85
	if err := onlyFume.Validate(); err != nil {
		t.Fatalf("onlyFume Validate: %v", err)
	}
	fH2, fF2, _ := onlyFume.EffectiveChlorineSplit()
	if !almostEqual(fH2, 0.15, 1e-9) || !almostEqual(fF2, 0.85, 1e-9) {
		t.Errorf("onlyFume split = (%.3f, %.3f)", fH2, fF2)
	}

	// Validation rejection cases for salt partition & timing mismatches.
	badSplit := DefaultSaltKilnInput()
	badSplit.SaltToHClFraction = 0.40
	badSplit.SaltToFumeFraction = 0.40
	if err := badSplit.Validate(); err == nil {
		t.Error("expected Validate error when both hcl and fume specified but sum != 1")
	}
	overSplit := DefaultSaltKilnInput()
	overSplit.SaltToHClFraction = 0.70
	overSplit.SaltRetainedFraction = 0.50
	if err := overSplit.Validate(); err == nil {
		t.Error("expected Validate error when hcl + retained > 1")
	}
	noWin := DefaultSaltKilnInput()
	noWin.SaltRateLbsPerHr = 0
	noWin.TotalSaltLbs = 5.0
	if err := noWin.Validate(); err == nil {
		t.Error("expected Validate error when total_salt_lbs > 0 without window or rate")
	}
	mismatchWin := DefaultSaltKilnInput()
	mismatchWin.SaltRateLbsPerHr = 2.0
	mismatchWin.TotalSaltLbs = 10.0
	mismatchWin.SaltingWindowHours = 3.0
	if err := mismatchWin.Validate(); err == nil {
		t.Error("expected Validate error when salt_rate disagrees with total_salt/window")
	}
	halfBatch := DefaultSaltKilnInput()
	halfBatch.SaltChargeMassLbs = 0.5
	if err := halfBatch.Validate(); err == nil {
		t.Error("expected Validate error when salt_charge_mass_lbs > 0 without interval")
	}
	mismatchBatch := DefaultSaltKilnInput()
	mismatchBatch.SaltRateLbsPerHr = 2.0
	mismatchBatch.SaltChargeMassLbs = 1.0
	mismatchBatch.SaltChargeIntervalMin = 15.0
	if err := mismatchBatch.Validate(); err == nil {
		t.Error("expected Validate error when batch schedule disagrees with salt_rate")
	}

	// 4. ControlConfig FloorFlowGPM, FlowForValveCommand, and header validation branches.
	cfg := DefaultControlConfig()
	if cfg.FloorFlowGPM() != 0 || cfg.FlowForValveCommand(0.5) != 0 {
		t.Error("expected 0 GPM when HeaderCapacityGPM == 0")
	}
	cfg.DesignEvaporationGPM = 0.50
	cfg.HeaderCapacityGPM = 1.20
	cfg.PrimaryUnvalvedGPM = 0.70
	cfg.QuenchPID.MinOutput = 0.25
	cfg.Safety.MinWaterFlow = GPMToCubicMetersPerSec(0.58)
	if !almostEqual(cfg.FloorFlowGPM(), 0.70+0.25*0.50, 1e-9) {
		t.Errorf("FloorFlowGPM mismatch: %v", cfg.FloorFlowGPM())
	}
	if !almostEqual(cfg.FlowForValveCommand(-1.0), 0.70, 1e-9) ||
		!almostEqual(cfg.FlowForValveCommand(2.0), 1.20, 1e-9) {
		t.Error("FlowForValveCommand clamp mismatch")
	}
	cfg.QuenchSprayMode = QuenchSprayFixedOpenLoop
	if cfg.FloorFlowGPM() != 1.20 || cfg.FlowForValveCommand(0.1) != 1.20 {
		t.Error("FixedOpenLoop flow mismatch")
	}
	cfg.QuenchSprayMode = "bad_mode"
	if err := cfg.Validate(); err == nil {
		t.Error("expected Validate error on invalid QuenchSprayMode")
	}
	cfg.QuenchSprayMode = QuenchSprayPrimaryPlusTrim
	cfg.PrimaryUnvalvedGPM = 1.50
	if err := cfg.Validate(); err == nil {
		t.Error("expected Validate error when PrimaryUnvalvedGPM > HeaderCapacityGPM")
	}
	cfg.PrimaryUnvalvedGPM = 0.70
	cfg.Safety.MinWaterFlow = GPMToCubicMetersPerSec(0.45)
	if err := cfg.Validate(); err == nil {
		t.Error("expected Validate error when Safety.MinWaterFlow <= DesignEvaporationGPM")
	}

	// 5. Part 4 Science Review catalog & partition bounds (H1, H10):
	//    - Unseasoned brick 75/25 bound constants sum to 1.0
	//    - Gems FS-925 catalog differential <= 15% and standard brass polysulfone temp rating = 225 F
	//    - Low-flow switch guidance specifies Dwyer Series V6 Flotect
	if !almostEqual(UnseasonedBrickSaltToHClFraction+UnseasonedBrickSaltToFumeFraction, 1.0, 1e-9) ||
		UnseasonedBrickSaltToHClFraction != 0.25 {
		t.Errorf("unexpected unseasoned-brick partition constants: %.2f / %.2f",
			UnseasonedBrickSaltToHClFraction, UnseasonedBrickSaltToFumeFraction)
	}
	specLow := ComputeQuenchSpraySpec(0.22, QuenchSprayPrimaryPlusTrim)
	if specLow.CatalogSwitchFits || !strings.Contains(specLow.FormatSwitchDevice(), "Dwyer Series V6 Flotect") {
		t.Errorf("expected low-flow switch guidance to specify Dwyer Series V6 Flotect, got fits=%v dev=%q",
			specLow.CatalogSwitchFits, specLow.FormatSwitchDevice())
	}
	found925 := false
	for _, sw := range cotsFlowSwitchCatalog {
		if strings.HasPrefix(sw.Model, "Gems FS-925") {
			found925 = true
			if sw.MaxDifferentialFrac != 0.15 {
				t.Errorf("%s MaxDifferentialFrac = %.2f, want 0.15 per Gems datasheet", sw.Model, sw.MaxDifferentialFrac)
			}
			if sw.MaxTempF != 225.0 {
				t.Errorf("%s MaxTempF = %.1f, want 225.0 F (standard brass polysulfone piston)", sw.Model, sw.MaxTempF)
			}
		}
	}
	if !found925 {
		t.Error("expected Gems FS-925 entries in cotsFlowSwitchCatalog")
	}
}

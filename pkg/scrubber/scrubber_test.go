package scrubber

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

type scrubberOracleFixtures struct {
	ErgunPackedBed []struct {
		DpM     float64 `json:"dp_m"`
		Voidage float64 `json:"voidage"`
		VsMS    float64 `json:"vs_m_s"`
		RhoKgM3 float64 `json:"rho_kg_m3"`
		MuPaS   float64 `json:"mu_Pa_s"`
		LM      float64 `json:"L_m"`
		DPPa    float64 `json:"dP_Pa"`
	} `json:"ergun_packed_bed"`
	CalvertVenturi []struct {
		MuGPaS        float64 `json:"mu_g_Pa_s"`
		DDropletM     float64 `json:"d_droplet_m"`
		VThroatMS     float64 `json:"v_throat_m_s"`
		RhoPKgM3      float64 `json:"rho_p_kg_m3"`
		LG            float64 `json:"L_G"`
		RhoLKgM3      float64 `json:"rho_L_kg_m3"`
		FCalvert      float64 `json:"f_calvert"`
		MeanFreePathM float64 `json:"mean_free_path_m"`
		D50M          float64 `json:"d50_m"`
	} `json:"calvert_venturi"`
	YungCalvertFiniteThroat []struct {
		DParticleM    float64 `json:"d_particle_m"`
		ThroatLenM    float64 `json:"throat_len_m"`
		MuGPaS        float64 `json:"mu_g_Pa_s"`
		RhoGKgM3      float64 `json:"rho_g_kg_m3"`
		DDropletM     float64 `json:"d_droplet_m"`
		VThroatMS     float64 `json:"v_throat_m_s"`
		RhoPKgM3      float64 `json:"rho_p_kg_m3"`
		LG            float64 `json:"L_G"`
		RhoLKgM3      float64 `json:"rho_L_kg_m3"`
		FCalvert      float64 `json:"f_calvert"`
		MeanFreePathM float64 `json:"mean_free_path_m"`
		Penetration   float64 `json:"penetration"`
		D50M          float64 `json:"d50_m"`
	} `json:"yung_calvert_finite_throat"`
	OndaMassTransfer []struct {
		GasMassFluxKgM2S    float64 `json:"gas_mass_flux_kg_m2_s"`
		GasMolarFluxMolM2S  float64 `json:"gas_molar_flux_mol_m2_s"`
		LiquidMassFluxKgM2S float64 `json:"liquid_mass_flux_kg_m2_s"`
		RhoGas              float64 `json:"rho_gas"`
		MuGas               float64 `json:"mu_gas"`
		DGasM2S             float64 `json:"d_gas_m2_s"`
		TempK               float64 `json:"temp_K"`
		PressurePa          float64 `json:"pressure_Pa"`
		RhoLiquid           float64 `json:"rho_liquid"`
		MuLiquid            float64 `json:"mu_liquid"`
		SigmaLiquid         float64 `json:"sigma_liquid"`
		SigmaCritical       float64 `json:"sigma_critical"`
		SpecificAreaM2M3    float64 `json:"specific_area_m2_m3"`
		NominalPackDiamM    float64 `json:"nominal_pack_diam_m"`
		YHClIn              float64 `json:"y_hcl_in"`
		YHClOut             float64 `json:"y_hcl_out"`
		WettedFrac          float64 `json:"wetted_frac"`
		KGMolM2SPa          float64 `json:"k_g_mol_m2_s_Pa"`
		HTUGM               float64 `json:"htu_g_m"`
	} `json:"onda_mass_transfer"`
	VerhoffBancheroAcidDewpoint []struct {
		YH2O       float64 `json:"y_h2o"`
		YSO2       float64 `json:"y_so2"`
		PressurePa float64 `json:"pressure_Pa"`
		DewPointF  float64 `json:"dew_point_F"`
	} `json:"verhoff_banchero_acid_dewpoint"`
	AMCAFE1600StandardAir []struct {
		ActualSP          float64 `json:"actual_sp"`
		GasDensityRatio   float64 `json:"gas_density_ratio"`
		InletSP           float64 `json:"inlet_sp"`
		Atm               float64 `json:"atm"`
		InletDensityRatio float64 `json:"inlet_density_ratio"`
		StdSP             float64 `json:"std_sp"`
	} `json:"amca_fe1600_standard_air"`
}

func loadScrubberOracle(t *testing.T) scrubberOracleFixtures {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "oracle_fixtures.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read oracle fixtures %s: %v", path, err)
	}
	var fx scrubberOracleFixtures
	if err := json.Unmarshal(data, &fx); err != nil {
		t.Fatalf("unmarshal oracle fixtures: %v", err)
	}
	return fx
}

func relErr(got, want float64) float64 {
	if want == 0 {
		return math.Abs(got - want)
	}
	return math.Abs(got-want) / math.Abs(want)
}

func TestErgunAgainstOracle(t *testing.T) {
	fx := loadScrubberOracle(t)
	const maxRelTol = 1e-6

	for _, c := range fx.ErgunPackedBed {
		t.Run(fmt.Sprintf("vs=%.1fm_s", c.VsMS), func(t *testing.T) {
			dp, err := ErgunPressureDrop(c.DpM, c.Voidage, c.VsMS, c.RhoKgM3, c.MuPaS, c.LM)
			if err != nil {
				t.Fatalf("ErgunPressureDrop: %v", err)
			}
			if r := relErr(float64(dp), c.DPPa); r > maxRelTol {
				t.Errorf("Ergun dP = %.12g Pa, want %.12g Pa (relErr=%.3e > %.1e)", dp, c.DPPa, r, maxRelTol)
			}
		})
	}
}

func TestCalvertD50AgainstOracle(t *testing.T) {
	fx := loadScrubberOracle(t)
	const maxRelTol = 1e-6

	for _, c := range fx.CalvertVenturi {
		t.Run(fmt.Sprintf("v=%.0f_LG=%.4f", c.VThroatMS, c.LG), func(t *testing.T) {
			d50, err := CalvertCutDiameter(
				c.MuGPaS, c.DDropletM, c.VThroatMS, c.RhoPKgM3,
				c.LG, c.RhoLKgM3, c.FCalvert, c.MeanFreePathM,
			)
			if err != nil {
				t.Fatalf("CalvertCutDiameter: %v", err)
			}
			if r := relErr(d50, c.D50M); r > maxRelTol {
				t.Errorf("Calvert d50 = %.12g m, want %.12g m (relErr=%.3e > %.1e)", d50, c.D50M, r, maxRelTol)
			}
			// Verify Pt(d50) == 0.5.
			pt := CalvertPenetration(d50, c.MuGPaS, c.DDropletM, c.VThroatMS, c.RhoPKgM3, c.LG, c.RhoLKgM3, c.FCalvert, c.MeanFreePathM)
			if math.Abs(pt-0.5) > 1e-9 {
				t.Errorf("Pt(d50) = %.12f, want 0.5", pt)
			}
		})
	}
}

func TestCalvertFSmallXStability(t *testing.T) {
	// Ensure small-x Taylor branch is smooth, negative, finite, and matches direct log1p at boundary u = 0.05.
	const f = 0.5
	kpTiny := 1e-10
	fTiny := CalvertF(kpTiny, f)
	if math.IsNaN(fTiny) || math.IsInf(fTiny, 0) || fTiny >= 0 {
		t.Fatalf("CalvertF(1e-10, 0.5) = %v, expected finite negative value", fTiny)
	}

	// Continuity across u = 0.05 (x = 0.035, kp = 0.07).
	kpBelow := 0.069999999
	kpAbove := 0.070000001
	fBelow := CalvertF(kpBelow, f)
	fAbove := CalvertF(kpAbove, f)
	if r := relErr(fBelow, fAbove); r > 1e-6 {
		t.Errorf("CalvertF discontinuity at Taylor boundary: below=%.12g, above=%.12g (rel=%.3e)", fBelow, fAbove, r)
	}
}

func TestVenturiDropletAccelFactor(t *testing.T) {
	// 24 cu.ft. reference case: L_t = 0.08 m, d_d = 50 um, v_t = 70 m/s, rho_g = 0.806, rho_L = 998.2, mu_g = 1.54e-5.
	beta := VenturiDropletAccelFactor(0.08, 50e-6, 70.0, 0.806, 998.2, 1.54e-5)
	if beta < 0.70 || beta > 0.75 {
		t.Errorf("VenturiDropletAccelFactor(ref) = %.4f, want in [0.70, 0.75]", beta)
	}
	// Longer throat must accelerate droplets further (monotonically increasing, bounded <= 1.0).
	betaLong := VenturiDropletAccelFactor(0.15, 50e-6, 70.0, 0.806, 998.2, 1.54e-5)
	if betaLong <= beta || betaLong > 1.0 {
		t.Errorf("expected beta(0.15m)=%.4f in (%.4f, 1.0]", betaLong, beta)
	}
	// Larger droplets accelerate less over the same throat length.
	betaCoarse := VenturiDropletAccelFactor(0.08, 109e-6, 70.0, 0.806, 998.2, 1.54e-5)
	if betaCoarse >= beta || betaCoarse <= 0 {
		t.Errorf("expected beta(109um)=%.4f in (0, %.4f)", betaCoarse, beta)
	}
}

func TestDefault24CuFtWoodSaltKilnDesign(t *testing.T) {
	d := NewDesigner()
	input := model.DefaultSaltKilnInput()
	design, err := d.Design(input)
	if err != nil {
		t.Fatalf("Design(DefaultSaltKilnInput): %v", err)
	}

	// 1. Gas compositions normalized.
	for name, g := range map[string]model.GasComposition{
		"inlet":    design.InletGas,
		"quenched": design.QuenchedGas,
		"outlet":   design.OutletGas,
	} {
		if math.Abs(g.SumMoleFractions()-1.0) > 1e-9 {
			t.Errorf("%s mole fraction sum = %.12f, want 1.0", name, g.SumMoleFractions())
		}
		if g.VolumetricFlow <= 0 || g.Density <= 0 || g.Viscosity <= 0 {
			t.Errorf("%s invalid thermophysical state: Q=%v, rho=%v, mu=%v", name, g.VolumetricFlow, g.Density, g.Viscosity)
		}
	}

	// 2. Stage 1 Quench checks.
	if design.Quench.OutletTemp >= model.DefaultSafetyLimits().MaxQuenchOutletTemp {
		t.Errorf("quench outlet %.2f K >= CPVC limit %.2f K", design.Quench.OutletTemp, model.DefaultSafetyLimits().MaxQuenchOutletTemp)
	}
	if design.Quench.TotalSprayWaterGPM <= design.Quench.EvaporatedWaterGPM {
		t.Errorf("total spray (%.3f GPM) must exceed evaporated (%.3f GPM)", design.Quench.TotalSprayWaterGPM, design.Quench.EvaporatedWaterGPM)
	}

	// 3. Stage 2 Venturi checks: NaCl d50 > WoodAsh d50 (since rho_wood_ash = 2400 > rho_nacl = 2160).
	if design.Venturi.CutDiameterD50 <= design.Venturi.WoodAshCutDiameterD50 {
		t.Errorf("expected NaCl d50 (%.4f um) > wood ash d50 (%.4f um)", design.Venturi.CutDiameterD50Microns, design.Venturi.WoodAshCutDiameterD50Microns)
	}
	if len(design.Venturi.EfficiencyCurve) < 10 {
		t.Errorf("expected >= 10 points on efficiency curve, got %d", len(design.Venturi.EfficiencyCurve))
	}
	var prevAsh, prevNaCl float64
	for _, pt := range design.Venturi.EfficiencyCurve {
		if pt.WoodAshEfficiency < 0 || pt.WoodAshEfficiency > 1 || pt.NaClFumeEfficiency < 0 || pt.NaClFumeEfficiency > 1 {
			t.Errorf("efficiency point out of [0, 1] at %.2f um: ash=%v, nacl=%v", pt.ParticleDiameterMicrons, pt.WoodAshEfficiency, pt.NaClFumeEfficiency)
		}
		if pt.WoodAshEfficiency < prevAsh || pt.NaClFumeEfficiency < prevNaCl {
			t.Errorf("efficiency curve not monotonic at %.2f um", pt.ParticleDiameterMicrons)
		}
		prevAsh = pt.WoodAshEfficiency
		prevNaCl = pt.NaClFumeEfficiency
	}
	if design.Venturi.OverallWoodAshEfficiency <= 0 || design.Venturi.OverallWoodAshEfficiency > 1 {
		t.Errorf("OverallWoodAshEfficiency out of (0, 1]: %v", design.Venturi.OverallWoodAshEfficiency)
	}
	if design.Venturi.OverallNaClFumeEfficiency <= 0 || design.Venturi.OverallNaClFumeEfficiency > 1 {
		t.Errorf("OverallNaClFumeEfficiency out of (0, 1]: %v", design.Venturi.OverallNaClFumeEfficiency)
	}
	// A2: Yung-Calvert (1977) throat droplet acceleration gives ~18.5-19.5 inWC for 50 um droplet / 80 mm throat.
	if design.Venturi.PressureDropInWC < 17.5 || design.Venturi.PressureDropInWC > 20.5 {
		t.Errorf("Venturi PressureDropInWC = %.2f, want realistic Yung-Calvert band [17.5, 20.5] inWC", design.Venturi.PressureDropInWC)
	}

	// 4. Stage 3 Packed-Bed checks: flooding <= 75% (0..100 scale), HCl removal >= 0.98 (0..1 scale).
	if design.PackedBed.PercentOfFlood <= 0 || design.PackedBed.PercentOfFlood > 75.0 {
		t.Errorf("PercentOfFlood = %.2f%%, must be in (0, 75.0]", design.PackedBed.PercentOfFlood)
	}
	// A1: Irrigated Sauter-diameter Ergun bed dP across 1.05-1.50 m Onda/GPDC bed (~1.2-2.3 inWC).
	bedDPInWC := design.PackedBed.BedPressureDrop.InWC()
	if bedDPInWC < 1.20 || bedDPInWC > 2.30 {
		t.Errorf("PackedBed BedPressureDrop = %.3f inWC, want GPDC irrigated band [1.20, 2.30] inWC", bedDPInWC)
	}
	if design.PackedBed.HClRemovalEfficiency < 0.98 || design.PackedBed.HClRemovalEfficiency > 1.0 {
		t.Errorf("HClRemovalEfficiency = %.4f, must be in [0.98, 1.0]", design.PackedBed.HClRemovalEfficiency)
	}
	if relErr(float64(design.PackedBed.PackingHeight), design.PackedBed.NTU*float64(design.PackedBed.HTU)) > 1e-9 {
		t.Errorf("PackingHeight (%v) != NTU (%v) * HTU (%v)", design.PackedBed.PackingHeight, design.PackedBed.NTU, design.PackedBed.HTU)
	}
	if design.PackedBed.NaHCO3ConsumptionKgPerHr <= 0 {
		t.Errorf("NaHCO3ConsumptionKgPerHr must be > 0 for salt kiln, got %v", design.PackedBed.NaHCO3ConsumptionKgPerHr)
	}

	// 5. Stage 4 Blower contract checks: NO double-counting demister, positive kiln draft magnitude,
	// signed negative echo in TargetKilnDraftInWC, Efficiency on (0, 1].
	b := design.Blower
	if b.Breakdown.PackedBed != design.PackedBed.BedPressureDrop {
		t.Errorf("Breakdown.PackedBed (%v) != PackedBed.BedPressureDrop (%v) — possible demister double-count", b.Breakdown.PackedBed, design.PackedBed.BedPressureDrop)
	}
	if b.Breakdown.Demister != design.PackedBed.DemisterPressureDrop {
		t.Errorf("Breakdown.Demister (%v) != PackedBed.DemisterPressureDrop (%v)", b.Breakdown.Demister, design.PackedBed.DemisterPressureDrop)
	}
	if b.Breakdown.KilnDraft <= 0 {
		t.Errorf("Breakdown.KilnDraft must be positive draw magnitude, got %v", b.Breakdown.KilnDraft)
	}
	if b.TargetKilnDraftInWC != input.TargetKilnDraftInWC {
		t.Errorf("Blower.TargetKilnDraftInWC = %v, want signed echo %v", b.TargetKilnDraftInWC, input.TargetKilnDraftInWC)
	}
	if math.Abs(float64(b.Breakdown.TotalPa()-b.TotalStaticPressure)) > 1e-9 {
		t.Errorf("Breakdown.TotalPa() (%v) != TotalStaticPressure (%v)", b.Breakdown.TotalPa(), b.TotalStaticPressure)
	}
	if b.Efficiency <= 0 || b.Efficiency > 1.0 {
		t.Errorf("Blower.Efficiency = %v, must be on (0, 1]", b.Efficiency)
	}
	if b.RecommendedMotorHP < b.ShaftPowerHP {
		t.Errorf("RecommendedMotorHP (%v) < ShaftPowerHP (%v)", b.RecommendedMotorHP, b.ShaftPowerHP)
	}
	// Combined A1+A2 realistic 24 cu.ft. total static pressure (~20.5-22.5 inWC) and motor (2.0-3.0 HP).
	if b.TotalStaticPressureInWC < 20.0 || b.TotalStaticPressureInWC > 23.0 {
		t.Errorf("Blower TotalStaticPressureInWC = %.2f, want realistic band [20.0, 23.0] inWC", b.TotalStaticPressureInWC)
	}
	if b.RecommendedMotorHP < 2.0 || b.RecommendedMotorHP > 3.0 {
		t.Errorf("Blower RecommendedMotorHP = %.2f HP, want [2.0, 3.0] HP", b.RecommendedMotorHP)
	}
	if len(b.FanCurve) < 10 || len(b.SystemCurve) != len(b.FanCurve) {
		t.Errorf("unexpected fan/system curve lengths: %d / %d", len(b.FanCurve), len(b.SystemCurve))
	}

	// A4: Verify exact 2400 F reference temperature scaling (1588.7056 - 293.15 K).
	wantRefDeltaT := float64(model.FahrenheitToKelvin(2400.0)) - 293.15
	if math.Abs(refPeakDeltaTK-wantRefDeltaT) > 1e-12 {
		t.Errorf("refPeakDeltaTK = %.12f, want %.12f", refPeakDeltaTK, wantRefDeltaT)
	}

	// 6. Envelope dimensions positive.
	if design.Envelope.Length <= 0 || design.Envelope.Width <= 0 || design.Envelope.Height <= 0 || design.Envelope.FootprintArea <= 0 {
		t.Errorf("invalid envelope dimensions: %+v", design.Envelope)
	}
}

func TestAllFuelTypesAndAutoDroplet(t *testing.T) {
	d := NewDesigner()
	fuels := []struct {
		fuel     string
		saltRate float64
		hasSO2   bool
	}{
		{model.FuelWoodSalt, 2.0, false},
		{model.FuelWood, 0.0, false},
		{model.FuelGasSalt, 1.5, false},
		{model.FuelGas, 0.0, false},
		{model.FuelCoalSalt, 2.0, true},
		{model.FuelCoal, 0.0, true},
		{model.FuelPeatSalt, 1.5, true},
		{model.FuelPeat, 0.0, true},
		{model.FuelBiomassAgSalt, 1.5, true},
		{model.FuelBiomassAg, 0.0, true},
		{"", 2.0, false}, // Empty defaults to wood_salt
	}

	for _, tc := range fuels {
		t.Run("fuel_"+tc.fuel, func(t *testing.T) {
			in := model.DefaultSaltKilnInput()
			in.FuelType = tc.fuel
			in.SaltRateLbsPerHr = tc.saltRate
			in.VenturiDropletDiameter = 0 // Exercise Nukiyama-Tanasawa auto droplet sizing.

			des, err := d.Design(in)
			if err != nil {
				t.Fatalf("Design(%q): %v", tc.fuel, err)
			}
			if des.Venturi.DropletDiameter <= 0 {
				t.Errorf("auto droplet diameter must be > 0, got %v", des.Venturi.DropletDiameter)
			}
			if des.PackedBed.PercentOfFlood > 75.0 {
				t.Errorf("PercentOfFlood = %.2f > 75.0", des.PackedBed.PercentOfFlood)
			}
			if tc.saltRate == 0 && !tc.hasSO2 && des.PackedBed.NaHCO3ConsumptionKgPerHr != 0 {
				t.Errorf("expected 0 NaHCO3 consumption for clean salt_rate=0 fuel %q, got %v", tc.fuel, des.PackedBed.NaHCO3ConsumptionKgPerHr)
			}
			if tc.hasSO2 && des.PackedBed.SO2InletPPM <= 0 {
				t.Errorf("expected SO2InletPPM > 0 for solid sulfur fuel %q", tc.fuel)
			}
		})
	}

	// Verify Verhoff-Banchero H2SO4 dew point is evaluated on pre-quench flue gas (~285 F for 2% S coal, NOT >305 F saturated gas),
	// and verify sub-atmospheric 66.8 kPa altitude lowers adiabatic quench T_sat below 170 F.
	coalIn := model.DefaultSaltKilnInput()
	coalIn.FuelType = model.FuelCoal
	coalIn.SaltRateLbsPerHr = 0
	coalDes, err := d.Design(coalIn)
	if err != nil {
		t.Fatalf("coal design: %v", err)
	}
	if coalDes.PackedBed.SulfurAcidDewPointF < 265.0 || coalDes.PackedBed.SulfurAcidDewPointF > 300.0 {
		t.Errorf("coal pre-quench SulfurAcidDewPointF = %.1f F, want in [265, 300] F", coalDes.PackedBed.SulfurAcidDewPointF)
	}

	altIn := model.DefaultSaltKilnInput()
	altIn.AmbientPressurePa = 66800.0 // Cusco 3,400 m
	altDes, err := d.Design(altIn)
	if err != nil {
		t.Fatalf("altitude design: %v", err)
	}
	if altDes.Quench.OutletTemp.Fahrenheit() >= 170.0 {
		t.Errorf("expected Cusco 66.8 kPa quench T_sat < 170 F, got %.1f F", altDes.Quench.OutletTemp.Fahrenheit())
	}
}

func TestDesignInputValidationErrors(t *testing.T) {
	d := NewDesigner()

	cases := []struct {
		name   string
		mutate func(*model.DesignInput)
	}{
		{"zero_volume", func(in *model.DesignInput) { in.KilnVolumeCuFt = 0 }},
		{"nan_temp", func(in *model.DesignInput) { in.PeakExitTempF = math.NaN() }},
		{"positive_draft", func(in *model.DesignInput) { in.TargetKilnDraftInWC = 0.05 }},
		{"bad_fuel", func(in *model.DesignInput) { in.FuelType = "plutonium" }},
		{"zero_packing_factor", func(in *model.DesignInput) { in.PackingFactor = 0 }},
		{"invalid_hcl_target", func(in *model.DesignInput) { in.TargetHClRemoval = 1.0 }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := model.DefaultSaltKilnInput()
			tc.mutate(&in)
			if _, err := d.Design(in); err == nil {
				t.Errorf("expected validation error for %s, got nil", tc.name)
			}
		})
	}
}

func TestVerhoffBancheroDewPointReference(t *testing.T) {
	// Zero SO2 returns 0.0 F.
	zeroGas := model.GasComposition{Pressure: model.StandardPressurePa, H2O: 0.06, SO2: 0}
	if got := ComputeSulfurAcidDewPointF(zeroGas); got != 0 {
		t.Fatalf("ComputeSulfurAcidDewPointF(SO2=0) = %.2f, want 0", got)
	}

	// Verhoff & Banchero (1974) reference points assuming 1.5% SO2->SO3 oxidation.
	cases := []struct {
		name     string
		pressure model.Pascal
		yH2O     float64
		ySO2     float64
		wantDewF float64
	}{
		{"sea_level_101325Pa", 101325.0, 0.06, 0.0015, 285.23},
		{"cusco_66800Pa", 66800.0, 0.06, 0.0015, 270.22},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gas := model.GasComposition{
				Pressure: tc.pressure,
				H2O:      tc.yH2O,
				SO2:      tc.ySO2,
			}
			got := ComputeSulfurAcidDewPointF(gas)
			if math.Abs(got-tc.wantDewF) > 0.2 {
				t.Errorf("ComputeSulfurAcidDewPointF(%s) = %.2f F, want %.2f F", tc.name, got, tc.wantDewF)
			}
		})
	}
}

func TestStdAirPressureFE1600Example5(t *testing.T) {
	// Aerovent / Twin City Fan Engineering Letter FE-1600, Example 5:
	// Standard-temperature air (DR_gas = 1.00) under -20 inWC fan-inlet suction, 22 inWC actual SP.
	drIn, spStd := StandardAirStaticPressure(22.0, 1.00, -20.0, AMCAStandardAtmosphereInWC)
	if math.Abs(drIn-0.951) > 0.001 {
		t.Errorf("FE-1600 Example 5 DR_inlet = %.4f, want 0.951 +/- 0.001", drIn)
	}
	if math.Abs(spStd-23.1) > 0.1 {
		t.Errorf("FE-1600 Example 5 SP_std = %.2f inWC, want 23.1 +/- 0.1 inWC", spStd)
	}
}

func TestStdAirPressureFE1600Example6(t *testing.T) {
	// Aerovent / Twin City Fan Engineering Letter FE-1600, Example 6:
	// Hot/elevated gas (DR_gas = 0.80) under -20 inWC fan-inlet suction, 22 inWC actual SP.
	drIn, spStd := StandardAirStaticPressure(22.0, 0.80, -20.0, AMCAStandardAtmosphereInWC)
	if math.Abs(drIn-0.761) > 0.001 {
		t.Errorf("FE-1600 Example 6 DR_inlet = %.4f, want 0.761 +/- 0.001", drIn)
	}
	if math.Abs(spStd-28.9) > 0.1 {
		t.Errorf("FE-1600 Example 6 SP_std = %.2f inWC, want 28.9 +/- 0.1 inWC", spStd)
	}
}

func TestStdAirPressureFE1600Example2(t *testing.T) {
	// Aerovent / Twin City Fan Engineering Letter FE-1600, Example 2:
	// Elevated-temperature gas (DR_gas = 1 / 1.53), actualSP = 3.0 inWC, zero inlet suction.
	_, spStd := StandardAirStaticPressure(3.0, 1.0/1.53, 0.0, AMCAStandardAtmosphereInWC)
	if math.Abs(spStd-4.59) > 0.01 {
		t.Errorf("FE-1600 Example 2 SP_std = %.3f inWC, want 4.59 +/- 0.01 inWC", spStd)
	}
	// Edge guard: non-positive actualSP or gasDensityRatio returns 0, 0.
	if dr, sp := StandardAirStaticPressure(0, 0.8, -10, 407); dr != 0 || sp != 0 {
		t.Errorf("expected 0, 0 for zero actualSP, got %.3f, %.3f", dr, sp)
	}
}

func TestBlowerStandardAirRatingReference(t *testing.T) {
	d := NewDesigner()
	res, err := d.Design(model.DefaultSaltKilnInput())
	if err != nil {
		t.Fatalf("Design(DefaultSaltKilnInput): %v", err)
	}
	// Default Onda (1968) 1.50 m packed bed + hot-sump Yung-Calvert finite-throat Venturi yields ~21.46 inWC hot gas / ~33.8 inWC standard air.
	if math.Abs(res.Blower.TotalStaticPressureInWC-21.46) > 0.15 {
		t.Errorf("TotalStaticPressureInWC = %.2f, want 21.46 +/- 0.15 inWC", res.Blower.TotalStaticPressureInWC)
	}
	if math.Abs(res.Blower.StandardAirStaticPressureInWC-33.8) > 0.2 {
		t.Errorf("StandardAirStaticPressureInWC = %.2f, want 33.8 +/- 0.2 inWC", res.Blower.StandardAirStaticPressureInWC)
	}
	if math.Abs(res.Blower.InletGasDensityKgM3-0.764) > 0.01 {
		t.Errorf("InletGasDensityKgM3 = %.3f, want 0.764 +/- 0.01 kg/m^3", res.Blower.InletGasDensityKgM3)
	}

	// Legacy empirical_cornell 1.05 m bed gives ~20.84 inWC hot gas / ~32.7 inWC standard air.
	empIn := model.DefaultSaltKilnInput()
	empIn.AbsorberHTUBasis = model.AbsorberHTUEmpiricalCornell
	empRes, err := d.Design(empIn)
	if err != nil {
		t.Fatalf("Design(empirical_cornell): %v", err)
	}
	if math.Abs(empRes.Blower.TotalStaticPressureInWC-20.84) > 0.15 || math.Abs(empRes.Blower.StandardAirStaticPressureInWC-32.74) > 0.2 {
		t.Errorf("empirical_cornell blower = %.2f hot / %.2f std air, want 20.84 / 32.74 inWC",
			empRes.Blower.TotalStaticPressureInWC, empRes.Blower.StandardAirStaticPressureInWC)
	}
}

func TestVenturiSingleDropletBasis(t *testing.T) {
	d := NewDesigner()
	in := model.DefaultSaltKilnInput()
	res, err := d.Design(in)
	if err != nil {
		t.Fatalf("Design: %v", err)
	}

	v := res.Venturi
	dDropM := float64(v.DropletDiameter)
	throatLen := float64(v.ThroatLength)
	lgRatio := v.LGRatio
	vThroat := float64(v.ThroatVelocity)
	muG := float64(res.QuenchedGas.Viscosity)
	rhoG := float64(res.QuenchedGas.Density)
	rhoL, _, _ := thermo.LiquidWaterProperties(res.QuenchedGas.Temperature)

	wantAsh := logNormalOverallEfficiency(1.5e-6, 2.0, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	})
	wantNaCl := logNormalOverallEfficiency(0.55e-6, 1.8, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	})
	wantSmoke := logNormalOverallEfficiency(0.30e-6, 1.75, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, lgRatio, rhoL, HydrophobicCalvertFactor, DefaultMeanFreePathM)
	})

	beta := VenturiDropletAccelFactor(throatLen, dDropM, vThroat, rhoG, rhoL, muG)
	wantDP := beta*rhoL*vThroat*vThroat*lgRatio + venturiDiffuserLossK*0.5*rhoG*vThroat*vThroat

	if math.Abs(v.OverallWoodAshEfficiency-wantAsh) > 1e-9 {
		t.Errorf("OverallWoodAshEfficiency = %.12f, want %.12f on single (dDrop, lgRatio) basis", v.OverallWoodAshEfficiency, wantAsh)
	}
	if math.Abs(v.OverallNaClFumeEfficiency-wantNaCl) > 1e-9 {
		t.Errorf("OverallNaClFumeEfficiency = %.12f, want %.12f on single (dDrop, lgRatio) basis", v.OverallNaClFumeEfficiency, wantNaCl)
	}
	if math.Abs(v.OverallWoodSmokePM25Efficiency-wantSmoke) > 1e-9 {
		t.Errorf("OverallWoodSmokePM25Efficiency = %.12f, want %.12f on single (dDrop, lgRatio) basis", v.OverallWoodSmokePM25Efficiency, wantSmoke)
	}
	if math.Abs(float64(v.PressureDrop)-wantDP) > 1e-9 {
		t.Errorf("PressureDrop = %.9f Pa, want %.9f Pa on single (dDrop, lgRatio) basis", v.PressureDrop, wantDP)
	}
}

func TestVenturiReferenceNumbersForChosenBasis(t *testing.T) {
	d := NewDesigner()

	// Configured 50 um fine_hydraulic_fog reference basis (DefaultSaltKilnInput) with Yung-Calvert finite-throat (L_t = 0.08 m).
	refIn := model.DefaultSaltKilnInput()
	refRes, err := d.Design(refIn)
	if err != nil {
		t.Fatalf("Design(refIn): %v", err)
	}
	if math.Abs(refRes.Venturi.DropletDiameter.Microns()-model.DefaultVenturiDropletMicrons) > 0.05 {
		t.Errorf("DropletDiameter = %.2f um, want %.1f um", refRes.Venturi.DropletDiameter.Microns(), model.DefaultVenturiDropletMicrons)
	}
	if math.Abs(refRes.Venturi.OverallNaClFumeEfficiency*100.0-70.9) > 1.0 {
		t.Errorf("OverallNaClFumeEfficiency = %.1f%%, want 70.9 +/- 1.0%%", refRes.Venturi.OverallNaClFumeEfficiency*100.0)
	}
	if math.Abs(refRes.Venturi.OverallWoodAshEfficiency*100.0-84.8) > 1.0 {
		t.Errorf("OverallWoodAshEfficiency = %.1f%%, want 84.8 +/- 1.0%%", refRes.Venturi.OverallWoodAshEfficiency*100.0)
	}
	if math.Abs(refRes.Venturi.OverallWoodSmokePM25Efficiency*100.0-32.2) > 1.0 {
		t.Errorf("OverallWoodSmokePM25Efficiency = %.1f%%, want 32.2 +/- 1.0%%", refRes.Venturi.OverallWoodSmokePM25Efficiency*100.0)
	}
	if math.Abs(refRes.Venturi.PressureDropInWC-18.50) > 0.10 {
		t.Errorf("PressureDropInWC = %.2f, want 18.50 +/- 0.10 inWC", refRes.Venturi.PressureDropInWC)
	}
	if refRes.Blower.RecommendedMotorHP != 2.0 {
		t.Errorf("RecommendedMotorHP = %.1f, want 2.0 HP", refRes.Blower.RecommendedMotorHP)
	}

	// Nukiyama-Tanasawa (1939) hot-sump (84.4 C) passive_throat_shear basis when VenturiDropletDiameter == 0 (~90.7 um).
	ntIn := model.DefaultSaltKilnInput()
	ntIn.VenturiDropletDiameter = 0
	ntRes, err := d.Design(ntIn)
	if err != nil {
		t.Fatalf("Design(ntIn): %v", err)
	}
	if math.Abs(ntRes.Venturi.DropletDiameter.Microns()-90.7) > 1.2 {
		t.Errorf("Hot-sump Nukiyama-Tanasawa DropletDiameter = %.1f um, want 90.7 +/- 1.2 um", ntRes.Venturi.DropletDiameter.Microns())
	}
	if math.Abs(ntRes.Venturi.PressureDropInWC-15.04) > 0.15 {
		t.Errorf("Hot-sump Nukiyama-Tanasawa PressureDropInWC = %.2f, want 15.04 +/- 0.15 inWC", ntRes.Venturi.PressureDropInWC)
	}
	if ntRes.Blower.RecommendedMotorHP != 1.5 && ntRes.Blower.RecommendedMotorHP != 2.0 {
		t.Errorf("Nukiyama-Tanasawa RecommendedMotorHP = %.1f, want 1.5 or 2.0 HP", ntRes.Blower.RecommendedMotorHP)
	}
}

func TestOndaWettedAreaAndHTUReference(t *testing.T) {
	// 1. Hot-sump liquid water properties at 20 C vs 84.37 C (357.52 K).
	rho20, mu20, sig20 := thermo.LiquidWaterProperties(model.CelsiusToKelvin(20.0))
	if math.Abs(rho20-998.2) > 0.5 || math.Abs(mu20-1.002e-3) > 2e-5 || math.Abs(sig20-0.0727) > 5e-4 {
		t.Fatalf("20 C water properties = (%.2f, %.6f, %.4f), want (~998.2, ~0.001002, ~0.0727)", rho20, mu20, sig20)
	}
	rho84, mu84, sig84 := thermo.LiquidWaterProperties(model.CelsiusToKelvin(84.37))
	if math.Abs(rho84-969.0) > 1.0 || math.Abs(mu84-3.33e-4) > 1.5e-5 || math.Abs(sig84-0.0619) > 1e-3 {
		t.Fatalf("84.37 C hot-sump water properties = (%.2f, %.6f, %.4f), want (~969.0, ~0.000333, ~0.0619)", rho84, mu84, sig84)
	}

	// 2. Brokaw (1969) polar Stockmayer + Blanc HCl diffusivity in 84.4 C 56%-steam flue gas vs EPA air-scaled.
	d := NewDesigner()
	centralIn := model.DefaultSaltKilnInput()
	centralRes, err := d.Design(centralIn)
	if err != nil {
		t.Fatalf("Design(onda_central): %v", err)
	}
	dBrokaw := centralRes.PackedBed.HClGasDiffusivityM2S
	dEPA := HClGasDiffusivityEPAAirScaled(centralRes.QuenchedGas.Temperature, centralRes.QuenchedGas.Pressure)
	if dBrokaw < 2.10e-5 || dBrokaw > 2.50e-5 {
		t.Errorf("Brokaw-Blanc HCl diffusivity at 84.4 C = %.4e m^2/s, want ~2.33e-5 m^2/s", dBrokaw)
	}
	if dBrokaw >= dEPA {
		t.Errorf("expected polar HCl-H2O Brokaw diffusivity (%.4e) < non-polar EPA air-scaled (%.4e)", dBrokaw, dEPA)
	}

	// 3. Onda wetted area fraction and HTU bands across onda_central, onda_plus30, empirical_cornell, and upstream credit.
	// Hydrophobic PP (sigma_c = 0.033 N/m vs hot water 0.0619 N/m) wets ~43% of a_t = 207 m^-1 -> HTU_G ~ 0.325 m,
	// whereas hydrophilic ceramic stoneware (sigma_c = 0.061 N/m) wets significantly more (> 55%).
	pb := centralRes.PackedBed
	if pb.WettedAreaFraction < 0.38 || pb.WettedAreaFraction > 0.52 {
		t.Errorf("Onda PP WettedAreaFraction = %.3f, want ~0.43 on hydrophobic 1\" PP Pall rings", pb.WettedAreaFraction)
	}
	ceramicIn := model.DefaultSaltKilnInput()
	ceramicIn.PackingName = `1" Unglazed Stoneware Ceramic Rings`
	ceramicIn.PackingVoidage = 0.74
	ceramicRes, err := d.Design(ceramicIn)
	if err != nil {
		t.Fatalf("Design(ceramic): %v", err)
	}
	if ceramicRes.PackedBed.WettedAreaFraction <= pb.WettedAreaFraction+0.12 {
		t.Errorf("expected hydrophilic stoneware a_w/a_t (%.3f) > hydrophobic PP (%.3f) + 0.12",
			ceramicRes.PackedBed.WettedAreaFraction, pb.WettedAreaFraction)
	}
	if float64(pb.HTUCentral) < 0.28 || float64(pb.HTUCentral) > 0.38 {
		t.Errorf("Onda HTUCentral = %.3f m, want ~0.325 m", pb.HTUCentral)
	}
	if math.Abs(float64(pb.HTUPlus30)-1.30*float64(pb.HTUCentral)) > 1e-6 {
		t.Errorf("HTUPlus30 (%.4f) != 1.30 * HTUCentral (%.4f)", pb.HTUPlus30, pb.HTUCentral)
	}
	if pb.HClOutletPlus30PPM <= pb.HClOutletCentralPPM {
		t.Errorf("expected +30%% maldistribution outlet (%.2f ppm) > central outlet (%.2f ppm)",
			pb.HClOutletPlus30PPM, pb.HClOutletCentralPPM)
	}

	plus30In := model.DefaultSaltKilnInput()
	plus30In.AbsorberHTUBasis = model.AbsorberHTUOndaPlus30
	plus30Res, err := d.Design(plus30In)
	if err != nil {
		t.Fatalf("Design(onda_plus30): %v", err)
	}
	if plus30Res.PackedBed.PackingHeight <= pb.PackingHeight {
		t.Errorf("expected onda_plus30 bed height (%.2f m) > onda_central (%.2f m)",
			plus30Res.PackedBed.PackingHeight, pb.PackingHeight)
	}

	creditIn := model.DefaultSaltKilnInput()
	creditIn.CreditUpstreamHClPreScrub = true
	creditRes, err := d.Design(creditIn)
	if err != nil {
		t.Fatalf("Design(CreditUpstreamHClPreScrub): %v", err)
	}
	if creditRes.PackedBed.UpstreamHClPreScrubEfficiency <= 0.25 {
		t.Errorf("expected positive Stage 2 alkaline pre-scrubbing efficiency > 25%%, got %.1f%%",
			creditRes.PackedBed.UpstreamHClPreScrubEfficiency*100.0)
	}
	if creditRes.PackedBed.PackingHeight >= pb.PackingHeight {
		t.Errorf("expected crediting Stage 2 pre-scrubbing to reduce Stage 3 bed height (%.2f m vs %.2f m)",
			creditRes.PackedBed.PackingHeight, pb.PackingHeight)
	}
}

func TestEPAAcidGasWorkedExample(t *testing.T) {
	// U.S. EPA Air Pollution Control Cost Manual (6th ed., EPA/452/B-02-001, Sec. 5.2 Ch. 1, Sec. 1.4.1):
	// 20,000 acfm air-HCl stream (rho_G = 0.0709 lb/ft^3 = 1.1357 kg/m^3), abscissa A = 0.045,
	// 2" ceramic Raschig rings (F_p = 65 ft^-1 = 213.255 m^-1), water (rho_L = 62.4 lb/ft^3 = 999.55 kg/m^3,
	// mu_L = 1.0 cP = 0.001 Pa*s), operating at f = 60% of flooding -> D ~ 8.74-8.90 ft (A_col ~ 60-62.5 ft^2).
	qGasM3S := float64(model.CFMToCubicMetersPerSec(20000.0))
	rhoG := 0.0709 * 16.018463
	rhoL := 62.4 * 16.018463
	gMassKgS := qGasM3S * rhoG
	aParam := 0.045
	lMassKgS := aParam * gMassKgS * math.Sqrt(rhoL/rhoG)
	fpSI := 65.0 / 0.3048

	vFlood, err := EPAFloodingVelocity(lMassKgS, gMassKgS, rhoG, rhoL, fpSI, 0.001)
	if err != nil {
		t.Fatalf("EPAFloodingVelocity: %v", err)
	}
	vOp := 0.60 * float64(vFlood)
	areaM2 := qGasM3S / vOp
	diamFt := model.Meters(math.Sqrt(4.0 * areaM2 / math.Pi)).Feet()
	if math.Abs(diamFt-8.85) > 0.20 {
		t.Errorf("EPA Sec. 5.2 Ch. 1 worked example diameter = %.2f ft, want 8.74-8.95 ft", diamFt)
	}
}

func TestFloodingCurvesTurtonLevaAndEPA(t *testing.T) {
	rhoG := 0.78
	rhoL := 998.2
	fp := 170.0
	muL := 0.001
	gMass := 0.15

	var prevTurton, prevEPA float64
	for i, lgMass := range []float64{0.8, 1.5, 3.0, 6.0, 12.0} {
		lMass := lgMass * gMass
		vT, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muL, model.FloodingCorrelationTurton)
		if err != nil {
			t.Fatalf("Turton flooding err: %v", err)
		}
		vE, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muL, model.FloodingCorrelationEPAEq1_19)
		if err != nil {
			t.Fatalf("EPA flooding err: %v", err)
		}
		if i > 0 {
			if float64(vT) >= prevTurton || float64(vE) >= prevEPA {
				t.Errorf("flooding velocity must decrease monotonically with L/G: L/G=%.1f vT=%.3f (prev %.3f) vE=%.3f (prev %.3f)",
					lgMass, vT, prevTurton, vE, prevEPA)
			}
		}
		// Across studio L/G ratios (0.8-6.0), Turton-Leva and EPA Eq. 1.19 agree within ~8%.
		if lgMass <= 6.0 && relErr(float64(vT), float64(vE)) > 0.08 {
			t.Errorf("L/G=%.1f: Turton (%.3f m/s) vs EPA Eq. 1.19 (%.3f m/s) differ by >8%%", lgMass, vT, vE)
		}
		prevTurton = float64(vT)
		prevEPA = float64(vE)
	}

	d := NewDesigner()
	in := model.DefaultSaltKilnInput()
	in.FloodingCorrelation = model.FloodingCorrelationEPAEq1_19
	res, err := d.Design(in)
	if err != nil {
		t.Fatalf("Design(epa_eq_1_19): %v", err)
	}
	if res.PackedBed.FloodingBasis != model.FloodingCorrelationEPAEq1_19 {
		t.Errorf("FloodingBasis = %q, want %q", res.PackedBed.FloodingBasis, model.FloodingCorrelationEPAEq1_19)
	}
}

func TestColumnToPackingRatioWarning(t *testing.T) {
	d := NewDesigner()
	defRes, err := d.Design(model.DefaultSaltKilnInput())
	if err != nil {
		t.Fatalf("Design default: %v", err)
	}
	if defRes.PackedBed.ColumnToPackingRatio >= 15.0 {
		t.Fatalf("expected reference 24 cu.ft. D/d_p < 15, got %.2f", defRes.PackedBed.ColumnToPackingRatio)
	}
	foundWarn := false
	for _, w := range defRes.Warnings {
		if strings.Contains(w, "COLUMN-TO-PACKING MALDISTRIBUTION WARNING") {
			foundWarn = true
			break
		}
	}
	if !foundWarn {
		t.Errorf("expected D/d_p < 15 maldistribution warning on 1\" rings in 11.8\" column, got: %v", defRes.Warnings)
	}

	// Switching to 1/2" (0.0127 m) packing raises D/d_p >= 20 >= 15 and clears the maldistribution warning.
	smallPackIn := model.DefaultSaltKilnInput()
	smallPackIn.PackingDiameter = model.InchesToMeters(0.5)
	smallPackIn.PackingFactor = 400.0
	smallRes, err := d.Design(smallPackIn)
	if err != nil {
		t.Fatalf("Design 0.5\" packing: %v", err)
	}
	if smallRes.PackedBed.ColumnToPackingRatio < 15.0 {
		t.Fatalf("expected 0.5\" packing D/d_p >= 15, got %.2f", smallRes.PackedBed.ColumnToPackingRatio)
	}
	for _, w := range smallRes.Warnings {
		if strings.Contains(w, "COLUMN-TO-PACKING MALDISTRIBUTION WARNING") {
			t.Errorf("unexpected D/d_p warning when D/d_p=%.1f >= 15: %s", smallRes.PackedBed.ColumnToPackingRatio, w)
		}
	}

	// Explicit PackingSpecificArea override must influence both Ergun BedPressureDrop and Onda HTU.
	hiAreaIn := model.DefaultSaltKilnInput()
	hiAreaIn.PackingSpecificArea = 310.0
	hiAreaRes, err := d.Design(hiAreaIn)
	if err != nil {
		t.Fatalf("Design PackingSpecificArea=310: %v", err)
	}
	if hiAreaRes.PackedBed.BedPressureDrop <= defRes.PackedBed.BedPressureDrop {
		t.Errorf("expected higher PackingSpecificArea (310 vs 207 m^-1) to increase Ergun BedPressureDrop (%.1f vs %.1f Pa)",
			hiAreaRes.PackedBed.BedPressureDrop, defRes.PackedBed.BedPressureDrop)
	}
}

func TestFiniteThroatConvergesAndOrdersDroplets(t *testing.T) {
	muG := 1.65e-5
	rhoG := 0.764
	rhoL := 969.0
	vTh := 70.0
	lg := 0.0012
	rhoP := float64(model.NaClParticleDensity)
	dp := 0.50e-6

	// 1. As throatLen -> +inf, finite-throat penetration converges to the Yung-Calvert infinite-throat asymptote.
	infPt := YungCalvertFiniteThroatPenetration(dp, math.Inf(1), muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	longPt := YungCalvertFiniteThroatPenetration(dp, 200.0, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	if math.Abs(longPt-infPt) > 1e-4 {
		t.Errorf("200 m throat penetration = %.6f, want infinite-throat asymptote %.6f", longPt, infPt)
	}

	// 2. Monotonic increase in efficiency with throat length (zero jump discontinuity across L = 2).
	var prevEff float64
	for i, lTh := range []float64{1e-6, 0.005, 0.02, 0.05, 0.08, 0.095, 0.10, 0.105, 0.25, 1.0, 10.0} {
		eff := YungCalvertFiniteThroatEfficiency(dp, lTh, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
		if i == 0 && eff > 0.015 {
			t.Errorf("expected ~0%% capture as L_t -> 0, got %.4f", eff)
		}
		if i > 0 && eff <= prevEff {
			t.Errorf("non-monotonic finite-throat efficiency at L_t=%.4f m: %.6f <= %.6f", lTh, eff, prevEff)
		}
		prevEff = eff
	}
	// Smoothness across L = 2 threshold: locate throatLen where DimensionlessThroatLength == 2.0.
	l1 := VenturiDimensionlessThroatLength(1.0, 50e-6, vTh, rhoG, rhoL, muG)
	ltAtL2 := 2.0 / l1
	effMinus := YungCalvertFiniteThroatEfficiency(dp, ltAtL2*0.999, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	effPlus := YungCalvertFiniteThroatEfficiency(dp, ltAtL2*1.001, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	if math.Abs(effPlus-effMinus) > 1e-3 {
		t.Errorf("jump discontinuity detected across L=2: eff(0.999*Lt)=%.6f vs eff(1.001*Lt)=%.6f", effMinus, effPlus)
	}

	// 3. Droplet ordering across all 3 VenturiAtomizationModes: 50 um > 80 um > 90.8 um hot-sump NT.
	d := NewDesigner()
	inFog := model.DefaultSaltKilnInput()
	inFog.VenturiAtomizationMode = model.VenturiAtomizationFineHydraulicFog
	resFog, err := d.Design(inFog)
	if err != nil {
		t.Fatalf("fine_hydraulic_fog: %v", err)
	}
	inTwin := model.DefaultSaltKilnInput()
	inTwin.VenturiAtomizationMode = model.VenturiAtomizationTwinFluidAir
	resTwin, err := d.Design(inTwin)
	if err != nil {
		t.Fatalf("twin_fluid_air: %v", err)
	}
	inPass := model.DefaultSaltKilnInput()
	inPass.VenturiAtomizationMode = model.VenturiAtomizationPassiveThroatShear
	resPass, err := d.Design(inPass)
	if err != nil {
		t.Fatalf("passive_throat_shear: %v", err)
	}
	if !(resFog.Venturi.OverallNaClFumeEfficiency > resTwin.Venturi.OverallNaClFumeEfficiency &&
		resTwin.Venturi.OverallNaClFumeEfficiency > resPass.Venturi.OverallNaClFumeEfficiency) {
		t.Errorf("expected NaCl capture ordering 50um (%.3f) > 80um (%.3f) > 90.8um NT (%.3f)",
			resFog.Venturi.OverallNaClFumeEfficiency, resTwin.Venturi.OverallNaClFumeEfficiency, resPass.Venturi.OverallNaClFumeEfficiency)
	}
}

func TestPackedBedImpactionAndDiffusionReference(t *testing.T) {
	// Verify Greenfield-gap V-shape on a 0.95 m stoneware packed bed (1" rings, eps=0.74, v_s=0.35 m/s, 84 C):
	// ultrafine 0.015 um Brownian diffusion > Greenfield-gap 0.08 um minimum < coarse 5.0 um impaction.
	bedZ := 0.95
	dRing := 0.0254
	eps := 0.74
	wetted := 0.55
	vs := 0.35
	tK := 357.5
	muG := 1.65e-5
	rhoP := 2160.0

	eff5nm := PackedBedParticleEfficiency(0.005e-6, bedZ, dRing, eps, wetted, vs, tK, muG, rhoP, DefaultMeanFreePathM)
	eff80nm := PackedBedParticleEfficiency(0.080e-6, bedZ, dRing, eps, wetted, vs, tK, muG, rhoP, DefaultMeanFreePathM)
	eff5um := PackedBedParticleEfficiency(5.0e-6, bedZ, dRing, eps, wetted, vs, tK, muG, rhoP, DefaultMeanFreePathM)

	if !(eff5nm > eff80nm && eff5um > 0.95 && eff80nm < 0.05) {
		t.Errorf("expected Greenfield-gap packed-bed physics (5nm=%.4f > 80nm=%.4f < 0.05, 5um=%.4f > 0.95)",
			eff5nm, eff80nm, eff5um)
	}
}

func TestExpandedOracleVerhoffFE1600OndaYungCalvert(t *testing.T) {
	fx := loadScrubberOracle(t)
	const maxRelTol = 1e-6

	if len(fx.YungCalvertFiniteThroat) == 0 || len(fx.OndaMassTransfer) == 0 ||
		len(fx.VerhoffBancheroAcidDewpoint) == 0 || len(fx.AMCAFE1600StandardAir) == 0 {
		t.Fatalf("missing expanded oracle tables in testdata/oracle_fixtures.json")
	}

	for i, c := range fx.YungCalvertFiniteThroat {
		pt := YungCalvertFiniteThroatPenetration(
			c.DParticleM, c.ThroatLenM, c.MuGPaS, c.RhoGKgM3, c.DDropletM,
			c.VThroatMS, c.RhoPKgM3, c.LG, c.RhoLKgM3, c.FCalvert, c.MeanFreePathM,
		)
		if r := relErr(pt, c.Penetration); r > maxRelTol {
			t.Errorf("YungCalvert[%d] Pt = %.12g, want %.12g (relErr=%.3e)", i, pt, c.Penetration, r)
		}
		d50, err := YungCalvertFiniteThroatCutDiameter(
			c.ThroatLenM, c.MuGPaS, c.RhoGKgM3, c.DDropletM,
			c.VThroatMS, c.RhoPKgM3, c.LG, c.RhoLKgM3, c.FCalvert, c.MeanFreePathM,
		)
		if err != nil {
			t.Fatalf("YungCalvert[%d] d50 err: %v", i, err)
		}
		if r := relErr(d50, c.D50M); r > maxRelTol {
			t.Errorf("YungCalvert[%d] d50 = %.12g, want %.12g (relErr=%.3e)", i, d50, c.D50M, r)
		}
	}

	for i, c := range fx.OndaMassTransfer {
		wf, kg, htu, err := ComputeOndaGasHTU(
			c.GasMassFluxKgM2S, c.GasMolarFluxMolM2S, c.LiquidMassFluxKgM2S,
			c.RhoGas, c.MuGas, c.DGasM2S, c.TempK, c.PressurePa,
			c.RhoLiquid, c.MuLiquid, c.SigmaLiquid, c.SigmaCritical,
			c.SpecificAreaM2M3, c.NominalPackDiamM, c.YHClIn, c.YHClOut,
		)
		if err != nil {
			t.Fatalf("Onda[%d] err: %v", i, err)
		}
		if r := relErr(wf, c.WettedFrac); r > maxRelTol {
			t.Errorf("Onda[%d] wettedFrac = %.12g, want %.12g (relErr=%.3e)", i, wf, c.WettedFrac, r)
		}
		if r := relErr(kg, c.KGMolM2SPa); r > maxRelTol {
			t.Errorf("Onda[%d] kG = %.12g, want %.12g (relErr=%.3e)", i, kg, c.KGMolM2SPa, r)
		}
		if r := relErr(htu, c.HTUGM); r > maxRelTol {
			t.Errorf("Onda[%d] htu = %.12g, want %.12g (relErr=%.3e)", i, htu, c.HTUGM, r)
		}
	}

	for i, c := range fx.VerhoffBancheroAcidDewpoint {
		got := ComputeSulfurAcidDewPointF(model.GasComposition{
			H2O:      c.YH2O,
			SO2:      c.YSO2,
			Pressure: model.Pascal(c.PressurePa),
		})
		if r := relErr(got, c.DewPointF); r > maxRelTol {
			t.Errorf("VerhoffBanchero[%d] dewPointF = %.12g, want %.12g (relErr=%.3e)", i, got, c.DewPointF, r)
		}
	}

	for i, c := range fx.AMCAFE1600StandardAir {
		dr, sp := StandardAirStaticPressure(c.ActualSP, c.GasDensityRatio, c.InletSP, c.Atm)
		if r := relErr(dr, c.InletDensityRatio); r > maxRelTol {
			t.Errorf("FE1600[%d] dr = %.12g, want %.12g (relErr=%.3e)", i, dr, c.InletDensityRatio, r)
		}
		if r := relErr(sp, c.StdSP); r > maxRelTol {
			t.Errorf("FE1600[%d] sp = %.12g, want %.12g (relErr=%.3e)", i, sp, c.StdSP, r)
		}
	}
}

func TestBlowerVacuumGuards(t *testing.T) {
	// 1. StandardAirStaticPressure returns (0, 0) when inlet gauge vacuum reaches or exceeds barometric pressure.
	if dr, sp := StandardAirStaticPressure(25.0, 0.80, -407.0, 407.0); dr != 0 || sp != 0 {
		t.Errorf("StandardAirStaticPressure(full vacuum) = (%v, %v), want (0, 0)", dr, sp)
	}
	if dr, sp := StandardAirStaticPressure(25.0, 0.80, -500.0, 407.0); dr != 0 || sp != 0 {
		t.Errorf("StandardAirStaticPressure(beyond vacuum) = (%v, %v), want (0, 0)", dr, sp)
	}

	// 2. SizeBlower returns an explicit error instead of silently clamping when suctionDrop >= 0.5 * pAmb.
	in := model.DefaultSaltKilnInput()
	outGas := model.GasComposition{VolumetricFlow: 0.12, Density: 0.76, Pressure: 101325.0}
	inGas := model.GasComposition{VolumetricFlow: 0.25, Density: 0.30, Viscosity: 4e-5}
	ventExcess := model.VenturiResult{PressureDrop: 55000.0} // > 50% of 101325 Pa
	if _, err := SizeBlower(inGas, outGas, model.QuenchResult{}, ventExcess, model.PackedBedResult{}, in, 0.1524); err == nil {
		t.Error("expected SizeBlower to reject unphysical suctionDrop >= 0.5*pAmb")
	}
}

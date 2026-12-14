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
	drIn, spStd, err := StandardAirStaticPressure(22.0, 1.00, -20.0, AMCAStandardAtmosphereInWC)
	if err != nil {
		t.Fatalf("StandardAirStaticPressure Example 5: %v", err)
	}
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
	drIn, spStd, err := StandardAirStaticPressure(22.0, 0.80, -20.0, AMCAStandardAtmosphereInWC)
	if err != nil {
		t.Fatalf("StandardAirStaticPressure Example 6: %v", err)
	}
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
	_, spStd, err := StandardAirStaticPressure(3.0, 1.0/1.53, 0.0, AMCAStandardAtmosphereInWC)
	if err != nil {
		t.Fatalf("StandardAirStaticPressure Example 2: %v", err)
	}
	if math.Abs(spStd-4.59) > 0.01 {
		t.Errorf("FE-1600 Example 2 SP_std = %.3f inWC, want 4.59 +/- 0.01 inWC", spStd)
	}
	// Edge guard: non-positive actualSP or gasDensityRatio returns 0, 0, nil.
	if dr, sp, err := StandardAirStaticPressure(0, 0.8, -10, 407); err != nil || dr != 0 || sp != 0 {
		t.Errorf("expected 0, 0, nil for zero actualSP, got %.3f, %.3f, %v", dr, sp, err)
	}
}

func TestBlowerStandardAirRatingReference(t *testing.T) {
	d := NewDesigner()
	res, err := d.Design(model.DefaultSaltKilnInput())
	if err != nil {
		t.Fatalf("Design(DefaultSaltKilnInput): %v", err)
	}
	// Verify AMCA 210 / FE-1600 standard-air scaling consistency with actual hot-gas static pressure and inlet suction density.
	atmInWC := float64(model.StandardPressurePa.InWC())
	wantDR, wantStd, err := StandardAirStaticPressure(
		res.Blower.TotalStaticPressureInWC,
		float64(res.OutletGas.Density)/AMCAStandardAirDensityKgM3,
		-res.Blower.TotalStaticPressureInWC,
		atmInWC,
	)
	if err != nil {
		t.Fatalf("StandardAirStaticPressure reference: %v", err)
	}
	if math.Abs(res.Blower.StandardAirStaticPressureInWC-wantStd) > 0.05 || wantDR <= 0 {
		t.Errorf("StandardAirStaticPressureInWC = %.2f, want FE-1600 %.2f inWC", res.Blower.StandardAirStaticPressureInWC, wantStd)
	}
	if res.Blower.TotalStaticPressureInWC < 20.5 || res.Blower.TotalStaticPressureInWC > 22.2 {
		t.Errorf("TotalStaticPressureInWC = %.2f out of expected [20.5, 22.2] inWC", res.Blower.TotalStaticPressureInWC)
	}
	if math.Abs(res.Blower.InletGasDensityKgM3-0.764) > 0.01 {
		t.Errorf("InletGasDensityKgM3 = %.3f, want 0.764 +/- 0.01 kg/m^3", res.Blower.InletGasDensityKgM3)
	}

	// Legacy empirical_cornell shorter bed must yield strictly lower static pressure than Onda central.
	empIn := model.DefaultSaltKilnInput()
	empIn.AbsorberHTUBasis = model.AbsorberHTUEmpiricalCornell
	empRes, err := d.Design(empIn)
	if err != nil {
		t.Fatalf("Design(empirical_cornell): %v", err)
	}
	if !(empRes.Blower.TotalStaticPressureInWC < res.Blower.TotalStaticPressureInWC && empRes.Blower.TotalStaticPressureInWC > 19.8) {
		t.Errorf("empirical_cornell blower = %.2f hot / %.2f std air, expected < %.2f and > 19.8 inWC",
			empRes.Blower.TotalStaticPressureInWC, empRes.Blower.StandardAirStaticPressureInWC, res.Blower.TotalStaticPressureInWC)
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
	coreLGRatio := v.CoreLGRatio
	vThroat := float64(v.ThroatVelocity)
	muG := float64(res.QuenchedGas.Viscosity)
	rhoG := float64(res.QuenchedGas.Density)
	rhoL, _, _ := thermo.LiquidWaterProperties(res.QuenchedGas.Temperature)

	mfp := GasMeanFreePathM(res.QuenchedGas)
	wantAsh := logNormalOverallEfficiency(1.5e-6, 2.0, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), coreLGRatio, rhoL, mfp)
	})
	wantNaCl := logNormalOverallEfficiency(0.55e-6, 1.8, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), coreLGRatio, rhoL, mfp)
	})
	wantSmoke := logNormalOverallEfficiency(0.30e-6, 1.75, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, coreLGRatio, rhoL, mfp)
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

	// 1. Exact EPA-600/2-77-172 Eq. 5-45 + Eq. 5-8 drag benchmarks on wood_salt_24 at 70 m/s (zero wall film):
	// Re = 175.94, C_Do = 0.8116, u_d* = 0.7142, B = 1.7772;
	// monodisperse 0.55 um NaCl (@ 66 nm ref slip) = 91.65%;
	// log-normal NaCl (@ 70.7 nm moist-gas Jennings slip) = 88.28%, 81.53%, 78.49% at 50, 90.7, 109.0 um (+/-0.20%).
	zf50In := model.DefaultSaltKilnInput()
	zf50In.VenturiThroatVelocity = 70.0
	zf50In.VenturiAtomizationMode = model.VenturiAtomizationFineHydraulicFog
	zf50In.VenturiDropletDiameter = model.MicronsToMeters(50.0)
	zf50In.VenturiZeroWallFilm = true
	zf50Res, err := d.Design(zf50In)
	if err != nil {
		t.Fatalf("Design(zf50In): %v", err)
	}
	muG := float64(zf50Res.QuenchedGas.Viscosity)
	rhoG := float64(zf50Res.QuenchedGas.Density)
	rhoL, _, _ := thermo.LiquidWaterProperties(zf50Res.QuenchedGas.Temperature)
	re50 := rhoG * 70.0 * 50e-6 / muG
	cd50 := VenturiDropletDragCoeff(re50)
	ud50 := zf50Res.Venturi.DropletAccelBeta
	b50 := (0.0012 * rhoL) / (rhoG * cd50)
	if math.Abs(re50-175.94) > 0.15 {
		t.Errorf("50 um Re_o = %.2f, want 175.94 +/- 0.15", re50)
	}
	if math.Abs(cd50-0.8116) > 0.001 {
		t.Errorf("50 um C_Do = %.4f, want 0.8116 +/- 0.001", cd50)
	}
	if math.Abs(ud50-0.7142) > 0.001 {
		t.Errorf("50 um u_d* = %.4f, want 0.7142 +/- 0.001", ud50)
	}
	if math.Abs(b50-1.7772) > 0.003 {
		t.Errorf("50 um B = %.4f, want 1.7772 +/- 0.003", b50)
	}
	mono055 := 100.0 * YungCalvertFiniteThroatEfficiency(0.55e-6, 0.08, muG, rhoG, 50e-6, 70.0, float64(model.NaClParticleDensity), 0.0012, rhoL, DefaultMeanFreePathM)
	if math.Abs(mono055-91.65) > 0.10 {
		t.Errorf("50 um monodisperse 0.55 um NaCl = %.2f%%, want 91.65 +/- 0.10%%", mono055)
	}
	if math.Abs(zf50Res.Venturi.OverallNaClFumeEfficiency*100.0-88.28) > 0.20 {
		t.Errorf("50 um zero-film log-normal NaCl = %.2f%%, want 88.28 +/- 0.20%%", zf50Res.Venturi.OverallNaClFumeEfficiency*100.0)
	}
	for _, dropCase := range []struct {
		dUm  float64
		want float64
	}{
		{90.7, 81.53},
		{109.0, 78.49},
	} {
		inCase := model.DefaultSaltKilnInput()
		inCase.VenturiThroatVelocity = 70.0
		inCase.VenturiZeroWallFilm = true
		inCase.VenturiAtomizationMode = model.VenturiAtomizationFineHydraulicFog
		inCase.VenturiDropletDiameter = model.MicronsToMeters(dropCase.dUm)
		resCase, err := d.Design(inCase)
		if err != nil {
			t.Fatalf("Design(%.1f um): %v", dropCase.dUm, err)
		}
		gotPct := resCase.Venturi.OverallNaClFumeEfficiency * 100.0
		if math.Abs(gotPct-dropCase.want) > 0.20 {
			t.Errorf("%.1f um zero-film log-normal NaCl = %.2f%%, want %.2f +/- 0.20%%", dropCase.dUm, gotPct, dropCase.want)
		}
	}

	// 2. Default clog-resistant passive_throat_shear basis (78 m/s, ~83.9 um Nukiyama-Tanasawa droplets,
	// McCoy-Hanratty annular wall-film f_film = 0.235 at 4.44 cm throat / 8.0 cm length) alongside zero-film ceiling.
	refIn := model.DefaultSaltKilnInput()
	refRes, err := d.Design(refIn)
	if err != nil {
		t.Fatalf("Design(refIn): %v", err)
	}
	if refRes.Venturi.AtomizationMode != model.VenturiAtomizationPassiveThroatShear {
		t.Errorf("AtomizationMode = %q, want %q", refRes.Venturi.AtomizationMode, model.VenturiAtomizationPassiveThroatShear)
	}
	if math.Abs(refRes.Venturi.DropletDiameter.Microns()-83.9) > 1.0 {
		t.Errorf("DropletDiameter = %.2f um, want 83.9 +/- 1.0 um", refRes.Venturi.DropletDiameter.Microns())
	}
	if math.Abs(refRes.Venturi.WallFilmFraction-0.235) > 0.005 {
		t.Errorf("WallFilmFraction = %.3f, want 0.235 +/- 0.005", refRes.Venturi.WallFilmFraction)
	}
	if math.Abs(refRes.Venturi.ZeroFilmNaClEfficiency*100.0-84.63) > 0.20 {
		t.Errorf("ZeroFilmNaClEfficiency = %.2f%%, want 84.63 +/- 0.20%%", refRes.Venturi.ZeroFilmNaClEfficiency*100.0)
	}
	if math.Abs(refRes.Venturi.OverallNaClFumeEfficiency*100.0-77.1) > 0.8 {
		t.Errorf("OverallNaClFumeEfficiency = %.1f%%, want 77.1 +/- 0.8%%", refRes.Venturi.OverallNaClFumeEfficiency*100.0)
	}
	if math.Abs(refRes.Venturi.PressureDropInWC-18.97) > 0.20 {
		t.Errorf("PressureDropInWC = %.2f, want 18.97 +/- 0.20 inWC", refRes.Venturi.PressureDropInWC)
	}
	// NV1 (Daily & Nece 1960; Balje 1981; NYB Bulletin 451): 25.6" wheel @ ~3,520 RPM (omega_s ~ 0.17)
	// degrades straight-radial static efficiency from 62% BEP to ~44.3% (~2.11 BHP hot -> 3.0 HP motor).
	if refRes.Blower.RecommendedMotorHP != 3.0 {
		t.Errorf("RecommendedMotorHP = %.1f, want 3.0 HP (low-Ns disk-friction corrected)", refRes.Blower.RecommendedMotorHP)
	}
	if refRes.Blower.Efficiency < 0.38 || refRes.Blower.Efficiency > 0.48 {
		t.Errorf("Blower.Efficiency = %.3f, want low-Ns radial band [0.38, 0.48]", refRes.Blower.Efficiency)
	}

	// 3. Nukiyama-Tanasawa (1939) hot-sump (84.4 C) passive_throat_shear basis at 70 m/s (~90.7 um).
	ntIn := model.DefaultSaltKilnInput()
	ntIn.VenturiThroatVelocity = 70.0
	ntIn.VenturiDropletDiameter = 0
	ntRes, err := d.Design(ntIn)
	if err != nil {
		t.Fatalf("Design(ntIn): %v", err)
	}
	if math.Abs(ntRes.Venturi.DropletDiameter.Microns()-90.7) > 1.2 {
		t.Errorf("Hot-sump Nukiyama-Tanasawa DropletDiameter = %.1f um, want 90.7 +/- 1.2 um", ntRes.Venturi.DropletDiameter.Microns())
	}
	if math.Abs(ntRes.Venturi.ZeroFilmNaClEfficiency*100.0-81.53) > 0.25 {
		t.Errorf("Hot-sump NT ZeroFilmNaClEfficiency = %.2f%%, want 81.53 +/- 0.25%%", ntRes.Venturi.ZeroFilmNaClEfficiency*100.0)
	}
	if math.Abs(ntRes.Venturi.PressureDropInWC-14.80) > 0.25 {
		t.Errorf("Hot-sump Nukiyama-Tanasawa PressureDropInWC = %.2f, want 14.80 +/- 0.25 inWC", ntRes.Venturi.PressureDropInWC)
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

	// 3. Tight Onda (1968) wetted area fraction and HTU verification at the wood_salt_24 state (P3 spec):
	//   - sigma_c = 0.033 N/m (Flagiello 2021 Table 1 / Perry's): a_w/a_t = 0.432 +/- 0.005, HTU = 0.321 +/- 0.006 m
	//   - sigma_c = 0.0285 N/m (Schonhorn & Sharpe 1965 PP):      a_w/a_t = 0.398 +/- 0.005, HTU = 0.349 +/- 0.006 m
	//   - sigma_c = 0.0305 N/m (default Polymer Handbook 4th ed.):a_w/a_t = 0.414 +/- 0.005, HTU = 0.336 +/- 0.006 m
	//   - billet_schultes_1999 (measured 25 mm PP Pall ring):     HTU < Onda virgin PP HTU
	for _, scCase := range []struct {
		sigmaC  float64
		wantAW  float64
		wantHTU float64
	}{
		{0.0330, 0.432, 0.321},
		{0.0285, 0.398, 0.349},
		{0.0305, 0.414, 0.336},
	} {
		scIn := model.DefaultSaltKilnInput()
		scIn.PackingCriticalSurfaceTension = scCase.sigmaC
		scRes, err := d.Design(scIn)
		if err != nil {
			t.Fatalf("Design(sigma_c=%.4f): %v", scCase.sigmaC, err)
		}
		if math.Abs(scRes.PackedBed.WettedAreaFraction-scCase.wantAW) > 0.005 {
			t.Errorf("sigma_c=%.4f: a_w/a_t = %.4f, want %.3f +/- 0.005",
				scCase.sigmaC, scRes.PackedBed.WettedAreaFraction, scCase.wantAW)
		}
		if math.Abs(float64(scRes.PackedBed.HTUCentral)-scCase.wantHTU) > 0.006 {
			t.Errorf("sigma_c=%.4f: HTUCentral = %.4f m, want %.3f +/- 0.006 m",
				scCase.sigmaC, scRes.PackedBed.HTUCentral, scCase.wantHTU)
		}
	}

	pb := centralRes.PackedBed
	// Perry's Table 14-16 / Eq. 14-166 MWR on 1" PP Pall rings (a_p=207 m^-1) with water = 8.0*(200/207)^0.5 = 7.86 m^3/(m^2*h).
	if math.Abs(pb.PerrysMWRM3M2Hr-7.86) > 0.05 || pb.LiquidFluxM3M2Hr < pb.PerrysMWRM3M2Hr {
		t.Errorf("PP PerrysMWRM3M2Hr = %.2f (flux %.2f), want 7.86 +/- 0.05 and flux >= MWR",
			pb.PerrysMWRM3M2Hr, pb.LiquidFluxM3M2Hr)
	}

	bsIn := model.DefaultSaltKilnInput()
	bsIn.AbsorberHTUBasis = model.AbsorberHTUBilletSchultes
	bsRes, err := d.Design(bsIn)
	if err != nil {
		t.Fatalf("Design(billet_schultes_1999): %v", err)
	}
	if float64(bsRes.PackedBed.HTU) <= 0.15 || float64(bsRes.PackedBed.HTU) >= float64(pb.HTUCentral) {
		t.Errorf("expected billet_schultes_1999 HTU (%.3f m) in (0.15, %.3f)", bsRes.PackedBed.HTU, pb.HTUCentral)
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
	if math.Abs(ceramicRes.PackedBed.PerrysMWRM3M2Hr-1.03) > 0.05 {
		t.Errorf("Stoneware PerrysMWRM3M2Hr = %.2f, want 1.03 +/- 0.05 m^3/(m^2*h)", ceramicRes.PackedBed.PerrysMWRM3M2Hr)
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
	if creditRes.PackedBed.UpstreamHClPreScrubEfficiency <= 0.15 {
		t.Errorf("expected positive Stage 2 unvalidated pre-scrubbing estimate > 15%%, got %.1f%%",
			creditRes.PackedBed.UpstreamHClPreScrubEfficiency*100.0)
	}
	if creditRes.PackedBed.PackingHeight >= pb.PackingHeight {
		t.Errorf("expected crediting Stage 2 pre-scrubbing to reduce Stage 3 bed height (%.2f m vs %.2f m)",
			creditRes.PackedBed.PackingHeight, pb.PackingHeight)
	}
}

func TestBrokawHClN2DiffusivityVsTang2014(t *testing.T) {
	// Tang, Cox & Kalberer (2014, Atmos. Chem. Phys. 14:9233-9247) Table 6 / G10:
	// Measured p*D [Torr*cm^2/s] for HCl in N2 vs Brokaw (1969) polar Stockmayer at 1 atm (760 Torr).
	cases := []struct {
		tempK       float64
		measTorrCm2 float64
		wantDiffPct float64
	}{
		{296.0, 118.0, +11.8},
		{324.0, 132.0, +17.8},
		{373.0, 198.0, +1.2},
		{423.0, 259.0, -3.3},
		{474.0, 318.0, -3.8},
		{523.0, 370.0, -1.9},
	}
	for _, tc := range cases {
		dM2S := brokawBinaryDiffusivityM2S(brokawHCl, brokawN2, tc.tempK, float64(model.StandardPressurePa))
		pDTorrCm2S := dM2S * 1e4 * 760.0
		diffPct := ((pDTorrCm2S / tc.measTorrCm2) - 1.0) * 100.0
		if math.Abs(diffPct-tc.wantDiffPct) > 0.25 {
			t.Errorf("T=%.0f K: Brokaw p*D=%.1f vs Tang meas %.1f Torr*cm^2/s (diff=%+.2f%%, want %+.1f%% +/-0.25%%)",
				tc.tempK, pDTorrCm2S, tc.measTorrCm2, diffPct, tc.wantDiffPct)
		}
	}
}

func TestEPAAcidGasWorkedExample(t *testing.T) {
	// U.S. EPA Air Pollution Control Cost Manual (6th ed., EPA/452/B-02-001, Sec. 5.2 Ch. 1, Sec. 1.4.1):
	// Exact EPA worked example inputs:
	//   - Gas molar flow: 3,263 lb-mol/h * 29 lb/lb-mol = 94,627 lb/h at 22,288 acfm
	//   - Abscissa A = 0.0485, operating at f = 70% of flooding
	//   - 2" ceramic Raschig rings: F_p = 65 ft^-1, water rho_L = 62.4 lb/ft^3, mu_L = 1.0 cP
	//   - EPA printed ordinate B = 0.1757 (polynomial gives 0.1764) and diameter D = 8.74 ft.
	qACFM := 22288.0
	gLbPerHr := 3263.0 * 29.0
	rhoGLbFt3 := gLbPerHr / (qACFM * 60.0)
	qGasM3S := float64(model.CFMToCubicMetersPerSec(qACFM))
	rhoG := rhoGLbFt3 * 16.01846337
	rhoL := 998.2 // psi = 998.2 / rhoL = 1.000 for water in EPA Eq. 1.19
	gMassKgS := qGasM3S * rhoG
	aParam := 0.0485
	lMassKgS := aParam * gMassKgS * math.Sqrt(rhoL/rhoG)
	fpSI := 65.0 / 0.3048

	logA := math.Log10(aParam)
	bOrdinate := math.Pow(10.0, -1.6678-1.085*logA-0.29655*logA*logA)
	if math.Abs(bOrdinate-0.1757) > 0.002 {
		t.Errorf("EPA Eq. 1.19 ordinate B = %.4f, want 0.1757 +/- 0.002", bOrdinate)
	}

	vFlood, err := EPAFloodingVelocity(lMassKgS, gMassKgS, rhoG, rhoL, fpSI, 0.001)
	if err != nil {
		t.Fatalf("EPAFloodingVelocity: %v", err)
	}
	vOp := 0.70 * float64(vFlood)
	areaM2 := qGasM3S / vOp
	diamFt := model.Meters(math.Sqrt(4.0 * areaM2 / math.Pi)).Feet()
	if math.Abs(diamFt-8.74) > 0.05 {
		t.Errorf("EPA Sec. 5.2 Ch. 1 worked example diameter = %.2f ft, want 8.74 +/- 0.05 ft", diamFt)
	}
}

func TestFloodingCurvesTurtonLevaAndEPA(t *testing.T) {
	rhoG := 0.78
	rhoL := 998.2
	fp := 170.0
	muL := 0.001
	gMass := 0.15

	var prevLeva, prevEPA float64
	for i, lgMass := range []float64{0.8, 1.5, 3.0, 6.0, 12.0} {
		lMass := lgMass * gMass
		vL, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muL, model.FloodingCorrelationLeva1992)
		if err != nil {
			t.Fatalf("Leva 1992 flooding err: %v", err)
		}
		vAlias, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muL, model.FloodingCorrelationTurton)
		if err != nil || vAlias != vL {
			t.Fatalf("turton_leva alias mismatch: got %v (%v), want %v", vAlias, err, vL)
		}
		vE, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muL, model.FloodingCorrelationEPAEq1_19)
		if err != nil {
			t.Fatalf("EPA flooding err: %v", err)
		}
		if i > 0 {
			if float64(vL) >= prevLeva || float64(vE) >= prevEPA {
				t.Errorf("flooding velocity must decrease monotonically with L/G: L/G=%.1f vL=%.3f (prev %.3f) vE=%.3f (prev %.3f)",
					lgMass, vL, prevLeva, vE, prevEPA)
			}
		}
		// Across studio L/G ratios (0.8-6.0), Leva (1992) / Seider Eq. 19.15-19.18 and EPA Eq. 1.19 agree within ~10%.
		if lgMass <= 6.0 && relErr(float64(vL), float64(vE)) > 0.10 {
			t.Errorf("L/G=%.1f: Leva 1992 (%.3f m/s) vs EPA Eq. 1.19 (%.3f m/s) differ by >10%%", lgMass, vL, vE)
		}
		prevLeva = float64(vL)
		prevEPA = float64(vE)
	}

	// Verify out-of-range Leva (1992) liquid viscosity / density ratio warning & safe positive clamping.
	_, _, warnOut := leva1992PropertyFactors(2000.0, 0.030) // r = 0.499 < 0.65, mu = 30 cP > 20 cP
	if !strings.Contains(warnOut, "LEVA (1992) FLOODING VALIDITY LIMIT") {
		t.Errorf("expected Leva (1992) validity warning outside [0.65, 1.40] / [0.30, 20.0] cP, got %q", warnOut)
	}

	d := NewDesigner()
	defRes, err := d.Design(model.DefaultSaltKilnInput())
	if err != nil {
		t.Fatalf("Design(default): %v", err)
	}
	if defRes.PackedBed.FloodingBasis != model.FloodingCorrelationLeva1992 {
		t.Errorf("default FloodingBasis = %q, want %q", defRes.PackedBed.FloodingBasis, model.FloodingCorrelationLeva1992)
	}
	aliasIn := model.DefaultSaltKilnInput()
	aliasIn.FloodingCorrelation = model.FloodingCorrelationTurton
	aliasRes, err := d.Design(aliasIn)
	if err != nil || aliasRes.PackedBed.FloodingBasis != model.FloodingCorrelationLeva1992 {
		t.Errorf("turton_leva alias should canonicalize to %q, got %q (err=%v)",
			model.FloodingCorrelationLeva1992, aliasRes.PackedBed.FloodingBasis, err)
	}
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

func simpsonEq544(kp0, udStar float64, panels int) float64 {
	a := 0.7 / kp0
	h := udStar / float64(panels)
	f := func(u float64) float64 {
		om := math.Max(0.0, 1.0-u)
		den := om + a
		return (om * math.Sqrt(om)) / (den * den)
	}
	acc := f(0.0) + f(udStar)
	for i := 1; i < panels; i++ {
		w := 2.0
		if i%2 == 1 {
			w = 4.0
		}
		acc += w * f(float64(i)*h)
	}
	return 2.0 * acc * (h / 3.0)
}

func TestFiniteThroatConvergesAndOrdersDroplets(t *testing.T) {
	muG := 1.65e-5
	rhoG := 0.764
	rhoL := 969.0
	vTh := 70.0
	lg := 0.0012
	rhoP := float64(model.NaClParticleDensity)
	dp := 0.50e-6

	// 0. Exact 16-cell -ln(Pt)/B verification against numerical quadrature of Eq. 5-44 (< 1e-9)
	// and against the printed 5.02-rounded P4 reference table (within 0.03%).
	printedTable := []struct {
		kpo  float64
		uds  float64
		want float64
	}{
		{0.5, 0.25, 0.07889}, {0.5, 0.50, 0.13892}, {0.5, 0.75, 0.17519}, {0.5, 1.00, 0.18524},
		{2.0, 0.25, 0.27227}, {2.0, 0.50, 0.53104}, {2.0, 0.75, 0.74641}, {2.0, 1.00, 0.83903},
		{10.0, 0.25, 0.45880}, {10.0, 0.50, 0.97096}, {10.0, 0.75, 1.55008}, {10.0, 1.00, 2.04786},
		{50.0, 0.25, 0.51899}, {50.0, 0.50, 1.12657}, {50.0, 0.75, 1.89323}, {50.0, 1.00, 2.99606},
	}
	for _, tc := range printedTable {
		got := YungCalvertNegLnPtOverB(tc.kpo, tc.uds)
		quad := simpsonEq544(tc.kpo, tc.uds, 20000)
		if r := relErr(got, quad); r > 1e-8 {
			t.Errorf("K_po=%.1f u_d*=%.2f: closed-form %.9f != Eq. 5-44 quadrature %.9f (relErr=%.2e)",
				tc.kpo, tc.uds, got, quad, r)
		}
		if r := relErr(got, tc.want); r > 0.0003 {
			t.Errorf("K_po=%.1f u_d*=%.2f: -ln(Pt)/B = %.5f, want printed %.5f within 0.03%% (relErr=%.4f%%)",
				tc.kpo, tc.uds, got, tc.want, r*100.0)
		}
	}
	// Ultrafine small-K_po cancellation & sign-preservation check (R1).
	for _, kSmall := range []float64{1e-5, 1e-4, 1e-3, 1e-2, 1.99e-2, 2.01e-2} {
		got := YungCalvertNegLnPtOverB(kSmall, 0.7142)
		quad := simpsonEq544(kSmall, 0.7142, 10000)
		if got <= 0 || relErr(got, quad) > 1e-8 {
			t.Errorf("small K_po=%.2e: got %.9e vs quadrature %.9e", kSmall, got, quad)
		}
	}

	// 1. As throatLen -> +inf, finite-throat penetration converges to the Yung-Calvert Eq. 5-51 infinite-throat asymptote.
	infPt := YungCalvertFiniteThroatPenetration(dp, math.Inf(1), muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultMeanFreePathM)
	longPt := YungCalvertFiniteThroatPenetration(dp, 200.0, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultMeanFreePathM)
	if math.Abs(longPt-infPt) > 1e-4 {
		t.Errorf("200 m throat penetration = %.6f, want infinite-throat asymptote %.6f", longPt, infPt)
	}

	// 2. Monotonic increase in efficiency with throat length (zero jump discontinuity across L = 2).
	var prevEff float64
	for i, lTh := range []float64{1e-6, 0.005, 0.02, 0.05, 0.08, 0.095, 0.10, 0.105, 0.25, 1.0, 10.0} {
		eff := YungCalvertFiniteThroatEfficiency(dp, lTh, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultMeanFreePathM)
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
	effMinus := YungCalvertFiniteThroatEfficiency(dp, ltAtL2*0.999, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultMeanFreePathM)
	effPlus := YungCalvertFiniteThroatEfficiency(dp, ltAtL2*1.001, muG, rhoG, 50e-6, vTh, rhoP, lg, rhoL, DefaultMeanFreePathM)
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
	// 1. Exact Calvert (1972) / EPA-650/2-74-119-b p. 84 Table 6-2 & EPA-600/7-79-020 p. 65
	// reference verification at the F24 / G6 off-grid stoneware packed-bed benchmark:
	// Z = 0.95 m, u_G = 0.353 m/s, eps = 0.74, d_c = 25.4 mm (j = 0.190 -> C_1 = 9.3906),
	// mu_G = 1.6038e-5 Pa*s, lambda = 0.066 um.
	const (
		bedZ  = 0.95
		dRing = 0.0254
		eps   = 0.74
		uG    = 0.353
		tK    = 357.52
		muG   = 1.6038e-5
		tolPt = 0.05 // +/- 0.05 percentage points per P5 spec
	)

	// Table 6-2 j-selection check: 1.27 cm Raschig ring (j=0.192, eps=0.65) -> C_1 = pi / (2*(0.192+0.192^2)*0.65) = 10.556
	// (or for 2.54 cm ring at eps=0.74, j=0.190 -> C_1 = 9.3906; 3.81 cm ring, j=0.165 -> C_1 = 11.055).
	if jHalf := packedBedChannelWidthFraction(0.0127); math.Abs(jHalf-0.192) > 1e-9 {
		t.Errorf("1.27 cm ring j = %v, want 0.192", jHalf)
	}
	if jOne := packedBedChannelWidthFraction(0.0254); math.Abs(jOne-0.190) > 1e-9 {
		t.Errorf("2.54 cm ring j = %v, want 0.190", jOne)
	}
	if jOneHalf := packedBedChannelWidthFraction(0.0381); math.Abs(jOneHalf-0.165) > 1e-9 {
		t.Errorf("3.81 cm ring j = %v, want 0.165", jOneHalf)
	}

	smokeMono := 100.0 * PackedBedImpactionEfficiency(0.30e-6, bedZ, dRing, eps, uG, muG, 1800.0, DefaultMeanFreePathM)
	smokeLog := 100.0 * LogNormalCaptureEfficiency(0.30e-6, 1.75, func(dp float64) float64 {
		return PackedBedImpactionEfficiency(dp, bedZ, dRing, eps, uG, muG, 1800.0, DefaultMeanFreePathM)
	})
	naclMono := 100.0 * PackedBedImpactionEfficiency(0.55e-6, bedZ, dRing, eps, uG, muG, 2160.0, DefaultMeanFreePathM)
	naclLog := 100.0 * LogNormalCaptureEfficiency(0.55e-6, 1.80, func(dp float64) float64 {
		return PackedBedImpactionEfficiency(dp, bedZ, dRing, eps, uG, muG, 2160.0, DefaultMeanFreePathM)
	})
	ash5Mono := 100.0 * PackedBedImpactionEfficiency(5.0e-6, bedZ, dRing, eps, uG, muG, 2400.0, DefaultMeanFreePathM)
	ash2Mono := 100.0 * PackedBedImpactionEfficiency(2.0e-6, bedZ, dRing, eps, uG, muG, 2400.0, DefaultMeanFreePathM)

	checks := []struct {
		name string
		got  float64
		want float64
	}{
		{"Smoke 0.30 um monodisperse", smokeMono, 0.85},
		{"Smoke 0.30 um log-normal (sigma_g=1.75)", smokeLog, 1.36},
		{"NaCl 0.55 um monodisperse", naclMono, 2.84},
		{"NaCl 0.55 um log-normal (sigma_g=1.80)", naclLog, 4.81},
		{"Ash 5.0 um monodisperse", ash5Mono, 87.71},
		{"Ash 2.0 um monodisperse", ash2Mono, 29.64},
	}
	for _, tc := range checks {
		if math.Abs(tc.got-tc.want) > tolPt {
			t.Errorf("%s impaction = %.3f%%, want %.2f%% (+/-%.2f%%)", tc.name, tc.got, tc.want, tolPt)
		}
	}

	// 2. Combined Greenfield-gap V-shape check (Brownian diffusion dominates < 0.05 um; impaction dominates > 1 um).
	wetted := 0.55
	eff5nm := PackedBedParticleEfficiency(0.005e-6, bedZ, dRing, eps, wetted, uG, tK, muG, 2160.0, DefaultMeanFreePathM)
	eff150nm := PackedBedParticleEfficiency(0.150e-6, bedZ, dRing, eps, wetted, uG, tK, muG, 2160.0, DefaultMeanFreePathM)
	eff5um := PackedBedParticleEfficiency(5.0e-6, bedZ, dRing, eps, wetted, uG, tK, muG, 2400.0, DefaultMeanFreePathM)
	if !(eff5nm > eff150nm && eff150nm < 0.01 && eff5um > 0.85 && eff5um < 0.90) {
		t.Errorf("expected Greenfield-gap packed-bed physics (5nm=%.4f > 150nm=%.4f < 0.01, 5um=%.4f in [0.85,0.90])",
			eff5nm, eff150nm, eff5um)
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
			c.VThroatMS, c.RhoPKgM3, c.LG, c.RhoLKgM3, c.MeanFreePathM,
		)
		if r := relErr(pt, c.Penetration); r > maxRelTol {
			t.Errorf("YungCalvert[%d] Pt = %.12g, want %.12g (relErr=%.3e)", i, pt, c.Penetration, r)
		}
		d50, err := YungCalvertFiniteThroatCutDiameter(
			c.ThroatLenM, c.MuGPaS, c.RhoGKgM3, c.DDropletM,
			c.VThroatMS, c.RhoPKgM3, c.LG, c.RhoLKgM3, c.MeanFreePathM,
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
		dr, sp, err := StandardAirStaticPressure(c.ActualSP, c.GasDensityRatio, c.InletSP, c.Atm)
		if err != nil {
			t.Fatalf("FE1600[%d] unexpected error: %v", i, err)
		}
		if r := relErr(dr, c.InletDensityRatio); r > maxRelTol {
			t.Errorf("FE1600[%d] dr = %.12g, want %.12g (relErr=%.3e)", i, dr, c.InletDensityRatio, r)
		}
		if r := relErr(sp, c.StdSP); r > maxRelTol {
			t.Errorf("FE1600[%d] sp = %.12g, want %.12g (relErr=%.3e)", i, sp, c.StdSP, r)
		}
	}
}

func TestBlowerVacuumGuards(t *testing.T) {
	// 1. StandardAirStaticPressure returns an explicit error (never silent 0 Pa) when inlet gauge vacuum reaches or exceeds barometric pressure.
	if _, _, err := StandardAirStaticPressure(25.0, 0.80, -407.0, 407.0); err == nil {
		t.Error("expected StandardAirStaticPressure(full vacuum -407 inWC) to return non-nil error")
	}
	if _, _, err := StandardAirStaticPressure(25.0, 0.80, -500.0, 407.0); err == nil {
		t.Error("expected StandardAirStaticPressure(beyond vacuum -500 inWC) to return non-nil error")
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

func TestFiringRateByConstruction(t *testing.T) {
	d := NewDesigner()
	tiers := []struct {
		construction string
		wantWatts    float64
	}{
		{model.KilnConstructionHardBrick, model.RefHardBrickWattsPerCuFt},
		{model.KilnConstructionSoftBrick, model.RefSoftBrickWattsPerCuFt},
		{model.KilnConstructionCeramicFiber, model.RefCeramicFiberWattsPerCuFt},
	}

	var hardEvapGPM, hardFlowACFM float64
	for _, tc := range tiers {
		in := model.DefaultSaltKilnInput()
		in.SaltRateLbsPerHr = 0
		in.FuelType = model.FuelGas
		in.KilnConstruction = tc.construction
		if gotW := in.EffectiveHeatLoadWattsPerCuFt(); gotW != tc.wantWatts {
			t.Fatalf("%s EffectiveHeatLoadWattsPerCuFt = %.1f, want %.1f", tc.construction, gotW, tc.wantWatts)
		}
		res, err := d.Design(in)
		if err != nil {
			t.Fatalf("Design(%s): %v", tc.construction, err)
		}
		if tc.construction == model.KilnConstructionHardBrick {
			hardEvapGPM = res.Quench.EvaporatedWaterGPM
			hardFlowACFM = res.InletGas.VolumetricFlowACFM
			continue
		}
		wantRatio := tc.wantWatts / model.RefHardBrickWattsPerCuFt
		gotEvapRatio := res.Quench.EvaporatedWaterGPM / hardEvapGPM
		gotFlowRatio := res.InletGas.VolumetricFlowACFM / hardFlowACFM
		if math.Abs(gotEvapRatio-wantRatio) > 0.015 || math.Abs(gotFlowRatio-wantRatio) > 0.015 {
			t.Errorf("%s scaling ratio evap=%.4f flow=%.4f, want %.4f", tc.construction, gotEvapRatio, gotFlowRatio, wantRatio)
		}
	}

	// CustomHeatLoadWattsPerCuFt overrides construction constant.
	customIn := model.DefaultSaltKilnInput()
	customIn.SaltRateLbsPerHr = 0
	customIn.FuelType = model.FuelGas
	customIn.KilnConstruction = model.KilnConstructionHardBrick
	customIn.CustomHeatLoadWattsPerCuFt = 2700.0 // exact 0.50x of 5400 W/ft^3
	customRes, err := d.Design(customIn)
	if err != nil {
		t.Fatalf("Design(custom 2700 W/ft^3): %v", err)
	}
	if math.Abs(customRes.InletGas.VolumetricFlowACFM/hardFlowACFM-0.50) > 0.01 {
		t.Errorf("custom 2700 W/ft^3 flow ratio = %.4f, want 0.50", customRes.InletGas.VolumetricFlowACFM/hardFlowACFM)
	}
}

func TestBlowerVacuumGuardAndEjectorNoDeadClamp(t *testing.T) {
	TestBlowerVacuumGuards(t)
	// Also verify Design() rejects extreme throat velocity + L/G that pushes suctionDrop >= 0.5 * pAmb.
	d := NewDesigner()
	extreme := model.DefaultSaltKilnInput()
	extreme.VenturiThroatVelocity = 195.0
	extreme.VenturiLGRatio = 0.008
	if _, err := d.Design(extreme); err == nil {
		t.Error("expected Design(195 m/s, L/G=0.008) to return suction vacuum guard error")
	}
}

func TestExpandedOracleFixtures(t *testing.T) {
	// Run full oracle parity check and verify fixture metadata cites EPA-600/2-77-172 Eq. 5-44
	// numerical quadrature (with zero stale "1977 Eq. 14" strings) and non-empty expanded sections.
	TestExpandedOracleVerhoffFE1600OndaYungCalvert(t)
	raw, err := os.ReadFile("../../testdata/oracle_fixtures.json")
	if err != nil {
		t.Fatalf("read oracle_fixtures.json: %v", err)
	}
	text := string(raw)
	if strings.Contains(text, "1977 Eq. 14") {
		t.Error("oracle_fixtures.json still contains stale '1977 Eq. 14' citation")
	}
	if !strings.Contains(text, "EPA-600/2-77-172") || !strings.Contains(text, "Eq. 5-44") {
		t.Error("oracle_fixtures.json missing EPA-600/2-77-172 Eq. 5-44 quadrature metadata")
	}
	fx := loadScrubberOracle(t)
	if len(fx.YungCalvertFiniteThroat) < 4 || len(fx.OndaMassTransfer) < 2 ||
		len(fx.VerhoffBancheroAcidDewpoint) < 2 || len(fx.AMCAFE1600StandardAir) < 3 {
		t.Errorf("expected non-empty expanded oracle fixture sections: yc=%d onda=%d vb=%d fe1600=%d",
			len(fx.YungCalvertFiniteThroat), len(fx.OndaMassTransfer),
			len(fx.VerhoffBancheroAcidDewpoint), len(fx.AMCAFE1600StandardAir))
	}
}

func TestScrubberCorrelationModesAndBranchGuards(t *testing.T) {
	designer := NewDesigner()

	// Exercise all VenturiAtomizationMode, explicit droplet override, AbsorberHTUBasis, and FloodingCorrelation combinations.
	for _, atomMode := range []string{
		model.VenturiAtomizationFineHydraulicFog,
		model.VenturiAtomizationPassiveThroatShear,
		model.VenturiAtomizationTwinFluidAir,
	} {
		in := model.DefaultSaltKilnInput()
		in.VenturiAtomizationMode = atomMode
		if _, err := designer.Design(in); err != nil {
			t.Fatalf("Design(%s): %v", atomMode, err)
		}
	}

	explicitDrop := model.DefaultSaltKilnInput()
	explicitDrop.VenturiDropletDiameter = 65e-6
	explicitDrop.VenturiZeroWallFilm = true
	explicitDrop.CreditUpstreamHClPreScrub = true
	if d, err := designer.Design(explicitDrop); err != nil || d.Venturi.WallFilmFraction != 0 {
		t.Fatalf("Design explicit droplet / zero wall film: err=%v film=%v", err, d.Venturi.WallFilmFraction)
	}

	for _, htuBasis := range []string{
		model.AbsorberHTUOndaCentral,
		model.AbsorberHTUOndaPlus30,
		model.AbsorberHTUBilletSchultes,
		model.AbsorberHTUEmpiricalCornell,
	} {
		in := model.DefaultSaltKilnInput()
		in.AbsorberHTUBasis = htuBasis
		if _, err := designer.Design(in); err != nil {
			t.Fatalf("Design(htu=%s): %v", htuBasis, err)
		}
	}

	for _, floodCorr := range []string{
		model.FloodingCorrelationLeva1992,
		model.FloodingCorrelationTurton,
		model.FloodingCorrelationEPAEq1_19,
	} {
		in := model.DefaultSaltKilnInput()
		in.FloodingCorrelation = floodCorr
		if _, err := designer.Design(in); err != nil {
			t.Fatalf("Design(flood=%s): %v", floodCorr, err)
		}
	}

	// Sulfur-bearing dirty fuels + batch salt schedule + total salt window.
	coalSalt := model.DefaultSaltKilnInput()
	coalSalt.FuelType = model.FuelCoalSalt
	coalSalt.SaltChargeMassLbs = 0.5
	coalSalt.SaltChargeIntervalMin = 15.0
	coalSalt.TotalSaltLbs = 6.0
	coalSalt.SaltingWindowHours = 3.0
	coalSalt.SaltingStartCone = "Cone 9"
	if d, err := designer.Design(coalSalt); err != nil || d.Emissions.BatchChargePeakMultiplier <= 1.0 || d.PackedBed.SO2InletPPM <= 0 {
		t.Fatalf("Design(coal_salt batch): err=%v mult=%.2f so2=%.1f", err, d.Emissions.BatchChargePeakMultiplier, d.PackedBed.SO2InletPPM)
	}

	// Direct guard checks on ComputeCombinedNaClFumeCapture and ComputePerrysMinimumWettingRateM3M2Hr.
	baseDesign, err := designer.Design(model.DefaultSaltKilnInput())
	if err != nil {
		t.Fatalf("base Design: %v", err)
	}
	zeroVent := baseDesign.Venturi
	zeroVent.ThroatVelocity = 0
	combZero, polZero := ComputeCombinedNaClFumeCapture(baseDesign.Input, baseDesign.QuenchedGas, baseDesign.OutletGas, zeroVent, baseDesign.PackedBed, false)
	if combZero < 0 || combZero > 1 || polZero < 0 || polZero > 1 {
		t.Errorf("unexpected zero-venturi combined capture: comb=%.4f pol=%.4f", combZero, polZero)
	}
	mwrPP := ComputePerrysMinimumWettingRateM3M2Hr(206.0, false, 0.062)
	mwrCer := ComputePerrysMinimumWettingRateM3M2Hr(190.0, true, 0.062)
	if !(mwrPP > 5.0 && mwrCer > 0.5 && mwrPP > mwrCer) {
		t.Errorf("unexpected Perry's MWR values: PP=%.2f ceramic=%.2f", mwrPP, mwrCer)
	}
	if LogNormalCaptureEfficiency(0, 1.8, nil) != 0 {
		t.Error("expected 0 on invalid LogNormalCaptureEfficiency inputs")
	}

	// Direct SizeVenturi atomization fallbacks, Onda <15 mm packing C=2.00 branch, Billet-Schultes guard, and Leva validity warning.
	for _, tc := range []struct {
		mode  string
		dropM model.Meters
	}{
		{"", 0},
		{"", model.MicronsToMeters(80.0)},
		{"", model.MicronsToMeters(60.0)},
		{model.VenturiAtomizationTwinFluidAir, model.MicronsToMeters(65.0)},
		{model.VenturiAtomizationFineHydraulicFog, 0},
	} {
		vin := baseDesign.Input
		vin.VenturiAtomizationMode = tc.mode
		vin.VenturiDropletDiameter = tc.dropM
		if _, err := SizeVenturi(baseDesign.QuenchedGas, vin, baseDesign.Envelope.DuctDiameter); err != nil {
			t.Errorf("SizeVenturi(%q, %v): %v", tc.mode, tc.dropM, err)
		}
	}

	// Onda <15 mm ring branch (C=2.00 vs 5.23), Billet-Schultes ceramic/invalid guards, and Leva validity warning.
	if _, _, _, err := ComputeOndaGasHTU(0, 1, 1, 1, 1e-5, 1e-5, 350, 101325, 970, 3e-4, 0.06, 0.03, 200, 0.025, 1e-4, 1e-6); err == nil {
		t.Error("expected ComputeOndaGasHTU error on zero gasMassFlux")
	}
	if wf, _, htuSmall, err := ComputeOndaGasHTU(1.1, 40.0, 4.5, 0.85, 1.9e-5, 2.5e-5, 357.5, 101325, 969, 3.3e-4, 0.0617, 0.061, 370.0, 0.0127, 1e-4, 1e-6); err != nil || wf <= 0 || htuSmall <= 0 {
		t.Errorf("ComputeOndaGasHTU 12.7 mm ceramic ring failed: wf=%v htu=%v err=%v", wf, htuSmall, err)
	}
	if _, _, _, err := ComputeBilletSchultesGasHTU(0, 1, 1, 1, 1e-5, 1e-5, 350, 101325, 970, 3e-4, 0.06, 225, 0.887, false, 1e-4, 1e-6); err == nil {
		t.Error("expected ComputeBilletSchultesGasHTU error on zero uGasMS")
	}
	if aph, _, htuCer, err := ComputeBilletSchultesGasHTU(1.2, 40.0, 0.005, 0.85, 1.9e-5, 2.5e-5, 357.5, 101325, 969, 3.3e-4, 0.0617, 190.0, 0.74, true, 1e-4, 1e-6); err != nil || aph <= 0 || htuCer <= 0 {
		t.Errorf("ComputeBilletSchultesGasHTU ceramic ring failed: aph=%v htu=%v err=%v", aph, htuCer, err)
	}
	if _, _, warn := leva1992PropertyFactors(1500.0, 0.035); warn == "" {
		t.Error("expected leva1992PropertyFactors validity warning outside density/viscosity bounds")
	}
	if _, stdSP, err := StandardAirStaticPressure(20.0, 0.70, -5.0, 0); err != nil || stdSP <= 0 {
		t.Errorf("expected atm=0 no-suction-expansion fallback, got stdSP=%v err=%v", stdSP, err)
	}
	highFP := baseDesign.Input
	highFP.PackingFactor = 2500.0
	if _, pb, err := SizePackedBed(baseDesign.QuenchedGas, highFP); err != nil || pb.PercentOfFlood > 75.0 {
		t.Errorf("expected high-Fp SizePackedBed to step column diameter <= 75%% flood, got %.1f%% err=%v", pb.PercentOfFlood, err)
	}
	if _, _, err := SizePackedBed(model.GasComposition{}, baseDesign.Input); err == nil {
		t.Error("expected SizePackedBed error on zero gas flow")
	}
}

func TestScienceReviewPart4PhysicsFixes(t *testing.T) {
	d := NewDesigner()
	defIn := model.DefaultSaltKilnInput()
	defRes, err := d.Design(defIn)
	if err != nil {
		t.Fatalf("Design(DefaultSaltKilnInput): %v", err)
	}

	// H1: Unseasoned-brick 75/25 bound populated and equal to 2.5x the 90/10 HCl mass rate.
	b90 := defRes.Emissions.Bound90_10
	b75 := defRes.Emissions.Bound75_25
	if math.Abs(b75.HClFraction-0.25) > 1e-9 || math.Abs(b75.NaClFumeFraction-0.75) > 1e-9 {
		t.Errorf("Bound75_25 fractions = (%.2f, %.2f), want (0.75, 0.25)", b75.NaClFumeFraction, b75.HClFraction)
	}
	if math.Abs(b75.HClStackGramsPerHr-2.5*b90.HClStackGramsPerHr) > 1e-6 {
		t.Errorf("Bound75_25 HClStackGramsPerHr = %.4f, want 2.5 * %.4f", b75.HClStackGramsPerHr, b90.HClStackGramsPerHr)
	}

	// H9: Moist-gas Jennings (1988) / Rader (1990) kinetic-theory mean free path in 84.4 C 55.7%-steam
	// quench gas (~70.7 nm sea level; ~107 nm at 66.8 kPa Cusco altitude; 66 nm fallback on empty gas).
	if gotEmpty := GasMeanFreePathM(model.GasComposition{}); gotEmpty != DefaultMeanFreePathM {
		t.Errorf("GasMeanFreePathM(empty) = %.3e, want DefaultMeanFreePathM %.3e", gotEmpty, DefaultMeanFreePathM)
	}
	mfpSea := GasMeanFreePathM(defRes.QuenchedGas)
	if mfpSea < 6.95e-8 || mfpSea > 7.20e-8 {
		t.Errorf("sea-level moist quench GasMeanFreePathM = %.3e m, want in [6.95e-8, 7.20e-8] (> 6.60e-8 dry air)", mfpSea)
	}
	cuscoIn := defIn
	cuscoIn.AmbientPressurePa = 66800.0
	cuscoRes, err := d.Design(cuscoIn)
	if err != nil {
		t.Fatalf("Design(Cusco 66.8 kPa): %v", err)
	}
	mfpCusco := GasMeanFreePathM(cuscoRes.QuenchedGas)
	if mfpCusco < 1.01e-7 || mfpCusco > 1.11e-7 {
		t.Errorf("Cusco 66.8 kPa GasMeanFreePathM = %.3e m, want in [1.01e-7, 1.11e-7]", mfpCusco)
	}

	// H7: Size- and material-specific Billet & Schultes (1999) / Flagiello et al. (2021) Table 4 lookup.
	cv13Cer, cl13Cer, _, _ := BilletSchultesPackingParams(0.013, true)
	cv25Cer, cl25Cer, _, _ := BilletSchultesPackingParams(0.025, true)
	cv38Cer, cl38Cer, _, _ := BilletSchultesPackingParams(0.038, true)
	if math.Abs(cv13Cer-0.265) > 1e-6 || math.Abs(cv25Cer-0.412) > 1e-6 || math.Abs(cv38Cer-0.230) > 1e-6 ||
		cl13Cer == cl25Cer || cl25Cer == cl38Cer {
		t.Errorf("unexpected ceramic Raschig Table 4 constants: 13mm=(%.3f,%.3f) 25mm=(%.3f,%.3f) 38mm=(%.3f,%.3f)",
			cl13Cer, cv13Cer, cl25Cer, cv25Cer, cl38Cer, cv38Cer)
	}
	cv25PP, _, _, _ := BilletSchultesPackingParams(0.025, false)
	cv38PP, _, _, _ := BilletSchultesPackingParams(0.038, false)
	cv50PP, _, _, _ := BilletSchultesPackingParams(0.050, false)
	if math.Abs(cv25PP-0.446) > 1e-6 || math.Abs(cv38PP-0.380) > 1e-6 || math.Abs(cv50PP-0.368) > 1e-6 {
		t.Errorf("unexpected plastic Pall Table 4 C_V constants: 25mm=%.3f 38mm=%.3f 50mm=%.3f", cv25PP, cv38PP, cv50PP)
	}

	// N2: Authentic Cornell, Knapp & Fair (1960) / Bolles & Fair (1982) gas-film HTU_G helper.
	rhoL, muL, sigL := thermo.LiquidWaterProperties(defRes.QuenchedGas.Temperature)
	hgSmall := ComputeCornellGasHTU(
		0.25, 1.20, 0.0254, 65.0,
		(defRes.PackedBed.LiquidFluxM3M2Hr/3600.0)*rhoL,
		float64(defRes.QuenchedGas.Density), float64(defRes.QuenchedGas.Viscosity), defRes.PackedBed.HClGasDiffusivityM2S,
		rhoL, muL, sigL, false,
	)
	hgLargeCol := ComputeCornellGasHTU(
		0.50, 1.20, 0.0254, 65.0,
		(defRes.PackedBed.LiquidFluxM3M2Hr/3600.0)*rhoL,
		float64(defRes.QuenchedGas.Density), float64(defRes.QuenchedGas.Viscosity), defRes.PackedBed.HClGasDiffusivityM2S,
		rhoL, muL, sigL, false,
	)
	if hgSmall < 0.15 || hgSmall > 0.55 || hgLargeCol <= hgSmall {
		t.Errorf("Cornell HTU_G unexpected: D=0.25m -> %.3f m, D=0.50m -> %.3f m", hgSmall, hgLargeCol)
	}

	// N3: Goldberg & Parker (1985) hot-sump SO2 VLE back-pressure & low-pH equilibrium pinch on coal_salt.
	yEqPH8 := ComputeSO2EquilibriumBackPressurePPM(357.5, 101325.0, 8.0, 0.10)
	yEqPH6 := ComputeSO2EquilibriumBackPressurePPM(357.5, 101325.0, 6.0, 0.10)
	if yEqPH8 >= 1.0 || yEqPH6 <= 25.0 {
		t.Errorf("hot-sump 84.4 C SO2 VLE back-pressure unexpected: pH 8.0 = %.3f ppm (want < 1), pH 6.0 = %.2f ppm (want > 25)",
			yEqPH8, yEqPH6)
	}
	coalPH8 := model.DefaultSaltKilnInput()
	coalPH8.FuelType = model.FuelCoalSalt
	coalPH8.SumpPHTarget = 8.0
	resCoal8, err := d.Design(coalPH8)
	if err != nil {
		t.Fatalf("Design(coal_salt pH 8.0): %v", err)
	}
	coalPH6 := coalPH8
	coalPH6.SumpPHTarget = 6.0
	resCoal6, err := d.Design(coalPH6)
	if err != nil {
		t.Fatalf("Design(coal_salt pH 6.0): %v", err)
	}
	if resCoal8.PackedBed.SO2RemovalEfficiency < 0.85 || resCoal6.PackedBed.SO2RemovalEfficiency >= resCoal8.PackedBed.SO2RemovalEfficiency-0.03 {
		t.Errorf("expected low-pH hot-sump VLE pinch to reduce coal SO2 removal: pH 8.0 = %.3f vs pH 6.0 = %.3f",
			resCoal8.PackedBed.SO2RemovalEfficiency, resCoal6.PackedBed.SO2RemovalEfficiency)
	}
	hasSO2Warn := false
	for _, w := range resCoal6.Warnings {
		if strings.Contains(w, "SO2 LOW-PH EQUILIBRIUM PINCH WARNING") {
			hasSO2Warn = true
		}
	}
	if !hasSO2Warn {
		t.Errorf("expected SO2 LOW-PH EQUILIBRIUM PINCH WARNING at pH 6.0, got %v", resCoal6.Warnings)
	}

	// N4: Robbins (1991) irrigated bed dP and chevron demister dP.
	dpLo, err := RobbinsIrrigatedPressureDrop(170.0, 1.0, 0.80, 0.0025, rhoL, muL, 1.2)
	if err != nil {
		t.Fatalf("RobbinsIrrigatedPressureDrop: %v", err)
	}
	dpHi, err := RobbinsIrrigatedPressureDrop(318.0, 1.3, 0.80, 0.0040, rhoL, muL, 1.2)
	if err != nil || dpHi <= dpLo || dpLo <= 20.0 {
		t.Errorf("RobbinsIrrigatedPressureDrop monotonicity failed: lo=%.1f Pa hi=%.1f Pa err=%v", dpLo, dpHi, err)
	}
	demDP := ChevronDemisterPressureDrop(1.3, 0.80)
	if demDP < 20.0 || demDP > 75.0 {
		t.Errorf("ChevronDemisterPressureDrop(1.3 m/s, 0.80 kg/m3) = %.1f Pa, want in [20, 75] Pa", demDP)
	}

	// N1: Wilson & Geankoplis (1966) two-regime (Re < 55 and Re >= 55) packed-bed Brownian diffusion with true a_t.
	// At d_r = 25.4 mm, rho = 0.85, mu = 1.9e-5: Re = 55 occurs at v_sup = 55 * 1.9e-5 / (0.85 * 0.0254) = 0.0484 m/s.
	effLowRe := PackedBedDiffusionEfficiencyWithProps(0.15e-6, 1.5, 0.0254, 207.0, 0.90, 0.42, 0.047, 357.5, 0.85, 1.9e-5, mfpSea)
	effHighRe := PackedBedDiffusionEfficiencyWithProps(0.15e-6, 1.5, 0.0254, 207.0, 0.90, 0.42, 0.050, 357.5, 0.85, 1.9e-5, mfpSea)
	if effLowRe <= 0 || effHighRe <= 0 || math.Abs(effLowRe-effHighRe) > 0.015 {
		t.Errorf("Wilson-Geankoplis Re=55 crossover discontinuity: Re<55=%.4f vs Re>=55=%.4f", effLowRe, effHighRe)
	}
	effArea207 := PackedBedDiffusionEfficiencyWithProps(0.35e-6, 1.5, 0.0254, 207.0, 0.90, 0.42, 1.3, 357.5, 0.85, 1.9e-5, mfpSea)
	effArea341 := PackedBedDiffusionEfficiencyWithProps(0.35e-6, 1.5, 0.0160, 341.0, 0.87, 0.42, 1.3, 357.5, 0.85, 1.9e-5, mfpSea)
	if effArea341 <= effArea207 {
		t.Errorf("expected higher packing specific area (341 vs 207 m^-1) to increase Stage 3 diffusion capture: %.4f vs %.4f",
			effArea341, effArea207)
	}
}

func TestRadialBlowerLowSpecificSpeedDiskFrictionNV1(t *testing.T) {
	// 1. Guard & BEP branches: non-enlarged wheel retains 0.62 BEP efficiency; ultra-tiny Q hits 0.25 floor.
	if eta := RadialBlowerStaticEfficiency(0, 5000, 0.8, 1.9e-5, 0.65, 0.10, 3500); eta != blowerStaticEfficiency {
		t.Errorf("zero-flow guard efficiency = %.3f, want %.3f", eta, blowerStaticEfficiency)
	}
	if eta := RadialBlowerStaticEfficiency(0.50, 1200, 0.85, 0, 0.25, 0.28, 2800); eta != blowerStaticEfficiency {
		t.Errorf("unclamped BEP wheel efficiency = %.3f, want %.3f", eta, blowerStaticEfficiency)
	}
	if eta := RadialBlowerStaticEfficiency(0.015, 6000, 0.80, 1.9e-5, 0.72, 0.04, 3520); eta != blowerMinStaticEff {
		t.Errorf("extreme low-Ns efficiency floor = %.3f, want %.3f", eta, blowerMinStaticEff)
	}

	// 2. Reference wood_salt_24 design: 25.6" wheel @ ~3,520 RPM -> ~44% static efficiency (~2.11 BHP hot -> 3.0 HP motor)
	// and HV5a clear-ID refractory warning.
	d := NewDesigner()
	res, err := d.Design(model.DefaultSaltKilnInput())
	if err != nil {
		t.Fatalf("Design(DefaultSaltKilnInput): %v", err)
	}
	if res.Blower.Efficiency < 0.38 || res.Blower.Efficiency > 0.48 {
		t.Errorf("wood_salt_24 Blower.Efficiency = %.3f, want [0.38, 0.48]", res.Blower.Efficiency)
	}
	if res.Blower.ShaftPowerHP < 2.00 || res.Blower.ShaftPowerHP > 2.55 {
		t.Errorf("wood_salt_24 ShaftPowerHP = %.2f, want [2.00, 2.55] BHP", res.Blower.ShaftPowerHP)
	}
	if res.Blower.RecommendedMotorHP != 3.0 {
		t.Errorf("wood_salt_24 RecommendedMotorHP = %.1f, want 3.0 HP", res.Blower.RecommendedMotorHP)
	}
	foundClearID := false
	for _, w := range res.Warnings {
		if strings.Contains(w, "CLEAR INSIDE BORE") && strings.Contains(w, "outer steel casing OD") {
			foundClearID = true
		}
	}
	if !foundClearID {
		t.Errorf("HV5a: expected CLEAR INSIDE BORE refractory warning on 2400 F kiln, got %v", res.Warnings)
	}
}

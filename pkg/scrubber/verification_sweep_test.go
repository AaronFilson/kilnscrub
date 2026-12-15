package scrubber

import (
	"math"
	"testing"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

func TestVerificationSweep_GoldbergParkerSO2AndCornellAndVenturi(t *testing.T) {
	// 1. Goldberg & Parker (1985, S04) SO2 VLE back-pressure at 25 C & 84 C:
	// At 25 C (298.15 K), 101325 Pa, pH 7.0, 0.05 mol/L total S(IV):
	//   K_H = 1.23 mol/(kg*bar), K_a1 = 0.0139, K_a2 = 6.72e-8.
	//   f0 = 1 / (1 + K_a1/[H+] + K_a1*K_a2/[H+]^2) = 1 / (1 + 1.39e5 + 9.3408e4) = 4.3028e-6.
	//   m_SIV = 0.05 / 0.9970 = 0.05015 mol/kg -> p_SO2_bar = (m_SIV * f0) / 1.23 = 1.754e-7 bar -> 0.173 ppm.
	eq25 := ComputeSO2EquilibriumBackPressurePPM(298.15, 101325.0, 7.0, 0.05)
	if math.Abs(eq25-0.173) > 0.01 {
		t.Errorf("Goldberg-Parker 25 C SO2 VLE = %.4f ppm, want ~0.173 ppm", eq25)
	}
	// At 84 C (357.15 K), exothermic dissolution (dH = -26.97 kJ/mol, dH1 = -17.80 kJ/mol) raises
	// equilibrium back-pressure significantly (by ~25-40x vs 25 C, NOT the old 3.3x enthalpy error!).
	eq84 := ComputeSO2EquilibriumBackPressurePPM(357.15, 101325.0, 7.0, 0.05)
	ratio := eq84 / eq25
	if ratio < 20.0 || ratio > 45.0 {
		t.Errorf("Goldberg-Parker 84 C / 25 C SO2 VLE ratio = %.2f (eq84=%.3f ppm), want in [20, 45]", ratio, eq84)
	}

	// 2. Cornell gas-film HTU uses exact 0.50 liquid mass-velocity exponent (Sinnott SI 0.011 = 0.3048/737.3381^0.5):
	// Doubling L_mass (holding flooding % fixed) must scale H_G by 2^(-0.5) = 0.7071 (not 2^(-0.6) = 0.6598).
	htuL1 := ComputeCornellGasHTU(0.35, 1.5, 0.0254, 55.0, 2.0, 0.85, 1.65e-5, 2.2e-5, 969.0, 3.4e-4, 0.062, false)
	htuL2 := ComputeCornellGasHTU(0.35, 1.5, 0.0254, 55.0, 4.0, 0.85, 1.65e-5, 2.2e-5, 969.0, 3.4e-4, 0.062, false)
	if htuL1 <= 0 || htuL2 <= 0 {
		t.Fatalf("Cornell HTU non-positive: htuL1=%v htuL2=%v", htuL1, htuL2)
	}
	expRatio := htuL2 / htuL1
	if math.Abs(expRatio-math.Pow(2.0, -0.5)) > 1e-4 {
		t.Errorf("Cornell HTU liquid exponent ratio = %.6f, want 2^(-0.5) = %.6f", expRatio, math.Pow(2.0, -0.5))
	}

	// 3. Explicit PackingName governs ceramic vs plastic material (even if voidage <= 0.78 on dense plastic):
	in := model.DefaultSaltKilnInput()
	in.PackingName = "Dense Polypropylene Mini-Packing"
	in.PackingVoidage = 0.76
	d, err := NewDesigner().Design(in)
	if err != nil {
		t.Fatalf("Design dense plastic: %v", err)
	}
	if d.PackedBed.PerrysMWRM3M2Hr < 4.0 {
		t.Errorf("explicit polypropylene packing with voidage=0.76 was misclassified as ceramic: PerrysMWR=%.2f m3/(m2*h)", d.PackedBed.PerrysMWRM3M2Hr)
	}

	// 4. Quench NozzleCount matches SprayHardware primary+trim count across studio & co-op scales:
	for _, vol := range []float64{24.0, 48.0} {
		in2 := model.DefaultSaltKilnInput()
		in2.KilnVolumeCuFt = vol
		d2, err := NewDesigner().Design(in2)
		if err != nil {
			t.Fatalf("Design vol=%.0f: %v", vol, err)
		}
		wantNoz := d2.Quench.SprayHardware.PrimaryNozzleCount + d2.Quench.SprayHardware.TrimNozzleCount
		if d2.Quench.NozzleCount < wantNoz {
			t.Errorf("vol=%.0f: Quench.NozzleCount=%d < Primary(%d)+Trim(%d)=%d",
				vol, d2.Quench.NozzleCount, d2.Quench.SprayHardware.PrimaryNozzleCount, d2.Quench.SprayHardware.TrimNozzleCount, wantNoz)
		}
	}

	// 5. DefaultSafetyLimits().MinWaterFlow matches 0.67 GPM (ceil(1.15 * 0.5767)):
	minGPM := model.DefaultSafetyLimits().MinWaterFlow.GPM()
	if math.Abs(minGPM-0.67) > 0.005 {
		t.Errorf("DefaultSafetyLimits().MinWaterFlow = %.3f GPM, want 0.67 GPM", minGPM)
	}

	// 6. FastFireThermalMultiplier returns 1.0 safely on NaN firing duration (no NaN propagation):
	nanIn := model.DefaultSaltKilnInput()
	nanIn.FiringDurationHours = math.NaN()
	if mult := FastFireThermalMultiplier(nanIn); math.IsNaN(mult) || mult != 1.0 {
		t.Errorf("FastFireThermalMultiplier(NaN) = %v, want 1.0", mult)
	}

	// 7. Altitude-invariant MOUDI soot physical diameter inversion:
	seaIn := model.DefaultSaltKilnInput()
	seaIn.AmbientPressurePa = 101325.0
	cuscoIn := seaIn
	cuscoIn.AmbientPressurePa = 66800.0
	dSea, err := NewDesigner().Design(seaIn)
	if err != nil {
		t.Fatalf("Design sea level: %v", err)
	}
	dCusco, err := NewDesigner().Design(cuscoIn)
	if err != nil {
		t.Fatalf("Design Cusco: %v", err)
	}
	if dSea.Venturi.OverallWoodSmokePM25Efficiency <= 0 || dCusco.Venturi.OverallWoodSmokePM25Efficiency <= 0 {
		t.Errorf("expected positive wood-smoke efficiency at both altitudes: sea=%.4f cusco=%.4f",
			dSea.Venturi.OverallWoodSmokePM25Efficiency, dCusco.Venturi.OverallWoodSmokePM25Efficiency)
	}
	// Longer MFP at Cusco altitude raises Cunningham slip slightly (higher or comparable fine soot capture),
	// rather than artificially shrinking physical soot diameter.
	if dCusco.Venturi.OverallWoodSmokePM25Efficiency < dSea.Venturi.OverallWoodSmokePM25Efficiency*0.80 {
		t.Errorf("Cusco wood-smoke capture (%.4f) dropped anomalously vs sea level (%.4f)",
			dCusco.Venturi.OverallWoodSmokePM25Efficiency, dSea.Venturi.OverallWoodSmokePM25Efficiency)
	}

	// 8. Verify LiquidWaterProperties consistency at hot quench temperature:
	rho84, _, _ := thermo.LiquidWaterProperties(357.15)
	if rho84 < 960.0 || rho84 > 975.0 {
		t.Errorf("LiquidWaterProperties(84 C) rho=%.2f kg/m3 out of expected [960, 975]", rho84)
	}
}

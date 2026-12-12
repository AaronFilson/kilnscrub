package thermo_test

import (
	"math"
	"testing"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

func TestPartialQuenchOutletTemperature(t *testing.T) {
	in := model.DefaultSaltKilnInput()
	inletGas, err := scrubber.ComputeInletFlueGas(in)
	if err != nil {
		t.Fatalf("ComputeInletFlueGas: %v", err)
	}
	sprayT := model.CelsiusToKelvin(20.0)

	cases := []struct {
		evapFraction float64
		wantOutletF  float64
	}{
		{1.000, 183.9},
		{0.995, 190.2},
		{0.990, 196.5},
		{0.980, 209.2},
		{0.970, 222.1},
		{0.950, 248.1},
		{0.900, 315.2},
	}

	for _, tc := range cases {
		outGas, tOutK, err := thermo.SolvePartialAdiabaticQuench(inletGas, sprayT, in.AmbientPressurePa, tc.evapFraction)
		if err != nil {
			t.Fatalf("SolvePartialAdiabaticQuench(frac=%.3f): %v", tc.evapFraction, err)
		}
		gotF := tOutK.Fahrenheit()
		if math.Abs(gotF-tc.wantOutletF) > 0.5 {
			t.Errorf("evapFraction=%.3f: OutletTemp = %.2f F, want %.1f +/- 0.5 F", tc.evapFraction, gotF, tc.wantOutletF)
		}
		if math.Abs(outGas.SumMoleFractions()-1.0) > 1e-6 {
			t.Errorf("evapFraction=%.3f: SumMoleFractions = %.9f, want 1.0", tc.evapFraction, outGas.SumMoleFractions())
		}
	}

	// Zero-water dry limit returns dry inlet temperature.
	_, zeroT, err := thermo.SolvePartialAdiabaticQuench(inletGas, sprayT, in.AmbientPressurePa, 0.0)
	if err != nil {
		t.Fatalf("SolvePartialAdiabaticQuench(frac=0): %v", err)
	}
	if math.Abs(zeroT.Fahrenheit()-2400.0) > 0.5 {
		t.Errorf("evapFraction=0: OutletTemp = %.2f F, want 2400.0 F", zeroT.Fahrenheit())
	}

	// Negative fraction clamps safely to the dry-gas limit, while NaN/Inf returns an error.
	if _, negT, err := thermo.SolvePartialAdiabaticQuench(inletGas, sprayT, in.AmbientPressurePa, -0.05); err != nil || math.Abs(negT.Fahrenheit()-2400.0) > 0.5 {
		t.Errorf("expected negative evapFraction to clamp to dry 2400.0 F, got %.2f F (err=%v)", negT.Fahrenheit(), err)
	}
	if _, _, err := thermo.SolvePartialAdiabaticQuench(inletGas, sprayT, in.AmbientPressurePa, math.NaN()); err == nil {
		t.Errorf("expected error for NaN evapFraction, got nil")
	}
}

func TestPartialQuenchFlatAboveDemand(t *testing.T) {
	in := model.DefaultSaltKilnInput()
	inletGas, err := scrubber.ComputeInletFlueGas(in)
	if err != nil {
		t.Fatalf("ComputeInletFlueGas: %v", err)
	}
	sprayT := model.CelsiusToKelvin(20.0)

	for _, frac := range []float64{1.10, 1.50, 2.00} {
		_, tOutK, err := thermo.SolvePartialAdiabaticQuench(inletGas, sprayT, in.AmbientPressurePa, frac)
		if err != nil {
			t.Fatalf("SolvePartialAdiabaticQuench(frac=%.2f): %v", frac, err)
		}
		gotF := tOutK.Fahrenheit()
		if math.Abs(gotF-183.9) > 0.1 {
			t.Errorf("recirculating overspray frac=%.2f: OutletTemp = %.2f F, want 183.9 +/- 0.1 F", frac, gotF)
		}
	}
}

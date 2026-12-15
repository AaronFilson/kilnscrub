package scrubber

import (
	"fmt"
	"math"
	"strings"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// Stage 3 packed-bed HCl absorber & chevron mist eliminator engineering constants.
const (
	packedBedTargetFloodFrac     = 0.60   // Design target 60% of flooding velocity for brine/acid-gas absorbers (EPA Cost Manual / Perry's Sec. 14; safely <= 75% limit)
	packedBedMaxFloodPct         = 75.0   // Hard upper bound on PercentOfFlood (0..100 scale)
	packedBedMinDiamM            = 0.25   // Minimum practical CPVC/PP column diameter [m]
	packedBedMinHeightM          = 0.60   // Minimum practical packing depth [m]
	packedBedLGRatioVol          = 0.0028 // Counter-current scrubbing liquor-to-gas ratio [m^3/m^3] (~21 gal/1000 ft^3)
	packedBedMinWettingFlux      = 0.0014 // Minimum wetting liquid flux [m^3/(m^2*s)] (~2.0 GPM/ft^2)
	packedBedSumpResTimeSec      = 240.0  // 4-minute recirculation sump holdup time [s]
	packedBedMinSumpVolM3        = 0.06   // Minimum sump volume [m^3] (~16 US gal)
	packedBedWallThinM           = 0.006  // 6 mm CPVC/PP shell thickness
	packedBedWallThickM          = 0.008  // 8 mm CPVC/PP shell thickness for larger columns
	packedBedDemisterHeightM     = 0.20   // 3-pass polypropylene chevron vane mist eliminator height [m]
	chevron3PassVaneLossN        = 6.5    // 3-pass chevron vane pack loss coefficient [velocity heads] (Calvert et al. 1975, EPA-650/2-74-119-b; Perry's 8th ed. Sec. 14; Koch-Glitsch FLEXICHEVRON: N ~ 3-10)
	chevronCassetteFreeAreaFrac  = 0.35   // Top baffled mist-eliminator cassette free-area contraction ratio accelerating column gas (~1.7 m/s) into chevron impaction window (~4.8 m/s)
	packedBedMaterialSpec        = "CPVC / Polypropylene"
	packedBedRefSpecificAreaM2M3 = 207.0                  // Specific surface area a_p [m^2/m^3] for 1" (0.0254 m) PP Pall rings (Perry's 8th ed. Table 14-13)
	packedBedRefNominalDiamM     = 0.0254                 // Reference nominal ring size [m] (1 inch)
	nahco3MWKgPerMol             = model.NaHCO3MWKgPerMol // NaHCO3 molar mass [kg/mol]
	nahco3ExcessFactor           = 1.15                   // 15% excess alkalinity buffer for pH 7.5-8.5 control
	liquidWaterViscosityPaSec    = 0.001                  // 1.0 cP reference viscosity [Pa*s] converting SI Pa*s to centipoise
	referenceWaterDensityKgM3    = 998.2                  // 20 C reference liquid water density [kg/m^3] in Leva (1992) & EPA Eq. 1.19
	// defaultPPCriticalSigmaNM is the Zisman critical surface tension [N/m] of virgin isotactic polypropylene
	// (30.5 mN/m compiled mean across 29-31 mN/m: Shafrin in Polymer Handbook, 4th ed., Wiley 1999, Sec. VI/521;
	// Owens & Wendt 1969, J. Appl. Polym. Sci. 13:1741-1747; Accu Dyne Test ASTM D2578; vs Flagiello et al. 2021
	// ChemEngineering 5(3):43 Table 1 generic plastic 0.033 N/m).
	defaultPPCriticalSigmaNM = 0.0305
	// defaultCeramicCritSigmaNM is unglazed chemical stoneware critical surface tension [N/m]
	// (Onda et al. 1968; Flagiello et al. 2021, ChemEngineering 5(3):43, Table 1: 61 dyn/cm = 0.061 N/m).
	defaultCeramicCritSigmaNM = 0.061
	ondaMaldistributionFactor = 1.30 // Conservative +30% HTU maldistribution band on D/d_p < 15 studio columns (Perry's / Strigle)
)

// ErgunPressureDrop computes total dry packed-bed pressure drop [Pa] using the Ergun equation,
// matching fluids.packed_bed.dP_packed_bed(..., Method="Ergun") to machine precision:
//
//	dP/L = 150 * ((1 - eps)^2 / eps^3) * (mu * vs / dp^2) + 1.75 * ((1 - eps) / eps^3) * (rho * vs^2 / dp)
func ErgunPressureDrop(dp, voidage, vs, rho, mu, length float64) (model.Pascal, error) {
	if dp <= 0 || voidage <= 0 || voidage >= 1.0 || vs < 0 || rho < 0 || mu < 0 || length < 0 {
		return 0, fmt.Errorf("invalid Ergun parameters: dp=%v, voidage=%v, vs=%v, rho=%v, mu=%v, L=%v", dp, voidage, vs, rho, mu, length)
	}
	eps3 := voidage * voidage * voidage
	oneMinusEps := 1.0 - voidage
	viscous := 150.0 * (oneMinusEps * oneMinusEps / eps3) * (mu * vs / (dp * dp))
	inertial := 1.75 * (oneMinusEps / eps3) * (rho * vs * vs / dp)
	return model.Pascal((viscous + inertial) * length), nil
}

// RobbinsIrrigatedPressureDrop computes total irrigated random-packing bed pressure drop [Pa]
// per Robbins (1991, Chem. Eng. Prog. 87(5):87-91; Perry's Chemical Engineers' Handbook, 8th ed.,
// Sec. 14, Eq. 14-149 to 14-152) at atmospheric/sub-atmospheric operating pressures:
//
//	F_s    = U_t[ft/s] * sqrt(rho_G[lb/ft^3])
//	G_f    = 986 * F_s * sqrt(F_pd / 20)
//	L_f    = L[lb/(hr*ft^2)] * (62.4 / rho_L[lb/ft^3]) * sqrt(F_pd / 20) * mu_L[cP]^n   (n=0.1 for F_pd<=200, 0.2 for F_pd>200)
//	dP_dry = C_3 * G_f^2 * 10^(C_4 * L_f),   C_3 = 7.4e-8, C_4 = 2.7e-5   [in H2O / ft]
//	dP_tot = dP_dry + 0.4 * (L_f / 20000)^0.1 * dP_dry^4                  [in H2O / ft]
func RobbinsIrrigatedPressureDrop(
	dryPackingFactor1PerM, vSupMS, rhoGasKgM3, liquidFluxM3M2S, rhoLiquidKgM3, muLiquidPaS, heightM float64,
) (model.Pascal, error) {
	if dryPackingFactor1PerM <= 0 || vSupMS < 0 || rhoGasKgM3 <= 0 || liquidFluxM3M2S < 0 || rhoLiquidKgM3 <= 0 || muLiquidPaS <= 0 || heightM < 0 {
		return 0, fmt.Errorf("invalid Robbins (1991) irrigated pressure-drop inputs")
	}
	if vSupMS == 0 || heightM == 0 {
		return 0, nil
	}
	const (
		mToFt           = 3.280839895
		kgM3ToLbFt3     = 0.0624279606
		kgM2HrToLbFt2Hr = 0.2048161436
		inWCToPa        = 249.08891
		c3              = 7.4e-8
		c4              = 2.7e-5
	)
	fpdFt := dryPackingFactor1PerM * 0.3048
	utFtS := vSupMS * mToFt
	rhoGLbFt3 := rhoGasKgM3 * kgM3ToLbFt3
	rhoLLbFt3 := rhoLiquidKgM3 * kgM3ToLbFt3
	muLCP := muLiquidPaS / liquidWaterViscosityPaSec

	fs := utFtS * math.Sqrt(rhoGLbFt3)
	fpdSqrt := math.Sqrt(fpdFt / 20.0)
	gf := 986.0 * fs * fpdSqrt

	muExp := 0.1
	if fpdFt > 200.0 {
		muExp = 0.2
	}
	lLbHrFt2 := (liquidFluxM3M2S * 3600.0 * rhoLiquidKgM3) * kgM2HrToLbFt2Hr
	lf := lLbHrFt2 * (62.4 / rhoLLbFt3) * fpdSqrt * math.Pow(muLCP, muExp)

	expTerm := math.Min(4.0, c4*lf)
	dpDryInWCPerFt := c3 * gf * gf * math.Pow(10.0, expTerm)
	if dpDryInWCPerFt > 12.0 {
		dpDryInWCPerFt = 12.0
	}
	var dpLiqInWCPerFt float64
	if lf > 0 {
		dpDry2 := dpDryInWCPerFt * dpDryInWCPerFt
		dpLiqInWCPerFt = 0.4 * math.Pow(lf/20000.0, 0.1) * (dpDry2 * dpDry2)
	}
	dpInWCPerFt := math.Min(15.0, dpDryInWCPerFt+dpLiqInWCPerFt)
	totalPa := dpInWCPerFt * (heightM * mToFt) * inWCToPa
	return model.Pascal(totalPa), nil
}

// ChevronDemisterPressureDrop evaluates the pressure drop [Pa] across a 3-pass chevron vane mist
// eliminator cassette (Calvert, Yung & Leung 1975, EPA-650/2-74-119-b; Perry's 8th ed. Sec. 14;
// Koch-Glitsch FLEXICHEVRON: N ~ 6.5 velocity heads across the baffled cassette throat velocity
// v_cassette = v_sup / chevronCassetteFreeAreaFrac, floored at 35 Pa).
func ChevronDemisterPressureDrop(vSupColumnMS, rhoGasKgM3 float64) model.Pascal {
	if vSupColumnMS <= 0 || rhoGasKgM3 <= 0 {
		return 35.0
	}
	vCassette := vSupColumnMS / chevronCassetteFreeAreaFrac
	dpPa := chevron3PassVaneLossN * 0.5 * rhoGasKgM3 * vCassette * vCassette
	return model.Pascal(math.Max(35.0, dpPa))
}

// leva1992PropertyFactors evaluates the liquid density and viscosity correction functions f(rho_L)
// and f(mu_L) accompanying Leva's (Jan. 1992, Chem. Eng. Prog. 88(1):65-72) flooding correlation in
// Seider, Seader, Lewin & Widagdo (Product and Process Design Principles, 3rd ed., 2009, Eq. 19.16-19.18, p. 506)
// and Haque & Palanki (2025, Processes 13(2):424, Table 2):
//
//	f(rho_L) = -0.8787 + 2.6776*r - 0.6313*r^2,   r = rho_H2O / rho_L in [0.65, 1.4]
//	f(mu_L)  = 0.96 * mu_L[cP]^0.19,              mu_L in [0.3, 20.0] cP
//
// Out-of-range inputs are clamped to the stated validity domain and return a diagnostic warning string.
func leva1992PropertyFactors(rhoLiquidKgM3, muLiquidPaS float64) (fRho, fMu float64, warn string) {
	rRaw := referenceWaterDensityKgM3 / rhoLiquidKgM3
	muCPRaw := muLiquidPaS / liquidWaterViscosityPaSec
	rEval := math.Max(0.65, math.Min(1.40, rRaw))
	muCPEval := math.Max(0.30, math.Min(20.0, muCPRaw))
	var notes []string
	if rRaw < 0.65 || rRaw > 1.40 {
		notes = append(notes, fmt.Sprintf("density ratio rho_H2O/rho_L=%.3f outside Seider Eq. 19.17 domain [0.65, 1.40] (clamped to %.2f)", rRaw, rEval))
	}
	if muCPRaw < 0.30 || muCPRaw > 20.0 {
		notes = append(notes, fmt.Sprintf("liquid viscosity %.3f cP outside Seider Eq. 19.18 domain [0.30, 20.0] cP (clamped to %.2f cP)", muCPRaw, muCPEval))
	}
	fRho = -0.8787 + 2.6776*rEval - 0.6313*rEval*rEval
	fMu = 0.96 * math.Pow(muCPEval, 0.19)
	if len(notes) > 0 {
		warn = "LEVA (1992) FLOODING VALIDITY LIMIT: " + strings.Join(notes, "; ") + "."
	}
	return fRho, fMu, warn
}

// EckertFloodingVelocity estimates the column flooding superficial gas velocity [m/s]
// via Leva's (Jan. 1992, Chem. Eng. Prog. 88(1):65-72) flooding correlation as presented in
// Seider, Seader, Lewin & Widagdo (Product and Process Design Principles, 3rd ed., 2009, Eq. 19.15-19.18, p. 506)
// and Haque & Palanki (2025, Processes 13(2):424, Table 2):
//
//	ln(Y) = -3.7121 - 1.0371*ln(X) - 0.1501*(ln(X))^2 - 0.007544*(ln(X))^3
//	Y     = (U_f^2 * F_p / g) * (rho_G / rho_H2O) * f(rho_L) * f(mu_L)
func EckertFloodingVelocity(
	liquidMassFlowKgS float64,
	gasMassFlowKgS float64,
	rhoGas float64,
	rhoLiquid float64,
	packingFactor1PerM float64,
	muLiquidPaS float64,
) (model.MetersPerSec, error) {
	if gasMassFlowKgS <= 0 || rhoGas <= 0 || rhoLiquid <= 0 || packingFactor1PerM <= 0 || muLiquidPaS <= 0 {
		return 0, fmt.Errorf("invalid Leva (1992) / GPDC flooding inputs")
	}

	// Flow parameter X = (L/G)_mass * sqrt(rho_G / rho_L).
	x := (liquidMassFlowKgS / gasMassFlowKgS) * math.Sqrt(rhoGas/rhoLiquid)
	if x < 0.01 {
		x = 0.01
	}
	if x > 5.0 {
		x = 5.0
	}
	lnX := math.Log(x)
	lnY := -3.7121 - 1.0371*lnX - 0.1501*lnX*lnX - 0.007544*lnX*lnX*lnX
	yFlood := math.Exp(lnY)

	fRho, fMu, _ := leva1992PropertyFactors(rhoLiquid, muLiquidPaS)
	vFloodSq := (yFlood * model.StandardGravity * (referenceWaterDensityKgM3 / rhoGas)) / (packingFactor1PerM * fRho * fMu)
	if vFloodSq <= 0 || math.IsNaN(vFloodSq) || math.IsInf(vFloodSq, 0) {
		return 0, fmt.Errorf("non-positive Leva (1992) flooding velocity squared: %v", vFloodSq)
	}
	return model.MetersPerSec(math.Sqrt(vFloodSq)), nil
}

// EPAFloodingVelocity computes the column flooding superficial gas velocity [m/s] via U.S. EPA
// Air Pollution Control Cost Manual (6th ed., EPA/452/B-02-001, Sec. 5.2 Ch. 1, Eq. 1.19;
// Chen 1984, Chem. Eng. 91(5):40 fit to the Sherwood-Shipley-Holloway / Lobo-Friend flooding line):
//
//	log10(B) = -1.6678 - 1.085*log10(A) - 0.29655*(log10(A))^2
//	v_flood  = sqrt( (B * g * (rho_L / rho_G)) / (F_p * psi * mu_L[cP]^0.2) )
//
// where A = (L/G)_mass * sqrt(rho_G / rho_L) and psi = rho_water,20C / rho_L.
func EPAFloodingVelocity(
	liquidMassFlowKgS float64,
	gasMassFlowKgS float64,
	rhoGas float64,
	rhoLiquid float64,
	packingFactor1PerM float64,
	muLiquidPaS float64,
) (model.MetersPerSec, error) {
	if gasMassFlowKgS <= 0 || rhoGas <= 0 || rhoLiquid <= 0 || packingFactor1PerM <= 0 || muLiquidPaS <= 0 {
		return 0, fmt.Errorf("invalid EPA Eq. 1.19 flooding inputs")
	}
	a := (liquidMassFlowKgS / gasMassFlowKgS) * math.Sqrt(rhoGas/rhoLiquid)
	if a < 0.01 {
		a = 0.01
	}
	if a > 5.0 {
		a = 5.0
	}
	logA := math.Log10(a)
	logB := -1.6678 - 1.085*logA - 0.29655*logA*logA
	bVal := math.Pow(10.0, logB)
	psi := 998.2 / rhoLiquid
	viscCP02 := math.Pow(muLiquidPaS/liquidWaterViscosityPaSec, 0.2)
	vFloodSq := (bVal * model.StandardGravity * (rhoLiquid / rhoGas)) / (packingFactor1PerM * psi * viscCP02)
	if vFloodSq <= 0 || math.IsNaN(vFloodSq) || math.IsInf(vFloodSq, 0) {
		return 0, fmt.Errorf("non-positive EPA flooding velocity squared: %v", vFloodSq)
	}
	return model.MetersPerSec(math.Sqrt(vFloodSq)), nil
}

// FloodingVelocityWithBasis evaluates column flooding superficial gas velocity [m/s] using either
// model.FloodingCorrelationLeva1992 (default; also accepts alias "turton_leva") or model.FloodingCorrelationEPAEq1_19.
func FloodingVelocityWithBasis(
	liquidMassFlowKgS float64,
	gasMassFlowKgS float64,
	rhoGas float64,
	rhoLiquid float64,
	packingFactor1PerM float64,
	muLiquidPaS float64,
	basis string,
) (model.MetersPerSec, error) {
	if basis == model.FloodingCorrelationEPAEq1_19 {
		return EPAFloodingVelocity(liquidMassFlowKgS, gasMassFlowKgS, rhoGas, rhoLiquid, packingFactor1PerM, muLiquidPaS)
	}
	return EckertFloodingVelocity(liquidMassFlowKgS, gasMassFlowKgS, rhoGas, rhoLiquid, packingFactor1PerM, muLiquidPaS)
}

type brokawSpeciesParam struct {
	mwGPerMol float64
	sigmaA    float64
	epsOverK  float64
	delta     float64
}

func brokawPolarParam(mwGPerMol, dipoleDebye, vbCm3Mol, tbK float64) brokawSpeciesParam {
	delta := (1.94e3 * dipoleDebye * dipoleDebye) / (vbCm3Mol * tbK)
	factor := 1.0 + 1.3*delta*delta
	return brokawSpeciesParam{
		mwGPerMol: mwGPerMol,
		sigmaA:    math.Cbrt((1.585 * vbCm3Mol) / factor),
		epsOverK:  1.18 * factor * tbK,
		delta:     delta,
	}
}

var (
	// Polar Stockmayer parameters via Brokaw (1969), Ind. Eng. Chem. Process Des. Dev. 8(2):240-253
	// (Poling, Prausnitz & O'Connell, Properties of Gases and Liquids, 5th ed., Sec. 11-4).
	brokawHCl = brokawPolarParam(36.46094, 1.08, 30.6, 188.15)
	brokawH2O = brokawPolarParam(18.01528, 1.85, 18.7, 373.15)
	// Non-polar Lennard-Jones parameters (Poling et al. 5th ed., Appendix B / Table B-2).
	brokawN2  = brokawSpeciesParam{mwGPerMol: 28.0134, sigmaA: 3.798, epsOverK: 71.4, delta: 0}
	brokawCO2 = brokawSpeciesParam{mwGPerMol: 44.0095, sigmaA: 3.941, epsOverK: 195.2, delta: 0}
	brokawO2  = brokawSpeciesParam{mwGPerMol: 31.9988, sigmaA: 3.467, epsOverK: 106.7, delta: 0}
	brokawSO2 = brokawPolarParam(64.0638, 1.63, 43.8, 263.13)
)

func brokawBinaryDiffusivityM2S(a, b brokawSpeciesParam, tempK, pressurePa float64) float64 {
	if tempK <= 50.0 {
		tempK = 293.15
	}
	if pressurePa <= 100.0 {
		pressurePa = float64(model.StandardPressurePa)
	}
	pBar := pressurePa * 1e-5
	mAB := 2.0 / (1.0/a.mwGPerMol + 1.0/b.mwGPerMol)
	sigmaAB := math.Sqrt(a.sigmaA * b.sigmaA)
	epsAB := math.Sqrt(a.epsOverK * b.epsOverK)
	deltaAB := math.Sqrt(a.delta * b.delta)
	tStar := tempK / math.Max(epsAB, 1.0)

	// Neufeld-Janzen-Aziz (1972) collision integral + Brokaw (1969) polar Stockmayer term.
	omegaD := 1.06036/math.Pow(tStar, 0.15610) +
		0.19300/math.Exp(0.47635*tStar) +
		1.03587/math.Exp(1.52996*tStar) +
		1.76474/math.Exp(3.89411*tStar) +
		(0.19*deltaAB*deltaAB)/tStar

	dCm2S := (0.00266 * math.Pow(tempK, 1.5)) / (pBar * math.Sqrt(mAB) * sigmaAB * sigmaAB * omegaD)
	return dCm2S * 1e-4
}

// HClGasDiffusivityBrokawBlanc computes the mixture gas-phase diffusivity of HCl [m^2/s] in
// multi-component moist flue gas (H2O, N2, CO2, O2, SO2) using Brokaw (1969) polar Stockmayer
// binary diffusivities combined via Blanc's law (Poling et al. 5th ed., Sec. 11-4 & 11-7).
func HClGasDiffusivityBrokawBlanc(gas model.GasComposition) float64 {
	tK := float64(gas.Temperature)
	pPa := float64(gas.Pressure)
	carriers := []struct {
		y     float64
		param brokawSpeciesParam
	}{
		{math.Max(0, gas.H2O), brokawH2O},
		{math.Max(0, gas.N2), brokawN2},
		{math.Max(0, gas.CO2), brokawCO2},
		{math.Max(0, gas.O2), brokawO2},
		{math.Max(0, gas.SO2), brokawSO2},
	}
	var sumY float64
	for _, c := range carriers {
		sumY += c.y
	}
	if sumY <= 1e-9 {
		return brokawBinaryDiffusivityM2S(brokawHCl, brokawN2, tK, pPa)
	}
	var invD float64
	for _, c := range carriers {
		if c.y <= 0 {
			continue
		}
		dBin := brokawBinaryDiffusivityM2S(brokawHCl, c.param, tK, pPa)
		invD += (c.y / sumY) / math.Max(dBin, 1e-9)
	}
	if invD <= 0 {
		return 2.33e-5
	}
	return 1.0 / invD
}

// SO2GasDiffusivityBrokawBlanc computes the mixture gas-phase diffusivity of SO2 [m^2/s] in
// multi-component moist flue gas using Brokaw (1969) polar Stockmayer binary diffusivities + Blanc's law.
func SO2GasDiffusivityBrokawBlanc(gas model.GasComposition) float64 {
	tK := float64(gas.Temperature)
	pPa := float64(gas.Pressure)
	carriers := []struct {
		y     float64
		param brokawSpeciesParam
	}{
		{math.Max(0, gas.H2O), brokawH2O},
		{math.Max(0, gas.N2), brokawN2},
		{math.Max(0, gas.CO2), brokawCO2},
		{math.Max(0, gas.O2), brokawO2},
		{math.Max(0, gas.HCl), brokawHCl},
	}
	var sumY float64
	for _, c := range carriers {
		sumY += c.y
	}
	if sumY <= 1e-9 {
		return brokawBinaryDiffusivityM2S(brokawSO2, brokawN2, tK, pPa)
	}
	var invD float64
	for _, c := range carriers {
		if c.y <= 0 {
			continue
		}
		dBin := brokawBinaryDiffusivityM2S(brokawSO2, c.param, tK, pPa)
		invD += (c.y / sumY) / math.Max(dBin, 1e-9)
	}
	if invD <= 0 {
		return 1.77e-5
	}
	return 1.0 / invD
}

// ComputeSO2EquilibriumBackPressurePPM computes the vapor-liquid equilibrium SO2 mole fraction [ppmv]
// over an aqueous sulfite/bisulfite scrubber sump at temperature tempK [K], pressurePa [Pa], sumpPH,
// and accumulated total dissolved S(IV) concentration totalSIVMolar [mol/L] per Goldberg & Parker
// (1985, J. Res. Natl. Bur. Stand. 90(5):341-358; reference/sources/S04-nist-goldberg-parker-1985-so2.md):
//
//   - SO2(g) <=> SO2(aq):           K_H(298.15) = 1.23 mol/(kg*bar),    dH   = -26.97 kJ/mol
//   - SO2(aq) + H2O <=> H+ + HSO3-: K_a1(298.15) = 0.0139 mol/kg,       dH_1 = -17.80 kJ/mol
//   - HSO3- <=> H+ + SO3^2-:        K_a2(298.15) = 6.72e-8 mol/kg,      dH_2 = -3.65 kJ/mol
//
// Converts input totalSIVMolar [mol/L] to molality [mol/kg water] via liquid water density at tempK
// and converts equilibrium p_SO2 [bar] against total gas pressure in bar (P / 100,000 Pa).
func ComputeSO2EquilibriumBackPressurePPM(tempK, pressurePa, sumpPH, totalSIVMolar float64) float64 {
	if totalSIVMolar <= 0 {
		return 0
	}
	if tempK < 273.15 {
		tempK = 298.15
	}
	if pressurePa <= 100.0 {
		pressurePa = float64(model.StandardPressurePa)
	}
	if sumpPH < 1.0 {
		sumpPH = 6.0
	}
	invDeltaT := (1.0 / tempK) - (1.0 / 298.15)
	// van 't Hoff: K(T) = K(298.15) * exp(-(dH / R) * (1/T - 1/298.15))
	kH := 1.23 * math.Exp((26970.0/model.UniversalGasConst)*invDeltaT)    // mol/(kg*bar)
	ka1 := 0.0139 * math.Exp((17800.0/model.UniversalGasConst)*invDeltaT) // mol/kg
	ka2 := 6.72e-8 * math.Exp((3650.0/model.UniversalGasConst)*invDeltaT) // mol/kg

	rhoLKgM3, _, _ := thermo.LiquidWaterProperties(model.Kelvin(tempK))
	rhoWaterKgPerL := math.Max(0.80, rhoLKgM3/1000.0)
	totalSIVMolal := totalSIVMolar / rhoWaterKgPerL

	hPlus := math.Pow(10.0, -sumpPH)
	alpha0 := 1.0 / (1.0 + ka1/hPlus + (ka1*ka2)/(hPlus*hPlus))
	so2AqMolal := totalSIVMolal * alpha0
	pSO2Bar := so2AqMolal / math.Max(kH, 1e-6)
	pTotalBar := pressurePa / 100000.0
	return (pSO2Bar / math.Max(pTotalBar, 0.1)) * 1e6
}

// HClGasDiffusivityEPAAirScaled returns the U.S. EPA Air Pollution Control Cost Manual (6th ed.,
// EPA/452/B-02-001, Sec. 5.2 Ch. 1, Table 1.8) HCl-in-air reference diffusivity (0.187 cm^2/s at
// 25 C / 298.15 K, 1 atm) scaled by (T / 298.15)^1.75 * (101325 / P) [m^2/s].
func HClGasDiffusivityEPAAirScaled(tempK model.Kelvin, pressurePa model.Pascal) float64 {
	tK := float64(tempK)
	if tK <= 50.0 {
		tK = 293.15
	}
	pPa := float64(pressurePa)
	if pPa <= 100.0 {
		pPa = float64(model.StandardPressurePa)
	}
	return 0.187e-4 * math.Pow(tK/298.15, 1.75) * (float64(model.StandardPressurePa) / pPa)
}

// ComputePerrysMinimumWettingRateM3M2Hr returns Perry's Chemical Engineers' Handbook (8th ed.,
// Table 14-16 & Eq. 14-166, p. 14-79; Kister 1992 Table 8.1) minimum wetting rate [m^3/(m^2*h)]:
//   - Untreated plastic / polypropylene (sigma_c < 35 mN/m): 4.0 m^3/(m^2*h) * (200 / a_p)^0.5,
//     doubled to 8.0 * (200 / a_p)^0.5 for high-surface-tension aqueous liquor (sigma_L >= 50 mN/m).
//   - Unglazed ceramic / chemical stoneware (sigma_c ~ 61 mN/m): 0.5 m^3/(m^2*h) * (200 / a_p)^0.5,
//     doubled to 1.0 * (200 / a_p)^0.5 for aqueous liquor.
func ComputePerrysMinimumWettingRateM3M2Hr(specificAreaM2M3 float64, isCeramic bool, sigmaLiquidNM float64) float64 {
	baseM3M2Hr := 4.0
	if isCeramic {
		baseM3M2Hr = 0.5
	}
	waterMult := 1.0
	if sigmaLiquidNM >= 0.050 {
		waterMult = 2.0
	}
	return baseM3M2Hr * waterMult * math.Sqrt(200.0/math.Max(specificAreaM2M3, 20.0))
}

// BilletSchultesPackingParams returns size- and material-specific hydraulic mass-transfer constants
// (cV, cL, refSpecificArea [m^2/m^3], refVoidage) from Billet & Schultes (1999, Chem. Eng. Res. Des.
// 77(6):498-504) as compiled in Flagiello, Parisi, Lancia & Di Natale (2021, ChemEngineering 5(3):43, Table 4).
func BilletSchultesPackingParams(nominalDiamM float64, isCeramic bool) (cV, cL, refAreaM2M3, refVoidage float64) {
	if isCeramic {
		// Ceramic Raschig rings (Flagiello et al. 2021, Table 4):
		//   13 mm: a=370, eps=0.64, C_L=1.367, C_V=0.265
		//   15 mm: a=312, eps=0.69, C_L=1.276, C_V=0.401
		//   25 mm: a=190, eps=0.68, C_L=1.361, C_V=0.412
		//   38 mm: a=118, eps=0.68, C_L=1.536, C_V=0.230
		switch {
		case nominalDiamM <= 0.014:
			return 0.265, 1.367, 370.0, 0.640
		case nominalDiamM <= 0.020:
			return 0.401, 1.276, 312.0, 0.690
		case nominalDiamM <= 0.032:
			return 0.412, 1.361, 190.0, 0.680
		default:
			return 0.230, 1.536, 118.0, 0.680
		}
	}
	// Plastic (PP) Pall rings (Flagiello et al. 2021, Table 4):
	//   25 mm: a=225,   eps=0.887, C_L=0.905, C_V=0.446
	//   38 mm: a=151.1, eps=0.906, C_L=0.856, C_V=0.380
	//   50 mm: a=111.1, eps=0.919, C_L=1.139, C_V=0.368
	switch {
	case nominalDiamM <= 0.020:
		return 0.446, 0.905, 341.0, 0.870
	case nominalDiamM <= 0.032:
		return 0.446, 0.905, 225.0, 0.887
	case nominalDiamM <= 0.044:
		return 0.380, 0.856, 151.1, 0.906
	default:
		return 0.368, 1.139, 111.1, 0.919
	}
}

// ComputeBilletSchultesGasHTU evaluates the rate-based gas-phase height of a transfer unit HTU_G [m]
// for random packings per Billet & Schultes (1993, 1999, Chem. Eng. Res. Des. 77(6):498-504) using
// size-specific hydraulic constants from Flagiello et al. (2021, ChemEngineering 5(3):43, Table 4).
// Infers nominal ring diameter from specificAreaM2M3 when called directly; prefer ComputeBilletSchultesGasHTUForSize
// when nominalPackDiamM is explicitly known.
func ComputeBilletSchultesGasHTU(
	uGasMS float64,
	gasMolarFluxMolM2S float64,
	uLiquidMS float64,
	rhoGas, muGas, dGasM2S float64,
	tempK, pressurePa float64,
	rhoLiquid, muLiquid, sigmaLiquid float64,
	specificAreaM2M3, voidage float64,
	isCeramic bool,
	yHClIn, yHClOut float64,
) (aphFrac, kGMolM2SPa, htuGM float64, err error) {
	refArea := 225.0
	if isCeramic {
		refArea = 190.0
	}
	inferredDiamM := 0.0254
	if specificAreaM2M3 > 0 {
		inferredDiamM = 0.0254 * (refArea / specificAreaM2M3)
	}
	return ComputeBilletSchultesGasHTUForSize(
		uGasMS, gasMolarFluxMolM2S, uLiquidMS,
		rhoGas, muGas, dGasM2S, tempK, pressurePa,
		rhoLiquid, muLiquid, sigmaLiquid,
		specificAreaM2M3, voidage, inferredDiamM, isCeramic,
		yHClIn, yHClOut,
	)
}

// ComputeBilletSchultesGasHTUForSize evaluates Billet & Schultes (1999) gas-phase HTU_G [m] using
// size-specific C_V parameters from Flagiello et al. (2021, ChemEngineering 5(3):43, Table 4).
func ComputeBilletSchultesGasHTUForSize(
	uGasMS float64,
	gasMolarFluxMolM2S float64,
	uLiquidMS float64,
	rhoGas, muGas, dGasM2S float64,
	tempK, pressurePa float64,
	rhoLiquid, muLiquid, sigmaLiquid float64,
	specificAreaM2M3, voidage, nominalPackDiamM float64,
	isCeramic bool,
	yHClIn, yHClOut float64,
) (aphFrac, kGMolM2SPa, htuGM float64, err error) {
	if uGasMS <= 0 || gasMolarFluxMolM2S <= 0 || uLiquidMS <= 0 ||
		rhoGas <= 0 || muGas <= 0 || dGasM2S <= 0 || tempK <= 0 || pressurePa <= 0 ||
		rhoLiquid <= 0 || muLiquid <= 0 || sigmaLiquid <= 0 || specificAreaM2M3 <= 0 || voidage <= 0.1 || voidage >= 1.0 {
		return 0, 0, 0, fmt.Errorf("invalid Billet-Schultes correlation parameters")
	}
	if nominalPackDiamM <= 0 {
		nominalPackDiamM = 0.0254
	}
	cV, _, _, _ := BilletSchultesPackingParams(nominalPackDiamM, isCeramic)
	nuL := muLiquid / rhoLiquid
	nuV := muGas / rhoGas
	dh := 4.0 * voidage / specificAreaM2M3
	// Pre-loading dynamic liquid holdup h_L (Eq. 12).
	hL := math.Cbrt(12.0 * (nuL / model.StandardGravity) * uLiquidMS * specificAreaM2M3 * specificAreaM2M3)
	if hL >= voidage-0.05 {
		hL = voidage - 0.05
	}
	reL := (uLiquidMS * dh) / nuL
	weL := (uLiquidMS * uLiquidMS * rhoLiquid * dh) / sigmaLiquid
	frL := (uLiquidMS * uLiquidMS) / (model.StandardGravity * dh)
	// Effective interfacial area ratio a_ph / a (Eq. 35).
	aphFrac = 1.5 * math.Pow(specificAreaM2M3*dh, -0.5) * math.Pow(reL, -0.2) * math.Pow(weL, 0.75) * math.Pow(frL, -0.45)
	if aphFrac < 0.05 {
		aphFrac = 0.05
	} else if aphFrac > 1.25 {
		aphFrac = 1.25
	}
	aph := aphFrac * specificAreaM2M3
	reV := uGasMS / (specificAreaM2M3 * nuV)
	scV := nuV / dGasM2S
	// Gas-side mass transfer coefficient k_V [m/s] (Eq. 33).
	kVMS := cV * (1.0 / math.Sqrt(math.Max(0.05, voidage-hL))) * math.Sqrt(specificAreaM2M3/dh) * dGasM2S * math.Pow(reV, 0.75) * math.Cbrt(scV)
	kGMolM2SPa = kVMS / (model.UniversalGasConst * tempK)

	yBIn := math.Max(1e-6, 1.0-math.Max(0, yHClIn))
	yBOut := math.Max(1e-6, 1.0-math.Max(0, yHClOut))
	yBM := 0.5 * (yBIn + yBOut)
	if math.Abs(yBOut-yBIn) > 1e-7 {
		yBM = (yBOut - yBIn) / math.Log(yBOut/yBIn)
	}
	denom := kGMolM2SPa * aph * pressurePa * yBM
	if denom <= 0 || math.IsNaN(denom) || math.IsInf(denom, 0) {
		return 0, 0, 0, fmt.Errorf("non-positive Billet-Schultes denominator")
	}
	htuGM = gasMolarFluxMolM2S / denom
	return aphFrac, kGMolM2SPa, htuGM, nil
}

// ComputeCornellGasHTU evaluates the gas-film height of a transfer unit H_G [m] per Cornell, Knapp & Fair
// (1960, Chem. Eng. Prog. 56(7):68-74; updated by Bolles & Fair 1982, Chem. Eng. 89(14):109-116, and SI
// formulation in Sinnott, Coulson & Richardson's Chemical Engineering, Vol. 6, Ch. 11):
//
//	H_G = 0.011 * psi_h * Sc_v^0.5 * (D_col / 0.305)^1.11 * (Z / 3.05)^0.33 / (L_w * f_1 * f_2 * f_3)^0.5
//
// where L_w is liquid mass flux [kg/(m^2*s)], f_1 = (mu_L/0.001)^0.16, f_2 = (1000/rho_L)^1.25,
// f_3 = (0.0728/sigma_L)^0.8, and psi_h is Cornell's ring gas-film flooding parameter.
// Dimensional basis: 0.3048 m/ft / (737.3381 lb/(hr*ft^2) per kg/(m^2*s))^0.5 = 0.011225 ≈ 0.011.
func ComputeCornellGasHTU(
	colDiamM, estBedHeightM, nominalPackDiamM, pctFlood float64,
	liquidMassFluxKgM2S, rhoGas, muGas, dGasM2S, rhoLiquid, muLiquid, sigmaLiquid float64,
	isCeramic bool,
) float64 {
	if colDiamM <= 0 || liquidMassFluxKgM2S <= 0 || rhoGas <= 0 || muGas <= 0 || dGasM2S <= 0 || rhoLiquid <= 0 || muLiquid <= 0 || sigmaLiquid <= 0 {
		return 0.25
	}
	scV := muGas / (rhoGas * dGasM2S)
	// Sinnott notes diameter and height scale-up terms are bounded to tested column scales.
	dRatio := math.Max(0.75, math.Min(3.0, colDiamM/0.305))
	zRatio := math.Max(0.30, math.Min(2.5, math.Max(0.60, estBedHeightM)/3.05))

	f1 := math.Pow(muLiquid/0.001, 0.16)
	f2 := math.Pow(1000.0/rhoLiquid, 1.25)
	f3 := math.Pow(0.0728/sigmaLiquid, 0.80)
	denom := math.Pow(math.Max(0.10, liquidMassFluxKgM2S*f1*f2*f3), 0.50)

	// Cornell / Sinnott Fig. 11.44-11.45 psi_h for 25 mm Pall/Raschig rings (~80 at <=55% flood,
	// decreasing slightly in the 60-75% loading regime due to enhanced gas-liquid turbulence, and
	// scaling with nominal ring size).
	psiBase := 82.0
	if isCeramic {
		psiBase = 95.0 // Raschig rings have ~15% higher psi_h than slotted Pall rings
	}
	floodClamped := math.Max(30.0, math.Min(80.0, pctFlood))
	if floodClamped > 55.0 {
		psiBase *= 1.0 - 0.008*(floodClamped-55.0)
	}
	sizeScale := math.Pow(math.Max(0.010, nominalPackDiamM)/0.0254, 0.35)
	psiH := psiBase * sizeScale

	hg := (0.011 * psiH * math.Sqrt(scV) * math.Pow(dRatio, 1.11) * math.Pow(zRatio, 0.33)) / denom
	return math.Max(0.12, math.Min(0.65, hg))
}

// ComputeOndaGasHTU evaluates the Onda, Takeuchi & Okumoto (1968, J. Chem. Eng. Jpn. 1(1):56-62)
// wetted interfacial area fraction a_w/a_t, gas-film mass-transfer coefficient k_G [mol/(m^2*s*Pa)],
// and gas-phase height of a transfer unit HTU_G [m] for irreversible alkaline HCl absorption.
func ComputeOndaGasHTU(
	gasMassFluxKgM2S float64,
	gasMolarFluxMolM2S float64,
	liquidMassFluxKgM2S float64,
	rhoGas, muGas, dGasM2S float64,
	tempK, pressurePa float64,
	rhoLiquid, muLiquid, sigmaLiquid, sigmaCritical float64,
	specificAreaM2M3, nominalPackDiamM float64,
	yHClIn, yHClOut float64,
) (wettedFrac, kGMolM2SPa, htuGM float64, err error) {
	if gasMassFluxKgM2S <= 0 || gasMolarFluxMolM2S <= 0 || liquidMassFluxKgM2S <= 0 ||
		rhoGas <= 0 || muGas <= 0 || dGasM2S <= 0 || tempK <= 0 || pressurePa <= 0 ||
		rhoLiquid <= 0 || muLiquid <= 0 || sigmaLiquid <= 0 || sigmaCritical <= 0 ||
		specificAreaM2M3 <= 0 || nominalPackDiamM <= 0 {
		return 0, 0, 0, fmt.Errorf("invalid Onda correlation parameters")
	}

	reL := liquidMassFluxKgM2S / (specificAreaM2M3 * muLiquid)
	frL := (specificAreaM2M3 * liquidMassFluxKgM2S * liquidMassFluxKgM2S) / (rhoLiquid * rhoLiquid * model.StandardGravity)
	weL := (liquidMassFluxKgM2S * liquidMassFluxKgM2S) / (rhoLiquid * sigmaLiquid * specificAreaM2M3)

	ondaWettingArg := 1.45 * math.Pow(sigmaCritical/sigmaLiquid, 0.75) *
		math.Pow(reL, 0.10) * math.Pow(frL, -0.05) * math.Pow(weL, 0.20)
	wettedFrac = 1.0 - math.Exp(-ondaWettingArg)
	if wettedFrac < 0.05 {
		wettedFrac = 0.05
	} else if wettedFrac > 0.995 {
		wettedFrac = 0.995
	}
	aWetted := wettedFrac * specificAreaM2M3

	cOnda := 5.23
	if nominalPackDiamM < 0.015 {
		cOnda = 2.00
	}
	reG := gasMassFluxKgM2S / (specificAreaM2M3 * muGas)
	scG := muGas / (rhoGas * dGasM2S)
	kGDimensionless := cOnda * math.Pow(reG, 0.70) * math.Pow(scG, 1.0/3.0) * math.Pow(specificAreaM2M3*nominalPackDiamM, -2.0)
	kGMolM2SPa = (kGDimensionless * specificAreaM2M3 * dGasM2S) / (model.UniversalGasConst * tempK)

	// Stagnant non-transferring carrier gas log-mean mole fraction y_BM (all species except HCl,
	// including stagnant saturated water vapor at T_sat, per Treybal / Perry's Sec. 14).
	yBIn := math.Max(1e-6, 1.0-math.Max(0, yHClIn))
	yBOut := math.Max(1e-6, 1.0-math.Max(0, yHClOut))
	yBM := 0.5 * (yBIn + yBOut)
	if math.Abs(yBOut-yBIn) > 1e-7 {
		yBM = (yBOut - yBIn) / math.Log(yBOut/yBIn)
	}

	denom := kGMolM2SPa * aWetted * pressurePa * yBM
	if denom <= 0 || math.IsNaN(denom) || math.IsInf(denom, 0) {
		return 0, 0, 0, fmt.Errorf("non-positive Onda k_G*a_w denominator")
	}
	htuGM = gasMolarFluxMolM2S / denom
	return wettedFrac, kGMolM2SPa, htuGM, nil
}

// ComputeVenturiHClPreScrub computes an UNVALIDATED heuristic estimate of fractional HCl gas
// pre-scrubbing in Stage 2's alkaline recirculating venturi throat and 7-deg diverging recovery
// diffuser via Ranz-Marshall (1952) gas-film mass transfer to accelerating/decelerating spray droplets
// (Johnstone, Field & Tassler 1954, Ind. Eng. Chem. 46(8):1601-1608).
// Note: the throat/diffuser slip factors, 0.35 dispersion/coalescence effectiveness, 1.10 NTU cap, and
// 0.75 efficiency cap are project heuristics without pilot-test validation; Stage 3 bed sizing ignores
// this pre-scrubbing unless DesignInput.CreditUpstreamHClPreScrub is explicitly enabled.
func ComputeVenturiHClPreScrub(quenchedGas model.GasComposition, input model.DesignInput, dGasM2S float64) float64 {
	if quenchedGas.HCl <= 0 || quenchedGas.VolumetricFlow <= 0 || quenchedGas.Density <= 0 || quenchedGas.Viscosity <= 0 || dGasM2S <= 0 {
		return 0
	}
	vTh := float64(input.VenturiThroatVelocity)
	lg := input.VenturiLGRatio
	if vTh <= 0 || lg <= 0 {
		return 0
	}
	// Resolve droplet diameter on the exact same precedence as SizeVenturi (venturi.go:510-538).
	dDrop := float64(input.VenturiDropletDiameter)
	switch input.VenturiAtomizationMode {
	case model.VenturiAtomizationFineHydraulicFog:
		if dDrop <= 0 {
			dDrop = 50e-6
		}
	case model.VenturiAtomizationTwinFluidAir:
		if dDrop <= 0 {
			dDrop = 80e-6
		}
	default:
		if input.VenturiAtomizationMode == model.VenturiAtomizationPassiveThroatShear || dDrop <= 0 {
			dDrop = float64(NukiyamaTanasawaDropletDiameterAtTemp(vTh, lg, quenchedGas.Temperature))
		}
	}
	aTh := float64(quenchedGas.VolumetricFlow) / vTh
	dTh := math.Sqrt(4.0 * aTh / math.Pi)
	throatLen := math.Max(0.08, 1.5*dTh)

	rhoG := float64(quenchedGas.Density)
	muG := float64(quenchedGas.Viscosity)
	scG := muG / (rhoG * dGasM2S)
	aInterfacial := 0.35 * (6.0 * lg / dDrop)

	// Zone 1: Throat acceleration zone (mean slip ~ 0.45 * v_th across throatLen).
	uSlipTh := 0.45 * vTh
	reTh := (rhoG * uSlipTh * dDrop) / muG
	shTh := 2.0 + 0.6*math.Sqrt(math.Max(0, reTh))*math.Cbrt(math.Max(0, scG))
	ntuTh := ((shTh * dGasM2S) / dDrop) * aInterfacial * (throatLen / vTh)

	// Zone 2: 7-deg diverging diffuser recovery cone (Johnstone, Field & Tassler 1954; D_out ~ 2.4*D_th).
	// Exact frustum volume-averaged gas velocity for diameter ratio r = D_out/D_th: v_mean = v_th * 3/(1 + r + r^2).
	dOut := 2.4 * dTh
	rDiff := dOut / dTh
	divLen := math.Max(0.20, (dOut-dTh)/(2.0*math.Tan(3.5*math.Pi/180.0)))
	vMeanDiff := vTh * 3.0 / (1.0 + rDiff + rDiff*rDiff)
	uSlipDiff := 0.22 * vTh
	reDiff := (rhoG * uSlipDiff * dDrop) / muG
	shDiff := 2.0 + 0.6*math.Sqrt(math.Max(0, reDiff))*math.Cbrt(math.Max(0, scG))
	ntuDiff := 0.45 * ((shDiff * dGasM2S) / dDrop) * aInterfacial * (divLen / math.Max(vMeanDiff, 1.0))

	ntuPre := math.Min(1.10, ntuTh+ntuDiff)
	eff := 1.0 - math.Exp(-ntuPre)
	return math.Max(0, math.Min(0.75, eff))
}

// SizePackedBed designs Stage 3 (CPVC/PP counter-current packed-bed HCl absorber and
// chevron mist eliminator) and returns the treated outlet gas stream and PackedBedResult.
func SizePackedBed(
	quenchedGas model.GasComposition,
	input model.DesignInput,
) (model.GasComposition, model.PackedBedResult, error) {
	if quenchedGas.VolumetricFlow <= 0 || quenchedGas.MassFlow <= 0 || quenchedGas.Density <= 0 || quenchedGas.Viscosity <= 0 {
		return model.GasComposition{}, model.PackedBedResult{}, fmt.Errorf("quenched gas flow and properties must be > 0")
	}

	qGas := float64(quenchedGas.VolumetricFlow)
	gMass := float64(quenchedGas.MassFlow)
	rhoG := float64(quenchedGas.Density)
	muG := float64(quenchedGas.Viscosity)
	rhoL, muL, sigmaL := thermo.LiquidWaterProperties(quenchedGas.Temperature)
	fp := input.PackingFactor
	floodBasis := input.FloodingCorrelation
	switch floodBasis {
	case "", model.FloodingCorrelationTurton, model.FloodingCorrelationLeva1992:
		floodBasis = model.FloodingCorrelationLeva1992
	}
	var floodValidityWarn string
	if floodBasis == model.FloodingCorrelationLeva1992 {
		_, _, floodValidityWarn = leva1992PropertyFactors(rhoL, muL)
	}
	htuBasis := input.AbsorberHTUBasis
	if htuBasis == "" {
		htuBasis = model.AbsorberHTUOndaCentral
	}

	// Resolve packing specific area a_t [m^2/m^3], critical surface tension sigma_c [N/m],
	// and Perry's Table 14-16 / Eq. 14-166 minimum wetting rate upfront so recirculation sizing
	// satisfies Perry's MWR across all kiln sizes.
	refSpecArea := packedBedRefSpecificAreaM2M3
	packLower := strings.ToLower(input.PackingName)
	isExplicitPlastic := strings.Contains(packLower, "plastic") || strings.Contains(packLower, "polypropylene") ||
		strings.Contains(packLower, "pp ") || strings.Contains(packLower, "pall") || strings.Contains(packLower, "bio")
	isExplicitCeramic := strings.Contains(packLower, "ceramic") || strings.Contains(packLower, "stoneware") || strings.Contains(packLower, "raschig")
	isCeramicPacking := isExplicitCeramic || (!isExplicitPlastic && input.PackingVoidage <= 0.78)
	if isCeramicPacking {
		refSpecArea = 190.0 // Perry's Table 14-13 / EPA Table B-1 1" ceramic Raschig ring: 190 m^2/m^3
	}
	specificArea := refSpecArea * (packedBedRefNominalDiamM / float64(input.PackingDiameter))
	if input.PackingSpecificArea > 0 {
		specificArea = input.PackingSpecificArea
	}
	sigmaCrit := defaultPPCriticalSigmaNM
	if isCeramicPacking {
		sigmaCrit = defaultCeramicCritSigmaNM
	}
	if input.PackingCriticalSurfaceTension > 0 {
		sigmaCrit = input.PackingCriticalSurfaceTension
	}
	perrysMWRM3M2Hr := ComputePerrysMinimumWettingRateM3M2Hr(specificArea, isCeramicPacking, sigmaL)
	minWettingFluxM3M2S := math.Max(packedBedMinWettingFlux, perrysMWRM3M2Hr/3600.0)

	// Iteratively solve column diameter and recirculation liquid flow so both Perry's minimum wetting rate
	// and flooding constraint (PercentOfFlood <= 75%) at actual hot-sump liquid properties are satisfied.
	qRecirc := packedBedLGRatioVol * qGas
	var colDiam, colArea, vFlood, vSup, pctFlood float64

	for iter := 0; iter < 8; iter++ {
		lMass := qRecirc * rhoL
		vf, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muL, floodBasis)
		if err != nil {
			return model.GasComposition{}, model.PackedBedResult{}, err
		}
		vFlood = float64(vf)
		vDesign := packedBedTargetFloodFrac * vFlood
		reqArea := qGas / vDesign
		rawDiam := math.Sqrt(4.0 * reqArea / math.Pi)
		colDiam = math.Ceil(rawDiam/0.025) * 0.025
		if colDiam < packedBedMinDiamM {
			colDiam = packedBedMinDiamM
		}
		colArea = math.Pi * colDiam * colDiam / 4.0
		vSup = qGas / colArea
		pctFlood = (vSup / vFlood) * 100.0

		// Enforce minimum wetting liquid flux (>= Perry's Table 14-16 MWR) across the column cross-section.
		minRecirc := minWettingFluxM3M2S * colArea
		nextRecirc := math.Max(packedBedLGRatioVol*qGas, minRecirc)
		if math.Abs(nextRecirc-qRecirc)/math.Max(nextRecirc, 1e-12) < 1e-4 && pctFlood <= packedBedMaxFloodPct {
			qRecirc = nextRecirc
			break
		}
		qRecirc = nextRecirc
	}

	// Recompute final flooding velocity with converged recirculation rate and enforce <= 75% strictly.
	vfFinal, err := FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, fp, muL, floodBasis)
	if err != nil {
		return model.GasComposition{}, model.PackedBedResult{}, err
	}
	vFlood = float64(vfFinal)
	for step := 0; step < 200 && (qGas/(math.Pi*colDiam*colDiam/4.0))/vFlood*100.0 > packedBedMaxFloodPct; step++ {
		colDiam += 0.025
		colArea = math.Pi * colDiam * colDiam / 4.0
		qRecirc = math.Max(packedBedLGRatioVol*qGas, minWettingFluxM3M2S*colArea)
		vfFinal, err = FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, fp, muL, floodBasis)
		if err != nil {
			return model.GasComposition{}, model.PackedBedResult{}, err
		}
		vFlood = float64(vfFinal)
	}
	colArea = math.Pi * colDiam * colDiam / 4.0
	vSup = qGas / colArea
	pctFlood = (vSup / vFlood) * 100.0

	// Evaluate Brokaw (1969) polar Stockmayer + Blanc HCl diffusivity and Onda (1968) gas-film HTU_G
	// at actual Stage 3 hot-sump / saturated gas temperature (~84.4 C), plus Stage 2 Ranz-Marshall
	// alkaline throat pre-scrubbing efficiency.
	dGasHCl := HClGasDiffusivityBrokawBlanc(quenchedGas)
	upstreamPreEff := ComputeVenturiHClPreScrub(quenchedGas, input, dGasHCl)

	effectiveStage3Target := input.TargetHClRemoval
	if input.CreditUpstreamHClPreScrub && upstreamPreEff > 0 && upstreamPreEff < input.TargetHClRemoval {
		// Required Stage 3 efficiency so (1 - eta_pre)*(1 - eta_bed) <= 1 - TargetHClRemoval.
		effectiveStage3Target = 1.0 - (1.0-input.TargetHClRemoval)/math.Max(1.0-upstreamPreEff, 1e-6)
	}
	ntuRequired := -math.Log(math.Max(1e-6, 1.0-effectiveStage3Target))

	lFlux := qRecirc / colArea
	empiricalHTU := ComputeCornellGasHTU(
		colDiam, 1.20, float64(input.PackingDiameter), pctFlood,
		lFlux*rhoL, rhoG, muG, dGasHCl, rhoL, muL, sigmaL, isCeramicPacking,
	)

	pGasPa := float64(quenchedGas.Pressure)
	if pGasPa <= 0 {
		pGasPa = float64(model.StandardPressurePa)
	}
	wettedFrac, _, ondaCentralHTU, ondaErr := ComputeOndaGasHTU(
		gMass/colArea,
		quenchedGas.MolarFlowMolPerSec/colArea,
		lFlux*rhoL,
		rhoG, muG, dGasHCl,
		float64(quenchedGas.Temperature), pGasPa,
		rhoL, muL, sigmaL, sigmaCrit,
		specificArea, float64(input.PackingDiameter),
		quenchedGas.HCl, quenchedGas.HCl*(1.0-effectiveStage3Target),
	)
	if ondaErr != nil || ondaCentralHTU <= 0 {
		ondaCentralHTU = empiricalHTU
		wettedFrac = 0.65
	}
	// Refine Cornell height scale-up factor with initial bed height estimate.
	empiricalHTU = ComputeCornellGasHTU(
		colDiam, math.Max(packedBedMinHeightM, ntuRequired*empiricalHTU), float64(input.PackingDiameter), pctFlood,
		lFlux*rhoL, rhoG, muG, dGasHCl, rhoL, muL, sigmaL, isCeramicPacking,
	)
	ondaPlus30HTU := ondaCentralHTU * ondaMaldistributionFactor
	_, _, bsRefArea, bsRefVoid := BilletSchultesPackingParams(float64(input.PackingDiameter), isCeramicPacking)
	bsArea := specificArea
	if input.PackingSpecificArea <= 0 {
		bsArea = bsRefArea
	}
	bsVoidage := input.PackingVoidage
	if !isCeramicPacking && math.Abs(bsVoidage-0.90) < 0.03 {
		bsVoidage = bsRefVoid // Flagiello et al. (2021, Table 4) size-matched PP Pall ring voidage
	} else if isCeramicPacking && math.Abs(bsVoidage-0.74) < 0.07 {
		bsVoidage = bsRefVoid // Flagiello et al. (2021, Table 4) size-matched ceramic Raschig voidage
	}
	bsWettedFrac, _, billetSchultesHTU, bsErr := ComputeBilletSchultesGasHTUForSize(
		vSup,
		quenchedGas.MolarFlowMolPerSec/colArea,
		lFlux,
		rhoG, muG, dGasHCl,
		float64(quenchedGas.Temperature), pGasPa,
		rhoL, muL, sigmaL,
		bsArea, bsVoidage, float64(input.PackingDiameter),
		isCeramicPacking,
		quenchedGas.HCl, quenchedGas.HCl*(1.0-effectiveStage3Target),
	)
	if bsErr != nil || billetSchultesHTU <= 0 {
		billetSchultesHTU = ondaCentralHTU
	}

	var htu float64
	switch htuBasis {
	case model.AbsorberHTUOndaPlus30:
		htu = ondaPlus30HTU
	case model.AbsorberHTUBilletSchultes:
		htu = billetSchultesHTU
		if bsErr == nil && bsWettedFrac > 0 {
			wettedFrac = math.Min(1.0, bsWettedFrac)
		}
	case model.AbsorberHTUEmpiricalCornell:
		htu = empiricalHTU
	default:
		htu = ondaCentralHTU
	}

	rawPackingHeight := math.Max(ntuRequired*htu, packedBedMinHeightM)
	packingHeight := math.Ceil(rawPackingHeight/0.05) * 0.05
	ntuActual := packingHeight / htu
	bedHClEff := 1.0 - math.Exp(-ntuActual)
	if bedHClEff > 0.999999 {
		bedHClEff = 0.999999
	}
	hclEff := bedHClEff
	if input.CreditUpstreamHClPreScrub && upstreamPreEff > 0 {
		hclEff = 1.0 - (1.0-upstreamPreEff)*(1.0-bedHClEff)
		if hclEff > 0.999999 {
			hclEff = 0.999999
		}
	}

	// HCl & SO2 mass balance and combined NaHCO3 reagent consumption:
	//   HCl + NaHCO3 -> NaCl + H2O + CO2        (1.0 mol NaHCO3 / mol HCl)
	//   SO2 + 2 NaHCO3 -> Na2SO3 + H2O + 2 CO2  (2.0 mol NaHCO3 / mol SO2)
	hclInletPPM := quenchedGas.HCl * 1e6
	hclOutletPPM := hclInletPPM * (1.0 - hclEff)
	// Always compute both Onda central and +30% maldistribution HCl outlet bands on the sized bed height Z.
	prePassFrac := 1.0
	if input.CreditUpstreamHClPreScrub && upstreamPreEff > 0 {
		prePassFrac = 1.0 - upstreamPreEff
	}
	hclOutletCentralPPM := hclInletPPM * prePassFrac * math.Exp(-packingHeight/math.Max(ondaCentralHTU, 1e-6))
	hclOutletPlus30PPM := hclInletPPM * prePassFrac * math.Exp(-packingHeight/math.Max(ondaPlus30HTU, 1e-6))

	nHClIn := quenchedGas.MolarFlowMolPerSec * quenchedGas.HCl
	nHClRemoved := nHClIn * hclEff

	// Column sump & vertical envelope geometry (CPVC / Polypropylene) computed before SO2 VLE
	// so closed-loop sump S(IV) molar accumulation informs bisulfite back-pressure.
	sumpVol := math.Max(qRecirc*packedBedSumpResTimeSec, packedBedMinSumpVolM3)

	var so2InletPPM, so2OutletPPM, so2Eff, sulfurAcidDewF, nSO2Removed float64
	nSO2In := quenchedGas.MolarFlowMolPerSec * quenchedGas.SO2
	if quenchedGas.SO2 > 0 {
		so2InletPPM = quenchedGas.SO2 * 1e6
		// First-principles Onda gas-film diffusivity scaling (k_G ~ D_G^(2/3)) from Brokaw-Blanc
		// SO2 vs HCl mixture diffusivities, coupled with Hikita, Asai & Tsuji (1977, AIChE J. 23:536)
		// liquid-phase sulfite reaction resistance and Goldberg & Parker (1985, J. Res. NBS 90(5):341-358)
		// hot-sump bisulfite/sulfite vapor-liquid equilibrium back-pressure y_SO2*(T, pH, [S(IV)]).
		dGasSO2 := SO2GasDiffusivityBrokawBlanc(quenchedGas)
		gasFilmRatio := math.Pow(math.Max(dGasHCl, 1e-9)/math.Max(dGasSO2, 1e-9), 2.0/3.0) // ~1.212 at 84.4 C
		liqResistanceMult := 1.18 + 0.12*math.Max(0.0, 8.0-input.SumpPHTarget)
		ntuSO2 := ntuActual / (gasFilmRatio * liqResistanceMult)

		firingHrs := input.FiringDurationHours
		if firingHrs <= 0 {
			firingHrs = 10.0
		}
		sumpLiters := math.Max(60.0, sumpVol*1000.0)
		// Couple mid-firing closed-loop sump S(IV) molarity to actual captured SO2 via fixed-point
		// iteration (prevents unphysical S(IV) accumulation when low-pH VLE pinches so2Eff -> 0).
		so2EffIter := 1.0 - math.Exp(-ntuSO2)
		for iter := 0; iter < 5; iter++ {
			estSIVMolar := math.Max(0.05, 0.5*(nSO2In*so2EffIter*firingHrs*3600.0)/sumpLiters)
			ySO2EqPPM := ComputeSO2EquilibriumBackPressurePPM(float64(quenchedGas.Temperature), pGasPa, input.SumpPHTarget, estSIVMolar)
			if ySO2EqPPM >= so2InletPPM {
				so2OutletPPM = so2InletPPM
				so2Eff = 0.0
			} else {
				so2OutletPPM = ySO2EqPPM + (so2InletPPM-ySO2EqPPM)*math.Exp(-ntuSO2)
				so2Eff = 1.0 - (so2OutletPPM / so2InletPPM)
				if so2Eff > 0.995 {
					so2Eff = 0.995
					so2OutletPPM = so2InletPPM * (1.0 - so2Eff)
				}
			}
			if math.Abs(so2Eff-so2EffIter) < 1e-4 {
				break
			}
			so2EffIter = 0.5*so2EffIter + 0.5*so2Eff
		}
		nSO2Removed = nSO2In * so2Eff
		sulfurAcidDewF = ComputeSulfurAcidDewPointF(quenchedGas)
	}

	nahco3HClKgPerHr := nHClRemoved * nahco3ExcessFactor * nahco3MWKgPerMol * 3600.0
	nahco3SO2KgPerHr := 2.0 * nSO2Removed * nahco3ExcessFactor * nahco3MWKgPerMol * 3600.0
	nahco3KgPerHr := nahco3HClKgPerHr + nahco3SO2KgPerHr

	// Irrigated packing bed pressure drop via Robbins (1991, CEP 87(5):87-91; Perry's 8th ed. Eq. 14-149 to 14-152).
	// When an explicit PackingSpecificArea override differs from the nominal ring area, scale dry packing
	// factor F_pd proportionally to specific surface area (F_p ~ a_p / eps^3; Stichlmair et al. 1989).
	colToPackRatio := colDiam / float64(input.PackingDiameter)
	nominalSpecArea := refSpecArea * (packedBedRefNominalDiamM / float64(input.PackingDiameter))
	effectiveDryFp := fp * (specificArea / math.Max(nominalSpecArea, 20.0))
	bedDP, err := RobbinsIrrigatedPressureDrop(effectiveDryFp, vSup, rhoG, lFlux, rhoL, muL, packingHeight)
	if err != nil {
		return model.GasComposition{}, model.PackedBedResult{}, fmt.Errorf("packed-bed Robbins irrigated dP: %w", err)
	}
	demisterDP := ChevronDemisterPressureDrop(vSup, rhoG)
	totalDP := bedDP + demisterDP

	sumpHeight := math.Max(0.45, math.Min(0.85, sumpVol/colArea))
	// Vertical stack: sump + inlet plenum (0.30 m) + packing + spray header (0.30 m) + demister + outlet plenum (0.25 m).
	colHeight := math.Ceil((sumpHeight+0.30+packingHeight+0.30+packedBedDemisterHeightM+0.25)/0.05) * 0.05

	wallThickness := packedBedWallThinM
	if colDiam > 0.60 {
		wallThickness = packedBedWallThickM
	}

	packingSpec := input.PackingName
	if packingSpec == "" {
		packingSpec = fmt.Sprintf(`%.2f" Random Packing (eps=%.2f)`, input.PackingDiameter.Inches(), input.PackingVoidage)
	}

	recircFlow := model.CubicMetersPerSec(qRecirc)
	res := model.PackedBedResult{
		ColumnDiameter:                model.Meters(colDiam),
		ColumnHeight:                  model.Meters(colHeight),
		WallThickness:                 model.Meters(wallThickness),
		FloodingVelocity:              model.MetersPerSec(vFlood),
		SuperficialGasVelocity:        model.MetersPerSec(vSup),
		PercentOfFlood:                pctFlood,
		PackingHeight:                 model.Meters(packingHeight),
		NTU:                           ntuActual,
		HTU:                           model.Meters(htu),
		PackingSpec:                   packingSpec,
		PackingDiameter:               input.PackingDiameter,
		PackingVoidage:                input.PackingVoidage,
		PackingVolume:                 model.CubicMeters(colArea * packingHeight),
		HClInletPPM:                   hclInletPPM,
		HClOutletPPM:                  hclOutletPPM,
		HClRemovalEfficiency:          hclEff,
		HTUBasis:                      htuBasis,
		FloodingBasis:                 floodBasis,
		WettedAreaFraction:            wettedFrac,
		HTUCentral:                    model.Meters(ondaCentralHTU),
		HTUPlus30:                     model.Meters(ondaPlus30HTU),
		HTUBilletSchultes:             model.Meters(billetSchultesHTU),
		HClOutletCentralPPM:           hclOutletCentralPPM,
		HClOutletPlus30PPM:            hclOutletPlus30PPM,
		UpstreamHClPreScrubEfficiency: upstreamPreEff,
		ColumnToPackingRatio:          colToPackRatio,
		HClGasDiffusivityM2S:          dGasHCl,
		LiquidFluxM3M2Hr:              lFlux * 3600.0,
		PerrysMWRM3M2Hr:               perrysMWRM3M2Hr,
		FloodingValidityWarning:       floodValidityWarn,
		SO2InletPPM:                   so2InletPPM,
		SO2OutletPPM:                  so2OutletPPM,
		SO2RemovalEfficiency:          so2Eff,
		SulfurAcidDewPointF:           sulfurAcidDewF,
		NaHCO3ConsumptionKgPerHr:      nahco3KgPerHr,
		NaHCO3HClKgPerHr:              nahco3HClKgPerHr,
		NaHCO3SO2KgPerHr:              nahco3SO2KgPerHr,
		RecirculationFlow:             recircFlow,
		RecirculationFlowGPM:          recircFlow.GPM(),
		SumpPH:                        input.SumpPHTarget,
		SumpVolume:                    model.CubicMeters(sumpVol),
		BedPressureDrop:               bedDP,
		DemisterPressureDrop:          demisterDP,
		DemisterHeight:                model.Meters(packedBedDemisterHeightM),
		TotalPressureDrop:             totalDP,
		TotalPressureDropInWC:         totalDP.InWC(),
		Material:                      packedBedMaterialSpec,
	}

	// Build outlet gas stream after HCl & SO2 absorption (re-normalized mole fractions).
	nOut := math.Max(quenchedGas.MolarFlowMolPerSec-nHClRemoved-nSO2Removed, 1e-12)
	nN2 := quenchedGas.MolarFlowMolPerSec * quenchedGas.N2
	nCO2 := quenchedGas.MolarFlowMolPerSec * quenchedGas.CO2
	nH2O := quenchedGas.MolarFlowMolPerSec * quenchedGas.H2O
	nO2 := quenchedGas.MolarFlowMolPerSec * quenchedGas.O2
	nHClOut := math.Max(0.0, nHClIn-nHClRemoved)
	nSO2Out := math.Max(0.0, nSO2In-nSO2Removed)

	outletGas := model.GasComposition{
		N2:                 nN2 / nOut,
		CO2:                nCO2 / nOut,
		H2O:                nH2O / nOut,
		O2:                 nO2 / nOut,
		HCl:                nHClOut / nOut,
		SO2:                nSO2Out / nOut,
		MolarFlowMolPerSec: nOut,
		Temperature:        quenchedGas.Temperature,
		Pressure:           quenchedGas.Pressure,
	}
	if err := thermo.PopulateGasProperties(&outletGas); err != nil {
		return model.GasComposition{}, model.PackedBedResult{}, fmt.Errorf("outlet gas properties: %w", err)
	}

	return outletGas, res, nil
}

// ComputeSulfurAcidDewPointF computes the Verhoff-Banchero (1974) H2SO4 dew point [deg F]
// for a flue gas stream assuming 1.5% SO2->SO3 oxidation.
func ComputeSulfurAcidDewPointF(gas model.GasComposition) float64 {
	if gas.SO2 <= 0 {
		return 0.0
	}
	pTotal := float64(gas.Pressure)
	if pTotal <= 0 {
		pTotal = float64(model.StandardPressurePa)
	}
	pTotalMmHg := pTotal / 133.322368
	pH2OMmHg := math.Max(1.0, gas.H2O*pTotalMmHg)
	pSO3MmHg := math.Max(1e-5, 0.015*gas.SO2*pTotalMmHg)
	lnH2O := math.Log(pH2OMmHg)
	lnSO3 := math.Log(pSO3MmHg)
	invT := 2.276 - 0.02943*lnH2O - 0.0858*lnSO3 + 0.0062*lnH2O*lnSO3
	if invT > 1.5 && invT < 3.5 {
		return model.Kelvin(1000.0 / invT).Fahrenheit()
	}
	return 285.0
}

// packedBedChannelWidthFraction returns the empirical channel-width fraction j from
// Calvert et al. (EPA-650/2-74-119-b, 1974, Sec. 6.2.1.2, Table 6-2, p. 84) as a function of
// nominal packing diameter d_c [m]:
//   - 0.5" (1.27 cm) Raschig/Pall rings: j = 0.192
//   - 1.0" (2.54 cm) Raschig/Pall rings: j = 0.190
//   - 1.5" (3.81 cm) Raschig/Pall rings: j = 0.165
func packedBedChannelWidthFraction(ringDiamM float64) float64 {
	switch {
	case ringDiamM <= 0.019:
		return 0.192
	case ringDiamM < 0.032:
		return 0.190
	default:
		return 0.165
	}
}

// PackedBedImpactionEfficiency computes fractional aerosol capture by inertial impaction in curved
// random-packing channels per Calvert, Goldshmid, Leith & Mehta (1972, Wet Scrubber System Study,
// Vol. I: Scrubber Handbook, APTD-1161 / EPA-650/2-74-119-b, p. 84 & Table 6-2) and Yung et al.
// (EPA-600/7-79-020, 1979, Eq. 4-1 to 4-3, pp. 65-66):
//
//	K_p = C'(d_p) * rho_p * d_p^2 * u_G / (9 * mu_G * d_c)
//	C_1 = pi / (2 * (j + j^2) * (eps - H_d))
//	Pt  = exp( -C_1 * (Z / d_c) * K_p ),   eta_imp = 1 - Pt
//
// where u_G is superficial gas velocity, d_c is nominal packing diameter, H_d is dynamic liquid
// holdup (0 in dry/low-holdup EPA-600/7-79-020 Eq. 4-2), and j is selected from Table 6-2.
// Note: EPA-650/2-74-119-b p. 84 Eq. 6-7 prints a typographical "Pt = 1 - exp[...]" for penetration,
// whereas EPA-600/7-79-020 p. 65 Eq. 4-1 prints the physically consistent penetration Pt = exp[...].
func PackedBedImpactionEfficiency(
	dParticleM, bedDepthM, ringDiamM, voidage, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM float64,
) float64 {
	return PackedBedImpactionEfficiencyWithHoldup(
		dParticleM, bedDepthM, ringDiamM, voidage, 0.0, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM,
	)
}

// PackedBedImpactionEfficiencyWithHoldup evaluates Calvert's curved-channel impaction efficiency
// including explicit dynamic liquid holdup H_d (reducing effective gas voidage to eps - H_d).
func PackedBedImpactionEfficiencyWithHoldup(
	dParticleM, bedDepthM, ringDiamM, voidage, holdupFrac, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM float64,
) float64 {
	if dParticleM <= 0 || bedDepthM <= 0 || ringDiamM <= 0 || voidage <= 0 || voidage >= 1.0 || vSuperficialMS <= 0 || muGasPaS <= 0 || rhoParticleKgM3 <= 0 {
		return 0
	}
	effVoid := voidage - math.Max(0.0, holdupFrac)
	if effVoid <= 0.02 {
		effVoid = 0.02
	}
	j := packedBedChannelWidthFraction(ringDiamM)
	c1 := math.Pi / (2.0 * (j + j*j) * effVoid)
	cc := CunninghamSlip(dParticleM, meanFreePathM)
	kp := (cc * rhoParticleKgM3 * dParticleM * dParticleM * vSuperficialMS) / (9.0 * muGasPaS * ringDiamM)
	expArg := -c1 * (bedDepthM / ringDiamM) * kp
	eff := 1.0 - math.Exp(expArg)
	return math.Max(0, math.Min(1, eff))
}

// PackedBedDiffusionEfficiency computes fractional ultrafine/submicron aerosol capture by Brownian
// diffusion to wetted packing films via Stokes-Einstein diffusivity and both Reynolds regimes of
// Wilson & Geankoplis (1966, Ind. Eng. Chem. Fundam. 5(1):9-14), estimating standard moist-gas
// density and ring specific area when called without explicit gas density / specific area.
func PackedBedDiffusionEfficiency(
	dParticleM, bedDepthM, ringDiamM, voidage, wettedFrac, vSuperficialMS, tempK, muGasPaS, meanFreePathM float64,
) float64 {
	if tempK <= 0 || ringDiamM <= 0 {
		return 0
	}
	rhoEst := (101325.0 * 0.024) / (model.UniversalGasConst * tempK)
	refArea := packedBedRefSpecificAreaM2M3
	if voidage <= 0.78 {
		refArea = 190.0
	}
	areaEst := refArea * (packedBedRefNominalDiamM / ringDiamM)
	return PackedBedDiffusionEfficiencyWithProps(
		dParticleM, bedDepthM, ringDiamM, areaEst, voidage, wettedFrac, vSuperficialMS, tempK, rhoEst, muGasPaS, meanFreePathM,
	)
}

// PackedBedDiffusionEfficiencyWithProps evaluates Brownian aerosol diffusion capture to wetted packing
// films across both Reynolds-number regimes of Wilson & Geankoplis (1966, Ind. Eng. Chem. Fundam. 5(1):9-14;
// Tardos, Abuaf & Gutfinger 1978, JAPCA 28:354; Otani, Kanaoka & Emi 1989, Aerosol Sci. Technol. 10:463):
//   - Creeping/low-Re regime (0.0016 < Re < 55):   Sh = (1.09 / eps) * Re^(1/3) * Sc^(1/3)
//   - Moderate/high-Re regime (Re >= 55):          Sh = (0.250 / eps) * Re^0.69 * Sc^(1/3)
//
// using the packing's true geometric specific surface area a_t [m^2/m^3] (falling back to granular
// sphere area 6*(1-eps)/d_c only when specificAreaM2M3 <= 0).
func PackedBedDiffusionEfficiencyWithProps(
	dParticleM, bedDepthM, ringDiamM, specificAreaM2M3, voidage, wettedFrac, vSuperficialMS, tempK, rhoGasKgM3, muGasPaS, meanFreePathM float64,
) float64 {
	if dParticleM <= 0 || bedDepthM <= 0 || ringDiamM <= 0 || voidage <= 0 || voidage >= 1.0 || wettedFrac <= 0 || vSuperficialMS <= 0 || tempK <= 0 || muGasPaS <= 0 {
		return 0
	}
	const kBoltzmann = 1.380649e-23
	cc := CunninghamSlip(dParticleM, meanFreePathM)
	dBrownian := (kBoltzmann * tempK * cc) / (3.0 * math.Pi * muGasPaS * dParticleM)
	if dBrownian <= 0 {
		return 0
	}
	if rhoGasKgM3 <= 0 {
		rhoGasKgM3 = (101325.0 * 0.024) / (model.UniversalGasConst * tempK)
	}
	reP := (rhoGasKgM3 * vSuperficialMS * ringDiamM) / muGasPaS
	scP := muGasPaS / (rhoGasKgM3 * dBrownian)
	var sh float64
	if reP < 55.0 {
		sh = (1.09 / voidage) * math.Cbrt(math.Max(reP*scP, 1.0))
	} else {
		sh = (0.250 / voidage) * math.Pow(reP, 0.69) * math.Cbrt(math.Max(scP, 1.0))
	}
	kDiff := (sh * dBrownian) / ringDiamM
	geomArea := specificAreaM2M3
	if geomArea <= 0 {
		geomArea = 6.0 * (1.0 - voidage) / ringDiamM
	}
	aWetted := geomArea * math.Min(1.0, wettedFrac)
	expArg := -(aWetted * bedDepthM * kDiff) / vSuperficialMS
	eff := 1.0 - math.Exp(expArg)
	return math.Max(0, math.Min(1, eff))
}

// PackedBedParticleEfficiency combines independent Calvert channel inertial impaction and
// two-regime Wilson-Geankoplis Brownian diffusion penetration in series: eta = 1 - (1 - eta_imp)*(1 - eta_diff).
func PackedBedParticleEfficiency(
	dParticleM, bedDepthM, ringDiamM, voidage, wettedFrac, vSuperficialMS, tempK, muGasPaS, rhoParticleKgM3, meanFreePathM float64,
) float64 {
	etaImp := PackedBedImpactionEfficiency(dParticleM, bedDepthM, ringDiamM, voidage, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM)
	etaDiff := PackedBedDiffusionEfficiency(dParticleM, bedDepthM, ringDiamM, voidage, wettedFrac, vSuperficialMS, tempK, muGasPaS, meanFreePathM)
	return 1.0 - (1.0-etaImp)*(1.0-etaDiff)
}

// PackedBedParticleEfficiencyWithProps evaluates combined Calvert channel impaction and two-regime
// Wilson-Geankoplis Brownian diffusion using explicit gas density and packing specific surface area.
func PackedBedParticleEfficiencyWithProps(
	dParticleM, bedDepthM, ringDiamM, specificAreaM2M3, voidage, wettedFrac, vSuperficialMS, tempK, rhoGasKgM3, muGasPaS, rhoParticleKgM3, meanFreePathM float64,
) float64 {
	etaImp := PackedBedImpactionEfficiency(dParticleM, bedDepthM, ringDiamM, voidage, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM)
	etaDiff := PackedBedDiffusionEfficiencyWithProps(dParticleM, bedDepthM, ringDiamM, specificAreaM2M3, voidage, wettedFrac, vSuperficialMS, tempK, rhoGasKgM3, muGasPaS, meanFreePathM)
	return 1.0 - (1.0-etaImp)*(1.0-etaDiff)
}

// LogNormalCaptureEfficiency integrates an arbitrary particle capture efficiency curve effFn(d_p [m])
// across a log-normal aerosol distribution with geometric median diameter dgM [m] and sigmaG.
func LogNormalCaptureEfficiency(dgM, sigmaG float64, effFn func(dp float64) float64) float64 {
	if dgM <= 0 || sigmaG <= 1.0 || effFn == nil {
		return 0
	}
	return logNormalOverallEfficiency(dgM, sigmaG, effFn)
}

// ComputeCombinedNaClFumeCapture integrates size-resolved Stage 2 Yung-Calvert venturi penetration
// and Stage 3 Calvert/Wilson-Geankoplis packed-bed penetration in series across the NaCl fume PSD,
// avoiding double-crediting Stage 3 inertial impaction on the coarse tail already removed in Stage 2.
func ComputeCombinedNaClFumeCapture(
	input model.DesignInput,
	quenchedGas model.GasComposition,
	outletGas model.GasComposition,
	venturi model.VenturiResult,
	packed model.PackedBedResult,
	useZeroFilmVenturi bool,
) (combinedEff, conditionalStage3PolishingEff float64) {
	naclDgM := 0.55e-6
	if input.NaClDryMedianMicrons > 0 {
		naclDgM = float64(model.MicronsToMeters(input.NaClDryMedianMicrons))
	}
	naclSigmaG := 1.8
	if input.NaClGeometricStdDev > 1.0 {
		naclSigmaG = input.NaClGeometricStdDev
	}
	tQuenchK := float64(quenchedGas.Temperature)
	if tQuenchK <= 0 {
		tQuenchK = 357.5
	}
	rhoL, _, _ := thermo.LiquidWaterProperties(model.Kelvin(tQuenchK))
	if rhoL <= 0 {
		rhoL = 969.0
	}
	lgRatio := venturi.CoreLGRatio
	stage2Avg := venturi.OverallNaClFumeEfficiency
	if useZeroFilmVenturi {
		lgRatio = venturi.LGRatio
		stage2Avg = venturi.ZeroFilmNaClEfficiency
	}
	if lgRatio <= 0 {
		lgRatio = venturi.LGRatio
	}
	throatLen := float64(venturi.ThroatLength)
	muGQuench := float64(quenchedGas.Viscosity)
	rhoGQuench := float64(quenchedGas.Density)
	dDropM := float64(venturi.DropletDiameter)
	vThroat := float64(venturi.ThroatVelocity)

	bedDepthM := float64(packed.PackingHeight)
	ringDiamM := float64(packed.PackingDiameter)
	voidage := packed.PackingVoidage
	wettedFrac := packed.WettedAreaFraction
	if wettedFrac <= 0 {
		wettedFrac = 0.42
	}
	vSup := float64(packed.SuperficialGasVelocity)
	tBedK := float64(outletGas.Temperature)
	if tBedK <= 0 {
		tBedK = tQuenchK
	}
	muGBed := float64(outletGas.Viscosity)
	if muGBed <= 0 {
		muGBed = muGQuench
	}
	rhoGBed := float64(outletGas.Density)
	if rhoGBed <= 0 {
		rhoGBed = rhoGQuench
	}
	mfpQuench := GasMeanFreePathM(quenchedGas)
	mfpBed := GasMeanFreePathM(outletGas)
	if outletGas.Viscosity <= 0 || outletGas.Density <= 0 {
		mfpBed = mfpQuench
	}
	bedSpecArea := input.PackingSpecificArea
	if bedSpecArea <= 0 && ringDiamM > 0 {
		refA := packedBedRefSpecificAreaM2M3
		packLower := strings.ToLower(input.PackingName)
		isExplicitPlastic := strings.Contains(packLower, "plastic") || strings.Contains(packLower, "polypropylene") ||
			strings.Contains(packLower, "pp ") || strings.Contains(packLower, "pall") || strings.Contains(packLower, "bio")
		isExplicitCeramic := strings.Contains(packLower, "ceramic") || strings.Contains(packLower, "stoneware") || strings.Contains(packLower, "raschig")
		if isExplicitCeramic || (!isExplicitPlastic && voidage <= 0.78) {
			refA = 190.0
		}
		bedSpecArea = refA * (packedBedRefNominalDiamM / ringDiamM)
	}

	combinedEff = logNormalOverallEfficiency(naclDgM, naclSigmaG, func(dp float64) float64 {
		pt2 := 1.0
		if throatLen > 0 && muGQuench > 0 && rhoGQuench > 0 && dDropM > 0 && vThroat > 0 && lgRatio > 0 {
			pt2 = YungCalvertFiniteThroatPenetration(
				dp, throatLen, muGQuench, rhoGQuench, dDropM, vThroat,
				float64(model.NaClParticleDensity), lgRatio, rhoL, mfpQuench,
			)
		} else if stage2Avg > 0 {
			pt2 = 1.0 - stage2Avg
		}
		eta3 := PackedBedParticleEfficiencyWithProps(
			dp, bedDepthM, ringDiamM, bedSpecArea, voidage, wettedFrac, vSup,
			tBedK, rhoGBed, muGBed, float64(model.NaClParticleDensity), mfpBed,
		)
		return 1.0 - pt2*(1.0-eta3)
	})
	if stage2Avg < 0.999999 && combinedEff >= stage2Avg {
		conditionalStage3PolishingEff = 1.0 - (1.0-combinedEff)/math.Max(1.0-stage2Avg, 1e-9)
	}
	return combinedEff, conditionalStage3PolishingEff
}

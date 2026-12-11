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
	packedBedTargetFloodFrac     = 0.65   // Design target 65% of flooding velocity (safely <= 75% constraint)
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
	packedBedDemisterLossK       = 55.0   // 3-pass chevron mist eliminator velocity-head loss factor
	packedBedMaterialSpec        = "CPVC / Polypropylene"
	packedBedRefSpecificAreaM2M3 = 207.0     // Specific surface area a_p [m^2/m^3] for 1" (0.0254 m) PP Pall rings
	packedBedRefNominalDiamM     = 0.0254    // Reference nominal ring size [m] (1 inch)
	packedBedIrrigatedFactor     = 1.70      // Eckert GPDC irrigated-to-dry liquid holdup pressure drop multiplier
	nahco3MWKgPerMol             = 0.0840066 // NaHCO3 molar mass [kg/mol]
	nahco3ExcessFactor           = 1.15      // 15% excess alkalinity buffer for pH 7.5-8.5 control
	liquidWaterViscosityPaSec    = 0.001     // 1.0 cP reference viscosity [Pa*s] converting SI Pa*s to centipoise in GPDC
	defaultPPCriticalSigmaNM     = 0.033     // Polypropylene critical surface tension sigma_c [N/m] (Perry's 8th ed. Table 14-15: 33 dyn/cm)
	defaultCeramicCritSigmaNM    = 0.061     // Unglazed chemical stoneware critical surface tension sigma_c [N/m] (Perry's Table 14-15: 61 dyn/cm)
	ondaMaldistributionFactor    = 1.30      // Conservative +30% HTU maldistribution band on D/d_p < 15 studio columns (Perry's / Strigle)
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

// EckertFloodingVelocity estimates the column flooding superficial gas velocity [m/s]
// via the Turton, Bailie, Whiting & Shaeiwitz (Analysis, Synthesis, and Design of Chemical
// Processes, 4th/5th ed., Ch. 11) polynomial fit to the Leva / Eckert Generalized Pressure
// Drop Correlation (GPDC) flooding line.
func EckertFloodingVelocity(
	liquidMassFlowKgS float64,
	gasMassFlowKgS float64,
	rhoGas float64,
	rhoLiquid float64,
	packingFactor1PerM float64,
	muLiquidPaS float64,
) (model.MetersPerSec, error) {
	if gasMassFlowKgS <= 0 || rhoGas <= 0 || rhoLiquid <= 0 || packingFactor1PerM <= 0 || muLiquidPaS <= 0 {
		return 0, fmt.Errorf("invalid Eckert flooding inputs")
	}

	// Eckert flow parameter X = (L/G)_mass * sqrt(rho_g / rho_L).
	x := (liquidMassFlowKgS / gasMassFlowKgS) * math.Sqrt(rhoGas/rhoLiquid)
	if x < 0.01 {
		x = 0.01
	}
	if x > 5.0 {
		x = 5.0
	}
	lnX := math.Log(x)
	// Turton et al. Ch. 11 polynomial representation of the Leva / Eckert GPDC flooding curve:
	// ln(Y_flood) = -3.7121 - 1.0371*ln(X) - 0.1501*(ln(X))^2 - 0.007544*(ln(X))^3
	lnY := -3.7121 - 1.0371*lnX - 0.1501*lnX*lnX - 0.007544*lnX*lnX*lnX
	yFlood := math.Exp(lnY)

	// Y_flood = (v_flood^2 * F_p * mu_L[cP]^0.2 * (rho_g / rho_L)) / g
	// where mu_L[cP] = muLiquidPaS / (0.001 Pa*s/cP).
	viscCP02 := math.Pow(muLiquidPaS/liquidWaterViscosityPaSec, 0.2)
	vFloodSq := (yFlood * model.StandardGravity * (rhoLiquid / rhoGas)) / (packingFactor1PerM * viscCP02)
	if vFloodSq <= 0 || math.IsNaN(vFloodSq) || math.IsInf(vFloodSq, 0) {
		return 0, fmt.Errorf("non-positive Eckert flooding velocity squared: %v", vFloodSq)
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
// model.FloodingTurtonLeva (default) or model.FloodingEPAEq119.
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

// HClGasDiffusivityEPAAirScaled returns the U.S. EPA Air Pollution Control Cost Manual (Sec. 5.2
// Ch. 1, Table 1.2) HCl-in-air reference diffusivity (0.16 cm^2/s at 273.15 K, 1 atm) scaled by
// (T / 273.15)^1.75 * (101325 / P) [m^2/s].
func HClGasDiffusivityEPAAirScaled(tempK model.Kelvin, pressurePa model.Pascal) float64 {
	tK := float64(tempK)
	if tK <= 50.0 {
		tK = 293.15
	}
	pPa := float64(pressurePa)
	if pPa <= 100.0 {
		pPa = float64(model.StandardPressurePa)
	}
	return 0.16e-4 * math.Pow(tK/273.15, 1.75) * (float64(model.StandardPressurePa) / pPa)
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

// ComputeVenturiHClPreScrub estimates fractional HCl gas pre-scrubbing in Stage 2's alkaline
// recirculating venturi throat via Ranz-Marshall (1952) gas-film mass transfer to accelerating
// spray droplets (bounded conservatively to [0, 0.75] for droplet coalescence & short throat contact).
func ComputeVenturiHClPreScrub(quenchedGas model.GasComposition, input model.DesignInput, dGasM2S float64) float64 {
	if quenchedGas.HCl <= 0 || quenchedGas.VolumetricFlow <= 0 || quenchedGas.Density <= 0 || quenchedGas.Viscosity <= 0 || dGasM2S <= 0 {
		return 0
	}
	vTh := float64(input.VenturiThroatVelocity)
	lg := input.VenturiLGRatio
	if vTh <= 0 || lg <= 0 {
		return 0
	}
	dDrop := float64(input.VenturiDropletDiameter)
	if input.VenturiAtomizationMode == model.VenturiAtomizationPassiveThroatShear || dDrop <= 0 {
		dDrop = 91e-6
	} else if input.VenturiAtomizationMode == model.VenturiAtomizationTwinFluidAir {
		dDrop = 80e-6
	}
	aTh := float64(quenchedGas.VolumetricFlow) / vTh
	dTh := math.Sqrt(4.0 * aTh / math.Pi)
	throatLen := math.Max(0.08, 3.0*dTh)

	// Mean slip velocity ~ 0.45 * v_th across throat acceleration zone; interfacial area a_d ~ 6*(L/G)/d_32
	// weighted by a 0.35 dispersion/coalescence effectiveness factor across the throat.
	uSlip := 0.45 * vTh
	rhoG := float64(quenchedGas.Density)
	muG := float64(quenchedGas.Viscosity)
	reD := (rhoG * uSlip * dDrop) / muG
	scG := muG / (rhoG * dGasM2S)
	sh := 2.0 + 0.6*math.Sqrt(math.Max(0, reD))*math.Cbrt(math.Max(0, scG))
	kc := (sh * dGasM2S) / dDrop
	aInterfacial := 0.35 * (6.0 * lg / dDrop)
	tauGas := throatLen / vTh
	ntuPre := math.Min(1.10, kc*aInterfacial*tauGas)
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
	// Per Kister (Distillation Design, 1992, Sec. 8.2.4) & Strigle, floor GPDC flooding viscosity at
	// 1.0 cP (0.001 Pa*s) so sub-1-cP hot water (~0.33 cP at 84 C) never unconservatively shrinks
	// column diameter, while Onda (1968) uses true hot-sump rho_L(T), mu_L(T), sigma_L(T).
	muGPDC := math.Max(muL, liquidWaterViscosityPaSec)
	fp := input.PackingFactor
	floodBasis := input.FloodingCorrelation
	if floodBasis == "" {
		floodBasis = model.FloodingCorrelationTurton
	}
	htuBasis := input.AbsorberHTUBasis
	if htuBasis == "" {
		htuBasis = model.AbsorberHTUOndaCentral
	}

	// Iteratively solve column diameter and recirculation liquid flow so both minimum wetting
	// and flooding constraint (PercentOfFlood <= 75%) at hot-sump liquid properties are satisfied.
	qRecirc := packedBedLGRatioVol * qGas
	var colDiam, colArea, vFlood, vSup, pctFlood float64

	for iter := 0; iter < 8; iter++ {
		lMass := qRecirc * rhoL
		vf, err := FloodingVelocityWithBasis(lMass, gMass, rhoG, rhoL, fp, muGPDC, floodBasis)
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

		// Enforce minimum wetting liquid flux across the column cross-section.
		minRecirc := packedBedMinWettingFlux * colArea
		nextRecirc := math.Max(packedBedLGRatioVol*qGas, minRecirc)
		if math.Abs(nextRecirc-qRecirc)/math.Max(nextRecirc, 1e-12) < 1e-4 && pctFlood <= packedBedMaxFloodPct {
			qRecirc = nextRecirc
			break
		}
		qRecirc = nextRecirc
	}

	// Recompute final flooding velocity with converged recirculation rate and enforce <= 75% strictly.
	vfFinal, err := FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, fp, muGPDC, floodBasis)
	if err != nil {
		return model.GasComposition{}, model.PackedBedResult{}, err
	}
	vFlood = float64(vfFinal)
	for step := 0; step < 200 && (qGas/(math.Pi*colDiam*colDiam/4.0))/vFlood*100.0 > packedBedMaxFloodPct; step++ {
		colDiam += 0.025
		colArea = math.Pi * colDiam * colDiam / 4.0
		qRecirc = math.Max(packedBedLGRatioVol*qGas, packedBedMinWettingFlux*colArea)
		vfFinal, err = FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, fp, muGPDC, floodBasis)
		if err != nil {
			return model.GasComposition{}, model.PackedBedResult{}, err
		}
		vFlood = float64(vfFinal)
	}
	colArea = math.Pi * colDiam * colDiam / 4.0
	vSup = qGas / colArea
	pctFlood = (vSup / vFlood) * 100.0

	// Resolve packing specific area a_t [m^2/m^3] and critical surface tension sigma_c [N/m]
	// (honoring explicit DesignInput overrides when provided, F29).
	refSpecArea := packedBedRefSpecificAreaM2M3
	packLower := strings.ToLower(input.PackingName)
	isCeramicPacking := input.PackingVoidage <= 0.78 ||
		strings.Contains(packLower, "ceramic") || strings.Contains(packLower, "stoneware") || strings.Contains(packLower, "raschig")
	if isCeramicPacking {
		refSpecArea = 185.0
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
	dpRatio := float64(input.PackingDiameter) / 0.0254
	empiricalHTU := 0.24 * math.Pow(dpRatio, 0.35) * math.Pow(math.Max(vSup, 0.2)/1.5, 0.25) * math.Pow(0.003/math.Max(lFlux, 0.0005), 0.20)
	if empiricalHTU < 0.15 {
		empiricalHTU = 0.15
	} else if empiricalHTU > 0.60 {
		empiricalHTU = 0.60
	}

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
	ondaPlus30HTU := ondaCentralHTU * ondaMaldistributionFactor

	var htu float64
	switch htuBasis {
	case model.AbsorberHTUOndaPlus30:
		htu = ondaPlus30HTU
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

	var so2InletPPM, so2OutletPPM, so2Eff, sulfurAcidDewF, nSO2Removed float64
	nSO2In := quenchedGas.MolarFlowMolPerSec * quenchedGas.SO2
	if quenchedGas.SO2 > 0 {
		so2InletPPM = quenchedGas.SO2 * 1e6
		ntuSO2 := ntuActual / 1.45
		so2Eff = 1.0 - math.Exp(-ntuSO2)
		if so2Eff > 0.995 {
			so2Eff = 0.995
		}
		so2OutletPPM = so2InletPPM * (1.0 - so2Eff)
		nSO2Removed = nSO2In * so2Eff
		sulfurAcidDewF = ComputeSulfurAcidDewPointF(quenchedGas)
	}

	nahco3HClKgPerHr := nHClRemoved * nahco3ExcessFactor * nahco3MWKgPerMol * 3600.0
	nahco3SO2KgPerHr := 2.0 * nSO2Removed * nahco3ExcessFactor * nahco3MWKgPerMol * 3600.0
	nahco3KgPerHr := nahco3HClKgPerHr + nahco3SO2KgPerHr

	// Irrigated packing bed pressure drop using Sauter equivalent sphere diameter d_p,eq = 6*(1 - eps)/a_t.
	sauterDp := 6.0 * (1.0 - input.PackingVoidage) / specificArea
	colToPackRatio := colDiam / float64(input.PackingDiameter)
	dryBedDP, err := ErgunPressureDrop(sauterDp, input.PackingVoidage, vSup, rhoG, muG, packingHeight)
	if err != nil {
		return model.GasComposition{}, model.PackedBedResult{}, fmt.Errorf("packed-bed Ergun dP: %w", err)
	}
	bedDP := model.Pascal(float64(dryBedDP) * packedBedIrrigatedFactor)
	demisterDP := model.Pascal(math.Max(35.0, packedBedDemisterLossK*0.5*rhoG*vSup*vSup))
	totalDP := bedDP + demisterDP

	// Column sump & vertical envelope geometry (CPVC / Polypropylene).
	sumpVol := math.Max(qRecirc*packedBedSumpResTimeSec, packedBedMinSumpVolM3)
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
		HClOutletCentralPPM:           hclOutletCentralPPM,
		HClOutletPlus30PPM:            hclOutletPlus30PPM,
		UpstreamHClPreScrubEfficiency: upstreamPreEff,
		ColumnToPackingRatio:          colToPackRatio,
		HClGasDiffusivityM2S:          dGasHCl,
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

// PackedBedImpactionEfficiency computes fractional aerosol capture by inertial impaction in curved
// irrigated random-packing channels per Calvert, Goldshmid, Leith & Mehta (1972, Scrubber Handbook,
// APTD-1161; U.S. EPA Air Pollution Control Cost Manual, EPA/452/B-02-001, Sec. 6 Ch. 2):
//
//	K_p,bed = C_c(d_p) * rho_p * d_p^2 * (v_s / eps) / (9 * mu_G * j_c * d_ring)
//	eta_imp = 1 - exp( -pi * Z_bed * K_p,bed / (2 * j_c * d_ring) ),  j_c = 0.17
func PackedBedImpactionEfficiency(
	dParticleM, bedDepthM, ringDiamM, voidage, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM float64,
) float64 {
	if dParticleM <= 0 || bedDepthM <= 0 || ringDiamM <= 0 || voidage <= 0 || voidage >= 1.0 || vSuperficialMS <= 0 || muGasPaS <= 0 || rhoParticleKgM3 <= 0 {
		return 0
	}
	const jChannel = 0.17
	dChannel := jChannel * ringDiamM
	uInterstitial := vSuperficialMS / voidage
	cc := CunninghamSlip(dParticleM, meanFreePathM)
	kpBed := (cc * rhoParticleKgM3 * dParticleM * dParticleM * uInterstitial) / (9.0 * muGasPaS * dChannel)
	expArg := -(math.Pi * bedDepthM * kpBed) / (2.0 * dChannel)
	eff := 1.0 - math.Exp(expArg)
	return math.Max(0, math.Min(1, eff))
}

// PackedBedDiffusionEfficiency computes fractional ultrafine/submicron aerosol capture by Brownian
// diffusion to wetted packing films via Stokes-Einstein diffusivity and Wilson-Geankoplis (1966,
// Ind. Eng. Chem. Fundam. 5(1):9-14) packed-bed mass-transfer correlation (Sh = (1.09/eps)*Pe^(1/3)).
func PackedBedDiffusionEfficiency(
	dParticleM, bedDepthM, ringDiamM, voidage, wettedFrac, vSuperficialMS, tempK, muGasPaS, meanFreePathM float64,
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
	pe := (vSuperficialMS * ringDiamM) / dBrownian
	sh := (1.09 / voidage) * math.Cbrt(math.Max(pe, 1.0))
	kDiff := (sh * dBrownian) / ringDiamM
	aWetted := (6.0 * (1.0 - voidage) / ringDiamM) * math.Min(1.0, wettedFrac)
	expArg := -(aWetted * bedDepthM * kDiff) / vSuperficialMS
	eff := 1.0 - math.Exp(expArg)
	return math.Max(0, math.Min(1, eff))
}

// PackedBedParticleEfficiency combines independent Calvert channel inertial impaction and
// Wilson-Geankoplis Brownian diffusion penetration in series: eta = 1 - (1 - eta_imp)*(1 - eta_diff).
func PackedBedParticleEfficiency(
	dParticleM, bedDepthM, ringDiamM, voidage, wettedFrac, vSuperficialMS, tempK, muGasPaS, rhoParticleKgM3, meanFreePathM float64,
) float64 {
	etaImp := PackedBedImpactionEfficiency(dParticleM, bedDepthM, ringDiamM, voidage, vSuperficialMS, muGasPaS, rhoParticleKgM3, meanFreePathM)
	etaDiff := PackedBedDiffusionEfficiency(dParticleM, bedDepthM, ringDiamM, voidage, wettedFrac, vSuperficialMS, tempK, muGasPaS, meanFreePathM)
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

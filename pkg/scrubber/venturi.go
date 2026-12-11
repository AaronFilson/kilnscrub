package scrubber

import (
	"fmt"
	"math"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// Standard Calvert & Yung-Calvert-Barbarika (EPA-600/2-77-172) venturi physics constants.
const (
	DefaultCalvertFactor     = 0.5    // Empirical Calvert factor f for hydrophilic aerosols (NaCl salt fume, mineral ash)
	HydrophobicCalvertFactor = 0.25   // Yung, Calvert & Barbarika (EPA-600/2-77-172, 1977) factor f for hydrophobic organic wood-smoke soot
	WoodSmokeSootDensityKgM3 = 1800.0 // Wood-smoke organic/elemental carbon soot density [kg/m^3] (Kleeman et al. 1999)
	DefaultMeanFreePathM     = 6.6e-8 // Gas mean free path [m] near atmospheric conditions (66 nm)
	DefaultVenturiRhoL       = 1000.0 // Reference water density [kg/m^3] matching oracle Calvert fixture
	venturiMaterialSpec      = "316L Stainless Steel"
	venturiConvergeHalfDeg   = 12.5 // Standard 25 deg included converging angle
	venturiDivergeHalfDeg    = 3.5  // Standard 7 deg included diverging diffuser angle for pressure recovery
	// venturiDiffuserLossK is the irreversible gas-phase velocity-head loss factor across a wetted 7 deg
	// included-angle conical diffuser after partial momentum recovery (Boll 1973, Ind. Eng. Chem. Fundam.
	// 12(1):40-50; Idelchik, Handbook of Hydraulic Resistance, 3rd ed., Diagram 5-2 with two-phase wall film).
	venturiDiffuserLossK = 0.25
	venturiWallThinM     = 0.002
	venturiWallThickM    = 0.003
)

// CunninghamSlip computes the Davies (1945, Proc. Phys. Soc. 57:259-270) Cunningham slip
// correction factor for a spherical particle of physical diameter dParticle [m] in a gas with meanFreePath [m].
func CunninghamSlip(dParticle, meanFreePath float64) float64 {
	if dParticle <= 0 {
		return 1.0
	}
	kn := 2.0 * meanFreePath / dParticle
	return 1.0 + kn*(1.257+0.4*math.Exp(-1.1/kn))
}

// CalvertF evaluates the Calvert (1970, 1972) inertial impaction integral function:
//
//	F(Kp, f) = (1/Kp) * (-0.7 - x + 1.4*ln(1 + x/0.7) + 0.49/(0.7 + x)),  x = Kp * f
//
// Uses math.Log1p(x / 0.7) for moderate/large x and switches to the exact small-x Taylor series
// for u = x/0.7 <= 0.05 to avoid catastrophic floating-point cancellation for submicron particles.
func CalvertF(kp, fCalvert float64) float64 {
	if kp <= 0 || fCalvert <= 0 {
		return 0.0
	}
	x := kp * fCalvert
	u := x / 0.7
	if u <= 0.05 {
		// Exact expansion: F(Kp, f) = f * sum_{k=3}^{inf} (-1)^k * ((k-2)/k) * u^(k-1).
		// Truncating at k = 14 gives relative error < 3e-16 for u <= 0.05.
		uPow := u * u // u^(k-1) starting at k = 3
		sign := -1.0  // (-1)^3
		var sum float64
		for k := 3; k <= 14; k++ {
			sum += sign * (float64(k-2) / float64(k)) * uPow
			uPow *= u
			sign = -sign
		}
		return fCalvert * sum
	}
	return (-0.7 - x + 1.4*math.Log1p(u) + 0.49/(0.7+x)) / kp
}

// CalvertPenetration returns the fractional particle penetration Pt(d_p) on [0, 1]
// according to the Calvert (1970, 1972) wet venturi impaction model.
func CalvertPenetration(
	dParticle float64,
	muG float64,
	dDroplet float64,
	vThroat float64,
	rhoP float64,
	lgRatio float64,
	rhoL float64,
	fCalvert float64,
	meanFreePath float64,
) float64 {
	if dParticle <= 0 || muG <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoP <= 0 || lgRatio <= 0 || rhoL <= 0 {
		return 1.0
	}
	cc := CunninghamSlip(dParticle, meanFreePath)
	kp := (cc * rhoP * dParticle * dParticle * vThroat) / (9.0 * muG * dDroplet)
	fVal := CalvertF(kp, fCalvert)
	exponent := (2.0 * lgRatio * rhoL * vThroat * dDroplet / (55.0 * muG)) * fVal
	if exponent >= 0 {
		return 1.0
	}
	pt := math.Exp(exponent)
	if pt < 0 {
		return 0
	}
	if pt > 1 {
		return 1
	}
	return pt
}

// CalvertEfficiency returns the fractional particulate collection efficiency 1 - Pt(d_p) on [0, 1].
func CalvertEfficiency(
	dParticle float64,
	muG float64,
	dDroplet float64,
	vThroat float64,
	rhoP float64,
	lgRatio float64,
	rhoL float64,
	fCalvert float64,
	meanFreePath float64,
) float64 {
	eff := 1.0 - CalvertPenetration(dParticle, muG, dDroplet, vThroat, rhoP, lgRatio, rhoL, fCalvert, meanFreePath)
	if eff < 0 {
		return 0
	}
	if eff > 1 {
		return 1
	}
	return eff
}

// CalvertCutDiameter solves for the physical particle diameter d_50 [m] at which
// Calvert fractional penetration Pt(d_50) = 0.5 (50% collection efficiency).
func CalvertCutDiameter(
	muG float64,
	dDroplet float64,
	vThroat float64,
	rhoP float64,
	lgRatio float64,
	rhoL float64,
	fCalvert float64,
	meanFreePath float64,
) (float64, error) {
	if muG <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoP <= 0 || lgRatio <= 0 || rhoL <= 0 || fCalvert <= 0 {
		return 0, fmt.Errorf("calvert parameters must all be > 0")
	}
	residual := func(dp float64) float64 {
		return CalvertPenetration(dp, muG, dDroplet, vThroat, rhoP, lgRatio, rhoL, fCalvert, meanFreePath) - 0.5
	}

	low := 1e-9
	high := 1e-3
	// Widen bracket if needed for extreme operating points.
	for residual(low) < 0 && low > 1e-12 {
		low *= 0.1
	}
	for residual(high) > 0 && high < 1.0 {
		high *= 10.0
	}

	d50, err := thermo.BrentRoot(residual, low, high, 1e-18, 200)
	if err != nil {
		return 0, fmt.Errorf("calvert d50 root solve failed: %w", err)
	}
	return d50, nil
}

// NukiyamaTanasawaDropletDiameter estimates Sauter mean water droplet diameter [m]
// in a wet venturi throat at standard 20 C water reference properties.
func NukiyamaTanasawaDropletDiameter(vThroatMS, lgRatio float64) model.Meters {
	return NukiyamaTanasawaDropletDiameterAtTemp(vThroatMS, lgRatio, model.CelsiusToKelvin(20.0))
}

// NukiyamaTanasawaDropletDiameterAtTemp estimates Sauter mean water droplet diameter [m]
// in a wet venturi throat using temperature-dependent liquid density, viscosity, and surface tension
// (Nukiyama & Tanasawa 1939, Trans. Soc. Mech. Eng. Jpn. 5(18):68-75; ~90.8 um at 84.4 C hot sump
// vs ~109.0 um at 20 C for 70 m/s, L/G = 0.0012).
func NukiyamaTanasawaDropletDiameterAtTemp(vThroatMS, lgRatio float64, liquidTempK model.Kelvin) model.Meters {
	rhoKgM3, muPaS, sigmaNM := thermo.LiquidWaterProperties(liquidTempK)
	sigmaDynCm := sigmaNM * 1000.0
	rhoLGcm3 := rhoKgM3 / 1000.0
	muLPoise := muPaS * 10.0

	v := math.Max(vThroatMS, 10.0)
	dMicrons := (585.0/v)*math.Sqrt(sigmaDynCm/rhoLGcm3) +
		597.0*math.Pow(muLPoise/math.Sqrt(sigmaDynCm*rhoLGcm3), 0.45)*math.Pow(1000.0*lgRatio, 1.5)
	if dMicrons < 20.0 {
		dMicrons = 20.0
	}
	if dMicrons > 250.0 {
		dMicrons = 250.0
	}
	return model.MicronsToMeters(dMicrons)
}

// VenturiDimensionlessThroatLength computes Yung, Calvert & Barbarika (1977, EPA-600/2-77-172;
// Environ. Sci. Technol. 12(4):456-459) dimensionless throat length L = 3 * L_t * C_D0 * rho_g / (2 * d_d * rho_L).
func VenturiDimensionlessThroatLength(throatLen, dDroplet, vThroat, rhoG, rhoL, muG float64) float64 {
	if throatLen <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoG <= 0 || rhoL <= 0 || muG <= 0 {
		return 0
	}
	re0 := (rhoG * vThroat * dDroplet) / muG
	if re0 <= 0 || math.IsNaN(re0) || math.IsInf(re0, 0) {
		return 0
	}
	cd0 := 24.0/re0 + 4.0/math.Cbrt(re0)
	if cd0 < 0.44 {
		cd0 = 0.44
	}
	return (3.0 * throatLen * cd0 * rhoG) / (2.0 * dDroplet * rhoL)
}

// YungCalvertFiniteThroatPenetration computes smooth finite-throat fractional particle penetration
// Pt(d_p) on [0, 1] per Yung, Calvert & Barbarika (1977, Environ. Sci. Technol. 12(4):456-459, Eq. 14;
// EPA-600/2-77-172, Eq. 5-44) integrated from droplet injection (relative slip fraction 1) to throat
// exit (relative slip s = sqrt(1 - beta)) using the throat drag coefficient C_D0:
//
//	u      = K_p0 * f / 0.7
//	I(u,s) = ln((1 + u) / (1 + u*s)) - u*(1 - s) / ((1 + u)*(1 + u*s))
//	ln(Pt) = -(2 * (L/G) * rho_L / (C_D0 * rho_G)) * I(u, s)
//
// Smooth across all dimensionless throat lengths L in (0, +inf) with zero discontinuity at L = 2,
// converging monotonically to 1.0 as L_t -> 0 (s -> 1) and ordering finer droplets strictly above
// coarser droplets (50 um > 80 um > 90.8 um).
func YungCalvertFiniteThroatPenetration(
	dParticle float64,
	throatLen float64,
	muG float64,
	rhoG float64,
	dDroplet float64,
	vThroat float64,
	rhoP float64,
	lgRatio float64,
	rhoL float64,
	fCalvert float64,
	meanFreePath float64,
) float64 {
	if dParticle <= 0 || throatLen <= 0 || muG <= 0 || rhoG <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoP <= 0 || lgRatio <= 0 || rhoL <= 0 || fCalvert <= 0 {
		return 1.0
	}
	re0 := (rhoG * vThroat * dDroplet) / muG
	if re0 <= 0 || math.IsNaN(re0) || math.IsInf(re0, 0) {
		return 1.0
	}
	cd0 := 24.0/re0 + 4.0/math.Cbrt(re0)
	if cd0 < 0.44 {
		cd0 = 0.44
	}
	beta := 1.0
	if !math.IsInf(throatLen, 1) {
		beta = VenturiDropletAccelFactor(throatLen, dDroplet, vThroat, rhoG, rhoL, muG)
	}
	sSlip := math.Sqrt(math.Max(0.0, 1.0-beta))
	if sSlip >= 1.0 {
		return 1.0
	}
	cc := CunninghamSlip(dParticle, meanFreePath)
	kp0 := (cc * rhoP * dParticle * dParticle * vThroat) / (9.0 * muG * dDroplet)
	u := (kp0 * fCalvert) / 0.7
	if u <= 0 {
		return 1.0
	}
	// Cancellation-free evaluation of I(u, s) = ln(1 + w) - w/(1 + u) = (ln(1+w) - w) + w*u/(1+u),
	// where w = u*(1 - s) / (1 + u*s) >= 0.
	w := (u * (1.0 - sSlip)) / (1.0 + u*sSlip)
	var ln1pWMinusW float64
	if w <= 0.02 {
		wPow := w * w
		sign := -1.0
		for k := 2; k <= 12; k++ {
			ln1pWMinusW += sign * wPow / float64(k)
			wPow *= w
			sign = -sign
		}
	} else {
		ln1pWMinusW = math.Log1p(w) - w
	}
	integralYC := ln1pWMinusW + (w*u)/(1.0+u)
	if integralYC <= 0 {
		return 1.0
	}
	exponent := -(2.0 * lgRatio * rhoL / (cd0 * rhoG)) * integralYC
	if exponent >= 0 {
		return 1.0
	}
	pt := math.Exp(exponent)
	if pt < 0 {
		return 0
	}
	if pt > 1 {
		return 1
	}
	return pt
}

// YungCalvertFiniteThroatEfficiency returns 1 - YungCalvertFiniteThroatPenetration on [0, 1].
func YungCalvertFiniteThroatEfficiency(
	dParticle, throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, fCalvert, meanFreePath float64,
) float64 {
	eff := 1.0 - YungCalvertFiniteThroatPenetration(dParticle, throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, fCalvert, meanFreePath)
	if eff < 0 {
		return 0
	}
	if eff > 1 {
		return 1
	}
	return eff
}

// YungCalvertFiniteThroatCutDiameter solves for the physical particle diameter d_50 [m] at which
// YungCalvertFiniteThroatPenetration(d_50) == 0.5 across finite throat length throatLen.
func YungCalvertFiniteThroatCutDiameter(
	throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, fCalvert, meanFreePath float64,
) (float64, error) {
	if throatLen <= 0 || muG <= 0 || rhoG <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoP <= 0 || lgRatio <= 0 || rhoL <= 0 || fCalvert <= 0 {
		return 0, fmt.Errorf("yung-calvert finite-throat parameters must all be > 0")
	}
	residual := func(dp float64) float64 {
		return YungCalvertFiniteThroatPenetration(dp, throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, fCalvert, meanFreePath) - 0.5
	}
	low := 1e-9
	high := 1e-3
	for residual(low) < 0 && low > 1e-12 {
		low *= 0.1
	}
	for residual(high) > 0 && high < 1e-2 {
		high *= 10.0
	}
	// In a short finite throat at very low off-design L/G or throat velocity, maximum geometric
	// droplet sweep 1 - Pt(d_p -> +inf) can stay below 50% (Pt_min > 0.5); cap d50 cleanly at 100 um.
	if residual(high) > 0 {
		return 1.0e-4, nil
	}
	d50, err := thermo.BrentRoot(residual, low, high, 1e-18, 200)
	if err != nil {
		return 0, fmt.Errorf("yung-calvert finite-throat d50 root solve failed: %w", err)
	}
	return d50, nil
}

// AerodynamicToPhysicalDiameter converts a MOUDI cascade-impactor aerodynamic diameter d_a [m]
// (defined at unit density rho_0 = 1000 kg/m^3: rho_0 * C_c(d_a) * d_a^2 = rho_p * C_c(d_p) * d_p^2)
// into physical Stokes diameter d_p [m] for particle density rhoP [kg/m^3] (Hinds, Aerosol Technology, Ch. 3).
func AerodynamicToPhysicalDiameter(dAeroM, rhoPKgM3, meanFreePathM float64) float64 {
	if dAeroM <= 0 || rhoPKgM3 <= 0 {
		return dAeroM
	}
	const rho0 = 1000.0
	lhs := rho0 * CunninghamSlip(dAeroM, meanFreePathM) * dAeroM * dAeroM
	dp := dAeroM * math.Sqrt(rho0/rhoPKgM3)
	for iter := 0; iter < 12; iter++ {
		cc := CunninghamSlip(dp, meanFreePathM)
		dp = math.Sqrt(lhs / (rhoPKgM3 * cc))
	}
	return dp
}

// logNormalOverallEfficiency integrates fractional capture efficiency over a log-normal
// mass-weighted particle size distribution with geometric mean diameter dg [m] and
// geometric standard deviation sigmaG.
func logNormalOverallEfficiency(
	dg, sigmaG float64,
	effFn func(dp float64) float64,
) float64 {
	lnDg := math.Log(dg)
	lnSig := math.Log(sigmaG)
	const (
		zMin  = -4.0
		zMax  = 4.0
		steps = 160
	)
	dz := (zMax - zMin) / float64(steps)
	invSqrt2Pi := 1.0 / math.Sqrt(2.0*math.Pi)

	var num, den float64
	for i := 0; i <= steps; i++ {
		z := zMin + float64(i)*dz
		weight := dz
		if i == 0 || i == steps {
			weight *= 0.5
		}
		pdf := invSqrt2Pi * math.Exp(-0.5*z*z)
		dp := math.Exp(lnDg + z*lnSig)
		w := weight * pdf
		num += w * effFn(dp)
		den += w
	}
	if den <= 0 {
		return 0
	}
	eff := num / den
	if eff < 0 {
		return 0
	}
	if eff > 1 {
		return 1
	}
	return eff
}

// VenturiDropletAccelFactor computes the droplet momentum transfer fraction beta = u_L,exit / v_t
// across a finite venturi throat length using the Yung, Barbarika & Calvert (1977) analytical
// throat acceleration correlation (matching Boll 1973 1D droplet drag ODE):
//
//	Re_0 = rho_g * v_t * d_d / mu_g
//	C_D0 = max(24/Re_0 + 4/Re_0^(1/3), 0.44)
//	x*   = 3 * L_t * C_D0 * rho_g / (16 * d_d * rho_L)
//	s    = 1 / (1 + x* + sqrt(x*^2 + 2*x*))
//	beta = 1 - s^2   (algebraically identical to 2*(1 - X^2 + sqrt(X^4 - X^2)) for X = 1 + x*)
//
// Clamped to (0, 1.0].
func VenturiDropletAccelFactor(throatLen, dDroplet, vThroat, rhoG, rhoL, muG float64) float64 {
	if throatLen <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoG <= 0 || rhoL <= 0 || muG <= 0 {
		return 1.0
	}
	re0 := (rhoG * vThroat * dDroplet) / muG
	if re0 <= 0 || math.IsNaN(re0) || math.IsInf(re0, 0) {
		return 1.0
	}
	cd0 := 24.0/re0 + 4.0/math.Cbrt(re0)
	if cd0 < 0.44 {
		cd0 = 0.44
	}
	xStar := (3.0 * throatLen * cd0 * rhoG) / (16.0 * dDroplet * rhoL)
	if xStar <= 0 || math.IsNaN(xStar) {
		return 1e-6
	}
	if math.IsInf(xStar, 1) {
		return 1.0
	}
	s := 1.0 / (1.0 + xStar + math.Sqrt(xStar*xStar+2.0*xStar))
	beta := 1.0 - s*s
	if beta <= 0 {
		return 1e-6
	}
	if beta > 1.0 {
		return 1.0
	}
	return beta
}

// SizeVenturi computes Stage 2 (316L SS Wet Venturi Scrubber) geometry, Calvert cut diameters,
// fractional efficiency curve (0.1-2.0 um), overall efficiencies, and throat pressure drop.
func SizeVenturi(
	quenchedGas model.GasComposition,
	input model.DesignInput,
	ductDiameter model.Meters,
) (model.VenturiResult, error) {
	if quenchedGas.VolumetricFlow <= 0 || quenchedGas.Viscosity <= 0 || quenchedGas.Density <= 0 {
		return model.VenturiResult{}, fmt.Errorf("quenched gas flow, density, and viscosity must be > 0")
	}

	vThroat := float64(input.VenturiThroatVelocity)
	lgRatio := input.VenturiLGRatio
	ntHotDroplet := NukiyamaTanasawaDropletDiameterAtTemp(vThroat, lgRatio, quenchedGas.Temperature)

	atomMode := input.VenturiAtomizationMode
	var dDroplet model.Meters
	switch atomMode {
	case model.VenturiAtomizationPassiveThroatShear:
		dDroplet = ntHotDroplet
	case model.VenturiAtomizationTwinFluidAir:
		if input.VenturiDropletDiameter > 0 && math.Abs(input.VenturiDropletDiameter.Microns()-model.DefaultVenturiDropletMicrons) > 1e-3 {
			dDroplet = input.VenturiDropletDiameter
		} else {
			dDroplet = model.MicronsToMeters(80.0) // Spraying Systems 1/2J @ ALR ~ 0.08 (Lorenzetto & Lefebvre 1977)
		}
	case model.VenturiAtomizationFineHydraulicFog:
		if input.VenturiDropletDiameter > 0 {
			dDroplet = input.VenturiDropletDiameter
		} else {
			dDroplet = model.MicronsToMeters(model.DefaultVenturiDropletMicrons)
		}
	default:
		if input.VenturiDropletDiameter <= 0 {
			atomMode = model.VenturiAtomizationPassiveThroatShear
			dDroplet = ntHotDroplet
		} else if math.Abs(input.VenturiDropletDiameter.Microns()-80.0) < 1.0 {
			atomMode = model.VenturiAtomizationTwinFluidAir
			dDroplet = input.VenturiDropletDiameter
		} else {
			atomMode = model.VenturiAtomizationFineHydraulicFog
			dDroplet = input.VenturiDropletDiameter
		}
	}

	muG := float64(quenchedGas.Viscosity)
	rhoG := float64(quenchedGas.Density)
	rhoL, _, _ := thermo.LiquidWaterProperties(quenchedGas.Temperature)
	dDropM := float64(dDroplet)

	// Throat & cone geometry computed upfront so Yung-Calvert (EPA-600/2-77-172) finite-throat
	// droplet acceleration factor beta informs BOTH pressure drop and all three aerosol capture curves.
	qGas := float64(quenchedGas.VolumetricFlow)
	throatArea := qGas / vThroat
	throatDiam := math.Sqrt(4.0 * throatArea / math.Pi)

	inletDiam := float64(ductDiameter)
	if inletDiam < 2.2*throatDiam {
		inletDiam = math.Ceil((2.5*throatDiam)/0.01) * 0.01
	}
	outletDiam := inletDiam

	convRad := venturiConvergeHalfDeg * math.Pi / 180.0
	divRad := venturiDivergeHalfDeg * math.Pi / 180.0
	convLen := math.Max(0.10, (inletDiam-throatDiam)/(2.0*math.Tan(convRad)))
	throatLen := math.Max(0.08, 1.5*throatDiam)
	divLen := math.Max(0.20, (outletDiam-throatDiam)/(2.0*math.Tan(divRad)))

	wallThickness := venturiWallThinM
	if inletDiam > 0.35 {
		wallThickness = venturiWallThickM
	}

	liquidFlow := model.CubicMetersPerSec(lgRatio * qGas)
	dimlessL := VenturiDimensionlessThroatLength(throatLen, dDropM, vThroat, rhoG, rhoL, muG)

	// Smooth Yung, Calvert & Barbarika (1977) finite-throat penetration across all three aerosol species:
	// hydrophilic NaCl fume (2160 kg/m^3, f=0.50), mineral wood fly ash (2400 kg/m^3, f=0.50), and
	// hydrophobic organic wood-smoke soot (1800 kg/m^3, f=0.25).
	naclD50, err := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	if err != nil {
		return model.VenturiResult{}, fmt.Errorf("NaCl finite-throat d50: %w", err)
	}
	ashD50, err := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	if err != nil {
		return model.VenturiResult{}, fmt.Errorf("wood ash finite-throat d50: %w", err)
	}
	smokeD50, _ := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, lgRatio, rhoL, HydrophobicCalvertFactor, DefaultMeanFreePathM)

	// Fractional collection efficiency curve across 0.1 - 2.0 um physical diameter.
	diametersUm := []float64{
		0.10, 0.15, 0.20, 0.25, 0.30, 0.35, 0.40, 0.50,
		0.60, 0.70, 0.80, 0.90, 1.00, 1.20, 1.40, 1.60, 1.80, 2.00,
	}
	curve := make([]model.EfficiencyPoint, len(diametersUm))
	for i, dUm := range diametersUm {
		dM := float64(model.MicronsToMeters(dUm))
		ashEff := YungCalvertFiniteThroatEfficiency(dM, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
		naclEff := YungCalvertFiniteThroatEfficiency(dM, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
		smokeEff := YungCalvertFiniteThroatEfficiency(dM, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, lgRatio, rhoL, HydrophobicCalvertFactor, DefaultMeanFreePathM)
		curve[i] = model.EfficiencyPoint{
			ParticleDiameter:        model.Meters(dM),
			ParticleDiameterMicrons: dUm,
			WoodAshEfficiency:       ashEff,
			NaClFumeEfficiency:      naclEff,
			WoodSmokeEfficiency:     smokeEff,
		}
	}

	// Configurable aerosol size distributions (with documented physical/aerodynamic defaults and sensitivity bounds).
	naclDgM := 0.55e-6
	if input.NaClDryMedianMicrons > 0 {
		naclDgM = float64(model.MicronsToMeters(input.NaClDryMedianMicrons))
	}
	naclSigmaG := 1.8
	if input.NaClGeometricStdDev > 1.0 {
		naclSigmaG = input.NaClGeometricStdDev
	}
	smokeSigmaG := 1.75
	if input.WoodSmokeGeometricStdDev > 1.0 {
		smokeSigmaG = input.WoodSmokeGeometricStdDev
	}
	// Kleeman, Schauer & Cass (1999, Environ. Sci. Technol. 33(20):3516-3523) MOUDI cascade impactor
	// wood-smoke mass peak is ~0.20-0.30 um aerodynamic diameter (~0.14-0.21 um physical Stokes diameter
	// at 1800 kg/m^3); default central physical median is 0.30 um (aged/coagulated flue soot) while
	// WoodSmokeCaptureKleemanLowEfficiency reports the aerodynamic-converted 0.25 um MOUDI lower bound.
	smokePhysDgM := 0.30e-6
	if input.WoodSmokeAerodynamicMedianMicrons > 0 {
		smokePhysDgM = AerodynamicToPhysicalDiameter(
			float64(model.MicronsToMeters(input.WoodSmokeAerodynamicMedianMicrons)),
			WoodSmokeSootDensityKgM3, DefaultMeanFreePathM,
		)
	}
	kleemanLowPhysM := AerodynamicToPhysicalDiameter(0.25e-6, WoodSmokeSootDensityKgM3, DefaultMeanFreePathM)

	naclEffFn := func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	}
	smokeEffFn := func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, lgRatio, rhoL, HydrophobicCalvertFactor, DefaultMeanFreePathM)
	}

	overallAsh := logNormalOverallEfficiency(1.5e-6, 2.0, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), lgRatio, rhoL, DefaultCalvertFactor, DefaultMeanFreePathM)
	})
	overallNaCl := logNormalOverallEfficiency(naclDgM, naclSigmaG, naclEffFn)
	naclLow := logNormalOverallEfficiency(0.35e-6, naclSigmaG, naclEffFn)  // uncoagulated dry condensation nuclei
	naclHigh := logNormalOverallEfficiency(0.85e-6, naclSigmaG, naclEffFn) // deliquesced / coagulated wet salt fume
	overallWoodSmoke := logNormalOverallEfficiency(smokePhysDgM, smokeSigmaG, smokeEffFn)
	woodSmokeKleemanLow := logNormalOverallEfficiency(kleemanLowPhysM, smokeSigmaG, smokeEffFn)

	// Throat pressure drop: droplet momentum acceleration (beta * rho_L * v_t^2 * L/G)
	// using the Yung-Calvert (1977) throat acceleration factor beta, plus Boll (1973)/Idelchik diffuser loss.
	beta := VenturiDropletAccelFactor(throatLen, dDropM, vThroat, rhoG, rhoL, muG)
	dpAccel := beta * rhoL * vThroat * vThroat * lgRatio
	dpDiffuser := venturiDiffuserLossK * 0.5 * rhoG * vThroat * vThroat
	venturiDP := model.Pascal(dpAccel + dpDiffuser)

	return model.VenturiResult{
		InletDiameter:                        model.Meters(inletDiam),
		ThroatDiameter:                       model.Meters(throatDiam),
		OutletDiameter:                       model.Meters(outletDiam),
		ConvergingLength:                     model.Meters(convLen),
		ThroatLength:                         model.Meters(throatLen),
		DivergingLength:                      model.Meters(divLen),
		WallThickness:                        model.Meters(wallThickness),
		ThroatVelocity:                       model.MetersPerSec(vThroat),
		LGRatio:                              lgRatio,
		LiquidFlow:                           liquidFlow,
		LiquidFlowGPM:                        liquidFlow.GPM(),
		DropletDiameter:                      dDroplet,
		NukiyamaDropletDiameter:              ntHotDroplet,
		DropletAccelBeta:                     beta,
		CutDiameterD50:                       model.Meters(naclD50),
		CutDiameterD50Microns:                model.Meters(naclD50).Microns(),
		WoodAshCutDiameterD50:                model.Meters(ashD50),
		WoodAshCutDiameterD50Microns:         model.Meters(ashD50).Microns(),
		WoodSmokeCutDiameterD50:              model.Meters(smokeD50),
		WoodSmokeCutDiameterD50Microns:       model.Meters(smokeD50).Microns(),
		EfficiencyCurve:                      curve,
		OverallWoodAshEfficiency:             overallAsh,
		OverallNaClFumeEfficiency:            overallNaCl,
		OverallWoodSmokePM25Efficiency:       overallWoodSmoke,
		AtomizationMode:                      atomMode,
		DimensionlessThroatLength:            dimlessL,
		NaClCaptureLowEfficiency:             naclLow,
		NaClCaptureHighEfficiency:            naclHigh,
		WoodSmokeCaptureKleemanLowEfficiency: woodSmokeKleemanLow,
		PressureDrop:                         venturiDP,
		PressureDropInWC:                     venturiDP.InWC(),
		Material:                             venturiMaterialSpec,
	}, nil
}

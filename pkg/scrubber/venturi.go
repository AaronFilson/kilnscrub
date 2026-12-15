package scrubber

import (
	"fmt"
	"math"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// Standard Calvert (1970, 1972) infinite-throat comparison & Yung, Calvert & Barbarika
// (EPA-600/2-77-172, 1977; Environ. Sci. Technol. 12(4):456-459, 1978) finite-throat venturi constants.
const (
	DefaultCalvertFactor     = 0.5    // Empirical Calvert (1972, Eq. 3-29/3-30) factor f for hydrophilic aerosols (infinite-throat comparison only)
	HydrophobicCalvertFactor = 0.25   // Empirical Calvert (1972, Eq. 3-29/3-30) factor f for hydrophobic aerosols (infinite-throat comparison only)
	WoodSmokeSootDensityKgM3 = 1800.0 // Wood-smoke organic/elemental carbon soot density [kg/m^3] (Kleeman et al. 1999)
	DefaultMeanFreePathM     = 6.6e-8 // Gas mean free path [m] near atmospheric conditions (66 nm)
	DefaultVenturiRhoL       = 1000.0 // Reference water density [kg/m^3] matching oracle Calvert fixture
	venturiMaterialSpec      = "316L Stainless Steel"
	venturiConvergeHalfDeg   = 12.5 // Standard 25 deg included converging angle
	venturiDivergeHalfDeg    = 3.5  // Standard 7 deg included diverging diffuser angle for pressure recovery
	// venturiDiffuserLossK is a conservative project allowance (0.25 throat gas velocity heads) for
	// irreversible two-phase wetted diffuser loss after partial gas momentum recovery (Boll 1973,
	// Ind. Eng. Chem. Fundam. 12(1):40-50). Note: Idelchik, Handbook of Hydraulic Resistance, 3rd ed.,
	// Diagram 5-2 tabulates 0.07-0.11 velocity heads strictly for dry single-phase 6-8 deg conical expansion.
	venturiDiffuserLossK = 0.25
	venturiWallThinM     = 0.002
	venturiWallThickM    = 0.003
)

// GasMeanFreePathM computes the kinetic-theory viscosity mean free path [m] for an arbitrary
// multi-component moist gas mixture (Jennings 1988, J. Aerosol Sci. 19(2):159-166; Rader 1990,
// J. Aerosol Sci. 21(2):161-168; Chapman-Enskog u = 0.4987445 convention paired with Davies 1945
// Cunningham slip constants):
//
//	lambda = (sqrt(pi / 8) / 0.4987445) * mu_G / sqrt(rho_G * P)
//
// At the wood_salt_24 55.7%-H2O Stage 2 quench state (357.52 K, 101.325 kPa), low-viscosity steam
// yields lambda ~ 70.7 nm (vs 83.8 nm dry air at 84.4 C), expanding to ~107.0 nm at 66.8 kPa altitude.
// Falls back to DefaultMeanFreePathM (66 nm) when gas properties are unpopulated.
func GasMeanFreePathM(gas model.GasComposition) float64 {
	mu := float64(gas.Viscosity)
	rho := float64(gas.Density)
	p := float64(gas.Pressure)
	if mu <= 0 || rho <= 0 || p <= 0 || math.IsNaN(mu) || math.IsNaN(rho) || math.IsNaN(p) {
		return DefaultMeanFreePathM
	}
	const jenningsCoeff = 1.2564691313042051 // sqrt(pi / 8) / 0.4987445
	lam := jenningsCoeff * mu / math.Sqrt(rho*p)
	if lam <= 1e-10 || lam > 1e-4 || math.IsNaN(lam) || math.IsInf(lam, 0) {
		return DefaultMeanFreePathM
	}
	return lam
}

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

// VenturiDropletDragCoeff evaluates the standard sphere drag coefficient at the venturi throat
// entrance per Yung, Calvert & Barbarika (EPA-600/2-77-172, Aug. 1977, Eq. 5-8, p. 64, attributed
// to Dickinson & Marshall 1968, AIChE J. 14(4):541-552):
//
//	C_Do = 0.22 + (24 / Re_o) * (1 + 0.15 * Re_o^0.6)
func VenturiDropletDragCoeff(re0 float64) float64 {
	if re0 <= 0 || math.IsNaN(re0) || math.IsInf(re0, 0) {
		return 0
	}
	return 0.22 + (24.0/re0)*(1.0+0.15*math.Pow(re0, 0.6))
}

// VenturiDimensionlessThroatLength computes Yung, Calvert & Barbarika (EPA-600/2-77-172, Eq. 5-49;
// Environ. Sci. Technol. 12(4):456-459, 1978) dimensionless throat length l_t = 3 * L_t * C_Do * rho_G / (2 * d_d * rho_L)
// using Eq. 5-8 throat-entrance drag C_Do.
func VenturiDimensionlessThroatLength(throatLen, dDroplet, vThroat, rhoG, rhoL, muG float64) float64 {
	if throatLen <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoG <= 0 || rhoL <= 0 || muG <= 0 {
		return 0
	}
	re0 := (rhoG * vThroat * dDroplet) / muG
	cd0 := VenturiDropletDragCoeff(re0)
	if cd0 <= 0 {
		return 0
	}
	return (3.0 * throatLen * cd0 * rhoG) / (2.0 * dDroplet * rhoL)
}

// YungCalvertNegLnPtOverB evaluates the dimensionless finite-throat collection integral -ln(Pt)/B
// from Yung, Calvert & Barbarika (EPA-600/2-77-172, Eq. 5-44 & Eq. 5-45; Eq. 5-51 as u_d* -> 1;
// Environ. Sci. Technol. 12(4):456-459, 1978):
//
//	-ln(Pt) / B = 2 * int_0^{u_d*} (1 - u)^(3/2) / (1 - u + 0.7/K_po)^2 du
//	            = F(1) - F(sqrt(1 - u_d*))
//	F(t)        = (4*K_po*t^3 + 4.2*t) / (K_po*t^2 + 0.7) - (6*sqrt(0.7)/sqrt(K_po)) * atan(t*sqrt(K_po/0.7))
//
// Note: EPA-600/2-77-172 Eq. 5-45 prints 5.02 for 6*sqrt(0.7) = 5.0199601592...; using exact 6*sqrt(0.7)
// for K_po >= 0.02 and the exact convergent Taylor series for K_po < 0.02 preserves < 1e-13 agreement
// with numerical quadrature of Eq. 5-44 and prevents catastrophic cancellation / sign inversion at sub-0.1 um.
func YungCalvertNegLnPtOverB(kp0, udStar float64) float64 {
	if kp0 <= 0 || udStar <= 0 || math.IsNaN(kp0) || math.IsNaN(udStar) {
		return 0
	}
	if udStar > 1.0 {
		udStar = 1.0
	}
	t1 := math.Sqrt(math.Max(0.0, 1.0-udStar))
	if t1 >= 1.0 {
		return 0
	}
	a := 0.7 / kp0
	if kp0 < 0.02 {
		// Exact Taylor expansion of 4 * int_{t1}^{1} t^4 / (a^2 * (1 + t^2/a)^2) dt:
		// 4 * sum_{m=0}^{11} (-1)^m * ((m+1)/(2m+5)) * (1 - t1^(2m+5)) / a^(m+2).
		invA := 1.0 / a
		powInvA := invA * invA
		t1Sq := t1 * t1
		t1Pow := t1 * t1Sq * t1Sq // t1^5
		sign := 1.0
		var sum float64
		for m := 0; m < 12; m++ {
			sum += sign * (float64(m+1) / float64(2*m+5)) * (1.0 - t1Pow) * powInvA
			powInvA *= invA
			t1Pow *= t1Sq
			sign = -sign
		}
		if sum <= 0 {
			return 0
		}
		return 4.0 * sum
	}
	cAtan := 6.0 * math.Sqrt(0.7) / math.Sqrt(kp0)
	sAtan := math.Sqrt(kp0 / 0.7)
	evalF := func(t float64) float64 {
		if t <= 0 {
			return 0
		}
		return (4.0*kp0*t*t*t+4.2*t)/(kp0*t*t+0.7) - cAtan*math.Atan(sAtan*t)
	}
	val := evalF(1.0) - evalF(t1)
	if val <= 0 {
		return 0
	}
	return val
}

// YungCalvertFiniteThroatPenetration computes smooth finite-throat fractional particle penetration
// Pt(d_p) on [0, 1] per Yung, Calvert & Barbarika (EPA-600/2-77-172, Eq. 5-45 [finite throat] and
// Eq. 5-51 [infinite throat], with Eq. 5-46 to 5-49 and Eq. 5-8 drag; Environ. Sci. Technol.
// 12(4):456-459, 1978). Unlike CalvertPenetration (Eq. 3-29/3-30), Yung's mechanistic equation
// contains no empirical f parameter.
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
	meanFreePath float64,
) float64 {
	if dParticle <= 0 || throatLen <= 0 || muG <= 0 || rhoG <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoP <= 0 || lgRatio <= 0 || rhoL <= 0 {
		return 1.0
	}
	re0 := (rhoG * vThroat * dDroplet) / muG
	cd0 := VenturiDropletDragCoeff(re0)
	if cd0 <= 0 {
		return 1.0
	}
	udStar := 1.0
	if !math.IsInf(throatLen, 1) {
		udStar = VenturiDropletAccelFactor(throatLen, dDroplet, vThroat, rhoG, rhoL, muG)
	}
	if udStar <= 0 {
		return 1.0
	}
	cc := CunninghamSlip(dParticle, meanFreePath)
	kp0 := (cc * rhoP * dParticle * dParticle * vThroat) / (9.0 * muG * dDroplet)
	negLnPtOverB := YungCalvertNegLnPtOverB(kp0, udStar)
	if negLnPtOverB <= 0 {
		return 1.0
	}
	// EPA-600/2-77-172 Eq. 5-48: B = (L/G) * (rho_L / rho_G) / C_Do.
	bParam := (lgRatio * rhoL) / (rhoG * cd0)
	exponent := -bParam * negLnPtOverB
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
	dParticle, throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, meanFreePath float64,
) float64 {
	eff := 1.0 - YungCalvertFiniteThroatPenetration(dParticle, throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, meanFreePath)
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
	throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, meanFreePath float64,
) (float64, error) {
	if throatLen <= 0 || muG <= 0 || rhoG <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoP <= 0 || lgRatio <= 0 || rhoL <= 0 {
		return 0, fmt.Errorf("yung-calvert finite-throat parameters must all be > 0")
	}
	residual := func(dp float64) float64 {
		return YungCalvertFiniteThroatPenetration(dp, throatLen, muG, rhoG, dDroplet, vThroat, rhoP, lgRatio, rhoL, meanFreePath) - 0.5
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

// VenturiDropletAccelFactor computes the dimensionless exit droplet velocity u_d* = u_d(l_t) / v_t
// across a finite venturi throat length using Yung, Calvert & Barbarika (EPA-600/2-77-172, Eq. 5-46,
// 5-47 & Eq. 5-8 drag; Environ. Sci. Technol. 12(4):456-459, 1978):
//
//	Re_o = rho_G * v_t * d_d / mu_G
//	C_Do = 0.22 + (24 / Re_o) * (1 + 0.15 * Re_o^0.6)
//	x*   = 3 * L_t * C_Do * rho_G / (16 * d_d * rho_L)   (so x = 1 + x* in Eq. 5-47)
//	s    = 1 / (1 + x* + sqrt(x*^2 + 2*x*))
//	u_d* = 1 - s^2   (cancellation-free form of Eq. 5-46: 2*(1 - x^2 + sqrt(x^4 - x^2)))
//
// Clamped to (0, 1.0].
func VenturiDropletAccelFactor(throatLen, dDroplet, vThroat, rhoG, rhoL, muG float64) float64 {
	if throatLen <= 0 || dDroplet <= 0 || vThroat <= 0 || rhoG <= 0 || rhoL <= 0 || muG <= 0 {
		return 1.0
	}
	re0 := (rhoG * vThroat * dDroplet) / muG
	cd0 := VenturiDropletDragCoeff(re0)
	if cd0 <= 0 {
		return 1.0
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
	wallFilmFrac := input.EffectiveVenturiWallFilmFraction(throatDiam)
	coreLGRatio := lgRatio * math.Max(0.10, 1.0-wallFilmFrac)
	mfp := GasMeanFreePathM(quenchedGas)

	// Yung, Calvert & Barbarika (EPA-600/2-77-172 Eq. 5-45, Eq. 5-8 drag, no empirical f) evaluated on
	// active core droplet liquid ratio (L/G)_core = (1 - f_film)*(L/G) (Viswanathan et al. 1997; Pulley 1997;
	// Guerra et al. 2011) with dynamic moist-gas mean free path mfp (Jennings 1988; Rader 1990),
	// alongside the zero-wall-film Eq. 5-45 theoretical ceiling (Parker, Le & Calvert 1982; Rudnick et al. 1986).
	naclD50, err := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), coreLGRatio, rhoL, mfp)
	if err != nil {
		return model.VenturiResult{}, fmt.Errorf("NaCl finite-throat d50: %w", err)
	}
	ashD50, err := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), coreLGRatio, rhoL, mfp)
	if err != nil {
		return model.VenturiResult{}, fmt.Errorf("wood ash finite-throat d50: %w", err)
	}
	smokeD50, _ := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, coreLGRatio, rhoL, mfp)
	zeroFilmNaClD50, _ := YungCalvertFiniteThroatCutDiameter(throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), lgRatio, rhoL, mfp)

	// Fractional collection efficiency curve across 0.1 - 2.0 um physical diameter.
	diametersUm := []float64{
		0.10, 0.15, 0.20, 0.25, 0.30, 0.35, 0.40, 0.50,
		0.60, 0.70, 0.80, 0.90, 1.00, 1.20, 1.40, 1.60, 1.80, 2.00,
	}
	curve := make([]model.EfficiencyPoint, len(diametersUm))
	for i, dUm := range diametersUm {
		dM := float64(model.MicronsToMeters(dUm))
		ashEff := YungCalvertFiniteThroatEfficiency(dM, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), coreLGRatio, rhoL, mfp)
		naclEff := YungCalvertFiniteThroatEfficiency(dM, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), coreLGRatio, rhoL, mfp)
		smokeEff := YungCalvertFiniteThroatEfficiency(dM, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, coreLGRatio, rhoL, mfp)
		curve[i] = model.EfficiencyPoint{
			ParticleDiameter:        model.Meters(dM),
			ParticleDiameterMicrons: dUm,
			WoodAshEfficiency:       ashEff,
			NaClFumeEfficiency:      naclEff,
			WoodSmokeEfficiency:     smokeEff,
		}
	}

	// Configurable aerosol size distributions with primary literature defaults:
	//   - Submicron NaCl condensation/coagulation fume: d_g = 0.55 um, sigma_g = 1.8 (0.35 um uncoagulated
	//     nuclei to 0.85 um saturated-quench deliquesced fume; Christensen, Stenholm & Livbjerg 1998,
	//     Aerosol Sci. Technol. 29(5):421-444).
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
	// Invert MOUDI cascade-impactor aerodynamic diameters using standard ambient air MFP (66.4 nm)
	// so the intrinsic physical soot diameter does not vary with kiln site altitude.
	const ambientMOUDIMeanFreePathM = 66.4e-9
	smokePhysDgM := 0.30e-6
	if input.WoodSmokeAerodynamicMedianMicrons > 0 {
		smokePhysDgM = AerodynamicToPhysicalDiameter(
			float64(model.MicronsToMeters(input.WoodSmokeAerodynamicMedianMicrons)),
			WoodSmokeSootDensityKgM3, ambientMOUDIMeanFreePathM,
		)
	}
	kleemanLowPhysM := AerodynamicToPhysicalDiameter(0.25e-6, WoodSmokeSootDensityKgM3, ambientMOUDIMeanFreePathM)

	naclEffFn := func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), coreLGRatio, rhoL, mfp)
	}
	smokeEffFn := func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, coreLGRatio, rhoL, mfp)
	}

	// Bimodal wood-combustion coarse mineral fly-ash mode: d_g = 1.5 um, sigma_g = 2.0 conservatively
	// models the fine micron-scale mineral-oxide tail surviving Stage 1 quench settling (U.S. EPA AP-42
	// Sec. 1.6 Table 1.6-5, Sept. 2003; Nussbaumer 2003, Energy & Fuels 17(6):1510-1521; Tissari et al. 2008).
	overallAsh := logNormalOverallEfficiency(1.5e-6, 2.0, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), coreLGRatio, rhoL, mfp)
	})
	overallNaCl := logNormalOverallEfficiency(naclDgM, naclSigmaG, naclEffFn)
	// Deliquesced wet NaCl droplet (0.55 um dry crystal grown to 0.85 um by water uptake:
	// volume ratio (0.85/0.55)^3 = 3.69x -> ~73% water -> composite density ~1290 kg/m^3).
	volFracDry := math.Pow(0.55/0.85, 3.0)
	rhoWetNaCl := volFracDry*float64(model.NaClParticleDensity) + (1.0-volFracDry)*rhoL
	naclLow := logNormalOverallEfficiency(0.35e-6, naclSigmaG, naclEffFn) // uncoagulated dry condensation nuclei
	naclHigh := logNormalOverallEfficiency(0.85e-6, naclSigmaG, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, rhoWetNaCl, coreLGRatio, rhoL, mfp)
	}) // deliquesced wet salt-brine droplet bound
	overallWoodSmoke := logNormalOverallEfficiency(smokePhysDgM, smokeSigmaG, smokeEffFn)
	woodSmokeKleemanLow := logNormalOverallEfficiency(kleemanLowPhysM, smokeSigmaG, smokeEffFn)

	zeroFilmNaCl := logNormalOverallEfficiency(naclDgM, naclSigmaG, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.NaClParticleDensity), lgRatio, rhoL, mfp)
	})
	zeroFilmAsh := logNormalOverallEfficiency(1.5e-6, 2.0, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, float64(model.WoodAshParticleDensity), lgRatio, rhoL, mfp)
	})
	zeroFilmSmoke := logNormalOverallEfficiency(smokePhysDgM, smokeSigmaG, func(dp float64) float64 {
		return YungCalvertFiniteThroatEfficiency(dp, throatLen, muG, rhoG, dDropM, vThroat, WoodSmokeSootDensityKgM3, lgRatio, rhoL, mfp)
	})

	// Throat pressure drop: droplet momentum acceleration (u_d* * rho_L * v_t^2 * L/G) evaluated on
	// total L/G so blower static head remains conservative if 100% of injected liquid atomizes into the core,
	// plus project two-phase wetted diffuser allowance.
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
		WallFilmFraction:                     wallFilmFrac,
		CoreLGRatio:                          coreLGRatio,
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
		ZeroFilmCutDiameterD50Microns:        model.Meters(zeroFilmNaClD50).Microns(),
		ZeroFilmNaClEfficiency:               zeroFilmNaCl,
		ZeroFilmWoodAshEfficiency:            zeroFilmAsh,
		ZeroFilmWoodSmokeEfficiency:          zeroFilmSmoke,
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

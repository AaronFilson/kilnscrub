package model

import (
	"context"
	"fmt"
	"math"
	"time"
)

// Allowed FuelType, KilnConstruction, QuenchSprayMode, VenturiAtomizationMode,
// AbsorberHTUBasis, and FloodingCorrelation identifiers for DesignInput.
const (
	FuelWoodSalt      = "wood_salt"
	FuelWood          = "wood"
	FuelGasSalt       = "gas_salt"
	FuelGas           = "gas"
	FuelCoalSalt      = "coal_salt"
	FuelCoal          = "coal"
	FuelPeatSalt      = "peat_salt"
	FuelPeat          = "peat"
	FuelBiomassAgSalt = "biomass_ag_salt"
	FuelBiomassAg     = "biomass_ag"

	// KilnConstruction wall thermal-mass tiers (Ward Burner Systems Cone 10 BTU/hr/ft^3 guidance).
	KilnConstructionHardBrick    = "hard_brick"    // 9" dense firebrick / wood cross-draft: 5,400 W/ft^3 (~18,425 BTU/hr/ft^3)
	KilnConstructionSoftBrick    = "soft_brick"    // 9" insulating firebrick (IFB): 4,100 W/ft^3 (~13,990 BTU/hr/ft^3)
	KilnConstructionCeramicFiber = "ceramic_fiber" // 6" ceramic fiber module / blanket: 2,930 W/ft^3 (~10,000 BTU/hr/ft^3)

	RefHardBrickWattsPerCuFt    = 5400.0
	RefSoftBrickWattsPerCuFt    = 4100.0
	RefCeramicFiberWattsPerCuFt = 2930.0

	// Stage 1 Quench spray hardware architectures (D1).
	QuenchSprayPrimaryPlusTrim = "primary_plus_trim" // Unvalved >=60 PSI primary nozzle(s) + fail-OPEN 4-20 mA valved trim branch
	QuenchSprayFullyModulated  = "fully_modulated"   // Single spring-return fail-OPEN 4-20 mA valved header (MinOutput >= 0.65)
	QuenchSprayFixedOpenLoop   = "fixed_open_loop"   // Unvalved constant-pressure 2.0x header (electromechanical / off-grid)

	// Stage 2 Venturi liquid atomization modes (D5):
	//   - passive_throat_shear (default): 15 PSI clog-resistant radial-jet feed sheared aerodynamically
	//     in the throat per EPA-600/2-77-172 p. 64 Assumption (7) & Nukiyama-Tanasawa (1939) at hot T_sump.
	//   - twin_fluid_air: Twin-fluid air-atomizing nozzle (~80 um SMD at ALR ~0.08; Lorenzetto & Lefebvre 1977).
	//   - fine_hydraulic_fog: High-pressure (>=150-500 PSI) clean-water fine-mist reference (50 um SMD; clogs on recirculated brine).
	VenturiAtomizationFineHydraulicFog   = "fine_hydraulic_fog"
	VenturiAtomizationPassiveThroatShear = "passive_throat_shear"
	VenturiAtomizationTwinFluidAir       = "twin_fluid_air"

	// Stage 3 Packed-Bed mass-transfer & flooding correlation bases (D4, D9).
	AbsorberHTUOndaCentral       = "onda_central"         // Onda, Takeuchi & Okumoto (1968) central HTU_G at hot-sump T_sat (virgin iPP Zisman sigma_c=0.0305 N/m, Polymer Handbook 4th ed.)
	AbsorberHTUOndaPlus30        = "onda_plus30"          // Onda (1968) +30% upper uncertainty bound for small-column maldistribution
	AbsorberHTUBilletSchultes    = "billet_schultes_1999" // Billet & Schultes (1999) / Flagiello et al. (2021, Table 4) size-specific random-packing rate-based HTU_G
	AbsorberHTUEmpiricalCornell  = "empirical_cornell"    // Cornell, Knapp & Fair (1960, CEP 56(7):68-74) / Bolles & Fair (1982) gas-film HTU_G
	FloodingCorrelationLeva1992  = "leva_1992"            // Leva (Jan. 1992, CEP 88(1):65-72) via Seider, Seader, Lewin & Widagdo (3rd ed., Eq. 19.15-19.18) cubic flooding correlation
	FloodingCorrelationTurton    = "turton_leva"          // Backward-compatible alias for FloodingCorrelationLeva1992
	FloodingCorrelationEPAEq1_19 = "epa_eq_1_19"          // U.S. EPA Cost Manual (EPA/452/B-02-001) Sec. 5.2 Ch. 1 Eq. 1.19

	// LowWaterTripEvapMultiplier scales the continuous low-water-flow safety interlock above peak
	// adiabatic evaporation demand (<98.7% evaporation breaches 200 F CPVC limit).
	LowWaterTripEvapMultiplier = 1.15
)

// IsSolidDirtyFuel reports whether fuelType is a Phase 16 high-sulfur or heavy-tar/ash
// solid fuel (coal, peat/turf, or agricultural waste biomass such as PKS, olive pomace, or rice husks).
func IsSolidDirtyFuel(fuelType string) bool {
	switch fuelType {
	case FuelCoal, FuelCoalSalt, FuelPeat, FuelPeatSalt, FuelBiomassAg, FuelBiomassAgSalt:
		return true
	default:
		return false
	}
}

// DefaultFuelSulfurPct returns the representative as-fired sulfur mass percentage [% S]
// for a fuel type when FuelSulfurPct is left at 0 (auto).
func DefaultFuelSulfurPct(fuelType string) float64 {
	switch fuelType {
	case FuelCoal, FuelCoalSalt:
		return 2.0 // Representative Indian/bituminous kiln coal (Khurja, Bát Tràng, UK/EU: 1.5-3.0% S)
	case FuelPeat, FuelPeatSalt:
		return 0.8 // Representative air-dried peat / turf / Andean turba (0.4-1.4% S)
	case FuelBiomassAg, FuelBiomassAgSalt:
		return 0.25 // Palm kernel shells (PKS), olive pomace (jift), rice husks (0.15-0.35% S)
	default:
		return 0.0
	}
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// DesignInput specifies all kiln firing, aerodynamic, and scrubbing parameters
// for sizing a 4-stage studio kiln exhaust scrubber.
type DesignInput struct {
	KilnVolumeCuFt    float64 `json:"kiln_volume_cu_ft"`
	PeakExitTempF     float64 `json:"peak_exit_temp_f"`
	SaltRateLbsPerHr  float64 `json:"salt_rate_lbs_per_hr"`
	ExcessAirFraction float64 `json:"excess_air_fraction"`
	// FuelType selects combustion stoichiometry: "wood_salt" (default when empty),
	// "wood", "gas_salt", "gas", "coal_salt", "coal", "peat_salt", "peat",
	// "biomass_ag_salt", or "biomass_ag".
	FuelType string `json:"fuel_type"`
	// FuelSulfurPct overrides fuel sulfur content [% mass as-fired] for sulfur-bearing
	// fuels (coal, peat, biomass_ag). When 0, DefaultFuelSulfurPct(FuelType) is used.
	FuelSulfurPct float64 `json:"fuel_sulfur_pct,omitempty"`
	// VenturiThroatVelocity is the target throat gas velocity (typical studio range 50-90 m/s).
	VenturiThroatVelocity MetersPerSec `json:"venturi_throat_velocity_m_s"`
	VenturiLGRatio        float64      `json:"venturi_lg_ratio"`
	// VenturiDropletDiameter is the liquid spray Sauter mean droplet diameter in meters.
	// When 0, the venturi solver auto-calculates droplet diameter (e.g. Nukiyama-Tanasawa or 50 um default).
	VenturiDropletDiameter Meters `json:"venturi_droplet_diameter_m"`
	// TargetHClRemoval is the fractional HCl removal efficiency in (0, 1) (target >= 0.98).
	TargetHClRemoval float64 `json:"target_hcl_removal"`
	PackingDiameter  Meters  `json:"packing_diameter_m"`
	PackingVoidage   float64 `json:"packing_voidage"`
	PackingName      string  `json:"packing_name"`
	// PackingFactor is the packing factor Fp in 1/m (e.g. 170 1/m for 1" PP Pall rings); must be > 0.
	PackingFactor float64 `json:"packing_factor_1_m"`
	// TargetKilnDraftInWC is the signed kiln draft setpoint in inWC (negative = suction relative
	// to ambient, e.g. -0.05 inWC; valid range [-2.0, 0]).
	TargetKilnDraftInWC float64 `json:"target_kiln_draft_in_wc"`
	AmbientTempK        Kelvin  `json:"ambient_temp_k"`
	AmbientPressurePa   Pascal  `json:"ambient_pressure_pa"`
	SprayWaterTempK     Kelvin  `json:"spray_water_temp_k"`
	SumpPHTarget        float64 `json:"sump_ph_target"`
	DuctLength          Meters  `json:"duct_length_m"`
	// DuctDiameter is the flue duct diameter in meters; when 0, it is auto-sized from flue velocity.
	DuctDiameter Meters `json:"duct_diameter_m"`
	// FiringDurationHours is the total firing duration in hours (optional; when > 0 and faster than
	// nominal studio ramp rates, computeInletFlueGas scales peak thermal fuel burn rate for fast-fire kilns).
	FiringDurationHours float64 `json:"firing_duration_hours,omitempty"`

	// KilnConstruction selects wall thermal-mass firing rate ("hard_brick" default, "soft_brick", "ceramic_fiber").
	KilnConstruction string `json:"kiln_construction,omitempty"`
	// CustomHeatLoadWattsPerCuFt optionally overrides the construction firing-rate constant [W/ft^3] when > 0.
	CustomHeatLoadWattsPerCuFt float64 `json:"custom_heat_load_w_cu_ft,omitempty"`

	// QuenchSprayMode selects Stage 1 spray hardware ("primary_plus_trim" default, "fully_modulated", "fixed_open_loop").
	QuenchSprayMode string `json:"quench_spray_mode,omitempty"`

	// VenturiAtomizationMode selects Stage 2 spray atomization ("passive_throat_shear" default, "twin_fluid_air", "fine_hydraulic_fog").
	VenturiAtomizationMode string `json:"venturi_atomization_mode,omitempty"`
	// VenturiWallFilmFraction specifies the fraction of injected Stage 2 liquid flowing on the throat wall
	// as an inactive annular film (default 0.22 for radial jets near optimal penetration l_max/D_t in [0.25, 0.40]
	// per Guerra et al. 2011; Viswanathan, Gnyp & St. Pierre 1985, 1997; Azzopardi et al. 1991, Trans IChemE 69(B4):237-245).
	// Set VenturiZeroWallFilm = true to evaluate the unattenuated zero-wall-film Yung-Calvert Eq. 5-45 ceiling.
	VenturiWallFilmFraction float64 `json:"venturi_wall_film_fraction,omitempty"`
	VenturiZeroWallFilm     bool    `json:"venturi_zero_wall_film,omitempty"`
	// Optional submicron aerosol distribution parameters (0 uses documented defaults).
	NaClDryMedianMicrons              float64 `json:"nacl_dry_median_um,omitempty"`
	NaClGeometricStdDev               float64 `json:"nacl_geometric_std_dev,omitempty"`
	WoodSmokeAerodynamicMedianMicrons float64 `json:"wood_smoke_aerodynamic_median_um,omitempty"`
	WoodSmokeGeometricStdDev          float64 `json:"wood_smoke_geometric_std_dev,omitempty"`

	// Stage 3 absorber & flooding correlation selectors (D4).
	AbsorberHTUBasis              string  `json:"absorber_htu_basis,omitempty"`
	FloodingCorrelation           string  `json:"flooding_correlation,omitempty"`
	CreditUpstreamHClPreScrub     bool    `json:"credit_upstream_hcl_prescrub,omitempty"`
	PackingSpecificArea           float64 `json:"packing_specific_area_m2_m3,omitempty"`
	PackingCriticalSurfaceTension float64 `json:"packing_critical_surface_tension_n_m,omitempty"`

	// NaCl chlorine partitioning fractions (defaulting to 90% NaCl fume / 10% HCl gas for seasoned studio kilns:
	// NIST-JANAF 1998 equilibria; Wang, Glarborg et al. 2018, Energy & Fuels 32:3566 & Chen et al. 2017 product-layer
	// diffusion kinetics over ~1.5 s chamber residence time; Dungworth & Cromwell 2006 SEM-EDS glaze mass balance).
	SaltToHClFraction     float64 `json:"salt_to_hcl_fraction,omitempty"`
	SaltToFumeFraction    float64 `json:"salt_to_fume_fraction,omitempty"`
	SaltRetainedFraction  float64 `json:"salt_retained_fraction,omitempty"`
	TotalSaltLbs          float64 `json:"total_salt_lbs,omitempty"`
	SaltingWindowHours    float64 `json:"salting_window_hours,omitempty"`
	SaltingStartCone      string  `json:"salting_start_cone,omitempty"`
	SaltChargeMassLbs     float64 `json:"salt_charge_mass_lbs,omitempty"`
	SaltChargeIntervalMin float64 `json:"salt_charge_interval_min,omitempty"`
}

// Seasoned vs. unseasoned studio salt-kiln chlorine partition bounds:
//   - Seasoned kiln default (90% condensable submicron NaCl fume / 10% HCl gas) & high-fume bound (96% / 4%):
//     grounded on NIST-JANAF (Chase 1998) homogeneous hydrolysis (4.6%-6.5% at 1500-1600 K) + heterogeneous
//     Na2Si2O5(l) equilibria throttled by ~1.5 s residence-time molten product-layer diffusion (Wang, Glarborg
//     et al. 2018, Energy & Fuels 32:3566; Chen et al. 2017) and SEM-EDS stoneware glaze mass balance
//     (20-100 um, 6.5-11 wt% Na2O, <0.2 wt% Cl => ~3%-13% HCl; Dungworth & Cromwell 2006).
//   - Unseasoned new-firebrick first-firing bound (75% NaCl fume / 25% HCl gas): fresh porous aluminosilicate
//     firebrick walls and shelves absorb additional Na2O during initial seasoning firings.
const (
	DefaultSaltToHClFraction          = 0.10
	DefaultSaltToFumeFraction         = 0.90
	HighFumeSaltToHClFraction         = 0.04
	HighFumeSaltToFumeFraction        = 0.96
	UnseasonedBrickSaltToHClFraction  = 0.25
	UnseasonedBrickSaltToFumeFraction = 0.75
	DefaultSaltingWindowHours         = 3.0
)

// DefaultVenturiDropletMicrons is the clean-water high-pressure (>=150-500 PSI, <0.5 mm pin-orifice)
// reference droplet SMD [um] used only when VenturiAtomizationFineHydraulicFog is explicitly selected
// (Lefebvre 1989, Atomization and Sprays, Ch. 6; Jasuja 1979). Default Stage 2 sizing uses
// VenturiAtomizationPassiveThroatShear (VenturiDropletDiameter = 0 -> Nukiyama-Tanasawa 1939 aerodynamic
// gas-shear breakup per Yung, Calvert & Barbarika, EPA-600/2-77-172, p. 64, Assumption 7).
const DefaultVenturiDropletMicrons = 50.0

// DefaultVenturiWallFilmFraction is the baseline annular wall-film liquid fraction (0.22) for circular
// venturi throats with radial jets sized near optimal penetration l_max/D_t in [0.25, 0.40] (Guerra et al. 2011,
// J. Braz. Soc. Mech. Sci. Eng. 33:233-236; Viswanathan, Gnyp & St. Pierre 1985, 1997; Azzopardi et al. 1991,
// Trans IChemE 69(B4):237-245; Pulley 1997). Accounting for Davies (1945) Cunningham slip variation across
// Kn ~ 0.7-0.9 (K_po ~ d_p^1.43), f_film = 0.22 shifts d_50 by +20% relative to zero-film Eq. 5-45 theory,
// matching Parker, Le & Calvert (1982, EPA-600/9-82-005c, p. 54) and Rudnick et al. (1986, ES&T 20:237).
const DefaultVenturiWallFilmFraction = 0.22

// DefaultSaltKilnInput returns the reference 24 cu.ft. wood/salt kiln
// operating at 2400 F peak exit temperature and 2 lbs NaCl/hr salt introduction.
func DefaultSaltKilnInput() DesignInput {
	return DesignInput{
		KilnVolumeCuFt:    24.0,
		PeakExitTempF:     2400.0,
		SaltRateLbsPerHr:  2.0,
		ExcessAirFraction: 0.30,
		FuelType:          FuelWoodSalt,
		// 78 m/s throat velocity sits within the submicron-fume Venturi design band (60-120 m/s, 15-25 inWC;
		// U.S. EPA Air Pollution Control Cost Manual, 6th ed., EPA/452/B-02-001, Sec. 6 Ch. 2 Table 2.1;
		// Calvert, Goldshmid, Leith & Mehta 1972, Scrubber Handbook, EPA-R2-72-118a), delivering ~77-80%
		// submicron NaCl capture under clog-resistant passive Nukiyama-Tanasawa (1939) gas-shear atomization.
		VenturiThroatVelocity:  78.0,
		VenturiLGRatio:         0.0012,
		VenturiDropletDiameter: 0, // 0 selects Nukiyama-Tanasawa (1939) passive aerodynamic throat shear (EPA-600/2-77-172 p. 64 Assumption 7)
		TargetHClRemoval:       0.99,
		PackingDiameter:        InchesToMeters(1.0),
		PackingVoidage:         0.90,
		PackingName:            `1" PP Pall Rings`,
		PackingFactor:          170.0,
		TargetKilnDraftInWC:    -0.05,
		AmbientTempK:           CelsiusToKelvin(20.0),
		AmbientPressurePa:      StandardPressurePa,
		SprayWaterTempK:        CelsiusToKelvin(20.0),
		SumpPHTarget:           8.0,
		DuctLength:             3.0,
		DuctDiameter:           0.0, // Auto-sized when zero.
	}
}

// Validate checks that DesignInput parameters are finite and physically meaningful.
func (d DesignInput) Validate() error {
	if !isFinite(d.KilnVolumeCuFt) || d.KilnVolumeCuFt <= 0 {
		return fmt.Errorf("kiln_volume_cu_ft must be finite and > 0, got %v", d.KilnVolumeCuFt)
	}
	if !isFinite(float64(d.AmbientTempK)) || d.AmbientTempK <= 200.0 || d.AmbientTempK >= 400.0 {
		return fmt.Errorf("ambient_temp_k must be finite and in (200, 400), got %v", d.AmbientTempK)
	}
	if !isFinite(d.PeakExitTempF) {
		return fmt.Errorf("peak_exit_temp_f must be finite, got %v", d.PeakExitTempF)
	}
	peakK := FahrenheitToKelvin(d.PeakExitTempF)
	if peakK <= d.AmbientTempK || peakK > 2500.0 {
		return fmt.Errorf("peak_exit_temp_f (%v F / %.2f K) must be above ambient (%.2f K) and <= 2500 K", d.PeakExitTempF, peakK, d.AmbientTempK)
	}
	if !isFinite(d.SaltRateLbsPerHr) || d.SaltRateLbsPerHr < 0 {
		return fmt.Errorf("salt_rate_lbs_per_hr must be finite and >= 0, got %v", d.SaltRateLbsPerHr)
	}
	if !isFinite(d.ExcessAirFraction) || d.ExcessAirFraction < 0 || d.ExcessAirFraction > 5.0 {
		return fmt.Errorf("excess_air_fraction must be finite and in [0, 5.0], got %v", d.ExcessAirFraction)
	}
	switch d.FuelType {
	case "", FuelWoodSalt, FuelWood, FuelGasSalt, FuelGas,
		FuelCoalSalt, FuelCoal, FuelPeatSalt, FuelPeat, FuelBiomassAgSalt, FuelBiomassAg:
	default:
		return fmt.Errorf("fuel_type must be one of %q, %q, %q, %q, %q, %q, %q, %q, %q, %q (or empty), got %q",
			FuelWoodSalt, FuelWood, FuelGasSalt, FuelGas,
			FuelCoalSalt, FuelCoal, FuelPeatSalt, FuelPeat, FuelBiomassAgSalt, FuelBiomassAg, d.FuelType)
	}
	if !isFinite(d.FuelSulfurPct) || d.FuelSulfurPct < 0 || d.FuelSulfurPct > 8.0 {
		return fmt.Errorf("fuel_sulfur_pct must be finite and in [0, 8.0], got %v", d.FuelSulfurPct)
	}
	if !isFinite(float64(d.VenturiThroatVelocity)) || d.VenturiThroatVelocity <= 0 || d.VenturiThroatVelocity > 200.0 {
		return fmt.Errorf("venturi_throat_velocity_m_s must be finite and in (0, 200], got %v", d.VenturiThroatVelocity)
	}
	if !isFinite(d.VenturiLGRatio) || d.VenturiLGRatio <= 0 || d.VenturiLGRatio > 0.05 {
		return fmt.Errorf("venturi_lg_ratio must be finite and in (0, 0.05], got %v", d.VenturiLGRatio)
	}
	if !isFinite(float64(d.VenturiDropletDiameter)) || d.VenturiDropletDiameter < 0 {
		return fmt.Errorf("venturi_droplet_diameter_m must be finite and >= 0, got %v", d.VenturiDropletDiameter)
	}
	if !isFinite(d.TargetHClRemoval) || d.TargetHClRemoval <= 0 || d.TargetHClRemoval >= 1.0 {
		return fmt.Errorf("target_hcl_removal must be finite and in (0, 1), got %v", d.TargetHClRemoval)
	}
	if !isFinite(float64(d.PackingDiameter)) || d.PackingDiameter <= 0 {
		return fmt.Errorf("packing_diameter_m must be finite and > 0, got %v", d.PackingDiameter)
	}
	if !isFinite(d.PackingVoidage) || d.PackingVoidage <= 0 || d.PackingVoidage >= 1.0 {
		return fmt.Errorf("packing_voidage must be finite and in (0, 1), got %v", d.PackingVoidage)
	}
	if !isFinite(d.PackingFactor) || d.PackingFactor <= 0 {
		return fmt.Errorf("packing_factor_1_m must be finite and > 0, got %v", d.PackingFactor)
	}
	if !isFinite(d.TargetKilnDraftInWC) || d.TargetKilnDraftInWC > 0 || d.TargetKilnDraftInWC < -2.0 {
		return fmt.Errorf("target_kiln_draft_in_wc must be finite and in [-2.0, 0] (negative = suction draft), got %v", d.TargetKilnDraftInWC)
	}
	if !isFinite(float64(d.AmbientPressurePa)) || d.AmbientPressurePa <= 50000.0 || d.AmbientPressurePa >= 150000.0 {
		return fmt.Errorf("ambient_pressure_pa must be finite and in (50000, 150000), got %v", d.AmbientPressurePa)
	}
	if !isFinite(float64(d.SprayWaterTempK)) || d.SprayWaterTempK <= 273.15 || d.SprayWaterTempK >= 373.15 {
		return fmt.Errorf("spray_water_temp_k must be finite and in (273.15, 373.15), got %v", d.SprayWaterTempK)
	}
	if !isFinite(d.SumpPHTarget) || d.SumpPHTarget < 6.0 || d.SumpPHTarget > 11.0 {
		return fmt.Errorf("sump_ph_target must be finite and in [6.0, 11.0], got %v", d.SumpPHTarget)
	}
	if !isFinite(float64(d.DuctLength)) || d.DuctLength < 0 || !isFinite(float64(d.DuctDiameter)) || d.DuctDiameter < 0 {
		return fmt.Errorf("duct dimensions must be finite and non-negative")
	}
	if !isFinite(d.FiringDurationHours) || d.FiringDurationHours < 0 || d.FiringDurationHours > 168.0 {
		return fmt.Errorf("firing_duration_hours must be finite and in [0, 168], got %v", d.FiringDurationHours)
	}
	switch d.KilnConstruction {
	case "", KilnConstructionHardBrick, KilnConstructionSoftBrick, KilnConstructionCeramicFiber:
	default:
		return fmt.Errorf("kiln_construction must be %q, %q, %q, or empty, got %q",
			KilnConstructionHardBrick, KilnConstructionSoftBrick, KilnConstructionCeramicFiber, d.KilnConstruction)
	}
	if !isFinite(d.CustomHeatLoadWattsPerCuFt) || d.CustomHeatLoadWattsPerCuFt < 0 || d.CustomHeatLoadWattsPerCuFt > 25000.0 {
		return fmt.Errorf("custom_heat_load_w_cu_ft must be finite and in [0, 25000], got %v", d.CustomHeatLoadWattsPerCuFt)
	}
	switch d.QuenchSprayMode {
	case "", QuenchSprayPrimaryPlusTrim, QuenchSprayFullyModulated, QuenchSprayFixedOpenLoop:
	default:
		return fmt.Errorf("quench_spray_mode must be %q, %q, %q, or empty, got %q",
			QuenchSprayPrimaryPlusTrim, QuenchSprayFullyModulated, QuenchSprayFixedOpenLoop, d.QuenchSprayMode)
	}
	switch d.VenturiAtomizationMode {
	case "", VenturiAtomizationFineHydraulicFog, VenturiAtomizationPassiveThroatShear, VenturiAtomizationTwinFluidAir:
	default:
		return fmt.Errorf("venturi_atomization_mode must be %q, %q, %q, or empty, got %q",
			VenturiAtomizationFineHydraulicFog, VenturiAtomizationPassiveThroatShear, VenturiAtomizationTwinFluidAir, d.VenturiAtomizationMode)
	}
	if !isFinite(d.VenturiWallFilmFraction) || d.VenturiWallFilmFraction < 0 || d.VenturiWallFilmFraction > 0.75 {
		return fmt.Errorf("venturi_wall_film_fraction must be finite and in [0, 0.75], got %v", d.VenturiWallFilmFraction)
	}
	if !isFinite(d.NaClDryMedianMicrons) || d.NaClDryMedianMicrons < 0 || d.NaClDryMedianMicrons > 20.0 {
		return fmt.Errorf("nacl_dry_median_um must be finite and in [0, 20], got %v", d.NaClDryMedianMicrons)
	}
	if !isFinite(d.NaClGeometricStdDev) || (d.NaClGeometricStdDev != 0 && (d.NaClGeometricStdDev < 1.0 || d.NaClGeometricStdDev > 4.0)) {
		return fmt.Errorf("nacl_geometric_std_dev must be 0 or in [1.0, 4.0], got %v", d.NaClGeometricStdDev)
	}
	if !isFinite(d.WoodSmokeAerodynamicMedianMicrons) || d.WoodSmokeAerodynamicMedianMicrons < 0 || d.WoodSmokeAerodynamicMedianMicrons > 20.0 {
		return fmt.Errorf("wood_smoke_aerodynamic_median_um must be finite and in [0, 20], got %v", d.WoodSmokeAerodynamicMedianMicrons)
	}
	if !isFinite(d.WoodSmokeGeometricStdDev) || (d.WoodSmokeGeometricStdDev != 0 && (d.WoodSmokeGeometricStdDev < 1.0 || d.WoodSmokeGeometricStdDev > 4.0)) {
		return fmt.Errorf("wood_smoke_geometric_std_dev must be 0 or in [1.0, 4.0], got %v", d.WoodSmokeGeometricStdDev)
	}
	switch d.AbsorberHTUBasis {
	case "", AbsorberHTUOndaCentral, AbsorberHTUOndaPlus30, AbsorberHTUBilletSchultes, AbsorberHTUEmpiricalCornell:
	default:
		return fmt.Errorf("absorber_htu_basis must be %q, %q, %q, %q, or empty, got %q",
			AbsorberHTUOndaCentral, AbsorberHTUOndaPlus30, AbsorberHTUBilletSchultes, AbsorberHTUEmpiricalCornell, d.AbsorberHTUBasis)
	}
	switch d.FloodingCorrelation {
	case "", FloodingCorrelationLeva1992, FloodingCorrelationTurton, FloodingCorrelationEPAEq1_19:
	default:
		return fmt.Errorf("flooding_correlation must be %q, %q, %q, or empty, got %q",
			FloodingCorrelationLeva1992, FloodingCorrelationTurton, FloodingCorrelationEPAEq1_19, d.FloodingCorrelation)
	}
	if !isFinite(d.PackingSpecificArea) || d.PackingSpecificArea < 0 || d.PackingSpecificArea > 2000.0 {
		return fmt.Errorf("packing_specific_area_m2_m3 must be finite and in [0, 2000], got %v", d.PackingSpecificArea)
	}
	if !isFinite(d.PackingCriticalSurfaceTension) || d.PackingCriticalSurfaceTension < 0 || d.PackingCriticalSurfaceTension > 0.5 {
		return fmt.Errorf("packing_critical_surface_tension_n_m must be finite and in [0, 0.5], got %v", d.PackingCriticalSurfaceTension)
	}
	if !isFinite(d.SaltToHClFraction) || !isFinite(d.SaltToFumeFraction) || !isFinite(d.SaltRetainedFraction) ||
		d.SaltToHClFraction < 0 || d.SaltToFumeFraction < 0 || d.SaltRetainedFraction < 0 ||
		d.SaltToHClFraction > 1.0 || d.SaltToFumeFraction > 1.0 || d.SaltRetainedFraction > 1.0 {
		return fmt.Errorf("salt partition fractions must be finite and in [0, 1]")
	}
	if d.SaltToHClFraction > 0 && d.SaltToFumeFraction > 0 {
		splitSum := d.SaltToHClFraction + d.SaltToFumeFraction + d.SaltRetainedFraction
		if math.Abs(splitSum-1.0) > 1e-4 {
			return fmt.Errorf("salt partition fractions (hcl=%.4f + fume=%.4f + retained=%.4f = %.4f) must sum to 1.0 when both hcl and fume fractions are specified",
				d.SaltToHClFraction, d.SaltToFumeFraction, d.SaltRetainedFraction, splitSum)
		}
	} else if d.SaltToHClFraction+d.SaltToFumeFraction+d.SaltRetainedFraction > 1.0+1e-4 {
		return fmt.Errorf("salt partition fractions (hcl=%.4f + fume=%.4f + retained=%.4f) cannot exceed 1.0",
			d.SaltToHClFraction, d.SaltToFumeFraction, d.SaltRetainedFraction)
	}
	if !isFinite(d.TotalSaltLbs) || d.TotalSaltLbs < 0 {
		return fmt.Errorf("total_salt_lbs must be finite and >= 0, got %v", d.TotalSaltLbs)
	}
	if !isFinite(d.SaltingWindowHours) || d.SaltingWindowHours < 0 || d.SaltingWindowHours > 48.0 {
		return fmt.Errorf("salting_window_hours must be finite and in [0, 48], got %v", d.SaltingWindowHours)
	}
	if len(d.SaltingStartCone) > 48 {
		return fmt.Errorf("salting_start_cone must be <= 48 chars")
	}
	if d.TotalSaltLbs > 0 && d.SaltingWindowHours <= 0 && d.SaltRateLbsPerHr <= 0 && (d.SaltChargeMassLbs <= 0 || d.SaltChargeIntervalMin <= 0) {
		return fmt.Errorf("salting_window_hours (or salt_rate_lbs_per_hr) must be > 0 when total_salt_lbs is specified")
	}
	if d.TotalSaltLbs > 0 && d.SaltingWindowHours > 0 && d.SaltRateLbsPerHr > 0 {
		derivedFromWindow := d.TotalSaltLbs / d.SaltingWindowHours
		if math.Abs(derivedFromWindow-d.SaltRateLbsPerHr)/math.Max(derivedFromWindow, 1e-6) > 0.02 {
			return fmt.Errorf("salt_rate_lbs_per_hr (%.3f) disagrees with total_salt_lbs/salting_window_hours (%.3f lbs over %.2f hr = %.3f lbs/hr)",
				d.SaltRateLbsPerHr, d.TotalSaltLbs, d.SaltingWindowHours, derivedFromWindow)
		}
	}
	if !isFinite(d.SaltChargeMassLbs) || d.SaltChargeMassLbs < 0 || !isFinite(d.SaltChargeIntervalMin) || d.SaltChargeIntervalMin < 0 {
		return fmt.Errorf("salt_charge_mass_lbs and salt_charge_interval_min must be finite and >= 0")
	}
	if (d.SaltChargeMassLbs > 0 && d.SaltChargeIntervalMin <= 0) || (d.SaltChargeIntervalMin > 0 && d.SaltChargeMassLbs <= 0) {
		return fmt.Errorf("salt_charge_mass_lbs (%v) and salt_charge_interval_min (%v) must both be > 0 when batch charge schedule is specified",
			d.SaltChargeMassLbs, d.SaltChargeIntervalMin)
	}
	if d.SaltChargeMassLbs > 0 && d.SaltChargeIntervalMin > 0 {
		derivedRate := d.SaltChargeMassLbs * (60.0 / d.SaltChargeIntervalMin)
		refRate := d.SaltRateLbsPerHr
		if refRate <= 0 && d.TotalSaltLbs > 0 && d.SaltingWindowHours > 0 {
			refRate = d.TotalSaltLbs / d.SaltingWindowHours
		}
		if refRate > 0 && math.Abs(derivedRate-refRate)/math.Max(derivedRate, 1e-6) > 0.02 {
			return fmt.Errorf("salt_rate_lbs_per_hr (%.3f) disagrees with salt_charge_mass_lbs/salt_charge_interval_min (%.3f lbs every %.1f min = %.3f lbs/hr)",
				refRate, d.SaltChargeMassLbs, d.SaltChargeIntervalMin, derivedRate)
		}
	}
	return nil
}

// EffectiveVenturiWallFilmFraction returns the annular wall-film liquid fraction f_film in [0, 0.75]
// for Stage 2 venturi particle-impaction sizing:
//   - 0 when VenturiZeroWallFilm is set;
//   - explicit VenturiWallFilmFraction when > 0;
//   - otherwise derived from turbulent droplet deposition 1 - (1 - F_0)*exp(-4*(k_D/V_g)*(L_t/D_t))
//     (McCoy & Hanratty 1977, Int. J. Multiphase Flow 3:319-331; Hay, Liu & Hanratty 1996, IJMF 22(5):829-848)
//     for throat length L_t = max(0.08 m, 1.5*D_t). For D_t >= 5.33 cm (constant aspect ratio L_t/D_t = 1.5),
//     this equals DefaultVenturiWallFilmFraction (0.22); smaller throats hitting the 8 cm minimum length have
//     longer dimensionless residence L_t/D_t > 1.5 and correspondingly higher axial droplet deposition.
func (d DesignInput) EffectiveVenturiWallFilmFraction(throatDiamM float64) float64 {
	if d.VenturiZeroWallFilm {
		return 0.0
	}
	if isFinite(d.VenturiWallFilmFraction) && d.VenturiWallFilmFraction > 0 {
		return math.Min(0.75, d.VenturiWallFilmFraction)
	}
	if !isFinite(throatDiamM) || throatDiamM <= 0 {
		return DefaultVenturiWallFilmFraction
	}
	// Reference aspect ratio L_t/D_t = 1.5 yields F = DefaultVenturiWallFilmFraction (0.22),
	// decomposed into initial radial-jet wall impingement F_0 = 0.14 (optimal penetration l_max/D_t in [0.25, 0.40],
	// Guerra et al. 2011) plus axial turbulent deposition 4*(k_D/V_g) = 0.065 per L_t/D_t (McCoy & Hanratty 1977:
	// k_D/u* ~ 0.15, u*/V_g ~ 0.043 => 4*k_D/V_g ~ 0.026-0.065).
	const (
		f0JetImpinge   = 0.14
		kDepPerOverD   = 0.06506 // calibrated so 1 - (1 - 0.14)*exp(-0.06506 * 1.5) == 0.2200 at L_t/D_t = 1.5
		minThroatLenM  = 0.08
		stdAspectRatio = 1.5
	)
	aspect := stdAspectRatio
	if throatDiamM > 0 && minThroatLenM/throatDiamM > stdAspectRatio {
		aspect = minThroatLenM / throatDiamM
	}
	f := 1.0 - (1.0-f0JetImpinge)*math.Exp(-kDepPerOverD*aspect)
	return math.Min(0.75, math.Max(0.0, f))
}

// EffectiveHeatLoadWattsPerCuFt returns the nominal reference peak thermal heat load [W/ft^3]
// at 2400 F based on CustomHeatLoadWattsPerCuFt or KilnConstruction (Ward Burner Systems Cone 10 ranges).
func (d DesignInput) EffectiveHeatLoadWattsPerCuFt() float64 {
	if isFinite(d.CustomHeatLoadWattsPerCuFt) && d.CustomHeatLoadWattsPerCuFt > 0 {
		return d.CustomHeatLoadWattsPerCuFt
	}
	switch d.KilnConstruction {
	case KilnConstructionSoftBrick:
		return RefSoftBrickWattsPerCuFt
	case KilnConstructionCeramicFiber:
		return RefCeramicFiberWattsPerCuFt
	default:
		return RefHardBrickWattsPerCuFt
	}
}

// EffectiveSaltRateLbsPerHr returns the time-averaged NaCl charging rate [lbs/hr] across the
// salting window, deriving it from TotalSaltLbs/SaltingWindowHours or SaltChargeMassLbs/SaltChargeIntervalMin
// when SaltRateLbsPerHr == 0.
func (d DesignInput) EffectiveSaltRateLbsPerHr() float64 {
	if d.SaltRateLbsPerHr > 0 {
		return d.SaltRateLbsPerHr
	}
	if d.TotalSaltLbs > 0 && d.SaltingWindowHours > 0 {
		return d.TotalSaltLbs / d.SaltingWindowHours
	}
	if d.SaltChargeMassLbs > 0 && d.SaltChargeIntervalMin > 0 {
		return d.SaltChargeMassLbs * (60.0 / d.SaltChargeIntervalMin)
	}
	return 0
}

// EffectiveSaltingWindowHours returns the active salting window duration [hours], deriving it
// from TotalSaltLbs / EffectiveSaltRateLbsPerHr() when SaltingWindowHours == 0, or falling back to defaultHours.
func (d DesignInput) EffectiveSaltingWindowHours(defaultHours float64) float64 {
	if d.SaltingWindowHours > 0 {
		return d.SaltingWindowHours
	}
	rate := d.EffectiveSaltRateLbsPerHr()
	if d.TotalSaltLbs > 0 && rate > 0 {
		return d.TotalSaltLbs / rate
	}
	if defaultHours > 0 {
		return defaultHours
	}
	return DefaultSaltingWindowHours
}

// EffectiveTotalSaltLbs returns the total NaCl mass [lbs] charged over the salting window.
func (d DesignInput) EffectiveTotalSaltLbs(defaultWindowHours float64) float64 {
	if d.TotalSaltLbs > 0 {
		return d.TotalSaltLbs
	}
	rate := d.EffectiveSaltRateLbsPerHr()
	if rate <= 0 {
		return 0
	}
	return rate * d.EffectiveSaltingWindowHours(defaultWindowHours)
}

// EffectiveChlorineSplit returns normalized fractions (fHCl, fFume, fRetained) summing to 1.0.
// When no custom split is specified, it defaults to (0.10, 0.90, 0.00) (90% NaCl fume / 10% HCl gas, D13).
// When only SaltToHClFraction (plus optional SaltRetainedFraction) is set, SaltToFumeFraction is auto-derived
// as 1 - fHCl - fRetained (and symmetrically when only SaltToFumeFraction is set).
func (d DesignInput) EffectiveChlorineSplit() (fHCl, fFume, fRetained float64) {
	hcl := math.Max(0, d.SaltToHClFraction)
	fume := math.Max(0, d.SaltToFumeFraction)
	ret := math.Min(1.0, math.Max(0, d.SaltRetainedFraction))
	if hcl <= 0 && fume <= 0 {
		rem := math.Max(0, 1.0-ret)
		return DefaultSaltToHClFraction * rem, DefaultSaltToFumeFraction * rem, ret
	}
	if hcl > 0 && fume <= 0 {
		fume = math.Max(0, 1.0-hcl-ret)
	} else if fume > 0 && hcl <= 0 {
		hcl = math.Max(0, 1.0-fume-ret)
	}
	sum := hcl + fume + ret
	if sum <= 0 {
		return DefaultSaltToHClFraction, DefaultSaltToFumeFraction, 0.0
	}
	return hcl / sum, fume / sum, ret / sum
}

// GasComposition holds flue gas species mole fractions and thermophysical state.
type GasComposition struct {
	N2                 float64           `json:"n2"`
	CO2                float64           `json:"co2"`
	H2O                float64           `json:"h2o"`
	O2                 float64           `json:"o2"`
	HCl                float64           `json:"hcl"`
	SO2                float64           `json:"so2,omitempty"`
	MolarFlowMolPerSec float64           `json:"molar_flow_mol_s"`
	MassFlow           KgPerSec          `json:"mass_flow_kg_s"`
	VolumetricFlow     CubicMetersPerSec `json:"volumetric_flow_m3_s"`
	VolumetricFlowACFM float64           `json:"volumetric_flow_acfm"`
	MolecularWeight    float64           `json:"molecular_weight_kg_mol"`
	Temperature        Kelvin            `json:"temperature_k"`
	Pressure           Pascal            `json:"pressure_pa"`
	Density            KgPerCubicMeter   `json:"density_kg_m3"`
	Viscosity          PaSec             `json:"viscosity_pa_s"`
	CpJPerMolK         float64           `json:"cp_j_mol_k"`
	EnthalpyJPerMol    float64           `json:"enthalpy_j_mol"`
}

// SumMoleFractions returns the sum of all tracked species mole fractions.
func (g GasComposition) SumMoleFractions() float64 {
	return g.N2 + g.CO2 + g.H2O + g.O2 + g.HCl + g.SO2
}

// QuenchSpraySpec defines the physical Stage 1 spray header hardware, control valve characteristic,
// turndown floor, and both continuous digital and discrete COTS mechanical low-flow interlock setpoints.
type QuenchSpraySpec struct {
	SprayMode                   string  `json:"spray_mode"`
	HeaderCapacityGPM           float64 `json:"header_capacity_gpm"`
	PrimaryUnvalvedGPM          float64 `json:"primary_unvalved_gpm"`
	TrimMaxGPM                  float64 `json:"trim_max_gpm"`
	PrimaryNozzleCount          int     `json:"primary_nozzle_count"`
	TrimNozzleCount             int     `json:"trim_nozzle_count"`
	RecommendedMinOutput        float64 `json:"recommended_min_output"`
	FloorSprayGPM               float64 `json:"floor_spray_gpm"`
	SteadySprayGPM              float64 `json:"steady_spray_gpm"`
	SoftwareTripGPM             float64 `json:"software_trip_gpm"`
	CatalogSwitchFits           bool    `json:"catalog_switch_fits"`
	HardwareSwitchModel         string  `json:"hardware_switch_model"`
	HardwareSwitchPortSize      string  `json:"hardware_switch_port_size,omitempty"`
	HardwareSwitchMaxTempF      float64 `json:"hardware_switch_max_temp_f,omitempty"`
	HardwareSwitchSettingGPM    float64 `json:"hardware_switch_setting_gpm"`
	HardwareSwitchGPM           float64 `json:"hardware_switch_gpm"`
	HardwareSwitchResetGPM      float64 `json:"hardware_switch_reset_gpm"`
	HardwareSwitchMinReleaseGPM float64 `json:"hardware_switch_min_release_gpm,omitempty"`
	HardwareSwitchMaxActuateGPM float64 `json:"hardware_switch_max_actuate_gpm,omitempty"`
	HardwareSwitchSummary       string  `json:"hardware_switch_summary"`
	ValveCharacteristic         string  `json:"valve_characteristic"`
	PrimaryMinPressurePSI       float64 `json:"primary_min_pressure_psi"`
	FloorMultipleOfEvap         float64 `json:"floor_multiple_of_evap"`
	SteadyMultipleOfEvap        float64 `json:"steady_multiple_of_evap"`
	MaxMultipleOfEvap           float64 `json:"max_multiple_of_evap"`
}

// NoCatalogFlowSwitchFitsMsg is reported when no blind factory-preset mechanical switch fits
// inside (evapGPM, FloorSprayGPM) once datasheet accuracy and falling-flow differential are applied.
const NoCatalogFlowSwitchFitsMsg = "no catalog part fits"

// COTSFlowSwitchProduct records verified manufacturer datasheet parameters for a mechanical flow switch
// (Gems Sensors FS-925, FS-380/FS-380P, FS-480, FS-10798; calibrated on increasing water flow at 70 F).
type COTSFlowSwitchProduct struct {
	Model                string    `json:"model"`
	PortSize             string    `json:"port_size"`
	MaxTempF             float64   `json:"max_temp_f"`
	CalibrationDirection string    `json:"calibration_direction"`
	AccuracyFrac         float64   `json:"accuracy_frac"`
	MaxDifferentialFrac  float64   `json:"max_differential_frac"`
	IsAdjustable         bool      `json:"is_adjustable"`
	FixedSettingsGPM     []float64 `json:"fixed_settings_gpm,omitempty"`
	MinSettingGPM        float64   `json:"min_setting_gpm,omitempty"`
	MaxSettingGPM        float64   `json:"max_setting_gpm,omitempty"`
}

var cotsFlowSwitchCatalog = []COTSFlowSwitchProduct{
	{
		// Gems FS-925 inline piston switch: +/-10% accuracy, 15% max differential, calibrated on increasing flow;
		// -20..+225 F with polysulfone piston (standard brass water units; 300 F only with brass/316SS piston).
		Model:                "Gems FS-925",
		PortSize:             `1/4" NPT`,
		MaxTempF:             225.0,
		CalibrationDirection: "increasing_flow",
		AccuracyFrac:         0.10,
		MaxDifferentialFrac:  0.15,
		IsAdjustable:         false,
		FixedSettingsGPM:     []float64{0.10, 0.25, 0.50, 0.75, 1.00, 1.50},
	},
	{
		// Gems FS-380 brass/316SS (-20..275 F; polypropylene FS-380P is rated 0..212 F at 50 PSI):
		// six fixed settings, +/-20% accuracy max, 20% differential max, calibrated on increasing flow.
		Model:                "Gems FS-380",
		PortSize:             `1/4"-1/2" NPT`,
		MaxTempF:             275.0,
		CalibrationDirection: "increasing_flow",
		AccuracyFrac:         0.20,
		MaxDifferentialFrac:  0.20,
		IsAdjustable:         false,
		FixedSettingsGPM:     []float64{0.15, 0.25, 0.50, 1.00, 1.50, 2.00},
	},
	{
		// Gems FS-480 brass/316SS (-20..275 F): five fixed settings, +/-20% accuracy, 20% differential max.
		Model:                "Gems FS-480",
		PortSize:             `1/2"-3/4" NPT`,
		MaxTempF:             275.0,
		CalibrationDirection: "increasing_flow",
		AccuracyFrac:         0.20,
		MaxDifferentialFrac:  0.20,
		IsAdjustable:         false,
		FixedSettingsGPM:     []float64{0.50, 1.00, 1.50, 2.00, 3.00},
	},
	{
		// Gems FS-10798 adjustable piston switch (30-JUL-14 datasheet): 0.5-20 GPM, 1/2" NPT,
		// +/-10% max accuracy, 15% max differential; -20..+225 F with polysulfone piston (standard brass
		// water switch; 316SS housing/piston variant rated to +300 F).
		Model:                "Gems FS-10798",
		PortSize:             `1/2" NPT`,
		MaxTempF:             225.0,
		CalibrationDirection: "increasing_flow",
		AccuracyFrac:         0.10,
		MaxDifferentialFrac:  0.15,
		IsAdjustable:         true,
		MinSettingGPM:        0.50,
		MaxSettingGPM:        20.00,
	},
}

// COTSFlowSwitchCatalog returns a copy of the datasheet-verified mechanical flow-switch catalog.
func COTSFlowSwitchCatalog() []COTSFlowSwitchProduct {
	out := make([]COTSFlowSwitchProduct, len(cotsFlowSwitchCatalog))
	for i, p := range cotsFlowSwitchCatalog {
		cp := p
		if len(p.FixedSettingsGPM) > 0 {
			cp.FixedSettingsGPM = append([]float64(nil), p.FixedSettingsGPM...)
		}
		out[i] = cp
	}
	return out
}

// FormatSwitchDevice returns a BOM/schematic hardware label for the selected backup flow switch
// (or the explicit field-calibration notice when no blind factory-preset catalog switch fits).
func (s QuenchSpraySpec) FormatSwitchDevice() string {
	if !s.CatalogSwitchFits {
		return "no catalog part fits blind factory tolerance (field-calibrate Low-Flow Dwyer Series V6 Flotect 0.04-0.75 GPM [-4..220 F, Bulletin DS-V6] against flowmeter)"
	}
	return fmt.Sprintf("%.2f GPM %s Flow Switch (set %.2f GPM rising; band %.2f-%.2f GPM)",
		s.HardwareSwitchGPM, s.HardwareSwitchModel, s.HardwareSwitchSettingGPM, s.HardwareSwitchMinReleaseGPM, s.HardwareSwitchMaxActuateGPM)
}

// FormatSwitchShort returns a compact CLI trip readout for the hardware backup switch.
func (s QuenchSpraySpec) FormatSwitchShort() string {
	if !s.CatalogSwitchFits {
		return NoCatalogFlowSwitchFitsMsg
	}
	return fmt.Sprintf("%.2f GPM hw (%s @ %.2f GPM rising)", s.HardwareSwitchGPM, s.HardwareSwitchModel, s.HardwareSwitchSettingGPM)
}

// FormatHierarchy returns a strictly true descending (`>`) inequality chain across floor spray,
// catalog switch reset/trip (when a catalog part fits), software trip, and design evaporation.
func (s QuenchSpraySpec) FormatHierarchy(evapGPM float64) string {
	type term struct {
		val   float64
		label string
	}
	terms := []term{
		{s.FloorSprayGPM, fmt.Sprintf("floor %.3f GPM (%.2fx evap)", s.FloorSprayGPM, s.FloorMultipleOfEvap)},
		{s.SoftwareTripGPM, fmt.Sprintf("%.3f GPM software trip", s.SoftwareTripGPM)},
		{evapGPM, fmt.Sprintf("%.3f GPM evap", evapGPM)},
	}
	if s.CatalogSwitchFits {
		terms = append(terms,
			term{s.HardwareSwitchMaxActuateGPM, fmt.Sprintf("%.3f GPM %s max-actuate", s.HardwareSwitchMaxActuateGPM, s.HardwareSwitchModel)},
			term{s.HardwareSwitchResetGPM, fmt.Sprintf("%.3f GPM rising-set", s.HardwareSwitchResetGPM)},
			term{s.HardwareSwitchGPM, fmt.Sprintf("%.3f GPM falling-switch-trip", s.HardwareSwitchGPM)},
			term{s.HardwareSwitchMinReleaseGPM, fmt.Sprintf("%.3f GPM min-release", s.HardwareSwitchMinReleaseGPM)},
		)
	}
	// Insertion sort descending by numerical value.
	for i := 1; i < len(terms); i++ {
		for j := i; j > 0 && terms[j].val > terms[j-1].val; j-- {
			terms[j], terms[j-1] = terms[j-1], terms[j]
		}
	}
	var out string
	for i, t := range terms {
		if i > 0 {
			if math.Round(terms[i-1].val*1000.0) <= math.Round(t.val*1000.0) {
				out += " = "
			} else {
				out += " > "
			}
		}
		out += t.label
	}
	if !s.CatalogSwitchFits {
		out += " (" + NoCatalogFlowSwitchFitsMsg + "; field-calibrate Low-Flow Dwyer V6 0.04-0.75 GPM [Bulletin DS-V6, 220 F max] against inline flowmeter or use flowmeter + 200 F snap-disc)"
	}
	return out
}

// ComputeQuenchSpraySpec computes Stage 1 spray hardware capacities and flow-interlock setpoints
// for any positive design evaporation rate [GPM] and QuenchSprayMode ("primary_plus_trim",
// "fully_modulated", or "fixed_open_loop"), guaranteeing HeaderCapacityGPM >= FloorSprayGPM >
// SoftwareTripGPM > evapGPM and HardwareSwitchResetGPM <= FloorSprayGPM.
func ComputeQuenchSpraySpec(evapGPM float64, mode string) QuenchSpraySpec {
	if !isFinite(evapGPM) || evapGPM <= 0 {
		evapGPM = 0.5776
	}
	normMode := mode
	switch normMode {
	case QuenchSprayPrimaryPlusTrim, QuenchSprayFullyModulated, QuenchSprayFixedOpenLoop:
	default:
		normMode = QuenchSprayPrimaryPlusTrim
	}

	round3 := func(v float64) float64 { return math.Round(v*1000.0) / 1000.0 }
	round2 := func(v float64) float64 { return math.Round(v*100.0) / 100.0 }

	var spec QuenchSpraySpec
	spec.SprayMode = normMode
	spec.PrimaryMinPressurePSI = 60.0

	switch normMode {
	case QuenchSprayFullyModulated:
		// Single spring-return fail-OPEN 4-20 mA linear valve throttling full 2.50x header;
		// MinOutput >= 0.65 (>= 0.55 hydraulic atomization floor, dP >= 25 PSI) keeps FloorSprayGPM (~1.625x evap)
		// strictly above COTS flow-switch reset hysteresis while preserving fine droplet atomization.
		header := math.Max(0.55, round3(2.50*evapGPM))
		minOut := 0.65
		floor := round3(minOut * header)
		steady := math.Max(floor+0.02, round3(math.Max(QuenchBaselineOversprayRatio, 1.92)*evapGPM))
		if steady > header {
			steady = header
		}
		nozz := int(math.Max(2, math.Ceil(header/0.75)))
		spec.HeaderCapacityGPM = header
		spec.PrimaryUnvalvedGPM = 0
		spec.TrimMaxGPM = header
		spec.PrimaryNozzleCount = 0
		spec.TrimNozzleCount = nozz
		spec.RecommendedMinOutput = minOut
		spec.FloorSprayGPM = floor
		spec.SteadySprayGPM = steady
		spec.ValveCharacteristic = "linear_spring_return_fail_open_4_20mA"
	case QuenchSprayFixedOpenLoop:
		// Unmodulated constant-pressure 2.00x spray header (electromechanical_only / local_ceramic).
		header := math.Max(0.35, round3(2.00*evapGPM))
		nozz := int(math.Max(2, math.Ceil(header/0.75)))
		spec.HeaderCapacityGPM = header
		spec.PrimaryUnvalvedGPM = header
		spec.TrimMaxGPM = 0
		spec.PrimaryNozzleCount = nozz
		spec.TrimNozzleCount = 0
		spec.RecommendedMinOutput = 1.0
		spec.FloorSprayGPM = header
		spec.SteadySprayGPM = header
		spec.ValveCharacteristic = "unvalved_constant_pressure_header"
	default:
		// primary_plus_trim: unvalved primary nozzle(s) at constant >=60 PSI (1.45x evap, >=0.30 GPM)
		// + spring-return fail-OPEN 4-20 mA valved trim branch (1.05x evap, >=0.25 GPM) = 2.50x header.
		primary := math.Max(0.30, round3(1.45*evapGPM))
		trim := math.Max(0.25, round3(1.05*evapGPM))
		header := round3(primary + trim)
		minOut := 0.18
		floor := round3(primary + minOut*trim)
		// Steady bias (~0.45 on trim) delivers ~1.92x evap (>= QuenchBaselineOversprayRatio 1.80x).
		steady := round3(primary + 0.45*trim)
		pNozz := int(math.Max(1, math.Ceil(primary/0.75)))
		tNozz := int(math.Max(1, math.Ceil(trim/0.75)))
		spec.HeaderCapacityGPM = header
		spec.PrimaryUnvalvedGPM = primary
		spec.TrimMaxGPM = trim
		spec.PrimaryNozzleCount = pNozz
		spec.TrimNozzleCount = tNozz
		spec.RecommendedMinOutput = minOut
		spec.FloorSprayGPM = floor
		spec.SteadySprayGPM = steady
		spec.ValveCharacteristic = "linear_spring_return_fail_open_4_20mA_trim"
	}

	// Continuous software / inline digital flowmeter low-flow interlock setpoint:
	// Strictly >= max(0.10, 1.15 * evapGPM) (ceiling-rounded to 0.01 GPM) and strictly < FloorSprayGPM.
	softTrip := math.Max(0.10, math.Ceil(LowWaterTripEvapMultiplier*evapGPM*100.0-1e-9)/100.0)
	if softTrip <= evapGPM {
		softTrip = round2(evapGPM + 0.02)
	}
	if softTrip >= spec.FloorSprayGPM {
		softTrip = round3(0.5 * (evapGPM + spec.FloorSprayGPM))
	}
	spec.SoftwareTripGPM = softTrip

	// Select a datasheet-verified mechanical backup flow switch calibrated on rising flow S:
	//   - Nominal rising actuation (reset): S
	//   - Nominal falling release (trip):   S * (1 - differential)
	//   - Worst-case rising actuation:      S * (1 + accuracy) < FloorSprayGPM
	//   - Worst-case falling release:       S * (1 - accuracy) * (1 - differential) > evapGPM
	// If no catalog switch satisfies both worst-case bounds, report "no catalog part fits" rather than inventing a rating.
	const marginEps = 0.002
	bestMargin := -1.0
	var chosenProd COTSFlowSwitchProduct
	var chosenSetting float64

	considerCandidate := func(prod COTSFlowSwitchProduct, sNom float64) {
		minRel := sNom * (1.0 - prod.AccuracyFrac) * (1.0 - prod.MaxDifferentialFrac)
		maxAct := sNom * (1.0 + prod.AccuracyFrac)
		if minRel <= evapGPM+marginEps || maxAct >= spec.FloorSprayGPM-marginEps {
			return
		}
		// Prefer switches whose worst-case tolerance band is best centered inside (evapGPM, FloorSprayGPM).
		relMargin := (minRel - evapGPM) / math.Max(evapGPM, 0.01)
		actMargin := (spec.FloorSprayGPM - maxAct) / math.Max(spec.FloorSprayGPM, 0.01)
		score := math.Min(relMargin, actMargin)
		if !prod.IsAdjustable {
			score += 0.02 // Slight tie-break preference for tamper-proof fixed-orifice switch when margins are comparable
		}
		if score > bestMargin {
			bestMargin = score
			chosenProd = prod
			chosenSetting = round3(sNom)
		}
	}

	for _, prod := range cotsFlowSwitchCatalog {
		if !prod.IsAdjustable {
			for _, sFixed := range prod.FixedSettingsGPM {
				considerCandidate(prod, sFixed)
			}
			continue
		}
		sMinReq := (evapGPM + marginEps) / ((1.0 - prod.AccuracyFrac) * (1.0 - prod.MaxDifferentialFrac))
		sMaxReq := (spec.FloorSprayGPM - marginEps) / (1.0 + prod.AccuracyFrac)
		lo := math.Max(prod.MinSettingGPM, sMinReq)
		hi := math.Min(prod.MaxSettingGPM, sMaxReq)
		if lo >= hi {
			continue
		}
		// Round centered setting to 0.01 GPM and verify both rounded and +/-0.01 neighbors.
		sMid := round2(0.5 * (lo + hi))
		for _, cand := range []float64{sMid, round2(lo + 0.01), round2(hi - 0.01), round3(0.5 * (lo + hi))} {
			if cand >= prod.MinSettingGPM && cand <= prod.MaxSettingGPM {
				considerCandidate(prod, cand)
			}
		}
	}

	if bestMargin >= 0 {
		nomRelease := round3(chosenSetting * (1.0 - chosenProd.MaxDifferentialFrac))
		minRel := round3(chosenSetting * (1.0 - chosenProd.AccuracyFrac) * (1.0 - chosenProd.MaxDifferentialFrac))
		maxAct := round3(chosenSetting * (1.0 + chosenProd.AccuracyFrac))
		spec.CatalogSwitchFits = true
		spec.HardwareSwitchModel = chosenProd.Model
		spec.HardwareSwitchPortSize = chosenProd.PortSize
		spec.HardwareSwitchMaxTempF = chosenProd.MaxTempF
		spec.HardwareSwitchSettingGPM = chosenSetting
		spec.HardwareSwitchResetGPM = chosenSetting
		spec.HardwareSwitchGPM = nomRelease
		spec.HardwareSwitchMinReleaseGPM = minRel
		spec.HardwareSwitchMaxActuateGPM = maxAct
		spec.HardwareSwitchSummary = fmt.Sprintf("%s (%s, %.0f F max) set %.2f GPM rising (%.2f GPM falling trip; +/-%.0f%% acc & %.0f%% diff band %.2f-%.2f GPM)",
			chosenProd.Model, chosenProd.PortSize, chosenProd.MaxTempF, chosenSetting, nomRelease,
			chosenProd.AccuracyFrac*100.0, chosenProd.MaxDifferentialFrac*100.0, minRel, maxAct)
	} else {
		spec.CatalogSwitchFits = false
		spec.HardwareSwitchModel = NoCatalogFlowSwitchFitsMsg
		spec.HardwareSwitchSettingGPM = 0
		spec.HardwareSwitchResetGPM = 0
		spec.HardwareSwitchGPM = 0
		spec.HardwareSwitchMinReleaseGPM = 0
		spec.HardwareSwitchMaxActuateGPM = 0
		spec.HardwareSwitchSummary = NoCatalogFlowSwitchFitsMsg + " blind factory tolerance (field-calibrate Dwyer V6 0.04-0.75 GPM against inline flowmeter or rely on inline flowmeter + 200 F snap-disc)"
	}
	spec.FloorMultipleOfEvap = round2(spec.FloorSprayGPM / evapGPM)
	spec.SteadyMultipleOfEvap = round2(spec.SteadySprayGPM / evapGPM)
	spec.MaxMultipleOfEvap = round2(spec.HeaderCapacityGPM / evapGPM)
	return spec
}

// QuenchResult captures Stage 1 (316L SS Adiabatic Spray Quench Tower) sizing and thermal performance.
type QuenchResult struct {
	InletTemp          Kelvin            `json:"inlet_temp_k"`
	AdiabaticSatTemp   Kelvin            `json:"adiabatic_sat_temp_k"`
	OutletTemp         Kelvin            `json:"outlet_temp_k"`
	DewPoint           Kelvin            `json:"dew_point_k"`
	EvaporatedWater    KgPerSec          `json:"evaporated_water_kg_s"`
	EvaporatedWaterGPM float64           `json:"evaporated_water_gpm"`
	TotalSprayWater    CubicMetersPerSec `json:"total_spray_water_m3_s"`
	TotalSprayWaterGPM float64           `json:"total_spray_water_gpm"`
	OversprayFactor    float64           `json:"overspray_factor"`
	SprayHardware      QuenchSpraySpec   `json:"spray_hardware"`
	TowerDiameter      Meters            `json:"tower_diameter_m"`
	TowerHeight        Meters            `json:"tower_height_m"`
	WallThickness      Meters            `json:"wall_thickness_m"`
	GasVelocity        MetersPerSec      `json:"gas_velocity_m_s"`
	ResidenceTimeSec   float64           `json:"residence_time_s"`
	NozzleCount        int               `json:"nozzle_count"`
	PressureDrop       Pascal            `json:"pressure_drop_pa"`
	PressureDropInWC   float64           `json:"pressure_drop_in_wc"`
	Material           string            `json:"material"`
}

// EfficiencyPoint stores fractional particulate collection efficiencies (on [0, 1])
// evaluated at a single physical particle diameter d_p for both wood ash (2400 kg/m^3)
// and condensed NaCl salt fume (2160 kg/m^3).
type EfficiencyPoint struct {
	ParticleDiameter        Meters  `json:"particle_diameter_m"`
	ParticleDiameterMicrons float64 `json:"particle_diameter_um"`
	// WoodAshEfficiency is fractional capture efficiency on [0, 1] at ParticleDiameter (mineral fly ash, 2400 kg/m^3, EPA-600/2-77-172 Eq. 5-45).
	WoodAshEfficiency float64 `json:"wood_ash_efficiency"`
	// NaClFumeEfficiency is fractional capture efficiency on [0, 1] at ParticleDiameter (condensed NaCl, 2160 kg/m^3, EPA-600/2-77-172 Eq. 5-45).
	NaClFumeEfficiency float64 `json:"nacl_fume_efficiency"`
	// WoodSmokeEfficiency is fractional capture efficiency on [0, 1] for wood-smoke soot (1800 kg/m^3, EPA-600/2-77-172 Eq. 5-45, no empirical f).
	WoodSmokeEfficiency float64 `json:"wood_smoke_efficiency"`
}

// VenturiResult captures Stage 2 (316L SS Wet Venturi Scrubber) geometry and particulate capture.
type VenturiResult struct {
	InletDiameter           Meters            `json:"inlet_diameter_m"`
	ThroatDiameter          Meters            `json:"throat_diameter_m"`
	OutletDiameter          Meters            `json:"outlet_diameter_m"`
	ConvergingLength        Meters            `json:"converging_length_m"`
	ThroatLength            Meters            `json:"throat_length_m"`
	DivergingLength         Meters            `json:"diverging_length_m"`
	WallThickness           Meters            `json:"wall_thickness_m"`
	ThroatVelocity          MetersPerSec      `json:"throat_velocity_m_s"`
	LGRatio                 float64           `json:"lg_ratio"`
	WallFilmFraction        float64           `json:"wall_film_fraction,omitempty"`
	CoreLGRatio             float64           `json:"core_lg_ratio,omitempty"`
	LiquidFlow              CubicMetersPerSec `json:"liquid_flow_m3_s"`
	LiquidFlowGPM           float64           `json:"liquid_flow_gpm"`
	DropletDiameter         Meters            `json:"droplet_diameter_m"`
	NukiyamaDropletDiameter Meters            `json:"nukiyama_droplet_diameter_m,omitempty"`
	DropletAccelBeta        float64           `json:"droplet_accel_beta,omitempty"`
	// CutDiameterD50 is the Yung-Calvert (EPA-600/2-77-172 Eq. 5-45) finite-throat cut diameter d_50 (50% collection) for NaCl fume (2160 kg/m^3).
	CutDiameterD50        Meters  `json:"cut_diameter_d50_m"`
	CutDiameterD50Microns float64 `json:"cut_diameter_d50_um"`
	// WoodAshCutDiameterD50 is the Yung-Calvert finite-throat cut diameter d_50 for wood fly ash (2400 kg/m^3).
	WoodAshCutDiameterD50        Meters  `json:"wood_ash_cut_diameter_d50_m"`
	WoodAshCutDiameterD50Microns float64 `json:"wood_ash_cut_diameter_d50_um"`
	// WoodSmokeCutDiameterD50 is the Yung-Calvert (EPA-600/2-77-172 Eq. 5-45) finite-throat cut diameter d_50
	// for wood-smoke soot (1800 kg/m^3; Eq. 5-45 contains no empirical hydrophobic f).
	WoodSmokeCutDiameterD50        Meters            `json:"wood_smoke_cut_diameter_d50_m,omitempty"`
	WoodSmokeCutDiameterD50Microns float64           `json:"wood_smoke_cut_diameter_d50_um,omitempty"`
	EfficiencyCurve                []EfficiencyPoint `json:"efficiency_curve"`
	// OverallWoodAshEfficiency is fractional collection efficiency on [0, 1] for mineral fly ash (d_g=1.5 um).
	OverallWoodAshEfficiency float64 `json:"overall_wood_ash_efficiency"`
	// OverallNaClFumeEfficiency is fractional collection efficiency on [0, 1] for NaCl fume (d_g=0.55 um).
	OverallNaClFumeEfficiency float64 `json:"overall_nacl_fume_efficiency"`
	// OverallWoodSmokePM25Efficiency is fractional collection efficiency on [0, 1] for Kleeman (1999)
	// submicron wood-smoke soot PM2.5 (EPA-600/2-77-172 Eq. 5-45).
	OverallWoodSmokePM25Efficiency       float64 `json:"overall_wood_smoke_pm25_efficiency"`
	ZeroFilmCutDiameterD50Microns        float64 `json:"zero_film_cut_diameter_d50_um,omitempty"`
	ZeroFilmNaClEfficiency               float64 `json:"zero_film_nacl_efficiency,omitempty"`
	ZeroFilmWoodAshEfficiency            float64 `json:"zero_film_wood_ash_efficiency,omitempty"`
	ZeroFilmWoodSmokeEfficiency          float64 `json:"zero_film_wood_smoke_efficiency,omitempty"`
	AtomizationMode                      string  `json:"atomization_mode,omitempty"`
	DimensionlessThroatLength            float64 `json:"dimensionless_throat_length,omitempty"`
	NaClCaptureLowEfficiency             float64 `json:"nacl_capture_low_efficiency,omitempty"`
	NaClCaptureHighEfficiency            float64 `json:"nacl_capture_high_efficiency,omitempty"`
	WoodSmokeCaptureKleemanLowEfficiency float64 `json:"wood_smoke_kleeman_low_efficiency,omitempty"`
	PressureDrop                         Pascal  `json:"pressure_drop_pa"`
	PressureDropInWC                     float64 `json:"pressure_drop_in_wc"`
	Material                             string  `json:"material"`
}

// PackedBedResult captures Stage 3 (CPVC/PP Counter-Current Packed-Bed HCl Absorber & Chevron Demister).
type PackedBedResult struct {
	ColumnDiameter         Meters       `json:"column_diameter_m"`
	ColumnHeight           Meters       `json:"column_height_m"`
	WallThickness          Meters       `json:"wall_thickness_m"`
	FloodingVelocity       MetersPerSec `json:"flooding_velocity_m_s"`
	SuperficialGasVelocity MetersPerSec `json:"superficial_gas_velocity_m_s"`
	// PercentOfFlood is superficial velocity as a percentage of flooding velocity on 0..100 scale (target <= 75.0).
	PercentOfFlood  float64     `json:"percent_of_flood"`
	PackingHeight   Meters      `json:"packing_height_m"`
	NTU             float64     `json:"ntu"`
	HTU             Meters      `json:"htu_m"`
	PackingSpec     string      `json:"packing_spec"`
	PackingDiameter Meters      `json:"packing_diameter_m"`
	PackingVoidage  float64     `json:"packing_voidage"`
	PackingVolume   CubicMeters `json:"packing_volume_m3"`
	HClInletPPM     float64     `json:"hcl_inlet_ppm"`
	HClOutletPPM    float64     `json:"hcl_outlet_ppm"`
	// HClRemovalEfficiency is fractional HCl absorption efficiency on [0, 1] (target >= 0.98).
	HClRemovalEfficiency          float64           `json:"hcl_removal_efficiency"`
	HTUBasis                      string            `json:"htu_basis,omitempty"`
	FloodingBasis                 string            `json:"flooding_basis,omitempty"`
	WettedAreaFraction            float64           `json:"wetted_area_fraction,omitempty"`
	HTUCentral                    Meters            `json:"htu_central_m,omitempty"`
	HTUPlus30                     Meters            `json:"htu_plus30_m,omitempty"`
	HTUBilletSchultes             Meters            `json:"htu_billet_schultes_m,omitempty"`
	HClOutletCentralPPM           float64           `json:"hcl_outlet_central_ppm,omitempty"`
	HClOutletPlus30PPM            float64           `json:"hcl_outlet_plus30_ppm,omitempty"`
	UpstreamHClPreScrubEfficiency float64           `json:"upstream_hcl_prescrub_efficiency,omitempty"`
	ColumnToPackingRatio          float64           `json:"column_to_packing_ratio,omitempty"`
	HClGasDiffusivityM2S          float64           `json:"hcl_gas_diffusivity_m2_s,omitempty"`
	LiquidFluxM3M2Hr              float64           `json:"liquid_flux_m3_m2_hr,omitempty"`
	PerrysMWRM3M2Hr               float64           `json:"perrys_mwr_m3_m2_hr,omitempty"`
	FloodingValidityWarning       string            `json:"flooding_validity_warning,omitempty"`
	SO2InletPPM                   float64           `json:"so2_inlet_ppm,omitempty"`
	SO2OutletPPM                  float64           `json:"so2_outlet_ppm,omitempty"`
	SO2RemovalEfficiency          float64           `json:"so2_removal_efficiency,omitempty"`
	SulfurAcidDewPointF           float64           `json:"sulfur_acid_dew_point_f,omitempty"`
	NaHCO3ConsumptionKgPerHr      float64           `json:"nahco3_consumption_kg_hr"`
	NaHCO3HClKgPerHr              float64           `json:"nahco3_hcl_kg_per_hr,omitempty"`
	NaHCO3SO2KgPerHr              float64           `json:"nahco3_so2_kg_per_hr,omitempty"`
	RecirculationFlow             CubicMetersPerSec `json:"recirculation_flow_m3_s"`
	RecirculationFlowGPM          float64           `json:"recirculation_flow_gpm"`
	SumpPH                        float64           `json:"sump_ph"`
	SumpVolume                    CubicMeters       `json:"sump_volume_m3"`
	BedPressureDrop               Pascal            `json:"bed_pressure_drop_pa"`
	DemisterPressureDrop          Pascal            `json:"demister_pressure_drop_pa"`
	DemisterHeight                Meters            `json:"demister_height_m"`
	TotalPressureDrop             Pascal            `json:"total_pressure_drop_pa"`
	TotalPressureDropInWC         float64           `json:"total_pressure_drop_in_wc"`
	Material                      string            `json:"material"`
}

// CurvePoint represents a single (flow, static pressure) point on a fan or system resistance curve.
type CurvePoint struct {
	Flow         CubicMetersPerSec `json:"flow_m3_s"`
	FlowACFM     float64           `json:"flow_acfm"`
	Pressure     Pascal            `json:"pressure_pa"`
	PressureInWC float64           `json:"pressure_in_wc"`
}

// PressureDropBreakdown itemizes static pressure losses across the scrubber train.
// PackedBed / PackedBedInWC hold the Robbins (1991, CEP 87(5):87-91; Perry's 8th ed. Eq. 14-149)
// irrigated packing-bed pressure drop ONLY (excluding Demister) so Demister is not double-counted when summing.
// KilnDraft / KilnDraftInWC store the positive suction magnitude abs(TargetKilnDraft) needed to
// maintain the negative kiln draft setpoint, so summing all terms equals TotalStaticPressure.
type PressureDropBreakdown struct {
	Duct          Pascal  `json:"duct_pa"`
	DuctInWC      float64 `json:"duct_in_wc"`
	Quench        Pascal  `json:"quench_pa"`
	QuenchInWC    float64 `json:"quench_in_wc"`
	Venturi       Pascal  `json:"venturi_pa"`
	VenturiInWC   float64 `json:"venturi_in_wc"`
	PackedBed     Pascal  `json:"packed_bed_pa"`
	PackedBedInWC float64 `json:"packed_bed_in_wc"`
	Demister      Pascal  `json:"demister_pa"`
	DemisterInWC  float64 `json:"demister_in_wc"`
	KilnDraft     Pascal  `json:"kiln_draft_pa"`
	KilnDraftInWC float64 `json:"kiln_draft_in_wc"`
}

// TotalPa returns the sum of all pressure drop components in Pascals.
func (b PressureDropBreakdown) TotalPa() Pascal {
	return b.Duct + b.Quench + b.Venturi + b.PackedBed + b.Demister + b.KilnDraft
}

// BlowerResult captures Stage 4 (Induced-Draft Centrifugal Blower) sizing and operating curves.
type BlowerResult struct {
	Breakdown PressureDropBreakdown `json:"breakdown"`
	// TargetKilnDraftInWC echoes the signed negative draft setpoint (e.g. -0.05 inWC).
	TargetKilnDraftInWC           float64           `json:"target_kiln_draft_in_wc"`
	TotalStaticPressure           Pascal            `json:"total_static_pressure_pa"`
	TotalStaticPressureInWC       float64           `json:"total_static_pressure_in_wc"`
	InletGasDensityKgM3           float64           `json:"inlet_gas_density_kg_m3,omitempty"`
	InletDensityRatio             float64           `json:"inlet_density_ratio,omitempty"`
	StandardAirStaticPressure     Pascal            `json:"standard_air_static_pressure_pa,omitempty"`
	StandardAirStaticPressureInWC float64           `json:"standard_air_static_pressure_in_wc,omitempty"`
	Flow                          CubicMetersPerSec `json:"flow_m3_s"`
	FlowACFM                      float64           `json:"flow_acfm"`
	// Efficiency is fractional blower static efficiency on (0, 1] (typically 0.60-0.65).
	Efficiency              float64      `json:"efficiency"`
	ShaftPower              Watts        `json:"shaft_power_w"`
	ShaftPowerHP            float64      `json:"shaft_power_hp"`
	ColdStartupShaftPowerHP float64      `json:"cold_startup_shaft_power_hp,omitempty"`
	RecommendedMotorHP      float64      `json:"recommended_motor_hp"`
	WheelDiameter           Meters       `json:"wheel_diameter_m"`
	OperatingRPM            float64      `json:"operating_rpm"`
	OperatingPoint          CurvePoint   `json:"operating_point"`
	FanCurve                []CurvePoint `json:"fan_curve"`
	SystemCurve             []CurvePoint `json:"system_curve"`
	Material                string       `json:"material"`
}

// EnvelopeDimensions describes the overall bounding footprint and height of the assembled scrubber.
type EnvelopeDimensions struct {
	Length        Meters       `json:"length_m"`
	Width         Meters       `json:"width_m"`
	Height        Meters       `json:"height_m"`
	DuctDiameter  Meters       `json:"duct_diameter_m"`
	FootprintArea SquareMeters `json:"footprint_area_m2"`
}

// SaltPartitionEmissionBound reports stack HCl and condensable submicron NaCl fume mass emissions
// for a specific NaCl chlorine partition (e.g., 90/10 default or 96/4 high-fume empirical bound).
type SaltPartitionEmissionBound struct {
	Label                        string  `json:"label"`
	HClFraction                  float64 `json:"hcl_fraction"`
	NaClFumeFraction             float64 `json:"nacl_fume_fraction"`
	RetainedFraction             float64 `json:"retained_fraction"`
	HClInletGramsPerHr           float64 `json:"hcl_inlet_g_hr"`
	HClInletPPM                  float64 `json:"hcl_inlet_ppm"`
	HClStackGramsPerHr           float64 `json:"hcl_stack_g_hr"`
	HClStackMgPerDSCM            float64 `json:"hcl_stack_mg_dscm"`
	HClStackPPM                  float64 `json:"hcl_stack_ppm"`
	NaClFumeInletGramsPerHr      float64 `json:"nacl_fume_inlet_g_hr"`
	NaClFumeTotalCaptureFraction float64 `json:"nacl_fume_total_capture_fraction"`
	NaClFumeStackGramsPerHr      float64 `json:"nacl_fume_stack_g_hr"`
	NaClFumeStackMgPerDSCM       float64 `json:"nacl_fume_stack_mg_dscm"`
	ZeroFilmNaClStackGramsPerHr  float64 `json:"zero_film_nacl_stack_g_hr,omitempty"`
	ZeroFilmNaClStackMgPerDSCM   float64 `json:"zero_film_nacl_stack_mg_dscm,omitempty"`
}

// StackEmissionsSummary reports salting-window time-average and batch-packet transient stack mass
// emissions [g/hr and mg/dscm at 20 C, 101.325 kPa dry] across the active partition and the
// 90/10 seasoned default, 96/4 high-fume bound, and 75/25 unseasoned-brick bound (Wang, Glarborg
// et al. 2018; Dungworth & Cromwell 2006; NIST-JANAF 1998).
type StackEmissionsSummary struct {
	AveragingBasis                string                     `json:"averaging_basis"`
	SaltFeedLbsPerHr              float64                    `json:"salt_feed_lbs_per_hr"`
	TotalSaltLbs                  float64                    `json:"total_salt_lbs,omitempty"`
	SaltingWindowHours            float64                    `json:"salting_window_hours,omitempty"`
	SaltingStartCone              string                     `json:"salting_start_cone,omitempty"`
	DryStandardFlowDSCMPerHr      float64                    `json:"dry_standard_flow_dscm_hr"`
	DryOxygenPct                  float64                    `json:"dry_oxygen_pct,omitempty"`
	Stage3NaClPolishingEfficiency float64                    `json:"stage3_nacl_polishing_efficiency,omitempty"`
	Active                        SaltPartitionEmissionBound `json:"active"`
	Bound90_10                    SaltPartitionEmissionBound `json:"bound_90_10"`
	Bound96_4                     SaltPartitionEmissionBound `json:"bound_96_4"`
	Bound75_25                    SaltPartitionEmissionBound `json:"bound_75_25,omitempty"`
	BatchChargePeakMultiplier     float64                    `json:"batch_charge_peak_multiplier,omitempty"`
	PeakHClStackGramsPerHr        float64                    `json:"peak_hcl_stack_g_hr,omitempty"`
	PeakNaClFumeStackGramsPerHr   float64                    `json:"peak_nacl_fume_stack_g_hr,omitempty"`
	ResearchNote                  string                     `json:"research_note,omitempty"`
}

// ScrubberDesign is the complete, unified output of the 4-stage scrubber engineering pipeline.
type ScrubberDesign struct {
	Input       DesignInput           `json:"input"`
	InletGas    GasComposition        `json:"inlet_gas"`
	QuenchedGas GasComposition        `json:"quenched_gas"`
	OutletGas   GasComposition        `json:"outlet_gas"`
	Quench      QuenchResult          `json:"quench"`
	Venturi     VenturiResult         `json:"venturi"`
	PackedBed   PackedBedResult       `json:"packed_bed"`
	Blower      BlowerResult          `json:"blower"`
	Emissions   StackEmissionsSummary `json:"emissions"`
	Envelope    EnvelopeDimensions    `json:"envelope"`
	Warnings    []string              `json:"warnings,omitempty"`
	Notes       []string              `json:"notes,omitempty"`
}

// BOMItem represents a single line item in the fabrication Bill of Materials.
// UnitCostUSD is per-unit cost; TotalCostUSD is Quantity * UnitCostUSD (or an explicit
// lump sum when UnitCostUSD == 0). WeightKg is the line-item TOTAL weight in kg
// (already accounting for Quantity, not per-unit weight).
type BOMItem struct {
	Category     string  `json:"category"`
	Name         string  `json:"name"`
	Material     string  `json:"material"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
	Spec         string  `json:"spec"`
	UnitCostUSD  float64 `json:"unit_cost_usd"`
	TotalCostUSD float64 `json:"total_cost_usd"`
	// WeightKg is the total weight of this line item (for all Quantity units) in kg.
	WeightKg float64 `json:"weight_kg"`
}

// BOM aggregates fabrication materials, hardware, cost, and weight estimates.
type BOM struct {
	Title         string    `json:"title"`
	Items         []BOMItem `json:"items"`
	TotalCostUSD  float64   `json:"total_cost_usd"`
	TotalWeightKg float64   `json:"total_weight_kg"`
	Notes         []string  `json:"notes,omitempty"`
}

// RecalculateTotals recomputes each item's TotalCostUSD whenever UnitCostUSD > 0
// (preserving lump-sum TotalCostUSD when UnitCostUSD == 0) and sums TotalCostUSD
// and TotalWeightKg across all BOM items.
func (b *BOM) RecalculateTotals() {
	if b == nil {
		return
	}
	var totalCost, totalWeight float64
	for i := range b.Items {
		if b.Items[i].UnitCostUSD > 0 {
			b.Items[i].TotalCostUSD = b.Items[i].Quantity * b.Items[i].UnitCostUSD
		}
		totalCost += b.Items[i].TotalCostUSD
		totalWeight += b.Items[i].WeightKg
	}
	b.TotalCostUSD = totalCost
	b.TotalWeightKg = totalWeight
}

// --- Active Control & Hardware Abstraction Layer (HAL) types ---

// Standard fail-safe interlock trip and non-tripping warning reasons.
const (
	TripNone           = ""
	TripHighQuenchTemp = "HIGH_QUENCH_OUTLET_TEMP"
	TripWaterLoss      = "QUENCH_WATER_LOSS"
	TripSensorFault    = "SENSOR_FAULT"
	TripOverDraft      = "EXCESSIVE_DRAFT"
	TripDamperFault    = "BYPASS_DAMPER_FAULT"
	TripLatchRestored  = "LATCH_RESTORED_ON_RESTART"
	TripLatchCorrupt   = "LATCH_STATE_CORRUPT"

	WarnSumpPH         = "SUMP_PH_OUT_OF_RANGE"
	WarnLossOfDraft    = "LOSS_OF_DRAFT"
	WarnLowSprayMargin = "LOW_SPRAY_MARGIN"
	WarnLatchPersist   = "LATCH_PERSIST_ERROR"
)

// SensorReadings holds a timestamped snapshot of scrubber field instrumentation.
type SensorReadings struct {
	DraftPa             Pascal            `json:"draft_pa"`
	DraftInWC           float64           `json:"draft_in_wc"`
	QuenchInletTemp     Kelvin            `json:"quench_inlet_temp_k"`
	QuenchOutletTemp    Kelvin            `json:"quench_outlet_temp_k"`
	WaterFlow           CubicMetersPerSec `json:"water_flow_m3_s"`
	WaterFlowGPM        float64           `json:"water_flow_gpm"`
	SumpPH              float64           `json:"sump_ph"`
	BlowerSpeedFraction float64           `json:"blower_speed_fraction"`
	BypassDamperOpen    *bool             `json:"bypass_damper_open,omitempty"`
	HeartbeatCounter    *uint16           `json:"heartbeat_counter,omitempty"`
	Timestamp           time.Time         `json:"timestamp"`
}

// ActuatorCommands represents the control outputs driven by the active scrubber controller.
type ActuatorCommands struct {
	BlowerVFD        float64 `json:"blower_vfd"`
	QuenchSprayValve float64 `json:"quench_spray_valve"`
	BypassDamperOpen bool    `json:"bypass_damper_open"`
	AlarmLatched     bool    `json:"alarm_latched"`
	StokeHoldActive  bool    `json:"stoke_hold_active,omitempty"`
	TripReason       string  `json:"trip_reason,omitempty"`
}

// HardwareHAL abstracts physical or simulated scrubber sensors and actuators.
type HardwareHAL interface {
	ReadSensors(ctx context.Context) (SensorReadings, error)
	ApplyCommands(ctx context.Context, cmd ActuatorCommands) error
}

// SafetyLimits defines hard fail-safe interlock thresholds protecting downstream CPVC/PP stages.
// Hard bypass-damper trips are triggered by MaxQuenchOutletTemp, MinWaterFlow (water loss),
// and SensorFaultTimeout / read errors. MinSumpPH and MaxSumpPH are warning/alarm thresholds
// only (they do not open the hot-gas bypass damper).
type SafetyLimits struct {
	// MaxQuenchOutletTemp trips the fail-safe bypass damper to protect downstream CPVC/PP
	// packing and blower. Default is 200 F (366.48 K), aligned with the ASTM F441 CPVC limit
	// and the independent NFPA 86 hardwired 200 F manual-reset snap-disc.
	MaxQuenchOutletTemp Kelvin `json:"max_quench_outlet_temp_k"`
	// MinWaterFlow is the minimum quench spray water flow; dropping below triggers TripWaterLoss.
	MinWaterFlow CubicMetersPerSec `json:"min_water_flow_m3_s"`
	// MinSumpPH is the low-pH dosing warning bound (warning only, does not trip bypass).
	MinSumpPH float64 `json:"min_sump_ph"`
	// MaxSumpPH is the high-pH dosing warning bound (warning only, does not trip bypass).
	MaxSumpPH                 float64       `json:"max_sump_ph"`
	SensorFaultTimeout        time.Duration `json:"sensor_fault_timeout_ns"`
	MaxDraftMagnitudePa       Pascal        `json:"max_draft_magnitude_pa"`
	LossOfDraftDelay          time.Duration `json:"loss_of_draft_delay_ns,omitempty"`
	DamperOpenTransitTimeout  time.Duration `json:"damper_open_transit_timeout_ns,omitempty"`
	DamperCloseTransitTimeout time.Duration `json:"damper_close_transit_timeout_ns,omitempty"`
}

// MaxEquipmentQuenchOutletTempF is the ASTM F441 Schedule 80 CPVC maximum continuous service
// temperature limit (200.0 F / 366.4833 K, Spears Mfg. 80C-2-0620).
const MaxEquipmentQuenchOutletTempF = 200.0

// DefaultSafetyLimits returns conservative fail-safe limits for a 24 cu.ft. 316L/CPVC kiln scrubber.
func DefaultSafetyLimits() SafetyLimits {
	return SafetyLimits{
		MaxQuenchOutletTemp: FahrenheitToKelvin(MaxEquipmentQuenchOutletTempF), // 366.48 K ASTM F441 CPVC protection threshold
		MinWaterFlow:        GPMToCubicMetersPerSec(0.67),                      // ceil(1.15x reference 24 cu.ft. evaporation 0.577 GPM) = 0.67 GPM matching ComputeQuenchSpraySpec() & kilnscrub.example.json
		MinSumpPH:           6.5,
		MaxSumpPH:           9.5,
		SensorFaultTimeout:  5 * time.Second,
		MaxDraftMagnitudePa: InWCToPascal(1.0),
	}
}

// Validate checks that SafetyLimits are finite, bounded within physical equipment ratings, and consistent.
func (s SafetyLimits) Validate() error {
	maxAllowedTempK := FahrenheitToKelvin(MaxEquipmentQuenchOutletTempF) + 1e-5 // +1e-5 K avoids 1-ULP IEEE-754 JSON rounding rejection
	if !isFinite(float64(s.MaxQuenchOutletTemp)) || s.MaxQuenchOutletTemp <= 273.15 || s.MaxQuenchOutletTemp > maxAllowedTempK {
		return fmt.Errorf("max_quench_outlet_temp_k must be finite and in (273.15, %.4f] (<= %.1f F CPVC rating), got %v",
			maxAllowedTempK, MaxEquipmentQuenchOutletTempF, s.MaxQuenchOutletTemp)
	}
	minAllowedFlow := GPMToCubicMetersPerSec(0.05)
	if !isFinite(float64(s.MinWaterFlow)) || s.MinWaterFlow < minAllowedFlow {
		return fmt.Errorf("min_water_flow_m3_s must be finite and >= 0.05 GPM (%v m^3/s), got %v", minAllowedFlow, s.MinWaterFlow)
	}
	if !isFinite(s.MinSumpPH) || !isFinite(s.MaxSumpPH) || s.MinSumpPH < 0 || s.MaxSumpPH > 14.0 || s.MinSumpPH >= s.MaxSumpPH {
		return fmt.Errorf("sump pH bounds must be finite with 0 <= min < max <= 14, got [%v, %v]", s.MinSumpPH, s.MaxSumpPH)
	}
	if s.SensorFaultTimeout <= 0 || s.SensorFaultTimeout > 5*time.Minute {
		return fmt.Errorf("sensor_fault_timeout_ns must be in (0, 5m], got %v", s.SensorFaultTimeout)
	}
	maxAllowedDraftPa := InWCToPascal(5.0)
	if !isFinite(float64(s.MaxDraftMagnitudePa)) || s.MaxDraftMagnitudePa <= 0 || s.MaxDraftMagnitudePa > maxAllowedDraftPa {
		return fmt.Errorf("max_draft_magnitude_pa must be finite and in (0, %.2f], got %v", maxAllowedDraftPa, s.MaxDraftMagnitudePa)
	}
	if s.LossOfDraftDelay < 0 || s.LossOfDraftDelay > 10*time.Minute {
		return fmt.Errorf("loss_of_draft_delay_ns must be in [0, 10m], got %v", s.LossOfDraftDelay)
	}
	if s.DamperOpenTransitTimeout < 0 || s.DamperOpenTransitTimeout > 10*time.Minute ||
		s.DamperCloseTransitTimeout < 0 || s.DamperCloseTransitTimeout > 10*time.Minute {
		return fmt.Errorf("damper transit timeouts must be in [0, 10m]")
	}
	return nil
}

// PIDGains configures a single PID control loop (compatible with go.einride.tech/pid).
// Note on direct-acting control sign: go.einride.tech/pid computes e = ReferenceSignal - ActualSignal.
// Because both kiln draft (higher pressure -> increase blower VFD) and quench cooling
// (higher temp -> increase spray valve) are direct-acting, controllers using positive gains
// should supply (ReferenceSignal: actual, ActualSignal: setpoint) or negate error accordingly.
type PIDGains struct {
	Kp        float64 `json:"kp"`
	Ki        float64 `json:"ki"`
	Kd        float64 `json:"kd"`
	MinOutput float64 `json:"min_output"`
	MaxOutput float64 `json:"max_output"`
	// AntiWindUpGain is the back-calculation tracking gain for pid.AntiWindupController (>= 0).
	AntiWindUpGain float64 `json:"anti_windup_gain"`
	// DerivativeFilterTimeConst is the derivative low-pass time constant (> 0 to prevent
	// divide-by-zero in go.einride.tech/pid AntiWindupController).
	DerivativeFilterTimeConst time.Duration `json:"derivative_filter_time_const_ns"`
}

// Validate checks that PIDGains are finite and safe for go.einride.tech/pid controllers.
func (g PIDGains) Validate(name string) error {
	if !isFinite(g.Kp) || g.Kp < 0 {
		return fmt.Errorf("%s.kp must be finite and >= 0, got %v", name, g.Kp)
	}
	if !isFinite(g.Ki) || g.Ki < 0 {
		return fmt.Errorf("%s.ki must be finite and >= 0, got %v", name, g.Ki)
	}
	if !isFinite(g.Kd) || g.Kd < 0 {
		return fmt.Errorf("%s.kd must be finite and >= 0, got %v", name, g.Kd)
	}
	if !isFinite(g.AntiWindUpGain) || g.AntiWindUpGain < 0 {
		return fmt.Errorf("%s.anti_windup_gain must be finite and >= 0, got %v", name, g.AntiWindUpGain)
	}
	if g.DerivativeFilterTimeConst <= 0 {
		return fmt.Errorf("%s.derivative_filter_time_const_ns must be > 0, got %v", name, g.DerivativeFilterTimeConst)
	}
	if !isFinite(g.MinOutput) || !isFinite(g.MaxOutput) || g.MinOutput < 0 || g.MaxOutput > 1.0 || g.MinOutput >= g.MaxOutput {
		return fmt.Errorf("%s output bounds must satisfy 0 <= min < max <= 1, got [%v, %v]", name, g.MinOutput, g.MaxOutput)
	}
	return nil
}

// CutoffHzToTimeConst returns the first-order RC low-pass time constant tau = 1/(2*pi*fc).
func CutoffHzToTimeConst(fc float64) time.Duration {
	if !isFinite(fc) || fc <= 0 {
		return 0
	}
	return time.Duration(math.Round(float64(time.Second) / (2.0 * math.Pi * fc)))
}

// TimeConstToCutoffHz returns the first-order low-pass -3 dB cutoff frequency fc = 1/(2*pi*tau).
func TimeConstToCutoffHz(tau time.Duration) float64 {
	if tau <= 0 {
		return 0
	}
	return 1.0 / (2.0 * math.Pi * tau.Seconds())
}

// ControlConfig defines setpoints, PID tuning, low-pass draft filtering, and safety limits.
// DraftFilterCutoffHz is the canonical low-pass filter parameter (matching pctl.NewLPF);
// DraftFilterTimeConst tracks the equivalent tau = 1/(2*pi*fc). Call Sync() after mutating
// TargetDraftInWC or DraftFilterCutoffHz directly, or use SetTargetDraftInWC().
type ControlConfig struct {
	TargetDraftInWC         float64       `json:"target_draft_in_wc"`
	TargetDraftPa           Pascal        `json:"target_draft_pa"`
	DraftPID                PIDGains      `json:"draft_pid"`
	QuenchPID               PIDGains      `json:"quench_pid"`
	DraftFilterCutoffHz     float64       `json:"draft_filter_cutoff_hz"`
	DraftFilterTimeConst    time.Duration `json:"draft_filter_time_const_ns"`
	QuenchSetpoint          Kelvin        `json:"quench_setpoint_k"`
	LoopInterval            time.Duration `json:"loop_interval_ns"`
	Safety                  SafetyLimits  `json:"safety"`
	LatchStatePath          string        `json:"latch_state_path,omitempty"`
	QuenchSprayMode         string        `json:"quench_spray_mode,omitempty"`
	DesignEvaporationGPM    float64       `json:"design_evaporation_gpm,omitempty"`
	DesignInletTempK        Kelvin        `json:"design_inlet_temp_k,omitempty"`
	DesignAdiabaticSatTempK Kelvin        `json:"design_adiabatic_sat_temp_k,omitempty"`
	PrimaryUnvalvedGPM      float64       `json:"primary_unvalved_gpm,omitempty"`
	HeaderCapacityGPM       float64       `json:"header_capacity_gpm,omitempty"`
}

// Control-loop engineering constants for draft back-calculation anti-windup (Astrom 2002,
// Control System Design lecture notes, Ch. 6, pp. 229-231; Astrom & Murray 2008, Feedback Systems,
// Ch. 11, pp. 11-16 to 11-18) and Stage 1 quench feedforward overspray + high-temperature override
// (Santoleri, Reynolds & Theodore 2000, Introduction to Hazardous Waste Incineration, Ch. 9).
const (
	DraftAntiWindUpTrackingTimeSec  = 1.0  // 1.0 s back-calculation tracking time constant T_t = 1/(K_i * K_aw) (Astrom 2002, Ch. 6)
	QuenchAntiWindUpTrackingTimeSec = 0.5  // 0.5 s upper-clamp tracking time constant for high-temp surge override
	QuenchBaselineOversprayRatio    = 1.80 // Target baseline spray floor/steady target multiple of design evaporation
)

// DefaultControlConfig returns baseline tuning for closed-loop kiln draft and quench control.
func DefaultControlConfig() ControlConfig {
	targetDraftInWC := -0.05
	cutoffHz := 0.5
	draftKi := 0.015
	quenchKi := 0.06
	return ControlConfig{
		TargetDraftInWC: targetDraftInWC,
		TargetDraftPa:   InWCToPascal(targetDraftInWC),
		DraftPID: PIDGains{
			Kp:                        0.04,
			Ki:                        draftKi,
			Kd:                        0.005,
			MinOutput:                 0.15,
			MaxOutput:                 1.0,
			AntiWindUpGain:            math.Round((1.0/(draftKi*DraftAntiWindUpTrackingTimeSec))*100.0) / 100.0, // 66.67 Pa/unit -> T_t = 1.0 s
			DerivativeFilterTimeConst: 200 * time.Millisecond,
		},
		QuenchPID: PIDGains{
			Kp:                        0.15,
			Ki:                        quenchKi,
			Kd:                        0.0, // Zeroed per D2 to avoid derivative noise/kick on 15-60 s electric actuators
			MinOutput:                 0.35,
			MaxOutput:                 1.0,
			AntiWindUpGain:            math.Round((1.0/(quenchKi*QuenchAntiWindUpTrackingTimeSec))*100.0) / 100.0,
			DerivativeFilterTimeConst: 500 * time.Millisecond,
		},
		DraftFilterCutoffHz:  cutoffHz,
		DraftFilterTimeConst: CutoffHzToTimeConst(cutoffHz), // ~318.31 ms for 0.5 Hz
		QuenchSetpoint:       FahrenheitToKelvin(188.0),     // ~359.82 K high-temp override threshold (above 183.9 F T_sat, below 200 F CPVC trip)
		LoopInterval:         100 * time.Millisecond,
		Safety:               DefaultSafetyLimits(),
	}
}

// SetTargetDraftInWC updates both TargetDraftInWC and TargetDraftPa consistently.
func (c *ControlConfig) SetTargetDraftInWC(inwc float64) {
	if c == nil {
		return
	}
	c.TargetDraftInWC = inwc
	c.TargetDraftPa = InWCToPascal(inwc)
}

// Sync reconciles derived fields in ControlConfig:
//   - TargetDraftPa is updated from TargetDraftInWC (or TargetDraftInWC from TargetDraftPa if InWC == 0 && Pa != 0).
//   - DraftFilterTimeConst is derived from canonical DraftFilterCutoffHz (or CutoffHz from TimeConst if CutoffHz == 0 && TimeConst > 0).
func (c *ControlConfig) Sync() {
	if c == nil {
		return
	}
	if c.TargetDraftInWC != 0 || c.TargetDraftPa == 0 {
		c.TargetDraftPa = InWCToPascal(c.TargetDraftInWC)
	} else {
		c.TargetDraftInWC = c.TargetDraftPa.InWC()
	}
	if c.DraftFilterCutoffHz > 0 {
		c.DraftFilterTimeConst = CutoffHzToTimeConst(c.DraftFilterCutoffHz)
	} else if c.DraftFilterTimeConst > 0 {
		c.DraftFilterCutoffHz = TimeConstToCutoffHz(c.DraftFilterTimeConst)
	}
}

// Validate checks that ControlConfig fields are finite, consistent, and safe.
func (c ControlConfig) Validate() error {
	if !isFinite(c.TargetDraftInWC) || c.TargetDraftInWC > 0 || c.TargetDraftInWC < -2.0 {
		return fmt.Errorf("target_draft_in_wc must be finite and in [-2.0, 0], got %v", c.TargetDraftInWC)
	}
	if !isFinite(float64(c.TargetDraftPa)) {
		return fmt.Errorf("target_draft_pa must be finite, got %v", c.TargetDraftPa)
	}
	expectedPa := InWCToPascal(c.TargetDraftInWC)
	if math.Abs(float64(c.TargetDraftPa-expectedPa)) > 1e-3 {
		return fmt.Errorf("target_draft_pa (%.4f Pa) disagrees with target_draft_in_wc (%.4f inWC -> %.4f Pa); call Sync() or SetTargetDraftInWC()",
			c.TargetDraftPa, c.TargetDraftInWC, expectedPa)
	}
	if !isFinite(c.DraftFilterCutoffHz) || c.DraftFilterCutoffHz <= 0 {
		return fmt.Errorf("draft_filter_cutoff_hz must be finite and > 0, got %v", c.DraftFilterCutoffHz)
	}
	if c.DraftFilterTimeConst <= 0 {
		return fmt.Errorf("draft_filter_time_const_ns must be > 0, got %v", c.DraftFilterTimeConst)
	}
	expectedTau := CutoffHzToTimeConst(c.DraftFilterCutoffHz)
	if expectedTau > 0 {
		relErr := math.Abs(c.DraftFilterTimeConst.Seconds()-expectedTau.Seconds()) / expectedTau.Seconds()
		if relErr > 0.01 {
			return fmt.Errorf("draft_filter_time_const (%v) disagrees with draft_filter_cutoff_hz (%.4f Hz -> %v); call Sync()",
				c.DraftFilterTimeConst, c.DraftFilterCutoffHz, expectedTau)
		}
	}
	if err := c.Safety.Validate(); err != nil {
		return fmt.Errorf("safety: %w", err)
	}
	if !isFinite(float64(c.QuenchSetpoint)) || c.QuenchSetpoint <= 273.15 || c.QuenchSetpoint >= c.Safety.MaxQuenchOutletTemp {
		return fmt.Errorf("quench_setpoint_k (%.2f K) must be finite and in (273.15, max_quench_outlet_temp_k=%.2f K)",
			c.QuenchSetpoint, c.Safety.MaxQuenchOutletTemp)
	}
	if c.LoopInterval <= 0 {
		return fmt.Errorf("loop_interval_ns must be > 0, got %v", c.LoopInterval)
	}
	if err := c.DraftPID.Validate("draft_pid"); err != nil {
		return err
	}
	if err := c.QuenchPID.Validate("quench_pid"); err != nil {
		return err
	}
	switch c.QuenchSprayMode {
	case "", QuenchSprayPrimaryPlusTrim, QuenchSprayFullyModulated, QuenchSprayFixedOpenLoop:
	default:
		return fmt.Errorf("quench_spray_mode must be %q, %q, %q, or empty, got %q",
			QuenchSprayPrimaryPlusTrim, QuenchSprayFullyModulated, QuenchSprayFixedOpenLoop, c.QuenchSprayMode)
	}
	if !isFinite(c.DesignEvaporationGPM) || c.DesignEvaporationGPM < 0 ||
		!isFinite(c.PrimaryUnvalvedGPM) || c.PrimaryUnvalvedGPM < 0 ||
		!isFinite(c.HeaderCapacityGPM) || c.HeaderCapacityGPM < 0 {
		return fmt.Errorf("quench flow design parameters must be finite and >= 0")
	}
	if c.HeaderCapacityGPM > 0 && c.PrimaryUnvalvedGPM > c.HeaderCapacityGPM+1e-6 {
		return fmt.Errorf("primary_unvalved_gpm (%.3f) cannot exceed header_capacity_gpm (%.3f)",
			c.PrimaryUnvalvedGPM, c.HeaderCapacityGPM)
	}
	if c.DesignEvaporationGPM > 0 {
		tripGPM := c.Safety.MinWaterFlow.GPM()
		if tripGPM <= c.DesignEvaporationGPM+1e-6 {
			return fmt.Errorf("safety.min_water_flow (%.3f GPM) must exceed design_evaporation_gpm (%.3f GPM)",
				tripGPM, c.DesignEvaporationGPM)
		}
		if c.HeaderCapacityGPM > 0 {
			floorGPM := c.FloorFlowGPM()
			if floorGPM <= tripGPM+1e-6 {
				return fmt.Errorf("quench spray floor flow (%.3f GPM at min_output=%.2f) must exceed safety.min_water_flow (%.3f GPM)",
					floorGPM, c.QuenchPID.MinOutput, tripGPM)
			}
		}
	}
	return nil
}

// FloorFlowGPM returns the physical quench spray flow [GPM] delivered at QuenchPID.MinOutput
// when HeaderCapacityGPM > 0 (or 0 if no physical header is attached).
func (c ControlConfig) FloorFlowGPM() float64 {
	if c.HeaderCapacityGPM <= 0 {
		return 0
	}
	if c.QuenchSprayMode == QuenchSprayFixedOpenLoop {
		return c.HeaderCapacityGPM
	}
	trimMax := math.Max(0, c.HeaderCapacityGPM-c.PrimaryUnvalvedGPM)
	return c.PrimaryUnvalvedGPM + c.QuenchPID.MinOutput*trimMax
}

// FlowForValveCommand converts a dimensionless valve command u in [0, 1] into physical spray flow [GPM]
// when HeaderCapacityGPM > 0.
func (c ControlConfig) FlowForValveCommand(u float64) float64 {
	if c.HeaderCapacityGPM <= 0 {
		return 0
	}
	if c.QuenchSprayMode == QuenchSprayFixedOpenLoop {
		return c.HeaderCapacityGPM
	}
	if u < 0 {
		u = 0
	} else if u > 1 {
		u = 1
	}
	trimMax := math.Max(0, c.HeaderCapacityGPM-c.PrimaryUnvalvedGPM)
	return c.PrimaryUnvalvedGPM + u*trimMax
}

// ControlStatus captures live telemetry from an active controller tick.
type ControlStatus struct {
	State             string           `json:"state"`
	WarningReason     string           `json:"warning_reason,omitempty"`
	WarningReasons    []string         `json:"warning_reasons,omitempty"`
	FilteredDraftPa   Pascal           `json:"filtered_draft_pa"`
	FilteredDraftInWC float64          `json:"filtered_draft_in_wc"`
	Readings          SensorReadings   `json:"readings"`
	Commands          ActuatorCommands `json:"commands"`
	InterlockActive   bool             `json:"interlock_active"`
	StokeHoldActive   bool             `json:"stoke_hold_active,omitempty"`
	LatchPersistError string           `json:"latch_persist_error,omitempty"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

// --- Service Interfaces for Cross-Package Decoupling ---

// Designer computes a complete 4-stage scrubber engineering design from input parameters.
type Designer interface {
	Design(input DesignInput) (ScrubberDesign, error)
}

// CADExporter generates fabrication geometry (.stl, .dxf) and Bills of Materials from a design.
type CADExporter interface {
	ExportSTL(design ScrubberDesign) ([]byte, error)
	ExportDXF(design ScrubberDesign) ([]byte, error)
	GenerateBOM(design ScrubberDesign) (BOM, error)
	FormatBOMCSV(bom BOM) ([]byte, error)
	FormatBOMMarkdown(bom BOM) ([]byte, error)
}

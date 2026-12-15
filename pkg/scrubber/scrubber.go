package scrubber

import (
	"fmt"
	"math"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// Compile-time check that *Designer satisfies model.Designer.
var _ model.Designer = (*Designer)(nil)

// Designer implements model.Designer to compute a complete 4-stage studio kiln wet scrubber design.
type Designer struct{}

// NewDesigner returns a new concrete scrubber engineering Designer.
func NewDesigner() *Designer {
	return &Designer{}
}

// Combustion & kiln firing stoichiometry constants.
const (
	// Reference studio hard-brick ceramic kiln peak firing heat load (~18,425 BTU/hr per cu.ft. at 2400 F;
	// Ward Burner Systems Cone 10 kiln sizing tables; soft brick = 4100 W/ft^3, ceramic fiber = 2930 W/ft^3
	// via DesignInput.EffectiveHeatLoadWattsPerCuFt).
	refHeatLoadWattsPerCuFt = model.RefHardBrickWattsPerCuFt

	// Wood combustion (seasoned hardwood, ~15% moisture as-fired, dry formula C1 H1.44 O0.66):
	// Dry unit MW = 24.022 g/mol C; as-fired (15% H2O) = 28.261 g/mol C; LHV_as_fired ~ 15.6-16.0 MJ/kg
	// (Krajnc 2015, FAO Wood Fuels Handbook, §4 text: 18.73 MJ/kg average net calorific value of billets
	// and chopped/split logs on a dry basis -> ~15.6 MJ/kg at 15% moisture, and Table 4.3 for dry elemental
	// composition; USDA Forest Products Laboratory Wood Handbook FPL-GTR-282 Ch. 19; Ragland et al. 1991,
	// Bioresour. Technol. 37:161-168).
	woodEnergyJPerMolC  = 16.0e6 * 0.028261 // ~452,176 J per mol carbon burned
	woodStoichO2PerMolC = 1.03              // 1 + 1.44/4 - 0.66/2
	woodCombH2OPerMolC  = 0.72              // 1.44 / 2
	woodMoistH2OPerMolC = 0.235             // 15% moisture by mass

	// Natural gas combustion (methane CH4, LHV = 802.3 kJ/mol).
	methaneLHVJPerMol     = 802300.0
	methaneStoichO2PerMol = 2.0

	// Phase 16 solid/dirty urban pottery fuels:
	// 1. Bituminous kiln coal (Khurja/India, Bát Tràng/Vietnam, UK/EU: ~15% ash, 6% moisture, LHV ~25.5 MJ/kg,
	//    dry-ash-free formula C1 H0.78 O0.09, ~68% C by mass as-fired -> 0.01765 kg coal / mol C).
	coalKgPerMolC       = 0.01765
	coalEnergyJPerMolC  = 25.5e6 * coalKgPerMolC // ~450,075 J/mol C
	coalStoichO2PerMolC = 1.150                  // 1 + 0.78/4 - 0.09/2 (plus sulfur O2 added explicitly)
	coalCombH2OPerMolC  = 0.39
	coalMoistH2OPerMolC = 0.059

	// 2. Air-dried peat / turf / Andean turba (~30% moisture, 5% ash, LHV ~13.5 MJ/kg as-fired,
	//    ~36.6% C by mass as-fired -> 0.0328 kg peat / mol C; heavy phenolic tar & high H2O vapor).
	peatKgPerMolC       = 0.0328
	peatEnergyJPerMolC  = 13.5e6 * peatKgPerMolC // ~442,800 J/mol C
	peatStoichO2PerMolC = 1.0675                 // 1 + 1.35/4 - 0.54/2
	peatCombH2OPerMolC  = 0.675
	peatMoistH2OPerMolC = 0.546 // 30% as-fired moisture

	// 3. Agricultural waste biomass (Palm Kernel Shells / PKS, Olive Pomace / Jift, Rice Husks:
	//    ~12% moisture, 8% silica ash, LHV ~16.5 MJ/kg as-fired -> 0.0272 kg fuel / mol C).
	biomassAgKgPerMolC       = 0.0272
	biomassAgEnergyJPerMolC  = 16.5e6 * biomassAgKgPerMolC // ~448,800 J/mol C
	biomassAgStoichO2PerMolC = 1.05
	biomassAgCombH2OPerMolC  = 0.68
	biomassAgMoistH2OPerMolC = 0.181

	sulfurMWKgPerMol = model.SulfurMWKgPerMol

	// Atmospheric air molar N2/O2 ratio (79% N2 / 21% O2).
	airN2PerO2 = 0.79 / 0.21

	// Salt volatilization stoichiometry: 2 NaCl + H2O + SiO2 -> Na2SiO3 + 2 HCl (1 mol HCl per mol NaCl).
	naclMWKgPerMol = model.NaClMWKgPerMol
	hclMWKgPerMol  = model.HClMWKgPerMol
)

// StudioSaltKilnResearchNote summarizes the physical basis and uncertainty bounds of the studio
// salt-kiln chlorine partition (NIST-JANAF equilibria, Wang & Glarborg 2018 residence-time kinetics,
// and Dungworth & Cromwell 2006 SEM-EDS glaze mass balance; regulatory exemptions 40 CFR 63.11444 / UK PG 3/02).
const StudioSaltKilnResearchNote = "Seasoned studio salt-kiln chlorine split (~3-13% HCl / 87-97% submicron NaCl fume; ~15-25%+ HCl on unseasoned new firebrick) is bounded by NIST-JANAF Na2Si2O5(l) equilibria, ~1.5 s residence-time product-layer diffusion kinetics (Wang, Glarborg et al. 2018, Energy & Fuels 32:3566), and SEM-EDS glaze mass balance (Dungworth & Cromwell 2006); audited EPA Method 26A studio tests are absent (40 CFR 63.11444 exemption), so field verification of sump pH reserve and Stage 2 throat dP is recommended."

// Exact reference firing temperature rise from 20 C (68 F / 293.15 K) to 2400 F (1588.7056 K).
var refPeakDeltaTK = float64(model.FahrenheitToKelvin(2400.0)) - 293.15

// FastFireThermalMultiplier returns the peak thermal fuel-burn multiplier (>= 1.0) when a fuel-fired
// kiln climbs to PeakExitTempF significantly faster than standard studio firing ramp schedules
// (~210 F/hr for solid/wood fuels -> ~11 hrs to Cone 10; ~285 F/hr for gas -> ~6.2 hrs to Cone 06).
// For example, a 6 cu.ft. portable fast-fire wood kiln reaching Cone 10 (2381 F) in 3.0 hours burns
// two wheelbarrows of wood (~3.31x higher hourly fuel & flue-gas rate than a 12-14 hr schedule).
func FastFireThermalMultiplier(input model.DesignInput) float64 {
	if math.IsNaN(input.FiringDurationHours) || math.IsInf(input.FiringDurationHours, 0) || input.FiringDurationHours <= 0 {
		return 1.0
	}
	if math.IsNaN(input.PeakExitTempF) || math.IsInf(input.PeakExitTempF, 0) {
		return 1.0
	}
	fuel := input.FuelType
	if fuel == "" {
		fuel = model.FuelWoodSalt
	}
	refRampFPerHr := 285.0 // clean gas studio ramp baseline
	if fuel == model.FuelWood || fuel == model.FuelWoodSalt || model.IsSolidDirtyFuel(fuel) {
		refRampFPerHr = 210.0 // solid-fuel / wood studio ramp baseline
	}
	tAmbF := input.AmbientTempK.Fahrenheit()
	if math.IsNaN(tAmbF) || math.IsInf(tAmbF, 0) || tAmbF < -40.0 || tAmbF > 140.0 {
		tAmbF = 68.0
	}
	deltaTF := math.Max(300.0, input.PeakExitTempF-tAmbF)
	nominalHours := math.Max(3.5, deltaTF/refRampFPerHr)
	if input.FiringDurationHours >= nominalHours*0.95 {
		return 1.0
	}
	mult := math.Pow(nominalHours/math.Max(input.FiringDurationHours, 1.0), 0.92)
	if math.IsNaN(mult) || mult < 1.0 {
		return 1.0
	}
	if mult > 4.2 {
		return 4.2
	}
	return mult
}

// ComputeInletFlueGas derives the kiln exit gas composition, molar flow, and thermophysical
// state from firing volume, temperature, fuel type, excess air, firing speed, and salt rate.
func ComputeInletFlueGas(input model.DesignInput) (model.GasComposition, error) {
	gas, _, err := computeInletFlueGas(input)
	return gas, err
}

// computeInletFlueGas derives kiln exit gas composition, molar flow, and thermophysical state
// from firing volume, temperature, fuel type, excess air, firing speed, and salt introduction rate.
func computeInletFlueGas(input model.DesignInput) (model.GasComposition, []string, error) {
	var warnings []string

	fuel := input.FuelType
	if fuel == "" {
		fuel = model.FuelWoodSalt
	}

	peakK := model.FahrenheitToKelvin(input.PeakExitTempF)
	deltaT := float64(peakK - input.AmbientTempK)
	tempScale := deltaT / refPeakDeltaTK
	if tempScale < 0.35 {
		tempScale = 0.35
	}
	if tempScale > 1.80 {
		tempScale = 1.80
	}
	fastFireMult := FastFireThermalMultiplier(input)
	heatLoadWCuFt := input.EffectiveHeatLoadWattsPerCuFt()
	thermalWatts := input.KilnVolumeCuFt * heatLoadWCuFt * tempScale * fastFireMult
	if fastFireMult > 1.05 {
		warnings = append(warnings, fmt.Sprintf("FAST-FIRE THERMAL LOAD SCALING (%.1f-hr firing to %.0f F -> %.2fx burn rate = %.1f kW): Shortening firing duration requires %.2fx higher hourly fuel & combustion-gas throughput, increasing evaporative quench water demand and blower capacity proportionally.",
			input.FiringDurationHours, input.PeakExitTempF, fastFireMult, thermalWatts/1000.0, fastFireMult))
	}

	e := input.ExcessAirFraction
	var nN2, nCO2, nH2O, nO2, nSO2 float64

	sulfurPct := input.FuelSulfurPct
	if sulfurPct <= 0 {
		sulfurPct = model.DefaultFuelSulfurPct(fuel)
	}

	switch fuel {
	case model.FuelWoodSalt, model.FuelWood:
		nC := thermalWatts / woodEnergyJPerMolC
		nCO2 = nC
		nH2O = nC * (woodCombH2OPerMolC + woodMoistH2OPerMolC)
		nO2 = nC * woodStoichO2PerMolC * e
		nN2 = nC * woodStoichO2PerMolC * (1.0 + e) * airN2PerO2
	case model.FuelGasSalt, model.FuelGas:
		nCH4 := thermalWatts / methaneLHVJPerMol
		nCO2 = nCH4
		nH2O = 2.0 * nCH4
		nO2 = nCH4 * methaneStoichO2PerMol * e
		nN2 = nCH4 * methaneStoichO2PerMol * (1.0 + e) * airN2PerO2
	case model.FuelCoalSalt, model.FuelCoal:
		nC := thermalWatts / coalEnergyJPerMolC
		fuelMassKgS := nC * coalKgPerMolC
		nSO2 = (fuelMassKgS * (sulfurPct / 100.0)) / sulfurMWKgPerMol
		stoichO2 := nC*coalStoichO2PerMolC + nSO2
		nCO2 = nC
		nH2O = nC * (coalCombH2OPerMolC + coalMoistH2OPerMolC)
		nO2 = stoichO2 * e
		nN2 = stoichO2 * (1.0 + e) * airN2PerO2
	case model.FuelPeatSalt, model.FuelPeat:
		nC := thermalWatts / peatEnergyJPerMolC
		fuelMassKgS := nC * peatKgPerMolC
		nSO2 = (fuelMassKgS * (sulfurPct / 100.0)) / sulfurMWKgPerMol
		stoichO2 := nC*peatStoichO2PerMolC + nSO2
		nCO2 = nC
		nH2O = nC * (peatCombH2OPerMolC + peatMoistH2OPerMolC)
		nO2 = stoichO2 * e
		nN2 = stoichO2 * (1.0 + e) * airN2PerO2
	case model.FuelBiomassAgSalt, model.FuelBiomassAg:
		nC := thermalWatts / biomassAgEnergyJPerMolC
		fuelMassKgS := nC * biomassAgKgPerMolC
		nSO2 = (fuelMassKgS * (sulfurPct / 100.0)) / sulfurMWKgPerMol
		stoichO2 := nC*biomassAgStoichO2PerMolC + nSO2
		nCO2 = nC
		nH2O = nC * (biomassAgCombH2OPerMolC + biomassAgMoistH2OPerMolC)
		nO2 = stoichO2 * e
		nN2 = stoichO2 * (1.0 + e) * airN2PerO2
	default:
		return model.GasComposition{}, nil, fmt.Errorf("unsupported fuel type %q", fuel)
	}

	saltRate := input.EffectiveSaltRateLbsPerHr()
	fHCl, fFume, fRetained := input.EffectiveChlorineSplit()
	var nHCl float64
	if saltRate > 0 {
		totalSaltMolS := float64(model.LbsPerHrToKgPerSec(saltRate)) / naclMWKgPerMol
		nHCl = totalSaltMolS * fHCl
		if fHCl < 0.999 {
			schedNote := ""
			if input.TotalSaltLbs > 0 || input.SaltingWindowHours > 0 || input.SaltingStartCone != "" {
				conePart := ""
				if input.SaltingStartCone != "" {
					conePart = " starting at " + input.SaltingStartCone
				}
				schedNote = fmt.Sprintf(" [%.1f lbs total over %.1f hr salting window%s]",
					input.EffectiveTotalSaltLbs(model.DefaultSaltingWindowHours),
					input.EffectiveSaltingWindowHours(model.DefaultSaltingWindowHours),
					conePart)
			}
			warnings = append(warnings, fmt.Sprintf("CHLORINE PARTITIONING ACTIVE (%.2f lbs/hr NaCl salting-window time-avg%s -> %.0f%% HCl gas / %.0f%% NaCl fume / %.0f%% kiln-retained): %.0f%% of introduced salt enters Stage 2 as condensable submicron NaCl aerosol while %.0f%% enters Stage 3 as HCl gas.",
				saltRate, schedNote, fHCl*100.0, fFume*100.0, fRetained*100.0, fFume*100.0, fHCl*100.0))
		}
		if fHCl < 0.50 {
			warnings = append(warnings, fmt.Sprintf("ALKALI UNDER-STOCKING CAUTION (SaltToHClFraction=%.2f < 0.50): Fresh unseasoned firebrick or wet steam firings can convert 15-25%%+ of NaCl into HCl (vs 4-10%% in seasoned kilns) — stage >=75%%-100%% stoichiometric NaHCO3 reserve on site so sump pH never drops below 7.5!",
				fHCl))
		}
		if input.SaltChargeMassLbs > 0 && input.SaltChargeIntervalMin > 0 {
			warnings = append(warnings, fmt.Sprintf("BATCH SALT CHARGING SCHEDULE (%.2f lbs NaCl every %.0f min = %.2f lbs/hr time-avg): Transient HCl concentration spikes 2-3x during the first 2-4 min after each salt packet — divide charges into smaller, more frequent scoops to limit peak stack HCl.",
				input.SaltChargeMassLbs, input.SaltChargeIntervalMin, saltRate))
		}
		if fuel == model.FuelWood || fuel == model.FuelGas || fuel == model.FuelCoal || fuel == model.FuelPeat || fuel == model.FuelBiomassAg {
			warnings = append(warnings, fmt.Sprintf("Non-salt fuel %q specified with salt_rate=%.2f lbs/hr; HCl loading is conservatively included in absorber sizing.", fuel, saltRate))
		}
	}

	nTotal := nN2 + nCO2 + nH2O + nO2 + nHCl + nSO2
	if nTotal <= 0 {
		return model.GasComposition{}, nil, fmt.Errorf("computed flue gas molar flow must be > 0")
	}

	gas := model.GasComposition{
		N2:                 nN2 / nTotal,
		CO2:                nCO2 / nTotal,
		H2O:                nH2O / nTotal,
		O2:                 nO2 / nTotal,
		HCl:                nHCl / nTotal,
		SO2:                nSO2 / nTotal,
		MolarFlowMolPerSec: nTotal,
		Temperature:        peakK,
		Pressure:           input.AmbientPressurePa,
	}
	if err := thermo.PopulateGasProperties(&gas); err != nil {
		return model.GasComposition{}, nil, fmt.Errorf("populate inlet flue gas: %w", err)
	}
	// First-Law enthalpy sanity check: if high excess-air dilution + high PeakExitTempF would imply
	// flue sensible enthalpy > 90% of modeled fuel LHV, warn that external burner input is proportionally higher.
	flueSensibleW := gas.MolarFlowMolPerSec * gas.EnthalpyJPerMol
	if flueSensibleW > 0.90*thermalWatts {
		warnings = append(warnings, fmt.Sprintf("HIGH EXCESS-AIR ENTHALPY NOTE (e=%.2f at %.0f F): Maintaining %.0f F exit gas with %.0f%% excess air carries %.1f kW sensible flue enthalpy (exceeding %.1f kW baseline kiln-volume LHV estimate); size burners/flues for full diluted enthalpy load.",
			e, input.PeakExitTempF, input.PeakExitTempF, e*100.0, flueSensibleW/1000.0, thermalWatts/1000.0))
	}
	return gas, warnings, nil
}

// Design validates input and computes the complete 4-stage kiln wet scrubber engineering design:
// Stage 1 Adiabatic Quench -> Stage 2 Wet Venturi -> Stage 3 Packed-Bed Absorber -> Stage 4 ID Blower.
func (d *Designer) Design(input model.DesignInput) (model.ScrubberDesign, error) {
	if input.FuelType == "" {
		input.FuelType = model.FuelWoodSalt
	}
	if err := input.Validate(); err != nil {
		return model.ScrubberDesign{}, fmt.Errorf("invalid design input: %w", err)
	}

	inletGas, warnings, err := computeInletFlueGas(input)
	if err != nil {
		return model.ScrubberDesign{}, err
	}

	ductDiam := input.DuctDiameter
	if ductDiam <= 0 {
		ductDiam = AutoSizeDuctDiameter(inletGas)
	}

	// Stage 1: 316L SS Adiabatic Spray Quench Tower.
	quenchedGas, quenchRes, err := thermo.SolveAdiabaticQuenchWithMode(inletGas, input.SprayWaterTempK, input.AmbientPressurePa, input.QuenchSprayMode)
	if err != nil {
		return model.ScrubberDesign{}, fmt.Errorf("stage 1 quench: %w", err)
	}

	// Stage 2: 316L SS Wet Venturi Particulate Scrubber.
	venturiRes, err := SizeVenturi(quenchedGas, input, ductDiam)
	if err != nil {
		return model.ScrubberDesign{}, fmt.Errorf("stage 2 venturi: %w", err)
	}

	// Stage 3: CPVC/PP Counter-Current Packed-Bed HCl Absorber & Chevron Demister.
	outletGas, packedRes, err := SizePackedBed(quenchedGas, input)
	if err != nil {
		return model.ScrubberDesign{}, fmt.Errorf("stage 3 packed bed: %w", err)
	}
	// Evaluate Verhoff-Banchero H2SO4 dew point on the pre-quench flue gas (where dry-flue
	// condensation occurs ahead of Stage 1 saturation) rather than on post-quench saturated gas.
	if inletGas.SO2 > 0 {
		packedRes.SulfurAcidDewPointF = ComputeSulfurAcidDewPointF(inletGas)
	}

	// Stage 4: Induced-Draft Centrifugal Blower.
	blowerRes, err := SizeBlower(inletGas, outletGas, quenchRes, venturiRes, packedRes, input, ductDiam)
	if err != nil {
		return model.ScrubberDesign{}, fmt.Errorf("stage 4 blower: %w", err)
	}

	// Assembled skid envelope dimensions.
	venturiTotalLen := float64(venturiRes.ConvergingLength + venturiRes.ThroatLength + venturiRes.DivergingLength)
	envLength := model.Meters(float64(quenchRes.TowerDiameter) + venturiTotalLen + float64(packedRes.ColumnDiameter) + 1.6*float64(blowerRes.WheelDiameter) + 0.50)
	envWidthVal := math.Max(float64(quenchRes.TowerDiameter), float64(packedRes.ColumnDiameter))
	envWidthVal = math.Max(envWidthVal, 1.5*float64(blowerRes.WheelDiameter)) + 0.40
	envWidth := model.Meters(envWidthVal)
	envHeight := model.Meters(math.Max(float64(quenchRes.TowerHeight), float64(packedRes.ColumnHeight)) + 0.30)

	envelope := model.EnvelopeDimensions{
		Length:        envLength,
		Width:         envWidth,
		Height:        envHeight,
		DuctDiameter:  ductDiam,
		FootprintArea: model.SquareMeters(float64(envLength) * float64(envWidth)),
	}

	// Engineering safety & operational warnings.
	if quenchRes.OutletTemp >= model.FahrenheitToKelvin(200.0) {
		warnings = append(warnings, fmt.Sprintf("Quench outlet temperature (%.1f F) meets or exceeds the 200 F CPVC safety interlock threshold.", quenchRes.OutletTemp.Fahrenheit()))
	}
	if venturiRes.ThroatVelocity < 50.0 || venturiRes.ThroatVelocity > 90.0 {
		warnings = append(warnings, fmt.Sprintf("Venturi throat velocity (%.1f m/s) is outside the recommended studio range of 50-90 m/s.", venturiRes.ThroatVelocity))
	}
	if venturiRes.AtomizationMode == model.VenturiAtomizationFineHydraulicFog {
		warnings = append(warnings, "FINE HYDRAULIC FOG PLUGGING CAUTION (fine_hydraulic_fog ~50 um): Achieving ~50 um droplets hydraulically requires >=150-500 PSI clean-water feed through <0.5 mm pin-orifices (Lefebvre 1989; Jasuja 1979), which plug rapidly on recirculated wood-ash/salt brine — prefer passive_throat_shear (15 PSI open radial-jet throat nozzles sheared by throat gas) for recirculating sumps.")
	}
	if packedRes.PercentOfFlood > 70.0 {
		warnings = append(warnings, fmt.Sprintf("Packed-bed superficial velocity is %.1f%% of flooding (approaching 75%% upper design limit).", packedRes.PercentOfFlood))
	}
	if packedRes.FloodingValidityWarning != "" {
		warnings = append(warnings, packedRes.FloodingValidityWarning)
	}
	if packedRes.ColumnToPackingRatio > 0 && packedRes.ColumnToPackingRatio < 15.0 {
		warnings = append(warnings, fmt.Sprintf("COLUMN-TO-PACKING MALDISTRIBUTION WARNING (D/d_p = %.1f < 15, Perry's Sec. 14 / Strigle): %.1f\" column ID over %.2f\" packing risks wall-channeling liquid maldistribution (Onda +30%% maldistribution band raises salting-window HCl outlet from %.1f to %.1f ppm) — install a multi-point calibrated orifice spray distributor + wall wiper ring or step down to 5/8\" (16 mm) Pall rings.",
			packedRes.ColumnToPackingRatio, packedRes.ColumnDiameter.Inches(), packedRes.PackingDiameter.Inches(),
			packedRes.HClOutletCentralPPM, packedRes.HClOutletPlus30PPM))
	}
	if quenchRes.SprayHardware.FloorSprayGPM > 0 && quenchRes.SprayHardware.FloorSprayGPM < quenchRes.SprayHardware.SoftwareTripGPM*1.15 {
		warnings = append(warnings, fmt.Sprintf("Controlled quench spray floor (%.2f GPM) has thin margin above the %.2f GPM software low-flow interlock (header max %.2f GPM, mode=%s).",
			quenchRes.SprayHardware.FloorSprayGPM, quenchRes.SprayHardware.SoftwareTripGPM, quenchRes.SprayHardware.HeaderCapacityGPM, quenchRes.SprayHardware.SprayMode))
	}
	if packedRes.SO2InletPPM > 10.0 {
		quenchTempF := quenchRes.OutletTemp.Fahrenheit()
		warnings = append(warnings, fmt.Sprintf("SULFUR / H2SO4 DEW POINT (%.0f ppm SO2 in -> %.0f ppm out, %.1f%% capture): ~1.5%% SO2->SO3 oxidation raises the sulfuric-acid dew point to ~%.0f F (vs %.0f F water/HCl saturation) — protect pre-quench flues with refractory masonry or ceramic coating and neutralize sulfite/bisulfite in an alkaline pH 7.5-8.5 sump.",
			packedRes.SO2InletPPM, packedRes.SO2OutletPPM, packedRes.SO2RemovalEfficiency*100.0, packedRes.SulfurAcidDewPointF, quenchTempF))
		if input.SumpPHTarget < 7.5 {
			yEqPH6 := ComputeSO2EquilibriumBackPressurePPM(float64(quenchedGas.Temperature), float64(quenchedGas.Pressure), 6.0, 0.20)
			warnings = append(warnings, fmt.Sprintf("SO2 LOW-PH EQUILIBRIUM PINCH WARNING (SumpPHTarget=%.1f < 7.5, Goldberg & Parker 1985): At %.0f F hot-sump conditions, bisulfite HSO3- exerts high equilibrium SO2 back-pressure below pH 7.2 (~%.0f ppmv at pH 6.0, 0.20 M S(IV)) — maintain sump pH >= 7.8-8.2 for effective SO2 scrubbing!",
				input.SumpPHTarget, quenchTempF, yEqPH6))
		}
	}
	if model.IsSolidDirtyFuel(input.FuelType) {
		warnings = append(warnings, fmt.Sprintf("TAR & HEAVY FLY-ASH FOULING GUARD (%s): Coal, peat/turf, and ag-biomass emit sticky phenolic/coal tars and 8-20%% fly ash that plug fine packing — install a hot (>750 C) secondary-air masonry smoke-burner/afterburner throat ahead of Stage 1 and skim tar/ash from Sump Pool #1.", input.FuelType))
	}
	if input.ExcessAirFraction <= 0.20 {
		warnings = append(warnings, "REDUCTION CARBON MONOXIDE (CO) LIFE-SAFETY WARNING: Sub-stoichiometric reduction stages generate 10,000-50,000 ppm (1-5%) unburned CO (NIOSH IDLH = 1,200 ppm). Wet scrubbers absorb ~0% of insoluble CO while quenching exhaust to ~165-184 F (extinguishing chimney-top flame burnout and thermal plume buoyancy) — site strictly outdoors with vertical stack termination above rooflines, use >750 C pre-quench secondary-air oxidation outside heavy reduction waves, and operate calibrated CO alarms.")
	}
	if input.PeakExitTempF > 1650.0 {
		clearIDIn := ductDiam.Inches()
		outerShellODIn := clearIDIn + 5.0
		warnings = append(warnings, fmt.Sprintf("REFRACTORY HOT-DUCT CLEAR-ID REQUIREMENT (%.0f F INLET): Bare 14-ga 316L stainless loses structural strength and oxidizes rapidly above 1,600-1,700 F (solidus-liquidus 2,550-2,615 F) — line the kiln-to-Stage-1 transition flue and bypass tee with >=2.5\" insulating firebrick (IFB) or castable refractory up to the wetted quench zone, maintaining >=%.1f\" CLEAR INSIDE BORE (requires >=%.1f\" outer steel casing OD; NEVER line 2.5\" refractory inside a %.1f\" pipe or the bore chokes and dP spikes >300x!).",
			input.PeakExitTempF, clearIDIn, outerShellODIn, clearIDIn))
	}
	if blowerRes.ColdStartupShaftPowerHP > blowerRes.RecommendedMotorHP {
		warnings = append(warnings, fmt.Sprintf("COLD-AIR STARTUP DENSITY OVERLOAD GUARD: Cold dry ambient air at light-off requires %.2f BHP at full RPM (vs %.2f BHP on hot %.0f F humid gas, %.2f HP motor) — limit VFD frequency <=75%% Hz (or throttle blast gate) until quench gas warms above 150 F.",
			blowerRes.ColdStartupShaftPowerHP, blowerRes.ShaftPowerHP, quenchRes.OutletTemp.Fahrenheit(), blowerRes.RecommendedMotorHP))
	}

	emissions := ComputeStackEmissionsSummary(input, quenchedGas, outletGas, venturiRes, packedRes)

	notes := []string{
		fmt.Sprintf("Material boundary: Stage 1 Quench & Stage 2 Venturi fabricated in %s; Stage 3 Absorber in %s (protected by 200 F bypass interlock).", quenchRes.Material, packedRes.Material),
		fmt.Sprintf("Quench cools %.0f F flue gas to %.1f F adiabatic saturation (evaporating %.2f GPM; mode=%s header %.2f GPM max, %.2f GPM floor, %.2f GPM software trip / %s).",
			input.PeakExitTempF, quenchRes.OutletTemp.Fahrenheit(), quenchRes.EvaporatedWaterGPM,
			quenchRes.SprayHardware.SprayMode, quenchRes.SprayHardware.HeaderCapacityGPM,
			quenchRes.SprayHardware.FloorSprayGPM, quenchRes.SprayHardware.SoftwareTripGPM, quenchRes.SprayHardware.FormatSwitchShort()),
		fmt.Sprintf("Venturi (%s, d_32=%.1f um, l_t=%.2f, u_d*=%.2f, f_film=%.0f%% -> (L/G)_core=%.5f) achieves EPA-600/2-77-172 Eq. 5-45 finite-throat d50 = %.2f um (NaCl fume: %.1f%% realistic [%.1f-%.1f%% PSD; %.1f%% zero-film Eq. 5-45 ceiling at d50=%.2f um]) / %.2f um (mineral ash: %.1f%% [%.1f%% zero-film]) / %.2f um (wood-smoke soot, Eq. 5-45 no f: %.1f%% [%.1f%% MOUDI low; %.1f%% zero-film]) at %.2f inWC pressure drop (Note: zero-film Eq. 5-45 predicts cut diameters ~20%% smaller than measured in Parker, Le & Calvert 1982 & Rudnick et al. 1986 pilot tests).",
			venturiRes.AtomizationMode, venturiRes.DropletDiameter.Microns(), venturiRes.DimensionlessThroatLength, venturiRes.DropletAccelBeta,
			venturiRes.WallFilmFraction*100.0, venturiRes.CoreLGRatio,
			venturiRes.CutDiameterD50Microns, venturiRes.OverallNaClFumeEfficiency*100.0, venturiRes.NaClCaptureLowEfficiency*100.0, venturiRes.NaClCaptureHighEfficiency*100.0,
			venturiRes.ZeroFilmNaClEfficiency*100.0, venturiRes.ZeroFilmCutDiameterD50Microns,
			venturiRes.WoodAshCutDiameterD50Microns, venturiRes.OverallWoodAshEfficiency*100.0, venturiRes.ZeroFilmWoodAshEfficiency*100.0,
			venturiRes.WoodSmokeCutDiameterD50Microns, venturiRes.OverallWoodSmokePM25Efficiency*100.0, venturiRes.WoodSmokeCaptureKleemanLowEfficiency*100.0, venturiRes.ZeroFilmWoodSmokeEfficiency*100.0, venturiRes.PressureDropInWC),
		func() string {
			preNote := ""
			if input.CreditUpstreamHClPreScrub {
				preNote = fmt.Sprintf("; Stage 2 unvalidated throat pre-scrub estimate ~%.0f%% credited", packedRes.UpstreamHClPreScrubEfficiency*100.0)
			}
			return fmt.Sprintf("Packed bed operates at %.1f%% of %s flooding (D/d_p=%.1f, liquid flux %.1f vs %.1f m^3/(m^2*h) Perry's Table 14-16 MWR, Onda a_w/a_t=%.0f%%, basis=%s, HTU=%.2f m [Billet-Schultes 1999 25mm PP Pall HTU=%.2f m]) with %.2f%% HCl removal (salting-window time-avg %.1f ppm out / %.2f g/hr; Onda central/+30%% maldistribution band %.1f-%.1f ppm%s; %.2f kg/hr NaHCO3 at pH %.1f).",
				packedRes.PercentOfFlood, packedRes.FloodingBasis, packedRes.ColumnToPackingRatio,
				packedRes.LiquidFluxM3M2Hr, packedRes.PerrysMWRM3M2Hr,
				packedRes.WettedAreaFraction*100.0, packedRes.HTUBasis, float64(packedRes.HTU), float64(packedRes.HTUBilletSchultes),
				packedRes.HClRemovalEfficiency*100.0, packedRes.HClOutletPPM, emissions.Active.HClStackGramsPerHr,
				packedRes.HClOutletCentralPPM, packedRes.HClOutletPlus30PPM, preNote,
				packedRes.NaHCO3ConsumptionKgPerHr, packedRes.SumpPH)
		}(),
		fmt.Sprintf("ID Blower delivers %.0f ACFM at %.2f inWC hot-gas static pressure (%.1f inWC standard air @ 0.075 lb/ft^3 per AMCA 210 / FE-1600; %.2f shaft HP -> %.2f HP NEMA motor).",
			blowerRes.FlowACFM, blowerRes.TotalStaticPressureInWC, blowerRes.StandardAirStaticPressureInWC, blowerRes.ShaftPowerHP, blowerRes.RecommendedMotorHP),
	}
	if emissions.SaltFeedLbsPerHr > 0 {
		notes = append(notes,
			fmt.Sprintf("Stack mass emissions (salting-window time average, %.1f dscm/hr dry @ 20 C, 101.325 kPa): active %.0f/%.0f split -> HCl %.2f g/hr (%.1f mg/dscm, %.2f ppm wet), NaCl fume %.1f g/hr (%.0f mg/dscm [%.1f g/hr zero-film]); 90/10 bound -> HCl %.2f g/hr (%.1f mg/dscm), NaCl fume %.1f g/hr (%.0f mg/dscm); 96/4 bound -> HCl %.2f g/hr (%.1f mg/dscm), NaCl fume %.1f g/hr (%.0f mg/dscm).",
				emissions.DryStandardFlowDSCMPerHr,
				emissions.Active.NaClFumeFraction*100.0, emissions.Active.HClFraction*100.0,
				emissions.Active.HClStackGramsPerHr, emissions.Active.HClStackMgPerDSCM, emissions.Active.HClStackPPM,
				emissions.Active.NaClFumeStackGramsPerHr, emissions.Active.NaClFumeStackMgPerDSCM, emissions.Active.ZeroFilmNaClStackGramsPerHr,
				emissions.Bound90_10.HClStackGramsPerHr, emissions.Bound90_10.HClStackMgPerDSCM,
				emissions.Bound90_10.NaClFumeStackGramsPerHr, emissions.Bound90_10.NaClFumeStackMgPerDSCM,
				emissions.Bound96_4.HClStackGramsPerHr, emissions.Bound96_4.HClStackMgPerDSCM,
				emissions.Bound96_4.NaClFumeStackGramsPerHr, emissions.Bound96_4.NaClFumeStackMgPerDSCM),
			emissions.ResearchNote,
		)
	}

	return model.ScrubberDesign{
		Input:       input,
		InletGas:    inletGas,
		QuenchedGas: quenchedGas,
		OutletGas:   outletGas,
		Quench:      quenchRes,
		Venturi:     venturiRes,
		PackedBed:   packedRes,
		Blower:      blowerRes,
		Emissions:   emissions,
		Envelope:    envelope,
		Warnings:    warnings,
		Notes:       notes,
	}, nil
}

// ComputeStackEmissionsSummary calculates salting-window time-average and batch-packet transient
// stack mass emissions [g/hr and mg/dscm at 20 C, 101.325 kPa dry] for the active partition as well
// as the 90/10 and 96/4 empirical studio salt-kiln bounds (D13). Opacity is intentionally omitted.
func ComputeStackEmissionsSummary(
	input model.DesignInput,
	quenchedGas model.GasComposition,
	outletGas model.GasComposition,
	venturi model.VenturiResult,
	packed model.PackedBedResult,
) model.StackEmissionsSummary {
	const (
		rGasJPerMolK = 8.314462618
		tStdK        = 293.15 // 20 C EPA Method 5 / Method 26 dry standard reference temperature
		pStdPa       = 101325.0
	)
	nOutMolS := outletGas.MolarFlowMolPerSec
	yH2O := math.Min(0.999, math.Max(0, outletGas.H2O))
	nDryMolS := nOutMolS * (1.0 - yH2O)
	dscmPerHr := (nDryMolS * rGasJPerMolK * tStdK / pStdPa) * 3600.0
	var dryO2Pct float64
	if 1.0-yH2O > 1e-6 {
		dryO2Pct = (outletGas.O2 / (1.0 - yH2O)) * 100.0
	}

	saltRateLbsHr := input.EffectiveSaltRateLbsPerHr()
	if saltRateLbsHr <= 0 {
		return model.StackEmissionsSummary{
			AveragingBasis:           "salting-window time average",
			DryStandardFlowDSCMPerHr: dscmPerHr,
			DryOxygenPct:             dryO2Pct,
		}
	}

	combinedNaClEff, stage3PolishEff := ComputeCombinedNaClFumeCapture(input, quenchedGas, outletGas, venturi, packed, false)
	zeroFilmNaClEff, _ := ComputeCombinedNaClFumeCapture(input, quenchedGas, outletGas, venturi, packed, true)
	hclRemovalEff := math.Min(0.999999, math.Max(0, packed.HClRemovalEfficiency))

	saltGramsPerHr := float64(model.LbsPerHrToKgPerSec(saltRateLbsHr)) * 3600.0 * 1000.0
	saltMolsPerHr := saltGramsPerHr / (naclMWKgPerMol * 1000.0)
	// Use pre-absorption quenchedGas molar flow for inlet PPM and post-absorption outletGas
	// molar flow for stack PPM so both match PackedBed.HClInletPPM and OutletGas.HCl*1e6.
	nGasInForPPM := quenchedGas.MolarFlowMolPerSec
	if nGasInForPPM <= 0 {
		nGasInForPPM = outletGas.MolarFlowMolPerSec
	}
	nGasOutForPPM := outletGas.MolarFlowMolPerSec
	if nGasOutForPPM <= 0 {
		nGasOutForPPM = nGasInForPPM
	}

	evalBound := func(label string, fHCl, fFume, fRet float64) model.SaltPartitionEmissionBound {
		hclInGHr := saltMolsPerHr * fHCl * (hclMWKgPerMol * 1000.0)
		hclStackGHr := hclInGHr * (1.0 - hclRemovalEff)
		var hclInPPM, hclOutPPM, hclMgDSCM float64
		if nGasInForPPM > 0 {
			nHClMolS := (saltMolsPerHr * fHCl) / 3600.0
			hclInPPM = (nHClMolS / nGasInForPPM) * 1e6
			hclOutPPM = (nHClMolS * (1.0 - hclRemovalEff) / nGasOutForPPM) * 1e6
		}
		if dscmPerHr > 0 {
			hclMgDSCM = (hclStackGHr * 1000.0) / dscmPerHr
		}
		fumeInGHr := saltGramsPerHr * fFume
		fumeStackGHr := fumeInGHr * (1.0 - combinedNaClEff)
		zeroFilmStackGHr := fumeInGHr * (1.0 - zeroFilmNaClEff)
		var fumeMgDSCM, zeroFilmMgDSCM float64
		if dscmPerHr > 0 {
			fumeMgDSCM = (fumeStackGHr * 1000.0) / dscmPerHr
			zeroFilmMgDSCM = (zeroFilmStackGHr * 1000.0) / dscmPerHr
		}
		return model.SaltPartitionEmissionBound{
			Label:                        label,
			HClFraction:                  fHCl,
			NaClFumeFraction:             fFume,
			RetainedFraction:             fRet,
			HClInletGramsPerHr:           hclInGHr,
			HClInletPPM:                  hclInPPM,
			HClStackGramsPerHr:           hclStackGHr,
			HClStackMgPerDSCM:            hclMgDSCM,
			HClStackPPM:                  hclOutPPM,
			NaClFumeInletGramsPerHr:      fumeInGHr,
			NaClFumeTotalCaptureFraction: combinedNaClEff,
			NaClFumeStackGramsPerHr:      fumeStackGHr,
			NaClFumeStackMgPerDSCM:       fumeMgDSCM,
			ZeroFilmNaClStackGramsPerHr:  zeroFilmStackGHr,
			ZeroFilmNaClStackMgPerDSCM:   zeroFilmMgDSCM,
		}
	}

	fHClAct, fFumeAct, fRetAct := input.EffectiveChlorineSplit()
	rem := math.Max(0, 1.0-fRetAct)
	activeBound := evalBound(fmt.Sprintf("%.0f/%.0f active split", fFumeAct*100.0, fHClAct*100.0), fHClAct, fFumeAct, fRetAct)
	bound90 := evalBound("90% NaCl fume / 10% HCl seasoned default", model.DefaultSaltToHClFraction*rem, model.DefaultSaltToFumeFraction*rem, fRetAct)
	bound96 := evalBound("96% NaCl fume / 4% HCl high-fume bound", model.HighFumeSaltToHClFraction*rem, model.HighFumeSaltToFumeFraction*rem, fRetAct)
	bound75 := evalBound("75% NaCl fume / 25% HCl unseasoned new-firebrick bound", model.UnseasonedBrickSaltToHClFraction*rem, model.UnseasonedBrickSaltToFumeFraction*rem, fRetAct)

	peakMult := 1.0
	if input.SaltChargeMassLbs > 0 && input.SaltChargeIntervalMin > 0 {
		// Radiative + convective vaporization of a ~0.5 lb (227 g) NaCl packet at 2400 F (1589 K):
		// NIST-JANAF enthalpy demand ~1,054 kJ divided by blackbody firebox radiant flux (79-147 kW/m^2
		// onto a 1350-1475 K molten salt pool across 0.04-0.06 m^2) yields a 2.0-5.6 min (~5.0 min upper)
		// volatilization window.
		peakMult = math.Min(4.0, math.Max(1.25, input.SaltChargeIntervalMin/5.0))
	}

	return model.StackEmissionsSummary{
		AveragingBasis:                "salting-window time average",
		SaltFeedLbsPerHr:              saltRateLbsHr,
		TotalSaltLbs:                  input.EffectiveTotalSaltLbs(model.DefaultSaltingWindowHours),
		SaltingWindowHours:            input.EffectiveSaltingWindowHours(model.DefaultSaltingWindowHours),
		SaltingStartCone:              input.SaltingStartCone,
		DryStandardFlowDSCMPerHr:      dscmPerHr,
		DryOxygenPct:                  dryO2Pct,
		Stage3NaClPolishingEfficiency: stage3PolishEff,
		Active:                        activeBound,
		Bound90_10:                    bound90,
		Bound96_4:                     bound96,
		Bound75_25:                    bound75,
		BatchChargePeakMultiplier:     peakMult,
		PeakHClStackGramsPerHr:        activeBound.HClStackGramsPerHr * peakMult,
		PeakNaClFumeStackGramsPerHr:   activeBound.NaClFumeStackGramsPerHr * peakMult,
		ResearchNote:                  StudioSaltKilnResearchNote,
	}
}

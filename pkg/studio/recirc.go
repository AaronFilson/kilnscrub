package studio

import (
	"fmt"
	"math"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
)

// Kiln firing thermal/evaporative load factors integrating water-smoking -> bisque -> high-fire
// soak schedules (F. L. Olsen, The Kiln Book, 4th Ed., 2010; D. Rhodes, Kilns, 3rd Ed.).
const (
	StandardKilnFiringLoadFactor = 0.62 // Time-averaged thermal/evaporative load over a 10-16 hr Cone 6-11 cycle
	FastFireKilnFiringLoadFactor = 0.72 // Time-averaged thermal/evaporative load over a <= 4 hr fast-fire wood cycle
)

// EffectiveFiringLoadFactor returns the time-averaged thermal and evaporative load fraction
// across the full firing duration for input.
func EffectiveFiringLoadFactor(input model.DesignInput) float64 {
	if scrubber.FastFireThermalMultiplier(input) > 1.5 {
		return FastFireKilnFiringLoadFactor
	}
	return StandardKilnFiringLoadFactor
}

// RecirculationPlan models closed-loop aqueous sump chemistry across a firing,
// water conservation vs once-through scrubbing, bulk 15-lb/50-lb baking soda sizing
// for the active peak salting window, dissolved-solids TDS accumulation, and exact
// field dump triggers (brine hydrometer SG, pH, ash depth, and IPC 702.5 <=140 F rule).
type RecirculationPlan struct {
	SumpVolumeGal              float64  `json:"sump_volume_gal"`
	OnceThroughWaterGal        float64  `json:"once_through_water_gal"`
	RecircMakeupWaterGal       float64  `json:"recirc_makeup_water_gal"`
	WaterSavedPct              float64  `json:"water_saved_pct"`
	SaltingHours               float64  `json:"salting_hours"`
	HClNeutralizedLbs          float64  `json:"hcl_neutralized_lbs"`
	BakingSodaLbsPerFiring     float64  `json:"baking_soda_lbs_per_firing"`
	BakingSoda15LbBags         int      `json:"baking_soda_15lb_bags"`
	BakingSoda50LbSacks        int      `json:"baking_soda_50lb_sacks"`
	InitialChargeLbs           float64  `json:"initial_charge_lbs"`
	EndOfFiringTDSGL           float64  `json:"end_of_firing_tds_g_l"`
	DumpTDSLimitGL             float64  `json:"dump_tds_limit_g_l"`
	DumpSpecificGravity        float64  `json:"dump_specific_gravity"`
	FiringsBeforeFullDump      int      `json:"firings_before_full_dump"`
	TopUpSodaLbsBetweenFirings float64  `json:"top_up_soda_lbs_between_firings"`
	EvaporatedWaterGal         float64  `json:"evaporated_water_gal"`
	TotalFiringWaterLiters     float64  `json:"total_firing_water_liters"`
	ReferenceDrumLiters        float64  `json:"reference_drum_liters"`
	FitsSingle200LDrum         bool     `json:"fits_single_200l_drum"`
	MidFiringDrumRefills       int      `json:"mid_firing_drum_refills"`
	DrumRefillIntervalHours    float64  `json:"drum_refill_interval_hours"`
	DrumRefillAlert            string   `json:"drum_refill_alert"`
	DumpTriggers               []string `json:"dump_triggers"`
	ScheduleSteps              []string `json:"schedule_steps"`
	Summary                    string   `json:"summary"`
}

func workingSumpVolumeGal(cots COTSSummary, design model.ScrubberDesign) float64 {
	// Derive working liquid fill (~80% of selected drum/tank capacity) from selected COTS sump.
	switch cots.SumpTank.SKU {
	case "ULINE-S-16913":
		return 24.0 // 30-gal drum working fill
	case "ULINE-S-10757":
		return 45.0 // 55-gal drum working fill
	case "USPLASTIC-100T":
		return 85.0 // 100-gal tank working fill
	case "DLX-SUMP-SLOPED-35":
		return 28.0 // 35-gal Deluxe sloped-bottom baffled sump working fill
	case "DLX-SUMP-SLOPED-60":
		return 48.0 // 60-gal Deluxe sloped-bottom baffled sump working fill
	case "DLX-SUMP-SLOPED-110":
		return 90.0 // 110-gal Deluxe sloped-bottom baffled sump working fill
	case "LOCAL-BRICK-SUMP":
		return 55.0 // brick baffled settling sump (~208 L) working fill
	case "LOCAL-DUAL-SUMP-POOL":
		return 95.0 // dual ground-level brick sump pools (~360 L) working fill for zero-pump co-current scrubber
	default:
		gal := float64(design.PackedBed.SumpVolume) / model.CubicMetersPerUSGallon
		return round1(math.Max(25.0, gal))
	}
}

// BuildRecirculationPlan computes closed-loop sump water savings, peak-window baking soda
// dosing, dissolved NaCl+NaHCO3 TDS accumulation, and multi-firing dump schedule.
func BuildRecirculationPlan(project StudioProject, design model.ScrubberDesign, cots COTSSummary) RecirculationPlan {
	p := project.Normalize()
	const (
		dumpTDSLimitGL      = 150.0 // g/L safe operating ceiling (well below 360 g/L NaCl saturation)
		dumpSpecificGravity = 1.100 // 150 g/L NaCl at 20 C: rho_20 = 1.0978 g/cm^3 -> SG_20/20 = 1.100 (CRC Handbook 104th Ed.; 1.105 is 157.5 g/L)
		hclMWKgPerMol       = model.HClMWKgPerMol
		naclMWGPerMol       = model.NaClMWKgPerMol * 1000.0
		nahco3MWGPerMol     = model.NaHCO3MWKgPerMol * 1000.0
	)

	sumpGal := workingSumpVolumeGal(cots, design)
	if !p.SharedBaffledSump {
		// Dual-sump arrangement holds extra working volume (~1.6x single sump).
		sumpGal = round1(sumpGal * 1.6)
	}
	sumpLiters := sumpGal * 3.785411784

	saltingHrs := p.EffectiveSaltingHours()
	firingHrs := p.FiringDurationHours
	so2ActiveHrs := firingHrs * 0.85

	// HCl neutralized during active peak salting, plus SO2 neutralized across the full firing
	// for solid sulfur-bearing fuels (coal, peat, ag-biomass).
	const so2MWKgPerMol = model.SO2MWKgPerMol
	nHClRemovedMolS := design.QuenchedGas.MolarFlowMolPerSec * design.QuenchedGas.HCl * design.PackedBed.HClRemovalEfficiency
	nSO2RemovedMolS := design.QuenchedGas.MolarFlowMolPerSec * design.QuenchedGas.SO2 * design.PackedBed.SO2RemovalEfficiency
	hclNeutralizedKg := nHClRemovedMolS * hclMWKgPerMol * 3600.0 * saltingHrs
	hclNeutralizedLbs := round2(hclNeutralizedKg / model.KgPerLb)
	so2NeutralizedKg := nSO2RemovedMolS * so2MWKgPerMol * 3600.0 * so2ActiveHrs
	so2NeutralizedLbs := round2(so2NeutralizedKg / model.KgPerLb)
	hasHCl := saltingHrs > 0 && hclNeutralizedLbs > 0
	hasSO2 := design.PackedBed.SO2InletPPM > 0 && nSO2RemovedMolS > 0

	nahco3HClKg := design.PackedBed.NaHCO3HClKgPerHr * saltingHrs
	nahco3SO2Kg := design.PackedBed.NaHCO3SO2KgPerHr * so2ActiveHrs
	nahco3Kg := nahco3HClKg + nahco3SO2Kg
	if design.PackedBed.NaHCO3HClKgPerHr == 0 && design.PackedBed.NaHCO3SO2KgPerHr == 0 && design.PackedBed.NaHCO3ConsumptionKgPerHr > 0 {
		// Fallback for synthetic test fixtures that only populate NaHCO3ConsumptionKgPerHr.
		hrs := saltingHrs
		if hrs <= 0 && nSO2RemovedMolS > 0 {
			hrs = so2ActiveHrs
		}
		nahco3Kg = design.PackedBed.NaHCO3ConsumptionKgPerHr * hrs
	}
	bakingSodaLbs := round1(nahco3Kg / model.KgPerLb)
	bags15 := 0
	sacks50 := 0
	if bakingSodaLbs > 0 {
		bags15 = int(math.Ceil(bakingSodaLbs / 15.0))
		sacks50 = int(math.Ceil(bakingSodaLbs / 50.0))
	}

	initialChargeLbs := 0.0
	if bakingSodaLbs > 0 {
		// Pre-charge sump to pH 8.0-8.5 (~35% of firing demand, min 2.5 lbs when total >= 2.5 lbs,
		// capped at total firing demand & 0.12 lb/gal solubility comfort so initialCharge never exceeds bakingSodaLbs).
		targetInit := math.Min(bakingSodaLbs*0.35, sumpGal*0.12)
		if targetInit < 2.5 {
			targetInit = math.Min(bakingSodaLbs, math.Min(2.5, sumpGal*0.12))
		}
		initialChargeLbs = round1(targetInit)
	}

	// Dissolved-solids TDS increase per firing [g/L]:
	//   HCl + NaHCO3 -> NaCl(aq) + H2O + CO2(g)
	//   Condensable NaCl fume partitioned in the kiln (fFume) and captured in Stage 2 -> NaCl(aq)
	//   SO2 + 2 NaHCO3 -> Na2SO3(aq) + H2O + 2 CO2(g)
	// Plus 15% unreacted NaHCO3 buffer and soluble wood/coal/peat ash salts.
	const na2so3MWGPerMol = model.Na2SO3MWKgPerMol * 1000.0
	saltRateLbsHr := design.Input.EffectiveSaltRateLbsPerHr()
	fHCl, fFume, _ := design.Input.EffectiveChlorineSplit()
	capturedFumeMolS := 0.0
	if saltRateLbsHr > 0 && fFume > 0 {
		totalSaltMolS := float64(model.LbsPerHrToKgPerSec(saltRateLbsHr)) / 0.0584428
		fumeEff := design.Emissions.Active.NaClFumeTotalCaptureFraction
		if fumeEff <= 0 {
			fumeEff = design.Venturi.OverallNaClFumeEfficiency
		}
		if fumeEff <= 0 {
			fumeEff = 0.70
		}
		capturedFumeMolS = totalSaltMolS * fFume * fumeEff
	}
	naclGrams := (nHClRemovedMolS + capturedFumeMolS) * 3600.0 * saltingHrs * naclMWGPerMol
	na2so3Grams := nSO2RemovedMolS * 3600.0 * so2ActiveHrs * na2so3MWGPerMol
	stoichNaHCO3Grams := (nHClRemovedMolS*3600.0*saltingHrs + 2.0*nSO2RemovedMolS*3600.0*so2ActiveHrs) * nahco3MWGPerMol
	excessNaHCO3Grams := math.Max(0.0, nahco3Kg*1000.0-stoichNaHCO3Grams)

	solubleAshGrams := 35.0 // minor combustion / soda dust baseline
	isWood := design.Input.FuelType == model.FuelWood || design.Input.FuelType == model.FuelWoodSalt
	isDirtySolid := model.IsSolidDirtyFuel(design.Input.FuelType)
	if isDirtySolid {
		solubleAshGrams = 30.0 * firingHrs // heavier soluble mineral / sulfate fly-ash carryover
	} else if isWood {
		solubleAshGrams = 18.0 * firingHrs // ~18 g/hr soluble K2CO3/wood-ash minerals
	} else if p.VaporGlazeMode == VaporGlazeSoda {
		solubleAshGrams = 32.0 * firingHrs // airborne Na2CO3 vapor glaze carryover
	}

	endTDSGL := round1((naclGrams + na2so3Grams + excessNaHCO3Grams + solubleAshGrams) / math.Max(sumpLiters, 1.0))

	// Firings before full dump: governed by TDS ceiling (150 g/L / SG 1.100) AND ash-sludge hygiene limit.
	maxHygieneFirings := 10
	if isDirtySolid {
		maxHygieneFirings = 4
	} else if isWood {
		maxHygieneFirings = 6
	} else if p.VaporGlazeMode == VaporGlazeSoda {
		maxHygieneFirings = 8
	}
	firingsBeforeDump := maxHygieneFirings
	if endTDSGL > 0.1 {
		tdsFirings := int(math.Floor(dumpTDSLimitGL / endTDSGL))
		if tdsFirings < firingsBeforeDump {
			firingsBeforeDump = tdsFirings
		}
	}
	if firingsBeforeDump < 1 {
		firingsBeforeDump = 1
	}

	// Water conservation comparison: once-through spray (quench + venturi without recirculation)
	// vs closed-loop recirculation (evaporative makeup + amortized sump fill/dump per firing).
	evapGPM := design.Quench.EvaporatedWaterGPM
	quenchSprayGPM := design.Quench.TotalSprayWaterGPM
	venturiGPM := design.Venturi.LiquidFlowGPM
	onceThroughGPM := quenchSprayGPM + venturiGPM
	if onceThroughGPM <= evapGPM*1.5 {
		onceThroughGPM = math.Max(quenchSprayGPM+venturiGPM, evapGPM*3.5)
	}
	loadFactor := EffectiveFiringLoadFactor(design.Input)
	onceThroughGal := round1(onceThroughGPM * 60.0 * firingHrs * loadFactor)
	evapMakeupGal := evapGPM * 60.0 * firingHrs * loadFactor
	if p.IsDeluxe() && (p.DeluxeStage1HeatRecovery || p.DeluxeCondensingReclaimer) {
		eco := computeDeluxeEcoPhysics(p, design)
		evapMakeupGal = evapMakeupGal * (1.0 - eco.waterSavedFrac)
	}
	amortizedDumpGal := sumpGal / float64(firingsBeforeDump)
	recircMakeupGal := round1(evapMakeupGal + amortizedDumpGal)
	evapMakeupGalRounded := round1(evapMakeupGal)

	// 200 L (~52.83 US gal) studio drum mid-firing refill check:
	// A standard 200 L / 55 gal drum requires a >= 50 L (~13 gal) pump-suction heel to prevent
	// submersible/mag-drive cavitation, leaving 150 L (~39.6 gal) safe evaporative drawdown per fill.
	const (
		litersPerUSGal    = 3.785411784
		refDrumLiters     = 200.0
		safeDrumDrawdownL = 150.0
	)
	evapLiters := evapMakeupGal * litersPerUSGal
	totalFiringWaterL := round1(recircMakeupGal * litersPerUSGal)
	// Mid-firing refills depend strictly on mid-firing evaporative drawdown vs 150 L usable heel
	// (post-firing sump dump/refill occurs after cooldown, not mid-firing).
	fitsSingle200L := evapLiters <= safeDrumDrawdownL
	midFiringRefills := 0
	refillIntervalHrs := 0.0
	var drumRefillAlert string
	if fitsSingle200L {
		drumRefillAlert = fmt.Sprintf(
			"SINGLE 200 L (55 GAL) DRUM SUFFICIENT (0 MID-FIRING REFILLS): Evaporates ~%.0f L (%.1f gal) over %.1f hrs (total budget ~%.0f L w/ post-firing sump amortization), preserving >=50 L pump-suction heel against cavitation.",
			evapLiters, evapMakeupGalRounded, firingHrs, totalFiringWaterL,
		)
	} else {
		excessL := evapLiters - safeDrumDrawdownL
		midFiringRefills = int(math.Ceil(excessL / safeDrumDrawdownL))
		if midFiringRefills < 1 {
			midFiringRefills = 1
		}
		refillIntervalHrs = round1(firingHrs / float64(midFiringRefills+1))
		recTankL := math.Ceil((evapLiters+60.0)/100.0) * 100.0
		drumRefillAlert = fmt.Sprintf(
			"MID-FIRING DRUM REFILL ALERT (%d× REFILLS REQUIRED): Firing evaporates ~%.0f L (%.1f gal; ~%.0f L total budget) over %.1f hrs vs 150 L safe drawdown in a 200 L (55 gal) drum — you WILL refill a single 200 L drum %d× mid-firing (every ~%.1f hrs), or plumb an automatic float valve / %.0f L reservoir!",
			midFiringRefills, evapLiters, evapMakeupGalRounded, totalFiringWaterL, firingHrs, midFiringRefills, refillIntervalHrs, recTankL,
		)
	}

	waterSavedPct := 0.0
	if onceThroughGal > 0 {
		waterSavedPct = round1(math.Max(0.0, math.Min(98.0, (1.0-recircMakeupGal/onceThroughGal)*100.0)))
	}

	var dumpTriggers []string
	if hasHCl || hasSO2 {
		dumpTriggers = []string{
			fmt.Sprintf("Brine Hydrometer >= %.3f SG (~%.0f g/L dissolved NaCl/Na2SO3/NaHCO3 — verifiable in 10 seconds with a $12 brine hydrometer)", dumpSpecificGravity, dumpTDSLimitGL),
			fmt.Sprintf("Calculated dissolved TDS >= %.0f g/L (below 360 g/L NaCl saturation so salt never crystallizes inside pump or nozzles)", dumpTDSLimitGL),
			"Sump pH stays < 7.0 after stirring in scheduled baking soda top-up (alkalinity buffer exhausted)",
			"Settled wood-ash / silica sludge depth exceeds 3–4\" in the baffled settling compartment",
		}
		if saltRateLbsHr > 0 && fHCl < 0.50 {
			dumpTriggers = append(dumpTriggers, fmt.Sprintf("ALKALI RESERVE CAUTION (SaltToHClFraction=%.0f%% < 50%%): Stage >=75%%–100%% stoichiometric NaHCO3 reserve bags on site because kiln moisture swings can hydrolyze more salt into HCl than assumed!", fHCl*100.0))
		}
	} else if p.VaporGlazeMode == VaporGlazeSoda {
		dumpTriggers = []string{
			"CAUSTIC SODA-KILN SUMP CHECK (pH > 9.5–11.5): Unreacted Na2CO3/NaOH vapor carryover drives sump pH strongly alkaline — neutralize down to pH 6.5–8.5 with food-grade citric acid or white vinegar (do NOT add baking soda to a caustic sump!)",
			"Settled fly-ash / glaze-fume sludge depth exceeds 3–4\" in the baffled settling compartment",
			"Conductivity / TDS exceeds 50 g/L or foaming occurs in the recirculation pump",
		}
	} else {
		dumpTriggers = []string{
			"ZERO-SALT WOOD/GAS SLUDGE & TAR TRIGGER (Note: Brine hydrometer SG 1.100 does NOT apply at 0 salt!): Dump/clean when settled charcoal/ash mud exceeds 3\" or dark pyroligneous tar discolors & foams the sump",
			"Pyroligneous Wood-Acid pH Drop (< 7.0): Hardwood acetic/formic acid vapors + 15% CO2 acidify unbuffered water to pH ~3.8 — buffer with ~0.5–1.0 kg leached hardwood ash or 0.5 lb baking soda to hold pH 7.5–8.5",
		}
	}
	dumpTriggers = append(dumpTriggers,
		"MANDATORY POTW PRETREATMENT & HEAVY-METAL RULE (40 CFR 403.5 federal floor pH >= 5.0; typical local POTW pH 6.5–8.5; IPC 702.5 drain <= 140 F): Cool <= 140 F (60 C), confirm pH 6.5–8.5, and DO NOT discharge untested salt/glaze/coal brine to a septic system or sanitary sewer without local POTW approval & dissolved heavy-metal (Cu, Cr, Co, Pb, Cd, Zn, Ba) / chloride assay (100 um filter bags remove 0% of dissolved metal chlorides!).",
	)

	var sackNote string
	if bakingSodaLbs > 50.0 {
		sackNote = fmt.Sprintf("needs %d × 50 lb sacks per firing", sacks50)
	} else if bakingSodaLbs > 0 {
		sackNote = fmt.Sprintf("1 × 50 lb sack covers ~%d firings", maxInt(1, int(math.Floor(50.0/bakingSodaLbs))))
	}

	var steps []string
	if bakingSodaLbs > 0 {
		step2 := fmt.Sprintf("2. Peak Salting Window (%.1f hrs): Dose remaining ~%.1f lbs baking soda gradually over the %.1f-hr salting window (%.1f lbs total -> %d × 15 lb bulk bag; %s).",
			saltingHrs, round1(math.Max(0.0, bakingSodaLbs-initialChargeLbs)), saltingHrs, bakingSodaLbs, bags15, sackNote)
		nextFiringKind := "salt"
		if !hasHCl && hasSO2 {
			step2 = fmt.Sprintf("2. Continuous SO2 Neutralization (%.1f hrs): Dose remaining ~%.1f lbs baking soda steadily across the %.1f-hr firing (%.1f lbs total -> %d × 15 lb bulk bag; %s).",
				firingHrs, round1(math.Max(0.0, bakingSodaLbs-initialChargeLbs)), firingHrs, bakingSodaLbs, bags15, sackNote)
			nextFiringKind = "solid-fuel"
		} else if hasHCl && hasSO2 {
			step2 = fmt.Sprintf("2. Combined Acid Neutralization (%.1f hr salting + %.1f hr SO2): Dose remaining ~%.1f lbs baking soda across the firing and peak salting window (%.1f lbs total -> %d × 15 lb bulk bag; %s).",
				saltingHrs, firingHrs, round1(math.Max(0.0, bakingSodaLbs-initialChargeLbs)), bakingSodaLbs, bags15, sackNote)
			nextFiringKind = "salt/solid-fuel"
		}
		steps = []string{
			fmt.Sprintf("1. Pre-Firing Charge: Fill baffled sump to %.0f gal working level and dissolve %.1f lbs initial baking soda buffer (target pH 8.0–8.5).", sumpGal, initialChargeLbs),
			step2,
			fmt.Sprintf("3. Evaporative Makeup: Potable water (via IPC 608 Air Gap / ASSE 1013 RPZ) automatically replaces ~%.0f gal evaporated steam over the %.0f-hr firing — saving %.1f%% water vs once-through (%.0f gal -> %.0f gal).",
				evapMakeupGal, firingHrs, waterSavedPct, onceThroughGal, recircMakeupGal),
			fmt.Sprintf("4. Between-Firing Reuse: Leave cooled neutral brine in sump for up to %d firing(s) (~%.1f g/L TDS added per firing); skim/strain ash basket and top up %.1f lbs baking soda before the next %s firing.",
				firingsBeforeDump, endTDSGL, bakingSodaLbs, nextFiringKind),
			fmt.Sprintf("5. Full Dump & Pretreatment Disposal (every %d firing(s) or SG >= %.3f): Cool <= 140 F (IPC 702.5), confirm pH 6.5–8.5, strain ash sludge, verify local POTW dissolved heavy-metal & chloride limits (NEVER dump brine to septic!), and run 5-min fresh-water flush.",
				firingsBeforeDump, dumpSpecificGravity),
		}
	} else {
		bufferHint := "dose ~0.5 lb baking soda or 0.5–1 kg leached wood ash to buffer pyroligneous wood/CO2 acids to pH 8.0"
		if p.VaporGlazeMode == VaporGlazeSoda {
			bufferHint = "DO NOT pre-add baking soda — unreacted Na2CO3 soda fume raises sump pH to 10–11.5; neutralize down to pH 7.5–8.5 with citric acid/vinegar before disposal"
		}
		steps = []string{
			fmt.Sprintf("1. Pre-Firing Fill (%s mode, 0 ppm HCl): Fill baffled sump to %.0f gal with clean water (%s).", p.VaporGlazeMode, sumpGal, bufferHint),
			fmt.Sprintf("2. Closed-Loop Makeup & 200 L Drum Check: Replaces ~%.0f gal (~%.0f L) evaporated quench water over %.0f hrs (%s).",
				evapMakeupGal, evapLiters, firingHrs, drumRefillAlert),
			fmt.Sprintf("3. Multi-Firing Reuse: Reuse settled water for up to %d firings (~%.1f g/L dissolved ash/soda per firing), cleaning the pump strainer between firings.",
				firingsBeforeDump, endTDSGL),
			"4. Full Dump & Pretreatment Check: Cool <= 140 F (IPC 702.5), strain settled char/ash solids, confirm pH 6.5–8.5, and verify POTW local heavy-metal/glaze-fume rules (40 CFR 403.5) before disposal.",
		}
	}

	var summary string
	if bakingSodaLbs > 0 {
		if !hasHCl && hasSO2 {
			summary = fmt.Sprintf(
				"Closed-loop %.0f-gal baffled sump saves %.1f%% water vs once-through (%.0f gal makeup vs %.0f gal once-through). Neutralizing %.2f lbs SO2 across a %.1f-hr firing uses %.1f lbs bulk baking soda (%d × 15 lb bag; %s) and adds ~%.1f g/L TDS — reuse sump for up to %d firing(s) before full dump at SG >= %.3f (150 g/L).",
				sumpGal, waterSavedPct, recircMakeupGal, onceThroughGal, so2NeutralizedLbs, firingHrs,
				bakingSodaLbs, bags15, sackNote, endTDSGL, firingsBeforeDump, dumpSpecificGravity,
			)
		} else if hasHCl && hasSO2 {
			summary = fmt.Sprintf(
				"Closed-loop %.0f-gal baffled sump saves %.1f%% water vs once-through (%.0f gal makeup vs %.0f gal once-through). Neutralizing %.2f lbs HCl (%.1f-hr salting) + %.2f lbs SO2 (%.1f-hr firing) uses %.1f lbs bulk baking soda (%d × 15 lb bag; %s) and adds ~%.1f g/L TDS — reuse sump for up to %d firing(s) before full dump at SG >= %.3f (150 g/L).",
				sumpGal, waterSavedPct, recircMakeupGal, onceThroughGal, hclNeutralizedLbs, saltingHrs, so2NeutralizedLbs, firingHrs,
				bakingSodaLbs, bags15, sackNote, endTDSGL, firingsBeforeDump, dumpSpecificGravity,
			)
		} else {
			summary = fmt.Sprintf(
				"Closed-loop %.0f-gal baffled sump saves %.1f%% water vs once-through (%.0f gal makeup vs %.0f gal once-through). Neutralizing %.2f lbs HCl over a %.1f-hr salting window uses %.1f lbs bulk baking soda (%d × 15 lb bag; %s) and adds ~%.1f g/L TDS — reuse sump for up to %d firing(s) before full dump at SG >= %.3f (150 g/L).",
				sumpGal, waterSavedPct, recircMakeupGal, onceThroughGal, hclNeutralizedLbs, saltingHrs,
				bakingSodaLbs, bags15, sackNote, endTDSGL, firingsBeforeDump, dumpSpecificGravity,
			)
		}
	} else {
		summary = fmt.Sprintf(
			"Closed-loop %.0f-gal baffled sump saves %.1f%% water vs once-through (%.0f gal makeup vs %.0f gal once-through) with 0 lbs baking soda required (%s mode). Reuse settled sump water up to %d firings (~%.1f g/L dissolved solids/firing) before cooling <= 140 F and dumping.",
			sumpGal, waterSavedPct, recircMakeupGal, onceThroughGal, p.VaporGlazeMode, firingsBeforeDump, endTDSGL,
		)
	}

	return RecirculationPlan{
		SumpVolumeGal:              sumpGal,
		OnceThroughWaterGal:        onceThroughGal,
		RecircMakeupWaterGal:       recircMakeupGal,
		WaterSavedPct:              waterSavedPct,
		SaltingHours:               saltingHrs,
		HClNeutralizedLbs:          hclNeutralizedLbs,
		BakingSodaLbsPerFiring:     bakingSodaLbs,
		BakingSoda15LbBags:         bags15,
		BakingSoda50LbSacks:        sacks50,
		InitialChargeLbs:           initialChargeLbs,
		EndOfFiringTDSGL:           endTDSGL,
		DumpTDSLimitGL:             dumpTDSLimitGL,
		DumpSpecificGravity:        dumpSpecificGravity,
		FiringsBeforeFullDump:      firingsBeforeDump,
		TopUpSodaLbsBetweenFirings: bakingSodaLbs,
		EvaporatedWaterGal:         evapMakeupGalRounded,
		TotalFiringWaterLiters:     totalFiringWaterL,
		ReferenceDrumLiters:        refDrumLiters,
		FitsSingle200LDrum:         fitsSingle200L,
		MidFiringDrumRefills:       midFiringRefills,
		DrumRefillIntervalHours:    refillIntervalHrs,
		DrumRefillAlert:            drumRefillAlert,
		DumpTriggers:               dumpTriggers,
		ScheduleSteps:              steps,
		Summary:                    summary,
	}
}

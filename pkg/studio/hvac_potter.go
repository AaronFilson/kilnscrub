package studio

import (
	"fmt"
	"math"
	"strings"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
)

// BypassChimneySpec holds potter-specific high-temperature emergency bypass chimney
// and damper architecture parameters (ASHRAE Systems Ch. 35; NFPA 211 High-Heat >1,800 F;
// F. L. Olsen, The Kiln Book; Saint-Gobain Advancer NBSiC 2,642 F; Belimo NFB24-SR-S <=122 F).
type BypassChimneySpec struct {
	ClearIDIn               float64
	MinHeightFt             float64
	ChimneyClassLabel       string
	DamperArchitectureLabel string
	ActuatorStandoffIn      float64
}

var standardBypassBoresIn = []float64{8.0, 10.0, 12.0, 14.0, 16.0, 18.0, 20.0, 24.0}

// ComputeBypassChimneySpec sizes the emergency natural-draft hot-gas bypass chimney clear inside
// diameter and minimum height using ASHRAE Systems Ch. 35 theoretical draft against 95 F summer
// ambient air, and classifies chimney/damper construction without misapplying residential UL 103
// "Class A" (1,000 F max continuous) woodstove pipe or HVAC sheet-metal butterfly blades to >1,800 F kilns.
func ComputeBypassChimneySpec(design model.ScrubberDesign) BypassChimneySpec {
	ductIn := math.Max(6.0, design.Envelope.DuctDiameter.Inches())
	targetBoreIn := math.Max(8.0, ductIn*1.35)
	clearIDIn := math.Ceil(targetBoreIn/2.0) * 2.0
	for _, b := range standardBypassBoresIn {
		if b >= targetBoreIn {
			clearIDIn = b
			break
		}
	}

	peakF := design.Input.PeakExitTempF
	if peakF <= 0 {
		peakF = 2400.0
	}
	// Evaluate worst-case natural draft across both high-fire peak trip (~0.75 * PeakExitTempF, 100% mass flow)
	// and early bisque trip (~600 F mean chimney gas, 40% mass flow) against 95 F (554.67 R) summer ambient.
	const (
		tSummerAmbR   = 95.0 + 459.67
		kBypassMinor  = 2.8   // Inlet tee branch + turn + open exit
		fRefractory   = 0.032 // Refractory brick/castable Darcy friction factor
		minRoofRuleFt = 12.0  // Practical floor alongside NFPA 211 3-ft roof / 2-ft-in-10-ft ridge rule
	)
	pAmbPa := float64(design.Input.AmbientPressurePa)
	if pAmbPa <= 0 {
		pAmbPa = float64(model.StandardPressurePa)
	}
	baroInHg := pAmbPa / 3386.3886666667 // Exact Pa -> inHg @ 0 C (101325 Pa = 29.921 inHg; scales at altitude!)
	mwFlue := design.InletGas.MolecularWeight
	if mwFlue <= 0.015 || mwFlue > 0.045 {
		mwFlue = model.DryAirMWKgPerMol
	}
	targetDraftInWC := math.Max(0.05, math.Abs(design.Input.TargetKilnDraftInWC))
	mDot := float64(design.InletGas.MassFlow)
	if mDot <= 0 {
		mDot = 0.060
	}
	diamM := clearIDIn * model.MetersPerInch
	areaM2 := math.Pi * 0.25 * diamM * diamM

	evalRegimeHeightFt := func(meanGasF, flowFrac float64) float64 {
		tMeanR := math.Max(tSummerAmbR+80.0, meanGasF+459.67)
		tMeanK := tMeanR * (5.0 / 9.0)
		// ASHRAE Ch. 35 theoretical draft gradient [inWC/ft] at actual site barometric pressure B [inHg]:
		gradInWCPerFt := 0.2554 * baroInHg * (1.0/tSummerAmbR - 1.0/tMeanR)
		if gradInWCPerFt <= 1e-4 {
			return minRoofRuleFt
		}
		rhoGas := (pAmbPa * mwFlue) / (model.UniversalGasConst * tMeanK)
		vGas := (mDot * flowFrac) / math.Max(rhoGas*areaM2, 1e-6)
		qDynInWC := model.Pascal(0.5 * rhoGas * vGas * vGas).InWC()
		fricInWCPerFt := fRefractory * (0.3048 / math.Max(diamM, 0.1)) * qDynInWC
		netGrad := math.Max(0.002, gradInWCPerFt-fricInWCPerFt)
		return (targetDraftInWC + kBypassMinor*qDynInWC) / netGrad
	}

	hPeak := evalRegimeHeightFt(math.Max(650.0, 0.75*peakF), 1.0)
	hBisque := evalRegimeHeightFt(600.0, 0.40)
	minHeightFt := math.Max(minRoofRuleFt, math.Ceil(math.Max(hPeak, hBisque)))

	var chimneyClass string
	switch {
	case peakF > 1800.0:
		chimneyClass = "NFPA 211 High-Heat (>1,800 F) firebrick masonry or >=2.5\" IFB/castable refractory-lined steel kiln stack (NEVER 1,000 F UL 103 residential Class A stove pipe)"
	case peakF > 1000.0:
		chimneyClass = "NFPA 211 Medium-Heat (UL 959 <=1,800 F) or refractory-lined kiln stack (NEVER 1,000 F UL 103 residential Class A stove pipe)"
	default:
		chimneyClass = "NFPA 211 Low-Heat (<=1,000 F) refractory or UL 103HT insulated stack"
	}

	damperArch := "top-of-stack hinged refractory dump cap + cold (<=200 F) Stage 3/4 isolation damper (or nitride-bonded SiC [2,642 F] / mullite guillotine slide damper slab in slotted brick channel w/ >=12\" ventilated Belimo NFB24-SR-S <=122 F linkage — NO metal butterfly blade inside hot flue)"

	return BypassChimneySpec{
		ClearIDIn:               clearIDIn,
		MinHeightFt:             minHeightFt,
		ChimneyClassLabel:       chimneyClass,
		DamperArchitectureLabel: damperArch,
		ActuatorStandoffIn:      12.0,
	}
}

// AcousticBoxCoolingSpec quantifies 60 Hz full-load TEFC motor + hot-scroll ventilation
// inside a 2" Rockwool acoustic enclosure (NEMA MG 1-2021 Table 12-12 & Part 30; ASHRAE Ch. 49).
type AcousticBoxCoolingSpec struct {
	MotorLossWatts        float64
	ScrollConvectionWatts float64
	MotorOnlyCFM          float64
	ScrollEnclosedCFM     float64
	MotorOnlyLabyrinthIn2 float64
	ScrollBoxLabyrinthIn2 float64
}

// ComputeAcousticBoxCoolingSpec calculates required cooling-air CFM (holding enclosure air rise
// <=16 F so TEFC motor ambient stays <=104 F / 40 C) and baffled Z-labyrinth free cross-sectional
// area at <=500 FPM face velocity (preventing regenerated air self-noise per ASHRAE Applications Ch. 49).
func ComputeAcousticBoxCoolingSpec(design model.ScrubberDesign, eductor EductorAnalysis) AcousticBoxCoolingSpec {
	hp := design.Blower.RecommendedMotorHP
	shaftHP := design.Blower.ShaftPowerHP
	if eductor.Enabled && eductor.DryFanMotorHP > 0 {
		hp = eductor.DryFanMotorHP
		shaftHP = 0.80 * hp
	}
	if hp <= 0 {
		hp = 1.0
	}
	loadHP := math.Max(shaftHP, 0.85*hp)

	// NEMA MG 1-2021 Table 12-12 nominal 60 Hz 2-pole TEFC efficiencies + 8% VFD PWM harmonic loss factor (Part 30).
	var nomEff float64
	switch {
	case hp <= 0.75:
		nomEff = 0.825
	case hp <= 1.5:
		nomEff = 0.855
	case hp <= 2.0:
		nomEff = 0.865
	case hp <= 3.0:
		nomEff = 0.885
	default:
		nomEff = 0.895
	}
	pShaftW := loadHP * 745.699872
	motorLossW := pShaftW * ((1.0/nomEff - 1.0) * 1.08)

	scrollW := 0.0
	if !eductor.Enabled {
		wheelM := math.Max(0.25, float64(design.Blower.WheelDiameter))
		tGasF := design.OutletGas.Temperature.Fahrenheit()
		if tGasF > 95.0 {
			// Natural convection + radiation inside stagnant box from uninsulated ~184 F blower casing.
			areaScale := (wheelM / 0.65) * (wheelM / 0.65)
			scrollW = 240.0 * math.Max(0.35, math.Min(2.2, areaScale)) * ((tGasF - 90.0) / (184.0 - 90.0))
		}
	}

	const deltaTF = 16.0
	cfmFromWatts := func(w float64) float64 {
		btuHr := w * 3.412142
		return math.Max(20.0, math.Ceil(btuHr/(1.08*deltaTF)))
	}
	// ASHRAE Applications Ch. 49: keep labyrinth face velocity <= 500 FPM to avoid regenerated air noise.
	areaFromCFM := func(cfm float64) float64 {
		return math.Max(8.0, math.Ceil((cfm*144.0)/500.0))
	}

	mCFM := cfmFromWatts(motorLossW)
	totCFM := cfmFromWatts(motorLossW + scrollW)
	return AcousticBoxCoolingSpec{
		MotorLossWatts:        round1(motorLossW),
		ScrollConvectionWatts: round1(scrollW),
		MotorOnlyCFM:          mCFM,
		ScrollEnclosedCFM:     totCFM,
		MotorOnlyLabyrinthIn2: areaFromCFM(mCFM),
		ScrollBoxLabyrinthIn2: areaFromCFM(totCFM),
	}
}

// KilnCombustionAirSCFM derives the kiln's physical stoichiometric + excess combustion air
// demand [SCFM at 20 C, 101.325 kPa] from InletGas N2 molar flow (zero residential draft-hood inflation).
func KilnCombustionAirSCFM(design model.ScrubberDesign) float64 {
	nMolS := design.InletGas.MolarFlowMolPerSec
	if nMolS <= 0 || design.InletGas.N2 <= 0 {
		return 0
	}
	nAirMolS := (nMolS * design.InletGas.N2) / 0.79
	const stdMolarVol20CM3PerMol = 0.024055
	qStdM3S := nAirMolS * stdMolarVol20CM3PerMol
	return round1(model.CubicMetersPerSec(qStdM3S).CFM())
}

// PotterMakeupAirNote returns a potter-scoped combustion & auxiliary-fan makeup air note
// respecting statutory fuel-gas exemptions (UL 499 electric, solid-fuel wood/coal/peat,
// outdoor pavilions, and IFGC 101.2.4 / NFPA 54 1.1.1.2 exemptions for NFPA 86 / 1-10 psig Venturi kilns).
func PotterMakeupAirNote(project StudioProject, design model.ScrubberDesign, eductor EductorAnalysis) string {
	if project.ZeroElectricity {
		return ""
	}
	isElectricPreset := strings.HasPrefix(project.PresetID, "electric_")
	fuel := design.Input.FuelType
	isGasFuel := fuel == model.FuelGas || fuel == model.FuelGasSalt

	kilnAirSCFM := KilnCombustionAirSCFM(design)
	auxCFM := 0.0
	var auxParts []string
	if eductor.Enabled && eductor.MotiveAirCFM > 0 {
		auxCFM += eductor.MotiveAirCFM
		auxParts = append(auxParts, fmt.Sprintf("%.0f CFM dry eductor fan", eductor.MotiveAirCFM))
	}
	if project.IncludePlumeDiluter {
		dilCFM, _ := RecommendedDilutionCFM(design)
		auxCFM += dilCFM
		auxParts = append(auxParts, fmt.Sprintf("%.0f CFM stack plume diluter", dilCFM))
	}

	var clauses []string
	if auxCFM > 0 {
		clauses = append(clauses, fmt.Sprintf("AUXILIARY FAN OUTDOOR-INTAKE RULE: %s draws %.0f CFM — duct fan intake(s) directly from outdoors whenever installed in an enclosed room so room pressure cannot collapse or starve burners.",
			strings.Join(auxParts, " + "), auxCFM))
	}
	if isElectricPreset {
		// electric_raku_6 covers UL 499 electric test kilns and portable outdoor propane raku canopy hoods —
		// neither is an indoor fixed IFGC 304 building gas appliance.
		return strings.Join(clauses, " ")
	}
	if isGasFuel {
		// Compute physical burner air first (North American Combustion Handbook / Ward Venturi inspiration, zero draft hood);
		// mention IFGC 304 NFA strictly for listed <=0.5 psig indoor gas rooms and -5 Pa CAZ note only if co-located with domestic draft-hood heaters.
		tAmbF := design.Input.AmbientTempK.Fahrenheit()
		if tAmbF < -40 || tAmbF > 140 {
			tAmbF = 68.0
		}
		tempScale := math.Max(0.35, math.Min(1.80, (design.Input.PeakExitTempF-tAmbF)/(2400.0-68.0)))
		fastMult := scrubber.FastFireThermalMultiplier(design.Input)
		heatKW := design.Input.KilnVolumeCuFt * design.Input.EffectiveHeatLoadWattsPerCuFt() * tempScale * fastMult / 1000.0
		btuHr := heatKW * 3412.142
		ifgcTwoOpenNFAIn2 := math.Ceil(btuHr / 4000.0)
		clauses = append(clauses, fmt.Sprintf("ENCLOSED KILN-ROOM AIR BALANCE: Burners consume ~%.1f SCFM physical combustion air (zero draft-hood dilution; 1-10 psig Venturi & NFPA 86 process kilns are exempt from residential IFGC 304 per IFGC 101.2.4 / NFPA 54 1.1.1.2 — provide >=%.0f SCFM makeup air if enclosed, or 2x %.0f in^2 outdoor NFA only where local AHJ applies IFGC 304.6.1 to listed <=0.5 psig indoor gas kilns; avoid >-5 Pa depressurization if sharing a garage/basement with a domestic draft-hood water heater).",
			kilnAirSCFM, math.Ceil(kilnAirSCFM), ifgcTwoOpenNFAIn2))
	} else if kilnAirSCFM > 0 {
		// Solid-fuel wood/coal/peat kilns: outside IFGC/NFPA 54 entirely and normally sited under open-sided sheds.
		clauses = append(clauses, fmt.Sprintf("SOLID-FUEL MAKEUP AIR NOTE: Open-sided kiln sheds supply unrestricted air (exempt from fuel-gas IFGC 304); if enclosed in a masonry kiln room, provide >=%.0f SCFM passive outdoor makeup opening.",
			math.Ceil(kilnAirSCFM)))
	}
	return strings.Join(clauses, " ")
}

// PotterFreezeDrainNote returns a batch-potter freeze-protection instruction when AmbientWinterF <= 33 F,
// prioritizing an ASME A112.1.2 unobstructed Air Gap + post-firing hose disconnect & gravity drain plugs
// over commercial ASSE 1060 heated outdoor RPZ vaults.
func PotterFreezeDrainNote(project StudioProject) string {
	if project.AmbientWinterF > 33.0 {
		return ""
	}
	if project.AmbientWinterF <= 32.0 {
		return fmt.Sprintf(" WINTER FREEZE DRAIN-DOWN (%.0f F <= 32 F): Active firing brine stays warm (140-184 F), but stagnant water expands ~9%% on freezing and bursts rigid Sch 80 CPVC, ball-valve cavities, and 33 F-floor RPZ reliefs — feed makeup water via the ASME A112.1.2 unobstructed Air Gap ($0 heated vault), then disconnect the supply hose and open low-point gravity drain plugs on the sump, pump volute, Y-strainer, and CPVC manifold immediately after each winter firing.",
			project.AmbientWinterF)
	}
	return fmt.Sprintf(" NEAR-FREEZING RPZ FLOOR (%.0f F <= 33 F): Prefer an ASME A112.1.2 unobstructed Air-Gap break tank + post-firing gravity drain-down (mechanical ASSE 1013 RPZ assemblies are rated >=33 F and belong indoors only on permanently plumbed commercial lines).",
		project.AmbientWinterF)
}

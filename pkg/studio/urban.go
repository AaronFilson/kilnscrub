package studio

import (
	"fmt"
	"math"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// Traffic-light readiness status levels.
const (
	StatusOK           = "ok"
	StatusCaution      = "caution"
	StatusActionNeeded = "action_needed"
)

// ElectricalAssessment evaluates blower/pump circuit voltage and amperage against studio power.
type ElectricalAssessment struct {
	Status               string  `json:"status"`
	RequiredVoltage      int     `json:"required_voltage"`
	RequiredAmps         float64 `json:"required_amps"`
	CircuitLabel         string  `json:"circuit_label"`
	Summary              string  `json:"summary"`
	FitsAvailableVoltage bool    `json:"fits_available_voltage"`
}

// WaterAssessment evaluates continuous quench spray/makeup demand against a studio garden hose.
type WaterAssessment struct {
	Status             string  `json:"status"`
	RequiredGPM        float64 `json:"required_gpm"`
	EvaporativeGallons float64 `json:"evaporative_gallons"`
	TotalFiringGallons float64 `json:"total_firing_gallons"`
	Summary            string  `json:"summary"`
}

// NoiseAssessment predicts inverse-square blower sound level at the property line.
type NoiseAssessment struct {
	Status              string  `json:"status"`
	BareDBA3Ft          float64 `json:"bare_dba_3ft"`
	SilencedDBA3Ft      float64 `json:"silenced_dba_3ft"`
	PropertyLineDBA     float64 `json:"property_line_dba"`
	PropertyLineFt      float64 `json:"property_line_ft"`
	UrbanLimitDBA       float64 `json:"urban_limit_dba"`
	SilencerRecommended bool    `json:"silencer_recommended"`
	Summary             string  `json:"summary"`
}

// PlumeAssessment evaluates cold-weather visible steam condensation, stack height,
// psychrometric dilution/reheat demand, and squirrel-cage plume-shortening performance.
type PlumeAssessment struct {
	Status                   string  `json:"status"`
	ExhaustTempF             float64 `json:"exhaust_temp_f"`
	DewPointF                float64 `json:"dew_point_f"`
	VisiblePlumeRisk         string  `json:"visible_plume_risk"`
	MinStackHeightFt         float64 `json:"min_stack_height_ft"`
	DilutionCFMNeeded        float64 `json:"dilution_cfm_needed"`
	DilutionReheatKW         float64 `json:"dilution_reheat_kw"`
	ColdDilutionWorks        bool    `json:"cold_dilution_works"`
	BarePlumeLengthFt        float64 `json:"bare_plume_length_ft"`
	BarePlumeLengthM         float64 `json:"bare_plume_length_m,omitempty"`
	BarePlumeHeightM         float64 `json:"bare_plume_height_m,omitempty"`
	DilutedPlumeLengthFt     float64 `json:"diluted_plume_length_ft"`
	DilutedPlumeLengthM      float64 `json:"diluted_plume_length_m,omitempty"`
	DilutedPlumeHeightFt     float64 `json:"diluted_plume_height_ft,omitempty"`
	DilutedPlumeHeightM      float64 `json:"diluted_plume_height_m,omitempty"`
	DilutedPlumeArcFt        float64 `json:"diluted_plume_arc_ft,omitempty"`
	HannaHeightLimitExceeded bool    `json:"hanna_height_limit_exceeded,omitempty"`
	PlumeModelBasis          string  `json:"plume_model_basis,omitempty"`
	SquirrelCageVerdict      string  `json:"squirrel_cage_verdict"`
	Summary                  string  `json:"summary"`
}

// DrainAssessment sizes bulk 15-lb bags / 50-lb sacks of baking soda (NaHCO3) for the
// active peak salting window and provides IPC 702.5 / 40 CFR 403.5 drain neutralization guidance.
type DrainAssessment struct {
	Status                 string  `json:"status"`
	SaltingHours           float64 `json:"salting_hours"`
	BakingSodaLbsPerFiring float64 `json:"baking_soda_lbs_per_firing"`
	BakingSoda15LbBags     int     `json:"baking_soda_15lb_bags"`
	BakingSoda50LbSacks    int     `json:"baking_soda_50lb_sacks"`
	BulkPackagingLabel     string  `json:"bulk_packaging_label"`
	TargetDrainPH          string  `json:"target_drain_ph"`
	Summary                string  `json:"summary"`
}

// CorrosionAssessment provides practical alloy selection, buffered flush, and weld inspection guidance.
type CorrosionAssessment struct {
	Status             string `json:"status"`
	Tier               string `json:"tier"`
	TierLabel          string `json:"tier_label"`
	MaterialSummary    string `json:"material_summary"`
	SodaComparison     string `json:"soda_comparison"`
	InspectionInterval string `json:"inspection_interval"`
}

// UrbanAssessment aggregates all 6 backyard / urban home-studio readiness checks.
type UrbanAssessment struct {
	OverallStatus string               `json:"overall_status"`
	Electrical    ElectricalAssessment `json:"electrical"`
	Water         WaterAssessment      `json:"water"`
	Noise         NoiseAssessment      `json:"noise"`
	Plume         PlumeAssessment      `json:"plume"`
	Drain         DrainAssessment      `json:"drain"`
	Corrosion     CorrosionAssessment  `json:"corrosion"`
}

func statusRank(s string) int {
	switch s {
	case StatusActionNeeded:
		return 2
	case StatusCaution:
		return 1
	default:
		return 0
	}
}

func worstStatus(statuses ...string) string {
	best := StatusOK
	for _, s := range statuses {
		if statusRank(s) > statusRank(best) {
			best = s
		}
	}
	return best
}

// AssessUrban performs electrical, water, neighbor-noise, steam-plume, neutralized-drain,
// and corrosion maintenance checks grounded in validated scrubber physics.
func AssessUrban(project StudioProject, design model.ScrubberDesign, cots COTSSummary) UrbanAssessment {
	p := project.Normalize()
	elec := assessElectrical(p, design)
	water := assessWater(p, design)
	noise := assessNoise(p, design)
	plume := assessPlume(p, design)
	drain := assessDrain(p, design)
	corr := assessCorrosion(p, design, drain)

	overall := worstStatus(
		elec.Status,
		water.Status,
		noise.Status,
		plume.Status,
		drain.Status,
		corr.Status,
	)

	return UrbanAssessment{
		OverallStatus: overall,
		Electrical:    elec,
		Water:         water,
		Noise:         noise,
		Plume:         plume,
		Drain:         drain,
		Corrosion:     corr,
	}
}

func diluterAmps120V(design model.ScrubberDesign) float64 {
	cfm, _ := RecommendedDilutionCFM(design)
	switch {
	case cfm <= 500.0:
		return 2.2
	case cfm <= 1000.0:
		return 4.1
	case cfm <= 1500.0:
		return 6.5
	case cfm <= 2000.0:
		return 8.8
	default:
		return 12.5
	}
}

func assessElectrical(project StudioProject, design model.ScrubberDesign) ElectricalAssessment {
	if project.ZeroElectricity {
		summary := "100% off-grid zero-electricity ceramic scrubber (0 V, 0 A, 0 W): natural chimney buoyancy draft + elevated overhead gravity water tank + manual treadle/hand pump eliminate all electric blowers, pumps, VFDs, and grid circuits."
		if project.IsSteamEjector() {
			if project.LocalDraftMode == LocalDraftSteamEjectorSubsonic {
				summary = "100% off-grid zero-electricity 6 psig subsonic quiet steam-jet ceramic scrubber (0 V, 0 A, 0 W): certified commercial catering steamer + 4.2 m open hydrostatic relief standpipe + drilled brass converging orifice + elevated overhead gravity water tank + manual treadle/hand pump eliminate all electric blowers, pumps, VFDs, and grid circuits."
			} else {
				psig := 20.0
				if project.LocalDraftMode == LocalDraftSteamEjectorHP {
					psig = 60.0
				}
				summary = fmt.Sprintf("100%% off-grid zero-electricity %.0f psig steam-jet ceramic scrubber (0 V, 0 A, 0 W): certified steam-jet de Laval ejector draft + elevated overhead gravity water tank + manual treadle/hand pump eliminate all electric blowers, pumps, VFDs, and grid circuits.", psig)
			}
		}
		return ElectricalAssessment{
			Status:               StatusOK,
			RequiredVoltage:      0,
			RequiredAmps:         0,
			CircuitLabel:         "0V / 0W — 100% Off-Grid (Zero Electricity)",
			Summary:              summary,
			FitsAvailableVoltage: true,
		}
	}
	if project.BuildPath == BuildPathLocalCeramic {
		// Phase 14: Steam-driven pumps (PPCP / Syphon) and zero-pump sump-pool mode draw 0 W electric
		// even when ZeroElectricity is not explicitly checked!
		if project.IsSteamEjector() && project.EffectiveLocalPumpMode() != LocalPumpManualTreadle {
			return ElectricalAssessment{
				Status:          StatusOK,
				RequiredVoltage: 0,
				RequiredAmps:    0,
				CircuitLabel:    "0V / 0W — Steam-Driven Off-Grid Ceramic Mode (Zero Electricity)",
				Summary: fmt.Sprintf("100%% steam-driven off-grid operation (0 V, 0 A, 0 W): certified %.0f psig steam-jet ejector + %s eliminate both electric blowers and electric water pumps.", func() float64 {
					if project.LocalDraftMode == LocalDraftSteamEjectorHP {
						return 60
					}
					return 20
				}(), project.EffectiveLocalPumpMode()),
				FitsAvailableVoltage: true,
			}
		}
		reqV := 230
		if project.AvailableVoltage == 120 {
			reqV = 120
		}
		if project.IsSteamEjector() {
			// NEC Table 430.248 0.5 HP 1-ph motor FLC: 4.9 A @ 230V, 9.8 A @ 115V (*1.25 branch = 6.1 A / 12.3 A).
			reqAmps := 6.1
			if reqV == 120 {
				reqAmps = 12.3
			}
			label := fmt.Sprintf("%dV 15A domestic circuit (0.5 HP water pump only, ~370 W shaft / %.1f A NEC FLC*1.25; steam ejector replaces electric fan)", reqV, reqAmps)
			if reqV == 230 {
				label = fmt.Sprintf("230V 50Hz 10A domestic circuit (0.5 HP water pump only, ~370 W shaft / %.1f A NEC FLC*1.25; steam ejector replaces electric fan)", reqAmps)
			}
			return ElectricalAssessment{
				Status:               StatusOK,
				RequiredVoltage:      reqV,
				RequiredAmps:         reqAmps,
				CircuitLabel:         label,
				Summary:              fmt.Sprintf("Hybrid steam-ejector ceramic mode draws ~370 W shaft (%.1f A @ %dV NEC motor sizing): local 0.5 HP domestic monoblock water pump automates tower & atmospheric 0 psig boiler feed refill while the zero-electricity steam-jet ejector provides draft (no electric blower).", reqAmps, reqV),
				FitsAvailableVoltage: true,
			}
		}
		// Hybrid 0.5 HP pump + ~150 W draft fan (~1.0 A @ 230V / ~2.0 A @ 120V).
		reqAmps := 7.1
		label := "230V 50Hz 10A domestic circuit (0.5 HP pump + 12V/230V fan, ~520 W shaft)"
		if reqV == 120 {
			reqAmps = 14.3
			label = "120V 20A domestic circuit (0.5 HP pump + 12V/120V fan, ~520 W shaft)"
		}
		return ElectricalAssessment{
			Status:               StatusOK,
			RequiredVoltage:      reqV,
			RequiredAmps:         reqAmps,
			CircuitLabel:         label,
			Summary:              fmt.Sprintf("Local-grid / 12V solar hybrid ceramic mode draws ~520 W (%.1f A @ %dV): local 0.5 HP 230V 50Hz domestic monoblock pump + low-dP 12V/230V draft fan on a standard RCD/GFCI-protected household circuit. Overhead gravity tank & ceramic body remain meltdown-proof during grid blackouts.", reqAmps, reqV),
			FitsAvailableVoltage: true,
		}
	}
	hp := design.Blower.RecommendedMotorHP
	blowerRole := "blower"
	if project.StageAlignment == StageAlignmentEductorDryFan && project.BlowerDriveOption == BlowerDriveIndustrialRadialVFD {
		ed := analyzeEductor(project, design)
		if ed.DryFanMotorHP > 0 {
			hp = ed.DryFanMotorHP
		}
		blowerRole = "dry motive fan"
	} else if project.BlowerDriveOption != "" && project.BlowerDriveOption != BlowerDriveIndustrialRadialVFD {
		baseDesign := resolveBaselineDesign(project, design)
		ed := analyzeEductor(project, design)
		comp, atomizeDesign := analyzeCompressor(project, design, baseDesign)
		drive := analyzeBlowerDrive(project, design, baseDesign, ed, comp, atomizeDesign)
		if drive.MotorHP > 0 {
			hp = drive.MotorHP
		}
		switch project.BlowerDriveOption {
		case BlowerDriveRegenSideChannel:
			blowerRole = "side-channel ring blower"
		case BlowerDriveDualBypassBlowers:
			blowerRole = "dual 3-stage tangential bypass blowers"
		case BlowerDriveCompressorAirAtomize:
			blowerRole = "medium-pressure air-atomized radial blower"
		case BlowerDriveCompressorEductor:
			blowerRole = "shop compressor eductor drive"
		}
	}
	if hp <= 0 {
		hp = 0.5
	}

	var reqV int
	var vfdRatedInputA float64
	var auxAmps float64
	var diluterNote string
	diluterA120 := 0.0
	if project.IncludePlumeDiluter {
		diluterA120 = diluterAmps120V(design)
		diluterNote = fmt.Sprintf(" Includes +%.1f A (120V) downstream plume diluter load.", diluterA120)
	}
	reclaimerA240 := 0.0
	if project.IsDeluxe() && project.DeluxeCondensingReclaimer {
		eco := computeDeluxeEcoPhysics(project, design)
		reclaimerA240 = eco.condAmps240V
		diluterNote += fmt.Sprintf(" Includes +%.1f A (%.2f kW @ 240V) outdoor dry-cooler & hydronic reclaimer pump load.", reclaimerA240, eco.condParasiticKW)
	}

	// Compressor-eductor-only mode has NO electric scrubber blower or VFD (uses existing shop air compressor);
	// size scrubber branch solely for 120V recirc pump, controls, and optional plume diluter / reclaimer.
	if project.BlowerDriveOption == BlowerDriveCompressorEductor {
		dilA := 0.0
		if project.IncludePlumeDiluter {
			dilA = diluterAmps120V(design)
		}
		reqAmps := round1(3.0 + dilA)
		reqV := 120
		if project.IsDeluxe() && project.DeluxeCondensingReclaimer {
			eco := computeDeluxeEcoPhysics(project, design)
			if eco.condAmps240V > 0 {
				reqV = 240
				reqAmps = round1(3.0 + dilA + eco.condAmps240V)
			}
		}
		circuit := "120V 15A GFCI circuit (recirc pump + controls only; NO scrubber VFD)"
		if reqAmps > 12.0 && reqV == 120 {
			circuit = "120V 20A GFCI circuit (recirc pump + plume diluter; NO scrubber VFD)"
		} else if reqV == 240 {
			circuit = fmt.Sprintf("240V 20A subpanel + 120V neutral leg (reclaimer + recirc pump; NO scrubber VFD)")
		}
		return ElectricalAssessment{
			Status:               StatusOK,
			RequiredVoltage:      reqV,
			RequiredAmps:         reqAmps,
			CircuitLabel:         circuit,
			Summary:              fmt.Sprintf("Passive compressed-air eductor mode eliminates the Stage 4 electric blower and VFD; scrubber draws only %.1f A @ %dV for recirc pump & controls (shop air compressor circuit is separate).", reqAmps, reqV),
			FitsAvailableVoltage: reqV == 120 || project.AvailableVoltage >= 230,
		}
	}

	// NEC 430.122(A): VFD line-side conductors must be sized >= 125% of VFD rated 1-phase
	// input current (not motor FLC), plus auxiliary recirc pump & control loads on their actual hot leg.
	// When DeluxeCondensingReclaimer forces 240V service, pick the 240V VFD input rating upfront
	// so 120V and 240V currents are never summed on the wrong voltage base.
	force240 := reclaimerA240 > 0
	auxAmps = 3.0 // ~250W mag-drive recirc pump + ~50W instrumentation on 120V leg (never halved onto 2-wire 240V)
	switch {
	case hp <= 0.5:
		if force240 {
			reqV = 240
			vfdRatedInputA = 5.6 // GS21-20P5 rated 1-ph VT input @ 230-240V
		} else {
			reqV = 120
			if hp <= 0.25 {
				vfdRatedInputA = 7.2 // GS21-10P5 (1/4 HP load class @ 120V 1-ph)
			} else {
				vfdRatedInputA = 11.1 // GS21-10P5 rated 1-ph VT input @ 120V
			}
		}
	case hp <= 1.0:
		if project.AvailableVoltage >= 230 || force240 {
			reqV = 240
			vfdRatedInputA = 9.7 // GS21-21P0 rated 1-ph VT input @ 230-240V
		} else {
			reqV = 120
			if hp <= 0.75 {
				vfdRatedInputA = 15.5 // GS21-11P0 derated @ 120V 1-ph
			} else {
				vfdRatedInputA = 20.6 // GS21-11P0 rated 1-ph VT input @ 120V
			}
		}
	case hp <= 1.5:
		reqV = 240
		vfdRatedInputA = 15.5 // GS21-22P0 @ 1.5 HP 240V 1-ph
	case hp <= 2.0:
		reqV = 240
		vfdRatedInputA = 18.5 // GS21-22P0 rated 1-ph VT input @ 240V
	case hp <= 3.0:
		reqV = 240
		vfdRatedInputA = 27.5 // GS21-23P0 rated 1-ph VT input @ 240V
	default:
		reqV = 240
		vfdRatedInputA = 27.5 + 7.25*(hp-3.0) // >=5 HP requires 50-60A+ 1-ph derated or 3-phase service
	}

	// Single-leg ampacity: 120V recirc pump (auxAmps) & plume diluter (diluterA120) draw their full
	// 120V leg current via a 240/120V 4-wire feeder with neutral (never halved onto a 2-wire 240V VFD circuit).
	diluterCircuitA := diluterA120
	reqAmps := round1(1.25*vfdRatedInputA + auxAmps + diluterCircuitA + reclaimerA240)

	var circuitLabel string
	var fits bool
	var status string
	var summary string

	const necNotes = " Install in fixed conduit (NEC 400.12) with a lockable NEMA 4X sight disconnect <=50 ft (NEC 430.102) and a line-side HF-rated GFCI breaker + 3% input line reactor (NEC 210.8(F))."

	if reqV == 120 {
		fits = true // Both 120V and 240V studios have 120V service.
		if reqAmps <= 20.0 {
			circuitLabel = "120V 20A dedicated VFD circuit (12 AWG, NEC 430.122)"
			status = StatusOK
			summary = fmt.Sprintf("%.2g HP %s VFD (%.1f A rated in x 125%%) + pump requires %.1f A min ampacity — fits a %s.%s%s",
				hp, blowerRole, vfdRatedInputA, reqAmps, circuitLabel, diluterNote, necNotes)
		} else {
			circuitLabel = "120V 30A dedicated VFD circuit (10 AWG) — or 240V 20A"
			status = StatusCaution
			summary = fmt.Sprintf("%.2g HP %s VFD (%.1f A rated in x 125%%) + pump requires %.1f A min ampacity (exceeds standard 120V 20A garage outlet per NEC 430.122(A)) — install a 120V 30A circuit or upgrade to 240V 20A.%s%s",
				hp, blowerRole, vfdRatedInputA, reqAmps, diluterNote, necNotes)
		}
	} else {
		switch {
		case reqAmps <= 20.0:
			circuitLabel = "240V 20A single-phase VFD circuit (12 AWG, NEC 430.122)"
		case reqAmps <= 30.0:
			circuitLabel = "240V 30A single-phase VFD circuit (10 AWG, NEC 430.122)"
		case reqAmps <= 40.0:
			circuitLabel = "240V 40A single-phase VFD circuit (8 AWG, NEC 430.122)"
		case reqAmps <= 50.0:
			circuitLabel = "240V 50A single-phase VFD circuit (6 AWG, NEC 430.122)"
		default:
			circuitLabel = "240V 60A single-phase (or 3-phase) VFD circuit (NEC 430.122)"
		}
		fits = project.AvailableVoltage >= 230
		if fits {
			status = StatusOK
			summary = fmt.Sprintf("%.2g HP %s VFD (%.1f A rated in x 125%%) + pump requires %.1f A min ampacity on 230-240V — ready for your %s.%s%s",
				hp, blowerRole, vfdRatedInputA, reqAmps, circuitLabel, diluterNote, necNotes)
		} else {
			status = StatusActionNeeded
			summary = fmt.Sprintf("%.2g HP %s requires a %s (%.1f A min ampacity per NEC 430.122(A)), but studio power is set to %dV. Add a 240V breaker/subpanel or downsize kiln/venturi throat velocity.%s%s",
				hp, blowerRole, circuitLabel, reqAmps, project.AvailableVoltage, diluterNote, necNotes)
		}
	}

	if project.BlowerDriveOption == BlowerDriveCompressorAirAtomize {
		summary += " NOTE: Add your studio air compressor's separate ~2.5-3.7 kW (240V 20-30A) continuous load to total site power, and verify a 100%-duty compressor rating."
	} else if project.BlowerDriveOption == BlowerDriveDualBypassBlowers && reqV == 120 {
		summary += " NOTE: Two 120V Ametek Lamb 3-stage bypass blowers draw ~22-26 A combined — use 240V models or split onto two independent 120V 20A circuits."
	}

	return ElectricalAssessment{
		Status:               status,
		RequiredVoltage:      reqV,
		RequiredAmps:         reqAmps,
		CircuitLabel:         circuitLabel,
		Summary:              summary,
		FitsAvailableVoltage: fits,
	}
}

func assessWater(project StudioProject, design model.ScrubberDesign) WaterAssessment {
	reqGPM := round2(design.Quench.TotalSprayWaterGPM)
	evapGPM := design.Quench.EvaporatedWaterGPM
	sumpFillGal := math.Max(25.0, float64(design.PackedBed.SumpVolume)/model.CubicMetersPerUSGallon)
	steamNote := ""
	if project.IsLocalCeramic() && project.IsSteamEjector() {
		fr := EvaluateFrugal(project, design)
		if fr.BoilerWaterSavedPct > 0 {
			evapGPM *= (1.0 - fr.BoilerWaterSavedPct/100.0)
			steamNote += fmt.Sprintf(" Stage 1/flue heat recovery cuts Stage 1 evaporative water loss by %.0f%%.", fr.BoilerWaterSavedPct)
		}
		if fr.SteamEnabled && fr.SteamWaterLHr > 0 {
			steamGPM := fr.SteamWaterLHr / 60.0 / 3.785411784
			reqGPM = round2(reqGPM + steamGPM)
			steamTotalGal := round1(steamGPM * 60.0 * project.FiringDurationHours)
			sumpFillGal += steamTotalGal
			steamNote += fmt.Sprintf(" Includes +%.1f L/hr (+%.1f gal/firing) clean boiler/coil makeup water for the %.0f psig steam-jet ejector.", fr.SteamWaterLHr, steamTotalGal, fr.SteamPressurePSIG)
		}
	}
	if project.IsDeluxe() && (project.DeluxeStage1HeatRecovery || project.DeluxeCondensingReclaimer) {
		eco := computeDeluxeEcoPhysics(project, design)
		if eco.waterSavedFrac > 0 {
			evapGPM *= (1.0 - eco.waterSavedFrac)
			steamNote += fmt.Sprintf(" Deluxe Eco water-recovery upgrades cut evaporative makeup demand by %.0f%%.", eco.waterSavedFrac*100.0)
		}
	}
	loadFactor := EffectiveFiringLoadFactor(design.Input)
	evapGal := round1(evapGPM * 60.0 * project.FiringDurationHours * loadFactor)
	// Closed-loop studio scrubbers operate as zero-continuous-blowdown batch sumps:
	// first-firing peak water = initial sump charge + firing evaporation (multi-firing
	// amortized average in RecirculationPlan amortizes the sump fill across FiringsBeforeFullDump).
	totalGal := round1(sumpFillGal + evapGal)

	const ipc608Note = " MANDATORY POTABLE ISOLATION (ASME A112.1.2 / IPC Section 608): feed makeup water across an unobstructed vertical Air Gap (>=2x pipe ID, >=1.5\" above vented sump/break-tank overflow rim, IPC 608.15.1 — $0 freeze vault, $0 annual testing; or use an indoor-mounted certified ASSE 1013 RPZ only for permanently hard-plumbed commercial lines) — never connect a garden hose directly to a pressurized chemical manifold or submerged float valve."
	freezeNote := PotterFreezeDrainNote(project)
	status := StatusOK
	var summary string
	switch {
	case reqGPM > project.GardenHoseGPM:
		status = StatusActionNeeded
		summary = fmt.Sprintf("Peak quench spray (%.2f GPM) exceeds your %.1f GPM supply. Add a dedicated 3/4\" supply or break/buffer tank (~%.0f gal first-firing peak = %.0f gal sump fill + %.1f gal evaporated per %.0f-hr firing at %.0f%% load factor; zero continuous blowdown).%s%s%s", reqGPM, project.GardenHoseGPM, totalGal, sumpFillGal, evapGal, project.FiringDurationHours, loadFactor*100.0, steamNote, ipc608Note, freezeNote)
	case reqGPM > 0.70*project.GardenHoseGPM:
		status = StatusCaution
		summary = fmt.Sprintf("Peak quench spray (%.2f GPM) uses >70%% of your %.1f GPM supply — avoid sharing the spigot during firing (~%.0f gal first-firing peak = %.0f gal sump fill + %.1f gal evaporated per %.0f-hr firing at %.0f%% load factor; zero continuous blowdown).%s%s%s", reqGPM, project.GardenHoseGPM, totalGal, sumpFillGal, evapGal, project.FiringDurationHours, loadFactor*100.0, steamNote, ipc608Note, freezeNote)
	default:
		summary = fmt.Sprintf("Water flow capacity OK: %.2f GPM peak spray (%.2f GPM peak evaporated) vs %.1f GPM available; ~%.0f gal first-firing peak (%.0f gal sump fill + %.1f gal evaporated at %.0f%% firing load factor, zero continuous blowdown) per %.0f-hr firing (closed-loop recirculation cuts makeup water 70-85%% vs once-through).%s%s%s", reqGPM, evapGPM, project.GardenHoseGPM, totalGal, sumpFillGal, evapGal, loadFactor*100.0, project.FiringDurationHours, steamNote, ipc608Note, freezeNote)
	}

	return WaterAssessment{
		Status:             status,
		RequiredGPM:        reqGPM,
		EvaporativeGallons: evapGal,
		TotalFiringGallons: totalGal,
		Summary:            summary,
	}
}

// computeUFCRadialBlowerDBA3Ft computes the unsilenced near-field (3 ft = 0.9144 m)
// A-weighted Sound Pressure Level [dBA] of an industrial centrifugal radial-blade
// pressure blower using UFC 3-450-01 (Noise and Vibration Control, 2018, Appendix B,
// Eq. B-5 & Table B-13; ASHRAE HVAC Applications Ch. 49):
//
//	L_w(f) = K_w(f) + 10*log10(Q_ACFM) + 20*log10(SP_inWC) + BFI(f)
//
// across the 8 standard octave bands (63 Hz - 8 kHz), with +8 dB Blade Frequency
// Increment at the 500 Hz blade-pass band (8 blades @ 3450 RPM -> 460 Hz), open-stack
// end-reflection loss ERL(f) = 10*log10(1 + (c/(pi*f*D))^2), scroll casing breakout TL,
// IEC 61672 Class 1 A-weighting, and hemispherical free-field radiation (Q_dir = 2).
func computeUFCRadialBlowerDBA3Ft(flowACFM, spInWC, stackDiamIn float64) float64 {
	q := math.Max(15.0, flowACFM)
	sp := math.Max(1.0, spInWC)
	dM := math.Max(0.10, float64(model.InchesToMeters(stackDiamIn)))

	var (
		freqsHz  = [8]float64{63, 125, 250, 500, 1000, 2000, 4000, 8000}
		kwRadial = [8]float64{58, 54, 45, 42, 40, 37, 34, 31} // UFC 3-450-01 Table B-13 (Radial Blade 15-60 inWC)
		bfi      = [8]float64{0, 0, 0, 8, 0, 0, 0, 0}         // BFI = +8 dB at 460 Hz BPF (500 Hz octave)
		casingTL = [8]float64{12, 14, 17, 20, 23, 26, 28, 30} // Uninsulated steel scroll casing breakout TL [dB]
		aWeight  = [8]float64{-26.2, -16.1, -8.6, -3.2, 0.0, 1.2, 1.0, -1.1}
	)

	flowPressureTerm := 10.0*math.Log10(q) + 20.0*math.Log10(sp)
	var sumPowerA float64
	for i, f := range freqsHz {
		lwInDuct := kwRadial[i] + flowPressureTerm + bfi[i]
		// 50% (-3.01 dB) enters discharge stack; open pipe reflects low frequencies per Levine & Schwinger.
		kaInv := 343.0 / (math.Pi * f * dM)
		erlDB := 10.0 * math.Log10(1.0+kaInv*kaInv)
		lwStack := (lwInDuct - 3.01) - erlDB
		lwCasing := lwInDuct - casingTL[i]
		lwRad := 10.0 * math.Log10(math.Pow(10.0, lwStack/10.0)+math.Pow(10.0, lwCasing/10.0))
		lwRadA := lwRad + aWeight[i]
		sumPowerA += math.Pow(10.0, lwRadA/10.0)
	}
	lwTotalA := 10.0 * math.Log10(math.Max(sumPowerA, 1e-12))
	const r3FtM = 0.9144
	hemiTerm := 10.0 * math.Log10(2.0*math.Pi*r3FtM*r3FtM) // 7.20 dB at 3 ft over reflecting slab
	return round1(lwTotalA - hemiTerm)
}

// Assumed near-field (3 ft) sound pressure levels [dBA] for off-grid ceramic draft tiers
// enclosed inside a 115 mm brick mixing casing over ~45 dBA kiln combustion background
// (qualitative Mach < 1 shock-noise elimination per Lighthill 1952, Proc. R. Soc. A 211:564-587;
// Tam 1995, Annu. Rev. Fluid Mech. 27:17-43). These are assumed shrouded estimates, not direct
// bare-jet decibel subtractions, and carry zero duct-silencer credit because off-grid builds omit silencers.
const (
	AssumedPassiveCeramicDBA3Ft = 45.0
	AssumedSubsonicSteamDBA3Ft  = 52.0
	AssumedLPSteamDBA3Ft        = 62.0
	AssumedHPSteamDBA3Ft        = 68.0
)

func assessNoise(project StudioProject, design model.ScrubberDesign) NoiseAssessment {
	const (
		refDistFt              = 3.0
		urbanLimitDBA          = 60.0
		silencerDropDBA        = 13.0
		deluxeAcousticBonusDBA = 9.0 // extra attenuation from Deluxe 2" Rockwool baffle box + cooling labyrinth + tuned stack silencer + vibration boots
	)
	if project.IsLocalCeramic() && project.IsSteamEjector() {
		d2 := math.Max(refDistFt, project.PropertyLineFt)
		atten := 20.0 * math.Log10(d2/refDistFt)
		bareSteam := AssumedLPSteamDBA3Ft
		steamLabel := "20 psig LP steam-jet ejector"
		noisePrefix := "Modest"
		if project.LocalDraftMode == LocalDraftSteamEjectorSubsonic {
			bareSteam = AssumedSubsonicSteamDBA3Ft
			steamLabel = "6 psig subsonic quiet steam-jet ejector (Mach < 1.0, zero supersonic shock screech)"
			noisePrefix = "Whisper-quiet"
		} else if project.LocalDraftMode == LocalDraftSteamEjectorHP {
			bareSteam = AssumedHPSteamDBA3Ft
			steamLabel = "60 psig HP Hydro-Sonic steam-jet ejector"
		}
		// Off-grid/local-ceramic BOMs have Silencer == nil (frugal.go:2152), so zero silencer credit applies.
		src := bareSteam
		propDBA := round1(math.Max(25.0, src-atten))
		status := StatusOK
		if propDBA > urbanLimitDBA {
			status = StatusActionNeeded
		} else if propDBA > 55.0 {
			status = StatusCaution
		}
		return NoiseAssessment{
			Status:              status,
			BareDBA3Ft:          bareSteam,
			SilencedDBA3Ft:      bareSteam,
			PropertyLineDBA:     propDBA,
			PropertyLineFt:      d2,
			UrbanLimitDBA:       urbanLimitDBA,
			SilencerRecommended: bareSteam-atten > 55.0,
			Summary:             fmt.Sprintf("%s %s inside masonry shroud: assumed %.1f dBA at 3 ft (no duct silencer fitted; quieter than a 79 dBA 2 HP radial blower) -> %.1f dBA at %.0f ft property line (limit %.0f dBA).", noisePrefix, steamLabel, src, propDBA, d2, urbanLimitDBA),
		}
	}
	if project.ZeroElectricity {
		d2 := math.Max(refDistFt, project.PropertyLineFt)
		atten := 20.0 * math.Log10(d2/refDistFt)
		const barePassive = AssumedPassiveCeramicDBA3Ft // assumed quiet gravity water trickle + natural chimney draft (zero electric blower!)
		propDBA := round1(math.Max(25.0, barePassive-atten))
		return NoiseAssessment{
			Status:              StatusOK,
			BareDBA3Ft:          barePassive,
			SilencedDBA3Ft:      barePassive,
			PropertyLineDBA:     propDBA,
			PropertyLineFt:      d2,
			UrbanLimitDBA:       urbanLimitDBA,
			SilencerRecommended: false,
			Summary:             fmt.Sprintf("Whisper-quiet zero-electricity operation: ~%.1f dBA at 3 ft (gentle gravity water trickle & natural chimney draw — no loud radial blower) -> %.1f dBA at %.0f ft property line.", barePassive, propDBA, d2),
		}
	}
	if project.BuildPath == BuildPathLocalCeramic {
		d2 := math.Max(refDistFt, project.PropertyLineFt)
		atten := 20.0 * math.Log10(d2/refDistFt)
		const bareHybrid = 64.0
		const silHybrid = 56.0
		// Local ceramic BOM omits an industrial inline silencer (frugal.go:Silencer=nil), so do not
		// credit an unbilled -8 dBA drop in PropertyLineDBA unless a silencer is actually provisioned.
		src := bareHybrid
		propDBA := round1(math.Max(25.0, src-atten))
		status := StatusOK
		note := fmt.Sprintf("comfortably under %.0f dBA limit", urbanLimitDBA)
		if propDBA > urbanLimitDBA {
			status = StatusActionNeeded
			note = fmt.Sprintf("EXCEEDS %.0f dBA property-line limit — add acoustic shroud or increase setback", urbanLimitDBA)
		} else if propDBA > 55.0 {
			status = StatusCaution
			note = fmt.Sprintf("under %.0f dBA daytime limit, but may exceed 50-55 dBA overnight rules", urbanLimitDBA)
		}
		return NoiseAssessment{
			Status:              status,
			BareDBA3Ft:          bareHybrid,
			SilencedDBA3Ft:      silHybrid,
			PropertyLineDBA:     propDBA,
			PropertyLineFt:      d2,
			UrbanLimitDBA:       urbanLimitDBA,
			SilencerRecommended: bareHybrid-atten > 55.0,
			Summary:             fmt.Sprintf("Local hybrid ceramic operation (0.5 HP domestic monoblock pump + low-dP fan): %.1f dBA at 3 ft -> %.1f dBA at %.0f ft property line (%s).", src, propDBA, d2, note),
		}
	}
	flowACFM := math.Max(15.0, design.Blower.FlowACFM)
	spInWC := math.Max(1.0, design.Blower.TotalStaticPressureInWC)
	stackDiamIn := math.Max(6.0, design.Envelope.DuctDiameter.Inches())
	if project.StageAlignment == StageAlignmentEductorDryFan {
		ed := analyzeEductor(project, design)
		if ed.MotiveAirCFM > 0 {
			flowACFM = math.Max(15.0, ed.MotiveAirCFM)
		}
		if ed.DryFanStaticInWC > 0 {
			spInWC = math.Max(1.0, ed.DryFanStaticInWC)
		}
	} else if project.BlowerDriveOption == BlowerDriveCompressorAirAtomize {
		baseDesign := resolveBaselineDesign(project, design)
		comp, atomizeDesign := analyzeCompressor(project, design, baseDesign)
		if comp.AtomizeFeasible && atomizeDesign.Blower.TotalStaticPressureInWC > 0 {
			spInWC = math.Max(1.0, atomizeDesign.Blower.TotalStaticPressureInWC)
		}
	}

	bare3Ft := computeUFCRadialBlowerDBA3Ft(flowACFM, spInWC, stackDiamIn)
	if project.BlowerDriveOption == BlowerDriveDualBypassBlowers && bare3Ft < 84.5 {
		bare3Ft = 84.5 // high-RPM (~18,000 RPM) tangential bypass blowers need acoustic box for urban yards
	}

	isDeluxe := project.IsDeluxe()
	totalDropDBA := silencerDropDBA
	if isDeluxe {
		totalDropDBA += deluxeAcousticBonusDBA
	}
	silenced3Ft := round1(bare3Ft - totalDropDBA)

	d2 := math.Max(refDistFt, project.PropertyLineFt)
	atten := 20.0 * math.Log10(d2/refDistFt)
	bareAtLine := bare3Ft - atten

	silencingActive := project.IncludeSilencer || isDeluxe
	sourceDBA := bare3Ft
	if silencingActive {
		sourceDBA = silenced3Ft
	}
	propDBA := round1(math.Max(25.0, sourceDBA-atten))
	silencerRec := bareAtLine > 55.0

	var status string
	var summary string
	switch {
	case propDBA > urbanLimitDBA:
		status = StatusActionNeeded
		if !silencingActive {
			summary = fmt.Sprintf("Unsilenced blower reaches %.1f dBA at %.0f ft property line (above %.0f dBA residential daytime limit / 50-55 dBA nighttime ordinances). Enable the acoustic discharge silencer/box to drop ~13 dBA (or ~22 dBA in Custom Fab Deluxe).", propDBA, d2, urbanLimitDBA)
		} else {
			summary = fmt.Sprintf("Even silenced, blower reaches %.1f dBA at %.0f ft (above %.0f dBA limit). Relocate blower indoors/behind a masonry wall or increase setback.", propDBA, d2, urbanLimitDBA)
		}
	case propDBA > 55.0:
		status = StatusCaution
		summary = fmt.Sprintf("Predicted %.1f dBA at %.0f ft property line — below the %.0f dBA daytime limit, but may exceed 50-55 dBA overnight ordinances during long firings. Acoustic box / silencer keeps late-night firings neighbor-friendly.", propDBA, d2, urbanLimitDBA)
	default:
		status = StatusOK
		modeLabel := "with acoustic silencer"
		if isDeluxe {
			modeLabel = "with Deluxe 2\" Rockwool acoustic baffle box + tuned stack silencer (-22 dBA)"
		} else if !project.IncludeSilencer {
			modeLabel = "bare (no silencer)"
		}
		summary = fmt.Sprintf("Quiet backyard operation: %.1f dBA at %.0f ft property line (%s) — comfortably under the %.0f dBA daytime limit (verify 50-55 dBA overnight local ordinance).", propDBA, d2, modeLabel, urbanLimitDBA)
	}

	if !silencingActive && bare3Ft >= 78.0 {
		summary += fmt.Sprintf(" OSHA 29 CFR 1910.95 HEARING WARNING: unsilenced near-field blower (%.1f dBA at 3 ft, rising >=85 dBA near reflective walls) can exceed the 85 dBA 8-hr TWA action level — wear hearing protection or install the acoustic enclosure.", bare3Ft)
	}

	return NoiseAssessment{
		Status:              status,
		BareDBA3Ft:          bare3Ft,
		SilencedDBA3Ft:      silenced3Ft,
		PropertyLineDBA:     propDBA,
		PropertyLineFt:      d2,
		UrbanLimitDBA:       urbanLimitDBA,
		SilencerRecommended: silencerRec,
		Summary:             summary,
	}
}

// waterPsatSafePa evaluates IAPWS-95 saturation vapor pressure via pkg/thermo.WaterPsat
// above the triple point (273.16 K) and Magnus-over-ice below freezing so sub-32 F
// winter sites are handled smoothly.
func waterPsatSafePa(tK model.Kelvin) float64 {
	if float64(tK) >= 273.16 {
		if ps, err := thermo.WaterPsat(tK); err == nil {
			return float64(ps)
		}
	}
	t := float64(tK)
	return 611.657 * math.Exp(22.452*(t-273.16)/math.Max(t-0.61, 1.0))
}

// ashraeHumidityMW Ratio = M_H2O / M_dry_air = 18.015268 / 28.966 = 0.621945
// (ASHRAE Handbook — Fundamentals, 2017, Ch. 1 Psychrometrics, Eq. 8 & 20).
const ashraeHumidityMWRatio = 0.621945

func humidityRatioSat(tK model.Kelvin, pAmbPa float64) float64 {
	ps := waterPsatSafePa(tK)
	if ps >= 0.99*pAmbPa {
		ps = 0.99 * pAmbPa
	}
	y := ps / pAmbPa
	return ashraeHumidityMWRatio * y / math.Max(1.0-y, 1e-6)
}

// HannaEq11VisiblePlumeReach evaluates Hanna, Briggs & Hosker (1982), Handbook on Atmospheric
// Diffusion, DOE/TIC-11223, Ch. 11, pp. 76-77, Eq. 11.4, 11.7 & 11.8 for a buoyant bent-over
// condensing plume in crosswind windSpeedMS [m/s]:
//
//	V/V_0 = [1 + 0.28 * (z / R_0) * (u / w_0)^(1/2)]^2                             (Eq. 11.4)
//	z_l   = 3.6 * R_0 * (w_0 / u)^(1/2) * [(V/V_0)_req^(1/2) - 1]                  (Eq. 11.7)
//	x_l   = 3.4 * R_0^(3/2) * u^(3/4) * w_0^(3/4) * F_0^(-1/2) * [(V/V_0)_req^(1/2) - 1]^(3/2)  (Eq. 11.8)
//
// where F_0 = g * ((rho_amb - rho_exit) / rho_amb) * w_0 * R_0^2 is initial buoyancy flux [m^4/s^3].
// Note (Hanna p. 77): Eq. 11.7-11.8 assume a buoyancy-dominated bent-over plume and are limited
// to visible plume heights z_l < ~100 m; momentum-dominated dilution jets (F_m >> F_0) fall outside Eq. 11.8's basis.
func HannaEq11VisiblePlumeReach(
	r0M, w0MS, windSpeedMS, rhoExitKgM3, rhoAmbKgM3, volRatioReq float64,
) (xReachM, zReachM float64, exceeds100mLimit, momentumDominated bool) {
	if volRatioReq <= 1.02 || r0M <= 0 || w0MS <= 0 || windSpeedMS <= 0 || rhoAmbKgM3 <= 0 {
		return 0, 0, false, false
	}
	sqrtRatioMinus1 := math.Sqrt(volRatioReq) - 1.0
	if sqrtRatioMinus1 <= 0 {
		return 0, 0, false, false
	}
	zReachM = 3.6 * r0M * math.Sqrt(w0MS/windSpeedMS) * sqrtRatioMinus1
	exceeds100mLimit = zReachM > 100.0

	fm := (math.Max(rhoExitKgM3, 0.1) / rhoAmbKgM3) * w0MS * w0MS * r0M * r0M
	f0 := 0.0
	if rhoAmbKgM3 > rhoExitKgM3 {
		f0 = 9.80665 * ((rhoAmbKgM3 - rhoExitKgM3) / rhoAmbKgM3) * w0MS * r0M * r0M
	}
	// Dimensionless Morton-Briggs momentum-to-buoyancy transition length L_M = F_m^(3/4) / F_0^(1/2) [m].
	// Comparing zReachM < L_M is dimensionally consistent (meters vs meters), unlike comparing F_m [m^4/s^2] vs F_0 [m^4/s^3].
	momentumDominated = f0 <= 1e-6 || (zReachM > 0 && math.Pow(fm, 0.75)/math.Sqrt(f0) > zReachM)
	if f0 <= 1e-9 {
		// Non-buoyant limit: Hanna, Briggs & Hosker (1982, DOE/TIC-11223 Eq. 2.14, S10) beta_j = 0.4 + 1.2*(u/w_0).
		betaJ := 0.4 + 1.2*(windSpeedMS/w0MS)
		bLin := (3.0 / (betaJ * betaJ)) * (fm / (windSpeedMS * windSpeedMS))
		if bLin > 1e-9 {
			xReachM = (zReachM * zReachM * zReachM) / bLin
		}
		return xReachM, zReachM, exceeds100mLimit, true
	}
	xReachM = 3.4 * math.Pow(r0M, 1.5) * math.Pow(windSpeedMS, 0.75) * math.Pow(w0MS, 0.75) *
		(1.0 / math.Sqrt(f0)) * math.Pow(sqrtRatioMinus1, 1.5)
	return xReachM, zReachM, exceeds100mLimit, momentumDominated
}

// CondensingMomentumJetVisibleReach integrates an impulse-conserving Lagrangian condensing
// buoyant-momentum jet element in crosswind following the JETLAG Projected-Area Entrainment (PAE)
// formulation of Lee & Chu (2003, Turbulent Jets and Plumes: A Lagrangian Approach, Ch. 7 & §2.2:
// axial shear alpha_s = sqrt(2)*0.057 = 0.0806, windward projected-area forced entrainment
// dM_f = 2*b*h*rho_a*U_a*|sin(phi)|*dt combined via dM = max(dM_s, dM_f), potential-core ZFE to
// Gaussian ZEF centerline scalar ratio (1 + lambda^2)/lambda^2 = 1.694 at lambda = 1.2, and
// cylindrical added mass k_n = 1.0 strictly normal to the trajectory with k_s = 0 tangentially)
// coupled with Schatzmann & Policastro (1984) moist-enthalpy condensation equilibrium.
func CondensingMomentumJetVisibleReach(
	mDry0KgS, wTot0, hMoist0JPerKgDry, r0M, tAmbK, pAmbPa, wAmb, windSpeedMS float64,
) (xReachM, zReachM float64) {
	if mDry0KgS <= 0 || r0M <= 0 || tAmbK <= 150 || pAmbPa <= 10000 || windSpeedMS < 0 {
		return 0, 0
	}
	const (
		cpDryJ  = 1006.0
		cpVapJ  = 1890.0
		cpLiqJ  = 4186.0
		hFg0J   = 2501000.0
		alphaS  = 0.0806                        // sqrt(2) * 0.057 Albertson/Lee-Chu top-hat shear entrainment
		peakZEF = (1.0 + 1.2*1.2) / (1.2 * 1.2) // 1.69444 Gaussian ZEF centerline-to-top-hat scalar ratio (lambda = 1.2, Lee & Chu Eq. 2.41)
		knAdd   = 1.0                           // 2D cylindrical added-mass coefficient strictly normal to trajectory (Lee & Chu §7.2.3)
	)
	moistEnthalpy := func(tk, wTot float64) (hJ, wLiq float64) {
		tc := tk - 273.15
		ws := humidityRatioSat(model.Kelvin(tk), pAmbPa)
		if wTot <= ws {
			return cpDryJ*tc + wTot*(hFg0J+cpVapJ*tc), 0
		}
		wl := wTot - ws
		return cpDryJ*tc + ws*(hFg0J+cpVapJ*tc) + wl*(cpLiqJ*tc), wl
	}
	solveState := func(hTar, wTot float64) (tk, wLiq, rhoKgM3 float64) {
		lo, hi := math.Max(200.0, tAmbK-20.0), 372.5
		for i := 0; i < 34; i++ {
			mid := 0.5 * (lo + hi)
			hMid, _ := moistEnthalpy(mid, wTot)
			if hMid < hTar {
				lo = mid
			} else {
				hi = mid
			}
		}
		tk = 0.5 * (lo + hi)
		_, wLiq = moistEnthalpy(tk, wTot)
		wVap := math.Max(0, wTot-wLiq)
		rhoKgM3 = (pAmbPa / (model.UniversalGasConst * tk)) * ((1.0 + wTot) / (1.0/0.028966 + wVap/0.01801528))
		return tk, wLiq, rhoKgM3
	}

	hAmbJ, _ := moistEnthalpy(tAmbK, wAmb)
	rhoAmb := (pAmbPa / (model.UniversalGasConst * tAmbK)) * ((1.0 + wAmb) / (1.0/0.028966 + wAmb/0.01801528))
	_, wl0, rho0 := solveState(hMoist0JPerKgDry, wTot0)
	if wl0 <= 1e-6 {
		// Probe multiple mixing fractions along the mixing line to catch unsaturated exits
		// that cross into supersaturation at high or low f before clearing.
		crossed := false
		for _, fProbe := range []float64{0.15, 0.33, 0.55, 0.78} {
			wProbe := fProbe*wTot0 + (1.0-fProbe)*wAmb
			hProbe := fProbe*hMoist0JPerKgDry + (1.0-fProbe)*hAmbJ
			if _, wlP, _ := solveState(hProbe, wProbe); wlP > 1e-6 {
				crossed = true
				break
			}
		}
		if !crossed {
			return 0, 0
		}
	}
	mTot0 := mDry0KgS * (1.0 + wTot0)
	q0 := mTot0 / math.Max(rho0, 0.2)
	vel0 := q0 / (math.Pi * r0M * r0M)

	const tauSlice = 0.01
	mDry0Slice := mDry0KgS * tauSlice
	mDry := mDry0Slice
	mMoist := mTot0 * tauSlice
	ux, uz := 0.0, vel0
	x, z := 0.0, 0.0
	b := r0M
	condensedSeen := wl0 > 1e-6

	for step := 0; step < 24000; step++ {
		uMag := math.Hypot(ux, uz)
		if uMag < 1e-4 {
			break
		}
		cosP, sinP := ux/uMag, uz/uMag
		// Mass-conserving ZFE -> ZEF centerline jet dry-gas fraction f_CL:
		// Inside potential core (1 + n_avg <= peakZEF), f_CL = 1.0 (undiluted core);
		// in Gaussian established flow (1 + n_avg > peakZEF), f_CL = peakZEF / (1 + n_avg).
		onePlusNAvg := math.Max(1.0, mDry/mDry0Slice)
		fCL := math.Min(1.0, peakZEF/onePlusNAvg)
		wCL := fCL*wTot0 + (1.0-fCL)*wAmb
		hCL := fCL*hMoist0JPerKgDry + (1.0-fCL)*hAmbJ
		_, wlCL, _ := solveState(hCL, wCL)
		if wlCL > 1e-6 {
			condensedSeen = true
		} else if condensedSeen && step > 3 {
			return x, z
		}

		fAvg := 1.0 / onePlusNAvg
		wAv := fAvg*wTot0 + (1.0-fAvg)*wAmb
		hAv := fAvg*hMoist0JPerKgDry + (1.0-fAvg)*hAmbJ
		_, _, rhoAv := solveState(hAv, wAv)

		hElem := uMag * tauSlice
		vElem := mMoist / math.Max(rhoAv, 0.2)
		b = math.Sqrt(math.Max(1e-8, vElem/(math.Pi*math.Max(hElem, 1e-8))))

		dt := math.Min(0.025, math.Max(0.002, 0.08*b/math.Max(uMag, 0.5)))
		// JETLAG PAE entrainment (Lee & Chu 2003 §7.2.2): max of axisymmetric shear and windward projected-area forced entrainment.
		dMs := (2.0 * math.Pi * b * hElem) * rhoAmb * alphaS * math.Abs(uMag-windSpeedMS*cosP) * dt
		dMf := (2.0 * b * hElem) * rhoAmb * windSpeedMS * math.Abs(sinP) * dt
		dMMoist := math.Max(dMs, dMf)
		dMDry := dMMoist / (1.0 + wAmb)

		// Decompose impulse increment into tangential t = (cosP, sinP) [k_s = 0] and normal n = (-sinP, cosP) [k_n = 1.0].
		impX := dMMoist * (windSpeedMS - ux)
		impZ := 9.80665*(rhoAmb-rhoAv)*vElem*dt - dMMoist*uz
		duT := (impX*cosP + impZ*sinP) / mMoist
		mEffN := mMoist + knAdd*rhoAmb*vElem
		duN := (-impX*sinP + impZ*cosP) / mEffN

		ux += duT*cosP - duN*sinP
		uz += duT*sinP + duN*cosP
		mMoist += dMMoist
		mDry += dMDry
		x += ux * dt
		z += uz * dt
		if x > 1000.0 || z > 1000.0 {
			break
		}
	}
	return x, z
}

func assessPlume(project StudioProject, design model.ScrubberDesign) PlumeAssessment {
	exhaustF := round1(design.OutletGas.Temperature.Fahrenheit())
	dewF := round1(design.Quench.DewPoint.Fahrenheit())

	minStackFt := 10.0
	if design.Input.KilnVolumeCuFt >= 40.0 {
		minStackFt = 15.0
	} else if design.Input.KilnVolumeCuFt >= 20.0 || project.PropertyLineFt < 35.0 {
		minStackFt = 12.0
	}
	if project.IsLocalCeramic() {
		fr := EvaluateFrugal(project, design)
		if fr.ChimneyHeightFt > minStackFt {
			minStackFt = fr.ChimneyHeightFt
		}
	}

	// Psychrometric state using IAPWS-95 WaterPsat (conservative 60% winter RH).
	const rhAmb = 0.60
	pAmb := float64(design.Input.AmbientPressurePa)
	if pAmb <= 0 {
		pAmb = float64(model.StandardPressurePa)
	}
	tAmbK := model.FahrenheitToKelvin(project.AmbientWinterF)
	tExhK := design.OutletGas.Temperature
	if tExhK <= tAmbK+1.0 {
		tExhK = tAmbK + 1.0
	}

	yWAmb := math.Min(0.95, rhAmb*waterPsatSafePa(tAmbK)/pAmb)
	wAmb := ashraeHumidityMWRatio * yWAmb / math.Max(1.0-yWAmb, 1e-6)

	mH2O := design.OutletGas.MolarFlowMolPerSec * design.OutletGas.H2O * 0.01801528
	mTotal := float64(design.OutletGas.MassFlow)
	if mTotal <= 0 {
		mTotal = math.Max(mH2O*1.8, 1e-4)
	}
	mDry := math.Max(1e-6, mTotal-mH2O)
	wExh := mH2O / mDry

	// Phase 14: If Deluxe Ceramic-Coated / SiC Condensing Plume Abater is active,
	// lower exhaust state to saturated 150 F (65.6 C) so visible winter plume reach
	// and reheat demand accurately reflect moisture knocked out by the condenser.
	if project.IsDeluxe() && project.DeluxeCondensingReclaimer {
		eco := computeDeluxeEcoPhysics(project, design)
		exhaustF = eco.condExitF
		dewF = eco.condExitF
		tExhK = model.FahrenheitToKelvin(exhaustF)
		if tExhK <= tAmbK+1.0 {
			tExhK = tAmbK + 1.0
		}
		wExh = humidityRatioSat(tExhK, pAmb)
		mH2O = mDry * wExh
	}

	// 1. Check whether unheated cold dilution stays below saturation along the moist-enthalpy mixing line
	// (ASHRAE Fundamentals 2021 Ch. 1 Eq. 42: sensible moist specific heat cp_moist = cp_dry + w*cp_vap).
	const (
		cpDryKJ = 1.006 // dry air [kJ/(kg*K)]
		cpVapKJ = 1.890 // water vapor [kJ/(kg*K)]
	)
	coldDilutionWorks := true
	for _, frac := range []float64{0.05, 0.15, 0.35, 0.50, 0.70, 0.85, 0.95} {
		wMix := wAmb + frac*(wExh-wAmb)
		dtMix := (frac * (cpDryKJ + wExh*cpVapKJ) * (float64(tExhK) - float64(tAmbK))) / (cpDryKJ + wMix*cpVapKJ)
		tMix := model.Kelvin(float64(tAmbK) + dtMix)
		if wMix > humidityRatioSat(tMix, pAmb)+1e-6 {
			coldDilutionWorks = false
			break
		}
	}

	// 2. Exact moist-enthalpy tangent-clear reheat power [kW] (0 ft visible fog):
	// Along any unsaturated mixing trajectory, (cp_dry + w_mix*cp_vap)*(T_mix - T_amb) = f*(cp_dry + w_exh*cp_vap)*(T_clear - T_amb)
	// with f = (w_mix - w_amb)/(w_exh - w_amb). Preventing supersaturation for all T > T_amb requires:
	//   m_dry*(cp_dry + w_exh*cp_vap)*(T_clear - T_amb) >= (m_H2O - m_dry*w_amb) * max_{T} [(cp_dry + w_sat(T)*cp_vap)*(T - T_amb)/(w_sat(T) - w_amb)].
	maxEnthalpySlope := 0.0
	tMaxScan := math.Min(372.0, float64(tExhK))
	for t := float64(tAmbK) + 0.5; t <= tMaxScan; t += 0.5 {
		wSatT := humidityRatioSat(model.Kelvin(t), pAmb)
		dw := wSatT - wAmb
		if dw > 1e-6 {
			hSlope := ((cpDryKJ + wSatT*cpVapKJ) * (t - float64(tAmbK))) / dw
			if hSlope > maxEnthalpySlope {
				maxEnthalpySlope = hSlope
			}
		}
	}
	qReheatKW := 0.0
	if maxEnthalpySlope > 0 && mH2O > mDry*wAmb {
		qClearAboveAmb := (mH2O - mDry*wAmb) * maxEnthalpySlope
		qExhAboveAmb := (mDry*cpDryKJ + mH2O*cpVapKJ) * (float64(tExhK) - float64(tAmbK))
		if qReq := qClearAboveAmb - qExhAboveAmb; qReq > 0 {
			qReheatKW = round1(qReq)
		}
	}

	// 3. Exact thermodynamic clearing dry-mass dilution ratio N_clear = m_amb,dry,clear / m_dry
	// where the plume centerline drops back to 100% RH (condensed liquid water q_L -> 0).
	rhoAmb := (pAmb * 0.028964) / (model.UniversalGasConst * float64(tAmbK))
	nClearDry := 0.0
	if !coldDilutionWorks && mH2O > mDry*wAmb {
		evalSupersat := func(n float64) float64 {
			wM := (wExh + n*wAmb) / (1.0 + n)
			dtM := ((cpDryKJ + wExh*cpVapKJ) * (float64(tExhK) - float64(tAmbK))) / ((1.0 + n) * (cpDryKJ + wM*cpVapKJ))
			return wM - humidityRatioSat(model.Kelvin(float64(tAmbK)+dtM), pAmb)
		}
		lo, hi := 0.0, 2.0
		for evalSupersat(hi) > 0 && hi < 1e6 {
			hi *= 2.0
		}
		for iter := 0; iter < 44; iter++ {
			mid := 0.5 * (lo + hi)
			if evalSupersat(mid) > 0 {
				lo = mid
			} else {
				hi = mid
			}
		}
		nClearDry = 0.5 * (lo + hi)
	}
	mAmbClearKgS := nClearDry * mDry * (1.0 + wAmb)
	qAmbClearM3S := mAmbClearKgS / math.Max(rhoAmb, 0.5)

	// Practical 120V high-velocity squirrel-cage dilution blower sizing (~5x-6x scrubber ACFM).
	dilutionCFM, coneIn := RecommendedDilutionCFM(design)
	shroudCFM250 := 0.0
	if qReheatKW > 0 {
		tShroudK := float64(model.FahrenheitToKelvin(250.0))
		if tShroudK > float64(tAmbK)+5.0 {
			mShroud := qReheatKW / (cpDryKJ * (tShroudK - float64(tAmbK)))
			shroudCFM250 = round1(model.CubicMetersPerSec(mShroud / math.Max(rhoAmb, 0.5)).CFM())
		}
	}

	// 4. Visible horizontal plume reach:
	//   - Bare stack: Hanna, Briggs & Hosker (1982), DOE/TIC-11223, Ch. 11 pp. 76-77 Eq. 11.4, 11.7 & 11.8
	//     for a buoyancy-dominated bent-over plume in 5 mph (2.2352 m/s) crosswind (valid for visible height z_l < ~100 m).
	//   - High-velocity squirrel-cage dilution cone: momentum-dominated jet (F_m >> F_0, outside Eq. 11.8's
	//     buoyant-plume basis), evaluated via exact moist-enthalpy tee equilibrium + Lee & Chu (2003, JETLAG) /
	//     Schatzmann & Policastro (1984) impulse-conserving condensing buoyant-momentum jet integration (D12).
	const windSpeedMS = 2.2352 // 5.0 mph neutral crosswind
	bareLenFt := 0.0
	bareLenM := 0.0
	bareHeightM := 0.0
	dilutedLenFt := 0.0
	dilutedLenM := 0.0
	dilutedHeightFt := 0.0
	dilutedHeightM := 0.0
	dilutedArcFt := 0.0
	exceeds100m := false
	plumeModelBasis := "Hanna, Briggs & Hosker (1982, DOE/TIC-11223 Eq. 11.4/11.7/11.8) buoyant condensing plume (limited to visible height z_l < 100 m); high-velocity dilution cone is momentum-dominated (outside Eq. 11.8's buoyant-plume basis) and modeled via Lee & Chu (2003, JETLAG-PAE) / Schatzmann (1984) impulse-conserving condensing momentum jet (reporting both horizontal drift and vertical visible rise)."
	isOffGrid := project.IsLocalCeramic() && project.ZeroElectricity
	if !coldDilutionWorks && qAmbClearM3S > 0 {
		qExhM3S := float64(design.OutletGas.VolumetricFlow)
		if qExhM3S <= 0 {
			qExhM3S = math.Max(0.02, float64(model.CFMToCubicMetersPerSec(design.Blower.FlowACFM)))
		}
		if project.IsDeluxe() && project.DeluxeCondensingReclaimer {
			nMolCond := mDry/0.0295 + mH2O/0.01801528
			qExhM3S = nMolCond * model.UniversalGasConst * float64(tExhK) / pAmb
		}
		rhoExh := (mDry + mH2O) / math.Max(qExhM3S, 1e-4)
		bareStackIn := math.Max(6.0, design.Envelope.DuctDiameter.Inches())
		if project.IsLocalCeramic() {
			fr := EvaluateFrugal(project, design)
			if fr.BedDiameterIn > 0 {
				bareStackIn = math.Max(8.0, fr.BedDiameterIn*0.45)
			}
		}
		r0BareM := math.Max(0.05, 0.5*float64(model.InchesToMeters(bareStackIn)))
		w0BareMS := math.Max(0.5, qExhM3S/(math.Pi*r0BareM*r0BareM))
		bareVolRatio := 1.0 + qAmbClearM3S/math.Max(qExhM3S, 1e-4)
		xBareM, zBareM, over100, _ := HannaEq11VisiblePlumeReach(r0BareM, w0BareMS, windSpeedMS, rhoExh, rhoAmb, bareVolRatio)
		bareLenM = round1(xBareM)
		bareHeightM = round1(zBareM)
		exceeds100m = over100
		bareLenFt = round1(math.Max(0.5, model.Meters(xBareM).Feet()))

		if isOffGrid {
			dilutedLenM = bareLenM
			dilutedLenFt = bareLenFt
			dilutedHeightM = bareHeightM
			dilutedHeightFt = round1(model.Meters(zBareM).Feet())
			dilutedArcFt = round1(math.Hypot(dilutedLenFt, dilutedHeightFt))
		} else {
			qDilM3S := float64(model.CFMToCubicMetersPerSec(dilutionCFM))
			tExhC := float64(tExhK) - 273.15
			tAmbC := float64(tAmbK) - 273.15
			hExhJ := 1006.0*tExhC + wExh*(2501000.0+1890.0*tExhC)
			hAmbJ := 1006.0*tAmbC + wAmb*(2501000.0+1890.0*tAmbC)
			rhoAmbMoist := (pAmb / (model.UniversalGasConst * float64(tAmbK))) * ((1.0 + wAmb) / (1.0/0.028966 + wAmb/0.01801528))
			mDilMoist := qDilM3S * rhoAmbMoist
			mDilDry := mDilMoist / (1.0 + wAmb)
			mDryMix0 := mDry + mDilDry
			wMix0 := (mDry*wExh + mDilDry*wAmb) / math.Max(mDryMix0, 1e-6)
			hMix0J := (mDry*hExhJ + mDilDry*hAmbJ) / math.Max(mDryMix0, 1e-6)
			r0ConeM := math.Max(0.05, 0.5*float64(model.InchesToMeters(coneIn)))
			xDilM, zDilM := CondensingMomentumJetVisibleReach(mDryMix0, wMix0, hMix0J, r0ConeM, float64(tAmbK), pAmb, wAmb, windSpeedMS)
			if xDilM <= 0 && zDilM <= 0 && qAmbClearM3S > qDilM3S {
				xDilM = 0.3
				zDilM = 0.5
			}
			dilutedLenM = round1(xDilM)
			dilutedHeightM = round1(zDilM)
			if xDilM > 0 {
				dilutedLenFt = round1(math.Max(0.5, model.Meters(xDilM).Feet()))
			}
			if zDilM > 0 {
				dilutedHeightFt = round1(math.Max(0.5, model.Meters(zDilM).Feet()))
			}
			dilutedArcFt = round1(math.Hypot(dilutedLenFt, dilutedHeightFt))
		}
	}

	var squirrelVerdict string
	if isOffGrid {
		dilutionCFM = 0
		squirrelVerdict = fmt.Sprintf(
			"Zero-electricity mode (0 W): electric 120V plume dilution fans are omitted. Rely on the elevated %.0f ft outdoor masonry/SWG chimney for passive buoyancy dispersion (~%.0f ft visible steam reach in %.0f F ambient air vs %.0f ft property line).",
			minStackFt, bareLenFt, project.AmbientWinterF, project.PropertyLineFt,
		)
	} else {
		limitCmp := "<"
		limitNote := ""
		if exceeds100m {
			limitCmp = ">"
			limitNote = " [WARNING: visible height z_l exceeds Hanna Eq. 11.7's 100 m validity ceiling]"
		}
		squirrelVerdict = fmt.Sprintf(
			"A 120V squirrel-cage blower CANNOT replace the main Stage 4 radial ID blower (%.1f inWC static pressure exceeds the ~1.5-2.5 inWC squirrel-cage stall limit), "+
				"but it DOES hold up downstream at ~0.7-1.2 inWC in a stack mixing tee + %.0f\" high-velocity exit cone (~3,400 FPM). "+
				"Unheated cold air alone stays supersaturated at the stack exit (cold_dilution_works=false), yet a %.0f CFM 120V squirrel-cage HV jet cuts horizontal winter plume drift from ~%.0f ft (%.1f m, Hanna Eq. 11.8 buoyant plume, z_l=%.1f m %s 100 m limit%s) down to ~%.0f ft downwind × ~%.0f ft vertical rise (%.1f m × %.1f m, ~%.0f ft visible trajectory, Lee-Chu JETLAG-PAE / Schatzmann condensing momentum jet in 5 mph crosswind; vs your %.0f ft property line). "+
				"For 0 ft tangent-clear winter invisibility (%.1f kW equivalent), pull ~250 F waste heat from a kiln-jacket/flue shroud (~%.0f CFM, blower mounted on the cool intake side) — avoid electric duct heaters.",
			design.Blower.TotalStaticPressureInWC, coneIn, dilutionCFM, bareLenFt, bareLenM, bareHeightM, limitCmp, limitNote,
			dilutedLenFt, dilutedHeightFt, dilutedLenM, dilutedHeightM, dilutedArcFt,
			project.PropertyLineFt, qReheatKW, shroudCFM250,
		)
	}

	var risk, status, summary string
	activeLenFt := bareLenFt
	if project.IncludePlumeDiluter && !isOffGrid {
		activeLenFt = dilutedLenFt
	}

	hclOutPPM := design.PackedBed.HClOutletPPM
	so2OutPPM := design.PackedBed.SO2OutletPPM
	isSaltHCl := project.VaporGlazeMode == VaporGlazeSalt || hclOutPPM > 0.0
	hasHazardSO2 := so2OutPPM > 5.0
	var exhaustSafetyNote string
	var setbackActionNeeded bool
	preScrubClause := ""
	if design.Input.CreditUpstreamHClPreScrub && design.PackedBed.UpstreamHClPreScrubEfficiency > 0 {
		preScrubClause = fmt.Sprintf(", unvalidated Stage 2 pre-scrub estimate ~%.0f%% credited", design.PackedBed.UpstreamHClPreScrubEfficiency*100.0)
	}
	massClause := ""
	if design.Emissions.SaltFeedLbsPerHr > 0 {
		massClause = fmt.Sprintf(", %.2f g/hr HCl / %.1f g/hr NaCl fume", design.Emissions.Active.HClStackGramsPerHr, design.Emissions.Active.NaClFumeStackGramsPerHr)
	}
	hclHTUCaveat := fmt.Sprintf(" (salting-window time-avg%s; Onda 1968 central/+30%% maldistribution band %.1f-%.1f ppm%s)",
		massClause, design.PackedBed.HClOutletCentralPPM, design.PackedBed.HClOutletPlus30PPM, preScrubClause)
	hclOSHA := "exceeds OSHA 29 CFR 1910.1000 5 ppm ceiling PEL"
	if hclOutPPM <= 5.0 {
		hclOSHA = "within OSHA 29 CFR 1910.1000 5 ppm ceiling PEL as a time-average, though batch salt spikes/maldistribution can exceed 5 ppm"
	}
	switch {
	case isSaltHCl && hasHazardSO2:
		exhaustSafetyNote = fmt.Sprintf(
			" SALT + SULFUR ACID GAS NOTICE: post-scrubber stack exit contains ~%.1f ppm HCl%s (%s) and ~%.0f ppm SO2 (exceeds 5 ppm TWA PEL — NEVER discharge indoors or into a breathing zone). Discharge strictly outdoors via a >=%.0f ft elevated vertical stack meeting IMC 510 / 501.3.1 hazardous exhaust setbacks (>=30 ft property line, >=10 ft operable windows/air intakes, >=6 ft walls/roofs).",
			hclOutPPM, hclHTUCaveat, hclOSHA, so2OutPPM, minStackFt,
		)
		if project.PropertyLineFt < 30.0 {
			setbackActionNeeded = true
			exhaustSafetyNote += fmt.Sprintf(" ACTION NEEDED: %.0f ft property line is below the 30 ft IMC 501.3.1 hazardous HCl/SO2 exhaust setback.", project.PropertyLineFt)
		}
	case isSaltHCl:
		exhaustSafetyNote = fmt.Sprintf(
			" SALT-FIRING HCl NOTICE: post-scrubber stack exit contains ~%.1f ppm HCl%s (%s — NEVER discharge indoors or into a breathing zone). Discharge strictly outdoors via a >=%.0f ft elevated vertical stack meeting IMC 510 / 501.3.1 hazardous exhaust setbacks (>=30 ft property line, >=10 ft operable windows/air intakes, >=6 ft walls/roofs).",
			hclOutPPM, hclHTUCaveat, hclOSHA, minStackFt,
		)
		if project.PropertyLineFt < 30.0 {
			setbackActionNeeded = true
			exhaustSafetyNote += fmt.Sprintf(" ACTION NEEDED: %.0f ft property line is below the 30 ft IMC 501.3.1 hazardous HCl exhaust setback.", project.PropertyLineFt)
		}
	case hasHazardSO2:
		exhaustSafetyNote = fmt.Sprintf(
			" SULFUR FUEL SO2 NOTICE: post-scrubber stack exit contains ~%.0f ppm residual SO2 (exceeds OSHA 29 CFR 1910.1000 5 ppm TWA PEL — NEVER discharge indoors or into a breathing zone). Discharge strictly outdoors via a >=%.0f ft elevated vertical stack meeting IMC 510 / 501.3.1 hazardous exhaust setbacks (>=30 ft property line, >=10 ft operable windows/air intakes, >=6 ft walls/roofs).",
			so2OutPPM, minStackFt,
		)
		if project.PropertyLineFt < 30.0 {
			setbackActionNeeded = true
			exhaustSafetyNote += fmt.Sprintf(" ACTION NEEDED: %.0f ft property line is below the 30 ft IMC 501.3.1 hazardous SO2 exhaust setback.", project.PropertyLineFt)
		}
	default:
		exhaustSafetyNote = fmt.Sprintf(
			" Exhaust is %.0f F water vapor with 0 ppm HCl (Soda/Non-salt mode); run a >=%.0f ft outdoor stack with condensate drain meeting IMC 501.3.1 setbacks (>=10 ft property line, >=10 ft operable windows/air intakes, >=3 ft walls/roofs).",
			exhaustF, minStackFt,
		)
		if project.PropertyLineFt < 10.0 {
			setbackActionNeeded = true
			exhaustSafetyNote += fmt.Sprintf(" ACTION NEEDED: %.0f ft property line is below the 10 ft IMC 501.3.1 exhaust setback.", project.PropertyLineFt)
		}
	}
	exhaustSafetyNote += " REDUCTION CO LIFE-SAFETY NOTICE: Wet scrubbers absorb ~0% of carbon monoxide (CO), and quenching cools the plume so it lacks thermal buoyancy while reduction firings emit 10,000-50,000 ppm CO — terminate stack elevated outdoors clear of roofs/air intakes (NEVER fit an inverted conical furnace rain cap per ACGIH VS-99-01, and do not bolt a dry-lab 3,000 FPM cone onto an undiluted wet stack per EPRI TR-107099) and install CO alarms in adjacent indoor spaces."
	if makeupNote := PotterMakeupAirNote(project, design, analyzeEductor(project, design)); makeupNote != "" {
		exhaustSafetyNote += " " + makeupNote
	}

	switch {
	case project.AmbientWinterF <= 45.0:
		risk = "high"
		if isOffGrid {
			if bareLenFt <= 0.75*project.PropertyLineFt {
				status = StatusOK
			} else {
				status = StatusCaution
			}
			summary = fmt.Sprintf("In %.0f F winter air, zero-electricity outdoor chimney exhaust (%.0f ft stack) forms a ~%.0f ft visible white steam plume (vs %.0f ft property line); elevate stack above eaves for clean passive dispersion.%s",
				project.AmbientWinterF, minStackFt, bareLenFt, project.PropertyLineFt, exhaustSafetyNote)
		} else if project.IncludePlumeDiluter && dilutedLenFt <= 0.75*project.PropertyLineFt {
			status = StatusOK
			summary = fmt.Sprintf("Squirrel-cage HV plume diluter (%.0f CFM) shrinks winter steam reach from ~%.0f ft bare down to ~%.0f ft — dissipating cleanly before your %.0f ft property line.%s",
				dilutionCFM, bareLenFt, dilutedLenFt, project.PropertyLineFt, exhaustSafetyNote)
		} else if activeLenFt <= 0.75*project.PropertyLineFt {
			status = StatusOK
			summary = fmt.Sprintf("In %.0f F winter air, saturated %.0f F scrubber exhaust forms a ~%.0f ft visible steam plume that clears within 75%% of your %.0f ft property line (~%.0f ft with optional %.0f CFM squirrel-cage HV diluter).%s",
				project.AmbientWinterF, exhaustF, bareLenFt, project.PropertyLineFt, dilutedLenFt, dilutionCFM, exhaustSafetyNote)
		} else {
			status = StatusCaution
			summary = fmt.Sprintf("In %.0f F winter air, saturated %.0f F scrubber exhaust forms a ~%.0f ft visible white steam cloud. Adding a %.0f CFM 120V squirrel-cage diluter + %.0f\" HV cone shrinks visible reach to ~%.0f ft (vs %.0f ft property line).%s",
				project.AmbientWinterF, exhaustF, bareLenFt, dilutionCFM, coneIn, dilutedLenFt, project.PropertyLineFt, exhaustSafetyNote)
		}
	case project.AmbientWinterF <= 65.0:
		risk = "moderate"
		if (!isOffGrid && project.IncludePlumeDiluter) || activeLenFt <= 0.50*project.PropertyLineFt {
			status = StatusOK
		} else {
			status = StatusCaution
		}
		if isOffGrid {
			summary = fmt.Sprintf("Cool %.0f F air creates a ~%.0f ft passive chimney steam wisp from the %.0f ft outdoor stack.%s",
				project.AmbientWinterF, bareLenFt, minStackFt, exhaustSafetyNote)
		} else {
			summary = fmt.Sprintf("Cool %.0f F air creates a ~%.0f ft bare white steam wisp (~%.0f ft with %.0f CFM squirrel-cage HV diluter).%s",
				project.AmbientWinterF, bareLenFt, dilutedLenFt, dilutionCFM, exhaustSafetyNote)
		}
	default:
		risk = "low"
		status = StatusOK
		if isOffGrid {
			summary = fmt.Sprintf("Mild %.0f F ambient air disperses %.0f F steam quickly from the %.0f ft outdoor chimney (~%.0f ft reach).%s",
				project.AmbientWinterF, exhaustF, minStackFt, bareLenFt, exhaustSafetyNote)
		} else {
			summary = fmt.Sprintf("Mild %.0f F ambient air disperses %.0f F steam quickly (~%.0f ft bare, ~%.0f ft diluted).%s",
				project.AmbientWinterF, exhaustF, bareLenFt, dilutedLenFt, exhaustSafetyNote)
		}
	}
	if setbackActionNeeded {
		status = StatusActionNeeded
	}

	return PlumeAssessment{
		Status:                   status,
		ExhaustTempF:             exhaustF,
		DewPointF:                dewF,
		VisiblePlumeRisk:         risk,
		MinStackHeightFt:         minStackFt,
		DilutionCFMNeeded:        dilutionCFM,
		DilutionReheatKW:         qReheatKW,
		ColdDilutionWorks:        coldDilutionWorks,
		BarePlumeLengthFt:        bareLenFt,
		BarePlumeLengthM:         bareLenM,
		BarePlumeHeightM:         bareHeightM,
		DilutedPlumeLengthFt:     dilutedLenFt,
		DilutedPlumeLengthM:      dilutedLenM,
		DilutedPlumeHeightFt:     dilutedHeightFt,
		DilutedPlumeHeightM:      dilutedHeightM,
		DilutedPlumeArcFt:        dilutedArcFt,
		HannaHeightLimitExceeded: exceeds100m,
		PlumeModelBasis:          plumeModelBasis,
		SquirrelCageVerdict:      squirrelVerdict,
		Summary:                  summary,
	}
}

func assessDrain(project StudioProject, design model.ScrubberDesign) DrainAssessment {
	const targetPH = "6.5 - 8.5"
	saltingHrs := project.EffectiveSaltingHours()
	so2ActiveHrs := project.FiringDurationHours * 0.85
	nahco3HClKg := design.PackedBed.NaHCO3HClKgPerHr * saltingHrs
	nahco3SO2Kg := design.PackedBed.NaHCO3SO2KgPerHr * so2ActiveHrs
	nahco3Kg := nahco3HClKg + nahco3SO2Kg
	if design.PackedBed.NaHCO3HClKgPerHr == 0 && design.PackedBed.NaHCO3SO2KgPerHr == 0 && design.PackedBed.NaHCO3ConsumptionKgPerHr > 0 {
		hrs := saltingHrs
		if hrs <= 0 && design.PackedBed.SO2InletPPM > 0 {
			hrs = so2ActiveHrs
		}
		nahco3Kg = design.PackedBed.NaHCO3ConsumptionKgPerHr * hrs
	}
	lbs := round1(nahco3Kg / model.KgPerLb)
	bags15 := 0
	sacks50 := 0
	if lbs > 0 {
		bags15 = int(math.Ceil(lbs / 15.0))
		sacks50 = int(math.Ceil(lbs / 50.0))
	}

	if project.IsLocalCeramic() {
		fr := EvaluateFrugal(project, design)
		if lbs <= 0 && fr.AlkaliKgPerFiring <= 0 {
			return DrainAssessment{
				Status:                 StatusOK,
				SaltingHours:           0,
				BakingSodaLbsPerFiring: 0,
				BakingSoda15LbBags:     0,
				BakingSoda50LbSacks:    0,
				BulkPackagingLabel:     "0 lbs required (zero HCl/SO2 mode)",
				TargetDrainPH:          targetPH,
				Summary:                fmt.Sprintf("Zero HCl/SO2 neutralization required (%s mode). Cool brick sump liquor to <=140 F (60 C), settle ash solids, and confirm pH %s before disposal.", project.VaporGlazeMode, targetPH),
			}
		}
		windowDesc := fmt.Sprintf("%.1f hr salting firing", saltingHrs)
		if saltingHrs <= 0 && design.PackedBed.SO2InletPPM > 0 {
			windowDesc = fmt.Sprintf("%.1f hr solid-fuel SO2 firing", project.FiringDurationHours)
		} else if saltingHrs > 0 && design.PackedBed.SO2InletPPM > 0 {
			windowDesc = fmt.Sprintf("%.1f hr salting + %.1f hr SO2 firing", saltingHrs, project.FiringDurationHours)
		}
		bulkLabel := fmt.Sprintf("%.2f kg (%.1f lbs) %s (%s) per %s",
			fr.AlkaliKgPerFiring, fr.AlkaliLbsPerFiring, fr.AlkaliName, fr.AlkaliFormula, windowDesc)
		return DrainAssessment{
			Status:                 StatusCaution,
			SaltingHours:           saltingHrs,
			BakingSodaLbsPerFiring: lbs,
			BakingSoda15LbBags:     bags15,
			BakingSoda50LbSacks:    sacks50,
			BulkPackagingLabel:     bulkLabel,
			TargetDrainPH:          targetPH,
			Summary:                fmt.Sprintf("Stock %s to hold brick sump pH 7.5-8.5. Cool sump liquor to <=140 F (60 C), let wood ash/lime sediment settle in the baffled basin, confirm neutralized pH %s with litmus strips before disposal.", bulkLabel, targetPH),
		}
	}

	if lbs <= 0 {
		if project.VaporGlazeMode == VaporGlazeSoda {
			return DrainAssessment{
				Status:                 StatusCaution,
				SaltingHours:           0,
				BakingSodaLbsPerFiring: 0,
				BakingSoda15LbBags:     0,
				BakingSoda50LbSacks:    0,
				BulkPackagingLabel:     "0 lbs baking soda (caustic Na2CO3 soda-glaze sump -> neutralize DOWNWARD w/ citric acid)",
				TargetDrainPH:          targetPH,
				Summary:                fmt.Sprintf("Soda glazing (Na2CO3) generates 0 ppm HCl (0 lbs baking soda), but unabsorbed soda-ash carryover makes the sump CAUSTIC (pH 10.0-11.5). Cool sump <=140 F (IPC 702.5), strain ash solids, stir in food-grade citric acid or vinegar to lower pH into %s (40 CFR 403.5), NEVER discharge to a septic system, and confirm local POTW clearance for dissolved colorant metals (Cu, Cr, Co, Pb, Cd, Zn, Ba).", targetPH),
			}
		}
		return DrainAssessment{
			Status:                 StatusOK,
			SaltingHours:           0,
			BakingSodaLbsPerFiring: 0,
			BakingSoda15LbBags:     0,
			BakingSoda50LbSacks:    0,
			BulkPackagingLabel:     "0 lbs required (zero HCl/SO2 mode; check wood-acid/ash pH)",
			TargetDrainPH:          targetPH,
			Summary:                fmt.Sprintf("Zero HCl/SO2 neutralization required (%s mode: 0 lbs baking soda; wood pyroligneous acids may shift unbuffered water mildly acidic, so verify pH %s per 40 CFR 403.5(b)(2) >=5.0 floor). Cool sump <=140 F (IPC 702.5), strain ash/tar solids, NEVER discharge to a septic system, and confirm POTW pretreatment rules for dissolved colorant metals.", project.VaporGlazeMode, targetPH),
		}
	}

	bagWord := "bag"
	if bags15 > 1 {
		bagWord = "bags"
	}
	var sackNote string
	if lbs > 50.0 {
		sackNote = fmt.Sprintf("needs %d × 50 lb sacks per firing", sacks50)
	} else {
		firingsPerSack := maxInt(1, int(math.Floor(50.0/lbs)))
		sackNote = fmt.Sprintf("1 × 50 lb sack covers ~%d firings", firingsPerSack)
	}
	acidWindowLabel := fmt.Sprintf("%.1f hr salting", saltingHrs)
	acidDetail := fmt.Sprintf("the %.1f-hr active salting window", saltingHrs)
	if saltingHrs <= 0 && design.PackedBed.SO2InletPPM > 0 {
		acidWindowLabel = fmt.Sprintf("%.1f hr SO2 firing", project.FiringDurationHours)
		acidDetail = fmt.Sprintf("SO2 neutralization across the %.1f-hr firing (%.0f ppm SO2)", project.FiringDurationHours, design.PackedBed.SO2InletPPM)
	} else if saltingHrs > 0 && design.PackedBed.SO2InletPPM > 0 {
		acidWindowLabel = fmt.Sprintf("%.1f hr salt + %.1f hr SO2", saltingHrs, project.FiringDurationHours)
		acidDetail = fmt.Sprintf("combined HCl (%.1f-hr salting) + SO2 (%.1f-hr firing, %.0f ppm SO2)", saltingHrs, project.FiringDurationHours, design.PackedBed.SO2InletPPM)
	}
	bulkLabel := fmt.Sprintf("%d × 15 lb bulk %s (~%.1f lbs used over %s; %s)",
		bags15, bagWord, lbs, acidWindowLabel, sackNote)

	return DrainAssessment{
		Status:                 StatusCaution,
		SaltingHours:           saltingHrs,
		BakingSodaLbsPerFiring: lbs,
		BakingSoda15LbBags:     bags15,
		BakingSoda50LbSacks:    sacks50,
		BulkPackagingLabel:     bulkLabel,
		TargetDrainPH:          targetPH,
		Summary:                fmt.Sprintf("Stock %.1f lbs bulk baking soda (%s) for %s (15%% pH buffer). Cool/temper sump and live blowdown to <=140 F before PVC/ABS drains (IPC 702.5), settle wood ash, verify neutralized pH %s (IPC 803.1; federal 40 CFR 403.5(b)(2) strictly prohibits pH < 5.0), NEVER dump to a septic system, and obtain local POTW clearance for high-chloride brine TDS & dissolved heavy-metal chlorides (Cu, Cr, Co, Pb, Cd, Zn, Ba — 0%% caught by 100 um filter bags).", lbs, bulkLabel, acidDetail, targetPH),
	}
}

func assessCorrosion(project StudioProject, design model.ScrubberDesign, drain DrainAssessment) CorrosionAssessment {
	if project.IsLocalCeramic() {
		fr := EvaluateFrugal(project, design)
		return CorrosionAssessment{
			Status:             StatusOK,
			Tier:               BuildPathLocalCeramic,
			TierLabel:          "All-Ceramic Firebrick & Salt-Glazed Stoneware (>1,800 F Immune)",
			MaterialSummary:    fmt.Sprintf("All-Ceramic Masonry (%s): Firebrick, IS 651 salt-glazed stoneware (SWG) pipes, potter-extruded unglazed stoneware Raschig rings, and terracotta baffles are virtually immune to hot wet HCl corrosion and tolerate >1,800 F dry-run heat with zero CPVC meltdown risk.", fr.RegionLabel),
			SodaComparison:     fmt.Sprintf("Local alkali chemistry (%s / %s): dose %.2f kg (%.1f lbs) per firing to hold sump pH 7.5-8.5, skim wood ash from the brick baffled sump, and flush the gravity spray rose after each firing.", fr.AlkaliName, fr.AlkaliFormula, fr.AlkaliKgPerFiring, fr.AlkaliLbsPerFiring),
			InspectionInterval: "Every 10-15 firings (repoint weathered mortar joints, clean spray rose & remove CaCO3/ash sediment)",
		}
	}
	hclPPM := design.PackedBed.HClInletPPM
	so2PPM := design.PackedBed.SO2InletPPM
	dewF := design.PackedBed.SulfurAcidDewPointF
	tierLabel := CorrosionTierLabel(project.CorrosionTier)
	saltingHrs := project.EffectiveSaltingHours()

	switch project.VaporGlazeMode {
	case VaporGlazeSoda, VaporGlazeNone:
		if so2PPM > 10.0 {
			status := StatusCaution
			if project.CorrosionTier == CorrosionTierHeavyC276FRP {
				status = StatusOK
			}
			return CorrosionAssessment{
				Status:             status,
				Tier:               project.CorrosionTier,
				TierLabel:          tierLabel,
				MaterialSummary:    fmt.Sprintf("%s — SULFUR / H2SO4 DEW-POINT CARE (%s): Even without NaCl salt, this fuel generates %.0f ppm SO2 (Verhoff-Banchero H2SO4 dew point ~%.0f F). Keep pre-quench flues hot/refractory-lined above %.0f F and maintain alkaline sump buffering (pH 7.5-8.5) to prevent sulfurous/sulfuric acid pitting.", tierLabel, design.Input.FuelType, so2PPM, dewF, dewF),
				SodaComparison:     fmt.Sprintf("Fuel SO2 neutralization: dose %.1f lbs bulk NaHCO3 across the %.1f-hr firing to neutralize SO2 -> Na2SO3/Na2SO4, keep sump pH 7.5-8.5, and skim tar/fly-ash sludge between firings.", drain.BakingSodaLbsPerFiring, project.FiringDurationHours),
				InspectionInterval: "Every 10-15 solid-fuel firings (inspect pre-quench flue joints, 316L quench welds & ash strainer)",
			}
		}
		if project.VaporGlazeMode == VaporGlazeSoda {
			return CorrosionAssessment{
				Status:             StatusOK,
				Tier:               project.CorrosionTier,
				TierLabel:          tierLabel,
				MaterialSummary:    fmt.Sprintf("%s: Soda ash (Na2CO3) vapor glazing generates zero HCl acid gas — standard 316L SS quench/venturi + Sch 80 CPVC packed column avoids chloride pitting and delivers long service life.", tierLabel),
				SodaComparison:     "Zero HCl acid gas load (0 ppm HCl, 0 lbs baking soda required) allows standard 316L SS and Sch 80 CPVC hardware; periodically rinse dried soda deposits from spray nozzles and the 50-mesh pump strainer.",
				InspectionInterval: "Every 25-30 firings (annual weld, gasket & spray-nozzle inspection)",
			}
		}
		return CorrosionAssessment{
			Status:             StatusOK,
			Tier:               project.CorrosionTier,
			TierLabel:          tierLabel,
			MaterialSummary:    fmt.Sprintf("%s: No salt/acid vapor load — standard 316L SS hot quench/venturi + Sch 80 CPVC wet column provides long service life against combustion smoke, ash, and non-acidic fumes.", tierLabel),
			SodaComparison:     "Zero HCl acid gas load (0 ppm HCl, 0 lbs baking soda required) allows standard 316L SS and Sch 80 CPVC hardware; clean the 50-mesh ash strainer and check spray cone uniformity every 25-30 firings.",
			InspectionInterval: "Every 25-30 firings (clean ash strainer and verify spray pattern)",
		}
	default: // VaporGlazeSalt
		so2Note := ""
		if so2PPM > 10.0 {
			so2Note = fmt.Sprintf(" Sulfur / H2SO4 dew-point note (%s): %.0f ppm SO2 (~%.0f F Verhoff-Banchero dew point) — keep pre-quench flues refractory-lined above %.0f F.", design.Input.FuelType, so2PPM, dewF, dewF)
		}
		if project.CorrosionTier == CorrosionTierHeavyC276FRP {
			return CorrosionAssessment{
				Status:             StatusOK,
				Tier:               project.CorrosionTier,
				TierLabel:          tierLabel,
				MaterialSummary:    fmt.Sprintf("%s: Alloy C-276 (UNS N10276) / refractory-lined quench & venturi throat + Derakane vinyl-ester FRP column & blower wheel — immune to hot wet HCl pitting & Cl-SCC at %.0f ppm HCl (~%.0f F quench).%s", tierLabel, hclPPM, design.Quench.OutletTemp.Fahrenheit(), so2Note),
				SodaComparison:     fmt.Sprintf("Salt-firing maintenance guidance: maintain buffered sump pH 7.5-8.5 throughout the %.1f-hr salting window (%.1f lbs bulk NaHCO3 per firing), run a 5-minute clean-water flush during cooldown so NaCl crystals never foul nozzles, and inspect PTFE flange gaskets & refractory liner every 20-25 firings.", saltingHrs, drain.BakingSodaLbsPerFiring),
				InspectionInterval: "Every 20-25 salt firings (inspect PTFE gaskets, refractory liner & nozzle orifices)",
			}
		}
		return CorrosionAssessment{
			Status:             StatusCaution,
			Tier:               project.CorrosionTier,
			TierLabel:          tierLabel,
			MaterialSummary:    fmt.Sprintf("%s — HOT-WET-HCl CARE: Unbuffered hot wet HCl (%.0f ppm @ %.0f F) accelerates chloride pitting & Cl-SCC in 316L SS above 140 F. ALWAYS recirculate alkaline NaHCO3 liquor (pH 8.0-8.5) to BOTH quench & venturi, use bolted replaceable Stage 1-2 spools, or select Heavy Duty C-276/FRP for frequent community firings.%s", tierLabel, hclPPM, design.Quench.OutletTemp.Fahrenheit(), so2Note),
			SodaComparison:     fmt.Sprintf("Salt-firing maintenance guidance: pre-charge the sump to pH 8.0-8.5 before lighting, dose %.1f lbs bulk baking soda across the %.1f-hr salting window, run a 5-minute buffered pH 8 flush during cooldown to clear chloride films, and inspect 316L weld seams & flange crevices every 5-10 salt firings.", drain.BakingSodaLbsPerFiring, saltingHrs),
			InspectionInterval: "Every 5-10 salt firings (inspect 316L weld seams, flange crevices & wall thickness)",
		}
	}
}

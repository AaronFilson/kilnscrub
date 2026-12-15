package studio

import (
	"fmt"
	"math"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// EductorAnalysis quantifies the Dry-Fan Vertical-Downflow Eductor architecture:
// Quench exits out & down to a flanged Tee where a clean dry ambient-air radial fan
// drives motive air straight down into a vertical static venturi -> 90-deg cyclonic
// sweep elbow -> bottom plenum of Stage 3 Packed Bed -> top stack (no wet ID blower).
type EductorAnalysis struct {
	Enabled                    bool     `json:"enabled"`
	Feasible                   bool     `json:"feasible"`
	ValidationBadge            string   `json:"validation_badge,omitempty"`
	QuenchedACFM               float64  `json:"quenched_acfm"`
	MotiveAirCFM               float64  `json:"motive_air_cfm"`
	EntrainmentRatio           float64  `json:"entrainment_ratio"`
	MolarDilutionFactor        float64  `json:"molar_dilution_factor,omitempty"`
	MotiveNozzleDiameterIn     float64  `json:"motive_nozzle_diameter_in"`
	MixingThroatDiameterIn     float64  `json:"mixing_throat_diameter_in"`
	TotalMixedACFM             float64  `json:"total_mixed_acfm"`
	MixedTempF                 float64  `json:"mixed_temp_f"`
	ThermalMarginGainF         float64  `json:"thermal_margin_gain_f"`
	DryFanStaticInWC           float64  `json:"dry_fan_static_inwc"`
	DryFanShaftHP              float64  `json:"dry_fan_shaft_hp"`
	DryFanMotorHP              float64  `json:"dry_fan_motor_hp"`
	DryFanCostUSD              float64  `json:"dry_fan_cost_usd"`
	WetBlowerSavedUSD          float64  `json:"wet_blower_saved_usd"`
	NetBlowerDeltaUSD          float64  `json:"net_blower_delta_usd"`
	EnlargedBedDiameterIn      float64  `json:"enlarged_bed_diameter_in"`
	EnlargedBedActualIDIn      float64  `json:"enlarged_bed_actual_id_in,omitempty"`
	EnlargedBedFloodPct        float64  `json:"enlarged_bed_flood_pct"`
	EnlargedRecircGPM          float64  `json:"enlarged_recirc_gpm,omitempty"`
	Stage3LiquidFluxM3M2Hr     float64  `json:"stage3_liquid_flux_m3_m2_hr,omitempty"`
	Stage3PerrysMWRM3M2Hr      float64  `json:"stage3_perrys_mwr_m3_m2_hr,omitempty"`
	Stage3HTUM                 float64  `json:"stage3_htu_m,omitempty"`
	Stage3HClInletPPM          float64  `json:"stage3_hcl_inlet_ppm,omitempty"`
	Stage3HClOutletPPM         float64  `json:"stage3_hcl_outlet_ppm,omitempty"`
	Stage3HClOutletCentralPPM  float64  `json:"stage3_hcl_outlet_central_ppm,omitempty"`
	Stage3HClOutletPlus30PPM   float64  `json:"stage3_hcl_outlet_plus30_ppm,omitempty"`
	Stage3HClRemovalEfficiency float64  `json:"stage3_hcl_removal_efficiency,omitempty"`
	PositivePressureInWC       float64  `json:"positive_pressure_inwc"`
	EductorEfficiencyPct       float64  `json:"eductor_efficiency_pct"`
	CyclonicSweepElbowIn       float64  `json:"cyclonic_sweep_elbow_in"`
	Summary                    string   `json:"summary"`
	Warnings                   []string `json:"warnings"`
	mixedInletGas              model.GasComposition
	mixedOutletGas             model.GasComposition
	stage2Venturi              model.VenturiResult
	stage3BedDPPa              float64
	stage3DemisterDPPa         float64
	stage3FloodVelMS           float64
	stage3SuperficialVelMS     float64
	stage3WettedFrac           float64
	stage3PackVolM3            float64
	stage3HTUCentral           float64
	stage3HTUPlus30            float64
	stage3NaHCO3HClKgHr        float64
	stage3SO2InletPPM          float64
	stage3SO2OutletPPM         float64
	stage3SO2RemovalEff        float64
	dryFanDPPa                 float64
}

// ParallelBedAnalysis quantifies replacing a single large industrial packed column
// with a shell-less Uniseal flat-plate bundle of N parallel 2", 3", or 4" stock
// plumbing pipes (NO external large pipe shell or industrial flanges) and packing
// sized to keep wall-channeling ratio D/d_p >= 7.5.
type ParallelBedAnalysis struct {
	Enabled             bool     `json:"enabled"`
	ShelllessPlenum     bool     `json:"shellless_plenum"`
	ValidationBadge     string   `json:"validation_badge,omitempty"`
	PipeMaterial        string   `json:"pipe_material"`
	PipeNominalIn       float64  `json:"pipe_nominal_in"`
	PipeActualIDIn      float64  `json:"pipe_actual_id_in"`
	PipeCount           int      `json:"pipe_count"`
	PackingDiameterIn   float64  `json:"packing_diameter_in"`
	WallRatioDToDp      float64  `json:"wall_ratio_d_to_dp"`
	BedDPInWC           float64  `json:"bed_dp_inwc"`
	SingleColumnDPInWC  float64  `json:"single_column_dp_inwc"`
	ActualFloodPct      float64  `json:"actual_flood_pct"`
	SingleColumnCostUSD float64  `json:"single_column_cost_usd"`
	ManifoldCostUSD     float64  `json:"manifold_cost_usd"`
	CostDeltaUSD        float64  `json:"cost_delta_usd"`
	RecircFlowGPM       float64  `json:"recirc_flow_gpm,omitempty"`
	LiquidFluxM3M2Hr    float64  `json:"liquid_flux_m3_m2_hr,omitempty"`
	Summary             string   `json:"summary"`
	Notes               []string `json:"notes"`
}

// ParallelVenturiAnalysis quantifies splitting Stage 2 into N (2-4) parallel smaller
// venturi throats built from off-the-shelf 316L sanitary concentric reducers.
type ParallelVenturiAnalysis struct {
	Enabled          bool     `json:"enabled"`
	ThroatCount      int      `json:"throat_count"`
	ThroatDiameterIn float64  `json:"throat_diameter_in"`
	InletFittingIn   float64  `json:"inlet_fitting_in"`
	ThroatDPInWC     float64  `json:"throat_dp_inwc"`
	SingleDPInWC     float64  `json:"single_dp_inwc"`
	PluggingRisk     string   `json:"plugging_risk"`
	SingleCostUSD    float64  `json:"single_cost_usd"`
	MultiCostUSD     float64  `json:"multi_cost_usd"`
	CostDeltaUSD     float64  `json:"cost_delta_usd"`
	TurndownBenefit  string   `json:"turndown_benefit"`
	Summary          string   `json:"summary"`
	Notes            []string `json:"notes"`
}

// BlowerDriveAnalysis evaluates the selected Phase 8 blower / motive drive architecture
// (industrial radial+VFD, side-channel ring blower, dual 3-stage tangential bypass blowers,
// shop-compressor twin-fluid air-atomize + medium-pressure radial blower, or compressor eductor).
type BlowerDriveAnalysis struct {
	Option             string   `json:"option"`
	Label              string   `json:"label"`
	ValidationBadge    string   `json:"validation_badge,omitempty"`
	FanCostUSD         float64  `json:"fan_cost_usd"`
	BaselineFanCostUSD float64  `json:"baseline_fan_cost_usd"`
	CostDeltaUSD       float64  `json:"cost_delta_usd"`
	RequiredStaticInWC float64  `json:"required_static_inwc"`
	ThroatVelocityMS   float64  `json:"throat_velocity_m_s"`
	DropletUm          float64  `json:"droplet_um"`
	MotorHP            float64  `json:"motor_hp"`
	Voltage            int      `json:"voltage"`
	Feasible           bool     `json:"feasible"`
	Summary            string   `json:"summary"`
	Caveats            []string `json:"caveats"`
}

// CompressorAnalysis evaluates a studio's existing shop air compressor in BOTH roles:
// (1) driving main scrubber airflow via an air-amplifier eductor (usually infeasible at
// studio scale due to backpressure entrainment collapse), and (2) powering a $75 twin-fluid
// air-atomizing venturi nozzle (25 um droplets, ~4-6 SCFM @ 40 PSI, slashing venturi dP
// and blower cost by $1,000+). Always evaluated on every StudioEvaluation.
type CompressorAnalysis struct {
	AvailableSCFM       float64 `json:"available_scfm"`
	EductorSCFMNeeded   float64 `json:"eductor_scfm_needed"`
	EductorHPNeeded     float64 `json:"eductor_hp_needed"`
	EductorFeasible     bool    `json:"eductor_feasible"`
	EductorVerdict      string  `json:"eductor_verdict"`
	AtomizeSCFMNeeded   float64 `json:"atomize_scfm_needed"`
	AtomizeFeasible     bool    `json:"atomize_feasible"`
	AtomizeDropletUm    float64 `json:"atomize_droplet_um"`
	AtomizeDPSavedInWC  float64 `json:"atomize_dp_saved_inwc"`
	AtomizeCostSavedUSD float64 `json:"atomize_cost_saved_usd"`
	AtomizeVerdict      string  `json:"atomize_verdict"`
}

// PackingMediaAnalysis evaluates Stage 3 random packing media choices:
// commercial PP Pall rings, bulk aquaculture bio-balls, or DIY potter-extruded stoneware
// ceramic Raschig rings (honestly computing higher irrigated Robbins bed dP and weight).
type PackingMediaAnalysis struct {
	Option               string  `json:"option"`
	Label                string  `json:"label"`
	DiameterIn           float64 `json:"diameter_in"`
	Voidage              float64 `json:"voidage"`
	BedDPInWC            float64 `json:"bed_dp_inwc"`
	MediaCostUSD         float64 `json:"media_cost_usd"`
	BaselineMediaCostUSD float64 `json:"baseline_media_cost_usd"`
	CostDeltaUSD         float64 `json:"cost_delta_usd"`
	Summary              string  `json:"summary"`
}

// ArchitectureOptionsResult summarizes all Phase 7 & Phase 8 selectable cost, time,
// footprint, blower drive, packing media, compressor, and stage-design options.
type ArchitectureOptionsResult struct {
	StageAlignment      string                  `json:"stage_alignment"`
	PackedBedLayout     string                  `json:"packed_bed_layout"`
	VenturiLayout       string                  `json:"venturi_layout"`
	CompactFootprint    bool                    `json:"compact_footprint"`
	SharedBaffledSump   bool                    `json:"shared_baffled_sump"`
	ControlTier         string                  `json:"control_tier"`
	BaselineCostUSD     float64                 `json:"baseline_cost_usd"`
	SelectedCostUSD     float64                 `json:"selected_cost_usd"`
	CostDeltaUSD        float64                 `json:"cost_delta_usd"`
	ControlDeltaUSD     float64                 `json:"control_delta_usd"`
	SumpDeltaUSD        float64                 `json:"sump_delta_usd"`
	FootprintLengthFt   float64                 `json:"footprint_length_ft"`
	FootprintWidthFt    float64                 `json:"footprint_width_ft"`
	FootprintAreaSqFt   float64                 `json:"footprint_area_sqft"`
	BaselineLengthFt    float64                 `json:"baseline_length_ft"`
	FootprintSavingsPct float64                 `json:"footprint_savings_pct"`
	Eductor             EductorAnalysis         `json:"eductor"`
	ParallelBed         ParallelBedAnalysis     `json:"parallel_bed"`
	ParallelVenturi     ParallelVenturiAnalysis `json:"parallel_venturi"`
	BlowerDrive         BlowerDriveAnalysis     `json:"blower_drive"`
	Compressor          CompressorAnalysis      `json:"compressor"`
	PackingMedia        PackingMediaAnalysis    `json:"packing_media"`
	SavingsSummary      []string                `json:"savings_summary"`
	Warnings            []string                `json:"warnings"`
}

var stdNemaMotorHPs = []float64{
	0.25, 0.33, 0.5, 0.75, 1.0, 1.5, 2.0, 3.0, 5.0, 7.5, 10.0, 15.0, 20.0,
}

func pickNemaMotorHP(shaftHP float64) float64 {
	req := shaftHP * 1.20
	for _, hp := range stdNemaMotorHPs {
		if hp >= req {
			return hp
		}
	}
	return math.Ceil(req/5.0) * 5.0
}

// dryFanUnitCost returns budgetary COTS pricing for a clean dry-air steel/aluminum
// radial pressure blower + VFD in NEMA 4X enclosure (significantly cheaper than wet FRP/316L).
func dryFanUnitCost(hp float64) (fanCost, vfdCost, weightKg float64) {
	const nema4X = 165.0
	switch {
	case hp <= 0.5:
		return 345, 175 + nema4X, 18.0
	case hp <= 1.0:
		return 460, 215 + nema4X, 24.0
	case hp <= 1.5:
		return 585, 265 + nema4X, 30.0
	case hp <= 2.0:
		return 695, 310 + nema4X, 36.0
	case hp <= 3.0:
		return 885, 395 + nema4X, 46.0
	case hp <= 5.0:
		return 1180, 520 + nema4X, 62.0
	default:
		return round2(1180 + 210*(hp-5.0)), round2(520 + nema4X + 110*(hp-5.0)), round2(62.0 + 10.0*(hp-5.0))
	}
}

// mediumPressureAirAtomizeBlowerCost returns budgetary COTS pricing for the medium-pressure
// cast-aluminum radial blower (~10-14 inWC) + simple VFD/NEMA 4X + $75 twin-fluid air-atomizing nozzle.
func mediumPressureAirAtomizeBlowerCost(project StudioProject, hp float64) (totalCost, weightKg float64) {
	const (
		twinFluidNozzleCost = 75.0 // COTS 316L twin-fluid air-atomizing venturi nozzle + 40 PSI regulator
	)
	var blowerCost, vfdDamperCost float64
	switch {
	case hp <= 0.5:
		blowerCost, vfdDamperCost, weightKg = 295.0, 255.0, 15.0
	case hp <= 1.5:
		blowerCost, vfdDamperCost, weightKg = 360.0, 315.0, 20.0
	case hp <= 2.0:
		blowerCost, vfdDamperCost, weightKg = 440.0, 360.0, 26.0
	default:
		blowerCost = round2(440.0 + 140.0*(hp-2.0))
		vfdDamperCost = round2(360.0 + 95.0*(hp-2.0))
		weightKg = round2(26.0 + 7.0*(hp-2.0))
	}
	if project.CorrosionTier == CorrosionTierHeavyC276FRP {
		blowerCost = round2(blowerCost * 1.30)
	}
	return round2(blowerCost + vfdDamperCost + twinFluidNozzleCost), weightKg
}

func baselineProjectFor(p StudioProject) StudioProject {
	baseProj := p.Normalize()
	baseProj.StageAlignment = StageAlignmentInlineIDBlower
	baseProj.PackedBedLayout = PackedBedLayoutSingleColumn
	baseProj.VenturiLayout = VenturiLayoutSingleThroat
	baseProj.CompactFootprint = false
	baseProj.SharedBaffledSump = true
	baseProj.ControlTier = ControlTierRPiModbus
	baseProj.BlowerDriveOption = BlowerDriveIndustrialRadialVFD
	baseProj.ParallelPipeSizeIn = 4.0
	baseProj.PackingMediaOption = PackingMediaPPPallRings
	return baseProj
}

func resolveBaselineDesign(p StudioProject, activeDesign model.ScrubberDesign) model.ScrubberDesign {
	pNorm := p.Normalize()
	if pNorm.BlowerDriveOption != BlowerDriveCompressorAirAtomize &&
		pNorm.PackingMediaOption == PackingMediaPPPallRings &&
		pNorm.PackedBedLayout != PackedBedLayoutParallelManifold &&
		pNorm.StageAlignment != StageAlignmentEductorDryFan {
		return activeDesign
	}
	baseProj := baselineProjectFor(pNorm)
	if baseDesign, err := scrubber.NewDesigner().Design(baseProj.EffectiveDesignInput()); err == nil {
		return baseDesign
	}
	return activeDesign
}

// solveMixedAirState solves the psychrometric equilibrium temperature T_mix [K],
// mixed volumetric flow Q_mix [m^3/s], mixed density rho_mix [kg/m^3], mixed
// gas mass flow m_mix [kg/s], and molar flow rates [mol/s] when quenched flue gas mixes with dry ambient motive air.
func solveMixedAirState(quenched model.GasComposition, qMotiveM3S float64, pAmbPa float64) (tMixK model.Kelvin, qMixM3S, rhoMix, mMix float64) {
	tMixK, qMixM3S, rhoMix, mMix, _, _, _ = solveMixedAirStateDetailed(quenched, qMotiveM3S, pAmbPa)
	return tMixK, qMixM3S, rhoMix, mMix
}

func solveMixedAirStateDetailed(quenched model.GasComposition, qMotiveM3S float64, pAmbPa float64) (tMixK model.Kelvin, qMixM3S, rhoMix, mMix, nTotalMolS, nMotiveMolS, nH2OFinalMolS float64) {
	tAmbK := float64(model.FahrenheitToKelvin(70.0)) // conservative studio ambient for thermal margin
	tQuenchK := float64(quenched.Temperature)
	if tQuenchK <= tAmbK+1.0 {
		tQuenchK = tAmbK + 1.0
	}
	if pAmbPa <= 0 {
		pAmbPa = float64(model.StandardPressurePa)
	}

	const (
		mwAir = model.DryAirMWKgPerMol
		mwH2O = model.WaterMWKgPerMol
		cpAir = 1006.0    // J/(kg*K)
		cpVap = 1900.0    // J/(kg*K)
		hfg   = 2360000.0 // latent heat of condensation ~130-150 F [J/kg]
	)
	rhoAmb := (pAmbPa * mwAir) / (model.UniversalGasConst * tAmbK)
	mMotive := qMotiveM3S * rhoAmb
	nMotive := mMotive / mwAir

	nQuench := quenched.MolarFlowMolPerSec
	if nQuench <= 0 && quenched.VolumetricFlow > 0 {
		nQuench = pAmbPa * float64(quenched.VolumetricFlow) / (model.UniversalGasConst * tQuenchK)
	}
	nH2OIn := nQuench * quenched.H2O
	nDryQuench := math.Max(1e-6, nQuench-nH2OIn)
	mH2OIn := nH2OIn * mwH2O
	mQuench := float64(quenched.MassFlow)
	mDryQuench := math.Max(1e-6, mQuench-mH2OIn)

	// Energy residual f(T) = heat released by quench cooling + condensation - heat absorbed by dry motive air.
	// At T = tAmbK, f(T) > 0; at T = tQuenchK, f(T) < 0.
	nDryTotal := nDryQuench + nMotive
	evalState := func(tK float64) (res float64, nH2OVap float64) {
		pSat := waterPsatSafePa(model.Kelvin(tK))
		if pSat > 0.95*pAmbPa {
			pSat = 0.95 * pAmbPa
		}
		nH2OSat := nDryTotal * pSat / math.Max(pAmbPa-pSat, 100.0)
		nH2OVap = math.Min(nH2OIn, nH2OSat)
		mCond := math.Max(0.0, (nH2OIn-nH2OVap)*mwH2O)
		qRel := (mDryQuench*1040.0+mH2OIn*cpVap)*(tQuenchK-tK) + mCond*hfg
		qAbs := mMotive * cpAir * (tK - tAmbK)
		return qRel - qAbs, nH2OVap
	}

	lo, hi := tAmbK, tQuenchK
	var nH2OFinal float64
	for i := 0; i < 40; i++ {
		mid := 0.5 * (lo + hi)
		r, nVap := evalState(mid)
		nH2OFinal = nVap
		if r > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	tFinal := 0.5 * (lo + hi)
	nTotal := nDryTotal + nH2OFinal
	mMix = mDryQuench + mMotive + nH2OFinal*mwH2O
	qMixM3S = nTotal * model.UniversalGasConst * tFinal / pAmbPa
	rhoMix = mMix / math.Max(qMixM3S, 1e-6)
	return model.Kelvin(tFinal), qMixM3S, rhoMix, mMix, nTotal, nMotive, nH2OFinal
}

func analyzeEductor(project StudioProject, design model.ScrubberDesign) EductorAnalysis {
	return analyzeEductorWithBedDP(project, design, 0)
}

func analyzeEductorWithBedDP(project StudioProject, design model.ScrubberDesign, overrideBedDPPa float64) EductorAnalysis {
	enabled := project.StageAlignment == StageAlignmentEductorDryFan
	baseDesign := resolveBaselineDesign(project, design)
	quenchedQ := float64(design.QuenchedGas.VolumetricFlow)
	quenchedACFM := design.QuenchedGas.VolumetricFlow.CFM()
	if quenchedQ <= 0 || quenchedACFM <= 0 {
		quenchedACFM = math.Max(50.0, baseDesign.Blower.FlowACFM)
		quenchedQ = float64(model.CFMToCubicMetersPerSec(quenchedACFM))
	}

	pAmb := float64(design.Input.AmbientPressurePa)
	if pAmb <= 0 {
		pAmb = float64(model.StandardPressurePa)
	}

	// Upstream suction load the eductor must draw (hot flue duct + quench + target kiln draft).
	suctionInWC := design.Blower.Breakdown.DuctInWC + design.Blower.Breakdown.QuenchInWC + design.Blower.Breakdown.KilnDraftInWC
	if suctionInWC < 0.5 {
		suctionInWC = 0.8
	}

	// Initial entrainment ratio R = Q_motive / Q_quenched (~1.25-1.55 depending on positive bed load).
	basePosInWC := baseDesign.PackedBed.TotalPressureDropInWC + 0.60 // +0.35 sweep elbow + 0.25 stack exit
	entrainRatio := math.Max(1.25, math.Min(1.60, 1.25+0.08*basePosInWC))
	qMotiveM3S := entrainRatio * quenchedQ
	motiveCFM := model.CubicMetersPerSec(qMotiveM3S).CFM()

	// Exact psychrometric mixed state entering the 90-deg sweep elbow & Stage 3 packed bed.
	tMixK, qMixM3S, rhoMix, mMix, nTotalMolS, nMotiveMolS, nH2OFinalMolS := solveMixedAirStateDetailed(design.QuenchedGas, qMotiveM3S, pAmb)
	mixedTempF := round1(tMixK.Fahrenheit())
	quenchTempF := design.Quench.OutletTemp.Fahrenheit()
	if quenchTempF <= 0 {
		quenchTempF = 184.0
	}
	thermalMarginGainF := round1(math.Max(0.0, quenchTempF-mixedTempF))
	totalMixedACFM := round1(model.CubicMetersPerSec(qMixM3S).CFM())

	nQuenchMolS := design.QuenchedGas.MolarFlowMolPerSec
	if nQuenchMolS <= 0 {
		nQuenchMolS = pAmb * quenchedQ / (model.UniversalGasConst * math.Max(float64(design.QuenchedGas.Temperature), 300.0))
	}
	molarDilution := nTotalMolS / math.Max(nQuenchMolS, 1e-6)

	// Size enlarged Stage 3 packed column for mixed flow using active flooding correlation (<= 75% flood)
	// and unified recirculation liquid flow (>= Perry's Table 14-16 MWR across the enlarged column!).
	fp := design.Input.PackingFactor
	if fp <= 0 {
		fp = 170.0
	}
	packDiamM := float64(design.Input.PackingDiameter)
	if packDiamM <= 0 {
		packDiamM = 0.0254
	}
	voidage := design.Input.PackingVoidage
	if voidage <= 0 || voidage >= 1 {
		voidage = 0.90
	}
	isCeramic := voidage <= 0.78
	specArea := design.Input.PackingSpecificArea
	if specArea <= 0 {
		refArea := 207.0
		if isCeramic {
			refArea = 190.0
		}
		specArea = refArea * (0.0254 / packDiamM)
	}
	rhoLMix, muLMix, sigmaLMix := thermo.LiquidWaterProperties(tMixK)
	if rhoLMix <= 0 {
		rhoLMix = float64(model.WaterDensity)
	}
	if muLMix <= 0 {
		muLMix = 0.00047
	}
	perrysMWRM3M2Hr := scrubber.ComputePerrysMinimumWettingRateM3M2Hr(specArea, isCeramic, sigmaLMix)

	catalog := packedCPVCCatalog
	if project.CorrosionTier == CorrosionTierHeavyC276FRP {
		catalog = packedFRPCatalog
	}
	enlargedDiamIn := catalog[len(catalog)-1].nominalIn
	enlargedIDIn := catalog[len(catalog)-1].actualID
	qRecircMix := math.Max(0.0028*qMixM3S, float64(baseDesign.PackedBed.RecirculationFlow))
	vFloodMix := 2.4
	for _, spec := range catalog {
		dM := float64(model.InchesToMeters(spec.actualID))
		area := math.Pi * dM * dM / 4.0
		qCand := math.Max(math.Max(0.0028*qMixM3S, (perrysMWRM3M2Hr/3600.0)*area), float64(baseDesign.PackedBed.RecirculationFlow))
		vf := 2.4
		if vfCalc, err := scrubber.FloodingVelocityWithBasis(qCand*rhoLMix, mMix, rhoMix, rhoLMix, fp, muLMix, design.Input.FloodingCorrelation); err == nil && vfCalc > 0 {
			vf = float64(vfCalc)
		}
		pct := (qMixM3S / area) / vf * 100.0
		if pct <= 72.0 {
			enlargedDiamIn = spec.nominalIn
			enlargedIDIn = spec.actualID
			qRecircMix = qCand
			vFloodMix = vf
			break
		}
		qRecircMix = qCand
		vFloodMix = vf
	}
	enlargedArea := math.Pi * math.Pow(float64(model.InchesToMeters(enlargedIDIn)), 2) / 4.0
	qRecircMix = math.Max(math.Max(0.0028*qMixM3S, (perrysMWRM3M2Hr/3600.0)*enlargedArea), float64(baseDesign.PackedBed.RecirculationFlow))
	if vfCalc, err := scrubber.FloodingVelocityWithBasis(qRecircMix*rhoLMix, mMix, rhoMix, rhoLMix, fp, muLMix, design.Input.FloodingCorrelation); err == nil && vfCalc > 0 {
		vFloodMix = float64(vfCalc)
	}
	vSupMix := qMixM3S / math.Max(enlargedArea, 1e-6)
	enlargedFloodPct := round1((vSupMix / vFloodMix) * 100.0)
	recircMixGPM := round2(model.CubicMetersPerSec(qRecircMix).GPM())
	liqFluxMixM3M2Hr := round2((qRecircMix / math.Max(enlargedArea, 1e-6)) * 3600.0)

	// Recompute Stage 3 HCl absorption on the molar-diluted, cooler (~140 F) mixed stream entering the enlarged column.
	packHeightM := float64(design.PackedBed.PackingHeight)
	if packHeightM <= 0 {
		packHeightM = 1.50
	}
	nN2 := nQuenchMolS*design.QuenchedGas.N2 + 0.79*nMotiveMolS
	nO2 := nQuenchMolS*design.QuenchedGas.O2 + 0.21*nMotiveMolS
	nCO2 := nQuenchMolS * design.QuenchedGas.CO2
	nHCl := nQuenchMolS * design.QuenchedGas.HCl
	nSO2 := nQuenchMolS * design.QuenchedGas.SO2
	nSpecSum := math.Max(1e-6, nN2+nO2+nCO2+nH2OFinalMolS+nHCl+nSO2)
	mixedInletGas := model.GasComposition{
		N2:                 nN2 / nSpecSum,
		O2:                 nO2 / nSpecSum,
		CO2:                nCO2 / nSpecSum,
		H2O:                nH2OFinalMolS / nSpecSum,
		HCl:                nHCl / nSpecSum,
		SO2:                nSO2 / nSpecSum,
		MolarFlowMolPerSec: nSpecSum,
		Temperature:        tMixK,
		Pressure:           model.Pascal(pAmb),
	}
	_ = thermo.PopulateGasProperties(&mixedInletGas)
	muGMix := float64(mixedInletGas.Viscosity)
	if muGMix <= 0 {
		muGMix = 1.80e-5
	}
	dGasHClMix := scrubber.HClGasDiffusivityBrokawBlanc(mixedInletGas)
	sigmaCrit := design.Input.PackingCriticalSurfaceTension
	if sigmaCrit <= 0 {
		sigmaCrit = 0.0305
		if isCeramic {
			sigmaCrit = 0.061
		}
	}
	wettedFracMix, _, ondaCentralHTUMix, ondaErr := scrubber.ComputeOndaGasHTU(
		mMix/math.Max(enlargedArea, 1e-6),
		nSpecSum/math.Max(enlargedArea, 1e-6),
		(qRecircMix/math.Max(enlargedArea, 1e-6))*rhoLMix,
		rhoMix, muGMix, dGasHClMix,
		float64(tMixK), pAmb,
		rhoLMix, muLMix, sigmaLMix, sigmaCrit,
		specArea, packDiamM,
		mixedInletGas.HCl, mixedInletGas.HCl*0.01,
	)
	if ondaErr != nil || ondaCentralHTUMix <= 0 {
		ondaCentralHTUMix = float64(baseDesign.PackedBed.HTUCentral)
		if ondaCentralHTUMix <= 0 {
			ondaCentralHTUMix = 0.34
		}
		wettedFracMix = 0.45
	}
	ondaPlus30HTUMix := ondaCentralHTUMix * 1.30
	_, _, bsRefArea, bsRefVoid := scrubber.BilletSchultesPackingParams(packDiamM, isCeramic)
	bsArea := bsRefArea
	if design.Input.PackingSpecificArea > 0 {
		bsArea = specArea
	}
	bsVoid := voidage
	if !isCeramic && math.Abs(bsVoid-0.90) < 0.03 {
		bsVoid = bsRefVoid
	} else if isCeramic && math.Abs(bsVoid-0.74) < 0.07 {
		bsVoid = bsRefVoid
	}
	bsWet, _, bsHTUMix, bsErr := scrubber.ComputeBilletSchultesGasHTUForSize(
		vSupMix,
		nSpecSum/math.Max(enlargedArea, 1e-6),
		qRecircMix/math.Max(enlargedArea, 1e-6),
		rhoMix, muGMix, dGasHClMix,
		float64(tMixK), pAmb,
		rhoLMix, muLMix, sigmaLMix,
		bsArea, bsVoid, packDiamM, isCeramic,
		mixedInletGas.HCl, mixedInletGas.HCl*0.01,
	)
	if bsErr != nil || bsHTUMix <= 0 {
		bsHTUMix = ondaCentralHTUMix
	}
	htuMix := ondaCentralHTUMix
	switch design.Input.AbsorberHTUBasis {
	case model.AbsorberHTUOndaPlus30:
		htuMix = ondaPlus30HTUMix
	case model.AbsorberHTUBilletSchultes:
		htuMix = bsHTUMix
		if bsErr == nil && bsWet > 0 {
			wettedFracMix = math.Min(1.0, bsWet)
		}
	case model.AbsorberHTUEmpiricalCornell:
		cornellHTUMix := scrubber.ComputeCornellGasHTU(
			float64(model.InchesToMeters(enlargedIDIn)),
			packHeightM,
			packDiamM,
			enlargedFloodPct,
			(qRecircMix/math.Max(enlargedArea, 1e-6))*rhoLMix,
			rhoMix, muGMix, dGasHClMix, rhoLMix, muLMix, sigmaLMix, isCeramic,
		)
		if cornellHTUMix > 0 {
			htuMix = cornellHTUMix
		}
	}
	hclEffMix := math.Min(0.999999, 1.0-math.Exp(-packHeightM/math.Max(htuMix, 1e-6)))
	hclInPPMMix := mixedInletGas.HCl * 1e6
	hclOutPPMMix := hclInPPMMix * (1.0 - hclEffMix)
	hclOutCentralPPMMix := hclInPPMMix * math.Exp(-packHeightM/math.Max(ondaCentralHTUMix, 1e-6))
	hclOutPlus30PPMMix := hclInPPMMix * math.Exp(-packHeightM/math.Max(ondaPlus30HTUMix, 1e-6))

	nHClOut := nHCl * (1.0 - hclEffMix)
	nHClCaptured := nHCl * hclEffMix
	naHCO3HClKgHrMix := nHClCaptured * 3600.0 * model.NaHCO3MWKgPerMol

	so2InPPMMix := mixedInletGas.SO2 * 1e6
	so2RemovalMix := 0.0
	so2OutPPMMix := 0.0
	nSO2Out := nSO2
	if so2InPPMMix > 0 {
		so2Base := math.Min(0.999, 1.0-math.Exp(-packHeightM/math.Max(htuMix*1.45, 1e-6)))
		sumpLiters := math.Max(150.0, float64(design.PackedBed.SumpVolume)*1000.0)
		estSIV := (nSO2 * so2Base * math.Max(1.0, design.Input.FiringDurationHours) * 3600.0 * 0.5) / sumpLiters
		sumpPH := design.Input.SumpPHTarget
		if sumpPH <= 0 {
			sumpPH = 7.8
		}
		eqSO2PPM := scrubber.ComputeSO2EquilibriumBackPressurePPM(float64(tMixK), pAmb, sumpPH, estSIV)
		if eqSO2PPM > 0 {
			vleCeil := math.Max(0.0, 1.0-eqSO2PPM/so2InPPMMix)
			if so2Base > vleCeil {
				so2Base = vleCeil
			}
		}
		so2RemovalMix = so2Base
		so2OutPPMMix = so2InPPMMix * (1.0 - so2RemovalMix)
		nSO2Out = nSO2 * (1.0 - so2RemovalMix)
	}
	nOutSum := math.Max(1e-6, nN2+nO2+nCO2+nH2OFinalMolS+nHClOut+nSO2Out)
	mixedOutletGas := model.GasComposition{
		N2:                 nN2 / nOutSum,
		O2:                 nO2 / nOutSum,
		CO2:                nCO2 / nOutSum,
		H2O:                nH2OFinalMolS / nOutSum,
		HCl:                nHClOut / nOutSum,
		SO2:                nSO2Out / nOutSum,
		MolarFlowMolPerSec: nOutSum,
		Temperature:        tMixK,
		Pressure:           model.Pascal(pAmb),
	}
	_ = thermo.PopulateGasProperties(&mixedOutletGas)

	// Recompute Robbins (1991) irrigated bed dP + chevron demister dP + 90-deg sweep elbow + stack exit for positive pressure.
	bedDPPa := 200.0
	if overrideBedDPPa > 0 {
		bedDPPa = overrideBedDPPa
	} else if robDP, err := scrubber.RobbinsIrrigatedPressureDrop(fp, vSupMix, rhoMix, qRecircMix/math.Max(enlargedArea, 1e-6), rhoLMix, muLMix, packHeightM); err == nil {
		bedDPPa = float64(robDP)
	}
	demisterDPPa := float64(scrubber.ChevronDemisterPressureDrop(vSupMix, rhoMix))
	sweepElbowPa := float64(model.InWCToPascal(0.40))
	stackExitPa := float64(model.InWCToPascal(0.25))
	positivePressureInWC := round2(model.Pascal(bedDPPa + demisterDPPa + sweepElbowPa + stackExitPa).InWC())

	// 1D variable-density coaxial gas-jet + throat-spray momentum conservation
	// (Flügel 1941, NACA TM 982 §IV "Jet pumps for dissimilar substances"; Manganiello & Bogatsky 1945,
	// NACA Report 818; Keenan, Neumann & Lustwerk 1950, J. Appl. Mech. 17:299-309):
	// Sizes BOTH the cylindrical mixing throat diameter D_t and primary dry-air motive
	// nozzle diameter D_n across control volume [nozzle plane 1 -> mixing exit plane 2 -> diffuser]:
	//   (P_2 - P_1)*A_t = m_m*v_n + m_s*v_s - (m_m + m_s)*v_t - m_L*(phi_L*v_t) - K_wall*(0.5*rho_mix*v_t^2)*A_t
	// with suction entry P_1 = P_amb - dP_suction - 0.5*rho_s*v_s^2/C_s^2,
	// diffuser recovery P_out - P_2 = C_p,diff * 0.5 * rho_mix * v_t^2 (P_out = P_amb + dP_pos),
	// and motive fan total pressure dP_fan = (P_1 - P_amb) + 0.5*rho_m*v_n^2/C_d^2.
	tAmbMotiveK := float64(design.Input.AmbientTempK)
	if tAmbMotiveK <= 200.0 {
		tAmbMotiveK = float64(model.FahrenheitToKelvin(70.0))
	}
	rhoMotive := (pAmb * model.DryAirMWKgPerMol) / (model.UniversalGasConst * tAmbMotiveK)
	mMotive := qMotiveM3S * rhoMotive
	rhoSuction := float64(design.QuenchedGas.Density)
	if rhoSuction <= 0 {
		rhoSuction = 0.78
	}
	mSuction := float64(design.QuenchedGas.MassFlow)
	if mSuction <= 0 {
		mSuction = quenchedQ * rhoSuction
	}
	mSprayKgS := float64(baseDesign.Venturi.LiquidFlow) * rhoLMix
	if mSprayKgS <= 0 {
		mSprayKgS = 0.0012 * qMixM3S * rhoLMix
	}

	const (
		targetMixThroatVelMS = 32.0 // target mixed gas velocity in constant-area mixing tube [m/s]
		cdNozzle             = 0.96 // smooth converging motive air nozzle discharge coefficient
		csSuction            = 0.92 // annular secondary suction entry velocity coefficient
		cpDiffuser           = 0.72 // 7-deg conical diffuser static pressure recovery coefficient
		kWallMix             = 0.10 // mixing-tube L/D~6 wall friction factor
		phiLiquidSlip        = 0.35 // fraction of mixed gas velocity imparted to radial throat wash spray
	)
	suctionPa := float64(model.InWCToPascal(suctionInWC))
	posPa := bedDPPa + demisterDPPa + sweepElbowPa + stackExitPa

	rawDtM := math.Sqrt(4.0 * qMixM3S / (math.Pi * targetMixThroatVelMS))
	mixThroatIn := math.Max(1.75, math.Round(model.Meters(rawDtM).Inches()*4.0)/4.0)
	dtM := float64(model.InchesToMeters(mixThroatIn))
	areaThroat := math.Pi * dtM * dtM / 4.0
	vThroat := qMixM3S / areaThroat

	// Bisect motive nozzle diameter D_n in [0.18*D_t, 0.78*D_t] to satisfy 1D axial momentum balance.
	momentumResidual := func(dnM float64) (resN float64, p1RelPa float64, vnMS float64) {
		an := math.Pi * dnM * dnM / 4.0
		as := math.Max(1e-6, areaThroat-an)
		vnMS = qMotiveM3S / an
		vs := quenchedQ / as
		p1RelPa = -suctionPa - 0.5*rhoSuction*vs*vs/(csSuction*csSuction)
		p2ReqRelPa := posPa - cpDiffuser*0.5*rhoMix*vThroat*vThroat
		forceReq := (p2ReqRelPa - p1RelPa) * areaThroat
		forceAvail := mMotive*vnMS + mSuction*vs - (mMotive+mSuction)*vThroat -
			mSprayKgS*(phiLiquidSlip*vThroat) - kWallMix*0.5*rhoMix*vThroat*vThroat*areaThroat
		return forceAvail - forceReq, p1RelPa, vnMS
	}

	dnLo := 0.18 * dtM
	dnHi := 0.78 * dtM
	for iter := 0; iter < 48; iter++ {
		mid := 0.5 * (dnLo + dnHi)
		res, _, _ := momentumResidual(mid)
		if res > 0 {
			// Smaller D_n gives higher v_n and positive excess momentum -> move D_n larger toward root.
			dnLo = mid
		} else {
			dnHi = mid
		}
	}
	dnM := 0.5 * (dnLo + dnHi)
	_, p1RelPa, vnMS := momentumResidual(dnM)
	motiveNozzleIn := round2(model.Meters(dnM).Inches())

	dpFanPa := math.Max(posPa+250.0, p1RelPa+0.5*rhoMotive*vnMS*vnMS/(cdNozzle*cdNozzle))
	dryFanStaticInWC := round1(model.Pascal(dpFanPa).InWC())
	dpLiftPa := suctionPa + posPa
	etaEductor := math.Max(0.05, math.Min(0.45, (quenchedQ*dpLiftPa)/math.Max(qMotiveM3S*dpFanPa, 1.0)))
	jetShearDPInWC := round1(model.Pascal(0.5 * rhoMix * vThroat * vThroat * (1.0 - cpDiffuser)).InWC())

	const dryFanEff = 0.65
	dryFanShaftHP := round2((dpFanPa * qMotiveM3S) / (model.WattsPerHP * dryFanEff))
	dryFanMotorHP := pickNemaMotorHP(dryFanShaftHP)

	fanCost, vfdCost, _ := dryFanUnitCost(dryFanMotorHP)
	dryFanCostUSD := round2(fanCost + vfdCost)
	wetBlowerPart := selectWetBlowerVFD(project, baseDesign)
	wetBlowerSavedUSD := wetBlowerPart.UnitCostUSD
	netBlowerDeltaUSD := round2(dryFanCostUSD - wetBlowerSavedUSD)

	sweepElbowIn := math.Max(6.0, math.Ceil(design.Envelope.DuctDiameter.Inches()/2.0)*2.0)
	feasible := dryFanMotorHP <= 10.0 && enlargedFloodPct <= 75.0

	// Evaluate honest Stage 2 aerosol capture inside the coaxial eductor mixing tube (H8):
	// Lower ~32 m/s mixed-throat velocity (Flügel 1941, NACA TM 982; Keenan, Neumann & Lustwerk 1950,
	// J. Appl. Mech. 17:299-309), diluted L/G across Q_mix, and passive Nukiyama & Tanasawa (1939)
	// shear droplets evaluated via Yung, Calvert & Barbarika (1977, EPA-600/2-77-172 Eq. 5-45) yield
	// coarse fly-ash capture but reduced submicron NaCl fume capture vs a 78 m/s inline Venturi.
	stage2Venturi := baseDesign.Venturi
	qSprayM3S := float64(baseDesign.Venturi.LiquidFlow)
	if qSprayM3S <= 0 {
		qSprayM3S = 0.0012 * quenchedQ
	}
	edVentIn := baseDesign.Input
	edVentIn.VenturiThroatVelocity = model.MetersPerSec(vThroat)
	edVentIn.VenturiLGRatio = qSprayM3S / math.Max(qMixM3S, 1e-6)
	edVentIn.VenturiAtomizationMode = model.VenturiAtomizationPassiveThroatShear
	edVentIn.VenturiDropletDiameter = 0
	edDuctRef := model.InchesToMeters(math.Max(sweepElbowIn, mixThroatIn+1.5))
	if edV, vErr := scrubber.SizeVenturi(mixedInletGas, edVentIn, edDuctRef); vErr == nil {
		edV.InletDiameter = baseDesign.Venturi.InletDiameter
		edV.OutletDiameter = baseDesign.Venturi.OutletDiameter
		edV.ConvergingLength = baseDesign.Venturi.ConvergingLength
		edV.DivergingLength = baseDesign.Venturi.DivergingLength
		edV.ThroatDiameter = model.Meters(dtM)
		edV.ThroatLength = model.Meters(6.0 * dtM)
		edV.LiquidFlow = baseDesign.Venturi.LiquidFlow
		edV.LiquidFlowGPM = baseDesign.Venturi.LiquidFlowGPM
		edV.PressureDrop = model.InWCToPascal(jetShearDPInWC)
		edV.PressureDropInWC = jetShearDPInWC
		edV.Material = baseDesign.Venturi.Material
		stage2Venturi = edV
	}

	warnings := []string{
		fmt.Sprintf("OUTDOOR-ONLY POSITIVE PRESSURE WARNING: Downstream of the vertical downflow eductor (90-deg sweep elbow, Stage 3 packed bed, and stack) operates at +%.2f inWC POSITIVE pressure (unlike negative-pressure ID operation). Any loose flange or gasket leaks wet exhaust/HCl OUTWARD — site strictly outdoors with bolted full-face PTFE gaskets and soap-bubble pressure test before firing!", positivePressureInWC),
		fmt.Sprintf("SUBMICRON AEROSOL & DILUTION TRADE-OFF (%.2f\" jet -> %.2f\" throat, ~%.1f inWC unrecovered throat loss vs 18.5 inWC inline Venturi): The coaxial gas-jet eductor captures coarse fly ash while Stage 3 absorbs HCl (motive air dilutes Stage 3 inlet y_HCl by %.2fx molar [%.1f -> %.2f ppm wet] across enlarged %.0f\" column @ %.1f GPM recirc; note dilution lowers ppm while HCl mass emission g/hr tracks bed NTU), but yields lower 0.3-0.5 um submicron NaCl fume capture than a high-energy inline Venturi.",
			motiveNozzleIn, mixThroatIn, jetShearDPInWC, molarDilution, hclInPPMMix, hclOutPPMMix, enlargedDiamIn, recircMixGPM),
	}
	if project.VaporGlazeMode == VaporGlazeSalt {
		warnings = append(warnings, "Salt Mode Pressure Seal Check: Verify all CPVC/FRP flanges and sump water-seal trap depth (>= 6\" liquid seal head > positive pressure) so positive pressure never blows acid mist back through the sump drain.")
	}
	if !feasible {
		warnings = append(warnings, fmt.Sprintf("High motive airflow (%.0f CFM @ %.1f inWC -> %.1f HP) makes an inline ID blower more energy-efficient at this kiln scale.", motiveCFM, dryFanStaticInWC, dryFanMotorHP))
	}

	summary := fmt.Sprintf(
		"Clean dry radial fan (%.0f CFM @ %.1f inWC, %.2g HP, $%.0f vs $%.0f wet blower) drives a %.2f\" motive air jet (%.0f m/s) into a %.2f\" vertical mixing throat (eta_ed=%.1f%%) -> %.0f\" 90-deg cyclonic sweep elbow -> bottom of enlarged %.0f\" packed bed (%.1f%% flood, %.1f GPM recirc, %.2f ppm HCl out). Mixing cools Stage 3 inlet from %.0f F to %.1f F (+%.1f F CPVC thermal margin), eliminates wet-blower corrosion completely, and shifts Stage 3 to +%.2f inWC positive pressure (outdoor-only; lower submicron fume capture than an inline Venturi).",
		motiveCFM, dryFanStaticInWC, dryFanMotorHP, dryFanCostUSD, wetBlowerSavedUSD,
		motiveNozzleIn, vnMS, mixThroatIn, etaEductor*100.0,
		sweepElbowIn, enlargedDiamIn, enlargedFloodPct, recircMixGPM, hclOutPPMMix,
		quenchTempF, mixedTempF, thermalMarginGainF, positivePressureInWC,
	)

	return EductorAnalysis{
		Enabled:                    enabled,
		Feasible:                   feasible,
		ValidationBadge:            "VALIDATED ACID/THERMAL ARCHITECTURE — REDUCED SUBMICRON EDUCTOR SHEAR vs INLINE VENTURI",
		QuenchedACFM:               round1(quenchedACFM),
		MotiveAirCFM:               round1(motiveCFM),
		EntrainmentRatio:           round2(entrainRatio),
		MolarDilutionFactor:        round2(molarDilution),
		MotiveNozzleDiameterIn:     motiveNozzleIn,
		MixingThroatDiameterIn:     mixThroatIn,
		TotalMixedACFM:             totalMixedACFM,
		MixedTempF:                 mixedTempF,
		ThermalMarginGainF:         thermalMarginGainF,
		DryFanStaticInWC:           dryFanStaticInWC,
		DryFanShaftHP:              dryFanShaftHP,
		DryFanMotorHP:              dryFanMotorHP,
		DryFanCostUSD:              dryFanCostUSD,
		WetBlowerSavedUSD:          wetBlowerSavedUSD,
		NetBlowerDeltaUSD:          netBlowerDeltaUSD,
		EnlargedBedDiameterIn:      enlargedDiamIn,
		EnlargedBedActualIDIn:      enlargedIDIn,
		EnlargedBedFloodPct:        enlargedFloodPct,
		EnlargedRecircGPM:          recircMixGPM,
		Stage3LiquidFluxM3M2Hr:     liqFluxMixM3M2Hr,
		Stage3PerrysMWRM3M2Hr:      round2(perrysMWRM3M2Hr),
		Stage3HTUM:                 round2(htuMix),
		Stage3HClInletPPM:          round2(hclInPPMMix),
		Stage3HClOutletPPM:         round2(hclOutPPMMix),
		Stage3HClOutletCentralPPM:  round2(hclOutCentralPPMMix),
		Stage3HClOutletPlus30PPM:   round2(hclOutPlus30PPMMix),
		Stage3HClRemovalEfficiency: hclEffMix,
		PositivePressureInWC:       positivePressureInWC,
		EductorEfficiencyPct:       round1(etaEductor * 100.0),
		CyclonicSweepElbowIn:       sweepElbowIn,
		Summary:                    summary,
		Warnings:                   warnings,
		mixedInletGas:              mixedInletGas,
		mixedOutletGas:             mixedOutletGas,
		stage2Venturi:              stage2Venturi,
		stage3BedDPPa:              bedDPPa,
		stage3DemisterDPPa:         demisterDPPa,
		stage3FloodVelMS:           vFloodMix,
		stage3SuperficialVelMS:     vSupMix,
		stage3WettedFrac:           wettedFracMix,
		stage3PackVolM3:            enlargedArea * packHeightM,
		stage3HTUCentral:           ondaCentralHTUMix,
		stage3HTUPlus30:            ondaPlus30HTUMix,
		stage3NaHCO3HClKgHr:        naHCO3HClKgHrMix,
		stage3SO2InletPPM:          so2InPPMMix,
		stage3SO2OutletPPM:         so2OutPPMMix,
		stage3SO2RemovalEff:        so2RemovalMix,
		dryFanDPPa:                 dpFanPa,
	}
}

type parallelPipeGeom struct {
	nominalIn      float64
	actualIDIn     float64
	packingDiamIn  float64
	fpSmall        float64
	epsSmall       float64
	specAreaM2M3   float64
	costPerFt      float64
	packUnitCost   float64
	pipeMaterial   string
	baseMediaLabel string
	baseMediaSKU   string
	isLabCeramic   bool
}

func resolveParallelPipeGeom(project StudioProject, _ EductorAnalysis) parallelPipeGeom {
	sizeIn := project.ParallelPipeSizeIn
	if sizeIn != 2.0 && sizeIn != 3.0 && sizeIn != 4.0 && sizeIn != 8.0 {
		sizeIn = 4.0
	}
	// Always retain 200 F Schedule 80 CPVC (ASTM F441) even when eductor_dry_fan cools mixed gas to ~140 F:
	// a 0.3 F margin below Schedule 40 PVC's 140 F ceiling leaves zero protection if the dry motive fan
	// stalls while 184 F Stage 1 quench gas flows under a 200 F high-limit thermostat (F31).
	switch sizeIn {
	case 2.0:
		// Commercial plastic random packing does not exist below 5/8" (EPA Cost Manual 2021 Table B-1);
		// 2" risers require Perry's 8th Ed. Table 14-13 1/4" (6 mm) laboratory ceramic Raschig rings to maintain D/d_p >= 7.5.
		return parallelPipeGeom{
			nominalIn:      2.0,
			actualIDIn:     1.939,
			packingDiamIn:  0.25,   // D/d_p = 7.76 >= 7.5
			fpSmall:        5250.0, // Perry's Table 14-13: 1/4" ceramic Raschig F_p = 1600 ft^-1 (5250 m^-1)
			epsSmall:       0.62,
			specAreaM2M3:   710.0,
			costPerFt:      4.20,
			packUnitCost:   128.0,
			pipeMaterial:   "Schedule 80 CPVC (ASTM F441, 200 F max)",
			baseMediaLabel: `1/4" (6 mm) Laboratory Ceramic Raschig Rings (Perry's Table 14-13; no commercial PP < 5/8")`,
			baseMediaSKU:   "PACK-CER-RASCHIG-025IN",
			isLabCeramic:   true,
		}
	case 3.0:
		// Commercial plastic random packing starts at 5/8" (EPA Table B-1);
		// 3" risers require Perry's Table 14-13 3/8" (9.5 mm) ceramic Raschig rings to maintain D/d_p >= 7.5.
		return parallelPipeGeom{
			nominalIn:      3.0,
			actualIDIn:     2.900,
			packingDiamIn:  0.375,  // D/d_p = 7.73 >= 7.5
			fpSmall:        3280.0, // Perry's Table 14-13: 3/8" ceramic Raschig F_p = 1000 ft^-1 (3280 m^-1)
			epsSmall:       0.63,
			specAreaM2M3:   480.0,
			costPerFt:      6.20,
			packUnitCost:   115.0,
			pipeMaterial:   "Schedule 80 CPVC (ASTM F441, 200 F max)",
			baseMediaLabel: `3/8" (10 mm) Laboratory Ceramic Raschig Rings (Perry's Table 14-13; no commercial PP < 5/8")`,
			baseMediaSKU:   "PACK-CER-RASCHIG-0375IN",
			isLabCeramic:   true,
		}
	case 8.0:
		// Low-pressure modular 8" tubes (~ -0.08 PSI Stage 3 suction) run standard 1" PP Pall or 1" stoneware Raschig rings cleanly (D11).
		return parallelPipeGeom{
			nominalIn:      8.0,
			actualIDIn:     7.625,
			packingDiamIn:  1.00,  // D/d_p = 7.63 >= 7.5
			fpSmall:        170.0, // EPA Table B-1: 1" PP Pall F_p = 52 ft^-1 (170 m^-1)
			epsSmall:       0.90,
			specAreaM2M3:   207.0,
			costPerFt:      22.00,
			packUnitCost:   88.0,
			pipeMaterial:   "Schedule 80 CPVC / ASTM C315 Vitrified-Clay Modular Tube (200 F+)",
			baseMediaLabel: `Commercial 1" (25 mm) PP Pall Rings (EPA Table B-1, Fp=52/ft)`,
			baseMediaSKU:   "PACK-PP-PALL-1IN",
			isLabCeramic:   false,
		}
	default: // 4.0" stock plumbing riser with minimum commercial 5/8" (16 mm) PP Pall ring (EPA Table B-1: F_p = 97 ft^-1 = 318 m^-1, a_p = 110 ft^2/ft^3 = 360.9 m^-1)
		return parallelPipeGeom{
			nominalIn:      4.0,
			actualIDIn:     3.826,
			packingDiamIn:  0.625, // 5/8" (16 mm) minimum commercial PP Pall ring -> D/d_p = 6.12
			fpSmall:        318.0, // EPA Cost Manual (2021) Table B-1: 5/8" PP Pall F_p = 97 ft^-1 (318 m^-1)
			epsSmall:       0.87,
			specAreaM2M3:   360.9, // EPA Cost Manual (2021) Table B-1: 110 ft^2/ft^3 = 360.9 m^2/m^3
			costPerFt:      8.50,
			packUnitCost:   98.0,
			pipeMaterial:   "Schedule 80 CPVC (ASTM F441, 200 F max)",
			baseMediaLabel: `Commercial 5/8" (16 mm) PP Pall Rings (EPA Table B-1, Fp=97/ft)`,
			baseMediaSKU:   "PACK-PP-PALL-0625IN",
			isLabCeramic:   false,
		}
	}
}

func analyzeParallelBed(project StudioProject, design model.ScrubberDesign, eductor EductorAnalysis) ParallelBedAnalysis {
	p := project.Normalize()
	enabled := p.PackedBedLayout == PackedBedLayoutParallelManifold

	// Determine active volumetric flow & gas properties (accounts for eductor mixed flow if both are selected).
	qGas := float64(design.QuenchedGas.VolumetricFlow)
	gMass := float64(design.QuenchedGas.MassFlow)
	rhoG := float64(design.QuenchedGas.Density)
	muG := float64(design.QuenchedGas.Viscosity)
	tBedK := design.QuenchedGas.Temperature
	if qGas <= 0 {
		qGas = 0.10
	}
	if gMass <= 0 {
		gMass = 0.10
	}
	if rhoG <= 0 {
		rhoG = 0.90
	}
	if muG <= 0 {
		muG = 1.85e-5
	}
	if eductor.Enabled {
		pAmb := float64(design.Input.AmbientPressurePa)
		if pAmb <= 0 {
			pAmb = float64(model.StandardPressurePa)
		}
		qMotive := float64(model.CFMToCubicMetersPerSec(eductor.MotiveAirCFM))
		tMix, qMix, rhoMix, mMix := solveMixedAirState(design.QuenchedGas, qMotive, pAmb)
		tBedK, qGas, rhoG, gMass = tMix, qMix, rhoMix, mMix
	}

	geom := resolveParallelPipeGeom(p, eductor)
	// Size pipe count strictly from published commercial/textbook packing factors (D11 / G9):
	//   - 4" + pp_pall_rings:     5/8" PP Pall ring, F_p = 318 m^-1, eps = 0.87, a_p = 360.9 m^-1 (EPA Table B-1)
	//   - 4" + diy_ceramic_rings: 1/2" ceramic Raschig, F_p = 1900 m^-1, eps = 0.64, a_p = 370 m^-1 (Perry's Table 14-13)
	//   - 8" + diy_ceramic_rings: 1" ceramic Raschig, F_p = 587 m^-1, eps = 0.74, a_p = 190 m^-1 (Perry's Table 14-13)
	activeFp := geom.fpSmall
	activeEps := geom.epsSmall
	activeSpecArea := geom.specAreaM2M3
	activePackDiamIn := geom.packingDiamIn
	switch p.PackingMediaOption {
	case PackingMediaAquacultureBioballs:
		if !geom.isLabCeramic {
			activeFp = round1(geom.fpSmall * (210.0 / 170.0))
			activeEps = 0.85
			activeSpecArea = round1(geom.specAreaM2M3 * (165.0 / 207.0))
		}
	case PackingMediaDIYCeramicRings:
		switch geom.nominalIn {
		case 8.0:
			activePackDiamIn = 1.00
			activeFp = 587.0 // Perry's 8th Ed. Table 14-13: 1" (25 mm) ceramic Raschig
			activeEps = 0.74
			activeSpecArea = 190.0
		case 4.0:
			activePackDiamIn = 0.50
			activeFp = 1900.0 // Perry's 8th Ed. Table 14-13: 1/2" (13 mm) ceramic Raschig (EPA Table B-1 = 2100 m^-1)
			activeEps = 0.64
			activeSpecArea = 370.0
		default:
			// 2" (1/4" ceramic Raschig, F_p=5250) and 3" (3/8" ceramic Raschig, F_p=3280) already use Perry's Table 14-13 constants.
		}
	}

	wallRatio := round2(geom.actualIDIn / activePackDiamIn)
	pipeIDM := float64(model.InchesToMeters(geom.actualIDIn))
	pipeAreaM2 := math.Pi * pipeIDM * pipeIDM / 4.0
	rhoL, muL, sigmaL := thermo.LiquidWaterProperties(tBedK)
	if rhoL <= 0 {
		rhoL = float64(model.WaterDensity)
	}
	baseDesignForDP := resolveBaselineDesign(p, design)
	qRecirc := math.Max(0.0028*qGas, float64(baseDesignForDP.PackedBed.RecirculationFlow))
	if eductor.Enabled && eductor.EnlargedRecircGPM > 0 {
		qRecirc = math.Max(qRecirc, float64(model.GPMToCubicMetersPerSec(eductor.EnlargedRecircGPM)))
	}

	vFlood := 1.8
	if vf, err := scrubber.FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, activeFp, muL, design.Input.FloodingCorrelation); err == nil && vf > 0 {
		vFlood = float64(vf)
	}

	// Choose pipe count N so superficial gas velocity stays safely <= 70% of flooding (strictly <= 75%).
	reqTotalArea := qGas / (0.68 * vFlood)
	pipeCount := int(math.Ceil(reqTotalArea / pipeAreaM2))
	if pipeCount < 2 {
		pipeCount = 2
	}
	for (qGas/(float64(pipeCount)*pipeAreaM2))/vFlood*100.0 > 75.0 {
		pipeCount++
	}

	totalArea := float64(pipeCount) * pipeAreaM2
	perrysMWR := scrubber.ComputePerrysMinimumWettingRateM3M2Hr(activeSpecArea, activeEps <= 0.78, sigmaL)
	if qMinMWR := (perrysMWR / 3600.0) * totalArea; qMinMWR > qRecirc {
		qRecirc = qMinMWR
		if vf, err := scrubber.FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, activeFp, muL, design.Input.FloodingCorrelation); err == nil && vf > 0 {
			vFlood = float64(vf)
		}
		for (qGas/(float64(pipeCount)*pipeAreaM2))/vFlood*100.0 > 75.0 {
			pipeCount++
			totalArea = float64(pipeCount) * pipeAreaM2
			qRecirc = math.Max(qRecirc, (perrysMWR/3600.0)*totalArea)
			if vf, err := scrubber.FloodingVelocityWithBasis(qRecirc*rhoL, gMass, rhoG, rhoL, activeFp, muL, design.Input.FloodingCorrelation); err == nil && vf > 0 {
				vFlood = float64(vf)
			}
		}
	}
	totalArea = float64(pipeCount) * pipeAreaM2
	vSup := qGas / totalArea
	actualFloodPct := round1((vSup / vFlood) * 100.0)

	// Recompute Robbins (1991) irrigated bed pressure drop with Mehta & Hawley (1969, I&EC Process Des. Dev. 8:280)
	// small-tube hydraulic wall-perimeter factor M_w = 1 + 4/(a_p * D_pipe) for the active packing & pipe count.
	packHeightM := float64(design.PackedBed.PackingHeight)
	if packHeightM <= 0 {
		packHeightM = 0.65
	}
	mwWall := 1.0 + 4.0/(math.Max(activeSpecArea, 50.0)*math.Max(pipeIDM, 0.02))
	effFp := activeFp * mwWall
	bedDPInWC := baseDesignForDP.PackedBed.BedPressureDrop.InWC()
	if robDP, err := scrubber.RobbinsIrrigatedPressureDrop(effFp, vSup, rhoG, qRecirc/math.Max(totalArea, 1e-6), rhoL, muL, packHeightM); err == nil {
		bedDPInWC = round2(robDP.InWC())
	}
	singleDPInWC := round2(baseDesignForDP.PackedBed.BedPressureDrop.InWC())

	// Shell-less Uniseal / flat-plate manifold bundle economics (NO external 14" pipe, NO $250 industrial flanges!).
	// Riser pipe length only spans packing bed depth + 1.0 ft freeboard/spray clearance (bottom plate sits over sump plenum).
	singleColPart, singleIDIn, _ := selectSinglePackedColumn(p, design, eductor)
	singlePackPart, singlePackCuFt := selectPackingMedia(singleIDIn, design)
	singleCost := round2(singleColPart.UnitCostUSD + singlePackCuFt*singlePackPart.UnitCostUSD)

	riserHeightFt := math.Max(3.5, model.Meters(packHeightM).Feet()+1.0)
	pipesCost := float64(pipeCount) * riserHeightFt * geom.costPerFt
	if p.CorrosionTier == CorrosionTierHeavyC276FRP {
		pipesCost *= 1.25 // chemical-grade CPVC / FRP-wrapped risers
	}
	const (
		collectorPlatesCost = 95.0 // flat 1/2" HDPE/CPVC top & bottom collector plates (no external drum/shell!)
		unisealUnitCost     = 5.50 // rubber pipe-to-plate Uniseal seals (2 per pipe: top + bottom)
		sprayManifoldCost   = 65.0 // balanced PVC/CPVC calibrated spray distribution header
	)
	unisealsCost := 2.0 * float64(pipeCount) * unisealUnitCost
	manifoldHardwareCost := round2(pipesCost + collectorPlatesCost + unisealsCost + sprayManifoldCost)

	packVolCuFt := math.Max(1.0, math.Ceil(model.CubicMeters(totalArea*packHeightM).CuFt()))
	// Evaluate packing cost for parallel bed using baseline riser media so parallel_bed.cost_delta_usd
	// cleanly isolates shell-less manifold savings vs single column (packing_media.cost_delta_usd isolates media swap).
	smallPackCost := packVolCuFt * geom.packUnitCost
	manifoldCost := round2(manifoldHardwareCost + smallPackCost)
	costDelta := round2(manifoldCost - singleCost)
	recircGPM := round2(model.CubicMetersPerSec(qRecirc).GPM())
	liqFluxM3M2Hr := round2((qRecirc / math.Max(totalArea, 1e-6)) * 3600.0)

	wallCheckNote := fmt.Sprintf("Wall-channeling check: %.3f\" pipe ID / %.3f\" packing = D/d_p %.2f (>= 7.5 target to limit wall bypassing).", geom.actualIDIn, activePackDiamIn, wallRatio)
	if wallRatio < 7.5 {
		wallCheckNote = fmt.Sprintf("WALL-CHANNELING DISCLOSURE (D/d_p = %.2f < 8.0): Minimum commercial plastic random packing in EPA Cost Manual Table B-1 is 5/8\" (0.625\" / 16 mm) PP Pall rings (Fp = 318 m^-1), giving D/d_p = %.2f in 4\" Sch 80 CPVC (3.826\" ID). Use top wall-wiper collars + calibrated spray orifices, or step up to 3-4 × 8\" modular tubes (D/d_p = 7.63 with 1\" rings) or a single column.",
			wallRatio, wallRatio)
	}
	notes := []string{
		fmt.Sprintf("SHELL-LESS UNISEAL BUNDLE (NO EXTERNAL LARGE PIPE): %d bare %.0f\" %s risers (%.1f ft each) held between top & bottom 1/2\" HDPE/CPVC flat collector plates ($95) with %d Uniseal rubber pipe seals ($5.50 ea = $%.0f) and a $65 spray header — eliminates specialty 14\"–16\" pipe, $250 industrial flanges, and LTL pallet freight.",
			pipeCount, geom.nominalIn, geom.pipeMaterial, riserHeightFt, 2*pipeCount, unisealsCost),
		wallCheckNote,
		fmt.Sprintf("MANDATORY LIQUID DISTRIBUTION HEADER: Install the balanced %d-port calibrated orifice/nozzle spray header ($65) above the top collector plate so every %.0f\" riser receives equal %.2f GPM wetting flow (%.1f GPM total = %.1f m^3/(m^2*h) >= %.1f Perry's MWR).",
			pipeCount, geom.nominalIn, recircGPM/float64(pipeCount), recircGPM, liqFluxM3M2Hr, perrysMWR),
		fmt.Sprintf("Pressure drop trade-off: %.3f\" packing (Fp=%.0f m^-1) gives irrigated Robbins bed dP %.2f inWC vs %.2f inWC single column.", activePackDiamIn, activeFp, bedDPInWC, singleDPInWC),
		"VACUUM TUBE-SHEET & CPVC THERMAL DERATING RULE (Spears/Harvel ASTM F441): Schedule 80 CPVC derates to 0.25x strength at 180 F and 0.20x at 200 F (never thread CPVC >150 F). Under -20 inWC ID blower suction (~104 lb/sq.ft.), reinforce both 1/2\" flat collector plates with external bolted steel angle ribs so the tube-sheet cannot bow or ovalize Uniseal bores.",
	}
	if eductor.Enabled {
		notes = append(notes, fmt.Sprintf("SCHEDULE 80 CPVC THERMAL PROTECTION RETAINED (200 F ASTM F441): Even though dry-fan eductor dilution cools nominal Stage 3 mixed gas to %.1f F, Schedule 40 PVC (140 F max) is NOT substituted so a dry-fan trip or hot summer studio ambient never exposes risers to 184 F saturated quench gas below the 200 F snap-disc.", eductor.MixedTempF))
	}
	if geom.nominalIn < 4.0 {
		notes = append(notes, fmt.Sprintf("LABORATORY CERAMIC PACKING SOURCING NOTE (<=3\" risers): Commercial plastic Pall rings start at 5/8\" (16 mm, EPA Table B-1), so %.0f\" pipes are sized with Perry's Table 14-13 %.3g\" ceramic Raschig rings (Fp=%.0f m^-1) to keep D/d_p >= 7.5.", geom.nominalIn, activePackDiamIn, activeFp))
	}
	if p.PackingMediaOption == PackingMediaDIYCeramicRings && geom.nominalIn <= 4.0 {
		notes = append(notes, fmt.Sprintf("LOW-PRESSURE LARGER-TUBE RECOMMENDATION (D11): 1/2\" ceramic Raschig rings (Fp=1900 m^-1, eps=0.64, Perry's Table 14-13) require %d × %.0f\" risers ($%.0f hardware) to stay <=75%% flood. Because Stage 3 operates near atmospheric pressure (~-0.08 PSI), prefer a single column or 3-4 × 8\" low-pressure potter-thrown stoneware / ASTM C315 clay / CPVC tubes with 1\" ceramic Raschig rings (Fp=587 m^-1) to cut pipe count and cost!", pipeCount, geom.nominalIn, manifoldHardwareCost))
	}
	if geom.nominalIn == 2.0 && pipeCount >= 30 {
		notes = append(notes, fmt.Sprintf("HIGH PIPE-COUNT / LABOR WARNING (2\" pipes): %d parallel 2\" pipes require %d hole-saw cuts and %d Uniseals ($%.0f in seals alone) plus high-Fp 1/4\" ceramic Raschig rings (%.2f inWC bed dP). Switch to 4\" risers (~12 pipes with 5/8\" PP Pall) or 8\" modular tubes!", pipeCount, 2*pipeCount, 2*pipeCount, unisealsCost, bedDPInWC))
	}

	summary := fmt.Sprintf(
		"Shell-less Uniseal bundle of %d × %.0f\" %s risers (ID %.3f\", NO external large pipe) with %.3g\" packing (Fp=%.0f m^-1, D/d_p = %.2f, %.1f%% flood, %.2f inWC bed dP). Total $%.0f vs $%.0f single %.0f\" column (%+.0f USD; reinforce flat collector plates with external steel angle ribs under vacuum).",
		pipeCount, geom.nominalIn, geom.pipeMaterial, geom.actualIDIn, activePackDiamIn, activeFp, wallRatio, actualFloodPct, bedDPInWC,
		manifoldCost, singleCost, singleColPart.NominalIn, costDelta,
	)

	return ParallelBedAnalysis{
		Enabled:             enabled,
		ShelllessPlenum:     true,
		ValidationBadge:     "FIELD-PROVEN PLUMBING BUNDLE — REQUIRES STEEL-RIBBED COLLECTOR PLATES & CPVC 180-200°F DERATING",
		PipeMaterial:        geom.pipeMaterial,
		PipeNominalIn:       geom.nominalIn,
		PipeActualIDIn:      geom.actualIDIn,
		PipeCount:           pipeCount,
		PackingDiameterIn:   activePackDiamIn,
		WallRatioDToDp:      wallRatio,
		BedDPInWC:           bedDPInWC,
		SingleColumnDPInWC:  singleDPInWC,
		ActualFloodPct:      actualFloodPct,
		SingleColumnCostUSD: singleCost,
		ManifoldCostUSD:     manifoldCost,
		CostDeltaUSD:        costDelta,
		RecircFlowGPM:       recircGPM,
		LiquidFluxM3M2Hr:    liqFluxM3M2Hr,
		Summary:             summary,
		Notes:               notes,
	}
}

func analyzeParallelVenturi(project StudioProject, design model.ScrubberDesign) ParallelVenturiAnalysis {
	enabled := project.VenturiLayout == VenturiLayoutParallelMiniVenturis
	singleThroatIn := design.Venturi.ThroatDiameter.Inches()
	if singleThroatIn <= 0 {
		singleThroatIn = 2.0
	}

	// Select N in [2, 4] parallel throats matching standard COTS sanitary concentric reducers (2"->1"->2" or 3"->1.5"->3").
	throatCount := 2
	if singleThroatIn/math.Sqrt(4.0) >= 1.05 {
		throatCount = 4
	} else if singleThroatIn/math.Sqrt(3.0) >= 1.00 {
		throatCount = 3
	}
	throatDiamIn := round2(singleThroatIn / math.Sqrt(float64(throatCount)))
	inletFittingIn := 2.0
	if throatDiamIn > 1.20 {
		inletFittingIn = 3.0
	}

	// Recompute venturi dP for smaller individual throat length using Yung-Calvert droplet acceleration + splitter plenum loss.
	vThroat := float64(design.Venturi.ThroatVelocity)
	if vThroat <= 0 {
		vThroat = 75.0
	}
	lg := design.Venturi.LGRatio
	if lg <= 0 {
		lg = 0.001
	}
	dDropM := float64(design.Venturi.DropletDiameter)
	if dDropM <= 0 {
		dDropM = float64(scrubber.NukiyamaTanasawaDropletDiameterAtTemp(vThroat, lg, design.QuenchedGas.Temperature))
	}
	rhoG := float64(design.QuenchedGas.Density)
	if rhoG <= 0 {
		rhoG = 0.90
	}
	muG := float64(design.QuenchedGas.Viscosity)
	if muG <= 0 {
		muG = 1.85e-5
	}
	rhoL, _, _ := thermo.LiquidWaterProperties(design.QuenchedGas.Temperature)
	if rhoL <= 0 {
		rhoL = float64(model.WaterDensity)
	}
	throatLenM := math.Max(0.05, 1.5*float64(model.InchesToMeters(throatDiamIn)))
	beta := scrubber.VenturiDropletAccelFactor(throatLenM, dDropM, vThroat, rhoG, rhoL, muG)
	dpAccel := beta * rhoL * vThroat * vThroat * lg
	dpDiffuser := 0.25 * 0.5 * rhoG * vThroat * vThroat
	dpSplitter := float64(model.InWCToPascal(0.35))
	throatDPInWC := round2(model.Pascal(dpAccel + dpDiffuser + dpSplitter).InWC())
	singleDPInWC := round2(design.Venturi.PressureDropInWC)

	// Plugging risk assessment: flag "High" if throat < 1.0" (25.4 mm) in wood/ash service!
	isWood := design.Input.FuelType == model.FuelWood || design.Input.FuelType == model.FuelWoodSalt
	pluggingRisk := "Low"
	if throatDiamIn < 1.0 && isWood {
		pluggingRisk = "High"
	} else if throatDiamIn < 1.0 || (throatDiamIn < 1.25 && isWood) {
		pluggingRisk = "Moderate"
	}

	// Economics comparison: N off-the-shelf sanitary concentric reducers (zero custom cone rolling) vs single venturi.
	singleCost := estimateSingleVenturiCost(project, design)
	perThroatCost := 64.0 // 2x 316L sanitary concentric reducers + tri-clamp throat tee + EPDM/PTFE gaskets
	headerCost := 52.0
	if inletFittingIn >= 3.0 {
		perThroatCost = 78.0
		headerCost = 68.0
	}
	if project.CorrosionTier == CorrosionTierHeavyC276FRP {
		perThroatCost = round2(perThroatCost * 2.4)
		headerCost = round2(headerCost * 2.2)
	}
	multiCost := round2(float64(throatCount)*perThroatCost + headerCost)
	costDelta := round2(multiCost - singleCost)

	turndownBenefit := fmt.Sprintf("Cap 1–%d throat(s) with solid tri-clamp blanks during bisque/low-fire to maintain full %.0f m/s particulate capture velocity at %.0f%% turndown.",
		throatCount-1, vThroat, (1.0/float64(throatCount))*100.0)

	notes := []string{
		fmt.Sprintf("Zero custom cone rolling: built from %d × off-the-shelf %.0f\" -> %.2f\" -> %.0f\" sanitary 316L concentric reducers & tri-clamp tees.", throatCount, inletFittingIn, throatDiamIn, inletFittingIn),
		turndownBenefit,
	}
	if pluggingRisk == "High" {
		notes = append(notes, fmt.Sprintf("HIGH WOOD-ASH PLUGGING RISK: %.2f\" (%.1f mm) throat is under 1.0\" (25 mm) in wood-ash service — install a coarse ember/ash screen upstream and inspect tri-clamp throats every firing, or stay with a single larger venturi throat.", throatDiamIn, throatDiamIn*25.4))
	} else if pluggingRisk == "Moderate" {
		notes = append(notes, fmt.Sprintf("Moderate fouling watch: %.2f\" (%.1f mm) throat — quick-release tri-clamp ends allow 2-minute flush-out between firings.", throatDiamIn, throatDiamIn*25.4))
	}

	summary := fmt.Sprintf(
		"%d parallel COTS sanitary mini-venturis (%.0f\" -> %.2f\" throat -> %.0f\", %.1f inWC dP vs %.1f inWC single). Plugging risk: %s. Hardware $%.0f vs $%.0f single (%+.0f USD) with zero sheet-metal cone rolling.",
		throatCount, inletFittingIn, throatDiamIn, inletFittingIn, throatDPInWC, singleDPInWC, pluggingRisk, multiCost, singleCost, costDelta,
	)

	return ParallelVenturiAnalysis{
		Enabled:          enabled,
		ThroatCount:      throatCount,
		ThroatDiameterIn: throatDiamIn,
		InletFittingIn:   inletFittingIn,
		ThroatDPInWC:     throatDPInWC,
		SingleDPInWC:     singleDPInWC,
		PluggingRisk:     pluggingRisk,
		SingleCostUSD:    singleCost,
		MultiCostUSD:     multiCost,
		CostDeltaUSD:     costDelta,
		TurndownBenefit:  turndownBenefit,
		Summary:          summary,
		Notes:            notes,
	}
}

// Spraying Systems Co. Catalog 76B (1/2J pressure-fed internal-mix set-ups: 155 gph @ 17.7 SCFM,
// 135 gph @ 20.0 SCFM, 147 gph @ 27.8 SCFM) and Lorenzetto & Lefebvre (1977, AIAA J. 15:1006-1010)
// twin-fluid atomization constants.
const (
	SprayingSystems12JAirSCFMPerGPM = 8.9  // Median catalog air demand [SCFM per GPM liquid] (~20.5 SCFM at 2.30 GPM / 138 gph; ALR ~ 0.080)
	CatalogTwinFluidDropletMicrons  = 80.0 // Realistic twin-fluid water SMD [um] at ALR ~ 0.08 (Lorenzetto & Lefebvre 1977; 25 um requires ALR >= 0.50)
)

// activeTwinFluidD50Microns computes the Yung-Calvert finite-throat NaCl fume cut diameter d_50 [um]
// under co-current 40 PSI twin-fluid air-atomizing nozzle injection. Because the nozzle
// is aimed strictly co-currently (matching SizeVenturi — never counter-current), the
// effective gas-to-droplet impaction velocity is v_rel = v_throat (NOT v_throat + 27 m/s).
func activeTwinFluidD50Microns(atomizeDesign model.ScrubberDesign) float64 {
	if atomizeDesign.Venturi.CutDiameterD50Microns > 0 {
		return round2(atomizeDesign.Venturi.CutDiameterD50Microns)
	}
	muG := float64(atomizeDesign.QuenchedGas.Viscosity)
	if muG <= 0 {
		muG = 1.85e-5
	}
	rhoG := float64(atomizeDesign.QuenchedGas.Density)
	if rhoG <= 0 {
		rhoG = 0.85
	}
	dDropM := float64(atomizeDesign.Venturi.DropletDiameter)
	if dDropM <= 0 {
		dDropM = float64(model.MicronsToMeters(CatalogTwinFluidDropletMicrons))
	}
	lg := atomizeDesign.Venturi.LGRatio
	if lg <= 0 {
		lg = 0.0012
	}
	vRel := float64(atomizeDesign.Venturi.ThroatVelocity)
	if vRel <= 0 {
		vRel = 48.0
	}
	rhoL, _, _ := thermo.LiquidWaterProperties(atomizeDesign.QuenchedGas.Temperature)
	if rhoL <= 0 {
		rhoL = float64(model.WaterDensity)
	}
	mfp := scrubber.GasMeanFreePathM(atomizeDesign.QuenchedGas)
	if tl := float64(atomizeDesign.Venturi.ThroatLength); tl > 0 {
		if d50M, err := scrubber.YungCalvertFiniteThroatCutDiameter(tl, muG, rhoG, dDropM, vRel, float64(model.NaClParticleDensity), lg, rhoL, mfp); err == nil && d50M > 0 {
			return round2(model.Meters(d50M).Microns())
		}
	}
	if d50M, err := scrubber.CalvertCutDiameter(muG, dDropM, vRel, float64(model.NaClParticleDensity), lg, rhoL, scrubber.DefaultCalvertFactor, mfp); err == nil && d50M > 0 {
		return round2(model.Meters(d50M).Microns())
	}
	return round2(atomizeDesign.Venturi.CutDiameterD50Microns)
}

func eductorEntrainmentRatio(dpInWC float64) float64 {
	switch {
	case dpInWC <= 4.0:
		return 3.5
	case dpInWC >= 15.0:
		return 1.5
	default:
		// Entrainment collapses smoothly from ~3.5:1 @ 4 inWC down to ~1.5:1 @ 15+ inWC.
		return 3.5 - (dpInWC-4.0)*(2.0/11.0)
	}
}

// analyzeCompressor evaluates the studio's existing shop air compressor in BOTH roles:
// (1) main airflow compressed-air eductor, and (2) twin-fluid 25 um air-atomizing venturi nozzle.
// Always computed on every Evaluate() call.
func analyzeCompressor(project StudioProject, activeDesign, baseDesign model.ScrubberDesign) (CompressorAnalysis, model.ScrubberDesign) {
	p := project.Normalize()
	availSCFM := round1(p.ShopCompressorSCFM)
	if availSCFM <= 0 {
		availSCFM = 15.0
	}

	// Role 1: Main scrubber airflow via air amplifier / compressed-air eductor.
	qACFM := baseDesign.Blower.FlowACFM
	if qACFM <= 0 {
		qACFM = 100.0
	}
	baseDPInWC := baseDesign.Blower.TotalStaticPressureInWC
	if baseDPInWC <= 0 {
		baseDPInWC = 15.0
	}
	entRatio := eductorEntrainmentRatio(baseDPInWC)
	edSCFM := round1(qACFM / entRatio)
	edHP := round1(edSCFM / 3.8)
	edFeasible := edSCFM <= availSCFM

	var edVerdict string
	if edFeasible {
		edVerdict = fmt.Sprintf(
			"FEASIBLE on this small low-dP kiln: moving %.0f ACFM against %.1f inWC (%.1f:1 entrainment) requires %.1f SCFM (~%.1f HP) vs your %.1f SCFM shop compressor — verify 100%% continuous-duty rating and add an inline moisture/oil separator.",
			qACFM, baseDPInWC, entRatio, edSCFM, edHP, availSCFM,
		)
	} else {
		edVerdict = fmt.Sprintf(
			"NOT FEASIBLE for main scrubber airflow: moving %.0f ACFM against %.1f inWC backpressure collapses air-amplifier entrainment to %.1f:1, requiring %.1f SCFM (~%.1f HP industrial rotary-screw compressor) vs your %.1f SCFM studio compressor (%.1fx shortfall). Use a direct-drive radial or side-channel blower instead of compressed air for main draft.",
			qACFM, baseDPInWC, entRatio, edSCFM, edHP, availSCFM, edSCFM/math.Max(availSCFM, 1.0),
		)
	}

	// Role 2: Co-current twin-fluid air-atomizing venturi nozzle scaled linearly with liquid flow
	// per Spraying Systems Co. Catalog 76B 1/2J pressure-fed internal-mix rows (~8.9 SCFM/GPM).
	var atomizeDesign model.ScrubberDesign
	if p.BlowerDriveOption == BlowerDriveCompressorAirAtomize {
		atomizeDesign = activeDesign
	} else {
		atomProj := p
		atomProj.BlowerDriveOption = BlowerDriveCompressorAirAtomize
		if d, err := scrubber.NewDesigner().Design(atomProj.EffectiveDesignInput()); err == nil {
			atomizeDesign = d
		} else {
			atomizeDesign = baseDesign
		}
	}

	ventGPM := atomizeDesign.Venturi.LiquidFlowGPM
	atomizeSCFM := round1(math.Max(0.5, SprayingSystems12JAirSCFMPerGPM*ventGPM))
	atomizeFeasible := availSCFM >= atomizeSCFM
	atomizeDropletUm := round1(atomizeDesign.Venturi.DropletDiameter.Microns())
	if atomizeDropletUm <= 0 {
		atomizeDropletUm = CatalogTwinFluidDropletMicrons
	}
	rawDPSaved := round2(math.Max(0.0, baseDesign.Blower.TotalStaticPressureInWC-atomizeDesign.Blower.TotalStaticPressureInWC))

	baseFan := selectWetBlowerVFD(baselineProjectFor(p), baseDesign)
	atomFanCost, _ := mediumPressureAirAtomizeBlowerCost(p, atomizeDesign.Blower.RecommendedMotorHP)
	rawCostSaved := round2(math.Max(0.0, baseFan.UnitCostUSD-atomFanCost))

	dpSaved := 0.0
	costSaved := 0.0
	activeD50 := activeTwinFluidD50Microns(atomizeDesign)
	var atomVerdict string
	if atomizeFeasible {
		dpSaved = rawDPSaved
		costSaved = rawCostSaved
		atomVerdict = fmt.Sprintf(
			"TRADE STUDY FEASIBLE ON %.1f SCFM COMPRESSOR: Spraying Systems 1/2J internal-mix air-atomizing at %.2f GPM (%.0f gph) requires %.1f SCFM @ 40 PSI (%.0f%% of your %.1f SCFM 100%%-duty compressor), producing ~%.0f um SMD droplets (ALR~0.08 per Lorenzetto & Lefebvre 1977; aim nozzle co-currently!) at %.0f m/s throat velocity (co-current jet d50=%.2f um vs %.2f um baseline) and reducing hot-gas static pressure %.1f -> %.1f inWC (-%.1f inWC, -$%.0f fan delta; drop-size dP credit remains a trade-study estimate pending manufacturer SMD certification).",
			availSCFM, ventGPM, ventGPM*60.0, atomizeSCFM, (atomizeSCFM/availSCFM)*100.0, availSCFM, atomizeDropletUm,
			float64(atomizeDesign.Venturi.ThroatVelocity), activeD50, baseDesign.Venturi.CutDiameterD50Microns,
			baseDesign.Blower.TotalStaticPressureInWC, atomizeDesign.Blower.TotalStaticPressureInWC,
			dpSaved, costSaved,
		)
	} else {
		atomVerdict = fmt.Sprintf(
			"NOT FEASIBLE on %.1f SCFM studio compressor: atomizing %.2f GPM (%.0f gph) through Spraying Systems 1/2J pressure-fed internal-mix nozzles requires %.1f SCFM continuous air (shortfall %.1f SCFM) — pressure-drop and blower cost savings are NOT achieved.",
			availSCFM, ventGPM, ventGPM*60.0, atomizeSCFM, atomizeSCFM-availSCFM,
		)
	}

	return CompressorAnalysis{
		AvailableSCFM:       availSCFM,
		EductorSCFMNeeded:   edSCFM,
		EductorHPNeeded:     edHP,
		EductorFeasible:     edFeasible,
		EductorVerdict:      edVerdict,
		AtomizeSCFMNeeded:   atomizeSCFM,
		AtomizeFeasible:     atomizeFeasible,
		AtomizeDropletUm:    atomizeDropletUm,
		AtomizeDPSavedInWC:  dpSaved,
		AtomizeCostSavedUSD: costSaved,
		AtomizeVerdict:      atomVerdict,
	}, atomizeDesign
}

func voltageForHP(project StudioProject, hp float64) int {
	if hp <= 0.5 || (hp <= 1.0 && project.AvailableVoltage < 230) {
		return 120
	}
	return 240
}

func analyzeBlowerDrive(
	project StudioProject,
	activeDesign model.ScrubberDesign,
	baseDesign model.ScrubberDesign,
	eductor EductorAnalysis,
	comp CompressorAnalysis,
	atomizeDesign model.ScrubberDesign,
) BlowerDriveAnalysis {
	p := project.Normalize()
	baseFan := selectWetBlowerVFD(baselineProjectFor(p), baseDesign)
	baseFanCost := baseFan.UnitCostUSD

	switch p.BlowerDriveOption {
	case BlowerDriveRegenSideChannel:
		qCFM := activeDesign.Blower.FlowACFM
		reqStatic := round1(activeDesign.Blower.TotalStaticPressureInWC)
		if eductor.Enabled {
			qCFM = eductor.MotiveAirCFM
			reqStatic = eductor.DryFanStaticInWC
		}
		var hp, cost float64
		switch {
		case qCFM <= 120.0:
			hp, cost = 1.5, 380.0
		case qCFM <= 280.0:
			hp, cost = 3.0, 460.0
		default:
			hp, cost = 5.0, 520.0
		}
		feasible := qCFM <= 340.0 && reqStatic <= 65.0
		voltage := 240
		if hp <= 1.5 && p.AvailableVoltage == 120 {
			voltage = 120
		}
		delta := round2(cost - baseFanCost)
		var caveats []string
		if !eductor.Enabled {
			caveats = append(caveats, "DRY-AIR CORROSION CAVEAT: Cast-aluminum side-channel regenerative blowers have tight (~0.005\") impeller clearances intended for dry clean air. Using one wet on acidic HCl exhaust without the Dry-Fan Eductor risks rapid aluminum pitting and salt-crystal seizure — pair with Stage Alignment = eductor_dry_fan or flush/purge dry after every firing.")
		} else {
			caveats = append(caveats, "Dry-air side placement (paired with Vertical Downflow Eductor): 100% dry ambient air avoids wet HCl contact on the cast-aluminum impeller while leveraging 60+ inWC static headroom.")
		}
		caveats = append(caveats, "Use a bleed/relief blast-gate damper (never dead-head) and coarse intake filter; ring blowers run at fixed speed unless paired with a VFD.")
		if !feasible {
			caveats = append(caveats, fmt.Sprintf("Required airflow (%.0f CFM) exceeds single 3 HP side-channel ring blower capacity (~280–340 CFM); use dual parallel ring blowers or an industrial radial blower.", qCFM))
		}
		summary := fmt.Sprintf(
			"COTS %.2g HP cast-aluminum side-channel regenerative ring blower ($%.0f vs $%.0f baseline -> %+.0f USD) delivers 60+ inWC static headroom for %.0f CFM @ %.1f inWC.",
			hp, cost, baseFanCost, delta, qCFM, reqStatic,
		)
		return BlowerDriveAnalysis{
			Option:             BlowerDriveRegenSideChannel,
			Label:              "Side-Channel Regenerative Ring Blower (2–3 HP)",
			ValidationBadge:    "VALIDATED DRY-SIDE ONLY (Pair w/ Dry-Fan Eductor; Tight 0.005\" Aluminum Clearances Seize in Wet Salt/HCl)",
			FanCostUSD:         cost,
			BaselineFanCostUSD: baseFanCost,
			CostDeltaUSD:       delta,
			RequiredStaticInWC: reqStatic,
			ThroatVelocityMS:   round1(float64(activeDesign.Venturi.ThroatVelocity)),
			DropletUm:          round1(activeDesign.Venturi.DropletDiameter.Microns()),
			MotorHP:            hp,
			Voltage:            voltage,
			Feasible:           feasible,
			Summary:            summary,
			Caveats:            caveats,
		}

	case BlowerDriveDualBypassBlowers:
		qCFM := activeDesign.Blower.FlowACFM
		reqStatic := round1(activeDesign.Blower.TotalStaticPressureInWC)
		var cost, hp float64
		switch {
		case qCFM <= 130.0:
			cost, hp = 380.0, 1.5
		case qCFM <= 280.0:
			cost, hp = 420.0, 2.0
		default:
			cost, hp = 460.0, 2.5
		}
		feasible := qCFM <= 170.0 && reqStatic <= 35.0
		voltage := 120
		if p.AvailableVoltage >= 230 {
			voltage = 240
		}
		delta := round2(cost - baseFanCost)
		caveats := []string{
			"RESEARCH AUDIT [EXPERIMENTAL / LIGHT NON-SALT DUTY ONLY]: Tangential bypass isolates motor armature windings, BUT published Ametek Lamb 5.7\" 3-stage construction exposes stamped steel/aluminum fan stages & the lower fan bearing directly to the working gas stream and caps ambient temperature at 40 C (104 F). Wet NaCl/HCl carryover rapidly corrodes/unbalances the fan stages — restrict to light non-salt duty or dry-side placement.",
			"PUBLISHED DATASHEET FLOW & AMPACITY CHECK: A pair of Ametek Lamb 3-stage 5.7\" bypass blowers delivers ~140–170 CFM @ 25 inWC (add a 3rd/4th staged unit above ~170 CFM) and draws ~22–26 A combined at 120V (use 240V models or split across two independent 120V 20A circuits).",
			"CARBON BRUSH WEAR ITEM: Universal-motor carbon brushes last ~650–800 hrs (~45 sixteen-hour firings); budget $15/pair for a quick brush swap every ~45 firings, and enclose in an acoustic baffle box (~83–86 dBA bare @ 18,000 RPM).",
		}
		if !feasible {
			caveats = append(caveats, fmt.Sprintf("Kiln exhaust flow (%.0f ACFM) exceeds 2x Ametek Lamb 3-stage parallel capacity; use an industrial radial blower.", qCFM))
		}
		summary := fmt.Sprintf(
			"[EXPERIMENTAL — LIGHT NON-SALT DUTY] 2× COTS Ametek Lamb 3-stage tangential bypass blowers in parallel ($%.0f total vs $%.0f baseline -> %+.0f USD). Tangential discharge isolates motor windings, but stamped fan stages corrode in wet salt/HCl and Ametek caps ambient at 104 F (~140–170 CFM @ 25 inWC per pair; swap $15 brushes every ~45 firings).",
			cost, baseFanCost, delta,
		)
		return BlowerDriveAnalysis{
			Option:             BlowerDriveDualBypassBlowers,
			Label:              "Dual 3-Stage Tangential Bypass Blowers (2× Ametek Lamb)",
			ValidationBadge:    "EXPERIMENTAL — LIGHT NON-SALT / <=170 CFM DUTY ONLY (Ametek 104°F Ambient Cap; Wet Salt/HCl Corrodes Fan Stages)",
			FanCostUSD:         cost,
			BaselineFanCostUSD: baseFanCost,
			CostDeltaUSD:       delta,
			RequiredStaticInWC: reqStatic,
			ThroatVelocityMS:   round1(float64(activeDesign.Venturi.ThroatVelocity)),
			DropletUm:          round1(activeDesign.Venturi.DropletDiameter.Microns()),
			MotorHP:            hp,
			Voltage:            voltage,
			Feasible:           feasible,
			Summary:            summary,
			Caveats:            caveats,
		}

	case BlowerDriveCompressorAirAtomize:
		if !comp.AtomizeFeasible {
			fallbackFan := selectWetBlowerVFD(p, baseDesign)
			hp := baseDesign.Blower.RecommendedMotorHP
			if hp <= 0 {
				hp = 2.0
			}
			reqStatic := round1(baseDesign.Blower.TotalStaticPressureInWC)
			vThroat := round1(float64(baseDesign.Venturi.ThroatVelocity))
			dropletUm := round1(baseDesign.Venturi.DropletDiameter.Microns())
			voltage := voltageForHP(p, hp)
			delta := round2(fallbackFan.UnitCostUSD - baseFanCost)
			caveats := []string{
				comp.AtomizeVerdict,
				"Spraying Systems Co. Catalog 76B (1/2J internal-mix) capacity tables provide air/liquid flow without certified SMD; achieving <=25 um SMD on water requires ALR >= 0.50 (>55 SCFM/GPM per Lorenzetto & Lefebvre 1977).",
				"Because available shop-compressor SCFM cannot supply the nozzle demand, baseline throat static pressure and baseline industrial radial blower cost apply with zero claimed savings.",
			}
			summary := fmt.Sprintf(
				"[INFEASIBLE ON %.1f SCFM COMPRESSOR — NO SAVING ACHIEVED] Spraying Systems 1/2J air-atomizing needs %.1f SCFM continuous air (shortfall %.1f SCFM); retains baseline %.2g HP radial blower ($%.0f, %.1f inWC hot gas / %.1f inWC standard air).",
				comp.AvailableSCFM, comp.AtomizeSCFMNeeded, comp.AtomizeSCFMNeeded-comp.AvailableSCFM, hp, fallbackFan.UnitCostUSD, reqStatic, baseDesign.Blower.StandardAirStaticPressureInWC,
			)
			return BlowerDriveAnalysis{
				Option:             BlowerDriveCompressorAirAtomize,
				Label:              "Twin-Fluid Air-Atomize (~80 µm Trade Study) + Medium-Pressure Radial Blower",
				ValidationBadge:    "UNVERIFIED DROP-SIZE TRADE STUDY — REQUIRES 100%-DUTY INDUSTRIAL COMPRESSOR (Spraying Systems 1/2J Air Scale)",
				FanCostUSD:         fallbackFan.UnitCostUSD,
				BaselineFanCostUSD: baseFanCost,
				CostDeltaUSD:       delta,
				RequiredStaticInWC: reqStatic,
				ThroatVelocityMS:   vThroat,
				DropletUm:          dropletUm,
				MotorHP:            hp,
				Voltage:            voltage,
				Feasible:           false,
				Summary:            summary,
				Caveats:            caveats,
			}
		}
		hp := atomizeDesign.Blower.RecommendedMotorHP
		if hp <= 0 {
			hp = 1.0
		}
		cost, _ := mediumPressureAirAtomizeBlowerCost(p, hp)
		delta := round2(cost - baseFanCost)
		reqStatic := round1(atomizeDesign.Blower.TotalStaticPressureInWC)
		vThroat := round1(float64(atomizeDesign.Venturi.ThroatVelocity))
		dropletUm := round1(atomizeDesign.Venturi.DropletDiameter.Microns())
		voltage := voltageForHP(p, hp)
		activeD50 := activeTwinFluidD50Microns(atomizeDesign)
		caveats := []string{
			fmt.Sprintf("COMPRESSOR DUTY-CYCLE & SITE kW WARNING: Requires %.1f SCFM @ 40 PSI continuous (%.0f%% of %.1f SCFM capacity per Spraying Systems 1/2J scale). Consumer 50%%-duty piston shop compressors overheat on multi-hour firings — use a 100%%-duty rotary-screw compressor and add its kW draw to site electrical load.", comp.AtomizeSCFMNeeded, (comp.AtomizeSCFMNeeded/math.Max(comp.AvailableSCFM, 1.0))*100.0, comp.AvailableSCFM),
			"CO-CURRENT ORIENTATION, STRAINED LIQUOR & DROP-SIZE CAVEAT: Aim twin-fluid nozzle co-currently (never counter-current, which reverses liquid momentum and erases dP reduction), strain recirculated liquor <=100 um (avoid excess once-through makeup water overflow), and note that ALR~0.08 yields ~80 um SMD per Lorenzetto & Lefebvre (1977) (catalog tables omit certified drop size).",
			fmt.Sprintf("Trade-study estimate: co-current twin-fluid shear (~%.0f um SMD in a %.0f m/s throat) estimates NaCl d50 = %.2f um while reducing hot-gas static %.1f -> %.1f inWC (%.1f inWC standard air).", dropletUm, vThroat, activeD50, baseDesign.Blower.TotalStaticPressureInWC, reqStatic, atomizeDesign.Blower.StandardAirStaticPressureInWC),
			"If compressed air fails mid-firing, venturi particulate efficiency drops until air returns (Stage 1 quench cooling and Stage 3 HCl absorption continue normally).",
		}
		summary := fmt.Sprintf(
			"[TRADE STUDY] Co-current Twin-Fluid Air-Atomizing nozzle (%.1f SCFM @ 40 PSI -> ~%.0f um SMD) reduces estimated hot-gas static %.1f -> %.1f inWC (%.1f inWC standard air) at 48 m/s (d50=%.2f um), pairing with a medium-pressure radial blower + VFD ($%.0f vs $%.0f baseline -> %+.0f USD; requires 100%%-duty compressor).",
			comp.AtomizeSCFMNeeded, dropletUm, baseDesign.Blower.TotalStaticPressureInWC, reqStatic, atomizeDesign.Blower.StandardAirStaticPressureInWC, activeD50, cost, baseFanCost, delta,
		)
		return BlowerDriveAnalysis{
			Option:             BlowerDriveCompressorAirAtomize,
			Label:              "Twin-Fluid Air-Atomize (~80 µm Trade Study) + Medium-Pressure Radial Blower",
			ValidationBadge:    "UNVERIFIED DROP-SIZE TRADE STUDY — REQUIRES 100%-DUTY INDUSTRIAL COMPRESSOR (Spraying Systems 1/2J Air Scale)",
			FanCostUSD:         cost,
			BaselineFanCostUSD: baseFanCost,
			CostDeltaUSD:       delta,
			RequiredStaticInWC: reqStatic,
			ThroatVelocityMS:   vThroat,
			DropletUm:          dropletUm,
			MotorHP:            hp,
			Voltage:            voltage,
			Feasible:           comp.AtomizeFeasible,
			Summary:            summary,
			Caveats:            caveats,
		}

	case BlowerDriveCompressorEductor:
		const eductorNozzleCost = 185.0 // COTS 316L air amplifier / venturi eductor hardware only (assumes existing compressor)
		delta := round2(eductorNozzleCost - baseFanCost)
		voltage := 240
		if comp.EductorHPNeeded <= 2.0 {
			voltage = 120
		}
		caveats := []string{
			comp.EductorVerdict,
			"Compressed-air amplification has only ~15–20% overall wire-to-air thermodynamic efficiency (vs ~62% for a direct radial blower), consuming 3–4× more electricity per firing.",
			"Only viable for tiny <= 6 cu.ft. low-dP test kilns; for 14–48 cu.ft. studio kilns, use a direct-drive radial blower (or evaluate an ~80 um co-current twin-fluid air-atomizing nozzle if you own a 100%-duty industrial compressor at ~8.9 SCFM/GPM).",
		}
		summary := fmt.Sprintf(
			"Shop compressor main-airflow eductor needs %.1f SCFM (~%.1f HP) vs %.1f SCFM available (feasible=%v). Hardware nozzle is $%.0f, but backpressure entrainment collapse makes main airflow impractical above tiny <= 6 cu.ft. low-dP test kilns.",
			comp.EductorSCFMNeeded, comp.EductorHPNeeded, comp.AvailableSCFM, comp.EductorFeasible, eductorNozzleCost,
		)
		return BlowerDriveAnalysis{
			Option:             BlowerDriveCompressorEductor,
			Label:              "Shop Compressor Main Eductor / Air Amplifier (Feasibility Check)",
			ValidationBadge:    "DIAGNOSTIC FEASIBILITY CHECK — INFEASIBLE ABOVE <=6 CU.FT. LOW-DP TEST KILNS",
			FanCostUSD:         eductorNozzleCost,
			BaselineFanCostUSD: baseFanCost,
			CostDeltaUSD:       delta,
			RequiredStaticInWC: round1(baseDesign.Blower.TotalStaticPressureInWC),
			ThroatVelocityMS:   round1(float64(baseDesign.Venturi.ThroatVelocity)),
			DropletUm:          round1(baseDesign.Venturi.DropletDiameter.Microns()),
			MotorHP:            comp.EductorHPNeeded,
			Voltage:            voltage,
			Feasible:           comp.EductorFeasible,
			Summary:            summary,
			Caveats:            caveats,
		}

	default: // BlowerDriveIndustrialRadialVFD
		if eductor.Enabled {
			dryPart := selectDryMotiveBlowerVFD(p, eductor)
			delta := round2(dryPart.UnitCostUSD - baseFanCost)
			return BlowerDriveAnalysis{
				Option:             BlowerDriveIndustrialRadialVFD,
				Label:              "Clean Dry-Air Industrial Radial Blower + VFD (Eductor Motive)",
				ValidationBadge:    "VALIDATED CLEAN DRY-AIR INDUSTRIAL DRIVE (Zero Acid Contact; Outdoor Positive-Pressure Bed)",
				FanCostUSD:         dryPart.UnitCostUSD,
				BaselineFanCostUSD: baseFanCost,
				CostDeltaUSD:       delta,
				RequiredStaticInWC: eductor.DryFanStaticInWC,
				ThroatVelocityMS:   round1(float64(activeDesign.Venturi.ThroatVelocity)),
				DropletUm:          round1(activeDesign.Venturi.DropletDiameter.Microns()),
				MotorHP:            eductor.DryFanMotorHP,
				Voltage:            voltageForHP(p, eductor.DryFanMotorHP),
				Feasible:           eductor.Feasible,
				Summary:            fmt.Sprintf("Clean dry-air %.2g HP radial blower + GS21 VFD in NEMA 4X ($%.0f vs $%.0f wet baseline -> %+.0f USD) driving vertical downflow eductor at %.1f inWC.", eductor.DryFanMotorHP, dryPart.UnitCostUSD, baseFanCost, delta, eductor.DryFanStaticInWC),
				Caveats:            []string{"Mounted strictly on dry ambient intake side (zero acid contact); Stage 3 downstream operates under positive pressure (outdoor-only)."},
			}
		}
		hp := activeDesign.Blower.RecommendedMotorHP
		if hp <= 0 {
			hp = 1.0
		}
		return BlowerDriveAnalysis{
			Option:             BlowerDriveIndustrialRadialVFD,
			Label:              "Industrial Radial Pressure Blower + VFD (Baseline)",
			ValidationBadge:    "VALIDATED INDUSTRIAL BASELINE — CONTINUOUS WET/CORROSIVE DUTY",
			FanCostUSD:         baseFanCost,
			BaselineFanCostUSD: baseFanCost,
			CostDeltaUSD:       0.0,
			RequiredStaticInWC: round1(activeDesign.Blower.TotalStaticPressureInWC),
			ThroatVelocityMS:   round1(float64(activeDesign.Venturi.ThroatVelocity)),
			DropletUm:          round1(activeDesign.Venturi.DropletDiameter.Microns()),
			MotorHP:            hp,
			Voltage:            voltageForHP(p, hp),
			Feasible:           true,
			Summary: fmt.Sprintf("Baseline %.2g HP corrosion-duty radial pressure blower + GS21 VFD in NEMA 4X ($%.0f) delivering %.0f ACFM @ %.1f inWC hot gas (%.1f inWC standard air @ 0.075 lb/ft3; ramp VFD <=75%% Hz during cold ambient startup to avoid %.2f BHP cold-air density overload).",
				hp, baseFanCost, activeDesign.Blower.FlowACFM, activeDesign.Blower.TotalStaticPressureInWC, activeDesign.Blower.StandardAirStaticPressureInWC, activeDesign.Blower.ColdStartupShaftPowerHP),
			Caveats: []string{"Highest upfront fan cost; ramp VFD gradually during cold ambient startup (cold air is ~25% denser than 184 F saturated gas) and engage Stoke Hold when opening firebox doors."},
		}
	}
}

type packingMediaSpec struct {
	option       string
	label        string
	sku          string
	diameterIn   float64
	voidage      float64
	fpM1         float64 // published dry packing factor F_p [m^-1] (EPA Table B-1 / Perry's Table 14-13)
	specAreaM2M3 float64 // published specific surface area a_p [m^2/m^3] (EPA Table B-1 / Perry's Table 14-13)
	unitCostUSD  float64
	weightKgCuFt float64
	material     string
	source       string
}

func resolvePackingMediaSpec(option string, parallelBed ParallelBedAnalysis, design model.ScrubberDesign) (sel packingMediaSpec, base packingMediaSpec) {
	if parallelBed.Enabled {
		switch {
		case parallelBed.PipeNominalIn <= 2.0:
			base = packingMediaSpec{
				option:       PackingMediaPPPallRings,
				label:        `1/4" (6 mm) Laboratory Ceramic Raschig Rings (Perry's Table 14-13; no commercial PP < 5/8")`,
				sku:          "PACK-CER-RASCHIG-025IN",
				diameterIn:   0.25,
				voidage:      0.62,
				fpM1:         5250.0,
				specAreaM2M3: 710.0,
				unitCostUSD:  128.0,
				weightKgCuFt: 24.0,
				material:     fmt.Sprintf("Chemical Stoneware Ceramic Raschig Rings (62%% Voidage, Fp=5250 m^-1, D/d_p=%.2f)", parallelBed.WallRatioDToDp),
				source:       "Chemical Stoneware / Laboratory Supply (Perry's 8th Ed. Table 14-13)",
			}
		case parallelBed.PipeNominalIn <= 3.0:
			base = packingMediaSpec{
				option:       PackingMediaPPPallRings,
				label:        `3/8" (10 mm) Laboratory Ceramic Raschig Rings (Perry's Table 14-13; no commercial PP < 5/8")`,
				sku:          "PACK-CER-RASCHIG-0375IN",
				diameterIn:   0.375,
				voidage:      0.63,
				fpM1:         3280.0,
				specAreaM2M3: 480.0,
				unitCostUSD:  115.0,
				weightKgCuFt: 23.5,
				material:     fmt.Sprintf("Chemical Stoneware Ceramic Raschig Rings (63%% Voidage, Fp=3280 m^-1, D/d_p=%.2f)", parallelBed.WallRatioDToDp),
				source:       "Chemical Stoneware / Laboratory Supply (Perry's 8th Ed. Table 14-13)",
			}
		case parallelBed.PipeNominalIn >= 8.0:
			base = packingMediaSpec{
				option:       PackingMediaPPPallRings,
				label:        `Commercial 1" (25 mm) PP Pall Rings (EPA Table B-1, Fp=52/ft)`,
				sku:          "PACK-PP-PALL-1IN",
				diameterIn:   1.00,
				voidage:      0.90,
				fpM1:         170.0,
				specAreaM2M3: 207.0,
				unitCostUSD:  88.0,
				weightKgCuFt: 2.5,
				material:     fmt.Sprintf("Polypropylene (PP), 90%% Voidage, Fp=170 m^-1, D/d_p=%.2f", parallelBed.WallRatioDToDp),
				source:       "McMaster-Carr / Jaeger / US Plastic (EPA Cost Manual Table B-1)",
			}
		default:
			// Minimum commercial plastic random packing in EPA Cost Manual (2021) Table B-1 is 5/8" (16 mm) PP Pall ring.
			base = packingMediaSpec{
				option:       PackingMediaPPPallRings,
				label:        `Commercial 5/8" (16 mm) PP Pall Rings (EPA Table B-1, Fp=97/ft)`,
				sku:          "PACK-PP-PALL-0625IN",
				diameterIn:   0.625,
				voidage:      0.87,
				fpM1:         318.0,
				specAreaM2M3: 360.9,
				unitCostUSD:  98.0,
				weightKgCuFt: 2.8,
				material:     fmt.Sprintf("Polypropylene (PP), 87%% Voidage, Fp=318 m^-1, D/d_p=%.2f", parallelBed.WallRatioDToDp),
				source:       "McMaster-Carr / Jaeger / US Plastic (EPA Cost Manual Table B-1)",
			}
		}
		switch option {
		case PackingMediaAquacultureBioballs:
			if parallelBed.PipeNominalIn <= 3.0 {
				sel = base
				sel.option = PackingMediaAquacultureBioballs
			} else {
				sel = packingMediaSpec{
					option:       PackingMediaAquacultureBioballs,
					label:        fmt.Sprintf(`Aquaculture PP Bio-Media (%.3g" Bio-Balls)`, parallelBed.PackingDiameterIn),
					sku:          "PACK-BIOBALL-MINI",
					diameterIn:   parallelBed.PackingDiameterIn,
					voidage:      0.85,
					fpM1:         round1(base.fpM1 * (210.0 / 170.0)),
					specAreaM2M3: round1(base.specAreaM2M3 * (165.0 / 207.0)),
					unitCostUSD:  38.0,
					weightKgCuFt: 2.9,
					material:     fmt.Sprintf("Bulk Aquaculture Polypropylene Bio-Media, 85%% Voidage, D/d_p=%.2f", parallelBed.WallRatioDToDp),
					source:       "Pentair AES / Bulk Aquaculture Supply",
				}
			}
		case PackingMediaDIYCeramicRings:
			cerVoid := 0.64
			cerArea := 370.0
			cerFp := 1900.0
			if parallelBed.PipeNominalIn >= 8.0 {
				cerVoid = 0.74
				cerArea = 190.0
				cerFp = 587.0
			} else if parallelBed.PipeNominalIn <= 2.0 {
				cerVoid = 0.62
				cerArea = 710.0
				cerFp = 5250.0
			} else if parallelBed.PipeNominalIn <= 3.0 {
				cerVoid = 0.63
				cerArea = 480.0
				cerFp = 3280.0
			}
			sel = packingMediaSpec{
				option:       PackingMediaDIYCeramicRings,
				label:        fmt.Sprintf(`DIY Kiln-Fired Stoneware Raschig Rings (%.3g", Perry's Table 14-13 surrogate)`, parallelBed.PackingDiameterIn),
				sku:          "PACK-DIY-CERAMIC-RING",
				diameterIn:   parallelBed.PackingDiameterIn,
				voidage:      cerVoid,
				fpM1:         cerFp,
				specAreaM2M3: cerArea,
				unitCostUSD:  18.0,
				weightKgCuFt: 21.0, // heavy unglazed stoneware rings (~46 lb/cu.ft.)
				material:     fmt.Sprintf("Unglazed Stoneware Ceramic Raschig Rings (%.0f%% Voidage, Fp=%.0f m^-1 Perry's Table 14-13 surrogate for unmeasured potter rings, D/d_p=%.2f)", cerVoid*100.0, cerFp, parallelBed.WallRatioDToDp),
				source:       "Studio Clay Extruder + Kiln Stoneware Firing ($18/cu.ft. clay + firing)",
			}
		default:
			sel = base
		}
		return sel, base
	}

	ppDiamIn := 1.0
	ppVoidage := 0.90
	ppFp := 170.0
	if option == "" || option == PackingMediaPPPallRings {
		if d := design.Input.PackingDiameter.Inches(); d > 0 {
			ppDiamIn = d
		}
		if v := design.Input.PackingVoidage; v > 0 && v < 1 {
			ppVoidage = v
		}
		if f := design.Input.PackingFactor; f > 0 {
			ppFp = f
		}
	}
	ppSpecArea := 207.0 * (1.0 / math.Max(ppDiamIn, 0.25))
	if ppVoidage <= 0.78 {
		ppSpecArea = 190.0 * (1.0 / math.Max(ppDiamIn, 0.25))
	}
	base = packingMediaSpec{
		option:       PackingMediaPPPallRings,
		label:        `Commercial 1" PP Pall Rings`,
		sku:          "PACK-PP-PALL-1IN",
		diameterIn:   ppDiamIn,
		voidage:      ppVoidage,
		fpM1:         ppFp,
		specAreaM2M3: ppSpecArea,
		unitCostUSD:  88.0, // small-lot US distributor 1-10 cu.ft. pricing
		weightKgCuFt: 2.5,
		material:     fmt.Sprintf("Polypropylene (PP), %.0f%% Voidage, Fp=52/ft (170 m^-1)", ppVoidage*100.0),
		source:       "McMaster-Carr / Jaeger / US Plastic (EPA Cost Manual Table B-1)",
	}
	switch option {
	case PackingMediaAquacultureBioballs:
		sel = packingMediaSpec{
			option:       PackingMediaAquacultureBioballs,
			label:        `Aquaculture PP Bio-Media (1"–1.25" Bio-Balls)`,
			sku:          "PACK-BIOBALL-1IN",
			diameterIn:   1.125,
			voidage:      0.85,
			fpM1:         210.0,
			specAreaM2M3: 165.0,
			unitCostUSD:  38.0,
			weightKgCuFt: 2.9,
			material:     "Bulk Aquaculture Polypropylene Bio-Balls (85% Voidage, <=200 F)",
			source:       "Pentair AES / Bulk Pond & Aquaculture Supply",
		}
	case PackingMediaDIYCeramicRings:
		sel = packingMediaSpec{
			option:       PackingMediaDIYCeramicRings,
			label:        `DIY Kiln-Fired Stoneware Ceramic Raschig Rings (1", Perry's Table 14-13 surrogate)`,
			sku:          "PACK-DIY-CERAMIC-1IN",
			diameterIn:   1.00,
			voidage:      0.74,
			fpM1:         587.0,
			specAreaM2M3: 190.0,
			unitCostUSD:  18.0,
			weightKgCuFt: 21.0, // heavy unglazed stoneware (~46 lb/cu.ft.)
			material:     "Potter-Extruded Unglazed Stoneware Ceramic Rings (74% Voidage, Fp=587 m^-1 Perry's Table 14-13 textbook surrogate for unmeasured potter rings)",
			source:       "Studio Clay Extruder + Potter's Kiln ($18/cu.ft. clay + firing)",
		}
	default:
		sel = base
	}
	return sel, base
}

func analyzePackingMedia(
	project StudioProject,
	design model.ScrubberDesign,
	eductor EductorAnalysis,
	parallelBed ParallelBedAnalysis,
) (PackingMediaAnalysis, packingMediaSpec, float64) {
	p := project.Normalize()
	sel, base := resolvePackingMediaSpec(p.PackingMediaOption, parallelBed, design)

	// Determine active gas flow, cross-sectional area, and packing volume.
	qGas := float64(design.QuenchedGas.VolumetricFlow)
	rhoG := float64(design.QuenchedGas.Density)
	muG := float64(design.QuenchedGas.Viscosity)
	if qGas <= 0 {
		qGas = 0.10
	}
	if rhoG <= 0 {
		rhoG = 0.90
	}
	if muG <= 0 {
		muG = 1.85e-5
	}
	if eductor.Enabled {
		pAmb := float64(design.Input.AmbientPressurePa)
		if pAmb <= 0 {
			pAmb = float64(model.StandardPressurePa)
		}
		qMotive := float64(model.CFMToCubicMetersPerSec(eductor.MotiveAirCFM))
		_, qMix, rhoMix, _ := solveMixedAirState(design.QuenchedGas, qMotive, pAmb)
		qGas, rhoG = qMix, rhoMix
	}

	packHeightM := float64(design.PackedBed.PackingHeight)
	if packHeightM <= 0 {
		packHeightM = 0.65
	}
	var totalAreaM2 float64
	if parallelBed.Enabled {
		pipeIDM := float64(model.InchesToMeters(parallelBed.PipeActualIDIn))
		totalAreaM2 = float64(parallelBed.PipeCount) * math.Pi * pipeIDM * pipeIDM / 4.0
	} else {
		_, actualIDIn, _ := selectSinglePackedColumn(p, design, eductor)
		colDiaM := float64(model.InchesToMeters(actualIDIn))
		totalAreaM2 = math.Pi * colDiaM * colDiaM / 4.0
	}
	vSup := qGas / math.Max(totalAreaM2, 1e-6)
	packCuFt := math.Max(1.0, math.Ceil(model.CubicMeters(totalAreaM2*packHeightM).CuFt()))

	// Exact Robbins (1991) irrigated bed pressure drop for selected packing media.
	tBedK := design.QuenchedGas.Temperature
	if tBedK <= 0 {
		tBedK = 357.5
	}
	if eductor.Enabled && eductor.MixedTempF > 0 {
		tBedK = model.FahrenheitToKelvin(eductor.MixedTempF)
	}
	rhoL, muL, _ := thermo.LiquidWaterProperties(tBedK)
	if rhoL <= 0 {
		rhoL = float64(model.WaterDensity)
	}
	if muL <= 0 {
		muL = 0.00035
	}
	qRecirc := float64(design.PackedBed.RecirculationFlow)
	if parallelBed.Enabled && parallelBed.RecircFlowGPM > 0 {
		qRecirc = math.Max(qRecirc, float64(model.GPMToCubicMetersPerSec(parallelBed.RecircFlowGPM)))
	} else if eductor.Enabled && eductor.EnlargedRecircGPM > 0 {
		qRecirc = math.Max(qRecirc, float64(model.GPMToCubicMetersPerSec(eductor.EnlargedRecircGPM)))
	}
	if qRecirc <= 0 {
		qRecirc = 0.0028 * qGas
	}
	effFp := math.Max(sel.fpM1, 90.0)
	if parallelBed.Enabled {
		pipeIDM := math.Max(0.02, float64(model.InchesToMeters(parallelBed.PipeActualIDIn)))
		mwWall := 1.0 + 4.0/(math.Max(sel.specAreaM2M3, 50.0)*pipeIDM)
		effFp *= mwWall
	}
	bedDPInWC := round2(design.PackedBed.BedPressureDrop.InWC())
	if robDP, err := scrubber.RobbinsIrrigatedPressureDrop(effFp, vSup, rhoG, qRecirc/math.Max(totalAreaM2, 1e-6), rhoL, muL, packHeightM); err == nil {
		bedDPInWC = round2(robDP.InWC())
	}

	mediaCost := round2(packCuFt * sel.unitCostUSD)
	baseCost := round2(packCuFt * base.unitCostUSD)
	costDelta := round2(mediaCost - baseCost)
	totalWeightLbs := round1(packCuFt * sel.weightKgCuFt / model.KgPerLb)

	var summary string
	switch sel.option {
	case PackingMediaAquacultureBioballs:
		summary = fmt.Sprintf(
			"%.0f cu.ft. %s ($%.0f/cu.ft., %.0f%% voidage, %.2f inWC irrigated Robbins bed dP, ~%.0f lbs): $%.0f vs $%.0f baseline (%+.0f USD delta).",
			packCuFt, sel.label, sel.unitCostUSD, sel.voidage*100.0, bedDPInWC, totalWeightLbs, mediaCost, baseCost, costDelta,
		)
	case PackingMediaDIYCeramicRings:
		summary = fmt.Sprintf(
			"%.0f cu.ft. potter-extruded unglazed stoneware Raschig rings (%.3g\", $18/cu.ft. clay+firing, %.0f%% voidage, Perry's Table 14-13 textbook surrogate for unmeasured potter rings): 100%% acid-proof & 2000 F-proof ($%.0f vs $%.0f -> %+.0f USD). Trade-off: lower %.0f%% voidage gives %.2f inWC irrigated Robbins bed dP and adds ~%.0f lbs bed weight (use reinforced FRP/316L support grate!).",
			packCuFt, sel.diameterIn, sel.voidage*100.0, mediaCost, baseCost, costDelta, sel.voidage*100.0, bedDPInWC, totalWeightLbs,
		)
	default:
		summary = fmt.Sprintf(
			"%.0f cu.ft. %s ($%.0f/cu.ft., %.0f%% voidage, %.2f inWC irrigated Robbins bed dP, ~%.0f lbs): lowest bed pressure drop and highest HCl transfer efficiency.",
			packCuFt, sel.label, sel.unitCostUSD, sel.voidage*100.0, bedDPInWC, totalWeightLbs,
		)
	}

	return PackingMediaAnalysis{
		Option:               sel.option,
		Label:                sel.label,
		DiameterIn:           sel.diameterIn,
		Voidage:              sel.voidage,
		BedDPInWC:            bedDPInWC,
		MediaCostUSD:         mediaCost,
		BaselineMediaCostUSD: baseCost,
		CostDeltaUSD:         costDelta,
		Summary:              summary,
	}, sel, packCuFt
}

// EvaluateArchitectureOptions computes the complete Phase 7 & Phase 8 trade-off summary,
// exact baseline-vs-selected COTS cost delta, footprint savings, blower drive, packing media,
// shop compressor feasibility, and warnings.
func EvaluateArchitectureOptions(project StudioProject, design model.ScrubberDesign, selectedCOTS COTSSummary) ArchitectureOptionsResult {
	p := project.Normalize()
	baseProj := baselineProjectFor(p)
	baseDesign := resolveBaselineDesign(p, design)

	baseCOTS := BuildCOTSSummary(baseProj, baseDesign)
	eductor := analyzeEductor(p, design)
	parallelBed := analyzeParallelBed(p, design, eductor)
	if eductor.Enabled && parallelBed.Enabled && parallelBed.BedDPInWC > 0 {
		eductor = analyzeEductorWithBedDP(p, design, float64(model.InWCToPascal(parallelBed.BedDPInWC)))
	}
	parallelVenturi := analyzeParallelVenturi(p, design)
	compressor, atomizeDesign := analyzeCompressor(p, design, baseDesign)
	blowerDrive := analyzeBlowerDrive(p, design, baseDesign, eductor, compressor, atomizeDesign)
	packingMedia, _, _ := analyzePackingMedia(p, design, eductor, parallelBed)

	// Individual control-tier and shared-sump deltas for transparent breakdown.
	controlDelta := 0.0
	if p.ControlTier == ControlTierElectromechanicalOnly {
		rpiKit := selectSensorKitForTier(ControlTierRPiModbus, design)
		emKit := selectSensorKitForTier(ControlTierElectromechanicalOnly, design)
		controlDelta = round2(emKit.UnitCostUSD - rpiKit.UnitCostUSD)
	}
	sumpDelta := 0.0
	if !p.SharedBaffledSump {
		sumpDelta = round2(dualSumpExtraCost(design))
	}

	// Footprint geometry (Linear vs U-Turn Folded Skid).
	baseLenFt := round1(math.Max(5.5, design.Envelope.Length.Feet()))
	baseWidthFt := round1(math.Max(2.2, design.Envelope.Width.Feet()))
	if eductor.Enabled {
		// Eliminating downstream horizontal blower scroll saves ~1.2 ft length.
		baseLenFt = round1(math.Max(4.8, baseLenFt-1.2))
	}
	fpLenFt := baseLenFt
	fpWidthFt := baseWidthFt
	fpSavingsPct := 0.0
	if p.CompactFootprint {
		fpLenFt = round1(baseLenFt * 0.53) // ~47% linear length reduction for narrow urban side-yards
		fpWidthFt = round1(math.Max(baseWidthFt*1.45, baseWidthFt+1.3))
		fpSavingsPct = round1((1.0 - fpLenFt/baseLenFt) * 100.0)
	}
	fpAreaSqFt := round1(fpLenFt * fpWidthFt)

	costDelta := round2(selectedCOTS.EstimatedTotalUSD - baseCOTS.EstimatedTotalUSD)

	var savings []string
	var warnings []string

	if blowerDrive.Option != BlowerDriveIndustrialRadialVFD {
		savings = append(savings, fmt.Sprintf("%s: %+.0f USD vs industrial radial+VFD ($%.0f vs $%.0f; %.1f inWC static, feasible=%v).",
			blowerDrive.Label, blowerDrive.CostDeltaUSD, blowerDrive.FanCostUSD, blowerDrive.BaselineFanCostUSD, blowerDrive.RequiredStaticInWC, blowerDrive.Feasible))
		if !blowerDrive.Feasible {
			warnings = append(warnings, fmt.Sprintf("Blower Drive Feasibility Warning (%s): %s", blowerDrive.Label, blowerDrive.Summary))
		}
		if blowerDrive.Option == BlowerDriveRegenSideChannel && !eductor.Enabled {
			warnings = append(warnings, blowerDrive.Caveats[0])
		}
	}
	if eductor.Enabled {
		savings = append(savings, fmt.Sprintf("Dry-Fan Downflow Eductor: %+.0f USD blower delta (eliminates wet acid-duty blower; +%.1f F CPVC thermal margin; Stage 3 enlarged to %.0f\" @ %.1f%% flood).",
			eductor.NetBlowerDeltaUSD, eductor.ThermalMarginGainF, eductor.EnlargedBedDiameterIn, eductor.EnlargedBedFloodPct))
		warnings = append(warnings, eductor.Warnings...)
	}
	if parallelBed.Enabled {
		savings = append(savings, fmt.Sprintf("Shell-Less Uniseal %.0f\" Parallel Bundle (%d risers, %s): %+.0f USD vs single column; D/d_p = %.2f, %.2f inWC bed dP.",
			parallelBed.PipeNominalIn, parallelBed.PipeCount, parallelBed.PipeMaterial, parallelBed.CostDeltaUSD, parallelBed.WallRatioDToDp, parallelBed.BedDPInWC))
		warnings = append(warnings, fmt.Sprintf("Parallel Bed Distribution: Use calibrated %d-port top liquid distributor so no riser runs dry while another floods.", parallelBed.PipeCount))
		if parallelBed.PipeNominalIn == 2.0 && parallelBed.PipeCount >= 30 {
			warnings = append(warnings, fmt.Sprintf("Parallel 2\" Pipe Count Warning: %d pipes require %d Uniseals — consider 4\" pipes for lower labor and maximum savings.", parallelBed.PipeCount, 2*parallelBed.PipeCount))
		}
	}
	if packingMedia.Option != PackingMediaPPPallRings {
		savings = append(savings, fmt.Sprintf("%s: %+.0f USD vs commercial PP Pall rings ($%.0f vs $%.0f; voidage %.0f%%, bed dP %.2f inWC).",
			packingMedia.Label, packingMedia.CostDeltaUSD, packingMedia.MediaCostUSD, packingMedia.BaselineMediaCostUSD, packingMedia.Voidage*100.0, packingMedia.BedDPInWC))
		if packingMedia.Option == PackingMediaDIYCeramicRings {
			warnings = append(warnings, fmt.Sprintf("DIY Ceramic Rings Trade-Off (Perry's Table 14-13 textbook surrogate for unmeasured potter rings): %.0f%% voidage gives irrigated bed dP %.2f inWC and adds heavy stoneware weight (~46 lb/cu.ft.) — use a reinforced FRP/316L support grate.", packingMedia.Voidage*100.0, packingMedia.BedDPInWC))
		}
	}
	if parallelVenturi.Enabled && !eductor.Enabled {
		savings = append(savings, fmt.Sprintf("Parallel COTS Mini-Venturis (%d × %.2f\" throats): %+.0f USD, zero cone rolling, staged low-fire turndown.",
			parallelVenturi.ThroatCount, parallelVenturi.ThroatDiameterIn, parallelVenturi.CostDeltaUSD))
		if parallelVenturi.PluggingRisk == "High" {
			warnings = append(warnings, fmt.Sprintf("Parallel Mini-Venturi Ash Plugging Risk: HIGH (%.2f\" throat < 1.0\" in wood-ash service).", parallelVenturi.ThroatDiameterIn))
		}
	}
	if p.CompactFootprint {
		savings = append(savings, fmt.Sprintf("Compact U-Turn Folded Skid: cuts linear length %.1f%% (%.1f ft -> %.1f ft × %.1f ft W = %.1f sq.ft.) via 180-deg return bend (+$65).",
			fpSavingsPct, baseLenFt, fpLenFt, fpWidthFt, fpAreaSqFt))
	}
	if p.SharedBaffledSump {
		savings = append(savings, "Shared Baffled Sump + Single Mag-Drive Pump (active): avoids ~$365+ second tank & pump cost.")
	} else {
		savings = append(savings, fmt.Sprintf("Dual Dedicated Sumps (separate quench-ash + absorber sumps): +$%.0f for extra drum, pump & piping.", sumpDelta))
	}
	if p.ControlTier == ControlTierElectromechanicalOnly {
		savings = append(savings, fmt.Sprintf("Electromechanical Safety Only: saves $%.0f vs Raspberry Pi Modbus (retains mandatory NFPA 86 hardwired 200 F snap-disc, %s, latching safety relay & spring-return bypass damper + analog Magnehelic & manual VFD dial).",
			math.Abs(controlDelta), design.Quench.SprayHardware.FormatSwitchDevice()))
	}
	if p.IsDeluxe() {
		savings = append(savings, "Custom Fabrication Deluxe Mode active: TIG-welded heavy-gauge 316L/C-276 quench & venturi w/ ANSI B16.5 Class 150 flanges, filament-wound Derakane FRP column w/ bolted manway & demister cassette, welded 2\"×2\"×3/16\" steel forklift skid + K-bracing, UL 508A NEMA 4X panel, and 2\" Rockwool acoustic baffle box + tuned silencer (-22 dBA).")
	}
	if p.IsLocalCeramic() {
		fr := EvaluateFrugal(p, design)
		savings = append(savings, fmt.Sprintf("Local Ceramic / Masonry Mode (%s, draft=%s, zero_electricity=%v): %s — %.0f\" stoneware bed (%.3f inWC Ergun dP), %.1f m chimney (%.3f inWC avail vs %.3f inWC req), %.0f W electric, %.1f%% HCl / %.0f%% submicron NaCl capture.",
			fr.RegionLabel, fr.DraftMode, fr.ZeroElectricity, fr.LocalCurrencyEstimate, fr.BedDiameterIn, fr.BedDPInWC, fr.ChimneyHeightM, fr.AvailableDraftInWC, fr.RequiredDraftInWC, fr.PowerWatts, fr.HClRemovalPct, fr.SubmicronNaClCapturePct))
	}
	if len(savings) == 0 {
		savings = append(savings, "Standard baseline inline configuration active (toggle budget blower drive, shell-less 4\" parallel bundle, DIY ceramic rings, U-turn skid, or electromechanical controls to compare savings).")
	}

	return ArchitectureOptionsResult{
		StageAlignment:      p.StageAlignment,
		PackedBedLayout:     p.PackedBedLayout,
		VenturiLayout:       p.VenturiLayout,
		CompactFootprint:    p.CompactFootprint,
		SharedBaffledSump:   p.SharedBaffledSump,
		ControlTier:         p.ControlTier,
		BaselineCostUSD:     baseCOTS.EstimatedTotalUSD,
		SelectedCostUSD:     selectedCOTS.EstimatedTotalUSD,
		CostDeltaUSD:        costDelta,
		ControlDeltaUSD:     controlDelta,
		SumpDeltaUSD:        sumpDelta,
		FootprintLengthFt:   fpLenFt,
		FootprintWidthFt:    fpWidthFt,
		FootprintAreaSqFt:   fpAreaSqFt,
		BaselineLengthFt:    baseLenFt,
		FootprintSavingsPct: fpSavingsPct,
		Eductor:             eductor,
		ParallelBed:         parallelBed,
		ParallelVenturi:     parallelVenturi,
		BlowerDrive:         blowerDrive,
		Compressor:          compressor,
		PackingMedia:        packingMedia,
		SavingsSummary:      savings,
		Warnings:            warnings,
	}
}

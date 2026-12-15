package studio

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/AaronFilson/kilnscrub/pkg/cad"
	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
)

// StudioEvaluation is the unified studio-kit output combining engineering physics,
// COTS component snapping & BOM, urban neighbor readiness, Phase 7 architecture options,
// closed-loop recirculation chemistry, structured in-browser shop plan, and Markdown guides.
type StudioEvaluation struct {
	Project               StudioProject             `json:"project"`
	Design                model.ScrubberDesign      `json:"design"`
	COTS                  COTSSummary               `json:"cots"`
	Urban                 UrbanAssessment           `json:"urban"`
	ArchitectureOptions   ArchitectureOptionsResult `json:"architecture_options"`
	Recirculation         RecirculationPlan         `json:"recirculation"`
	ShopPlan              ShopPlan                  `json:"shop_plan"`
	Frugal                *FrugalAssessment         `json:"frugal,omitempty"`
	ChimneySprayCaseStudy *ChimneySprayCaseStudy    `json:"chimney_spray_case_study,omitempty"`
	BuildGuideMD          string                    `json:"build_guide_md"`
	OperationsChecklistMD string                    `json:"operations_checklist_md"`
}

// Evaluator orchestrates scrubber design, COTS mapping, urban site readiness,
// Phase 7 selectable options, recirculation, shop plan generation, build/firing guides,
// and downloadable Build Packet (.zip) bundling.
type Evaluator struct {
	designer model.Designer
	exporter model.CADExporter
}

// NewEvaluator constructs an Evaluator with the provided Designer and CADExporter
// (falling back to default scrubber.NewDesigner and cad.NewExporter when nil).
func NewEvaluator(designer model.Designer, exporter model.CADExporter) *Evaluator {
	if designer == nil {
		designer = scrubber.NewDesigner()
	}
	if exporter == nil {
		exporter = cad.NewExporter()
	}
	return &Evaluator{
		designer: designer,
		exporter: exporter,
	}
}

// Evaluate validates project, solves the 4-stage scrubber physics, maps COTS hardware,
// computes urban readiness checks, Phase 7 selectable options, closed-loop recirculation,
// structured shop plans, and generates tailored build & firing Markdown guides.
func (e *Evaluator) Evaluate(project StudioProject) (StudioEvaluation, error) {
	if err := project.Validate(); err != nil {
		return StudioEvaluation{}, fmt.Errorf("studio evaluate: %w", err)
	}
	project = project.Normalize()

	effectiveInput := project.EffectiveDesignInput()
	design, err := e.designer.Design(effectiveInput)
	if err != nil {
		return StudioEvaluation{}, fmt.Errorf("studio design: %w", err)
	}

	// If twin-fluid air atomization is selected but the studio's shop compressor lacks
	// continuous SCFM capacity, revert active design to baseline radial-blower hydraulics
	// so eval.Design never reports an unachievable 48 m/s pressure drop alongside an
	// infeasible BlowerDrive verdict.
	if !project.IsLocalCeramic() && project.StageAlignment != StageAlignmentEductorDryFan && project.BlowerDriveOption == BlowerDriveCompressorAirAtomize {
		availSCFM := project.ShopCompressorSCFM
		if availSCFM <= 0 {
			availSCFM = 15.0
		}
		neededSCFM := round1(math.Max(0.5, SprayingSystems12JAirSCFMPerGPM*design.Venturi.LiquidFlowGPM))
		if availSCFM < neededSCFM {
			fallbackProj := project
			fallbackProj.BlowerDriveOption = BlowerDriveIndustrialRadialVFD
			if baseD, bErr := e.designer.Design(fallbackProj.EffectiveDesignInput()); bErr == nil {
				design = baseD
			}
		}
	}

	// Propagate CorrosionTierHeavyC276FRP material upgrades into active ScrubberDesign so
	// CAD/BOM/DXF exports reflect Hastelloy C-276 and Vinylester FRP rather than 316L/CPVC.
	if !project.IsLocalCeramic() && project.CorrosionTier == CorrosionTierHeavyC276FRP {
		design.Quench.Material = "Hastelloy C-276"
		design.Venturi.Material = "Hastelloy C-276"
		design.PackedBed.Material = "Vinylester FRP"
		design.Blower.Material = "Vinylester FRP / Hastelloy C-276"
	}

	// Propagate dry-fan eductor dilution, enlarged Stage 3 recirculation flow, cooler-column Onda HTU/HCl,
	// and parallel-manifold irrigated bed dP/flooding into the active Stage 3 & Stage 4 design
	// before COTS BOM, Urban electrical/acoustics/plume, ShopPlan, and BuildGuide run (G12, F20).
	if !project.IsLocalCeramic() {
		edTmp := analyzeEductor(project, design)
		var pbTmp ParallelBedAnalysis
		if project.PackedBedLayout == PackedBedLayoutParallelManifold {
			pbTmp = analyzeParallelBed(project, design, edTmp)
			if edTmp.Enabled && pbTmp.BedDPInWC > 0 {
				// Re-solve eductor positive backpressure & dry-fan sizing using the actual parallel-bed dP.
				edTmp = analyzeEductorWithBedDP(project, design, float64(model.InWCToPascal(pbTmp.BedDPInWC)))
			}
		}
		if edTmp.Enabled {
			if edTmp.EnlargedBedActualIDIn > 0 {
				design.PackedBed.ColumnDiameter = model.InchesToMeters(edTmp.EnlargedBedActualIDIn)
				if design.PackedBed.PackingDiameter > 0 {
					design.PackedBed.ColumnToPackingRatio = float64(design.PackedBed.ColumnDiameter / design.PackedBed.PackingDiameter)
				}
			}
			if edTmp.stage3PackVolM3 > 0 {
				design.PackedBed.PackingVolume = model.CubicMeters(edTmp.stage3PackVolM3)
			}
			if edTmp.EnlargedRecircGPM > 0 {
				design.PackedBed.RecirculationFlowGPM = edTmp.EnlargedRecircGPM
				design.PackedBed.RecirculationFlow = model.GPMToCubicMetersPerSec(edTmp.EnlargedRecircGPM)
				design.PackedBed.LiquidFluxM3M2Hr = edTmp.Stage3LiquidFluxM3M2Hr
				design.PackedBed.PerrysMWRM3M2Hr = edTmp.Stage3PerrysMWRM3M2Hr
			}
			if edTmp.stage3FloodVelMS > 0 {
				design.PackedBed.FloodingVelocity = model.MetersPerSec(edTmp.stage3FloodVelMS)
				design.PackedBed.SuperficialGasVelocity = model.MetersPerSec(edTmp.stage3SuperficialVelMS)
			}
			design.PackedBed.PercentOfFlood = edTmp.EnlargedBedFloodPct
			if edTmp.stage3WettedFrac > 0 {
				design.PackedBed.WettedAreaFraction = edTmp.stage3WettedFrac
			}
			if edTmp.Stage3HTUM > 0 {
				design.PackedBed.HTU = model.Meters(edTmp.Stage3HTUM)
			}
			if edTmp.stage3HTUCentral > 0 {
				design.PackedBed.HTUCentral = model.Meters(edTmp.stage3HTUCentral)
				design.PackedBed.HTUPlus30 = model.Meters(edTmp.stage3HTUPlus30)
			}
			design.PackedBed.HClInletPPM = edTmp.Stage3HClInletPPM
			design.PackedBed.HClOutletPPM = edTmp.Stage3HClOutletPPM
			design.PackedBed.HClOutletCentralPPM = edTmp.Stage3HClOutletCentralPPM
			design.PackedBed.HClOutletPlus30PPM = edTmp.Stage3HClOutletPlus30PPM
			if edTmp.Stage3HClRemovalEfficiency > 0 {
				design.PackedBed.HClRemovalEfficiency = edTmp.Stage3HClRemovalEfficiency
			}
			if edTmp.stage3NaHCO3HClKgHr > 0 {
				design.PackedBed.NaHCO3HClKgPerHr = edTmp.stage3NaHCO3HClKgHr
			}
			if edTmp.stage3SO2InletPPM > 0 {
				design.PackedBed.SO2InletPPM = edTmp.stage3SO2InletPPM
				design.PackedBed.SO2OutletPPM = edTmp.stage3SO2OutletPPM
				design.PackedBed.SO2RemovalEfficiency = edTmp.stage3SO2RemovalEff
			}
			if edTmp.stage3BedDPPa > 0 {
				design.PackedBed.BedPressureDrop = model.Pascal(edTmp.stage3BedDPPa)
				design.PackedBed.DemisterPressureDrop = model.Pascal(edTmp.stage3DemisterDPPa)
				design.PackedBed.TotalPressureDrop = design.PackedBed.BedPressureDrop + design.PackedBed.DemisterPressureDrop
				design.PackedBed.TotalPressureDropInWC = design.PackedBed.TotalPressureDrop.InWC()
			}
			if edTmp.mixedOutletGas.MolarFlowMolPerSec > 0 {
				design.OutletGas = edTmp.mixedOutletGas
			}
			if edTmp.stage2Venturi.ThroatDiameter > 0 {
				design.Venturi = edTmp.stage2Venturi
			}
			// Sync Stage 4 Blower to dry ambient motive fan duty while preserving upstream suction breakdown
			// (DuctInWC, QuenchInWC, KilnDraftInWC) for idempotent analyzeEductor calls.
			if edTmp.MotiveAirCFM > 0 && edTmp.DryFanStaticInWC > 0 {
				oldFlow := design.Blower.OperatingPoint.Flow
				oldPress := design.Blower.OperatingPoint.Pressure
				design.Blower.FlowACFM = edTmp.MotiveAirCFM
				design.Blower.Flow = model.CFMToCubicMetersPerSec(edTmp.MotiveAirCFM)
				design.Blower.TotalStaticPressureInWC = edTmp.DryFanStaticInWC
				design.Blower.TotalStaticPressure = model.InWCToPascal(edTmp.DryFanStaticInWC)
				design.Blower.StandardAirStaticPressureInWC = edTmp.DryFanStaticInWC
				design.Blower.StandardAirStaticPressure = model.InWCToPascal(edTmp.DryFanStaticInWC)
				design.Blower.ShaftPowerHP = edTmp.DryFanShaftHP
				design.Blower.ShaftPower = model.Watts(edTmp.DryFanShaftHP * model.WattsPerHP)
				design.Blower.RecommendedMotorHP = edTmp.DryFanMotorHP
				design.Blower.OperatingPoint = model.CurvePoint{
					Flow:         design.Blower.Flow,
					FlowACFM:     design.Blower.FlowACFM,
					Pressure:     design.Blower.TotalStaticPressure,
					PressureInWC: design.Blower.TotalStaticPressureInWC,
				}
				if oldFlow > 0 && oldPress > 0 {
					qScale := float64(design.Blower.Flow / oldFlow)
					pScale := float64(design.Blower.TotalStaticPressure / oldPress)
					for idx := range design.Blower.FanCurve {
						pt := design.Blower.FanCurve[idx]
						pt.Flow = model.CubicMetersPerSec(float64(pt.Flow) * qScale)
						pt.FlowACFM = pt.Flow.CFM()
						pt.Pressure = model.Pascal(float64(pt.Pressure) * pScale)
						pt.PressureInWC = pt.Pressure.InWC()
						design.Blower.FanCurve[idx] = pt
					}
					draftOffsetPa := float64(design.Blower.Breakdown.KilnDraft)
					dynPa := math.Max(0.0, float64(design.Blower.TotalStaticPressure)-draftOffsetPa)
					for idx := range design.Blower.SystemCurve {
						pt := design.Blower.SystemCurve[idx]
						pt.Flow = model.CubicMetersPerSec(float64(pt.Flow) * qScale)
						pt.FlowACFM = pt.Flow.CFM()
						r := float64(pt.Flow / design.Blower.Flow)
						pt.Pressure = model.Pascal(draftOffsetPa + dynPa*r*r)
						pt.PressureInWC = pt.Pressure.InWC()
						design.Blower.SystemCurve[idx] = pt
					}
				}
				design.Blower.Material = "Carbon Steel / Cast Aluminum (Dry Ambient Motive Fan)"
				design.Blower.Breakdown.PackedBed = model.Pascal(edTmp.stage3BedDPPa)
				design.Blower.Breakdown.PackedBedInWC = model.Pascal(edTmp.stage3BedDPPa).InWC()
				design.Blower.Breakdown.Demister = model.Pascal(edTmp.stage3DemisterDPPa)
				design.Blower.Breakdown.DemisterInWC = model.Pascal(edTmp.stage3DemisterDPPa).InWC()
				// Stage 2 Eductor Motive-Nozzle & Mixing-Tube Head closes the exact dry-fan static pressure balance
				// (TotalStaticPressure == Duct + Quench + Venturi/Eductor + PackedBed + Demister + KilnDraft).
				eductorStage2Pa := design.Blower.TotalStaticPressure -
					(design.Blower.Breakdown.Duct + design.Blower.Breakdown.Quench +
						design.Blower.Breakdown.PackedBed + design.Blower.Breakdown.Demister +
						design.Blower.Breakdown.KilnDraft)
				if eductorStage2Pa < 0 {
					eductorStage2Pa = 0
				}
				design.Blower.Breakdown.Venturi = eductorStage2Pa
				design.Blower.Breakdown.VenturiInWC = eductorStage2Pa.InWC()
			}
			inletForEmissions := design.QuenchedGas
			if edTmp.mixedInletGas.MolarFlowMolPerSec > 0 {
				inletForEmissions = edTmp.mixedInletGas
			}
			design.Emissions = scrubber.ComputeStackEmissionsSummary(design.Input, inletForEmissions, design.OutletGas, design.Venturi, design.PackedBed)
		}
		if project.PackedBedLayout == PackedBedLayoutParallelManifold {
			if pbTmp.BedDPInWC > 0 {
				newBedPa := model.InWCToPascal(pbTmp.BedDPInWC)
				design.PackedBed.BedPressureDrop = newBedPa
				design.PackedBed.TotalPressureDrop = newBedPa + design.PackedBed.DemisterPressureDrop
				design.PackedBed.TotalPressureDropInWC = design.PackedBed.TotalPressureDrop.InWC()
				design.PackedBed.PercentOfFlood = pbTmp.ActualFloodPct
				if pbTmp.RecircFlowGPM > design.PackedBed.RecirculationFlowGPM {
					design.PackedBed.RecirculationFlowGPM = pbTmp.RecircFlowGPM
					design.PackedBed.RecirculationFlow = model.GPMToCubicMetersPerSec(pbTmp.RecircFlowGPM)
					design.PackedBed.LiquidFluxM3M2Hr = pbTmp.LiquidFluxM3M2Hr
				}
				if !edTmp.Enabled {
					if reSized, bErr := scrubber.SizeBlower(design.InletGas, design.OutletGas, design.Quench, design.Venturi, design.PackedBed, design.Input, design.Envelope.DuctDiameter); bErr == nil {
						design.Blower = reSized
						if project.CorrosionTier == CorrosionTierHeavyC276FRP {
							design.Blower.Material = "Vinylester FRP / Hastelloy C-276"
						}
					}
				}
			}
		}
	}

	frugal := EvaluateFrugal(project, design)
	chimneyCase := EvaluateChimneyTopSpray(project, design, frugal)
	cots := BuildCOTSSummary(project, design)
	archOpts := EvaluateArchitectureOptions(project, design, cots)
	recirc := BuildRecirculationPlan(project, design, cots)
	urban := AssessUrban(project, design, cots)
	shopPlan := BuildShopPlan(project, design, cots, urban, archOpts)

	eval := StudioEvaluation{
		Project:               project,
		Design:                design,
		COTS:                  cots,
		Urban:                 urban,
		ArchitectureOptions:   archOpts,
		Recirculation:         recirc,
		ShopPlan:              shopPlan,
		Frugal:                frugal,
		ChimneySprayCaseStudy: chimneyCase,
	}
	eval.BuildGuideMD = GenerateBuildGuide(eval)
	eval.OperationsChecklistMD = GenerateOperationsChecklist(eval)
	return eval, nil
}

// PacketFilename returns a clean, filesystem-safe zip filename for a StudioProject.
func PacketFilename(project StudioProject) string {
	slug := strings.TrimSpace(project.PresetID)
	if slug == "" {
		slug = strings.TrimSpace(project.StudioName)
	}
	if slug == "" {
		slug = "studio"
	}
	var b strings.Builder
	for _, r := range strings.ToLower(slug) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	clean := strings.Trim(b.String(), "-_")
	if clean == "" {
		clean = "studio"
	}
	return fmt.Sprintf("kilnscrub-%s-packet.zip", clean)
}

// --- Daemon config JSON schema matching configs/kilnscrub.example.json without importing internal/ ---

type daemonRegisterSpec struct {
	Address uint16  `json:"address"`
	Scale   float64 `json:"scale"`
	Signed  bool    `json:"signed"`
}

type daemonRegisterMap struct {
	TempUnit             string              `json:"temp_unit"`
	DraftPa              daemonRegisterSpec  `json:"draft_pa"`
	QuenchInletTemp      daemonRegisterSpec  `json:"quench_inlet_temp"`
	QuenchOutletTemp     daemonRegisterSpec  `json:"quench_outlet_temp"`
	WaterFlowGPM         daemonRegisterSpec  `json:"water_flow_gpm"`
	SumpPH               daemonRegisterSpec  `json:"sump_ph"`
	BlowerSpeedFeedback  daemonRegisterSpec  `json:"blower_speed_feedback"`
	Heartbeat            *daemonRegisterSpec `json:"heartbeat,omitempty"`
	BypassDamperFeedback *daemonRegisterSpec `json:"bypass_damper_feedback,omitempty"`
	BlowerVFDAddr        uint16              `json:"blower_vfd_addr"`
	QuenchSprayValveAddr uint16              `json:"quench_spray_valve_addr"`
	OutputScale          uint16              `json:"output_scale"`
	BypassDamperCoilAddr uint16              `json:"bypass_damper_coil_addr"`
	AlarmLatchCoilAddr   uint16              `json:"alarm_latch_coil_addr"`
}

type daemonModbusConfig struct {
	Device                     string            `json:"device"`
	BaudRate                   int               `json:"baud_rate"`
	Parity                     string            `json:"parity,omitempty"`
	SlaveID                    byte              `json:"slave_id"`
	TimeoutNs                  time.Duration     `json:"timeout_ns"`
	MaxRetries                 int               `json:"max_retries,omitempty"`
	UseHoldingRegisters        bool              `json:"use_holding_registers"`
	BypassCoilDeenergizeToTrip bool              `json:"bypass_coil_deenergize_to_trip"`
	Registers                  daemonRegisterMap `json:"registers"`
}

type daemonSimConfig struct {
	NominalInletTempK      float64            `json:"nominal_inlet_temp_k"`
	BaselineQuenchTempK    float64            `json:"baseline_quench_temp_k"`
	MaxWaterFlowGPM        float64            `json:"max_water_flow_gpm"`
	PrimaryUnvalvedFlowGPM float64            `json:"primary_unvalved_flow_gpm,omitempty"`
	NominalWaterFlowGPM    float64            `json:"nominal_water_flow_gpm"`
	BlowerMaxSuctionPa     float64            `json:"blower_max_suction_pa"`
	BlowerTimeConstNs      time.Duration      `json:"blower_time_const_ns"`
	DraftTimeConstNs       time.Duration      `json:"draft_time_const_ns"`
	ValveTimeConstNs       time.Duration      `json:"valve_time_const_ns"`
	QuenchTimeConstNs      time.Duration      `json:"quench_time_const_ns"`
	HeatSensitivityK       float64            `json:"heat_sensitivity_k"`
	CoolingGainKPerGPM     float64            `json:"cooling_gain_k_per_gpm"`
	DryGasOutletTempK      float64            `json:"dry_gas_outlet_temp_k"`
	InitialSumpPH          float64            `json:"initial_sump_ph"`
	DraftNoiseAmplitudePa  float64            `json:"draft_noise_amplitude_pa"`
	DraftNoiseFreqHz       float64            `json:"draft_noise_freq_hz"`
	AutoStepIntervalNs     time.Duration      `json:"auto_step_interval_ns"`
	KilnInput              *model.DesignInput `json:"kiln_input,omitempty"`
}

type daemonFileConfig struct {
	Description string              `json:"description"`
	HALMode     string              `json:"hal_mode"`
	Control     model.ControlConfig `json:"control"`
	Modbus      daemonModbusConfig  `json:"modbus"`
	Sim         daemonSimConfig     `json:"sim"`
}

// LowWaterTripEvapMultiplier scales the generated daemon low-water-flow safety interlock above
// the design's peak adiabatic saturation evaporation demand (<98.5% evaporation breaches the
// 200 F CPVC limit per SolvePartialAdiabaticQuench; 1.15x provides droplet-contact safety margin
// while staying well below the 2.0x nominal spray design flow).
const LowWaterTripEvapMultiplier = 1.15

func buildDaemonJSON(eval StudioEvaluation) ([]byte, error) {
	ctrl := model.DefaultControlConfig()
	ctrl.SetTargetDraftInWC(eval.Design.Input.TargetKilnDraftInWC)

	// Recompute spray hardware for an active modulating architecture if the evaluation ran in
	// electromechanical/local fixed_open_loop mode, otherwise use eval.Design.Quench.SprayHardware directly.
	sh := eval.Design.Quench.SprayHardware
	if sh.SprayMode == "" || sh.SprayMode == model.QuenchSprayFixedOpenLoop {
		activeMode := eval.Project.QuenchSprayMode
		if activeMode == "" || activeMode == model.QuenchSprayFixedOpenLoop {
			activeMode = model.QuenchSprayPrimaryPlusTrim
		}
		sh = model.ComputeQuenchSpraySpec(eval.Design.Quench.EvaporatedWaterGPM, activeMode)
	}

	ctrl.QuenchSprayMode = sh.SprayMode
	ctrl.LatchStatePath = "/var/lib/kilnscrub/interlock_latch.json"
	ctrl.DesignEvaporationGPM = eval.Design.Quench.EvaporatedWaterGPM
	ctrl.DesignInletTempK = eval.Design.InletGas.Temperature
	ctrl.DesignAdiabaticSatTempK = eval.Design.Quench.AdiabaticSatTemp
	ctrl.PrimaryUnvalvedGPM = sh.PrimaryUnvalvedGPM
	ctrl.HeaderCapacityGPM = sh.HeaderCapacityGPM
	if sh.RecommendedMinOutput > 0 && sh.RecommendedMinOutput < ctrl.QuenchPID.MaxOutput {
		ctrl.QuenchPID.MinOutput = sh.RecommendedMinOutput
	}
	ctrl.Safety.MinWaterFlow = model.GPMToCubicMetersPerSec(sh.SoftwareTripGPM)

	// Place quench setpoint +4.0 F above actual adiabatic saturation without the legacy 186 F floor
	// (which drove steady sub-threshold proportional deficits on low-T_sat presets like electric_raku_6).
	spF := eval.Design.Quench.OutletTemp.Fahrenheit() + 4.0
	if spF > 195.0 {
		spF = 195.0
	}
	ctrl.QuenchSetpoint = model.FahrenheitToKelvin(spF)
	ctrl.Sync()
	if err := ctrl.Validate(); err != nil {
		return nil, fmt.Errorf("validate generated daemon control config: %w", err)
	}

	nomWater := sh.SteadySprayGPM
	maxWater := sh.HeaderCapacityGPM
	maxSuctionPa := round1(math.Max(30.0, math.Abs(float64(ctrl.TargetDraftPa))*2.5))
	designInputCopy := eval.Design.Input

	cfg := daemonFileConfig{
		Description: fmt.Sprintf("%s (%.1f cu.ft., %s) Control Daemon Config — switch hal_mode to \"modbus\" for physical RS-485 PLC/VFD hardware",
			eval.Project.StudioName, eval.Design.Input.KilnVolumeCuFt, eval.Project.FiringCone),
		HALMode: "sim",
		Control: ctrl,
		Modbus: daemonModbusConfig{
			Device:                     "/dev/ttyUSB0",
			BaudRate:                   19200,
			Parity:                     "N",
			SlaveID:                    1,
			TimeoutNs:                  500 * time.Millisecond,
			MaxRetries:                 1,
			UseHoldingRegisters:        false,
			BypassCoilDeenergizeToTrip: true,
			Registers: daemonRegisterMap{
				TempUnit:             "F",
				DraftPa:              daemonRegisterSpec{Address: 0, Scale: 0.1, Signed: true},
				QuenchInletTemp:      daemonRegisterSpec{Address: 1, Scale: 0.1, Signed: true},
				QuenchOutletTemp:     daemonRegisterSpec{Address: 2, Scale: 0.1, Signed: true},
				WaterFlowGPM:         daemonRegisterSpec{Address: 3, Scale: 0.01, Signed: false},
				SumpPH:               daemonRegisterSpec{Address: 4, Scale: 0.01, Signed: false},
				BlowerSpeedFeedback:  daemonRegisterSpec{Address: 5, Scale: 0.0001, Signed: false},
				BlowerVFDAddr:        100,
				QuenchSprayValveAddr: 101,
				OutputScale:          10000,
				BypassDamperCoilAddr: 0,
				AlarmLatchCoilAddr:   1,
			},
		},
		Sim: daemonSimConfig{
			NominalInletTempK:      float64(eval.Design.InletGas.Temperature),
			BaselineQuenchTempK:    float64(ctrl.QuenchSetpoint),
			MaxWaterFlowGPM:        maxWater,
			PrimaryUnvalvedFlowGPM: sh.PrimaryUnvalvedGPM,
			NominalWaterFlowGPM:    nomWater,
			BlowerMaxSuctionPa:     maxSuctionPa,
			BlowerTimeConstNs:      400 * time.Millisecond,
			DraftTimeConstNs:       300 * time.Millisecond,
			ValveTimeConstNs:       300 * time.Millisecond,
			QuenchTimeConstNs:      2000 * time.Millisecond,
			HeatSensitivityK:       55.0,
			CoolingGainKPerGPM:     22.0,
			DryGasOutletTempK:      float64(model.FahrenheitToKelvin(380.0)),
			InitialSumpPH:          eval.Design.Input.SumpPHTarget,
			DraftNoiseAmplitudePa:  0.6,
			DraftNoiseFreqHz:       4.0,
			AutoStepIntervalNs:     0,
			KilnInput:              &designInputCopy,
		},
	}

	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal daemon.json: %w", err)
	}
	return append(out, '\n'), nil
}

func buildPacketReadme(eval StudioEvaluation) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "KILNSCRUB COMPLETE BUILD PACKET — %s\n", eval.Project.StudioName)
	b.WriteString(strings.Repeat("=", 72) + "\n\n")
	fmt.Fprintf(&b, "Preset ID:        %s\n", eval.Project.PresetID)
	fmt.Fprintf(&b, "Kiln Volume:      %.1f cu.ft. (%s / %.0f F peak, %.0f hr firing, %.1f hr salting)\n",
		eval.Design.Input.KilnVolumeCuFt, eval.Project.FiringCone,
		eval.Design.Input.PeakExitTempF, eval.Project.FiringDurationHours, eval.Project.EffectiveSaltingHours())
	fmt.Fprintf(&b, "Vapor Glaze Mode: %s | Fuel: %s | Build Path: %s | Corrosion Tier: %s\n",
		eval.Project.VaporGlazeMode, eval.Design.Input.FuelType, eval.Project.BuildPath, CorrosionTierLabel(eval.Project.CorrosionTier))
	if eval.Design.PackedBed.SO2InletPPM > 0 {
		fmt.Fprintf(&b, "Sulfur / H2SO4:   %.0f ppm SO2 in -> %.0f ppm out (%.1f%% capture) | Pre-quench H2SO4 dew point ~%.0f F\n",
			eval.Design.PackedBed.SO2InletPPM, eval.Design.PackedBed.SO2OutletPPM,
			eval.Design.PackedBed.SO2RemovalEfficiency*100.0, eval.Design.PackedBed.SulfurAcidDewPointF)
	}
	if eval.Project.IsDeluxe() {
		fmt.Fprintf(&b, "Deluxe Eco Flags: CondensingReclaimer=%v | VariableThroatVFD=%v | Stage1HeatRecovery=%v\n",
			eval.Project.DeluxeCondensingReclaimer, eval.Project.DeluxeVariableThroatVFD, eval.Project.DeluxeStage1HeatRecovery)
	}
	isLocal := eval.Project.IsLocalCeramic()
	if !isLocal {
		fmt.Fprintf(&b, "Stage Options:    %s | %s (%.0f\" pipe) | %s | U-Turn=%v | SharedSump=%v | Controls=%s\n",
			eval.Project.StageAlignment, eval.Project.PackedBedLayout, eval.Project.ParallelPipeSizeIn, eval.Project.VenturiLayout,
			eval.Project.CompactFootprint, eval.Project.SharedBaffledSump, eval.Project.ControlTier)
		fmt.Fprintf(&b, "Budget Options:   Blower=%s (%+.0f USD) | Packing=%s (%+.0f USD) | Shop Compressor=%.0f SCFM (Eductor feasible=%v, Air-Atomize feasible=%v)\n",
			eval.Project.BlowerDriveOption, eval.ArchitectureOptions.BlowerDrive.CostDeltaUSD,
			eval.Project.PackingMediaOption, eval.ArchitectureOptions.PackingMedia.CostDeltaUSD,
			eval.ArchitectureOptions.Compressor.AvailableSCFM,
			eval.ArchitectureOptions.Compressor.EductorFeasible, eval.ArchitectureOptions.Compressor.AtomizeFeasible)
	}
	fmt.Fprintf(&b, "Urban Readiness:  %s\n", strings.ToUpper(eval.Urban.OverallStatus))
	fmt.Fprintf(&b, "Estimated COTS:   $%.2f USD (Delta %+.2f USD vs baseline | %.1f%% of flood)\n",
		eval.COTS.EstimatedTotalUSD, eval.ArchitectureOptions.CostDeltaUSD, eval.COTS.ActualPercentOfFlood)
	fmt.Fprintf(&b, "Footprint:        %.1f ft x %.1f ft (%.1f sq.ft., %.1f%% length savings)\n",
		eval.ArchitectureOptions.FootprintLengthFt, eval.ArchitectureOptions.FootprintWidthFt,
		eval.ArchitectureOptions.FootprintAreaSqFt, eval.ArchitectureOptions.FootprintSavingsPct)
	fmt.Fprintf(&b, "Electrical:       %s (%.1f A)\n", eval.Urban.Electrical.CircuitLabel, eval.Urban.Electrical.RequiredAmps)
	fmt.Fprintf(&b, "Water & Recirc:   %.2f GPM peak spray | Closed-loop saves %.1f%% water (dump every %d firing(s) / SG >= %.3f)\n",
		eval.Urban.Water.RequiredGPM, eval.Recirculation.WaterSavedPct,
		eval.Recirculation.FiringsBeforeFullDump, eval.Recirculation.DumpSpecificGravity)
	fmt.Fprintf(&b, "Neighbor Noise:   %.1f dBA at %.0f ft property line (limit %.0f dBA)\n",
		eval.Urban.Noise.PropertyLineDBA, eval.Urban.Noise.PropertyLineFt, eval.Urban.Noise.UrbanLimitDBA)
	if !isLocal {
		fmt.Fprintf(&b, "Winter Plume:     ~%.0f ft bare -> ~%.0f ft with %.0f CFM squirrel-cage HV diluter (reheat for 0 ft: %.1f kW)\n",
			eval.Urban.Plume.BarePlumeLengthFt, eval.Urban.Plume.DilutedPlumeLengthFt,
			eval.Urban.Plume.DilutionCFMNeeded, eval.Urban.Plume.DilutionReheatKW)
		fmt.Fprintf(&b, "Bulk Baking Soda: %s\n", eval.Urban.Drain.BulkPackagingLabel)
	}
	if eval.Frugal != nil && eval.Frugal.Enabled {
		fmt.Fprintf(&b, "Local Ceramic:    %s | Draft=%s | Boiler=%s | Pump=%s | Afterburner=%v | Zero-Electricity=%v (%.0f W) | Chimney=%.1f m (%.3f inWC avail vs %.3f inWC req)\n",
			eval.Frugal.RegionLabel, eval.Frugal.DraftMode, eval.Frugal.BoilerSource, eval.Frugal.PumpMode,
			eval.Frugal.AfterburnerEnabled, eval.Frugal.ZeroElectricity, eval.Frugal.PowerWatts,
			eval.Frugal.ChimneyHeightM, eval.Frugal.AvailableDraftInWC, eval.Frugal.RequiredDraftInWC)
		if eval.Frugal.SteamEnabled {
			barFmt := fmt.Sprintf("%.2f barg", eval.Frugal.SteamPressureBar)
			if eval.Frugal.SteamPressureBar < 1.0 {
				barFmt = fmt.Sprintf("%.3f barg", eval.Frugal.SteamPressureBar)
			}
			fmt.Fprintf(&b, "Steam-Jet Ejector: %.0f psig (%s) | Nozzle=%.1f m/s (Mach %.2f, %.2f mm) | Steam=%.1f kg/hr (%.1f kW vs %.1f kW kiln flue waste heat) | Ejector=%.3f inWC (%.1f:1)\n",
				eval.Frugal.SteamPressurePSIG, barFmt, eval.Frugal.SteamNozzleVelMS, eval.Frugal.SteamNozzleMach,
				eval.Frugal.SteamNozzleThroatMM, eval.Frugal.SteamFlowKgHr, eval.Frugal.SteamThermalKW, eval.Frugal.KilnWasteHeatKW,
				eval.Frugal.EjectorDraftInWC, eval.Frugal.EjectorEntrainmentRatio)
		}
		fmt.Fprintf(&b, "Local Cost/Chem:  %s | Alkali=%s (%s): %.2f kg/firing | Capture: %.1f%% HCl / %.0f%% submicron NaCl\n",
			eval.Frugal.LocalCurrencyEstimate, eval.Frugal.AlkaliName, eval.Frugal.AlkaliFormula,
			eval.Frugal.AlkaliKgPerFiring, eval.Frugal.HClRemovalPct, eval.Frugal.SubmicronNaClCapturePct)
	}
	b.WriteString("\n")

	includeDaemon := !isLocal && eval.Project.ControlTier != ControlTierElectromechanicalOnly

	b.WriteString("FILES INCLUDED IN THIS PACKET\n")
	b.WriteString("-----------------------------\n")
	idx := 1
	addEntry := func(name, desc string) {
		fmt.Fprintf(&b, "%-3d %-23s %s\n", idx, name, desc)
		idx++
	}
	addEntry("BUILD_GUIDE.md", "Step-by-step fabrication, assembly & commissioning guide")
	addEntry("OPERATIONS_CHECKLIST.md", "Firing-day safety, draft, recirculation & disposal checklist")
	addEntry("bom_cots.md", "Tailored hardware & materials shopping list (Markdown)")
	addEntry("bom_cots.csv", "Tailored hardware & materials shopping list (Spreadsheet CSV)")
	if !isLocal {
		addEntry("bom_engineered.csv", "Baseline sheet-metal fabrication BOM (Spreadsheet CSV)")
		addEntry("scrubber.stl", "Baseline 4-stage 3D assembly model (millimeters)")
		addEntry("scrubber.dxf", "Baseline 4-stage 2D AutoCAD R12 flat-pattern cut sheets (millimeters)")
	}
	addEntry("shop_plan.svg", "Standalone architectural blueprint schematic (SVG, tailored to active build path)")
	addEntry("shop_plan.json", "Structured Complete Systems Plan (parts, cuts, electrical, plumbing, bracing, acoustics)")
	addEntry("project.json", "Saved studio project settings (re-import into kilnscrub UI/CLI)")
	if includeDaemon {
		addEntry("daemon.json", "Pre-tuned kilnscrub control daemon config (sim or Modbus RS-485)")
	}
	addEntry("README_PACKET.txt", "This overview file")
	b.WriteString("\n")

	if isLocal {
		b.WriteString("NOTE ON TAILORED PACKET CONTENTS (Local Ceramic / Masonry Build):\n")
		b.WriteString("Sheet-metal STL/DXF files (scrubber.stl, scrubber.dxf, bom_engineered.csv) and\n")
		b.WriteString("electric Modbus daemon.json are intentionally omitted because this build uses\n")
		b.WriteString("local firebrick masonry, stoneware Raschig rings, and gravity/steam-jet hardware.\n")
		b.WriteString("Use shop_plan.svg, shop_plan.json, bom_cots.csv, and BUILD_GUIDE.md for layout.\n\n")
		b.WriteString("SAFETY REMINDER (Masonry / Gravity / Certified Steam): Cross-brace the 3.5 m\n")
		b.WriteString("overhead gravity tank stand (200-500 kg wet load), keep >= 36\" clearance from\n")
		b.WriteString("hot flues to combustibles (NFPA 211), NEVER fabricate DIY welded-drum steam\n")
		b.WriteString("boilers, and cool sump liquor <= 140 F & neutralize to pH 6.5-8.5 before disposal.\n")
	} else {
		p := eval.Project
		if p.StageAlignment != StageAlignmentInlineIDBlower ||
			p.PackedBedLayout != PackedBedLayoutSingleColumn ||
			p.VenturiLayout != VenturiLayoutSingleThroat ||
			p.CompactFootprint ||
			p.IsDeluxe() {
			b.WriteString("NOTE ON BASELINE CAD FILES: scrubber.stl and scrubber.dxf represent the baseline\n")
			b.WriteString("inline 4-stage vessel geometry. Refer to shop_plan.svg, shop_plan.json, and\n")
			b.WriteString("BUILD_GUIDE.md for your selected Phase 7-9 options (eductor, Uniseal parallel\n")
			b.WriteString("bundle, mini-venturi manifold, U-turn skid, or Deluxe ANSI flanges/skid).\n\n")
		}
		if !includeDaemon {
			b.WriteString("NOTE ON CONTROLS (Electromechanical Only): daemon.json is omitted because this\n")
			b.WriteString("build uses a 100% hardwired 24VDC safety relay panel with zero software daemon.\n\n")
		}
		sh := eval.Design.Quench.SprayHardware
		fmt.Fprintf(&b, "SAFETY REMINDER (NFPA 86 / IPC 608 / NEC 430): Always install and test the\n")
		fmt.Fprintf(&b, "independent hardwired 200 F snap-disc + %s +\n", sh.FormatSwitchDevice())
		fmt.Fprintf(&b, "24VDC de-energize-to-trip safety relay driving the spring-return fail-open hot-gas\n")
		fmt.Fprintf(&b, "bypass damper (paired with the 200 F / %.2f GPM inline flowmeter software trip),\n", sh.SoftwareTripGPM)
		fmt.Fprintf(&b, "IPC 608 Air Gap/RPZ backflow preventer, and NEC 430.102 lockable sight disconnect\n")
		fmt.Fprintf(&b, "before firing.\n")
	}
	return []byte(b.String())
}

// BuildPacketZip evaluates the project and packages tailored fabrication, shopping,
// guide, schematic SVG, CAD (when applicable), structured shop plan, and control
// configuration files into an in-memory .zip archive.
func (e *Evaluator) BuildPacketZip(project StudioProject) ([]byte, StudioEvaluation, error) {
	eval, err := e.Evaluate(project)
	if err != nil {
		return nil, StudioEvaluation{}, err
	}

	isLocal := eval.Project.IsLocalCeramic()
	includeDaemon := !isLocal && eval.Project.ControlTier != ControlTierElectromechanicalOnly

	bomCOTSCSV, err := e.exporter.FormatBOMCSV(eval.COTS.BOM)
	if err != nil {
		return nil, StudioEvaluation{}, fmt.Errorf("packet format COTS BOM CSV: %w", err)
	}
	bomCOTSMD, err := e.exporter.FormatBOMMarkdown(eval.COTS.BOM)
	if err != nil {
		return nil, StudioEvaluation{}, fmt.Errorf("packet format COTS BOM MD: %w", err)
	}
	shopPlanJSON, err := json.MarshalIndent(eval.ShopPlan, "", "  ")
	if err != nil {
		return nil, StudioEvaluation{}, fmt.Errorf("packet marshal shop_plan.json: %w", err)
	}
	shopPlanJSON = append(shopPlanJSON, '\n')
	shopPlanSVG := RenderShopPlanSVG(eval.ShopPlan)

	projectJSON, err := json.MarshalIndent(eval.Project, "", "  ")
	if err != nil {
		return nil, StudioEvaluation{}, fmt.Errorf("packet marshal project.json: %w", err)
	}
	projectJSON = append(projectJSON, '\n')

	type packetEntry struct {
		name string
		data []byte
	}
	var entries []packetEntry

	if !isLocal {
		stlBytes, err := e.exporter.ExportSTL(eval.Design)
		if err != nil {
			return nil, StudioEvaluation{}, fmt.Errorf("packet export STL: %w", err)
		}
		dxfBytes, err := e.exporter.ExportDXF(eval.Design)
		if err != nil {
			return nil, StudioEvaluation{}, fmt.Errorf("packet export DXF: %w", err)
		}
		engBOM, err := e.exporter.GenerateBOM(eval.Design)
		if err != nil {
			return nil, StudioEvaluation{}, fmt.Errorf("packet generate engineered BOM: %w", err)
		}
		bomEngCSV, err := e.exporter.FormatBOMCSV(engBOM)
		if err != nil {
			return nil, StudioEvaluation{}, fmt.Errorf("packet format engineered BOM CSV: %w", err)
		}
		entries = append(entries,
			packetEntry{name: "scrubber.stl", data: stlBytes},
			packetEntry{name: "scrubber.dxf", data: dxfBytes},
			packetEntry{name: "bom_engineered.csv", data: bomEngCSV},
		)
	}

	entries = append(entries,
		packetEntry{name: "shop_plan.svg", data: shopPlanSVG},
		packetEntry{name: "shop_plan.json", data: shopPlanJSON},
		packetEntry{name: "bom_cots.csv", data: bomCOTSCSV},
		packetEntry{name: "bom_cots.md", data: bomCOTSMD},
		packetEntry{name: "BUILD_GUIDE.md", data: []byte(eval.BuildGuideMD)},
		packetEntry{name: "OPERATIONS_CHECKLIST.md", data: []byte(eval.OperationsChecklistMD)},
		packetEntry{name: "project.json", data: projectJSON},
	)

	if includeDaemon {
		daemonJSON, err := buildDaemonJSON(eval)
		if err != nil {
			return nil, StudioEvaluation{}, fmt.Errorf("packet build daemon.json: %w", err)
		}
		entries = append(entries, packetEntry{name: "daemon.json", data: daemonJSON})
	}
	entries = append(entries, packetEntry{name: "README_PACKET.txt", data: buildPacketReadme(eval)})

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	now := time.Now().UTC()

	for _, entry := range entries {
		hdr := &zip.FileHeader{
			Name:     entry.name,
			Method:   zip.Deflate,
			Modified: now,
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			return nil, StudioEvaluation{}, fmt.Errorf("packet zip create %s: %w", entry.name, err)
		}
		if _, err := w.Write(entry.data); err != nil {
			_ = zw.Close()
			return nil, StudioEvaluation{}, fmt.Errorf("packet zip write %s: %w", entry.name, err)
		}
	}

	if err := zw.Close(); err != nil {
		return nil, StudioEvaluation{}, fmt.Errorf("packet zip close: %w", err)
	}

	return buf.Bytes(), eval, nil
}

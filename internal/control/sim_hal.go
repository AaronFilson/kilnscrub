package control

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// SimHALConfig parameterizes the simulated studio kiln + 4-stage scrubber plant dynamics.
type SimHALConfig struct {
	// NominalInletTemp is the baseline kiln exhaust gas temperature entering the quench tower.
	NominalInletTemp model.Kelvin `json:"nominal_inlet_temp_k"`
	// BaselineQuenchTemp is the adiabatic saturation equilibrium outlet temp at nominal load & flow.
	BaselineQuenchTemp model.Kelvin `json:"baseline_quench_temp_k"`
	// MaxWaterFlowGPM is the full-open (valve=1.0) total quench spray header capacity in GPM.
	MaxWaterFlowGPM float64 `json:"max_water_flow_gpm"`
	// PrimaryUnvalvedFlowGPM is the unvalved primary nozzle flow [GPM] when QuenchSprayMode is
	// "primary_plus_trim" (0 for a single fully-valved header). Total delivered flow at valve
	// position u in [0, 1] is PrimaryUnvalvedFlowGPM + u * (MaxWaterFlowGPM - PrimaryUnvalvedFlowGPM).
	PrimaryUnvalvedFlowGPM float64 `json:"primary_unvalved_flow_gpm,omitempty"`
	// NominalWaterFlowGPM is the steady-state spray flow at NominalInletTemp that maintains BaselineQuenchTemp.
	NominalWaterFlowGPM float64 `json:"nominal_water_flow_gpm"`
	// BlowerMaxSuctionPa is the positive suction magnitude produced at BlowerVFD = 1.0.
	BlowerMaxSuctionPa float64 `json:"blower_max_suction_pa"`
	// BlowerTimeConst is the first-order VFD + blower inertia time constant.
	BlowerTimeConst time.Duration `json:"blower_time_const_ns"`
	// DraftTimeConst is the first-order kiln/duct pressure lag time constant.
	DraftTimeConst time.Duration `json:"draft_time_const_ns"`
	// ValveTimeConst is the first-order quench spray valve actuator time constant.
	ValveTimeConst time.Duration `json:"valve_time_const_ns"`
	// QuenchTimeConst is the first-order thermal time constant of the quench outlet gas.
	QuenchTimeConst time.Duration `json:"quench_time_const_ns"`
	// HeatSensitivityK is the open-loop quench outlet temperature rise per unit normalized inlet heat load increase.
	HeatSensitivityK float64 `json:"heat_sensitivity_k"`
	// CoolingGainKPerGPM is the quench outlet cooling sensitivity in K per GPM of spray water.
	CoolingGainKPerGPM float64 `json:"cooling_gain_k_per_gpm"`
	// DryGasOutletTemp is the equilibrium quench outlet temperature when spray water flow is lost.
	DryGasOutletTemp model.Kelvin `json:"dry_gas_outlet_temp_k"`
	// InitialSumpPH is the starting scrubber sump pH (typically ~8.0 with NaHCO3).
	InitialSumpPH float64 `json:"initial_sump_ph"`
	// DraftNoiseAmplitudePa adds deterministic high-frequency sensor flutter to DraftPa when > 0.
	DraftNoiseAmplitudePa float64 `json:"draft_noise_amplitude_pa"`
	// DraftNoiseFreqHz is the sinusoidal noise frequency in Hz used when DraftNoiseAmplitudePa > 0.
	DraftNoiseFreqHz float64 `json:"draft_noise_freq_hz"`
	// AutoStepInterval, when > 0, causes ApplyCommands to advance the plant physics automatically
	// by this fixed step (useful for real-time Daemon operation). When 0, ApplyCommands uses
	// elapsed wall clock since the last update (clamped) unless Step(dt) is driven explicitly.
	AutoStepInterval time.Duration `json:"auto_step_interval_ns"`
	// KilnInput optionally overrides the reference 24 cu.ft. wood/salt stoichiometry used by the
	// First-Law partial-evaporation quench plant (SolvePartialAdiabaticQuench).
	KilnInput *model.DesignInput `json:"kiln_input,omitempty"`
}

// DefaultSimHALConfig returns physically calibrated dynamics matching model.DefaultControlConfig().
func DefaultSimHALConfig() SimHALConfig {
	return SimHALConfig{
		NominalInletTemp:    model.FahrenheitToKelvin(1800.0), // ~1255.37 K
		BaselineQuenchTemp:  model.FahrenheitToKelvin(188.0),  // ~359.82 K (above 183.9 F adiabatic T_sat at 2400 F)
		MaxWaterFlowGPM:     2.5,
		NominalWaterFlowGPM: 1.0,
		BlowerMaxSuctionPa:  30.0,
		BlowerTimeConst:     400 * time.Millisecond,
		DraftTimeConst:      300 * time.Millisecond,
		ValveTimeConst:      300 * time.Millisecond,
		QuenchTimeConst:     2 * time.Second,
		HeatSensitivityK:    55.0,
		CoolingGainKPerGPM:  22.0,
		DryGasOutletTemp:    model.FahrenheitToKelvin(380.0), // ~466.48 K (> 200 F)
		InitialSumpPH:       8.0,
	}
}

// SimHAL is a thread-safe simulated HardwareHAL modeling kiln firing transients,
// induced-draft blower aerodynamics, quench evaporative cooling, and fault injection hooks.
type SimHAL struct {
	mu  sync.RWMutex
	cfg SimHALConfig

	// Dynamic plant states.
	blowerSpeed      float64
	sprayValvePos    float64
	draftPa          model.Pascal
	quenchInletTemp  model.Kelvin
	quenchOutletTemp model.Kelvin
	waterFlowGPM     float64
	sumpPH           float64
	lastCmd          model.ActuatorCommands

	// Disturbances & timed spikes.
	heatSpikeDeltaK    model.Kelvin
	draftDisturbancePa model.Pascal
	spikeRemaining     time.Duration
	spikePermanent     bool
	simTime            time.Duration
	lastWallUpdate     time.Time
	manualStepping     bool
	clockFn            func() time.Time

	// Fault injection hooks.
	waterLossActive bool
	sensorErr       error
	forceNaN        bool
	staleAge        time.Duration
}

var _ model.HardwareHAL = (*SimHAL)(nil)

// NewSimHAL creates a thread-safe simulated scrubber plant initialized at nominal steady state.
func NewSimHAL(cfg SimHALConfig) *SimHAL {
	if cfg.NominalInletTemp <= 300 {
		cfg = DefaultSimHALConfig()
	}
	if cfg.MaxWaterFlowGPM <= 0 {
		cfg.MaxWaterFlowGPM = 2.5
	}
	if cfg.NominalWaterFlowGPM <= 0 {
		cfg.NominalWaterFlowGPM = 1.0
	}
	if cfg.BlowerMaxSuctionPa <= 0 {
		cfg.BlowerMaxSuctionPa = 30.0
	}
	if cfg.BlowerTimeConst <= 0 {
		cfg.BlowerTimeConst = 400 * time.Millisecond
	}
	if cfg.DraftTimeConst <= 0 {
		cfg.DraftTimeConst = 300 * time.Millisecond
	}
	if cfg.ValveTimeConst <= 0 {
		cfg.ValveTimeConst = 300 * time.Millisecond
	}
	if cfg.QuenchTimeConst <= 0 {
		cfg.QuenchTimeConst = 2 * time.Second
	}
	if cfg.DryGasOutletTemp <= cfg.BaselineQuenchTemp {
		cfg.DryGasOutletTemp = model.FahrenheitToKelvin(380.0)
	}
	if cfg.InitialSumpPH == 0 {
		cfg.InitialSumpPH = 8.0
	}

	initBlower := math.Abs(float64(model.InWCToPascal(-0.05))) / cfg.BlowerMaxSuctionPa
	if initBlower > 1.0 {
		initBlower = 1.0
	}
	initValve := 0.5
	trimSpan := cfg.MaxWaterFlowGPM - cfg.PrimaryUnvalvedFlowGPM
	if trimSpan > 1e-6 {
		initValve = (cfg.NominalWaterFlowGPM - cfg.PrimaryUnvalvedFlowGPM) / trimSpan
	} else if cfg.MaxWaterFlowGPM > 0 {
		initValve = cfg.NominalWaterFlowGPM / cfg.MaxWaterFlowGPM
	}
	if initValve < 0 {
		initValve = 0
	} else if initValve > 1.0 {
		initValve = 1.0
	}
	initDraft := model.Pascal(-cfg.BlowerMaxSuctionPa * initBlower)
	initOutTemp := solveSimQuenchEquilibriumTemp(cfg, cfg.NominalInletTemp, cfg.NominalWaterFlowGPM)

	return &SimHAL{
		cfg:              cfg,
		blowerSpeed:      initBlower,
		sprayValvePos:    initValve,
		draftPa:          initDraft,
		quenchInletTemp:  cfg.NominalInletTemp,
		quenchOutletTemp: initOutTemp,
		waterFlowGPM:     cfg.NominalWaterFlowGPM,
		sumpPH:           cfg.InitialSumpPH,
		lastCmd: model.ActuatorCommands{
			BlowerVFD:        initBlower,
			QuenchSprayValve: initValve,
		},
		clockFn: time.Now,
	}
}

// SetManualStepping toggles explicit Step(dt) mode (disabling automatic wall-clock stepping in ApplyCommands).
func (s *SimHAL) SetManualStepping(manual bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.manualStepping = manual
}

// SetClock overrides the wall clock used for SensorReadings.Timestamp (useful in deterministic tests).
func (s *SimHAL) SetClock(fn func() time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fn == nil {
		s.clockFn = time.Now
		return
	}
	s.clockFn = fn
}

// SetDraftNoise configures deterministic sinusoidal sensor noise on DraftPa.
func (s *SimHAL) SetDraftNoise(amplitudePa, freqHz float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.DraftNoiseAmplitudePa = amplitudePa
	s.cfg.DraftNoiseFreqHz = freqHz
}

// InjectHeatSpike simulates a wood-stoking thermal and positive-pressure puff disturbance.
// If duration <= 0, the disturbance persists until ClearHeatSpike() is called.
func (s *SimHAL) InjectHeatSpike(deltaInletTempK model.Kelvin, draftPulsePa model.Pascal, duration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heatSpikeDeltaK = deltaInletTempK
	s.draftDisturbancePa = draftPulsePa
	if duration <= 0 {
		s.spikePermanent = true
		s.spikeRemaining = 0
	} else {
		s.spikePermanent = false
		s.spikeRemaining = duration
	}
}

// ClearHeatSpike removes any active heat/draft stoking disturbance.
func (s *SimHAL) ClearHeatSpike() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heatSpikeDeltaK = 0
	s.draftDisturbancePa = 0
	s.spikePermanent = false
	s.spikeRemaining = 0
}

func (s *SimHAL) flowForValvePosLocked(pos float64) float64 {
	if s.cfg.PrimaryUnvalvedFlowGPM <= 0 {
		return pos * s.cfg.MaxWaterFlowGPM
	}
	trimSpan := math.Max(0, s.cfg.MaxWaterFlowGPM-s.cfg.PrimaryUnvalvedFlowGPM)
	return s.cfg.PrimaryUnvalvedFlowGPM + pos*trimSpan
}

// InjectWaterLoss simulates quench supply water loss (true) or restoration (false).
func (s *SimHAL) InjectWaterLoss(active bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.waterLossActive = active
	if active {
		s.waterFlowGPM = 0
	} else {
		s.waterFlowGPM = s.flowForValvePosLocked(s.sprayValvePos)
	}
}

// InjectSensorError causes ReadSensors to return err (pass nil to clear).
func (s *SimHAL) InjectSensorError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sensorErr = err
}

// InjectNaNReading causes ReadSensors to emit NaN for QuenchOutletTemp when active.
func (s *SimHAL) InjectNaNReading(active bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forceNaN = active
}

// InjectStaleTimestamp offsets SensorReadings.Timestamp backwards by age (pass 0 to clear).
func (s *SimHAL) InjectStaleTimestamp(age time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.staleAge = age
}

// SetSumpPH sets the simulated scrubber sump pH reading.
func (s *SimHAL) SetSumpPH(ph float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sumpPH = ph
}

// SetQuenchOutletTemp directly sets the simulated quench outlet temperature (for fault-injection tests).
func (s *SimHAL) SetQuenchOutletTemp(t model.Kelvin) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.quenchOutletTemp = t
}

// SetDraftPa directly sets the simulated kiln draft pressure in Pascals (for fault-injection tests).
func (s *SimHAL) SetDraftPa(p model.Pascal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draftPa = p
}

// ClearAllFaults resets all active simulated faults and disturbances back to healthy operating
// values so an operator can cleanly reset a tripped interlock after recovery.
func (s *SimHAL) ClearAllFaults() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.heatSpikeDeltaK = 0
	s.draftDisturbancePa = 0
	s.spikePermanent = false
	s.spikeRemaining = 0
	s.waterLossActive = false
	restoredFlow := s.flowForValvePosLocked(s.sprayValvePos)
	if restoredFlow < s.cfg.NominalWaterFlowGPM {
		restoredFlow = s.cfg.NominalWaterFlowGPM
	}
	s.waterFlowGPM = restoredFlow
	s.sensorErr = nil
	s.forceNaN = false
	s.staleAge = 0
	s.sumpPH = s.cfg.InitialSumpPH
	if s.quenchOutletTemp >= model.FahrenheitToKelvin(199.0) {
		s.quenchOutletTemp = s.cfg.BaselineQuenchTemp
	}
}

// InjectFault executes a named interactive simulation fault action for live UI/API control.
// Supported actions:
//   - "heat_spike": injects a wood-stoking thermal + positive-draft pulse (optional value in delta deg F)
//   - "clear_heat_spike": clears an active heat spike
//   - "water_loss": simulates quench water supply loss
//   - "clear_water_loss": restores quench water supply
//   - "sensor_fault": injects a simulated sensor communication error
//   - "clear_sensor_fault": clears sensor communication, NaN, and stale-timestamp faults
//   - "sump_ph": sets simulated sump pH (defaults to 5.8 if value <= 0)
//   - "clear_all": clears all active faults and restores healthy nominal sensor values
func (s *SimHAL) InjectFault(action string, value float64) error {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "heat_spike":
		deltaK := model.Kelvin(333.33) // ~600 F wood-stoking inlet surge
		if isFinite(value) && value > 0 {
			deltaK = model.Kelvin(clampFloat(value*5.0/9.0, 50.0, 800.0))
		}
		s.InjectHeatSpike(deltaK, model.Pascal(8.0), 15*time.Second)
		return nil
	case "clear_heat_spike":
		s.ClearHeatSpike()
		return nil
	case "water_loss":
		s.InjectWaterLoss(true)
		return nil
	case "clear_water_loss":
		s.InjectWaterLoss(false)
		return nil
	case "sensor_fault":
		s.InjectSensorError(errors.New("simulated sensor communication fault"))
		return nil
	case "clear_sensor_fault":
		s.InjectSensorError(nil)
		s.InjectNaNReading(false)
		s.InjectStaleTimestamp(0)
		return nil
	case "sump_ph":
		ph := value
		if ph == 0 {
			ph = 5.8
		}
		if !isFinite(ph) || ph < 0 || ph > 14.0 {
			return fmt.Errorf("sump_ph value must be finite and in [0, 14], got %v", value)
		}
		s.SetSumpPH(ph)
		return nil
	case "clear_all":
		s.ClearAllFaults()
		return nil
	default:
		return fmt.Errorf("unknown fault injection action %q", action)
	}
}

// LastCommands returns the most recent ActuatorCommands applied to SimHAL.
func (s *SimHAL) LastCommands() model.ActuatorCommands {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastCmd
}

// ReadSensors implements model.HardwareHAL.
func (s *SimHAL) ReadSensors(ctx context.Context) (model.SensorReadings, error) {
	if err := ctx.Err(); err != nil {
		return model.SensorReadings{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.sensorErr != nil {
		return model.SensorReadings{}, s.sensorErr
	}

	draft := s.draftPa
	if s.cfg.DraftNoiseAmplitudePa > 0 && s.cfg.DraftNoiseFreqHz > 0 {
		noise := s.cfg.DraftNoiseAmplitudePa * math.Sin(2.0*math.Pi*s.cfg.DraftNoiseFreqHz*s.simTime.Seconds())
		draft += model.Pascal(noise)
	}

	outTemp := s.quenchOutletTemp
	if s.forceNaN {
		outTemp = model.Kelvin(math.NaN())
	}

	ts := s.clockFn()
	if s.staleAge > 0 {
		ts = ts.Add(-s.staleAge)
	}

	waterFlowM3s := model.GPMToCubicMetersPerSec(s.waterFlowGPM)

	return model.SensorReadings{
		DraftPa:             draft,
		DraftInWC:           draft.InWC(),
		QuenchInletTemp:     s.quenchInletTemp,
		QuenchOutletTemp:    outTemp,
		WaterFlow:           waterFlowM3s,
		WaterFlowGPM:        s.waterFlowGPM,
		SumpPH:              s.sumpPH,
		BlowerSpeedFraction: s.blowerSpeed,
		Timestamp:           ts,
	}, nil
}

// ApplyCommands implements model.HardwareHAL.
func (s *SimHAL) ApplyCommands(ctx context.Context, cmd model.ActuatorCommands) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastCmd = cmd

	if s.manualStepping {
		return nil
	}

	var dt time.Duration
	if s.cfg.AutoStepInterval > 0 {
		dt = s.cfg.AutoStepInterval
	} else {
		now := s.clockFn()
		if !s.lastWallUpdate.IsZero() {
			dt = now.Sub(s.lastWallUpdate)
			if dt < 0 {
				dt = 0
			}
			if dt > time.Second {
				dt = time.Second
			}
		} else {
			dt = 100 * time.Millisecond
		}
		s.lastWallUpdate = now
	}

	if dt > 0 {
		s.stepLocked(dt)
	}
	return nil
}

// Step advances the simulated kiln and scrubber dynamics by dt.
func (s *SimHAL) Step(dt time.Duration) {
	if dt <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stepLocked(dt)
}

func (s *SimHAL) stepLocked(dt time.Duration) {
	dtSec := dt.Seconds()
	s.simTime += dt

	// Expire timed wood-stoking disturbances.
	activeHeatSpike := s.heatSpikeDeltaK
	activeDraftPulse := s.draftDisturbancePa
	if !s.spikePermanent && s.spikeRemaining > 0 {
		if dt >= s.spikeRemaining {
			s.spikeRemaining = 0
			s.heatSpikeDeltaK = 0
			s.draftDisturbancePa = 0
		} else {
			s.spikeRemaining -= dt
		}
	}

	// Clamp commanded actuator targets to [0, 1].
	targetBlower := clampFloat(s.lastCmd.BlowerVFD, 0, 1)
	targetValve := clampFloat(s.lastCmd.QuenchSprayValve, 0, 1)

	// 1. Actuator first-order lags.
	alphaBlower := expAlpha(dtSec, s.cfg.BlowerTimeConst.Seconds())
	s.blowerSpeed += alphaBlower * (targetBlower - s.blowerSpeed)

	alphaValve := expAlpha(dtSec, s.cfg.ValveTimeConst.Seconds())
	s.sprayValvePos += alphaValve * (targetValve - s.sprayValvePos)

	// 2. Water flow responds to spray valve unless water supply is lost.
	if s.waterLossActive {
		s.waterFlowGPM = 0
	} else {
		s.waterFlowGPM = s.flowForValvePosLocked(s.sprayValvePos)
	}

	// 3. Kiln draft dynamics: higher blower speed produces more negative draft (suction).
	// When the fail-safe bypass damper is open, blower suction is isolated from the kiln.
	effectiveSuction := s.cfg.BlowerMaxSuctionPa * s.blowerSpeed
	if s.lastCmd.BypassDamperOpen {
		effectiveSuction = 0
	}
	targetDraftPa := float64(activeDraftPulse) - effectiveSuction
	alphaDraft := expAlpha(dtSec, s.cfg.DraftTimeConst.Seconds())
	s.draftPa = model.Pascal(float64(s.draftPa) + alphaDraft*(targetDraftPa-float64(s.draftPa)))

	// 4. First-Law partial-evaporation quench thermal dynamics (SolvePartialAdiabaticQuench):
	// Flat at adiabatic saturation T_sat when supplied spray meets or exceeds saturation evaporation
	// demand, and rising steeply along the NIST Shomate enthalpy balance below 100% demand.
	s.quenchInletTemp = s.cfg.NominalInletTemp + activeHeatSpike
	var targetOutTemp float64
	if s.waterLossActive || s.waterFlowGPM <= 0.005 {
		targetOutTemp = float64(s.cfg.DryGasOutletTemp)
	} else {
		eqTemp := solveSimQuenchEquilibriumTemp(s.cfg, s.quenchInletTemp, s.waterFlowGPM)
		targetOutTemp = clampFloat(float64(eqTemp), 273.25, float64(s.cfg.DryGasOutletTemp))
	}
	alphaQuench := expAlpha(dtSec, s.cfg.QuenchTimeConst.Seconds())
	s.quenchOutletTemp = model.Kelvin(float64(s.quenchOutletTemp) + alphaQuench*(targetOutTemp-float64(s.quenchOutletTemp)))
}

// refFlashoverThresholdK is 2400 F (1588.71 K); severe runaway firebox flashovers above 2400 F
// surge pyrolysis gas molar throughput super-linearly ~ (T_in / T_ref)^3.
var refFlashoverThresholdK = float64(model.FahrenheitToKelvin(2400.0))

func solveSimQuenchEquilibriumTemp(cfg SimHALConfig, inletTempK model.Kelvin, waterFlowGPM float64) model.Kelvin {
	baseIn := model.DefaultSaltKilnInput()
	if cfg.KilnInput != nil {
		baseIn = *cfg.KilnInput
	}
	if baseIn.AmbientPressurePa <= 0 {
		baseIn.AmbientPressurePa = model.StandardPressurePa
	}
	if baseIn.AmbientTempK <= 200 {
		baseIn.AmbientTempK = model.CelsiusToKelvin(20.0)
	}
	if baseIn.SprayWaterTempK <= 273.15 {
		baseIn.SprayWaterTempK = model.CelsiusToKelvin(20.0)
	}

	clampedInletK := clampFloat(float64(inletTempK), float64(baseIn.SprayWaterTempK)+15.0, 2480.0)
	baseIn.PeakExitTempF = model.Kelvin(clampedInletK).Fahrenheit()

	inletGas, err := scrubber.ComputeInletFlueGas(baseIn)
	if err != nil {
		return cfg.BaselineQuenchTemp
	}
	inletGas.Temperature = model.Kelvin(clampedInletK)
	if float64(inletTempK) > refFlashoverThresholdK {
		surgeRatio := float64(inletTempK) / refFlashoverThresholdK
		inletGas.MolarFlowMolPerSec *= surgeRatio * surgeRatio * surgeRatio
	}
	if err := thermo.PopulateGasProperties(&inletGas); err != nil {
		return cfg.BaselineQuenchTemp
	}

	_, satRes, err := thermo.SolveAdiabaticQuench(inletGas, baseIn.SprayWaterTempK, baseIn.AmbientPressurePa)
	if err != nil || satRes.EvaporatedWaterGPM <= 0 {
		return cfg.BaselineQuenchTemp
	}
	evapFrac := waterFlowGPM / satRes.EvaporatedWaterGPM
	_, tOut, err := thermo.SolvePartialAdiabaticQuench(inletGas, baseIn.SprayWaterTempK, baseIn.AmbientPressurePa, evapFrac)
	if err != nil {
		return satRes.AdiabaticSatTemp
	}
	return tOut
}

func expAlpha(dtSec, tauSec float64) float64 {
	if tauSec <= 0 {
		return 1.0
	}
	return 1.0 - math.Exp(-dtSec/tauSec)
}

func clampFloat(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

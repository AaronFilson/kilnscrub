package control

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"go.einride.tech/pid"

	"github.com/AaronFilson/kilnscrub/pkg/model"
)

// Controller operating states reported in model.ControlStatus.State.
const (
	StateNormal  = "NORMAL"
	StateWarning = "WARNING"
	StateTripped = "TRIPPED"
)

// Controller implements dual closed-loop PID control (induced-draft blower VFD and quench spray
// valve) with low-pass draft filtering and fail-safe interlock enforcement.
//
// Direct-acting sign convention:
// go.einride.tech/pid computes e = ReferenceSignal - ActualSignal. Both kiln draft control
// (higher/less-negative pressure -> increase blower VFD) and quench cooling (higher outlet
// temperature -> increase spray valve) are direct-acting (PV - SP). Therefore both loops pass
// ReferenceSignal = actual (PV) and ActualSignal = setpoint (SP) so positive gains in
// model.DefaultControlConfig() produce negative feedback rather than runaway.
type Controller struct {
	tickMu         sync.Mutex
	mu             sync.RWMutex
	cfg            model.ControlConfig
	draftFilter    *DraftFilter
	interlock      *Interlock
	draftPID       pid.AntiWindupController
	quenchPID      pid.AntiWindupController
	draftBias      float64
	quenchBias     float64
	stokeHold      bool
	heldBlowerVFD  float64
	hasLastHealthy bool
	lastHealthyVFD float64
	status         model.ControlStatus
	phWarning      bool
	phWarningMsg   string
	lossOfDraftDur time.Duration
}

// NewController validates cfg and builds a ready-to-run closed-loop scrubber controller.
func NewController(cfg model.ControlConfig) (*Controller, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid control config: %w", err)
	}

	draftFilter, err := NewDraftFilter(cfg.DraftFilterCutoffHz, cfg.LoopInterval)
	if err != nil {
		return nil, err
	}

	interlock, err := NewInterlock(cfg.Safety)
	if err != nil {
		return nil, err
	}
	if err := interlock.BindLatchFile(cfg.LatchStatePath); err != nil {
		return nil, err
	}

	// Nominal operating biases placed inside (MinOutput, MaxOutput) so both positive and
	// negative errors immediately produce symmetric proportional action without startup dip.
	draftBias := cfg.DraftPID.MinOutput + 0.30*(cfg.DraftPID.MaxOutput-cfg.DraftPID.MinOutput)
	quenchBias := computeQuenchBias(cfg)

	initStatus := model.ControlStatus{
		State: StateNormal,
	}
	if ilSt := interlock.State(); ilSt.BypassDamperOpen {
		initStatus = model.ControlStatus{
			State:           StateTripped,
			InterlockActive: true,
			Commands: model.ActuatorCommands{
				BlowerVFD:        0.0,
				QuenchSprayValve: cfg.QuenchPID.MaxOutput,
				BypassDamperOpen: true,
				AlarmLatched:     true,
				TripReason:       ilSt.TripReason,
			},
		}
	}

	c := &Controller{
		cfg:         cfg,
		draftFilter: draftFilter,
		interlock:   interlock,
		draftPID:    newAntiWindupPID(cfg.DraftPID),
		quenchPID:   newAntiWindupPID(cfg.QuenchPID),
		draftBias:   draftBias,
		quenchBias:  quenchBias,
		status:      initStatus,
	}
	return c, nil
}

func computeQuenchBias(cfg model.ControlConfig) float64 {
	defaultBias := cfg.QuenchPID.MinOutput + 0.30*(cfg.QuenchPID.MaxOutput-cfg.QuenchPID.MinOutput)
	if cfg.DesignEvaporationGPM <= 0 || cfg.HeaderCapacityGPM <= 0 {
		return defaultBias
	}
	if cfg.QuenchSprayMode == model.QuenchSprayFixedOpenLoop {
		return cfg.QuenchPID.MaxOutput
	}
	trimSpan := cfg.HeaderCapacityGPM - cfg.PrimaryUnvalvedGPM
	if trimSpan <= 1e-6 {
		return cfg.QuenchPID.MaxOutput
	}
	// Target steady flow >= QuenchBaselineOversprayRatio (1.80x) * DesignEvaporationGPM at T_sat,
	// compensating for the sub-threshold negative proportional offset at T_sat < QuenchSetpoint.
	targetSteadyGPM := math.Max(cfg.FloorFlowGPM()+0.03, model.QuenchBaselineOversprayRatio*cfg.DesignEvaporationGPM)
	tSatK := cfg.DesignAdiabaticSatTempK
	if tSatK <= 273.15 {
		tSatK = cfg.QuenchSetpoint - model.Kelvin(4.0*5.0/9.0)
	}
	subErrK := math.Min(0, float64(tSatK-cfg.QuenchSetpoint))
	subOffset := cfg.QuenchPID.Kp * quenchSubThresholdTrimFrac * subErrK // <= 0
	neededCmd := (targetSteadyGPM-cfg.PrimaryUnvalvedGPM)/trimSpan - subOffset
	if neededCmd < defaultBias {
		neededCmd = defaultBias
	}
	maxBias := math.Min(cfg.QuenchPID.MaxOutput, 0.82)
	if neededCmd > maxBias {
		neededCmd = maxBias
	}
	return clampOutput(neededCmd, cfg.QuenchPID.MinOutput, cfg.QuenchPID.MaxOutput, defaultBias)
}

func newAntiWindupPID(g model.PIDGains) pid.AntiWindupController {
	return pid.AntiWindupController{
		Config: pid.AntiWindupControllerConfig{
			ProportionalGain:    g.Kp,
			IntegralGain:        g.Ki,
			DerivativeGain:      g.Kd,
			AntiWindUpGain:      g.AntiWindUpGain,
			LowPassTimeConstant: g.DerivativeFilterTimeConst,
			MinOutput:           g.MinOutput,
			MaxOutput:           g.MaxOutput,
		},
	}
}

// quenchSubThresholdTrimFrac scales sub-setpoint proportional trim so baseline adiabatic
// saturation (T_sat ~ 177-184 F < 188 F setpoint) stays stably above evaporation without
// decaying to MinOutput, while maintaining smooth continuity at e = 0.
const quenchSubThresholdTrimFrac = 0.15

func (c *Controller) stepQuenchOverrideLocked(outletTemp model.Kelvin, dt time.Duration) float64 {
	pv := float64(outletTemp)
	sp := float64(c.cfg.QuenchSetpoint)
	if !isFinite(pv) || !isFinite(sp) {
		return clampOutput(c.quenchPID.State.ControlSignal, c.cfg.QuenchPID.MinOutput, c.cfg.QuenchPID.MaxOutput, c.quenchBias)
	}

	dtSec := dt.Seconds()
	g := c.cfg.QuenchPID
	e := pv - sp

	tauSec := g.DerivativeFilterTimeConst.Seconds()
	if tauSec <= 0 {
		tauSec = 0.5
	}
	dFiltered := ((1.0/tauSec)*(e-c.quenchPID.State.ControlError) + c.quenchPID.State.ControlErrorDerivative) / (dtSec/tauSec + 1.0)

	integral := c.quenchPID.State.ControlErrorIntegral + c.quenchPID.State.ControlErrorIntegrand*dtSec
	if integral < 0 {
		integral = 0
	}

	effKp := g.Kp
	if e < 0 {
		effKp = g.Kp * quenchSubThresholdTrimFrac
	}

	uUnsat := effKp*e + g.Ki*integral + g.Kd*dFiltered + c.quenchBias
	uSat := clampOutput(uUnsat, g.MinOutput, g.MaxOutput, c.quenchBias)

	integrand := e + g.AntiWindUpGain*(uSat-uUnsat)
	if integral <= 0 && integrand < 0 {
		integral = 0
		integrand = 0
	}

	c.quenchPID.State.ControlError = e
	c.quenchPID.State.ControlErrorDerivative = dFiltered
	c.quenchPID.State.ControlErrorIntegral = integral
	c.quenchPID.State.ControlErrorIntegrand = integrand
	c.quenchPID.State.UnsaturatedControlSignal = uUnsat
	c.quenchPID.State.ControlSignal = uSat
	return uSat
}

// Step executes a single deterministic control calculation from a sensor snapshot and optional
// read error, updating internal filter, interlock, PID, and status state.
func (c *Controller) Step(readings model.SensorReadings, readErr error, dt time.Duration, now time.Time) model.ActuatorCommands {
	if now.IsZero() {
		now = time.Now()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if dt <= 0 {
		dt = c.cfg.LoopInterval
	}

	// 1. Evaluate fail-safe interlock on raw sensor readings first.
	ilState := c.interlock.EvaluateWithOptions(readings, readErr, now, c.stokeHold)
	c.phWarning = ilState.PHWarning
	c.phWarningMsg = ilState.PHWarningDetail

	// 2. Update filtered draft only when raw draft reading is valid.
	var filteredDraft model.Pascal
	if readErr == nil && isFinite(float64(readings.DraftPa)) {
		filteredDraft = c.draftFilter.UpdateWithDT(readings.DraftPa, dt)
	} else {
		filteredDraft = c.draftFilter.Value()
	}

	// 3. Enforce fail-safe outputs whenever the interlock is latched.
	var cmd model.ActuatorCommands
	if ilState.BypassDamperOpen {
		// Prevent integrator windup while tripped.
		c.draftPID.Reset()
		c.quenchPID.Reset()
		c.lossOfDraftDur = 0
		cmd = model.ActuatorCommands{
			BlowerVFD:        0.0,                       // Shut down ID blower to isolate downstream CPVC/PP
			QuenchSprayValve: c.cfg.QuenchPID.MaxOutput, // Full spray cooling fail-safe
			BypassDamperOpen: true,
			AlarmLatched:     true,
			StokeHoldActive:  c.stokeHold,
			TripReason:       ilState.TripReason,
		}
		c.status = model.ControlStatus{
			State:             StateTripped,
			FilteredDraftPa:   sanitizePascal(filteredDraft),
			FilteredDraftInWC: sanitizeFloat(filteredDraft.InWC()),
			Readings:          sanitizeReadings(readings),
			Commands:          cmd,
			InterlockActive:   true,
			StokeHoldActive:   c.stokeHold,
			LatchPersistError: ilState.LatchPersistError,
			UpdatedAt:         now,
		}
		return cmd
	}

	// 4. Direct-acting draft PID + Stage 1 quench feedforward overspray with zero-negative-windup
	// high-temperature override (Santoleri et al. 2000, Ch. 9; Astrom & Murray 2008, Ch. 11):
	//   - Below QuenchSetpoint (e.g. normal adiabatic saturation T_sat = 183.9 F < 188.0 F), an
	//     adiabatic spray quench cannot cool gas below T_sat; integrating negative error would
	//     starve the tower to MinOutput and store deep negative windup. Therefore the quench
	//     integrator is clamped >= 0 (never winds negatively below setpoint) while gentle
	//     sub-threshold proportional trim holds baseline overspray safely above evaporation.
	//   - Above QuenchSetpoint (partial water deficit or thermal surge toward the 200 F CPVC
	//     limit), full proportional + positive-integral + derivative override acts immediately on
	//     the first control tick.
	var blowerOut float64
	if c.stokeHold {
		c.draftPID.Reset()
		blowerOut = clampOutput(c.heldBlowerVFD, c.cfg.DraftPID.MinOutput, c.cfg.DraftPID.MaxOutput, c.draftBias)
	} else {
		c.draftPID.Update(pid.AntiWindupControllerInput{
			ReferenceSignal:   float64(filteredDraft),
			ActualSignal:      float64(c.cfg.TargetDraftPa),
			FeedForwardSignal: c.draftBias,
			SamplingInterval:  dt,
		})
		blowerOut = clampOutput(c.draftPID.State.ControlSignal, c.cfg.DraftPID.MinOutput, c.cfg.DraftPID.MaxOutput, c.draftBias)
		c.lastHealthyVFD = blowerOut
		c.hasLastHealthy = true
	}

	valveOut := c.stepQuenchOverrideLocked(readings.QuenchOutletTemp, dt)
	ffBoost, lowSprayMargin := c.evaluateQuenchFlowMarginLocked(readings)
	if ffBoost > 0 {
		valveOut = clampOutput(valveOut+ffBoost, c.cfg.QuenchPID.MinOutput, c.cfg.QuenchPID.MaxOutput, c.quenchBias)
	}

	cmd = model.ActuatorCommands{
		BlowerVFD:        blowerOut,
		QuenchSprayValve: valveOut,
		BypassDamperOpen: false,
		AlarmLatched:     false,
		StokeHoldActive:  c.stokeHold,
		TripReason:       model.TripNone,
	}

	var warnReasons []string
	if ilState.PHWarning {
		warnReasons = append(warnReasons, model.WarnSumpPH)
	}
	if lowSprayMargin {
		warnReasons = append(warnReasons, model.WarnLowSprayMargin)
	}
	if ilState.LatchPersistError != "" {
		warnReasons = append(warnReasons, model.WarnLatchPersist)
	}

	// Sustained loss-of-draft alarm (D3 / F24): when filtered kiln pressure remains non-negative
	// (>= 0 Pa, zero suction / positive firebox pressure) despite the ID blower running at full
	// output (>= MaxOutput - 0.01) for >= 15 s (or >= 60 s during StokeHold), raise StateWarning
	// (LOSS_OF_DRAFT) while KEEPING BlowerVFD = 100% and quench active — NEVER stopping the ID fan
	// on positive firebox pressure!
	if readErr == nil && float64(filteredDraft) >= 0 && blowerOut >= c.cfg.DraftPID.MaxOutput-0.01 {
		c.lossOfDraftDur += dt
		delay := c.cfg.Safety.LossOfDraftDelay
		if delay <= 0 {
			delay = 15 * time.Second
		}
		if c.stokeHold && delay < 60*time.Second {
			delay = 60 * time.Second
		}
		if c.lossOfDraftDur >= delay {
			warnReasons = append(warnReasons, model.WarnLossOfDraft)
		}
	} else {
		c.lossOfDraftDur = 0
	}

	state := StateNormal
	primaryWarn := ""
	if len(warnReasons) > 0 {
		state = StateWarning
		primaryWarn = warnReasons[0]
	}

	c.status = model.ControlStatus{
		State:             state,
		WarningReason:     primaryWarn,
		WarningReasons:    warnReasons,
		FilteredDraftPa:   filteredDraft,
		FilteredDraftInWC: filteredDraft.InWC(),
		Readings:          readings,
		Commands:          cmd,
		InterlockActive:   false,
		StokeHoldActive:   c.stokeHold,
		LatchPersistError: ilState.LatchPersistError,
		UpdatedAt:         now,
	}
	return cmd
}

// evaluateQuenchFlowMarginLocked provides tick-1 predictive feedforward action and early warning
// before adiabatic quench outlet temperature leaves T_sat (F21):
//   - Estimates required evaporation demand Q_req = Q_evap,design * max(1.0, (T_in - T_sat)/(T_in,design - T_sat))
//     (floored at 1.0x peak design demand so cold tramp-air drops in T_in during wood stoking never lower protection).
//   - Responds immediately on tick 1 when measured WaterFlow drops below 1.25 * Q_req or when QuenchInletTemp surges.
func (c *Controller) evaluateQuenchFlowMarginLocked(readings model.SensorReadings) (ffBoost float64, lowMargin bool) {
	evapDesign := c.cfg.DesignEvaporationGPM
	if evapDesign <= 0 {
		return 0, false
	}
	tSatK := float64(c.cfg.DesignAdiabaticSatTempK)
	if tSatK <= 273.15 {
		tSatK = float64(c.cfg.QuenchSetpoint) - (4.0 * 5.0 / 9.0)
	}
	tInDesignK := float64(c.cfg.DesignInletTempK)
	if tInDesignK <= tSatK+20.0 {
		tInDesignK = float64(model.FahrenheitToKelvin(2400.0))
	}
	thermalMult := 1.0
	tInMeasK := float64(readings.QuenchInletTemp)
	if isFinite(tInMeasK) && tInMeasK > tInDesignK {
		denom := math.Max(50.0, tInDesignK-tSatK)
		surgeRatio := tInMeasK / math.Max(tInDesignK, 300.0)
		thermalMult = math.Max(1.0, ((tInMeasK-tSatK)/denom)*surgeRatio*surgeRatio*surgeRatio)
		ffBoost += 2.5 * (thermalMult - 1.0)
	}
	reqEvapGPM := evapDesign * thermalMult
	marginThresholdGPM := 1.25 * reqEvapGPM

	measFlowGPM := readings.WaterFlowGPM
	if (!isFinite(measFlowGPM) || measFlowGPM <= 0) && isFinite(float64(readings.WaterFlow)) && readings.WaterFlow > 0 {
		measFlowGPM = readings.WaterFlow.GPM()
	}
	if isFinite(measFlowGPM) && measFlowGPM > 0 && measFlowGPM < marginThresholdGPM {
		lowMargin = true
		deficitFrac := (marginThresholdGPM - measFlowGPM) / math.Max(marginThresholdGPM, 1e-6)
		ffBoost += math.Max(0.20, 1.5*deficitFrac)
	} else if thermalMult > 1.05 {
		lowMargin = true
	}
	if ffBoost > 1.0 {
		ffBoost = 1.0
	}
	return ffBoost, lowMargin
}

// FailSafeCommand returns the fail-safe actuator command (blower stopped, full quench spray,
// bypass damper open, alarm latched) for emergency trip or daemon shutdown.
func (c *Controller) FailSafeCommand(reason string) model.ActuatorCommands {
	c.mu.RLock()
	maxSpray := c.cfg.QuenchPID.MaxOutput
	c.mu.RUnlock()
	if reason == "" {
		reason = model.TripSensorFault
	}
	return model.ActuatorCommands{
		BlowerVFD:        0.0,
		QuenchSprayValve: maxSpray,
		BypassDamperOpen: true,
		AlarmLatched:     true,
		TripReason:       reason,
	}
}

// Tick reads sensors from hal, runs Step, and applies the resulting ActuatorCommands to hal.
// Even when ReadSensors or ApplyCommands fails, Tick latches TripSensorFault and attempts
// to drive fail-safe commands to hal before returning the status and any HAL error.
func (c *Controller) Tick(ctx context.Context, hal model.HardwareHAL, dt time.Duration) (model.ControlStatus, error) {
	if hal == nil {
		return model.ControlStatus{}, fmt.Errorf("hardware HAL is nil")
	}

	c.tickMu.Lock()
	defer c.tickMu.Unlock()

	readings, readErr := hal.ReadSensors(ctx)
	if readErr != nil && ctx != nil && ctx.Err() != nil &&
		(errors.Is(readErr, context.Canceled) || errors.Is(readErr, context.DeadlineExceeded)) {
		return c.Status(), readErr
	}
	now := time.Now()
	cmd := c.Step(readings, readErr, dt, now)
	applyErr := hal.ApplyCommands(ctx, cmd)

	// If writing commands to hardware failed (e.g. RS-485 bus/VFD write failure),
	// ALWAYS trip/keep faultActive = true so ResetInterlock() is blocked while actuators
	// remain unreachable, and issue a secondary fail-safe write if we hadn't already tripped.
	if applyErr != nil &&
		!(ctx != nil && ctx.Err() != nil && (errors.Is(applyErr, context.Canceled) || errors.Is(applyErr, context.DeadlineExceeded))) {
		c.mu.Lock()
		ilState := c.interlock.Trip(model.TripSensorFault)
		c.draftPID.Reset()
		c.quenchPID.Reset()
		failCmd := model.ActuatorCommands{
			BlowerVFD:        0.0,
			QuenchSprayValve: c.cfg.QuenchPID.MaxOutput,
			BypassDamperOpen: true,
			AlarmLatched:     true,
			TripReason:       ilState.TripReason,
		}
		c.status.State = StateTripped
		c.status.Commands = failCmd
		c.status.InterlockActive = true
		c.status.LatchPersistError = ilState.LatchPersistError
		c.status.UpdatedAt = now
		c.mu.Unlock()

		if !cmd.BypassDamperOpen {
			_ = hal.ApplyCommands(ctx, failCmd)
		}
	}

	status := c.Status()
	if readErr != nil {
		if applyErr != nil {
			return status, fmt.Errorf("read sensors: %w; apply fail-safe commands: %v", readErr, applyErr)
		}
		return status, fmt.Errorf("read sensors: %w", readErr)
	}
	if applyErr != nil {
		return status, fmt.Errorf("apply commands: %w", applyErr)
	}
	return status, nil
}

// ResetInterlock attempts to unlatch a tripped interlock. It returns an error if any hard fault
// is still active. Upon successful reset, PID integrators and the draft filter are reset so
// closed-loop control resumes cleanly without windup or stale filter transients.
func (c *Controller) ResetInterlock() error {
	c.tickMu.Lock()
	defer c.tickMu.Unlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.interlock.Reset(); err != nil {
		c.status.LatchPersistError = c.interlock.State().LatchPersistError
		return err
	}
	c.draftPID.Reset()
	c.quenchPID.Reset()
	c.draftFilter.Reset()
	c.status.InterlockActive = false
	c.status.LatchPersistError = ""
	c.status.Commands.BypassDamperOpen = false
	c.status.Commands.AlarmLatched = false
	c.status.Commands.TripReason = model.TripNone
	if c.phWarning {
		c.status.State = StateWarning
		c.status.WarningReason = model.WarnSumpPH
		c.status.WarningReasons = []string{model.WarnSumpPH}
	} else {
		c.status.State = StateNormal
		c.status.WarningReason = ""
		c.status.WarningReasons = nil
	}
	return nil
}

// Status returns a thread-safe snapshot of the latest controller telemetry.
func (c *Controller) Status() model.ControlStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.status
}

// InterlockState returns a thread-safe snapshot of the underlying interlock state machine.
func (c *Controller) InterlockState() InterlockState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.interlock.State()
}

// PHWarning reports whether a sump pH warning (non-tripping) is currently active along with its detail.
func (c *Controller) PHWarning() (bool, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.phWarning, c.phWarningMsg
}

// Config returns a copy of the controller's validated ControlConfig.
func (c *Controller) Config() model.ControlConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cfg
}

// SetTargetDraftInWC updates the closed-loop kiln draft setpoint (in inWC, negative = suction)
// after validating it against ControlConfig rules.
func (c *Controller) SetTargetDraftInWC(inwc float64) error {
	_, err := c.SetSetpoints(&inwc, nil)
	return err
}

// SetQuenchSetpointF updates the closed-loop quench outlet temperature setpoint (in degrees F)
// after validating it against ControlConfig rules and MaxQuenchOutletTemp.
func (c *Controller) SetQuenchSetpointF(tempF float64) error {
	_, err := c.SetSetpoints(nil, &tempF)
	return err
}

// SetSetpoints atomically validates and applies optional runtime updates to TargetDraftInWC
// and/or QuenchSetpoint (specified in degrees Fahrenheit), returning the updated ControlConfig.
func (c *Controller) SetSetpoints(targetDraftInWC *float64, quenchSetpointF *float64) (model.ControlConfig, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	next := c.cfg
	if targetDraftInWC != nil {
		next.SetTargetDraftInWC(*targetDraftInWC)
	}
	if quenchSetpointF != nil {
		if !isFinite(*quenchSetpointF) {
			return c.cfg, fmt.Errorf("quench_setpoint_f must be finite, got %v", *quenchSetpointF)
		}
		next.QuenchSetpoint = model.FahrenheitToKelvin(*quenchSetpointF)
	}
	if err := next.Validate(); err != nil {
		return c.cfg, fmt.Errorf("invalid setpoint update: %w", err)
	}
	c.cfg = next
	if quenchSetpointF != nil {
		c.quenchBias = computeQuenchBias(next)
	}
	return c.cfg, nil
}

// SetStokeHold engages or releases Wood-Stoking / Door-Open VFD Hold Mode.
// While enabled, BlowerVFD is frozen at its last healthy pre-hold output and the draft PID
// integrator is held at zero (preventing VFD windup to 100% when a firebox door or salt port
// opens), while Stage 1 quench spray cooling and all 200 F / MinWaterFlow safety trips remain active.
func (c *Controller) SetStokeHold(enabled bool) model.ControlStatus {
	c.mu.Lock()
	defer c.mu.Unlock()

	if enabled && !c.stokeHold {
		c.stokeHold = true
		if c.hasLastHealthy {
			c.heldBlowerVFD = c.lastHealthyVFD
		} else {
			c.heldBlowerVFD = c.draftBias
		}
		c.draftPID.Reset()
	} else if !enabled && c.stokeHold {
		c.stokeHold = false
		c.draftPID.Reset()
		c.draftFilter.Reset()
	}

	c.status.StokeHoldActive = c.stokeHold
	c.status.Commands.StokeHoldActive = c.stokeHold
	if !c.status.InterlockActive && c.stokeHold {
		c.status.Commands.BlowerVFD = clampOutput(c.heldBlowerVFD, c.cfg.DraftPID.MinOutput, c.cfg.DraftPID.MaxOutput, c.draftBias)
	}
	return c.status
}

// StokeHold reports whether Wood-Stoking / Door-Open VFD Hold Mode is currently engaged.
func (c *Controller) StokeHold() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.stokeHold
}

func clampOutput(val, minOut, maxOut, fallback float64) float64 {
	if !isFinite(val) {
		val = fallback
	}
	if val < minOut {
		return minOut
	}
	if val > maxOut {
		return maxOut
	}
	return val
}

func sanitizeFloat(v float64) float64 {
	if !isFinite(v) {
		return 0
	}
	return v
}

func sanitizePascal(v model.Pascal) model.Pascal {
	return model.Pascal(sanitizeFloat(float64(v)))
}

// sanitizeReadings replaces any NaN/Inf sensor values with 0 before storing in ControlStatus
// so JSON marshaling and live SSE telemetry streams never break during a sensor fault.
func sanitizeReadings(r model.SensorReadings) model.SensorReadings {
	r.DraftPa = model.Pascal(sanitizeFloat(float64(r.DraftPa)))
	r.DraftInWC = sanitizeFloat(r.DraftInWC)
	r.QuenchInletTemp = model.Kelvin(sanitizeFloat(float64(r.QuenchInletTemp)))
	r.QuenchOutletTemp = model.Kelvin(sanitizeFloat(float64(r.QuenchOutletTemp)))
	r.WaterFlow = model.CubicMetersPerSec(sanitizeFloat(float64(r.WaterFlow)))
	r.WaterFlowGPM = sanitizeFloat(r.WaterFlowGPM)
	r.SumpPH = sanitizeFloat(r.SumpPH)
	r.BlowerSpeedFraction = sanitizeFloat(r.BlowerSpeedFraction)
	return r
}

package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/AaronFilson/kilnscrub/pkg/model"
)

const (
	// Belimo NFB24-SR-S technical data sheet (2025-12-23):
	//   - Fail-safe spring return: < 20 s @ -20...50 C, < 60 s @ -30 C (65 s grace covers -30 C cold winter operation).
	//   - Motor running time: 95 s / 90 deg (180 s grace covers full 95 s stroke + linkage/power-up margin).
	defaultDamperOpenTransitTimeout  = 65 * time.Second
	defaultDamperCloseTransitTimeout = 180 * time.Second
)

type persistedLatchState struct {
	Version    int       `json:"version"`
	Latched    bool      `json:"latched"`
	TripReason string    `json:"trip_reason,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// InterlockState is an immutable snapshot of the fail-safe interlock state machine.
type InterlockState struct {
	BypassDamperOpen  bool
	AlarmLatched      bool
	TripReason        string
	FaultActive       bool
	ActiveFault       string
	PHWarning         bool
	PHWarningDetail   string
	LatchPersistError string
}

// Interlock enforces hard fail-safe bypass-damper latching based on model.SafetyLimits.
// Hard bypass trips latch BypassDamperOpen and AlarmLatched until all hard faults clear
// and Reset() is explicitly invoked. Sump pH excursions produce a warning only and never
// open the bypass damper or latch a hard bypass trip.
type Interlock struct {
	mu                  sync.RWMutex
	limits              model.SafetyLimits
	latched             bool
	tripReason          string
	faultActive         bool
	activeFaultReason   string
	phWarning           bool
	phWarningDetail     string
	hasEvaluated        bool
	latchPath           string
	latchPersistErr     string
	hasHeartbeat        bool
	lastHeartbeat       uint16
	lastHeartbeatChange time.Time
	damperExpectedOpen  bool
	damperMismatchSince time.Time
}

// NewInterlock validates limits and returns a new fail-safe interlock state machine.
func NewInterlock(limits model.SafetyLimits) (*Interlock, error) {
	if err := limits.Validate(); err != nil {
		return nil, fmt.Errorf("invalid safety limits: %w", err)
	}
	return &Interlock{
		limits: limits,
	}, nil
}

// BindLatchFile attaches a persistent JSON latch state file to the interlock and restores any
// previously persisted trip state. If the file exists and is unreadable, truncated, or contains
// invalid JSON, BindLatchFile fails safe into a latched TRIPPED state (model.TripLatchCorrupt)
// rather than starting unlatched.
func (i *Interlock) BindLatchFile(path string) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return nil
	}
	i.mu.Lock()
	defer i.mu.Unlock()

	i.latchPath = trimmed
	data, err := os.ReadFile(trimmed)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		i.latched = true
		i.tripReason = model.TripLatchCorrupt
		i.latchPersistErr = err.Error()
		i.damperExpectedOpen = true
		return nil
	}
	var st persistedLatchState
	if err := json.Unmarshal(data, &st); err != nil || st.Version != 1 {
		i.latched = true
		i.tripReason = model.TripLatchCorrupt
		i.damperExpectedOpen = true
		return nil
	}
	if st.Latched {
		reason := strings.TrimSpace(st.TripReason)
		if reason == "" {
			reason = model.TripLatchRestored
		}
		i.latched = true
		i.tripReason = reason
		i.damperExpectedOpen = true
	}
	return nil
}

func (i *Interlock) persistLatchLocked(now time.Time) error {
	if i.latchPath == "" {
		i.latchPersistErr = ""
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}
	st := persistedLatchState{
		Version:    1,
		Latched:    i.latched,
		TripReason: i.tripReason,
		UpdatedAt:  now.UTC(),
	}
	if err := writeLatchFileAtomic(i.latchPath, st); err != nil {
		i.latchPersistErr = err.Error()
		log.Printf("kilnscrub interlock: failed to persist latch state (latched=%v, reason=%q) to %q: %v",
			i.latched, i.tripReason, i.latchPath, err)
		return err
	}
	i.latchPersistErr = ""
	return nil
}

func writeLatchFileAtomic(path string, st persistedLatchState) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("create latch state directory %q: %w", dir, err)
		}
	}
	payload, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal latch state: %w", err)
	}
	payload = append(payload, '\n')

	tmpFile, err := os.CreateTemp(dir, ".interlock_latch_*.tmp")
	if err != nil {
		return fmt.Errorf("create temp latch file: %w", err)
	}
	tmpName := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmpFile.Write(payload); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("write temp latch file: %w", err)
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return fmt.Errorf("fsync temp latch file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp latch file: %w", err)
	}
	_ = os.Chmod(tmpName, 0o640)
	preserveLatchOwner(tmpName, path, dir)
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("rename latch file to %q: %w", path, err)
	}
	cleanupTmp = false
	if dirFD, err := os.Open(dir); err == nil {
		_ = dirFD.Sync()
		_ = dirFD.Close()
	}
	return nil
}

// Evaluate inspects the latest sensor snapshot (and optional HAL read error) at timestamp now,
// updates hard-fault latching and pH warning status, and returns the resulting InterlockState.
func (i *Interlock) Evaluate(readings model.SensorReadings, readErr error, now time.Time) InterlockState {
	return i.EvaluateWithOptions(readings, readErr, now, false)
}

// EvaluateWithOptions inspects the latest sensor snapshot with optional wood-stoking / door-open
// hold semantics. Even while stokeHold is true, 200 F thermal protection, < MinWaterFlow
// quench water-loss protection, and sensor-fault trips remain 100% enforced; only the transient positive stoking
// puff draft ceiling is widened (2.5x positive / 1.5x negative) to prevent nuisance trips when
// the firebox or salt port is opened.
func (i *Interlock) EvaluateWithOptions(readings model.SensorReadings, readErr error, now time.Time, stokeHold bool) InterlockState {
	if now.IsZero() {
		now = time.Now()
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	i.hasEvaluated = true
	fault := i.detectHardFaultLocked(readings, readErr, now, stokeHold)
	i.activeFaultReason = fault
	i.faultActive = fault != model.TripNone

	if i.faultActive && !i.latched {
		i.latched = true
		i.tripReason = fault
		i.damperExpectedOpen = true
		i.damperMismatchSince = time.Time{}
		_ = i.persistLatchLocked(now)
	} else if i.faultActive && i.latched && fault == model.TripDamperFault && i.tripReason != model.TripDamperFault {
		// Escalate trip reason visibility if the bypass damper jams closed after another trip.
		i.tripReason = model.TripDamperFault
		_ = i.persistLatchLocked(now)
	}

	// Sump pH out-of-range is warning-only; it never opens the bypass damper or latches a hard trip.
	if readErr == nil && isFinite(readings.SumpPH) {
		switch {
		case readings.SumpPH < i.limits.MinSumpPH:
			i.phWarning = true
			i.phWarningDetail = fmt.Sprintf("sump pH %.2f below minimum %.2f", readings.SumpPH, i.limits.MinSumpPH)
		case readings.SumpPH > i.limits.MaxSumpPH:
			i.phWarning = true
			i.phWarningDetail = fmt.Sprintf("sump pH %.2f above maximum %.2f", readings.SumpPH, i.limits.MaxSumpPH)
		default:
			i.phWarning = false
			i.phWarningDetail = ""
		}
	} else {
		i.phWarning = false
		i.phWarningDetail = ""
	}

	return i.stateLocked()
}

// Trip immediately latches the fail-safe bypass damper and alarm for the given fault reason
// (for example, when writing actuator commands to hardware fails).
func (i *Interlock) Trip(reason string) InterlockState {
	i.mu.Lock()
	defer i.mu.Unlock()

	if reason == "" || reason == model.TripNone {
		reason = model.TripSensorFault
	}
	i.hasEvaluated = true
	i.faultActive = true
	i.activeFaultReason = reason
	if !i.latched {
		i.latched = true
		i.tripReason = reason
		i.damperExpectedOpen = true
		i.damperMismatchSince = time.Time{}
		_ = i.persistLatchLocked(time.Now())
	}
	return i.stateLocked()
}

// Reset clears a latched interlock trip only if all hard faults have cleared in the most
// recent evaluation. Returns an error and keeps the interlock latched if a fault is still active.
func (i *Interlock) Reset() error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if !i.latched {
		return nil
	}
	if !i.hasEvaluated || i.faultActive {
		reason := i.activeFaultReason
		if reason == model.TripNone {
			reason = i.tripReason
		}
		return fmt.Errorf("cannot reset interlock while fault %q is still active", reason)
	}

	prevReason := i.tripReason
	i.latched = false
	i.tripReason = model.TripNone
	if err := i.persistLatchLocked(time.Now()); err != nil {
		i.latched = true
		i.tripReason = prevReason
		return fmt.Errorf("persist interlock reset: %w", err)
	}
	i.damperExpectedOpen = false
	i.damperMismatchSince = time.Time{}
	return nil
}

// State returns a thread-safe snapshot of the current interlock state.
func (i *Interlock) State() InterlockState {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.stateLocked()
}

// Limits returns a copy of the configured SafetyLimits.
func (i *Interlock) Limits() model.SafetyLimits {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.limits
}

func (i *Interlock) stateLocked() InterlockState {
	return InterlockState{
		BypassDamperOpen:  i.latched,
		AlarmLatched:      i.latched,
		TripReason:        i.tripReason,
		FaultActive:       i.faultActive,
		ActiveFault:       i.activeFaultReason,
		PHWarning:         i.phWarning,
		PHWarningDetail:   i.phWarningDetail,
		LatchPersistError: i.latchPersistErr,
	}
}

func (i *Interlock) detectHardFaultLocked(readings model.SensorReadings, readErr error, now time.Time, stokeHold bool) string {
	// 1. HAL read error, non-finite sensor readings, or missing/stale/future timestamp.
	if readErr != nil {
		return model.TripSensorFault
	}
	if !readingsAreFinite(readings) {
		return model.TripSensorFault
	}
	if readings.Timestamp.IsZero() {
		return model.TripSensorFault
	}
	age := now.Sub(readings.Timestamp)
	if age > i.limits.SensorFaultTimeout || age < -i.limits.SensorFaultTimeout {
		return model.TripSensorFault
	}

	// 1a. Optional PLC / smart-slave free-running uint16 scan heartbeat counter (wraparound-safe != check).
	if readings.HeartbeatCounter != nil {
		hb := *readings.HeartbeatCounter
		if !i.hasHeartbeat {
			i.hasHeartbeat = true
			i.lastHeartbeat = hb
			i.lastHeartbeatChange = now
		} else if hb != i.lastHeartbeat {
			i.lastHeartbeat = hb
			i.lastHeartbeatChange = now
		} else if now.Sub(i.lastHeartbeatChange) > i.limits.SensorFaultTimeout {
			return model.TripSensorFault
		}
	}

	// 1b. Open-thermocouple / wire-break / under-range sensor plausibility guard.
	// Real 16-bit Modbus RTD/TC modules report finite sentinel values (e.g. 0x8000 / -3276.8 F or 0 F)
	// on open sensor; without a lower plausibility bound, the quench PID would drive spray to minimum.
	const (
		minPlausibleOutletTempK = 273.15 // 32 F / 0 C (wet quench tower cannot operate frozen)
		minPlausibleInletTempK  = 250.0  // -9.7 F
	)
	if float64(readings.QuenchOutletTemp) < minPlausibleOutletTempK ||
		float64(readings.QuenchInletTemp) < minPlausibleInletTempK ||
		float64(readings.WaterFlow) < 0 ||
		readings.WaterFlowGPM < 0 ||
		readings.BlowerSpeedFraction < -0.05 {
		return model.TripSensorFault
	}

	// 2. Evaluate primary physical hard-fault conditions without returning early so the Belimo -S
	// auxiliary damper blade proof-switch check (step 5) ALWAYS runs during active emergencies.
	primaryFault := model.TripNone
	// 2a. CPVC thermal protection: quench outlet temperature >= MaxQuenchOutletTemp (default 200 F).
	if readings.QuenchOutletTemp >= i.limits.MaxQuenchOutletTemp {
		primaryFault = model.TripHighQuenchTemp
	}
	// 2b. Quench water loss: water flow < MinWaterFlow (accept SI WaterFlow or fallback WaterFlowGPM).
	waterFlow := readings.WaterFlow
	if waterFlow == 0 && readings.WaterFlowGPM > 0 {
		waterFlow = model.GPMToCubicMetersPerSec(readings.WaterFlowGPM)
	}
	if primaryFault == model.TripNone && waterFlow < i.limits.MinWaterFlow {
		primaryFault = model.TripWaterLoss
	}
	// 2c. Excessive draft magnitude: |DraftPa| > MaxDraftMagnitudePa (widened during stokeHold).
	maxPosDraft := float64(i.limits.MaxDraftMagnitudePa)
	maxNegDraft := float64(i.limits.MaxDraftMagnitudePa)
	if stokeHold {
		maxPosDraft *= 2.5
		maxNegDraft *= 1.5
	}
	if primaryFault == model.TripNone && (float64(readings.DraftPa) > maxPosDraft || float64(readings.DraftPa) < -maxNegDraft) {
		primaryFault = model.TripOverDraft
	}

	// 5. Optional Belimo -S auxiliary damper blade proof-switch check with asymmetric transit grace timers:
	// 65 s grace when opening on spring-return (< 20 s @ >= -20 C, < 60 s @ -30 C), 180 s grace when closing via motor (95 s / 90 deg nominal).
	// Runs EVEN during an active primary thermal/water-loss/draft trip so a jammed-closed bypass damper escalates promptly.
	if readings.BypassDamperOpen != nil {
		wantOpen := i.latched || primaryFault != model.TripNone
		if wantOpen != i.damperExpectedOpen {
			i.damperExpectedOpen = wantOpen
			i.damperMismatchSince = time.Time{}
		}
		if *readings.BypassDamperOpen == wantOpen {
			i.damperMismatchSince = time.Time{}
		} else {
			if i.damperMismatchSince.IsZero() {
				i.damperMismatchSince = now
			}
			grace := i.limits.DamperCloseTransitTimeout
			if grace <= 0 {
				grace = defaultDamperCloseTransitTimeout
			}
			if wantOpen {
				grace = i.limits.DamperOpenTransitTimeout
				if grace <= 0 {
					grace = defaultDamperOpenTransitTimeout
				}
			}
			if now.Sub(i.damperMismatchSince) > grace {
				return model.TripDamperFault
			}
		}
	}

	return primaryFault
}

func readingsAreFinite(r model.SensorReadings) bool {
	return isFinite(float64(r.DraftPa)) &&
		isFinite(r.DraftInWC) &&
		isFinite(float64(r.QuenchInletTemp)) &&
		isFinite(float64(r.QuenchOutletTemp)) &&
		isFinite(float64(r.WaterFlow)) &&
		isFinite(r.WaterFlowGPM) &&
		isFinite(r.SumpPH) &&
		isFinite(r.BlowerSpeedFraction)
}

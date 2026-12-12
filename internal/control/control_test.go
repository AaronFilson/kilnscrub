package control

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

func nominalReadings(now time.Time) model.SensorReadings {
	draft := model.InWCToPascal(-0.05)
	water := model.GPMToCubicMetersPerSec(1.0)
	return model.SensorReadings{
		DraftPa:             draft,
		DraftInWC:           draft.InWC(),
		QuenchInletTemp:     model.FahrenheitToKelvin(1800.0),
		QuenchOutletTemp:    model.FahrenheitToKelvin(188.0),
		WaterFlow:           water,
		WaterFlowGPM:        water.GPM(),
		SumpPH:              8.0,
		BlowerSpeedFraction: 0.42,
		Timestamp:           now,
	}
}

// --- 1. LPF DraftFilter Tests ---

func TestDraftFilterGuards(t *testing.T) {
	if _, err := NewDraftFilter(0, 100*time.Millisecond); err == nil {
		t.Fatalf("expected error for cutoffHz == 0 (divide-by-zero guard)")
	}
	if _, err := NewDraftFilter(-1.0, 100*time.Millisecond); err == nil {
		t.Fatalf("expected error for negative cutoffHz")
	}
	if _, err := NewDraftFilter(math.NaN(), 100*time.Millisecond); err == nil {
		t.Fatalf("expected error for NaN cutoffHz")
	}
	if _, err := NewDraftFilter(math.Inf(1), 100*time.Millisecond); err == nil {
		t.Fatalf("expected error for Inf cutoffHz")
	}
	if _, err := NewDraftFilter(0.5, 0); err == nil {
		t.Fatalf("expected error for dt == 0")
	}
}

func TestDraftFilterFirstSampleSeedingAndReset(t *testing.T) {
	f, err := NewDraftFilter(0.5, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("NewDraftFilter: %v", err)
	}
	if f.Seeded() {
		t.Fatalf("expected filter not to be seeded before first sample")
	}

	target := model.InWCToPascal(-0.05) // -12.4544 Pa
	first := f.Update(target)
	if math.Abs(float64(first-target)) > 1e-12 {
		t.Fatalf("first sample must seed directly without jump from 0: got %.6f Pa, want %.6f Pa", first, target)
	}
	if !f.Seeded() {
		t.Fatalf("expected filter to be seeded after first sample")
	}

	// Steady constant input must stay locked at target with zero drift.
	for i := 0; i < 20; i++ {
		out := f.Update(target)
		if math.Abs(float64(out-target)) > 1e-10 {
			t.Fatalf("tick %d: steady output drifted: got %.6f, want %.6f", i, out, target)
		}
	}

	// Non-finite sample must not poison filter state.
	ignored := f.Update(model.Pascal(math.NaN()))
	if math.IsNaN(float64(ignored)) || math.Abs(float64(ignored-target)) > 1e-10 {
		t.Fatalf("NaN sample poisoned filter: got %v", ignored)
	}

	// Reset must allow clean re-seeding at a new operating point.
	f.Reset()
	if f.Seeded() {
		t.Fatalf("expected Seeded() == false after Reset()")
	}
	newPoint := model.InWCToPascal(-0.10) // -24.9089 Pa
	reseeded := f.Update(newPoint)
	if math.Abs(float64(reseeded-newPoint)) > 1e-12 {
		t.Fatalf("first sample after Reset must seed cleanly: got %.6f, want %.6f", reseeded, newPoint)
	}
}

func TestDraftFilterNoiseAttenuation(t *testing.T) {
	const (
		cutoffHz = 0.5
		dt       = 10 * time.Millisecond // 100 Hz sampling
		noiseHz  = 10.0                  // 20x above cutoff -> strong attenuation
		ampPa    = 5.0
	)
	f, err := NewDraftFilter(cutoffHz, dt)
	if err != nil {
		t.Fatalf("NewDraftFilter: %v", err)
	}
	meanPa := float64(model.InWCToPascal(-0.05))

	// Warm up for 2 seconds, then measure RMS ripple over 2 seconds.
	var rawSqSum, filtSqSum float64
	const warmupTicks = 200
	const measureTicks = 200
	for k := 0; k < warmupTicks+measureTicks; k++ {
		tSec := float64(k) * dt.Seconds()
		raw := meanPa + ampPa*math.Sin(2.0*math.Pi*noiseHz*tSec)
		filt := float64(f.Update(model.Pascal(raw)))
		if k >= warmupTicks {
			rawErr := raw - meanPa
			filtErr := filt - meanPa
			rawSqSum += rawErr * rawErr
			filtSqSum += filtErr * filtErr
		}
	}

	rawRMS := math.Sqrt(rawSqSum / measureTicks)
	filtRMS := math.Sqrt(filtSqSum / measureTicks)
	ratio := filtRMS / rawRMS
	// Theoretical first-order LPF attenuation at f/fc = 20 is ~1/sqrt(1+400) ~= 0.05.
	if ratio > 0.15 {
		t.Fatalf("insufficient high-frequency attenuation: rawRMS=%.4f Pa, filtRMS=%.4f Pa, ratio=%.4f (want <= 0.15)",
			rawRMS, filtRMS, ratio)
	}
}

// --- 2. Interlock State Machine Tests ---

func TestInterlockTripsAndResetClearance(t *testing.T) {
	limits := model.DefaultSafetyLimits()
	now := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		mutate     func(r *model.SensorReadings)
		readErr    error
		wantReason string
	}{
		{
			name: "high quench temp exact 200F boundary",
			mutate: func(r *model.SensorReadings) {
				r.QuenchOutletTemp = limits.MaxQuenchOutletTemp // exactly 200 F / 366.48 K
			},
			wantReason: model.TripHighQuenchTemp,
		},
		{
			name: "high quench temp above 200F",
			mutate: func(r *model.SensorReadings) {
				r.QuenchOutletTemp = model.FahrenheitToKelvin(215.0)
			},
			wantReason: model.TripHighQuenchTemp,
		},
		{
			name: "water loss below 0.25 GPM",
			mutate: func(r *model.SensorReadings) {
				r.WaterFlow = model.GPMToCubicMetersPerSec(0.24)
				r.WaterFlowGPM = 0.24
			},
			wantReason: model.TripWaterLoss,
		},
		{
			name: "over-draft negative magnitude",
			mutate: func(r *model.SensorReadings) {
				r.DraftPa = -(limits.MaxDraftMagnitudePa + 1.0)
				r.DraftInWC = r.DraftPa.InWC()
			},
			wantReason: model.TripOverDraft,
		},
		{
			name: "over-draft positive pressure magnitude",
			mutate: func(r *model.SensorReadings) {
				r.DraftPa = limits.MaxDraftMagnitudePa + 1.0
				r.DraftInWC = r.DraftPa.InWC()
			},
			wantReason: model.TripOverDraft,
		},
		{
			name:       "HAL read error",
			mutate:     func(r *model.SensorReadings) {},
			readErr:    errors.New("i2c bus timeout"),
			wantReason: model.TripSensorFault,
		},
		{
			name: "NaN sensor reading",
			mutate: func(r *model.SensorReadings) {
				r.QuenchOutletTemp = model.Kelvin(math.NaN())
			},
			wantReason: model.TripSensorFault,
		},
		{
			name: "Inf sensor reading",
			mutate: func(r *model.SensorReadings) {
				r.DraftPa = model.Pascal(math.Inf(-1))
			},
			wantReason: model.TripSensorFault,
		},
		{
			name: "stale sensor timestamp",
			mutate: func(r *model.SensorReadings) {
				r.Timestamp = now.Add(-(limits.SensorFaultTimeout + 100*time.Millisecond))
			},
			wantReason: model.TripSensorFault,
		},
		{
			name: "zero sensor timestamp",
			mutate: func(r *model.SensorReadings) {
				r.Timestamp = time.Time{}
			},
			wantReason: model.TripSensorFault,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			il, err := NewInterlock(limits)
			if err != nil {
				t.Fatalf("NewInterlock: %v", err)
			}

			r := nominalReadings(now)
			tc.mutate(&r)
			st := il.Evaluate(r, tc.readErr, now)

			if !st.BypassDamperOpen || !st.AlarmLatched {
				t.Fatalf("expected bypass open & alarm latched, got %+v", st)
			}
			if st.TripReason != tc.wantReason {
				t.Fatalf("got TripReason=%q, want %q", st.TripReason, tc.wantReason)
			}

			// Reset MUST fail while the fault is still active.
			if err := il.Reset(); err == nil {
				t.Fatalf("expected Reset() to fail while fault %q is active", tc.wantReason)
			}
			if !il.State().BypassDamperOpen {
				t.Fatalf("interlock must remain latched after rejected Reset()")
			}

			// Healthy reading clears active fault, but interlock MUST remain latched until explicit Reset().
			good := nominalReadings(now.Add(100 * time.Millisecond))
			stAfterClear := il.Evaluate(good, nil, now.Add(100*time.Millisecond))
			if !stAfterClear.BypassDamperOpen || !stAfterClear.AlarmLatched || stAfterClear.TripReason != tc.wantReason {
				t.Fatalf("interlock must stay latched after fault clearance until Reset(): %+v", stAfterClear)
			}
			if stAfterClear.FaultActive {
				t.Fatalf("expected FaultActive == false after healthy reading")
			}

			// Now explicit Reset() MUST succeed.
			if err := il.Reset(); err != nil {
				t.Fatalf("Reset() after fault clearance failed: %v", err)
			}
			stAfterReset := il.State()
			if stAfterReset.BypassDamperOpen || stAfterReset.AlarmLatched || stAfterReset.TripReason != model.TripNone {
				t.Fatalf("expected clean unlatched state after Reset(), got %+v", stAfterReset)
			}
		})
	}
}

func TestInterlockSumpPHWarningDoesNotTripBypass(t *testing.T) {
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	now := time.Now()

	for _, badPH := range []float64{5.2, 10.4} {
		r := nominalReadings(now)
		r.SumpPH = badPH
		cmd := ctrl.Step(r, nil, cfg.LoopInterval, now)
		if cmd.BypassDamperOpen || cmd.AlarmLatched || cmd.TripReason != model.TripNone {
			t.Fatalf("pH=%.1f MUST NOT trip bypass damper or latch alarm, got %+v", badPH, cmd)
		}
		warn, detail := ctrl.PHWarning()
		if !warn || detail == "" {
			t.Fatalf("expected pH warning active for pH=%.1f", badPH)
		}
		status := ctrl.Status()
		if status.State != StateWarning || status.InterlockActive {
			t.Fatalf("expected State=%q & InterlockActive=false for pH=%.1f, got %+v", StateWarning, badPH, status)
		}
	}

	// Returning pH to [MinSumpPH, MaxSumpPH] clears the warning automatically.
	good := nominalReadings(now.Add(cfg.LoopInterval))
	good.SumpPH = 8.0
	ctrl.Step(good, nil, cfg.LoopInterval, now.Add(cfg.LoopInterval))
	if warn, _ := ctrl.PHWarning(); warn {
		t.Fatalf("expected pH warning to clear when pH returns to 8.0")
	}
	if ctrl.Status().State != StateNormal {
		t.Fatalf("expected State=%q after pH returns to normal, got %q", StateNormal, ctrl.Status().State)
	}
}

// --- 3. Direct-Acting PID Sign & Anti-Windup / Output Clamping Tests ---

func TestDirectActingPIDSignNoRunaway(t *testing.T) {
	cfg := model.DefaultControlConfig()
	now := time.Now()

	// Baseline controller at exact setpoints.
	baseCtrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	baseCmd := baseCtrl.Step(nominalReadings(now), nil, cfg.LoopInterval, now)

	// Draft direct-acting check:
	// Higher (less negative) draft pressure (e.g. -2 Pa vs -12.45 Pa) -> MUST INCREASE BlowerVFD.
	highDraftCtrl, _ := NewController(cfg)
	rHighDraft := nominalReadings(now)
	rHighDraft.DraftPa = -2.0
	rHighDraft.DraftInWC = rHighDraft.DraftPa.InWC()
	cmdHighDraft := highDraftCtrl.Step(rHighDraft, nil, cfg.LoopInterval, now)
	if cmdHighDraft.BlowerVFD <= baseCmd.BlowerVFD {
		t.Fatalf("draft PID sign inverted! less-negative draft (-2 Pa vs %.2f Pa) produced BlowerVFD=%.4f <= baseline %.4f",
			cfg.TargetDraftPa, cmdHighDraft.BlowerVFD, baseCmd.BlowerVFD)
	}

	// Lower (more negative) draft pressure (e.g. -25 Pa vs -12.45 Pa) -> MUST DECREASE BlowerVFD.
	lowDraftCtrl, _ := NewController(cfg)
	rLowDraft := nominalReadings(now)
	rLowDraft.DraftPa = -25.0
	rLowDraft.DraftInWC = rLowDraft.DraftPa.InWC()
	cmdLowDraft := lowDraftCtrl.Step(rLowDraft, nil, cfg.LoopInterval, now)
	if cmdLowDraft.BlowerVFD >= baseCmd.BlowerVFD {
		t.Fatalf("draft PID sign inverted! over-suction (-25 Pa vs %.2f Pa) produced BlowerVFD=%.4f >= baseline %.4f",
			cfg.TargetDraftPa, cmdLowDraft.BlowerVFD, baseCmd.BlowerVFD)
	}

	// Quench cooling direct-acting check:
	// Higher quench outlet temp (e.g. 196 F vs 188 F, below 200 F trip) -> MUST INCREASE QuenchSprayValve.
	hotQuenchCtrl, _ := NewController(cfg)
	rHot := nominalReadings(now)
	rHot.QuenchOutletTemp = model.FahrenheitToKelvin(196.0)
	cmdHot := hotQuenchCtrl.Step(rHot, nil, cfg.LoopInterval, now)
	if cmdHot.QuenchSprayValve <= baseCmd.QuenchSprayValve {
		t.Fatalf("quench PID sign inverted! hotter outlet (196 F vs 188 F) produced QuenchSprayValve=%.4f <= baseline %.4f",
			cmdHot.QuenchSprayValve, baseCmd.QuenchSprayValve)
	}

	// Cooler quench outlet temp (e.g. 170 F vs 188 F) -> MUST DECREASE QuenchSprayValve.
	coolQuenchCtrl, _ := NewController(cfg)
	rCool := nominalReadings(now)
	rCool.QuenchOutletTemp = model.FahrenheitToKelvin(170.0)
	cmdCool := coolQuenchCtrl.Step(rCool, nil, cfg.LoopInterval, now)
	if cmdCool.QuenchSprayValve >= baseCmd.QuenchSprayValve {
		t.Fatalf("quench PID sign inverted! cooler outlet (170 F vs 188 F) produced QuenchSprayValve=%.4f >= baseline %.4f",
			cmdCool.QuenchSprayValve, baseCmd.QuenchSprayValve)
	}

	// Verify outputs are strictly finite (no NaN from DerivativeFilterTimeConst) and clamped to [MinOutput, MaxOutput].
	for _, cmd := range []model.ActuatorCommands{baseCmd, cmdHighDraft, cmdLowDraft, cmdHot, cmdCool} {
		if math.IsNaN(cmd.BlowerVFD) || cmd.BlowerVFD < cfg.DraftPID.MinOutput || cmd.BlowerVFD > cfg.DraftPID.MaxOutput {
			t.Fatalf("BlowerVFD out of bounds [%v, %v]: %v", cfg.DraftPID.MinOutput, cfg.DraftPID.MaxOutput, cmd.BlowerVFD)
		}
		if math.IsNaN(cmd.QuenchSprayValve) || cmd.QuenchSprayValve < cfg.QuenchPID.MinOutput || cmd.QuenchSprayValve > cfg.QuenchPID.MaxOutput {
			t.Fatalf("QuenchSprayValve out of bounds [%v, %v]: %v", cfg.QuenchPID.MinOutput, cfg.QuenchPID.MaxOutput, cmd.QuenchSprayValve)
		}
	}
}

// --- 4. Closed-Loop Wood-Stoking Heat Spike Rejection Test ---

func TestClosedLoopWoodStokingHeatSpikeRejection(t *testing.T) {
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}

	simCfg := DefaultSimHALConfig()
	simCfg.DraftNoiseAmplitudePa = 0.8 // Add realistic draft flutter
	simCfg.DraftNoiseFreqHz = 8.0
	hal := NewSimHAL(simCfg)
	hal.SetManualStepping(true)

	simNow := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)
	hal.SetClock(func() time.Time { return simNow })

	ctx := context.Background()
	dt := cfg.LoopInterval // 100 ms

	runSteps := func(n int) (maxTempK model.Kelvin, maxDraftErrPa float64, lastReadings model.SensorReadings, lastCmd model.ActuatorCommands) {
		for i := 0; i < n; i++ {
			simNow = simNow.Add(dt)
			readings, err := hal.ReadSensors(ctx)
			if err != nil {
				t.Fatalf("ReadSensors: %v", err)
			}
			cmd := ctrl.Step(readings, nil, dt, simNow)
			if err := hal.ApplyCommands(ctx, cmd); err != nil {
				t.Fatalf("ApplyCommands: %v", err)
			}
			hal.Step(dt)

			if readings.QuenchOutletTemp > maxTempK {
				maxTempK = readings.QuenchOutletTemp
			}
			dErr := math.Abs(float64(ctrl.Status().FilteredDraftPa - cfg.TargetDraftPa))
			if dErr > maxDraftErrPa {
				maxDraftErrPa = dErr
			}
			lastReadings = readings
			lastCmd = cmd
		}
		return
	}

	// Phase 1: 5 seconds nominal warm-up to steady state.
	_, _, baseReadings, baseCmd := runSteps(50)
	if ctrl.Status().InterlockActive {
		t.Fatalf("unexpected interlock trip during nominal warm-up: %+v", ctrl.Status())
	}
	// Verify PID modulates cleanly around 188 F without saturating the spray valve at 100%.
	if baseCmd.QuenchSprayValve >= 0.85 || baseCmd.QuenchSprayValve <= cfg.QuenchPID.MinOutput {
		t.Fatalf("expected nominal spray valve to modulate cleanly off saturation bounds, got %.3f (temp=%.2f F)",
			baseCmd.QuenchSprayValve, baseReadings.QuenchOutletTemp.Fahrenheit())
	}

	// Phase 2: Inject severe wood-stoking heat spike (+333 K inlet surge -> 2400 F)
	// plus positive kiln pressure puff (+8 Pa) sustained for 20 seconds.
	hal.InjectHeatSpike(model.Kelvin(333.33), model.Pascal(8.0), 0)
	peakTempK, _, spikeReadings, spikeCmd := runSteps(200)

	if ctrl.Status().InterlockActive || spikeCmd.BypassDamperOpen {
		t.Fatalf("closed-loop PID failed to prevent bypass trip during wood-stoking spike: peak=%.2f F, status=%+v",
			peakTempK.Fahrenheit(), ctrl.Status())
	}
	// Peak quench outlet temp must stay safely below 200 F (366.48 K) CPVC limit.
	if peakTempK >= cfg.Safety.MaxQuenchOutletTemp {
		t.Fatalf("quench outlet temp exceeded 200 F limit during stoking spike: peak=%.2f F", peakTempK.Fahrenheit())
	}
	// Verify both actuators responded in the direct-acting direction (increased) while keeping
	// quench spray comfortably above 2400 F adiabatic evaporation demand (0.578 GPM).
	if spikeCmd.QuenchSprayValve <= baseCmd.QuenchSprayValve+0.05 {
		t.Fatalf("expected spray valve to increase during heat spike: base=%.3f, spike=%.3f",
			baseCmd.QuenchSprayValve, spikeCmd.QuenchSprayValve)
	}
	if spikeReadings.WaterFlowGPM < 1.0 {
		t.Fatalf("expected spray water flow >= 1.0 GPM (>1.7x 0.578 GPM evaporation), got %.3f GPM", spikeReadings.WaterFlowGPM)
	}
	if spikeCmd.BlowerVFD <= baseCmd.BlowerVFD+0.10 {
		t.Fatalf("expected blower VFD to increase substantially during stoking puff: base=%.3f, spike=%.3f",
			baseCmd.BlowerVFD, spikeCmd.BlowerVFD)
	}
	// On the First-Law adiabatic quench plant, excess spray settles at T_sat(2400 F) ~ 183.9 F.
	if math.Abs(spikeReadings.QuenchOutletTemp.Fahrenheit()-183.9) > 1.5 {
		t.Fatalf("quench temp did not settle near 183.9 F adiabatic saturation: got %.2f F",
			spikeReadings.QuenchOutletTemp.Fahrenheit())
	}
	if spikeCmd.QuenchSprayValve >= 0.99 {
		t.Fatalf("expected spray valve to remain unsaturated under 2400 F stoking load, got %.3f", spikeCmd.QuenchSprayValve)
	}
	draftErrPa := math.Abs(float64(ctrl.Status().FilteredDraftPa - cfg.TargetDraftPa))
	if draftErrPa > 1.5 {
		t.Fatalf("draft did not settle near -0.05 inWC setpoint: got %.2f Pa (target %.2f Pa, err=%.2f Pa)",
			ctrl.Status().FilteredDraftPa, cfg.TargetDraftPa, draftErrPa)
	}

	// Phase 3: Clear stoking spike and verify recovery back to 1800 F T_sat (~177.5 F) without runaway.
	hal.ClearHeatSpike()
	_, _, postReadings, _ := runSteps(150)
	if math.Abs(postReadings.QuenchOutletTemp.Fahrenheit()-177.5) > 2.0 {
		t.Fatalf("quench temp failed to recover to ~177.5 F T_sat after spike cleared: got %.2f F", postReadings.QuenchOutletTemp.Fahrenheit())
	}
	if math.Abs(float64(ctrl.Status().FilteredDraftPa-cfg.TargetDraftPa)) > 1.5 {
		t.Fatalf("draft failed to recover after spike cleared: got %.2f Pa", ctrl.Status().FilteredDraftPa)
	}
}

func TestClosedLoopWaterLossFailSafeAndRecovery(t *testing.T) {
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	hal := NewSimHAL(DefaultSimHALConfig())
	hal.SetManualStepping(true)
	simNow := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)
	hal.SetClock(func() time.Time { return simNow })
	ctx := context.Background()
	dt := cfg.LoopInterval

	// Run one nominal tick.
	r, _ := hal.ReadSensors(ctx)
	cmd := ctrl.Step(r, nil, dt, simNow)
	_ = hal.ApplyCommands(ctx, cmd)

	// Inject water loss -> must immediately latch TripWaterLoss and fail-safe actuators.
	hal.InjectWaterLoss(true)
	simNow = simNow.Add(dt)
	r, _ = hal.ReadSensors(ctx)
	cmd = ctrl.Step(r, nil, dt, simNow)
	_ = hal.ApplyCommands(ctx, cmd)

	if !cmd.BypassDamperOpen || !cmd.AlarmLatched || cmd.TripReason != model.TripWaterLoss {
		t.Fatalf("expected TripWaterLoss fail-safe latch, got %+v", cmd)
	}
	if cmd.BlowerVFD != 0.0 || cmd.QuenchSprayValve != cfg.QuenchPID.MaxOutput {
		t.Fatalf("unexpected fail-safe actuator outputs: BlowerVFD=%.3f (want 0), Valve=%.3f (want %.3f)",
			cmd.BlowerVFD, cmd.QuenchSprayValve, cfg.QuenchPID.MaxOutput)
	}

	// Reset must fail while water is still lost.
	if err := ctrl.ResetInterlock(); err == nil {
		t.Fatalf("expected ResetInterlock to fail while water loss persists")
	}

	// Restore water and evaluate a healthy tick, then reset.
	hal.InjectWaterLoss(false)
	hal.SetQuenchOutletTemp(cfg.QuenchSetpoint)
	simNow = simNow.Add(dt)
	r, _ = hal.ReadSensors(ctx)
	cmd = ctrl.Step(r, nil, dt, simNow)
	if !cmd.BypassDamperOpen {
		t.Fatalf("controller must remain tripped after water restoration until explicit ResetInterlock()")
	}

	if err := ctrl.ResetInterlock(); err != nil {
		t.Fatalf("ResetInterlock failed after water restoration: %v", err)
	}
	simNow = simNow.Add(dt)
	r, _ = hal.ReadSensors(ctx)
	cmd = ctrl.Step(r, nil, dt, simNow)
	if cmd.BypassDamperOpen || cmd.AlarmLatched || ctrl.Status().InterlockActive {
		t.Fatalf("expected normal operation after ResetInterlock, got cmd=%+v status=%+v", cmd, ctrl.Status())
	}

	// Verify a severe unmitigated thermal spike still trips >= 200 F (TripHighQuenchTemp).
	hal.InjectHeatSpike(model.Kelvin(900.0), model.Pascal(0), 0)
	trippedHighTemp := false
	for i := 0; i < 100; i++ {
		simNow = simNow.Add(dt)
		r, _ = hal.ReadSensors(ctx)
		cmd = ctrl.Step(r, nil, dt, simNow)
		_ = hal.ApplyCommands(ctx, cmd)
		hal.Step(dt)
		if cmd.BypassDamperOpen && cmd.TripReason == model.TripHighQuenchTemp {
			trippedHighTemp = true
			break
		}
	}
	if !trippedHighTemp {
		t.Fatalf("expected severe thermal spike to trip %s (>= 200 F), last status=%+v", model.TripHighQuenchTemp, ctrl.Status())
	}
}

// --- 5. Daemon Concurrency & Clean Shutdown Test (-race) ---

func TestDaemonLoopAndRaceSafety(t *testing.T) {
	cfg := model.DefaultControlConfig()
	cfg.LoopInterval = 10 * time.Millisecond

	simCfg := DefaultSimHALConfig()
	simCfg.AutoStepInterval = 100 * time.Millisecond
	hal := NewSimHAL(simCfg)

	var (
		cbMu       sync.Mutex
		cbCount    int
		lastStatus model.ControlStatus
		errCount   int
	)

	d, err := NewDaemon(cfg, hal,
		WithTelemetryCallback(func(st model.ControlStatus) {
			cbMu.Lock()
			cbCount++
			lastStatus = st
			cbMu.Unlock()
		}),
		WithErrorCallback(func(err error) {
			cbMu.Lock()
			errCount++
			cbMu.Unlock()
		}),
	)
	if err != nil {
		t.Fatalf("NewDaemon: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- d.Run(ctx)
	}()

	// Concurrent readers & disturbance injectors to exercise -race thoroughly.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 40; i++ {
			_ = d.Status()
			_ = d.Ticks()
			_ = d.Running()
			time.Sleep(2 * time.Millisecond)
		}
	}()
	go func() {
		defer wg.Done()
		time.Sleep(20 * time.Millisecond)
		hal.InjectHeatSpike(model.Kelvin(200), model.Pascal(5), 30*time.Millisecond)
		time.Sleep(25 * time.Millisecond)
		hal.SetSumpPH(6.0) // warning only
		time.Sleep(15 * time.Millisecond)
		hal.SetSumpPH(8.0)
	}()
	wg.Wait()

	// Deterministically verify sensor error latching and fault clearance while Daemon runs.
	hal.InjectSensorError(errors.New("transient ADC glitch"))
	waitFor(t, time.Second, func() bool {
		st := d.Status()
		return st.InterlockActive && st.Commands.TripReason == model.TripSensorFault
	}, "daemon did not latch TripSensorFault")

	hal.InjectSensorError(nil)
	waitFor(t, time.Second, func() bool {
		return !d.Controller().InterlockState().FaultActive
	}, "daemon did not observe sensor fault clearance")

	cancel()
	select {
	case runErr := <-errCh:
		if runErr != nil {
			t.Fatalf("Daemon.Run returned unexpected error on clean cancel: %v", runErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("Daemon.Run did not shut down cleanly after context cancel")
	}

	if d.Running() {
		t.Fatalf("expected Daemon.Running() == false after shutdown")
	}
	if d.Ticks() < 5 {
		t.Fatalf("expected >= 5 control ticks, got %d", d.Ticks())
	}

	cbMu.Lock()
	gotCB := cbCount
	gotErrs := errCount
	gotLast := lastStatus
	cbMu.Unlock()

	if gotCB < 5 {
		t.Fatalf("expected telemetry callback to fire >= 5 times, got %d", gotCB)
	}
	if gotErrs == 0 {
		t.Fatalf("expected error callback to record injected HAL sensor error")
	}
	if !gotLast.InterlockActive || gotLast.Commands.TripReason != model.TripSensorFault {
		t.Fatalf("expected Daemon to latch TripSensorFault on injected HAL error, got %+v", gotLast)
	}

	// Verify fault cleared on subsequent healthy tick and daemon interlock can be reset cleanly.
	if err := d.ResetInterlock(); err != nil {
		t.Fatalf("expected ResetInterlock to succeed after transient sensor error cleared: %v", err)
	}
	if d.Status().InterlockActive {
		t.Fatalf("expected InterlockActive == false after ResetInterlock")
	}
}

func TestSimHALFaultHooksAndConfigValidation(t *testing.T) {
	// Invalid config with zero DerivativeFilterTimeConst must be rejected.
	badCfg := model.DefaultControlConfig()
	badCfg.DraftPID.DerivativeFilterTimeConst = 0
	if _, err := NewController(badCfg); err == nil {
		t.Fatalf("expected NewController to reject zero DerivativeFilterTimeConst")
	}

	// Exercise SimHAL NaN and stale timestamp injection via Controller.Tick.
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	hal := NewSimHAL(DefaultSimHALConfig())
	ctx := context.Background()

	hal.InjectNaNReading(true)
	st, err := ctrl.Tick(ctx, hal, cfg.LoopInterval)
	if err != nil {
		t.Fatalf("unexpected HAL error on NaN reading: %v", err)
	}
	if !st.InterlockActive || st.Commands.TripReason != model.TripSensorFault {
		t.Fatalf("expected TripSensorFault on NaN reading, got %+v", st)
	}

	hal.InjectNaNReading(false)
	_, _ = ctrl.Tick(ctx, hal, cfg.LoopInterval)
	if err := ctrl.ResetInterlock(); err != nil {
		t.Fatalf("ResetInterlock after NaN cleared: %v", err)
	}

	hal.InjectStaleTimestamp(cfg.Safety.SensorFaultTimeout + time.Second)
	st, err = ctrl.Tick(ctx, hal, cfg.LoopInterval)
	if err != nil {
		t.Fatalf("unexpected HAL error on stale reading: %v", err)
	}
	if !st.InterlockActive || st.Commands.TripReason != model.TripSensorFault {
		t.Fatalf("expected TripSensorFault on stale reading, got %+v", st)
	}
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(msg)
}

type failWriteHAL struct {
	readings       model.SensorReadings
	failNextWrites int
	applied        []model.ActuatorCommands
}

func (h *failWriteHAL) ReadSensors(_ context.Context) (model.SensorReadings, error) {
	return h.readings, nil
}

func (h *failWriteHAL) ApplyCommands(_ context.Context, cmd model.ActuatorCommands) error {
	h.applied = append(h.applied, cmd)
	if h.failNextWrites > 0 {
		h.failNextWrites--
		return errors.New("simulated modbus write timeout")
	}
	return nil
}

func TestSprint1FailSafeHardening(t *testing.T) {
	cfg := model.DefaultControlConfig()
	if got := cfg.Safety.MaxQuenchOutletTemp.Fahrenheit(); math.Abs(got-200.0) > 0.05 {
		t.Fatalf("default MaxQuenchOutletTemp = %.2f F, want aligned 200.0 F", got)
	}

	// 1. ApplyCommands failure must latch TripSensorFault and issue best-effort fail-safe write.
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	hal := &failWriteHAL{
		readings: model.SensorReadings{
			Timestamp:        time.Now(),
			DraftPa:          model.InWCToPascal(-0.05),
			DraftInWC:        -0.05,
			QuenchInletTemp:  model.FahrenheitToKelvin(2200),
			QuenchOutletTemp: model.FahrenheitToKelvin(186),
			WaterFlow:        model.GPMToCubicMetersPerSec(1.5),
			WaterFlowGPM:     1.5,
			SumpPH:           8.0,
		},
		failNextWrites: 1,
	}
	st, err := ctrl.Tick(context.Background(), hal, 100*time.Millisecond)
	if err == nil {
		t.Fatalf("expected ApplyCommands error to be returned")
	}
	if !st.InterlockActive || !st.Commands.BypassDamperOpen || st.Commands.TripReason != model.TripSensorFault {
		t.Fatalf("ApplyCommands failure must latch fail-safe bypass: %+v", st)
	}
	if len(hal.applied) < 2 || !hal.applied[len(hal.applied)-1].BypassDamperOpen {
		t.Fatalf("expected best-effort fail-safe ApplyCommands retry, got %+v", hal.applied)
	}

	// 2. Open-thermocouple / sub-freezing reading must trip TripSensorFault.
	ctrl2, _ := NewController(cfg)
	hal2 := &failWriteHAL{
		readings: model.SensorReadings{
			Timestamp:        time.Now(),
			DraftPa:          model.InWCToPascal(-0.05),
			DraftInWC:        -0.05,
			QuenchInletTemp:  model.FahrenheitToKelvin(2200),
			QuenchOutletTemp: 0, // open TC / 0 K
			WaterFlow:        model.GPMToCubicMetersPerSec(1.5),
			WaterFlowGPM:     1.5,
			SumpPH:           8.0,
		},
	}
	st2, err := ctrl2.Tick(context.Background(), hal2, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error on open-TC reading: %v", err)
	}
	if !st2.InterlockActive || st2.Commands.TripReason != model.TripSensorFault {
		t.Fatalf("expected TripSensorFault on open-TC reading, got %+v", st2)
	}

	// 3. Unknown JSON keys in DaemonConfig must be rejected strictly.
	badCfgJSON := `{"hal_mode":"sim","modbus":{"bypass_coil_deenergize_to_tirp":true}}`
	if _, err := ParseDaemonConfig([]byte(badCfgJSON)); err == nil {
		t.Fatalf("expected ParseDaemonConfig to reject typo/unknown JSON key")
	}

	// 4. Persistent ApplyCommands failures across multiple ticks must keep faultActive=true
	// so ResetInterlock() cannot succeed while actuators remain unreachable.
	ctrl3, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	hal3 := &failWriteHAL{
		readings: model.SensorReadings{
			Timestamp:        time.Now(),
			DraftPa:          model.InWCToPascal(-0.05),
			DraftInWC:        -0.05,
			QuenchInletTemp:  model.FahrenheitToKelvin(2200),
			QuenchOutletTemp: model.FahrenheitToKelvin(186),
			WaterFlow:        model.GPMToCubicMetersPerSec(1.5),
			WaterFlowGPM:     1.5,
			SumpPH:           8.0,
		},
		failNextWrites: 10,
	}
	for tick := 0; tick < 3; tick++ {
		hal3.readings.Timestamp = time.Now()
		st3, tickErr := ctrl3.Tick(context.Background(), hal3, 100*time.Millisecond)
		if tickErr == nil {
			t.Fatalf("tick %d: expected ApplyCommands error", tick)
		}
		if !st3.InterlockActive || !st3.Commands.BypassDamperOpen {
			t.Fatalf("tick %d: expected tripped fail-safe state, got %+v", tick, st3)
		}
		if resetErr := ctrl3.ResetInterlock(); resetErr == nil {
			t.Fatalf("tick %d: expected ResetInterlock to be rejected while ApplyCommands fails", tick)
		}
	}
	// Once actuator writes succeed again, a healthy tick clears faultActive and ResetInterlock succeeds.
	hal3.failNextWrites = 0
	hal3.readings.Timestamp = time.Now()
	if _, tickErr := ctrl3.Tick(context.Background(), hal3, 100*time.Millisecond); tickErr != nil {
		t.Fatalf("healthy recovery tick failed: %v", tickErr)
	}
	if resetErr := ctrl3.ResetInterlock(); resetErr != nil {
		t.Fatalf("expected ResetInterlock to succeed after actuator writes recover: %v", resetErr)
	}

	// 5. SimHAL.ClearAllFaults must reset trips in [200.0, 204.9] F so ResetInterlock succeeds.
	sim := NewSimHAL(DefaultSimHALConfig())
	sim.SetManualStepping(true)
	sim.SetQuenchOutletTemp(model.FahrenheitToKelvin(202.0))
	ctrl4, _ := NewController(cfg)
	st4, err := ctrl4.Tick(context.Background(), sim, 100*time.Millisecond)
	if err != nil {
		t.Fatalf("sim tick failed: %v", err)
	}
	if !st4.InterlockActive || st4.Commands.TripReason != model.TripHighQuenchTemp {
		t.Fatalf("expected TripHighQuenchTemp at 202 F, got %+v", st4)
	}
	sim.ClearAllFaults()
	if _, err := ctrl4.Tick(context.Background(), sim, 100*time.Millisecond); err != nil {
		t.Fatalf("post-clear sim tick failed: %v", err)
	}
	if err := ctrl4.ResetInterlock(); err != nil {
		t.Fatalf("expected ResetInterlock to succeed after ClearAllFaults on 202 F trip: %v", err)
	}
}

type slowFailWriteHAL struct {
	mu            sync.Mutex
	readings      model.SensorReadings
	delay         time.Duration
	writeStart    chan struct{}
	startSignaled bool
}

func (h *slowFailWriteHAL) ReadSensors(_ context.Context) (model.SensorReadings, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.readings, nil
}

func (h *slowFailWriteHAL) ApplyCommands(_ context.Context, _ model.ActuatorCommands) error {
	h.mu.Lock()
	ch := h.writeStart
	if ch != nil && !h.startSignaled {
		h.startSignaled = true
		close(ch)
	}
	d := h.delay
	h.mu.Unlock()
	if d > 0 {
		time.Sleep(d)
	}
	return errors.New("simulated slow modbus write failure")
}

func TestDaemonShutdownCallbackRaceAndResetSerialization(t *testing.T) {
	// 1. Shutdown fail-safe ApplyCommands error while SetErrorCallback is called concurrently must be race-free.
	cfg := model.DefaultControlConfig()
	cfg.LoopInterval = 10 * time.Millisecond
	hal := &slowFailWriteHAL{
		readings: nominalReadings(time.Now()),
	}
	d, err := NewDaemon(cfg, hal, WithHALMode(HALModeModbus), WithErrorCallback(func(error) {}))
	if err != nil {
		t.Fatalf("NewDaemon: %v", err)
	}
	runCtx, cancelRun := context.WithCancel(context.Background())
	runDone := make(chan error, 1)
	go func() {
		runDone <- d.Run(runCtx)
	}()
	stopSet := make(chan struct{})
	var setWG sync.WaitGroup
	setWG.Add(1)
	go func() {
		defer setWG.Done()
		for {
			select {
			case <-stopSet:
				return
			default:
				d.SetErrorCallback(func(error) {})
			}
		}
	}()
	time.Sleep(35 * time.Millisecond)
	cancelRun()
	if err := <-runDone; err != nil {
		t.Fatalf("Daemon.Run returned error: %v", err)
	}
	close(stopSet)
	setWG.Wait()

	// 2. Concurrent ResetInterlock while Tick is inside a slow failing ApplyCommands must serialize on tickMu
	// and still return an error (cannot slip in while Step cleared faultActive before ApplyCommands failed).
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	// First latch a trip so ResetInterlock actually has work to do.
	_ = ctrl.Step(nominalReadings(time.Now()), errors.New("initial read fault"), 50*time.Millisecond, time.Now())

	slowHAL := &slowFailWriteHAL{
		readings:   nominalReadings(time.Now()),
		delay:      60 * time.Millisecond,
		writeStart: make(chan struct{}),
	}
	tickDone := make(chan struct{})
	go func() {
		defer close(tickDone)
		_, _ = ctrl.Tick(context.Background(), slowHAL, 50*time.Millisecond)
	}()
	<-slowHAL.writeStart
	if resetErr := ctrl.ResetInterlock(); resetErr == nil {
		t.Fatalf("expected ResetInterlock to be rejected after slow ApplyCommands failure")
	}
	<-tickDone
}

func TestStokeHoldFreezesVFDWhileKeepingQuenchAndSafetyActive(t *testing.T) {
	cfg := model.DefaultControlConfig()
	if cfg.QuenchPID.MinOutput < 0.30 {
		t.Fatalf("expected raised QuenchPID.MinOutput >= 0.30 to prevent low-flow self-trip, got %.2f", cfg.QuenchPID.MinOutput)
	}
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	dt := cfg.LoopInterval

	// Run 10 nominal ticks to establish steady pre-hold BlowerVFD.
	var preHoldCmd model.ActuatorCommands
	for i := 0; i < 10; i++ {
		now = now.Add(dt)
		preHoldCmd = ctrl.Step(nominalReadings(now), nil, dt, now)
	}

	// Engage Stoke / Door-Open VFD Hold.
	holdStatus := ctrl.SetStokeHold(true)
	if !ctrl.StokeHold() || !holdStatus.StokeHoldActive || !holdStatus.Commands.StokeHoldActive {
		t.Fatalf("expected StokeHoldActive=true on status and commands: %+v", holdStatus)
	}

	// Simulate open stoke door (draft jumps to +1.8 inWC puff, quench outlet heats to 196 F).
	// BlowerVFD must remain frozen at preHoldCmd.BlowerVFD (no windup to 100%, no TripOverDraft),
	// while QuenchSprayValve actively increases to reject the thermal spike!
	rStoke := nominalReadings(now.Add(dt))
	rStoke.DraftPa = model.InWCToPascal(1.8) // > 1.0 inWC normal limit, <= 2.5 inWC stoke puff allowance
	rStoke.DraftInWC = 1.8
	rStoke.QuenchOutletTemp = model.FahrenheitToKelvin(196.0)
	var stokeCmd model.ActuatorCommands
	for i := 0; i < 20; i++ {
		now = now.Add(dt)
		rStoke.Timestamp = now
		stokeCmd = ctrl.Step(rStoke, nil, dt, now)
	}
	if stokeCmd.BypassDamperOpen || ctrl.Status().InterlockActive {
		t.Fatalf("expected stoke puff (+1.8 inWC) not to trip EXCESSIVE_DRAFT during StokeHold: %+v", ctrl.Status())
	}
	if math.Abs(stokeCmd.BlowerVFD-preHoldCmd.BlowerVFD) > 1e-9 {
		t.Fatalf("expected BlowerVFD frozen at %.4f during StokeHold, got %.4f", preHoldCmd.BlowerVFD, stokeCmd.BlowerVFD)
	}
	if stokeCmd.QuenchSprayValve <= preHoldCmd.QuenchSprayValve+0.05 {
		t.Fatalf("expected Stage 1 QuenchSprayValve to keep modulating upward during StokeHold: pre=%.3f stoke=%.3f",
			preHoldCmd.QuenchSprayValve, stokeCmd.QuenchSprayValve)
	}

	// Release StokeHold -> zero draft integrator windup when returning to nominal draft.
	relStatus := ctrl.SetStokeHold(false)
	if ctrl.StokeHold() || relStatus.StokeHoldActive {
		t.Fatalf("expected StokeHoldActive=false after release")
	}
	now = now.Add(dt)
	postCmd := ctrl.Step(nominalReadings(now), nil, dt, now)
	if postCmd.BlowerVFD > 0.70 {
		t.Fatalf("expected zero draft PID windup after releasing StokeHold, got BlowerVFD=%.3f", postCmd.BlowerVFD)
	}

	// Re-engage StokeHold and verify 200 F thermal trip STILL fires uncompromised!
	ctrl.SetStokeHold(true)
	now = now.Add(dt)
	rOverTemp := nominalReadings(now)
	rOverTemp.QuenchOutletTemp = model.FahrenheitToKelvin(201.0)
	tripCmd := ctrl.Step(rOverTemp, nil, dt, now)
	if !tripCmd.BypassDamperOpen || tripCmd.TripReason != model.TripHighQuenchTemp || tripCmd.BlowerVFD != 0.0 {
		t.Fatalf("200 F thermal safety trip MUST remain active during StokeHold, got %+v", tripCmd)
	}
}

func TestSimQuenchMatchesEnergyBalance(t *testing.T) {
	refIn := model.DefaultSaltKilnInput()
	inletGas, err := scrubber.ComputeInletFlueGas(refIn)
	if err != nil {
		t.Fatalf("ComputeInletFlueGas: %v", err)
	}
	_, satRes, err := thermo.SolveAdiabaticQuench(inletGas, refIn.SprayWaterTempK, refIn.AmbientPressurePa)
	if err != nil {
		t.Fatalf("SolveAdiabaticQuench: %v", err)
	}
	satGPM := satRes.EvaporatedWaterGPM

	for _, tc := range []struct {
		name      string
		frac      float64
		wantTempF float64
	}{
		{"100pct_saturation_demand", 1.00, 183.9},
		{"99pct_saturation_demand", 0.99, 196.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			simCfg := DefaultSimHALConfig()
			simCfg.NominalInletTemp = model.FahrenheitToKelvin(2400.0)
			simCfg.KilnInput = &refIn
			simCfg.MaxWaterFlowGPM = 2.0
			valveCmd := (satGPM * tc.frac) / simCfg.MaxWaterFlowGPM

			hal := NewSimHAL(simCfg)
			hal.SetManualStepping(true)
			ctx := context.Background()

			for i := 0; i < 400; i++ {
				if err := hal.ApplyCommands(ctx, model.ActuatorCommands{
					BlowerVFD:        0.5,
					QuenchSprayValve: valveCmd,
				}); err != nil {
					t.Fatalf("ApplyCommands: %v", err)
				}
				hal.Step(100 * time.Millisecond)
			}
			rd, err := hal.ReadSensors(ctx)
			if err != nil {
				t.Fatalf("ReadSensors: %v", err)
			}
			gotF := rd.QuenchOutletTemp.Fahrenheit()
			if math.Abs(gotF-tc.wantTempF) > 1.0 {
				t.Errorf("%s: simulated QuenchOutletTemp = %.2f F, want %.1f +/- 1.0 F", tc.name, gotF, tc.wantTempF)
			}
		})
	}
}

func TestQuenchSprayHeldAboveEvaporation(t *testing.T) {
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	dt := 100 * time.Millisecond
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	var lastCmd model.ActuatorCommands
	for i := 0; i < 9000; i++ { // 15 minutes at 183.9 F adiabatic saturation
		now = now.Add(dt)
		r := nominalReadings(now)
		r.QuenchOutletTemp = model.FahrenheitToKelvin(183.9)
		lastCmd = ctrl.Step(r, nil, dt, now)
	}
	if lastCmd.BypassDamperOpen {
		t.Fatalf("unexpected interlock trip during 15 min hold at 183.9 F: %+v", lastCmd)
	}
	if lastCmd.QuenchSprayValve < 0.45 || lastCmd.QuenchSprayValve <= cfg.QuenchPID.MinOutput {
		t.Errorf("after 15 min at 183.9 F, QuenchSprayValve = %.4f, want >= 0.45 (> MinOutput %.2f)",
			lastCmd.QuenchSprayValve, cfg.QuenchPID.MinOutput)
	}
}

func TestQuenchRespondsBeforeTripOnRamp(t *testing.T) {
	for _, rampFPerSec := range []float64{0.25, 1.0} {
		cfg := model.DefaultControlConfig()
		ctrl, err := NewController(cfg)
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		dt := 100 * time.Millisecond
		now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

		// Hold 15 minutes at 183.9 F first.
		for i := 0; i < 9000; i++ {
			now = now.Add(dt)
			r := nominalReadings(now)
			r.QuenchOutletTemp = model.FahrenheitToKelvin(183.9)
			_ = ctrl.Step(r, nil, dt, now)
		}

		// Ramp upward at +rampFPerSec toward 200.0 F.
		tempF := 183.9
		reachedMax := false
		var reachedAtTempF float64
		for tempF < 199.9 {
			now = now.Add(dt)
			tempF += rampFPerSec * dt.Seconds()
			if tempF >= 200.0 {
				break
			}
			r := nominalReadings(now)
			r.QuenchOutletTemp = model.FahrenheitToKelvin(tempF)
			cmd := ctrl.Step(r, nil, dt, now)
			if cmd.BypassDamperOpen {
				t.Fatalf("ramp +%.2f F/s: tripped unexpectedly at %.2f F (< 200 F)", rampFPerSec, tempF)
			}
			if cmd.QuenchSprayValve >= cfg.QuenchPID.MaxOutput-1e-6 {
				reachedMax = true
				reachedAtTempF = tempF
				break
			}
		}
		if !reachedMax {
			t.Errorf("ramp +%.2f F/s: QuenchSprayValve did not reach MaxOutput (%.2f) before 200 F",
				rampFPerSec, cfg.QuenchPID.MaxOutput)
		} else if reachedAtTempF >= 200.0 {
			t.Errorf("ramp +%.2f F/s: reached MaxOutput too late at %.2f F >= 200 F", rampFPerSec, reachedAtTempF)
		}
	}
}

func TestQuenchStepResponseAfterLongHold(t *testing.T) {
	for _, holdMinutes := range []int{15, 60} {
		cfg := model.DefaultControlConfig()
		ctrl, err := NewController(cfg)
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		dt := 100 * time.Millisecond
		now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

		var holdCmd model.ActuatorCommands
		ticks := holdMinutes * 60 * 10
		for i := 0; i < ticks; i++ {
			now = now.Add(dt)
			r := nominalReadings(now)
			r.QuenchOutletTemp = model.FahrenheitToKelvin(183.9)
			holdCmd = ctrl.Step(r, nil, dt, now)
		}

		// Step immediately to 195.0 F; command MUST rise on the very first tick.
		now = now.Add(dt)
		rStep := nominalReadings(now)
		rStep.QuenchOutletTemp = model.FahrenheitToKelvin(195.0)
		stepCmd := ctrl.Step(rStep, nil, dt, now)
		if stepCmd.BypassDamperOpen {
			t.Fatalf("%d-min hold: unexpected trip at 195.0 F", holdMinutes)
		}
		if stepCmd.QuenchSprayValve <= holdCmd.QuenchSprayValve+0.10 {
			t.Errorf("%d-min hold: first-step spray response %.4f did not rise cleanly above steady hold %.4f",
				holdMinutes, stepCmd.QuenchSprayValve, holdCmd.QuenchSprayValve)
		}
	}
}

func TestQuenchLawMutantsFail(t *testing.T) {
	// Default QuenchPID must set Kd = 0 for slow 15-60 s electric proportional actuators.
	defCfg := model.DefaultControlConfig()
	if defCfg.QuenchPID.Kd != 0 {
		t.Fatalf("expected DefaultControlConfig().QuenchPID.Kd == 0, got %v", defCfg.QuenchPID.Kd)
	}

	// Simulate a slow 25 s electric modulating valve on a 24 cu.ft. wood/salt kiln under a +380 F
	// stoking surge where P-only control with weak proportional gain (no integral + no feedforward)
	// fails to lift spray above the rising evaporation demand and trips >= 200 F, whereas the
	// default P+I + flow-margin feedforward controller holds QuenchOutletTemp < 200 F.
	refIn := model.DefaultSaltKilnInput()
	runSurge := func(useDefaultLaw bool) (tripped bool, peakTempF float64) {
		simCfg := DefaultSimHALConfig()
		simCfg.KilnInput = &refIn
		simCfg.NominalInletTemp = model.FahrenheitToKelvin(2400.0)
		simCfg.PrimaryUnvalvedFlowGPM = 0.0
		simCfg.MaxWaterFlowGPM = 1.45
		simCfg.NominalWaterFlowGPM = 0.80
		simCfg.ValveTimeConst = 25 * time.Second
		simCfg.QuenchTimeConst = 3 * time.Second

		cfg := model.DefaultControlConfig()
		cfg.QuenchPID.MinOutput = 0.48 // 0.48 * 1.45 = 0.696 GPM > 0.665 GPM trip, < 0.72 GPM surge evap!
		cfg.HeaderCapacityGPM = 1.45
		cfg.PrimaryUnvalvedGPM = 0.0
		cfg.DesignEvaporationGPM = 0.578
		cfg.DesignInletTempK = model.FahrenheitToKelvin(2400.0)
		cfg.Safety.MinWaterFlow = model.GPMToCubicMetersPerSec(0.665)

		if !useDefaultLaw {
			// P-only mutant without integral action and without feedforward design metadata:
			// stays pinned at 0.48 floor while T_out == T_sat, then only adds Kp*(T-188) as T climbs,
			// which with Kp=0.015 and a 25 s electric actuator cannot catch the 0.70+ GPM surge before 200 F!
			cfg.QuenchPID.Kp = 0.015
			cfg.QuenchPID.Ki = 0.0
			cfg.QuenchPID.Kd = 0.0
			cfg.DesignEvaporationGPM = 0
			cfg.DesignInletTempK = 0
			cfg.HeaderCapacityGPM = 0
		}

		hal := NewSimHAL(simCfg)
		hal.SetManualStepping(true)
		ctrl, err := NewController(cfg)
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		ctx := context.Background()
		dt := 100 * time.Millisecond

		// 30 s steady pre-surge at 2200 F cruising fire, then a 25 s wood-stoking flashover ramp up to 2680 F (+480 F).
		simCfg.NominalInletTemp = model.FahrenheitToKelvin(2200.0)
		hal = NewSimHAL(simCfg)
		hal.SetManualStepping(true)

		for i := 0; i < 300; i++ {
			st, _ := ctrl.Tick(ctx, hal, dt)
			if st.InterlockActive {
				return true, st.Readings.QuenchOutletTemp.Fahrenheit()
			}
			hal.Step(dt)
		}
		for i := 0; i < 900; i++ { // 90 s stoking surge (ramps +480 F over first 25 s, holds 65 s)
			rampFrac := math.Min(1.0, float64(i)/250.0)
			hal.InjectHeatSpike(model.Kelvin((480.0*rampFrac)/1.8), 0, 2*time.Minute)
			st, _ := ctrl.Tick(ctx, hal, dt)
			tf := st.Readings.QuenchOutletTemp.Fahrenheit()
			if tf > peakTempF {
				peakTempF = tf
			}
			if st.InterlockActive {
				return true, peakTempF
			}
			hal.Step(dt)
		}
		return false, peakTempF
	}

	defTripped, defPeakF := runSurge(true)
	if defTripped || defPeakF >= 200.0 {
		t.Fatalf("expected P+I + flow-margin feedforward law to survive 25s-actuator surge below 200 F, got tripped=%v peak=%.2f F",
			defTripped, defPeakF)
	}
	mutantTripped, mutantPeakF := runSurge(false)
	if !mutantTripped {
		t.Fatalf("expected weak P-only mutant without feedforward/integral to trip >= 200 F on 25s-actuator surge (peak=%.2f F)",
			mutantPeakF)
	}

	// Also verify pure Ki > 0 vs Ki == 0 mutant (same Kp=0.012, no feedforward metadata) starting in the
	// narrow incipient-dryout band (~99.2% evap -> ~194 F > 188 F setpoint, < 200 F trip) followed by a gentle
	// +45 F drift: P+I integrates (T_out - 188 F) up to 100% spray and re-saturates at 183.9 F, while P-only
	// suffers steady-state droop and trips >= 200 F.
	runPureIntegralCheck := func(ki float64) (tripped bool) {
		simCfg := DefaultSimHALConfig()
		simCfg.KilnInput = &refIn
		simCfg.NominalInletTemp = model.FahrenheitToKelvin(2400.0)
		simCfg.MaxWaterFlowGPM = 0.715
		simCfg.NominalWaterFlowGPM = 0.575
		simCfg.ValveTimeConst = 15 * time.Second
		simCfg.QuenchTimeConst = 4 * time.Second

		cfg := model.DefaultControlConfig()
		cfg.QuenchPID.Kp = 0.010
		cfg.QuenchPID.Ki = ki
		cfg.QuenchPID.Kd = 0.0
		cfg.QuenchPID.MinOutput = 0.72 // defaultBias = 0.804 -> 0.575 GPM; at 200 F P-only gives 0.871*0.715 = 0.623 GPM
		cfg.Safety.MinWaterFlow = model.GPMToCubicMetersPerSec(0.45)

		hal := NewSimHAL(simCfg)
		hal.SetManualStepping(true)
		ctrl, err := NewController(cfg)
		if err != nil {
			t.Fatalf("NewController: %v", err)
		}
		ctx := context.Background()
		dt := 100 * time.Millisecond
		for i := 0; i < 1500; i++ { // 150 s gentle drift up to +75 F (evap ~0.635 GPM: > 0.623 GPM P-only @ 200 F, < 0.715 GPM P+I max)
			rampFrac := math.Min(1.0, float64(i)/1200.0)
			hal.InjectHeatSpike(model.Kelvin((75.0*rampFrac)/1.8), 0, 5*time.Minute)
			st, _ := ctrl.Tick(ctx, hal, dt)
			if st.InterlockActive {
				return true
			}
			hal.Step(dt)
		}
		return false
	}
	if runPureIntegralCheck(0.06) {
		t.Fatalf("expected P+I (Ki=0.06) to eliminate steady-state quench droop and survive staged surge")
	}
	if !runPureIntegralCheck(0.0) {
		t.Fatalf("expected P-only mutant (Ki=0) with Kp=0.04 to suffer steady-state droop >= 200 F and trip")
	}
}

func TestFlowDeficitDetectedBeforeTemperature(t *testing.T) {
	cfg := model.DefaultControlConfig()
	cfg.DesignEvaporationGPM = 0.578
	cfg.DesignInletTempK = model.FahrenheitToKelvin(2400.0)
	cfg.HeaderCapacityGPM = 1.445
	cfg.PrimaryUnvalvedGPM = 0.780
	cfg.Safety.MinWaterFlow = model.GPMToCubicMetersPerSec(0.665)

	ctrlBase, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController base: %v", err)
	}
	ctrlDeficit, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController deficit: %v", err)
	}

	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	dt := 100 * time.Millisecond

	// Baseline healthy reading at T_out = 183.9 F (below 188 F setpoint) and 1.15 GPM (> 1.25 * 0.578 = 0.7225 GPM).
	rHealthy := nominalReadings(now)
	rHealthy.QuenchInletTemp = model.FahrenheitToKelvin(2400.0)
	rHealthy.QuenchOutletTemp = model.FahrenheitToKelvin(183.9)
	rHealthy.WaterFlow = model.GPMToCubicMetersPerSec(1.15)
	rHealthy.WaterFlowGPM = 1.15
	baseCmd := ctrlBase.Step(rHealthy, nil, dt, now)
	if ctrlBase.Status().State != StateNormal {
		t.Fatalf("expected StateNormal at healthy 1.15 GPM, got %+v", ctrlBase.Status())
	}

	// Flow sags to 0.69 GPM: strictly ABOVE 0.665 GPM hard trip, and QuenchOutletTemp is STILL 183.9 F
	// (saturated two-phase plateau before dryout!), yet < 1.25 * 0.578 = 0.7225 GPM margin threshold.
	rSag := rHealthy
	rSag.WaterFlow = model.GPMToCubicMetersPerSec(0.69)
	rSag.WaterFlowGPM = 0.69
	sagCmd := ctrlDeficit.Step(rSag, nil, dt, now)
	sagSt := ctrlDeficit.Status()

	if sagSt.InterlockActive || sagCmd.BypassDamperOpen {
		t.Fatalf("expected no hard trip at 0.69 GPM (> 0.665 GPM), got %+v", sagSt)
	}
	if sagSt.State != StateWarning || sagSt.WarningReason != model.WarnLowSprayMargin {
		t.Fatalf("expected tick-1 StateWarning w/ LOW_SPRAY_MARGIN before temperature rises, got state=%s reason=%q",
			sagSt.State, sagSt.WarningReason)
	}
	if sagCmd.QuenchSprayValve <= baseCmd.QuenchSprayValve+0.05 {
		t.Fatalf("expected tick-1 feedforward valve boost on flow sag while T_out=183.9 F: sag=%.4f vs base=%.4f",
			sagCmd.QuenchSprayValve, baseCmd.QuenchSprayValve)
	}

	// Also verify inlet flue temperature surge above DesignInletTemp raises LOW_SPRAY_MARGIN on tick 1 even at T_out=183.9 F!
	ctrlInlet, _ := NewController(cfg)
	rSurge := rHealthy
	rSurge.QuenchInletTemp = model.FahrenheitToKelvin(2550.0)
	surgeCmd := ctrlInlet.Step(rSurge, nil, dt, now)
	surgeSt := ctrlInlet.Status()
	if surgeSt.State != StateWarning || surgeSt.WarningReason != model.WarnLowSprayMargin {
		t.Fatalf("expected tick-1 LOW_SPRAY_MARGIN warning on inlet flue surge > DesignInletTemp, got state=%s reason=%q",
			surgeSt.State, surgeSt.WarningReason)
	}
	if surgeCmd.QuenchSprayValve <= baseCmd.QuenchSprayValve {
		t.Fatalf("expected feedforward boost on inlet surge while T_out=183.9 F: surge=%.4f vs base=%.4f",
			surgeCmd.QuenchSprayValve, baseCmd.QuenchSprayValve)
	}
}

func TestLatchSurvivesRestartAndCorruptFailsSafe(t *testing.T) {
	latchPath := filepath.Join(t.TempDir(), "state", "interlock_latch.json")
	cfg := model.DefaultControlConfig()
	cfg.LatchStatePath = latchPath

	// 1. First controller instance trips on >= 200 F thermal excursion and persists latch atomically.
	ctrl1, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController 1: %v", err)
	}
	now := time.Date(2026, 12, 11, 13, 0, 0, 0, time.UTC)
	dt := 100 * time.Millisecond
	rHot := nominalReadings(now)
	rHot.QuenchOutletTemp = model.FahrenheitToKelvin(204.0)
	cmd1 := ctrl1.Step(rHot, nil, dt, now)
	if !cmd1.BypassDamperOpen || cmd1.TripReason != model.TripHighQuenchTemp {
		t.Fatalf("expected ctrl1 trip HIGH_QUENCH_OUTLET_TEMP, got %+v", cmd1)
	}

	// 2. Simulated systemd / power-cycle restart: new Controller against same latchPath with healthy 183.9 F sensors
	// MUST remain TRIPPED (BlowerVFD=0, QuenchSprayValve=MaxOutput, BypassDamperOpen=true) until explicit Reset!
	ctrl2, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController 2: %v", err)
	}
	if !ctrl2.Status().InterlockActive || ctrl2.Status().State != StateTripped {
		t.Fatalf("expected ctrl2 pre-tick status restored as StateTripped, got %+v", ctrl2.Status())
	}
	now = now.Add(5 * time.Second)
	rCool := nominalReadings(now)
	rCool.QuenchOutletTemp = model.FahrenheitToKelvin(183.9)
	cmd2 := ctrl2.Step(rCool, nil, dt, now)
	if !cmd2.BypassDamperOpen || cmd2.BlowerVFD != 0 || cmd2.TripReason != model.TripHighQuenchTemp {
		t.Fatalf("expected restored latch to hold bypass OPEN on restart despite cool sensors, got %+v", cmd2)
	}

	// 3. Explicit operator ResetInterlock() clears latch and persists unlatched state to disk.
	if err := ctrl2.ResetInterlock(); err != nil {
		t.Fatalf("ResetInterlock on ctrl2 after cooling failed: %v", err)
	}
	ctrl3, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController 3: %v", err)
	}
	if ctrl3.Status().InterlockActive || ctrl3.Status().State != StateNormal {
		t.Fatalf("expected ctrl3 to start StateNormal after persisted reset, got %+v", ctrl3.Status())
	}

	// 4. Corrupt / truncated latch file MUST fail SAFE into TRIPPED (TripLatchCorrupt), never open/normal!
	if err := os.WriteFile(latchPath, []byte("{corrupt-truncated-json"), 0o640); err != nil {
		t.Fatalf("write corrupt latch file: %v", err)
	}
	ctrl4, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController 4: %v", err)
	}
	now = now.Add(time.Second)
	cmd4 := ctrl4.Step(nominalReadings(now), nil, dt, now)
	if !cmd4.BypassDamperOpen || cmd4.TripReason != model.TripLatchCorrupt {
		t.Fatalf("expected corrupt latch file to fail SAFE into TripLatchCorrupt, got %+v", cmd4)
	}
}

func TestLossOfDraftAlarmsKeepingBlowerFull(t *testing.T) {
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	now := time.Date(2026, 12, 11, 14, 0, 0, 0, time.UTC)
	dt := 100 * time.Millisecond

	// Simulate clogged wet stage / positive firebox pressure (+15 Pa, well inside 248.8 Pa EXCESSIVE_DRAFT limit)
	// so draft PID drives BlowerVFD to 100% (1.0) while filteredDraft stays >= 0 Pa.
	stepPositiveDraft := func(seconds int) model.ControlStatus {
		for i := 0; i < seconds*10; i++ {
			now = now.Add(dt)
			r := nominalReadings(now)
			r.DraftPa = 15.0
			r.DraftInWC = r.DraftPa.InWC()
			_ = ctrl.Step(r, nil, dt, now)
		}
		return ctrl.Status()
	}

	// At 10 s (< 15 s delay): blower reaches 100%, no LOSS_OF_DRAFT warning yet, zero bypass trip.
	st10 := stepPositiveDraft(10)
	if st10.InterlockActive || st10.Commands.BypassDamperOpen {
		t.Fatalf("unexpected bypass trip during positive draft at 10 s: %+v", st10)
	}
	if st10.WarningReason == model.WarnLossOfDraft {
		t.Fatalf("expected no LOSS_OF_DRAFT warning before 15 s delay, got %+v", st10)
	}

	// Advance another 8 s (18 s total >= 15 s delay): MUST raise StateWarning (LOSS_OF_DRAFT)
	// while KEEPING BlowerVFD == 1.0 and BypassDamperOpen == false (never stopping ID fan on positive pressure!).
	st18 := stepPositiveDraft(8)
	if st18.InterlockActive || st18.Commands.BypassDamperOpen {
		t.Fatalf("CRITICAL PROCESS-SAFETY VIOLATION: positive kiln pressure must NEVER trip/stop ID blower: %+v", st18)
	}
	if st18.State != StateWarning || st18.WarningReason != model.WarnLossOfDraft {
		t.Fatalf("expected StateWarning w/ LOSS_OF_DRAFT after >=15 s at 100%% VFD, got state=%s warn=%q",
			st18.State, st18.WarningReason)
	}
	if st18.Commands.BlowerVFD < 0.99 {
		t.Fatalf("expected BlowerVFD held at ~1.0 during LOSS_OF_DRAFT, got %.3f", st18.Commands.BlowerVFD)
	}

	// Recover negative draft (-12.45 Pa) -> warning clears back to StateNormal.
	for i := 0; i < 30; i++ {
		now = now.Add(dt)
		_ = ctrl.Step(nominalReadings(now), nil, dt, now)
	}
	if ctrl.Status().State != StateNormal {
		t.Fatalf("expected LOSS_OF_DRAFT warning to clear once negative draft recovers, got %+v", ctrl.Status())
	}

	// During StokeHold (with VFD frozen at 1.0), LOSS_OF_DRAFT delay extends from 15 s to 60 s.
	// First drive VFD to 1.0 for 5 s, then engage StokeHold.
	_ = stepPositiveDraft(5)
	ctrl.SetStokeHold(true)
	st35 := stepPositiveDraft(30) // ~35 s total < 60 s StokeHold allowance
	if st35.WarningReason == model.WarnLossOfDraft {
		t.Fatalf("expected StokeHold to suppress LOSS_OF_DRAFT until 60 s, got warning at ~35 s: %+v", st35)
	}
	st68 := stepPositiveDraft(33) // > 60 s even in StokeHold
	if st68.State != StateWarning || st68.WarningReason != model.WarnLossOfDraft || st68.InterlockActive {
		t.Fatalf("expected LOSS_OF_DRAFT warning (non-tripping) after >60 s in StokeHold, got %+v", st68)
	}
}

func TestDamperFeedbackMismatch(t *testing.T) {
	cfg := model.DefaultControlConfig()
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	dt := time.Second

	// 1. Normal run (wantOpen = false), but Belimo -S proof switch reports open = true (motorized closing takes ~150 s).
	// Must NOT trip at 170 s (< 180 s grace), and MUST trip BYPASS_DAMPER_FAULT after 180 s!
	openTrue := true
	openFalse := false
	for sec := 1; sec <= 170; sec++ {
		now = now.Add(dt)
		r := nominalReadings(now)
		r.BypassDamperOpen = &openTrue
		cmd := ctrl.Step(r, nil, dt, now)
		if cmd.BypassDamperOpen {
			t.Fatalf("damper close transit false-tripped at %d s (< 180 s grace): %+v", sec, cmd)
		}
	}
	for sec := 171; sec <= 185; sec++ {
		now = now.Add(dt)
		r := nominalReadings(now)
		r.BypassDamperOpen = &openTrue
		_ = ctrl.Step(r, nil, dt, now)
	}
	if !ctrl.Status().InterlockActive || ctrl.Status().Commands.TripReason != model.TripDamperFault {
		t.Fatalf("expected TripDamperFault after >180 s unclosed bypass damper, got %+v", ctrl.Status())
	}

	// 2. Separate controller trips on water loss (wantOpen = true), but damper jams closed (open = false).
	// Within 55 s (< 65 s cold-winter -30 C spring-return grace per Belimo NFB24-SR-S datasheet), TripReason
	// remains QUENCH_WATER_LOSS; after >65 s, even if water flow recovers, stuck-closed damper escalates to
	// BYPASS_DAMPER_FAULT and blocks Reset!
	ctrl2, _ := NewController(cfg)
	now = now.Add(time.Second)
	rLowWater := nominalReadings(now)
	rLowWater.WaterFlow = model.GPMToCubicMetersPerSec(0.10)
	rLowWater.WaterFlowGPM = 0.10
	rLowWater.BypassDamperOpen = &openFalse
	_ = ctrl2.Step(rLowWater, nil, dt, now)

	// Restore water immediately, while damper remains stuck closed (open = false).
	for sec := 1; sec <= 55; sec++ {
		now = now.Add(dt)
		r := nominalReadings(now)
		r.BypassDamperOpen = &openFalse
		_ = ctrl2.Step(r, nil, dt, now)
	}
	if ctrl2.Status().Commands.TripReason != model.TripWaterLoss {
		t.Fatalf("expected TripWaterLoss during 55 s spring-return transit (< 65 s), got %s", ctrl2.Status().Commands.TripReason)
	}
	for sec := 56; sec <= 70; sec++ {
		now = now.Add(dt)
		r := nominalReadings(now)
		r.BypassDamperOpen = &openFalse
		_ = ctrl2.Step(r, nil, dt, now)
	}
	if ctrl2.Status().Commands.TripReason != model.TripDamperFault {
		t.Fatalf("expected escalation to TripDamperFault when damper stays jammed closed >65 s, got %s",
			ctrl2.Status().Commands.TripReason)
	}
	if err := ctrl2.ResetInterlock(); err == nil {
		t.Fatal("expected ResetInterlock to be blocked while bypass damper proof switch reports jammed closed")
	}

	// Once damper finally reaches open = true, active fault clears and ResetInterlock succeeds!
	now = now.Add(dt)
	rOpened := nominalReadings(now)
	rOpened.BypassDamperOpen = &openTrue
	_ = ctrl2.Step(rOpened, nil, dt, now)
	if err := ctrl2.ResetInterlock(); err != nil {
		t.Fatalf("expected ResetInterlock to succeed once damper reached expected open position: %v", err)
	}
}

func TestExampleConfigFeedforwardAndLatchPersistError(t *testing.T) {
	raw, err := os.ReadFile("../../configs/kilnscrub.example.json")
	if err != nil {
		t.Fatalf("read configs/kilnscrub.example.json: %v", err)
	}
	dcfg, err := ParseDaemonConfig(raw)
	if err != nil {
		t.Fatalf("ParseDaemonConfig(example): %v", err)
	}
	if dcfg.Control.LatchStatePath == "" {
		t.Fatal("expected configs/kilnscrub.example.json to carry non-empty control.latch_state_path")
	}
	if dcfg.Control.DesignEvaporationGPM <= 0 || dcfg.Control.HeaderCapacityGPM <= 0 || dcfg.Control.PrimaryUnvalvedGPM <= 0 {
		t.Fatalf("expected example config to carry Stage 1 spray design capacities, got evap=%.3f header=%.3f primary=%.3f",
			dcfg.Control.DesignEvaporationGPM, dcfg.Control.HeaderCapacityGPM, dcfg.Control.PrimaryUnvalvedGPM)
	}
	if dcfg.Control.QuenchPID.Kd != 0 {
		t.Errorf("expected example config quench_pid.kd == 0, got %v", dcfg.Control.QuenchPID.Kd)
	}
	if dcfg.Sim.KilnInput == nil {
		t.Fatal("expected example config sim.kiln_input to be populated")
	}

	// 1. Controller started on example config raises LOW_SPRAY_MARGIN when flow drops below 1.25x design evaporation
	// while remaining above the software low-water trip threshold.
	cfg := dcfg.Control
	cfg.LatchStatePath = filepath.Join(t.TempDir(), "example_latch.json")
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController(example): %v", err)
	}
	now := time.Date(2026, 12, 11, 16, 0, 0, 0, time.UTC)
	lowMarginGPM := 1.19 * cfg.DesignEvaporationGPM // > 1.15x trip, < 1.25x margin threshold
	r := model.SensorReadings{
		DraftPa:             cfg.TargetDraftPa,
		DraftInWC:           cfg.TargetDraftInWC,
		QuenchInletTemp:     cfg.DesignInletTempK,
		QuenchOutletTemp:    cfg.DesignAdiabaticSatTempK,
		WaterFlow:           model.GPMToCubicMetersPerSec(lowMarginGPM),
		WaterFlowGPM:        lowMarginGPM,
		SumpPH:              8.0,
		BlowerSpeedFraction: 0.5,
		Timestamp:           now,
	}
	_ = ctrl.Step(r, nil, cfg.LoopInterval, now)
	st := ctrl.Status()
	if st.InterlockActive {
		t.Fatalf("unexpected hard trip at %.3f GPM (> %.3f GPM trip): %+v", lowMarginGPM, cfg.Safety.MinWaterFlow.GPM(), st)
	}
	if st.State != StateWarning || st.WarningReason != model.WarnLowSprayMargin {
		t.Fatalf("expected StateWarning (%s) at %.3f GPM (< 1.25x evap %.3f GPM), got state=%s warn=%s",
			model.WarnLowSprayMargin, lowMarginGPM, 1.25*cfg.DesignEvaporationGPM, st.State, st.WarningReason)
	}

	// 2. Failing latch write on runtime trip is recorded and surfaced in ControlStatus.LatchPersistError (not discarded).
	baseDir := t.TempDir()
	blockerPath := filepath.Join(baseDir, "runtime_blocker")
	badCfg := dcfg.Control
	badCfg.LatchStatePath = filepath.Join(blockerPath, "latch.json")
	badCtrl, err := NewController(badCfg) // blockerPath does not exist yet -> ENOENT -> starts NORMAL
	if err != nil {
		t.Fatalf("NewController(badPath): %v", err)
	}
	if err := os.WriteFile(blockerPath, []byte("regular-file-blocks-mkdir"), 0o600); err != nil {
		t.Fatalf("write blocker file: %v", err)
	}
	rTrip := r
	rTrip.QuenchOutletTemp = model.FahrenheitToKelvin(205.0)
	_ = badCtrl.Step(rTrip, nil, badCfg.LoopInterval, now.Add(time.Second))
	tripSt := badCtrl.Status()
	if !tripSt.InterlockActive || tripSt.Commands.TripReason != model.TripHighQuenchTemp || tripSt.LatchPersistError == "" {
		t.Fatalf("expected failing runtime latch write to surface in ControlStatus.LatchPersistError, got %+v", tripSt)
	}
}

func TestClosedLoopOutputFloorProtectsColdLightOff(t *testing.T) {
	// Closed-loop verification on a fully_modulated 2.5x header during cool kiln light-off (450 F inlet -> ~125 F outlet << 188 F SP):
	// negative temperature error e = T_out - T_sp ~ -35 K drives unsaturated PID output well below MinOutput (0.65).
	// With the output floor active, SimHAL spray flow holds at >= 0.65 * 1.445 = 0.939 GPM > 0.67 GPM trip;
	// if the output floor were removed, valve command would collapse and trip QUENCH_WATER_LOSS.
	refIn := model.DefaultSaltKilnInput()
	refIn.PeakExitTempF = 450.0
	sp := model.ComputeQuenchSpraySpec(0.5776, model.QuenchSprayFullyModulated)

	cfg := model.DefaultControlConfig()
	cfg.QuenchSprayMode = model.QuenchSprayFullyModulated
	cfg.DesignEvaporationGPM = 0.5776
	cfg.DesignInletTempK = model.FahrenheitToKelvin(2400.0)
	cfg.DesignAdiabaticSatTempK = model.FahrenheitToKelvin(183.9)
	cfg.PrimaryUnvalvedGPM = 0
	cfg.HeaderCapacityGPM = sp.HeaderCapacityGPM
	cfg.QuenchPID.MinOutput = sp.RecommendedMinOutput
	cfg.Safety.MinWaterFlow = model.GPMToCubicMetersPerSec(sp.SoftwareTripGPM)

	simCfg := DefaultSimHALConfig()
	simCfg.KilnInput = &refIn
	simCfg.NominalInletTemp = model.FahrenheitToKelvin(450.0)
	simCfg.BaselineQuenchTemp = model.FahrenheitToKelvin(125.0)
	simCfg.MaxWaterFlowGPM = sp.HeaderCapacityGPM
	simCfg.PrimaryUnvalvedFlowGPM = 0
	simCfg.NominalWaterFlowGPM = sp.SteadySprayGPM
	simCfg.ValveTimeConst = 5 * time.Second

	hal := NewSimHAL(simCfg)
	hal.SetManualStepping(true)
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	ctx := context.Background()
	dt := 100 * time.Millisecond
	for i := 0; i < 600; i++ {
		st, err := ctrl.Tick(ctx, hal, dt)
		if err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
		if st.InterlockActive || st.Commands.BypassDamperOpen {
			t.Fatalf("closed-loop cold light-off tripped at tick %d (reason=%s, flow=%.3f GPM, cmd=%.3f)",
				i, st.Commands.TripReason, st.Readings.WaterFlowGPM, st.Commands.QuenchSprayValve)
		}
		if st.Commands.QuenchSprayValve < cfg.QuenchPID.MinOutput-1e-6 {
			t.Fatalf("QuenchSprayValve %.4f fell below MinOutput %.4f", st.Commands.QuenchSprayValve, cfg.QuenchPID.MinOutput)
		}
		hal.Step(dt)
	}
}

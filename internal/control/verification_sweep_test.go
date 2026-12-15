package control

import (
	"math"
	"testing"
	"time"

	"github.com/AaronFilson/kilnscrub/pkg/model"
)

type dummySerialFlusher struct{}

func (dummySerialFlusher) Read(p []byte) (int, error)    { return 0, nil }
func (dummySerialFlusher) Write(p []byte) (int, error)   { return len(p), nil }
func (dummySerialFlusher) Close() error                  { return nil }
func (dummySerialFlusher) SetDeadline(t time.Time) error { return nil }
func (dummySerialFlusher) FlushInput() error             { return nil }

func TestVerificationSweep_ControlsSafetyAndModbusAlignment(t *testing.T) {
	// 1. Jammed-closed Belimo -S bypass damper escalates to TripDamperFault even during active thermal/water trip.
	cfg := model.DefaultControlConfig()
	im, err := NewInterlock(cfg.Safety)
	if err != nil {
		t.Fatalf("NewInterlock: %v", err)
	}
	now := time.Now()

	// Trigger TripHighQuenchTemp first while bypass damper proof switch falsely remains CLOSED (false).
	hotClosed := model.SensorReadings{
		DraftPa:          -12.5,
		QuenchInletTemp:  model.FahrenheitToKelvin(1800.0),
		QuenchOutletTemp: model.FahrenheitToKelvin(215.0),
		WaterFlow:        model.GPMToCubicMetersPerSec(1.2),
		WaterFlowGPM:     1.2,
		SumpPH:           8.0,
		BypassDamperOpen: boolPtr(false),
		Timestamp:        now,
	}
	st1 := im.Evaluate(hotClosed, nil, now)
	if !st1.BypassDamperOpen || st1.TripReason != model.TripHighQuenchTemp {
		t.Fatalf("expected initial TripHighQuenchTemp, got damperOpen=%v reason=%q", st1.BypassDamperOpen, st1.TripReason)
	}
	// First post-trip tick starts the damper mismatch timer; after >65s spring-return open transit grace,
	// jammed-closed damper MUST escalate to TripDamperFault!
	tMid := now.Add(500 * time.Millisecond)
	hotClosed.Timestamp = tMid
	_ = im.Evaluate(hotClosed, nil, tMid)
	tLater := now.Add(70 * time.Second)
	hotClosed.Timestamp = tLater
	st2 := im.Evaluate(hotClosed, nil, tLater)
	if st2.TripReason != model.TripDamperFault {
		t.Errorf("jammed-closed bypass damper during active TripHighQuenchTemp failed to escalate: got %q, want %q",
			st2.TripReason, model.TripDamperFault)
	}

	// 2. Default Modbus DraftPa register scale (0.1 Pa/count) encodes stoke-hold (+622.7 Pa) & over-draft (-373.6 Pa)
	// cleanly inside int16 range [-32768, 32767] without overflow.
	mcfg := DefaultModbusConfig()
	if mcfg.Registers.DraftPa.Scale != 0.1 {
		t.Errorf("DefaultModbusConfig().Registers.DraftPa.Scale = %v, want 0.1", mcfg.Registers.DraftPa.Scale)
	}
	for _, pa := range []float64{+622.72, -373.63, -12.5} {
		raw := math.Round(pa / mcfg.Registers.DraftPa.Scale)
		if raw < -32768 || raw > 32767 {
			t.Errorf("draft %.2f Pa overflows int16 at scale %v (raw=%.0f)", pa, mcfg.Registers.DraftPa.Scale, raw)
		}
	}

	// 3. Modbus RTU V1.02 t3.5 baud-dependent inter-frame delay on serial transports.
	rtu, err := NewModbusRTUClient(dummySerialFlusher{}, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("NewModbusRTUClient: %v", err)
	}
	rtu.SetInterFrameDelayForBaud(1200)
	if rtu.interFrameDelay < 32*time.Millisecond {
		t.Errorf("1200 baud t3.5 = %v, want >= 32 ms per Modbus V1.02", rtu.interFrameDelay)
	}
	rtu.SetInterFrameDelayForBaud(9600)
	if rtu.interFrameDelay < 4*time.Millisecond {
		t.Errorf("9600 baud t3.5 = %v, want >= 4.0 ms per Modbus V1.02", rtu.interFrameDelay)
	}
	rtu.SetInterFrameDelayForBaud(38400)
	if rtu.interFrameDelay != 1750*time.Microsecond {
		t.Errorf("38400 baud t3.5 = %v, want 1.75 ms per Modbus V1.02", rtu.interFrameDelay)
	}

	// 4. ParseDaemonConfig preserves explicit target_draft_pa & draft_filter_time_const_ns without clobbering.
	rawJSON := []byte(`{
		"hal_mode": "sim",
		"control": {
			"target_draft_pa": -25.0,
			"draft_filter_time_const_ns": 500000000
		}
	}`)
	parsed, err := ParseDaemonConfig(rawJSON)
	if err != nil {
		t.Fatalf("ParseDaemonConfig: %v", err)
	}
	if math.Abs(float64(parsed.Control.TargetDraftPa)-(-25.0)) > 1e-6 {
		t.Errorf("ParseDaemonConfig clobbered explicit target_draft_pa=-25.0 -> %v", parsed.Control.TargetDraftPa)
	}
	if parsed.Control.DraftFilterTimeConst != 500*time.Millisecond {
		t.Errorf("ParseDaemonConfig clobbered explicit draft_filter_time_const_ns -> %v", parsed.Control.DraftFilterTimeConst)
	}

	// 5. Controller.SetSetpoints updates quenchBias, and ResetInterlock restores WarningReason/WarningReasons in StateWarning.
	cfg.DesignEvaporationGPM = 0.95
	cfg.Safety.MinWaterFlow = model.GPMToCubicMetersPerSec(1.10)
	cfg.HeaderCapacityGPM = 2.40
	cfg.PrimaryUnvalvedGPM = 0.60
	cfg.DesignAdiabaticSatTempK = model.FahrenheitToKelvin(176.0)
	ctrl, err := NewController(cfg)
	if err != nil {
		t.Fatalf("NewController: %v", err)
	}
	oldBias := ctrl.quenchBias
	spF := 192.0
	if _, err := ctrl.SetSetpoints(nil, &spF); err != nil {
		t.Fatalf("SetSetpoints: %v", err)
	}
	if ctrl.quenchBias == oldBias {
		t.Errorf("SetSetpoints did not recompute quenchBias (remained %.4f)", ctrl.quenchBias)
	}

	// Trip then recover with low pH warning active: ResetInterlock must populate WarningReason & WarningReasons.
	lowPHHot := model.SensorReadings{
		DraftPa:          -12.5,
		QuenchInletTemp:  model.FahrenheitToKelvin(1800.0),
		QuenchOutletTemp: model.FahrenheitToKelvin(210.0),
		WaterFlow:        model.GPMToCubicMetersPerSec(1.5),
		WaterFlowGPM:     1.5,
		SumpPH:           5.5,
		Timestamp:        now,
	}
	ctrl.Step(lowPHHot, nil, time.Second, now)
	lowPHCool := lowPHHot
	lowPHCool.QuenchOutletTemp = model.FahrenheitToKelvin(175.0)
	lowPHCool.Timestamp = now.Add(time.Second)
	ctrl.Step(lowPHCool, nil, time.Second, now.Add(time.Second))
	if err := ctrl.ResetInterlock(); err != nil {
		t.Fatalf("ResetInterlock: %v", err)
	}
	postReset := ctrl.Status()
	if postReset.State != StateWarning || postReset.WarningReason != model.WarnSumpPH || len(postReset.WarningReasons) != 1 || postReset.WarningReasons[0] != model.WarnSumpPH {
		t.Errorf("ResetInterlock with low pH gave state=%q reason=%q reasons=%v, want StateWarning / %q",
			postReset.State, postReset.WarningReason, postReset.WarningReasons, model.WarnSumpPH)
	}
}

func boolPtr(b bool) *bool { return &b }

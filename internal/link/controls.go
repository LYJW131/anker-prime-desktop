package link

import (
	"context"
	"fmt"
	"time"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/ff09"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
)

const (
	historyMaxPages = 32
	customAckGrace  = 1500 * time.Millisecond
)

// sendWrite sends a control command, validates its ACK, and refreshes the
// snapshot on models whose settings echo only in 0x0200 (the power bank).
func (s *session) sendWrite(ctx context.Context, st ff09.Step, allowIntermediateBadBody bool) error {
	st.ExpectReply = true
	pause := st.Pause
	if allowIntermediateBadBody {
		// Defer post-step drain until after any follow-up 0x00 ACK arrives;
		// otherwise draining PauseSelect (150ms) inside step() swallows the
		// final 0x00 ACK that A2687 emits ~119ms after its intermediate 0x04.
		st.Pause = 0
	}
	reply, err := s.step(ctx, st)
	if err != nil {
		return err
	}
	ack, err := ff09.ParseAck(reply)
	if err != nil {
		return err
	}
	// A2687 custom mode activation (0x0206 mode=2) emits an intermediate
	// 0x04 ACK ~119 ms before the final 0x00 ACK.
	if !ack.OK() && allowIntermediateBadBody && ack.Result == ff09.ResultBadBody {
		if follow, err := s.await(ctx, st.Command, customAckGrace); err == nil {
			if nextAck, err := ff09.ParseAck(follow); err == nil {
				ack = nextAck
			}
		}
	}
	if allowIntermediateBadBody && pause > 0 {
		s.drain(ctx, pause)
	}
	if !ack.OK() {
		return &CommandRejectedError{Command: st.Command, Result: ack.Result}
	}
	// Power bank settings echo only in 0x0200 snapshots, not in 0x0300.
	if !s.d.cfg.Model.Realtime {
		_ = s.arm(ctx)
		s.drain(ctx, 250*time.Millisecond)
	}
	return nil
}

// fetchPortHistory paginates 0x020C / 0x0A0C until EOF and returns all valid samples.
func (s *session) fetchPortHistory(ctx context.Context) (*device.PortHistory, error) {
	hist := &device.PortHistory{FetchedAt: time.Now()}
	for pageIdx := range historyMaxPages {
		st := ff09.ChargerPortHistoryStep(pageIdx > 0, ff09.EpochOf(time.Now()))
		st.Pause = 0
		reply, err := s.step(ctx, st)
		if err != nil {
			return nil, err
		}
		page := ff09.ParseChargerHistoryPage(reply)
		if page.SpanMinutes > 0 {
			hist.SpanMinutes = page.SpanMinutes
		}
		for _, sample := range page.Samples {
			var ds device.PortHistorySample
			for i := range 3 {
				ds.Ports[i] = device.PortHistoryReading{
					Present:  sample.Ports[i].Present,
					VoltageV: sample.Ports[i].VoltageV,
					CurrentA: sample.Ports[i].CurrentA,
					PowerW:   sample.Ports[i].PowerW,
				}
			}
			hist.Samples = append(hist.Samples, ds)
		}
		if page.EOF || page.Count == 0 {
			break
		}
	}
	return hist, nil
}

// --- Shared device controls ------------------------------------------------

// SetBrightness sets screen brightness (0..100%).
func (d *Device) SetBrightness(ctx context.Context, percent int) error {
	if !d.cfg.Model.DisplayBrightness {
		return fmt.Errorf("model %s has no brightness control", d.cfg.Model.ID)
	}
	if percent < 0 || percent > 100 {
		return fmt.Errorf("brightness %d out of range 0..100", percent)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		now := ff09.EpochOf(time.Now())
		var (
			st  ff09.Step
			err error
		)
		if d.cfg.Model.Family == model.FamilyPowerBank {
			st, err = ff09.PowerBankBrightnessStep(uint8(percent), now)
		} else {
			st, err = ff09.ChargerBrightnessStep(uint8(percent), now)
		}
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetAutoLock sets the screen auto-lock timeout preset index.
func (d *Device) SetAutoLock(ctx context.Context, idx int) error {
	if d.cfg.Model.AutoLockCount <= 0 || idx < 0 || idx >= d.cfg.Model.AutoLockCount {
		return fmt.Errorf("auto-lock index %d invalid for %s", idx, d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		now := ff09.EpochOf(time.Now())
		var (
			st  ff09.Step
			err error
		)
		if d.cfg.Model.Family == model.FamilyPowerBank {
			st, err = ff09.PowerBankAutoLockStep(uint8(idx), now)
		} else {
			st, err = ff09.ChargerAutoLockStep(uint8(idx), now)
		}
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetLanguage sets the on-device UI language index.
func (d *Device) SetLanguage(ctx context.Context, lang int) error {
	if d.cfg.Model.LanguageCount <= 0 || lang < 0 || lang >= d.cfg.Model.LanguageCount {
		return fmt.Errorf("language %d invalid for %s", lang, d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		now := ff09.EpochOf(time.Now())
		var (
			st  ff09.Step
			err error
		)
		if d.cfg.Model.Family == model.FamilyPowerBank {
			st, err = ff09.PowerBankLanguageStep(uint8(lang), now)
		} else {
			st, err = ff09.ChargerLanguageStep(uint8(lang), now)
		}
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetProtocolMask writes per-port fast-charge protocol enable masks (0x021D).
func (d *Device) SetProtocolMask(ctx context.Context, masks []uint16) error {
	if d.cfg.Model.ProtocolPorts <= 0 || len(masks) != d.cfg.Model.ProtocolPorts {
		return fmt.Errorf("model %s expects %d protocol masks, got %d", d.cfg.Model.ID, d.cfg.Model.ProtocolPorts, len(masks))
	}
	allowed := d.cfg.Model.ProtocolBits
	return d.do(ctx, func(ctx context.Context, s *session) error {
		var st ff09.Step
		if d.cfg.Model.Family == model.FamilyPowerBank {
			st = ff09.PowerBankProtocolMaskStep(masks[0]&allowed, masks[1]&allowed, ff09.EpochOf(time.Now()))
		} else {
			st = ff09.ChargerProtocolMaskStep(masks[0]&allowed, masks[1]&allowed, masks[2]&allowed)
		}
		return s.sendWrite(ctx, st, false)
	})
}

// --- Charger (A2687) controls ----------------------------------------------

// SetPortSwitch toggles output power on one charger port (0=C1, 1=C2, 2=C3).
func (d *Device) SetPortSwitch(ctx context.Context, port int, enabled bool) error {
	if !d.cfg.Model.PortControl {
		return fmt.Errorf("model %s has no port switch control", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.ChargerPortSwitchStep(uint8(port), enabled, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetPortCountdown sets or cancels (seconds == 0) an auto-off timer on a port.
func (d *Device) SetPortCountdown(ctx context.Context, port int, seconds uint32) error {
	if !d.cfg.Model.PortControl {
		return fmt.Errorf("model %s has no port countdown control", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.ChargerPortCountdownStep(uint8(port), seconds, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetChargerMode switches between AI 2.0 (0), Standard (1), and Custom (2).
func (d *Device) SetChargerMode(ctx context.Context, mode uint8, custom *device.CustomModeParams) error {
	if !d.cfg.Model.ChargingModes || d.cfg.Model.Family != model.FamilyCharger {
		return fmt.Errorf("model %s does not support charger modes", d.cfg.Model.ID)
	}
	var wireCustom *ff09.ChargerCustomProfile
	if custom != nil {
		wireCustom = &ff09.ChargerCustomProfile{
			ProfileID: custom.ProfileID,
			AutoExit:  custom.AutoExit,
			C1Watts:   custom.C1Watts,
			C2Watts:   custom.C2Watts,
			C3Watts:   custom.C3Watts,
		}
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.ChargerModeStep(mode, wireCustom, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, mode == ff09.ChargerModeCustom)
	})
}

// SetChargerFixedAlloc selects Standard-mode allocation (0=C1 priority, 1=dual laptop).
func (d *Device) SetChargerFixedAlloc(ctx context.Context, preset uint8) error {
	if !d.cfg.Model.ChargingModes || d.cfg.Model.Family != model.FamilyCharger {
		return fmt.Errorf("model %s has no fixed allocation preset", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.ChargerFixedAllocStep(preset, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// DeleteChargerCustomMode deletes a stored custom power profile on the charger.
func (d *Device) DeleteChargerCustomMode(ctx context.Context, profileID uint8) error {
	if !d.cfg.Model.CustomPowerMode {
		return fmt.Errorf("model %s has no custom power mode", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.ChargerDeleteCustomModeStep(profileID, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetScreenOrientation sets manual screen orientation (0=Up, 1=Left, 2=Down, 3=Right).
func (d *Device) SetScreenOrientation(ctx context.Context, orient uint8) error {
	if !d.cfg.Model.ScreenRotation {
		return fmt.Errorf("model %s has no screen rotation control", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.ChargerOrientationStep(orient, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetAutoRotate toggles gyroscope screen auto-rotation.
func (d *Device) SetAutoRotate(ctx context.Context, enabled bool) error {
	if !d.cfg.Model.ScreenRotation {
		return fmt.Errorf("model %s has no auto-rotate control", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.ChargerAutoRotateStep(enabled, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

// SetScreensaverEnabled toggles screensaver display ON/OFF (0x021F 14B).
func (d *Device) SetScreensaverEnabled(ctx context.Context, enabled bool) error {
	if !d.cfg.Model.ScreensaverToggle {
		return fmt.Errorf("model %s has no screensaver toggle", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.ChargerScreensaverDisplayStep(enabled, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

// FetchPortHistory reads the charger's 6-hour port history over 0x020C.
func (d *Device) FetchPortHistory(ctx context.Context) (*device.PortHistory, error) {
	if !d.cfg.Model.PortHistory {
		return nil, fmt.Errorf("model %s has no port history", d.cfg.Model.ID)
	}
	var out *device.PortHistory
	err := d.do(ctx, func(ctx context.Context, s *session) error {
		var err error
		out, err = s.fetchPortHistory(ctx)
		return err
	})
	return out, err
}

// --- Power Bank (A110G) controls -------------------------------------------

// SetAlwaysOnActive toggles keeping the screen awake while power is flowing.
func (d *Device) SetAlwaysOnActive(ctx context.Context, enabled bool) error {
	if !d.cfg.Model.AlwaysOnActive {
		return fmt.Errorf("model %s has no always-on control", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.PowerBankAlwaysOnStep(enabled, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

// SetPowerBankMode switches charging mode (0=Smart, 2=Longevity, 3=Custom).
func (d *Device) SetPowerBankMode(ctx context.Context, mode uint8, custom *device.PowerBankCustomModeParams) error {
	if !d.cfg.Model.ChargingModes || d.cfg.Model.Family != model.FamilyPowerBank {
		return fmt.Errorf("model %s does not support power bank modes", d.cfg.Model.ID)
	}
	var wireCustom *ff09.PowerBankCustomProfile
	if custom != nil {
		wireCustom = &ff09.PowerBankCustomProfile{
			ProfileID: custom.ProfileID,
			Flags:     custom.Flags,
			C1Out:     custom.C1OutW,
			C1In:      custom.C1InW,
			C2Out:     custom.C2OutW,
			C2In:      custom.C2InW,
			AOut:      custom.AOutW,
		}
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.PowerBankModeStep(mode, wireCustom, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetPomodoroEnabled toggles Pomodoro shake-to-start.
func (d *Device) SetPomodoroEnabled(ctx context.Context, enabled bool) error {
	if !d.cfg.Model.Pomodoro {
		return fmt.Errorf("model %s has no Pomodoro timer", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.PowerBankPomodoroSwitchStep(enabled, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

// SetPomodoroSeconds sets the Pomodoro countdown duration in seconds (300..7200).
func (d *Device) SetPomodoroSeconds(ctx context.Context, seconds uint16) error {
	if !d.cfg.Model.Pomodoro {
		return fmt.Errorf("model %s has no Pomodoro timer", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.PowerBankPomodoroDurationStep(seconds, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetClockEnabled toggles the clock screensaver.
func (d *Device) SetClockEnabled(ctx context.Context, enabled bool) error {
	if !d.cfg.Model.ClockScreensaver {
		return fmt.Errorf("model %s has no clock screensaver", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.PowerBankClockSwitchStep(enabled, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

// SetClockStyle sets the standard clock screensaver theme (0=Theme 1, 1=Theme 2, 2=Theme 3).
func (d *Device) SetClockStyle(ctx context.Context, styleIdx uint32) error {
	if !d.cfg.Model.ClockScreensaver {
		return fmt.Errorf("model %s has no clock screensaver", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.PowerBankClockStyleStep(styleIdx, 0, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetClockCustomText switches the clock screensaver to Custom Display with 1..8 ASCII letters/spaces.
func (d *Device) SetClockCustomText(ctx context.Context, text string) error {
	if !d.cfg.Model.ClockCustomText {
		return fmt.Errorf("model %s has no custom clock display text", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st, err := ff09.PowerBankClockCustomTextStep(text, ff09.EpochOf(time.Now()))
		if err != nil {
			return err
		}
		return s.sendWrite(ctx, st, false)
	})
}

// SetClockAlways sets clock screensaver effective time (false=self-charging only, true=always).
func (d *Device) SetClockAlways(ctx context.Context, always bool) error {
	if !d.cfg.Model.ClockScreensaver {
		return fmt.Errorf("model %s has no clock screensaver", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.PowerBankClockEffectiveStep(always, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

// SetClockFormat12h switches clock screensaver format (false=24h, true=12h).
func (d *Device) SetClockFormat12h(ctx context.Context, use12h bool) error {
	if !d.cfg.Model.ClockScreensaver {
		return fmt.Errorf("model %s has no clock screensaver", d.cfg.Model.ID)
	}
	return d.do(ctx, func(ctx context.Context, s *session) error {
		st := ff09.PowerBankClockFormatStep(use12h, ff09.EpochOf(time.Now()))
		return s.sendWrite(ctx, st, false)
	})
}

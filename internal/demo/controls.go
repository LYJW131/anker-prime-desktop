package demo

import (
	"math"
	"time"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
)

func demoPortHistory(now time.Time) *device.PortHistory {
	const n = 73 // 6h at 5-minute intervals, matching real 0x0A0C
	samples := make([]device.PortHistorySample, n)
	for i := range n {
		t := float64(i) / float64(n-1)
		c1W := round(70+25*math.Sin(t*math.Pi*2.3), 0.1)
		c2W := round(18+6*math.Cos(t*math.Pi*3.1), 0.1)
		samples[i].Ports[0] = device.PortHistoryReading{Present: true, VoltageV: 20.05, CurrentA: round(c1W/20.05, 0.001), PowerW: c1W}
		samples[i].Ports[1] = device.PortHistoryReading{Present: true, VoltageV: 9.01, CurrentA: round(c2W/9.01, 0.001), PowerW: c2W}
		if i > 20 && i < 55 {
			c3W := round(22+4*math.Sin(t*math.Pi*5), 0.1)
			samples[i].Ports[2] = device.PortHistoryReading{Present: true, VoltageV: 9.02, CurrentA: round(c3W/9.02, 0.001), PowerW: c3W}
		}
	}
	return &device.PortHistory{FetchedAt: now, SpanMinutes: 360, Samples: samples}
}

func (b *Backend) demoConnected(deviceID string) (*store.Device, bool) {
	d := b.s.Device(deviceID)
	if d.Status.Phase != link.PhaseConnected {
		b.s.Note(store.NoticeControlFailed, "", link.ErrNotConnected)
		return nil, false
	}
	return d, true
}

func (b *Backend) SetBrightness(deviceID string, percent int) {
	d, ok := b.demoConnected(deviceID)
	if !ok {
		return
	}
	if d.Charger != nil {
		d.Charger.ScreenBrightness = ip(percent)
	}
	if d.PowerBank != nil {
		d.PowerBank.ScreenBrightness = ip(percent)
	}
	d.Notify()
}

func (b *Backend) SetAutoLock(deviceID string, idx int) {
	d, ok := b.demoConnected(deviceID)
	if !ok {
		return
	}
	if d.Charger != nil {
		d.Charger.AutoLockIndex = ip(idx)
	}
	if d.PowerBank != nil {
		d.PowerBank.AutoLockIndex = ip(idx)
	}
	d.Notify()
}

func (b *Backend) SetLanguage(deviceID string, lang int) {
	d, ok := b.demoConnected(deviceID)
	if !ok {
		return
	}
	if d.Charger != nil {
		d.Charger.Language = ip(lang)
	}
	if d.PowerBank != nil {
		d.PowerBank.Language = ip(lang)
	}
	d.Notify()
}

func (b *Backend) SetProtocolMask(deviceID string, masks []uint16) {
	d, ok := b.demoConnected(deviceID)
	if !ok {
		return
	}
	d.Notify()
}

func (b *Backend) SetPortSwitch(deviceID string, portIdx int, enabled bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil || portIdx < 0 || portIdx >= len(d.Charger.Ports) {
		return
	}
	d.Charger.Ports[portIdx].PowerSwitch = bp(enabled)
	if !enabled {
		d.Charger.Ports[portIdx].Active = false
		d.Charger.Ports[portIdx].Mode = 0
		d.Charger.Ports[portIdx].VoltageV = 0
		d.Charger.Ports[portIdx].CurrentA = 0
		d.Charger.Ports[portIdx].PowerW = 0
	}
	d.Notify()
}

func (b *Backend) SetPortCountdown(deviceID string, portIdx int, seconds uint32) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil || portIdx < 0 || portIdx >= len(d.Charger.Ports) {
		return
	}
	p := &d.Charger.Ports[portIdx]
	if seconds == 0 {
		p.CountdownActive = bp(false)
		p.CountdownTotalSec = nil
		p.CountdownRemainSec = nil
	} else {
		p.CountdownActive = bp(true)
		p.CountdownTotalSec = ip(int(seconds))
		p.CountdownRemainSec = ip(int(seconds))
	}
	d.Notify()
}

func (b *Backend) SetChargerMode(deviceID string, mode uint8, custom *device.CustomModeParams) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.Charger.ChargingMode = ip(int(mode))
	if mode == 2 && custom != nil {
		d.Charger.CustomModeSlot = ip(int(custom.ProfileID))
		d.Charger.CustomMode = &device.ChargerCustomMode{
			Active: true, AutoExit: custom.AutoExit,
			C1W: int(custom.C1Watts), C2W: int(custom.C2Watts), C3W: int(custom.C3Watts),
		}
	} else if d.Charger.CustomMode != nil {
		d.Charger.CustomMode.Active = false
	}
	d.Notify()
}

func (b *Backend) SetChargerFixedAlloc(deviceID string, preset uint8) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.Charger.FixedAllocation = ip(int(preset))
	d.Notify()
}

func (b *Backend) DeleteChargerCustomMode(deviceID string, profileID uint8) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.Charger.CustomModeSlot = nil
	if d.Charger.CustomMode != nil {
		d.Charger.CustomMode.Active = false
	}
	if d.Charger.ChargingMode != nil && *d.Charger.ChargingMode == 2 {
		d.Charger.ChargingMode = ip(0)
	}
	d.Notify()
}

func (b *Backend) SetScreenOrientation(deviceID string, orient uint8) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.Charger.ScreenOrientation = ip(int(orient))
	d.Notify()
}

func (b *Backend) SetAutoRotate(deviceID string, enabled bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.Charger.AutoRotate = bp(enabled)
	d.Notify()
}

func (b *Backend) SetScreensaverEnabled(deviceID string, enabled bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.Charger.ScreensaverEnabled = bp(enabled)
	flags := 0x0300
	if enabled {
		flags = 0x0380
	}
	d.Charger.ScreensaverFlags = ip(flags)
	d.Notify()
}

func (b *Backend) FetchPortHistory(deviceID string) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.Charger == nil {
		return
	}
	d.PortHistory = demoPortHistory(b.now())
	d.HistoryLoading = false
	d.HistoryErr = nil
	d.Notify()
}

func (b *Backend) SetAlwaysOnActive(deviceID string, enabled bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.AlwaysOnActive = bp(enabled)
	d.Notify()
}

func (b *Backend) SetPowerBankMode(deviceID string, mode uint8, custom *device.PowerBankCustomModeParams) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.ChargingMode = ip(int(mode))
	if mode == 3 && custom != nil {
		d.PowerBank.CustomModeSlot = ip(int(custom.ProfileID))
	} else {
		d.PowerBank.CustomModeSlot = nil
	}
	d.Notify()
}

func (b *Backend) SetPomodoroEnabled(deviceID string, enabled bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.PomodoroEnabled = bp(enabled)
	d.Notify()
}

func (b *Backend) SetPomodoroSeconds(deviceID string, seconds uint16) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.PomodoroSeconds = ip(int(seconds))
	d.Notify()
}

func (b *Backend) SetClockEnabled(deviceID string, enabled bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.ClockEnabled = bp(enabled)
	d.Notify()
}

func (b *Backend) SetClockStyle(deviceID string, style uint32) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.ClockCustom = bp(false)
	d.PowerBank.ClockStyle = ip(int(style))
	d.Notify()
}

func (b *Backend) SetClockCustomText(deviceID string, text string) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.ClockCustom = bp(true)
	d.PowerBank.ClockCustomText = sp(text)
	d.Notify()
}

func (b *Backend) SetClockAlways(deviceID string, always bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.ClockAlways = bp(always)
	d.Notify()
}

func (b *Backend) SetClockFormat12h(deviceID string, use12h bool) {
	d, ok := b.demoConnected(deviceID)
	if !ok || d.PowerBank == nil {
		return
	}
	d.PowerBank.ClockFormat12h = bp(use12h)
	d.Notify()
}

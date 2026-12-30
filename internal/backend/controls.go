package backend

import (
	"context"
	"slices"
	"time"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
)

const (
	controlTimeout = 10 * time.Second
	historyTimeout = 20 * time.Second
)

func (b *Backend) runControl(deviceID string, fn func(context.Context, *link.Device) error, onOK func()) {
	r := b.links[deviceID]
	if r == nil {
		b.s.Note(store.NoticeControlFailed, "", link.ErrNotConnected)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), controlTimeout)
		defer cancel()
		err := fn(ctx, r.link)
		b.s.Post(func() {
			if err != nil {
				b.log.Warn("device control failed", "device", deviceID[:min(8, len(deviceID))], "error", err)
				b.s.Note(store.NoticeControlFailed, "", err)
				return
			}
			if onOK != nil {
				onOK()
			}
		})
	}()
}

// --- Shared controls -------------------------------------------------------

func (b *Backend) SetBrightness(deviceID string, percent int) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetBrightness(ctx, percent)
	}, nil)
}

func (b *Backend) SetAutoLock(deviceID string, idx int) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetAutoLock(ctx, idx)
	}, nil)
}

func (b *Backend) SetLanguage(deviceID string, lang int) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetLanguage(ctx, lang)
	}, nil)
}

func (b *Backend) SetProtocolMask(deviceID string, masks []uint16) {
	saved := slices.Clone(masks)
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetProtocolMask(ctx, saved)
	}, nil)
}

// --- Charger (A2687) controls ----------------------------------------------

func (b *Backend) SetPortSwitch(deviceID string, port int, enabled bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetPortSwitch(ctx, port, enabled)
	}, nil)
}

func (b *Backend) SetPortCountdown(deviceID string, port int, seconds uint32) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetPortCountdown(ctx, port, seconds)
	}, nil)
}

func (b *Backend) SetChargerMode(deviceID string, mode uint8, custom *device.CustomModeParams) {
	var cp *device.CustomModeParams
	if custom != nil {
		v := *custom
		cp = &v
	}
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetChargerMode(ctx, mode, cp)
	}, nil)
}

func (b *Backend) SetChargerFixedAlloc(deviceID string, preset uint8) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetChargerFixedAlloc(ctx, preset)
	}, nil)
}

func (b *Backend) DeleteChargerCustomMode(deviceID string, profileID uint8) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.DeleteChargerCustomMode(ctx, profileID)
	}, nil)
}

func (b *Backend) SetScreenOrientation(deviceID string, orient uint8) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetScreenOrientation(ctx, orient)
	}, nil)
}

func (b *Backend) SetAutoRotate(deviceID string, enabled bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetAutoRotate(ctx, enabled)
	}, nil)
}

func (b *Backend) SetScreensaverEnabled(deviceID string, enabled bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetScreensaverEnabled(ctx, enabled)
	}, nil)
}

func (b *Backend) FetchPortHistory(deviceID string) {
	r := b.links[deviceID]
	if r == nil {
		b.s.Note(store.NoticeControlFailed, "", link.ErrNotConnected)
		return
	}
	d := b.s.Device(deviceID)
	if d.HistoryLoading {
		return
	}
	d.HistoryLoading = true
	d.HistoryErr = nil
	d.Notify()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), historyTimeout)
		defer cancel()
		hist, err := r.link.FetchPortHistory(ctx)
		b.s.Post(func() {
			if _, ok := b.s.Settings.Device(deviceID); !ok {
				return
			}
			dev := b.s.Device(deviceID)
			dev.HistoryLoading = false
			dev.HistoryErr = err
			if err == nil {
				dev.PortHistory = hist
			} else {
				b.s.Note(store.NoticeControlFailed, "", err)
			}
			dev.Notify()
		})
	}()
}

// --- Power Bank (A110G) controls -------------------------------------------

func (b *Backend) SetAlwaysOnActive(deviceID string, enabled bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetAlwaysOnActive(ctx, enabled)
	}, nil)
}

func (b *Backend) SetPowerBankMode(deviceID string, mode uint8, custom *device.PowerBankCustomModeParams) {
	var cp *device.PowerBankCustomModeParams
	if custom != nil {
		v := *custom
		cp = &v
	}
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetPowerBankMode(ctx, mode, cp)
	}, nil)
}

func (b *Backend) SetPomodoroEnabled(deviceID string, enabled bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetPomodoroEnabled(ctx, enabled)
	}, nil)
}

func (b *Backend) SetPomodoroSeconds(deviceID string, seconds uint16) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetPomodoroSeconds(ctx, seconds)
	}, nil)
}

func (b *Backend) SetClockEnabled(deviceID string, enabled bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetClockEnabled(ctx, enabled)
	}, nil)
}

func (b *Backend) SetClockStyle(deviceID string, style uint32) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetClockStyle(ctx, style)
	}, nil)
}

func (b *Backend) SetClockCustomText(deviceID string, text string) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetClockCustomText(ctx, text)
	}, nil)
}

func (b *Backend) SetClockAlways(deviceID string, always bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetClockAlways(ctx, always)
	}, nil)
}

func (b *Backend) SetClockFormat12h(deviceID string, use12h bool) {
	b.runControl(deviceID, func(ctx context.Context, d *link.Device) error {
		return d.SetClockFormat12h(ctx, use12h)
	}, nil)
}

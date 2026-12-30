package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

func isDevConnActive(p link.Phase) bool {
	return p == link.PhaseConnected || p == link.PhaseConnecting || p == link.PhaseHandshaking
}

type devSettingsSnapshot struct {
	ok        bool
	nickname  string
	enabled   bool
	idleSleep bool
}

// renderDeviceSettings renders a device's single-column grouped settings tab.
func (a *App) renderDeviceSettings(c *ui.Context, d dev) {
	deviceID := d.ID()
	nameDraft := ui.NewSignal(d.set.Nickname)
	enabledSig := ui.NewSignal(d.set.Enabled)
	idleSleepSig := ui.NewSignal(d.set.IdleSleep)

	// Keep local control signals synced if settings change externally.
	ui.Watch(func() devSettingsSnapshot {
		a.Store.SettingsVer.Get()
		cur, ok := a.device(deviceID)
		if !ok {
			return devSettingsSnapshot{}
		}
		return devSettingsSnapshot{
			ok:        true,
			nickname:  cur.set.Nickname,
			enabled:   cur.set.Enabled,
			idleSleep: cur.set.IdleSleep,
		}
	}, func(snap, _ devSettingsSnapshot) {
		if !snap.ok {
			return
		}
		if strings.TrimSpace(nameDraft.Peek()) != snap.nickname {
			nameDraft.Set(snap.nickname)
		}
		if enabledSig.Peek() != snap.enabled {
			enabledSig.Set(snap.enabled)
		}
		if idleSleepSig.Peek() != snap.idleSleep {
			idleSleepSig.Set(snap.idleSleep)
		}
	})

	saveName := func() {
		val := strings.TrimSpace(nameDraft.Peek())
		if cur, ok := a.device(deviceID); ok && cur.set.Nickname == val {
			return
		}
		a.apply(func(n *settings.Settings) {
			if sd, ok := n.Device(deviceID); ok {
				sd.Nickname = val
			}
		})
	}

	commitName := func() {
		val := strings.TrimSpace(nameDraft.Peek())
		if nameDraft.Peek() != val {
			nameDraft.Set(val)
		}
		saveName()
	}

	stacked := func() bool {
		return a.devContentWidth(c) < theme.CompactWidth
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.MaxWidth(theme.SettingsMaxW),
		s.Gap(20),
	).Children(func() {
		// Section 1: General.
		uikit.SettingsSection(locales.DevGeneral(), func() {
			// Name row.
			uikit.SettingsRow(locales.DevName(), "", stacked, func() {
				in := uikit.TextField(
					nameDraft,
					ModelName(d.m.ID),
					commitName,
					s.Width(func() s.Length {
						if stacked() {
							return s.Fill
						}
						return s.Px(240)
					}),
					s.Grow(1),
				)
				in.Label(locales.DevName())
				in.OnChange(saveName)
				in.OnFocusLeave(commitName)
			})

			uikit.SettingsDivider()

			// Keep Connected row.
			uikit.SettingsRow(locales.DevKeepConnected(), "", stacked, func() {
				uikit.Toggle(enabledSig, "", func(on bool) {
					a.SetEnabled(deviceID, on)
				}).Label(locales.DevKeepConnected())
			})

			// Disconnect While Idle row (only on models supporting idle sleep).
			if d.m.IdleSleep {
				uikit.SettingsDivider()
				uikit.SettingsRow(locales.DevIdleSleep(), "", stacked, func() {
					uikit.Toggle(idleSleepSig, "", func(on bool) {
						a.apply(func(n *settings.Settings) {
							if sd, ok := n.Device(deviceID); ok {
								sd.IdleSleep = on
							}
						})
					}).Label(locales.DevIdleSleep())
				})
			}

			uikit.SettingsDivider()

			// Connection row (no duplicate status pill; width-locked Connect/Disconnect button).
			uikit.SettingsRow(locales.DevConnection(), "", stacked, func() {
				uikit.ButtonRooms(
					func() string {
						v := a.phaseView(c, d)
						if isDevConnActive(v.Phase) {
							return locales.ConnDisconnect()
						}
						return locales.ConnConnect()
					},
					[]string{locales.ConnConnect(), locales.ConnDisconnect()},
					uikit.BtnSecondary,
					nil,
					func() {
						if a.Dev == nil {
							return
						}
						if isDevConnActive(d.st.Status.Phase) {
							a.Dev.Disconnect(deviceID)
						} else {
							a.Dev.Connect(deviceID)
						}
					},
				)
			})
		})

		// Capability-driven hardware control sections (Charging, Display, Clock, Pomodoro, Protocols).
		a.renderDeviceControlSections(c, d, stacked)

		// Section: About.
		uikit.SettingsSection(locales.DevAbout(), func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 16), s.Gap(2)).Children(func() {
				uikit.FactRow(nil, locales.FactProduct(), ModelName(d.m.ID), false, nil)
				uikit.FactRow(nil, locales.FactModel(), string(d.m.ID), true, nil)
				uikit.FactRow(nil, locales.FactSerial(), orDash(d.set.Name), true, nil)
				ui.Dynamic(func() {
					d.st.Ver.Get()
					esp32, mcu := aboutFirmwareRows(d)
					if esp32 != "" {
						uikit.FactRow(nil, locales.FactFirmware(), esp32, true, nil)
						if mcu != "" && mcu != esp32 {
							uikit.FactRow(nil, locales.FactFirmwareMCU(), mcu, true, nil)
						}
					} else if mcu != "" {
						uikit.FactRow(nil, locales.FactFirmware(), mcu, true, nil)
					}
				})
			})
		})

		// Footer Danger action.
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			uikit.Button(locales.DevRemove(), uikit.BtnDanger, theme.IcTrash, func() {
				cur, ok := a.device(deviceID)
				if !ok {
					cur = d
				}
				a.openRemoveDevice(cur)
			})
		})
	})
}

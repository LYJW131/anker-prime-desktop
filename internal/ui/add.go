package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// renderAddDevicePage renders the Bluetooth scan header and unified device
// discovery list card (U-01, U-02, U-08).
func (a *App) renderAddDevicePage(c *ui.Context) {
	uikit.ScrollArea(a.scrollState("add"), theme.Ink.Ground, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(theme.ContentMaxW),
				s.Padding(16, 28, 36, 28),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MaxWidth(theme.SettingsMaxW),
					s.Gap(20),
				).Children(func() {
				// Header row: page title + width-locked Stop / Scan Again button.
				ui.DynamicOn(a.LocaleVer.Get, func(uint64) {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Gap(12),
					).Children(func() {
						title := locales.NavAddDevice()
						ui.Text(title).Style(
							theme.DisplayStyleFor(title, 24),
							s.TextColor(theme.Ink.Text),
							s.SingleLine(true),
						)
						uikit.ButtonRooms(
							func() string {
								a.Store.ScanVer.Get()
								if a.Store.Scanning {
									return locales.AddStop()
								}
								return locales.AddRescan()
							},
							[]string{locales.AddStop(), locales.AddRescan()},
							uikit.BtnSecondary,
							nil,
							func() {
								if a.Store.Scanning {
									a.StopScan()
								} else {
									a.StartScan()
								}
							},
						)
					})
				})

				// Single unified scan list card.
				ui.Column().Style(
					uikit.StCard,
					s.Width(s.Fill),
					s.Overflow(s.Clip),
				).Children(func() {
					// Top status bar strictly aligned on the same 16px margin as rows.
					ui.DynamicOn(func() struct {
						scanning bool
						locale   uint64
					} {
						a.Store.ScanVer.Get()
						return struct {
							scanning bool
							locale   uint64
						}{a.Store.Scanning, a.LocaleVer.Get()}
					}, func(st struct {
						scanning bool
						locale   uint64
					}) {
						ui.Row().Style(
							s.Width(s.Fill),
							s.Height(44),
							s.Padding(12, 16),
							s.Align(s.Center),
							s.Gap(8),
						).Children(func() {
							if st.scanning {
								uikit.StatusDot(uikit.ToneAccent, true)
								ui.Text(locales.AddScanning()).Style(
									uikit.StHelpText,
									s.SingleLine(true),
									s.Ellipsis("…"),
								)
							} else {
								uikit.StatusDot(uikit.ToneMuted, false)
								ui.Text(locales.AddStopped()).Style(
									uikit.StHelpText,
									s.SingleLine(true),
									s.Ellipsis("…"),
								)
							}
						})
					})

					// Empty scan result when stopped with no discovered devices.
					ui.Show(func() bool {
						found := a.visibleScanFound()
						return len(found) == 0 && !a.Store.Scanning
					}, func() {
						uikit.Hairline()
						ui.DynamicOn(a.LocaleVer.Get, func(uint64) {
							ui.Box().Style(
								s.Width(s.Fill),
								s.Padding(36, 16),
								s.Align(s.Center),
								s.Justify(s.Center),
							).Children(func() {
								ui.Text(locales.AddNoneFound()).Style(
									uikit.StHelpText,
									s.TextAlign(s.Center),
								)
							})
						})
					})

					// Discovered rows keyed stably by device ID so 1 Hz RSSI ticks
					// never tear down the Add button or drop clicks/focus (U-03).
					ui.Show(func() bool {
						return len(a.visibleScanFound()) > 0
					}, func() {
						uikit.Hairline()
						ui.For(func() []string {
							found := a.visibleScanFound()
							ids := make([]string, len(found))
							for i, f := range found {
								ids[i] = f.ID
							}
							return ids
						}, func(id string) string { return id }, func(id string) {
							a.renderScanRow(id)
						})
					})
				})
				})
			})
		})
	})
}

func (a *App) scanFoundByID(id string) (link.Found, int, bool) {
	found := a.visibleScanFound()
	for i, f := range found {
		if f.ID == id {
			return f, i, true
		}
	}
	return link.Found{}, -1, false
}

func (a *App) renderScanRow(id string) {
	// Inset divider above every row except the first.
	ui.Show(func() bool {
		_, idx, ok := a.scanFoundByID(id)
		return ok && idx > 0
	}, func() {
		uikit.SettingsDivider()
	})

	type rowMeta struct {
		found     bool
		supported bool
		family    model.Family
		title     string
		serial    string
	}
	metaMemo := ui.NewMemo(func() rowMeta {
		a.LocaleVer.Get()
		f, _, ok := a.scanFoundByID(id)
		if !ok {
			return rowMeta{}
		}
		m, supported := model.ByID(model.ID(f.Model))
		title := f.Name
		if supported {
			title = ModelName(m.ID)
		} else if f.ModelByte >= 0 {
			title = locales.ModelByte(fmt.Sprintf("0x%02X", f.ModelByte))
		}
		return rowMeta{
			found:     true,
			supported: supported,
			family:    m.Family,
			title:     title,
			serial:    f.Name,
		}
	})

	barsMemo := ui.NewMemo(func() int {
		f, _, ok := a.scanFoundByID(id)
		if !ok {
			return 1
		}
		return rssiBars(f.RSSI)
	})

	type actionState struct {
		added     bool
		supported bool
		locale    uint64
	}
	actionMemo := ui.NewMemo(func() actionState {
		a.Store.SettingsVer.Get()
		loc := a.LocaleVer.Get()
		f, _, ok := a.scanFoundByID(id)
		if !ok {
			return actionState{locale: loc}
		}
		_, supported := model.ByID(model.ID(f.Model))
		_, exists := a.Store.Settings.Device(f.ID)
		return actionState{
			added:     f.Added || exists,
			supported: supported,
			locale:    loc,
		}
	})

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(60),
		s.Padding(12, 16),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
	).Children(func() {
		// Left: subtle 32x32 surface icon tile + 2-line model name & serial.
		ui.Row().Style(
			s.Align(s.Center),
			s.Gap(12),
			s.Grow(1),
			s.Shrink(1),
		).Children(func() {
			ui.Box().Style(
				s.Size(32, 32),
				s.Radius(theme.RadiusControl),
				s.Background(theme.Ink.Surface),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
			).Children(func() {
				ui.Icon(func() *ui.SVG {
					meta := metaMemo.Get()
					if meta.supported {
						return uikit.FamilyIcon(meta.family)
					}
					return theme.IcChip
				}).Style(
					s.Size(16, 16),
					s.TextColor(func() s.Color {
						if metaMemo.Get().supported {
							return theme.Ink.TextSecondary
						}
						return theme.Ink.TextMuted
					}),
				)
			})

			ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1)).Children(func() {
				ui.Text(func() string {
					return metaMemo.Get().title
				}).Style(
					uikit.StRowTitle,
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				ui.Show(func() bool {
					meta := metaMemo.Get()
					return meta.serial != "" && meta.serial != meta.title
				}, func() {
					ui.Text(func() string {
						return metaMemo.Get().serial
					}).Style(
						uikit.StMonoMuted,
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				})
			})
		})

		// Right: 4-bar RSSI signal meter + fixed-width action slot.
		ui.Row().Style(
			s.Align(s.Center),
			s.Gap(14),
			s.NoShrink(true),
		).Children(func() {
			ui.DynamicOn(barsMemo.Get, func(bars int) {
				renderRSSIMeter(bars)
			})

			ui.Row().Style(
				s.MinWidth(104),
				s.Justify(s.End),
				s.Align(s.Center),
				s.NoShrink(true),
			).Children(func() {
				ui.DynamicOn(actionMemo.Get, func(st actionState) {
					switch {
					case st.added:
						uikit.StatusBadge(locales.AddAdded(), uikit.ToneSuccess, theme.IcCheck)
					case st.supported:
						uikit.Button(locales.AddAdd(), uikit.BtnPrimary, nil, func() {
							for _, f := range a.Store.Found {
								if f.ID == id {
									a.AddDeviceFromFound(f)
									return
								}
							}
						})
					default:
						uikit.StatusBadge(locales.Unsupported(), uikit.ToneMuted, nil)
					}
				})
			})
		})
	})
}

// rssiBars maps BLE RSSI (dBm) to 1..4 signal bars.
func rssiBars(rssi int) int {
	switch {
	case rssi >= -55:
		return 4
	case rssi >= -65:
		return 3
	case rssi >= -75:
		return 2
	default:
		return 1
	}
}

func renderRSSIMeter(bars int) {
	ui.Box().Style(
		s.Size(18, 14),
		s.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		activeCol := t.Resolve(theme.Ink.TextSecondary)
		inactiveCol := t.Resolve(theme.Ink.Track)
		heights := [4]float32{5, 8, 11, 14}
		const (
			barW float32 = 3
			gap  float32 = 2
		)
		for i, h := range heights {
			col := inactiveCol
			if i < bars {
				col = activeCol
			}
			bx := r.X + float32(i)*(barW+gap)
			by := r.Y + r.H - h
			p.Fill(ui.Rect{X: bx, Y: by, W: barW, H: h}, col, 1.2)
		}
	})
}

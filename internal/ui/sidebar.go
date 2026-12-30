package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// mountSidebar renders the desktop navigation sidebar with mathematical
// left-edge alignment across every nav row and section label (U-02).
func (a *App) mountSidebar(c *ui.Context) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.PaddingX(10),
		s.PaddingBottom(12),
		s.Gap(2),
	).Children(func() {
		// Top drag spacer clearing the window title bar / toggle button.
		ui.Box().DragWindow().Style(
			s.Width(s.Fill),
			s.Height(44),
			s.NoShrink(true),
		)

		// Overview navigation row.
		a.sidebarActionRow(
			theme.IcOverview,
			func() string {
				a.LocaleVer.Get()
				return locales.NavOverview()
			},
			func() bool { return a.PageSig.Get().Kind == PageOverview },
			func() { a.Go(Page{Kind: PageOverview}) },
		)

		// Devices section heading (sentence case, aligned with item content).
		ui.Text(func() string {
			a.LocaleVer.Get()
			return locales.NavDevices()
		}).Style(
			s.Padding(14, 10, 4, 10),
			s.FontSize(11.5),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(theme.Ink.TextMuted),
			s.SingleLine(true),
		)

		// Scrollable middle section for device rows + compact Add Device row.
		ui.ScrollView().Style(
			s.Grow(1),
			s.Shrink(1),
			s.Width(s.Fill),
		).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				ui.For(func() []string {
					a.Store.SettingsVer.Get()
					ids := make([]string, 0, len(a.Store.Settings.Devices))
					for _, sd := range a.Store.Settings.Devices {
						ids = append(ids, sd.ID)
					}
					return ids
				}, func(id string) string { return id }, func(id string) {
					a.mountSidebarDeviceRow(c, id)
				})

				// Compact Add Device row right below the device list.
				a.sidebarActionRow(
					theme.IcPlus,
					func() string {
						a.LocaleVer.Get()
						return locales.NavAddDevice()
					},
					func() bool { return a.PageSig.Get().Kind == PageAddDevice },
					func() { a.Go(Page{Kind: PageAddDevice}) },
				)
			})
		})

		// Bottom-pinned Settings row.
		a.sidebarActionRow(
			theme.IcSettings,
			func() string {
				a.LocaleVer.Get()
				return locales.NavSettings()
			},
			func() bool { return a.PageSig.Get().Kind == PageSettings },
			func() { a.GoSettings() },
		)
	})
}

func (a *App) sidebarActionRow(icon *ui.SVG, labelFn func() string, activeFn func() bool, onClick func()) {
	row := ui.ButtonBase().
		Label(labelFn).
		OnClick(onClick).
		Style(
			uikit.StPointer,
			s.Width(s.Fill),
			s.Height(34),
			s.PaddingX(10),
			s.Gap(9),
			s.Radius(theme.RadiusControl),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.NoShrink(true),
			s.Background(func() s.Color {
				if activeFn() {
					return theme.Ink.SideActive
				}
				return s.Transparent
			}),
		).
		Children(func() {
			ui.Icon(icon).Style(
				s.Size(15, 15),
				s.NoShrink(true),
				s.TextColor(func() s.Color {
					if activeFn() {
						return theme.Ink.Accent
					}
					return theme.Ink.TextSecondary
				}),
			)
			ui.Text(labelFn).Style(
				s.FontSize(13),
				s.FontWeight(func() s.Weight {
					if activeFn() {
						return theme.WeightSemiBold
					}
					return theme.WeightMedium
				}),
				s.TextColor(func() s.Color {
					if activeFn() {
						return theme.Ink.Text
					}
					return theme.Ink.TextSecondary
				}),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
		})
	uikit.PaintSideFill(row, s.Transparent, theme.Ink.SideHover, theme.Ink.SidePressed, theme.RadiusControl)
}

func (a *App) mountSidebarDeviceRow(c *ui.Context, id string) {
	activeFn := func() bool {
		p := a.PageSig.Get()
		return p.Kind == PageDevice && p.Device == id
	}

	row := ui.ButtonBase().
		Label(func() string {
			a.Store.SettingsVer.Get()
			a.LocaleVer.Get()
			d, ok := a.device(id)
			if !ok {
				return ""
			}
			v := a.readPhaseView(c, d)
			if v.Word == "" {
				return d.shortName()
			}
			return d.shortName() + " " + v.Word
		}).
		OnClick(func() {
			a.GoDevice(id, a.tabSignal(id).Peek())
		}).
		Style(
			uikit.StPointer,
			s.Width(s.Fill),
			s.Height(48),
			s.PaddingX(10),
			s.Gap(9),
			s.Radius(theme.RadiusControl),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.NoShrink(true),
			s.Background(func() s.Color {
				if activeFn() {
					return theme.Ink.SideActive
				}
				return s.Transparent
			}),
		).
		Children(func() {
			// Monochrome/accent family glyph (no rainbow square tile).
			ui.Icon(func() *ui.SVG {
				a.Store.SettingsVer.Get()
				d, ok := a.device(id)
				if !ok {
					return theme.IcCharger
				}
				return uikit.FamilyIcon(d.m.Family)
			}).Style(
				s.Size(15, 15),
				s.NoShrink(true),
				s.TextColor(func() s.Color {
					if activeFn() {
						return theme.Ink.Accent
					}
					return theme.Ink.TextSecondary
				}),
			)

			// Name + compact status dot and phase word, plus right-aligned headline.
			ui.Dynamic(func() {
				a.Store.SettingsVer.Get()
				a.LocaleVer.Get()
				d, ok := a.device(id)
				if !ok {
					return
				}
				v := a.phaseView(c, d)
				hlText, hlCol := a.headline(d, v)

				ui.Row().Style(
					s.Grow(1),
					s.Shrink(1),
					s.Align(s.Center),
					s.Gap(8),
				).Children(func() {
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(2)).Children(func() {
						ui.Text(d.shortName()).Style(
							s.FontSize(13),
							s.FontWeight(func() s.Weight {
								if activeFn() {
									return theme.WeightSemiBold
								}
								return theme.WeightMedium
							}),
							s.TextColor(theme.Ink.Text),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
						ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
							uikit.StatusDot(v.Tone, v.Pulse)
							ui.Text(v.Word).Style(
								s.FontSize(11.5),
								s.FontWeight(theme.WeightRegular),
								s.TextColor(theme.Ink.TextMuted),
								s.SingleLine(true),
								s.Ellipsis("…"),
							)
						})
					})

					if hlText != "" {
						ui.Text(hlText).Style(
							theme.StMono,
							s.FontSize(12),
							s.FontWeight(theme.WeightMedium),
							s.TextColor(hlCol),
							s.NoShrink(true),
							s.SingleLine(true),
						)
					}
				})
			})
		})

	uikit.PaintSideFill(row, s.Transparent, theme.Ink.SideHover, theme.Ink.SidePressed, theme.RadiusControl)
}

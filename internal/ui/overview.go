package ui

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// renderOverviewPage renders the unified multi-device Overview grid or the
// frameless empty state when no devices are configured (U-01, U-02, U-06, U-11).
func (a *App) renderOverviewPage(c *ui.Context) {
	uikit.ScrollArea(a.scrollState("overview"), theme.Ink.Ground, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
		).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(theme.ContentMaxW),
				s.Padding(16, 28, 36, 28),
				s.Gap(20),
			).Children(func() {
				// Page header row.
				ui.Row().Style(
					s.Width(s.Fill),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Gap(12),
				).Children(func() {
					ui.DynamicOn(a.LocaleVer.Get, func(uint64) {
						title := locales.NavOverview()
						ui.Text(title).Style(
							theme.DisplayStyleFor(title, 24),
							s.TextColor(theme.Ink.Text),
							s.SingleLine(true),
						)
					})

					// Only expose + Add Device in the header when the sidebar is
					// hidden and devices already exist so it never duplicates the
					// sidebar or the empty-state primary button (U-06).
					ui.Show(func() bool {
						a.Store.SettingsVer.Get()
						return !a.sidebarShown() && len(a.Store.Settings.Devices) > 0
					}, func() {
						ui.DynamicOn(a.LocaleVer.Get, func(uint64) {
							uikit.Button(locales.NavAddDevice(), uikit.BtnSecondary, theme.IcPlus, func() {
								a.Go(Page{Kind: PageAddDevice})
							})
						})
					})
				})

				// Empty canvas vs unified device instrument grid.
				ui.Show(func() bool {
					a.Store.SettingsVer.Get()
					return len(a.Store.Settings.Devices) == 0
				}, func() {
					a.renderOverviewEmpty()
				}, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Gap(16),
						s.Align(s.Stretch),
						s.Columns(func() s.TrackList {
							a.Store.SettingsVer.Get()
							if a.contentWidth(c) >= theme.CompactWidth && len(a.Store.Settings.Devices) > 1 {
								return s.Repeat(2, s.Fr(1))
							}
							return s.Repeat(1, s.Fr(1))
						}),
					).Children(func() {
						ui.For(func() []string {
							a.Store.SettingsVer.Get()
							ids := make([]string, 0, len(a.Store.Settings.Devices))
							for _, sd := range a.Store.Settings.Devices {
								ids = append(ids, sd.ID)
							}
							return ids
						}, func(id string) string { return id }, func(id string) {
							a.renderOverviewCard(c, id)
						})
					})
				})
			})
		})
	})
}

func (a *App) renderOverviewEmpty() {
	ui.DynamicOn(a.LocaleVer.Get, func(uint64) {
		ui.Column().Style(
			s.Width(s.Fill),
			s.PaddingY(80),
			s.Gap(10),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			// Restrained muted hardware icon pair in a soft surface pill.
			ui.Row().Style(
				s.Height(48),
				s.PaddingX(16),
				s.Gap(12),
				s.Radius(theme.RadiusFull),
				s.Background(theme.Ink.Surface),
				s.BorderColor(theme.Ink.Border),
				s.BorderWidth(1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.MarginBottom(6),
			).Children(func() {
				ui.Icon(theme.IcCharger).Style(s.Size(20, 20), s.TextColor(theme.Ink.TextMuted))
				ui.Icon(theme.IcPowerBank).Style(s.Size(20, 20), s.TextColor(theme.Ink.TextMuted))
			})

			title := locales.EmptyTitle()
			ui.Text(title).Style(
				theme.DisplayStyleFor(title, 20),
				s.TextColor(theme.Ink.Text),
				s.TextAlign(s.Center),
			)
			ui.Text(locales.EmptyBody()).Style(
				s.FontSize(13),
				s.FontWeight(theme.WeightRegular),
				s.TextColor(theme.Ink.TextSecondary),
				s.TextAlign(s.Center),
				s.MaxWidth(520),
			)
			ui.Box().Style(s.MarginTop(8)).Children(func() {
				uikit.Button(locales.NavAddDevice(), uikit.BtnPrimary, theme.IcPlus, func() {
					a.Go(Page{Kind: PageAddDevice})
				})
			})
		})
	})
}

// readPhaseView reads a device's current phase view without allocating signals
// so reactive bindings (accessible labels, layout mode memos) stay pure while
// ui.Dynamic subtrees drive phaseView's transient/staleness timers.
func (a *App) readPhaseView(c *ui.Context, d dev) uikit.DevicePhaseView {
	d.st.Ver.Get()
	a.Store.TickVer.Get()
	st := d.st.Status
	shown := st.Phase
	if pt, ok := a.phases[d.ID()]; ok {
		pt.ver.Get()
		shown = pt.shown
	}
	now := a.Store.Now()
	if c != nil {
		now = c.Now()
	}
	return uikit.BuildPhaseView(d.set.Enabled, shown, st, st.Stale(now), d.shortName(), d.set.Name, ErrText(st.Err))
}

func (a *App) renderOverviewCard(c *ui.Context, id string) {
	openDevice := func() {
		a.GoDevice(id, a.tabSignal(id).Peek())
	}

	cardLabel := func() string {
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
	}

	type cardMode struct {
		exists    bool
		dead      bool
		hasAction bool
	}

	// Keep the outer card element alive across 1 Hz telemetry updates so hover,
	// pressed, and keyboard focus states never flicker or drop clicks (U-03).
	ui.DynamicOn(func() cardMode {
		a.Store.SettingsVer.Get()
		d, ok := a.device(id)
		if !ok {
			return cardMode{}
		}
		v := a.readPhaseView(c, d)
		return cardMode{
			exists:    true,
			dead:      v.Dead,
			hasAction: a.deviceAction(d, v) != nil,
		}
	}, func(mode cardMode) {
		if !mode.exists {
			return
		}

		// When dead with an inline recovery button, keep the header row clickable
		// and the recovery CTA as an independent sibling button (never nested).
		if mode.dead && mode.hasAction {
			ui.Column().Style(
				uikit.StCard,
				s.Width(s.Fill),
				s.Padding(18),
				s.Gap(14),
			).Children(func() {
				ui.ButtonBase().
					Label(cardLabel).
					OnClick(openDevice).
					Style(
						uikit.StPointer,
						s.Width(s.Fill),
						s.Padding(4, 6),
						s.Margin(-4, -6),
						s.Radius(theme.RadiusControl),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Gap(10),
						s.Hover(s.Background(theme.Ink.SideHover)),
						s.Pressed(s.Background(theme.Ink.SidePressed)),
					).
					Children(func() {
						ui.Dynamic(func() {
							a.Store.SettingsVer.Get()
							a.LocaleVer.Get()
							d, ok := a.device(id)
							if !ok {
								return
							}
							renderOverviewCardHeader(d, a.phaseView(c, d))
						})
					})

				ui.Dynamic(func() {
					a.Store.SettingsVer.Get()
					a.LocaleVer.Get()
					d, ok := a.device(id)
					if !ok {
						return
					}
					v := a.phaseView(c, d)
					uikit.DeviceCompactState(v, a.deviceAction(d, v))
				})
			})
			return
		}

		// Unified single clickable card for live, stale, or actionless dead states.
		ui.ButtonBase().
			Label(cardLabel).
			OnClick(openDevice).
			Style(
				uikit.StCardInteractive,
				s.Width(s.Fill),
				s.Padding(18),
				s.Align(s.Stretch),
				s.Justify(s.Start),
			).
			Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Gap(14),
				).Children(func() {
					ui.Dynamic(func() {
						a.Store.SettingsVer.Get()
						a.LocaleVer.Get()
						d, ok := a.device(id)
						if !ok {
							return
						}
						v := a.phaseView(c, d)
						ui.Row().Style(
							s.Width(s.Fill),
							s.Align(s.Center),
							s.Justify(s.SpaceBetween),
							s.Gap(10),
						).Children(func() {
							renderOverviewCardHeader(d, v)
						})

						if v.Dead {
							uikit.DeviceCompactState(v, nil)
							return
						}

						a.renderOverviewCardLiveBody(d, v)
					})
				})
			})
	})
}

func renderOverviewCardHeader(d dev, v uikit.DevicePhaseView) {
	ui.Row().Style(
		s.Align(s.Center),
		s.Gap(8),
		s.Grow(1),
		s.Shrink(1),
	).Children(func() {
		ui.Icon(uikit.FamilyIcon(d.m.Family)).Style(
			s.Size(16, 16),
			s.TextColor(theme.Ink.TextSecondary),
			s.NoShrink(true),
		)
		ui.Text(d.shortName()).Style(
			s.FontSize(15),
			s.FontWeight(theme.WeightSemiBold),
			s.TextColor(theme.Ink.Text),
			s.SingleLine(true),
			s.Ellipsis("…"),
		)
		ui.Text(string(d.m.ID)).Style(
			theme.StMono,
			s.FontSize(11.5),
			s.FontWeight(theme.WeightRegular),
			s.TextColor(theme.Ink.TextMuted),
			s.NoShrink(true),
			s.SingleLine(true),
		)
	})

	// Show status badge only when not healthy live connected so live cards stay
	// quiet and never repeat status words alongside power bank flow badges.
	if !v.Live {
		uikit.StatusBadge(v.Word, v.Tone, v.Icon)
	}
}

func (a *App) renderOverviewCardLiveBody(d dev, v uikit.DevicePhaseView) {
	staleOpacity := float32(1)
	if !v.Live {
		staleOpacity = 0.58
	}

	isBank := d.m.Family == model.FamilyPowerBank

	// Hero readout row + visual rail + sparkline + summary.
	ui.Column().Style(
		s.Width(s.Fill),
		s.Gap(12),
		s.Opacity(staleOpacity),
	).Children(func() {
		if isBank {
			pb := d.bank()
			net := flow(pb)
			flowText, flowTone, flowIcon := a.bankFlow(pb)

			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(10),
			).Children(func() {
				ui.Row().Style(s.Align(s.Baseline), s.Gap(2)).Children(func() {
					if pb.BatteryPercent != nil {
						ui.Text(fmt.Sprintf("%.1f", *pb.BatteryPercent)).Style(
							theme.HeroNumberStyle(38),
							s.TextColor(theme.Ink.Text),
							s.SingleLine(true),
						)
						ui.Text("%").Style(
							theme.StMono,
							s.FontSize(16),
							s.FontWeight(theme.WeightMedium),
							s.TextColor(theme.Ink.TextSecondary),
							s.SingleLine(true),
						)
					} else {
						ui.Text(dashNone).Style(
							theme.HeroNumberStyle(38),
							s.TextColor(theme.Ink.TextMuted),
							s.SingleLine(true),
						)
					}
				})

				ui.Column().Style(s.Align(s.End), s.Gap(4), s.NoShrink(true)).Children(func() {
					netCol := theme.Ink.TextSecondary
					switch {
					case net > 0.5:
						netCol = theme.Ink.Success
					case net < -0.5:
						netCol = theme.Ink.Accent
					}
					ui.Text(fmtSignedWatts(net)).Style(
						theme.StMono,
						s.FontSize(13.5),
						s.FontWeight(theme.WeightSemiBold),
						s.TextColor(netCol),
						s.SingleLine(true),
					)
					uikit.StatusBadge(flowText, flowTone, flowIcon)
				})
			})

			uikit.BatteryBar(deref(pb.BatteryPercent), pb.Charging, 6)

			uikit.Sparkline(uikit.SparklineOpts{
				Samples:     d.st.Watts,
				Height:      64,
				Color:       theme.Ink.Success,
				NegColor:    theme.Ink.PortC1,
				Signed:      true,
				Interactive: false,
				ShowMeta:    false,
				MaxFloor:    10,
			})

			summary := fmtSignedWatts(net)
			if pb.Charging && pb.TimeLeftHours != nil && pb.TimeLeftMinutes != nil && *pb.TimeLeftHours+*pb.TimeLeftMinutes > 0 {
				summary += " · " + locales.FullIn(fmtHM(pb.TimeLeftHours, pb.TimeLeftMinutes))
			} else if deref(pb.InputPowerW) > 0.5 || deref(pb.OutputPowerW) > 0.5 {
				summary = fmt.Sprintf("%s %s W · %s %s W",
					locales.PortInput(), fmtWatts(deref(pb.InputPowerW)),
					locales.PortOutput(), fmtWatts(deref(pb.OutputPowerW)),
				)
			}
			ui.Text(summary).Style(
				uikit.StHelpText,
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
		} else {
			ch := d.charger()
			total := deref(ch.TotalOutputPowerW)

			ui.Row().Style(
				s.Width(s.Fill),
				s.Align(s.Baseline),
				s.Justify(s.SpaceBetween),
				s.Gap(10),
			).Children(func() {
				ui.Row().Style(s.Align(s.Baseline), s.Gap(5)).Children(func() {
					ui.Text(fmtWatts(total)).Style(
						theme.HeroNumberStyle(38),
						s.TextColor(theme.Ink.Text),
						s.SingleLine(true),
					)
					ui.Text("W").Style(
						theme.StMono,
						s.FontSize(16),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.TextSecondary),
						s.SingleLine(true),
					)
				})

				if d.m.RatedW > 0 {
					ui.Text(fmt.Sprintf("/ %.0f W", d.m.RatedW)).Style(
						theme.StMono,
						s.FontSize(13),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.TextMuted),
						s.NoShrink(true),
						s.SingleLine(true),
					)
				}
			})

			ports := d.ports()
			segs := make([]uikit.BarSegment, 0, len(ports))
			for _, p := range ports {
				if p.Active && p.PowerW > 0.05 {
					segs = append(segs, uikit.BarSegment{
						Label: p.Name,
						Value: p.PowerW,
						Color: theme.PortColor(p.Name),
					})
				}
			}
			uikit.ProportionalBar(segs, d.m.RatedW, 6)

			uikit.Sparkline(uikit.SparklineOpts{
				Samples:     d.st.Watts,
				Height:      64,
				Color:       theme.Ink.Accent,
				Signed:      false,
				Interactive: false,
				ShowMeta:    false,
				MaxFloor:    10,
			})

			ui.Text(a.chargerSummary(d)).Style(
				uikit.StHelpText,
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
		}
	})

	// Hairline divider separating hero telemetry from the borderless port strip.
	uikit.Hairline()

	// Horizontal equal-width borderless port strip.
	ports := d.ports()
	if len(ports) > 0 {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Columns(s.Repeat(len(ports), s.Fr(1))),
			s.Gap(8),
			s.Opacity(staleOpacity),
		).Children(func() {
			for _, p := range ports {
				dotCol := theme.Ink.Track
				valText := dashNone
				valCol := theme.Ink.TextMuted
				if p.Active {
					dotCol = theme.PortColor(p.Name)
					valCol = theme.Ink.Text
					if p.PowerW > 0 && p.PowerW < 1 {
						valText = fmt.Sprintf("%.1f W", p.PowerW)
					} else {
						valText = fmt.Sprintf("%.0f W", math.Round(p.PowerW))
					}
				}
				ui.Column().Style(s.Gap(3), s.Align(s.Start)).Children(func() {
					ui.Row().Style(s.Height(16), s.Align(s.Center), s.Gap(5)).Children(func() {
						ui.Box().Style(
							s.Size(6, 6),
							s.Radius(theme.RadiusFull),
							s.Background(dotCol),
							s.NoShrink(true),
						)
						ui.Text(portShortLabel(p.Name)).Style(
							s.FontSize(11.5),
							s.FontWeight(theme.WeightMedium),
							s.TextColor(theme.Ink.TextMuted),
							s.SingleLine(true),
						)
					})
					ui.Text(valText).Style(
						theme.StMono,
						s.FontSize(13),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(valCol),
						s.SingleLine(true),
					)
				})
			}
		})
	}
}

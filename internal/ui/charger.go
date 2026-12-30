package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/cover"
	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// renderChargerLive renders live telemetry and port cards for an Anker Prime Charger.
func (a *App) renderChargerLive(c *ui.Context, d dev) {
	deviceID := d.ID()

	ui.Dynamic(func() {
		a.Store.SettingsVer.Get()
		a.Store.CoversVer.Get()
		a.Store.TickVer.Get()
		a.LocaleVer.Get()

		cur, ok := a.device(deviceID)
		if !ok {
			return
		}
		cur.st.Ver.Get()

		v := a.phaseView(c, cur)
		if v.Dead {
			uikit.DeviceDeadCanvas(cur.m.Family, v, a.deviceAction(cur, v))
			return
		}

		ch := cur.charger()
		ports := cur.ports()
		total := deref(ch.TotalOutputPowerW)
		compact := a.devContentWidth(c) < theme.CompactWidth

		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			// Hero Instrument Card: left telemetry stage + right device facts column.
			renderHero := func() {
				// Left telemetry stage.
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.Width(s.Fill), s.Gap(14)).Children(func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text(locales.ChargerTotal()).Style(
							s.FontSize(12.5),
							s.FontWeight(theme.WeightMedium),
							s.TextColor(theme.Ink.TextSecondary),
						)
						ui.Row().Style(s.Align(s.End), s.Gap(6)).Children(func() {
							ui.Text(fmtWatts(total)).Style(
								theme.HeroNumberStyle(46),
								s.TextColor(theme.Ink.Text),
							)
							ui.Text("W").Style(
								s.FontSize(20),
								s.FontWeight(theme.WeightMedium),
								s.TextColor(theme.Ink.TextSecondary),
								s.MarginBottom(5),
							)
							if cur.m.RatedW > 0 {
								ui.Text(fmt.Sprintf("/ %.0f W", cur.m.RatedW)).Style(
									theme.StMono,
									s.FontSize(14),
									s.FontWeight(theme.WeightRegular),
									s.TextColor(theme.Ink.TextMuted),
									s.MarginBottom(7),
									s.MarginLeft(4),
								)
							}
						})
					})

					// Continuous proportional power-share rail + inline port legend.
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						segs := make([]uikit.BarSegment, 0, len(ports))
						for _, p := range ports {
							val := 0.0
							if p.Active {
								val = p.PowerW
							}
							segs = append(segs, uikit.BarSegment{
								Label: p.Name,
								Value: val,
								Color: theme.PortColor(p.Name),
							})
						}
						uikit.ProportionalBar(segs, cur.m.RatedW, 8)

						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(14)).Children(func() {
							for _, p := range ports {
								val := 0.0
								if p.Active {
									val = p.PowerW
								}
								dotOpacity := float32(1)
								valColor := theme.Ink.Text
								lblColor := theme.Ink.TextSecondary
								if !p.Active {
									dotOpacity = 0.35
									valColor = theme.Ink.TextMuted
									lblColor = theme.Ink.TextMuted
								}
								ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
									ui.Box().Style(
										s.Size(6, 6),
										s.Radius(theme.RadiusFull),
										s.Background(theme.PortColor(p.Name)),
										s.Opacity(dotOpacity),
										s.NoShrink(true),
									)
									ui.Text(portShortLabel(p.Name)).Style(
										s.FontSize(12),
										s.FontWeight(theme.WeightMedium),
										s.TextColor(lblColor),
										s.SingleLine(true),
									)
									ui.Text(fmtWatts(val) + " W").Style(
										theme.StMono,
										s.FontSize(12),
										s.FontWeight(theme.WeightMedium),
										s.TextColor(valColor),
										s.SingleLine(true),
									)
								})
							}
						})
					})

					// Interactive scaled sparkline.
					uikit.Sparkline(uikit.SparklineOpts{
						Samples:     cur.st.Watts,
						Height:      96,
						Color:       theme.Ink.PortC1,
						Interactive: true,
						ShowMeta:    true,
						MaxFloor:    20,
					})
				})

				if compact {
					uikit.Hairline()
				} else {
					ui.Box().Style(uikit.StHairlineV)
				}

				// Right device facts column.
				factsStyle := []s.Attr{s.Gap(4)}
				if compact {
					factsStyle = append(factsStyle, s.Width(s.Fill))
				} else {
					factsStyle = append(factsStyle, s.Width(272), s.NoShrink(true))
				}
				ui.Column().Style(factsStyle...).Children(func() {
					ui.Text(locales.SectionDevice()).Style(uikit.StSectionTitle, s.MarginBottom(4))

					serial := cleanStr(ch.Serial)
					if serial == "" {
						serial = cur.set.Name
					}
					uikit.FactRow(nil, locales.FactSerial(), orDash(serial), true, nil)
					uikit.FactRow(nil, locales.FactFirmware(), orDash(cleanStr(ch.Firmware)), true, nil)
					uikit.FactRow(nil, locales.FactMAC(), orDash(cleanStr(ch.MACAddress)), true, nil)
					uikit.FactRow(nil, locales.FactBrightness(), fmtInt(ch.ScreenBrightness, "%"), true, nil)

					if cur.m.Covers {
						if cov, ok := a.currentCover(cur); ok {
							a.renderChargerCoverFact(cur.ID(), cov)
						}
					}
				})
			}

			if compact {
				ui.Column().Style(uikit.StCard, s.Width(s.Fill), s.Padding(20), s.Gap(18)).Children(renderHero)
			} else {
				ui.Row().Style(uikit.StCard, s.Width(s.Fill), s.Padding(20), s.Gap(24), s.Align(s.Stretch)).Children(renderHero)
			}

			// Port Cards Grid: 3 equal columns on wide, 1 column on compact.
			cols := 3
			if compact {
				cols = 1
			}
			ui.Box().Style(
				s.Width(s.Fill),
				s.Columns(s.Repeat(cols, s.Fr(1))),
				s.Gap(14),
			).Children(func() {
				for _, p := range ports {
					chargerPortCard(p)
				}
			})
		})
	})
}

func (a *App) renderChargerCoverFact(deviceID string, cov cover.Item) {
	ui.ButtonBase().Label(locales.FactCover() + ": " + cov.Name).OnClick(func() {
		a.tabSignal(deviceID).Set(TabCovers)
	}).Style(
		uikit.StPointer,
		s.Width(s.Fill),
		s.Height(28),
		s.PaddingX(6),
		s.MarginX(-6),
		s.Radius(theme.RadiusControl),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
		s.Hover(s.Background(theme.Ink.SideHover)),
		s.Pressed(s.Background(theme.Ink.SidePressed)),
	).Children(func() {
		ui.Text(locales.FactCover()).Style(
			s.FontSize(12.5),
			s.TextColor(theme.Ink.TextSecondary),
			s.SingleLine(true),
			s.NoShrink(true),
		)
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(1)).Children(func() {
			ui.Box().Style(
				s.Size(20, 20),
				s.Radius(5),
				s.Background(theme.Ink.Surface),
				s.BorderColor(theme.Ink.Border),
				s.BorderWidth(1),
				s.Overflow(s.Clip),
				s.NoShrink(true),
			).Children(func() {
				ui.Image(func() ui.ImageSource {
					if bmp := a.coverBitmap(cov); bmp != nil {
						return bmp
					}
					return nil
				}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ui.ContentTransition{})
			})
			ui.Text(cov.Name).Style(
				s.FontSize(12.5),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(theme.Ink.Accent),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			ui.Icon(theme.IcChevronR).Style(
				s.Size(12, 12),
				s.TextColor(theme.Ink.Accent),
				s.NoShrink(true),
			)
		})
	})
}

func chargerPortCard(p device.Port) {
	statusWord := locales.PortIdle()
	statusTone := uikit.ToneMuted
	var statusIcon *ui.SVG
	switch {
	case p.Active:
		statusWord = locales.PortOutput()
		statusTone = uikit.ToneSuccess
	case p.Energized:
		statusWord = locales.PortPowered()
		statusTone = uikit.ToneWarning
	}

	ui.Column().Style(
		uikit.StCard,
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(10),
	).Children(func() {
		// Top row: vertical port accent bar + port name + calm status pill.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(1)).Children(func() {
				accentOpacity := float32(1)
				if !p.Active {
					accentOpacity = 0.4
				}
				ui.Box().Style(
					s.Width(3),
					s.Height(14),
					s.Radius(2),
					s.Background(theme.PortColor(p.Name)),
					s.Opacity(accentOpacity),
					s.NoShrink(true),
				)
				ui.Text(portHeading(p.Name)).Style(
					s.FontSize(13.5),
					s.FontWeight(theme.WeightSemiBold),
					s.TextColor(theme.Ink.Text),
					s.SingleLine(true),
				)
			})
			uikit.StatusBadge(statusWord, statusTone, statusIcon)
		})

		// Primary wattage readout + inline tabular V/A line (fixed height for cross-card hairline alignment).
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.End), s.Gap(4)).Children(func() {
				switch {
				case p.Active:
					ui.Text(fmtWatts(p.PowerW)).Style(
						theme.HeroNumberStyle(28),
						s.TextColor(theme.Ink.Text),
					)
					ui.Text("W").Style(
						s.FontSize(14),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.TextSecondary),
						s.MarginBottom(3),
					)
				case p.Sampled:
					ui.Text("0.0").Style(
						theme.HeroNumberStyle(28),
						s.TextColor(theme.Ink.TextMuted),
					)
					ui.Text("W").Style(
						s.FontSize(14),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.TextMuted),
						s.MarginBottom(3),
					)
				default:
					ui.Text(dashNone).Style(
						theme.HeroNumberStyle(28),
						s.TextColor(theme.Ink.TextMuted),
					)
				}
			})

			ui.Row().Style(s.Width(s.Fill), s.Height(18), s.Align(s.Center)).Children(func() {
				if p.Active {
					ui.Text(fmt.Sprintf("%.2f V  ·  %.2f A", p.VoltageV, p.CurrentA)).Style(
						theme.StMono,
						s.FontSize(13),
						s.FontWeight(theme.WeightRegular),
						s.TextColor(theme.Ink.TextSecondary),
						s.SingleLine(true),
					)
				}
			})
		})

		uikit.Hairline()

		// Fixed-height detail area so all 3 port cards share identical heights.
		ui.Column().Style(s.Width(s.Fill), s.MinHeight(78), s.Gap(2)).Children(func() {
			if !p.Active {
				msg := locales.PortNothing()
				if p.Energized {
					msg = locales.PortStateNoLoad()
				}
				ui.Text(msg).Style(
					s.FontSize(12.5),
					s.TextColor(theme.Ink.TextMuted),
					s.PaddingTop(4),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				return
			}

			shown := false
			if cable := cleanStr(p.Cable); cable != "" {
				chargerPortDetailRow(theme.IcCable, locales.PortCable(), cable)
				shown = true
			}
			if proto := cleanStr(p.ChargingInfo); proto != "" {
				chargerPortDetailRow(theme.IcBolt, locales.PortProtocol(), proto)
				shown = true
			}
			if devName := cleanStr(p.DeviceName); devName != "" {
				chargerPortDetailRow(theme.IcLaptop, locales.PortDevice(), devName)
				shown = true
			}
			if !shown {
				ui.Text(locales.PortStateSupplying()).Style(
					s.FontSize(12.5),
					s.TextColor(theme.Ink.TextSecondary),
					s.PaddingTop(4),
					s.SingleLine(true),
				)
			}
		})
	})
}

func chargerPortDetailRow(icon *ui.SVG, label, value string) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(24),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(10),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Icon(icon).Style(s.Size(12, 12), s.TextColor(theme.Ink.TextMuted), s.NoShrink(true))
			ui.Text(label).Style(s.FontSize(12), s.TextColor(theme.Ink.TextSecondary), s.SingleLine(true))
		})
		ui.Text(value).Style(
			s.FontSize(12),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(theme.Ink.Text),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Shrink(1),
		)
	})
}

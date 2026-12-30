package ui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/cover"
	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

func chargerModeName(ch *device.Charger) string {
	if ch == nil || ch.ChargingMode == nil {
		return dashNone
	}
	switch *ch.ChargingMode {
	case 0:
		return locales.ModeAI2()
	case 1:
		return locales.ModeStandard()
	case 2:
		return locales.ModeCustom()
	default:
		return dashNone
	}
}

func displayFirmware(esp32, mcu *string) string {
	if fw := cleanStr(esp32); fw != "" {
		return fw
	}
	return orDash(cleanStr(mcu))
}

func formatCountdown(sec int) string {
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	ss := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, ss)
	}
	return fmt.Sprintf("%d:%02d", m, ss)
}

// renderChargerLive renders live telemetry, 6-hour history, and controllable port cards.
func (a *App) renderChargerLive(c *ui.Context, d dev) {
	deviceID := d.ID()
	chartMode := ui.NewSignal(0) // 0 = 2 min live, 1 = 6 hr history

	ui.Show(func() bool {
		a.Store.SettingsVer.Get()
		cur, ok := a.device(deviceID)
		if !ok {
			return true
		}
		return a.phaseView(c, cur).Dead
	}, func() {
		ui.Dynamic(func() {
			a.Store.SettingsVer.Get()
			a.Store.TickVer.Get()
			a.LocaleVer.Get()
			cur, ok := a.device(deviceID)
			if !ok {
				return
			}
			v := a.phaseView(c, cur)
			uikit.DeviceDeadCanvas(cur.m.Family, v, a.deviceAction(cur, v))
		})
	}, func() {
		// Structural layout rebuilds only on viewport compact breakpoint or locale change,
		// keeping interactive port switches and timer popovers alive across 1Hz telemetry ticks (U-03).
		ui.Dynamic(func() {
			a.LocaleVer.Get()
			compact := a.devContentWidth(c) < theme.CompactWidth
			cur, ok := a.device(deviceID)
			if !ok {
				return
			}

			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				renderHero := func() {
					// Left telemetry stage.
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.Width(s.Fill), s.Gap(14)).Children(func() {
						// Headline total output + proportional bar + port legend.
						ui.Dynamic(func() {
							cur.st.Ver.Get()
							a.Store.TickVer.Get()
							ch := cur.charger()
							ports := cur.ports()
							total := deref(ch.TotalOutputPowerW)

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
						})

						// Live 2-min sparkline or 6-hour port history at identical height (U-02).
						a.renderChargerChart(cur, chartMode)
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
						ui.Dynamic(func() {
							a.Store.SettingsVer.Get()
							a.Store.CoversVer.Get()
							cur.st.Ver.Get()
							ch := cur.charger()

							ui.Text(locales.SectionDevice()).Style(uikit.StSectionTitle, s.MarginBottom(4))

							if cur.m.ChargingModes {
								uikit.FactRow(nil, locales.FactChargingMode(), chargerModeName(ch), false, func() {
									a.tabSignal(cur.ID()).Set(TabSettings)
								})
							}
							uikit.FactRow(nil, locales.FactBrightness(), fmtInt(ch.ScreenBrightness, "%"), true, nil)
							if ch.BoardTempC != nil {
								uikit.FactRow(nil, locales.FactTemperature(), fmtInt(ch.BoardTempC, "°C"), true, nil)
							}
							serial := cleanStr(ch.Serial)
							if serial == "" {
								serial = cur.set.Name
							}
							uikit.FactRow(nil, locales.FactSerial(), orDash(serial), true, nil)
							uikit.FactRow(nil, locales.FactFirmware(), displayFirmware(ch.ESP32Firmware, ch.Firmware), true, nil)
							uikit.FactRow(nil, locales.FactMAC(), orDash(cleanStr(ch.MACAddress)), true, nil)

							if cur.m.Covers {
								if cov, ok := a.currentCover(cur); ok {
									a.renderChargerCoverFact(cur.ID(), cov)
								}
							}
						})
					})
				}

				if compact {
					ui.Column().Style(uikit.StCard, s.Width(s.Fill), s.Padding(20), s.Gap(18)).Children(renderHero)
				} else {
					ui.Row().Style(uikit.StCard, s.Width(s.Fill), s.Padding(20), s.Gap(24), s.Align(s.Stretch)).Children(renderHero)
				}

				// Port Cards Grid: 3 equal columns on wide, 1 column on compact.
				cols := len(cur.m.Ports)
				if cols <= 0 {
					cols = 3
				}
				if compact {
					cols = 1
				}
				ui.Box().Style(
					s.Width(s.Fill),
					s.Columns(s.Repeat(cols, s.Fr(1))),
					s.Gap(14),
				).Children(func() {
					for i, portName := range cur.m.Ports {
						a.renderChargerPortCard(c, cur, i, portName)
					}
				})
			})
		})
	})
}

func (a *App) renderChargerChart(cur dev, chartMode *ui.Signal[int]) {
	deviceID := cur.ID()

	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		// Chart canvas (fixed 96px height across both modes).
		ui.Dynamic(func() {
			cur.st.Ver.Get()
			mode := chartMode.Get()
			if mode == 1 && cur.m.PortHistory {
				emptyMsg := locales.HistoryEmpty()
				if cur.st.HistoryLoading {
					emptyMsg = locales.HistoryLoading()
				}
				uikit.PortHistoryChart(uikit.PortHistoryOpts{
					History:     cur.st.PortHistory,
					Height:      96,
					MaxFloor:    20,
					WindowLabel: "",
					EmptyLabel:  emptyMsg,
				})
				return
			}
			uikit.Sparkline(uikit.SparklineOpts{
				Samples:     cur.st.Watts,
				Height:      96,
				Color:       theme.Ink.PortC1,
				Interactive: true,
				ShowMeta:    false,
				MaxFloor:    20,
			})
		})

		// Unified bottom meta bar: text-level range toggle on left (U-01) + peak readout on right.
		ui.Row().Style(s.Width(s.Fill), s.Height(20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			if cur.m.PortHistory {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					rangeBtn := func(idx int, label string) {
						ui.ButtonBase().Label(label).OnClick(func() {
							if chartMode.Peek() == idx {
								return
							}
							chartMode.Set(idx)
							if idx == 1 && !cur.st.HistoryLoading && a.Dev != nil && cur.st.Status.Phase == link.PhaseConnected {
								// Silently refresh 6h history when empty or older than 30s (U-09).
								if cur.st.PortHistory == nil || a.Store.Now().Sub(cur.st.PortHistory.FetchedAt) > 30*time.Second {
									a.Dev.FetchPortHistory(deviceID)
								}
							}
						}).Style(
							uikit.StPointer,
							s.Height(20),
							s.Align(s.Center),
							s.TextColor(func() s.Color {
								if chartMode.Get() == idx {
									return theme.Ink.Text
								}
								return theme.Ink.TextMuted
							}),
							s.Hover(s.TextColor(theme.Ink.Text)),
						).Children(func() {
							ui.Text(label).Style(
								s.FontSize(11.5),
								s.FontWeight(func() s.Weight {
									if chartMode.Get() == idx {
										return theme.WeightSemiBold
									}
									return theme.WeightRegular
								}),
								s.SingleLine(true),
							)
						})
					}
					rangeBtn(0, locales.SparkWindow())
					ui.Text("·").Style(uikit.StMetaText)
					rangeBtn(1, locales.History6h())
				})
			} else {
				ui.Text(locales.SparkWindow()).Style(uikit.StMetaText)
			}

			ui.Text(func() string {
				cur.st.Ver.Get()
				peak := 0.0
				if chartMode.Get() == 1 && cur.m.PortHistory {
					if cur.st.PortHistory == nil || len(cur.st.PortHistory.Samples) < 2 {
						return ""
					}
					for _, smp := range cur.st.PortHistory.Samples {
						if tot := smp.TotalPowerW(); tot > peak {
							peak = tot
						}
					}
				} else {
					if len(cur.st.Watts) == 0 {
						return ""
					}
					for _, smp := range cur.st.Watts {
						if smp.Value > peak {
							peak = smp.Value
						}
					}
				}
				return locales.SparkPeak(fmt.Sprintf("%.0f W", peak))
			}).Style(uikit.StMetaText, theme.StMono, s.SingleLine(true))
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

func (a *App) renderChargerPortCard(c *ui.Context, cur dev, portIdx int, portName string) {
	deviceID := cur.ID()
	heading := portHeading(portName)

	readPort := func() device.Port {
		ports := cur.ports()
		if portIdx >= 0 && portIdx < len(ports) {
			return ports[portIdx]
		}
		return device.Port{Name: portName}
	}

	portSwitchVal := func(p device.Port) bool {
		if p.PowerSwitch != nil {
			return *p.PowerSwitch
		}
		return true
	}

	swSig := ui.NewSignal(portSwitchVal(readPort()))
	var swHoldUntil time.Time
	menuOpen := ui.NewSignal(false)

	ui.Watch(func() uint64 {
		return cur.st.Ver.Get()
	}, func(_, _ uint64) {
		p := readPort()
		if p.PowerSwitch == nil {
			return
		}
		want := *p.PowerSwitch
		if swSig.Peek() == want {
			swHoldUntil = time.Time{}
			return
		}
		if a.nowOf(c).Before(swHoldUntil) {
			return
		}
		swSig.Set(want)
	})

	isDisconnected := func() bool {
		cur.st.Ver.Get()
		return cur.st.Status.Phase != link.PhaseConnected
	}

	buildTimerMenu := func(m *ui.Menu) {
		p := readPort()
		if p.CountdownActive != nil && *p.CountdownActive {
			m.Item(locales.TimerOff()).OnClick(func() {
				if a.Dev != nil {
					a.Dev.SetPortCountdown(deviceID, portIdx, 0)
				}
			})
			m.Separator()
		}
		presets := []struct {
			label string
			sec   uint32
		}{
			{locales.Timer30m(), 1800},
			{locales.Timer1h(), 3600},
			{locales.Timer2h(), 7200},
			{locales.Timer3h(), 10800},
		}
		for _, pr := range presets {
			sec := pr.sec
			m.Item(pr.label).OnClick(func() {
				if a.Dev != nil {
					a.Dev.SetPortCountdown(deviceID, portIdx, sec)
				}
			})
		}
	}

	ui.Column().Style(
		uikit.StCard,
		s.Width(s.Fill),
		s.Padding(16),
		s.Gap(10),
	).Children(func() {
		// Live telemetry upper body (updates on 1Hz tick without touching bottom controls).
		ui.Dynamic(func() {
			cur.st.Ver.Get()
			p := readPort()
			swOn := portSwitchVal(p)

			statusWord := locales.PortIdle()
			statusTone := uikit.ToneMuted
			var statusIcon *ui.SVG
			switch {
			case !swOn:
				statusWord = locales.StateOff()
				statusTone = uikit.ToneMuted
			case p.Active:
				statusWord = locales.PortOutput()
				statusTone = uikit.ToneSuccess
			case p.Energized:
				statusWord = locales.PortPowered()
				statusTone = uikit.ToneWarning
			}

			// Top row: vertical port accent bar + port name + calm status pill.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Shrink(1)).Children(func() {
					accentOpacity := float32(1)
					if !p.Active {
						accentOpacity = 0.4
					}
					if !swOn {
						accentOpacity = 0.2
					}
					ui.Box().Style(
						s.Width(3),
						s.Height(14),
						s.Radius(2),
						s.Background(theme.PortColor(p.Name)),
						s.Opacity(accentOpacity),
						s.NoShrink(true),
					)
					ui.Text(heading).Style(
						s.FontSize(13.5),
						s.FontWeight(theme.WeightSemiBold),
						s.TextColor(theme.Ink.Text),
						s.SingleLine(true),
					)
				})
				uikit.StatusBadge(statusWord, statusTone, statusIcon)
			})

			// Primary wattage readout + inline tabular V/A line.
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Align(s.End), s.Gap(4)).Children(func() {
					switch {
					case swOn && p.Active:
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
					case swOn && p.Sampled:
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
					if swOn && p.Active {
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
				if !swOn {
					ui.Text(locales.PortStateOff()).Style(
						s.FontSize(12.5),
						s.TextColor(theme.Ink.TextMuted),
						s.PaddingTop(4),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					return
				}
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

		// Stable bottom control footer (output switch + countdown popover).
		if cur.m.PortControl {
			uikit.Hairline()
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(28),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(8),
			).Children(func() {
				timerDisabled := func() bool {
					return isDisconnected() || !swSig.Get()
				}
				timerActive := func() bool {
					cur.st.Ver.Get()
					p := readPort()
					return p.CountdownActive != nil && *p.CountdownActive
				}
				ui.ButtonBase().
					Label(locales.PortTimerLabel(heading)).
					Disabled(timerDisabled).
					PopoverMenuButton(buildTimerMenu, ui.PopoverMenuButtonOptions{
						Placement: ui.Placement{Align: s.Start, Offset: 4},
						Open:      menuOpen,
					}).
					Style(
						uikit.StPointer,
						s.Height(26),
						s.PaddingX(8),
						s.MarginLeft(-8),
						s.Gap(5),
						s.Radius(theme.RadiusControl),
						s.Align(s.Center),
						s.TextColor(func() s.Color {
							if timerActive() {
								return theme.Ink.Accent
							}
							return theme.Ink.TextSecondary
						}),
						s.Hover(s.Background(theme.Ink.SideHover), s.TextColor(theme.Ink.Text)),
						s.Pressed(s.Background(theme.Ink.SidePressed)),
						s.Disabled(s.Opacity(0.38)),
					).Children(func() {
					ui.Icon(theme.IcClock).Style(s.Size(12.5, 12.5), s.NoShrink(true))
					ui.Text(func() string {
						cur.st.Ver.Get()
						p := readPort()
						if p.CountdownActive != nil && *p.CountdownActive && p.CountdownRemainSec != nil {
							return formatCountdown(*p.CountdownRemainSec)
						}
						return locales.PortTimer()
					}).Style(
						theme.StTnum,
						s.FontSize(12),
						s.FontWeight(theme.WeightMedium),
						s.SingleLine(true),
					)
				})

				uikit.Toggle(swSig, "", func(on bool) {
					swHoldUntil = a.nowOf(c).Add(1500 * time.Millisecond)
					if a.Dev != nil {
						a.Dev.SetPortSwitch(deviceID, portIdx, on)
					}
				}).Label(locales.PortPowerLabel(heading)).Disabled(isDisconnected)
			})
		}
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

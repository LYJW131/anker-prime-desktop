package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

func bankModeName(pb *device.PowerBank) string {
	if pb == nil || pb.ChargingMode == nil {
		return dashNone
	}
	switch *pb.ChargingMode {
	case 0:
		return locales.ModeSmart()
	case 2:
		return locales.ModeLongevity()
	case 3:
		return locales.ModeCustom()
	default:
		return dashNone
	}
}

func formatBankTemps(t1, t2 *int) string {
	switch {
	case t1 != nil && t2 != nil:
		return fmt.Sprintf("%d°C · %d°C", *t1, *t2)
	case t1 != nil:
		return fmt.Sprintf("%d°C", *t1)
	case t2 != nil:
		return fmt.Sprintf("%d°C", *t2)
	default:
		return dashNone
	}
}

// renderPowerBankLive renders live battery, net flow, and port cards for an Anker Prime Power Bank.
func (a *App) renderPowerBankLive(c *ui.Context, d dev) {
	deviceID := d.ID()

	ui.Dynamic(func() {
		a.Store.SettingsVer.Get()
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

		pb := cur.bank()
		ports := cur.ports()
		pct := deref(pb.BatteryPercent)
		inW := deref(pb.InputPowerW)
		outW := deref(pb.OutputPowerW)
		netW := flow(pb)
		flowWord, flowTone, flowIcon := a.bankFlow(pb)
		compact := a.devContentWidth(c) < theme.CompactWidth

		netColor := theme.Ink.TextMuted
		if netW > 0.05 {
			netColor = theme.Ink.Success
		} else if netW < -0.05 {
			netColor = theme.Ink.PortC1
		}

		hasETA := pb.Charging && pb.TimeLeftHours != nil && pb.TimeLeftMinutes != nil &&
			(*pb.TimeLeftHours > 0 || *pb.TimeLeftMinutes > 0)

		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			// Hero Instrument Card: left battery/flow stage + right device facts column.
			renderHero := func() {
				// Left telemetry stage.
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.Width(s.Fill), s.Gap(14)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						// Label + flow status badge.
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
							ui.Text(locales.BankBattery()).Style(
								s.FontSize(12.5),
								s.FontWeight(theme.WeightMedium),
								s.TextColor(theme.Ink.TextSecondary),
							)
							uikit.StatusBadge(flowWord, flowTone, flowIcon)
						})

						// Big battery percent readout + right-aligned net power.
						ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
							ui.Row().Style(s.Align(s.End), s.Gap(4)).Children(func() {
								if pb.BatteryPercent != nil {
									ui.Text(fmtFixed(pb.BatteryPercent, 1)).Style(
										theme.HeroNumberStyle(46),
										s.TextColor(theme.Ink.Text),
									)
									ui.Text("%").Style(
										s.FontSize(20),
										s.FontWeight(theme.WeightMedium),
										s.TextColor(theme.Ink.TextSecondary),
										s.MarginBottom(5),
									)
								} else {
									ui.Text(dashNone).Style(
										theme.HeroNumberStyle(46),
										s.TextColor(theme.Ink.TextMuted),
									)
								}
							})
							ui.Text(fmtSignedWatts(netW)).Style(
								theme.StMono,
								s.FontSize(18),
								s.FontWeight(theme.WeightSemiBold),
								s.TextColor(netColor),
								s.MarginBottom(6),
								s.SingleLine(true),
							)
						})
					})

					// Continuous battery bar + In/Out summary & ETA line.
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						uikit.BatteryBar(pct, pb.Charging, 8)

						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
							inOut := locales.TrayIn(fmtWatts(inW)+" W") + " · " + locales.TrayOut(fmtWatts(outW)+" W")
							ui.Text(inOut).Style(
								theme.StMono,
								s.FontSize(12.5),
								s.FontWeight(theme.WeightRegular),
								s.TextColor(theme.Ink.TextSecondary),
								s.SingleLine(true),
							)
							if hasETA {
								ui.Text(locales.FullIn(fmtHM(pb.TimeLeftHours, pb.TimeLeftMinutes))).Style(
									theme.StTnum,
									s.FontSize(12.5),
									s.FontWeight(theme.WeightMedium),
									s.TextColor(theme.Ink.TextSecondary),
									s.SingleLine(true),
								)
							}
						})
					})

					// Auto-ranged signed sparkline.
					uikit.Sparkline(uikit.SparklineOpts{
						Samples:     cur.st.Watts,
						Height:      96,
						Color:       theme.Ink.Success,
						NegColor:    theme.Ink.PortC1,
						Signed:      true,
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

					uikit.FactRow(theme.IcThermo, locales.FactTemperature(), formatBankTemps(pb.Temperature1C, pb.Temperature2C), true, nil)
					uikit.FactRow(theme.IcHeart, locales.FactHealth(), fmtInt(pb.BatteryHealthPercent, "%"), true, nil)
					uikit.FactRow(theme.IcSun, locales.FactBrightness(), fmtInt(pb.ScreenBrightness, "%"), true, nil)
					if cur.m.ChargingModes {
						uikit.FactRow(theme.IcBolt, locales.FactChargingMode(), bankModeName(pb), false, func() {
							a.tabSignal(cur.ID()).Set(TabSettings)
						})
					}

					serial := cleanStr(pb.Serial)
					if serial == "" {
						serial = cur.set.Name
					}
					uikit.FactRow(nil, locales.FactSerial(), orDash(serial), true, nil)
					uikit.FactRow(nil, locales.FactFirmware(), displayFirmware(pb.ESP32Firmware, pb.Firmware), true, nil)
					uikit.FactRow(nil, locales.FactMAC(), orDash(cleanStr(pb.MACAddress)), true, nil)
				})
			}

			if compact {
				ui.Column().Style(uikit.StCard, s.Width(s.Fill), s.Padding(20), s.Gap(18)).Children(renderHero)
			} else {
				ui.Row().Style(uikit.StCard, s.Width(s.Fill), s.Padding(20), s.Gap(24), s.Align(s.Stretch)).Children(renderHero)
			}

			// Port Cards Grid: 4 equal columns on wide, 2 columns on compact.
			cols := 4
			if compact {
				cols = 2
			}
			ui.Box().Style(
				s.Width(s.Fill),
				s.Columns(s.Repeat(cols, s.Fr(1))),
				s.Gap(12),
			).Children(func() {
				for _, p := range ports {
					bankPortCard(p)
				}
			})
		})
	})
}

func bankPortCard(p device.Port) {
	isDock := strings.EqualFold(p.Name, "DOCK")
	isInput := p.Direction != nil && *p.Direction == "in"

	statusWord := locales.PortIdle()
	statusTone := uikit.ToneMuted
	var statusIcon *ui.SVG
	stateLine := locales.PortStateNone()
	stateColor := theme.Ink.TextMuted

	switch {
	case p.Active && isDock:
		statusWord = locales.PortDocked()
		statusTone = uikit.ToneSuccess
		statusIcon = theme.IcArrowIn
		stateLine = locales.PortStateDocked()
		stateColor = theme.Ink.TextSecondary
	case p.Active && isInput:
		statusWord = locales.PortInput()
		statusTone = uikit.ToneSuccess
		statusIcon = theme.IcArrowIn
		stateLine = locales.PortStateDrawing()
		stateColor = theme.Ink.TextSecondary
	case p.Active:
		statusWord = locales.PortOutput()
		statusTone = uikit.ToneAccent
		statusIcon = theme.IcArrowOut
		stateLine = locales.PortStateSupplying()
		stateColor = theme.Ink.TextSecondary
	case p.Energized:
		statusWord = locales.PortPowered()
		statusTone = uikit.ToneWarning
		stateLine = locales.PortStateNoLoad()
	}

	ui.Column().Style(
		uikit.StCard,
		s.Width(s.Fill),
		s.Padding(14),
		s.Gap(8),
	).Children(func() {
		// Top row: port color bar + heading + concise flow pill.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(1)).Children(func() {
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
					s.FontSize(13),
					s.FontWeight(theme.WeightSemiBold),
					s.TextColor(theme.Ink.Text),
					s.SingleLine(true),
				)
			})
			uikit.StatusBadge(statusWord, statusTone, statusIcon)
		})

		// Wattage readout + inline V/A row (fixed height for cross-card hairline alignment).
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Align(s.End), s.Gap(4)).Children(func() {
				if p.Active {
					ui.Text(fmtWatts(p.PowerW)).Style(
						theme.HeroNumberStyle(24),
						s.TextColor(theme.Ink.Text),
					)
					ui.Text("W").Style(
						s.FontSize(13),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.TextSecondary),
						s.MarginBottom(2),
					)
				} else {
					ui.Text("0.0").Style(
						theme.HeroNumberStyle(24),
						s.TextColor(theme.Ink.TextMuted),
					)
					ui.Text("W").Style(
						s.FontSize(13),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.TextMuted),
						s.MarginBottom(2),
					)
				}
			})

			ui.Row().Style(s.Width(s.Fill), s.Height(18), s.Align(s.Center)).Children(func() {
				if p.Active {
					ui.Text(fmt.Sprintf("%.2f V  ·  %.2f A", p.VoltageV, p.CurrentA)).Style(
						theme.StMono,
						s.FontSize(12.5),
						s.FontWeight(theme.WeightRegular),
						s.TextColor(theme.Ink.TextSecondary),
						s.SingleLine(true),
					)
				}
			})
		})

		uikit.Hairline()

		// Concise live state line (preferring decoded protocol / cable info when active).
		footLine := stateLine
		if p.Active {
			proto := cleanStr(p.ChargingInfo)
			cable := cleanStr(p.Cable)
			switch {
			case proto != "" && cable != "":
				footLine = proto + " · " + cable
			case proto != "":
				footLine = proto
			case cable != "":
				footLine = cable
			}
		}
		ui.Text(footLine).Style(
			s.FontSize(12),
			s.FontWeight(theme.WeightRegular),
			s.TextColor(stateColor),
			s.SingleLine(true),
			s.Ellipsis("…"),
		)
	})
}

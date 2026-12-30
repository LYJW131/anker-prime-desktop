package ui

import (
	"fmt"
	"math"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

const (
	panelMaxHeight float32 = 740
	panelFooterH   float32 = 34
	panelGap       float32 = 8
)

var (
	stPanelCard = s.Of(
		uikit.StPointer,
		s.Direction(s.Vertical),
		s.Align(s.Stretch),
		s.Justify(s.Start),
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(8),
		s.Radius(theme.RadiusPanelIn),
		s.Background(theme.Ink.PanelCard),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Hover(
			s.Background(theme.Ink.PanelCardHover),
			s.BorderColor(theme.Ink.BorderStrong),
		),
		s.Pressed(s.Background(theme.Ink.PanelCardPressed)),
	)

	stPanelFooterIconBtn = s.Of(
		uikit.StPointer,
		s.Size(s.Px(panelFooterH), s.Px(panelFooterH)),
		s.Radius(theme.RadiusPanelIn),
		s.Background(theme.Ink.PanelCard),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(theme.Ink.TextSecondary),
		s.NoShrink(true),
		s.Hover(
			s.Background(theme.Ink.PanelCardHover),
			s.BorderColor(theme.Ink.BorderStrong),
			s.TextColor(theme.Ink.Text),
		),
		s.Pressed(s.Background(theme.Ink.PanelCardPressed)),
	)

	stPanelFooterOpenBtn = s.Of(
		uikit.StPointer,
		s.Grow(1),
		s.Height(panelFooterH),
		s.PaddingX(12),
		s.Radius(theme.RadiusPanelIn),
		s.Background(theme.Ink.Surface),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.TextColor(theme.Ink.Text),
		s.FontSize(12.5),
		s.FontWeight(theme.WeightMedium),
		s.Hover(
			s.Background(theme.Ink.SurfaceHover),
			s.BorderColor(theme.Ink.BorderStrong),
		),
		s.Pressed(s.Background(theme.Ink.SurfacePressed)),
	)

	stPanelCardTitle = s.Of(
		s.FontSize(13),
		s.FontWeight(theme.WeightSemiBold),
		s.TextColor(theme.Ink.Text),
		s.SingleLine(true),
		s.Ellipsis("…"),
		s.Shrink(1),
		s.MinWidth(0),
	)

	stPanelCardSub = s.Of(
		s.FontSize(11.5),
		s.FontWeight(theme.WeightMedium),
		s.TextColor(theme.Ink.TextMuted),
		s.SingleLine(true),
		s.NoShrink(true),
	)

	stPanelMetricLabel = s.Of(
		s.FontSize(11),
		s.FontWeight(theme.WeightRegular),
		s.TextColor(theme.Ink.TextMuted),
		s.SingleLine(true),
		s.Ellipsis("…"),
	)
)

// mountPanelView mounts the 340px menu bar dropdown flyout panel.
func (a *App) mountPanelView(c *ui.Context) {
	shellAttrs := []s.Attr{
		s.Width(PanelWidth),
		s.Height(s.Fill),
		s.Padding(theme.PadPanel),
		s.Gap(panelGap),
		s.Background(theme.Ink.PanelGround),
	}
	var borderV float32
	if runtime.GOOS != "darwin" {
		shellAttrs = append(shellAttrs,
			s.Radius(theme.RadiusPanel),
			s.BorderColor(theme.Ink.Border),
			s.BorderWidth(1),
			s.Overflow(s.Clip),
		)
		borderV = 2
	}

	var rootEl ui.Element
	var lastH float32

	ui.Column().Style(shellAttrs...).Children(func() {
		uikit.ScrollArea(a.scrollState("panel"), theme.Ink.PanelGround, func() {
			rootEl = ui.Column().Ref(&rootEl).Style(s.Width(s.Fill), s.Gap(panelGap)).Children(func() {
				ui.Dynamic(func() {
					a.Store.SettingsVer.Get()
					a.LocaleVer.Get()
					cards := EffectiveCards(&a.Store.Settings)
					for _, r := range cards {
						id, cid := splitRef(r)
						d, ok := a.device(id)
						if !ok {
							continue
						}
						if _, ok := cardOf(d.m, cid); !ok {
							continue
						}
						switch cid {
						case "main":
							a.renderPanelMainCard(c, d)
						case "ports":
							a.renderPanelPortsCard(c, d)
						case "cover":
							a.renderPanelCoverCard(c, d)
						}
					}
				})
			})
		})

		// Restrained concentric footer bar (Settings icon + Open window button).
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(panelFooterH),
			s.Gap(panelGap),
			s.Align(s.Center),
			s.NoShrink(true),
		).Children(func() {
			ui.ButtonBase().
				Label(func() string {
					a.LocaleVer.Get()
					return locales.NavSettings()
				}).
				OnClick(func() {
					a.GoSettings()
					if a.Act != nil {
						a.Act.ShowWindow()
					}
				}).
				Style(stPanelFooterIconBtn).
				Children(func() {
					ui.Icon(theme.IcSettings).Style(s.Size(15, 15))
				})

			ui.ButtonBase().
				OnClick(func() {
					if a.Act != nil {
						a.Act.ShowWindow()
					}
				}).
				Style(stPanelFooterOpenBtn).
				Children(func() {
					ui.Text(func() string {
						a.LocaleVer.Get()
						return locales.TrayOpen()
					}).Style(s.SingleLine(true), s.Ellipsis("…"))
				})
		})
	})

	// Automatically fit flyout height to laid-out content without feedback loops.
	ui.Effect(func() {
		sz := rootEl.Size().Get()
		if sz.Width <= 0 {
			return
		}
		h := theme.PadPanel*2 + panelFooterH + borderV
		if sz.Height > 0.5 {
			h += sz.Height + panelGap
		}
		if h > panelMaxHeight {
			h = panelMaxHeight
		}
		if math.Abs(float64(h-lastH)) > 0.5 {
			lastH = h
			if a.Act != nil {
				a.Act.FitPanel(h)
			}
		}
	})
}

func (a *App) panelCard(d dev, tab Tab, label string, body func()) {
	ui.ButtonBase().
		Label(label).
		OnClick(func() {
			a.GoDevice(d.ID(), tab)
			if a.Act != nil {
				a.Act.ShowWindow()
			}
		}).
		Style(stPanelCard).
		Children(body)
}

func (a *App) renderPanelMainCard(c *ui.Context, d dev) {
	a.panelCard(d, TabLive, d.shortName(), func() {
		ui.Dynamic(func() {
			a.LocaleVer.Get()
			v := a.phaseView(c, d)

			// Card header: monochrome family icon + short name + status badge when non-live.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(7)).Children(func() {
				ui.Icon(uikit.FamilyIcon(d.m.Family)).Style(
					s.Size(14, 14),
					s.TextColor(theme.Ink.TextSecondary),
					s.NoShrink(true),
				)
				ui.Text(d.shortName()).Style(stPanelCardTitle)
				ui.Spacer()
				if !v.Live {
					uikit.StatusBadge(v.Word, v.Tone, v.Icon)
				}
			})

			if v.Dead {
				uikit.DeviceCompactState(v, a.deviceAction(d, v))
				return
			}

			if d.m.Family == model.FamilyPowerBank {
				a.renderPanelBankBody(d, v)
			} else {
				a.renderPanelChargerBody(d, v)
			}
		})
	})
}

func (a *App) renderPanelChargerBody(d dev, v uikit.DevicePhaseView) {
	ch := d.charger()
	ports := d.ports()
	valCol := theme.Ink.Text
	if !v.Live {
		valCol = theme.Ink.TextMuted
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(4)).Children(func() {
		ui.Text(fmtFixed(ch.TotalOutputPowerW, 1)).Style(
			theme.HeroNumberStyle(28),
			s.TextColor(valCol),
		)
		ui.Text("W").Style(
			theme.StMono,
			s.FontSize(13.5),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(theme.Ink.TextSecondary),
		)
		if d.m.RatedW > 0 {
			ui.Text(fmt.Sprintf("/ %.0f W", d.m.RatedW)).Style(
				theme.StMono,
				s.FontSize(12),
				s.TextColor(theme.Ink.TextMuted),
				s.MarginLeft(2),
			)
		}
	})

	segments := make([]uikit.BarSegment, 0, len(ports))
	for _, p := range ports {
		if p.Active && p.PowerW > 0 {
			segments = append(segments, uikit.BarSegment{
				Label: p.Name,
				Value: p.PowerW,
				Color: theme.PortColor(p.Name),
			})
		}
	}
	uikit.ProportionalBar(segments, d.m.RatedW, 5)

	uikit.Sparkline(uikit.SparklineOpts{
		Samples:  d.st.Watts,
		Height:   42,
		Color:    theme.Ink.Accent,
		MaxFloor: 20,
	})

	summary := a.chargerSummary(d)
	if !v.Live {
		summary = v.Word
	}
	ui.Text(summary).Style(
		uikit.StMetaText,
		s.SingleLine(true),
		s.Ellipsis("…"),
	)
}

func (a *App) renderPanelBankBody(d dev, v uikit.DevicePhaseView) {
	pb := d.bank()
	valCol := theme.Ink.Text
	if !v.Live {
		valCol = theme.Ink.TextMuted
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.Baseline), s.Gap(3)).Children(func() {
			ui.Text(fmtFixed(pb.BatteryPercent, 1)).Style(
				theme.HeroNumberStyle(28),
				s.TextColor(valCol),
			)
			ui.Text("%").Style(
				theme.StMono,
				s.FontSize(13.5),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(theme.Ink.TextSecondary),
			)
		})
		if v.Live {
			word, tone, ic := a.bankFlow(pb)
			uikit.StatusBadge(word, tone, ic)
		}
	})

	uikit.BatteryBar(deref(pb.BatteryPercent), pb.Charging, 5)

	nw, full, temp := dashNone, dashNone, dashNone
	if v.Live {
		nw = fmtSignedWatts(flow(pb))
		full = panelTimeToFull(pb)
		temp = fmtInt(hottest(pb), "°C")
	}
	metricCol := theme.Ink.Text
	if !v.Live {
		metricCol = theme.Ink.TextMuted
	}

	// 3-column hairline-separated metric strip directly on the card surface.
	ui.Row().Style(s.Width(s.Fill), s.PaddingTop(4), s.Align(s.Stretch)).Children(func() {
		panelMetricCell(locales.PanelFlow(), nw, metricCol)
		ui.Box().Style(s.Width(1), s.MarginX(10), s.Background(theme.Ink.Divider))
		panelMetricCell(locales.FieldTimeToFull(), full, metricCol)
		ui.Box().Style(s.Width(1), s.MarginX(10), s.Background(theme.Ink.Divider))
		panelMetricCell(locales.FactTemperature(), temp, metricCol)
	})
}

func panelMetricCell(label, value string, valColor s.Color) {
	ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2)).Children(func() {
		ui.Text(label).Style(stPanelMetricLabel)
		ui.Text(value).Style(
			theme.StMono,
			s.FontSize(12.5),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(valColor),
			s.SingleLine(true),
		)
	})
}

func panelTimeToFull(pb *device.PowerBank) string {
	if !pb.Charging || pb.TimeLeftHours == nil || pb.TimeLeftMinutes == nil {
		return dashNone
	}
	if *pb.TimeLeftHours+*pb.TimeLeftMinutes == 0 {
		return dashNone
	}
	return fmtHM(pb.TimeLeftHours, pb.TimeLeftMinutes)
}

func (a *App) renderPanelPortsCard(c *ui.Context, d dev) {
	a.panelCard(d, TabLive, d.shortName()+" · "+locales.OverviewPorts(), func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Text(d.shortName()).Style(stPanelCardTitle)
			ui.Text(locales.OverviewPorts()).Style(stPanelCardSub)
		})

		ui.Dynamic(func() {
			a.LocaleVer.Get()
			v := a.phaseView(c, d)
			ports := d.ports()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
				for i, p := range ports {
					if i > 0 {
						ui.Box().Style(s.Width(1), s.MarginX(8), s.Background(theme.Ink.Divider))
					}
					on := v.Live && p.Active
					dotCol := theme.Ink.BorderStrong
					if on {
						dotCol = theme.PortColor(p.Name)
					}
					val := dashNone
					valCol := theme.Ink.TextMuted
					if on {
						if p.PowerW >= 10 {
							val = fmt.Sprintf("%.0f W", math.Round(p.PowerW))
						} else {
							val = fmt.Sprintf("%.1f W", p.PowerW)
						}
						valCol = theme.Ink.Text
						if p.Direction != nil && *p.Direction == "in" {
							valCol = theme.Ink.Success
						}
					}
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
							ui.Box().Style(
								s.Size(6, 6),
								s.Radius(theme.RadiusFull),
								s.Background(dotCol),
								s.NoShrink(true),
							)
							ui.Text(portShortLabel(p.Name)).Style(
								s.FontSize(11),
								s.FontWeight(theme.WeightMedium),
								s.TextColor(theme.Ink.TextSecondary),
								s.SingleLine(true),
							)
						})
						ui.Text(val).Style(
							theme.StMono,
							s.FontSize(12.5),
							s.FontWeight(theme.WeightMedium),
							s.TextColor(valCol),
							s.SingleLine(true),
						)
					})
				}
			})
		})
	})
}

func (a *App) renderPanelCoverCard(c *ui.Context, d dev) {
	a.panelCard(d, TabCovers, d.shortName()+" · "+locales.FactCover(), func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Text(d.shortName()).Style(stPanelCardTitle)
			ui.Text(locales.FactCover()).Style(stPanelCardSub)
		})

		ui.Dynamic(func() {
			a.LocaleVer.Get()
			d.st.Ver.Get()
			a.Store.CoversVer.Get()
			a.Store.CoverImgVer.Get()
			job := a.visibleCoverJob(c, d.ID())

			shown, hasShown := a.currentCover(d)
			if job != nil && job.Err == nil {
				for _, it := range a.Store.Covers {
					if it.ID == job.ID {
						shown, hasShown = it, true
						break
					}
				}
			}

			var bmp *ui.Bitmap
			if hasShown {
				bmp = a.coverBitmap(shown)
			}

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				renderPanelCoverThumb(bmp)
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					name := dashNone
					if hasShown && shown.Name != "" {
						name = shown.Name
					}
					ui.Text(name).Style(
						s.FontSize(13),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.Text),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					if job != nil && job.Err == nil {
						if job.Total > 0 {
							pct := min(100, max(0, int(math.Round(float64(job.Done)/float64(job.Total)*100))))
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
								ui.Text(locales.CoverSending()).Style(
									s.FontSize(11.5),
									s.TextColor(theme.Ink.TextSecondary),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.Shrink(1),
									s.MinWidth(0),
								)
								ui.Text(fmt.Sprintf("%d%%", pct)).Style(
									theme.StMono,
									s.FontSize(11.5),
									s.FontWeight(theme.WeightMedium),
									s.TextColor(theme.Ink.Accent),
									s.NoShrink(true),
								)
							})
							ui.Box().Style(
								s.Width(s.Fill),
								s.Height(3),
								s.Radius(1.5),
								s.Background(theme.Ink.Track),
								s.Overflow(s.Clip),
							).Children(func() {
								if pct > 0 {
									ui.Box().Style(
										s.Width(s.Percent(float32(pct))),
										s.Height(s.Fill),
										s.Radius(1.5),
										s.Background(theme.Ink.Accent),
										ui.Animate(&uikit.BarWidthTransition),
									)
								}
							})
						} else {
							ui.Text(locales.CoverSwitching()).Style(
								s.FontSize(11.5),
								s.TextColor(theme.Ink.TextSecondary),
								s.SingleLine(true),
							)
						}
					} else if hasShown {
						ui.Text(locales.CoverOnCharger()).Style(
							uikit.StMetaText,
							s.SingleLine(true),
						)
					}
				})
			})
		})
	})
}

func renderPanelCoverThumb(bmp *ui.Bitmap) {
	ui.Box().Style(
		s.Size(48, 48),
		s.Radius(8),
		s.Overflow(s.Clip),
		s.Background(theme.Ink.Surface),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
	).Children(func() {
		if bmp != nil {
			ui.Image(bmp).Fit(ui.Cover).Style(s.Size(48, 48))
		} else {
			ui.Icon(theme.IcCover).Style(s.Size(18, 18), s.TextColor(theme.Ink.TextMuted))
		}
	})
}

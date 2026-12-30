package ui

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/cover"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

func isCurrentCover(d dev, it cover.Item) bool {
	ch := d.charger()
	if ch.ScreensaverID == nil {
		return false
	}
	return (*ch.ScreensaverID & 0xffff) == (it.ID & 0xffff)
}

func (a *App) coverGridCols(c *ui.Context) int {
	avail := min(a.devContentWidth(c), theme.ContentMaxW) - 56
	switch {
	case avail >= 760:
		return 4
	case avail >= 520:
		return 3
	default:
		return 2
	}
}

// renderCoversTab renders the charger's 240x240 screen cover gallery and transfer progress.
func (a *App) renderCoversTab(c *ui.Context, d dev) {
	deviceID := d.ID()
	dropOver := ui.NewSignal(false)

	ssEnabled := func() bool {
		if ch := d.charger(); ch.ScreensaverEnabled != nil {
			return *ch.ScreensaverEnabled
		}
		return true
	}
	ssSig := ui.NewSignal(ssEnabled())
	var ssHoldUntil time.Time
	ui.Watch(func() uint64 { return d.st.Ver.Get() }, func(_, _ uint64) {
		ch := d.charger()
		if ch.ScreensaverEnabled == nil {
			return
		}
		want := *ch.ScreensaverEnabled
		if ssSig.Peek() == want {
			ssHoldUntil = time.Time{}
			return
		}
		if a.nowOf(c).Before(ssHoldUntil) {
			return
		}
		ssSig.Set(want)
	})
	ssDisabled := func() bool {
		d.st.Ver.Get()
		return d.st.Status.Phase != link.PhaseConnected
	}

	container := ui.Box().Style(
		s.Position(s.Relative),
		s.Width(s.Fill),
		s.MinHeight(240),
	)
	container.OnFileDragHover(func(over bool) {
		dropOver.Set(over)
	}).OnFileDrop(func(files []string) {
		dropOver.Set(false)
		if a.Dev == nil {
			return
		}
		for _, path := range files {
			if path != "" {
				a.Dev.AddCover(path)
			}
		}
	})

	container.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			if d.m.ScreensaverToggle {
				ui.Row().Style(
					uikit.StCard,
					s.Width(s.Fill),
					s.Height(50),
					s.PaddingX(theme.PadCard),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Gap(16),
				).Children(func() {
					ui.Text(func() string {
						a.LocaleVer.Get()
						return locales.CoversDisplay()
					}).Style(uikit.StRowTitle, s.SingleLine(true))
					uikit.Toggle(ssSig, "", func(on bool) {
						ssHoldUntil = a.nowOf(c).Add(1500 * time.Millisecond)
						if a.Dev != nil {
							a.Dev.SetScreensaverEnabled(deviceID, on)
						}
					}).Label(func() string {
						a.LocaleVer.Get()
						return locales.CoversDisplay()
					}).Disabled(ssDisabled)
				})
			}

			// Gallery / empty state rebuilds only when the library or locale changes
			// (never on per-second telemetry ticks so open menus and hover states stay intact).
			ui.Dynamic(func() {
				a.Store.CoversVer.Get()
				a.LocaleVer.Get()
				items := a.Store.Covers
				if len(items) == 0 {
					ui.Column().Style(
						s.Width(s.Fill),
						s.Padding(56, 24),
						s.Gap(12),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Box().Style(
							s.Size(44, 44),
							s.Radius(14),
							s.Background(theme.Ink.Surface),
							s.BorderColor(theme.Ink.Border),
							s.BorderWidth(1),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.MarginBottom(2),
						).Children(func() {
							ui.Icon(theme.IcCover).Style(s.Size(20, 20), s.TextColor(theme.Ink.TextSecondary))
						})
						ui.Text(locales.CoversEmpty()).Style(
							theme.DisplayStyleFor(locales.CoversEmpty(), 16),
							s.TextColor(theme.Ink.Text),
							s.TextAlign(s.Center),
						)
						ui.Box().Style(s.MarginTop(4)).Children(func() {
							uikit.Button(locales.CoversAdd(), uikit.BtnPrimary, theme.IcPlus, func() {
								if a.Act != nil && a.Dev != nil {
									a.Act.ChooseImage(a.Dev.AddCover)
								}
							})
						})
					})
					return
				}

				ui.Box().Style(
					s.Width(s.Fill),
					s.Gap(16),
					s.Columns(func() s.TrackList {
						return s.Repeat(a.coverGridCols(c), s.Fr(1))
					}),
				).Children(func() {
					for _, it := range items {
						a.renderCoverTile(c, d, it)
					}
				})
			})
		})

		// Drag-and-drop hint overlay while dragging image files over the covers tab.
		ui.Show(dropOver.Get, func() {
			ui.Column().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Right(0),
				s.Bottom(0),
				s.Left(0),
				s.ZIndex(20),
				s.Radius(theme.RadiusCard),
				s.Background(theme.Ink.AccentSoft),
				s.BorderColor(theme.Ink.Accent),
				s.BorderWidth(2),
				s.BorderStyle(s.Dashed),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Gap(8),
			).Children(func() {
				ui.Icon(theme.IcCover).Style(s.Size(24, 24), s.TextColor(theme.Ink.Accent))
				ui.Text(locales.CoverDropHint()).Style(
					s.FontSize(14),
					s.FontWeight(theme.WeightMedium),
					s.TextColor(theme.Ink.Accent),
					s.SingleLine(true),
				)
			})
		})
	})
}

func (a *App) renderCoverTile(c *ui.Context, d dev, it cover.Item) {
	deviceID := d.ID()
	menuOpen := ui.NewSignal(false)
	hovered := ui.NewSignal(false)

	isActive := func() bool {
		d.st.Ver.Get()
		return isCurrentCover(d, it)
	}

	buildMenu := func(m *ui.Menu) {
		m.Item(locales.CoverSet()).OnClick(func() {
			if a.Dev != nil {
				a.Dev.SelectCover(deviceID, it)
			}
		})
		m.Item(locales.CoverRename()).OnClick(func() {
			a.openRenameCover(it)
		})
		m.Separator()
		m.Item(locales.CoverRemove()).Danger().OnClick(func() {
			a.openRemoveCover(it)
		})
	}

	tile := ui.Column().Group().ContextMenu(buildMenu).OnHover(func(in bool) {
		hovered.Set(in)
	}).Style(
		s.Width(s.Fill),
		s.Radius(theme.RadiusTile),
		// Equal visual net inset (border + padding = 7) across active (2+5) and
		// inactive (1+6) tiles so image & caption baselines stay 0px aligned (U-02).
		s.Padding(func() float32 {
			if isActive() {
				return theme.PadTile - 1
			}
			return theme.PadTile
		}),
		s.Background(func() s.Color {
			if isActive() {
				return theme.Ink.AccentSoft
			}
			return theme.Ink.Card
		}),
		s.BorderColor(func() s.Color {
			if isActive() {
				return theme.Ink.Accent
			}
			if hovered.Get() {
				return theme.Ink.BorderStrong
			}
			return theme.Ink.Border
		}),
		s.BorderWidth(func() float32 {
			if isActive() {
				return 2
			}
			return 1
		}),
	)

	tile.Children(func() {
		// Square 1:1 image frame (concentric RadiusCover = RadiusTile - PadTile = 12).
		ui.Box().Style(
			s.Position(s.Relative),
			s.Width(s.Fill),
			s.AspectRatio(1),
			s.Radius(theme.RadiusCover),
			s.Overflow(s.Clip),
			s.Background(theme.Ink.Surface),
		).Children(func() {
			// Sibling 1: clickable cover image layer.
			ui.ButtonBase().Label(it.Name).OnClick(func() {
				if a.Dev != nil {
					a.Dev.SelectCover(deviceID, it)
				}
			}).Style(
				uikit.StPointer,
				s.Position(s.Absolute),
				s.Top(0),
				s.Right(0),
				s.Bottom(0),
				s.Left(0),
				s.Width(s.Fill),
				s.Height(s.Fill),
			).Children(func() {
				ui.Image(func() ui.ImageSource {
					if bmp := a.coverBitmap(it); bmp != nil {
						return bmp
					}
					return nil
				}).Fit(ui.Cover).Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
				).ContentTransition(ui.ContentTransition{})
			})

			// Sibling 2: top-left current indicator pill when active on charger.
			ui.Show(isActive, func() {
				ui.Row().Style(
					s.Position(s.Absolute),
					s.Top(8),
					s.Left(8),
					s.Height(22),
					s.PaddingX(8),
					s.Gap(4),
					s.Radius(theme.RadiusFull),
					s.Background(theme.Ink.CoverBadgeBg),
					s.Align(s.Center),
				).Children(func() {
					ui.Icon(theme.IcCheck).Style(s.Size(11, 11), s.TextColor(theme.Ink.Accent), s.NoShrink(true))
					ui.Text(locales.CoverCurrent()).Style(
						s.FontSize(11),
						s.FontWeight(theme.WeightSemiBold),
						s.TextColor(theme.Ink.Text),
						s.SingleLine(true),
					)
				})
			})

			// Sibling 3 & 4: hover menu button when idle, or per-device live transfer overlay.
			ui.Dynamic(func() {
				job := a.visibleCoverJob(c, deviceID)
				if job == nil || job.ID != it.ID {
					ui.ButtonBase().
						Label(locales.CoverMoreActions()).
						PopoverMenuButton(buildMenu, ui.PopoverMenuButtonOptions{
							Placement: ui.Placement{Align: s.End, Offset: 4},
							Open:      menuOpen,
						}).
						Style(
							uikit.StPointer,
							s.Position(s.Absolute),
							s.Top(8),
							s.Right(8),
							s.Size(26, 26),
							s.Radius(theme.RadiusFull),
							s.Background(theme.Ink.CoverBadgeBg),
							s.BorderColor(theme.Ink.Border),
							s.BorderWidth(1),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.TextColor(theme.Ink.Text),
							s.Opacity(func() float32 {
								if menuOpen.Get() {
									return 1
								}
								return 0
							}),
							s.GroupHover(s.Opacity(1)),
							s.GroupFocusWithin(s.Opacity(1)),
							s.Hover(s.Background(theme.Ink.Card), s.BorderColor(theme.Ink.BorderStrong)),
						).Children(func() {
						ui.Icon(theme.IcMore).Style(s.Size(14, 14))
					})
					return
				}

				statusText := locales.CoverSwitching()
				if job.Total > 0 {
					statusText = locales.CoverSending()
				}
				ui.Column().Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Right(0),
					s.Bottom(0),
					s.Left(0),
					s.Background(theme.Ink.CoverScrim),
					s.Padding(12),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Gap(8),
				).Children(func() {
					ui.Text(statusText).Style(
						s.FontSize(12),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Dark.Text),
						s.TextAlign(s.Center),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)

					if job.Total > 0 {
						pctFloat := min(max(float64(job.Done)/float64(job.Total)*100, 0), 100)
						pctInt := int(math.Round(pctFloat))
						ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text(fmt.Sprintf("%d%%", pctInt)).Style(
								theme.StMono,
								s.FontSize(15),
								s.FontWeight(theme.WeightSemiBold),
								s.TextColor(theme.Dark.Text),
							)

							ui.Row().Style(
								s.Width(s.Fill),
								s.Height(4),
								s.Radius(2),
								s.Background(theme.Dark.BorderStrong),
								s.Overflow(s.Clip),
							).Children(func() {
								ui.Box().Style(
									s.Height(s.Fill),
									s.Radius(2),
									s.Background(theme.Dark.Accent),
									s.Width(s.Percent(float32(pctFloat))),
								)
							})
						})
					}

					ui.ButtonBase().OnClick(func() {
						if a.Dev != nil {
							a.Dev.CancelCover(deviceID)
						}
					}).Style(
						uikit.StPointer,
						s.Height(26),
						s.PaddingX(12),
						s.Radius(theme.RadiusFull),
						s.Background(theme.Dark.SidePressed),
						s.BorderColor(theme.Dark.BorderStrong),
						s.BorderWidth(1),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.TextColor(theme.Dark.Text),
						s.Hover(s.Background(theme.Dark.SurfaceHover)),
						s.Pressed(s.Background(theme.Dark.SurfacePressed)),
					).Children(func() {
						ui.Text(locales.Cancel()).Style(
							s.FontSize(11.5),
							s.FontWeight(theme.WeightMedium),
							s.SingleLine(true),
						)
					})
				})
			})
		})

		// Footer below image: fixed minimum height so active and inactive tiles
		// stay 0px flush along the bottom edge of every grid row.
		ui.Column().Style(s.Width(s.Fill), s.MinHeight(38), s.Padding(6, 4, 2, 4), s.Gap(2)).Children(func() {
			ui.Text(it.Name).Style(
				s.FontSize(13),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(theme.Ink.Text),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			ui.Show(isActive, func() {
				ui.Text(locales.CoverOnCharger()).Style(
					s.FontSize(11.5),
					s.FontWeight(theme.WeightRegular),
					s.TextColor(theme.Ink.TextMuted),
					s.SingleLine(true),
				)
			})
		})
	})
}

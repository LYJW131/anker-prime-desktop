package ui

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

var (
	settingsLanguageTags = []string{"", "en", "zh-Hans", "ja"}
	settingsThemeModes   = []string{"system", "light", "dark"}
)

var (
	stSettingsSubLabel = s.Of(
		s.FontSize(12),
		s.FontWeight(theme.WeightMedium),
		s.TextColor(theme.Ink.TextSecondary),
		s.LineHeight(1.3),
	)

	stSettingsDeviceLabel = s.Of(
		s.FontSize(12),
		s.FontWeight(theme.WeightMedium),
		s.TextColor(theme.Ink.TextSecondary),
		s.SingleLine(true),
		s.Ellipsis("…"),
	)

	stCatalogChip = s.Of(
		uikit.StPointer,
		s.Height(28),
		s.PaddingX(10),
		s.Gap(5),
		s.Radius(theme.RadiusFull),
		s.Background(theme.Ink.Surface),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.TextColor(theme.Ink.TextSecondary),
		s.Hover(
			s.Background(theme.Ink.SurfaceHover),
			s.BorderColor(theme.Ink.BorderStrong),
			s.TextColor(theme.Ink.Text),
		),
		s.Pressed(s.Background(theme.Ink.SurfacePressed)),
	)

	stMenuBarStrip = s.Of(
		s.Width(s.Fill),
		s.Height(32),
		s.PaddingX(10),
		s.Radius(theme.RadiusControl),
		s.Background(theme.Ink.MenuBarPreview),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Overflow(s.Clip),
	)

	stMenuBarPill = s.Of(
		s.Height(22),
		s.PaddingX(8),
		s.Gap(6),
		s.Radius(theme.RadiusInner),
		s.Background(theme.Ink.SideActive),
		s.Align(s.Center),
		s.Shrink(1),
		s.MinWidth(0),
	)
)

func (a *App) nowOf(c *ui.Context) time.Time {
	if c != nil {
		return c.Now()
	}
	return a.Store.Now()
}

// fieldsList returns the mutable menu bar field list in n, materializing the
// effective defaults first when nil so edits start from what is shown.
func fieldsList(n *settings.Settings) *[]string {
	if n.MenuBar.Fields == nil {
		n.MenuBar.Fields = append([]string{}, EffectiveFields(n)...)
	}
	return &n.MenuBar.Fields
}

// cardsList returns the mutable panel card list in n, materializing the
// effective defaults first when nil so edits start from what is shown.
func cardsList(n *settings.Settings) *[]string {
	if n.Panel.Cards == nil {
		n.Panel.Cards = append([]string{}, EffectiveCards(n)...)
	}
	return &n.Panel.Cards
}

// renderSettingsPage renders the single-column grouped application Settings page.
func (a *App) renderSettingsPage(c *ui.Context) {
	langIdx := func() int {
		if i := slices.Index(settingsLanguageTags, a.Store.Settings.Language); i >= 0 {
			return i
		}
		return 0
	}
	themeIdx := func() int {
		if i := slices.Index(settingsThemeModes, a.Store.Settings.Theme); i >= 0 {
			return i
		}
		return 0
	}

	langSig := ui.NewSignal(langIdx())
	langTagSig := ui.NewSignal(a.Store.Settings.Language)
	themeSig := ui.NewSignal(themeIdx())
	dockSig := ui.NewSignal(a.Store.Settings.ShowDock)
	showIconSig := ui.NewSignal(a.Store.Settings.MenuBar.ShowIcon)

	ui.Watch(func() uint64 { return a.Store.SettingsVer.Get() }, func(_, _ uint64) {
		if idx := langIdx(); langSig.Peek() != idx {
			langSig.Set(idx)
		}
		if tag := a.Store.Settings.Language; langTagSig.Peek() != tag {
			langTagSig.Set(tag)
		}
		if idx := themeIdx(); themeSig.Peek() != idx {
			themeSig.Set(idx)
		}
		if d := a.Store.Settings.ShowDock; dockSig.Peek() != d {
			dockSig.Set(d)
		}
		if si := a.Store.Settings.MenuBar.ShowIcon; showIconSig.Peek() != si {
			showIconSig.Set(si)
		}
	})

	// Account ID editor state (persists across locale switches).
	draftSig := ui.NewSignal(a.Store.UserID)
	showIDSig := ui.NewSignal(false)
	busySig := ui.NewSignal(false)
	showBusySig := ui.NewSignal(false)
	feedbackErrSig := ui.NewSignalFunc[error](nil, nil)
	feedbackGenSig := ui.NewSignal(false)

	var busyCancel func()
	stopBusy := func() {
		if busyCancel != nil {
			busyCancel()
			busyCancel = nil
		}
		busySig.Set(false)
		showBusySig.Set(false)
	}
	startBusy := func() {
		if busyCancel != nil {
			busyCancel()
			busyCancel = nil
		}
		busySig.Set(true)
		showBusySig.Set(false)
		feedbackErrSig.Set(nil)
		feedbackGenSig.Set(false)
		if c != nil {
			busyCancel = c.After(uikit.StatusDelay, func() {
				if busySig.Peek() {
					showBusySig.Set(true)
				}
			})
		}
	}
	ui.OnCleanup(func() {
		if busyCancel != nil {
			busyCancel()
			busyCancel = nil
		}
	})

	ui.Watch(func() uint64 { return a.Store.UserIDVer.Get() }, func(_, _ uint64) {
		if cur := a.Store.UserID; draftSig.Peek() != cur {
			draftSig.Set(cur)
		}
	})

	ui.Watch(func() string { return draftSig.Get() }, func(cur, prev string) {
		if cur != prev && cur != a.Store.UserID {
			if feedbackErrSig.Peek() != nil {
				feedbackErrSig.Set(nil)
			}
			if feedbackGenSig.Peek() {
				feedbackGenSig.Set(false)
			}
		}
	})

	saveFn := func() {
		if busySig.Peek() || a.Dev == nil {
			return
		}
		trimmed := strings.TrimSpace(draftSig.Peek())
		if trimmed == "" || trimmed == a.Store.UserID {
			return
		}
		startBusy()
		a.Dev.SetUserID(trimmed, func(err error) {
			stopBusy()
			if err != nil {
				feedbackErrSig.Set(err)
				return
			}
			feedbackErrSig.Set(nil)
			feedbackGenSig.Set(false)
			a.Store.Note(store.NoticeUserIDSaved, "", nil)
		})
	}

	generateFn := func() {
		if busySig.Peek() || a.Dev == nil {
			return
		}
		startBusy()
		a.Dev.GenerateUserID(func(err error) {
			stopBusy()
			if err != nil {
				feedbackErrSig.Set(err)
				return
			}
			feedbackErrSig.Set(nil)
			feedbackGenSig.Set(true)
		})
	}

	saveDisabled := func() bool {
		if showBusySig.Get() {
			return true
		}
		a.Store.UserIDVer.Get()
		trimmed := strings.TrimSpace(draftSig.Get())
		return trimmed == "" || trimmed == a.Store.UserID
	}

	stacked := func() bool {
		if c == nil {
			return false
		}
		return c.Size().Get().Width < 540
	}

	uikit.ScrollArea(a.scrollState("settings"), theme.Ink.Ground, func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxWidth(theme.ContentMaxW),
				s.Padding(16, 28, 40, 28),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MaxWidth(theme.SettingsMaxW),
					s.Gap(22),
				).Children(func() {
				ui.DynamicOn(a.LocaleVer.Get, func(_ uint64) {
					title := locales.NavSettings()
					ui.Text(title).Style(
						theme.DisplayStyleFor(title, 24),
						s.TextColor(theme.Ink.Text),
					)

					// Section 1: General
					uikit.SettingsSection(locales.SetGeneral(), func() {
						uikit.SettingsRow(locales.SetLanguage(), "", stacked, func() {
							ui.Show(stacked, func() {
								ui.SelectNamed(langTagSig, settingsLanguageTags, func(tag string) string {
									switch tag {
									case "en":
										return "English"
									case "zh-Hans":
										return "简体中文"
									case "ja":
										return "日本語"
									default:
										return locales.SetSystem()
									}
								}).Label(locales.SetLanguage()).OnChange(func() {
									tag := langTagSig.Peek()
									a.apply(func(n *settings.Settings) { n.Language = tag })
								})
							}, func() {
								uikit.Segmented(
									langSig,
									[]string{locales.SetSystem(), "English", "简体中文", "日本語"},
									locales.SetLanguage(),
									func(idx int) {
										if idx >= 0 && idx < len(settingsLanguageTags) {
											tag := settingsLanguageTags[idx]
											a.apply(func(n *settings.Settings) { n.Language = tag })
										}
									},
								)
							})
						})

						uikit.SettingsDivider()

						uikit.SettingsRow(locales.SetTheme(), "", stacked, func() {
							uikit.Segmented(
								themeSig,
								[]string{locales.SetSystem(), locales.SetLight(), locales.SetDark()},
								locales.SetTheme(),
								func(idx int) {
									if idx >= 0 && idx < len(settingsThemeModes) {
										mode := settingsThemeModes[idx]
										a.apply(func(n *settings.Settings) { n.Theme = mode })
									}
								},
							)
						})

						if runtime.GOOS == "darwin" {
							uikit.SettingsDivider()
							uikit.SettingsRow(locales.SetDock(), "", stacked, func() {
								uikit.Toggle(dockSig, "", func(on bool) {
									a.apply(func(n *settings.Settings) { n.ShowDock = on })
								}).Label(locales.SetDock())
							})
						}

						if a.ShowUpdateAction {
							uikit.SettingsDivider()
							uikit.SettingsRow(locales.SetUpdates(), "", stacked, func() {
								uikit.Button(locales.SetCheckUpdates(), uikit.BtnSecondary, theme.IcRefresh, func() {
									if a.Act != nil {
										a.Act.CheckUpdates()
									}
								})
							})
						}
					})

					// Section 2: Session Account ID (U-04 + U-05 + U-08)
					uikit.SettingsSection(locales.SetAccount(), func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(14, theme.PadCard), s.Gap(10)).Children(func() {
							// Top row: concise 1-line helper + quiet status badge.
							ui.Row().Style(
								s.Width(s.Fill),
								s.Align(s.Center),
								s.Justify(s.SpaceBetween),
								s.Gap(12),
							).Children(func() {
								ui.Text(locales.AcctHelp()).Style(
									uikit.StHelpText,
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.Grow(1),
									s.Shrink(1),
									s.MinWidth(0),
								)
								ui.Show(func() bool {
									a.Store.UserIDVer.Get()
									return a.Store.HasUserID
								}, func() {
									uikit.StatusBadge(locales.AcctSaved(), uikit.ToneSuccess, theme.IcCheck)
								}, func() {
									uikit.StatusBadge(locales.AcctNotSet(), uikit.ToneWarning, nil)
								})
							})

							// Main input row: WYSIWYG SecretField + Save + Generate.
							renderActions := func() {
								uikit.ButtonRooms(
									func() string {
										if showBusySig.Get() {
											return locales.AcctSaving()
										}
										return locales.Save()
									},
									[]string{locales.Save(), locales.AcctSaving()},
									uikit.BtnPrimary,
									nil,
									saveFn,
								).Disabled(saveDisabled).Style(s.Height(34))

								uikit.Button(locales.AcctGenerateShort(), uikit.BtnSecondary, nil, generateFn).
									Disabled(showBusySig).
									Style(s.Height(34))
							}

							ui.Show(stacked, func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
									uikit.SecretField(
										draftSig,
										locales.AcctIDPlaceholder(),
										showIDSig,
										locales.AcctShowID(),
										locales.AcctHideID(),
										saveFn,
									).Style(s.Width(s.Fill))
									ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(renderActions)
								})
							}, func() {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
									uikit.SecretField(
										draftSig,
										locales.AcctIDPlaceholder(),
										showIDSig,
										locales.AcctShowID(),
										locales.AcctHideID(),
										saveFn,
									)
									renderActions()
								})
							})

							// Inline error or generated confirmation line.
							ui.Show(func() bool {
								return feedbackErrSig.Get() != nil || feedbackGenSig.Get()
							}, func() {
								ui.Box().Style(
									s.Width(s.Fill),
									uikit.RevealPhases,
									ui.Animate(&uikit.RevealTransition),
								).Children(func() {
									ui.Text(func() string {
										if err := feedbackErrSig.Get(); err != nil {
											return ErrText(err)
										}
										if feedbackGenSig.Get() {
											return locales.AcctGenerated()
										}
										return ""
									}).Style(
										s.FontSize(12),
										s.FontWeight(theme.WeightMedium),
										s.TextColor(func() s.Color {
											if feedbackErrSig.Get() != nil {
												return theme.Ink.Danger
											}
											return theme.Ink.Success
										}),
										s.SingleLine(true),
										s.Ellipsis("…"),
									)
								})
							})
						})
					})

					// Section 3: Menu Bar
					uikit.SettingsSection(locales.SetMenuBar(), func() {
						// Live Menu Bar Preview.
						ui.Box().Style(s.Width(s.Fill), s.Padding(12, theme.PadCard)).Children(func() {
							a.renderMenuBarPreview(c)
						})

						uikit.SettingsDivider()

						// Show Icon toggle.
						uikit.SettingsRow(locales.SetShowIcon(), "", stacked, func() {
							uikit.Toggle(showIconSig, "", func(on bool) {
								a.apply(func(n *settings.Settings) { n.MenuBar.ShowIcon = on })
							}).Label(locales.SetShowIcon())
						})

						uikit.SettingsDivider()

						// Shown Values ordered hairline list.
						ui.Column().Style(s.Width(s.Fill), s.Padding(12, theme.PadCard), s.Gap(8)).Children(func() {
							ui.Text(locales.SetShownValues()).Style(stSettingsSubLabel)
							ui.Dynamic(func() {
								a.Store.SettingsVer.Get()
								shown := EffectiveFields(&a.Store.Settings)
								type rowEntry struct {
									ref     string
									origIdx int
									d       dev
									label   string
								}
								rows := make([]rowEntry, 0, len(shown))
								for i, r := range shown {
									id, fid := splitRef(r)
									d, ok := a.device(id)
									if !ok {
										continue
									}
									f, ok := fieldOf(d.m, fid)
									if !ok {
										continue
									}
									rows = append(rows, rowEntry{ref: r, origIdx: i, d: d, label: f.Label})
								}
								if len(rows) == 0 {
									ui.Text(locales.SetIconOnly()).Style(uikit.StMetaText, s.PaddingY(4))
									return
								}
								ui.Column().Style(s.Width(s.Fill)).Children(func() {
									for pos, entry := range rows {
										if pos > 0 {
											uikit.Hairline()
										}
										r := entry.ref
										d := entry.d
										a.renderOrderRow(
											pos,
											entry.origIdx,
											len(shown),
											entry.label,
											d.shortName(),
											func() string {
												d.st.Ver.Get()
												a.Store.TickVer.Get()
												return sampleText(a.Store, r, a.nowOf(c))
											},
											fieldsList,
										)
									}
								})
							})
						})

						// Add field catalog grouped by device.
						ui.Dynamic(func() {
							a.Store.SettingsVer.Get()
							shown := EffectiveFields(&a.Store.Settings)
							devs := a.devices()
							a.renderSettingsCatalog(devs, func(d dev) []Field {
								var rest []Field
								for _, f := range FieldsOf(d.m) {
									if !slices.Contains(shown, ref(d.ID(), f.ID)) {
										rest = append(rest, f)
									}
								}
								return rest
							}, fieldsList)
						})
					})

					// Section 4: Menu Bar Panel
					uikit.SettingsSection(locales.SetPanel(), func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(12, theme.PadCard), s.Gap(8)).Children(func() {
							ui.Text(locales.SetShownCards()).Style(stSettingsSubLabel)
							ui.Dynamic(func() {
								a.Store.SettingsVer.Get()
								cards := EffectiveCards(&a.Store.Settings)
								type cardEntry struct {
									origIdx int
									d       dev
									label   string
								}
								rows := make([]cardEntry, 0, len(cards))
								for i, r := range cards {
									id, cid := splitRef(r)
									d, ok := a.device(id)
									if !ok {
										continue
									}
									cd, ok := cardOf(d.m, cid)
									if !ok {
										continue
									}
									rows = append(rows, cardEntry{origIdx: i, d: d, label: cd.Label})
								}
								if len(rows) == 0 {
									ui.Text(locales.SetOpenOnly()).Style(uikit.StMetaText, s.PaddingY(4))
									return
								}
								ui.Column().Style(s.Width(s.Fill)).Children(func() {
									for pos, entry := range rows {
										if pos > 0 {
											uikit.Hairline()
										}
										a.renderOrderRow(
											pos,
											entry.origIdx,
											len(cards),
											entry.label,
											entry.d.shortName(),
											nil,
											cardsList,
										)
									}
								})
							})
						})

						// Add panel card catalog grouped by device.
						ui.Dynamic(func() {
							a.Store.SettingsVer.Get()
							cards := EffectiveCards(&a.Store.Settings)
							devs := a.devices()
							a.renderSettingsCatalog(devs, func(d dev) []Field {
								var rest []Field
								for _, cd := range CardsOf(d.m) {
									if !slices.Contains(cards, ref(d.ID(), cd.ID)) {
										rest = append(rest, Field(cd))
									}
								}
								return rest
							}, cardsList)
						})
					})
				})
				})
			})
		})
	})
}

// renderMenuBarPreview renders a live compact menu bar strip showing the icon
// glyph and formatted tabular telemetry title as it appears in the system bar.
func (a *App) renderMenuBarPreview(c *ui.Context) {
	ui.Row().Style(stMenuBarStrip).Children(func() {
		ui.Dynamic(func() {
			a.Store.SettingsVer.Get()
			a.Store.TickVer.Get()
			for _, d := range a.devices() {
				if d.st != nil {
					d.st.Ver.Get()
				}
			}
			now := a.nowOf(c)
			mb := a.Store.Settings.MenuBar
			fields := EffectiveFields(&a.Store.Settings)
			title := TrayTitle(a.Store, fields, now)
			level := TrayLevel(a.Store, now)

			ui.Row().Style(stMenuBarPill).Children(func() {
				if mb.ShowIcon || title == "" {
					renderTrayGlyph(level)
				}
				if title != "" {
					ui.Text(title).Style(
						theme.StMono,
						s.FontSize(12),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.Text),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Shrink(1),
						s.MinWidth(0),
					)
				}
			})
		})
	})
}

func renderTrayGlyph(level float64) {
	ui.Box().Style(s.Size(20, 11), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		fg := p.Theme().Resolve(theme.Ink.Text)
		body := ui.Rect{X: r.X, Y: r.Y + 0.5, W: 17, H: 10}
		p.Border(body, fg.Alpha(0.85), 1.2, 2.5)
		nub := ui.Rect{X: r.X + 18, Y: r.Y + 3.5, W: 1.8, H: 4}
		p.Fill(nub, fg.Alpha(0.85), 0.9)
		if level > 0 {
			fillW := float32(min(max(level, 0), 1)) * 12.6
			if fillW > 0.5 {
				p.Fill(ui.Rect{X: r.X + 2.2, Y: r.Y + 2.7, W: fillW, H: 5.6}, fg.Alpha(0.88), 1.2)
			}
		}
	})
}

// renderOrderRow renders one item in a hairline-separated ordered list with
// index, label, device short name, optional live sample, and reorder controls.
func (a *App) renderOrderRow(
	pos, origIdx, total int,
	label, deviceName string,
	sampleFn func() string,
	listFn func(*settings.Settings) *[]string,
) {
	move := func(to int) {
		a.apply(func(n *settings.Settings) {
			l := *listFn(n)
			if origIdx >= 0 && origIdx < len(l) && to >= 0 && to < len(l) {
				l[origIdx], l[to] = l[to], l[origIdx]
			}
		})
	}
	remove := func() {
		a.apply(func(n *settings.Settings) {
			l := listFn(n)
			if origIdx >= 0 && origIdx < len(*l) {
				*l = slices.Delete(*l, origIdx, origIdx+1)
			}
		})
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(38),
		s.Align(s.Center),
		s.Gap(8),
	).Children(func() {
		ui.Text(fmt.Sprint(pos+1)).Style(
			theme.StMono,
			s.FontSize(11.5),
			s.TextColor(theme.Ink.TextMuted),
			s.Width(18),
			s.NoShrink(true),
		)
		ui.Row().Style(s.Align(s.Baseline), s.Gap(8), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.Clip)).Children(func() {
			ui.Text(label).Style(
				s.FontSize(13),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(theme.Ink.Text),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Shrink(1),
				s.MinWidth(0),
			)
			ui.Text(deviceName).Style(
				s.FontSize(12),
				s.TextColor(theme.Ink.TextMuted),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.Shrink(1),
				s.MinWidth(0),
			)
		})
		if sampleFn != nil {
			ui.Text(sampleFn).Style(
				uikit.StMonoMuted,
				s.SingleLine(true),
				s.NoShrink(true),
				s.MarginRight(4),
			)
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
			uikit.IconButton(theme.IcUp, locales.MoveUp(), func() { move(origIdx - 1) }).Disabled(origIdx == 0)
			uikit.IconButton(theme.IcDown, locales.MoveDown(), func() { move(origIdx + 1) }).Disabled(origIdx >= total-1)
			uikit.IconButton(theme.IcCross, locales.Remove(), remove)
		})
	})
}

// renderSettingsCatalog renders grouped addable pill chips per added device,
// omitting the divider and block completely once every option is active.
func (a *App) renderSettingsCatalog(
	devs []dev,
	restFn func(dev) []Field,
	listFn func(*settings.Settings) *[]string,
) {
	type devGroup struct {
		d      dev
		fields []Field
	}
	var groups []devGroup
	for _, d := range devs {
		if fs := restFn(d); len(fs) > 0 {
			groups = append(groups, devGroup{d: d, fields: fs})
		}
	}
	if len(groups) == 0 {
		return
	}

	uikit.SettingsDivider()
	ui.Column().Style(s.Width(s.Fill), s.Padding(12, theme.PadCard), s.Gap(10)).Children(func() {
		ui.Text(locales.AddAdd()).Style(stSettingsSubLabel)
		for _, g := range groups {
			d := g.d
			ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Icon(uikit.FamilyIcon(d.m.Family)).Style(
						s.Size(13, 13),
						s.TextColor(theme.Ink.TextMuted),
						s.NoShrink(true),
					)
					ui.Text(d.shortName()).Style(stSettingsDeviceLabel)
				})
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
					for _, f := range g.fields {
						r := ref(d.ID(), f.ID)
						lbl := f.Label
						a11y := locales.SetAddItem(d.shortName() + " · " + lbl)
						ui.ButtonBase().
							Label(a11y).
							OnClick(func() {
								a.apply(func(n *settings.Settings) {
									l := listFn(n)
									*l = append(*l, r)
								})
							}).
							Style(stCatalogChip).
							Children(func() {
								ui.Icon(theme.IcPlus).Style(s.Size(11, 11), s.NoShrink(true))
								ui.Text(lbl).Style(
									s.FontSize(12),
									s.FontWeight(theme.WeightMedium),
									s.SingleLine(true),
								)
							})
					}
				})
			})
		}
	})
}

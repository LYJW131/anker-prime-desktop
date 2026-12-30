package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// devContentWidth returns the reactive available width for the main page area
// in DIPs, subtracting the visible desktop sidebar when present.
func (a *App) devContentWidth(c *ui.Context) float32 {
	if c == nil {
		return theme.ContentMaxW
	}
	w := c.Size().Get().Width
	narrow := a.WinNarrowSig.Get()
	hidden := a.SidebarHiddenSig.Get()
	if !narrow && !hidden {
		w -= theme.SidebarWidth
	}
	return w
}

func devTabToIndex(t Tab, hasCovers bool) int {
	if hasCovers {
		switch t {
		case TabCovers:
			return 1
		case TabSettings:
			return 2
		default:
			return 0
		}
	}
	if t == TabSettings {
		return 1
	}
	return 0
}

func devIndexToTab(idx int, hasCovers bool) Tab {
	if hasCovers {
		switch idx {
		case 1:
			return TabCovers
		case 2:
			return TabSettings
		default:
			return TabLive
		}
	}
	if idx == 1 {
		return TabSettings
	}
	return TabLive
}

// renderDevicePage renders a device's header, sliding tab switcher, and active tab.
func (a *App) renderDevicePage(c *ui.Context, deviceID string) {
	ui.Show(func() bool {
		a.Store.SettingsVer.Get()
		_, ok := a.device(deviceID)
		return ok
	}, func() {
		d0, ok := a.device(deviceID)
		if !ok {
			return
		}
		hasCovers := d0.m.Covers
		tabSig := a.tabSignal(deviceID)
		segIdx := ui.NewSignal(devTabToIndex(tabSig.Peek(), hasCovers))
		lastIdx := segIdx.Peek()
		slideDir := float32(1)

		ui.Watch(func() int {
			return devTabToIndex(tabSig.Get(), hasCovers)
		}, func(want, _ int) {
			if want > lastIdx {
				slideDir = 1
			} else if want < lastIdx {
				slideDir = -1
			}
			lastIdx = want
			if segIdx.Peek() != want {
				segIdx.Set(want)
			}
		})

		uikit.ScrollArea(a.scrollState("dev-"+deviceID), theme.Ink.Ground, func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MaxWidth(theme.ContentMaxW),
					s.Padding(16, 28, 36, 28),
					s.Gap(20),
				).Children(func() {
					// Device header row: title + status badge on left, action + sliding tab switcher on right.
					ui.Row().Style(
						s.Width(s.Fill),
						s.Wrap(true),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Gap(12),
					).Children(func() {
						// Left: device name + compact status pill.
						ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Shrink(1)).Children(func() {
							ui.Dynamic(func() {
								a.Store.SettingsVer.Get()
								a.LocaleVer.Get()
								cur, ok := a.device(deviceID)
								if !ok {
									return
								}
								name := cur.name()
								ui.Text(name).Style(
									theme.DisplayStyleFor(name, 24),
									s.TextColor(theme.Ink.Text),
									s.SingleLine(true),
									s.Ellipsis("…"),
								)
							})
							ui.Dynamic(func() {
								a.Store.SettingsVer.Get()
								a.LocaleVer.Get()
								cur, ok := a.device(deviceID)
								if !ok {
									return
								}
								v := a.phaseView(c, cur)
								// When Live tab shows the dead-state canvas, avoid duplicating
								// the exact same phase word in the page header pill (U-08).
								if tabSig.Get() == TabLive && v.Dead {
									return
								}
								uikit.StatusBadge(v.Word, v.Tone, v.Icon)
							})
						})

						// Right: contextual "+ Add Image" button (Covers tab only, smooth reveal) + smooth Segmented tab switcher.
						ui.Row().Style(s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
							if hasCovers {
								ui.Show(func() bool { return tabSig.Get() == TabCovers }, func() {
									ui.Box().Style(
										uikit.ActionFadePhases,
										ui.Animate(&uikit.ActionFadeTransition),
									).Children(func() {
										ui.Dynamic(func() {
											a.LocaleVer.Get()
											uikit.Button(locales.CoversAdd(), uikit.BtnPrimary, theme.IcPlus, func() {
												if a.Act != nil && a.Dev != nil {
													a.Act.ChooseImage(a.Dev.AddCover)
												}
											})
										})
									})
								})
							}

							ui.DynamicOn(a.LocaleVer.Get, func(uint64) {
								var labels []string
								if hasCovers {
									labels = []string{locales.TabLive(), locales.TabCovers(), locales.TabSettings()}
								} else {
									labels = []string{locales.TabLive(), locales.TabSettings()}
								}
								uikit.Segmented(segIdx, labels, locales.NavDevices(), func(idx int) {
									if idx > lastIdx {
										slideDir = 1
									} else if idx < lastIdx {
										slideDir = -1
									}
									lastIdx = idx
									tabSig.Set(devIndexToTab(idx, hasCovers))
								})
							})
						})
					})

					// Active tab content with directional sequential horizontal slide (U-03:
					// AfterExits guarantees zero double-sharp ghosting across tabs).
					ui.Dynamic(func() {
						tab := tabSig.Get()
						a.LocaleVer.Get()
						cur, ok := a.device(deviceID)
						if !ok {
							return
						}
						dir := slideDir
						ui.Box().Style(
							s.Width(s.Fill),
							uikit.TabSlidePhases(dir),
							ui.Animate(&uikit.TabSlideTransition),
						).Children(func() {
							switch {
							case tab == TabCovers && cur.m.Covers:
								a.renderCoversTab(c, cur)
							case tab == TabSettings:
								a.renderDeviceSettings(c, cur)
							case cur.m.Family == model.FamilyPowerBank:
								a.renderPowerBankLive(c, cur)
							default:
								a.renderChargerLive(c, cur)
							}
						})
					})
				})
			})
		})
	})
}

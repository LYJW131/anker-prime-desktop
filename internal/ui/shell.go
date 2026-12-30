package ui

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// sidebarShown tracks whether the sidebar (desktop persistent or narrow drawer)
// is currently visible, subscribing callers to layout and toggle signals.
func (a *App) sidebarShown() bool {
	if a.WinNarrowSig.Get() {
		return a.NarrowDrawerSig.Get()
	}
	return !a.SidebarHiddenSig.Get()
}

// contentWidth returns the available width of the main content pane in DIPs.
func (a *App) contentWidth(c *ui.Context) float32 {
	if c == nil {
		return 1044
	}
	w := c.Size().Get().Width
	if w <= 0 {
		return 1044
	}
	if !a.WinNarrowSig.Get() && !a.SidebarHiddenSig.Get() {
		w -= theme.SidebarWidth
	}
	return w
}

// mountWindowShell mounts the main desktop window layout: responsive sidebar,
// narrow overlay drawer, top drag band, animated page host, keyboard shortcuts,
// floating sidebar toggle, and toast overlay.
func (a *App) mountWindowShell(c *ui.Context) {
	// Track window width to switch cleanly between desktop persistent sidebar
	// and narrow overlay drawer without squeezing page content (U-13).
	ui.Watch(func() bool {
		if c == nil {
			return false
		}
		w := c.Size().Get().Width
		return w > 0 && w < theme.SidebarFits
	}, func(narrow, _ bool) {
		a.WinNarrowSig.Set(narrow)
		if !narrow {
			a.NarrowDrawerSig.Set(false)
		}
	})

	a.installShortcuts()

	ui.ZStack().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Align(s.Stretch),
		s.Justify(s.Stretch),
		s.Background(func() s.Color {
			if a.OpaqueSig.Get() {
				return theme.Ink.Ground
			}
			return s.Transparent
		}),
	).Children(func() {
		// Base row: persistent desktop sidebar (when wide & shown) + content pane.
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(func() bool {
				return !a.WinNarrowSig.Get() && !a.SidebarHiddenSig.Get()
			}, func() {
				ui.Box().Style(
					s.Width(theme.SidebarWidth),
					s.Height(s.Fill),
					s.NoShrink(true),
					s.Background(func() s.Color {
						if a.OpaqueSig.Get() {
							return theme.Ink.Sidebar
						}
						return s.Transparent
					}),
					s.BorderColor(theme.Ink.Divider),
					s.BorderWidth(0, 1, 0, 0),
					uikit.RevealPhases,
					ui.Animate(&uikit.RevealTransition),
				).Children(func() {
					a.mountSidebar(c)
				})
			})

			// Content pane: top drag band + smooth cross-fading page host.
			ui.Column().Style(
				s.Grow(1),
				s.Shrink(1),
				s.Height(s.Fill),
				s.Background(theme.Ink.Ground),
				s.Overflow(s.Clip),
			).Children(func() {
				ui.Box().DragWindow().Style(
					s.Width(s.Fill),
					s.Height(42),
					s.NoShrink(true),
				)
				ui.ZStack().Style(
					s.Grow(1),
					s.Shrink(1),
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Align(s.Stretch),
					s.Justify(s.Stretch),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.DynamicOn(a.PageSig.Get, func(p Page) {
						ui.Box().Style(
							s.Position(s.Absolute),
							s.Top(0),
							s.Right(0),
							s.Bottom(0),
							s.Left(0),
							s.Width(s.Fill),
							s.Height(s.Fill),
							uikit.PageFadePhases,
							ui.Animate(&uikit.PageFadeTransition),
						).Children(func() {
							switch p.Kind {
							case PageDevice:
								a.renderDevicePage(c, p.Device)
							case PageAddDevice:
								a.renderAddDevicePage(c)
							case PageSettings:
								a.renderSettingsPage(c)
							default:
								a.renderOverviewPage(c)
							}
						})
					})
				})
			})
		})

		// Narrow overlay drawer: scrim + left-edge sliding sidebar (U-13).
		ui.Show(func() bool {
			return a.WinNarrowSig.Get() && a.NarrowDrawerSig.Get()
		}, func() {
			ui.ButtonBase().
				Label(func() string {
					a.LocaleVer.Get()
					return locales.SidebarHide()
				}).
				FocusRing(false).
				OnClick(func() { a.NarrowDrawerSig.Set(false) }).
				Style(
					uikit.StPointer,
					s.Position(s.Absolute),
					s.Top(0),
					s.Right(0),
					s.Bottom(0),
					s.Left(0),
					s.ZIndex(20),
					s.Background(theme.Ink.Scrim),
					uikit.PageFadePhases,
					ui.Animate(&uikit.PageFadeTransition),
				)

			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Bottom(0),
				s.Left(0),
				s.Width(theme.SidebarWidth),
				s.ZIndex(25),
				s.Background(theme.Ink.Sidebar),
				s.BorderColor(theme.Ink.Divider),
				s.BorderWidth(0, 1, 0, 0),
				uikit.DrawerPhases,
				ui.Animate(&uikit.DrawerTransition),
			).Children(func() {
				a.mountSidebar(c)
			})
		})

		// Floating sidebar toggle button aligned with macOS traffic lights or
		// Linux/Windows sidebar padding.
		uikit.IconButton(theme.IcSidebar, "", a.ToggleSidebar).
			Label(func() string {
				a.LocaleVer.Get()
				if a.sidebarShown() {
					return locales.SidebarHide()
				}
				return locales.SidebarShow()
			}).
			Style(
				s.Position(s.Absolute),
				s.ZIndex(30),
				s.Left(func() s.Length {
					var bar ui.TitleBar
					if c != nil {
						bar = c.TitleBar().Get()
					}
					return s.Px(uikit.ToggleLeft(bar))
				}),
				s.Top(func() s.Length {
					top := float32(7)
					if c != nil {
						if h := c.TitleBar().Get().Height; h > uikit.ToggleSize {
							top = (h - uikit.ToggleSize) / 2
						}
					}
					return s.Px(top)
				}),
			)

		a.mountToast(c)
	})
}

func (a *App) installShortcuts() {
	ui.Shortcut(ui.Cmd, ui.Key1, func() {
		a.Go(Page{Kind: PageOverview})
	})

	deviceKeys := []ui.Key{
		ui.Key2, ui.Key3, ui.Key4, ui.Key5,
		ui.Key6, ui.Key7, ui.Key8, ui.Key9,
	}
	for i, key := range deviceKeys {
		idx := i
		ui.Shortcut(ui.Cmd, key, func() {
			devs := a.devices()
			if idx < len(devs) {
				d := devs[idx]
				a.GoDevice(d.ID(), a.tabSignal(d.ID()).Peek())
			}
		})
	}

	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		a.Go(Page{Kind: PageAddDevice})
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		a.Go(Page{Kind: PageSettings})
	})

	if runtime.GOOS == "darwin" {
		ui.Shortcut(ui.Ctrl|ui.Super, ui.KeyS, a.ToggleSidebar)
	} else {
		ui.Shortcut(ui.Ctrl, ui.KeyB, a.ToggleSidebar)
	}
}

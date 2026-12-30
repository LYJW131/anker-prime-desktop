// Package app runs Anker Prime: it loads the settings, owns the store, the
// main window, the menu bar item and its panel, starts the backend, and
// does what the views ask of it.
package app

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	appui "github.com/LYJW131/anker-prime-desktop/internal/ui"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// Backend drives the devices; see ui.Backend for its contract. The demo
// (package demo) is one; the BLE backend is the other.
type Backend = appui.Backend

type closer interface {
	Close()
}

// Options are the command line's choices.
type Options struct {
	// Backend drives the devices. Required.
	Backend Backend
	// DataDir replaces the user data directory, to keep a test run apart.
	DataDir string
	// Theme forces "light" or "dark".
	Theme string
	// Shots captures every screen into this directory as PNGs, then quits.
	// It keeps the settings in memory.
	Shots string
	// Headless renders -shots offscreen via ui.NewTester without opening OS windows.
	Headless bool
	// Lang is the language the run shows, set for one run through
	// MYGO_LOCALE; the shots of another language than the usual capture
	// the main pages only.
	Lang string
	// Live keeps the real backend while capturing screens: the shots
	// wait until every added device streams.
	Live bool
}

// App is the running app. Its fields belong to the UI thread.
type App struct {
	opts  Options
	log   *slog.Logger
	dir   string
	store *store.Store
	view  *appui.App
	be    Backend

	win *mygo.Window
	// panel is the tray item's open panel, or nil.
	panel *mygo.Window
	// panelH is the height the panel last fitted its content to, which
	// the next one opens at.
	panelH int
	tray   *trayItem

	quitting    bool
	stopTick    context.CancelFunc
	dock        mygo.ActivationPolicy
	menuSet     bool
	menuSidebar bool
	appearance  mygo.ThemeSource
}

// viewState is what the window remembers that is not a setting.
type viewState struct {
	HideSidebar bool `json:"hide_sidebar"`
}

const viewStateFile = "view.json"

// Run runs the app until it quits.
func Run(opts Options) error {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if opts.Shots != "" && opts.Headless {
		return runHeadlessShots(opts, log)
	}
	a := &App{opts: opts, be: opts.Backend, log: log}
	mygo.App.SetName("Anker Prime Desktop")
	if opts.DataDir != "" {
		mygo.App.SetPath(mygo.PathUserData, filepath.Join(opts.DataDir, "data"))
		mygo.App.SetPath(mygo.PathCache, filepath.Join(opts.DataDir, "cache"))
		mygo.App.SetPath(mygo.PathLogs, filepath.Join(opts.DataDir, "logs"))
	}
	if opts.Shots == "" && !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	// A menu bar app: no Dock icon until the window shows or the settings
	// ask for one (syncDock).
	a.dock = mygo.ActivationPolicyAccessory
	mygo.App.SetActivationPolicy(a.dock)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(visible bool) {
		if !visible && a.win != nil {
			a.showWindow()
		}
	})
	mygo.App.OnSecondInstance(func([]string, string) { mygo.RunOnMain(a.ShowWindow) })
	if opts.Shots == "" {
		// Sparkle-style native update UI: checks 10s after launch and daily.
		mygo.Use(updater.Plugin)
	}
	mygo.App.WhenReady(a.ready)
	return mygo.App.Run()
}

func (a *App) ready() {
	if err := appui.RegisterFonts(); err != nil {
		a.log.Warn("embedded fonts unreadable", "error", err)
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		a.log.Warn("no user data directory", "error", err)
	}
	a.dir = dir
	a.store = store.New(a.post)
	var vs viewState
	if a.opts.Shots == "" || a.opts.Live {
		s, err := settings.Load(a.dir)
		if err != nil {
			a.log.Warn("settings unreadable; starting from the defaults", "error", err)
		}
		a.store.SetSettings(s)
		a.followLanguage(s.Language)
		if data, err := os.ReadFile(filepath.Join(a.dir, viewStateFile)); err == nil {
			_ = json.Unmarshal(data, &vs)
		}
	}
	a.view = appui.NewApp(appui.Config{
		Store:            a.store,
		Dev:              a.be,
		Act:              a,
		Theme:            a.opts.Theme,
		SidebarHidden:    vs.HideSidebar,
		ScrollbarsAlways: scrollbarsAlways(),
		Opaque:           a.opaque(),
		ShowUpdateAction: a.opts.Shots == "",
	})
	a.syncAppearance()

	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:           locales.AppName(),
		Width:           1120,
		Height:          740,
		MinWidth:        820,
		MinHeight:       560,
		StateKey:        "main",
		Hidden:          true,
		TitleBarStyle:   mygo.TitleBarHidden,
		Vibrancy:        mygo.VibrancySidebar,
		BackgroundColor: "light-dark(#f5f6f8, #0d0e13)",
		Content:         ui.View(a.view.View),
	})
	a.win.OnClose(func(e *mygo.CloseEvent) {
		// Closing the window keeps the app in the menu bar; Quit ends it.
		if !a.quitting {
			e.PreventDefault()
			a.win.Hide()
		}
	})
	mygo.App.OnLocaleChanged(func(string) {
		a.win.SetTitle(locales.AppName())
		a.menuSet = false
		a.syncMenu()
		a.syncTray()
		a.view.NotifyLocale()
	})
	a.win.OnShow(a.syncDock)
	a.win.OnHide(a.syncDock)
	mygo.Theme.OnUpdated(func() {
		opaque := a.opaque()
		a.post(func() { a.view.SetOpaque(opaque) })
	})
	tickCtx, cancelTick := context.WithCancel(context.Background())
	a.stopTick = cancelTick
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.stopTick != nil {
			a.stopTick()
		}
		if c, ok := a.be.(closer); ok {
			c.Close()
		}
		if a.tray != nil {
			a.tray.destroy()
		}
	})
	a.syncMenu()
	a.tray = newTray(a)
	a.be.Start(a.store)
	a.syncTray()

	// Stoppable 1-second tick for menu bar title & relative staleness/toasts.
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-tickCtx.Done():
				return
			case <-t.C:
				mygo.RunOnMain(func() {
					if a.quitting {
						return
					}
					a.store.NotifyTick()
					a.syncTray()
				})
			}
		}
	}()

	a.showWindow()
	if a.opts.Shots != "" {
		go a.captureScreens(a.opts.Shots)
	}
}

// post runs fn on the UI thread, then refreshes the menu bar item.
func (a *App) post(fn func()) {
	mygo.RunOnMain(func() {
		if a.quitting {
			return
		}
		fn()
		a.syncTray()
	})
}

// opaque reports whether the sidebar draws its own ground over the
// window's material: the desktop asks for opaque surfaces, or the run
// captures screens, which CapturePage renders without the material.
func (a *App) opaque() bool {
	return a.opts.Shots != "" || mygo.Theme.Preferences().ReduceTransparency
}

// syncAppearance keeps the native window appearance (material & window chrome)
// synchronized with the chosen theme synchronously on the UI thread.
func (a *App) syncAppearance() {
	if a.view == nil {
		return
	}
	if src := appearanceOf(a.view); src != a.appearance {
		a.appearance = src
		mygo.Theme.SetSource(src)
	}
}

// appearanceOf is the appearance v shows: the override or settings choice,
// else the system's.
func appearanceOf(v *appui.App) mygo.ThemeSource {
	theme := v.ThemeOverride()
	if theme == "" {
		theme = v.Store.Settings.Theme
	}
	switch theme {
	case "light":
		return mygo.ThemeLight
	case "dark":
		return mygo.ThemeDark
	}
	return mygo.ThemeSystem
}

// syncDock gives the app a Dock icon and its menu bar while the window
// shows or the settings ask for one, and none otherwise.
func (a *App) syncDock() {
	want := mygo.ActivationPolicyAccessory
	if a.store.Settings.ShowDock || (a.win != nil && a.win.IsVisible()) {
		want = mygo.ActivationPolicyRegular
	}
	if want != a.dock {
		a.dock = want
		mygo.App.SetActivationPolicy(want)
		a.menuSet = false
		a.syncMenu()
	}
}

// togglePanel opens the tray item's panel below it, or closes it.
func (a *App) togglePanel() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	if a.tray == nil || a.tray.t == nil {
		a.showWindow()
		return
	}
	h := a.panelH
	if h == 0 {
		h = 480
	}
	a.panel = mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:      a.tray.t,
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     appui.PanelWidth,
		Height:    h,
		Focusable: true,
		Shadow:    true,
		Popover:   runtime.GOOS == "darwin",
		Content:   ui.View(a.view.Panel),
	})
	a.panel.OnClosed(func() {
		a.panel = nil
		a.view.PanelClosed()
	})
}

func (a *App) showWindow() {
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()
	a.syncDock()
}

// saveViewState keeps what the window remembers.
func (a *App) saveViewState() {
	if a.opts.Shots != "" {
		return
	}
	data, _ := json.Marshal(viewState{HideSidebar: a.view.SidebarHidden()})
	if err := settings.WriteAtomic(filepath.Join(a.dir, viewStateFile), data); err != nil {
		a.log.Warn("view state not saved", "error", err)
	}
}

// followLanguage shows the language the settings choose, "" following
// the system's.
func (a *App) followLanguage(tag string) {
	if a.opts.Shots != "" || os.Getenv("MYGO_LOCALE") != "" {
		return
	}
	mygo.App.SetLocale(tag)
}

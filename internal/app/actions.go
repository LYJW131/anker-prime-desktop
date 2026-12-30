package app

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	appui "github.com/LYJW131/anker-prime-desktop/internal/ui"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// The methods below implement ui.Shell.

// ApplySettings saves the settings, puts them in the store, and updates the
// backend, menu bar item, appearance, and Dock policy.
func (a *App) ApplySettings(s settings.Settings) {
	langChanged := s.Language != a.store.Settings.Language
	if a.opts.Shots == "" {
		if err := settings.Save(a.dir, s); err != nil {
			a.log.Error("settings not saved", "error", err)
			a.store.Note(store.NoticeSettingsNotSaved, "", err)
		}
	}
	a.store.SetSettings(s)
	a.be.SaveSettings(s)
	if langChanged {
		a.followLanguage(s.Language)
	}
	a.syncAppearance()
	a.syncTray()
	a.syncDock()
}

// SetSidebarHidden persists the sidebar toggle state and updates the macOS menu label.
func (a *App) SetSidebarHidden(bool) {
	a.saveViewState()
	a.syncMenu()
}

// ShowWindow brings the main window forward and closes the tray panel.
func (a *App) ShowWindow() {
	if a.panel != nil {
		a.panel.Close()
	}
	a.showWindow()
}

// FitPanel sizes the tray panel to the height its content laid out.
func (a *App) FitPanel(height float32) {
	if a.panel == nil {
		return
	}
	h := int(math.Ceil(float64(height)))
	if h < 120 {
		h = 120
	}
	if h != a.panelH {
		a.panelH = h
		a.panel.SetContentSize(appui.PanelWidth, a.panelH)
	}
}

// ChooseImage shows the system's file chooser for a picture off the UI thread.
func (a *App) ChooseImage(done func(string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:  a.win,
			Title:   locales.ChooseCoverTitle(),
			Filters: []mygo.FileFilter{{Name: locales.ChooseCoverFilter(), Extensions: []string{"jpg", "jpeg", "png", "gif", "webp"}}},
		})
		if err != nil {
			a.log.Warn("file chooser", "error", err)
			return
		}
		if len(paths) > 0 {
			a.post(func() { done(paths[0]) })
		}
	}()
}

// CheckUpdates triggers the native updater check UI.
func (a *App) CheckUpdates() {
	if a.opts.Shots != "" {
		return
	}
	updater.CheckForUpdates()
}

// Quit ends the app.
func (a *App) Quit() {
	a.quitting = true
	mygo.App.Quit()
}

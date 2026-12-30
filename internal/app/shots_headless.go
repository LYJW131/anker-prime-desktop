package app

import (
	"fmt"
	"image/png"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/demo"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	appui "github.com/LYJW131/anker-prime-desktop/internal/ui"
)

type headlessShell struct {
	store *store.Store
	be    Backend
	fitH  float32
}

func (h *headlessShell) ApplySettings(s settings.Settings) {
	h.store.SetSettings(s)
	h.be.SaveSettings(s)
}
func (h *headlessShell) SetSidebarHidden(bool)    {}
func (h *headlessShell) ShowWindow()              {}
func (h *headlessShell) FitPanel(height float32)  { h.fitH = height }
func (h *headlessShell) ChooseImage(func(string)) {}
func (h *headlessShell) CheckUpdates()            {}
func (h *headlessShell) Quit()                    {}

// runHeadlessShots captures every screen at exact logical dimensions (2x HiDPI)
// using MyGo's offscreen ui.NewTester, immune to tiling window managers.
func runHeadlessShots(opts Options, log *slog.Logger) error {
	if err := appui.RegisterFonts(); err != nil {
		log.Warn("embedded fonts unreadable", "error", err)
	}
	if err := os.MkdirAll(opts.Shots, 0o755); err != nil {
		return err
	}
	locale := opts.Lang
	if locale == "" {
		locale = "zh-Hans"
	}

	var queue []func()
	flush := func() {
		for len(queue) > 0 {
			fn := queue[0]
			queue = queue[1:]
			fn()
		}
	}

	be := demo.New()
	be.Instant = true
	s := store.New(func(fn func()) { queue = append(queue, fn) })
	sh := &headlessShell{store: s, be: be}
	view := appui.NewApp(appui.Config{
		Store:            s,
		Dev:              be,
		Act:              sh,
		Theme:            "dark",
		Opaque:           true,
		ShowUpdateAction: true,
	})

	tt := ui.NewTesterWith(view.View, 1280, 800, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.SetScale(2)
	tt.SetLocale(locale)
	s.SetClock(tt.Now)
	be.Start(s)
	flush()
	tt.Frame()

	var charger, bank string
	for _, d := range s.Settings.Devices {
		m, _ := model.ByID(model.ID(d.Model))
		switch {
		case m.Family == model.FamilyCharger && charger == "":
			charger = d.ID
		case m.Family == model.FamilyPowerBank && bank == "":
			bank = d.ID
		}
	}

	writePNG := func(name string, t *ui.Tester) error {
		path := filepath.Join(opts.Shots, name+".png")
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		if err := png.Encode(f, t.Image()); err != nil {
			return err
		}
		fmt.Println("wrote", path)
		return nil
	}

	settle := func(t *ui.Tester) {
		flush()
		t.Frame()
		t.Advance(500 * time.Millisecond)
		flush()
		t.Frame()
	}

	shotMain := func(name string, w, h float32, setup func()) error {
		tt.Resize(w, h)
		if setup != nil {
			setup()
		}
		settle(tt)
		return writePNG(name, tt)
	}

	shotPanel := func(name, theme string) error {
		view.SetThemeOverride(theme)
		sh.fitH = 520
		pt := ui.NewTesterWith(view.Panel, appui.PanelWidth, 520, ui.TesterOptions{Dark: theme == "dark"})
		defer pt.Close()
		pt.SetScale(2)
		pt.SetLocale(locale)
		settle(pt)
		if sh.fitH > 0 {
			pt.Resize(appui.PanelWidth, float32(math.Ceil(float64(sh.fitH))))
			settle(pt)
		}
		return writePNG(name, pt)
	}

	themes := []string{"dark", "light"}
	other := opts.Lang != "" && opts.Lang != "zh-Hans"
	if other {
		themes = []string{"dark"}
	}
	for _, theme := range themes {
		view.SetThemeOverride(theme)
		if err := shotMain(theme+"-01-overview", 1280, 800, func() { view.Go(appui.Page{}) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-02-charger", 1280, 800, func() { view.GoDevice(charger, appui.TabLive) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-03-charger-covers", 1280, 800, func() { view.GoDevice(charger, appui.TabCovers) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-04-charger-settings", 1280, 1450, func() { view.GoDevice(charger, appui.TabSettings) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-05-powerbank", 1280, 800, func() { view.GoDevice(bank, appui.TabLive) }); err != nil {
			return err
		}
		if !other {
			if err := shotMain(theme+"-06-powerbank-settings", 1280, 1750, func() { view.GoDevice(bank, appui.TabSettings) }); err != nil {
				return err
			}
		}
		if err := shotMain(theme+"-07-add-device", 1280, 800, func() { view.Go(appui.Page{Kind: appui.PageAddDevice}) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-08-settings", 1280, 800, func() { view.Go(appui.Page{Kind: appui.PageSettings}) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-09-settings-custom", 1280, 1300, func() { view.Go(appui.Page{Kind: appui.PageSettings}) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-10-narrow-overview", 820, 560, func() { view.Go(appui.Page{}) }); err != nil {
			return err
		}
		if err := shotMain(theme+"-11-narrow-charger", 820, 560, func() { view.GoDevice(charger, appui.TabLive) }); err != nil {
			return err
		}
		if !other {
			if err := shotMain(theme+"-12-narrow-add-device", 820, 560, func() { view.Go(appui.Page{Kind: appui.PageAddDevice}) }); err != nil {
				return err
			}
		}
		if err := shotPanel(theme+"-13-panel", theme); err != nil {
			return err
		}
	}
	if other {
		return nil
	}

	view.SetThemeOverride("dark")
	if err := shotMain("state-1-pushing", 1280, 800, func() {
		view.GoDevice(charger, appui.TabCovers)
		var cur *int
		if ch := s.Device(charger).Charger; ch != nil {
			cur = ch.ScreensaverID
		}
		for _, it := range s.Covers {
			if cur == nil || it.ID&0xffff != *cur {
				s.SetCoverJob(charger, &store.CoverJob{DeviceID: charger, ID: it.ID, Done: 23, Total: 59})
				break
			}
		}
	}); err != nil {
		return err
	}
	if err := shotMain("state-2-charger-connecting", 1280, 800, func() {
		s.SetCoverJob(charger, nil)
		be.Hold(charger, true)
		dc := s.Device(charger)
		dc.Status = link.Status{Phase: link.PhaseConnecting, Name: demo.ChargerName}
		dc.Notify()
		view.GoDevice(charger, appui.TabLive)
	}); err != nil {
		return err
	}
	if err := shotMain("state-3-powerbank-stale", 1280, 800, func() {
		be.Hold(bank, true)
		db := s.Device(bank)
		db.Status.LastFrame = s.Now().Add(-40 * time.Second)
		db.Notify()
		view.GoDevice(bank, appui.TabLive)
	}); err != nil {
		return err
	}
	if err := shotMain("state-4-overview-states", 1280, 800, func() {
		dc := s.Device(charger)
		dc.Status = link.Status{Phase: link.PhaseBluetoothOff}
		dc.Notify()
		db := s.Device(bank)
		db.Status = link.Status{Phase: link.PhaseSleeping, Name: demo.PowerBankName}
		db.Notify()
		view.Go(appui.Page{})
	}); err != nil {
		return err
	}
	if err := shotMain("state-5-powerbank-sleeping", 1280, 800, func() { view.GoDevice(bank, appui.TabLive) }); err != nil {
		return err
	}
	if err := shotMain("state-6-charger-disconnected", 1280, 800, func() {
		dc := s.Device(charger)
		dc.Status = link.Status{Phase: link.PhaseDisconnected, Err: link.ErrStalled, Name: demo.ChargerName}
		dc.Notify()
		view.GoDevice(charger, appui.TabLive)
	}); err != nil {
		return err
	}
	if err := shotPanel("state-7-panel", "dark"); err != nil {
		return err
	}

	next := s.Settings
	next.Devices = nil
	next.MenuBar.Fields, next.Panel.Cards = nil, nil
	sh.ApplySettings(next)
	for _, theme := range []string{"dark", "light"} {
		view.SetThemeOverride(theme)
		if err := shotMain(theme+"-14-empty", 1280, 800, func() { view.Go(appui.Page{}) }); err != nil {
			return err
		}
	}
	return nil
}

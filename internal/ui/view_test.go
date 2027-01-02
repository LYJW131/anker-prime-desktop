package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/demo"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

type fakeShell struct {
	a       *App
	applied int
	fits    []float32
	shown   int
	updates int
}

func (f *fakeShell) ApplySettings(s settings.Settings) {
	f.applied++
	f.a.Store.SetSettings(s)
	f.a.Dev.SaveSettings(s)
}
func (f *fakeShell) SetSidebarHidden(bool)    {}
func (f *fakeShell) ShowWindow()              { f.shown++ }
func (f *fakeShell) FitPanel(h float32)       { f.fits = append(f.fits, h) }
func (f *fakeShell) ChooseImage(func(string)) {}
func (f *fakeShell) CheckUpdates()            { f.updates++ }
func (f *fakeShell) Quit()                    {}

type rig struct {
	a     *App
	be    *demo.Backend
	sh    *fakeShell
	tt    *ui.Tester
	queue []func()
}

func (r *rig) flush() {
	for len(r.queue) > 0 {
		fn := r.queue[0]
		r.queue = r.queue[1:]
		fn()
	}
}

func newRig(t *testing.T, themeMode string, w, h float32, panel bool) *rig {
	t.Helper()
	r := &rig{}
	s := store.New(func(fn func()) { r.queue = append(r.queue, fn) })
	r.be = demo.New()
	r.be.Instant = true
	r.sh = &fakeShell{}
	r.a = NewApp(Config{
		Store:            s,
		Dev:              r.be,
		Act:              r.sh,
		Theme:            themeMode,
		Opaque:           true,
		ShowUpdateAction: true,
	})
	r.sh.a = r.a
	view := r.a.View
	if panel {
		view = r.a.Panel
	}
	r.tt = ui.NewTesterWith(view, w, h, ui.TesterOptions{Dark: themeMode == "dark"})
	t.Cleanup(r.tt.Close)
	r.tt.SetLocale("en")
	s.SetClock(r.tt.Now)
	r.be.Start(s)
	r.flush()
	r.tt.Frame()
	return r
}

func (r *rig) want(t *testing.T, texts ...string) {
	t.Helper()
	for _, want := range texts {
		if !r.tt.HasText(want) {
			t.Errorf("missing text %q in %q", want, r.tt.Texts())
		}
	}
}

func (r *rig) noNoise(t *testing.T) {
	t.Helper()
	for _, txt := range r.tt.Texts() {
		if strings.Contains(txt, "N/A") || strings.Contains(txt, "<nil>") || strings.Contains(txt, "%!") {
			t.Errorf("noise %q on screen", txt)
		}
	}
}

func TestEveryPageInBothThemes(t *testing.T) {
	ui.TakeTurn(t)
	pages := []struct {
		name string
		go_  func(a *App)
		want []string
	}{
		{"overview", func(a *App) { a.Go(Page{}) }, []string{locales.NavOverview(), locales.ModelShortA2687(), "A2687", "A110G"}},
		{"charger", func(a *App) { a.GoDevice(demo.ChargerID, TabLive) }, []string{locales.ChargerTotal(), "USB-C1", "USB-C3", locales.FactSerial(), demo.ChargerName, "MacBook Pro series", "/ 160 W"}},
		{"covers", func(a *App) { a.GoDevice(demo.ChargerID, TabCovers) }, []string{locales.CoversAdd(), "晚霞", locales.CoverCurrent(), locales.CoverOnCharger()}},
		{"charger-settings", func(a *App) { a.GoDevice(demo.ChargerID, TabSettings) }, []string{locales.DevKeepConnected(), locales.DevRemove(), "A2687"}},
		{"powerbank", func(a *App) { a.GoDevice(demo.PowerBankID, TabLive) }, []string{locales.BankBattery(), "USB-A", locales.PortDock(), locales.FactHealth(), demo.PowerBankName}},
		{"powerbank-settings", func(a *App) { a.GoDevice(demo.PowerBankID, TabSettings) }, []string{locales.DevIdleSleep()}},
		{"settings", func(a *App) { a.GoSettings() }, []string{locales.SetMenuBar(), locales.SetPanel(), locales.SetAccount(), locales.SetLanguage(), "日本語", locales.SetCheckUpdates()}},
	}
	for _, themeMode := range []string{"dark", "light"} {
		for _, p := range pages {
			r := newRig(t, themeMode, 1280, 800, false)
			p.go_(r.a)
			r.tt.Frame()
			r.want(t, p.want...)
			r.noNoise(t)
		}
	}
	// A power bank has no covers tab.
	r := newRig(t, "dark", 1280, 800, false)
	r.a.GoDevice(demo.PowerBankID, TabCovers)
	r.tt.Frame()
	if r.tt.HasText(locales.CoversAdd()) {
		t.Error("a power bank's page shows covers")
	}
}

func TestSidebarListsTheAddedDevices(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.want(t, locales.ModelShortA2687(), locales.ModelShortA110G(), locales.NavAddDevice(), locales.NavSettings())
	r.a.apply(func(n *settings.Settings) { n.Devices[0].Nickname = "Desk" })
	r.flush()
	r.tt.Frame()
	r.want(t, "Desk")
	if err := r.tt.Click("Desk " + locales.StateConnected()); err != nil {
		t.Fatal(err)
	}
	if r.a.PageSig.Peek() != (Page{Kind: PageDevice, Device: demo.ChargerID}) {
		t.Errorf("sidebar row opened %+v", r.a.PageSig.Peek())
	}
}

func TestNoDevicesShowsFramelessEmptyState(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "light", 1280, 800, false)
	r.a.apply(func(n *settings.Settings) { n.Devices = nil })
	r.flush()
	r.tt.Frame()
	r.want(t, locales.EmptyTitle(), locales.EmptyBody())
	if r.tt.HasText(locales.ModelShortA2687()) {
		t.Error("removed device stays in sidebar")
	}
	if err := r.tt.Click(locales.NavAddDevice()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	if r.a.PageSig.Peek().Kind != PageAddDevice || !r.a.Store.Scanning {
		t.Errorf("empty state opened %+v, scanning %v", r.a.PageSig.Peek(), r.a.Store.Scanning)
	}
}

func TestAddDeviceListsWhatTheScanFinds(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.a.Go(Page{Kind: PageAddDevice})
	r.flush()
	r.tt.Frame()
	if r.tt.HasText(demo.OtherChargerName) {
		t.Fatal("finds show before scan status delay")
	}
	r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
	r.tt.Frame()
	r.want(t, locales.AddScanning(), demo.OtherChargerName, locales.AddAdded(), locales.ModelByte("0x0B"), locales.Unsupported())
	// Strongest first, and order stays stable as RSSI fluctuates.
	y := func(s string) float32 { b, _ := r.tt.Find(s); return b.Y }
	if !(y(demo.ChargerName) < y(demo.OtherChargerName)) {
		t.Errorf("rows out of order: %q", r.tt.Texts())
	}
	before := y(locales.ModelByte("0x0B"))
	r.a.Store.Found[3].RSSI = -40
	r.a.Store.NotifyScan()
	r.tt.Frame()
	if y(locales.ModelByte("0x0B")) != before {
		t.Error("a row moved when its signal changed")
	}
	if err := r.tt.Click(locales.AddAdd()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	got := r.a.Store.Settings.Devices
	if len(got) != 3 || got[2].ID != demo.OtherChargerID || got[2].Model != string(model.A2687) || !got[2].Enabled {
		t.Fatalf("devices %+v", got)
	}
	if r.a.PageSig.Peek() != (Page{Kind: PageDevice, Device: demo.OtherChargerID}) || r.a.Store.Scanning {
		t.Errorf("after adding: page %+v, scanning %v", r.a.PageSig.Peek(), r.a.Store.Scanning)
	}
}

func TestRemovingADeviceDropsItsMenuBarValues(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 1600, false)
	r.a.apply(func(n *settings.Settings) {
		n.MenuBar.Fields = []string{ref(demo.ChargerID, "total"), ref(demo.PowerBankID, "battery")}
	})
	r.a.GoDevice(demo.ChargerID, TabSettings)
	r.tt.Frame()
	if err := r.tt.Click(locales.DevRemove()); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	r.want(t, locales.ConfirmRemove(locales.ModelA2687()))
	if err := r.tt.Click(locales.Remove()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	s := r.a.Store.Settings
	if len(s.Devices) != 1 || !slices.Equal(s.MenuBar.Fields, []string{ref(demo.PowerBankID, "battery")}) {
		t.Errorf("after removing: devices %+v, fields %q", s.Devices, s.MenuBar.Fields)
	}
	if r.a.PageSig.Peek().Kind != PageOverview {
		t.Errorf("the page of a removed device stays open: %+v", r.a.PageSig.Peek())
	}
}

func TestClickableCurrentCoverJumpsToCoversTab(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Frame()
	r.want(t, locales.FactCover(), "晚霞")
	if err := r.tt.Click("晚霞"); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	if got := r.a.tabSignal(demo.ChargerID).Peek(); got != TabCovers {
		t.Errorf("clicking current cover opened tab %v, want TabCovers", got)
	}
}

func TestCoverJobIsScopedPerDeviceAndCancelable(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	// Add a second charger so we verify per-device CoverJob isolation.
	r.a.apply(func(n *settings.Settings) {
		n.Devices = append(n.Devices, settings.Device{
			ID:      demo.OtherChargerID,
			Model:   string(model.A2687),
			Name:    demo.OtherChargerName,
			Enabled: true,
		})
	})
	r.flush()
	r.tt.Frame()

	far := r.a.Store.Covers[5]
	r.a.Store.SetCoverJob(demo.ChargerID, &store.CoverJob{
		DeviceID: demo.ChargerID,
		ID:       far.ID,
		Done:     23,
		Total:    59,
	})
	r.a.GoDevice(demo.ChargerID, TabCovers)
	r.tt.Frame()
	r.want(t, locales.CoverSending(), "39%", locales.Cancel())

	// Second charger must NOT show Charger 1's transfer overlay.
	r.a.GoDevice(demo.OtherChargerID, TabCovers)
	r.tt.Frame()
	if r.tt.HasText(locales.CoverSending()) {
		t.Error("charger B leaked charger A's cover transfer overlay")
	}

	// Cancel on Charger 1 clears the job and shows notice.
	r.a.GoDevice(demo.ChargerID, TabCovers)
	r.tt.Frame()
	if err := r.tt.Click(locales.Cancel()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if r.a.Store.CoverJob(demo.ChargerID) != nil {
		t.Error("cover job still active after Cancel")
	}
}

func TestAccountIDWYSIWYGAndEyeToggle(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 900, false)
	r.a.GoSettings()
	r.tt.Frame()
	r.want(t, locales.SetAccount(), locales.AcctHelp(), locales.AcctSaved(), locales.AcctGenerateShort())
	// Must NOT have legacy 2-tab mode switcher.
	if r.tt.HasText(locales.AcctWayPaste()) {
		t.Error("legacy 2-tab Paste/Generate switcher still present (violates U-04/U-05)")
	}
	// Eye toggle switches between Show and Hide accessible labels.
	if err := r.tt.Click(locales.AcctShowID()); err != nil {
		t.Fatalf("eye reveal button missing: %v", err)
	}
	r.tt.Frame()
	if _, ok := r.tt.AccessNamed(locales.AcctHideID()); !ok {
		t.Error("eye button did not toggle to Hide state")
	}
}

func TestPanelFitsCardsAndSupportsDirectWake(t *testing.T) {
	ui.TakeTurn(t)
	for _, themeMode := range []string{"dark", "light"} {
		r := newRig(t, themeMode, PanelWidth, 520, true)
		r.a.apply(func(n *settings.Settings) {
			n.Panel.Cards = []string{ref(demo.ChargerID, "main"), ref(demo.PowerBankID, "main"), ref(demo.ChargerID, "ports"), ref(demo.ChargerID, "cover")}
		})
		r.tt.Frame()
		r.want(t, locales.TrayOpen(), locales.ModelShortA2687(), locales.ModelShortA110G(), locales.OverviewPorts())
		if len(r.sh.fits) == 0 {
			t.Fatal("panel never requested FitPanel")
		}
		h := r.sh.fits[len(r.sh.fits)-1]
		if h < 200 || h > 760 {
			t.Errorf("panel fits %v tall", h)
		}
		// Dropping a card from Settings.Panel.Cards removes it from the panel.
		r.a.apply(func(n *settings.Settings) {
			n.Panel.Cards = []string{ref(demo.ChargerID, "cover")}
		})
		r.flush()
		r.tt.Frame()
		if r.tt.HasText(locales.OverviewPorts()) {
			t.Error("a card dropped from Panel.Cards still shows")
		}
	}

	// Sleeping power bank offers direct Wake right inside the panel.
	r := newRig(t, "dark", PanelWidth, 520, true)
	r.be.Hold(demo.PowerBankID, true)
	d := r.a.Store.Device(demo.PowerBankID)
	d.Status = link.Status{Phase: link.PhaseSleeping, Name: demo.PowerBankName}
	d.Notify()
	r.tt.Frame()
	r.want(t, locales.PanelWake())
	if err := r.tt.Click(locales.PanelWake()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if r.a.Store.Device(demo.PowerBankID).Status.Phase != link.PhaseConnected {
		t.Errorf("direct panel Wake did not reconnect: phase=%v", r.a.Store.Device(demo.PowerBankID).Status.Phase)
	}
}

func TestNarrowWindowUsesOverlayDrawer(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 820, 560, false)
	r.tt.Advance(uikit.SidebarSlideDur + 50*time.Millisecond)
	r.tt.Frame()
	if r.a.SidebarShown() {
		t.Fatal("820px window kept sidebar open")
	}
	overviewBefore, ok := r.tt.Find(locales.NavOverview())
	if !ok {
		t.Fatal("Overview title not found")
	}
	if err := r.tt.Click(locales.SidebarShow()); err != nil {
		t.Fatal(err)
	}
	r.tt.Advance(uikit.SidebarSlideDur + 50*time.Millisecond)
	r.tt.Frame()
	if !r.a.SidebarShown() {
		t.Error("sidebar toggle did not open overlay drawer")
	}
	// Overlay drawer must NOT push/squeeze the content column horizontally.
	overviewAfter, _ := r.tt.Find(locales.NavOverview())
	if overviewAfter.X != overviewBefore.X {
		t.Errorf("narrow drawer squeezed content: Overview X shifted %.1f -> %.1f", overviewBefore.X, overviewAfter.X)
	}
}

func TestConfirmOnDeviceShows(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.be.Hold(demo.PowerBankID, true)
	r.a.GoDevice(demo.PowerBankID, TabLive)
	d := r.a.Store.Device(demo.PowerBankID)
	for _, last := range []time.Time{{}, r.a.Store.Now()} { // before the first frame, and while streaming
		d.Status = link.Status{Phase: link.PhaseConnected, Name: demo.PowerBankName, LastFrame: last, Confirm: true}
		d.Notify()
		r.tt.Frame()
		r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
		r.tt.Frame()
		r.want(t, locales.StateConfirm())
	}
}

func TestEveryPhaseHasAState(t *testing.T) {
	ui.TakeTurn(t)
	phases := map[link.Phase]string{
		link.PhaseOff:          locales.StateOff(),
		link.PhaseBluetoothOff: locales.StateBluetoothOff(),
		link.PhaseUnauthorized: locales.StateUnauthorized(),
		link.PhaseUnpaired:     locales.StateUnpaired(),
		link.PhaseConnecting:   locales.StateConnecting() + "…",
		link.PhaseHandshaking:  locales.StateHandshaking() + "…",
		link.PhaseDisconnected: locales.StateDisconnected(),
		link.PhaseSleeping:     locales.StateSleeping(),
	}
	for ph, word := range phases {
		r := newRig(t, "dark", 1280, 800, false)
		r.be.Hold(demo.ChargerID, true)
		r.a.GoDevice(demo.ChargerID, TabLive)
		d := r.a.Store.Device(demo.ChargerID)
		d.Status = link.Status{Phase: ph, Name: demo.ChargerName, Err: link.ErrStalled}
		d.Notify()
		r.tt.Frame()
		r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
		r.tt.Frame()
		r.want(t, word)
	}

	// Off device shows Turn On.
	r := newRig(t, "dark", 1280, 800, false)
	r.a.SetEnabled(demo.ChargerID, false)
	r.flush()
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Frame()
	r.want(t, locales.DeadOffTitle(locales.ModelShortA2687()), locales.DeadTurnOn())

	// Stale numbers stay marked.
	r = newRig(t, "dark", 1280, 800, false)
	r.be.Hold(demo.PowerBankID, true)
	r.a.GoDevice(demo.PowerBankID, TabLive)
	r.tt.Advance(link.StaleAfter + time.Second)
	r.tt.Frame()
	r.want(t, locales.StateStale(), locales.PortDock())
}

func TestTransientPhaseWaits(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Frame()
	d := r.a.Store.Device(demo.ChargerID)
	d.Status.Phase = link.PhaseConnecting
	d.Notify()
	r.tt.Frame()
	if r.tt.HasText(locales.StateConnecting()) {
		t.Fatal("transient connecting phase flashed before statusDelay")
	}
	r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
	r.tt.Frame()
	r.want(t, locales.StateConnecting())
}

func TestMenuBarFieldsAddAndThemeLanguageSwitch(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 1400, false)
	r.a.GoSettings()
	r.tt.Frame()
	if err := r.tt.Click(locales.SetAddItem(locales.ModelShortA110G() + " · " + locales.FactTemperature())); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	got := r.a.Store.Settings.MenuBar.Fields
	want := []string{ref(demo.ChargerID, "total"), ref(demo.PowerBankID, "battery"), ref(demo.PowerBankID, "temp")}
	if !slices.Equal(got, want) {
		t.Fatalf("fields %q", got)
	}
	if err := r.tt.Click(locales.SetLight()); err != nil {
		t.Fatal(err)
	}
	if r.a.Store.Settings.Theme != "light" {
		t.Errorf("theme %q", r.a.Store.Settings.Theme)
	}
	if err := r.tt.Click("日本語"); err != nil {
		t.Fatal(err)
	}
	if r.a.Store.Settings.Language != "ja" {
		t.Errorf("language %q", r.a.Store.Settings.Language)
	}
}

func TestChargerControlsEndToEnd(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 1600, false)
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Advance(400 * time.Millisecond)
	r.tt.Frame()

	// Live tab: ESP32 firmware, charging mode fact, 6-hour history silent switch.
	r.want(t, "v1.6.1.0", locales.FactChargingMode(), locales.ModeAI2(), locales.History6h())
	r.a.Store.Device(demo.ChargerID).PortHistory = nil
	if err := r.tt.Click(locales.History6h()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if r.a.Store.Device(demo.ChargerID).PortHistory == nil {
		t.Error("switching to 6-hour history did not silently fetch port history")
	}

	// Port switch toggle disables C1 output and updates card state cleanly.
	if err := r.tt.Click(locales.PortPowerLabel("USB-C1")); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	ch := r.a.Store.Device(demo.ChargerID).Charger
	if ch.Ports[0].PowerSwitch == nil || *ch.Ports[0].PowerSwitch {
		t.Error("USB-C1 power switch did not turn off")
	}
	r.want(t, locales.PortStateOff())

	// Turn C1 back on, then set 1-hour countdown via popover menu.
	if err := r.tt.Click(locales.PortPowerLabel("USB-C1")); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if err := r.tt.Click(locales.PortTimerLabel("USB-C1")); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	if err := r.tt.Click(locales.Timer1h()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if ch.Ports[0].CountdownActive == nil || !*ch.Ports[0].CountdownActive {
		t.Error("USB-C1 countdown did not activate")
	}

	// Covers tab: Screensaver display toggle.
	r.a.GoDevice(demo.ChargerID, TabCovers)
	r.tt.Advance(400 * time.Millisecond)
	r.tt.Frame()
	if err := r.tt.Click(locales.CoversDisplay()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if ch.ScreensaverEnabled == nil || *ch.ScreensaverEnabled {
		t.Error("screensaver display toggle did not turn off")
	}

	// Device Settings tab: charging modes, display, rotation, language, protocols.
	r.a.GoDevice(demo.ChargerID, TabSettings)
	r.tt.Advance(400 * time.Millisecond)
	r.tt.Frame()
	r.want(t, locales.DevCharging(), locales.DevDisplay(), locales.DevProtocols(), "v1.6.1.0", "v0.0.5.2")

	// Standard mode reveals Fixed Allocation.
	if err := r.tt.Click(locales.ModeStandard()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Advance(300 * time.Millisecond)
	r.tt.Frame()
	r.want(t, locales.AllocDualLaptop())
	if err := r.tt.Click(locales.AllocDualLaptop()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if ch.FixedAllocation == nil || *ch.FixedAllocation != 1 {
		t.Errorf("fixed allocation = %v, want 1", ch.FixedAllocation)
	}

	// Custom mode reveals sliders + Apply + Delete.
	if err := r.tt.Click(locales.ModeCustom()); err != nil {
		t.Fatal(err)
	}
	r.tt.Advance(300 * time.Millisecond)
	r.tt.Frame()
	if err := r.tt.Click(locales.CustomApply()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Advance(300 * time.Millisecond)
	r.tt.Frame()
	if ch.ChargingMode == nil || *ch.ChargingMode != 2 || ch.CustomModeSlot == nil {
		t.Errorf("custom mode not applied: mode=%v slot=%v", ch.ChargingMode, ch.CustomModeSlot)
	}
	if err := r.tt.Click(locales.CustomDelete()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Advance(300 * time.Millisecond)
	r.tt.Frame()
	if ch.CustomModeSlot != nil || ch.ChargingMode == nil || *ch.ChargingMode != 0 {
		t.Errorf("custom mode delete did not restore AI 2.0: mode=%v slot=%v", ch.ChargingMode, ch.CustomModeSlot)
	}

	// Selecting manual orientation automatically turns off Auto-Rotate (U-06).
	if err := r.tt.Click(locales.OrientLeft()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if ch.AutoRotate == nil || *ch.AutoRotate {
		t.Error("manual orientation did not disable auto-rotate")
	}
	if ch.ScreenOrientation == nil || *ch.ScreenOrientation != 1 {
		t.Errorf("orientation = %v, want 1", ch.ScreenOrientation)
	}

	// Auto-Lock + Device Language.
	if err := r.tt.Click(locales.Lock5m()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if ch.AutoLockIndex == nil || *ch.AutoLockIndex != 2 {
		t.Errorf("auto-lock = %v, want 2", ch.AutoLockIndex)
	}
	if err := r.tt.Click("Deutsch"); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if ch.Language == nil || *ch.Language != 3 {
		t.Errorf("language = %v, want 3", ch.Language)
	}

	// Protocol mask toggle + Save persists to settings.Device.ProtocolMasks.
	if err := r.tt.Click("USB-C1 UFCS"); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	if err := r.tt.Click(locales.ProtoApply()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	sd, ok := r.a.Store.Settings.Device(demo.ChargerID)
	if !ok || !slices.Equal(sd.ProtocolMasks, []uint16{0x003A, 0x003B, 0x003B}) {
		t.Errorf("saved protocol masks = %#x, want [0x3a 0x3b 0x3b]", sd.ProtocolMasks)
	}
}

func TestPowerBankControlsEndToEnd(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 1900, false)
	r.a.GoDevice(demo.PowerBankID, TabLive)
	r.tt.Advance(400 * time.Millisecond)
	r.tt.Frame()

	// Live tab shows ESP32 firmware, charging mode, and decoded C2 protocol/cable.
	r.want(t, "v1.7.0.7", locales.FactChargingMode(), locales.ModeSmart(), "PD · EPR-240W MAX")

	// Clicking Charging Mode fact jumps directly to Settings tab.
	if err := r.tt.Click(locales.ModeSmart()); err != nil {
		t.Fatal(err)
	}
	r.tt.Advance(400 * time.Millisecond)
	r.tt.Frame()
	if got := r.a.tabSignal(demo.PowerBankID).Peek(); got != TabSettings {
		t.Fatalf("clicking mode fact opened tab %v, want TabSettings", got)
	}

	pb := r.a.Store.Device(demo.PowerBankID).PowerBank

	// Charging mode: Longevity -> Custom (mode=3) with persisted budget.
	if err := r.tt.Click(locales.ModeLongevity()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if pb.ChargingMode == nil || *pb.ChargingMode != 2 {
		t.Errorf("powerbank mode = %v, want 2", pb.ChargingMode)
	}

	if err := r.tt.Click(locales.ModeCustom()); err != nil {
		t.Fatal(err)
	}
	r.tt.Advance(300 * time.Millisecond)
	r.tt.Frame()
	if err := r.tt.Click(locales.CustomApply()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if pb.ChargingMode == nil || *pb.ChargingMode != 3 || pb.CustomModeSlot == nil || *pb.CustomModeSlot != 1 {
		t.Errorf("powerbank custom mode not applied: mode=%v slot=%v", pb.ChargingMode, pb.CustomModeSlot)
	}
	if sd, ok := r.a.Store.Settings.Device(demo.PowerBankID); !ok || sd.CustomPowerBank == nil || sd.CustomPowerBank.C1OutW != 100 {
		t.Errorf("powerbank custom budget not persisted: %+v", sd.CustomPowerBank)
	}

	// Display: Always-on while active toggle.
	if err := r.tt.Click(locales.DevAlwaysOnActive()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if pb.AlwaysOnActive == nil || *pb.AlwaysOnActive {
		t.Error("always-on while active did not turn off")
	}

	// Clock screensaver: switch to Custom Display text, 12-Hour, Always.
	if err := r.tt.Click(locales.ClockCustom()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Advance(300 * time.Millisecond)
	r.tt.Frame()
	if pb.ClockCustom == nil || !*pb.ClockCustom {
		t.Error("clock custom display did not activate")
	}
	r.want(t, locales.ClockCustomText(), locales.ClockCustomHelp())
	if err := r.tt.Click(locales.Clock12h()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if pb.ClockFormat12h == nil || !*pb.ClockFormat12h {
		t.Error("clock 12h format did not activate")
	}
	if err := r.tt.Click(locales.ClockAlways()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if pb.ClockAlways == nil || !*pb.ClockAlways {
		t.Error("clock always-active did not activate")
	}

	// Pomodoro switch toggle.
	if err := r.tt.Click(locales.DevPomodoro()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	if pb.PomodoroEnabled == nil || *pb.PomodoroEnabled {
		t.Error("pomodoro did not turn off")
	}

	// Protocol mask save.
	if err := r.tt.Click("USB-C1 SCP"); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	if err := r.tt.Click(locales.ProtoApply()); err != nil {
		t.Fatal(err)
	}
	r.flush()
	r.tt.Frame()
	sd, ok := r.a.Store.Settings.Device(demo.PowerBankID)
	if !ok || !slices.Equal(sd.ProtocolMasks, []uint16{0x0001, 0x0003}) {
		t.Errorf("powerbank protocol masks = %#x, want [0x1 0x3]", sd.ProtocolMasks)
	}
}

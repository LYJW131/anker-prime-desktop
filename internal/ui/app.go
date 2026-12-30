// Package ui implements the MyGo 1.0 retained, signal-driven desktop interface
// and menu bar flyout panel for Anker Prime Desktop.
package ui

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/cover"
	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// PanelWidth is the width of the menu bar dropdown flyout panel in DIPs.
const PanelWidth = 340

// Backend drives Bluetooth links, cover storage, and session account IDs.
type Backend interface {
	Start(s *store.Store)
	SaveSettings(s settings.Settings)
	Connect(id string)
	Disconnect(id string)
	Scan()
	StopScan()
	SetUserID(id string, done func(error))
	GenerateUserID(done func(error))
	CoverData(it cover.Item) []byte
	LoadCoverData(it cover.Item)
	SelectCover(deviceID string, it cover.Item)
	CancelCover(deviceID string)
	AddCover(path string)
	RemoveCover(id int)
	RenameCover(id int, name string)

	// Device control actions (dispatched over BLE by the real backend, simulated by demo).
	SetBrightness(deviceID string, percent int)
	SetAutoLock(deviceID string, idx int)
	SetLanguage(deviceID string, lang int)
	SetProtocolMask(deviceID string, masks []uint16)

	SetPortSwitch(deviceID string, port int, enabled bool)
	SetPortCountdown(deviceID string, port int, seconds uint32)
	SetChargerMode(deviceID string, mode uint8, custom *device.CustomModeParams)
	SetChargerFixedAlloc(deviceID string, preset uint8)
	DeleteChargerCustomMode(deviceID string, profileID uint8)
	SetScreenOrientation(deviceID string, orient uint8)
	SetAutoRotate(deviceID string, enabled bool)
	SetScreensaverEnabled(deviceID string, enabled bool)
	FetchPortHistory(deviceID string)

	SetAlwaysOnActive(deviceID string, enabled bool)
	SetPowerBankMode(deviceID string, mode uint8, custom *device.PowerBankCustomModeParams)
	SetPomodoroEnabled(deviceID string, enabled bool)
	SetPomodoroSeconds(deviceID string, seconds uint16)
	SetClockEnabled(deviceID string, enabled bool)
	SetClockStyle(deviceID string, style uint32)
	SetClockCustomText(deviceID string, text string)
	SetClockAlways(deviceID string, always bool)
	SetClockFormat12h(deviceID string, use12h bool)
}

// Shell connects the views to OS-level window, menu, dialog, and update services.
type Shell interface {
	ApplySettings(s settings.Settings)
	SetSidebarHidden(hidden bool)
	ShowWindow()
	FitPanel(height float32)
	ChooseImage(done func(string))
	CheckUpdates()
	Quit()
}

// PageKind identifies a top-level view in the main window.
type PageKind int

const (
	PageOverview PageKind = iota
	PageDevice
	PageAddDevice
	PageSettings
)

// Page is the active route.
type Page struct {
	Kind   PageKind
	Device string
}

// Tab is the active tab on a device page.
type Tab int

const (
	TabLive Tab = iota
	TabCovers
	TabSettings
)

// Config configures a new App UI instance.
type Config struct {
	Store            *store.Store
	Dev              Backend
	Act              Shell
	Theme            string
	SidebarHidden    bool
	ScrollbarsAlways bool
	Opaque           bool
	ShowUpdateAction bool
}

type phaseTracker struct {
	initialized bool
	store       link.Phase
	cancel      func()
}

type coverJobTracker struct {
	coverID int
	visible bool
	since   time.Time
	ver     *ui.Signal[uint64]
	cancel  func()
}

type dialogKind int

const (
	dialogNone dialogKind = iota
	dialogRenameCover
	dialogRemoveCover
	dialogRemoveDevice
)

type dialogSpec struct {
	kind     dialogKind
	cover    cover.Item
	deviceID string
	name     string
}

// App owns reactive UI state across the main window and tray flyout panel.
type App struct {
	Store            *store.Store
	Dev              Backend
	Act              Shell
	ScrollbarsAlways bool
	ShowUpdateAction bool

	// Reactive UI signals (UI thread only).
	PageSig          *ui.Signal[Page]
	SidebarHiddenSig *ui.Signal[bool]
	NarrowDrawerSig  *ui.Signal[bool]
	ThemeOverrideSig *ui.Signal[string]
	OpaqueSig        *ui.Signal[bool]
	LocaleVer        *ui.Signal[uint64]
	WinNarrowSig     *ui.Signal[bool]

	// Anti-flash scan state: retains prior rows for StatusDelay on rescan.
	scanReadySig *ui.Signal[bool]
	scanPrev     []link.Found
	scanOrder    []string
	scanCancel   func()

	// Per-device state (evicted when a device is removed).
	tabs       map[string]*ui.Signal[Tab]
	scrolls    map[string]*ui.ScrollState
	phases     map[string]*phaseTracker
	staleCans  map[string]func()
	coverTrk   map[string]*coverJobTracker
	thumbs     map[int]*ui.Bitmap
	thumbBytes map[int]int

	// Dialog state (managed via MyGo 1.0 ui.Dialog).
	dialogOpenSig *ui.Signal[bool]
	dialogSpecSig *ui.Signal[dialogSpec]
	renameDraft   *ui.Signal[string]

	// Active toast timer handle and mounted main window context.
	toastCancel func()
	toastAt     time.Time
	winCtx      *ui.Context
}

// NewApp constructs a reactive App UI model.
func NewApp(cfg Config) *App {
	return &App{
		Store:            cfg.Store,
		Dev:              cfg.Dev,
		Act:              cfg.Act,
		ScrollbarsAlways: cfg.ScrollbarsAlways,
		ShowUpdateAction: cfg.ShowUpdateAction,
		PageSig:          ui.NewSignal(Page{Kind: PageOverview}),
		SidebarHiddenSig: ui.NewSignal(cfg.SidebarHidden),
		NarrowDrawerSig:  ui.NewSignal(false),
		ThemeOverrideSig: ui.NewSignal(cfg.Theme),
		OpaqueSig:        ui.NewSignal(cfg.Opaque),
		LocaleVer:        ui.NewSignal[uint64](0),
		WinNarrowSig:     ui.NewSignal(false),
		scanReadySig:     ui.NewSignal(true),
		tabs:             map[string]*ui.Signal[Tab]{},
		scrolls:          map[string]*ui.ScrollState{},
		phases:           map[string]*phaseTracker{},
		staleCans:        map[string]func(){},
		coverTrk:         map[string]*coverJobTracker{},
		thumbs:           map[int]*ui.Bitmap{},
		thumbBytes:       map[int]int{},
		dialogOpenSig:    ui.NewSignal(false),
		dialogSpecSig:    ui.NewSignalFunc(dialogSpec{}, nil),
		renameDraft:      ui.NewSignal(""),
	}
}

// ThemeOverride returns the explicit CLI/screenshot theme override ("light", "dark", or "").
func (a *App) ThemeOverride() string { return a.ThemeOverrideSig.Peek() }

// SetThemeOverride updates the explicit theme override reactively.
func (a *App) SetThemeOverride(mode string) { a.ThemeOverrideSig.Set(mode) }

// SetOpaque updates whether the sidebar paints an opaque background.
func (a *App) SetOpaque(opaque bool) { a.OpaqueSig.Set(opaque) }

// NotifyLocale wakes localized labels after a runtime locale change.
func (a *App) NotifyLocale() { a.LocaleVer.Set(a.LocaleVer.Peek() + 1) }

// ActiveThemeMode resolves the effective theme mode ("light", "dark", or "system").
func (a *App) ActiveThemeMode() string {
	if ov := a.ThemeOverrideSig.Get(); ov != "" {
		return ov
	}
	a.Store.SettingsVer.Get()
	if t := a.Store.Settings.Theme; t != "" {
		return t
	}
	return "system"
}

// SidebarHidden reports the persisted desktop sidebar preference.
func (a *App) SidebarHidden() bool { return a.SidebarHiddenSig.Peek() }

// SidebarShown reports whether the sidebar is currently visible (taking narrow
// window auto-collapse and overlay drawer state into account).
func (a *App) SidebarShown() bool {
	if a.WinNarrowSig.Peek() {
		return a.NarrowDrawerSig.Peek()
	}
	return !a.SidebarHiddenSig.Peek()
}

// ToggleSidebar toggles the desktop sidebar or narrow overlay drawer.
func (a *App) ToggleSidebar() {
	if a.WinNarrowSig.Peek() {
		a.NarrowDrawerSig.Set(!a.NarrowDrawerSig.Peek())
		return
	}
	next := !a.SidebarHiddenSig.Peek()
	a.SidebarHiddenSig.Set(next)
	if a.Act != nil {
		a.Act.SetSidebarHidden(next)
	}
}

// Go navigates to p, starting or stopping Add Device scanning as needed.
func (a *App) Go(p Page) {
	prev := a.PageSig.Peek()
	if prev.Kind == PageAddDevice && p.Kind != PageAddDevice && a.Dev != nil {
		a.Dev.StopScan()
	}
	a.NarrowDrawerSig.Set(false)
	a.PageSig.Set(p)
	if p.Kind == PageAddDevice && prev.Kind != PageAddDevice {
		a.StartScan()
	}
}

// GoDevice opens a device page on tab t (clamped to TabLive if the model lacks covers).
func (a *App) GoDevice(id string, t Tab) {
	if d, ok := a.device(id); ok && t == TabCovers && !d.m.Covers {
		t = TabLive
	}
	a.tabSignal(id).Set(t)
	a.Go(Page{Kind: PageDevice, Device: id})
}

// GoSettings navigates to the Settings page.
func (a *App) GoSettings() { a.Go(Page{Kind: PageSettings}) }

// PanelClosed cleans up transient panel state when the tray flyout closes.
func (a *App) PanelClosed() {}

func (a *App) tabSignal(deviceID string) *ui.Signal[Tab] {
	sig, ok := a.tabs[deviceID]
	if !ok {
		sig = ui.NewSignal(TabLive)
		a.tabs[deviceID] = sig
	}
	return sig
}

func (a *App) scrollState(key string) *ui.ScrollState {
	st, ok := a.scrolls[key]
	if !ok {
		st = ui.NewScrollState()
		a.scrolls[key] = st
	}
	return st
}

// apply mutates a copy of settings and hands it to Shell.ApplySettings.
func (a *App) apply(edit func(*settings.Settings)) {
	next := a.Store.Settings
	if next.Devices != nil {
		next.Devices = slices.Clone(next.Devices)
	}
	if next.MenuBar.Fields != nil {
		next.MenuBar.Fields = slices.Clone(next.MenuBar.Fields)
	}
	if next.Panel.Cards != nil {
		next.Panel.Cards = slices.Clone(next.Panel.Cards)
	}
	edit(&next)
	if a.Act != nil {
		a.Act.ApplySettings(next)
	} else {
		a.Store.SetSettings(next)
		if a.Dev != nil {
			a.Dev.SaveSettings(next)
		}
	}
	if p := a.PageSig.Peek(); p.Kind == PageDevice {
		if _, exists := a.Store.Settings.Device(p.Device); !exists {
			a.PageSig.Set(Page{Kind: PageOverview})
		}
	}
}

// SetEnabled enables or disables auto-connecting for device id.
func (a *App) SetEnabled(id string, on bool) {
	a.apply(func(n *settings.Settings) {
		if sd, ok := n.Device(id); ok {
			sd.Enabled = on
		}
	})
}

// StartScan initiates a Bluetooth scan while preserving prior rows for
// StatusDelay so clicking "Scan Again" never flashes an empty list.
func (a *App) StartScan() {
	if a.Dev == nil {
		return
	}
	if len(a.Store.Found) > 0 {
		a.scanPrev = slices.Clone(a.Store.Found)
	} else {
		a.scanPrev = nil
	}
	a.scanOrder = nil
	if a.scanCancel != nil {
		a.scanCancel()
		a.scanCancel = nil
	}
	a.scanReadySig.Set(false)
	a.Dev.Scan()
	if c := a.winCtx; c != nil {
		a.scanCancel = c.After(uikit.StatusDelay, func() {
			a.scanPrev = nil
			a.scanReadySig.Set(true)
		})
	} else {
		a.scanReadySig.Set(true)
	}
}

// StopScan stops an active scan immediately and keeps found devices visible.
func (a *App) StopScan() {
	if a.scanCancel != nil {
		a.scanCancel()
		a.scanCancel = nil
	}
	a.scanPrev = nil
	a.scanReadySig.Set(true)
	if a.Dev != nil {
		a.Dev.StopScan()
	}
}

// visibleScanFound returns scan rows ordered stably by initial RSSI strength
// (strongest first), holding prior rows briefly during a rescan to prevent flash.
func (a *App) visibleScanFound() []link.Found {
	a.Store.ScanVer.Get()
	ready := a.scanReadySig.Get()
	if !ready {
		return a.scanPrev
	}
	raw := a.Store.Found
	if len(raw) == 0 {
		return nil
	}
	byID := make(map[string]link.Found, len(raw))
	for _, f := range raw {
		byID[f.ID] = f
	}
	// First time finds appear after scanReady, lock order by descending RSSI.
	known := make(map[string]bool, len(a.scanOrder))
	for _, id := range a.scanOrder {
		known[id] = true
	}
	var newcomers []link.Found
	for _, f := range raw {
		if !known[f.ID] {
			newcomers = append(newcomers, f)
		}
	}
	slices.SortFunc(newcomers, func(x, y link.Found) int {
		if x.RSSI != y.RSSI {
			if x.RSSI > y.RSSI {
				return -1
			}
			return 1
		}
		return strings.Compare(x.Name, y.Name)
	})
	for _, f := range newcomers {
		a.scanOrder = append(a.scanOrder, f.ID)
	}
	out := make([]link.Found, 0, len(raw))
	for _, id := range a.scanOrder {
		if f, ok := byID[id]; ok {
			out = append(out, f)
		}
	}
	return out
}

// AddDeviceFromFound adds a supported discovered device, stops scanning, and opens it.
func (a *App) AddDeviceFromFound(f link.Found) {
	if f.Model == "" {
		return
	}
	m, ok := model.ByID(model.ID(f.Model))
	if !ok {
		return
	}
	a.StopScan()
	a.apply(func(n *settings.Settings) {
		if _, exists := n.Device(f.ID); exists {
			return
		}
		n.Devices = append(n.Devices, settings.Device{
			ID:        f.ID,
			Model:     string(m.ID),
			Name:      f.Name,
			Enabled:   true,
			IdleSleep: m.IdleSleep,
		})
	})
	a.Store.Note(store.NoticeDeviceAdded, ModelShort(m.ID), nil)
	a.GoDevice(f.ID, TabLive)
}

// RemoveDeviceByID deletes a device, cleans up per-device maps, and leaves its page.
func (a *App) RemoveDeviceByID(id string) {
	a.apply(func(n *settings.Settings) {
		removeDevice(n, id)
	})
	delete(a.tabs, id)
	delete(a.scrolls, "dev-"+id)
	if pt, ok := a.phases[id]; ok {
		if pt.cancel != nil {
			pt.cancel()
		}
		delete(a.phases, id)
	}
	if can, ok := a.staleCans[id]; ok {
		if can != nil {
			can()
		}
		delete(a.staleCans, id)
	}
	if ct, ok := a.coverTrk[id]; ok {
		if ct.cancel != nil {
			ct.cancel()
		}
		delete(a.coverTrk, id)
	}
	if cur := a.PageSig.Peek(); cur.Kind == PageDevice && cur.Device == id {
		a.Go(Page{Kind: PageOverview})
	}
}

func isTransientPhase(p link.Phase) bool {
	return p == link.PhaseConnecting || p == link.PhaseHandshaking
}

// syncPhaseTracker synchronizes a device's ShownPhase signal and staleness
// wakeup timer cleanly from a reactive watcher so all readers see the exact
// same anti-flash phase on the same frame with zero lazy signal allocation.
func (a *App) syncPhaseTracker(c *ui.Context, d dev) {
	id := d.ID()
	st := d.st.Status
	now := a.Store.Now()
	if c != nil {
		now = c.Now()
	}

	pt, ok := a.phases[id]
	if !ok {
		pt = &phaseTracker{}
		a.phases[id] = pt
	}
	if !pt.initialized {
		pt.initialized = true
		pt.store = st.Phase
		d.st.ShownPhase.Set(st.Phase)
	} else if pt.store != st.Phase {
		if pt.cancel != nil {
			pt.cancel()
			pt.cancel = nil
		}
		pt.store = st.Phase
		if !isTransientPhase(st.Phase) || c == nil {
			d.st.ShownPhase.Set(st.Phase)
		} else {
			target := st.Phase
			devState := d.st
			pt.cancel = c.After(uikit.StatusDelay, func() {
				if pt.store == target {
					devState.ShownPhase.Set(target)
				}
			})
		}
	}

	shown := d.st.ShownPhase.Peek()
	if shown == link.PhaseConnected && !st.LastFrame.IsZero() && !st.Stale(now) && c != nil {
		if prev := a.staleCans[id]; prev != nil {
			prev()
		}
		wait := st.LastFrame.Add(link.StaleAfter).Sub(now) + time.Millisecond
		if wait < time.Millisecond {
			wait = time.Millisecond
		}
		a.staleCans[id] = c.After(wait, func() {
			a.Store.NotifyTick()
		})
	}
}

// mountPhaseWatcher observes all configured devices' telemetry updates and keeps
// each device's ShownPhase signal synchronized atomically before UI bindings read it.
func (a *App) mountPhaseWatcher(c *ui.Context) {
	ui.Watch(func() uint64 {
		v := a.Store.SettingsVer.Get()
		for _, sd := range a.Store.Settings.Devices {
			v ^= a.Store.Device(sd.ID).Ver.Get()
		}
		return v
	}, func(_, _ uint64) {
		for _, d := range a.devices() {
			a.syncPhaseTracker(c, d)
		}
		if p := a.PageSig.Peek(); p.Kind == PageDevice {
			if _, exists := a.Store.Settings.Device(p.Device); !exists {
				a.PageSig.Set(Page{Kind: PageOverview})
			}
		}
	})
	// Initialize immediately for devices already present when the view mounts.
	for _, d := range a.devices() {
		a.syncPhaseTracker(c, d)
	}
}

// phaseView is a pure, read-only projection of a device's synchronized display phase.
func (a *App) phaseView(c *ui.Context, d dev) uikit.DevicePhaseView {
	d.st.Ver.Get()
	a.Store.TickVer.Get()
	shown := d.st.ShownPhase.Get()
	st := d.st.Status
	// If no phase watcher has initialized this device yet (e.g. brand new device
	// added mid-frame before watcher runs), fall back to st.Phase without side effects.
	if pt, ok := a.phases[d.ID()]; !ok || !pt.initialized {
		shown = st.Phase
	}
	now := a.Store.Now()
	if c != nil {
		now = c.Now()
	}
	return uikit.BuildPhaseView(d.set.Enabled, shown, st, st.Stale(now), d.shortName(), d.set.Name, ErrText(st.Err))
}

// visibleCoverJob returns a device's active cover transfer job only after
// StatusDelay has elapsed (or when chunk progress has already begun), preventing
// instant on-device cover switches from flashing an overlay.
func (a *App) visibleCoverJob(c *ui.Context, deviceID string) *store.CoverJob {
	a.Store.CoverJobVer.Get()
	job := a.Store.CoverJob(deviceID)
	ct, ok := a.coverTrk[deviceID]
	if !ok {
		ct = &coverJobTracker{ver: ui.NewSignal[uint64](0)}
		a.coverTrk[deviceID] = ct
	}
	ct.ver.Get()
	if job == nil {
		if ct.cancel != nil {
			ct.cancel()
			ct.cancel = nil
		}
		ct.coverID = 0
		ct.visible = false
		return nil
	}
	if ct.coverID != job.ID {
		if ct.cancel != nil {
			ct.cancel()
			ct.cancel = nil
		}
		ct.coverID = job.ID
		// If chunks have already started transferring (e.g. screenshot fixture),
		// show immediately; otherwise defer by StatusDelay to avoid flash.
		if job.Done > 0 {
			ct.visible = true
		} else {
			ct.visible = false
			if c != nil {
				targetID := job.ID
				ct.cancel = c.After(uikit.StatusDelay, func() {
					if ct.coverID == targetID {
						ct.visible = true
						ct.ver.Set(ct.ver.Peek() + 1)
					}
				})
			} else {
				ct.visible = true
			}
		}
	}
	if !ct.visible {
		return nil
	}
	return job
}

// deviceAction returns the recovery action for a device's current phase.
func (a *App) deviceAction(d dev, v uikit.DevicePhaseView) func() {
	id := d.ID()
	switch {
	case !d.set.Enabled || v.Phase == link.PhaseOff:
		return func() { a.SetEnabled(id, true) }
	case v.Phase == link.PhaseSleeping || v.Phase == link.PhaseDisconnected:
		return func() {
			if a.Dev != nil {
				a.Dev.Connect(id)
			}
		}
	default:
		return nil
	}
}

// coverBitmap returns the decoded bitmap for cover item it, triggering async
// off-UI-thread disk loading if needed and evicting stale entries cleanly.
func (a *App) coverBitmap(it cover.Item) *ui.Bitmap {
	a.Store.CoverImgVer.Get()
	a.pruneThumbCache()
	data, ok := a.Store.CoverImage(it.ID)
	if !ok && a.Dev != nil {
		if mem := a.Dev.CoverData(it); len(mem) > 0 {
			data, ok = mem, true
		} else {
			a.Dev.LoadCoverData(it)
		}
	}
	if !ok || len(data) == 0 {
		return nil
	}
	if bmp, exists := a.thumbs[it.ID]; exists && a.thumbBytes[it.ID] == len(data) {
		return bmp
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	a.thumbs[it.ID] = bmp
	a.thumbBytes[it.ID] = len(data)
	return bmp
}

func (a *App) pruneThumbCache() {
	if len(a.thumbs) == 0 {
		return
	}
	keep := make(map[int]bool, len(a.Store.Covers))
	for _, it := range a.Store.Covers {
		keep[it.ID] = true
	}
	for id := range a.thumbs {
		if !keep[id] {
			delete(a.thumbs, id)
			delete(a.thumbBytes, id)
		}
	}
}

// Dialog triggers.

func (a *App) openRenameCover(it cover.Item) {
	a.renameDraft.Set(it.Name)
	a.dialogSpecSig.Set(dialogSpec{kind: dialogRenameCover, cover: it})
	a.dialogOpenSig.Set(true)
}

func (a *App) openRemoveCover(it cover.Item) {
	a.dialogSpecSig.Set(dialogSpec{kind: dialogRemoveCover, cover: it, name: it.Name})
	a.dialogOpenSig.Set(true)
}

func (a *App) openRemoveDevice(d dev) {
	a.dialogSpecSig.Set(dialogSpec{kind: dialogRemoveDevice, deviceID: d.ID(), name: d.name()})
	a.dialogOpenSig.Set(true)
}

func (a *App) closeDialog() {
	a.dialogOpenSig.Set(false)
}

// mountDialogs installs the app's modal dialog host using MyGo 1.0 ui.Dialog
// (automatic backdrop scrim, focus trap, Escape dismiss, and focus restore).
func (a *App) mountDialogs() {
	ui.Dialog(a.dialogOpenSig, func(panel ui.Element) {
		panel.Style(
			s.Padding(20),
			s.Radius(theme.RadiusCard),
			s.Background(theme.Ink.Card),
			s.BorderColor(theme.Ink.BorderStrong),
			s.BorderWidth(1),
			s.Width(380),
			s.Gap(14),
		)
		ui.Dynamic(func() {
			spec := a.dialogSpecSig.Get()
			a.LocaleVer.Get()
			switch spec.kind {
			case dialogRenameCover:
				submit := func() {
					name := strings.TrimSpace(a.renameDraft.Peek())
					if name != "" && a.Dev != nil {
						a.Dev.RenameCover(spec.cover.ID, name)
					}
					a.closeDialog()
				}
				ui.Text(locales.RenameTitle()).Style(
					theme.DisplayStyleFor(locales.RenameTitle(), 16),
					s.TextColor(theme.Ink.Text),
				)
				uikit.TextField(a.renameDraft, locales.RenamePlaceholder(), submit, s.Width(s.Fill)).AutoFocus()
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.MarginTop(4)).Children(func() {
					uikit.Button(locales.Cancel(), uikit.BtnSecondary, nil, a.closeDialog)
					uikit.Button(locales.Save(), uikit.BtnPrimary, nil, submit)
				})

			case dialogRemoveCover:
				title := locales.ConfirmRemove(spec.name)
				ui.Text(title).Style(theme.DisplayStyleFor(title, 16), s.TextColor(theme.Ink.Text))
				ui.Text(locales.RemoveCoverBody()).Style(uikit.StHelpText)
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.MarginTop(4)).Children(func() {
					uikit.Button(locales.Cancel(), uikit.BtnSecondary, nil, a.closeDialog)
					uikit.Button(locales.Remove(), uikit.BtnDangerSolid, nil, func() {
						if a.Dev != nil {
							a.Dev.RemoveCover(spec.cover.ID)
						}
						a.closeDialog()
					})
				})

			case dialogRemoveDevice:
				title := locales.ConfirmRemove(spec.name)
				ui.Text(title).Style(theme.DisplayStyleFor(title, 16), s.TextColor(theme.Ink.Text))
				ui.Text(locales.RemoveDeviceBody()).Style(uikit.StHelpText)
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.MarginTop(4)).Children(func() {
					uikit.Button(locales.Cancel(), uikit.BtnSecondary, nil, a.closeDialog)
					uikit.Button(locales.Remove(), uikit.BtnDangerSolid, nil, func() {
						a.RemoveDeviceByID(spec.deviceID)
						a.closeDialog()
					})
				})
			}
		})
	})
}

// mountToast renders the auto-dismissing bottom notice pill with smooth enter/exit motion.
func (a *App) mountToast(c *ui.Context) {
	ui.Effect(func() {
		a.Store.NoticeVer.Get()
		n := a.Store.Notice
		if n == nil || n.At.Equal(a.toastAt) {
			return
		}
		a.toastAt = n.At
		if a.toastCancel != nil {
			a.toastCancel()
			a.toastCancel = nil
		}
		if c != nil {
			at := n.At
			a.toastCancel = c.After(4*time.Second, func() {
				if a.Store.Notice != nil && a.Store.Notice.At.Equal(at) {
					a.Store.ClearNotice()
				}
			})
		}
	})

	ui.Show(func() bool {
		a.Store.NoticeVer.Get()
		return a.Store.Notice != nil
	}, func() {
		ui.Row().Style(
			s.Position(s.Absolute),
			s.Bottom(20),
			s.Left(0),
			s.Right(0),
			s.Justify(s.Center),
			s.ZIndex(40),
			uikit.ToastPhases,
			ui.Animate(&uikit.ToastTransition),
		).Children(func() {
			ui.Dynamic(func() {
				a.Store.NoticeVer.Get()
				a.LocaleVer.Get()
				n := a.Store.Notice
				if n == nil {
					return
				}
				isErr := n.Err != nil
				dotTone := uikit.ToneSuccess
				if isErr {
					dotTone = uikit.ToneDanger
				} else if n.Kind == store.NoticeCoverCanceled {
					dotTone = uikit.ToneMuted
				}
				ui.Row().Style(
					s.Padding(9, 14),
					s.Gap(8),
					s.Radius(theme.RadiusFull),
					s.Background(theme.Ink.Card),
					s.BorderColor(theme.Ink.BorderStrong),
					s.BorderWidth(1),
					s.Align(s.Center),
					s.MaxWidth(520),
				).Children(func() {
					uikit.StatusDot(dotTone, false)
					ui.Text(NoticeText(n)).Style(
						s.FontSize(12.5),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.Text),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				})
			})
		})
	})
}

// View mounts the main desktop window view once (MyGo 1.0 retained engine).
func (a *App) View() {
	c := ui.Current()
	a.winCtx = c
	ui.OnCleanup(func() {
		if a.winCtx == c {
			a.winCtx = nil
		}
	})
	ui.Effect(func() {
		theme.Apply(c, a.ActiveThemeMode())
	})
	a.mountPhaseWatcher(c)
	a.mountWindowShell(c)
	a.mountDialogs()
}

// Panel mounts the menu bar dropdown flyout view once (MyGo 1.0 retained engine).
func (a *App) Panel() {
	c := ui.Current()
	ui.Effect(func() {
		theme.Apply(c, a.ActiveThemeMode())
	})
	a.mountPhaseWatcher(c)
	a.mountPanelView(c)
}

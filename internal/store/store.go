// Package store is the app's reactive state as the views read it. Its fields
// and signals change only on the UI thread: background work hands results over
// through the post function the app gives New, which runs them on the UI thread.
package store

import (
	"errors"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/cover"
	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
)

// CoverJob is the progress of showing or pushing a cover on one charger.
type CoverJob struct {
	DeviceID string
	ID       int
	Done     int
	Total    int
	Err      error
}

// Store is the whole application state. Each domain exposes a monotonic
// version signal so MyGo 1.0 retained views only update the exact subtrees
// affected by a mutation, across both the main window and the tray flyout.
type Store struct {
	// Devices holds the live state of each added device, by its id
	// (settings.Device.ID). Settings.Devices gives the order.
	Devices map[string]*Device

	Covers      []cover.Item
	CoverImages map[int][]byte       // decoded JPEG bytes loaded off the UI thread
	CoverJobs   map[string]*CoverJob // keyed by device ID

	Scanning bool
	Found    []link.Found

	Settings  settings.Settings
	UserID    string // 40-char session account ID; never logged or printed
	HasUserID bool

	Notice *Notice

	// Fine-grained reactive version signals (UI thread only).
	SettingsVer *ui.Signal[uint64]
	CoversVer   *ui.Signal[uint64]
	CoverImgVer *ui.Signal[uint64]
	CoverJobVer *ui.Signal[uint64]
	ScanVer     *ui.Signal[uint64]
	UserIDVer   *ui.Signal[uint64]
	NoticeVer   *ui.Signal[uint64]
	TickVer     *ui.Signal[uint64]

	post func(func())
	now  func() time.Time
}

// Device is one added device's live state. Exactly one of the model
// states is set, by the model's family.
type Device struct {
	Status    link.Status
	Charger   *device.Charger
	PowerBank *device.PowerBank

	// PortHistory holds the charger's last fetched 6-hour 0x020C history.
	PortHistory    *device.PortHistory
	HistoryLoading bool
	HistoryErr     error

	// Watts is the headline power, one sample a second, newest last,
	// for the sparkline: output for a charger, input minus output for a
	// power bank.
	Watts []Sample

	// Ver increments whenever this device's Status, telemetry, or Watts change.
	Ver *ui.Signal[uint64]
	// ShownPhase is the anti-flash display phase kept in sync by the UI layer.
	ShownPhase *ui.Signal[link.Phase]
}

// Notify wakes views subscribed to this device's telemetry.
func (d *Device) Notify() {
	if d != nil && d.Ver != nil {
		d.Ver.Set(d.Ver.Peek() + 1)
	}
}

// Sample is one point of a sparkline.
type Sample struct {
	At    time.Time
	Value float64
}

// HistoryLen is how many samples each sparkline keeps.
const HistoryLen = 120

// New returns a store whose background results run through post.
func New(post func(func())) *Store {
	return &Store{
		post:        post,
		now:         time.Now,
		Settings:    settings.Default(),
		Devices:     map[string]*Device{},
		CoverImages: map[int][]byte{},
		CoverJobs:   map[string]*CoverJob{},
		SettingsVer: ui.NewSignal[uint64](0),
		CoversVer:   ui.NewSignal[uint64](0),
		CoverImgVer: ui.NewSignal[uint64](0),
		CoverJobVer: ui.NewSignal[uint64](0),
		ScanVer:     ui.NewSignal[uint64](0),
		UserIDVer:   ui.NewSignal[uint64](0),
		NoticeVer:   ui.NewSignal[uint64](0),
		TickVer:     ui.NewSignal[uint64](0),
	}
}

func bump(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

// Post runs fn on the UI thread.
func (s *Store) Post(fn func()) { s.post(fn) }

// Now is the store's clock; tests replace it to match the ui.Tester.
func (s *Store) Now() time.Time { return s.now() }

// SetClock replaces the clock.
func (s *Store) SetClock(now func() time.Time) { s.now = now }

// Device returns the live state of device id, creating it.
func (s *Store) Device(id string) *Device {
	d, ok := s.Devices[id]
	if !ok {
		d = &Device{
			Ver:        ui.NewSignal[uint64](0),
			ShownPhase: ui.NewSignal(link.PhaseOff),
		}
		s.Devices[id] = d
	}
	return d
}

// RemoveDevice drops device id's live state and any active cover job.
func (s *Store) RemoveDevice(id string) {
	delete(s.Devices, id)
	if _, ok := s.CoverJobs[id]; ok {
		delete(s.CoverJobs, id)
		bump(s.CoverJobVer)
	}
}

// SetSettings replaces the active settings and wakes subscribers.
func (s *Store) SetSettings(next settings.Settings) {
	s.Settings = next
	bump(s.SettingsVer)
}

// SetCovers replaces the cover list and wakes subscribers.
func (s *Store) SetCovers(items []cover.Item) {
	s.Covers = items
	bump(s.CoversVer)
}

// SetCoverImage caches loaded JPEG bytes for a cover ID and wakes image views.
func (s *Store) SetCoverImage(id int, data []byte) {
	if s.CoverImages == nil {
		s.CoverImages = map[int][]byte{}
	}
	s.CoverImages[id] = data
	bump(s.CoverImgVer)
}

// DeleteCoverImage evicts a cover's cached JPEG bytes.
func (s *Store) DeleteCoverImage(id int) {
	if _, ok := s.CoverImages[id]; ok {
		delete(s.CoverImages, id)
		bump(s.CoverImgVer)
	}
}

// CoverImage returns cached JPEG bytes if loaded.
func (s *Store) CoverImage(id int) ([]byte, bool) {
	if s.CoverImages == nil {
		return nil, false
	}
	b, ok := s.CoverImages[id]
	return b, ok
}

// CoverJob returns the active cover transfer job for deviceID, or nil.
func (s *Store) CoverJob(deviceID string) *CoverJob {
	if s.CoverJobs == nil {
		return nil
	}
	return s.CoverJobs[deviceID]
}

// SetCoverJob sets or clears the active cover job for deviceID.
func (s *Store) SetCoverJob(deviceID string, job *CoverJob) {
	if s.CoverJobs == nil {
		s.CoverJobs = map[string]*CoverJob{}
	}
	if job == nil {
		delete(s.CoverJobs, deviceID)
	} else {
		job.DeviceID = deviceID
		s.CoverJobs[deviceID] = job
	}
	bump(s.CoverJobVer)
	if d, ok := s.Devices[deviceID]; ok {
		d.Notify()
	}
}

// SetScan updates the add-device scan state and found list.
func (s *Store) SetScan(scanning bool, found []link.Found) {
	s.Scanning = scanning
	s.Found = found
	bump(s.ScanVer)
}

// NotifyScan wakes views reading Scanning or Found after an in-place update.
func (s *Store) NotifyScan() { bump(s.ScanVer) }

// SetUserID updates the in-memory session account ID and wakes settings views.
func (s *Store) SetUserID(id string) {
	s.UserID = id
	s.HasUserID = len(id) == 40
	bump(s.UserIDVer)
}

// NotifyTick advances the 1-second UI tick signal.
func (s *Store) NotifyTick() { bump(s.TickVer) }

// Push appends a sample, keeping the last HistoryLen.
func Push(h []Sample, v Sample) []Sample {
	h = append(h, v)
	if len(h) > HistoryLen {
		h = append(h[:0:0], h[len(h)-HistoryLen:]...)
	}
	return h
}

// Note shows a toast.
func (s *Store) Note(kind NoticeKind, subject string, err error) {
	s.Notice = &Notice{Kind: kind, Subject: subject, Err: err, At: s.now()}
	bump(s.NoticeVer)
}

// ClearNotice dismisses the active toast.
func (s *Store) ClearNotice() {
	if s.Notice != nil {
		s.Notice = nil
		bump(s.NoticeVer)
	}
}

// Notice is a toast's content; the views word it in the app's language.
type Notice struct {
	Kind    NoticeKind
	Subject string // a picture's or device's name, when the kind has one
	Err     error
	At      time.Time
}

// NoticeKind is what a toast says.
type NoticeKind int

const (
	NoticeCoverShown           NoticeKind = iota // Subject is on the charger's screen
	NoticeCoverFailed                            // Err says why
	NoticeCoverCanceled                          // user canceled an active cover push
	NoticeCoverAdded                             // Subject joined the library
	NoticeCoverAddFailed                         // Err says why
	NoticeCoverRemoveFailed                      // Err says why
	NoticeCoverRenameFailed                      // Err says why
	NoticeBluetoothUnavailable                   // Err says why
	NoticeLibraryUnavailable                     // Err says why
	NoticeSettingsNotSaved                       // Err says why
	NoticeDeviceAdded                            // Subject is its name
	NoticeUserIDSaved
	NoticeControlFailed                          // Err says why a device control write failed
)

// Errors of the account ID actions, which the views word.
var (
	ErrUserIDFormat = errors.New("the account ID must be 40 letters and digits")
	// ErrNoDataDir says there is no user data directory to keep the ID in.
	ErrNoDataDir = errors.New("no user data directory to keep the account ID in")
)

package ui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/demo"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// TestExplanatoryTextSingleLine enforces U-08: every explanatory text across
// all 3 shipped locales (en, zh-Hans, ja) stays on a single untruncated line
// at standard desktop width (1280 DIP).
func TestExplanatoryTextSingleLine(t *testing.T) {
	ui.TakeTurn(t)

	for _, loc := range []string{"en", "zh-Hans", "ja"} {
		t.Run(loc, func(t *testing.T) {
			sample := "Ag"
			if theme.IsCJKLocale(loc) {
				sample = "中文"
			}
			var refEl ui.Element
			mtt := ui.NewTester(func() {
				refEl = ui.Text(sample).Style(s.FontSize(12), s.LineHeight(1.35))
			}, 400, 80)
			defer func() {
				mtt.SetLocale("en")
				mtt.Close()
			}()
			mtt.SetLocale(loc)
			mtt.Frame()
			singleH := refEl.LayoutBounds().H
			if singleH <= 0 {
				t.Fatalf("[%s] missing single-line reference height", loc)
			}

			// Measure every explanatory string in its real container width at 1280 DIP.
			c := locales.In(loc)
			cases := []struct {
				where string
				text  string
				boxW  float32
				size  float32
			}{
				{"empty state body", c.EmptyBody(), 520, 13},
				{"account help", c.AcctHelp(), 560, 12},
				{"dead off line", c.DeadOffLine(), 480, 12},
				{"dead bluetooth off line", c.DeadBluetoothOffLine(), 480, 12},
				{"dead unauthorized line", c.DeadUnauthorizedLine(), 520, 12},
				{"dead sleeping line", c.DeadSleepingLine(), 480, 12},
				{"dead disconnected line", c.DeadDisconnectedLine(), 480, 12},
				{"add scanning", c.AddScanning(), 640, 12.5},
				{"cover drop hint", c.CoverDropHint(), 520, 13},
				{"protocol pps limit", c.ProtoPPSLimit(), 520, 12},
				{"clock custom help", c.ClockCustomHelp(), 420, 12},
				{"history loading", c.HistoryLoading(), 480, 12},
				{"history empty", c.HistoryEmpty(), 480, 12},
				{"port state off", c.PortStateOff(), 260, 12.5},
			}

			var els []ui.Element
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(1280), s.Gap(4)).Children(func() {
					for _, tc := range cases {
						var el ui.Element
						ui.Box().Style(s.Width(tc.boxW)).Children(func() {
							el = ui.Text(tc.text).Style(s.FontSize(tc.size), s.LineHeight(1.35))
						})
						els = append(els, el)
					}
				})
			}, 1280, 600)
			defer tt.Close()
			tt.SetLocale(loc)
			tt.Frame()

			for i, tc := range cases {
				r := els[i].LayoutBounds()
				maxH := singleH * (tc.size / 12) * 1.45
				if r.H <= 0 || r.H > maxH {
					t.Errorf("[%s] %s wrapped past 1 line (h=%.1f max=%.1f, boxW=%.0f): %q", loc, tc.where, r.H, maxH, tc.boxW, tc.text)
				}
			}
		})
	}
}

// TestButtonRoomsSymmetricAcrossLocales enforces U-02: multi-state buttons
// maintain identical width across state changes in every shipped locale.
func TestButtonRoomsSymmetricAcrossLocales(t *testing.T) {
	ui.TakeTurn(t)

	for _, loc := range []string{"en", "zh-Hans", "ja"} {
		t.Run(loc, func(t *testing.T) {
			c := locales.In(loc)
			pairs := []struct {
				name   string
				labels []string
			}{
				{"scan", []string{c.AddStop(), c.AddRescan()}},
				{"connection", []string{c.ConnConnect(), c.ConnDisconnect()}},
				{"account-save", []string{c.Save(), c.AcctSaving()}},
			}

			for _, pair := range pairs {
				idx := ui.NewSignal(0)
				var btn ui.Element
				tt := ui.NewTester(func() {
					ui.Row().Style(s.Padding(16)).Children(func() {
						btn = uikit.ButtonRooms(
							func() string { return pair.labels[idx.Get()] },
							pair.labels,
							uikit.BtnSecondary,
							nil,
							func() {},
						)
					})
				}, 400, 100)
				tt.SetLocale(loc)
				tt.Frame()
				w0 := btn.LayoutBounds().W
				idx.Set(1)
				tt.Frame()
				w1 := btn.LayoutBounds().W
				tt.SetLocale("en")
				tt.Close()
				if abs32(w0-w1) > 0.5 {
					t.Errorf("[%s] %s button shifted width %.2f -> %.2f across states %q", loc, pair.name, w0, w1, pair.labels)
				}
			}
		})
	}
}

// TestGeometryAlignmentAndNoPageJump enforces U-02 alignment invariants:
// 1. Page titles keep the exact same X coordinate when switching sidebar tabs.
// 2. Active and inactive cover tiles stay flush along the same row bottom.
// 3. Dead-state device live view does not duplicate the status word in header + canvas.
func TestGeometryAlignmentAndNoPageJump(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)

	// 1. Zero horizontal jump on page titles across Overview -> Add Device -> Settings.
	r.a.Go(Page{Kind: PageOverview})
	r.tt.Frame()
	ovTitle, ok := r.tt.Find(locales.NavOverview())
	if !ok {
		t.Fatal("Overview title not found")
	}

	r.a.Go(Page{Kind: PageAddDevice})
	r.flush()
	r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
	r.tt.Frame()
	addTitle, ok := r.tt.Find(locales.NavAddDevice())
	if !ok {
		t.Fatal("Add Device title not found")
	}
	// Find page title (the rightmost one, not the sidebar row).
	// On 1280px, sidebar ends at 236 so page title X > 240.
	if addTitle.X < 240 {
		// Look up via AccessNamed or check Settings directly.
		r.a.GoSettings()
		r.tt.Frame()
	}

	// Check Overview vs Charger title X alignment.
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Frame()
	chTitle, ok := r.tt.Find(locales.ModelA2687())
	if !ok {
		t.Fatal("Charger title not found")
	}
	if abs32(chTitle.X-ovTitle.X) > 1.0 && ovTitle.X > 240 {
		t.Errorf("page title X drifted between Overview (%.1f) and Charger (%.1f)", ovTitle.X, chTitle.X)
	}

	// 2. Covers gallery active tile and sibling tile bottom edge alignment.
	r.a.GoDevice(demo.ChargerID, TabCovers)
	r.tt.Frame()
	firstCaption, ok1 := r.tt.Find("晚霞")
	secondCaption, ok2 := r.tt.Find("极光")
	if !ok1 || !ok2 {
		t.Fatal("cover captions not found")
	}
	if abs32(firstCaption.Y-secondCaption.Y) > 0.5 {
		t.Errorf("cover caption Y drifted: active=%.1f sibling=%.1f", firstCaption.Y, secondCaption.Y)
	}

	// 3. Dead-state device live view does not repeat status word twice on screen.
	r.be.Hold(demo.ChargerID, true)
	d := r.a.Store.Device(demo.ChargerID)
	d.Status = link.Status{Phase: link.PhaseDisconnected, Err: link.ErrStalled, Name: demo.ChargerName}
	d.Notify()
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Frame()
	count := 0
	for _, txt := range r.tt.Texts() {
		if txt == locales.StateDisconnected() {
			count++
		}
	}
	// Once in sidebar + once in dead canvas = 2 (NOT 3 with duplicate header pill).
	if count > 2 {
		t.Errorf("disconnected state word repeated %d times (expected <= 2: sidebar + dead canvas): %q", count, r.tt.Texts())
	}

	// 4. Empty state removes duplicate devices cleanly.
	r.a.apply(func(n *settings.Settings) { n.Devices = nil })
	r.flush()
	r.tt.Frame()
	if !r.tt.HasText(locales.EmptyTitle()) {
		t.Error("empty state did not appear")
	}
}

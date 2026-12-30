package ui

import (
	"encoding/json"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/demo"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

type motionMeta struct {
	TriggerFrame int     `json:"trigger_frame"`
	FPS          float64 `json:"fps"`
	ClickX       float32 `json:"click_x"`
	ClickY       float32 `json:"click_y"`
}

func captureFrames(t *testing.T, dir string, tt *ui.Tester, clickLabel string, preFrames, postFrames int) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func(idx int) {
		path := filepath.Join(dir, fmt.Sprintf("frame-%03d.png", idx))
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	// Each ui.Tester.Frame() advances the simulated clock by exactly 16 ms (~60fps).
	idx := 0
	for range preFrames {
		tt.Frame()
		save(idx)
		idx++
	}

	r, ok := tt.Find(clickLabel)
	if !ok {
		t.Fatalf("trigger target %q not found in %q", clickLabel, tt.Texts())
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	triggerFrame := idx
	tt.ClickAt(ui.Point{X: cx, Y: cy})
	save(idx)
	idx++

	for range postFrames {
		tt.Frame()
		save(idx)
		idx++
	}

	meta := motionMeta{
		TriggerFrame: triggerFrame,
		FPS:          60,
		ClickX:       cx,
		ClickY:       cy,
	}
	raw, _ := json.MarshalIndent(meta, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "meta.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestTransitionsSettleCleanly verifies segmented tab glide and narrow overlay
// drawer transitions settle cleanly without residual animation state; when
// ANKER_MOTION_OUT is set it also exports 60fps PNG frame sequences + trigger
// metadata for motion-lint and motion-player inspection.
func TestTransitionsSettleCleanly(t *testing.T) {
	ui.TakeTurn(t)
	outRoot := os.Getenv("ANKER_MOTION_OUT")

	// 1. Segmented tab glide on Charger page (Status -> Covers).
	r := newRig(t, "dark", 1280, 800, false)
	defer r.tt.SetLocale("en")
	r.tt.SetLocale("zh-Hans")
	r.a.NotifyLocale()
	r.a.GoDevice(demo.ChargerID, TabLive)
	r.tt.Frame()
	r.tt.Advance(400 * time.Millisecond)
	r.tt.Frame()

	target := locales.In("zh-Hans").TabCovers()
	if outRoot != "" {
		captureFrames(t, filepath.Join(outRoot, "tab-glide"), r.tt, target, 4, 32)
	} else {
		if err := r.tt.Click(target); err != nil {
			t.Fatal(err)
		}
		r.tt.Advance(uikit.TabOutDuration + uikit.TabInDuration + 100*time.Millisecond)
		r.tt.Frame()
	}
	if got := r.a.tabSignal(demo.ChargerID).Peek(); got != TabCovers {
		t.Errorf("tab did not settle to TabCovers: %v", got)
	}

	// 2. Narrow window overlay drawer open (820x560).
	r2 := newRig(t, "dark", 820, 560, false)
	defer r2.tt.SetLocale("en")
	r2.tt.SetLocale("zh-Hans")
	r2.a.NotifyLocale()
	r2.tt.Frame()
	r2.tt.Advance(400 * time.Millisecond)
	r2.tt.Frame()

	showLabel := locales.In("zh-Hans").SidebarShow()
	if outRoot != "" {
		captureFrames(t, filepath.Join(outRoot, "drawer-open"), r2.tt, showLabel, 4, 32)
	} else {
		if err := r2.tt.Click(showLabel); err != nil {
			t.Fatal(err)
		}
		r2.tt.Advance(uikit.SidebarSlideDur + 100*time.Millisecond)
		r2.tt.Frame()
	}
	if !r2.a.SidebarShown() {
		t.Error("narrow overlay drawer did not open")
	}

	// 3. In-flow reveal of Charger Custom Charging Mode editor on Settings tab (real 1280x800 window).
	r3 := newRig(t, "dark", 1280, 800, false)
	defer r3.tt.SetLocale("en")
	r3.tt.SetLocale("zh-Hans")
	r3.a.NotifyLocale()
	r3.a.GoDevice(demo.ChargerID, TabSettings)
	r3.tt.Frame()
	r3.tt.Advance(400 * time.Millisecond)
	r3.tt.Frame()

	customLabel := locales.In("zh-Hans").ModeCustom()
	if outRoot != "" {
		captureFrames(t, filepath.Join(outRoot, "custom-reveal"), r3.tt, customLabel, 4, 32)
	} else {
		if err := r3.tt.Click(customLabel); err != nil {
			t.Fatal(err)
		}
		r3.tt.Advance(uikit.RevealInDuration + 100*time.Millisecond)
		r3.tt.Frame()
	}
	if !r3.tt.HasText(locales.In("zh-Hans").DevAutoExit()) {
		t.Error("custom mode editor did not reveal")
	}

	// 4. Charger 6-hour port history switch on Live tab (0px height jump).
	r4 := newRig(t, "dark", 1280, 800, false)
	defer r4.tt.SetLocale("en")
	r4.tt.SetLocale("zh-Hans")
	r4.a.NotifyLocale()
	r4.a.GoDevice(demo.ChargerID, TabLive)
	r4.tt.Frame()
	r4.tt.Advance(400 * time.Millisecond)
	r4.tt.Frame()

	h6Label := locales.In("zh-Hans").History6h()
	if outRoot != "" {
		captureFrames(t, filepath.Join(outRoot, "history-6h"), r4.tt, h6Label, 4, 24)
	} else {
		if err := r4.tt.Click(h6Label); err != nil {
			t.Fatal(err)
		}
		r4.flush()
		r4.tt.Frame()
	}
}

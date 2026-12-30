package ui

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/demo"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

type frameSnap struct {
	texts  []string
	rects  map[string]ui.Rect
	pixels [sha256.Size]byte
}

func snapFrame(tt *ui.Tester) frameSnap {
	s := frameSnap{texts: tt.Texts(), rects: map[string]ui.Rect{}}
	for _, x := range s.texts {
		if r, ok := tt.Find(x); ok {
			s.rects[x] = r
		}
	}
	s.pixels = sha256.Sum256(tt.Image().Pix)
	return s
}

func (a frameSnap) differs(b frameSnap) string {
	if x, y := strings.Join(a.texts, "\x00"), strings.Join(b.texts, "\x00"); x != y {
		gone, came := textDiff(a.texts, b.texts)
		return fmt.Sprintf("texts: %q gone, %q new", gone, came)
	}
	for text, r := range a.rects {
		o := b.rects[text]
		if abs32(r.X-o.X) > 0.5 || abs32(r.Y-o.Y) > 0.5 || abs32(r.W-o.W) > 0.5 || abs32(r.H-o.H) > 0.5 {
			return fmt.Sprintf("box of %q: %v vs %v", text, r, o)
		}
	}
	if a.pixels != b.pixels {
		return "pixels (control greyed, dimmed or moved without text change)"
	}
	return ""
}

func textDiff(a, b []string) (gone, came []string) {
	count := map[string]int{}
	for _, x := range a {
		count[x]++
	}
	for _, x := range b {
		count[x]--
	}
	for x, n := range count {
		for ; n > 0; n-- {
			gone = append(gone, x)
		}
		for ; n < 0; n++ {
			came = append(came, x)
		}
	}
	sort.Strings(gone)
	sort.Strings(came)
	return gone, came
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// noFlash clicks click and runs answer immediately. The intermediate frame
// rendered on click must match either the frame before click or after answer
// (ignoring expected hover/focus transitions if text & layout stay identical).
func noFlash(t *testing.T, tt *ui.Tester, click string, answer func()) (before, mid, after frameSnap) {
	t.Helper()
	if r, ok := tt.Find(click); ok {
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	tt.Frame()
	before = snapFrame(tt)
	if err := tt.Click(click); err != nil {
		t.Fatal(err)
	}
	mid = snapFrame(tt)
	answer()
	tt.Frame()
	after = snapFrame(tt)
	// Check text & layout stability (allow focus ring / button press paint diffs only when texts and rects match).
	sameTextRects := func(x, y frameSnap) string {
		if strings.Join(x.texts, "\x00") != strings.Join(y.texts, "\x00") {
			gone, came := textDiff(x.texts, y.texts)
			return fmt.Sprintf("texts: %q gone, %q new", gone, came)
		}
		for text, r := range x.rects {
			o := y.rects[text]
			if abs32(r.X-o.X) > 0.5 || abs32(r.Y-o.Y) > 0.5 || abs32(r.W-o.W) > 0.5 || abs32(r.H-o.H) > 0.5 {
				return fmt.Sprintf("box of %q: %v vs %v", text, r, o)
			}
		}
		return ""
	}
	d1, d2 := sameTextRects(mid, before), sameTextRects(mid, after)
	if d1 != "" && d2 != "" {
		t.Errorf("clicking %q flashes: mid frame differs from before (%s) and after (%s)", click, d1, d2)
	}
	return before, mid, after
}

func TestRescanDoesNotFlash(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.a.Go(Page{Kind: PageAddDevice})
	r.flush()
	r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
	r.tt.Frame()
	if err := r.tt.Click(locales.AddStop()); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	r.want(t, locales.AddStopped(), demo.OtherChargerName)
	// Scanning again keeps the rows until new finds settle.
	_, mid, _ := noFlash(t, r.tt, locales.AddRescan(), r.flush)
	if !strings.Contains(strings.Join(mid.texts, "\n"), demo.OtherChargerName) {
		t.Errorf("rescan dropped prior rows before finds arrived: %q", mid.texts)
	}
	r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
	r.tt.Frame()
	r.want(t, locales.AddScanning(), demo.UnknownName)
}

func TestSelectingACoverDoesNotFlash(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.a.GoDevice(demo.ChargerID, TabCovers)
	r.tt.Frame()
	d, _ := r.a.device(demo.ChargerID)
	name := r.a.Store.Covers[3].Name
	noFlash(t, r.tt, name, r.flush)
	if cur, ok := r.a.currentCover(d); !ok || cur.Name != name {
		t.Fatalf("charger shows %q, not %q", cur.Name, name)
	}
	// Cover outside the charger's 4 cached slots pushes chunks after StatusDelay.
	far := r.a.Store.Covers[5]
	if err := r.tt.Click(far.Name); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	if r.tt.HasText(locales.CoverSending()) {
		t.Error("cover push overlay flashed before StatusDelay")
	}
	r.tt.Advance(uikit.StatusDelay + 16*time.Millisecond)
	r.tt.Frame()
	r.want(t, locales.CoverSending())
	r.flush()
	r.tt.Frame()
	if cur, _ := r.a.currentCover(d); cur.ID != far.ID {
		t.Errorf("after push charger shows %q", cur.Name)
	}
}

func TestGeneratingTheAccountIDDoesNotFlash(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 1200, false)
	r.a.GoSettings()
	r.a.Store.SetUserID("")
	r.tt.Frame()
	noFlash(t, r.tt, locales.AcctGenerateShort(), r.flush)
	r.want(t, locales.AcctGenerated(), locales.AcctSaved())
}

func TestReconnectDoesNotFlash(t *testing.T) {
	ui.TakeTurn(t)
	r := newRig(t, "dark", 1280, 800, false)
	r.a.GoDevice(demo.ChargerID, TabSettings)
	r.tt.Frame()
	if err := r.tt.Click(locales.ConnDisconnect()); err != nil {
		t.Fatal(err)
	}
	r.tt.Frame()
	r.want(t, locales.StateDisconnected())
	noFlash(t, r.tt, locales.ConnConnect(), r.flush)
	r.want(t, locales.StateConnected())
}

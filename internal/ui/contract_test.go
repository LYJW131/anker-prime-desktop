package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/LYJW131/anker-prime-desktop/internal/demo"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

func TestTrayTitleKeepsItsWidth(t *testing.T) {
	s := store.New(func(fn func()) { fn() })
	be := demo.New()
	be.Instant = true
	be.Start(s)

	refs := []string{
		ref(demo.PowerBankID, "battery"),
		ref(demo.ChargerID, "total"),
		ref(demo.PowerBankID, "flow"),
		ref(demo.PowerBankID, "temp"),
		ref(demo.PowerBankID, "time_to_full"),
		ref(demo.ChargerID, "c3"),
		ref(demo.PowerBankID, "input"),
	}
	now := s.Now()
	wide := TrayTitle(s, refs, now)
	pct := 7.0
	s.Device(demo.PowerBankID).PowerBank.BatteryPercent = &pct
	low := TrayTitle(s, refs, now)
	s.Device(demo.ChargerID).Status.Phase = link.PhaseDisconnected
	s.Device(demo.PowerBankID).Status.Phase = link.PhaseDisconnected
	off := TrayTitle(s, refs, now)

	n := utf8.RuneCountInString(wide)
	if utf8.RuneCountInString(low) != n || utf8.RuneCountInString(off) != n {
		t.Errorf("title widths differ:\n%q\n%q\n%q", wide, low, off)
	}
	if !strings.Contains(off, figDash) {
		t.Errorf("an offline title %q shows numbers", off)
	}
	if got := EffectiveFields(&s.Settings); !slices.Equal(got, []string{ref(demo.ChargerID, "total"), ref(demo.PowerBankID, "battery")}) {
		t.Errorf("default fields %q", got)
	}
	if FieldText(s, ref("gone", "total"), now) != "" {
		t.Error("a device not added has a value")
	}
}

func TestErrorsAndNoticesAreWorded(t *testing.T) {
	cases := map[string]string{
		ErrText(link.ErrStalled):                                                            locales.ErrStalled(),
		ErrText(&link.HandshakeError{Err: link.ErrNoResponse}):                              locales.ErrHandshake(locales.ErrNoResponse()),
		ErrText(&link.CoverRejectedError{Command: 0x21F, Result: 1}):                        locales.ErrCoverRejected("0x021F", "0x01"),
		ErrText(&link.CoverChunkMismatchError{Got: 8, Want: 10}):                            locales.ErrCoverChunkLost(),
		ErrText(errors.New("odd")):                                                          "odd",
		NoticeText(&store.Notice{Kind: store.NoticeCoverFailed, Err: link.ErrNotConnected}): locales.ReasonJoin(locales.NoticeCoverFailed(), locales.ErrNotConnected()),
		NoticeText(&store.Notice{Kind: store.NoticeCoverShown, Subject: "A"}):               locales.NoticeCoverShown("A"),
		NoticeText(&store.Notice{Kind: store.NoticeCoverCanceled}):                          locales.NoticeCoverCanceled(),
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	if locales.In("zh-Hans").NavAddDevice() != "添加设备" || locales.In("ja").NavSettings() != "設定" {
		t.Error("the translations are not linked")
	}
}

func TestCatalogsAreComplete(t *testing.T) {
	read := func(name string) map[string]any {
		data, err := os.ReadFile(filepath.Join("..", "..", "locales", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]any{}
		if err := json.Unmarshal(data, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	en := read("en")
	for _, lang := range []string{"zh-Hans", "ja"} {
		tr := read(lang)
		for key := range en {
			if strings.HasPrefix(key, "@") {
				continue
			}
			if _, ok := tr[key]; !ok {
				t.Errorf("%s lacks %s", lang, key)
			}
		}
	}
}

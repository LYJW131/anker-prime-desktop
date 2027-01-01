package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// DevicePhaseView summarizes a device's connection state so Overview, Device
// Live, and Menu Bar Panel render identical words, tones, and recovery actions.
type DevicePhaseView struct {
	Phase      link.Phase
	Word       string
	Tone       Tone
	Icon       *ui.SVG
	Pulse      bool
	Live       bool
	Dead       bool
	Title      string
	Subtitle   string
	ErrDetail  string
	ActionText string
	ShortAct   string // compact action label for Overview & Panel
}

// FamilyIcon returns the restrained monochrome vector glyph for a device family.
func FamilyIcon(f model.Family) *ui.SVG {
	if f == model.FamilyPowerBank {
		return theme.IcPowerBank
	}
	return theme.IcCharger
}

// BuildPhaseView computes unified display copy, tone, and recovery action for a
// device connection state (obeys U-07/U-08: platform-neutral, zero repetition).
func BuildPhaseView(enabled bool, phase link.Phase, st link.Status, stale bool, shortName, serial, errText string) DevicePhaseView {
	if !enabled {
		return DevicePhaseView{
			Phase:      link.PhaseOff,
			Word:       locales.StateOff(),
			Tone:       ToneMuted,
			Dead:       true,
			Title:      locales.DeadOffTitle(shortName),
			Subtitle:   locales.DeadOffLine(),
			ActionText: locales.DeadTurnOn(),
			ShortAct:   locales.DeadTurnOn(),
		}
	}
	noData := st.LastFrame.IsZero()
	v := DevicePhaseView{Phase: phase, Dead: noData}
	switch phase {
	case link.PhaseOff:
		v.Word, v.Tone, v.Dead = locales.StateOff(), ToneMuted, true
		v.Title, v.Subtitle = locales.DeadOffTitle(shortName), locales.DeadOffLine()
		v.ActionText, v.ShortAct = locales.DeadTurnOn(), locales.DeadTurnOn()
	case link.PhaseBluetoothOff:
		v.Word, v.Tone, v.Icon, v.Dead = locales.StateBluetoothOff(), ToneDanger, theme.IcBluetooth, true
		v.Title, v.Subtitle = locales.StateBluetoothOff(), locales.DeadBluetoothOffLine()
	case link.PhaseUnauthorized:
		v.Word, v.Tone, v.Icon, v.Dead = locales.StateUnauthorized(), ToneDanger, theme.IcCross, true
		v.Title, v.Subtitle = locales.StateUnauthorized(), locales.DeadUnauthorizedLine()
	case link.PhaseUnpaired:
		v.Word, v.Tone, v.Dead = locales.StateUnpaired(), ToneWarning, true
		v.Title, v.Subtitle = locales.StateUnpaired(), serial
	case link.PhaseConnecting:
		v.Word, v.Tone, v.Pulse = locales.StateConnecting(), ToneAccent, true
		v.Title, v.Subtitle = locales.StateConnecting()+"…", serial
	case link.PhaseHandshaking:
		v.Word, v.Tone, v.Pulse = locales.StateHandshaking(), ToneAccent, true
		v.Title, v.Subtitle = locales.StateHandshaking()+"…", serial
	case link.PhaseConnected:
		v.Word, v.Tone, v.Icon, v.Live = locales.StateConnected(), ToneSuccess, theme.IcCheck, !noData
		if stale {
			v.Word, v.Tone, v.Icon, v.Live = locales.StateStale(), ToneWarning, theme.IcClock, false
		} else if noData {
			v.Word, v.Tone, v.Icon, v.Pulse = locales.StateWaiting(), ToneAccent, nil, true
			v.Title, v.Subtitle = locales.DeadWaitingTitle(), serial
		}
		if st.Confirm {
			v.Word, v.Tone, v.Icon, v.Pulse = locales.StateConfirm(), ToneWarning, nil, true
			v.Title, v.Subtitle = locales.StateConfirm(), locales.DeadConfirmLine()
		}
	case link.PhaseDisconnected:
		v.Word, v.Tone, v.Icon = locales.StateDisconnected(), ToneWarning, theme.IcSync
		v.Title, v.Subtitle = locales.StateDisconnected(), locales.DeadDisconnectedLine()
		v.ActionText, v.ShortAct = locales.DeadReconnect(), locales.PanelReconnect()
	case link.PhaseSleeping:
		v.Word, v.Tone = locales.StateSleeping(), ToneMuted
		v.Title, v.Subtitle = locales.StateSleeping(), locales.DeadSleepingLine()
		v.ActionText, v.ShortAct = locales.DeadWake(), locales.PanelWake()
	}
	if errText != "" && phase != link.PhaseConnected && enabled {
		v.ErrDetail = errText
	}
	return v
}

// DeviceDeadCanvas renders a calm, frameless full-canvas state (obeys U-01:
// no giant empty dark box) when a device page has no live data yet.
func DeviceDeadCanvas(family model.Family, v DevicePhaseView, onAction func()) ui.Element {
	fg, _ := toneColors(v.Tone)
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(56, 24),
		s.Gap(10),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Size(44, 44),
			s.Radius(14),
			s.Background(theme.Ink.Surface),
			s.BorderColor(theme.Ink.Border),
			s.BorderWidth(1),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.MarginBottom(4),
		).Children(func() {
			ui.Icon(FamilyIcon(family)).Style(s.Size(20, 20), s.TextColor(fg))
		})
		ui.Text(v.Title).Style(
			theme.DisplayStyleFor(v.Title, 17),
			s.TextColor(theme.Ink.Text),
			s.TextAlign(s.Center),
		)
		if v.Subtitle != "" {
			ui.Text(v.Subtitle).Style(
				StHelpText,
				s.TextAlign(s.Center),
				s.MaxWidth(480),
			)
		}
		if v.ErrDetail != "" {
			ui.Text(v.ErrDetail).Style(
				s.FontSize(12),
				s.TextColor(theme.Ink.Danger),
				s.TextAlign(s.Center),
				s.MaxWidth(480),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
		}
		if v.ActionText != "" && onAction != nil {
			ui.Box().Style(s.MarginTop(6)).Children(func() {
				Button(v.ActionText, BtnPrimary, nil, onAction)
			})
		}
	})
}

// DeviceCompactState renders the shared compact offline/sleeping body strip
// used inside Overview cards and Menu Bar Panel cards so both surfaces stay
// visually unified with zero duplicate status pills.
func DeviceCompactState(v DevicePhaseView, onAction func()) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
		s.PaddingY(4),
	).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1)).Children(func() {
			if v.Subtitle != "" {
				ui.Text(v.Subtitle).Style(StHelpText, s.SingleLine(true), s.Ellipsis("…"))
			}
			if v.ErrDetail != "" {
				ui.Text(v.ErrDetail).Style(s.FontSize(11.5), s.TextColor(theme.Ink.Danger), s.SingleLine(true), s.Ellipsis("…"))
			}
		})
		if v.ShortAct != "" && onAction != nil {
			Button(v.ShortAct, BtnSecondary, nil, onAction)
		}
	})
}

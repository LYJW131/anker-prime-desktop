// Package theme defines the calibrated light and dark design tokens,
// paint-time adaptive colors, concentric geometry scale, typography helpers,
// and vector icons for Anker Prime Desktop.
package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Concentric corner and spacing constants. Every nested container obeys
// R_inner = R_outer - pad so corner curves stay mathematically concentric.
const (
	RadiusCard    float32 = 20 // outer instrument / section card
	PadCard       float32 = 16 // inner padding of a card
	RadiusControl float32 = 8  // standard control, row, or button
	PadControl    float32 = 4  // inset inside a control container
	RadiusInner   float32 = 4  // RadiusControl - PadControl
	RadiusSeg     float32 = 10 // segmented control track
	PadSeg        float32 = 3  // segmented control inner padding
	RadiusSegPill float32 = 7  // RadiusSeg - PadSeg = 7 (concentric)
	RadiusTile    float32 = 18 // cover gallery outer frame
	PadTile       float32 = 6  // cover gallery inner frame padding
	RadiusCover   float32 = 12 // RadiusTile - PadTile = 12 (concentric)
	RadiusPanel   float32 = 20 // menu bar flyout outer radius (non-macOS)
	PadPanel      float32 = 10 // menu bar flyout padding
	RadiusPanelIn float32 = 10 // RadiusPanel - PadPanel = 10 (concentric for cards & footer)
	RadiusFull    float32 = 999

	SidebarWidth float32 = 236
	SidebarFits  float32 = 912 // SidebarWidth + 676
	CompactWidth float32 = 680
	ContentMaxW  float32 = 1080
	SettingsMaxW float32 = 740
	ScrollGutter float32 = 12
	ScrollThumb  float32 = 6
)

// Tokens holds one appearance's concrete color palette. Light and dark palettes
// are tuned independently rather than inverted.
type Tokens struct {
	Dark bool

	Ground           style.Color
	Sidebar          style.Color
	Card             style.Color
	Surface          style.Color
	SurfaceHover     style.Color
	SurfacePressed   style.Color
	Track            style.Color
	Border           style.Color
	BorderStrong     style.Color
	Divider          style.Color
	Text             style.Color
	TextSecondary    style.Color
	TextMuted        style.Color
	Accent           style.Color
	AccentHover      style.Color
	AccentPressed    style.Color
	AccentSoft       style.Color
	AccentRing       style.Color
	AccentText       style.Color
	Success          style.Color
	SuccessSoft      style.Color
	Warning          style.Color
	WarningSoft      style.Color
	Danger           style.Color
	DangerHover      style.Color
	DangerPressed    style.Color
	DangerSoft       style.Color
	SideActive       style.Color
	SideHover        style.Color
	SidePressed      style.Color
	SegThumb         style.Color
	SegThumbBorder   style.Color
	PanelGround      style.Color
	PanelCard        style.Color
	PanelCardHover   style.Color
	PanelCardPressed style.Color
	MenuBarPreview   style.Color
	Scrim            style.Color
	CoverScrim       style.Color
	CoverBadgeBg     style.Color
	Scrollbar        style.Color
	ScrollbarHover   style.Color
	PortC1           style.Color
	PortC2           style.Color
	PortC3           style.Color
	PortDock         style.Color
}

var (
	// Light is the anodized-aluminum / quiet paper light appearance.
	Light = Tokens{
		Dark:             false,
		Ground:           style.Hex("#f5f6f8"),
		Sidebar:          style.Hex("#edeff3"),
		Card:             style.Hex("#ffffff"),
		Surface:          style.Hex("#f0f2f6"),
		SurfaceHover:     style.Hex("#e5e8f0"),
		SurfacePressed:   style.Hex("#dadfe9"),
		Track:            style.Hex("#e4e7ef"),
		Border:           style.RGBA(15, 23, 42, 0.085),
		BorderStrong:     style.RGBA(15, 23, 42, 0.16),
		Divider:          style.RGBA(15, 23, 42, 0.07),
		Text:             style.Hex("#111318"),
		TextSecondary:    style.Hex("#505664"),
		TextMuted:        style.Hex("#7c8394"),
		Accent:           style.Hex("#2563eb"),
		AccentHover:      style.Hex("#1d4ed8"),
		AccentPressed:    style.Hex("#1e40af"),
		AccentSoft:       style.RGBA(37, 99, 235, 0.11),
		AccentRing:       style.RGBA(37, 99, 235, 0.28),
		AccentText:       style.Hex("#ffffff"),
		Success:          style.Hex("#15803d"),
		SuccessSoft:      style.RGBA(21, 128, 61, 0.11),
		Warning:          style.Hex("#b45309"),
		WarningSoft:      style.RGBA(180, 83, 9, 0.12),
		Danger:           style.Hex("#dc2626"),
		DangerHover:      style.Hex("#b91c1c"),
		DangerPressed:    style.Hex("#991b1b"),
		DangerSoft:       style.RGBA(220, 38, 38, 0.10),
		SideActive:       style.RGBA(15, 23, 42, 0.08),
		SideHover:        style.RGBA(15, 23, 42, 0.045),
		SidePressed:      style.RGBA(15, 23, 42, 0.10),
		SegThumb:         style.Hex("#ffffff"),
		SegThumbBorder:   style.RGBA(15, 23, 42, 0.07),
		PanelGround:      style.Hex("#f3f4f8"),
		PanelCard:        style.RGBA(255, 255, 255, 0.86),
		PanelCardHover:   style.RGBA(255, 255, 255, 0.98),
		PanelCardPressed: style.RGBA(232, 235, 242, 0.96),
		MenuBarPreview:   style.Hex("#e5e7ee"),
		Scrim:            style.RGBA(15, 23, 42, 0.26),
		CoverScrim:       style.RGBA(12, 14, 20, 0.66),
		CoverBadgeBg:     style.RGBA(255, 255, 255, 0.90),
		Scrollbar:        style.RGBA(15, 23, 42, 0.22),
		ScrollbarHover:   style.RGBA(15, 23, 42, 0.42),
		PortC1:           style.Hex("#2563eb"),
		PortC2:           style.Hex("#0891b2"),
		PortC3:           style.Hex("#9333ea"),
		PortDock:         style.Hex("#d97706"),
	}

	// Dark is the matte obsidian-graphite dark appearance.
	Dark = Tokens{
		Dark:             true,
		Ground:           style.Hex("#0d0e13"),
		Sidebar:          style.Hex("#12141b"),
		Card:             style.Hex("#151720"),
		Surface:          style.Hex("#1c1f2b"),
		SurfaceHover:     style.Hex("#252938"),
		SurfacePressed:   style.Hex("#2d3244"),
		Track:            style.Hex("#212432"),
		Border:           style.RGBA(255, 255, 255, 0.08),
		BorderStrong:     style.RGBA(255, 255, 255, 0.15),
		Divider:          style.RGBA(255, 255, 255, 0.07),
		Text:             style.Hex("#f2f4f8"),
		TextSecondary:    style.Hex("#9ca3b4"),
		TextMuted:        style.Hex("#6d7487"),
		Accent:           style.Hex("#5b8cff"),
		AccentHover:      style.Hex("#739dff"),
		AccentPressed:    style.Hex("#497bf0"),
		AccentSoft:       style.RGBA(91, 140, 255, 0.15),
		AccentRing:       style.RGBA(91, 140, 255, 0.34),
		AccentText:       style.Hex("#090c14"),
		Success:          style.Hex("#34d399"),
		SuccessSoft:      style.RGBA(52, 211, 153, 0.14),
		Warning:          style.Hex("#fbbf24"),
		WarningSoft:      style.RGBA(251, 191, 36, 0.14),
		Danger:           style.Hex("#f87171"),
		DangerHover:      style.Hex("#fca5a5"),
		DangerPressed:    style.Hex("#ef4444"),
		DangerSoft:       style.RGBA(248, 113, 113, 0.14),
		SideActive:       style.RGBA(255, 255, 255, 0.095),
		SideHover:        style.RGBA(255, 255, 255, 0.05),
		SidePressed:      style.RGBA(255, 255, 255, 0.12),
		SegThumb:         style.Hex("#282c3c"),
		SegThumbBorder:   style.RGBA(255, 255, 255, 0.08),
		PanelGround:      style.Hex("#14161f"),
		PanelCard:        style.RGBA(255, 255, 255, 0.05),
		PanelCardHover:   style.RGBA(255, 255, 255, 0.085),
		PanelCardPressed: style.RGBA(255, 255, 255, 0.115),
		MenuBarPreview:   style.Hex("#1d202d"),
		Scrim:            style.RGBA(0, 0, 0, 0.54),
		CoverScrim:       style.RGBA(8, 10, 16, 0.72),
		CoverBadgeBg:     style.RGBA(20, 22, 31, 0.86),
		Scrollbar:        style.RGBA(255, 255, 255, 0.20),
		ScrollbarHover:   style.RGBA(255, 255, 255, 0.38),
		PortC1:           style.Hex("#5b8cff"),
		PortC2:           style.Hex("#22d3ee"),
		PortC3:           style.Hex("#c084fc"),
		PortDock:         style.Hex("#fbbf24"),
	}
)

// Ink holds paint-time adaptive LightDark colors allocated once at init so
// theme switches resolve with zero view rebuilds and well under MyGo's 224-pair cap.
var Ink = struct {
	Ground           style.Color
	Sidebar          style.Color
	Card             style.Color
	Surface          style.Color
	SurfaceHover     style.Color
	SurfacePressed   style.Color
	Track            style.Color
	Border           style.Color
	BorderStrong     style.Color
	Divider          style.Color
	Text             style.Color
	TextSecondary    style.Color
	TextMuted        style.Color
	Accent           style.Color
	AccentHover      style.Color
	AccentPressed    style.Color
	AccentSoft       style.Color
	AccentRing       style.Color
	AccentText       style.Color
	Success          style.Color
	SuccessSoft      style.Color
	Warning          style.Color
	WarningSoft      style.Color
	Danger           style.Color
	DangerHover      style.Color
	DangerPressed    style.Color
	DangerSoft       style.Color
	SideActive       style.Color
	SideHover        style.Color
	SidePressed      style.Color
	SegThumb         style.Color
	SegThumbBorder   style.Color
	PanelGround      style.Color
	PanelCard        style.Color
	PanelCardHover   style.Color
	PanelCardPressed style.Color
	MenuBarPreview   style.Color
	Scrim            style.Color
	CoverScrim       style.Color
	CoverBadgeBg     style.Color
	PortC1           style.Color
	PortC2           style.Color
	PortC3           style.Color
	PortDock         style.Color
}{
	Ground:           style.LightDark(Light.Ground, Dark.Ground),
	Sidebar:          style.LightDark(Light.Sidebar, Dark.Sidebar),
	Card:             style.LightDark(Light.Card, Dark.Card),
	Surface:          style.LightDark(Light.Surface, Dark.Surface),
	SurfaceHover:     style.LightDark(Light.SurfaceHover, Dark.SurfaceHover),
	SurfacePressed:   style.LightDark(Light.SurfacePressed, Dark.SurfacePressed),
	Track:            style.LightDark(Light.Track, Dark.Track),
	Border:           style.LightDark(Light.Border, Dark.Border),
	BorderStrong:     style.LightDark(Light.BorderStrong, Dark.BorderStrong),
	Divider:          style.LightDark(Light.Divider, Dark.Divider),
	Text:             style.LightDark(Light.Text, Dark.Text),
	TextSecondary:    style.LightDark(Light.TextSecondary, Dark.TextSecondary),
	TextMuted:        style.LightDark(Light.TextMuted, Dark.TextMuted),
	Accent:           style.LightDark(Light.Accent, Dark.Accent),
	AccentHover:      style.LightDark(Light.AccentHover, Dark.AccentHover),
	AccentPressed:    style.LightDark(Light.AccentPressed, Dark.AccentPressed),
	AccentSoft:       style.LightDark(Light.AccentSoft, Dark.AccentSoft),
	AccentRing:       style.LightDark(Light.AccentRing, Dark.AccentRing),
	AccentText:       style.LightDark(Light.AccentText, Dark.AccentText),
	Success:          style.LightDark(Light.Success, Dark.Success),
	SuccessSoft:      style.LightDark(Light.SuccessSoft, Dark.SuccessSoft),
	Warning:          style.LightDark(Light.Warning, Dark.Warning),
	WarningSoft:      style.LightDark(Light.WarningSoft, Dark.WarningSoft),
	Danger:           style.LightDark(Light.Danger, Dark.Danger),
	DangerHover:      style.LightDark(Light.DangerHover, Dark.DangerHover),
	DangerPressed:    style.LightDark(Light.DangerPressed, Dark.DangerPressed),
	DangerSoft:       style.LightDark(Light.DangerSoft, Dark.DangerSoft),
	SideActive:       style.LightDark(Light.SideActive, Dark.SideActive),
	SideHover:        style.LightDark(Light.SideHover, Dark.SideHover),
	SidePressed:      style.LightDark(Light.SidePressed, Dark.SidePressed),
	SegThumb:         style.LightDark(Light.SegThumb, Dark.SegThumb),
	SegThumbBorder:   style.LightDark(Light.SegThumbBorder, Dark.SegThumbBorder),
	PanelGround:      style.LightDark(Light.PanelGround, Dark.PanelGround),
	PanelCard:        style.LightDark(Light.PanelCard, Dark.PanelCard),
	PanelCardHover:   style.LightDark(Light.PanelCardHover, Dark.PanelCardHover),
	PanelCardPressed: style.LightDark(Light.PanelCardPressed, Dark.PanelCardPressed),
	MenuBarPreview:   style.LightDark(Light.MenuBarPreview, Dark.MenuBarPreview),
	Scrim:            style.LightDark(Light.Scrim, Dark.Scrim),
	CoverScrim:       style.LightDark(Light.CoverScrim, Dark.CoverScrim),
	CoverBadgeBg:     style.LightDark(Light.CoverBadgeBg, Dark.CoverBadgeBg),
	PortC1:           style.LightDark(Light.PortC1, Dark.PortC1),
	PortC2:           style.LightDark(Light.PortC2, Dark.PortC2),
	PortC3:           style.LightDark(Light.PortC3, Dark.PortC3),
	PortDock:         style.LightDark(Light.PortDock, Dark.PortDock),
}

// PortColor returns the adaptive color assigned to port name.
func PortColor(name string) style.Color {
	switch name {
	case "C1":
		return Ink.PortC1
	case "C2":
		return Ink.PortC2
	case "C3", "A":
		return Ink.PortC3
	case "DOCK":
		return Ink.PortDock
	default:
		return Ink.Accent
	}
}

// Resolved returns Light or Dark for the current painter/theme dark flag.
func Resolved(dark bool) Tokens {
	if dark {
		return Dark
	}
	return Light
}

var (
	uiLight = buildUITheme(Light)
	uiDark  = buildUITheme(Dark)
)

func buildUITheme(k Tokens) *ui.Theme {
	t := ui.LightTheme()
	if k.Dark {
		t = ui.DarkTheme()
	}
	t.Dark = k.Dark
	t.Background = k.Ground
	t.Surface = k.Surface
	t.SurfaceHover = k.SurfaceHover
	t.SurfacePressed = k.SurfacePressed
	t.Border = k.Border
	t.BorderStrong = k.BorderStrong
	t.Text = k.Text
	t.TextMuted = k.TextSecondary
	t.Accent = k.Accent
	t.AccentHover = k.AccentHover
	t.AccentPressed = k.AccentPressed
	t.AccentText = k.AccentText
	t.Danger = k.Danger
	t.Warning = k.Warning
	t.Success = k.Success
	t.Selection = k.AccentSoft
	t.Focus = k.Accent
	t.FocusRingWidth = 2
	t.FocusRingOffset = 1
	// Decouple menu highlights from global accent (AMDL craft standard).
	t.MenuHighlight = k.SurfaceHover
	t.MenuHighlightText = k.Text
	t.Radius = RadiusControl
	t.Scrollbar = k.Scrollbar
	t.ScrollbarWidth = ScrollThumb
	return t
}

// Apply installs the app's light and dark themes on c, honoring an explicit
// "light" or "dark" choice or following the system appearance otherwise.
func Apply(c *ui.Context, mode string) {
	if c == nil {
		return
	}
	switch mode {
	case "light":
		c.SetTheme(uiLight)
	case "dark":
		c.SetTheme(uiDark)
	default:
		c.SetThemes(uiLight, uiDark)
	}
}

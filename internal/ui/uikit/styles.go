// Package uikit provides reusable, AMDL-grade MyGo 1.0 UI components, motion
// primitives, concentric surfaces, telemetry charts, and shared device-state
// presentation for Anker Prime Desktop.
package uikit

import (
	s "github.com/egoist/mygo/style"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
)

// Package-level interned style bundles so MyGo's style table interns them once
// per window with zero per-frame allocations.
var (
	StPointer = s.Of(
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)

	StCard = s.Of(
		s.Background(theme.Ink.Card),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Radius(theme.RadiusCard),
	)

	StCardInteractive = s.Of(
		StCard,
		StPointer,
		s.Hover(s.BorderColor(theme.Ink.BorderStrong)),
		s.Pressed(s.Background(theme.Ink.SurfaceHover)),
	)

	StHairlineH = s.Of(
		s.Height(1),
		s.Width(s.Fill),
		s.Background(theme.Ink.Divider),
	)

	StHairlineV = s.Of(
		s.Width(1),
		s.Height(s.Fill),
		s.Background(theme.Ink.Divider),
	)

	StSectionTitle = s.Of(
		s.FontSize(13),
		s.FontWeight(theme.WeightSemiBold),
		s.TextColor(theme.Ink.TextSecondary),
		s.LineHeight(1.3),
	)

	StRowTitle = s.Of(
		s.FontSize(13),
		s.FontWeight(theme.WeightMedium),
		s.TextColor(theme.Ink.Text),
		s.LineHeight(1.35),
	)

	StHelpText = s.Of(
		s.FontSize(12),
		s.FontWeight(theme.WeightRegular),
		s.TextColor(theme.Ink.TextSecondary),
		s.LineHeight(1.35),
	)

	StMetaText = s.Of(
		s.FontSize(11.5),
		s.FontWeight(theme.WeightRegular),
		s.TextColor(theme.Ink.TextMuted),
		s.LineHeight(1.3),
	)

	StMonoValue = s.Of(
		theme.StMono,
		s.FontSize(12.5),
		s.FontWeight(theme.WeightMedium),
		s.TextColor(theme.Ink.Text),
	)

	StMonoMuted = s.Of(
		theme.StMono,
		s.FontSize(11.5),
		s.FontWeight(theme.WeightRegular),
		s.TextColor(theme.Ink.TextMuted),
	)

	StBtnBase = s.Of(
		StPointer,
		s.Height(32),
		s.PaddingX(12),
		s.Gap(6),
		s.Radius(theme.RadiusControl),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.FontSize(13),
		s.FontWeight(theme.WeightMedium),
		s.NoShrink(true),
		s.Disabled(s.Opacity(0.48)),
	)

	StBtnPrimary = s.Of(
		StBtnBase,
		s.Background(theme.Ink.Accent),
		s.TextColor(theme.Ink.AccentText),
		s.Hover(s.Background(theme.Ink.AccentHover)),
		s.Pressed(s.Background(theme.Ink.AccentPressed)),
	)

	StBtnSecondary = s.Of(
		StBtnBase,
		s.Background(theme.Ink.Surface),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.TextColor(theme.Ink.Text),
		s.Hover(s.Background(theme.Ink.SurfaceHover), s.BorderColor(theme.Ink.BorderStrong)),
		s.Pressed(s.Background(theme.Ink.SurfacePressed)),
	)

	StBtnGhost = s.Of(
		StBtnBase,
		s.Background(s.Transparent),
		s.TextColor(theme.Ink.TextSecondary),
		s.Hover(s.Background(theme.Ink.SideHover), s.TextColor(theme.Ink.Text)),
		s.Pressed(s.Background(theme.Ink.SidePressed), s.TextColor(theme.Ink.Text)),
	)

	StBtnDanger = s.Of(
		StBtnBase,
		s.Background(theme.Ink.DangerSoft),
		s.TextColor(theme.Ink.Danger),
		s.Hover(s.Background(theme.Ink.Danger), s.TextColor(theme.Ink.AccentText)),
		s.Pressed(s.Background(theme.Ink.DangerPressed), s.TextColor(theme.Ink.AccentText)),
	)

	StBtnDangerSolid = s.Of(
		StBtnBase,
		s.Background(theme.Ink.Danger),
		s.TextColor(theme.Ink.AccentText),
		s.Hover(s.Background(theme.Ink.DangerHover)),
		s.Pressed(s.Background(theme.Ink.DangerPressed)),
	)

	StIconBtn = s.Of(
		StPointer,
		s.Size(28, 28),
		s.Radius(theme.RadiusFull),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.TextColor(theme.Ink.TextSecondary),
		s.Hover(s.Background(theme.Ink.SideHover), s.TextColor(theme.Ink.Text)),
		s.Pressed(s.Background(theme.Ink.SidePressed), s.TextColor(theme.Ink.Text)),
		s.Disabled(s.Opacity(0.38)),
	)

	StInputShell = s.Of(
		s.Height(34),
		s.PaddingX(10),
		s.Radius(theme.RadiusControl),
		s.Background(theme.Ink.Surface),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Gap(6),
		s.FocusWithin(s.BorderColor(theme.Ink.Accent)),
	)
)

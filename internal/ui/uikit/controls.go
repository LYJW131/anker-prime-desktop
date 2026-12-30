package uikit

import (
	"math"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
)

// ButtonVariant selects a semantic button appearance.
type ButtonVariant int

const (
	BtnSecondary ButtonVariant = iota
	BtnPrimary
	BtnGhost
	BtnDanger
	BtnDangerSolid
)

func buttonStyle(v ButtonVariant) s.Attr {
	switch v {
	case BtnPrimary:
		return StBtnPrimary
	case BtnGhost:
		return StBtnGhost
	case BtnDanger:
		return StBtnDanger
	case BtnDangerSolid:
		return StBtnDangerSolid
	default:
		return StBtnSecondary
	}
}

// Button builds a tactile button with purposeful hover/pressed states and
// optional leading icon.
func Button(label string, variant ButtonVariant, icon *ui.SVG, onClick func()) ui.Element {
	return ui.ButtonBase().OnClick(onClick).Style(buttonStyle(variant)).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Size(14, 14), s.NoShrink(true))
		}
		ui.Text(label).Style(s.SingleLine(true))
	})
}

// ButtonRooms builds a reactive multi-state button whose width is locked to
// the widest label in allLabels so clicking never shifts sibling buttons.
func ButtonRooms(labelFn func() string, allLabels []string, variant ButtonVariant, icon *ui.SVG, onClick func()) ui.Element {
	c := ui.Current()
	var maxW float32
	textStyle := s.Of(s.FontSize(13), s.FontWeight(theme.WeightMedium))
	for _, lbl := range allLabels {
		if lbl == "" {
			continue
		}
		var w float32
		if c != nil {
			w = c.ShapeText(lbl, textStyle, 0).Width
		} else {
			w = ui.ShapeText(lbl, textStyle, 0).Width
		}
		if w > maxW {
			maxW = w
		}
	}
	extra := float32(26) // 12px horizontal padding each side + 2px buffer
	if icon != nil {
		extra += 20 // 14px icon + 6px gap
	}
	minW := float32(math.Ceil(float64(maxW + extra)))
	return ui.ButtonBase().OnClick(onClick).Style(buttonStyle(variant), s.MinWidth(minW)).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Size(14, 14), s.NoShrink(true))
		}
		ui.Text(labelFn).Style(s.SingleLine(true))
	})
}

// IconButton renders a circular icon button with subtle pill hover wash
// (never an ugly rectangular hover box) and accessible label.
func IconButton(icon *ui.SVG, a11yLabel string, onClick func()) ui.Element {
	return ui.ButtonBase().Label(a11yLabel).OnClick(onClick).Style(StIconBtn).Children(func() {
		ui.Icon(icon).Style(s.Size(15, 15))
	})
}

// Tone colors semantic badges and indicator dots.
type Tone int

const (
	ToneMuted Tone = iota
	ToneAccent
	ToneSuccess
	ToneWarning
	ToneDanger
)

func toneColors(t Tone) (fg, bg s.Color) {
	switch t {
	case ToneAccent:
		return theme.Ink.Accent, theme.Ink.AccentSoft
	case ToneSuccess:
		return theme.Ink.Success, theme.Ink.SuccessSoft
	case ToneWarning:
		return theme.Ink.Warning, theme.Ink.WarningSoft
	case ToneDanger:
		return theme.Ink.Danger, theme.Ink.DangerSoft
	default:
		return theme.Ink.TextSecondary, theme.Ink.Surface
	}
}

// StatusBadge renders a calm, low-saturation semantic status pill.
func StatusBadge(text string, tone Tone, icon *ui.SVG) ui.Element {
	fg, bg := toneColors(tone)
	return ui.Row().Style(
		s.Height(22),
		s.PaddingX(8),
		s.Gap(5),
		s.Radius(theme.RadiusFull),
		s.Background(bg),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Size(11, 11), s.TextColor(fg), s.NoShrink(true))
		} else {
			StatusDot(tone, false)
		}
		ui.Text(text).Style(
			s.FontSize(11.5),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(fg),
			s.SingleLine(true),
		)
	})
}

// StatusDot renders a crisp 6px circular semantic indicator dot.
func StatusDot(tone Tone, pulse bool) ui.Element {
	fg, _ := toneColors(tone)
	if !pulse {
		return ui.Box().Style(
			s.Size(6, 6),
			s.Radius(theme.RadiusFull),
			s.Background(fg),
			s.NoShrink(true),
		)
	}
	var startNS int64
	return ui.Box().Style(
		s.Size(6, 6),
		s.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		col := p.Theme().Resolve(fg)
		if p.ReduceMotion() {
			p.Fill(r, col, r.W/2)
			return
		}
		now := p.Now().UnixNano()
		if startNS == 0 {
			startNS = now
		}
		sec := float64(now-startNS) / 1e9
		// Cosine wave starts at full opacity with zero slope (smooth gentle breath).
		alpha := 0.55 + 0.45*0.5*(1+math.Cos(sec*math.Pi*1.4))
		p.Fill(r, col.Alpha(float32(alpha)), r.W/2)
		p.AnimationFrame()
	})
}

// Segmented builds a concentric segmented control with a smoothly gliding
// active pill indicator and equal-width or natural-width segments.
func Segmented(selected *ui.Signal[int], labels []string, a11yLabel string, onChange func(int)) ui.Element {
	return SegmentedDisabled(selected, labels, a11yLabel, nil, onChange)
}

// SegmentedDisabled is Segmented with an optional reactive disabled predicate.
func SegmentedDisabled(selected *ui.Signal[int], labels []string, a11yLabel string, disabled func() bool, onChange func(int)) ui.Element {
	n := len(labels)
	if n == 0 {
		return ui.Box()
	}
	c := ui.Current()
	textStyle := s.Of(s.FontSize(12.5), s.FontWeight(theme.WeightMedium))
	widths := make([]float32, n)
	offsets := make([]float32, n)
	var total float32
	for i, lbl := range labels {
		var w float32
		if c != nil {
			w = c.ShapeText(lbl, textStyle, 0).Width
		} else {
			w = ui.ShapeText(lbl, textStyle, 0).Width
		}
		segW := float32(math.Ceil(float64(w))) + 22
		if segW < 52 {
			segW = 52
		}
		widths[i] = segW
		offsets[i] = total
		total += segW
	}

	outerStyle := []s.Attr{
		s.Position(s.Relative),
		s.Width(total + theme.PadSeg*2),
		s.Height(30),
		s.Padding(theme.PadSeg),
		s.Radius(theme.RadiusSeg),
		s.Background(theme.Ink.Track),
		s.NoShrink(true),
	}
	if disabled != nil {
		outerStyle = append(outerStyle, s.Opacity(func() float32 {
			if disabled() {
				return 0.48
			}
			return 1
		}))
	}

	return ui.Box().Label(a11yLabel).Style(outerStyle...).Children(func() {
		// Sliding active thumb positioned concentrically inside PadSeg.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(theme.PadSeg),
			s.Height(30-theme.PadSeg*2),
			s.Radius(theme.RadiusSegPill),
			s.Background(theme.Ink.SegThumb),
			s.BorderColor(theme.Ink.SegThumbBorder),
			s.BorderWidth(1),
			s.Left(func() s.Length {
				idx := selected.Get()
				if idx < 0 || idx >= n {
					idx = 0
				}
				return s.Px(theme.PadSeg + SnapAnimatedOffset(c, offsets[idx]))
			}),
			s.Width(func() s.Length {
				idx := selected.Get()
				if idx < 0 || idx >= n {
					idx = 0
				}
				return s.Px(widths[idx])
			}),
			ui.Animate(&SegThumbTransition),
		)

		// Segment buttons on top.
		ui.Row().Style(s.Position(s.Relative), s.Height(s.Fill)).Children(func() {
			for i, lbl := range labels {
				idx := i
				w := widths[i]
				btn := ui.ButtonBase().Label(lbl).OnClick(func() {
					if disabled != nil && disabled() {
						return
					}
					if selected.Peek() == idx {
						return
					}
					selected.Set(idx)
					if onChange != nil {
						onChange(idx)
					}
				})
				if disabled != nil {
					btn.Disabled(disabled)
				}
				btn.Style(
					StPointer,
					s.Width(w),
					s.Height(s.Fill),
					s.Radius(theme.RadiusSegPill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.TextColor(func() s.Color {
						if selected.Get() == idx {
							return theme.Ink.Text
						}
						return theme.Ink.TextSecondary
					}),
					s.Hover(s.TextColor(theme.Ink.Text)),
				).Children(func() {
					ui.Text(lbl).Style(
						s.FontSize(12.5),
						s.FontWeight(func() s.Weight {
							if selected.Get() == idx {
								return theme.WeightSemiBold
							}
							return theme.WeightMedium
						}),
						s.SingleLine(true),
					)
				})
			}
		})
	})
}

// TextField builds a crisp single-line bordered text input.
func TextField(value *ui.Signal[string], placeholder string, onSubmit func(), extra ...s.Attr) *ui.TextInputElement {
	in := ui.TextInput(value).Placeholder(placeholder)
	if onSubmit != nil {
		in.OnSubmit(onSubmit)
	}
	attrs := []s.Attr{
		s.Height(34),
		s.PaddingX(10),
		s.Radius(theme.RadiusControl),
		s.Background(theme.Ink.Surface),
		s.BorderColor(theme.Ink.Border),
		s.BorderWidth(1),
		s.FontSize(13),
		s.TextColor(theme.Ink.Text),
		s.PlaceholderColor(theme.Ink.TextMuted),
		s.Focused(s.BorderColor(theme.Ink.Accent)),
	}
	attrs = append(attrs, extra...)
	in.Style(attrs...)
	return in
}

// SecretField renders a WYSIWYG editable text input with a built-in inline eye
// visibility toggle button (obeys U-05: no write-only password ceremony).
func SecretField(value *ui.Signal[string], placeholder string, show *ui.Signal[bool], showLabel, hideLabel string, onSubmit func()) ui.Element {
	return ui.Row().Style(StInputShell, s.Grow(1)).Children(func() {
		in := ui.TextInput(value).
			Placeholder(placeholder).
			Password(func() bool { return !show.Get() })
		if onSubmit != nil {
			in.OnSubmit(onSubmit)
		}
		in.Style(
			s.Grow(1),
			s.Height(s.Fill),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.PaddingX(0),
			theme.StMono,
			s.FontSize(12.5),
			s.TextColor(theme.Ink.Text),
			s.PlaceholderColor(theme.Ink.TextMuted),
		)
		ui.ButtonBase().
			Label(func() string {
				if show.Get() {
					return hideLabel
				}
				return showLabel
			}).
			OnClick(func() { show.Set(!show.Peek()) }).
			Style(
				StPointer,
				s.Size(26, 26),
				s.Radius(theme.RadiusFull),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.TextColor(theme.Ink.TextSecondary),
				s.Hover(s.Background(theme.Ink.SideHover), s.TextColor(theme.Ink.Text)),
				s.Pressed(s.Background(theme.Ink.SidePressed)),
				s.NoShrink(true),
			).Children(func() {
			ui.Icon(func() *ui.SVG {
				if show.Get() {
					return theme.IcEyeOff
				}
				return theme.IcEye
			}).Style(s.Size(14, 14))
		})
	})
}

// Toggle renders a smooth animated switch bound to on.
func Toggle(on *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	el := ui.Switch(on, label)
	if onChange != nil {
		el.OnChange(func() { onChange(on.Peek()) })
	}
	return el
}

// Hairline renders a 1px horizontal divider.
func Hairline() ui.Element {
	return ui.Box().Style(StHairlineH)
}

// SettingsSection groups related settings rows inside one clean card with a
// restrained sentence-case heading above it (no rainbow square icon tiles).
func SettingsSection(title string, body func()) ui.Element {
	return ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
		if title != "" {
			ui.Text(title).Style(StSectionTitle, s.PaddingX(4))
		}
		ui.Column().Style(StCard, s.Width(s.Fill), s.Overflow(s.Clip)).Children(body)
	})
}

// SettingsRow renders one row inside a SettingsSection obeying U-07/U-08
// (Title -> optional 1-line Help -> right-aligned Control, stacking cleanly on
// narrow viewports).
func SettingsRow(title, help string, stacked func() bool, control func()) ui.Element {
	return ui.Box().Style(
		s.Width(s.Fill),
		s.Padding(12, theme.PadCard),
	).Children(func() {
		ui.Show(func() bool { return stacked != nil && stacked() }, func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text(title).Style(StRowTitle)
					if help != "" {
						ui.Text(help).Style(StHelpText)
					}
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(control)
			})
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1)).Children(func() {
					ui.Text(title).Style(StRowTitle)
					if help != "" {
						ui.Text(help).Style(StHelpText, s.SingleLine(true), s.Ellipsis("…"))
					}
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(control)
			})
		})
	})
}

// SettingsDivider renders an inset 1px hairline between SettingsRow siblings.
func SettingsDivider() ui.Element {
	return ui.Box().Style(s.PaddingX(theme.PadCard), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(StHairlineH)
	})
}

// FactRow renders one clean label + right-aligned tabular value row.
func FactRow(icon *ui.SVG, label, value string, mono bool, onClick func()) ui.Element {
	content := func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Size(13, 13), s.TextColor(theme.Ink.TextMuted), s.NoShrink(true))
			}
			ui.Text(label).Style(s.FontSize(12.5), s.TextColor(theme.Ink.TextSecondary), s.SingleLine(true))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(1)).Children(func() {
			valStyle := s.Of(s.FontSize(12.5), s.FontWeight(theme.WeightMedium), s.TextColor(theme.Ink.Text), s.SingleLine(true), s.Ellipsis("…"))
			if mono {
				valStyle = s.Of(valStyle, theme.StMono)
			}
			if onClick != nil {
				valStyle = s.Of(valStyle, s.TextColor(theme.Ink.Accent))
			}
			ui.Text(value).Style(valStyle)
			if onClick != nil {
				ui.Icon(theme.IcChevronR).Style(s.Size(12, 12), s.TextColor(theme.Ink.Accent), s.NoShrink(true))
			}
		})
	}
	if onClick != nil {
		return ui.ButtonBase().OnClick(onClick).Style(
			StPointer,
			s.Width(s.Fill),
			s.Height(28),
			s.PaddingX(6),
			s.MarginX(-6),
			s.Radius(theme.RadiusControl),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(12),
			s.Hover(s.Background(theme.Ink.SideHover)),
			s.Pressed(s.Background(theme.Ink.SidePressed)),
		).Children(content)
	}
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(28),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(12),
	).Children(content)
}

// PaintSideFill paints rest/hover/pressed fills in a Draw callback so pointer
// movement across sidebar rows takes MyGo's paint-only fast path.
func PaintSideFill(el ui.Element, rest, hover, pressed s.Color, radius float32) {
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		var c s.Color
		switch {
		case p.Pressed():
			c = pressed
		case p.Hovered():
			c = hover
		default:
			c = rest
		}
		if c == s.Transparent {
			return
		}
		resolved := p.Theme().Resolve(c)
		if resolved.A == 0 {
			return
		}
		p.Fill(r, resolved, radius)
	})
}

// ToggleSize is the sidebar toggle icon button side length.
const ToggleSize float32 = 28

// ToggleLeft returns the horizontal position of the sidebar toggle button so
// it sits cleanly beside macOS traffic lights or aligned with sidebar padding
// on Linux/Windows.
func ToggleLeft(bar ui.TitleBar) float32 {
	if bar.Left > 0 {
		return bar.Left + 8
	}
	return 14
}

// TitleBarInset computes the horizontal clearance required so top-bar controls
// never collide with macOS traffic lights or Windows/Linux CSD window buttons.
func TitleBarInset(inset, base float32) float32 {
	if inset <= 0 {
		return base
	}
	gap := float32(8)
	if runtime.GOOS == "windows" {
		gap = 16
	}
	return max(base, inset+gap)
}

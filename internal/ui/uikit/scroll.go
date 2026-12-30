package uikit

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
)

// DialogFocusRingBleed matches MyGo's default outward focus ring extent
// (FocusRingOffset 1 + FocusRingWidth 2) so edge controls inside a scrolled
// dialog never get their focus ring clipped.
const DialogFocusRingBleed float32 = 3

// ScrollArea wraps content in a vertical ScrollView with symmetric top and
// bottom soft scroll edge fades that appear only while overflow exists in that
// direction (obeys U-03).
func ScrollArea(state *ui.ScrollState, bg s.Color, body func()) ui.Element {
	if state == nil {
		state = ui.NewScrollState()
	}
	if bg == (s.Color{}) {
		bg = theme.Ink.Ground
	}
	return ui.Box().Style(
		s.Position(s.Relative),
		s.Grow(1),
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.ScrollView().TrackScroll(state).Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
		).Children(body)

		// Top soft scroll edge fade when scrolled down past the top.
		ui.Show(func() bool { return state.Y() > 1 }, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Left(0),
				s.Right(0),
				s.Height(24),
			).Material(glass.ScrollEdge{Background: bg})
		})

		// Bottom soft scroll edge fade when more content lies below.
		ui.Show(func() bool { return state.MaxY()-state.Y() > 1 }, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Bottom(0),
				s.Left(0),
				s.Right(0),
				s.Height(28),
			).Material(glass.ScrollEdge{Bottom: true, Background: bg})
		})
	})
}

// DialogScroll wraps scrolled dialog content with DialogFocusRingBleed so edge
// inputs and buttons never clip their keyboard focus ring.
func DialogScroll(body func()) ui.Element {
	return ui.ScrollView().Style(
		s.Margin(-DialogFocusRingBleed),
		s.Padding(DialogFocusRingBleed),
		s.Grow(1),
	).Children(body)
}

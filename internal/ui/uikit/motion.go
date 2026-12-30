package uikit

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Motion timing constants calibrated from AMDL's MyGo 1.0 transition spec.
// Bounded cubic-bezier easing ensures smooth one-shot settlement with zero
// overshoot and no tail-end sub-pixel jitter.
const (
	RevealInDuration  = 240 * time.Millisecond
	RevealOutDuration = 200 * time.Millisecond
	PageFadeDuration  = 160 * time.Millisecond
	TabGlideDuration  = 190 * time.Millisecond
	SidebarSlideDur   = 220 * time.Millisecond
	ToastInDuration   = 200 * time.Millisecond
	ToastOutDuration  = 160 * time.Millisecond
	StatusDelay       = 250 * time.Millisecond
	BarAnimDuration   = 240 * time.Millisecond
)

var (
	// RevealEase settles smoothly without overshoot or aggressive initial snap.
	RevealEase = ui.CubicBezier(0.25, 0.1, 0.25, 1)

	revealGone = s.Of(s.Opacity(0), s.Collapse(true))

	// RevealPhases drives in-flow expand/collapse of notices, progress rows,
	// and conditional settings rows along their parent axis.
	RevealPhases = s.Of(s.Enter(revealGone), s.Exit(revealGone))

	// RevealTransition pairs with RevealPhases.
	RevealTransition = ui.Transition{
		Animation:    ui.Animation{Duration: RevealInDuration, Ease: RevealEase},
		Opacity:      true,
		ExitDuration: RevealOutDuration,
		ExitEase:     RevealEase,
	}

	// PageFadePhases softly fades pages and tabs in/out on route change.
	PageFadePhases = s.Of(
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
	)

	// PageFadeTransition pairs with PageFadePhases.
	PageFadeTransition = ui.Transition{
		Animation:    ui.Animation{Duration: PageFadeDuration, Ease: RevealEase},
		Opacity:      true,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     RevealEase,
	}

	// ToastPhases lifts toasts gently into place from the bottom.
	ToastPhases = s.Of(
		s.Enter(s.Of(s.Opacity(0), s.Translate(0, 10))),
		s.Exit(s.Of(s.Opacity(0), s.Translate(0, 6))),
	)

	// ToastTransition pairs with ToastPhases.
	ToastTransition = ui.Transition{
		Animation:    ui.Animation{Duration: ToastInDuration, Ease: RevealEase},
		Opacity:      true,
		Pose:         true,
		ExitDuration: ToastOutDuration,
		ExitEase:     RevealEase,
	}

	// DrawerPhases slides the narrow-window sidebar drawer cleanly over content.
	DrawerPhases = s.Of(
		s.Enter(s.Of(s.Opacity(0), s.Translate(-24, 0))),
		s.Exit(s.Of(s.Opacity(0), s.Translate(-20, 0))),
	)

	// DrawerTransition pairs with DrawerPhases.
	DrawerTransition = ui.Transition{
		Animation:    ui.Animation{Duration: SidebarSlideDur, Ease: RevealEase},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 180 * time.Millisecond,
		ExitEase:     RevealEase,
	}

	// SegThumbTransition glides the active segmented-control indicator pill.
	SegThumbTransition = ui.Transition{
		Animation: ui.Animation{Duration: TabGlideDuration, Ease: RevealEase},
		Position:  true,
		Width:     true,
		Colors:    true,
	}

	// BarWidthTransition smoothly eases proportional power-rail segments.
	BarWidthTransition = ui.Transition{
		Animation: ui.Animation{Duration: BarAnimDuration, Ease: RevealEase},
		Width:     true,
		Colors:    true,
	}
)

// SnapAnimatedOffset rounds an animated offset to whole physical pixels so
// gliding sibling rows advance in pixel lockstep on HiDPI displays.
func SnapAnimatedOffset(c *ui.Context, current float32) float32 {
	if current == 0 {
		return 0
	}
	px := float32(1)
	if c != nil {
		if sc := c.Scale().Get() * c.Zoom(); sc > 0 {
			px = sc
		}
	}
	return float32(math.Round(float64(current*px))) / px
}

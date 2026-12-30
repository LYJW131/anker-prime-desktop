package uikit

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
)

// Motion timing constants calibrated from AMDL's MyGo 1.0 transition spec.
// Bounded cubic-bezier easing ensures smooth one-shot settlement with zero
// overshoot and no tail-end sub-pixel jitter.
const (
	RevealInDuration  = 240 * time.Millisecond
	RevealOutDuration = 200 * time.Millisecond
	PageFadeDuration  = 150 * time.Millisecond
	PageExitDuration  = 100 * time.Millisecond
	TabInDuration     = 170 * time.Millisecond
	TabOutDuration    = 110 * time.Millisecond
	TabGlideDuration  = 200 * time.Millisecond
	SidebarSlideDur   = 240 * time.Millisecond
	SidebarExitDur    = 200 * time.Millisecond
	ToastInDuration   = 200 * time.Millisecond
	ToastOutDuration  = 160 * time.Millisecond
	StatusDelay       = 250 * time.Millisecond
	BarAnimDuration   = 240 * time.Millisecond
)

var (
	// RevealEase settles smoothly without overshoot or aggressive initial snap.
	RevealEase = ui.CubicBezier(0.25, 0.1, 0.25, 1)

	revealGone = s.Of(s.Opacity(0), s.Collapse(true))

	// RevealPhases drives in-flow expand/collapse of notices, contextual
	// actions, and conditional settings rows along their parent axis.
	RevealPhases = s.Of(s.Enter(revealGone), s.Exit(revealGone))

	// RevealTransition pairs with RevealPhases.
	RevealTransition = ui.Transition{
		Animation:    ui.Animation{Duration: RevealInDuration, Ease: RevealEase},
		Opacity:      true,
		ExitDuration: RevealOutDuration,
		ExitEase:     RevealEase,
	}

	// PageFadePhases dissolves pages cleanly through a soft blur so text
	// never double-sharp collides or flashes a blank void (U-03).
	PageFadePhases = s.Of(
		s.Enter(s.Of(s.Opacity(0), s.Blur(4))),
		s.Exit(s.Of(s.Opacity(0), s.Blur(4))),
	)

	// PageFadeTransition pairs with PageFadePhases.
	PageFadeTransition = ui.Transition{
		Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: RevealEase},
		Opacity:      true,
		ExitDuration: 110 * time.Millisecond,
		ExitEase:     RevealEase,
	}

	// ActionFadePhases fades a contextual header action in/out without
	// horizontal Collapse clipping its label mid-flight (U-03).
	ActionFadePhases = s.Of(
		s.Enter(s.Of(s.Opacity(0), s.Translate(6, 0))),
		s.Exit(s.Of(s.Opacity(0), s.Translate(6, 0))),
	)

	// ActionFadeTransition pairs with ActionFadePhases.
	ActionFadeTransition = ui.Transition{
		Animation:    ui.Animation{Duration: TabInDuration, Ease: RevealEase},
		Opacity:      true,
		Pose:         true,
		ExitDuration: TabOutDuration,
		ExitEase:     RevealEase,
	}

	// TabSlideTransition glides segmented tab panels along the horizontal axis
	// matching the left-right segmented control while dissolving through a soft
	// blur so outgoing and incoming content never double-sharp collide or flash
	// a blank gap (U-03).
	TabSlideTransition = ui.Transition{
		Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: RevealEase},
		Opacity:      true,
		Pose:         true,
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     RevealEase,
	}

	// ScrimPhases fades the narrow drawer backdrop scrim smoothly.
	ScrimPhases = s.Of(
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
	)

	// ScrimTransition pairs with ScrimPhases.
	ScrimTransition = ui.Transition{
		Animation:    ui.Animation{Duration: 220 * time.Millisecond, Ease: RevealEase},
		Opacity:      true,
		ExitDuration: 180 * time.Millisecond,
		ExitEase:     RevealEase,
	}

	// DrawerPhases slides the 100% opaque narrow sidebar cleanly from
	// off-screen left with zero translucent text overlap over the canvas (U-03).
	DrawerPhases = s.Of(
		s.Enter(s.Translate(-theme.SidebarWidth, 0)),
		s.Exit(s.Translate(-theme.SidebarWidth, 0)),
	)

	// DrawerTransition pairs with DrawerPhases.
	DrawerTransition = ui.Transition{
		Animation:    ui.Animation{Duration: SidebarSlideDur, Ease: RevealEase},
		Pose:         true,
		ExitDuration: SidebarExitDur,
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

// TabSlidePhases returns directional enter/exit horizontal slide + blur
// phases for a segmented tab switch: dir > 0 moves to a tab on the right (old
// blurs & exits left, new sharpens & enters from right); dir < 0 reverses cleanly (U-03).
func TabSlidePhases(dir float32) s.Attr {
	if dir == 0 {
		dir = 1
	}
	return s.Of(
		s.Enter(s.Of(s.Opacity(0), s.Blur(5), s.Translate(dir*16, 0))),
		s.Exit(s.Of(s.Opacity(0), s.Blur(5), s.Translate(-dir*10, 0))),
	)
}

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

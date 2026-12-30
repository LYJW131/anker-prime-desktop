package uikit

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// BarSegment is one slice of a ProportionalBar (macOS-storage-style power rail).
type BarSegment struct {
	Label string
	Value float64
	Color s.Color
}

// ProportionalBar renders a continuous, rounded proportional track showing how
// active ports share the charger's rated capacity (obeys U-11).
func ProportionalBar(segments []BarSegment, maxTotal float64, height float32) ui.Element {
	if maxTotal <= 0 {
		maxTotal = 1
	}
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(height),
		s.Radius(height/2),
		s.Background(theme.Ink.Track),
		s.Overflow(s.Clip),
		s.Gap(2),
	).Children(func() {
		for _, seg := range segments {
			if seg.Value <= 0.05 {
				continue
			}
			pct := float32(min(100, max(0, seg.Value/maxTotal*100)))
			ui.Box().Style(
				s.Width(s.Percent(pct)),
				s.Height(s.Fill),
				s.Background(seg.Color),
				ui.Animate(&BarWidthTransition),
			)
		}
	})
}

// BatteryBar renders a smooth continuous battery fill track.
func BatteryBar(pct float64, charging bool, height float32) ui.Element {
	clamped := float32(min(100, max(0, pct)))
	fillCol := theme.Ink.Accent
	switch {
	case charging:
		fillCol = theme.Ink.Success
	case pct > 0 && pct <= 15:
		fillCol = theme.Ink.Danger
	case pct > 0 && pct <= 30:
		fillCol = theme.Ink.Warning
	}
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(height),
		s.Radius(height/2),
		s.Background(theme.Ink.Track),
		s.Overflow(s.Clip),
	).Children(func() {
		if clamped > 0 {
			ui.Box().Style(
				s.Width(s.Percent(clamped)),
				s.Height(s.Fill),
				s.Radius(height/2),
				s.Background(fillCol),
				ui.Animate(&BarWidthTransition),
			)
		}
	})
}

// SparklineOpts configures an interactive, auto-ranged live telemetry curve.
type SparklineOpts struct {
	Samples     []store.Sample
	Height      float32
	Color       s.Color
	NegColor    s.Color // used for negative samples when Signed is true
	Signed      bool    // power bank net power (+ charging / - discharging)
	Interactive bool    // show crosshair & hovered wattage readout
	ShowMeta    bool    // show subtle peak & 2 min window caption
	MaxFloor    float64 // minimum vertical scale ceiling (e.g. 10 W)
}

// Sparkline renders a crisp anti-aliased telemetry polyline with gradient fill,
// auto-ranged vertical bounds (eliminating wasted dead space on positive-only
// power bank sessions), optional peak caption, and pointer hover inspection.
func Sparkline(opts SparklineOpts) ui.Element {
	if opts.Height <= 0 {
		opts.Height = 68
	}
	if opts.Color == (s.Color{}) {
		opts.Color = theme.Ink.Accent
	}
	if opts.NegColor == (s.Color{}) {
		opts.NegColor = theme.Ink.PortC1
	}
	if opts.MaxFloor <= 0 {
		opts.MaxFloor = 10
	}

	hoverX := ui.NewSignal[float32](-1)

	// Compute bounds & peak once from samples.
	lo, hi := 0.0, opts.MaxFloor
	peak := 0.0
	hasNeg := false
	for _, pt := range opts.Samples {
		if pt.Value < 0 {
			hasNeg = true
		}
		if math.Abs(pt.Value) > peak {
			peak = math.Abs(pt.Value)
		}
		if pt.Value > hi {
			hi = pt.Value
		}
		if opts.Signed && pt.Value < lo {
			lo = pt.Value
		}
	}
	// Add gentle headroom so curves never kiss the top clip edge.
	hi = hi * 1.12
	if hasNeg {
		lo = lo * 1.12
	} else {
		lo = 0
	}

	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		var canvas ui.Element
		canvas = ui.Box().Ref(&canvas).Style(
			s.Width(s.Fill),
			s.Height(opts.Height),
		)
		if opts.Interactive {
			canvas.OnPointerMove(func(x, _ float32) {
				b := canvas.Bounds()
				if b.W > 0 {
					hoverX.Set(x - b.X)
					canvas.Repaint()
				}
			}).OnHover(func(in bool) {
				if !in {
					hoverX.Set(-1)
					canvas.Repaint()
				}
			})
		}

		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			n := len(opts.Samples)
			if r.W <= 2 || r.H <= 2 {
				return
			}
			t := p.Theme()
			dividerCol := t.Resolve(theme.Ink.Divider)
			posCol := t.Resolve(opts.Color)
			negCol := t.Resolve(opts.NegColor)

			// Baseline (zero line or bottom rail).
			span := hi - lo
			if span <= 0 {
				span = 1
			}
			yOf := func(v float64) float32 {
				norm := (v - lo) / span
				if norm < 0 {
					norm = 0
				} else if norm > 1 {
					norm = 1
				}
				return r.Y + r.H - 3 - float32(norm)*(r.H-6)
			}
			zeroY := yOf(0)
			p.Line(r.X, zeroY, r.X+r.W, zeroY, 1, dividerCol)

			if n < 2 {
				return
			}
			pts := make([][2]float32, n)
			step := r.W / float32(n-1)
			for i, smp := range opts.Samples {
				pts[i] = [2]float32{r.X + float32(i)*step, yOf(smp.Value)}
			}

			// Gradient area fill beneath the curve.
			var area ui.Path
			area.MoveTo(pts[0][0], zeroY)
			for _, pt := range pts {
				area.LineTo(pt[0], pt[1])
			}
			area.LineTo(pts[n-1][0], zeroY)
			area.Close()

			lastVal := opts.Samples[n-1].Value
			activeCol := posCol
			if opts.Signed && lastVal < -0.2 {
				activeCol = negCol
			}
			// Uniform low-opacity tint avoids 8-bit vertical gradient Mach banding
			// on both dark and light surfaces (U-01) while keeping curve area legible.
			fillAlpha := float32(0.075)
			if !t.Dark {
				fillAlpha = 0.09
			}
			p.FillPath(&area, activeCol.Alpha(fillAlpha))

			// Subtle mid-height reference hairline for visual scale calibration.
			midY := r.Y + (zeroY-r.Y)*0.5
			if zeroY-r.Y > 24 {
				p.Line(r.X, midY, r.X+r.W, midY, 1, dividerCol.Alpha(0.55))
			}

			// Crisp main stroke.
			p.StrokePolyline(pts, 1.75, activeCol)

			// Interactive hover crosshair & value pill.
			hx := hoverX.Peek()
			if opts.Interactive && hx >= 0 && hx <= r.W {
				idx := int(math.Round(float64(hx / step)))
				idx = min(max(idx, 0), n-1)
				pt := pts[idx]
				smp := opts.Samples[idx]

				p.Line(pt[0], r.Y+2, pt[0], r.Y+r.H-2, 1, t.Resolve(theme.Ink.BorderStrong))
				dotCol := posCol
				if opts.Signed && smp.Value < -0.2 {
					dotCol = negCol
				}
				p.Fill(ui.Rect{X: pt[0] - 3.5, Y: pt[1] - 3.5, W: 7, H: 7}, dotCol, 3.5)

				var label string
				if opts.Signed {
					if smp.Value > 0.05 {
						label = fmt.Sprintf("+%.1f W", smp.Value)
					} else if smp.Value < -0.05 {
						label = fmt.Sprintf("−%.1f W", math.Abs(smp.Value))
					} else {
						label = "0.0 W"
					}
				} else {
					label = fmt.Sprintf("%.1f W", math.Abs(smp.Value))
				}
				lay := p.ShapeText(label, s.Of(theme.StMono, s.FontSize(11), s.FontWeight(theme.WeightMedium)), 0)
				boxW := lay.Width + 12
				boxH := float32(20)
				bx := pt[0] - boxW/2
				if bx < r.X+2 {
					bx = r.X + 2
				}
				if bx+boxW > r.X+r.W-2 {
					bx = r.X + r.W - 2 - boxW
				}
				by := r.Y + 2
				box := ui.Rect{X: bx, Y: by, W: boxW, H: boxH}
				p.Fill(box, t.Resolve(theme.Ink.Card), 6)
				p.Border(box, t.Resolve(theme.Ink.BorderStrong), 1, 6)
				p.Text(lay, bx+6, by+(boxH-lay.Height)/2, t.Resolve(theme.Ink.Text))
			}
		})

		if opts.ShowMeta && len(opts.Samples) > 0 {
			peakStr := fmt.Sprintf("%.0f W", math.Round(peak))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(locales.SparkWindow()).Style(StMetaText)
				ui.Text(locales.SparkPeak(peakStr)).Style(StMetaText, theme.StMono)
			})
		}
	})
}

// PortHistoryOpts configures the 6-hour stacked per-port power history chart.
type PortHistoryOpts struct {
	History     *device.PortHistory
	Height      float32
	MaxFloor    float64
	ShowMeta    bool
	WindowLabel string
	EmptyLabel  string
}

// PortHistoryChart renders a charger's paginated 6-hour port history (0x020C)
// at the exact same height and visual grammar as Sparkline, using stacked
// low-opacity port color bands (C1/C2/C3) beneath a crisp total-power stroke.
func PortHistoryChart(opts PortHistoryOpts) ui.Element {
	if opts.Height <= 0 {
		opts.Height = 96
	}
	if opts.MaxFloor <= 0 {
		opts.MaxFloor = 20
	}

	hoverX := ui.NewSignal[float32](-1)

	var samples []device.PortHistorySample
	if opts.History != nil {
		samples = opts.History.Samples
	}
	peak := 0.0
	hi := opts.MaxFloor
	for _, smp := range samples {
		tot := smp.TotalPowerW()
		if tot > peak {
			peak = tot
		}
		if tot > hi {
			hi = tot
		}
	}
	hi = hi * 1.12

	portColors := [3]s.Color{theme.Ink.PortC1, theme.Ink.PortC2, theme.Ink.PortC3}

	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		var canvas ui.Element
		canvas = ui.Box().Ref(&canvas).Style(
			s.Width(s.Fill),
			s.Height(opts.Height),
		)
		if len(samples) >= 2 {
			canvas.OnPointerMove(func(x, _ float32) {
				b := canvas.Bounds()
				if b.W > 0 {
					hoverX.Set(x - b.X)
					canvas.Repaint()
				}
			}).OnHover(func(in bool) {
				if !in {
					hoverX.Set(-1)
					canvas.Repaint()
				}
			})
		}

		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W <= 2 || r.H <= 2 {
				return
			}
			t := p.Theme()
			dividerCol := t.Resolve(theme.Ink.Divider)
			zeroY := r.Y + r.H - 3
			p.Line(r.X, zeroY, r.X+r.W, zeroY, 1, dividerCol)

			n := len(samples)
			if n < 2 {
				if opts.EmptyLabel != "" {
					lay := p.ShapeText(opts.EmptyLabel, s.Of(s.FontSize(12), s.FontWeight(theme.WeightRegular)), 0)
					p.Text(lay, r.X+(r.W-lay.Width)/2, r.Y+(r.H-lay.Height)/2, t.Resolve(theme.Ink.TextMuted))
				}
				return
			}

			yOf := func(v float64) float32 {
				norm := v / hi
				if norm < 0 {
					norm = 0
				} else if norm > 1 {
					norm = 1
				}
				return r.Y + r.H - 3 - float32(norm)*(r.H-6)
			}

			midY := r.Y + (zeroY-r.Y)*0.5
			if zeroY-r.Y > 24 {
				p.Line(r.X, midY, r.X+r.W, midY, 1, dividerCol.Alpha(0.55))
			}

			step := r.W / float32(n-1)
			// Build cumulative Y layers [base=0, c1, c1+c2, c1+c2+c3].
			cum := make([][4]float32, n)
			topPts := make([][2]float32, n)
			for i, smp := range samples {
				x := r.X + float32(i)*step
				acc := 0.0
				cum[i][0] = zeroY
				for k := range 3 {
					if smp.Ports[k].Present {
						acc += smp.Ports[k].PowerW
					}
					cum[i][k+1] = yOf(acc)
				}
				topPts[i] = [2]float32{x, cum[i][3]}
			}

			bandAlpha := float32(0.14)
			if !t.Dark {
				bandAlpha = 0.16
			}
			for k := range 3 {
				var band ui.Path
				band.MoveTo(r.X, cum[0][k])
				for i := range n {
					band.LineTo(r.X+float32(i)*step, cum[i][k+1])
				}
				for i := n - 1; i >= 0; i-- {
					band.LineTo(r.X+float32(i)*step, cum[i][k])
				}
				band.Close()
				p.FillPath(&band, t.Resolve(portColors[k]).Alpha(bandAlpha))
			}

			strokeCol := t.Resolve(theme.Ink.PortC1)
			p.StrokePolyline(topPts, 1.75, strokeCol)

			hx := hoverX.Peek()
			if hx >= 0 && hx <= r.W {
				idx := int(math.Round(float64(hx / step)))
				idx = min(max(idx, 0), n-1)
				pt := topPts[idx]
				smp := samples[idx]
				p.Line(pt[0], r.Y+2, pt[0], r.Y+r.H-2, 1, t.Resolve(theme.Ink.BorderStrong))
				p.Fill(ui.Rect{X: pt[0] - 3.5, Y: pt[1] - 3.5, W: 7, H: 7}, strokeCol, 3.5)

				spanMin := 360
				if opts.History != nil && opts.History.SpanMinutes > 0 {
					spanMin = opts.History.SpanMinutes
				}
				minsAgo := int(math.Round(float64(n-1-idx) / float64(n-1) * float64(spanMin)))
				var timeTag string
				switch {
				case minsAgo == 0:
					timeTag = "0m"
				case minsAgo >= 60:
					timeTag = fmt.Sprintf("−%dh%02dm", minsAgo/60, minsAgo%60)
				default:
					timeTag = fmt.Sprintf("−%dm", minsAgo)
				}
				label := fmt.Sprintf("%s · %.1f W", timeTag, smp.TotalPowerW())
				lay := p.ShapeText(label, s.Of(theme.StMono, s.FontSize(11), s.FontWeight(theme.WeightMedium)), 0)
				boxW := lay.Width + 12
				boxH := float32(20)
				bx := pt[0] - boxW/2
				if bx < r.X+2 {
					bx = r.X + 2
				}
				if bx+boxW > r.X+r.W-2 {
					bx = r.X + r.W - 2 - boxW
				}
				by := r.Y + 2
				box := ui.Rect{X: bx, Y: by, W: boxW, H: boxH}
				p.Fill(box, t.Resolve(theme.Ink.Card), 6)
				p.Border(box, t.Resolve(theme.Ink.BorderStrong), 1, 6)
				p.Text(lay, bx+6, by+(boxH-lay.Height)/2, t.Resolve(theme.Ink.Text))
			}
		})

		if opts.ShowMeta {
			peakStr := fmt.Sprintf("%.0f W", math.Round(peak))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(opts.WindowLabel).Style(StMetaText)
				if len(samples) >= 2 {
					ui.Text(locales.SparkPeak(peakStr)).Style(StMetaText, theme.StMono)
				}
			})
		}
	})
}

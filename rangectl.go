package retro

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ProgressBarStyle is the sunken white well with blue barber stripes.
type ProgressBarStyle struct {
	// Progress is the completed fraction in [0, 1].
	Progress float32
	// Indeterminate fills the well with moving stripes: the only motion in
	// the design system (linear, no easing).
	Indeterminate bool
	Height        unit.Dp

	th *Theme
}

// ProgressBar returns a progress bar showing progress in [0, 1].
func ProgressBar(th *Theme, progress float32) ProgressBarStyle {
	return ProgressBarStyle{Progress: progress, Height: 14, th: th}
}

// Layout draws the bar across the available width.
func (p ProgressBarStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := p.th
	size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(p.Height))
	t := px(gtx, 1)
	th.Bevel(BevelSunken, Solid(th.SurfaceInset)).Paint(gtx, size)
	inner := image.Rectangle{Max: size}.Inset(t)
	// 6px header-blue-2, 4px header-blue-3.
	brush := stripes{A: th.HeaderBlue2, B: th.HeaderBlue3, On: 6 * t, Period: 10 * t}
	if p.Indeterminate {
		// One period (10px) every half second.
		const period = 500 * time.Millisecond
		brush.Phase = int(gtx.Now.UnixNano()%int64(period)*int64(brush.Period)/int64(period)) + inner.Min.X
		brush.Paint(gtx.Ops, inner)
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(period / 10)})
		return layout.Dimensions{Size: size}
	}
	w := int(clamp1(p.Progress)*float32(inner.Dx()) + 0.5)
	brush.Phase = inner.Min.X
	brush.Paint(gtx.Ops, image.Rect(inner.Min.X, inner.Min.Y, inner.Min.X+w, inner.Max.Y))
	return layout.Dimensions{Size: size}
}

// SliderStyle is a 4px sunken track with a raised 12×18 thumb.
type SliderStyle struct {
	Float *widget.Float
	th    *Theme
}

// Slider returns a horizontal slider bound to f, whose Value is in [0, 1].
func Slider(th *Theme, f *widget.Float) SliderStyle {
	return SliderStyle{Float: f, th: th}
}

// Layout draws the slider across the available width.
func (s SliderStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	thumbW, h := gtx.Dp(12), gtx.Dp(18)
	width := max(gtx.Constraints.Max.X, 2*thumbW)
	size := image.Pt(width, h)
	enabled := gtx.Enabled()

	// The value maps to the travel of the thumb center.
	travel := width - thumbW
	fst := op.Offset(image.Pt(thumbW/2, 0)).Push(gtx.Ops)
	fgtx := gtx
	fgtx.Constraints = layout.Exact(image.Pt(travel, h))
	s.Float.Layout(fgtx, layout.Horizontal, unit.Dp(6))
	fst.Pop()

	trackH := gtx.Dp(4)
	m := gtx.Dp(6)
	track := image.Rect(m, (h-trackH)/2, width-m, (h-trackH)/2+trackH)
	paintBevel(gtx, track, th.Bevel(BevelSunken, Solid(th.Surface2)))

	x := int(clamp1(s.Float.Value)*float32(travel) + 0.5)
	thumb := th.Bevel(BevelRaisedStrong, th.Gradients.Button)
	switch {
	case !enabled:
		thumb.Background = Solid(th.Surface2)
		thumb.Colors.Outline = th.BorderDark
	case s.Float.Dragging():
		thumb.Background = th.Gradients.ButtonPressed
	}
	paintBevel(gtx, image.Rect(x, 0, x+thumbW, h), thumb)
	return layout.Dimensions{Size: size}
}

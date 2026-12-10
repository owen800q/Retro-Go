package retro

import (
	"image"
	"time"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/text"
)

// TooltipDelay is how long the pointer must rest on an area before its
// tooltip shows.
const TooltipDelay = 500 * time.Millisecond

// Tip holds the hover state of a tooltip area.
type Tip struct {
	hover    gesture.Hover
	hovering bool
	since    time.Time
}

// TooltipStyle shows a pale yellow bubble with a 1px black border below an
// area after the pointer rests on it.
type TooltipStyle struct {
	Text string

	state *Tip
	th    *Theme
}

// Tooltip returns a tooltip area with the given text.
func Tooltip(th *Theme, state *Tip, txt string) TooltipStyle {
	return TooltipStyle{Text: txt, state: state, th: th}
}

// Layout draws w and, while hovered long enough, the tooltip below it.
func (t TooltipStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	s := t.state
	dims := w(gtx)
	hovered := s.hover.Update(gtx.Source)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	s.hover.Add(gtx.Ops)
	st.Pop()
	pass.Pop()

	if !hovered || t.Text == "" {
		s.hovering = false
		return dims
	}
	if !s.hovering {
		s.hovering = true
		s.since = gtx.Now
	}
	if due := s.since.Add(TooltipDelay); gtx.Now.Before(due) {
		gtx.Execute(op.InvalidateCmd{At: due})
		return dims
	}
	macro := op.Record(gtx.Ops)
	ot := op.Offset(image.Pt(0, dims.Size.Y+gtx.Dp(4))).Push(gtx.Ops)
	bgtx := gtx
	bgtx.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(260), 1<<16)}
	TooltipLabel(t.th, t.Text)(bgtx)
	ot.Pop()
	op.Defer(gtx.Ops, macro.Stop())
	return dims
}

// TooltipLabel draws the tooltip bubble itself.
func TooltipLabel(th *Theme, txt string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		bev := th.Bevel(BevelFlat, Solid(th.TooltipBackground))
		bev.Colors.Flat = th.BorderBlack
		bev.Padding = layout.Inset{Top: 2, Bottom: 2, Left: 5, Right: 5}
		gtx.Constraints.Min = image.Point{}
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(260))
		return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			l := Body(th, txt)
			l.WrapPolicy = text.WrapWords
			return l.Layout(gtx)
		})
	}
}

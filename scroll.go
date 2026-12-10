package retro

import (
	"image"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ScrollBarWidth is the width of the classic scroll bar.
const ScrollBarWidth unit.Dp = 16

// ListState holds the state of a scrollable list with a classic 16px
// scroll bar: arrow buttons, a dithered track and a raised thumb.
type ListState struct {
	layout.List

	bar        widget.Scrollbar
	up, down   widget.Clickable
	scrollable bool
}

// ListStyle lays out a vertical list and shows the scroll bar when the
// content does not fit.
type ListStyle struct {
	// AlwaysShowBar keeps the scroll bar visible when everything fits.
	AlwaysShowBar bool

	state *ListState
	th    *Theme
}

// List returns a scrollable list for state.
func List(th *Theme, state *ListState) ListStyle {
	return ListStyle{state: state, th: th}
}

// Layout the list and its scroll bar.
func (l ListStyle) Layout(gtx layout.Context, length int, w layout.ListElement) layout.Dimensions {
	s := l.state
	s.Axis = layout.Vertical
	barW := gtx.Dp(ScrollBarWidth)
	show := (s.scrollable || l.AlwaysShowBar) && gtx.Constraints.Max.X > barW

	if s.up.Clicked(gtx) {
		s.Position.Offset -= gtx.Dp(20)
		s.Position.BeforeEnd = true
	}
	if s.down.Clicked(gtx) {
		s.Position.Offset += gtx.Dp(20)
	}

	lgtx := gtx
	if show {
		lgtx.Constraints.Max.X -= barW
		lgtx.Constraints.Min.X = max(0, lgtx.Constraints.Min.X-barW)
	}
	dims := s.List.Layout(lgtx, length, w)

	viewport := dims.Size.Y
	start, end := fromListPosition(s.Position, length, viewport)
	scrollable := length > 0 && end-start < 1
	if scrollable != s.scrollable {
		s.scrollable = scrollable
		gtx.Execute(op.InvalidateCmd{})
	}
	if !show {
		return dims
	}

	st := op.Offset(image.Pt(dims.Size.X, 0)).Push(gtx.Ops)
	bgtx := gtx
	bgtx.Constraints = layout.Exact(image.Pt(barW, viewport))
	if !scrollable {
		bgtx = bgtx.Disabled()
	}
	l.layoutBar(bgtx, start, end)
	st.Pop()
	if delta := s.bar.ScrollDistance(); delta != 0 {
		s.List.ScrollBy(delta * float32(length))
	}
	dims.Size.X += barW
	return dims
}

// layoutBar draws a vertical scroll bar filling the exact constraints.
func (l ListStyle) layoutBar(gtx layout.Context, start, end float32) layout.Dimensions {
	th, s := l.th, l.state
	size := gtx.Constraints.Min
	w := size.X
	enabled := gtx.Enabled()

	dither{A: th.Surface3, B: th.Surface, Cell: px(gtx, 1)}.Paint(gtx.Ops, image.Rectangle{Max: size})
	if size.Y < 2*w {
		return layout.Dimensions{Size: size}
	}

	arrow := func(gtx layout.Context, c *widget.Clickable, g Glyph) layout.Dimensions {
		return c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			bev := th.Bevel(BevelRaisedStrong, th.Gradients.Button)
			bev.Colors.Outline = th.BorderDark
			off := image.Point{}
			fg := th.Foreground
			switch {
			case !enabled:
				fg = th.ForegroundDisabled
			case c.Pressed():
				bev.Kind = BevelSunkenStrong
				off = image.Pt(px(gtx, 1), px(gtx, 1))
			case c.Hovered():
				bev.Background = th.Gradients.ButtonHover
			}
			sq := image.Pt(w, w)
			bev.Paint(gtx, sq)
			g.paintCentered(gtx, fg, image.Rectangle{Max: sq}, off)
			return layout.Dimensions{Size: sq}
		})
	}
	arrow(gtx, &s.up, GlyphArrowUp)
	dst := op.Offset(image.Pt(0, size.Y-w)).Push(gtx.Ops)
	arrow(gtx, &s.down, GlyphArrowDown)
	dst.Pop()

	// Track between the arrow buttons.
	trackLen := size.Y - 2*w
	defer op.Offset(image.Pt(0, w)).Push(gtx.Ops).Pop()
	tgtx := gtx
	tgtx.Constraints = layout.Exact(image.Pt(w, trackLen))
	s.bar.Update(tgtx, layout.Vertical, start, end)

	area := clip.Rect{Max: image.Pt(w, trackLen)}
	ast := area.Push(gtx.Ops)
	s.bar.AddDrag(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	ast2 := area.Push(gtx.Ops)
	s.bar.AddTrack(gtx.Ops)
	ast2.Pop()
	pass.Pop()
	ast.Pop()

	if !enabled || end-start >= 1 {
		return layout.Dimensions{Size: size}
	}
	thumbStart := int(start*float32(trackLen) + 0.5)
	thumbLen := max(int((end-start)*float32(trackLen)+0.5), gtx.Dp(12))
	if thumbStart+thumbLen > trackLen {
		thumbStart = max(0, trackLen-thumbLen)
	}
	thumbLen = min(thumbLen, trackLen)
	tst := op.Offset(image.Pt(0, thumbStart)).Push(gtx.Ops)
	bev := th.Bevel(BevelRaisedStrong, th.Gradients.Button)
	bev.Colors.Outline = th.BorderDark
	if s.bar.IndicatorHovered() || s.bar.Dragging() {
		bev.Background = th.Gradients.ButtonHover
	}
	bev.Paint(gtx, image.Pt(w, thumbLen))
	pass = pointer.PassOp{}.Push(gtx.Ops)
	ist := clip.Rect{Max: image.Pt(w, thumbLen)}.Push(gtx.Ops)
	s.bar.AddIndicator(gtx.Ops)
	ist.Pop()
	pass.Pop()
	tst.Pop()
	return layout.Dimensions{Size: size}
}

// fromListPosition converts a list position to the visible fraction of the
// content, as [gioui.org/widget/material] does for its scroll bars.
func fromListPosition(lp layout.Position, elements int, majorAxisSize int) (start, end float32) {
	if elements == 0 || lp.Length <= 0 {
		return 0, 1
	}
	lengthEstPx := float32(lp.Length)
	elementLenEstPx := lengthEstPx / float32(elements)
	listOffsetF := float32(lp.Offset)
	listOffsetL := float32(lp.OffsetLast)
	viewportStart := clamp1((float32(lp.First)*elementLenEstPx + listOffsetF) / lengthEstPx)
	viewportEnd := clamp1((float32(lp.First+lp.Count)*elementLenEstPx + listOffsetL) / lengthEstPx)
	viewportFraction := viewportEnd - viewportStart
	visiblePx := float32(majorAxisSize)
	visibleFraction := visiblePx / lengthEstPx
	err := visibleFraction - viewportFraction
	adjStart := viewportStart
	adjEnd := viewportEnd
	if viewportFraction < 1 {
		startShare := viewportStart / (1 - viewportFraction)
		endShare := (1 - viewportEnd) / (1 - viewportFraction)
		adjStart -= startShare * err
		adjEnd += endShare * err
	}
	return clamp1(adjStart), clamp1(adjEnd)
}

func clamp1(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

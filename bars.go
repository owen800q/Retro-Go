package retro

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// ToolbarStyle is the application toolbar: a pale vertical gradient with a
// mid-gray line below it.
type ToolbarStyle struct {
	Background Brush
	Padding    layout.Inset
	// Gap is the space between items.
	Gap unit.Dp

	th *Theme
}

// Toolbar returns the application toolbar. Fill it with ToolbarButton,
// ToolbarSeparator and any other widgets.
func Toolbar(th *Theme) ToolbarStyle {
	return ToolbarStyle{
		Background: th.Gradients.Toolbar,
		Padding:    layout.Inset{Top: 3, Bottom: 3, Left: 4, Right: 4},
		Gap:        2,
		th:         th,
	}
}

// Layout draws the toolbar across the available width.
func (t ToolbarStyle) Layout(gtx layout.Context, items ...layout.Widget) layout.Dimensions {
	th := t.th
	line := px(gtx, 1)
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	m := op.Record(gtx.Ops)
	dims := t.Padding.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := make([]layout.FlexChild, 0, 2*len(items))
		for i, w := range items {
			if i > 0 {
				children = append(children, layout.Rigid(layout.Spacer{Width: t.Gap}.Layout))
			}
			children = append(children, layout.Rigid(w))
		}
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
	})
	call := m.Stop()
	dims.Size.Y += line
	if t.Background != nil {
		t.Background.Paint(gtx.Ops, image.Rect(0, 0, dims.Size.X, dims.Size.Y-line))
	}
	fillRect(gtx.Ops, th.BorderMid, image.Rect(0, dims.Size.Y-line, dims.Size.X, dims.Size.Y))
	call.Add(gtx.Ops)
	return dims
}

// ToolbarSeparator is the vertical etched separator of toolbars and status
// bars: a dark line over a light one, 18px tall.
func ToolbarSeparator(th *Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		t := px(gtx, 1)
		m := gtx.Dp(3)
		h := gtx.Dp(18)
		fillRect(gtx.Ops, th.BorderDark, image.Rect(m, 0, m+t, h))
		fillRect(gtx.Ops, th.BorderLight, image.Rect(m+t, 0, m+2*t, h))
		return layout.Dimensions{Size: image.Pt(2*m+2*t, h)}
	}
}

// Separator is the horizontal etched line (dark over light) used between
// menu items and form sections. It fills the available width.
func Separator(th *Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		t := px(gtx, 1)
		m := gtx.Dp(2)
		w := gtx.Constraints.Max.X
		fillRect(gtx.Ops, th.BorderDark, image.Rect(0, m, w, m+t))
		fillRect(gtx.Ops, th.BorderLight, image.Rect(0, m+t, w, m+2*t))
		return layout.Dimensions{Size: image.Pt(w, 2*m+2*t)}
	}
}

// StatusBarStyle is the sunken status bar pinned to the bottom of a
// window. Its text is 10px.
type StatusBarStyle struct {
	Background Brush
	Padding    layout.Inset
	MinHeight  unit.Dp

	th *Theme
}

// StatusBar returns the status bar.
func StatusBar(th *Theme) StatusBarStyle {
	return StatusBarStyle{
		Background: Solid(th.Surface2),
		Padding:    layout.Inset{Top: 1, Bottom: 1, Left: 5, Right: 5},
		MinHeight:  18,
		th:         th,
	}
}

// Layout draws the status bar across the available width. left is placed
// at the start and right at the end; either may be nil.
func (s StatusBarStyle) Layout(gtx layout.Context, left, right layout.Widget) layout.Dimensions {
	bev := s.th.Bevel(BevelSunken, s.Background)
	bev.Padding = s.Padding
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(s.MinHeight))
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		empty := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
		if left == nil {
			left = empty
		}
		if right == nil {
			right = empty
		}
		h := gtx.Constraints.Min.Y
		gtx.Constraints.Min.Y = 0
		m := op.Record(gtx.Ops)
		dims := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, left),
			layout.Rigid(right),
		)
		call := m.Stop()
		// Center the row in the minimum height.
		st := op.Offset(image.Pt(0, max(0, (h-dims.Size.Y)/2))).Push(gtx.Ops)
		call.Add(gtx.Ops)
		st.Pop()
		dims.Size.Y = max(dims.Size.Y, h)
		return dims
	})
}

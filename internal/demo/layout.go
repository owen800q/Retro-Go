package demo

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

type (
	C = layout.Context
	D = layout.Dimensions
	W = layout.Widget
)

// row lays out widgets left to right with a gap between them.
func row(align layout.Alignment, gap unit.Dp, ws ...W) W {
	return func(gtx C) D {
		children := make([]layout.FlexChild, 0, 2*len(ws))
		for i, w := range ws {
			if i > 0 && gap > 0 {
				children = append(children, layout.Rigid(layout.Spacer{Width: gap}.Layout))
			}
			children = append(children, layout.Rigid(w))
		}
		gtx.Constraints.Min = image.Point{}
		return layout.Flex{Alignment: align}.Layout(gtx, children...)
	}
}

// col stacks widgets top to bottom with a gap between them.
func col(gap unit.Dp, ws ...W) W {
	return func(gtx C) D {
		children := make([]layout.FlexChild, 0, 2*len(ws))
		for i, w := range ws {
			if i > 0 && gap > 0 {
				children = append(children, layout.Rigid(layout.Spacer{Height: gap}.Layout))
			}
			children = append(children, layout.Rigid(w))
		}
		gtx.Constraints.Min.Y = 0
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

// columns lays out widgets side by side in equally wide columns.
func columns(gap unit.Dp, ws ...W) W {
	return func(gtx C) D {
		children := make([]layout.FlexChild, 0, 2*len(ws))
		for i, w := range ws {
			if i > 0 && gap > 0 {
				children = append(children, layout.Rigid(layout.Spacer{Width: gap}.Layout))
			}
			children = append(children, layout.Flexed(1, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return w(gtx)
			}))
		}
		return layout.Flex{}.Layout(gtx, children...)
	}
}

// sized fixes the width and/or height of w; zero leaves an axis alone.
func sized(width, height unit.Dp, w W) W {
	return func(gtx C) D {
		if width > 0 {
			x := min(gtx.Dp(width), gtx.Constraints.Max.X)
			gtx.Constraints.Min.X, gtx.Constraints.Max.X = x, x
		}
		if height > 0 {
			y := min(gtx.Dp(height), gtx.Constraints.Max.Y)
			gtx.Constraints.Min.Y, gtx.Constraints.Max.Y = y, y
		}
		return w(gtx)
	}
}

// loose removes the minimum constraints of w.
func loose(w W) W {
	return func(gtx C) D {
		gtx.Constraints.Min = image.Point{}
		return w(gtx)
	}
}

// disabled lays out w in a disabled context.
func disabled(w W) W {
	return func(gtx C) D { return w(gtx.Disabled()) }
}

// inset pads w.
func inset(in layout.Inset, w W) W {
	return func(gtx C) D { return in.Layout(gtx, w) }
}

// wrap lays out widgets left to right, breaking into a new line when the
// width is exhausted.
func wrap(gap, lineGap unit.Dp, ws ...W) W {
	return func(gtx C) D {
		g, lg := gtx.Dp(gap), gtx.Dp(lineGap)
		maxX := gtx.Constraints.Max.X
		cgtx := gtx
		cgtx.Constraints.Min = image.Point{}
		x, y, lineH, width := 0, 0, 0, 0
		for _, w := range ws {
			m := op.Record(gtx.Ops)
			d := w(cgtx)
			call := m.Stop()
			if x > 0 && x+d.Size.X > maxX {
				x = 0
				y += lineH + lg
				lineH = 0
			}
			st := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
			call.Add(gtx.Ops)
			st.Pop()
			x += d.Size.X
			width = max(width, x)
			x += g
			lineH = max(lineH, d.Size.Y)
		}
		return D{Size: image.Pt(width, y+lineH)}
	}
}

// discard starts recording operations that are thrown away when the
// returned function is called. It is used to measure widgets.
func discard(gtx C) func() {
	m := op.Record(gtx.Ops)
	return func() { m.Stop() }
}

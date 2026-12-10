package retro

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ListBox holds the state of a list box. The selection is solid amber with
// black text.
type ListBox struct {
	// Selected is the index of the selected item, or -1 for none.
	Selected int
	ListState

	clicks  []widget.Clickable
	changed bool
}

// Changed reports whether the user changed the selection since the last
// call.
func (l *ListBox) Changed() bool {
	c := l.changed
	l.changed = false
	return c
}

// ListBoxStyle draws a white sunken list of text rows.
type ListBoxStyle struct {
	Items []string
	// Disabled reports whether item i cannot be selected. May be nil.
	Disabled func(i int) bool
	TextSize unit.Sp

	state *ListBox
	th    *Theme
}

// ListBoxOf returns a list box showing items.
func ListBoxOf(th *Theme, state *ListBox, items []string) ListBoxStyle {
	return ListBoxStyle{Items: items, TextSize: th.TextSize, state: state, th: th}
}

// Layout draws the list box. It fills the available width and the minimum
// height constraint.
func (l ListBoxStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := l.th, l.state
	if len(s.clicks) < len(l.Items) {
		s.clicks = append(s.clicks, make([]widget.Clickable, len(l.Items)-len(s.clicks))...)
	}
	enabled := gtx.Enabled()
	for i := range l.Items {
		if s.clicks[i].Clicked(gtx) && !l.disabled(i) && s.Selected != i {
			s.Selected = i
			s.changed = true
		}
	}
	bg := th.SurfaceInset
	if !enabled {
		bg = th.Surface2
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return th.Bevel(BevelSunkenStrong, Solid(bg)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return List(th, &s.ListState).Layout(gtx, len(l.Items), func(gtx layout.Context, i int) layout.Dimensions {
			off := l.disabled(i)
			if off {
				gtx = gtx.Disabled()
			}
			return rowItem(gtx, th, &s.clicks[i], s.Selected == i, l.Items[i], l.TextSize, layout.Inset{Top: 2, Bottom: 2, Left: 6, Right: 6})
		})
	})
}

func (l ListBoxStyle) disabled(i int) bool {
	return l.Disabled != nil && l.Disabled(i)
}

// rowItem draws a full-width selectable text row: pale amber on hover,
// solid amber when selected.
func rowItem(gtx layout.Context, th *Theme, click *widget.Clickable, selected bool, txt string, size unit.Sp, pad layout.Inset) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fg := th.Foreground
		var bg color.NRGBA
		switch {
		case !gtx.Enabled():
			fg = th.ForegroundDisabled
		case selected:
			bg, fg = th.Accent, th.ForegroundOnAccent
		case click.Hovered():
			bg = th.AccentPale
		}
		m := op.Record(gtx.Ops)
		dims := pad.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			l := Label(th, size, txt)
			l.Color = fg
			l.MaxLines = 1
			return l.Layout(gtx)
		})
		call := m.Stop()
		dims.Size.X = max(dims.Size.X, gtx.Constraints.Min.X)
		fillRect(gtx.Ops, bg, image.Rectangle{Max: dims.Size})
		call.Add(gtx.Ops)
		return dims
	})
}

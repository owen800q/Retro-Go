package retro

import (
	"image"
	"image/color"
	"math"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// TabItem describes one tab of a TabControl.
type TabItem struct {
	Title    string
	Disabled bool
}

// Tabs holds the state of a tab control.
type Tabs struct {
	// Selected is the index of the active tab.
	Selected int

	clicks  []widget.Clickable
	changed bool
}

// Changed reports whether the user switched tabs since the last call.
func (t *Tabs) Changed() bool {
	c := t.changed
	t.changed = false
	return c
}

// TabControlStyle is a strip of slanted tabs over a raised page panel. The
// active tab is header blue with white bold text.
type TabControlStyle struct {
	Items    []TabItem
	TextSize unit.Sp
	// Background is the fill of the page panel.
	Background Brush
	// Padding is the page padding (10, 8 by default).
	Padding layout.Inset

	state *Tabs
	th    *Theme
}

// TabControl returns a tab control for the given tabs.
func TabControl(th *Theme, state *Tabs, items ...TabItem) TabControlStyle {
	return TabControlStyle{
		Items:      items,
		TextSize:   th.TextSize,
		Background: Solid(th.Surface2),
		Padding:    layout.Inset{Top: 8, Bottom: 8, Left: 10, Right: 10},
		state:      state,
		th:         th,
	}
}

// Layout draws the tab strip and the page of the selected tab. page is
// called with the index of the selected tab. The control fills the
// available width and the minimum height constraint.
func (t TabControlStyle) Layout(gtx layout.Context, page func(gtx layout.Context, index int) layout.Dimensions) layout.Dimensions {
	th, s := t.th, t.state
	if len(s.clicks) < len(t.Items) {
		s.clicks = append(s.clicks, make([]widget.Clickable, len(t.Items)-len(s.clicks))...)
	}
	for i, it := range t.Items {
		if s.clicks[i].Clicked(gtx) && !it.Disabled && gtx.Enabled() && s.Selected != i {
			s.Selected = i
			s.changed = true
		}
	}
	if s.Selected >= len(t.Items) {
		s.Selected = max(0, len(t.Items)-1)
	}

	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return t.layoutStrip(gtx)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			bev := th.Bevel(BevelRaisedStrong, t.Background)
			bev.Padding = t.Padding
			return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if page == nil || len(t.Items) == 0 {
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}
				if !gtx.Enabled() {
					gtx = gtx.Disabled()
				}
				return page(gtx, s.Selected)
			})
		}),
	)
}

func (t TabControlStyle) layoutStrip(gtx layout.Context) layout.Dimensions {
	th, s := t.th, t.state
	line := px(gtx, 1)
	width := gtx.Constraints.Max.X
	if gtx.Constraints.Min.X == 0 {
		width = 0
	}
	// Lay the tabs out bottom-aligned on the dark baseline; a tab overlaps
	// the baseline by 1px so the active tab covers it.
	type laid struct {
		call op.CallOp
		size image.Point
	}
	tabs := make([]laid, len(t.Items))
	stripH := 0
	for i, it := range t.Items {
		m := op.Record(gtx.Ops)
		igtx := gtx
		igtx.Constraints = layout.Constraints{Max: gtx.Constraints.Max}
		if it.Disabled {
			igtx = igtx.Disabled()
		}
		d := s.clicks[i].Layout(igtx, func(gtx layout.Context) layout.Dimensions {
			semantic.Button.Add(gtx.Ops)
			return t.layoutTab(gtx, it, i == s.Selected, s.clicks[i].Hovered())
		})
		tabs[i] = laid{m.Stop(), d.Size}
		stripH = max(stripH, d.Size.Y)
	}
	total := 0
	for _, tab := range tabs {
		total += tab.size.X + line
	}
	width = max(width, total)
	// The dark baseline first: the inactive tabs end on it and the active
	// tab covers it.
	fillRect(gtx.Ops, th.BorderDark, image.Rect(0, stripH-line, width, stripH))
	x := 0
	for _, tab := range tabs {
		st := op.Offset(image.Pt(x, stripH-tab.size.Y)).Push(gtx.Ops)
		tab.call.Add(gtx.Ops)
		st.Pop()
		x += tab.size.X + line
	}
	return layout.Dimensions{Size: image.Pt(width, stripH+gtx.Dp(4))}
}

func (t TabControlStyle) layoutTab(gtx layout.Context, it TabItem, selected, hovered bool) layout.Dimensions {
	th := t.th
	enabled := gtx.Enabled()
	bg, fg := th.Surface2, th.Foreground
	light, dark := th.BorderLight, th.BorderDark
	pad := layout.Inset{Top: 4, Bottom: 5, Left: 14, Right: 14}
	weight := font.Normal
	switch {
	case !enabled:
		fg = th.ForegroundDisabled
	case selected:
		bg, fg = th.HeaderBlue2, th.ForegroundOnHeader
		light, dark = th.HeaderGloss, color.NRGBA{}
		pad.Bottom = 6
		weight = font.Bold
	case hovered:
		bg = th.AccentSoft
	}
	m := op.Record(gtx.Ops)
	dims := pad.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		l := Label(th, t.TextSize, it.Title)
		l.Color = fg
		l.Font.Weight = weight
		l.MaxLines = 1
		return l.Layout(gtx)
	})
	call := m.Stop()
	paintTabShape(gtx, dims.Size, bg, light, dark)
	call.Add(gtx.Ops)
	return dims
}

// paintTabShape fills a trapezoid with 4px slanted sides, row by row so the
// edges stay aliased, and draws its light top/left and dark right/bottom
// pixel lines.
func paintTabShape(gtx layout.Context, size image.Point, bg, light, dark color.NRGBA) {
	t := px(gtx, 1)
	rows := size.Y / t
	if rows <= 0 || size.X <= 0 {
		return
	}
	slant := min(4, size.X/t/2)
	for row := 0; row < rows; row++ {
		// Horizontal inset of this row in design pixels.
		in := int(math.Ceil(float64(slant)*(1-(float64(row)+0.5)/float64(rows)) - 0.5))
		if in < 0 {
			in = 0
		}
		y0, y1 := row*t, (row+1)*t
		x0, x1 := in*t, size.X-in*t
		fillRect(gtx.Ops, bg, image.Rect(x0, y0, x1, y1))
		if row == 0 {
			fillRect(gtx.Ops, light, image.Rect(x0, y0, x1, y1))
		}
		if row == rows-1 {
			fillRect(gtx.Ops, dark, image.Rect(x0, y0, x1, y1))
		}
		fillRect(gtx.Ops, dark, image.Rect(x1-t, y0, x1, y1))
		fillRect(gtx.Ops, light, image.Rect(x0, y0, x0+t, y1))
	}
}

// GroupBoxStyle is the beveled fieldset with a bold legend floating on its
// top-left border.
type GroupBoxStyle struct {
	Title string
	// Background is the fill of the box and LegendBackground the fill
	// behind the legend, which should match the surface the box sits on.
	Background       Brush
	LegendBackground color.NRGBA
	// Padding is the space inside the bevel (CSS: 14px 10px 10px, minus
	// the 1px inner bevel line).
	Padding  layout.Inset
	TextSize unit.Sp

	th *Theme
}

// GroupBox returns a fieldset titled title.
func GroupBox(th *Theme, title string) GroupBoxStyle {
	return GroupBoxStyle{
		Title:            title,
		Background:       Solid(th.Surface2),
		LegendBackground: th.Surface,
		Padding:          layout.Inset{Top: 13, Bottom: 9, Left: 9, Right: 9},
		TextSize:         th.TextSize,
		th:               th,
	}
}

// Layout draws the fieldset around w.
func (g GroupBoxStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th := g.th
	top := 0
	if g.Title != "" {
		top = gtx.Dp(7)
	}
	fg := th.Foreground
	if !gtx.Enabled() {
		fg = th.ForegroundDisabled
	}
	cgtx := gtx
	cgtx.Constraints.Max.Y = max(0, gtx.Constraints.Max.Y-top)
	cgtx.Constraints.Min.Y = max(0, gtx.Constraints.Min.Y-top)
	st := op.Offset(image.Pt(0, top)).Push(gtx.Ops)
	bev := th.Bevel(BevelFieldset, g.Background)
	bev.Padding = g.Padding
	dims := bev.Layout(cgtx, w)
	st.Pop()
	if g.Title != "" {
		lst := op.Offset(image.Pt(gtx.Dp(9), 0)).Push(gtx.Ops)
		lgtx := gtx
		lgtx.Constraints = layout.Constraints{Max: image.Pt(max(0, dims.Size.X-gtx.Dp(18)), gtx.Constraints.Max.Y)}
		m := op.Record(gtx.Ops)
		ld := layout.Inset{Left: 4, Right: 4}.Layout(lgtx, func(gtx layout.Context) layout.Dimensions {
			l := Label(th, g.TextSize, g.Title)
			l.Font.Weight = font.Bold
			l.Color = fg
			l.MaxLines = 1
			return l.Layout(gtx)
		})
		call := m.Stop()
		fillRect(gtx.Ops, g.LegendBackground, image.Rectangle{Max: ld.Size})
		call.Add(gtx.Ops)
		lst.Pop()
	}
	return layout.Dimensions{Size: image.Pt(dims.Size.X, dims.Size.Y+top)}
}

// ExpanderStyle is the collapsible panel: a raised header bar with an
// arrow, and content that shows while the bound value is true.
type ExpanderStyle struct {
	Title      string
	Background Brush
	Padding    layout.Inset
	TextSize   unit.Sp

	Expanded *widget.Bool
	th       *Theme
}

// Expander returns a collapsible panel whose state is expanded.Value.
func Expander(th *Theme, expanded *widget.Bool, title string) ExpanderStyle {
	return ExpanderStyle{
		Title:      title,
		Background: Solid(th.Surface2),
		Padding:    layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8},
		TextSize:   th.TextSize,
		Expanded:   expanded,
		th:         th,
	}
}

// Layout draws the header and, when expanded, w.
func (e ExpanderStyle) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	th := e.th
	e.Expanded.Update(gtx)
	outer := th.Bevel(BevelRaisedStrong, e.Background)
	outer.Colors.Outline = th.BorderDark
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = 0
	return outer.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		children := []layout.FlexChild{
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return e.Expanded.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					semantic.Button.Add(gtx.Ops)
					var bg Brush = th.Gradients.Toolbar
					fg := th.Foreground
					if !gtx.Enabled() {
						fg = th.ForegroundDisabled
					} else if e.Expanded.Hovered() {
						bg = th.Gradients.ButtonHover
					}
					head := th.Bevel(BevelRaised, bg)
					head.Padding = layout.Inset{Top: 2, Bottom: 2, Left: 5, Right: 5}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					dims := head.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						l := Label(th, e.TextSize, e.Title)
						l.Color = fg
						l.MaxLines = 1
						d := l.Layout(gtx)
						d.Size.X = gtx.Constraints.Max.X
						return d
					})
					g := GlyphArrowDown
					if e.Expanded.Value {
						g = GlyphArrowUp
					}
					gw := g.Size.X * px(gtx, 1)
					r := image.Rect(dims.Size.X-gtx.Dp(6)-gw, 0, dims.Size.X-gtx.Dp(6), dims.Size.Y)
					g.paintCentered(gtx, fg, r, image.Point{})
					if gtx.Focused(e.Expanded) {
						dottedRect(gtx.Ops, th.BorderBlack, image.Rectangle{Max: dims.Size}.Inset(px(gtx, 1)), px(gtx, 1))
					}
					return dims
				})
			}),
		}
		if e.Expanded.Value && w != nil {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return e.Padding.Layout(gtx, w)
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	})
}

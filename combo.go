package retro

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Combo holds the state of a drop-down select field.
type Combo struct {
	// Value is the selected item, or "" for none.
	Value string

	open    bool
	field   widget.Clickable
	clicks  []widget.Clickable
	list    ListState
	popup   popup
	changed bool
}

// Changed reports whether the user picked a different item since the last
// call.
func (c *Combo) Changed() bool {
	ch := c.changed
	c.changed = false
	return ch
}

// Open reports whether the drop-down list is showing.
func (c *Combo) Open() bool { return c.open }

// ComboBoxStyle is the select field: a sunken text field with a raised
// 16px arrow box at its right edge and a drop-down list.
type ComboBoxStyle struct {
	Items    []string
	Font     font.Font
	TextSize unit.Sp
	Color    color.NRGBA
	// Hint is the italic placeholder shown while nothing is selected.
	Hint string
	// Error tints the field pink.
	Error bool
	// Width fixes the width of the field. Zero fills the available width.
	Width unit.Dp
	// MaxDropDownHeight limits the height of the list (240 by default).
	MaxDropDownHeight unit.Dp

	state *Combo
	th    *Theme
}

// ComboBox returns a select field offering items.
func ComboBox(th *Theme, state *Combo, items []string) ComboBoxStyle {
	return ComboBoxStyle{
		Items:             items,
		Font:              font.Font{Typeface: th.Face},
		TextSize:          th.TextSize,
		Color:             th.Foreground,
		MaxDropDownHeight: 240,
		state:             state,
		th:                th,
	}
}

// Layout draws the field and, while open, its drop-down list.
func (c ComboBoxStyle) Layout(gtx layout.Context) layout.Dimensions {
	th, s := c.th, c.state
	enabled := gtx.Enabled()
	if len(s.clicks) < len(c.Items) {
		s.clicks = append(s.clicks, make([]widget.Clickable, len(c.Items)-len(s.clicks))...)
	}

	// Input.
	if s.open {
		if s.popup.update(gtx) {
			s.open = false
		}
		for i := range c.Items {
			if s.clicks[i].Clicked(gtx) {
				if s.Value != c.Items[i] {
					s.Value = c.Items[i]
					s.changed = true
				}
				s.open = false
			}
		}
	}
	if s.field.Clicked(gtx) {
		s.open = !s.open
	}
	if !enabled {
		s.open = false
	}

	if c.Width > 0 {
		w := gtx.Constraints.Constrain(image.Pt(gtx.Dp(c.Width), 0)).X
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
	} else {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
	}
	gtx.Constraints.Min.Y = max(gtx.Constraints.Min.Y, min(gtx.Dp(22), gtx.Constraints.Max.Y))

	bg, fg := th.SurfaceInset, c.Color
	switch {
	case !enabled:
		bg, fg = th.Surface2, th.ForegroundDisabled
	case c.Error:
		bg = th.InputErrorBackground
	case s.open || gtx.Focused(&s.field):
		bg = th.InputFocusBackground
	}

	dims := s.field.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.DescriptionOp(s.Value).Add(gtx.Ops)
		bev := th.Bevel(BevelSunkenStrong, Solid(bg))
		arrowW := gtx.Dp(16)
		dims := bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			box := gtx.Constraints.Min
			tgtx := gtx
			tgtx.Constraints.Min = image.Point{}
			tgtx.Constraints.Max.X = max(0, box.X-arrowW-gtx.Dp(6))
			l := Label(th, c.TextSize, s.Value)
			l.Font = c.Font
			l.Color = fg
			l.MaxLines = 1
			if s.Value == "" {
				l.Text = c.Hint
				l.Font.Style = font.Italic
				l.Color = th.ForegroundMuted
			}
			m := op.Record(gtx.Ops)
			td := l.Layout(tgtx)
			call := m.Stop()
			st := op.Offset(image.Pt(gtx.Dp(4), max(0, (box.Y-td.Size.Y)/2))).Push(gtx.Ops)
			call.Add(gtx.Ops)
			st.Pop()
			return layout.Dimensions{Size: image.Pt(box.X, max(box.Y, td.Size.Y))}
		})
		// The arrow box sits flush inside the 2px bevel.
		b := px(gtx, 2)
		r := image.Rect(dims.Size.X-b-arrowW, b, dims.Size.X-b, dims.Size.Y-b)
		arrow := th.Bevel(BevelRaised, th.Gradients.Button)
		glyphColor := th.Foreground
		switch {
		case !enabled:
			arrow.Background = Solid(th.Surface2)
			glyphColor = th.ForegroundDisabled
		case s.open:
			arrow.Kind = BevelSunken
			arrow.Background = th.Gradients.ButtonPressed
		case s.field.Hovered():
			arrow.Background = th.Gradients.ButtonHover
		}
		paintBevel(gtx, r, arrow)
		GlyphArrowDown.paintCentered(gtx, glyphColor, r, image.Point{})
		return dims
	})

	if s.open {
		width := dims.Size.X
		s.popup.layout(gtx, image.Pt(0, dims.Size.Y), false, func(gtx layout.Context) layout.Dimensions {
			return c.layoutDropDown(gtx, width)
		})
	}
	return dims
}

func (c ComboBoxStyle) layoutDropDown(gtx layout.Context, width int) layout.Dimensions {
	th, s := c.th, c.state
	bev := th.Bevel(BevelFlat, Solid(th.SurfaceInset))
	bev.Colors.Flat = th.BorderBlack
	gtx.Constraints = layout.Constraints{
		Min: image.Pt(width, 0),
		Max: image.Pt(width, gtx.Dp(c.MaxDropDownHeight)),
	}
	if len(c.Items) == 0 {
		gtx.Constraints.Min.Y = gtx.Dp(20)
	}
	return bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return List(th, &s.list).Layout(gtx, len(c.Items), func(gtx layout.Context, i int) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			click := &s.clicks[i]
			return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				fg := th.Foreground
				var bg color.NRGBA
				switch {
				case click.Hovered():
					bg, fg = th.HeaderBlue2, th.ForegroundOnHeader
				case c.Items[i] == s.Value:
					bg = th.AccentSoft
				}
				m := op.Record(gtx.Ops)
				dims := layout.Inset{Top: 2, Bottom: 2, Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					l := Label(th, c.TextSize, c.Items[i])
					l.Font = c.Font
					l.Color = fg
					l.MaxLines = 1
					return l.Layout(gtx)
				})
				call := m.Stop()
				dims.Size.X = gtx.Constraints.Min.X
				fillRect(gtx.Ops, bg, image.Rectangle{Max: dims.Size})
				call.Add(gtx.Ops)
				return dims
			})
		})
	})
}

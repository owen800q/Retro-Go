package retro

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// CheckBoxStyle is a 13px sunken box (plus the 1px black outline) with a
// pixel check mark.
type CheckBoxStyle struct {
	Label    string
	Color    color.NRGBA
	Font     font.Font
	TextSize unit.Sp
	// Indeterminate draws the square "mixed" mark instead of the check
	// mark while the value is false.
	Indeterminate bool

	CheckBox *widget.Bool
	th       *Theme
}

// CheckBox returns a check box bound to b. label may be empty.
func CheckBox(th *Theme, b *widget.Bool, label string) CheckBoxStyle {
	return CheckBoxStyle{
		Label:    label,
		Color:    th.Foreground,
		Font:     font.Font{Typeface: th.Face},
		TextSize: th.TextSize,
		CheckBox: b,
		th:       th,
	}
}

// Layout draws the check box and updates the bound value.
func (c CheckBoxStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := c.th
	c.CheckBox.Update(gtx)
	return c.CheckBox.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.CheckBox.Add(gtx.Ops)
		enabled := gtx.Enabled()
		fg := c.Color
		bg := th.SurfaceInset
		switch {
		case !enabled:
			fg = th.ForegroundDisabled
			bg = th.Surface2
		case c.CheckBox.Pressed():
			bg = th.Surface2
		case c.CheckBox.Hovered():
			bg = th.AccentSoft
		}
		box := func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(15), gtx.Dp(15))
			th.Bevel(BevelSunkenStrong, Solid(bg)).Paint(gtx, size)
			switch {
			case c.CheckBox.Value:
				o := px(gtx, 4)
				GlyphCheck.paint(gtx.Ops, fg, image.Pt(o, o), px(gtx, 1))
			case c.Indeterminate:
				s := px(gtx, 5)
				o := (size.X - s) / 2
				fillRect(gtx.Ops, fg, image.Rect(o, o, o+s, o+s))
			}
			return layout.Dimensions{Size: size}
		}
		return labeled(gtx, th, box, c.Label, c.Font, c.TextSize, fg, gtx.Focused(c.CheckBox))
	})
}

// RadioButtonStyle is a round sunken well with a 5px dot.
type RadioButtonStyle struct {
	Label    string
	Key      string
	Color    color.NRGBA
	Font     font.Font
	TextSize unit.Sp

	Group *widget.Enum
	th    *Theme
}

// RadioButton returns a radio button that selects key in group.
func RadioButton(th *Theme, group *widget.Enum, key, label string) RadioButtonStyle {
	return RadioButtonStyle{
		Label:    label,
		Key:      key,
		Color:    th.Foreground,
		Font:     font.Font{Typeface: th.Face},
		TextSize: th.TextSize,
		Group:    group,
		th:       th,
	}
}

// Layout draws the radio button and updates the group.
func (r RadioButtonStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := r.th
	r.Group.Update(gtx)
	return r.Group.Layout(gtx, r.Key, func(gtx layout.Context) layout.Dimensions {
		semantic.RadioButton.Add(gtx.Ops)
		enabled := gtx.Enabled()
		fg := r.Color
		bg := th.SurfaceInset
		hovered, hovering := r.Group.Hovered()
		switch {
		case !enabled:
			fg = th.ForegroundDisabled
			bg = th.Surface2
		case hovering && hovered == r.Key:
			bg = th.AccentSoft
		}
		well := func(gtx layout.Context) layout.Dimensions {
			s := gtx.Dp(15)
			t := px(gtx, 1)
			full := image.Rect(0, 0, s, s)
			// Black ring, then the bevel halves: dark top-left, light
			// bottom-right.
			paint.FillShape(gtx.Ops, th.BorderBlack, clip.Ellipse(full).Op(gtx.Ops))
			ring := full.Inset(t)
			st := clip.Ellipse(ring).Push(gtx.Ops)
			paint.Fill(gtx.Ops, th.BorderDark)
			var p clip.Path
			p.Begin(gtx.Ops)
			p.MoveTo(f32.Pt(float32(ring.Max.X), float32(ring.Min.Y)))
			p.LineTo(f32.Pt(float32(ring.Max.X), float32(ring.Max.Y)))
			p.LineTo(f32.Pt(float32(ring.Min.X), float32(ring.Max.Y)))
			p.Close()
			paint.FillShape(gtx.Ops, th.BorderLight, clip.Outline{Path: p.End()}.Op())
			st.Pop()
			paint.FillShape(gtx.Ops, bg, clip.Ellipse(full.Inset(2*t)).Op(gtx.Ops))
			if r.Group.Value == r.Key {
				d := px(gtx, 5)
				o := (s - d) / 2
				paint.FillShape(gtx.Ops, fg, clip.Ellipse(image.Rect(o, o, o+d, o+d)).Op(gtx.Ops))
			}
			return layout.Dimensions{Size: image.Pt(s, s)}
		}
		focusKey, focused := r.Group.Focused()
		return labeled(gtx, th, well, r.Label, r.Font, r.TextSize, fg, focused && focusKey == r.Key)
	})
}

// labeled lays out a 15px mark followed by a text label with 4px between.
func labeled(gtx layout.Context, th *Theme, mark layout.Widget, txt string, f font.Font, size unit.Sp, fg color.NRGBA, focused bool) layout.Dimensions {
	gtx.Constraints.Min = image.Point{}
	if txt == "" {
		return mark(gtx)
	}
	var labelDims layout.Dimensions
	var labelOff int
	dims := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(mark),
		layout.Rigid(layout.Spacer{Width: 4}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := Label(th, size, txt)
			l.Font = f
			l.Color = fg
			labelDims = l.Layout(gtx)
			return labelDims
		}),
	)
	if focused && gtx.Enabled() {
		t := px(gtx, 1)
		labelOff = dims.Size.X - labelDims.Size.X
		r := image.Rect(labelOff-2*t, (dims.Size.Y-labelDims.Size.Y)/2-t, dims.Size.X+2*t, (dims.Size.Y+labelDims.Size.Y)/2+t)
		dottedRect(gtx.Ops, th.BorderBlack, r, t)
	}
	return dims
}

// ToggleSwitchStyle is a sunken track with a raised knob that turns amber
// when on. It switches instantly, with no animation.
type ToggleSwitchStyle struct {
	Label    string
	Color    color.NRGBA
	Font     font.Font
	TextSize unit.Sp

	Switch *widget.Bool
	th     *Theme
}

// ToggleSwitch returns a switch bound to b. label may be empty.
func ToggleSwitch(th *Theme, b *widget.Bool, label string) ToggleSwitchStyle {
	return ToggleSwitchStyle{
		Label:    label,
		Color:    th.Foreground,
		Font:     font.Font{Typeface: th.Face},
		TextSize: th.TextSize,
		Switch:   b,
		th:       th,
	}
}

// Layout draws the switch and updates the bound value.
func (s ToggleSwitchStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := s.th
	s.Switch.Update(gtx)
	return s.Switch.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Switch.Add(gtx.Ops)
		enabled := gtx.Enabled()
		fg := s.Color
		if !enabled {
			fg = th.ForegroundDisabled
		}
		track := func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(36), gtx.Dp(18))
			t := px(gtx, 1)
			bg := th.Surface2
			if s.Switch.Value && enabled {
				bg = th.Accent
			}
			if !enabled {
				defer paint.PushOpacity(gtx.Ops, 0.6).Pop()
			}
			th.Bevel(BevelSunken, Solid(bg)).Paint(gtx, size)
			var knobBg Brush = th.Gradients.Button
			if enabled && s.Switch.Hovered() {
				knobBg = th.Gradients.ButtonHover
			}
			x := t
			if s.Switch.Value {
				x += gtx.Dp(17)
			}
			defer op.Offset(image.Pt(x, t)).Push(gtx.Ops).Pop()
			th.Bevel(BevelRaised, knobBg).Paint(gtx, image.Pt(gtx.Dp(16), gtx.Dp(14)))
			return layout.Dimensions{Size: size}
		}
		gtx.Constraints.Min = image.Point{}
		if s.Label == "" {
			dims := track(gtx)
			if gtx.Focused(s.Switch) && enabled {
				dottedRect(gtx.Ops, th.BorderBlack, image.Rectangle{Max: dims.Size}.Inset(px(gtx, 1)), px(gtx, 1))
			}
			return dims
		}
		dims := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(track),
			layout.Rigid(layout.Spacer{Width: 6}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := Label(th, s.TextSize, s.Label)
				l.Font = s.Font
				l.Color = fg
				return l.Layout(gtx)
			}),
		)
		if gtx.Focused(s.Switch) && enabled {
			dottedRect(gtx.Ops, th.BorderBlack, image.Rectangle{Max: dims.Size}.Inset(px(gtx, 1)), px(gtx, 1))
		}
		return dims
	})
}

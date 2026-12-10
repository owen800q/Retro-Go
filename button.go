package retro

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

// ButtonStyle is the beveled push button: a raised strong bevel over the
// button gradient that turns amber on hover and flips to a sunken bevel
// when pressed. There is no animation.
type ButtonStyle struct {
	Text string
	// Icon is drawn before the text. An icon without text makes an icon
	// button.
	Icon     Icon
	IconSize unit.Dp
	Font     font.Font
	TextSize unit.Sp
	Color    color.NRGBA
	// Background, Hover and Pressed are the fills of the three states.
	Background Brush
	Hover      Brush
	Pressed    Brush
	// Padding is the space between the bevel and the content.
	Padding   layout.Inset
	MinWidth  unit.Dp
	MinHeight unit.Dp
	// Checked draws the button in its pressed state (toggle buttons).
	Checked bool
	// Flat selects the toolbar look: no bevel or fill until hovered.
	Flat bool

	Button *widget.Clickable
	th     *Theme
}

// Button returns the standard push button.
func Button(th *Theme, button *widget.Clickable, txt string) ButtonStyle {
	return ButtonStyle{
		Text:       txt,
		IconSize:   16,
		Font:       font.Font{Typeface: th.Face},
		TextSize:   th.TextSize,
		Color:      th.Foreground,
		Background: th.Gradients.Button,
		Hover:      th.Gradients.ButtonHover,
		Pressed:    th.Gradients.ButtonPressed,
		// CSS: padding 3px 12px inside a 1px bevel; min-height 22px plus
		// the 1px black outline.
		Padding:   layout.Inset{Top: 2, Bottom: 2, Left: 11, Right: 11},
		MinHeight: 24,
		Button:    button,
		th:        th,
	}
}

// IconButton returns a push button showing only an icon.
func IconButton(th *Theme, button *widget.Clickable, icon Icon) ButtonStyle {
	b := Button(th, button, "")
	b.Icon = icon
	b.Padding = layout.Inset{Top: 2, Bottom: 2, Left: 4, Right: 4}
	return b
}

// ToolbarButton returns a flat toolbar button: transparent until hovered,
// then amber with a raised bevel. txt may be empty.
func ToolbarButton(th *Theme, button *widget.Clickable, icon Icon, txt string) ButtonStyle {
	b := Button(th, button, txt)
	b.Icon = icon
	b.Flat = true
	b.Background = nil
	b.Hover = Solid(th.AccentSoft)
	b.Pressed = Solid(th.AccentSoft)
	b.Padding = layout.Inset{Top: 2, Bottom: 2, Left: 3, Right: 3}
	b.MinHeight = 22
	b.MinWidth = 24
	return b
}

// ToggleButton returns a push button that stays pressed while b.Value is
// set.
func ToggleButton(th *Theme, b *widget.Bool, txt string) ToggleButtonStyle {
	return ToggleButtonStyle{ButtonStyle: Button(th, nil, txt), Bool: b}
}

// ToolbarToggle returns a flat toolbar button that stays pressed while
// b.Value is set.
func ToolbarToggle(th *Theme, b *widget.Bool, icon Icon, txt string) ToggleButtonStyle {
	return ToggleButtonStyle{ButtonStyle: ToolbarButton(th, nil, icon, txt), Bool: b}
}

// ToggleButtonStyle is a ButtonStyle bound to a widget.Bool.
type ToggleButtonStyle struct {
	ButtonStyle
	Bool *widget.Bool
}

// Layout draws the toggle button and updates the bound value.
func (t ToggleButtonStyle) Layout(gtx layout.Context) layout.Dimensions {
	t.Bool.Update(gtx)
	return t.Bool.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		b := t.ButtonStyle
		b.Checked = t.Bool.Value
		return b.draw(gtx, t.Bool.Hovered(), t.Bool.Pressed(), gtx.Focused(t.Bool))
	})
}

// Layout draws the button.
func (b ButtonStyle) Layout(gtx layout.Context) layout.Dimensions {
	return b.Button.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		return b.draw(gtx, b.Button.Hovered(), b.Button.Pressed(), gtx.Focused(b.Button))
	})
}

func (b ButtonStyle) draw(gtx layout.Context, hovered, pressed, focused bool) layout.Dimensions {
	th := b.th
	enabled := gtx.Enabled()
	down := enabled && (pressed || b.Checked)

	bev := th.Bevel(BevelRaisedStrong, b.Background)
	if b.Flat {
		bev.Kind = BevelRaised
		bev.HideBorder = true
	}
	switch {
	case !enabled:
		if !b.Flat {
			bev.Background = Solid(th.Surface2)
			bev.Colors.Outline = color.NRGBA{}
		}
	case down:
		bev.Background = b.Pressed
		bev.HideBorder = false
		if b.Flat {
			bev.Kind = BevelSunken
		} else {
			bev.Kind = BevelSunkenStrong
		}
	case hovered:
		bev.Background = b.Hover
		bev.HideBorder = false
	}

	minSize := image.Pt(max(gtx.Constraints.Min.X, gtx.Dp(b.MinWidth)), max(gtx.Constraints.Min.Y, gtx.Dp(b.MinHeight)))
	gtx.Constraints.Min = gtx.Constraints.Constrain(minSize)

	dims := bev.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return b.Padding.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				if down && !b.Flat {
					defer op.Offset(image.Pt(px(gtx, 1), px(gtx, 1))).Push(gtx.Ops).Pop()
				}
				return b.content(gtx, enabled)
			})
		})
	})
	if focused && enabled {
		inset := gtx.Dp(4)
		if b.Flat {
			inset = px(gtx, 1)
		}
		dottedRect(gtx.Ops, th.BorderBlack, image.Rectangle{Max: dims.Size}.Inset(inset), px(gtx, 1))
	}
	return dims
}

// content lays out the icon and text row.
func (b ButtonStyle) content(gtx layout.Context, enabled bool) layout.Dimensions {
	th := b.th
	var children []layout.FlexChild
	if b.Icon != NoIcon {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !enabled {
				alpha := float32(0.45)
				if b.Flat {
					alpha = 0.4
				}
				defer paint.PushOpacity(gtx.Ops, alpha).Pop()
			}
			return b.Icon.LayoutSize(gtx, b.IconSize)
		}))
	}
	if b.Text != "" {
		if b.Icon != NoIcon {
			children = append(children, layout.Rigid(layout.Spacer{Width: 4}.Layout))
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := Label(th, b.TextSize, b.Text)
			l.Font = b.Font
			l.Color = b.Color
			l.MaxLines = 1
			if !enabled {
				l.Color = th.ForegroundDisabled
				if !b.Flat {
					// text-shadow: 1px 1px 0 #fff
					l.Shadow = white
					l.ShadowOffset = image.Pt(1, 1)
				}
			}
			return l.Layout(gtx)
		}))
	}
	gtx.Constraints.Min = image.Point{}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
}

package retro

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
)

// LabelStyle draws non-interactive text.
type LabelStyle struct {
	Text  string
	Color color.NRGBA
	Font  font.Font
	Size  unit.Sp
	// Alignment of the text within the available width.
	Alignment text.Alignment
	// MaxLines limits the number of lines; zero means no limit.
	MaxLines int
	// WrapPolicy configures how the text is broken into lines.
	WrapPolicy text.WrapPolicy
	// Underline draws a 1px line below the first line of text.
	Underline bool
	// Shadow, when not transparent, draws a hard copy of the text offset by
	// ShadowOffset design pixels behind it (the title bar text shadow and
	// the white emboss of disabled buttons).
	Shadow       color.NRGBA
	ShadowOffset image.Point

	shaper *text.Shaper
}

// Label returns body-colored text of the given size.
func Label(th *Theme, size unit.Sp, txt string) LabelStyle {
	return LabelStyle{
		Text:   txt,
		Color:  th.Foreground,
		Font:   font.Font{Typeface: th.Face},
		Size:   size,
		shaper: th.Shaper,
	}
}

// H1 is the 20px bold header-blue heading (.sap-h1).
func H1(th *Theme, txt string) LabelStyle {
	l := Label(th, FontSize3XL, txt)
	l.Font.Weight = font.Bold
	l.Color = th.HeaderBlue1
	return l
}

// H2 is the 16px bold header-blue heading (.sap-h2).
func H2(th *Theme, txt string) LabelStyle {
	l := Label(th, FontSize2XL, txt)
	l.Font.Weight = font.Bold
	l.Color = th.HeaderBlue1
	return l
}

// H3 is the 14px bold section title (.sap-h3).
func H3(th *Theme, txt string) LabelStyle {
	l := Label(th, FontSizeXL, txt)
	l.Font.Weight = font.Bold
	return l
}

// Body is the 11px body text (.sap-body).
func Body(th *Theme, txt string) LabelStyle {
	return Label(th, th.TextSize, txt)
}

// Bold is bold body text (.sap-bold).
func Bold(th *Theme, txt string) LabelStyle {
	l := Label(th, th.TextSize, txt)
	l.Font.Weight = font.Bold
	return l
}

// Help is the 10px muted help text (.sap-help).
func Help(th *Theme, txt string) LabelStyle {
	l := Label(th, FontSizeXS, txt)
	l.Color = th.ForegroundMuted
	return l
}

// Mono is monospaced body text (.sap-mono).
func Mono(th *Theme, txt string) LabelStyle {
	l := Label(th, th.TextSize, txt)
	l.Font.Typeface = th.MonoFace
	return l
}

// Layout draws the label. Disabled contexts do not change the color; set
// Color to the theme's ForegroundDisabled for that.
func (l LabelStyle) Layout(gtx layout.Context) layout.Dimensions {
	lbl := widget.Label{Alignment: l.Alignment, MaxLines: l.MaxLines, WrapPolicy: l.WrapPolicy}
	if l.Shadow.A != 0 {
		off := image.Pt(px(gtx, l.ShadowOffset.X), px(gtx, l.ShadowOffset.Y))
		st := op.Offset(off).Push(gtx.Ops)
		lbl.Layout(gtx, l.shaper, l.Font, l.Size, l.Text, colorCall(gtx.Ops, l.Shadow))
		st.Pop()
	}
	dims := lbl.Layout(gtx, l.shaper, l.Font, l.Size, l.Text, colorCall(gtx.Ops, l.Color))
	if l.Underline && dims.Size.X > 0 {
		t := px(gtx, 1)
		y := dims.Size.Y - dims.Baseline + t
		if y+t > dims.Size.Y {
			y = dims.Size.Y - t
		}
		fillRect(gtx.Ops, l.Color, image.Rect(0, y, dims.Size.X, y+t))
	}
	return dims
}

func colorCall(ops *op.Ops, c color.NRGBA) op.CallOp {
	m := op.Record(ops)
	paint.ColorOp{Color: c}.Add(ops)
	return m.Stop()
}

// LinkStyle is underlined link text: blue, red-orange on hover, purple when
// visited.
type LinkStyle struct {
	Label LabelStyle
	Click *widget.Clickable
	// Visited draws the link in the visited color.
	Visited bool

	th *Theme
}

// Link returns an underlined text link.
func Link(th *Theme, click *widget.Clickable, txt string) LinkStyle {
	l := Label(th, th.TextSize, txt)
	l.Underline = true
	return LinkStyle{Label: l, Click: click, th: th}
}

// Layout draws the link.
func (l LinkStyle) Layout(gtx layout.Context) layout.Dimensions {
	th := l.th
	return l.Click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		lbl := l.Label
		switch {
		case !gtx.Enabled():
			lbl.Color = th.ForegroundDisabled
		case l.Click.Hovered():
			lbl.Color = th.LinkHover
		case l.Visited:
			lbl.Color = th.LinkVisited
		default:
			lbl.Color = th.Link
		}
		dims := lbl.Layout(gtx)
		if gtx.Enabled() {
			st := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
			pointer.CursorPointer.Add(gtx.Ops)
			st.Pop()
		}
		if gtx.Focused(l.Click) {
			t := px(gtx, 1)
			dottedRect(gtx.Ops, th.BorderBlack, image.Rectangle{Max: dims.Size}.Inset(-t), t)
		}
		return dims
	})
}

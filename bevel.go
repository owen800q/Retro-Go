package retro

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// BevelKind selects one of the 1px two-tone border styles of the design
// system.
type BevelKind uint8

const (
	// BevelNone draws no border.
	BevelNone BevelKind = iota
	// BevelRaised is --bevel-out: light top/left, dark bottom/right (1px).
	BevelRaised
	// BevelRaisedStrong is --bevel-out-strong: raised plus a 1px black
	// outline (2px).
	BevelRaisedStrong
	// BevelSunken is --bevel-in: dark top/left, light bottom/right (1px).
	BevelSunken
	// BevelSunkenStrong is --bevel-in-strong: sunken plus a 1px black
	// outline (2px).
	BevelSunkenStrong
	// BevelFlat is --bevel-flat: a single 1px mid-gray line (1px).
	BevelFlat
	// BevelFieldset is --bevel-fieldset: dark outer line, light inner line
	// (2px).
	BevelFieldset
)

// BorderWidth returns the thickness in design pixels that the kind reserves
// on every side.
func (k BevelKind) BorderWidth() int {
	switch k {
	case BevelNone:
		return 0
	case BevelRaisedStrong, BevelSunkenStrong, BevelFieldset:
		return 2
	default:
		return 1
	}
}

func (k BevelKind) String() string {
	switch k {
	case BevelNone:
		return "None"
	case BevelRaised:
		return "Raised"
	case BevelRaisedStrong:
		return "RaisedStrong"
	case BevelSunken:
		return "Sunken"
	case BevelSunkenStrong:
		return "SunkenStrong"
	case BevelFlat:
		return "Flat"
	case BevelFieldset:
		return "Fieldset"
	}
	return "BevelKind(?)"
}

// BevelColors are the line colors of a bevel.
type BevelColors struct {
	Light   color.NRGBA // highlight (--border-light)
	Dark    color.NRGBA // shadow (--border-dark)
	Flat    color.NRGBA // line of BevelFlat (--border-mid)
	Outline color.NRGBA // outer hairline of the strong kinds (--border-black)
}

// BevelColors returns the bevel line colors of the theme.
func (th *Theme) BevelColors() BevelColors {
	return BevelColors{Light: th.BorderLight, Dark: th.BorderDark, Flat: th.BorderMid, Outline: th.BorderBlack}
}

// Bevel is the core primitive of the design system: a decorator that paints
// a background and a crisp bevel border around a widget. The border takes
// part in layout, so a BevelRaisedStrong bevel reserves 2px on each side.
type Bevel struct {
	Kind       BevelKind
	Background Brush
	// Padding is the space between the bevel lines and the content.
	Padding layout.Inset
	Colors  BevelColors
	// HideBorder reserves the border space without drawing the lines.
	HideBorder bool
	// DropShadow is the offset of a hard (unblurred) shadow drawn outside
	// the bounds, such as 2 for dialogs.
	DropShadow      unit.Dp
	DropShadowColor color.NRGBA
}

// Bevel returns a bevel of the given kind with the theme's line colors.
func (th *Theme) Bevel(kind BevelKind, background Brush) Bevel {
	return Bevel{
		Kind:            kind,
		Background:      background,
		Colors:          th.BevelColors(),
		DropShadowColor: th.DropShadow,
	}
}

// Panel is a raised panel (surface-2, strong bevel) such as a tab page.
func (th *Theme) Panel() Bevel {
	b := th.Bevel(BevelRaisedStrong, Solid(th.Surface2))
	b.Padding = layout.Inset{Top: 8, Bottom: 8, Left: 10, Right: 10}
	return b
}

// InsetPanel is a sunken strip such as the breadcrumb bar.
func (th *Theme) InsetPanel() Bevel {
	b := th.Bevel(BevelSunken, Solid(th.Surface3))
	b.Padding = layout.Inset{Top: 3, Bottom: 3, Left: 7, Right: 7}
	return b
}

// Banner is the amber page banner ("You are viewing this document in
// Display mode").
func (th *Theme) Banner() Bevel {
	b := th.Bevel(BevelRaised, th.Gradients.Banner)
	b.Padding = layout.Inset{Top: 3, Bottom: 3, Left: 7, Right: 7}
	return b
}

// Popover is the popover / popconfirm surface with a hard 2px drop shadow.
func (th *Theme) Popover() Bevel {
	b := th.Bevel(BevelRaisedStrong, Solid(th.Surface))
	b.Padding = layout.UniformInset(6)
	b.DropShadow = 2
	return b
}

// Well is a white sunken well (tables, empty states).
func (th *Theme) Well() Bevel {
	return th.Bevel(BevelSunkenStrong, Solid(th.SurfaceInset))
}

// Layout paints the bevel around w. The result is at least as large as the
// minimum constraints.
func (b Bevel) Layout(gtx layout.Context, w layout.Widget) layout.Dimensions {
	bw := px(gtx, b.Kind.BorderWidth())
	pt, pb := gtx.Dp(b.Padding.Top), gtx.Dp(b.Padding.Bottom)
	pl, pr := gtx.Dp(b.Padding.Left), gtx.Dp(b.Padding.Right)
	extra := image.Pt(2*bw+pl+pr, 2*bw+pt+pb)

	cgtx := gtx
	cgtx.Constraints.Max = subClamp(gtx.Constraints.Max, extra)
	cgtx.Constraints.Min = subClamp(gtx.Constraints.Min, extra)

	var dims layout.Dimensions
	macro := op.Record(gtx.Ops)
	if w != nil {
		dims = w(cgtx)
	} else {
		dims.Size = cgtx.Constraints.Min
	}
	call := macro.Stop()

	size := gtx.Constraints.Constrain(dims.Size.Add(extra))
	b.Paint(gtx, size)
	st := op.Offset(image.Pt(bw+pl, bw+pt)).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()
	return layout.Dimensions{Size: size, Baseline: dims.Baseline + pb + bw}
}

// Paint draws the bevel for a box of the given pixel size at the origin.
func (b Bevel) Paint(gtx layout.Context, size image.Point) {
	paintBevel(gtx, image.Rectangle{Max: size}, b)
}

func paintBevel(gtx layout.Context, r image.Rectangle, b Bevel) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	ops := gtx.Ops
	t := px(gtx, 1)
	if d := gtx.Dp(b.DropShadow); d > 0 {
		// Only the part of the shadow that sticks out is painted, so that
		// translucent backgrounds do not darken.
		c := b.DropShadowColor
		fillRect(ops, c, image.Rect(r.Max.X, r.Min.Y+d, r.Max.X+d, r.Max.Y+d))
		fillRect(ops, c, image.Rect(r.Min.X+d, r.Max.Y, r.Max.X, r.Max.Y+d))
	}

	strong := b.Kind == BevelRaisedStrong || b.Kind == BevelSunkenStrong
	inner := r
	if strong || b.Kind == BevelFieldset {
		if !b.HideBorder {
			c := b.Colors.Outline
			if b.Kind == BevelFieldset {
				c = b.Colors.Dark
			}
			ringRect(ops, c, r, t)
		}
		inner = r.Inset(t)
	}
	if b.Background != nil && inner.Dx() > 0 && inner.Dy() > 0 {
		b.Background.Paint(ops, inner)
	}
	if b.HideBorder {
		return
	}
	switch b.Kind {
	case BevelRaised, BevelRaisedStrong:
		twoTone(ops, b.Colors.Light, b.Colors.Dark, inner, t)
	case BevelSunken, BevelSunkenStrong:
		twoTone(ops, b.Colors.Dark, b.Colors.Light, inner, t)
	case BevelFlat:
		ringRect(ops, b.Colors.Flat, r, t)
	case BevelFieldset:
		ringRect(ops, b.Colors.Light, inner, t)
	}
}

func subClamp(p, d image.Point) image.Point {
	return image.Pt(max(0, p.X-d.X), max(0, p.Y-d.Y))
}

// fixed returns exact constraints for a w×h dp box.
func fixed(gtx layout.Context, w, h unit.Dp) layout.Context {
	gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(w), gtx.Dp(h)))
	return gtx
}

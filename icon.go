package retro

import (
	"image"
	"image/color"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

//go:generate go run ./internal/genicons design/assets/icons.svg icons_gen.go

// Icon identifies one of the pixel-style 16×16 icons of the design system
// (IconNew … IconAttach). The zero value, NoIcon, draws nothing.
type Icon uint8

// Icons returns every icon in sprite order.
func Icons() []Icon {
	out := make([]Icon, 0, iconCount-1)
	for i := NoIcon + 1; i < iconCount; i++ {
		out = append(out, i)
	}
	return out
}

// String returns the icon name, such as "Save".
func (i Icon) String() string {
	if i >= iconCount {
		return ""
	}
	return iconNames[i]
}

// Layout paints the icon in a 16dp box.
func (i Icon) Layout(gtx layout.Context) layout.Dimensions {
	return i.LayoutSize(gtx, 16)
}

// LayoutSize paints the icon scaled to a size×size dp box.
func (i Icon) LayoutSize(gtx layout.Context, size unit.Dp) layout.Dimensions {
	s := gtx.Dp(size)
	if i == NoIcon || i >= iconCount {
		return layout.Dimensions{}
	}
	paintIcon(gtx.Ops, i, s)
	return layout.Dimensions{Size: image.Pt(s, s)}
}

// iconShape is one filled and/or stroked primitive of an icon, in the
// sprite's 16×16 coordinate space.
type iconShape struct {
	fill   color.NRGBA
	stroke color.NRGBA
	width  float32
	// rect marks path as x, y, w, h of a filled rectangle; otherwise path
	// is a list of opcodes (see below) each followed by its coordinates.
	rect bool
	path []float32
}

// Path opcodes of iconShape.path.
const (
	iconMove  = 0 // x, y
	iconLine  = 1 // x, y
	iconQuad  = 2 // cx, cy, x, y
	iconCube  = 3 // c1x, c1y, c2x, c2y, x, y
	iconClose = 4
)

func paintIcon(ops *op.Ops, icon Icon, size int) {
	defer clip.Rect(image.Rect(0, 0, size, size)).Push(ops).Pop()
	k := float32(size) / 16
	for _, s := range iconShapes[icon] {
		if s.rect {
			x0, y0 := s.path[0]*k, s.path[1]*k
			x1, y1 := (s.path[0]+s.path[2])*k, (s.path[1]+s.path[3])*k
			if isInt(x0) && isInt(y0) && isInt(x1) && isInt(y1) {
				fillRect(ops, s.fill, image.Rect(int(x0), int(y0), int(x1), int(y1)))
				continue
			}
			var p clip.Path
			p.Begin(ops)
			p.MoveTo(f32.Pt(x0, y0))
			p.LineTo(f32.Pt(x1, y0))
			p.LineTo(f32.Pt(x1, y1))
			p.LineTo(f32.Pt(x0, y1))
			p.Close()
			paint.FillShape(ops, s.fill, clip.Outline{Path: p.End()}.Op())
			continue
		}
		if s.fill.A != 0 {
			paint.FillShape(ops, s.fill, clip.Outline{Path: iconPath(ops, s.path, k, true)}.Op())
		}
		if s.stroke.A != 0 {
			paint.FillShape(ops, s.stroke, clip.Stroke{Path: iconPath(ops, s.path, k, false), Width: s.width * k}.Op())
		}
	}
}

func iconPath(ops *op.Ops, d []float32, k float32, closeAll bool) clip.PathSpec {
	var p clip.Path
	p.Begin(ops)
	open := false
	for i := 0; i < len(d); {
		switch d[i] {
		case iconMove:
			if open && closeAll {
				p.Close()
			}
			p.MoveTo(f32.Pt(d[i+1]*k, d[i+2]*k))
			open = true
			i += 3
		case iconLine:
			p.LineTo(f32.Pt(d[i+1]*k, d[i+2]*k))
			i += 3
		case iconQuad:
			p.QuadTo(f32.Pt(d[i+1]*k, d[i+2]*k), f32.Pt(d[i+3]*k, d[i+4]*k))
			i += 5
		case iconCube:
			p.CubeTo(f32.Pt(d[i+1]*k, d[i+2]*k), f32.Pt(d[i+3]*k, d[i+4]*k), f32.Pt(d[i+5]*k, d[i+6]*k))
			i += 7
		default:
			p.Close()
			open = false
			i++
		}
	}
	if open && closeAll {
		p.Close()
	}
	return p.End()
}

func isInt(v float32) bool {
	return v == float32(int(v))
}

func scaleAffine(s float32) f32.Affine2D {
	return f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(s, s))
}

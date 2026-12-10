package retro

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Brush paints the interior of a rectangle. [Solid] colors and vertical
// [Gradient]s implement it; a nil Brush paints nothing.
type Brush interface {
	// Paint fills r, given in pixels relative to the current transform.
	Paint(ops *op.Ops, r image.Rectangle)
}

// Solid is a single-color Brush.
type Solid color.NRGBA

// Paint implements Brush.
func (s Solid) Paint(ops *op.Ops, r image.Rectangle) {
	fillRect(ops, color.NRGBA(s), r)
}

// Stop is one color stop of a Gradient. Offset is in the range [0, 1].
type Stop struct {
	Offset float32
	Color  color.NRGBA
}

// Gradient is a vertical (top to bottom) linear gradient Brush. Stops must
// be sorted by offset. Colors are interpolated in sRGB space, one pixel row
// at a time, so the result is pixel-identical to the CSS and WPF gradients
// of the design system.
type Gradient []Stop

// Paint implements Brush.
func (g Gradient) Paint(ops *op.Ops, r image.Rectangle) {
	h := r.Dy()
	if len(g) == 0 || h <= 0 || r.Dx() <= 0 {
		return
	}
	// Merge runs of equal rows to keep the op list short.
	start := 0
	prev := g.At((0.5) / float32(h))
	for y := 1; y <= h; y++ {
		var c color.NRGBA
		if y < h {
			c = g.At((float32(y) + 0.5) / float32(h))
			if c == prev {
				continue
			}
		}
		fillRect(ops, prev, image.Rect(r.Min.X, r.Min.Y+start, r.Max.X, r.Min.Y+y))
		start, prev = y, c
	}
}

// At returns the gradient color at offset t in [0, 1].
func (g Gradient) At(t float32) color.NRGBA {
	if len(g) == 0 {
		return color.NRGBA{}
	}
	if t <= g[0].Offset {
		return g[0].Color
	}
	for i := 1; i < len(g); i++ {
		a, b := g[i-1], g[i]
		if t > b.Offset {
			continue
		}
		span := b.Offset - a.Offset
		if span <= 0 {
			return b.Color
		}
		f := (t - a.Offset) / span
		return color.NRGBA{
			R: lerp8(a.Color.R, b.Color.R, f),
			G: lerp8(a.Color.G, b.Color.G, f),
			B: lerp8(a.Color.B, b.Color.B, f),
			A: lerp8(a.Color.A, b.Color.A, f),
		}
	}
	return g[len(g)-1].Color
}

func lerp8(a, b uint8, f float32) uint8 {
	return uint8(float32(a) + (float32(b)-float32(a))*f + 0.5)
}

// stripes is the barber-pole Brush of the progress bar: Period pixels wide
// columns, the first On pixels in A and the rest in B, shifted by Phase.
type stripes struct {
	A, B   color.NRGBA
	On     int
	Period int
	Phase  int
}

func (s stripes) Paint(ops *op.Ops, r image.Rectangle) {
	if s.Period <= 0 || r.Empty() {
		return
	}
	fillRect(ops, s.B, r)
	defer clip.Rect(r).Push(ops).Pop()
	phase := ((s.Phase % s.Period) + s.Period) % s.Period
	for x := r.Min.X - s.Period + phase; x < r.Max.X; x += s.Period {
		fillRect(ops, s.A, image.Rect(x, r.Min.Y, x+s.On, r.Max.Y))
	}
}

// dither is the classic 2×2 checkerboard of scroll bar tracks.
type dither struct {
	A, B color.NRGBA
	Cell int
}

func (d dither) Paint(ops *op.Ops, r image.Rectangle) {
	if r.Empty() {
		return
	}
	cell := max(d.Cell, 1)
	w, h := (r.Dx()+cell-1)/cell, (r.Dy()+cell-1)/cell
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := d.A
			if (x+y)%2 == 1 {
				c = d.B
			}
			img.SetNRGBA(x, y, c)
		}
	}
	defer clip.Rect(r).Push(ops).Pop()
	defer op.Offset(r.Min).Push(ops).Pop()
	if cell > 1 {
		defer op.Affine(scaleAffine(float32(cell))).Push(ops).Pop()
	}
	iop := paint.NewImageOp(img)
	iop.Filter = paint.FilterNearest
	iop.Add(ops)
	paint.PaintOp{}.Add(ops)
}

// fillRect paints r with c.
func fillRect(ops *op.Ops, c color.NRGBA, r image.Rectangle) {
	if c.A == 0 || r.Empty() {
		return
	}
	st := clip.Rect(r).Push(ops)
	paint.ColorOp{Color: c}.Add(ops)
	paint.PaintOp{}.Add(ops)
	st.Pop()
}

// ringRect paints a t pixel wide frame just inside r.
func ringRect(ops *op.Ops, c color.NRGBA, r image.Rectangle, t int) {
	if r.Dx() < t || r.Dy() < t {
		return
	}
	fillRect(ops, c, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t))
	fillRect(ops, c, image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y))
	fillRect(ops, c, image.Rect(r.Min.X, r.Min.Y+t, r.Min.X+t, r.Max.Y-t))
	fillRect(ops, c, image.Rect(r.Max.X-t, r.Min.Y+t, r.Max.X, r.Max.Y-t))
}

// twoTone paints the bottom/right edges of r with bottomRight and then the
// top/left edges with topLeft on top of them (the CSS inset-shadow order).
func twoTone(ops *op.Ops, topLeft, bottomRight color.NRGBA, r image.Rectangle, t int) {
	if r.Dx() < t || r.Dy() < t {
		return
	}
	fillRect(ops, bottomRight, image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y))
	fillRect(ops, bottomRight, image.Rect(r.Max.X-t, r.Min.Y, r.Max.X, r.Max.Y))
	fillRect(ops, topLeft, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t))
	fillRect(ops, topLeft, image.Rect(r.Min.X, r.Min.Y, r.Min.X+t, r.Max.Y))
}

// dottedRect paints the classic focus ring: a frame of alternating pixels.
func dottedRect(ops *op.Ops, c color.NRGBA, r image.Rectangle, t int) {
	if r.Dx() < 2*t || r.Dy() < 2*t {
		return
	}
	paint.ColorOp{Color: c}.Add(ops)
	dot := func(x, y int) {
		st := clip.Rect(image.Rect(x, y, x+t, y+t)).Push(ops)
		paint.PaintOp{}.Add(ops)
		st.Pop()
	}
	for x := r.Min.X; x < r.Max.X; x += 2 * t {
		dot(x, r.Min.Y)
	}
	for x := r.Min.X + ((r.Dy()/t-1)%2)*t; x < r.Max.X; x += 2 * t {
		dot(x, r.Max.Y-t)
	}
	for y := r.Min.Y + 2*t; y < r.Max.Y-t; y += 2 * t {
		dot(r.Min.X, y)
	}
	for y := r.Min.Y + (1+(r.Dx()/t-1)%2)*t; y < r.Max.Y-t; y += 2 * t {
		dot(r.Max.X-t, y)
	}
}

// px converts a design pixel count to device pixels (at least 1 for v > 0).
func px(gtx layout.Context, v int) int {
	if v == 0 {
		return 0
	}
	p := gtx.Dp(1)
	if p < 1 {
		p = 1
	}
	return v * p
}

// paintDisabled draws w with the given opacity.
func paintDisabled(gtx layout.Context, alpha float32, w layout.Widget) layout.Dimensions {
	defer paint.PushOpacity(gtx.Ops, alpha).Pop()
	return w(gtx)
}

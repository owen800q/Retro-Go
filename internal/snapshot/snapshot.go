// Package snapshot renders Gio widgets off-screen for pixel tests and
// documentation screenshots.
package snapshot

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// ErrUnavailable is returned when the machine cannot create a headless GPU
// context (for example a CI runner without EGL).
var ErrUnavailable = errors.New("snapshot: headless rendering is not available")

var (
	probeOnce sync.Once
	probeErr  error
)

// Available reports whether headless rendering works on this machine. On
// Linux without a display, set EGL_PLATFORM=surfaceless (Mesa) first.
func Available() error {
	probeOnce.Do(func() {
		if os.Getenv("EGL_PLATFORM") == "" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			os.Setenv("EGL_PLATFORM", "surfaceless")
		}
		w, err := headless.NewWindow(8, 8)
		if err != nil {
			probeErr = fmt.Errorf("%w: %v", ErrUnavailable, err)
			return
		}
		w.Release()
	})
	return probeErr
}

// Frame is an off-screen frame: lay out one or more times, queue input
// events through Router between layouts, then call Image.
type Frame struct {
	Size   image.Point
	Scale  float32
	Router *input.Router
	Ops    op.Ops
	Now    time.Time
}

// NewFrame returns a frame of the given pixel size at scale 1.
func NewFrame(width, height int) *Frame {
	return &Frame{
		Size:   image.Pt(width, height),
		Scale:  1,
		Router: new(input.Router),
		Now:    time.Date(2026, time.March, 17, 14, 55, 0, 0, time.UTC),
	}
}

// Layout resets the op list, lays out w with exact constraints of the frame
// size and hands the ops to the router so that queued events are delivered
// on the next Layout.
func (f *Frame) Layout(w layout.Widget) layout.Dimensions {
	f.Ops.Reset()
	gtx := layout.Context{
		Ops:         &f.Ops,
		Now:         f.Now,
		Source:      f.Router.Source(),
		Metric:      unit.Metric{PxPerDp: f.Scale, PxPerSp: f.Scale},
		Constraints: layout.Exact(f.Size),
	}
	dims := w(gtx)
	f.Router.Frame(&f.Ops)
	return dims
}

// Move queues a mouse move to (x, y).
func (f *Frame) Move(x, y int) {
	f.pointer(pointer.Move, x, y, 0, 0)
}

// Press queues a mouse button press at (x, y).
func (f *Frame) Press(x, y int, button pointer.Buttons, mods key.Modifiers) {
	f.pointer(pointer.Move, x, y, 0, mods)
	f.pointer(pointer.Press, x, y, button, mods)
}

// Release queues the release of all mouse buttons at (x, y).
func (f *Frame) Release(x, y int) {
	f.pointer(pointer.Release, x, y, 0, 0)
}

// Click queues a primary button click at (x, y).
func (f *Frame) Click(x, y int) {
	f.Press(x, y, pointer.ButtonPrimary, 0)
	f.Release(x, y)
}

// ClickWith queues a click with the given button and modifiers.
func (f *Frame) ClickWith(x, y int, button pointer.Buttons, mods key.Modifiers) {
	f.Press(x, y, button, mods)
	f.pointer(pointer.Release, x, y, 0, mods)
}

// Key queues a press and release of the named key.
func (f *Frame) Key(name key.Name, mods key.Modifiers) {
	f.Router.Queue(
		key.Event{Name: name, Modifiers: mods, State: key.Press},
		key.Event{Name: name, Modifiers: mods, State: key.Release},
	)
}

func (f *Frame) pointer(kind pointer.Kind, x, y int, buttons pointer.Buttons, mods key.Modifiers) {
	f.Now = f.Now.Add(10 * time.Millisecond)
	f.Router.Queue(pointer.Event{
		Kind:      kind,
		Source:    pointer.Mouse,
		Position:  f32.Pt(float32(x)+0.5, float32(y)+0.5),
		Buttons:   buttons,
		Modifiers: mods,
		Time:      time.Duration(f.Now.UnixNano()),
	})
}

// Image rasterizes the ops of the last Layout.
func (f *Frame) Image() (*image.RGBA, error) {
	if err := Available(); err != nil {
		return nil, err
	}
	w, err := headless.NewWindow(f.Size.X, f.Size.Y)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer w.Release()
	if err := w.Frame(&f.Ops); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rectangle{Max: f.Size})
	if err := w.Screenshot(img); err != nil {
		return nil, err
	}
	return img, nil
}

// Render lays out w once in a width×height frame and rasterizes it.
func Render(width, height int, w layout.Widget) (*image.RGBA, error) {
	f := NewFrame(width, height)
	f.Layout(w)
	return f.Image()
}

// Save writes img as a PNG, creating the directory if needed.
func Save(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}

// At returns the color of the pixel at (x, y) as NRGBA.
func At(img *image.RGBA, x, y int) color.NRGBA {
	c := img.RGBAAt(x, y)
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

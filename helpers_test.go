package retro_test

import (
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/text"

	retro "github.com/owen800q/Retro-Go"
	"github.com/owen800q/Retro-Go/internal/snapshot"
)

// newTheme returns a theme that only uses the embedded Go fonts, so that
// renders do not depend on the fonts installed on the machine.
func newTheme() *retro.Theme {
	return retro.NewThemeWithShaper(text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection())))
}

// render rasterizes w on the surface color. The test is skipped when the
// machine has no headless GPU context. Set RETRO_SNAPSHOT_DIR to keep the
// PNGs.
func render(t *testing.T, name string, width, height int, th *retro.Theme, w layout.Widget) *image.RGBA {
	t.Helper()
	f := snapshot.NewFrame(width, height)
	f.Layout(onSurface(th, w))
	return rasterize(t, name, f)
}

func onSurface(th *retro.Theme, w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		paint.Fill(gtx.Ops, th.Surface)
		gtx.Constraints.Min = image.Point{}
		return w(gtx)
	}
}

func rasterize(t *testing.T, name string, f *snapshot.Frame) *image.RGBA {
	t.Helper()
	img, err := f.Image()
	if errors.Is(err, snapshot.ErrUnavailable) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	if dir := os.Getenv("RETRO_SNAPSHOT_DIR"); dir != "" && name != "" {
		if err := snapshot.Save(filepath.Join(dir, name+".png"), img); err != nil {
			t.Fatal(err)
		}
	}
	return img
}

func wantPixel(t *testing.T, img *image.RGBA, x, y int, want color.NRGBA, what string) {
	t.Helper()
	if got := snapshot.At(img, x, y); got != want {
		t.Errorf("%s: pixel (%d,%d) = #%02X%02X%02X, want #%02X%02X%02X", what, x, y, got.R, got.G, got.B, want.R, want.G, want.B)
	}
}

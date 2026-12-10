package retro_test

import (
	"testing"

	"gioui.org/io/key"

	"github.com/owen800q/Retro-Go/internal/demo"
	"github.com/owen800q/Retro-Go/internal/snapshot"
)

// renderDemo lays out the demo twice (some controls size themselves from
// the previous frame) and rasterizes it.
func renderDemo(t *testing.T, name string, width, height int, setup func(*demo.App)) {
	t.Helper()
	ui := demo.New(newTheme())
	if setup != nil {
		setup(ui)
	}
	f := snapshot.NewFrame(width, height)
	f.Layout(ui.Layout)
	f.Layout(ui.Layout)
	rasterize(t, name, f)
}

func TestDemoShipment(t *testing.T) {
	renderDemo(t, "shipment", 1044, 720, nil)
}

func TestDemoGallery(t *testing.T) {
	renderDemo(t, "gallery", 1160, 2000, func(ui *demo.App) { ui.Screen = demo.ScreenGallery })
}

// TestDemoInteraction drives the shipment screen with the mouse and
// snapshots the states the static renders do not cover.
func TestDemoInteraction(t *testing.T) {
	ui := demo.New(newTheme())
	f := snapshot.NewFrame(1044, 720)
	frame := func() {
		f.Layout(ui.Layout)
		f.Layout(ui.Layout)
	}
	frame()

	f.Click(110, 149) // Items (6)
	frame()
	rasterize(t, "shipment-items", f)

	f.Click(190, 149) // Documents
	frame()
	rasterize(t, "shipment-documents", f)

	f.Click(123, 34) // Goto
	frame()
	f.Move(150, 100) // Settings ▸
	frame()
	rasterize(t, "shipment-menu", f)

	f.Click(500, 500) // dismiss
	frame()
	f.Click(1005, 682) // Cancel
	frame()
	if !ui.Msg.Visible() {
		t.Fatal("Cancel did not open the message box")
	}
	rasterize(t, "shipment-dialog", f)
	f.Key("N", 0) // not a shortcut: the box stays open
	frame()
	if !ui.Msg.Visible() {
		t.Fatal("the message box closed on an unrelated key")
	}
	f.Key(key.NameEscape, 0)
	frame()
	if ui.Msg.Visible() {
		t.Fatal("Escape did not close the message box")
	}

	// Goto > Component Gallery… switches screens.
	f.Click(123, 34)
	frame()
	f.Click(150, 56)
	frame()
	if ui.Screen != demo.ScreenGallery {
		t.Fatalf("screen = %d after Goto > Component Gallery, want the gallery", ui.Screen)
	}
}

// TestDemoHiDPI renders the shipment screen at 2× scale: bevels stay whole
// device pixels and the layout is the same, twice as large.
func TestDemoHiDPI(t *testing.T) {
	th := newTheme()
	ui := demo.New(th)
	f := snapshot.NewFrame(2088, 1440)
	f.Scale = 2
	f.Layout(ui.Layout)
	f.Layout(ui.Layout)
	img := rasterize(t, "shipment-2x", f)
	// The raised window frame: 2px black outline, then a 2px highlight.
	wantPixel(t, img, 0, 0, th.BorderBlack, "outline")
	wantPixel(t, img, 1, 1, th.BorderBlack, "outline")
	wantPixel(t, img, 2, 2, th.BorderLight, "highlight")
	wantPixel(t, img, 3, 3, th.BorderLight, "highlight")
}

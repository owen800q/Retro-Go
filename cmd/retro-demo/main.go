// Command retro-demo shows the Retro-Go controls: the Shipment Maintenance
// transaction screen and, under Goto > Component Gallery, every control of
// the design system.
package main

import (
	"flag"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"

	retro "github.com/owen800q/Retro-Go"
	"github.com/owen800q/Retro-Go/internal/demo"
)

func main() {
	gallery := flag.Bool("gallery", false, "start in the component gallery")
	flag.Parse()
	go func() {
		if err := run(*gallery); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(gallery bool) error {
	w := new(app.Window)
	w.Option(
		app.Title("Shipment: Display 0000080014"),
		app.Size(unit.Dp(1044), unit.Dp(720)),
		app.MinSize(unit.Dp(640), unit.Dp(400)),
		app.Decorated(false),
	)
	ui := demo.New(retro.NewTheme())
	if gallery {
		ui.Screen = demo.ScreenGallery
	}
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.ConfigEvent:
			ui.Window.Maximized = e.Config.Mode == app.Maximized || e.Config.Mode == app.Fullscreen
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			ui.Layout(gtx)
			if actions := ui.Actions(gtx); actions != 0 {
				w.Perform(actions)
			}
			e.Frame(gtx.Ops)
		}
	}
}

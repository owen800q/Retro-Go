package retro_test

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"

	retro "github.com/owen800q/Retro-Go"
)

// A minimal application: an undecorated window with the retro chrome, a
// toolbar, a form and a status bar.
func Example() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Shipment"), app.Size(unit.Dp(480), unit.Dp(260)), app.Decorated(false))

		th := retro.NewTheme()
		var (
			ops     op.Ops
			win     retro.Window
			save    widget.Clickable
			carrier retro.Combo
			express widget.Bool
			status  = "Ready."
		)
		carriers := []string{"DHL Freight", "UPS Ground", "FedEx Express"}

		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					log.Fatal(e.Err)
				}
				os.Exit(0)
			case app.ConfigEvent:
				win.Maximized = e.Config.Mode == app.Maximized
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				// The caption buttons report minimize, maximize and close.
				w.Perform(win.Update(gtx))
				if save.Clicked(gtx) {
					status = "Saved with " + carrier.Value + "."
				}

				frame := retro.WindowFrame(th, &win, "Shipment: Display 0000080014")
				frame.Icon = retro.IconDocument
				frame.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return retro.Toolbar(th).Layout(gtx,
								retro.ToolbarButton(th, &save, retro.IconSave, "Save").Layout)
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return retro.GroupBox(th, "General data").Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											field := retro.FormField(th, "Carrier")
											field.Required = true
											return field.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												combo := retro.ComboBox(th, &carrier, carriers)
												combo.Width = 200
												return combo.Layout(gtx)
											})
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return retro.FormField(th, "Express?").Layout(gtx,
												retro.ToggleSwitch(th, &express, "Surcharge applies").Layout)
										}),
									)
								})
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return retro.StatusBar(th).Layout(gtx, retro.Bold(th, status).Layout, nil)
						}),
					)
				})
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}

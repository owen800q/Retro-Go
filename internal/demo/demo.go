// Package demo implements the Retro-Go demo application: the Shipment
// Maintenance transaction screen and the Component Gallery. It is shared by
// cmd/retro-demo and by the snapshot tests.
package demo

import (
	"gioui.org/io/system"
	"gioui.org/layout"

	retro "github.com/owen800q/Retro-Go"
)

// Screen selects what the demo window shows.
type Screen uint8

const (
	ScreenShipment Screen = iota
	ScreenGallery
)

// App is the state of the demo application.
type App struct {
	Theme *retro.Theme
	// Window is the window chrome state. Set Window.Maximized from
	// app.ConfigEvent.
	Window retro.Window
	// Screen is the visible screen.
	Screen Screen
	// Msg is the modal message box shared by both screens.
	Msg retro.MessageBox

	shipment shipment
	gallery  gallery
	quit     bool
}

// New returns a demo application showing the shipment screen.
func New(th *retro.Theme) *App {
	a := &App{Theme: th}
	a.shipment.init(a)
	a.gallery.init(a)
	return a
}

// Actions returns the window actions requested since the last call: the
// caption buttons and File > Exit.
func (a *App) Actions(gtx layout.Context) system.Action {
	actions := a.Window.Update(gtx)
	if a.quit {
		a.quit = false
		actions |= system.ActionClose
	}
	return actions
}

// Layout draws the whole window, chrome included.
func (a *App) Layout(gtx layout.Context) layout.Dimensions {
	switch a.Screen {
	case ScreenGallery:
		a.gallery.layout(gtx)
	default:
		a.shipment.layout(gtx)
	}
	retro.MessageBoxOf(a.Theme, &a.Msg).Layout(gtx)
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

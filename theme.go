package retro

import (
	"image/color"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/unit"
)

// Palette holds the color tokens of the design system. It mirrors the
// custom properties in design/colors_and_type.css. Every field can be
// overridden on a Theme before the first frame.
type Palette struct {
	// Surfaces.
	Surface        color.NRGBA // the signature desktop wash
	Surface2       color.NRGBA // panel fill
	Surface3       color.NRGBA // inset fields, hover background
	SurfaceInset   color.NRGBA // input field interior
	SurfaceToolbar color.NRGBA // toolbar gradient end

	// Title bar and header.
	HeaderBlue1    color.NRGBA
	HeaderBlue2    color.NRGBA
	HeaderBlue3    color.NRGBA
	HeaderGloss    color.NRGBA
	TitleBarBorder color.NRGBA

	// Accent (amber).
	Accent     color.NRGBA // selection, primary highlight
	Accent2    color.NRGBA
	AccentSoft color.NRGBA // hover surface
	AccentPale color.NRGBA // row hover

	// Borders.
	BorderLight  color.NRGBA // top/left bevel
	BorderMid    color.NRGBA // flat 1px line
	BorderDark   color.NRGBA // bottom/right bevel
	BorderDarker color.NRGBA
	BorderBlack  color.NRGBA // outer hairline

	// Text.
	Foreground         color.NRGBA
	ForegroundMuted    color.NRGBA
	ForegroundDisabled color.NRGBA
	ForegroundOnAccent color.NRGBA
	ForegroundOnHeader color.NRGBA

	// Links.
	Link        color.NRGBA
	LinkVisited color.NRGBA
	LinkHover   color.NRGBA

	// Status.
	StatusError             color.NRGBA
	StatusErrorBackground   color.NRGBA
	StatusErrorBorder       color.NRGBA
	StatusWarning           color.NRGBA
	StatusWarningBackground color.NRGBA
	StatusWarningText       color.NRGBA
	StatusInfo              color.NRGBA
	StatusInfoBackground    color.NRGBA
	StatusSuccess           color.NRGBA
	StatusSuccessBackground color.NRGBA

	// Inputs and tooltips.
	InputFocusBackground color.NRGBA
	InputErrorBackground color.NRGBA
	TooltipBackground    color.NRGBA

	// Hard (unblurred) shadows.
	DropShadow color.NRGBA
	TextShadow color.NRGBA
}

// Gradients holds the vertical gradients of the design system.
type Gradients struct {
	TitleBar      Gradient
	Toolbar       Gradient
	Button        Gradient
	ButtonHover   Gradient
	ButtonPressed Gradient
	Banner        Gradient
	Avatar        Gradient
}

// Type scale (--type-xs … --type-3xl).
const (
	FontSizeXS  unit.Sp = 10 // status bar, footnote
	FontSizeSM  unit.Sp = 11 // body, fields
	FontSizeMD  unit.Sp = 12 // window title
	FontSizeLG  unit.Sp = 13 // emphasized labels
	FontSizeXL  unit.Sp = 14 // section title
	FontSize2XL unit.Sp = 16 // page title
	FontSize3XL unit.Sp = 20 // hero / dialog title
)

// Spacing scale (--space-1 … --space-8): a 4px grid with a sub-grid.
const (
	Space1 unit.Dp = 2
	Space2 unit.Dp = 4
	Space3 unit.Dp = 6
	Space4 unit.Dp = 8
	Space5 unit.Dp = 12
	Space6 unit.Dp = 16
	Space7 unit.Dp = 20
	Space8 unit.Dp = 24
)

// Default typeface stacks. The theme asks for the Microsoft Sans Serif that
// ships with Windows and falls back to Tahoma, DejaVu Sans and finally the
// embedded Go fonts. No font files are redistributed beyond the Go fonts.
const (
	DefaultFace     font.Typeface = `"Microsoft Sans Serif", "MS Sans Serif", Tahoma, "DejaVu Sans", Go, sans-serif`
	DefaultMonoFace font.Typeface = `"Lucida Console", "Courier New", Consolas, "DejaVu Sans Mono", "Go Mono", monospace`
)

// Theme holds the design tokens and the text shaper shared by every widget.
// Like [gioui.org/widget/material.Theme], each top-level window needs its
// own Theme because a text.Shaper must not be shared between windows.
type Theme struct {
	Shaper *text.Shaper
	Palette
	Gradients Gradients

	// Face is the typeface stack of body text and MonoFace of Mono text.
	Face     font.Typeface
	MonoFace font.Typeface
	// TextSize is the body text size (--type-sm, 11).
	TextSize unit.Sp
}

// NewTheme returns a theme with the default palette. Text is shaped with the
// system fonts, with the Go fonts as the last fallback.
func NewTheme() *Theme {
	return NewThemeWithShaper(text.NewShaper(text.WithCollection(gofont.Collection())))
}

// NewThemeWithShaper returns a theme with the default palette that shapes
// text with shaper. Use it to supply your own font collection:
//
//	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces))
//	th := retro.NewThemeWithShaper(shaper)
func NewThemeWithShaper(shaper *text.Shaper) *Theme {
	th := &Theme{
		Shaper:   shaper,
		Palette:  DefaultPalette(),
		Face:     DefaultFace,
		MonoFace: DefaultMonoFace,
		TextSize: FontSizeSM,
	}
	th.Gradients = DefaultGradients(th.Palette)
	return th
}

// DefaultPalette returns the Retro SAP GUI palette.
func DefaultPalette() Palette {
	return Palette{
		Surface:        rgb(0xD6E4F1),
		Surface2:       rgb(0xEAF1F8),
		Surface3:       rgb(0xF5F8FB),
		SurfaceInset:   rgb(0xFFFFFF),
		SurfaceToolbar: rgb(0xDCE6F2),

		HeaderBlue1:    rgb(0x003D7A),
		HeaderBlue2:    rgb(0x2A6FB8),
		HeaderBlue3:    rgb(0x4A7FB8),
		HeaderGloss:    rgb(0x6FA3D6),
		TitleBarBorder: rgb(0x001E3F),

		Accent:     rgb(0xF0AB00),
		Accent2:    rgb(0xE8A100),
		AccentSoft: rgb(0xFFE8A8),
		AccentPale: rgb(0xFFF6D9),

		BorderLight:  rgb(0xFFFFFF),
		BorderMid:    rgb(0xA6B4C5),
		BorderDark:   rgb(0x6E7A89),
		BorderDarker: rgb(0x4A5566),
		BorderBlack:  rgb(0x000000),

		Foreground:         rgb(0x000000),
		ForegroundMuted:    rgb(0x4A5566),
		ForegroundDisabled: rgb(0x8A95A5),
		ForegroundOnAccent: rgb(0x000000),
		ForegroundOnHeader: rgb(0xFFFFFF),

		Link:        rgb(0x1F6BB8),
		LinkVisited: rgb(0x6B3F8A),
		LinkHover:   rgb(0xC8281E),

		StatusError:             rgb(0xC8281E),
		StatusErrorBackground:   rgb(0xFBE5E2),
		StatusErrorBorder:       rgb(0x8C1A13),
		StatusWarning:           rgb(0xE8A100),
		StatusWarningBackground: rgb(0xFFF4D6),
		StatusWarningText:       rgb(0x8A5E00),
		StatusInfo:              rgb(0x1F6BB8),
		StatusInfoBackground:    rgb(0xE0EDF8),
		StatusSuccess:           rgb(0x2E8B3E),
		StatusSuccessBackground: rgb(0xE2F1E5),

		InputFocusBackground: rgb(0xFFFFE1),
		InputErrorBackground: rgb(0xFFEAE7),
		TooltipBackground:    rgb(0xFFFFE1),

		DropShadow: argb(0x40000000),
		TextShadow: argb(0x66000000),
	}
}

// DefaultGradients derives the gradients of the design system from p.
func DefaultGradients(p Palette) Gradients {
	return Gradients{
		TitleBar: Gradient{
			{0, p.HeaderBlue1},
			{0.35, p.HeaderBlue2},
			{0.5, p.HeaderGloss},
			{0.65, p.HeaderBlue2},
			{1, p.HeaderBlue1},
		},
		Toolbar:       Gradient{{0, p.Surface3}, {1, p.SurfaceToolbar}},
		Button:        Gradient{{0, rgb(0xFFFFFF)}, {1, rgb(0xE2EAF3)}},
		ButtonHover:   Gradient{{0, rgb(0xFFF6D9)}, {1, rgb(0xFFD984)}},
		ButtonPressed: Gradient{{0, rgb(0xDDC575)}, {1, rgb(0xFFE8A8)}},
		Banner:        Gradient{{0, rgb(0xFFF6D9)}, {1, rgb(0xFFE8A8)}},
		Avatar:        Gradient{{0, p.HeaderBlue2}, {1, p.HeaderBlue1}},
	}
}

func rgb(c uint32) color.NRGBA {
	return argb(0xff000000 | c)
}

func argb(c uint32) color.NRGBA {
	return color.NRGBA{A: uint8(c >> 24), R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c)}
}

var white = rgb(0xFFFFFF)

package retro_test

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"

	retro "github.com/owen800q/Retro-Go"
)

func pages(items []retro.PageItem) string {
	var b strings.Builder
	for i, it := range items {
		if i > 0 {
			b.WriteByte(' ')
		}
		switch it.Kind {
		case retro.PagePrevious:
			b.WriteString("<")
		case retro.PageNext:
			b.WriteString(">")
		case retro.PageEllipsis:
			b.WriteString("…")
		default:
			if it.Current {
				fmt.Fprintf(&b, "[%d]", it.Page)
			} else {
				b.WriteString(strconv.Itoa(it.Page))
			}
		}
		if !it.Enabled && it.Kind != retro.PageEllipsis {
			b.WriteString("!")
		}
	}
	return b.String()
}

func TestBuildPages(t *testing.T) {
	tests := []struct {
		current, count, max int
		want                string
	}{
		{1, 1, 7, "<! [1] >!"},
		{1, 5, 7, "<! [1] 2 3 4 5 >"},
		{7, 7, 7, "< 1 2 3 4 5 6 [7] >!"},
		{2, 20, 7, "< 1 [2] 3 4 5 … 20 >"},
		{4, 20, 7, "< 1 2 3 [4] 5 … 20 >"},
		{5, 20, 7, "< 1 … 4 [5] 6 … 20 >"},
		{10, 20, 7, "< 1 … 9 [10] 11 … 20 >"},
		{17, 20, 7, "< 1 … 16 [17] 18 19 20 >"},
		{20, 20, 7, "< 1 … 16 17 18 19 [20] >!"},
		{10, 20, 9, "< 1 … 8 9 [10] 11 12 … 20 >"},
		{3, 20, 2, "< 1 … [3] … 20 >"},           // maxVisible is at least 5
		{99, 20, 7, "< 1 … 16 17 18 19 [20] >!"}, // current is clamped
		{0, 0, 7, "<! [1] >!"},
	}
	for _, tt := range tests {
		got := pages(retro.BuildPages(tt.current, tt.count, tt.max))
		if got != tt.want {
			t.Errorf("BuildPages(%d, %d, %d) = %s, want %s", tt.current, tt.count, tt.max, got, tt.want)
		}
	}
}

func TestFormatBadge(t *testing.T) {
	tests := []struct {
		count, max int
		want       string
	}{{0, 99, "0"}, {3, 99, "3"}, {99, 99, "99"}, {100, 99, "99+"}, {120, 9, "9+"}, {120, 0, "120"}}
	for _, tt := range tests {
		if got := retro.FormatBadge(tt.count, tt.max); got != tt.want {
			t.Errorf("FormatBadge(%d, %d) = %q, want %q", tt.count, tt.max, got, tt.want)
		}
	}
	th := newTheme()
	if retro.Badge(th, 0).Visible() {
		t.Error("a zero badge is visible without ShowZero")
	}
	zero := retro.Badge(th, 0)
	zero.ShowZero = true
	if !zero.Visible() {
		t.Error("a zero badge with ShowZero is hidden")
	}
	if !retro.Badge(th, 3).Visible() {
		t.Error("a badge with a count is hidden")
	}
}

func TestGradientAt(t *testing.T) {
	g := retro.Gradient{{Offset: 0, Color: color.NRGBA{A: 0xFF}}, {Offset: 1, Color: color.NRGBA{R: 200, G: 100, B: 50, A: 0xFF}}}
	if got := g.At(0); got != g[0].Color {
		t.Errorf("At(0) = %v", got)
	}
	if got := g.At(1); got != g[1].Color {
		t.Errorf("At(1) = %v", got)
	}
	if got, want := g.At(0.5), (color.NRGBA{R: 100, G: 50, B: 25, A: 0xFF}); got != want {
		t.Errorf("At(0.5) = %v, want %v", got, want)
	}
	if got := g.At(-1); got != g[0].Color {
		t.Errorf("At(-1) = %v, want the first stop", got)
	}
	if got := g.At(2); got != g[1].Color {
		t.Errorf("At(2) = %v, want the last stop", got)
	}
	if got := (retro.Gradient{}).At(0.5); got != (color.NRGBA{}) {
		t.Errorf("empty gradient At = %v", got)
	}
}

// TestPaletteMatchesDesignTokens checks the Go palette against the CSS
// custom properties of the design system.
func TestPaletteMatchesDesignTokens(t *testing.T) {
	file, err := os.Open("design/colors_and_type.css")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	css := map[string]color.NRGBA{}
	re := regexp.MustCompile(`^\s*--([a-z0-9-]+):\s*#([0-9A-Fa-f]{6})\s*;`)
	sc := bufio.NewScanner(file)
	for sc.Scan() {
		if m := re.FindStringSubmatch(sc.Text()); m != nil {
			v, _ := strconv.ParseUint(m[2], 16, 32)
			css[m[1]] = color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xFF}
		}
	}
	p := retro.DefaultPalette()
	tokens := map[string]color.NRGBA{
		"surface": p.Surface, "surface-2": p.Surface2, "surface-3": p.Surface3,
		"surface-inset": p.SurfaceInset, "surface-toolbar": p.SurfaceToolbar,
		"header-blue-1": p.HeaderBlue1, "header-blue-2": p.HeaderBlue2, "header-blue-3": p.HeaderBlue3,
		"header-gloss": p.HeaderGloss,
		"accent":       p.Accent, "accent-2": p.Accent2, "accent-soft": p.AccentSoft, "accent-pale": p.AccentPale,
		"border-light": p.BorderLight, "border-mid": p.BorderMid, "border-dark": p.BorderDark,
		"border-darker": p.BorderDarker, "border-black": p.BorderBlack,
		"fg": p.Foreground, "fg-muted": p.ForegroundMuted, "fg-disabled": p.ForegroundDisabled,
		"fg-on-accent": p.ForegroundOnAccent, "fg-on-header": p.ForegroundOnHeader,
		"link": p.Link, "link-visited": p.LinkVisited, "link-hover": p.LinkHover,
		"status-error": p.StatusError, "status-error-bg": p.StatusErrorBackground,
		"status-warning": p.StatusWarning, "status-warning-bg": p.StatusWarningBackground,
		"status-info": p.StatusInfo, "status-info-bg": p.StatusInfoBackground,
		"status-success": p.StatusSuccess, "status-success-bg": p.StatusSuccessBackground,
	}
	for name, got := range tokens {
		want, ok := css[name]
		if !ok {
			t.Errorf("--%s is not defined in the design tokens", name)
			continue
		}
		if got != want {
			t.Errorf("--%s = #%02X%02X%02X in Go, #%02X%02X%02X in CSS", name, got.R, got.G, got.B, want.R, want.G, want.B)
		}
	}
}

func TestBevelKinds(t *testing.T) {
	widths := map[retro.BevelKind]int{
		retro.BevelNone: 0, retro.BevelRaised: 1, retro.BevelRaisedStrong: 2, retro.BevelSunken: 1,
		retro.BevelSunkenStrong: 2, retro.BevelFlat: 1, retro.BevelFieldset: 2,
	}
	for kind, want := range widths {
		if got := kind.BorderWidth(); got != want {
			t.Errorf("%v.BorderWidth() = %d, want %d", kind, got, want)
		}
	}
}

// TestBevelPixels checks every bevel kind pixel by pixel: the hairlines are
// exactly one device pixel wide and use the token colors.
func TestBevelPixels(t *testing.T) {
	th := newTheme()
	kinds := []retro.BevelKind{retro.BevelRaised, retro.BevelRaisedStrong, retro.BevelSunken,
		retro.BevelSunkenStrong, retro.BevelFlat, retro.BevelFieldset}
	const w, h, gap = 40, 30, 10
	img := render(t, "bevels", len(kinds)*(w+gap)+gap, h+2*gap, th, func(gtx layout.Context) layout.Dimensions {
		for i, k := range kinds {
			st := op.Offset(image.Pt(gap+i*(w+gap), gap)).Push(gtx.Ops)
			th.Bevel(k, retro.Solid(th.Surface2)).Paint(gtx, image.Pt(w, h))
			st.Pop()
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	type px struct {
		x, y int // relative to the bevel; negative counts from the far edge
		want color.NRGBA
		what string
	}
	light, dark, mid, black, fill := th.BorderLight, th.BorderDark, th.BorderMid, th.BorderBlack, th.Surface2
	checks := map[retro.BevelKind][]px{
		retro.BevelRaised: {
			{0, 0, light, "top-left"}, {5, 0, light, "top"}, {0, 5, light, "left"},
			{-1, 5, dark, "right"}, {5, -1, dark, "bottom"}, {-1, -1, dark, "bottom-right"},
			{1, 1, fill, "fill"}, {-2, -2, fill, "fill"},
		},
		retro.BevelRaisedStrong: {
			{0, 0, black, "outline"}, {-1, -1, black, "outline"}, {5, 0, black, "outline top"},
			{1, 1, light, "highlight"}, {5, 1, light, "highlight top"}, {1, 5, light, "highlight left"},
			{-2, 5, dark, "shadow right"}, {5, -2, dark, "shadow bottom"},
			{2, 2, fill, "fill"}, {-3, -3, fill, "fill"},
		},
		retro.BevelSunken: {
			{0, 0, dark, "top-left"}, {5, 0, dark, "top"}, {0, 5, dark, "left"},
			{-1, 5, light, "right"}, {5, -1, light, "bottom"},
			{1, 1, fill, "fill"},
		},
		retro.BevelSunkenStrong: {
			{0, 0, black, "outline"}, {-1, -1, black, "outline"},
			{1, 1, dark, "shadow"}, {5, 1, dark, "shadow top"},
			{-2, 5, light, "highlight right"}, {5, -2, light, "highlight bottom"},
			{2, 2, fill, "fill"},
		},
		retro.BevelFlat: {
			{0, 0, mid, "line"}, {-1, -1, mid, "line"}, {5, 0, mid, "line top"}, {0, 5, mid, "line left"},
			{1, 1, fill, "fill"}, {-2, -2, fill, "fill"},
		},
		retro.BevelFieldset: {
			{0, 0, dark, "outer"}, {-1, -1, dark, "outer"},
			{1, 1, light, "inner"}, {-2, -2, light, "inner"},
			{2, 2, fill, "fill"},
		},
	}
	for i, k := range kinds {
		x0, y0 := gap+i*(w+gap), gap
		for _, c := range checks[k] {
			x, y := c.x, c.y
			if x < 0 {
				x += w
			}
			if y < 0 {
				y += h
			}
			wantPixel(t, img, x0+x, y0+y, c.want, k.String()+" "+c.what)
		}
		// Nothing is drawn outside the bevel.
		wantPixel(t, img, x0-1, y0+5, th.Surface, k.String()+" outside left")
		wantPixel(t, img, x0+w, y0+5, th.Surface, k.String()+" outside right")
	}
}

func TestIcons(t *testing.T) {
	icons := retro.Icons()
	if len(icons) != 44 {
		t.Fatalf("len(Icons()) = %d, want 44", len(icons))
	}
	seen := map[string]bool{}
	for _, ic := range icons {
		name := ic.String()
		if name == "" || seen[name] {
			t.Errorf("icon %d has an empty or duplicate name %q", ic, name)
		}
		seen[name] = true
	}
	for _, name := range []string{"New", "SaveAs", "Close", "Calendar", "Attach"} {
		if !seen[name] {
			t.Errorf("icon %q is missing", name)
		}
	}
	if got := retro.NoIcon.String(); got != "" && seen[got] {
		t.Errorf("NoIcon is named like a real icon: %q", got)
	}
	// Every icon draws something, at 16 and at 32px.
	th := newTheme()
	const cell = 40
	img := render(t, "icons", 11*cell, 4*cell*2, th, func(gtx layout.Context) layout.Dimensions {
		for i, ic := range icons {
			st := op.Offset(image.Pt((i%11)*cell+4, (i/11)*cell+4)).Push(gtx.Ops)
			ic.LayoutSize(gtx, 32)
			st.Pop()
			st = op.Offset(image.Pt((i%11)*cell+12, (4+i/11)*cell+12)).Push(gtx.Ops)
			ic.Layout(gtx)
			st.Pop()
		}
		return layout.Dimensions{Size: gtx.Constraints.Max}
	})
	for i, ic := range icons {
		for _, big := range []bool{true, false} {
			r := image.Rect(0, 0, 32, 32).Add(image.Pt((i%11)*cell+4, (i/11)*cell+4))
			if !big {
				r = image.Rect(0, 0, 16, 16).Add(image.Pt((i%11)*cell+12, (4+i/11)*cell+12))
			}
			drawn := false
			for y := r.Min.Y; y < r.Max.Y && !drawn; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					c := img.RGBAAt(x, y)
					if (color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}) != th.Surface {
						drawn = true
						break
					}
				}
			}
			if !drawn {
				t.Errorf("icon %s drew nothing (32px: %v)", ic, big)
			}
		}
	}
}

func TestEnums(t *testing.T) {
	var tone retro.Tone
	for tone = retro.ToneNone; tone <= retro.ToneSuccess; tone++ {
		if tone.String() == "" {
			t.Errorf("tone %d has no name", tone)
		}
		if (tone.Icon() == retro.NoIcon) != (tone == retro.ToneNone) {
			t.Errorf("tone %v icon = %v", tone, tone.Icon())
		}
	}
	for r, want := range map[retro.MessageBoxResult]string{
		retro.ResultNone: "None", retro.ResultOK: "OK", retro.ResultCancel: "Cancel", retro.ResultYes: "Yes", retro.ResultNo: "No",
	} {
		if r.String() != want {
			t.Errorf("result %d = %q, want %q", r, r.String(), want)
		}
	}
	for ic, want := range map[retro.MessageBoxIcon]retro.Icon{
		retro.MessageNone: retro.NoIcon, retro.MessageError: retro.IconError, retro.MessageQuestion: retro.IconHelp,
		retro.MessageWarning: retro.IconWarning, retro.MessageInformation: retro.IconInfo,
	} {
		if ic.Icon() != want {
			t.Errorf("message box icon %d = %v, want %v", ic, ic.Icon(), want)
		}
	}
}

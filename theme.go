// Package fui is the Fluent 2 design system for MyGo's native UI toolkit.
//
// A view wraps the toolkit's context in a fui.Context, which carries the
// theme the components draw with:
//
//	func (app *App) view(c *ui.Context) {
//		fc := fui.New(c, fui.Light())
//		fui.Title2(fc, "Settings")
//		if fui.Button(fc, "Save", fui.Primary()).Clicked() {
//			app.save()
//		}
//	}
//
// Every component returns a ui.Element, so the whole toolkit stays
// available for styling and layout.
package fui

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Colors are the semantic color tokens of Fluent 2. Components read them
// through the theme, so a theme changes every component at once.
type Colors struct {
	// Foreground text colors, from the strongest to the muted.
	NeutralForeground1        ui.Color
	NeutralForeground2        ui.Color
	NeutralForeground3        ui.Color
	NeutralForeground4        ui.Color
	NeutralForegroundDisabled ui.Color
	NeutralForegroundInvert   ui.Color

	// Surfaces, from the window to the deepest recess.
	NeutralBackground1       ui.Color
	NeutralBackground2       ui.Color
	NeutralBackground3       ui.Color
	NeutralBackground4       ui.Color
	NeutralBackground5       ui.Color
	NeutralBackground6       ui.Color
	NeutralBackgroundInvert  ui.Color
	NeutralBackgroundOverlay ui.Color

	// Lines.
	NeutralStroke1        ui.Color
	NeutralStroke2        ui.Color
	NeutralStroke3        ui.Color
	NeutralStrokeAccessib ui.Color
	NeutralStrokeDisabled ui.Color

	// Brand, for primary actions and selection.
	BrandForeground1      ui.Color
	BrandForeground2      ui.Color
	BrandForegroundLink   ui.Color
	BrandBackground       ui.Color
	BrandBackgroundHover  ui.Color
	BrandBackgroundPress  ui.Color
	BrandBackground2      ui.Color
	BrandBackground2Hover ui.Color
	BrandStroke1          ui.Color
	BrandStroke2          ui.Color
	BrandText             ui.Color

	// Compound brand, for checked controls.
	CompoundBackground      ui.Color
	CompoundBackgroundHover ui.Color

	// Status, each with a background, a line, and a solid face for a
	// filled badge.
	DangerForeground  ui.Color
	DangerBackground  ui.Color
	DangerBorder      ui.Color
	DangerSolid       ui.Color
	SuccessForeground ui.Color
	SuccessBackground ui.Color
	SuccessBorder     ui.Color
	SuccessSolid      ui.Color
	WarningForeground ui.Color
	WarningBackground ui.Color
	WarningBorder     ui.Color
	WarningSolid      ui.Color
	InfoForeground    ui.Color
	InfoBackground    ui.Color
	InfoBorder        ui.Color
	InfoSolid         ui.Color

	// Overlays.
	Shadow      ui.Color
	ShadowHeavy ui.Color
	Backdrop    ui.Color
	Selection   ui.Color
}

// Radii are the corner radii of Fluent 2, in DIPs.
type Radii struct {
	Small    float32
	Medium   float32
	Large    float32
	XLarge   float32
	Circular float32
}

// TextStyle is one step of the Fluent 2 type ramp.
type TextStyle struct {
	Size       float32
	LineHeight float32
	Weight     int
}

// Apply styles an element with this step of the ramp.
func (s TextStyle) Apply(e ui.Element) ui.Element {
	if s.Size > 0 {
		e = e.FontSize(s.Size)
	}
	if s.LineHeight > 0 && s.Size > 0 {
		e = e.LineHeight(s.LineHeight / s.Size)
	}
	if s.Weight > 0 {
		e = e.FontWeight(s.Weight)
	}
	return e
}

// TypeRamp is the Fluent 2 type ramp.
type TypeRamp struct {
	Caption2    TextStyle
	Caption1    TextStyle
	Body1       TextStyle
	Body1Strong TextStyle
	Body2       TextStyle
	Subtitle1   TextStyle
	Subtitle2   TextStyle
	Title1      TextStyle
	Title2      TextStyle
	Title3      TextStyle
	LargeTitle  TextStyle
	Display     TextStyle
}

// FontWeights of Fluent 2.
const (
	WeightRegular  = 400
	WeightMedium   = 500
	WeightSemibold = 600
	WeightBold     = 700
)

// Theme is a Fluent 2 theme. Its UI field is the toolkit theme the
// components set on their context, so toolkit widgets mixed into a
// Fluent view follow the same colors and metrics.
type Theme struct {
	Name string
	Dark bool
	C    Colors
	R    Radii
	T    TypeRamp
	UI   ui.Theme
}

// Light returns Fluent 2's web light theme.
func Light() *Theme {
	return newTheme(false)
}

// Dark returns Fluent 2's web dark theme.
func Dark() *Theme {
	return newTheme(true)
}

func newTheme(dark bool) *Theme {
	t := &Theme{Name: "Fluent 2 Web Light", Dark: dark}
	ramp := TypeRamp{
		Caption2:    TextStyle{10, 14, WeightRegular},
		Caption1:    TextStyle{12, 16, WeightRegular},
		Body1:       TextStyle{14, 20, WeightRegular},
		Body1Strong: TextStyle{14, 20, WeightSemibold},
		Body2:       TextStyle{16, 22, WeightRegular},
		Subtitle1:   TextStyle{12, 16, WeightSemibold},
		Subtitle2:   TextStyle{16, 22, WeightSemibold},
		Title1:      TextStyle{20, 26, WeightSemibold},
		Title2:      TextStyle{28, 36, WeightSemibold},
		Title3:      TextStyle{32, 40, WeightSemibold},
		LargeTitle:  TextStyle{40, 52, WeightSemibold},
		Display:     TextStyle{68, 92, WeightSemibold},
	}
	t.R = Radii{Small: 2, Medium: 4, Large: 6, XLarge: 8, Circular: 9999}
	t.T = ramp

	t.UI = *ui.LightTheme()
	if dark {
		t.UI = *ui.DarkTheme()
		t.Name = "Fluent 2 Web Dark"
	}
	t.C = palette(dark)

	t.UI.Background = t.C.NeutralBackground1
	t.UI.Surface = t.C.NeutralBackground1
	t.UI.SurfaceHover = t.C.NeutralBackground3
	t.UI.SurfacePressed = t.C.NeutralBackground4
	t.UI.Border = t.C.NeutralStroke1
	t.UI.Text = t.C.NeutralForeground1
	t.UI.TextMuted = t.C.NeutralForeground3
	t.UI.Accent = t.C.BrandBackground
	t.UI.AccentHover = t.C.BrandBackgroundHover
	t.UI.AccentPressed = t.C.BrandBackgroundPress
	t.UI.AccentText = t.C.BrandText
	t.UI.Danger = t.C.DangerForeground
	t.UI.Warning = t.C.WarningForeground
	t.UI.Success = t.C.SuccessForeground
	t.UI.Selection = t.C.Selection
	t.UI.Focus = t.C.BrandStroke1
	t.UI.Inverse = t.C.NeutralBackgroundInvert
	t.UI.InverseText = t.C.NeutralBackground1
	t.UI.Radius = t.R.Medium
	t.UI.Spacing = 4
	t.UI.FontSize = t.T.Body1.Size
	t.UI.TooltipDelay = 500 * time.Millisecond
	return t
}

func palette(dark bool) Colors {
	if dark {
		return Colors{
			NeutralForeground1:        hex("#ffffff"),
			NeutralForeground2:        hex("#d6d6d6"),
			NeutralForeground3:        hex("#adadad"),
			NeutralForeground4:        hex("#999999"),
			NeutralForegroundDisabled: hex("#5c5c5c"),
			NeutralForegroundInvert:   hex("#242424"),

			NeutralBackground1:       hex("#292929"),
			NeutralBackground2:       hex("#1f1f1f"),
			NeutralBackground3:       hex("#141414"),
			NeutralBackground4:       hex("#0a0a0a"),
			NeutralBackground5:       hex("#050505"),
			NeutralBackground6:       hex("#000000"),
			NeutralBackgroundInvert:  hex("#ffffff"),
			NeutralBackgroundOverlay: hex("#292929"),

			NeutralStroke1:        hex("#666666"),
			NeutralStroke2:        hex("#525252"),
			NeutralStroke3:        hex("#3d3d3d"),
			NeutralStrokeAccessib: hex("#adadad"),
			NeutralStrokeDisabled: hex("#5c5c5c"),

			BrandForeground1:      hex("#479ef5"),
			BrandForeground2:      hex("#62abf5"),
			BrandForegroundLink:   hex("#479ef5"),
			BrandBackground:       hex("#115ea3"),
			BrandBackgroundHover:  hex("#0f6cbd"),
			BrandBackgroundPress:  hex("#0f548c"),
			BrandBackground2:      hex("#082338"),
			BrandBackground2Hover: hex("#0a2e4a"),
			BrandStroke1:          hex("#479ef5"),
			BrandStroke2:          hex("#082338"),
			BrandText:             hex("#ffffff"),

			CompoundBackground:      hex("#479ef5"),
			CompoundBackgroundHover: hex("#2886de"),

			DangerForeground:  hex("#ff99a4"),
			DangerBackground:  hex("#3f1011"),
			DangerBorder:      hex("#d13438"),
			DangerSolid:       hex("#d13438"),
			SuccessForeground: hex("#54b054"),
			SuccessBackground: hex("#052505"),
			SuccessBorder:     hex("#54b054"),
			SuccessSolid:      hex("#107c10"),
			WarningForeground: hex("#fce100"),
			WarningBackground: hex("#433519"),
			WarningBorder:     hex("#fce100"),
			WarningSolid:      hex("#f7630c"),
			InfoForeground:    hex("#479ef5"),
			InfoBackground:    hex("#082338"),
			InfoBorder:        hex("#0f6cbd"),
			InfoSolid:         hex("#0f6cbd"),

			Shadow:      ui.RGBA(0, 0, 0, 0.28),
			ShadowHeavy: ui.RGBA(0, 0, 0, 0.40),
			Backdrop:    ui.RGBA(0, 0, 0, 0.50),
			Selection:   hex("#115ea3"),
		}
	}
	return Colors{
		NeutralForeground1:        hex("#242424"),
		NeutralForeground2:        hex("#424242"),
		NeutralForeground3:        hex("#616161"),
		NeutralForeground4:        hex("#707070"),
		NeutralForegroundDisabled: hex("#bdbdbd"),
		NeutralForegroundInvert:   hex("#ffffff"),

		NeutralBackground1:       hex("#ffffff"),
		NeutralBackground2:       hex("#fafafa"),
		NeutralBackground3:       hex("#f5f5f5"),
		NeutralBackground4:       hex("#f0f0f0"),
		NeutralBackground5:       hex("#ebebeb"),
		NeutralBackground6:       hex("#e6e6e6"),
		NeutralBackgroundInvert:  hex("#292929"),
		NeutralBackgroundOverlay: hex("#ffffff"),

		NeutralStroke1:        hex("#d1d1d1"),
		NeutralStroke2:        hex("#e0e0e0"),
		NeutralStroke3:        hex("#f0f0f0"),
		NeutralStrokeAccessib: hex("#616161"),
		NeutralStrokeDisabled: hex("#e0e0e0"),

		BrandForeground1:      hex("#0f6cbd"),
		BrandForeground2:      hex("#115ea3"),
		BrandForegroundLink:   hex("#0f6cbd"),
		BrandBackground:       hex("#0f6cbd"),
		BrandBackgroundHover:  hex("#115ea3"),
		BrandBackgroundPress:  hex("#0f548c"),
		BrandBackground2:      hex("#ebf3fc"),
		BrandBackground2Hover: hex("#cfe4fa"),
		BrandStroke1:          hex("#0f6cbd"),
		BrandStroke2:          hex("#cfe4fa"),
		BrandText:             hex("#ffffff"),

		CompoundBackground:      hex("#0f6cbd"),
		CompoundBackgroundHover: hex("#115ea3"),

		DangerForeground:  hex("#b10e1c"),
		DangerBackground:  hex("#fdf3f4"),
		DangerBorder:      hex("#d13438"),
		DangerSolid:       hex("#d13438"),
		SuccessForeground: hex("#107c10"),
		SuccessBackground: hex("#f1faf1"),
		SuccessBorder:     hex("#107c10"),
		SuccessSolid:      hex("#107c10"),
		WarningForeground: hex("#bc4b09"),
		WarningBackground: hex("#fff9f5"),
		WarningBorder:     hex("#f7630c"),
		WarningSolid:      hex("#f7630c"),
		InfoForeground:    hex("#0f6cbd"),
		InfoBackground:    hex("#ebf3fc"),
		InfoBorder:        hex("#cfe4fa"),
		InfoSolid:         hex("#0f6cbd"),

		Shadow:      ui.RGBA(0, 0, 0, 0.14),
		ShadowHeavy: ui.RGBA(0, 0, 0, 0.24),
		Backdrop:    ui.RGBA(0, 0, 0, 0.40),
		Selection:   hex("#0f6cbd"),
	}
}

func hex(s string) ui.Color { return ui.Hex(s) }

// Shadow casts one of Fluent 2's elevation shadows on an element. Depth is
// 2, 4, 8, 16, 28 or 64, the token's number, as in shadow16.
func (t *Theme) Shadow(e ui.Element, depth float32) ui.Element {
	y, blur, c := float32(1), float32(2), t.C.Shadow
	switch depth {
	case 4:
		y, blur = 2, 4
	case 8:
		y, blur = 4, 8
	case 16:
		y, blur = 8, 16
	case 28:
		y, blur, c = 14, 28, t.C.ShadowHeavy
	case 64:
		y, blur, c = 32, 64, t.C.ShadowHeavy
	}
	return e.Shadow(0, y, blur, 0, c)
}

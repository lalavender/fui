package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"fui"
)

// The pages of this file: the Styles and Motion groups, the guidance pages
// of Accessibility, Design and Fundamentals, and the Shell, System and
// Windowing groups. Each page is registered once and draws a demo from the
// controls of this port, or says what replaces the XAML concept.

func init() {
	registerDemo("acrylic", Demo{
		Status: Equivalent,
		Note: "This port has fui.Acrylic: a translucent panel of the Fluent acrylic color with Tint, " +
			"TintOpacity, Blur and Noise. Go cannot sample the desktop behind a window, so the panel " +
			"tints its own background rather than the desktop, and a window-level material comes from " +
			"mygo's window vibrancy.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			grain := ui.Local(col, "grain", func() bool { return false })
			col.Children(func() {
				backdrop := ui.Box(c.Context).FillWidth().Height(180).Padding(16).Radius(t.R.Large)
				backdrop.LinearGradient(ui.LinearGradient{
					Angle: 25,
					Stops: []ui.GradientStop{
						{Color: t.C.BrandBackground, At: 0},
						{Color: t.C.BrandBackground2, At: 1},
					},
				})
				backdrop.Children(func() {
					ui.Row(c.Context).Gap(12).Children(func() {
						fui.Acrylic(c, func() {
							fui.Body1Strong(c, "Default acrylic")
							sysNote(c, "The panel's own tint.")
						}, fui.AcrylicProps{Noise: *grain}).Width(200)
						fui.Acrylic(c, func() {
							fui.Body1Strong(c, "Luminosity")
							sysNote(c, "Tinted toward the brand color.")
						}, fui.AcrylicProps{Tint: t.C.BrandBackground, TintOpacity: 0.35, Noise: *grain}).Width(200)
					})
				})
				fui.Switch(c, grain, "Add the acrylic grain")
				sysNote(c, "The gradient stands in for the desktop a real window would sample; Blur blurs the "+
					"panel's own content when a sample needs it.")
			})
			return col
		},
	})

	registerDemo("animatedicon", Demo{
		Status: Supported,
		Note: "fui.AnimatedIcon is the control: it shows the rest glyph, swaps to the animated one and " +
			"scales it in on hover, and spins while pressed. The animation is decorative, so the meaning " +
			"stays on the control that holds it.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := sysColumn(c)
			col.Children(func() {
				ui.Row(c.Context).Gap(8).AlignItems(ui.Center).Children(func() {
					fui.AnimatedIcon(c, fui.Play, fui.Pause, fui.AnimatedIconProps{Size: 32})
					fui.Caption1(c, "Hover an icon").
						TextColor(c.Theme.C.NeutralForeground3)
				})
				ui.Row(c.Context).Gap(24).AlignItems(ui.Center).Children(func() {
					for _, pair := range []struct{ rest, animated *ui.SVG }{
						{fui.Play, fui.Pause},
						{fui.Add, fui.Dismiss},
						{fui.Heart, fui.Star},
					} {
						fui.AnimatedIcon(c, pair.rest, pair.animated, fui.AnimatedIconProps{Size: 20})
					}
				})
				sysNote(c, "The control animates the glyph and the scale; the caption beside each icon "+
					"names what it means.")
			})
			return col
		},
	})

	registerDemo("compactsizing", Demo{
		Status: Guidance,
		Note: "WinUI switches a whole page to compact sizes with a resource dictionary. This port has no " +
			"resource dictionary: density is per control. ButtonProps.Size takes SizeSmall (24 DIP), " +
			"SizeMedium (32) or SizeLarge (40); any element takes Padding, Height and Gap; the metrics " +
			"are the table in docs/PATTERNS.md. An app that toggles density keeps the flag in its state " +
			"and passes the matching sizes to its controls, as it passes them any other prop.",
	})

	registerDemo("iconelement", Demo{
		Status: Supported,
		Note: "SymbolIcon, FontIcon, PathIcon and ImageIcon all become *ui.SVG icons drawn by ui.Icon, " +
			"kept in fui/icons.go and drawn with strokeIcon; FontSize sizes one, and the icon takes the " +
			"text's color unless set. A bitmap icon is fui.Image or fui.ImageButton.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			on := ui.Local(col, "on", func() bool { return false })
			col.Children(func() {
				ui.Row(c.Context).Gap(20).AlignItems(ui.Center).Children(func() {
					ui.Icon(c.Context, fui.Settings).FontSize(20).TextColor(t.C.NeutralForeground1)
					ui.Icon(c.Context, fui.Heart).FontSize(24).TextColor(t.C.BrandForeground1)
					ui.Icon(c.Context, fui.CheckCircle).FontSize(28).TextColor(t.C.SuccessForeground)
					ui.Icon(c.Context, fui.Warning).FontSize(32).TextColor(t.C.WarningForeground)
				})
				ui.Row(c.Context).Gap(8).Children(func() {
					fui.Button(c, "Symbol icon", fui.ButtonProps{Icon: fui.Add})
					fui.Button(c, "Path icon", fui.ButtonProps{Icon: fui.Heart, Appearance: fui.AppearanceOutline})
					fui.ToggleButton(c, on, "Grid", fui.ButtonProps{Icon: fui.Grid})
					fui.IconButton(c, fui.More, "More options")
				})
				sysNote(c, "A bare icon is decorative; a control that shows only an icon needs its Label.")
			})
			return col
		},
	})

	registerDemo("line", Demo{
		Status: Equivalent,
		Note: "Line, Polyline, Path and GeometryGroup map to ui.Painter: p.Line draws horizontal and " +
			"vertical lines, p.StrokePolyline any angle, and p.FillPath or p.StrokePath a ui.Path. They " +
			"are drawn in an element's Draw callback; there is no shape tree.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				ui.Row(c.Context).Gap(12).Children(func() {
					flat := sysPanel(c, 200, 110)
					flat.Draw(func(p *ui.Painter, r ui.Rect) {
						p.Line(r.X+12, r.Y+r.H/2, r.X+r.W-12, r.Y+r.H/2, 2, t.C.BrandBackground)
					})
					slanted := sysPanel(c, 200, 110)
					slanted.Draw(func(p *ui.Painter, r ui.Rect) {
						p.StrokePolyline([][2]float32{
							{r.X + 16, r.Y + r.H - 18},
							{r.X + r.W/2, r.Y + 24},
							{r.X + r.W - 16, r.Y + r.H - 30},
						}, 2, t.C.BrandBackground)
					})
					triangle := sysPanel(c, 200, 110)
					triangle.Draw(func(p *ui.Painter, r ui.Rect) {
						var path ui.Path
						path.MoveTo(r.X+r.W/2, r.Y+16).
							LineTo(r.X+r.W-20, r.Y+r.H-16).
							LineTo(r.X+20, r.Y+r.H-16).
							Close()
						p.StrokePath(&path, 2, t.C.BrandBackground)
					})
				})
				sysNote(c, "A horizontal Line, a slanted Polyline and a closed Path, each drawn into a "+
					"box's Draw callback.")
			})
			return col
		},
	})

	registerDemo("radialgradientbrush", Demo{
		Status: Equivalent,
		Note: "There is no brush object: a radial gradient is ui.RadialGradient with Stops, Center and " +
			"Radius, set with element.RadialGradient for a fill or drawn with ui.Painter.FillRadialGradient.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				ui.Row(c.Context).Gap(12).Children(func() {
					brushed := sysPanel(c, 220, 120)
					brushed.RadialGradient(ui.RadialGradient{
						Stops: []ui.GradientStop{
							{Color: t.C.BrandBackground2, At: 0},
							{Color: t.C.BrandBackground, At: 1},
						},
						Center: ui.Point{X: 0.35, Y: 0.3},
						Radius: 90,
					})
					painted := sysPanel(c, 220, 120)
					painted.Draw(func(p *ui.Painter, r ui.Rect) {
						p.FillRadialGradient(r, ui.RadialGradient{
							Stops: []ui.GradientStop{
								{Color: t.C.WarningBackground, At: 0},
								{Color: t.C.WarningForeground, At: 1},
							},
							Center: ui.Point{X: 0.5, Y: 0.5},
						}, t.R.Medium)
					})
				})
				sysNote(c, "Left, the gradient as an element fill; right, the same stops painted by hand "+
					"with a centre and a radius.")
			})
			return col
		},
	})

	registerDemo("shape", Demo{
		Status: Equivalent,
		Note: "Ellipse and Rectangle are a box with a Radius; Polygon, Path and the rest of the shape " +
			"family are a ui.Path filled or stroked by ui.Painter in an element's Draw callback. There " +
			"is no Shape element.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				ui.Row(c.Context).Gap(20).AlignItems(ui.Center).Children(func() {
					ui.Box(c.Context).Width(120).Height(80).Radius(t.R.Medium).
						Background(t.C.BrandBackground2).Border(1, t.C.BrandStroke1)
					ellipse := sysPanel(c, 120, 80)
					ellipse.Draw(func(p *ui.Painter, r ui.Rect) {
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						rx, ry := r.W/2-1, r.H/2-1
						const k = 0.5523
						var path ui.Path
						path.MoveTo(cx+rx, cy)
						path.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
						path.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
						path.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
						path.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
						path.Close()
						p.FillPath(&path, t.C.BrandBackground)
					})
					polygon := sysPanel(c, 140, 90)
					polygon.Draw(func(p *ui.Painter, r ui.Rect) {
						var path ui.Path
						path.MoveTo(r.X+r.W/2, r.Y+10).
							LineTo(r.X+r.W-14, r.Y+r.H-10).
							LineTo(r.X+14, r.Y+r.H-10).
							Close()
						p.FillPath(&path, t.C.BrandForeground1)
					})
				})
				sysNote(c, "The rectangle is a box and its radius; the ellipse and the polygon are "+
					"ui.Paths filled by the painter.")
			})
			return col
		},
	})

	registerDemo("systembackdropelement", Demo{
		Status: Guidance,
		Note: "WinUI's SystemBackdropElement applies a backdrop material to one element of a page. This " +
			"port has no per-element material: an in-window panel is fui.Acrylic with a Tint, and a " +
			"window's own material is set on the window, with mygo.Window.SetVibrancy(mygo.VibrancyWindow) " +
			"or VibrancySidebar. There is no backdrop element to drop into a layout.",
	})

	registerDemo("systembackdrops", Demo{
		Status: Equivalent,
		Note: "Mica and Acrylic map to two facilities here: the window's material comes from " +
			"mygo.Window.SetVibrancy (VibrancyWindow for Mica, VibrancySidebar for Mica Alt, and " +
			"VibrancyUnderWindow and the rest), and an in-page panel comes from fui.Acrylic. The demo " +
			"draws the panels; a real Mica window is the window's vibrancy.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				sheet := ui.Box(c.Context).FillWidth().Height(160).Padding(16).Radius(t.R.Large).
					Background(t.C.Backdrop)
				sheet.Children(func() {
					ui.Row(c.Context).Gap(12).Children(func() {
						fui.Acrylic(c, func() {
							fui.Body1Strong(c, "Mica")
							sysNote(c, "The window's own material.")
						}, fui.AcrylicProps{}).Width(190)
						fui.Acrylic(c, func() {
							fui.Body1Strong(c, "Mica Alt")
							sysNote(c, "Tinted deeper, for tabbed windows.")
						}, fui.AcrylicProps{Tint: t.C.NeutralBackground2, TintOpacity: 0.5}).Width(190)
						fui.Acrylic(c, func() {
							fui.Body1Strong(c, "Acrylic")
							sysNote(c, "With the acrylic grain.")
						}, fui.AcrylicProps{Tint: t.C.BrandBackground, TintOpacity: 0.2, Noise: true}).Width(190)
					})
				})
				sysNote(c, "Change the material of the real window with w.Window().SetVibrancy(mygo.VibrancyWindow).")
			})
			return col
		},
	})

	registerDemo("themeshadow", Demo{
		Status: Equivalent,
		Note: "ThemeShadow is fui.Shadow(c, depth, body) or t.Shadow(e, depth): the Fluent elevation " +
			"depths 2, 4, 8, 16, 28 and 64, drawn with the theme's shadow color. Cards and popovers cast " +
			"their own; fui.Shadow lifts anything else.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				ui.Row(c.Context).Gap(20).AlignItems(ui.Start).Children(func() {
					for _, depth := range []float32{2, 8, 16} {
						ui.Column(c.Context).Gap(8).Width(170).Children(func() {
							fui.Shadow(c, depth, func() {
								fui.Frame(c, func() {
									fui.Body1Strong(c, fmt.Sprintf("Depth %v", depth))
									sysNote(c, "Elevation shadow")
								}, fui.FrameProps{Radius: t.R.Large}).FillWidth()
							})
							fui.Caption1(c, fmt.Sprintf("Fluent depth %v", depth)).
								TextColor(t.C.NeutralForeground3)
						})
					}
				})
				sysNote(c, "Deeper tokens blur further and darken; depth 28 and 64 use the heavy shadow.")
			})
			return col
		},
	})

	registerDemo("composition", Demo{
		Status: Guidance,
		Note: "There is no Composition or Visual layer to reach into. An element owns its own transform " +
			"and clip (Scale, Rotate, Translate, Opacity, Clip, ClipInset), its animation values " +
			"(Animate, AnimateTo, Loop, Spring, Keyframes), and a ui.Painter in Draw. Those replace the " +
			"Visual-based transforms, clips and child visuals the WinUI page demonstrates, without an " +
			"interop call.",
	})

	registerDemo("connectedanimation", Demo{
		Status: Equivalent,
		Note: "Connected animations map to ui.Transition's Match and Fly: the thumbnail and the detail " +
			"carry the same Match identity, and the element appearing flies from where the other was, at " +
			"its size and colors. WinUI's ConnectedAnimationService has no direct counterpart, but the " +
			"effect it exists for is here.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			open := ui.Local(col, "open", func() bool { return false })
			col.Children(func() {
				stage := ui.Box(c.Context).FillWidth().Height(210).Padding(14).Radius(t.R.Large).
					Background(t.C.NeutralBackground2)
				stage.Children(func() {
					if !*open {
						ui.Column(c.Context).Gap(10).Children(func() {
							thumb := ui.Box(c.Context).Width(120).Height(80).Padding(8).Radius(t.R.Medium).
								Background(t.C.BrandBackground)
							thumb.Transition(ui.ElementTransition{
								Duration: 300 * time.Millisecond,
								Match:    sysHero{},
								Fly:      true,
							})
							thumb.Children(func() {
								fui.Body1Strong(c, "Thumbnail").TextColor(t.C.BrandText)
							})
							ui.Row(c.Context).Children(func() {
								fui.Button(c, "Open detail", fui.ButtonProps{
									Appearance: fui.AppearancePrimary,
									OnClick:    func() { *open = true },
								})
							})
						})
						return
					}
					hero := ui.Column(c.Context).Gap(6).Padding(12).Radius(t.R.Large).Width(340)
					hero.Background(t.C.BrandBackground)
					hero.Transition(ui.ElementTransition{
						Duration: 300 * time.Millisecond,
						Match:    sysHero{},
						Fly:      true,
					})
					hero.Children(func() {
						fui.Body1Strong(c, "Photo detail").TextColor(t.C.BrandText)
						fui.Caption1(c, "The same picture, continued.").TextColor(t.C.BrandText)
						ui.Row(c.Context).Children(func() {
							fui.Button(c, "Back to the grid", fui.ButtonProps{
								Appearance: fui.AppearanceSubtle,
								OnClick:    func() { *open = false },
							})
						})
					})
				})
				sysNote(c, "Both views carry ui.ElementTransition{Match: sysHero{}, Fly: true}; the "+
					"element appearing flies from the other's place and size.")
			})
			return col
		},
	})

	registerDemo("easingfunction", Demo{
		Status: Equivalent,
		Note: "Easing is ui.Easing: ui.Linear, ui.EaseIn, ui.EaseOut, ui.EaseInOut and " +
			"ui.CubicBezier(x1, y1, x2, y2), passed to Animate, AnimateWith, Loop, Keyframes and " +
			"Transition. The standard easing is EaseOut, the default of Animate.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				for _, curve := range []struct {
					name string
					ease ui.Easing
				}{
					{"Linear", ui.Linear},
					{"EaseIn", ui.EaseIn},
					{"EaseOut", ui.EaseOut},
					{"EaseInOut", ui.EaseInOut},
				} {
					name, ease := curve.name, curve.ease
					sysExample(c, name, func() {
						track := ui.Box(c.Context).FillWidth().Height(14).Radius(t.R.Circular).
							Background(t.C.NeutralBackground3)
						pos := track.Loop("easing-"+name, 1600*time.Millisecond, ui.Bounce(ease))
						track.Draw(func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{
								X: r.X + 3 + (r.W-18)*pos,
								Y: r.Y + 3,
								W: 12,
								H: 8,
							}, t.C.BrandBackground, 4)
						})
					})
				}
				sysNote(c, "Each dot moves out and back with its curve, at one speed, a cubic in, a "+
					"cubic out, and a cubic in and out.")
			})
			return col
		},
	})

	registerDemo("implicittransition", Demo{
		Status: Equivalent,
		Note: "Implicit transitions are ui.Transition(ui.ElementTransition{...}): Colors and Width (or " +
			"Size, Position, Height) animate when the frame changes them, and ElementTransition.Enter " +
			"and Exit do the opacity, rotation and translation the WinUI page shows. Numeric values " +
			"also animate with AnimateTo and AnimateWith.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			on := ui.Local(col, "on", func() bool { return false })
			col.Children(func() {
				panel := ui.Column(c.Context).FillWidth().Height(56).Padding(0, 14).Justify(ui.Center)
				panel.Radius(t.R.Large).Border(2, t.C.NeutralStroke2).Background(t.C.NeutralBackground2)
				panel.Transition(ui.ElementTransition{
					Duration: 300 * time.Millisecond,
					Colors:   true,
					Shadows:  true,
				})
				if *on {
					panel.Border(2, t.C.BrandStroke1).Background(t.C.BrandBackground2)
				}
				panel.Children(func() {
					fui.Body1(c, "The panel's colours animate between the two states.")
				})
				bar := ui.Box(c.Context).Height(10).Radius(5).Background(t.C.BrandBackground)
				bar.Transition(ui.ElementTransition{
					Duration: 450 * time.Millisecond,
					Width:    true,
				})
				if *on {
					bar.Width(560)
				} else {
					bar.Width(160)
				}
				ui.Row(c.Context).Children(func() {
					fui.ToggleButton(c, on, "Change the state")
				})
				sysNote(c, "ElementTransition reads the next frame's colours and widths and animates to "+
					"them; nothing schedules the animation by hand.")
			})
			return col
		},
	})

	registerDemo("pagetransition", Demo{
		Status: Equivalent,
		Note: "Page transitions are the toolkit router's: fui.NewRouter and router.View slide or fade " +
			"the page arriving, as NavigationThemeTransition does. A router keeps the pages before it " +
			"for Back.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			router := ui.Local(col, "router", func() fui.Router {
				return *fui.NewRouter(
					fui.Route{Path: "/list", View: func(c *fui.Context) {
						fui.Body1Strong(c, "List page")
						sysNote(c, "The page the router starts on.")
					}},
					fui.Route{Path: "/detail", View: func(c *fui.Context) {
						fui.Body1Strong(c, "The detail page")
						sysNote(c, "The router slid this page in.")
					}},
				)
			})
			col.Children(func() {
				fui.Frame(c, func() {
					router.View(c)
				}, fui.FrameProps{Radius: t.R.Large}).FillWidth().Height(150)
				ui.Row(c.Context).Gap(8).Children(func() {
					fui.Button(c, "Show details", fui.ButtonProps{
						Appearance: fui.AppearancePrimary,
						OnClick:    func() { router.Navigate("/detail") },
					})
					fui.Button(c, "Back", fui.ButtonProps{
						Appearance: fui.AppearanceSubtle,
						OnClick:    func() { router.Back() },
					})
				})
				sysNote(c, "The router pushes /detail, animates the page in, and Back returns to the list.")
			})
			return col
		},
	})

	registerDemo("parallaxview", Demo{
		Status: Guidance,
		Note: "There is no ParallaxView. A scroll container reports its offset through a ui.ScrollState " +
			"(TrackScroll), and the offset can be folded into a transform or a Draw offset for the " +
			"content that should move slower or faster: p.Fill with a Y of state.Y times a factor. " +
			"Nothing ships the effect as a control, so build it against the scroll state the page " +
			"already has.",
	})

	registerDemo("themetransition", Demo{
		Status: Equivalent,
		Note: "The packaged theme transitions are one API here: ui.ElementTransition with Enter and " +
			"Exit motions (EntranceThemeTransition, AddDeleteThemeTransition, PopupThemeTransition) and " +
			"Animation.Delay to stagger a list (RepositionThemeTransition's feel). ContentThemeTransition " +
			"is a Transition on the content's own element.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			show := ui.Local(col, "show", func() bool { return false })
			col.Children(func() {
				ui.Row(c.Context).Children(func() {
					fui.ToggleButton(c, show, "Toggle the extra rows")
				})
				list := ui.Column(c.Context).Gap(6)
				list.Children(func() {
					for i := range 2 {
						row := ui.Column(c.Context).Gap(2).Padding(8, 12).Radius(t.R.Medium).
							Background(t.C.NeutralBackground2)
						row.Children(func() {
							fui.Body1(c, fmt.Sprintf("Always visible row %d", i+1))
						})
					}
					if !*show {
						return
					}
					for i := range 3 {
						delay := time.Duration(i) * 70 * time.Millisecond
						row := ui.Column(c.Context).Gap(2).Padding(8, 12).Radius(t.R.Medium).
							Background(t.C.NeutralBackground2)
						row.Transition(ui.ElementTransition{
							Duration: 250 * time.Millisecond,
							Animation: &ui.Animation{
								Duration: 250 * time.Millisecond,
								Ease:     ui.EaseOut,
								Delay:    delay,
							},
							Enter:  &ui.Motion{Y: 8, Opacity: 0},
							Exit:   &ui.Motion{Y: -8, Opacity: 0},
							Colors: true,
						})
						row.Children(func() {
							fui.Body1(c, fmt.Sprintf("Row %d", i+3))
							sysNote(c, "Entered with a delay of "+delay.String()+".")
						})
					}
				})
				sysNote(c, "The extra rows come in one after another and leave with an Exit; one "+
					"transition API covers the packaged WinUI transitions.")
			})
			return col
		},
	})

	registerDemo("xamlcompinterop", Demo{
		Status: Guidance,
		Note: "There is no XAML and no Composition, so no expression animation or interop layer. An " +
			"animation value is a Go number from Animate, AnimateWith, Spring, Loop or Keyframes, and the " +
			"view uses it directly for transforms, sizes, colors and Draw calls. Elements that should " +
			"share one expression read one value from ui.Local or from the app's state; there are no " +
			"expressions referencing another element's size or offset.",
	})

	registerDemo("accessibilitycolorcontrast", Demo{
		Status: Guidance,
		Note: "Contrast is a property of the theme here: Fluent's Colors tokens pair each foreground " +
			"with a background that meets WCAG AA, BrandText is for text on brand fills, and the components " +
			"read only tokens. Keep custom colors to tokens (or check a pair with the WCAG contrast " +
			"formula); there is no contrast-checking API in this port.",
	})

	registerDemo("accessibilitykeyboard", Demo{
		Status: Guidance,
		Note: "Keyboard behavior comes from the toolkit's bases, not from markup: Tab order follows the " +
			"tree, the list, grid, slider and radio bases take arrows, and Enter or Space activates the " +
			"focused button. Global chords are mygo.NewHotkey; access keys have no counterpart. Do not " +
			"draw a focus ring by hand, and keep controls reachable only through the bases.",
	})

	registerDemo("accessibilityscreenreader", Demo{
		Status: Guidance,
		Note: "AutomationProperties map to element methods: Label names a control, Description adds its " +
			"help text, Role sets the kind of control, and AccessSelected and AccessDisabled carry " +
			"state. The control bases already announce state and position in a set; decorative ui.Icon " +
			"glyphs are hidden. There is no separate automation peer to write.",
	})

	registerDemo("color", Demo{
		Status: Guidance,
		Note: "Color is the theme's Colors tokens, resolved by fui.Light() and fui.Dark(); components " +
			"read only tokens, so a theme swap re-colors the window. There is no color resource " +
			"dictionary: an app that adds a palette keeps it in its own theme or passes ui.Color values " +
			"in props.",
	})

	registerDemo("geometry", Demo{
		Status: Guidance,
		Note: "Geometry is the theme's radii (R.Small 2, R.Medium 4, R.Large 6, R.XLarge 8 and " +
			"R.Circular) for corners, borders and surfaces, and ui.Painter for anything freeform: lines, " +
			"polylines, paths and gradients. There are no shape resources; the radii table in " +
			"docs/PATTERNS.md is the set of values to design against.",
	})

	registerDemo("iconography", Demo{
		Status: Guidance,
		Note: "Icons are *ui.SVG values in fui/icons.go, drawn with ui.Icon at the surrounding text's " +
			"color and 16 DIPs unless sized. A new glyph is strokeIcon with its path on the same 20-unit " +
			"grid. Icons are decorative unless the control names them; a bitmap is fui.Image.",
	})

	registerDemo("spacing", Demo{
		Status: Guidance,
		Note: "Spacing is applied rather than tokenized: Padding and Gap on elements, with the Fluent " +
			"steps of 4, 8, 12, 16 and 20 DIPs (docs/PATTERNS.md gives the control metrics). The theme " +
			"does not carry spacing tokens, so a layout states its own room.",
	})

	registerDemo("typography", Demo{
		Status: Guidance,
		Note: "The type ramp is Theme.T, from Display to Caption2, each a TextStyle applied with " +
			"style.Apply(e); fui.Title2, fui.Body1 and the rest are the named steps. There are no font " +
			"tokens beyond the ramp: a size that is not in it is set with FontSize on the element.",
	})

	registerDemo("binding", Demo{
		Status: Guidance,
		Note: "There is no binding engine and no markup to bind. A control takes a pointer to the state " +
			"it edits (*string, *bool, *float64, *[]string, *time.Time) and writes it; the view reads " +
			"that state on the next frame. View-local state that no other view needs is " +
			"ui.Local(container, key, init). A converter is a Go expression where the value is read.",
	})

	registerDemo("customusercontrols", Demo{
		Status: Guidance,
		Note: "A custom control is a Go function that takes *fui.Context and returns ui.Element, kept in " +
			"its own file, as every component in this library is (docs/PATTERNS.md). Build it on the " +
			"toolkit bases so focus, keyboard handling and accessibility keep working, and take a props " +
			"struct whose zero value is right.",
	})

	registerDemo("customxamlconditionals", Demo{
		Status: Guidance,
		Note: "Conditions are Go: an if or a switch at build time on the app's state, the platform or " +
			"an argument decides whether an element is built. There is no IXamlCondition and no markup " +
			"pass in which to evaluate one.",
	})

	registerDemo("scratchpad", Demo{
		Status: Guidance,
		Note: "There is no XAML reader or runtime markup parser: a view is Go code, and the only markup " +
			"this port reads is SVG, through ui.MustParseSVG. The scratch pad's job, trying a fragment " +
			"without a page around it, becomes a small Go view in a test through ui.NewTester.",
	})

	registerDemo("templates", Demo{
		Status: Guidance,
		Note: "There is no ControlTemplate or DataTemplate. Reuse is a Go function: a control function " +
			"for a look, a builder closure for an item's body where a template would be (as a list row or " +
			"the card funcs of fui.StaggeredLayout take), and props for what a template would bind.",
	})

	registerDemo("xamlresources", Demo{
		Status: Guidance,
		Note: "StaticResource and ThemeResource map to the theme: Theme.C for colors, Theme.R for radii, " +
			"Theme.T for type, plus Go package values and constants. There is no resource dictionary and " +
			"no lookup by key; a theme swap changes every token at once, which is ThemeResource's job.",
	})

	registerDemo("xamlstyles", Demo{
		Status: Guidance,
		Note: "A style is a helper function that builds a control from the theme, and an explicit style " +
			"is its props struct; the zero value of every props struct is the plain control " +
			"(docs/PATTERNS.md). There is no implicit style table, so a look shared by many controls is a " +
			"function they all call.",
	})

	registerDemo("appnotification", Demo{
		Status: Equivalent,
		Note: "System notifications are mygo.NewNotification(mygo.NotificationOptions{Title, Body, Image, " +
			"Group, Silent}).Show(), which posts to the platform's notification center and reports clicks " +
			"through mygo.App.OnNotificationClick. In-app equivalents are fui.Toast and fui.ToastStack, " +
			"and fui.InfoBar. There is no AppNotification XML payload to build: the options are a Go " +
			"struct.",
	})

	registerDemo("badgenotificationmanager", Demo{
		Status: Equivalent,
		Note: "Badge counts map to mygo.App.SetBadgeCount(n), which shows the number on the app icon (a " +
			"taskbar overlay on Windows, the Dock on macOS, the launcher entry on Linux) and clears it at " +
			"zero; mygo.App.Dock.SetBadge takes the badge text itself. A glyph badge has no counterpart, " +
			"and the badge belongs to the app icon rather than to a window, so it cannot be shown inside " +
			"a page.",
	})

	registerDemo("jumplist", Demo{
		Status: Equivalent,
		Note: "The jump list is mygo.App.JumpList.SetTasks([]mygo.JumpListTask{...}) for the Tasks " +
			"category, and mygo.App.AddRecentDocument for the recent files; both are Windows-only and " +
			"no-ops elsewhere, which is why this page has nothing to draw. A task that starts the app is " +
			"best a URL of the app's own scheme.",
	})

	registerDemo("clipboard", Demo{
		Status: Equivalent,
		Note: "The clipboard is mygo.Clipboard: WriteText and ReadText for text, Write(transfer.Data) " +
			"and Read for images and HTML, WriteFiles and ReadFiles for files, and " +
			"mygo.ClipboardOptions{Concealed: true} for a password. The demo below writes and reads the " +
			"real clipboard.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			text := ui.Local(col, "text", func() string { return "Hello from Go" })
			status := ui.Local(col, "status", func() string { return "Nothing copied yet." })
			col.Children(func() {
				ui.Row(c.Context).Gap(8).AlignItems(ui.End).Children(func() {
					fui.Field(c, "Text", func() ui.Element {
						return fui.Input(c, text, fui.InputProps{Placeholder: "Text to copy"})
					}).Width(320)
					fui.Button(c, "Copy", fui.ButtonProps{
						Appearance: fui.AppearancePrimary,
						Icon:       fui.Copy,
						OnClick: func() {
							mygo.Clipboard.WriteText(*text)
							*status = "Copied the text to the system clipboard."
						},
					})
					fui.Button(c, "Paste", fui.ButtonProps{
						Icon: fui.Paste,
						OnClick: func() {
							if s := mygo.Clipboard.ReadText(); s != "" {
								*text = s
								*status = "Pasted the clipboard's text."
							} else {
								*status = "The clipboard holds no text."
							}
						},
					})
				})
				fui.Caption1(c, *status).TextColor(t.C.NeutralForeground2)
				sysNote(c, "Images and HTML go through transfer.Data, files through ReadFiles and "+
					"WriteFiles, and Concealed keeps a password out of clipboard histories.")
			})
			return col
		},
	})

	registerDemo("contentisland", Demo{
		Status: Unavailable,
		Note: "There is no ContentIsland or ContentSite here: a page is one Go UI tree. ui.NativeView " +
			"and ui.WebView place a platform view (a web page, a media player) in the layout, but nothing " +
			"composites another framework's content with the Fluent tree's input and focus, which is " +
			"what an island exists for.",
	})

	registerDemo("storagepickers", Demo{
		Status: Equivalent,
		Note: "Pick and save dialogs are fui.WindowResultLauncher(open, kind, onResult): fui.FileOpen, " +
			"FileOpenMany, FileSave and FileFolder open the system picker once while *open is true and " +
			"report the chosen paths through a callback. The picker is native and modal to the window; " +
			"the demo opens one on a click.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			opens := ui.Local(col, "opens", func() sysPickerOpens { return sysPickerOpens{} })
			result := ui.Local(col, "result", func() string { return "No picker opened yet." })
			col.Children(func() {
				ui.Row(c.Context).Gap(8).Children(func() {
					fui.Button(c, "Open a file", fui.ButtonProps{
						Appearance: fui.AppearancePrimary,
						Icon:       fui.Open,
						OnClick:    func() { opens.open = true },
					})
					fui.Button(c, "Open files", fui.ButtonProps{
						OnClick: func() { opens.many = true },
					})
					fui.Button(c, "Save a file", fui.ButtonProps{
						Icon:    fui.Save,
						OnClick: func() { opens.save = true },
					})
					fui.Button(c, "Pick a folder", fui.ButtonProps{
						Icon:    fui.Folder,
						OnClick: func() { opens.folder = true },
					})
				})
				fui.Caption1(c, *result).TextColor(t.C.NeutralForeground2)
				fui.WindowResultLauncher(c, &opens.open, fui.FileOpen, func(r fui.FileResult) {
					*result = sysPicked("file", r)
				}, fui.FileResultLauncherProps{Title: "Open a file"})
				fui.WindowResultLauncher(c, &opens.many, fui.FileOpenMany, func(r fui.FileResult) {
					*result = sysPicked("files", r)
				}, fui.FileResultLauncherProps{Title: "Open files"})
				fui.WindowResultLauncher(c, &opens.save, fui.FileSave, func(r fui.FileResult) {
					*result = sysPicked("file", r)
				}, fui.FileResultLauncherProps{Title: "Save a file"})
				fui.WindowResultLauncher(c, &opens.folder, fui.FileFolder, func(r fui.FileResult) {
					*result = sysPicked("folder", r)
				}, fui.FileResultLauncherProps{Title: "Pick a folder"})
				sysNote(c, "Each launcher renders nothing until its open flag is set; the picker's "+
					"result arrives as a callback, not a promise.")
			})
			return col
		},
	})

	registerDemo("appwindow", Demo{
		Status: Equivalent,
		Note: "fui.NewWindow(WindowProps{...}, view) is the AppWindow: WindowProps carries the title, " +
			"size and minimum size, centering, the dark theme and stay-on-top, and the window has Show, " +
			"Minimize, Maximize, ToggleMaximize, SetTitle and Close. The presenters (Overlapped, " +
			"FullScreen, CompactOverlay) have no counterpart; the window offers minimize, maximize and " +
			"close only.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				sysWindowMock(c, "Notes — AppWindow", false, func() {
					fui.Body1(c, "The window's content is a Go view.")
					ui.Row(c.Context).Gap(6).AlignItems(ui.Center).Children(func() {
						fui.Caption1(c, "Presenter").TextColor(t.C.NeutralForeground3)
						for _, name := range []string{"Overlapped", "FullScreen", "CompactOverlay"} {
							fui.Badge(c, name, fui.BadgeProps{Appearance: fui.BadgeTint})
						}
					})
					ui.Row(c.Context).Gap(6).AlignItems(ui.Center).Children(func() {
						fui.Caption1(c, "Client size").TextColor(t.C.NeutralForeground3)
						fui.Badge(c, "1240 × 840", fui.BadgeProps{})
						fui.Badge(c, "min 980 × 640", fui.BadgeProps{})
					})
				})
				sysNote(c, "This is a drawing of a window; no window is opened by the demo. A real one "+
					"comes from fui.NewWindow, whose title bar is fui.AppBar.")
			})
			return col
		},
	})

	registerDemo("appwindowtitlebar", Demo{
		Status: Equivalent,
		Note: "The title bar is fui.AppBar(c, w, AppBarProps{Title, Icon, ShowDark, ShowStayOnTop, " +
			"ShowMinimize, ShowMaximize, ShowClose}); WindowProps' HideMinimize, HideMaximize and " +
			"HideClose leave a button off. The bar's colors are the theme's, so the dark toggle " +
			"re-colors it with the window.",
		Build: func(c *fui.Context, a *App) ui.Element {
			col := sysColumn(c)
			col.Children(func() {
				sysWindowMock(c, "Untitled — Notes", false, func() {
					fui.Body1(c, "The default title bar, in the theme's neutral colors.")
				})
				sysWindowMock(c, "Untitled — Notes", true, func() {
					fui.Body1(c, "A title bar colored with the brand tokens, as an extended-content "+
						"window draws it.")
				})
				sysNote(c, "Window buttons are drawn here as a mock; a real bar wires them to the window's "+
					"Minimize, Maximize and Close.")
			})
			return col
		},
	})

	registerDemo("titlebar", Demo{
		Status: Equivalent,
		Note: "TitleBar is fui.AppBar: a 48 DIP DragWindow row with the icon and title at the left and " +
			"the window buttons at the right, kept clear of the system's own controls. A window built " +
			"with fui.NewWindow shows it from WindowProps; a page can draw the bar alone, as this mock " +
			"does, and get no window buttons.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				frame := ui.Column(c.Context).Radius(t.R.XLarge).Clip().
					Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke1)
				frame.Children(func() {
					fui.AppBar(c, nil, fui.AppBarProps{Title: "Notes", Icon: fui.Document})
					ui.Column(c.Context).Padding(14).Gap(8).Children(func() {
						fui.Caption1(c, "This row is fui.AppBar: the 48 DIP drag region with the icon and "+
							"the title.").TextColor(t.C.NeutralForeground3)
						fui.Caption1(c, "Window buttons appear when the bar is given a *fui.Window.").
							TextColor(t.C.NeutralForeground3)
					})
				})
				sysNote(c, "Drag regions outside the bar are not exposed; the window's frame handles them.")
			})
			return col
		},
	})

	registerDemo("windowing", Demo{
		Status: Equivalent,
		Note: "A top-level window is fui.NewWindow(fui.WindowProps{...}, view), and fui.NewWindowDialog " +
			"opens a modal one. WindowProps carries the title, width and height, minimum size, " +
			"auto-centering, dark theme, stay-on-top and which buttons the bar shows. There is no XAML " +
			"Window class to derive from.",
		Build: func(c *fui.Context, a *App) ui.Element {
			t := c.Theme
			col := sysColumn(c)
			col.Children(func() {
				sysWindowMock(c, "WinUI 3 Gallery in Go", false, func() {
					fui.Body1(c, "A top-level window with a view as its content.")
					for _, row := range []struct{ name, value string }{
						{"Title", "WinUI 3 Gallery in Go"},
						{"Size", "1240 × 840"},
						{"Minimum size", "980 × 640"},
						{"AutoCenter", "true"},
					} {
						ui.Row(c.Context).Gap(10).Children(func() {
							fui.Caption1(c, row.name).TextColor(t.C.NeutralForeground3).Width(110)
							fui.Body1(c, row.value)
						})
					}
				})
				sysNote(c, "The frame above is drawn, not a window: fui.NewWindow creates the real one "+
					"and runs the view inside it.")
			})
			return col
		},
	})
}

// sysHero is the Match identity the connected-animation demo shares
// between its thumbnail and its detail.
type sysHero struct{}

// sysPickerOpens holds which picker of the storage-pickers demo is waiting
// to open.
type sysPickerOpens struct {
	open, many, save, folder bool
}

// sysColumn is the container every demo here starts from: a column of
// examples, narrower than the page card so the examples keep a readable
// measure.
func sysColumn(c *fui.Context) ui.Element {
	return ui.Column(c.Context).Gap(12).Width(640)
}

// sysExample adds a labelled example to the parent being built.
func sysExample(c *fui.Context, caption string, body func()) {
	col := ui.Column(c.Context).Gap(6)
	col.Children(func() {
		fui.Caption1(c, caption).TextColor(c.Theme.C.NeutralForeground3)
		body()
	})
}

// sysPanel is the muted box a drawing example paints into.
func sysPanel(c *fui.Context, w, h float32) ui.Element {
	return ui.Box(c.Context).Width(w).Height(h).Radius(c.Theme.R.Medium).
		Background(c.Theme.C.NeutralBackground2)
}

// sysNote shows a trailing caption on the demo.
func sysNote(c *fui.Context, s string) {
	fui.Caption1(c, s).TextColor(c.Theme.C.NeutralForeground3)
}

// sysPicked describes what a storage picker reported.
func sysPicked(what string, r fui.FileResult) string {
	switch {
	case r.Err != nil:
		return "The picker failed: " + r.Err.Error()
	case len(r.Paths) == 0:
		return "The picker was canceled."
	case len(r.Paths) == 1:
		return "Chose " + r.Paths[0]
	}
	return fmt.Sprintf("Chose %d %s.", len(r.Paths), what)
}

// sysWindowMock draws a window frame with its title bar and mock window
// buttons. It opens nothing: the demos that need a window only show one.
func sysWindowMock(c *fui.Context, title string, brand bool, body func()) ui.Element {
	t := c.Theme
	outer := ui.Column(c.Context).Radius(t.R.XLarge)
	outer = t.Shadow(outer, 16)
	outer.Children(func() {
		frame := ui.Column(c.Context).Radius(t.R.XLarge).Clip().
			Background(t.C.NeutralBackground1).Border(1, t.C.NeutralStroke1)
		frame.Children(func() {
			bar := ui.Row(c.Context).Height(44).FillWidth().Padding(0, 12).Gap(8).AlignItems(ui.Center)
			if brand {
				bar.Background(t.C.BrandBackground)
			} else {
				bar.Background(t.C.NeutralBackground2)
			}
			bar.Children(func() {
				icon := ui.Icon(c.Context, fui.Grid).FontSize(16)
				label := fui.Body1Strong(c, title).Grow(1)
				if brand {
					icon.TextColor(t.C.BrandText)
					label.TextColor(t.C.BrandText)
				} else {
					icon.TextColor(t.C.BrandBackground)
					label.TextColor(t.C.NeutralForeground1)
				}
				for _, glyph := range []*ui.SVG{fui.Subtract, fui.Maximize, fui.Dismiss} {
					button := ui.Box(c.Context).Size(30, 24).Radius(t.R.Medium).Center()
					button.Children(func() {
						g := ui.Icon(c.Context, glyph).FontSize(12)
						if brand {
							g.TextColor(t.C.BrandText)
						} else {
							g.TextColor(t.C.NeutralForeground2)
						}
					})
				}
			})
			if body != nil {
				content := ui.Column(c.Context).FillWidth().Padding(14).Gap(10)
				content.Children(body)
			}
		})
	})
	return outer
}

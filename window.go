package fui

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Window is a mygo window wearing the Fluent shell: an app bar with the
// theme toggle and the window buttons, the content the app builds, and the
// stack of transient info bars over it.
//
// Make one with NewWindow; its view runs on every frame of the mygo
// window, so the handle NewWindow returns may be kept and used from the
// content the app builds.
type Window struct {
	props   WindowProps
	build   func(*Context)
	win     *mygo.Window
	theme   *Theme
	dark    bool
	dirty   bool
	stayTop bool
	info    InfoBarStackState
}

// NewWindow creates the window p describes and shows it. build draws the
// content under the app bar, in the window's theme, on every frame; it may
// be nil for a window of chrome alone.
func NewWindow(p WindowProps, build func(*Context)) *Window {
	return newWindow(p, build, nil, false)
}

// newWindow creates a window, a child of parent and modal to it when modal
// is set, which WindowDialog uses.
func newWindow(p WindowProps, build func(*Context), parent *mygo.Window, modal bool) *Window {
	w := &Window{props: p, build: build, dark: p.Dark, stayTop: p.StayOnTop, dirty: true}
	width, height := int(p.Width), int(p.Height)
	if width <= 0 {
		width = 960
	}
	if height <= 0 {
		height = 640
	}
	opts := mygo.WindowOptions{
		Title:             p.Title,
		Width:             width,
		Height:            height,
		MinWidth:          int(p.MinWidth),
		MinHeight:         int(p.MinHeight),
		Frameless:         true,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		AlwaysOnTop:       p.StayOnTop,
		Parent:            parent,
		Modal:             modal && parent != nil,
		BackgroundColor:   cssColor(w.background()),
		Content:           ui.View(func(c *ui.Context) { w.view(c) }),
	}
	w.win = mygo.NewWindow(opts)
	if w.win != nil && p.AutoCenter {
		w.win.Center()
	}
	return w
}

// Show shows the window, or brings it to the front.
func (w *Window) Show() {
	if w != nil && w.win != nil {
		w.win.Show()
	}
}

// Close closes the window.
func (w *Window) Close() {
	if w != nil && w.win != nil {
		w.win.Close()
	}
}

// Minimize minimizes the window.
func (w *Window) Minimize() {
	if w != nil && w.win != nil {
		w.win.Minimize()
	}
}

// Maximize maximizes the window.
func (w *Window) Maximize() {
	if w != nil && w.win != nil {
		w.win.Maximize()
	}
}

// ToggleMaximize maximizes the window, or restores it when it is already
// maximized.
func (w *Window) ToggleMaximize() {
	if w != nil && w.win != nil {
		w.win.ToggleMaximize()
	}
}

// SetStayOnTop keeps the window above the others, or stops doing so.
func (w *Window) SetStayOnTop(v bool) {
	if w == nil {
		return
	}
	w.stayTop = v
	if w.win != nil {
		w.win.SetAlwaysOnTop(v)
	}
}

// SetTitle sets the title the app bar shows, and the window's own title.
func (w *Window) SetTitle(title string) {
	if w == nil {
		return
	}
	w.props.Title = title
	if w.win != nil {
		w.win.SetTitle(title)
	}
}

// SetDark switches the shell and its content to the dark theme, or back to
// the light one.
func (w *Window) SetDark(dark bool) {
	if w == nil || w.dark == dark {
		return
	}
	w.dark, w.dirty = dark, true
	if w.win != nil {
		w.win.SetBackgroundColor(cssColor(w.background()))
	}
}

// Window returns the mygo window behind the shell, nil before it exists.
func (w *Window) Window() *mygo.Window {
	if w == nil {
		return nil
	}
	return w.win
}

// InfoBar returns the stack of transient info bars shown over the content,
// which an app shows and dismisses from its own code.
func (w *Window) InfoBar() *InfoBarStackState {
	if w == nil {
		return nil
	}
	return &w.info
}

// view draws the shell: the app bar, the content and the info bars. It is
// safe on a window whose mygo handle does not exist yet, which is the case
// for the zero Window a test may render.
func (w *Window) view(c *ui.Context) {
	w.refresh()
	fc := New(c, w.theme)
	root := ui.Column(fc.Context).Fill().AlignItems(ui.Stretch).
		Background(w.background())
	root.Children(func() {
		AppBar(fc, w, AppBarProps{
			Title:         w.props.Title,
			Icon:          w.props.Icon,
			ShowDark:      !w.props.HideDark,
			ShowMinimize:  !w.props.HideMinimize,
			ShowMaximize:  !w.props.HideMaximize,
			ShowClose:     !w.props.HideClose,
			ShowStayOnTop: w.props.ShowStayOnTop,
			OnDark:        func() { w.SetDark(!w.dark) },
		})
		body := ui.Column(fc.Context).Grow(1).Shrink(1).FillWidth().AlignItems(ui.Stretch)
		if pad := w.props.ContentPadding; pad > 0 {
			body.Padding(pad)
		}
		body.Children(func() {
			content := Loader(fc, w.props.Loading, func() {
				if w.build != nil {
					w.build(fc)
				}
			})
			content.Grow(1).Shrink(1).FillWidth()
		})
	})
	InfoBarStack(fc, &w.info)
}

// refresh rebuilds the theme after SetDark, or on the first frame.
func (w *Window) refresh() {
	if w.theme != nil && !w.dirty {
		return
	}
	if w.dark {
		w.theme = Dark()
	} else {
		w.theme = Light()
	}
	w.dirty = false
}

// background returns the window's background: the one the props ask for,
// else the theme's surface.
func (w *Window) background() ui.Color {
	if w.props.Background != ui.Transparent {
		return w.props.Background
	}
	return w.themeOrDefault().C.NeutralBackground1
}

// themeOrDefault returns the current theme, making the light one before
// the first frame drew it.
func (w *Window) themeOrDefault() *Theme {
	if w.theme == nil {
		w.refresh()
	}
	return w.theme
}

// WindowDialogProps set the size and the modality of a WindowDialog. The
// zero value keeps the size WindowProps asks for and does not block the
// parent window.
type WindowDialogProps struct {
	// Width and Height override the size of the window, in DIPs.
	Width, Height float32
	// Modal blocks the parent window until the dialog closes.
	Modal bool
}

// WindowDialog is a child window of the app's main window, with its own
// Fluent app bar: a title, a close button and the content it builds.
//
// The toolkit makes a frameless child window modal to its parent, so Modal
// needs no fallback; a dialog whose parent has no window yet is a child
// window that does not block it.
type WindowDialog struct {
	win *Window
}

// NewWindowDialog creates the dialog and shows it: a child of parent, over
// it and closing with it, blocked to the user while it is modal. p carries
// the title and the size, and build draws the content under the app bar.
// Its minimize and maximize buttons are left out.
func NewWindowDialog(parent *Window, p WindowProps, build func(*Context), opts ...WindowDialogProps) *WindowDialog {
	o := WindowDialogProps{}
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Width > 0 {
		p.Width = o.Width
	}
	if o.Height > 0 {
		p.Height = o.Height
	}
	p.HideMinimize, p.HideMaximize = true, true
	var pw *mygo.Window
	if parent != nil {
		pw = parent.Window()
	}
	return &WindowDialog{win: newWindow(p, build, pw, o.Modal)}
}

// Show shows the dialog, or brings it to the front.
func (d *WindowDialog) Show() {
	if d != nil {
		d.win.Show()
	}
}

// Close closes the dialog.
func (d *WindowDialog) Close() {
	if d != nil {
		d.win.Close()
	}
}

// Window returns the mygo window behind the dialog.
func (d *WindowDialog) Window() *mygo.Window {
	if d == nil || d.win == nil {
		return nil
	}
	return d.win.Window()
}

// view draws the dialog's shell, and is safe on a dialog whose window does
// not exist yet.
func (d *WindowDialog) view(c *ui.Context) {
	if d == nil || d.win == nil {
		return
	}
	d.win.view(c)
}

// cssColor writes a color the way mygo's window options take it, and ""
// for no color.
func cssColor(c ui.Color) string {
	if c.A == 0 {
		return ""
	}
	if c.A == 0xff {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

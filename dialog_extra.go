package fui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// ContentDialogProps change how a content dialog looks or acts. Its zero
// value shows a title and a message with no buttons: an empty label hides
// its button.
type ContentDialogProps struct {
	// Title is the dialog's heading.
	Title string
	// Message is the body text under the title.
	Message string
	// NeutralText is the label of the leftmost, text-styled button.
	NeutralText string
	// NegativeText is the label of the secondary button.
	NegativeText string
	// PositiveText is the label of the primary button.
	PositiveText string
	// OnNeutral runs after the neutral button closes the dialog.
	OnNeutral func()
	// OnNegative runs after the negative button closes the dialog.
	OnNegative func()
	// OnPositive runs after the positive button closes the dialog.
	OnPositive func()
	// Delay holds the chosen callback back by this many milliseconds, after
	// the dialog closes, so a closing transition can finish; zero runs it at
	// once.
	Delay float32
}

// ContentDialog creates a Fluent content dialog over the window while *open
// is true: a 400 DIP panel with a title, a message and a right-aligned row
// of neutral, negative and positive buttons, each shown while its label is
// set. A button sets *open to false and runs its callback; Escape closes
// the dialog. It returns the panel, or the zero element while closed.
func ContentDialog(c *Context, open *bool, p ContentDialogProps) ui.Element {
	t := c.Theme
	panel := ui.DialogBase(c.Context, open, func(backdrop, panel ui.Element) {
		backdrop.Background(t.C.Backdrop)
		panel.Width(400).Padding(24).Gap(12).Radius(t.R.XLarge).
			Background(t.C.NeutralBackground1).Label(p.Title)
		t.Shadow(panel, 64)
		panel.Children(func() {
			if p.Title != "" {
				styledText(c, t.T.Title1, p.Title, t.C.NeutralForeground1)
			}
			if p.Message != "" {
				styledText(c, t.T.Body1, p.Message, t.C.NeutralForeground2)
			}
			actions := ui.Row(c.Context).Gap(8).FillWidth().Justify(ui.End)
			actions.Children(func() {
				if p.NeutralText != "" {
					Button(c, p.NeutralText, ButtonProps{
						Appearance: AppearanceTransparent,
						OnClick:    func() { contentDialogClosed(open, p.Delay, p.OnNeutral) },
					})
				}
				if p.NegativeText != "" {
					Button(c, p.NegativeText, ButtonProps{
						OnClick: func() { contentDialogClosed(open, p.Delay, p.OnNegative) },
					})
				}
				if p.PositiveText != "" {
					Button(c, p.PositiveText, ButtonProps{
						Appearance: AppearancePrimary,
						OnClick:    func() { contentDialogClosed(open, p.Delay, p.OnPositive) },
					})
				}
			})
		})
	})
	return panel
}

// contentDialogClosed closes the dialog and runs the button's callback,
// after delay milliseconds when it is positive.
func contentDialogClosed(open *bool, delay float32, onAction func()) {
	*open = false
	if onAction == nil {
		return
	}
	if delay > 0 {
		time.AfterFunc(time.Duration(delay)*time.Millisecond, func() {
			mygo.RunOnMain(onAction)
		})
		return
	}
	onAction()
}

// FileDialogKind is the kind of native picker a WindowResultLauncher opens.
type FileDialogKind int

const (
	// FileOpen picks one file.
	FileOpen FileDialogKind = iota
	// FileOpenMany picks several files.
	FileOpenMany
	// FileSave picks where to save a file.
	FileSave
	// FileFolder picks a folder.
	FileFolder
)

// FileResult is what a WindowResultLauncher reports: the chosen paths, or
// the error that kept the picker from opening. Paths is empty when the user
// canceled.
type FileResult struct {
	// Paths are the paths the user chose, empty when they canceled.
	Paths []string
	// Err is what kept the picker from opening.
	Err error
}

// FileResultLauncherProps describe the native picker a WindowResultLauncher
// opens. The zero value has no title or default path and takes every file.
type FileResultLauncherProps struct {
	// Title is the picker's title.
	Title string
	// Filters are file name extensions, with or without the dot, or "*" for
	// every file. The picker shows them as one filter named "Files".
	Filters []string
	// DefaultPath is the file or folder the picker starts at.
	DefaultPath string
}

// WindowResultLauncher opens the system's file picker once while *open is
// true, sets *open to false, and reports the chosen paths or the error
// through onResult. The picker is native and modal to the app's focused
// window; this is the Go shape of the reference's result launcher, whose
// promise is a callback here. It renders nothing: a dialog over the whole
// window is Dialog.
func WindowResultLauncher(c *Context, open *bool, kind FileDialogKind, onResult func(FileResult), p ...FileResultLauncherProps) ui.Element {
	if open == nil || !*open {
		return ui.Element{}
	}
	props := FileResultLauncherProps{}
	if len(p) > 0 {
		props = p[0]
	}
	// Close first, so the next build does not open the picker again while
	// this one waits for the user.
	*open = false
	go func() {
		result := launchFileDialog(kind, props)
		mygo.RunOnMain(func() {
			if onResult != nil {
				onResult(result)
			}
		})
	}()
	return ui.Element{}
}

// launchFileDialog shows the native picker of kind and returns what it
// chose.
func launchFileDialog(kind FileDialogKind, p FileResultLauncherProps) FileResult {
	parent := mygo.FocusedWindow()
	filters := fileDialogFilters(p.Filters)
	if kind == FileSave {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      parent,
			Title:       p.Title,
			DefaultPath: p.DefaultPath,
			Filters:     filters,
		})
		if err != nil {
			return FileResult{Err: err}
		}
		if path == "" {
			return FileResult{}
		}
		return FileResult{Paths: []string{path}}
	}
	opts := mygo.OpenDialogOptions{
		Parent:      parent,
		Title:       p.Title,
		DefaultPath: p.DefaultPath,
		Filters:     filters,
		Directory:   kind == FileFolder,
		Multiple:    kind == FileOpenMany,
	}
	if kind == FileFolder {
		opts.Filters = nil
	}
	paths, err := mygo.Dialog.Open(opts)
	if err != nil {
		return FileResult{Err: err}
	}
	return FileResult{Paths: paths}
}

// fileDialogFilters turns the extensions of a launcher into the one filter
// the native picker shows.
func fileDialogFilters(extensions []string) []mygo.FileFilter {
	if len(extensions) == 0 {
		return nil
	}
	return []mygo.FileFilter{{Name: "Files", Extensions: extensions}}
}

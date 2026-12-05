package fui

import (
	"context"
	"errors"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// LauncherProps change how a launcher looks. The zero value labels the link
// with its target.
type LauncherProps struct {
	// Label is the link's text, the target when empty.
	Label string
}

// Launcher creates a link-styled text button that opens target: an http or
// https URL (or a URL of another scheme an app handles) through the
// toolkit's opener, and a local path or file URL through the platform's
// opener (open on macOS, rundll32 on Windows, xdg-open elsewhere) with a
// two second limit. A failure is set as the button's description, for
// assistive technology; nothing is logged.
func Launcher(c *Context, target string, p ...LauncherProps) ui.Element {
	t := c.Theme
	label := target
	if len(p) > 0 && p[0].Label != "" {
		label = p[0].Label
	}
	link := ui.ButtonBase(c.Context).Height(24).Padding(0, 2).Gap(4).
		Radius(t.R.Medium).AlignItems(ui.Center).Justify(ui.Start).
		Role(ui.RoleLink).Label(label)
	failed := ui.Local(link, "fui.launcher.error", func() string { return "" })
	if *failed != "" {
		link.Description(*failed)
	}
	fg := t.C.BrandForegroundLink
	if link.Hovered() {
		fg = t.C.BrandForeground2
	}
	link.OnClick(func() {
		u, err := url.Parse(target)
		if err == nil && u.Scheme != "" && !strings.EqualFold(u.Scheme, "file") {
			c.OpenURLThen(target, func(err error) {
				if err != nil {
					*failed = err.Error()
				}
			})
			return
		}
		if err := launcherOpenPath(target); err != nil {
			*failed = err.Error()
			link.Description(err.Error())
		}
	})
	link.Children(func() {
		txt := ui.Text(c.Context, label).SingleLine()
		txt = t.T.Body1.Apply(txt).TextColor(fg)
		if link.Hovered() {
			txt.Underline()
		}
	})
	return link
}

// launcherOpenPath opens a local path or file URL with the platform's
// opener, and gives up after two seconds.
func launcherOpenPath(target string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "open", target)
	case "windows":
		cmd = exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.CommandContext(ctx, "xdg-open", target)
	}
	return cmd.Run()
}

// Hotkey is a system-wide keyboard shortcut, registered with the app.
type Hotkey struct {
	accelerator string
}

// NewHotkey registers fn to run whenever accelerator is pressed, even while
// the app is in the background, through mygo.GlobalShortcut. It returns an
// error when the accelerator is invalid or another shortcut has it; the app
// must be running for a shortcut to be registered. Call Close when the
// shortcut is no longer wanted.
func NewHotkey(accelerator string, fn func()) (*Hotkey, error) {
	if strings.TrimSpace(accelerator) == "" {
		return nil, errors.New("fui: invalid accelerator")
	}
	if err := mygo.GlobalShortcut.Register(accelerator, fn); err != nil {
		return nil, err
	}
	return &Hotkey{accelerator: accelerator}, nil
}

// Close unregisters the shortcut. It is safe to call more than once.
func (h *Hotkey) Close() {
	if h == nil {
		return
	}
	mygo.GlobalShortcut.Unregister(h.accelerator)
}

// Accelerator returns the accelerator the shortcut was registered with.
func (h *Hotkey) Accelerator() string {
	if h == nil {
		return ""
	}
	return h.accelerator
}

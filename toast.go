package fui

import "github.com/egoist/mygo/ui"

// ToastProps describe one Fluent toast: its title, its optional body, the
// tone of its level and what to do when it is dismissed.
type ToastProps struct {
	// Title is the toast's heading.
	Title string
	// Body is its message, shown under the title when set.
	Body string
	// Level is its tone, MessageInfo when zero.
	Level MessageLevel
	// OnDismiss runs when its dismiss button is pressed; the caller
	// removes the toast there.
	OnDismiss func()
}

// Toast creates one Fluent toast card: a 320 DIP wide card with a tone bar
// in its level's status color on the left, the title, the body and a
// dismiss button that runs OnDismiss.
func Toast(c *Context, p ToastProps) ui.Element {
	t := c.Theme
	card := ui.Row(c.Context).AlignItems(ui.Stretch).Width(320).Shrink(0).
		Radius(t.R.Large).Background(t.C.NeutralBackground1).Role(ui.RoleStatus)
	t.Shadow(card, 28)
	card.Children(func() {
		bar := ui.Box(c.Context).Width(4).FillHeight().Background(toastTone(t, p.Level))
		bar.Radius(t.R.Large, 0, 0, t.R.Large)
		ui.Column(c.Context).Grow(1).Padding(12).Gap(4).Children(func() {
			ui.Row(c.Context).Gap(8).AlignItems(ui.Start).Children(func() {
				styledText(c, t.T.Body1Strong, p.Title, t.C.NeutralForeground1).Grow(1).SingleLine()
				IconButton(c, Dismiss, "Dismiss", ButtonProps{
					Appearance: AppearanceSubtle,
					Size:       SizeSmall,
					OnClick:    p.OnDismiss,
				})
			})
			if p.Body != "" {
				styledText(c, t.T.Body1, p.Body, t.C.NeutralForeground3)
			}
		})
	})
	return card
}

// ToastStack pins a stack of at most three toasts to the bottom right of
// the window, the newest first, while it holds any, and builds a Toast for
// each: a dismiss takes that entry out of toasts. It has no timer of its
// own. It returns the stack's column.
func ToastStack(c *Context, toasts *[]ToastProps) ui.Element {
	var stack ui.Element
	ui.Overlay(c.Context, func() {
		stack = ui.Column(c.Context).Absolute().Right(16).Bottom(16).Gap(8).
			AlignItems(ui.End).PassThrough()
		stack.Children(func() {
			if toasts == nil || len(*toasts) == 0 {
				return
			}
			first := max(len(*toasts)-3, 0)
			for i := len(*toasts) - 1; i >= first; i-- {
				idx := i
				p := (*toasts)[i]
				onDismiss := p.OnDismiss
				p.OnDismiss = func() {
					if idx < len(*toasts) {
						*toasts = append((*toasts)[:idx], (*toasts)[idx+1:]...)
					}
					if onDismiss != nil {
						onDismiss()
					}
				}
				Toast(c, p)
			}
		})
	})
	return stack
}

// toastTone is the color of a toast's tone bar for its level.
func toastTone(t *Theme, level MessageLevel) ui.Color {
	switch level {
	case MessageError:
		return t.C.DangerBorder
	case MessageWarning:
		return t.C.WarningBorder
	case MessageSuccess:
		return t.C.SuccessBorder
	}
	return t.C.InfoBorder
}

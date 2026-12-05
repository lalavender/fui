package fui

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// InfoBarProps change how an info bar looks or acts. The zero value is a
// bar that shows only its title and stays until the app removes it.
type InfoBarProps struct {
	// Body is the second line under the title, which says what to do.
	Body string
	// Dismissible shows a button that closes the bar and runs OnDismiss.
	Dismissible bool
	// OnDismiss runs when the bar is dismissed, or nil.
	OnDismiss func()
	// Actions builds links under the text, as "Retry" and "View details".
	Actions func()
}

// InfoBar creates a Fluent info bar of a level: the level's background,
// border and icon, a title, an optional body, actions and a dismiss
// button. Unlike MessageBar it is meant to stack as transient news, which
// InfoBarStack does.
func InfoBar(c *Context, level MessageLevel, title string, p ...InfoBarProps) ui.Element {
	props := InfoBarProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	fg, icon := messageTone(t, level)
	bg, border := messageBarTone(t, level)

	bar := ui.Row(c.Context).FillWidth().Padding(8, 12).Gap(8).
		Radius(t.R.Medium).Background(bg).Border(1, border).
		AlignItems(ui.Start)
	bar.Children(func() {
		ui.Icon(c.Context, icon).FontSize(18).TextColor(fg)
		col := ui.Column(c.Context).Gap(2).Grow(1).Shrink(1)
		col.Children(func() {
			styledText(c, t.T.Body1Strong, title, t.C.NeutralForeground1)
			if props.Body != "" {
				styledText(c, t.T.Caption1, props.Body, t.C.NeutralForeground2)
			}
			if props.Actions != nil {
				actions := ui.Row(c.Context).Gap(8).TextColor(t.C.BrandForegroundLink)
				actions.Children(props.Actions)
			}
		})
		if props.Dismissible {
			infoBarDismiss(c, props.OnDismiss)
		}
	})
	return bar
}

// infoBarDismiss builds the button that closes an info bar.
func infoBarDismiss(c *Context, onDismiss func()) ui.Element {
	t := c.Theme
	e := ui.ButtonBase(c.Context).Size(24, 24).Shrink(0).Padding(0).
		Radius(t.R.Medium).Label("Dismiss")
	switch {
	case e.Pressed():
		e.Background(t.C.NeutralBackground5)
	case e.Hovered():
		e.Background(t.C.NeutralBackground3)
	}
	if onDismiss != nil {
		e.OnClick(onDismiss)
	}
	e.Children(func() {
		ui.Icon(c.Context, Dismiss).FontSize(16).TextColor(t.C.NeutralForeground2)
	})
	return e
}

// InfoBarItem is one bar an InfoBarStack shows.
type InfoBarItem struct {
	// Level is the tone of the bar.
	Level MessageLevel
	// Title is the line that says what happened.
	Title string
	// Body is the quieter line under the title, or empty.
	Body string
}

// InfoBarStackState is the transient news of an app, shown as up to three
// info bars at the top right of the window. Items holds the bars, oldest
// first; the stack shows the newest at the top. It is app state the view
// holds: show, dismiss and clear it from the app, never from the library.
//
// The name takes State because Go cannot declare the state type and the
// InfoBarStack view under one name.
type InfoBarStackState struct {
	Items []InfoBarItem
}

// maxInfoBars is how many bars an InfoBarStack keeps.
const maxInfoBars = 3

// ShowInfo adds an info bar, dropping the oldest bar past three.
func (s *InfoBarStackState) ShowInfo(title, body string) {
	s.show(MessageInfo, title, body)
}

// ShowSuccess adds a bar that says something worked, dropping the oldest
// bar past three.
func (s *InfoBarStackState) ShowSuccess(title, body string) {
	s.show(MessageSuccess, title, body)
}

// ShowWarning adds a bar that says something needs care, dropping the
// oldest bar past three.
func (s *InfoBarStackState) ShowWarning(title, body string) {
	s.show(MessageWarning, title, body)
}

// ShowError adds a bar that says something failed, dropping the oldest bar
// past three.
func (s *InfoBarStackState) ShowError(title, body string) {
	s.show(MessageError, title, body)
}

// Clear removes every bar from the stack.
func (s *InfoBarStackState) Clear() {
	if s != nil {
		s.Items = nil
	}
}

func (s *InfoBarStackState) show(level MessageLevel, title, body string) {
	if s == nil {
		return
	}
	s.Items = append(s.Items, InfoBarItem{Level: level, Title: title, Body: body})
	if len(s.Items) > maxInfoBars {
		s.Items = s.Items[len(s.Items)-maxInfoBars:]
	}
}

// InfoBarStack pins the stack's newest bars in the window's top right
// corner, newest first, 8 DIPs apart and 360 wide. Each bar dismisses
// itself, removing its item from Items.
func InfoBarStack(c *Context, s *InfoBarStackState) ui.Element {
	if s == nil || len(s.Items) == 0 {
		return ui.Box(c.Context)
	}
	start := max(len(s.Items)-maxInfoBars, 0)
	var column ui.Element
	ui.Overlay(c.Context, func() {
		column = ui.Column(c.Context).Absolute().Top(8).End(8).Width(360).Gap(8)
		column.Children(func() {
			for i := len(s.Items) - 1; i >= start; i-- {
				item, at := s.Items[i], i
				p := InfoBarProps{
					Body:        item.Body,
					Dismissible: true,
					OnDismiss:   func() { s.remove(at) },
				}
				InfoBar(c, item.Level, item.Title, p)
			}
		})
	})
	return column
}

// remove drops the item at i, ignoring an index the stack outgrew.
func (s *InfoBarStackState) remove(i int) {
	if i >= 0 && i < len(s.Items) {
		s.Items = append(s.Items[:i], s.Items[i+1:]...)
	}
}

// ProgressRingProps change how a progress ring looks. The zero value is a
// 40 DIP ring, 2.5 DIPs thick, showing the value it is given.
type ProgressRingProps struct {
	// Size is the ring's diameter in DIPs, 40 when zero.
	Size float32
	// Thickness is the width of the stroke, 2.5 when zero.
	Thickness float32
	// Indeterminate spins the ring for work of unknown length and ignores
	// the value.
	Indeterminate bool
}

// ProgressRing creates a Fluent progress ring filled to value from 0 to 1,
// around its track from the top. It spins while Indeterminate, and
// assistive technology reads it as progress, named with Label.
func ProgressRing(c *Context, value float64, p ...ProgressRingProps) ui.Element {
	props := ProgressRingProps{}
	if len(p) > 0 {
		props = p[0]
	}
	t := c.Theme
	size := props.Size
	if size <= 0 {
		size = 40
	}
	thickness := props.Thickness
	if thickness <= 0 {
		thickness = 2.5
	}
	v := min(max(value, 0), 1)
	shown := v
	if props.Indeterminate {
		shown = -1
	}

	e := ui.Box(c.Context).Size(size, size).Shrink(0).
		Role(ui.RoleProgress).Range(0, 1, shown)
	spin := float32(0)
	if props.Indeterminate {
		spin = e.Loop("fui.progressRing", 1200*time.Millisecond, ui.Linear)
	}
	radius := size/2 - thickness/2
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		var track ui.Path
		track.Circle(cx, cy, radius)
		p.StrokePath(&track, thickness, t.C.NeutralStroke3)

		var arc ui.Path
		arc.Circle(cx, cy, radius)
		if props.Indeterminate {
			p.Transform(ui.Rotation(spin*360), cx, cy, func() {
				p.StrokePath(arc.Trim(0, 0.25), thickness, t.C.BrandStroke1)
			})
			return
		}
		if v <= 0 {
			return
		}
		p.Transform(ui.Rotation(-90), cx, cy, func() {
			p.StrokePath(arc.Trim(0, float32(v)), thickness, t.C.BrandStroke1)
		})
	})
	return e
}

// Event is a message on an EventBus, named for the handlers that want it.
type Event struct {
	// Name is the event the bus delivers it to.
	Name string
	// Payload is what the event carries, or nil.
	Payload any
}

// EventBus delivers named events between parts of an app, the Go
// equivalent of the reference's FluEventBus. In a view it is app state,
// not library state: make one with NewEventBus and hold it in the app.
type EventBus struct {
	mu     sync.RWMutex
	subs   map[string]map[*eventSub]struct{}
	closed bool
}

// eventSub is one handler, kept so that unregistering can find it.
type eventSub struct{ fn func(Event) }

// NewEventBus creates an open bus with no handlers.
func NewEventBus() *EventBus {
	return &EventBus{subs: map[string]map[*eventSub]struct{}{}}
}

// Register adds fn to the handlers of the event named name, and returns
// the function that removes it again, which is safe to call more than
// once. A closed bus registers nothing, and fn nil is ignored.
func (b *EventBus) Register(name string, fn func(Event)) func() {
	if b == nil || fn == nil {
		return func() {}
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return func() {}
	}
	if b.subs == nil {
		b.subs = make(map[string]map[*eventSub]struct{})
	}
	subs := b.subs[name]
	if subs == nil {
		subs = make(map[*eventSub]struct{})
		b.subs[name] = subs
	}
	sub := &eventSub{fn: fn}
	subs[sub] = struct{}{}
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		if set := b.subs[name]; set != nil {
			delete(set, sub)
			if len(set) == 0 {
				delete(b.subs, name)
			}
		}
		b.mu.Unlock()
	}
}

// Post delivers e to the handlers of its name, in an order the bus does
// not promise. A handler may register or unregister while it runs. A
// closed bus delivers nothing.
func (b *EventBus) Post(e Event) {
	if b == nil {
		return
	}
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return
	}
	subs := b.subs[e.Name]
	fns := make([]func(Event), 0, len(subs))
	for sub := range subs {
		fns = append(fns, sub.fn)
	}
	b.mu.RUnlock()
	for _, fn := range fns {
		fn(e)
	}
}

// Close stops the bus: later posts deliver nothing and its handlers are
// forgotten. A post already under way may still reach its handlers.
func (b *EventBus) Close() {
	if b == nil {
		return
	}
	b.mu.Lock()
	b.closed = true
	b.subs = nil
	b.mu.Unlock()
}

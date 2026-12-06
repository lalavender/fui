package main

import (
	"fui"

	"github.com/egoist/mygo/ui"
)

// Status is how a WinUI 3 Gallery page maps onto this Go port.
type Status int

const (
	// Supported means the same control exists here with the same job.
	Supported Status = iota
	// Equivalent means another control here does the same job.
	Equivalent
	// Guidance means the page teaches a practice rather than showing a
	// control.
	Guidance
	// Unavailable means this port has no counterpart.
	Unavailable
)

// String names the status as the page badge shows it.
func (s Status) String() string {
	switch s {
	case Supported:
		return "Supported"
	case Equivalent:
		return "Equivalent"
	case Guidance:
		return "Guidance"
	}
	return "Not available"
}

// Color is the badge tone of the status.
func (s Status) Color() fui.BadgeColor {
	switch s {
	case Supported:
		return fui.BadgeSuccess
	case Equivalent:
		return fui.BadgeBrand
	case Guidance:
		return fui.BadgeInfo
	}
	return fui.BadgeNeutral
}

// Level is the message bar tone of the status.
func (s Status) Level() fui.MessageLevel {
	switch s {
	case Supported:
		return fui.MessageSuccess
	case Equivalent:
		return fui.MessageInfo
	case Guidance:
		return fui.MessageInfo
	}
	return fui.MessageWarning
}

// Demo is one page's demonstration: its status in this port, a note that
// explains a mapping or a gap, and the element to show when there is one.
type Demo struct {
	Status Status
	Note   string
	Build  func(c *fui.Context, a *App) ui.Element
}

var demos = map[string]Demo{}

// registerDemo adds a page's demo, replacing one registered before, so a
// page file can stand alone.
func registerDemo(id string, d Demo) {
	demos[id] = d
}

// demoFor returns the demo of a page, or a placeholder that says the page
// has none yet.
func demoFor(id string) Demo {
	if d, ok := demos[id]; ok {
		return d
	}
	return Demo{Status: Unavailable, Note: "This page has no demo registered."}
}

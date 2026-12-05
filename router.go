package fui

import "github.com/egoist/mygo/ui"

// Route is one page of a Router: the path that shows it, and the view that
// draws it.
type Route struct {
	Path string
	View func(*Context)
}

// Router shows the page of a path in its history, and keeps the pages
// before it that Back returns to. It wraps the toolkit's router, which owns
// the history and the pages, and matches a path to the Route that draws it.
//
// Make one with NewRouter, keep it in the app's state, and build its view
// on every frame. Navigate pushes a page and Back returns to the one
// before, as the toolkit's Push and Back do; a path no route names shows a
// small "Not found" page.
type Router struct {
	routes []Route
	inner  *ui.Router
}

// NewRouter creates a router showing the first route's page, or "/" when
// there is no route.
func NewRouter(routes ...Route) *Router {
	r := &Router{routes: routes}
	r.inner = ui.NewRouter(r.start())
	return r
}

// Navigate goes to the page at path, after the page shown.
func (r *Router) Navigate(path string) {
	if r == nil {
		return
	}
	r.ensure()
	r.inner.Push(path)
}

// Back shows the page before the one shown, if there is one.
func (r *Router) Back() {
	if r == nil {
		return
	}
	r.ensure()
	r.inner.Back()
}

// Current returns the path of the page shown, without its query.
func (r *Router) Current() string {
	if r == nil {
		return ""
	}
	r.ensure()
	return r.inner.Path()
}

// View builds the page of the path shown, and the transition from the page
// before it.
func (r *Router) View(c *Context) ui.Element {
	if r == nil {
		routerNotFound(c)
		return ui.Element{}
	}
	r.ensure()
	return r.inner.View(c.Context, func(route *ui.Route) {
		page := r.match(route.Path())
		if page == nil || page.View == nil {
			route.Title("Not found")
			routerNotFound(c)
			return
		}
		route.Title(page.Path)
		page.View(c)
	})
}

// start is the path the router shows first.
func (r *Router) start() string {
	if r == nil || len(r.routes) == 0 || r.routes[0].Path == "" {
		return "/"
	}
	return r.routes[0].Path
}

// ensure makes the toolkit router of a zero Router, which shows the first
// route.
func (r *Router) ensure() {
	if r.inner == nil {
		r.inner = ui.NewRouter(r.start())
	}
}

// match returns the route of path, nil when no route names it.
func (r *Router) match(path string) *Route {
	for i := range r.routes {
		if r.routes[i].Path == path {
			return &r.routes[i]
		}
	}
	return nil
}

// routerNotFound builds the page a path without a route shows.
func routerNotFound(c *Context) {
	Page(c, func() {
		Body1(c, "There is no page at this address.").
			TextColor(c.Theme.C.NeutralForeground3)
	}, PageProps{Title: "Not found"})
}

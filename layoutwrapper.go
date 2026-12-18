package router

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/go-app-blazar/router/route"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// layoutWrapper is a wrapper around the desired component that handles top-level events to ensure that the component is properly updated.
type layoutWrapper struct {
	app.Compo

	// These need to be public so that the component is properly re-rendered.
	Layouts                []func() Layout
	Components             []func() app.Composer
	Meta                   map[string]string // TODO: Consider using `any` and having wrapper functions to get the values.
	Route                  route.Route
	PathVariablesFunctions []func(ctx app.Context, variables map[string]string)

	routeVariables map[string]string
}

var _ app.Composer = (*layoutWrapper)(nil)
var _ app.Mounter = (*layoutWrapper)(nil) // TODO: Remove this if we don't need it.
var _ app.Navigator = (*layoutWrapper)(nil)
var _ app.Updater = (*layoutWrapper)(nil) // TODO: Remove this if we don't need it.

// TODO: REMOVE THIS IF WE DON'T NEED IT
func (c *layoutWrapper) OnMount(ctx app.Context) {
	if debugLayoutWrapper {
		slog.DebugContext(ctx.Context, "LayoutWrapper: OnMount", "route", c.Route, "url", ctx.Page().URL())
	}
}

func (c *layoutWrapper) OnNav(ctx app.Context) {
	if debugLayoutWrapper {
		slog.DebugContext(ctx.Context, "LayoutWrapper: OnNav", "route", c.Route, "url", ctx.Page().URL())
		slog.DebugContext(ctx.Context, "LayoutWrapper: OnNav", "self", fmt.Sprintf("%p", c), "Layouts", len(c.Layouts), "Components", len(c.Components))
	}

	currentPath := ctx.Page().URL().Path
	if strings.Contains(c.Route.String(), "#") {
		fragment := ctx.Page().URL().Fragment
		if fragment != "" {
			currentPath += "#" + fragment
		}
	}

	matched, variables := c.Route.Match(currentPath)
	if debugLayoutWrapper {
		slog.DebugContext(ctx.Context, "LayoutWrapper: OnNav", "route", c.Route, "matched", matched, "variables", variables)
	}

	if !matched {
		slog.WarnContext(ctx.Context, "LayoutWrapper: OnNav: Could not match route somehow.", "route", c.Route, "path", currentPath)
		return
	}

	c.routeVariables = variables

	for _, f := range c.PathVariablesFunctions {
		if f == nil {
			continue
		}
		f(ctx, c.routeVariables)
	}

	activeRoute := ActiveRoute{
		Path:      currentPath,
		Meta:      c.Meta,
		Variables: c.routeVariables,
	}
	if debugLayoutWrapper {
		slog.DebugContext(ctx.Context, "LayoutWrapper: OnNav: Setting active route.", "activeRoute", activeRoute)
	}
	ctx.SetState(StateRoute, activeRoute)
}

// TODO: REMOVE THIS IF WE DON'T NEED IT
func (c *layoutWrapper) OnUpdate(ctx app.Context) {
	if debugLayoutWrapper {
		slog.DebugContext(ctx.Context, "LayoutWrapper: OnUpdate", "url", ctx.Page().URL())
	}
}

func (c *layoutWrapper) Render() app.UI {
	if debugLayoutWrapper {
		slog.DebugContext(context.TODO(), "LayoutWrapper: Render")
	}

	routeComponent := composeComponent(c.Components...)
	if debugLayoutWrapper {
		slog.DebugContext(context.TODO(), "LayoutWrapper: Render: Created component.", "routeComponent", routeComponent, "type", fmt.Sprintf("%T", routeComponent))
	}

	routeLayout := composeLayout(routeComponent, c.Layouts...)
	if debugLayoutWrapper {
		slog.DebugContext(context.TODO(), "LayoutWrapper: Render: Created layout.", "routeLayout", routeLayout, "type", fmt.Sprintf("%T", routeLayout))
	}

	return routeLayout
}

// composeLayout creates an app.Composer that ultimately is the *last* component in the chain of functions,
// but each previous one was used as the router view for the next one.
func composeLayout(content app.Composer, layoutFunctions ...func() Layout) app.Composer {
	var nextLayoutView app.Composer = content
	for _, f := range slices.Backward(layoutFunctions) {
		if f == nil {
			continue
		}

		layout := f()
		if debugLayoutWrapper {
			slog.DebugContext(context.TODO(), "composeRoute: Created layout", "type", fmt.Sprintf("%T", layout))
		}

		if layout == nil {
			if debugLayoutWrapper {
				slog.DebugContext(context.TODO(), "composeRoute: Layout was nil.")
			}
			return nextLayoutView // Return the current layout so far.
		}

		layout.SetLayoutView(nextLayoutView)
		nextLayoutView = layout
	}
	return nextLayoutView
}

// composeComponent creates an app.Composer that is the *first* component in the chain of functions.
func composeComponent(composerFunctions ...func() app.Composer) app.Composer {
	for _, f := range slices.Backward(composerFunctions) {
		if f == nil {
			continue
		}

		component := f()
		if debugLayoutWrapper {
			slog.DebugContext(context.TODO(), "composeRoute: Created component", "type", fmt.Sprintf("%T", component))
		}

		if component == nil {
			if debugLayoutWrapper {
				slog.DebugContext(context.TODO(), "composeRoute: Component was nil.")
			}
			return nil
		}

		return component
	}
	return nil // TODO: Return a placeholder component with instructions on how to use it.
}

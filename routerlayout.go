package router

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// routerLayout is a Layout that renders a view using the router view.
type routerLayout struct {
	app.Compo

	IRouterComposer Layout       // This is the layout component.
	IRouterView     app.Composer // This is the content to be rendered inside the layout.
}

var _ app.Composer = (*routerLayout)(nil)

func (c *routerLayout) Render() app.UI {
	if debugRouterView {
		slog.DebugContext(context.Background(), "routerLayout: Render()", "component", fmt.Sprintf("%T", c))
	}

	return c.IRouterComposer.RenderView(c.IRouterView)
}

var _ app.Mounter = (*routerLayout)(nil)

func (c *routerLayout) OnMount(ctx app.Context) {
	if debugRouterView {
		slog.DebugContext(ctx, "routerLayout: OnMount()", "component", fmt.Sprintf("%T", c))
	}

	if c.IRouterComposer != nil {
		if v, ok := c.IRouterComposer.(app.Mounter); ok {
			v.OnMount(ctx)
		}
	}
}

var _ app.Dismounter = (*routerLayout)(nil)

func (c *routerLayout) OnDismount() {
	if debugRouterView {
		slog.DebugContext(context.TODO(), "routerLayout: OnUnmount()", "component", fmt.Sprintf("%T", c))
	}

	if c.IRouterComposer != nil {
		if v, ok := c.IRouterComposer.(app.Dismounter); ok {
			v.OnDismount()
		}
	}
}

var _ app.Navigator = (*routerLayout)(nil)

func (c *routerLayout) OnNav(ctx app.Context) {
	if debugRouterView {
		slog.DebugContext(ctx, "routerLayout: OnNav()", "component", fmt.Sprintf("%T", c))
	}

	if c.IRouterComposer != nil {
		if v, ok := c.IRouterComposer.(app.Navigator); ok {
			v.OnNav(ctx)
		}
	}
}

var _ app.Updater = (*routerLayout)(nil)

func (c *routerLayout) OnUpdate(ctx app.Context) {
	if debugRouterView {
		slog.DebugContext(ctx, "routerLayout: OnUpdate()", "component", fmt.Sprintf("%T", c))
	}

	if c.IRouterComposer != nil {
		if v, ok := c.IRouterComposer.(app.Updater); ok {
			v.OnUpdate(ctx)
		}
	}
}

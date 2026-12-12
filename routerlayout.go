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

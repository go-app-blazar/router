package router

import "github.com/maxence-charriere/go-app/v11/pkg/app"

// LayoutFunction is a function that returns a Layout based on a simple render function that acts like an app.Composer, but it accepts an app.UI to insert into the layout.
func LayoutFunction(render func(layoutView app.UI) app.UI) func() Layout {
	return func() Layout {
		return &layoutFunction{
			renderFunction: render,
		}
	}
}

// layoutFunction allows us to wrap a function that returns a simple app.UI in a Layout.
type layoutFunction struct {
	app.Compo
	LayoutComponent

	renderFunction func(layoutView app.UI) app.UI
}

var _ Layout = (*layoutFunction)(nil)
var _ app.Composer = (*layoutFunction)(nil)

func (c *layoutFunction) Render() app.UI {
	return c.renderFunction(c.LayoutView())
}

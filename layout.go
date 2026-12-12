package router

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Layout is a kind of component that can have another component dynamically rendered inside it based on the route.
type Layout interface {
	app.Composer

	// RenderView is like Render, but it allows the composer to be aware of the router view.
	RenderView(routerView app.Composer) app.UI
}

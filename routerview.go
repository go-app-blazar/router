package router

import (
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Layout is the interface that must be implemented in order for a component to be
// properly used in a route as a layout.
//
// Instead of implementing this interface, a component should embed `LayoutViewComponent`.
type Layout interface {
	app.Composer

	// LayoutView returns the view that should be rendered in the router view.
	LayoutView() app.Composer

	// SetLayoutView is used by the router to set the component that will be returned by `LayoutView`.
	SetLayoutView(app.Composer)
}

// LayoutComponent can be embedded in a layout component.
//
// The router wil set the specific router view component with `SetComponent`, and the
// embedding component can call `LayoutComponent` in its `Render` function to get the component
// that should be rendered in the router view.
type LayoutComponent struct {
	app.Composer

	ILayoutViewComponent app.Composer
}

var _ Layout = (*LayoutComponent)(nil)

// LayoutView returns the router view comonent.  Put this where you want the route component
// to be rendered.
//
// In Vue, this would be the `<router-view>` component.
func (v *LayoutComponent) LayoutView() app.Composer {
	if v.ILayoutViewComponent == nil {
		return nil
	}
	return v.ILayoutViewComponent
}

// SetLayoutView is used by the router to set the component that will be returned by `LayoutView`.
//
// This should not be called by anything but the router.
func (v *LayoutComponent) SetLayoutView(component app.Composer) {
	v.ILayoutViewComponent = component
}

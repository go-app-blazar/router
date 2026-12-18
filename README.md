![GitHub tag (latest SemVer)](https://img.shields.io/github/v/tag/go-app-blazar/router?label=version&logo=version&sort=semver)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/go-app-blazar/router)](https://pkg.go.dev/github.com/go-app-blazar/router)


# router
A Vue-like router for go-app

# Usage
Register your routes with `router.Register` instead of using go-app's `RegisterRoute` functions.

```
router.Register(ctx,
	router.Route{
		Path: "/",
		Layout: func() router.Layout {
			return &layout.CenterLayout{}
		},
		Meta: map[string]string{
			"require-login": "false",
		},
		Children: []router.Route{
			{
				Path: "/login",
				Component: func() app.Composer {
					return &page.LoginPage{}
				},
			},
			{
				Path: "/signup",
				Component: func() app.Composer {
					return &page.SignupPage{}
				},
			},
		},
	},
)
```

All of a route's parent `Layout` functions will be called to construct a composed layout, and `SetLayoutView` will be called with the result from `Component`.

To break the ancestral `Layout` chain, you can have a `Layout` function that simply returns nil.

A layout that implements `router.Layout` should embed `router.LayoutComponent` and include `LayoutComponent.LayoutView()` somewhere in its `Render` function.

For example:

```
type CenterLayout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*CenterLayout)(nil)

func (c *CenterLayout) Render() app.UI {
	return app.Div().
		Class("center-layout").
		Body(
			c.LayoutView(),
		)
}
```

# Environment Variables
* `BLAZAR_DEBUG`; comma-separated list of values, with optional `+` or `-` prefix.  See the `Debug` constants for possible values.

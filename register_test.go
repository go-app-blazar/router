package router

import (
	"context"
	"testing"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testComposer struct {
	app.Compo
}

var _ app.Composer = (*testComposer)(nil)

func (t *testComposer) Render() app.UI {
	return app.Div().Text("Hello, world!")
}

func TestRegister(t *testing.T) {
	ctx := context.Background()

	t.Run("Register", func(t *testing.T) {
		t.Run("No component means no route", func(t *testing.T) {
			err := Register(ctx,
				Route{
					Path: "/page1",
				})
			require.NoError(t, err)
			require.Len(t, registeredRoutes, 0)
		})
		t.Run("A component means a route", func(t *testing.T) {
			err := Register(ctx,
				Route{
					Path: "/page1",
					Component: func() app.Composer {
						return &testComposer{}
					},
				})
			require.NoError(t, err)
			if assert.Len(t, registeredRoutes, 1) {
				assert.Equal(t, "/page1", registeredRoutes[0].Path)
			}

			t.Run("Cannot register the same path twice", func(t *testing.T) {
				err := Register(ctx,
					Route{
						Path: "/page1",
						Component: func() app.Composer {
							return &testComposer{}
						},
					})
				require.Error(t, err)
			})
			t.Run("Deeper structure", func(t *testing.T) {
				err := Register(ctx,
					Route{
						Path: "/",
						Meta: map[string]string{
							"title": "Home",
						},
						Children: []Route{
							{
								Path: "/",
								Meta: map[string]string{
									"title": "Home 2",
								},
								Children: []Route{
									{
										Path: "/",
										Meta: map[string]string{
											"title": "Home 3",
										},
										Component: func() app.Composer {
											return &testComposer{}
										},
									},
									{
										Path: "/page2",
										Meta: map[string]string{
											"title": "Page 2",
										},
										Component: func() app.Composer {
											return &testComposer{}
										},
									},
								},
							},
						},
					},
					Route{
						Path: "/page3",
						Meta: map[string]string{
							"title": "Page 3",
						},
						Component: func() app.Composer {
							return &testComposer{}
						},
					},
				)
				require.NoError(t, err)
				if assert.Len(t, registeredRoutes, 4) {
					assert.Equal(t, "/", registeredRoutes[0].Path)
					assert.Equal(t, "/page1", registeredRoutes[1].Path)
					assert.Equal(t, "/page2", registeredRoutes[2].Path)
					assert.Equal(t, "/page3", registeredRoutes[3].Path)
				}

				t.Run("Variables", func(t *testing.T) {
					err := Register(ctx,
						Route{
							Path: "/item",
							Meta: map[string]string{
								"title": "Items",
							},
							Children: []Route{
								{
									Path: "/",
									Meta: map[string]string{
										"title": "Items",
									},
									Component: func() app.Composer {
										return &testComposer{}
									},
								},
								{
									Path: "/:id",
									Meta: map[string]string{
										"title": "Item ${id}",
									},
									Children: []Route{
										{
											Path: "/",
											Component: func() app.Composer {
												return &testComposer{}
											},
										},
										{
											Path: "/snapshot",
											Meta: map[string]string{
												"title": "Item ${id} snapshot",
											},
											Component: func() app.Composer {
												return &testComposer{}
											},
										},
										{
											Path: "/status/:module",
											Meta: map[string]string{
												"title": "Item ${id} status ${module}",
											},
											Component: func() app.Composer {
												return &testComposer{}
											},
										},
									},
								},
								{
									Path: "/new",
									Meta: map[string]string{
										"title": "New",
									},
									Component: func() app.Composer {
										return &testComposer{}
									},
								},
							},
						},
					)
					require.NoError(t, err)
					if assert.Len(t, registeredRoutes, 9) {
						assert.Equal(t, "/", registeredRoutes[0].Path)
						assert.Equal(t, "/item", registeredRoutes[1].Path)
						assert.Equal(t, "/item/new", registeredRoutes[2].Path)
						assert.Equal(t, "/item/:id", registeredRoutes[3].Path)
						assert.Equal(t, "/item/:id/snapshot", registeredRoutes[4].Path)
						assert.Equal(t, "/item/:id/status/:module", registeredRoutes[5].Path)
						assert.Equal(t, "/page1", registeredRoutes[6].Path)
						assert.Equal(t, "/page2", registeredRoutes[7].Path)
						assert.Equal(t, "/page3", registeredRoutes[8].Path)
					}

					t.Run("GetRoute", func(t *testing.T) {
						t.Run("Bogus route", func(t *testing.T) {
							route := GetRoute("/bogus")
							assert.Nil(t, route)

							t.Run("GetRouteChildren", func(t *testing.T) {
								routes := GetRouteChildren("/bogus")
								assert.Empty(t, routes)
							})
						})
						t.Run("Root route", func(t *testing.T) {
							route := GetRoute("/")
							require.NotNil(t, route)
							assert.Equal(t, "/", route.Path)
							assert.Empty(t, route.Variables)

							t.Run("GetRouteChildren", func(t *testing.T) {
								routes := GetRouteChildren("/")
								if assert.Len(t, routes, 5) {
									assert.Equal(t, "/item", routes[0].Path)
									assert.Equal(t, "/item/new", routes[1].Path)
									assert.Equal(t, "/page1", routes[2].Path)
									assert.Equal(t, "/page2", routes[3].Path)
									assert.Equal(t, "/page3", routes[4].Path)
								}
							})
						})
						t.Run("Static route", func(t *testing.T) {
							route := GetRoute("/page1")
							require.NotNil(t, route)
							assert.Equal(t, "/page1", route.Path)
							assert.Empty(t, route.Variables)

							t.Run("GetRouteChildren", func(t *testing.T) {
								routes := GetRouteChildren("/page1")
								assert.Empty(t, routes)
							})
						})
						t.Run("Dynamic route", func(t *testing.T) {
							route := GetRoute("/item/123")
							require.NotNil(t, route)
							assert.Equal(t, "/item/123", route.Path)
							assert.Equal(t, map[string]string{"id": "123"}, route.Variables)

							t.Run("GetRouteChildren", func(t *testing.T) {
								routes := GetRouteChildren("/item/123")
								if assert.Len(t, routes, 1) {
									assert.Equal(t, "/item/123/snapshot", routes[0].Path)
									assert.Equal(t, map[string]string{"id": "123"}, routes[0].Variables)
								}
							})
						})
					})
					t.Run("GetRouteChildren", func(t *testing.T) {
						t.Run("No path", func(t *testing.T) {
							routes := GetRouteChildren("")
							if assert.Len(t, routes, 6) {
								assert.Equal(t, "/", routes[0].Path)
								assert.Equal(t, "/item", routes[1].Path)
								assert.Equal(t, "/item/new", routes[2].Path)
								assert.Equal(t, "/page1", routes[3].Path)
								assert.Equal(t, "/page2", routes[4].Path)
								assert.Equal(t, "/page3", routes[5].Path)
							}
						})
					})
				})
			})
		})
	})
}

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
					Path: "/item1",
				})
			require.NoError(t, err)
			require.Len(t, registeredRoutes, 0)
		})
		t.Run("A component means a route", func(t *testing.T) {
			err := Register(ctx,
				Route{
					Path: "/item1",
					Component: func() app.Composer {
						return &testComposer{}
					},
				})
			require.NoError(t, err)
			if assert.Len(t, registeredRoutes, 1) {
				assert.Equal(t, "/item1", registeredRoutes[0].Path)
			}

			t.Run("Cannot register the same path twice", func(t *testing.T) {
				err := Register(ctx,
					Route{
						Path: "/item1",
						Component: func() app.Composer {
							return &testComposer{}
						},
					})
				require.Error(t, err)
			})
		})
	})
}

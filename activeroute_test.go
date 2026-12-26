package router

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestActiveRoute(t *testing.T) {
	t.Run("Route without variables", func(t *testing.T) {
		route := ActiveRoute{}

		t.Run("ReadVariable", func(t *testing.T) {
			t.Run("Absent", func(t *testing.T) {
				var value string
				result := route.ReadVariable("bogus", &value)
				assert.False(t, result)
				assert.Equal(t, "", value)
			})
			t.Run("Empty", func(t *testing.T) {
				var value string
				result := route.ReadVariable("", &value)
				assert.False(t, result)
				assert.Equal(t, "", value)
			})
		})
		t.Run("InterpolateVariables", func(t *testing.T) {
			assert.Equal(t, "Hello, ${user}!", route.InterpolateVariables("Hello, ${user}!"))
			assert.Equal(t, "Hello, $user!", route.InterpolateVariables("Hello, $user!"))
		})
	})
	t.Run("Route with variables", func(t *testing.T) {
		route := ActiveRoute{
			Variables: map[string]string{
				"user": "John",
			},
		}

		t.Run("ReadVariable", func(t *testing.T) {
			t.Run("Present", func(t *testing.T) {
				var value string
				result := route.ReadVariable("user", &value)
				assert.True(t, result)
				assert.Equal(t, "John", value)
			})
			t.Run("Absent", func(t *testing.T) {
				var value string
				result := route.ReadVariable("bogus", &value)
				assert.False(t, result)
				assert.Equal(t, "", value)
			})
			t.Run("Empty", func(t *testing.T) {
				var value string
				result := route.ReadVariable("", &value)
				assert.False(t, result)
				assert.Equal(t, "", value)
			})
		})
		t.Run("InterpolateVariables", func(t *testing.T) {
			assert.Equal(t, "Hello, John!", route.InterpolateVariables("Hello, ${user}!"))
			assert.Equal(t, "Hello, John!", route.InterpolateVariables("Hello, $user!"))
		})
	})
}

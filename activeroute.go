package router

import (
	"os"
	"strings"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// StateRoute is the state key for the active route.
const StateRoute = "route"

// ActiveRoute is the active route that is currently being displayed.
type ActiveRoute struct {
	Path      string
	Meta      map[string]string
	Variables map[string]string
}

// ReadVariable retrieves the requested variable from the active route and stores it in the provided value.
//
// This returns true if the variable was found and false if it was not.
func (a ActiveRoute) ReadVariable(name string, value *string) bool {
	v, ok := a.Variables[name]
	if !ok {
		*value = "" // TODO: Should we set this to a default value?
		return false
	}
	*value = v
	return true
}

// InterpolateVariables interpolates the variables in the input string using the route's variables.
//
// These can be of the form ${variable} or $variable.
func (a ActiveRoute) InterpolateVariables(input string) string {
	return interpolateVariables(input, a.Variables)
}

// interpolateVariables interpolates the variables in the input string using the provided variables.
//
// These can be of the form ${variable} or $variable.
func interpolateVariables(input string, variables map[string]string) string {
	if variables == nil {
		return input
	}
	return os.Expand(input, func(name string) string {
		return variables[name]
	})
}

// GetActiveRoute gets the active route from the context.
func GetActiveRoute(ctx app.Context) ActiveRoute {
	var activeRoute ActiveRoute
	ctx.GetState(StateRoute, &activeRoute)
	return activeRoute
}

// GetRoute returns the appropriate route from the registered routes.
//
// If no matching route is found, then this returns nil.
func GetRoute(ctx app.Context, path string) *ActiveRoute {
	for _, route := range registeredRoutes {
		if route.Regexp.MatchString(path) {
			matched, variables := route.ParsedRoute.Match(path)
			if !matched {
				continue
			}
			return &ActiveRoute{
				Path:      path,
				Meta:      route.Meta,
				Variables: variables,
			}
		}
	}
	return nil
}

// GetAllRoutes returns the list of all registered routes.
func GetAllRoutes() []ActiveRoute {
	routes := []ActiveRoute{}
	for _, route := range registeredRoutes {
		routes = append(routes, ActiveRoute{
			Path: route.Path,
			Meta: route.Meta,
			// TODO: Variables
		})
	}
	return routes
}

// GetStaticRoutes returns the list of all static routes.
func GetStaticRoutes() []ActiveRoute {
	routes := []ActiveRoute{}
	for _, route := range registeredRoutes {
		if strings.Contains(route.Path, ":") {
			continue
		}
		routes = append(routes, ActiveRoute{
			Path: route.Path,
			Meta: route.Meta,
			// TODO: Variables
		})
	}
	return routes
}

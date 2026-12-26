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
	Path          string            // The path of the route.
	CanonicalPath string            // The canonical path of the route.
	Meta          map[string]string // The metadata of the route.
	Variables     map[string]string // The variables of the route.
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
func GetRoute(path string) *ActiveRoute {
	for _, route := range registeredRoutes {
		if route.Regexp.MatchString(path) {
			matched, variables := route.ParsedRoute.Match(path)
			if !matched {
				continue
			}
			return &ActiveRoute{
				Path:          path,
				CanonicalPath: route.ParsedRoute.CanonicalPath(),
				Meta:          route.Meta,
				Variables:     variables,
			}
		}
	}
	return nil
}

// GetRoute returns any routes that are children of the given path.
func GetRouteChildren(path string) []ActiveRoute {
	output := []ActiveRoute{}

	initialRoute := ActiveRoute{}
	if path != "" {
		matchedRoute := GetRoute(path)
		if matchedRoute == nil {
			return output
		}
		initialRoute = *matchedRoute
	}

	for _, route := range registeredRoutes {
		initialPath := initialRoute.CanonicalPath
		if initialPath == "/" {
			initialPath = ""
		}

		pathPrefix := initialPath + "/"
		if !strings.HasPrefix(route.ParsedRoute.CanonicalPath(), pathPrefix) || route.ParsedRoute.CanonicalPath() == initialRoute.CanonicalPath {
			continue
		}
		childRoute := ActiveRoute{
			Path:      route.Path,
			Meta:      route.Meta,
			Variables: map[string]string{},
		}
		for name, value := range initialRoute.Variables {
			childRoute.Variables[name] = value
		}
		var complete bool
		childRoute.Path, complete = route.ParsedRoute.ApplyVariables(childRoute.Variables)
		if !complete {
			continue
		}
		output = append(output, childRoute)
	}
	return output
}

// GetAllRoutes returns the list of all registered routes.
//
// Deprecated: This is probably not what you want.  Use [GetStaticRoutes] instead.
func GetAllRoutes() []ActiveRoute {
	routes := []ActiveRoute{}
	for _, route := range registeredRoutes {
		routes = append(routes, ActiveRoute{
			Path:          route.Path,
			CanonicalPath: route.ParsedRoute.CanonicalPath(),
			Meta:          route.Meta,
			Variables:     nil, // We will not have any variables for all routes without any context.
		})
	}
	return routes
}

// GetStaticRoutes returns the list of all static routes.
func GetStaticRoutes() []ActiveRoute {
	routes := []ActiveRoute{}
	for _, route := range registeredRoutes {
		if route.ParsedRoute.HasVariables() {
			continue
		}
		routes = append(routes, ActiveRoute{
			Path:          route.Path,
			CanonicalPath: route.ParsedRoute.CanonicalPath(),
			Meta:          route.Meta,
			Variables:     nil, // We will not have any variables for static routes.
		})
	}
	return routes
}

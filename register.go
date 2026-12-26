package router

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/go-app-blazar/router/route"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

// Route is a route that can be applied to the application.
//
// This is analogous to a Vue router route.
type Route struct {
	Path          string                                             // The path of the route.  This may optionally start with "/", and variables are of the form ":variable_name".
	PathVariables func(ctx app.Context, variables map[string]string) // A function that will be called with the current path variables; additional work can be done to set others.
	Layout        func() Layout                                      // A function that will be called to create the layout for the route.  If nil, then the parent layout will be used (if any).
	Component     func() app.Composer                                // A function that will be called to create the component for the route.
	Meta          map[string]string                                  // Metadata for the route.
	Children      []Route                                            // Children routes (if any).
}

// internalRoute is a route that is used internally to flatten the routes.
type internalRoute struct {
	Path                   string
	PathVariablesFunctions []func(ctx app.Context, variables map[string]string)
	LayoutFunctions        []func() Layout
	ComponentFunctions     []func() app.Composer
	Meta                   map[string]string
}

// registeredRoute is a route that is has been registered with the router.
type registeredRoute struct {
	Path        string              // The path of the route.
	Regexp      *regexp.Regexp      // The compiled regular expression for the route.
	Component   func() app.Composer // The function that will be called to create the component for the route.
	Meta        map[string]string   // The metadata for the route.
	ParsedRoute route.Route         // The parsed route.
}

// registeredRoutes is the global list of registered routes.
var registeredRoutes []registeredRoute

// Register the various routes.
//
// If this returns an error, then no routes were actually registered.
func Register(ctx context.Context, routes ...Route) error {
	flatRoutes, err := flattenRoutes(ctx, internalRoute{}, routes...)
	if err != nil {
		return fmt.Errorf("could not flatten routes: %w", err)
	}

	pathMap := map[string]bool{}   // This keeps track of which paths have already been registered.
	regexpMap := map[string]bool{} // This keeps track of which regular expressions have already been registered.
	// Add in all of the routes that have already been registered.
	for _, registeredRoute := range registeredRoutes {
		pathMap[registeredRoute.ParsedRoute.CanonicalPath()] = true
		regexpMap[registeredRoute.Regexp.String()] = true
	}

	// Build the list of new routes to register.
	//
	// This way, we can detect any possible failures and conflicts before actually registering the routes.
	// If this returns an error, then no routes were actually registered.
	var newRegisteredRoutes []registeredRoute
	for _, r := range flatRoutes {
		parsedRoute, err := route.Parse(r.Path)
		if err != nil {
			return fmt.Errorf("could not parse route %q: %w", r.Path, err)
		}

		if pathMap[parsedRoute.CanonicalPath()] {
			return fmt.Errorf("route %q already registered (canonical path check)", r.Path)
		}

		compiledRegexp, err := regexp.Compile(parsedRoute.Regexp())
		if err != nil {
			return fmt.Errorf("could not compile route %q: %w", r.Path, err)
		}
		if debugRegister {
			slog.DebugContext(ctx, "Registering route.", "path", r.Path, "compiledRegexp", compiledRegexp.String())
		}

		if regexpMap[compiledRegexp.String()] {
			return fmt.Errorf("route %q already registered (regexp check)", r.Path)
		}

		newRegisteredRoute := registeredRoute{
			Path:   r.Path,
			Regexp: compiledRegexp,
			Component: func() app.Composer {
				if debugRegister {
					slog.DebugContext(ctx, "Register: func(): creating component for route.", "parsedRoute", parsedRoute)
				}

				wrapper := layoutWrapper{
					Layouts:                r.LayoutFunctions,
					Components:             r.ComponentFunctions,
					Meta:                   r.Meta,
					Route:                  *parsedRoute,
					PathVariablesFunctions: r.PathVariablesFunctions,
				}

				if debugRegister {
					slog.DebugContext(ctx, "Register: func()", "wrapper", fmt.Sprintf("%p", &wrapper), "Layouts", len(wrapper.Layouts), "Components", len(wrapper.Components))
				}
				return &wrapper
			},
			Meta:        r.Meta,
			ParsedRoute: *parsedRoute,
		}

		registeredRoutes = append(registeredRoutes, newRegisteredRoute)
		pathMap[parsedRoute.CanonicalPath()] = true
		regexpMap[compiledRegexp.String()] = true

		newRegisteredRoutes = append(newRegisteredRoutes, newRegisteredRoute)
	}

	// Actually register the new routes.
	for _, newRegisteredRoute := range newRegisteredRoutes {
		app.RouteWithRegexp(newRegisteredRoute.ParsedRoute.Regexp(), newRegisteredRoute.Component)
	}

	slices.SortFunc(registeredRoutes, func(a, b registeredRoute) int {
		// Ensure that all variable paths are sorted after any similar static paths.
		//
		// ":" is relatively early in ASCII (it's after the numbers but before the letters).
		// "~" is the second-to-last character in ASCII (just before "delete").
		return strings.Compare(strings.ReplaceAll(a.ParsedRoute.CanonicalPath(), "/:", "/~"), strings.ReplaceAll(b.ParsedRoute.CanonicalPath(), "/:", "/~"))
	})

	return nil
}

// flattenRoutes flattens a list of potentially nested routes.
func flattenRoutes(ctx context.Context, parentRoute internalRoute, routes ...Route) ([]internalRoute, error) {
	var output []internalRoute

	for _, route := range routes {
		newPath := "/" + strings.TrimLeft(strings.TrimRight(route.Path, "/"), "/")
		newRoute := internalRoute{
			Path:               strings.TrimRight(parentRoute.Path, "/"),
			LayoutFunctions:    []func() Layout{},
			ComponentFunctions: []func() app.Composer{},
			Meta:               map[string]string{},
		}
		if newPath != "" {
			newRoute.Path += "/" + strings.TrimLeft(newPath, "/")
		}
		if newRoute.Path != "/" {
			newRoute.Path = strings.TrimRight(newRoute.Path, "/")
		}
		newRoute.ComponentFunctions = append(newRoute.ComponentFunctions, parentRoute.ComponentFunctions...)
		newRoute.LayoutFunctions = append(newRoute.LayoutFunctions, parentRoute.LayoutFunctions...)
		newRoute.PathVariablesFunctions = append(newRoute.PathVariablesFunctions, parentRoute.PathVariablesFunctions...)
		for key, value := range parentRoute.Meta {
			newRoute.Meta[key] = value
		}
		if route.Layout != nil {
			newRoute.LayoutFunctions = append(newRoute.LayoutFunctions, route.Layout)
		}
		if route.Component != nil {
			newRoute.ComponentFunctions = append(newRoute.ComponentFunctions, route.Component)
		}
		newRoute.PathVariablesFunctions = append(newRoute.PathVariablesFunctions, route.PathVariables)
		for key, value := range route.Meta {
			newRoute.Meta[key] = value
		}
		/*
			if debugRegister {
				slog.DebugContext(ctx, "flattenRoutes", "parentRoute", parentRoute)
				slog.DebugContext(ctx, "flattenRoutes", "parentRoute.Path", parentRoute.Path, "route.Path", route.Path)
				slog.DebugContext(ctx, "flattenRoutes", "newRoute", newRoute)
			}
		*/

		flatRoutes, err := flattenRoutes(ctx, newRoute, route.Children...)
		if err != nil {
			return nil, err
		}
		// If this route has a component to render, then make sure that we add it.
		// If it was already added via one of the children, then don't worry about it.
		if route.Component != nil {
			thisRouteFound := false
			for _, route := range flatRoutes {
				if route.Path == parentRoute.Path {
					thisRouteFound = true
					break
				}
			}
			if !thisRouteFound {
				output = append(output, newRoute)
			}
		}
		output = append(output, flatRoutes...)
	}
	slices.SortFunc(output, func(a, b internalRoute) int {
		// Ensure that all variable paths are sorted after any similar static paths.
		//
		// ":" is relatively early in ASCII (it's after the numbers but before the letters).
		// "~" is the second-to-last character in ASCII (just before "delete").
		return strings.Compare(strings.ReplaceAll(a.Path, "/:", "/~"), strings.ReplaceAll(b.Path, "/:", "/~"))
	})

	return output, nil
}

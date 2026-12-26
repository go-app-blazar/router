package route

import (
	"fmt"
	"regexp"
	"strings"
)

// Route is a route.
//
// A route consists of a path, and that path may have variables in place of directories within it.
// Those variables must be prefixed with ":" (for example, "/item/:id").
type Route struct {
	path                        string         // This is the original path that was parsed.
	pathParts                   []string       // This is the path split into parts.
	pathPartsIndexToVariableMap map[int]string // This is a map of the index of the path part to the variable name.
}

// Parse a path into a fully-realized route.
func Parse(path string) (*Route, error) {
	r := &Route{
		path:                        path,
		pathParts:                   strings.Split(path, "/"),
		pathPartsIndexToVariableMap: map[int]string{},
	}
	for i, part := range r.pathParts {
		if strings.HasPrefix(part, ":") {
			variable := part[1:]
			if variable == "" {
				return nil, fmt.Errorf("invalid variable path: %s", part)
			}
			r.pathPartsIndexToVariableMap[i] = variable
		}
	}
	return r, nil
}

// String implements the fmt.Stringer interface.
func (r Route) String() string {
	return r.path
}

// CanonicalPath returns the canonical path for the route.
//
// This is the path with all variables replaced with a placeholder.
func (r Route) CanonicalPath() string {
	parts := []string{}
	variableCount := 0
	for i, part := range r.pathParts {
		if variableName := r.pathPartsIndexToVariableMap[i]; variableName != "" {
			variableCount++
			parts = append(parts, fmt.Sprintf(":%d", variableCount))
		} else {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "/")
}

// Match attempts to match a path to the route.
//
// If the path matches, then this will return true as well as a map of the variable names to their values.
// If the path does not match, then this will return false and a nil map.
func (r Route) Match(path string) (matched bool, variableMap map[string]string) {
	variableMap = map[string]string{}

	pathParts := strings.Split(path, "/")
	if len(pathParts) != len(r.pathParts) {
		return false, nil
	}

	for i, part := range pathParts {
		if variableName := r.pathPartsIndexToVariableMap[i]; variableName != "" {
			variableMap[variableName] = part
		} else {
			if part != r.pathParts[i] {
				return false, nil
			}
		}
	}

	return true, variableMap
}

// Regexp returns a regular expression that will match the route.
//
// This may be used to register the route with [github.com/maxence-charriere/go-app/v11/pkg/app.RouteWithRegexp].
func (r Route) Regexp() string {
	output := "^"
	for i, part := range r.pathParts {
		if i > 0 {
			output += "/"
		}
		if variableName := r.pathPartsIndexToVariableMap[i]; variableName != "" {
			output += "([^/]+)"
		} else {
			output += regexp.QuoteMeta(part)
		}
	}
	output += "$"
	return output
}

// HasVariables returns true if the route has variables.
func (r Route) HasVariables() bool {
	return len(r.pathPartsIndexToVariableMap) > 0
}

// ApplyVariables applies the given variables to the route and returns a new path.
//
// If the route is incomplete (if we need more variables), then this will return false, as well.
func (r Route) ApplyVariables(variables map[string]string) (newPath string, complete bool) {
	complete = true

	parts := []string{}
	for i, part := range r.pathParts {
		if variableName := r.pathPartsIndexToVariableMap[i]; variableName != "" {
			if variableValue, ok := variables[variableName]; ok {
				parts = append(parts, variableValue)
			} else {
				parts = append(parts, fmt.Sprintf(":%s", variableName))
				complete = false
			}
		} else {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "/"), complete
}

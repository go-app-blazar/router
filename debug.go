package router

import (
	"fmt"
	"strings"
)

const (
	DebugAll           = "all"    // Overall debugging for everything.
	DebugRouter        = "router" // Debugging for this package.
	DebugLayoutWrapper = "router.layoutwrapper"
	DebugRegister      = "router.register"
	DebugRouterView    = "router.routerview"
)

var (
	debugLayoutWrapper = false // debugLayoutWrapper toggles debug logging for LayoutWrapper.
	debugRegister      = false // debugRegister toggles debug logging for Register.
	debugRouterView    = false // debugRouterView toggles debug logging for RouterView.
)

func Debug(value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}

	parts := strings.Split(value, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Assume that we're debugging.
		debug := true

		if strings.HasPrefix(part, "-") {
			debug = false
			part = strings.TrimPrefix(part, "-")
		} else if strings.HasPrefix(part, "+") {
			debug = true
			part = strings.TrimPrefix(part, "+")
		}

		fmt.Printf("router.init: %s = %t\n", part, debug)

		switch part {
		case DebugAll, DebugRouter:
			debugLayoutWrapper = debug
			debugRegister = debug
			debugRouterView = debug
		case DebugLayoutWrapper:
			debugLayoutWrapper = debug
		case DebugRegister:
			debugRegister = debug
		case DebugRouterView:
			debugRouterView = debug
		}
	}
}

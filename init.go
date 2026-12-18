package router

import (
	"context"
	"log/slog"

	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func init() {
	if stringValue := app.Getenv("BLAZAR_DEBUG"); stringValue != "" {
		slog.DebugContext(context.Background(), "router.init.", "BLAZAR_DEBUG", stringValue)
		Debug(stringValue)
	}
}

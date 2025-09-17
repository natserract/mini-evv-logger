package logging

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/natserract/mini-evv-logger/pkg/environment"
	"github.com/natserract/mini-evv-logger/pkg/logger"
)

// LoggingMiddleware to log request and response details in JSON format
func LoggingMiddleware() app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		var (
			env = environment.ConfigAppEnv()
			log = logger.NewLogger("info", env)
		)

		// Log request details (request method, URL, and body)
		startTime := time.Now()

		// Process the request
		ctx.Next(c)

		// Log response details (response status code, duration, and body)
		duration := time.Since(startTime).Milliseconds()
		log.HttpInfo(ctx, fmt.Sprintf("%d ms", duration))

	}
}

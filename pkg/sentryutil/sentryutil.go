package sentryutil

import (
	"fmt"
	"maps"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/getsentry/sentry-go"
	"github.com/hertz-contrib/hertzsentry"
	"github.com/natserract/mini-evv-logger/pkg/constants"
	"github.com/natserract/mini-evv-logger/pkg/environment"
)

func InitSentry(
	dsn string,
	serverName string,
	env environment.Environment,
) {
	// Disable sentry on development
	if env.IsDevelopment() {
		return
	}

	if err := sentry.Init(sentry.ClientOptions{
		Dsn: dsn,
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			// sanitize data sent to sentry to reduce exposure of PII
			if event.Request != nil {
				event.Request.Cookies = ""
				event.Request.QueryString = ""
				event.Request.Headers = nil
				event.Request.Data = ""
			}
			return event
		},
		ServerName: serverName,
		Debug:      true,
		// Set TracesSampleRate to 1.0 to capture 100%
		// of transactions for performance monitoring.
		// We recommend adjusting this value in production,
		TracesSampleRate: 1.0,
		AttachStacktrace: true,
		EnableTracing:    true,
	}); err != nil {
		fmt.Printf("Sentry initialization failed: %v\n", err)
	}
}

// Error sends an error to Sentry.
func SentryError(err error) {
	if err == nil {
		return
	}
	sentry.CaptureException(err)
}

func SentryErrorWithExtras(err error, endpoint string, extras map[string]interface{}) {
	if err == nil {
		return
	}

	// Prepare the event to include extra details
	event := sentry.NewEvent()
	event.Message = err.Error()
	event.Extra = map[string]any{
		"endpoint": endpoint,
	}

	maps.Copy(event.Extra, extras)
	sentry.CaptureEvent(event)
}

// SentryErrorWithContext ErrorWithEcho sends an error with the Hertz of context information to the Sentry.
func SentryErrorWithContext(err error, c *app.RequestContext) {
	if err == nil || c == nil {
		return
	}

	if hub := hertzsentry.GetHubFromContext(c); hub != nil {
		hub.WithScope(func(scope *sentry.Scope) {
			var currentUserUid string
			if email := c.Value(constants.KeyCurrentUserUid); email != nil {
				if emailStr, ok := email.(string); ok {
					currentUserUid = emailStr
				}
			}

			if currentUserUid != "" {
				scope.SetUser(sentry.User{
					ID:        currentUserUid,
					IPAddress: safeString(c.ClientIP()),
				})
			}

			scope.SetExtras(map[string]any{
				"host":       safeString(string(c.Request.Host())),
				"ip":         safeString(c.ClientIP()),
				"uri":        safeString(c.URI().String()),
				"method":     safeString(string(c.Request.Method())),
				"user-agent": safeString(string(c.UserAgent())),
				"body":       safeBody(c),
			})

			scope.SetTag("endpoint", string(c.Path()))
			scope.SetTag("request-id", c.Response.Header.Get("Elev8-X-Requestid"))

			scope.SetFingerprint([]string{safeError(err)})
			hub.CaptureException(err)
		})
	}
}

// safeString ensures the value is non-nil and returns a default string if nil
func safeString(value string) string {
	if value == "" {
		return "unknown"
	}
	return value
}

// safeError ensures the error message is non-nil
func safeError(err error) string {
	if err == nil {
		return "unknown error"
	}
	return err.Error()
}

// safeBody extracts and safely returns the payload body
func safeBody(c *app.RequestContext) string {
	if c.Request.Body() == nil {
		return "empty body"
	}
	return string(c.Request.Body())
}

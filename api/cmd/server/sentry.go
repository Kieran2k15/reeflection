package main

// Error reporting to Sentry (sentry.io), turned on by SENTRY_DSN

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/getsentry/sentry-go"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
)

// Share of requests traced for performance in production. Everywhere else (ex. local) traces all of them
const productionTracesSampleRate = 0.1

// Starts Sentry. The returned function sends anything still queued, call it before exiting
func setupSentry(cfg config) (flush func(), err error) {

	tracesSampleRate := 1.0
	if cfg.SentryEnvironment == "production" {
		tracesSampleRate = productionTracesSampleRate
	}

	err = sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.SentryDSN,
		Environment:      cfg.SentryEnvironment,
		Release:          release(),
		EnableTracing:    true,
		TracesSampleRate: tracesSampleRate,
		SendDefaultPII:   false, // no cookies, auth headers or IP addresses
	})
	if err != nil {
		return nil, fmt.Errorf("sentry: %w", err)
	}

	return func() { sentry.Flush(2 * time.Second) }, nil
}

// The git commit the binary was built from, ex. reeflection@4d67f82a1b2c, or "" when unknown (ex. go run).
// go build records it in the binary. The web app uses the same name, so both show up under one release
func release() string {

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}

	var revision string
	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}

	if revision == "" {
		return ""
	}
	if len(revision) > 12 {
		revision = revision[:12]
	}

	// Built with uncommitted changes
	if modified {
		revision += "-dirty"
	}

	return "reeflection@" + revision
}

// Reports 500s that weren't panics (sentrygin reports those), ex. a handler that logs a database error and returns 500.
// Grouped in Sentry by route, ex. "500 on GET /dive/dives/:id"
func reportServerErrors(c *gin.Context) {

	c.Next()

	status := c.Writer.Status()
	if status < http.StatusInternalServerError {
		return
	}

	hub := sentrygin.GetHubFromContext(c)
	if hub == nil {
		return
	}

	hub.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("route", c.FullPath())

		// Handlers that call c.Error(err) send the real error, the rest just the route
		if len(c.Errors) > 0 {
			hub.CaptureException(c.Errors.Last().Err)
		} else {
			hub.CaptureMessage(fmt.Sprintf("%d on %s %s", status, c.Request.Method, c.FullPath()))
		}
	})
}

// Main Go package. Runs the rktube API
//
//	 Endpoints:
//
//		GET  /healthz				Health check
//		*** /auth/*					Google auth, handled by auth package.
//		*** /dive/*					Dive logs, handled by dive package
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// awsconfig, because this package already has its own config type
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/reeflection/internal/alerts"
	"github.com/Kieran2k15/reeflection/internal/auth"
	"github.com/Kieran2k15/reeflection/internal/cors"
	"github.com/Kieran2k15/reeflection/internal/db"
	"github.com/Kieran2k15/reeflection/internal/dive"
	"github.com/Kieran2k15/reeflection/internal/users"
)

func main() {

	if err := run(); err != nil {
		log.Fatalf("FATAL main %v", err)
	}
}

// Sets up the server from the config and serves until it stops
func run() error {

	// Create/verify server configuration
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	// Release mode in production if there's cert, debug mode locally
	if cfg.CertFile != "" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		log.Printf("DEBUG main running in debug mode")
		gin.SetMode(gin.DebugMode)
	}

	// Sentry setup
	if cfg.SentryDSN != "" {
		flush, err := setupSentry(cfg)
		if err != nil {
			return err
		}
		defer flush()
		log.Printf("INFO main Sentry on, environment %s, release %q", cfg.SentryEnvironment, release())
	}

	// Router setup. Uses logRequest logger instead of the one from gin.Default()
	r := gin.New()
	r.Use(gin.LoggerWithFormatter(logRequest), gin.Recovery())

	if cfg.SentryDSN != "" {
		r.Use(sentrygin.New(sentrygin.Options{Repanic: true}), reportServerErrors)
	}

	// Pass in the acceptable frontned URLs.
	// This tells gin to use CORS headers with these values
	// Enables cross-origin access to APIs
	r.Use(cors.New(cfg.FrontendURLs))

	// Server health endpoint
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Google sign-in, turned on by GOOGLE_CLIENT_ID (defined in deploy/rktube.service)
	if cfg.signInEnabled() {

		// Connects and creates any missing tables (internal/db/schema.sql)
		pool, err := db.Open(context.Background(), cfg.DatabaseURL)
		if err != nil {
			return fmt.Errorf("database setup failed: %w", err)
		}

		// Closes database connections when run returns
		defer pool.Close()

		// Sign up alert mail when someone new signs up (SIGNUP_TOPIC_ARN, defined in deploy/rktube.service)
		var onSignUp func(auth.User, string)

		if cfg.SignupTopicARN != "" {

			awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())

			if err != nil {
				return fmt.Errorf("AWS config failed: %w", err)
			}

			onSignUp = alerts.NewSignUps(sns.NewFromConfig(awsCfg), cfg.SignupTopicARN).NewUser
		}

		// Pass everything to the auth package
		a, err := auth.New(auth.Config{
			BaseURL:            cfg.BaseURL,
			GoogleClientID:     cfg.GoogleClientID,
			GoogleClientSecret: cfg.GoogleClientSecret,
			SessionKey:         cfg.SessionKey,
			Users:              users.NewStore(pool), // Wrapper around db w/ users table, passed into auth
			Frontends:          cfg.FrontendURLs,
			Admins:             cfg.AdminUserIDs,
			OnSignUp:           onSignUp,
		})

		if err != nil {
			return fmt.Errorf("auth setup failed: %w", err)
		}

		// Handle auth stuff in the auth package from here
		a.Register(r.Group("/auth"))

		// Dive APIs (/dive/*), turned on by DIVE_BUCKET (defined in deploy/rktube.service).
		// Also needs sign-in, so it's set up inside this block.
		if cfg.diveEnabled() {

			// AWS credentials: the server's IAM role on EC2, your AWS_PROFILE locally
			awsCfg, err := awsconfig.LoadDefaultConfig(context.Background())
			if err != nil {
				return fmt.Errorf("AWS config failed: %w", err)
			}

			// Dive log files go to S3, everything under /dive needs a signed-in user
			client := s3.NewFromConfig(awsCfg)
			fileStore := dive.NewS3Store(client, cfg.DiveBucket)
			diveStore := dive.NewPostgresStore(pool)

			// AI reflections on dives, and reading logbook photos

			var reflectionGenerator dive.ReflectionGenerator
			var logbookScanner dive.LogbookScanner

			if cfg.AnthropicAPIKey != "" {
				claude := dive.NewClaudeClient(cfg.AnthropicAPIKey)
				reflectionGenerator, logbookScanner = claude, claude
			} else {
				log.Printf("WARNING main ANTHROPIC_API_KEY env var not available, AI reflections and logbook scanning disabled")
			}

			// Dive package handles /dive endpoints
			diveHandler := dive.New(fileStore, diveStore, reflectionGenerator, logbookScanner, cfg.GoogleMapsJavascriptKey)

			diveHandler.Register(r.Group("/dive"), a.RequireUser(), a.ResolveOwner())

		} else {
			log.Printf("WARNING main DIVE_BUCKET env var not available, dive APIs disabled")
		}

	} else {
		log.Printf("WARNING main GOOGLE_CLIENT_ID env var not available, Google sign-in APIs disabled")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Use HTTPS when a certificate is configured
	if cfg.CertFile != "" {
		log.Printf("INFO main listening (TLS) on :%s", cfg.Port)
		err = srv.ListenAndServeTLS(cfg.CertFile, cfg.KeyFile)
	} else {
		log.Printf("INFO main listening on :%s", cfg.Port)
		err = srv.ListenAndServe()
	}

	return fmt.Errorf("server stopped: %w", err)
}

// Strips query string from request string.
// Query strings can carry secrets
func logRequest(p gin.LogFormatterParams) string {
	return fmt.Sprintf("[GIN] %v | %3d | %13v | %15s | %-7s %q\n%s",
		p.TimeStamp.Format("2006/01/02 - 15:04:05"),
		p.StatusCode,
		p.Latency,
		p.ClientIP,
		p.Method,
		p.Request.URL.Path, // avoids query string
		p.ErrorMessage,
	)
}

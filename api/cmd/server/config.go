package main

// Server settings, read from environment variables.
//
// On the server they come from deploy/rktube.service and /etc/rktube/secrets.env (written by deploy.sh).
// Locally they come from scripts/run_local.sh, or nothing at all for a plain HTTP server.

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
)

type config struct {
	Port     string // PORT, default 8080
	CertFile string // TLS_CERT_FILE, serves HTTPS when set, plain HTTP otherwise
	KeyFile  string // TLS_KEY_FILE, must be set together with TLS_CERT_FILE
	BaseURL  string // BASE_URL, public address of the API, default http://localhost:<port>

	// Sign-in. Turned on by GOOGLE_CLIENT_ID, and then everything below is required.
	GoogleClientID          string // GOOGLE_CLIENT_ID, from rktube.service
	GoogleClientSecret      string // GOOGLE_CLIENT_SECRET, from Parameter Store
	GoogleMapsJavascriptKey string // GOOGLE_MAPS_JAVASCRIPT_API_KEY, from Parameter Store
	AnthropicAPIKey         string // ANTHROPIC_API_KEY, from Parameter Store
	SessionKey              []byte // SESSION_KEY, base64, at least 32 bytes once decoded, from Parameter Store
	DatabaseURL             string // DATABASE_URL, e.g. postgres:///rktube locally

	// Frontends sign-in can send the browser back to (ex https://reeflection.ai)
	FrontendURLs []string // FRONTEND_URLS

	// List of admin user IDs
	AdminUserIDs []string // ADMIN_USER_IDS

	// Dive APIs (/dive/*). Turned on by DIVE_BUCKET (coming from rktube.service)
	DiveBucket string // DIVE_BUCKET, S3 bucket for the original uploaded files

	// For Sign-up SNS alerts
	SignupTopicARN string // SIGNUP_TOPIC_ARN, from rktube.service

	// Sentry environment variables
	SentryDSN         string // SENTRY_DSN from Parameter Store
	SentryEnvironment string // SENTRY_ENVIRONMENT
}

// Sign-in (and the database it needs) is only set up when a Google client ID is configured
func (c config) signInEnabled() bool {
	return c.GoogleClientID != ""
}

// The dive APIs are only set up when their S3 bucket is configured
func (c config) diveEnabled() bool {
	return c.DiveBucket != ""
}

// Reads the settings and checks them, reporting every problem at once instead of one per restart.
// getenv is os.Getenv in main, and a fake in tests.
func loadConfig(getenv func(string) string) (config, error) {

	cfg := config{
		Port:                    getenv("PORT"),
		CertFile:                getenv("TLS_CERT_FILE"),
		KeyFile:                 getenv("TLS_KEY_FILE"),
		BaseURL:                 getenv("BASE_URL"),
		GoogleClientID:          getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:      getenv("GOOGLE_CLIENT_SECRET"),
		GoogleMapsJavascriptKey: getenv("GOOGLE_MAPS_JAVASCRIPT_API_KEY"),
		AnthropicAPIKey:         getenv("ANTHROPIC_API_KEY"),
		DatabaseURL:             getenv("DATABASE_URL"),
		DiveBucket:              getenv("DIVE_BUCKET"),
		SignupTopicARN:          getenv("SIGNUP_TOPIC_ARN"),
		SentryDSN:               getenv("SENTRY_DSN"),
		SentryEnvironment:       getenv("SENTRY_ENVIRONMENT"),
	}

	// Defaults
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:" + cfg.Port
	}
	if cfg.SentryEnvironment == "" {
		cfg.SentryEnvironment = "local"
	}

	// Everything wrong with the settings, reported together at the end
	var problems []string

	// HTTPS needs both the certificate and its key
	if (cfg.CertFile == "") != (cfg.KeyFile == "") {
		problems = append(problems, "TLS_CERT_FILE and TLS_KEY_FILE must be set together")
	}

	if cfg.signInEnabled() {

		if cfg.GoogleClientSecret == "" {
			problems = append(problems, "GOOGLE_CLIENT_SECRET is required for sign-in")
		}

		if cfg.DatabaseURL == "" {
			problems = append(problems, "DATABASE_URL is required for sign-in")
		}

		// Session key is stored base64 encoded, the decoded bytes are the actual key
		if key := getenv("SESSION_KEY"); key == "" {
			problems = append(problems, "SESSION_KEY is required for sign-in")
		} else if decoded, err := base64.StdEncoding.DecodeString(key); err != nil {
			problems = append(problems, "SESSION_KEY must be base64")
		} else if len(decoded) < 32 {
			problems = append(problems, "SESSION_KEY must be at least 32 bytes")
		} else {
			cfg.SessionKey = decoded
		}
	}

	// Get frontend URLs from environment variable
	for _, f := range strings.Split(getenv("FRONTEND_URLS"), ",") {

		f = strings.TrimSuffix(strings.TrimSpace(f), "/")
		if f == "" {
			continue
		}

		u, err := url.Parse(f)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.User != nil {
			problems = append(problems, fmt.Sprintf("FRONTEND_URLS: %q should look like https://reeflection.ai", f))
			continue
		}

		cfg.FrontendURLs = append(cfg.FrontendURLs, f)
	}

	// Admin list, defined in rktube.service
	for _, id := range strings.Split(getenv("ADMIN_USER_IDS"), ",") {

		id = strings.ToLower(strings.TrimSpace(id))
		if id == "" {
			continue
		}

		cfg.AdminUserIDs = append(cfg.AdminUserIDs, id)
	}

	// Dive data belongs to a user, so the dive APIs need sign-in turned on
	if cfg.diveEnabled() && !cfg.signInEnabled() {
		problems = append(problems, "DIVE_BUCKET needs sign-in (GOOGLE_CLIENT_ID)")
	}

	if cfg.SignupTopicARN != "" && !isTopicARN(cfg.SignupTopicARN) {
		problems = append(problems, fmt.Sprintf("SIGNUP_TOPIC_ARN: %q should be a topic's ARN, like arn:aws:sns:us-west-2:123456789012:reeflection-signups", cfg.SignupTopicARN))
	}

	if len(problems) > 0 {
		return config{}, errors.New(strings.Join(problems, "; "))
	}

	return cfg, nil
}

// Whether s is an SNS topic's ARN (arn:aws:sns:<region>:<account>:<topic>) with every part filled in.
// A subscription ARN adds its ID after the topic name (":5406bc82-..."), so it isn't one
func isTopicARN(s string) bool {
	a, err := arn.Parse(s)
	return err == nil && a.Service == "sns" && a.Region != "" && a.AccountID != "" && a.Resource != "" && !strings.Contains(a.Resource, ":")
}

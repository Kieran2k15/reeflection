package main

import (
	"slices"
	"strings"
	"testing"
)

// A valid session key: 32 bytes, base64 encoded
const testSessionKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="

// Settings for a server with sign-in turned on, tests change one thing at a time
func signInEnv() map[string]string {
	return map[string]string{
		"GOOGLE_CLIENT_ID":     "client-id",
		"GOOGLE_CLIENT_SECRET": "client-secret",
		"SESSION_KEY":          testSessionKey,
		"DATABASE_URL":         "postgres:///rktube",
	}
}

// Turns a map into a getenv function, missing keys read as ""
func getenvFrom(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

// No settings at all is valid: plain HTTP on 8080, sign-in off
func TestLoadConfigDefaults(t *testing.T) {

	cfg, err := loadConfig(getenvFrom(nil))
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Port != "8080" || cfg.BaseURL != "http://localhost:8080" || cfg.signInEnabled() || cfg.SentryDSN != "" || cfg.SentryEnvironment != "local" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

// Full sign-in settings load, and the session key is decoded
func TestLoadConfigSignIn(t *testing.T) {

	cfg, err := loadConfig(getenvFrom(signInEnv()))
	if err != nil {
		t.Fatal(err)
	}

	if !cfg.signInEnabled() || len(cfg.SessionKey) != 32 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

// FRONTEND_URLS is a comma separated list, spaces and a trailing / are fine
func TestLoadConfigFrontends(t *testing.T) {

	env := signInEnv()
	env["FRONTEND_URLS"] = "https://dive.rktube.io/, http://localhost:5173"

	cfg, err := loadConfig(getenvFrom(env))
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"https://dive.rktube.io", "http://localhost:5173"}
	if !slices.Equal(cfg.FrontendURLs, want) {
		t.Fatalf("got %q, want %q", cfg.FrontendURLs, want)
	}
}

// Each broken setting is reported, by name
func TestLoadConfigErrors(t *testing.T) {

	tests := []struct {
		name    string
		change  map[string]string // applied on top of signInEnv(), "" removes a setting
		wantErr string
	}{
		{"missing client secret", map[string]string{"GOOGLE_CLIENT_SECRET": ""}, "GOOGLE_CLIENT_SECRET is required"},
		{"missing database", map[string]string{"DATABASE_URL": ""}, "DATABASE_URL is required"},
		{"missing session key", map[string]string{"SESSION_KEY": ""}, "SESSION_KEY is required"},
		{"session key not base64", map[string]string{"SESSION_KEY": "not base64!"}, "SESSION_KEY must be base64"},
		{"session key too short", map[string]string{"SESSION_KEY": "c2hvcnQ="}, "at least 32 bytes"},
		{"cert without key", map[string]string{"TLS_CERT_FILE": "cert.pem"}, "must be set together"},
		{"dive without sign-in", map[string]string{"GOOGLE_CLIENT_ID": "", "DIVE_BUCKET": "bucket"}, "DIVE_BUCKET needs sign-in"},
		{"frontend with a path", map[string]string{"FRONTEND_URLS": "https://dive.rktube.io/app"}, "FRONTEND_URLS"},
		{"frontend without scheme", map[string]string{"FRONTEND_URLS": "dive.rktube.io"}, "FRONTEND_URLS"},
		{"signup topic not an ARN", map[string]string{"SIGNUP_TOPIC_ARN": "reeflection-signups"}, "SIGNUP_TOPIC_ARN"},
		{"signup topic ARN with empty parts", map[string]string{"SIGNUP_TOPIC_ARN": "arn:aws:sns:::"}, "SIGNUP_TOPIC_ARN"},
		{"signup topic ARN without account", map[string]string{"SIGNUP_TOPIC_ARN": "arn:aws:sns:us-west-2::reeflection-signups"}, "SIGNUP_TOPIC_ARN"},
		{"signup topic ARN of another service", map[string]string{"SIGNUP_TOPIC_ARN": "arn:aws:sqs:us-west-2:123456789012:reeflection-signups"}, "SIGNUP_TOPIC_ARN"},
		{"signup subscription ARN", map[string]string{"SIGNUP_TOPIC_ARN": "arn:aws:sns:us-west-2:123456789012:reeflection-signups:5406bc82-118b-4407-a031-f7be97fc1dc4"}, "SIGNUP_TOPIC_ARN"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			env := signInEnv()
			for k, v := range tt.change {
				env[k] = v
			}

			_, err := loadConfig(getenvFrom(env))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("got error %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

// Several problems are all reported in one error, not just the first
func TestLoadConfigReportsAllProblems(t *testing.T) {

	_, err := loadConfig(getenvFrom(map[string]string{"GOOGLE_CLIENT_ID": "client-id"}))
	if err == nil {
		t.Fatal("expected an error")
	}

	for _, want := range []string{"GOOGLE_CLIENT_SECRET", "DATABASE_URL", "SESSION_KEY"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q doesn't mention %s", err, want)
		}
	}
}

// ADMIN_USER_IDS is a comma separated list of user IDs. Spaces and capitals are fine
func TestLoadConfigAdmins(t *testing.T) {

	env := signInEnv()
	env["ADMIN_USER_IDS"] = "2AD4B2E2-D15F-4798-AC34-D44518BD471F, 00000000-0000-0000-5afe-00000000dec0,"

	cfg, err := loadConfig(getenvFrom(env))
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"2ad4b2e2-d15f-4798-ac34-d44518bd471f", "00000000-0000-0000-5afe-00000000dec0"}
	if !slices.Equal(cfg.AdminUserIDs, want) {
		t.Fatalf("got %v, want %v", cfg.AdminUserIDs, want)
	}
}

// A topic's ARN turns sign-up alerts on
func TestLoadConfigSignupTopic(t *testing.T) {

	env := signInEnv()
	env["SIGNUP_TOPIC_ARN"] = "arn:aws:sns:us-west-2:123456789012:reeflection-signups"

	cfg, err := loadConfig(getenvFrom(env))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SignupTopicARN != env["SIGNUP_TOPIC_ARN"] {
		t.Errorf("got %q", cfg.SignupTopicARN)
	}
}

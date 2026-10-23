// Main Go package. Runs the rktube API
//
//	 Endpoints:
//
//		GET  /healthz				Health check
//		*** /auth/*					Google auth, handled by auth package.
package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Kieran2k15/rktube/internal/auth"
	"github.com/Kieran2k15/rktube/internal/db"
	"github.com/Kieran2k15/rktube/internal/users"
)

func main() {

	// Get environment variables.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// path comes from rktube.service, content stored in parameter store
	certFile := os.Getenv("TLS_CERT_FILE")
	keyFile := os.Getenv("TLS_KEY_FILE")

	// Set logging mode based on presence of cert
	if certFile != "" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		log.Printf("DEBUG main running in debug mode")
		gin.SetMode(gin.DebugMode)
	}

	// Router setup. Uses logRequest logger instead of the one from gin.Default()
	r := gin.New()
	r.Use(gin.LoggerWithFormatter(logRequest), gin.Recovery())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Google sign-in.
	// GOOGLE_CLIENT_ID defined in deploy/rktube.service
	if clientID := os.Getenv("GOOGLE_CLIENT_ID"); clientID != "" {

		// AKA https://api.rktube.io or http://localhost:8080
		baseURL := os.Getenv("BASE_URL")
		if baseURL == "" {
			baseURL = "http://localhost:" + port
		}

		// Fetch session key (from environment variables) and validate
		// Session key is initially generated in scripts/setup.sh
		// Stored in parameter store
		sessionKey, err := base64.StdEncoding.DecodeString(os.Getenv("SESSION_KEY"))
		if err != nil {
			log.Fatalf("FATAL main invalid SESSION_KEY format, must be base64: %v", err)
		}

		// Database, holds users and their login methods.
		// postgres:///rktube locally, built by deploy.sh on the server.
		dbURL := os.Getenv("DATABASE_URL")
		if dbURL == "" {
			log.Fatalf("FATAL main DATABASE_URL env var required for sign-in")
		}

		// Connects and creates any missing tables (internal/db/schema.sql)
		pool, err := db.Open(context.Background(), dbURL)
		if err != nil {
			log.Fatalf("FATAL main database setup failed: %v", err)
		}

		// Pass everything to the auth package
		a, err := auth.New(auth.Config{
			BaseURL:            baseURL,
			GoogleClientID:     clientID,
			GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
			SessionKey:         sessionKey,
			Users:              users.NewStore(pool), // Wrapper around db w/ users table, passed into auth
		})

		if err != nil {
			log.Fatalf("FATAL main auth setup failed: %v", err)
		}

		// Handle auth stuff in the auth package from here
		a.Register(r.Group("/auth"))

	} else {
		log.Printf("WARNING main GOOGLE_CLIENT_ID env var not available, Google sign-in APIs disabled")
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Use HTTPS when a certificate is configured
	if certFile != "" {
		log.Printf("INFO main listening (TLS) on :%s", port)
		log.Fatalf("FATAL main server stopped: %v", srv.ListenAndServeTLS(certFile, keyFile))
	}

	// HTTP otherwise (local debug)
	log.Printf("INFO main listening on :%s", port)
	log.Fatalf("FATAL main server stopped: %v", srv.ListenAndServe())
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

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"message": "hi"})
	})
	
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})

	// HTTPS, only when a certificate is configured (on the server, not in local dev)
	if certFile := os.Getenv("TLS_CERT_FILE"); certFile != "" {

		keyFile := os.Getenv("TLS_KEY_FILE")

		tlsPort := os.Getenv("TLS_PORT")
		if tlsPort == "" {
			tlsPort = "443"
		}

		// Runs alongside the plain HTTP listener below
		go func() {
			log.Printf("listening (TLS) on :%s", tlsPort)
			log.Fatal(http.ListenAndServeTLS(":"+tlsPort, certFile, keyFile, mux))
		}()
	}

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

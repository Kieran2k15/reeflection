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

	// HTTPS when a certificate is configured (on the server)
	if certFile := os.Getenv("TLS_CERT_FILE"); certFile != "" {

		keyFile := os.Getenv("TLS_KEY_FILE")

		log.Printf("listening (TLS) on :%s", port)
		log.Fatal(http.ListenAndServeTLS(":"+port, certFile, keyFile, mux))
	}

	// Plain HTTP otherwise (local dev)
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

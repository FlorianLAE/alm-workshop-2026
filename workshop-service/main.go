package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
)

// writeJSON writes v as a JSON response and logs it when that fails
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("Writing the response failed", "error", err)
	}
}

func defaultHandler(w http.ResponseWriter, r *http.Request) {
	greeting := map[string]string{
		"message": "Welcome to the ALM Workshop!",
	}

	writeJSON(w, http.StatusOK, greeting)
}

func main() {
	http.HandleFunc("/", defaultHandler)
	// Default endpoint that we can use for Kubernetes health checks
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, struct{ Status string }{Status: "OK"})
	})
	// Define the /workshop endpoint
	http.HandleFunc("/workshop", WorkshopHandler)

	// Start the server on port 3000
	slog.Info("Starting server on localhost:3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		slog.Error("Server stopped", "error", err)
		os.Exit(1)
	}
}

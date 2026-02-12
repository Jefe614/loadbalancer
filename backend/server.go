package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a port number")
	}

	port := os.Args[1]

	// Main handler - handles all requests
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Special case for health check
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			io.WriteString(w, "OK")
			return
		}

		// Simulate processing time
		time.Sleep(100 * time.Millisecond)

		// Simple response
		fmt.Fprintf(w, "Hello from backend server on port %s!\n", port)
		fmt.Fprintf(w, "Path: %s\n", r.URL.Path)
		fmt.Fprintf(w, "Method: %s\n", r.Method)
		fmt.Fprintf(w, "Time: %s\n", time.Now().Format(time.RFC3339))
	})

	log.Printf("🚀 Backend server starting on port %s", port)
	log.Printf("   Health check: http://localhost:%s/health", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

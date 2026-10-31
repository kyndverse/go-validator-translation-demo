package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/kyndverse/go-validator-translation/handlers"
)

func main() {
	// Setup HTTP server routes
	http.HandleFunc("/", handlers.IndexHandler)
	http.HandleFunc("/submit", handlers.SubmitHandler)
	http.HandleFunc("/success", handlers.SuccessHandler)

	// Start server on port 8080
	fmt.Println("Server starting on http://localhost:8080")

	// Log and handle server errors
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
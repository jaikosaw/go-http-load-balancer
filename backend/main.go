package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
)

type HealthResponse struct {
	State   string `json:"state"`
	Message string `json:"message"`
}

func main() {
	port := flag.Int("port", 9000, "Port to run the backend server")
	name := flag.String("name", "Server-1", "Server name")
	flag.Parse()

	// Root endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from %s running on port %d\n", *name, *port)
	})

	// Health endpoint
	http.HandleFunc("/_health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		resp := HealthResponse{
			State:   "healthy",
			Message: fmt.Sprintf("%s is healthy", *name),
		}

		json.NewEncoder(w).Encode(resp)
	})

	log.Printf("%s started on port %d\n", *name, *port)

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}

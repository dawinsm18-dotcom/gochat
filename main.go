package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {

	// Connect PostgreSQL
	dbPool, err := connectDB(context.Background())

	if err != nil {
		log.Fatal(err)
	}

	defer dbPool.Close()

	// Create the chat hub.
	hub := newHub(dbPool)

	// Start the hub in a separate goroutine.
	go hub.run()

	// Create an independent HTTP router.
	mux := http.NewServeMux()

	// Serve frontend files.
	mux.Handle("/", http.FileServer(http.Dir("./static")))

	// WebSocket endpoint.
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	// Read the port assigned by the hosting platform.
	port := os.Getenv("PORT")

	// Use 8080 during local development.
	if port == "" {
		port = "8080"
	}

	// Configure the HTTP server.
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("GoChat server running on port %s", port)

	// Start the server.
	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal("Server error: ", err)
	}
}

package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	hub := newHub()

	go hub.run()

	http.Handle("/", http.FileServer(http.Dir("./static")))

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	server := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("GoChat server running on port 8080")

	log.Fatal(server.ListenAndServe())
}

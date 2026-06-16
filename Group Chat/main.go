package main

import (
	"log"
	"net/http"
)

func main() {
	hub := NewHub()

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		handleWs(hub, w, r)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Server running at :8080")
	log.Println("ws endpoint: ws://localhost:8080/ws?username=NAME")

	log.Fatal(server.ListenAndServe())
}

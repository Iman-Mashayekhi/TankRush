package main

import (
	"log"
	"net/http"

	"tankrush/server/internal/game"
)

func main() {
	hub := game.NewHub()

	// Start the game server.
	go hub.Run()

	// Health check endpoint.
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("TankRush server is alive"))
	})

	// Multiplayer WebSocket endpoint.
	http.HandleFunc("/ws", hub.HandleWebSocket)

	log.Println("=================================")
	log.Println("        TankRush Server")
	log.Println("=================================")
	log.Println("HTTP:      http://localhost:8080")
	log.Println("WebSocket: ws://localhost:8080/ws")
	log.Println("Health:    http://localhost:8080/health")
	log.Println("=================================")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
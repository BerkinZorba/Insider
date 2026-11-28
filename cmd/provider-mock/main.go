package main

import (
	"crypto/rand"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /", acceptNotification)
	server := &http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func acceptNotification(w http.ResponseWriter, _ *http.Request) {
	response := struct {
		MessageID string    `json:"messageId"`
		Status    string    `json:"status"`
		Timestamp time.Time `json:"timestamp"`
	}{
		MessageID: rand.Text(),
		Status:    "accepted",
		Timestamp: time.Now().UTC(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write acceptance response: %v", err)
	}
}

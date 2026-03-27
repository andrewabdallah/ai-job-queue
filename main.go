package main

import (
	"encoding/json"
	"net/http"
)

type Job struct {
	Type string `json:"type"`
	User string `json:"user"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	var job Job

	// Decode request body
	err := json.NewDecoder(r.Body).Decode(&job)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Simple response
	w.Write([]byte("Job received: " + job.Type))
}

func main() {
	http.HandleFunc("/jobs", handler)

	println("Server running on http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}
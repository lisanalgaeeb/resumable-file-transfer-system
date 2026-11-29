
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Upload struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "running",
		"service": "Resumable File Transfer API",
	})
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var upload Upload

	if err := json.NewDecoder(r.Body).Decode(&upload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if upload.ID == "" || upload.Name == "" {
		http.Error(w, "Upload ID and file name are required", http.StatusBadRequest)
		return
	}

	upload.Status = "initialized"

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(upload)
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/uploads", uploadHandler)

	port := "8080"
	fmt.Println("File Transfer API running on port", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

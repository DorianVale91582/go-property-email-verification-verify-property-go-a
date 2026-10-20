package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		log.Fatal("INFRAI_API_KEY is required")
	}
	mailer := NewInfraiMailer(key, http.DefaultClient)
	store := NewSignupStore()
	h := NewSignupHandler(store, mailer, "http://localhost:8080")
	log.Println("property verification service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", h))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

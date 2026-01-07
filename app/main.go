package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/google/uuid"
)

type Item struct {
	ID string `json:"id"`
	Name string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

const collectionName = "items"

func main() {
	ctx := context.Background()
	projectID := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if projectID == "" {
		log.Fatal("GOOGLE_CLOU_PROJECT is not set")
	}

	client, err := firestore.NewClient(ctx, projectID)
	if err != nil {
		log.Fatalf("failed to create firestore client: %v", err)
	}
	defer client.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{
			"ok": true,
			"message": "hello from Go",
		})
	})

	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			createItem(w, r, client)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Listening on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":" +port, mux))
}

func createItem(w http.ResponseWriter, r *http.Request, client *firestore.Client) {
	ctx := r.Context()

	var body struct {
		Name string `json:"name"`
		Description string `json:"description"`
	}

	_ = json.NewDecoder(r.Body).Decode(&body)
	id := uuid.NewString()
	now := time.Now().UTC()

	item := Item{
		ID: id,
		Name: body.Name,
		Description: body.Description,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := client.Collection(collectionName).Doc(id).Set(ctx, item)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return 
	}

	writeJSON(w, 201, map[string]any{"item": item})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	"github.com/google/uuid"
	"google.golang.org/api/iterator"
)

// Item uses explicit firestore tags to enforce lowercase keys in the database
type Item struct {
	ID          string    `json:"id"          firestore:"id"`
	Name        string    `json:"name"        firestore:"name,omitempty"`
	Description string    `json:"description" firestore:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"   firestore:"createdAt,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt"   firestore:"updatedAt,omitempty"`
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
			"service": "crud-api-go",
			"routes": []string{
				"POST /items",
				"GET /items?limit=25",
				"GET /items/{id}",
				"PUT /items/{id}",
				"DELETE /items/{id}",
			},
		})
	})

	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			createItem(w, r, client)
		case http.MethodGet:
			listItems(w, r, client)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/items/")

		if id == "" {
			http.Error(w, "Missing id", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			getItem(w, r, client, id)
		case http.MethodPut:
			updateItem(w, r, client, id)
		case http.MethodDelete:
			deleteItem(w, r, client, id)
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

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"error": "invalid request body"})
		return
	}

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
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}

	writeJSON(w, 201, map[string]any{"item": item})
}

func listItems(w http.ResponseWriter, r *http.Request, client *firestore.Client) {
	ctx := r.Context()

	limit := 25
	if q := r.URL.Query().Get("limit"); q != "" {
		if v, err := strconv.Atoi(q); err == nil && v > 0 {
			if v > 100 {
				v = 100
			}
			limit = v
		}
	}

	iter := client.Collection(collectionName).Limit(limit).Documents(ctx)
	defer iter.Stop()

	items := make([]Item, 0, limit)

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}

		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}

		var item Item
		_ = doc.DataTo(&item)
		items = append(items, item)
	}

	writeJSON(w, 200, map[string]any{"items": items, "count": len(items)})
}

func getItem (w http.ResponseWriter, r *http.Request, client *firestore.Client, id string) {
	ctx := r.Context()

	doc, err := client.Collection(collectionName).Doc(id).Get(ctx)
	if err != nil || !doc.Exists() {
		writeJSON(w, 404, map[string]any{"error": "Not Found"})
		return
	}

	var item Item
	_ = doc.DataTo(&item)

	writeJSON(w, 200, map[string]any{"item": item})
}

func updateItem(w http.ResponseWriter, r *http.Request, client *firestore.Client, id string) {
	ctx := r.Context()

	var body struct {
		Name *string `json:"name"`
		Description *string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"error": "Invalid JSON"})
		return
	}
	
	updates := []firestore.Update{
		{Path: "updatedAt", Value: time.Now().UTC()},
	}

	if body.Name != nil {
		updates = append(updates, firestore.Update{Path: "name", Value: *body.Name})
	}

	if body.Description != nil {
		updates = append(updates, firestore.Update{Path: "description", Value: *body.Description})
	}

	_, err := client.Collection(collectionName).Doc(id).Update(ctx, updates)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}

	getItem(w, r, client, id)
}

func deleteItem(w http.ResponseWriter, r *http.Request, client *firestore.Client, id string) {
	ctx := r.Context()

	_, err := client.Collection(collectionName).Doc(id).Delete(ctx)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
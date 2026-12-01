package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type Note struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var (
	mu     sync.Mutex
	notes  = []Note{}
	nextID = 1
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func notesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
		case http.MethodGet:
			mu.Lock()
			defer mu.Unlock()
			json.NewEncoder(w).Encode(notes)

		case http.MethodPost:
			var incoming Note
			if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON body"})
				return
			}

			title := strings.TrimSpace(incoming.Title)
			if title == "" {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "title is required"})
				return
			}

			mu.Lock()
			created := Note{
				ID:    nextID,
				Title: title,
				Done:  incoming.Done,
			}
			nextID++
			notes = append(notes, created)
			mu.Unlock()

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(created)

		case http.MethodPatch:
			// receive the note to be updated
			// note must have an id, and the title and done fields are optional
			var incoming Note
			found := false

			if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON body"})
				return
			}

			if incoming.ID <= 0 {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid ID"})
				return
			}

			if strings.TrimSpace(incoming.Title) == "" {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "title cannot be empty"})
				return
			}

			mu.Lock()

			for idx, note := range notes {
				if note.ID == incoming.ID {
					if incoming.Title != "" {
						notes[idx].Title = incoming.Title
					}
					notes[idx].Done = incoming.Done

					found = true
				}
			}


			mu.Unlock()

			if !found {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"error": "Note not found"})
				return
			}

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"Updated": "Note updated successfully"})

		case http.MethodDelete:
			var incomingId struct {
				ID int `json:"id"`
			}
			
			if err := json.NewDecoder(r.Body).Decode(&incomingId); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON body"})
				return
			}

			noteId := incomingId.ID
			// id := strings.TrimSpace(incoming.Title)
			if noteId <= 0 {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
				return
			}

			if len(notes) == 0 {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"message": "No notes found"})
				return
			}

			mu.Lock()
			found := false

			for idx, note := range notes {
				if note.ID == noteId {
					notes = append(notes[:idx], notes[idx+1:]...)
					found = true
					break
				}
			}

			mu.Unlock()

			if !found {
				w.WriteHeader(http.StatusNotFound)
				json.NewEncoder(w).Encode(map[string]string{"error": "Note not found"})
			}

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]string{"Deleted": "Note deleted successfully"})
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "method not allowed"})
		}
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/notes", notesHandler)

	fmt.Println("Notes API running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
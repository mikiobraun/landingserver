package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	waitlistFile string
	mu           sync.Mutex
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	waitlistFile = os.Getenv("WAITLIST_FILE")
	if waitlistFile == "" {
		waitlistFile = "waitlist.log"
	}

	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "."
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/waitlist", handleWaitlist)
	mux.Handle("/", http.FileServer(http.Dir(staticDir)))

	addr := ":" + port
	log.Printf("Listening on %s (serving %s)", addr, staticDir)
	log.Fatal(http.ListenAndServe(addr, mux))
}

type waitlistRequest struct {
	Email string `json:"email"`
}

type waitlistResponse struct {
	Success bool   `json:"success,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func handleWaitlist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req waitlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, waitlistResponse{Error: "Invalid request body"})
		return
	}

	email := strings.TrimSpace(req.Email)
	if email == "" || !strings.Contains(email, "@") {
		writeJSON(w, http.StatusBadRequest, waitlistResponse{Error: "Invalid email"})
		return
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	line := fmt.Sprintf("%s\t%s\n", timestamp, email)

	mu.Lock()
	defer mu.Unlock()

	f, err := os.OpenFile(waitlistFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Failed to open waitlist file: %v", err)
		writeJSON(w, http.StatusInternalServerError, waitlistResponse{Error: "Server error"})
		return
	}
	defer f.Close()

	if _, err := f.WriteString(line); err != nil {
		log.Printf("Failed to write to waitlist file: %v", err)
		writeJSON(w, http.StatusInternalServerError, waitlistResponse{Error: "Server error"})
		return
	}

	writeJSON(w, http.StatusOK, waitlistResponse{Success: true, Message: "Thanks for signing up!"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

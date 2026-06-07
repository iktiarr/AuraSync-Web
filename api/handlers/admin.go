package handlers

import (
	"encoding/json"
	"net/http"

	"aurasync/db"
)

func GetStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var userCount, songCount int
	err := db.Pool.QueryRow(r.Context(), "SELECT COUNT(*) FROM users").Scan(&userCount)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	err = db.Pool.QueryRow(r.Context(), "SELECT COUNT(*) FROM songs").Scan(&songCount)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{
		"total_users": userCount,
		"total_songs": songCount,
	})
}

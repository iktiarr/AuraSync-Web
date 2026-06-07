package handlers

import (
	"encoding/json"
	"net/http"

	"aurasync/db"
	"aurasync/middleware"

	"github.com/jackc/pgx/v5"
)

func GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "Username required", http.StatusBadRequest)
		return
	}

	var id, avatarURL, bio string
	// COALESCE to handle null values
	err := db.Pool.QueryRow(r.Context(), "SELECT id, COALESCE(avatar_url, ''), COALESCE(bio, '') FROM users WHERE username = $1", username).Scan(&id, &avatarURL, &bio)
	if err == pgx.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	var followers, following int
	db.Pool.QueryRow(r.Context(), "SELECT COUNT(*) FROM user_connections WHERE following_id = $1", id).Scan(&followers)
	db.Pool.QueryRow(r.Context(), "SELECT COUNT(*) FROM user_connections WHERE follower_id = $1", id).Scan(&following)

	rows, _ := db.Pool.Query(r.Context(), "SELECT id, title, artist, COALESCE(audio_url, ''), COALESCE(cover_url, '') FROM songs WHERE uploaded_by = $1 ORDER BY created_at DESC", id)
	defer rows.Close()

	var songs []map[string]interface{}
	for rows.Next() {
		var songID, title, artist, audioURL, coverURL string
		rows.Scan(&songID, &title, &artist, &audioURL, &coverURL)
		songs = append(songs, map[string]interface{}{
			"id":        songID,
			"title":     title,
			"artist":    artist,
			"audio_url": audioURL,
			"cover_url": coverURL,
		})
	}

	if songs == nil {
		songs = make([]map[string]interface{}, 0)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         id,
		"username":   username,
		"avatar_url": avatarURL,
		"bio":        bio,
		"followers":  followers,
		"following":  following,
		"songs":      songs,
	})
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := r.Context().Value(middleware.UserContextKey).(*middleware.Claims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		AvatarURL string `json:"avatar_url"`
		Bio       string `json:"bio"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	_, err := db.Pool.Exec(r.Context(), "UPDATE users SET avatar_url = $1, bio = $2 WHERE id = $3", req.AvatarURL, req.Bio, claims.ID)
	if err != nil {
		http.Error(w, "Error updating profile", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func Follow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, _ := r.Context().Value(middleware.UserContextKey).(*middleware.Claims)
	
	var req struct {
		FollowingID string `json:"following_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	_, err := db.Pool.Exec(r.Context(), "INSERT INTO user_connections (follower_id, following_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", claims.ID, req.FollowingID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

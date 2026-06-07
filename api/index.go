package api

import (
	"log"
	"net/http"

	"aurasync/db"
	"aurasync/handlers"
	"aurasync/middleware"

	"github.com/joho/godotenv"
)

var mux *http.ServeMux

func init() {
	// Attempt to load .env file for local development
	_ = godotenv.Load("../.env")

	if err := db.InitDB(); err != nil {
		log.Printf("DB Init failed: %v", err)
	}

	mux = http.NewServeMux()

	// Public routes
	mux.HandleFunc("/api/auth/register", handlers.Register)
	mux.HandleFunc("/api/auth/login", handlers.Login)
	mux.HandleFunc("/api/users/profile", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetProfile(w, r)
		} else if r.Method == http.MethodPut {
			middleware.AuthMiddleware(http.HandlerFunc(handlers.UpdateProfile)).ServeHTTP(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/songs/feed", middleware.AuthMiddleware(handlers.Feed))
	mux.HandleFunc("/api/songs/upload", middleware.AuthMiddleware(handlers.UploadSong))
	mux.HandleFunc("/api/songs/stream", handlers.StreamSong) // Public route for <audio> element
	mux.HandleFunc("/api/users/follow", middleware.AuthMiddleware(handlers.Follow))

	// Admin routes
	mux.HandleFunc("/api/admin/stats", middleware.AdminMiddleware(handlers.GetStats))
}

// Handler is the entry point for Vercel
func Handler(w http.ResponseWriter, r *http.Request) {
	mux.ServeHTTP(w, r)
}

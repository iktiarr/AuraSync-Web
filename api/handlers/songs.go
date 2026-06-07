package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"aurasync/db"
	"aurasync/middleware"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func UploadSong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := r.Context().Value(middleware.UserContextKey).(*middleware.Claims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse multipart form (max 50MB)
	err := r.ParseMultipartForm(50 << 20)
	if err != nil {
		http.Error(w, "File too large or invalid form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	title := r.FormValue("title")
	artist := r.FormValue("artist")
	if title == "" {
		title = "Unknown Title"
	}
	if artist == "" {
		artist = "Unknown Artist"
	}

	// 1. Upload to Cloudflare R2
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("auto"),
	)
	if err != nil {
		http.Error(w, "AWS config error", http.StatusInternalServerError)
		return
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(os.Getenv("R2_ENDPOINT"))
		o.UsePathStyle = true
	})

	filename := fmt.Sprintf("%d-%s", time.Now().Unix(), header.Filename)
	bucketName := os.Getenv("R2_BUCKET_NAME")

	_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(filename),
		Body:        file,
		ContentType: aws.String(header.Header.Get("Content-Type")),
	})

	if err != nil {
		http.Error(w, "Failed to upload to R2: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Save the stream endpoint URL instead of the private R2 endpoint
	audioUrl := fmt.Sprintf("/api/songs/stream?file=%s", filename)
	
	// 2. Save metadata to DB
	var id string
	err = db.Pool.QueryRow(r.Context(),
		"INSERT INTO songs (title, artist, album, audio_url, cover_url, uploaded_by) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id",
		title, artist, "", audioUrl, "", claims.ID).Scan(&id)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"id": id, "status": "success"})
}

func Feed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Pool.Query(r.Context(), `
		SELECT s.id, s.title, s.artist, s.album, s.audio_url, s.cover_url, u.username
		FROM songs s
		JOIN users u ON s.uploaded_by = u.id
		WHERE s.is_public = true
		ORDER BY s.created_at DESC LIMIT 50
	`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var songs []map[string]interface{}
	for rows.Next() {
		var id, title, artist, album, audio_url, cover_url, username string
		if err := rows.Scan(&id, &title, &artist, &album, &audio_url, &cover_url, &username); err != nil {
			continue
		}
		songs = append(songs, map[string]interface{}{
			"id": id, "title": title, "artist": artist, "album": album, 
			"audio_url": audio_url, "cover_url": cover_url, "uploaded_by": username,
		})
	}
	
	if songs == nil {
		songs = []map[string]interface{}{}
	}

	json.NewEncoder(w).Encode(songs)
}

func StreamSong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	filename := r.URL.Query().Get("file")
	if filename == "" {
		http.Error(w, "File required", http.StatusBadRequest)
		return
	}

	// Extract just the filename if a full URL was accidentally passed
	if strings.Contains(filename, "/") {
		parts := strings.Split(filename, "/")
		filename = parts[len(parts)-1]
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("auto"),
	)
	if err != nil {
		http.Error(w, "AWS config error", http.StatusInternalServerError)
		return
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(os.Getenv("R2_ENDPOINT"))
		o.UsePathStyle = true
	})

	out, err := client.GetObject(context.TODO(), &s3.GetObjectInput{
		Bucket: aws.String(os.Getenv("R2_BUCKET_NAME")),
		Key:    aws.String(filename),
	})

	if err != nil {
		http.Error(w, "File not found in storage", http.StatusNotFound)
		return
	}
	defer out.Body.Close()

	bodyBytes, err := io.ReadAll(out.Body)
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	if out.ContentType != nil {
		w.Header().Set("Content-Type", *out.ContentType)
	} else {
		w.Header().Set("Content-Type", "audio/mpeg")
	}

	// ServeContent handles Range requests, Content-Length, and proper audio streaming for all browsers
	http.ServeContent(w, r, filename, *out.LastModified, bytes.NewReader(bodyBytes))
}

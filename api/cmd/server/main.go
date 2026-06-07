package main

import (
	"log"
	"net/http"

	"aurasync"
)

func main() {
	log.Println("Starting local development server on http://localhost:8080")
	log.Println("Proxying /api routes from Vite...")

	http.HandleFunc("/api/", api.Handler)

	log.Fatal(http.ListenAndServe(":8080", nil))
}

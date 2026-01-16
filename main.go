package main

import (
	"log"
	"net/http"

	"github.com/krishna-kolasani/dhriti/handlers"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", handlers.HomePageHandler)

	log.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

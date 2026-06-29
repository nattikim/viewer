package main

import (
	"cars-viewer/internal/server"
	"log"
	"net/http"
)

func main() {
	s, err := server.NewServer()
	if err != nil {
		log.Fatal("Failed to initialize server:", err)
	}

	err = s.LoadCache()
	if err != nil {
		log.Fatal("Failed to load data:", err)
	}

	go s.UpdateCache()

	log.Println("Server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", s.Router()))
}

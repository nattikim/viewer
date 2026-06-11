package main

import (
	"cars-viewer/internal/server"
	"log"
	"net/http"
)

func main() {
	s := server.NewServer()
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.HandleRequest)
	mux.Handle("GET /static/", http.FileServer(http.Dir("internal/ui")))

	log.Println("Server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

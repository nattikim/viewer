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

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", s.HandleHome)
	// mux.HandleFunc("GET /fav", s.HandleFav)

	mux.HandleFunc("GET /cars", s.HandleCars)
	mux.HandleFunc("GET /cars/{id}", s.HandleCar)

	// NEW: Add the comparison route here
	mux.HandleFunc("GET /compare", s.HandleCompare)

	// mux.HandleFunc("GET /brands/", s.HandleBrands)
	// mux.HandleFunc("GET /brands/{id}", s.HandleBrand)

	// mux.HandleFunc("GET /categories/", s.HandleCategories)
	// mux.HandleFunc("GET /categories/{id}", s.HandleCategory)

	mux.Handle("GET /static/", http.FileServer(http.Dir("internal/ui")))

	log.Println("Server is running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

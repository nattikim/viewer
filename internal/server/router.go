package server

import (
	"net/http"
)

// Routes registers all the HTTP endpoints for the application and returns the ServeMux.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", s.HandleHome)
	mux.HandleFunc("GET /cars", s.HandleCars)
	mux.HandleFunc("GET /cars/{id}", s.HandleCar)
	mux.HandleFunc("GET /compare", s.HandleCompare)
	mux.HandleFunc("GET /favorites", s.HandleFavorites)

	// Serve static files
	mux.Handle("GET /static/", http.FileServer(http.Dir("internal/ui")))

	return mux
}

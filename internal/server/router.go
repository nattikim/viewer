package server

import (
	"log"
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

	return s.recoverMiddleware(mux)
}

// recoverMiddleware catches a panic and serves 500 error page
func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Println("CRITICAL PANIC RECOVERED:", err)
				w.WriteHeader(http.StatusInternalServerError)
				s.template["error500"].ExecuteTemplate(w, "layout", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

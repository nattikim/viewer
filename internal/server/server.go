package server

import (
	"log"
	"net/http"
)

type Server struct {
	StatusCode int
}

func NewServer() *Server {
	return &Server{StatusCode: http.StatusOK}
}

func (s *Server) HandleRequest(w http.ResponseWriter, r *http.Request) {
	log.Printf("Request: %s %s\n", r.Method, r.URL)
}

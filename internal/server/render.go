package server

import (
	"bytes"
	"cars-viewer/internal/data"
	"log"
	"net/http"
)

func (s *Server) RenderPage(w http.ResponseWriter, name string, p data.Page) {
	var buffer bytes.Buffer

	if err := s.template[name].ExecuteTemplate(&buffer, "layout", p); err != nil {
		log.Println("Failed to render page", err)
		http.Error(w, "Internal Server Error: failed to render page", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(p.Status())
	if _, err := buffer.WriteTo(w); err != nil {
		log.Println("Failed to write response", err)
		http.Error(w, "Internal Server Error: failed to write response", http.StatusInternalServerError)
	}
}

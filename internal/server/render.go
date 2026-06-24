package server

import (
	"bytes"
	"cars-viewer/internal/data"
	"net/http"
)

func (s *Server) RenderPage(w http.ResponseWriter, name string, p data.Page) {
	var buffer bytes.Buffer

	if err := s.template[name].ExecuteTemplate(&buffer, "layout", p); err != nil {
		http.Error(w, "Internal Server Error: failed to render page", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(p.Status())
	if _, err := buffer.WriteTo(w); err != nil {
		http.Error(w, "Internal Server Error: failed to write response", http.StatusInternalServerError)
	}
}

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
		w.WriteHeader(http.StatusInternalServerError)
		s.template["error500"].ExecuteTemplate(w, "layout", nil)
		return
	}

	w.WriteHeader(p.Status())
	if _, err := buffer.WriteTo(w); err != nil {
		log.Println("Failed to write response", err)
		s.template["error500"].ExecuteTemplate(w, "layout", nil)
	}
}

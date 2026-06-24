package server

import (
	"cars-viewer/internal/data"
	"net/http"
)

func (s *Server) HandleHome(w http.ResponseWriter, r *http.Request) {
	d := struct {
		data.PageStatus
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
	}

	s.RenderPage(w, "home", d)
}

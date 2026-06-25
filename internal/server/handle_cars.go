package server

import (
	"cars-viewer/internal/data"
	"net/http"
)

func (s *Server) HandleCars(w http.ResponseWriter, r *http.Request) {
	s.mutex.RLock()
	cache := s.cache
	s.mutex.RUnlock()

	d := struct {
		data.PageStatus
		Data data.Data
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
		Data: cache,
	}

	s.RenderPage(w, "cars", d)
}

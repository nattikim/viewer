package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) HandleCompare(w http.ResponseWriter, r *http.Request) {
	idsParam := r.URL.Query().Get("ids")
	idStrings := strings.Split(idsParam, ",")

	var comparisonCars []*data.Car

	s.mutex.RLock()
	for _, idStr := range idStrings {
		if id, err := strconv.Atoi(strings.TrimSpace(idStr)); err == nil {
			if car, exists := s.cache.CarByID[id]; exists {
				comparisonCars = append(comparisonCars, car)
			}
		}
	}
	s.mutex.RUnlock()

	d := struct {
		data.PageStatus
		Cars []*data.Car
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
		Cars: comparisonCars,
	}

	s.RenderPage(w, "compare", d)
}

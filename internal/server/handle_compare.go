package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"strconv"
	"strings"
)

// HandleCompare renders a side-by-side comparison of up to 4 selected cars.
// It retrieves the selected car IDs from the URL or local cookie state.
func (s *Server) HandleCompare(w http.ResponseWriter, r *http.Request) {
	idsParam := r.URL.Query().Get("ids")

	if idsParam == "" {
		if cookie, err := r.Cookie("compareCars"); err == nil && cookie.Value != "" {
			http.Redirect(w, r, "/compare?ids="+cookie.Value, http.StatusSeeOther)
			return
		}
	}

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

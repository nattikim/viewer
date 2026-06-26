package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"strconv"
)

func (s *Server) HandleHome(w http.ResponseWriter, r *http.Request) {
	var recommendations []*data.Car

	// Check for preference cookie
	cookie, err := r.Cookie("pref_category")
	if err == nil {
		if catID, err := strconv.Atoi(cookie.Value); err == nil {
			s.mutex.RLock()
			for _, car := range s.cache.AllCars {
				if car.CategoryID == catID {
					recommendations = append(recommendations, car)
					if len(recommendations) >= 3 {
						break // Limit to 3 recommendations
					}
				}
			}
			s.mutex.RUnlock()
		}
	}

	d := struct {
		data.PageStatus
		Recommendations []*data.Car
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
		Recommendations: recommendations,
	}

	s.RenderPage(w, "home", d)
}

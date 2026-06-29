package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"strconv"
)

// HandleHome serves the landing page. It displays global dataset statistics and 
// generates personalized car recommendations based on the user's latest viewed category preference cookie.
func (s *Server) HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
		return
	}

	var recommendations []*data.Car

	s.mutex.RLock()
	allData := s.cache
	s.mutex.RUnlock()

	// Check for preference cookie
	cookie, err := r.Cookie("pref_category")
	if err == nil {
		if catID, err := strconv.Atoi(cookie.Value); err == nil {
			for _, car := range allData.AllCars {
				if car.CategoryID == catID {
					recommendations = append(recommendations, car)
					if len(recommendations) >= 3 {
						break // Limit to 3 recommendations
					}
				}
			}
		}
	}

	d := struct {
		data.PageStatus
		Recommendations []*data.Car
		Data            data.Data
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
		Recommendations: recommendations,
		Data:            allData,
	}

	s.RenderPage(w, "home", d)
}

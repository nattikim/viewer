package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"strconv"
	"strings"
)

// HandleFavorites renders the user's list of favorite cars. 
// It reads requested IDs from the URL or falls back to the user's cookie to maintain persistent state.
func (s *Server) HandleFavorites(w http.ResponseWriter, r *http.Request) {
	idsParam := r.URL.Query().Get("ids")

	if idsParam == "" {
		if cookie, err := r.Cookie("favoriteCars"); err == nil && cookie.Value != "" {
			http.Redirect(w, r, "/favorites?ids="+cookie.Value, http.StatusSeeOther)
			return
		}
	}

	var favoriteCars []*data.Car
	if idsParam != "" {
		idStrings := strings.Split(idsParam, ",")

		s.mutex.RLock()
		for _, idStr := range idStrings {
			if id, err := strconv.Atoi(strings.TrimSpace(idStr)); err == nil {
				if car, exists := s.cache.CarByID[id]; exists {
					favoriteCars = append(favoriteCars, car)
				}
			}
		}
		s.mutex.RUnlock()
	}

	d := struct {
		data.PageStatus
		Cars []*data.Car
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
		Cars: favoriteCars,
	}

	s.RenderPage(w, "favorites", d)
}

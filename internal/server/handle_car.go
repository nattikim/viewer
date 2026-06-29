package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"strconv"
)

func (s *Server) HandleCar(w http.ResponseWriter, r *http.Request) {
	value := r.PathValue("id")
	id, err := strconv.Atoi(value)
	if err != nil {
		s.RenderPage(w, "error", data.PageStatus{
			StatusCode: http.StatusBadRequest,
			StatusText: "Invalid car ID format",
		})
		return
	}

	s.mutex.RLock()
	car, ok := s.cache.CarByID[id]
	if !ok {
		s.mutex.RUnlock()
		s.RenderPage(w, "error", data.PageStatus{
			StatusCode: http.StatusNotFound,
			StatusText: "Car not found",
		})
		return
	}
	brand := s.cache.BrandByID[car.BrandID]
	category := s.cache.CategoryByID[car.CategoryID]
	s.mutex.RUnlock()

	d := struct {
		data.PageStatus
		Car      *data.Car
		Brand    *data.Brand
		Category *data.Category
	}{
		PageStatus: data.PageStatus{
			StatusCode: http.StatusOK,
			StatusText: http.StatusText(http.StatusOK),
		},
		Car:      car,
		Brand:    brand,
		Category: category,
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "pref_category",
		Value:    strconv.Itoa(car.CategoryID),
		Path:     "/",
		MaxAge:   86400 * 30, // 30 days
		HttpOnly: true,
	})

	s.RenderPage(w, "car", d)
}

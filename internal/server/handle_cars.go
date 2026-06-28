package server

import (
	"cars-viewer/internal/data"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

func (s *Server) HandleCars(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	brandID := params.Get("brand")
	catID := params.Get("category")
	yearFrom := params.Get("year_from")
	yearTo := params.Get("year_to")
	trans := strings.ToLower(params.Get("transmission"))
	drivetrain := params.Get("drivetrain")

	s.mutex.RLock()
	var matchedCars []*data.Car
	drivetrainMap := make(map[string]bool)
	usedCategoryIDs := make(map[int]bool) // Track used categories
	yearMap := make(map[int]bool)

	for _, car := range s.cache.AllCars {
		// Track used categories and drivetrains
		usedCategoryIDs[car.CategoryID] = true
		if car.Specs.Drivetrain != "" {
			drivetrainMap[car.Specs.Drivetrain] = true
		}

		if car.Year > 0 {
			yearMap[car.Year] = true
		}

		// Filtering logic
		if brandID != "" && strconv.Itoa(car.BrandID) != brandID {
			continue
		}
		if catID != "" && strconv.Itoa(car.CategoryID) != catID {
			continue
		}
		if yearFrom != "" {
			y, _ := strconv.Atoi(yearFrom)
			if car.Year < y {
				continue
			}
		}
		if yearTo != "" {
			y, _ := strconv.Atoi(yearTo)
			if car.Year > y {
				continue
			}
		}
		if trans != "" {
			carTrans := strings.ToLower(car.Specs.Transmission)
			if trans == "automatic" {
				if !strings.Contains(carTrans, "auto") && !strings.Contains(carTrans, "cvt") && !strings.Contains(carTrans, "dct") {
					continue
				}
			} else if trans == "manual" {
				if !strings.Contains(carTrans, "manual") {
					continue
				}
			}
		}
		if drivetrain != "" && strings.ToLower(car.Specs.Drivetrain) != strings.ToLower(drivetrain) {
			continue
		}

		matchedCars = append(matchedCars, car)
	}
	s.mutex.RUnlock()

	var years []int
	for y := range yearMap {
		years = append(years, y)
	}
	sort.Slice(years, func(i, j int) bool {
		return years[i] > years[j]
	})

	// Filter categories to only those that have cars
	var activeCategories []*data.Category
	for _, cat := range s.cache.AllCategories {
		if usedCategoryIDs[cat.ID] {
			activeCategories = append(activeCategories, cat)
		}
	}

	// Prepare unique drivetrains
	var drivetrains []string
	for k := range drivetrainMap {
		drivetrains = append(drivetrains, k)
	}
	sort.Strings(drivetrains)

	d := struct {
		data.PageStatus
		FilteredCars                                    []*data.Car
		Brand, Category, YearFrom, YearTo, Trans, Drive string
		Brands                                          []*data.Brand
		Categories                                      []*data.Category
		Drivetrains                                     []string
		YearList                                        []int
	}{
		PageStatus:   data.PageStatus{StatusCode: http.StatusOK, StatusText: "OK"},
		FilteredCars: matchedCars,
		Brand:        brandID, Category: catID, YearFrom: yearFrom, YearTo: yearTo, Trans: trans, Drive: drivetrain,
		Brands: s.cache.AllBrands, Categories: activeCategories, Drivetrains: drivetrains,
		YearList: years,
	}
	s.RenderPage(w, "cars", d)
}

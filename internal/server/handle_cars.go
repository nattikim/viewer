package server

import (
	"cars-viewer/internal/data"
	"html/template"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// HandleCars processes requests to the "/cars" endpoint. It performs advanced filtering
// based on user queries (e.g. brand, category, year), applies pagination, and renders the results.
func (s *Server) HandleCars(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	brandID := params.Get("brand")
	catID := params.Get("category")
	yearFrom := params.Get("year_from")
	yearTo := params.Get("year_to")
	trans := strings.ToLower(params.Get("transmission"))
	drivetrain := params.Get("drivetrain")
	searchQuery := strings.TrimSpace(params.Get("q"))

	s.mutex.RLock()
	allCategories := s.cache.AllCategories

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

		// Tokenized Multi-word Search Bar Matching Logic
		if searchQuery != "" {
			brandName := ""
			if b, ok := s.cache.BrandByID[car.BrandID]; ok {
				brandName = b.Name
			}
			// Combine fields to ensure matches against either brand or model name fragments
			searchTarget := strings.ToLower(car.Name + " " + brandName)
			tokens := strings.Fields(strings.ToLower(searchQuery))
			matchesAll := true

			for _, token := range tokens {
				if !strings.Contains(searchTarget, token) {
					matchesAll = false
					break
				}
			}
			if !matchesAll {
				continue
			}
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
		if drivetrain != "" && !strings.EqualFold(car.Specs.Drivetrain, drivetrain) {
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

	// Prepare unique drivetrains
	var drivetrains []string
	for k := range drivetrainMap {
		drivetrains = append(drivetrains, k)
	}
	sort.Strings(drivetrains)

	pageStr := params.Get("page")
	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	limit := 9

	totalCars := len(matchedCars)
	totalPages := (totalCars + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	startIndex := (page - 1) * limit
	endIndex := startIndex + limit
	if endIndex > totalCars {
		endIndex = totalCars
	}

	var pagedCars []*data.Car
	if startIndex < totalCars {
		pagedCars = matchedCars[startIndex:endIndex]
	}

	q := params
	q.Del("page")
	baseQuery := q.Encode()

	d := struct {
		data.PageStatus
		FilteredCars                                    []*data.Car
		Brand, Category, YearFrom, YearTo, Trans, Drive string
		Search                                          string
		Brands                                          []*data.Brand
		Categories                                      []*data.Category
		Drivetrains                                     []string
		YearList                                        []int
		CurrentPage                                     int
		TotalPages                                      int
		PrevPage                                        int
		NextPage                                        int
		HasPrev                                         bool
		HasNext                                         bool
		BaseQuery                                       template.URL
		TotalCars                                       int
	}{
		PageStatus:   data.PageStatus{StatusCode: http.StatusOK, StatusText: "OK"},
		FilteredCars: pagedCars,
		Brand:        brandID, Category: catID, YearFrom: yearFrom, YearTo: yearTo, Trans: trans, Drive: drivetrain,
		Search: searchQuery,
		Brands: s.cache.AllBrands, Categories: allCategories, Drivetrains: drivetrains,
		YearList:    years,
		CurrentPage: page, TotalPages: totalPages,
		PrevPage: page - 1, NextPage: page + 1,
		HasPrev: page > 1, HasNext: page < totalPages,
		BaseQuery: template.URL(baseQuery), TotalCars: totalCars,
	}
	s.RenderPage(w, "cars", d)
}

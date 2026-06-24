package server

import "cars-viewer/internal/data"

func (s *Server) LoadCache() error {
	var allData data.Data
	errChan := make(chan error, 3)

	go func() {
		cars, err := s.carsAPI.FetchModels()
		if err == nil {
			allCars, carByID := data.BuildCarData(cars, s.carsAPI.ImagesURL)

			allData.AllCars = allCars
			allData.CarByID = carByID
		}
		errChan <- err
	}()
	go func() {
		categories, err := s.carsAPI.FetchCategories()
		if err == nil {
			allCategories, categoryByID := data.BuildCategoryData(categories)

			allData.AllCategories = allCategories
			allData.CategoryByID = categoryByID
		}
		errChan <- err
	}()
	go func() {
		brands, err := s.carsAPI.FetchManufacturers()
		if err == nil {
			allBrands, brandByID := data.BuildBrandData(brands)

			allData.AllBrands = allBrands
			allData.BrandByID = brandByID
		}
		errChan <- err
	}()

	for range 3 {
		if err := <-errChan; err != nil {
			return err
		}
	}

	s.mutex.Lock()
	s.cache = allData
	s.mutex.Unlock()

	return nil
}

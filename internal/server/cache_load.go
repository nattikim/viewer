package server

import (
	"cars-viewer/internal/data"
	"sync"
)

// LoadCache asynchronously fetches data from the external Cars API (models, categories, and manufacturers),
// maps them into a fully relational data structure, and safely stores them in the Server's memory cache.
func (s *Server) LoadCache() error {
	var allData data.Data
	errChan := make(chan error, 3)

	go func() {
		cars, err := s.carsAPI.FetchModels()
		if err == nil {
			allData.AllCars, allData.CarByID, allData.NewestModel, allData.OldestModel, err = data.BuildCarData(cars, s.carsAPI.ImagesURL)
		}
		errChan <- err
	}()
	go func() {
		categories, err := s.carsAPI.FetchCategories()
		if err == nil {
			allData.CategoryByID = data.BuildCategoryByIDData(categories)
		}
		errChan <- err
	}()
	go func() {
		brands, err := s.carsAPI.FetchManufacturers()
		if err == nil {
			allData.BrandByID = data.BuildBrandByIDData(brands)
		}
		errChan <- err
	}()

	for range 3 {
		if err := <-errChan; err != nil {
			return err
		}
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		allData.AllBrands = data.BuildActiveBrandsData(allData.AllCars, allData.BrandByID)
	})
	wg.Go(func() {
		allData.AllCategories = data.BuildActiveCategoriesData(allData.AllCars, allData.CategoryByID)
	})
	wg.Wait()

	allData.AllCarsCount = len(allData.AllCars)
	allData.AllBrandsCount = len(allData.AllBrands)
	allData.AllCategoriesCount = len(allData.AllCategories)

	s.mutex.Lock()
	s.cache = allData
	s.mutex.Unlock()

	return nil
}

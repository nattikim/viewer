package data

import (
	"slices"
	"sort"
)

func BuildCarData(cars []*Car, imageURL string) ([]*Car, map[int]*Car) {
	carMap := make(map[int]*Car, len(cars))

	sort.Slice(cars, func(i, j int) bool {
		return cars[i].Name < cars[j].Name
	})

	for i := range cars {
		cars[i].Image = imageURL + cars[i].Image
		carMap[cars[i].ID] = cars[i]
	}

	return cars, carMap
}

func BuildBrandByIDData(brands []*Brand) map[int]*Brand {
	brandMap := make(map[int]*Brand, len(brands))

	for i := range brands {
		brandMap[brands[i].ID] = brands[i]
	}

	return brandMap
}

func BuildCategoryByIDData(categories []*Category) map[int]*Category {
	categoryMap := make(map[int]*Category, len(categories))

	for i := range categories {
		categoryMap[categories[i].ID] = categories[i]
	}

	return categoryMap
}

func BuildActiveBrandsData(cars []*Car, brands map[int]*Brand) []*Brand {
	activeBrands := make([]*Brand, 0)

	for i := range cars {
		if brand, exists := brands[cars[i].BrandID]; exists {
			brand.CarsCount++

			if !slices.ContainsFunc(activeBrands, func(b *Brand) bool {
				return b.ID == brand.ID
			}) {
				activeBrands = append(activeBrands, brand)
			}
		}
	}

	sort.Slice(activeBrands, func(i, j int) bool {
		return activeBrands[i].Name < activeBrands[j].Name
	})

	return activeBrands
}

func BuildActiveCategoriesData(cars []*Car, categories map[int]*Category) []*Category {
	activeCategories := make([]*Category, 0)

	for i := range cars {
		if category, exists := categories[cars[i].CategoryID]; exists {
			category.CarsCount++

			if !slices.ContainsFunc(activeCategories, func(c *Category) bool {
				return c.ID == category.ID
			}) {
				activeCategories = append(activeCategories, category)
			}
		}
	}

	sort.Slice(activeCategories, func(i, j int) bool {
		return activeCategories[i].Name < activeCategories[j].Name
	})

	return activeCategories
}

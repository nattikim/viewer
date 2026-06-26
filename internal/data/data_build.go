package data

func BuildCarData(cars []Car, imageURL string) ([]*Car, map[int]*Car) {
	carMap := make(map[int]*Car, len(cars))
	carList := make([]*Car, 0, len(cars))

	for i := range cars {
		ptr := &cars[i]

		ptr.Image = imageURL + ptr.Image
		carMap[ptr.ID] = ptr
		carList = append(carList, ptr)
	}

	return carList, carMap
}

func BuildBrandData(brands []Brand) ([]*Brand, map[int]*Brand) {
	brandMap := make(map[int]*Brand, len(brands))
	brandList := make([]*Brand, 0, len(brands))

	for i := range brands {
		ptr := &brands[i]

		brandMap[ptr.ID] = ptr
		brandList = append(brandList, ptr)
	}

	return brandList, brandMap
}

func BuildCategoryData(categories []Category) ([]*Category, map[int]*Category) {
	categoryMap := make(map[int]*Category)
	categoryList := make([]*Category, 0)

	for i := range categories {
		ptr := &categories[i]
		// Deduplication check
		if _, exists := categoryMap[ptr.ID]; !exists {
			categoryMap[ptr.ID] = ptr
			categoryList = append(categoryList, ptr)
		}
	}

	return categoryList, categoryMap
}

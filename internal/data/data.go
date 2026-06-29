package data

// Data holds the fully processed and relational dataset in memory.
// It acts as the central caching layer for the application.
type Data struct {
	AllCars            []*Car
	AllBrands          []*Brand
	AllCategories      []*Category
	CarByID            map[int]*Car
	BrandByID          map[int]*Brand
	CategoryByID       map[int]*Category
	NewestModel        *Car
	OldestModel        *Car
	AllCarsCount       int
	AllBrandsCount     int
	AllCategoriesCount int
}

type Car struct {
	ID         int    `json:"id"`
	Year       int    `json:"year"`
	Name       string `json:"name"`
	Image      string `json:"image"`
	Specs      Specs  `json:"specifications"`
	BrandID    int    `json:"manufacturerId"`
	CategoryID int    `json:"categoryId"`
}

type Specs struct {
	Engine       string `json:"engine"`
	Drivetrain   string `json:"drivetrain"`
	Transmission string `json:"transmission"`
	Horsepower   int    `json:"horsepower"`
}

type Brand struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	Country         string  `json:"country"`
	FoundingYear    int     `json:"foundingYear"`
	CarsCount       int     `json:"-"`
	StatsPercentage float64 `json:"-"`
}

type Category struct {
	ID              int     `json:"id"`
	Name            string  `json:"name"`
	CarsCount       int     `json:"-"`
	StatsPercentage float64 `json:"-"`
}

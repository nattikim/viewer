package data

type Model struct {
	ID             int    `json:"id"`
	Year           int    `json:"year"`
	Name           string `json:"name"`
	Image          string `json:"image"`
	Specifications Specs  `json:"specifications"`
	ManufacturerId int    `json:"manufacturerId"`
	CategoryId     int    `json:"categoryId"`
}

type Specs struct {
	Engine       string `json:"engine"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
	Horsepower   int    `json:"horsepower"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

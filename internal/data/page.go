package data

type Page interface {
	Status() int
}

type PageStatus struct {
	StatusCode int
	StatusText string
}

func (p PageStatus) Status() int {
	return p.StatusCode
}

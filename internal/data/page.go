package data

// Page represents an interface that any HTTP response template data struct must implement.
// It mandates the presence of an HTTP status code.
type Page interface {
	Status() int
}

// PageStatus is an embeddable struct that satisfies the Page interface.
// It holds HTTP status context that can be passed to the renderer.
type PageStatus struct {
	StatusCode int
	StatusText string
}

func (p PageStatus) Status() int {
	return p.StatusCode
}

package server

import (
	"cars-viewer/internal/client"
	"cars-viewer/internal/data"
	"html/template"
	"sync"
)

// Server is the core HTTP server structure that holds the data cache,
// a client to communicate with the Cars API, and pre-parsed HTML templates.
type Server struct {
	cache    data.Data
	mutex    sync.RWMutex
	carsAPI  *client.Client
	template map[string]*template.Template
}

// NewServer initializes the Server instance by parsing all required HTML templates
// and initializing the external API client. Returns an error if template parsing fails.
func NewServer() (*Server, error) {
	templateNames := []string{"home", "error500", "error", "car", "cars", "compare", "favorites"}
	tmpl := make(map[string]*template.Template)
	var err error

	for _, name := range templateNames {
		tmpl[name], err = template.ParseFiles(
			"internal/ui/template/layout.gohtml",
			"internal/ui/template/"+name+".gohtml",
		)
		if err != nil {
			return nil, err
		}
	}

	return &Server{carsAPI: client.NewClient(), template: tmpl}, nil
}

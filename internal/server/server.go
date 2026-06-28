package server

import (
	"cars-viewer/internal/client"
	"cars-viewer/internal/data"
	"html/template"
	"sync"
)

type Server struct {
	cache    data.Data
	mutex    sync.RWMutex
	carsAPI  *client.Client
	template map[string]*template.Template
}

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

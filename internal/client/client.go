package client

import (
	"net/http"
	"time"
)

type Client struct {
	ImagesURL        string
	modelsURL        string
	categoriesURL    string
	manufacturersURL string
	httpClient       *http.Client
}

func NewClient() *Client {
	url := "http://localhost:3000/api"

	return &Client{
		ImagesURL:        url + "/images/",
		modelsURL:        url + "/models/",
		categoriesURL:    url + "/categories/",
		manufacturersURL: url + "/manufacturers/",

		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

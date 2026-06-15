package client

import (
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
	URL        string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},

		URL: "http://localhost:3000/api/",
	}
}

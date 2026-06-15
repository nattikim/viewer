package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

func (c *Client) GetManufacturerById(id int) (manufacturer Manufacturer, code int) {
	manufacturerURL := fmt.Sprintf("%smanufacturers/%d", c.URL, id)

	response, err := c.httpClient.Get(manufacturerURL)
	if err != nil {
		log.Printf("%s: network error fetching: %v", manufacturerURL, err)
		return manufacturer, http.StatusBadGateway
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("%s: unexpected status code: %d", manufacturerURL, response.StatusCode)
		return manufacturer, response.StatusCode
	}

	err = json.NewDecoder(response.Body).Decode(&manufacturer)
	if err != nil {
		log.Printf("%s: JSON decode error: %v", manufacturerURL, err)
		return manufacturer, http.StatusBadGateway
	}

	return manufacturer, response.StatusCode
}

func (c *Client) GetManufacturers() (manufacturers []Manufacturer, code int) {
	manufacturersURL := c.URL + "manufacturers"

	response, err := c.httpClient.Get(manufacturersURL)
	if err != nil {
		log.Printf("%s: network error fetching: %v", manufacturersURL, err)
		return nil, http.StatusBadGateway
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("%s: unexpected status code: %d", manufacturersURL, response.StatusCode)
		return nil, response.StatusCode
	}

	err = json.NewDecoder(response.Body).Decode(&manufacturers)
	if err != nil {
		log.Printf("%s: JSON decode error: %v", manufacturersURL, err)
		return nil, http.StatusBadGateway
	}

	return manufacturers, response.StatusCode
}

package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c *Client) GetCategoryById(id int) (category Category, code int) {
	categoryURL := fmt.Sprintf("%scategories/%d", c.URL, id)

	response, err := c.httpClient.Get(categoryURL)
	if err != nil {
		log.Printf("%s: network error fetching: %v", categoryURL, err)
		return category, http.StatusBadGateway
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("%s: unexpected status code: %d", categoryURL, response.StatusCode)
		return category, response.StatusCode
	}

	err = json.NewDecoder(response.Body).Decode(&category)
	if err != nil {
		log.Printf("%s: JSON decode error: %v", categoryURL, err)
		return category, http.StatusBadGateway
	}

	return category, response.StatusCode
}

func (c *Client) GetCategories() (categories []Category, code int) {
	categoriesURL := c.URL + "categories"

	response, err := c.httpClient.Get(categoriesURL)
	if err != nil {
		log.Printf("%s: network error fetching: %v", categoriesURL, err)
		return nil, http.StatusBadGateway
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("%s: unexpected status code: %d", categoriesURL, response.StatusCode)
		return nil, response.StatusCode
	}

	err = json.NewDecoder(response.Body).Decode(&categories)
	if err != nil {
		log.Printf("%s: JSON decode error: %v", categoriesURL, err)
		return nil, http.StatusBadGateway
	}

	return categories, response.StatusCode
}

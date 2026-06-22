package client

import (
	"cars-viewer/internal/data"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

func (c *Client) FetchModels() ([]data.Model, error) {
	models, err := fetchData[data.Model](c.httpClient, c.modelsURL)
	if err != nil {
		return models, fmt.Errorf("%s: %w", c.modelsURL, err)
	}
	return models, nil
}

func (c *Client) FetchCategories() ([]data.Category, error) {
	categories, err := fetchData[data.Category](c.httpClient, c.categoriesURL)
	if err != nil {
		return categories, fmt.Errorf("%s: %w", c.categoriesURL, err)
	}
	return categories, nil
}

func (c *Client) FetchManufacturers() ([]data.Manufacturer, error) {
	manufacturers, err := fetchData[data.Manufacturer](c.httpClient, c.manufacturersURL)
	if err != nil {
		return manufacturers, fmt.Errorf("%s: %w", c.manufacturersURL, err)
	}
	return manufacturers, nil
}

func fetchData[T any](client *http.Client, url string) ([]T, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, errors.New(http.StatusText(response.StatusCode))
	}

	var result []T
	if err = json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

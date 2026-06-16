package client

import (
	"cars-viewer/internal/data"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func (c *Client) GetModelByID(id int) (model data.Model, code int) {
	modelURL := fmt.Sprintf("%smodels/%d", c.URL, id)

	response, err := c.httpClient.Get(modelURL)
	if err != nil {
		log.Printf("%s: network error fetching: %v", modelURL, err)
		return model, http.StatusBadGateway
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("%s: unexpected status code: %d", modelURL, response.StatusCode)
		return model, response.StatusCode
	}

	err = json.NewDecoder(response.Body).Decode(&model)
	if err != nil {
		log.Printf("%s: JSON decode error: %v", modelURL, err)
		return model, http.StatusBadGateway
	}

	return model, response.StatusCode
}

func (c *Client) GetModels() (models []data.Model, code int) {
	modelsURL := c.URL + "models"

	response, err := c.httpClient.Get(modelsURL)
	if err != nil {
		log.Printf("%s: network error fetching: %v", modelsURL, err)
		return nil, http.StatusBadGateway
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Printf("%s: unexpected status code: %d", modelsURL, response.StatusCode)
		return nil, response.StatusCode
	}

	err = json.NewDecoder(response.Body).Decode(&models)
	if err != nil {
		log.Printf("%s: JSON decode error: %v", modelsURL, err)
		return nil, http.StatusBadGateway
	}

	return models, response.StatusCode
}

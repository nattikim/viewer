package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Model struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ManufacturerId int    `json:"manufacturerId"`
	CategoryId     int    `json:"categoryId"`
	Year           int    `json:"year"`
	Specs          Spec   `json:"specifications"`
	Image          string `json:"image"`
}
type Spec struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

func (c *Client) GetModelByID(id int) (model Model, code int) {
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

func (c *Client) GetModels() (models []Model, code int) {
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

package ml

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type MLClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

type PredictionRequest struct {
	Countries []string `json:"countries"`
}

type PredictionResponse struct {
	Predictions []float64 `json:"predictions"`
	Dates       []string  `json:"dates"`
	Model       string    `json:"model"`
	R2          float64   `json:"r2"`
	Error       string    `json:"error,omitempty"`
}

func NewMLClient(baseURL string) *MLClient {
	return &MLClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *MLClient) Predict24H(country string) (*PredictionResponse, error) {
	url := fmt.Sprintf("%s/predict/24h/%s", c.BaseURL, country)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ML API request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ML API returned status: %d", resp.StatusCode)
	}

	var prediction PredictionResponse
	if err := json.NewDecoder(resp.Body).Decode(&prediction); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if prediction.Error != "" {
		return nil, fmt.Errorf("ML API error: %s", prediction.Error)
	}

	return &prediction, nil
}

func (c *MLClient) PredictMultiple24H(countries []string) (map[string]*PredictionResponse, error) {
	url := fmt.Sprintf("%s/predict/24h", c.BaseURL)

	requestBody := PredictionRequest{Countries: countries}
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ML API request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ML API returned status: %d", resp.StatusCode)
	}

	var results map[string]*PredictionResponse
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	return results, nil
}

func (c *MLClient) HealthCheck() error {
	url := fmt.Sprintf("%s/health", c.BaseURL)

	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return fmt.Errorf("health check failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ML API health check failed: %d", resp.StatusCode)
	}

	return nil
}

// Package indexnow provides functionality for generating IndexNow files for Hugo websites.
package indexnow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Submitter handles submission of URLs to IndexNow service
type Submitter struct {
	apiKey string
	client *http.Client
}

// NewSubmitter creates a new Submitter instance
func NewSubmitter(apiKey string) *Submitter {
	return &Submitter{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Submit submits URLs to the IndexNow service
func (s *Submitter) Submit(urls []string) error {
	if s.apiKey == "" {
		return fmt.Errorf("API key is required for submission")
	}

	// Prepare the payload
	payload := make([]map[string]interface{}, len(urls))
	for i, url := range urls {
		payload[i] = map[string]interface{}{
			"key":  s.apiKey,
			"url":  url,
			"host": extractHost(url),
		}
	}

	// Convert to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal submission data: %w", err)
	}

	// Submit to IndexNow service
	resp, err := s.client.Post(
		"https://www.indexnow.org/indexnow",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to submit to IndexNow: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("IndexNow submission failed with status: %d", resp.StatusCode)
	}

	return nil
}

// SubmitSingle submits a single URL to the IndexNow service
func (s *Submitter) SubmitSingle(url string) error {
	return s.Submit([]string{url})
}